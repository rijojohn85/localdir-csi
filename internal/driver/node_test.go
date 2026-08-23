package driver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
)

func TestNodeGetInfo(t *testing.T) {
	d := newTestDriver(t, "", nil)
	resp, err := d.NodeGetInfo(t.Context(), &csi.NodeGetInfoRequest{})
	if err != nil {
		t.Fatalf("NodeGetInfo returned an error:%v", err)
	}
	if resp.NodeId != nodeID {
		t.Errorf("got %s, want %s", resp.NodeId, nodeID)
	}
}

func TestNodeGetCapabilities(t *testing.T) {
	d := newTestDriver(t, "", nil)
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

func TestNodePublishVolume_Validation(t *testing.T) {
	cases := []validationCase[*csi.NodePublishVolumeRequest]{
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
	runValidation(t, cases,
		func(t *testing.T) *Driver { return newTestDriver(t, "", &fakeMounter{}) },
		func(t *testing.T, d *Driver, req *csi.NodePublishVolumeRequest) error {
			_, err := d.NodePublishVolume(t.Context(), req)
			return err
		},
	)
}

func TestNodePublishVolume_VolumeNotFound(t *testing.T) {
	d := newTestDriver(t, t.TempDir(), &fakeMounter{})
	req := &csi.NodePublishVolumeRequest{
		VolumeId:         "does-not-exist",
		TargetPath:       filepath.Join(t.TempDir(), "target"),
		VolumeCapability: mountCapability(),
	}
	_, err := d.NodePublishVolume(t.Context(), req)
	requireStatusCode(t, err, codes.NotFound, req)
}

func TestNodePublishVolume_MountsTheVolume(t *testing.T) {
	dataDir := t.TempDir()
	makeVolumeDir(t, dataDir, "vol-1")
	defer os.RemoveAll(dataDir)
	targetPath := filepath.Join(t.TempDir(), "target")
	mounter := &fakeMounter{}
	d := newTestDriver(t, dataDir, mounter)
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
	makeVolumeDir(t, dataDir, "vol-1")
	targetPath := filepath.Join(t.TempDir(), "target")

	mounter := &fakeMounter{}
	d := newTestDriver(t, dataDir, mounter)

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
	makeVolumeDir(t, dataDir, "vol-1")
	targetPath := t.TempDir()

	mounter := &fakeMounter{mounted: true}
	d := newTestDriver(t, dataDir, mounter)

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
	cases := []validationCase[*csi.NodeUnpublishVolumeRequest]{
		{name: "missing volume ID", req: &csi.NodeUnpublishVolumeRequest{TargetPath: "/target"}},
		{name: "missing target Path", req: &csi.NodeUnpublishVolumeRequest{VolumeId: "vol-1"}},
	}
	runValidation(t, cases,
		func(t *testing.T) *Driver { return newTestDriver(t, "", &fakeMounter{}) },
		func(t *testing.T, d *Driver, req *csi.NodeUnpublishVolumeRequest) error {
			_, err := d.NodeUnpublishVolume(t.Context(), req)
			return err
		},
	)
}

func TestNodeUnpublishVolume_UnmountsAndRemoves(t *testing.T) {
	targetPath := filepath.Join(t.TempDir(), "target")
	if err := os.Mkdir(targetPath, 0o750); err != nil {
		t.Fatalf("setting up fake target path:%v", err)
	}
	mounter := &fakeMounter{mounted: true}
	d := newTestDriver(t, "", mounter)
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

	d := newTestDriver(t, "", mounter)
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

func TestNodePublishVolume_RejectsAccessModeMismatch(t *testing.T) {
	dataDir := t.TempDir()
	makeVolumeDir(t, dataDir, vol)
	targetPath := filepath.Join(t.TempDir(), "target")

	first := newTestDriver(t, dataDir, &fakeMounter{})
	firstReq := &csi.NodePublishVolumeRequest{
		VolumeId:         vol,
		TargetPath:       targetPath,
		VolumeCapability: mountCapability(),
		Readonly:         false,
	}
	_, err := first.NodePublishVolume(t.Context(), firstReq)
	require.NoError(t, err)
	// A second driver instance, same dataDir, mounter pre-set to report
	// the target as already mounted — the same signal a CO's retry would
	// see from a real kubelet, this time asking for it read-only.
	second := newTestDriver(t, dataDir, &fakeMounter{mounted: true})
	secondReq := &csi.NodePublishVolumeRequest{
		VolumeId:         "vol-1",
		TargetPath:       targetPath,
		VolumeCapability: mountCapability(),
		Readonly:         true,
	}
	_, err = second.NodePublishVolume(t.Context(), secondReq)
	requireStatusCode(t, err, codes.AlreadyExists, secondReq)
}
