package driver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestControllerGetCapabilitie(t *testing.T) {
	d := NewDriver(name, version, nil, nodeID, "", nil)
	res, err := d.ControllerGetCapabilities(
		t.Context(),
		&csi.ControllerGetCapabilitiesRequest{},
	)
	if err != nil {
		t.Fatalf("ControllerGetCapabilities returned an error:%v", err)
	}
	if len(res.Capabilities) != 1 {
		t.Fatalf("got %d, want 1", len(res.Capabilities))
	}
	rpc := res.Capabilities[0].GetRpc()
	if rpc == nil {
		t.Fatalf("expected an RPC capability, got something else")
	}
	if rpc.Type != csi.ControllerServiceCapability_RPC_CREATE_DELETE_VOLUME {
		t.Errorf("capability type:%v, want %v", rpc.Type, csi.ControllerServiceCapability_RPC_CREATE_DELETE_VOLUME)
	}
}

func TestCreateVolume_Validation(t *testing.T) {
	tests := []struct {
		name string
		req  *csi.CreateVolumeRequest
	}{
		{
			name: "missing name",
			req: &csi.CreateVolumeRequest{
				VolumeCapabilities: []*csi.VolumeCapability{mountCapability()},
			},
		},
		{
			name: "missing volume capability",
			req: &csi.CreateVolumeRequest{
				Name: "vol-1",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDriver(name, version, nil, nodeID, t.TempDir(), nil)

			_, err := d.CreateVolume(t.Context(), tt.req)
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("CreateVolumeRequest(%+v) code=%v, want InvalidArgument", tt.req, status.Code(err))
			}
		})
	}
}

func TestCreateVolume_CreatesVolume(t *testing.T) {
	dDir := t.TempDir()
	d := NewDriver(name, version, nil, nodeID, dDir, nil)
	req := &csi.CreateVolumeRequest{
		Name:               "vol-1",
		CapacityRange:      &csi.CapacityRange{RequiredBytes: 1 << 20},
		VolumeCapabilities: []*csi.VolumeCapability{mountCapability()},
	}
	resp, err := d.CreateVolume(t.Context(), req)
	if err != nil {
		t.Errorf("CreateVolume(%+v) returned an error %v", req, err)
	}
	if resp.Volume.VolumeId != "vol-1" {
		t.Errorf("VolumeId =%q, want %q", resp.Volume.VolumeId, "vol-1")
	}
	if resp.Volume.CapacityBytes != 1<<20 {
		t.Errorf("CapacityBytes=%d, want %d", resp.Volume.CapacityBytes, 1<<20)
	}
	if info, err := os.Stat(filepath.Join(dDir, "vol-1")); err != nil || !info.IsDir() {
		t.Fatalf("volume dir was not created %v", err)
	}
}

func TestCreateVolume_Idempotent(t *testing.T) {
	dataDir := t.TempDir()
	d := NewDriver("localdir.csi.example.com", "0.1.0", nil, "test-node-1", dataDir, nil)

	req := &csi.CreateVolumeRequest{
		Name:               "vol-1",
		CapacityRange:      &csi.CapacityRange{RequiredBytes: 1 << 20},
		VolumeCapabilities: []*csi.VolumeCapability{mountCapability()},
	}

	if _, err := d.CreateVolume(t.Context(), req); err != nil {
		t.Fatalf("first CreateVolume() returned an error: %v", err)
	}

	resp, err := d.CreateVolume(t.Context(), req)
	if err != nil {
		t.Fatalf("second CreateVolume() for the same name returned an error: %v", err)
	}
	if resp.Volume.VolumeId != "vol-1" {
		t.Errorf("VolumeId = %q, want %q", resp.Volume.VolumeId, "vol-1")
	}
}

func TestCreateVolume_RejectsCapacityMismatch(t *testing.T) {
	dataDir := t.TempDir()
	d := NewDriver(name, version, nil, nodeID, dataDir, nil)

	first := &csi.CreateVolumeRequest{
		Name:               "vol-1",
		CapacityRange:      &csi.CapacityRange{RequiredBytes: 1 << 20},
		VolumeCapabilities: []*csi.VolumeCapability{mountCapability()},
	}
	if _, err := d.CreateVolume(t.Context(), first); err != nil {
		t.Fatalf("first CreateVolume() returned an error: %v", err)
	}

	second := &csi.CreateVolumeRequest{
		Name:               "vol-1",
		CapacityRange:      &csi.CapacityRange{RequiredBytes: 2 << 20},
		VolumeCapabilities: []*csi.VolumeCapability{mountCapability()},
	}
	_, err := d.CreateVolume(t.Context(), second)
	if status.Code(err) != codes.AlreadyExists {
		t.Fatalf("CreateVolume() for an existing name with a different capacity code = %v, want AlreadyExists", status.Code(err))
	}
}

func TestDeleteVolume_Validation(t *testing.T) {
	d := NewDriver(name, version, nil, nodeID, t.TempDir(), nil)
	_, err := d.DeleteVolume(t.Context(), &csi.DeleteVolumeRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("DeleteVolume() code =%v, want InvalidArgument", status.Code(err))
	}
}

func TestDeleteVolume_RemovesVolume(t *testing.T) {
	dDir := t.TempDir()
	vol := "vol-1"
	if err := os.Mkdir(filepath.Join(dDir, vol), 0o750); err != nil {
		t.Fatalf("error creating dir:%v", err)
	}
	d := NewDriver(name, version, nil, nodeID, dDir, nil)
	req := &csi.DeleteVolumeRequest{
		VolumeId: vol,
	}
	if _, err := d.DeleteVolume(t.Context(), req); err != nil {
		t.Fatalf("DeleteVolume(%+v) returned an error:%v", req, err)
	}
	if _, err := os.Stat(filepath.Join(dDir, vol)); !os.IsNotExist(err) {
		t.Errorf("Volume dir still exists after DeleteVolume")
	}
}

func TestDeleteVolume_Idempotent(t *testing.T) {
	d := NewDriver("localdir.csi.example.com", "0.1.0", nil, "test-node-1", t.TempDir(), nil)

	req := &csi.DeleteVolumeRequest{VolumeId: "does-not-exist"}

	if _, err := d.DeleteVolume(t.Context(), req); err != nil {
		t.Fatalf("DeleteVolume() for an already-gone volume returned an error: %v", err)
	}
}

func TestControllerPublishVolume_Validation(t *testing.T) {
	tests := []struct {
		name string
		req  *csi.ControllerPublishVolumeRequest
	}{
		{
			name: "missing volume id",
			req: &csi.ControllerPublishVolumeRequest{
				NodeId:           nodeID,
				VolumeCapability: mountCapability(),
			},
		},
		{
			name: "missing node id",
			req: &csi.ControllerPublishVolumeRequest{
				VolumeId:         "vol-1",
				VolumeCapability: mountCapability(),
			},
		},
		{
			name: "missing vol capability",
			req: &csi.ControllerPublishVolumeRequest{
				VolumeId: "vol-1",
				NodeId:   nodeID,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDriver(name, version, nil, nodeID, t.TempDir(), nil)

			_, err := d.ControllerPublishVolume(t.Context(), tt.req)
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("ControllerPublishVolume(%+v) code=%v, want InvalidArgument", tt.req, status.Code(err))
			}
		})
	}
}

func TestControllerPublishVolume_VolumeNotFound(t *testing.T) {
	d := NewDriver(name, version, nil, nodeID, t.TempDir(), nil)
	req := &csi.ControllerPublishVolumeRequest{
		VolumeId:         "does-not-exist",
		NodeId:           nodeID,
		VolumeCapability: mountCapability(),
	}
	_, err := d.ControllerPublishVolume(t.Context(), req)
	if status.Code(err) != codes.NotFound {
		t.Fatalf("ControllerPublishVolume(%+v) code =%v, want NotFound", req, status.Code(err))
	}
}

func TestControllerPublishVolume_Succeeds(t *testing.T) {
	dataDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dataDir, "vol-1"), 0o750); err != nil {
		t.Fatalf("setting up fake volume directory: %v", err)
	}
	d := NewDriver("localdir.csi.example.com", "0.1.0", nil, "test-node-1", dataDir, nil)

	req := &csi.ControllerPublishVolumeRequest{
		VolumeId:         "vol-1",
		NodeId:           "test-node-1",
		VolumeCapability: mountCapability(),
	}

	if _, err := d.ControllerPublishVolume(t.Context(), req); err != nil {
		t.Fatalf("ControllerPublishVolume() returned an error: %v", err)
	}
}

func TestControllerPublishVolume_Idempotent(t *testing.T) {
	dataDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dataDir, "vol-1"), 0o750); err != nil {
		t.Fatalf("setting up fake volume directory: %v", err)
	}
	d := NewDriver("localdir.csi.example.com", "0.1.0", nil, "test-node-1", dataDir, nil)

	req := &csi.ControllerPublishVolumeRequest{
		VolumeId:         "vol-1",
		NodeId:           "test-node-1",
		VolumeCapability: mountCapability(),
	}

	if _, err := d.ControllerPublishVolume(t.Context(), req); err != nil {
		t.Fatalf("first ControllerPublishVolume() returned an error: %v", err)
	}
	if _, err := d.ControllerPublishVolume(t.Context(), req); err != nil {
		t.Fatalf("second ControllerPublishVolume() for the same volume/node returned an error: %v", err)
	}
}

func TestControllerUnpublishVolume_Validation(t *testing.T) {
	d := NewDriver("localdir.csi.example.com", "0.1.0", nil, "test-node-1", t.TempDir(), nil)

	_, err := d.ControllerUnpublishVolume(t.Context(), &csi.ControllerUnpublishVolumeRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("ControllerUnpublishVolume() code = %v, want InvalidArgument", status.Code(err))
	}
}

func TestControllerUnpublishVolume_Succeeds(t *testing.T) {
	d := NewDriver("localdir.csi.example.com", "0.1.0", nil, "test-node-1", t.TempDir(), nil)

	req := &csi.ControllerUnpublishVolumeRequest{
		VolumeId: "vol-1",
		NodeId:   "test-node-1",
	}

	if _, err := d.ControllerUnpublishVolume(t.Context(), req); err != nil {
		t.Fatalf("ControllerUnpublishVolume() returned an error: %v", err)
	}
}

func TestControllerUnpublishVolume_NodeIDIsOptional(t *testing.T) {
	d := NewDriver("localdir.csi.example.com", "0.1.0", nil, "test-node-1", t.TempDir(), nil)

	req := &csi.ControllerUnpublishVolumeRequest{
		VolumeId: "vol-1",
	}

	if _, err := d.ControllerUnpublishVolume(t.Context(), req); err != nil {
		t.Fatalf("ControllerUnpublishVolume() with no node_id returned an error: %v", err)
	}
}

func TestControllerUnpublishVolume_Idempotent(t *testing.T) {
	d := NewDriver("localdir.csi.example.com", "0.1.0", nil, "test-node-1", t.TempDir(), nil)

	req := &csi.ControllerUnpublishVolumeRequest{
		VolumeId: "already-unpublished",
		NodeId:   "test-node-1",
	}

	if _, err := d.ControllerUnpublishVolume(t.Context(), req); err != nil {
		t.Fatalf("ControllerUnpublishVolume() for an already-unpublished volume returned an error: %v", err)
	}
}

func TestValidateVolumeCapabilities_Validation(t *testing.T) {
	tests := []struct {
		name string
		req  *csi.ValidateVolumeCapabilitiesRequest
	}{
		{
			name: "missing volume id",
			req: &csi.ValidateVolumeCapabilitiesRequest{
				VolumeCapabilities: []*csi.VolumeCapability{mountCapability()},
			},
		},
		{
			name: "missing volume Capabilities",
			req: &csi.ValidateVolumeCapabilitiesRequest{
				VolumeId: "vol-1",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := NewDriver(name, version, nil, nodeID, t.TempDir(), nil)

			_, err := d.ValidateVolumeCapabilities(t.Context(), tt.req)
			if status.Code(err) != codes.InvalidArgument {
				t.Fatalf("ValidateVolumeCapabilities(%+v) code=%v want InvalidArgument", tt.req, status.Code(err))
			}
		})
	}
}

func TestValidateVolumeCapabilities_VolumeNotFound(t *testing.T) {
	d := NewDriver(name, version, nil, nodeID, t.TempDir(), nil)
	req := &csi.ValidateVolumeCapabilitiesRequest{
		VolumeId:           "does-not-exist",
		VolumeCapabilities: []*csi.VolumeCapability{mountCapability()},
	}
	_, err := d.ValidateVolumeCapabilities(t.Context(), req)
	if status.Code(err) != codes.NotFound {
		t.Fatalf("ValidateVolumeCapabilities(%+v) code=%v, want NotFound", req, status.Code(err))
	}
}

func TestValidateVolumeCapabilities_ConfirmsSupportedCapability(t *testing.T) {
	dDir := t.TempDir()
	vol := "vol-1"
	if err := os.Mkdir(filepath.Join(dDir, vol), 0o750); err != nil {
		t.Fatalf("setting up fake volume dir: %v", err)
	}
	d := NewDriver(name, version, nil, nodeID, dDir, nil)
	req := &csi.ValidateVolumeCapabilitiesRequest{
		VolumeId:           vol,
		VolumeCapabilities: []*csi.VolumeCapability{mountCapability()},
	}
	res, err := d.ValidateVolumeCapabilities(t.Context(), req)
	if err != nil {
		t.Fatalf("ValidateVolumeCapabilities(%+v) returned an error: %v", req, err)
	}
	if res.Confirmed == nil {
		t.Fatalf("Confirmed is nil, want it set for a supported capability")
	}
	if len(res.Confirmed.VolumeCapabilities) != 1 {
		t.Fatalf("Confirmed.VolumeCapabilities has %d entreis, want 1", len(res.Confirmed.VolumeCapabilities))
	}
}

func TestValidateVolumeCapabilities_RejectsUnsupportedAccessMode(t *testing.T) {
	dDir := t.TempDir()
	vol := "vol-1"
	if err := os.Mkdir(filepath.Join(dDir, vol), 0o750); err != nil {
		t.Fatalf("setting up fake dir: %v", err)
	}
	d := NewDriver(name, version, nil, nodeID, dDir, nil)

	req := &csi.ValidateVolumeCapabilitiesRequest{
		VolumeId: vol,
		VolumeCapabilities: []*csi.VolumeCapability{
			{
				AccessType: &csi.VolumeCapability_Mount{Mount: &csi.VolumeCapability_MountVolume{}},
				AccessMode: &csi.VolumeCapability_AccessMode{
					Mode: csi.VolumeCapability_AccessMode_MULTI_NODE_MULTI_WRITER,
				},
			},
		},
	}
	res, err := d.ValidateVolumeCapabilities(t.Context(), req)
	if err != nil {
		t.Fatalf("ValidateVolumeCapabilities(%+v) returned an error :%v", req, err)
	}
	if res.Confirmed != nil {
		t.Fatalf("Confirmed is set, want nil for unsupported access mode")
	}
	if res.Message == "" {
		t.Error("Message is empty, want explanation")
	}
}
