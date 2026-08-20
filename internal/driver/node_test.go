package driver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNodeGetInfo(t *testing.T) {
	d := NewDriver(name, version, nil, nodeID, "", nil)
	resp, err := d.NodeGetInfo(t.Context(), &csi.NodeGetInfoRequest{})
	if err != nil {
		t.Fatalf("NodeGetInfo returned an error:%v", err)
	}
	if resp.NodeId != nodeID {
		t.Errorf("got %s, want %s", resp.NodeId, nodeID)
	}
}

func TestNodeGetCapabilities(t *testing.T) {
	d := NewDriver(name, version, nil, nodeID, "", nil)
	resp, err := d.NodeGetCapabilities(t.Context(), &csi.NodeGetCapabilitiesRequest{})
	if err != nil {
		t.Fatalf("NodeGetCapabilities returned an error :%v", err)
	}
	if len(resp.Capabilities) != 0 {
		t.Errorf("got %d Capabilities, want 0", len(resp.Capabilities))
	}
}

type mountCall struct {
	source, target, fsType string
	options                []string
}
type fakeMounter struct {
	mounted         bool
	isMountPointErr error
	mountErr        error
	unmountErr      error

	mountCalls   []mountCall
	unmountCalls []string
}

func (f *fakeMounter) Mount(source, target, fsType string, options []string) error {
	f.mountCalls = append(f.mountCalls, mountCall{source: source, target: target, fsType: fsType, options: options})
	return f.mountErr
}

func (f *fakeMounter) Unmount(target string) error {
	f.unmountCalls = append(f.unmountCalls, target)
	return f.unmountErr
}

func (f *fakeMounter) IsMountPoint(target string) (bool, error) {
	if f.isMountPointErr != nil {
		return false, f.isMountPointErr
	}
	return f.mounted, nil
}

func mountCapability() *csi.VolumeCapability {
	return &csi.VolumeCapability{
		AccessType: &csi.VolumeCapability_Mount{
			Mount: &csi.VolumeCapability_MountVolume{},
		},
		AccessMode: &csi.VolumeCapability_AccessMode{
			Mode: csi.VolumeCapability_AccessMode_SINGLE_NODE_WRITER,
		},
	}
}

func TestNodePublishVolume_Validation(t *testing.T) {
	tests := []struct {
		name string
		req  *csi.NodePublishVolumeRequest
	}{
		{
			name: "missing volume ID",
			req: &csi.NodePublishVolumeRequest{
				TargetPath:       "/target",
				VolumeCapability: mountCapability(),
			},
		},
		{
			name: "missing target path",
			req: &csi.NodePublishVolumeRequest{
				VolumeId:         "vol-1",
				VolumeCapability: mountCapability(),
			},
		},
		{
			name: "missing volume capability",
			req: &csi.NodePublishVolumeRequest{
				VolumeId:   "vol-1",
				TargetPath: "/target",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDriver(
				name,
				version,
				nil,
				nodeID,
				"",
				&fakeMounter{},
			)
			_, err := d.NodePublishVolume(t.Context(), tt.req)
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("NodePublishVolume(%+v) code=%v, want %v", tt.req, status.Code(err), codes.InvalidArgument)
			}
		})
	}
}

func TestNodePublishVolume_VolumeNotFound(t *testing.T) {
	dDir := t.TempDir()
	d := NewDriver(
		name,
		version,
		nil,
		nodeID,
		dDir,
		&fakeMounter{},
	)
	req := &csi.NodePublishVolumeRequest{
		VolumeId:         "does-not-exist",
		TargetPath:       filepath.Join(t.TempDir(), "target"),
		VolumeCapability: mountCapability(),
	}
	_, err := d.NodePublishVolume(t.Context(), req)
	if status.Code(err) != codes.NotFound {
		t.Fatalf("NodePublishVolume(%+v) code =%v, want NotFound", req, status.Code(err))
	}
}

func TestNodePublishVolume_MountsTheVolume(t *testing.T) {
	dataDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dataDir, "vol-1"), 0o750); err != nil {
		t.Fatalf("setting up fake volume dir:%v", err)
	}
	defer os.RemoveAll(dataDir)
	targetPath := filepath.Join(t.TempDir(), "target")
	mounter := &fakeMounter{}
	d := NewDriver(name, version, nil, nodeID, dataDir, mounter)
	req := &csi.NodePublishVolumeRequest{
		VolumeId:         "vol-1",
		TargetPath:       targetPath,
		VolumeCapability: mountCapability(),
	}
	if _, err := d.NodePublishVolume(t.Context(), req); err != nil {
		t.Fatalf("NodePublishVolume() returned an error :%v", err)
	}
	if _, err := os.Stat(targetPath); err != nil {
		t.Fatalf("target path was not created %v", err)
	}
	if len(mounter.mountCalls) != 1 {
		t.Fatalf("got %d Mount calls, want 1", len(mounter.mountCalls))
	}
	got := mounter.mountCalls[0]
	wantSource := filepath.Join(dataDir, "vol-1")
	if got.source != wantSource {
		t.Errorf("source =%q, want %q", got.source, wantSource)
	}
	if got.target != targetPath {
		t.Errorf("target =%q, want %q", got.target, targetPath)
	}
	if len(got.options) != 1 || got.options[0] != "bind" {
		t.Errorf("options=%v, want [bind]", got.options)
	}
}

func TestNodePublishVolume_ReadOnly(t *testing.T) {
	dataDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dataDir, "vol-1"), 0o750); err != nil {
		t.Fatalf("setting up fake vol dir:%v", err)
	}
	targetPath := filepath.Join(t.TempDir(), "target")

	mounter := &fakeMounter{}
	d := NewDriver(name, version, nil, nodeID, dataDir, mounter)

	req := &csi.NodePublishVolumeRequest{
		VolumeId:         "vol-1",
		TargetPath:       targetPath,
		VolumeCapability: mountCapability(),
		Readonly:         true,
	}

	if _, err := d.NodePublishVolume(t.Context(), req); err != nil {
		t.Fatalf("NodePublishVolume(%+v) returned an error: %v", req, err)
	}
	got := mounter.mountCalls[0].options
	if len(got) != 2 || got[0] != "bind" || got[1] != "ro" {
		t.Errorf("options: %v, want [bind ro]", got)
	}
}

func TestNodePublishVolume_AlreadyMounted(t *testing.T) {
	dataDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dataDir, "vol-1"), 0o750); err != nil {
		t.Fatalf("setting up fake vol dir:%v", err)
	}
	targetPath := t.TempDir()

	mounter := &fakeMounter{mounted: true}
	d := NewDriver(name, version, nil, nodeID, dataDir, mounter)

	req := &csi.NodePublishVolumeRequest{
		VolumeId:         "vol-1",
		TargetPath:       targetPath,
		VolumeCapability: mountCapability(),
	}
	if _, err := d.NodePublishVolume(t.Context(), req); err != nil {
		t.Fatalf("NodePublishVolume(%+v) returned an error: %v", req, err)
	}
	if len(mounter.mountCalls) != 0 {
		t.Errorf("got %d Mount call, want 0", len(mounter.mountCalls))
	}
}

func TestNodedUnpublishVolume_Validation(t *testing.T) {
	tests := []struct {
		name string
		req  *csi.NodeUnpublishVolumeRequest
	}{
		{
			name: "missing volume ID", req: &csi.NodeUnpublishVolumeRequest{TargetPath: "/target"},
		},
		{
			name: "missing target Path", req: &csi.NodeUnpublishVolumeRequest{VolumeId: "vol-1"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDriver(name, version, nil, nodeID, "", &fakeMounter{})
			_, err := d.NodeUnpublishVolume(t.Context(), tt.req)
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("NodeUnpublishVolume(%+v) code =%v, want InvalidArgument", tt.req, status.Code(err))
			}
		})
	}
}

func TestNodeUnpublishVolume_UnmountsAndRemoves(t *testing.T) {
	targetPath := filepath.Join(t.TempDir(), "target")
	if err := os.Mkdir(targetPath, 0o750); err != nil {
		t.Fatalf("setting up fake target path:%v", err)
	}
	mounter := &fakeMounter{mounted: true}
	d := NewDriver(name, version, nil, nodeID, "", mounter)
	req := &csi.NodeUnpublishVolumeRequest{
		VolumeId:   "vol-1",
		TargetPath: targetPath,
	}
	if _, err := d.NodeUnpublishVolume(t.Context(), req); err != nil {
		t.Fatalf("NodeUnpublishVolume(%+v) returned an error:%v", req, err)
	}
	if len(mounter.unmountCalls) != 1 || mounter.unmountCalls[0] != targetPath {
		t.Errorf("unmountCalls=%v, want [%q]", mounter.unmountCalls, targetPath)
	}
	if _, err := os.Stat(targetPath); !os.IsNotExist(err) {
		t.Errorf("target path still exists after NodeUnpublishVolume")
	}
}

func TestNodeUnpublishVolume_NotMounted(t *testing.T) {
	mounter := &fakeMounter{isMountPointErr: os.ErrNotExist}

	d := NewDriver(name, version, nil, nodeID, "", mounter)
	req := &csi.NodeUnpublishVolumeRequest{
		VolumeId:   "vol-1",
		TargetPath: filepath.Join(t.TempDir(), "already-gone"),
	}
	if _, err := d.NodeUnpublishVolume(t.Context(), req); err != nil {
		t.Fatalf("NodeUnpublishVolume(%+v) returned an error: %v", req, err)
	}
	if len(mounter.unmountCalls) != 0 {
		t.Errorf("got %d Umount calls, want 0 - nothing was unmounted", len(mounter.unmountCalls))
	}
}
