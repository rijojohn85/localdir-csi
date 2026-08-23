package driver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
)

var (
	snapshot = "snap-1"
	vol      = "vol-1"
)

func TestControllerGetCapabilitie(t *testing.T) {
	d := newTestDriver(t, "", nil)
	res, err := d.ControllerGetCapabilities(
		t.Context(),
		&csi.ControllerGetCapabilitiesRequest{},
	)
	if err != nil {
		t.Fatalf("ControllerGetCapabilities returned an error:%v", err)
	}
	if len(res.Capabilities) != 2 {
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
	cases := []validationCase[*csi.CreateVolumeRequest]{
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
	runValidation(t, cases, newTestDriverInTempDir,
		func(t *testing.T, d *Driver, req *csi.CreateVolumeRequest) error {
			_, err := d.CreateVolume(t.Context(), req)
			return err
		},
	)
}

func TestCreateVolume_CreatesVolume(t *testing.T) {
	dDir := t.TempDir()
	d := newTestDriver(t, dDir, nil)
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
	d := newTestDriver(t, dataDir, nil)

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
	d := newTestDriver(t, dataDir, nil)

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
	requireStatusCode(t, err, codes.AlreadyExists, second)
}

func TestDeleteVolume_Validation(t *testing.T) {
	d := newTestDriverInTempDir(t)
	_, err := d.DeleteVolume(t.Context(), &csi.DeleteVolumeRequest{})
	requireStatusCode(t, err, codes.InvalidArgument, &csi.DeleteVolumeRequest{})
}

func TestDeleteVolume_RemovesVolume(t *testing.T) {
	dDir := t.TempDir()
	makeVolumeDir(t, dDir, vol)
	d := newTestDriver(t, dDir, nil)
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
	d := newTestDriverInTempDir(t)

	req := &csi.DeleteVolumeRequest{VolumeId: "does-not-exist"}

	if _, err := d.DeleteVolume(t.Context(), req); err != nil {
		t.Fatalf("DeleteVolume() for an already-gone volume returned an error: %v", err)
	}
}

func TestControllerPublishVolume_Validation(t *testing.T) {
	cases := []validationCase[*csi.ControllerPublishVolumeRequest]{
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
	runValidation(t, cases, newTestDriverInTempDir,
		func(t *testing.T, d *Driver, req *csi.ControllerPublishVolumeRequest) error {
			_, err := d.ControllerPublishVolume(t.Context(), req)
			return err
		},
	)
}

func TestControllerPublishVolume_VolumeNotFound(t *testing.T) {
	d := newTestDriverInTempDir(t)
	req := &csi.ControllerPublishVolumeRequest{
		VolumeId:         "does-not-exist",
		NodeId:           nodeID,
		VolumeCapability: mountCapability(),
	}
	_, err := d.ControllerPublishVolume(t.Context(), req)
	requireStatusCode(t, err, codes.NotFound, req)
}

func TestControllerPublishVolume_Succeeds(t *testing.T) {
	dataDir := t.TempDir()
	makeVolumeDir(t, dataDir, "vol-1")
	d := newTestDriver(t, dataDir, nil)

	req := &csi.ControllerPublishVolumeRequest{
		VolumeId:         "vol-1",
		NodeId:           nodeID,
		VolumeCapability: mountCapability(),
	}

	if _, err := d.ControllerPublishVolume(t.Context(), req); err != nil {
		t.Fatalf("ControllerPublishVolume() returned an error: %v", err)
	}
}

func TestControllerPublishVolume_Idempotent(t *testing.T) {
	dataDir := t.TempDir()
	makeVolumeDir(t, dataDir, "vol-1")
	d := newTestDriver(t, dataDir, nil)

	req := &csi.ControllerPublishVolumeRequest{
		VolumeId:         "vol-1",
		NodeId:           nodeID,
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
	d := newTestDriverInTempDir(t)

	_, err := d.ControllerUnpublishVolume(t.Context(), &csi.ControllerUnpublishVolumeRequest{})
	requireStatusCode(t, err, codes.InvalidArgument, &csi.ControllerUnpublishVolumeRequest{})
}

func TestControllerUnpublishVolume_Succeeds(t *testing.T) {
	d := newTestDriverInTempDir(t)

	req := &csi.ControllerUnpublishVolumeRequest{
		VolumeId: "vol-1",
		NodeId:   nodeID,
	}

	if _, err := d.ControllerUnpublishVolume(t.Context(), req); err != nil {
		t.Fatalf("ControllerUnpublishVolume() returned an error: %v", err)
	}
}

func TestControllerUnpublishVolume_NodeIDIsOptional(t *testing.T) {
	d := newTestDriverInTempDir(t)

	req := &csi.ControllerUnpublishVolumeRequest{
		VolumeId: "vol-1",
	}

	if _, err := d.ControllerUnpublishVolume(t.Context(), req); err != nil {
		t.Fatalf("ControllerUnpublishVolume() with no node_id returned an error: %v", err)
	}
}

func TestControllerUnpublishVolume_Idempotent(t *testing.T) {
	d := newTestDriverInTempDir(t)

	req := &csi.ControllerUnpublishVolumeRequest{
		VolumeId: "already-unpublished",
		NodeId:   nodeID,
	}

	if _, err := d.ControllerUnpublishVolume(t.Context(), req); err != nil {
		t.Fatalf("ControllerUnpublishVolume() for an already-unpublished volume returned an error: %v", err)
	}
}

func TestValidateVolumeCapabilities_Validation(t *testing.T) {
	cases := []validationCase[*csi.ValidateVolumeCapabilitiesRequest]{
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
	runValidation(t, cases, newTestDriverInTempDir,
		func(t *testing.T, d *Driver, req *csi.ValidateVolumeCapabilitiesRequest) error {
			_, err := d.ValidateVolumeCapabilities(t.Context(), req)
			return err
		},
	)
}

func TestValidateVolumeCapabilities_VolumeNotFound(t *testing.T) {
	d := newTestDriverInTempDir(t)
	req := &csi.ValidateVolumeCapabilitiesRequest{
		VolumeId:           "does-not-exist",
		VolumeCapabilities: []*csi.VolumeCapability{mountCapability()},
	}
	_, err := d.ValidateVolumeCapabilities(t.Context(), req)
	requireStatusCode(t, err, codes.NotFound, req)
}

func TestValidateVolumeCapabilities_ConfirmsSupportedCapability(t *testing.T) {
	dDir := t.TempDir()
	makeVolumeDir(t, dDir, vol)
	d := newTestDriver(t, dDir, nil)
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
	makeVolumeDir(t, dDir, vol)
	d := newTestDriver(t, dDir, nil)

	req := &csi.ValidateVolumeCapabilitiesRequest{
		VolumeId: vol,
		VolumeCapabilities: []*csi.VolumeCapability{
			mountCapabilityWithMode(csi.VolumeCapability_AccessMode_MULTI_NODE_MULTI_WRITER),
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

func TestCreateSnapshot_Validation(t *testing.T) {
	cases := []validationCase[*csi.CreateSnapshotRequest]{
		{
			name: "missing source volume id",
			req: &csi.CreateSnapshotRequest{
				Name: snapshot,
			},
		},
		{
			name: "missing name",
			req: &csi.CreateSnapshotRequest{
				SourceVolumeId: vol,
			},
		},
	}
	runValidation(t, cases, newTestDriverInTempDir,
		func(t *testing.T, d *Driver, req *csi.CreateSnapshotRequest) error {
			_, err := d.CreateSnapshot(t.Context(), req)
			return err
		},
	)
}

func TestCreateSnapshot_SourceVolumeNotFound(t *testing.T) {
	d := newTestDriverInTempDir(t)

	req := &csi.CreateSnapshotRequest{
		SourceVolumeId: "does-not-exist",
		Name:           snapshot,
	}
	_, err := d.CreateSnapshot(t.Context(), req)
	requireStatusCode(t, err, codes.NotFound, req)
}

func TestCreateSnapshot_CreatesTheSnapshot(t *testing.T) {
	dDir := t.TempDir()
	makeVolumeDir(t, dDir, vol)
	fileText := "hello from vol-1"
	if err := os.WriteFile(filepath.Join(dDir, vol, "hello.txt"), []byte(fileText), 0o640); err != nil {
		t.Fatalf("writing fake file data :%v", err)
	}
	d := newTestDriver(t, dDir, nil)
	req := &csi.CreateSnapshotRequest{
		SourceVolumeId: vol,
		Name:           snapshot,
	}
	res, err := d.CreateSnapshot(t.Context(), req)
	require.NoError(t, err, "error creating snapshot")
	snap := res.GetSnapshot()
	require.NotNil(t, snap)
	assert.Equal(t, snapshot, snap.GetSnapshotId())
	assert.Equal(t, vol, snap.GetSourceVolumeId())
	assert.True(t, snap.GetReadyToUse())
	assert.Equal(t, snap.GetSizeBytes(), int64(len(fileText)))
	assert.False(t, snap.GetCreationTime().AsTime().IsZero())

	got, err := os.ReadFile(filepath.Join(dDir, "snapshots", snapshot, "hello.txt"))
	require.NoError(t, err, "error reading snapshot file")
	assert.Equal(t, fileText, string(got))
}

func TestCreateSnapshot_Idempotent(t *testing.T) {
	dataDir := t.TempDir()
	makeVolumeDir(t, dataDir, vol)
	if err := os.WriteFile(filepath.Join(dataDir, vol, "hello.txt"), []byte("hello"), 0o640); err != nil {
		t.Fatalf("writing fake volume data: %v", err)
	}
	d := newTestDriver(t, dataDir, nil)
	req := &csi.CreateSnapshotRequest{
		SourceVolumeId: vol,
		Name:           snapshot,
	}
	first, err := d.CreateSnapshot(t.Context(), req)
	require.NoError(t, err)

	second, err := d.CreateSnapshot(t.Context(), req)
	require.NoError(t, err)

	require.Equal(t, second.GetSnapshot().GetSnapshotId(), first.GetSnapshot().GetSnapshotId())

	require.Equal(t, second.GetSnapshot().GetSourceVolumeId(), vol)
}

func TestCreateSnapshot_RejectsSourceVolumeMismatch(t *testing.T) {
	dataDir := t.TempDir()
	makeVolumeDir(t, dataDir, vol)
	makeVolumeDir(t, dataDir, "vol-2")
	d := newTestDriver(t, dataDir, nil)

	first := &csi.CreateSnapshotRequest{
		SourceVolumeId: vol,
		Name:           snapshot,
	}
	_, err := d.CreateSnapshot(t.Context(), first)
	require.NoError(t, err)

	second := &csi.CreateSnapshotRequest{
		SourceVolumeId: "vol-2",
		Name:           snapshot,
	}
	_, err = d.CreateSnapshot(t.Context(), second)
	requireStatusCode(t, err, codes.AlreadyExists, second)
}

func TestDeleteSnapshot_Validation(t *testing.T) {
	d := newTestDriverInTempDir(t)
	_, err := d.DeleteSnapshot(t.Context(), &csi.DeleteSnapshotRequest{})
	requireStatusCode(t, err, codes.InvalidArgument, &csi.DeleteSnapshotRequest{})
}

func TestDeleteSnapshot_RemovesTheSnapshot(t *testing.T) {
	dataDir := t.TempDir()
	makeVolumeDir(t, dataDir, vol)
	d := newTestDriver(t, dataDir, nil)
	createReq := &csi.CreateSnapshotRequest{
		SourceVolumeId: vol,
		Name:           snapshot,
	}
	_, err := d.CreateSnapshot(t.Context(), createReq)
	require.NoError(t, err)

	deleteReq := &csi.DeleteSnapshotRequest{SnapshotId: snapshot}
	_, err = d.DeleteSnapshot(t.Context(), deleteReq)
	require.NoError(t, err)

	if _, err := os.Stat(filepath.Join(dataDir, "snapshots", snapshot)); !os.IsNotExist(err) {
		t.Errorf("snapshot dir still exists after deletesnapshot")
	}
	if _, err := os.Stat(filepath.Join(dataDir, ".csi-meta", "snapshots", snapshot+".json")); !os.IsNotExist(err) {
		t.Errorf("snapshot metadata still exists after deletesnapshot")
	}
}

func TestDeleteSnapshot_Idempotent(t *testing.T) {
	d := newTestDriverInTempDir(t)

	req := &csi.DeleteSnapshotRequest{SnapshotId: "does-not-exist"}

	if _, err := d.DeleteSnapshot(t.Context(), req); err != nil {
		t.Fatalf("DeleteSnapshot() for an already-gone snapshot returned an error: %v", err)
	}
}

func TestControllerGetCapabilities_AdvertisesCreateDeleteSnapshot(t *testing.T) {
	d := newTestDriver(t, dataDir, nil)

	resp, err := d.ControllerGetCapabilities(t.Context(), &csi.ControllerGetCapabilitiesRequest{})
	if err != nil {
		t.Fatalf("ControllerGetCapabilities returned an error: %v", err)
	}

	var found bool
	for _, c := range resp.Capabilities {
		if rpc := c.GetRpc(); rpc != nil && rpc.Type == csi.ControllerServiceCapability_RPC_CREATE_DELETE_SNAPSHOT {
			found = true
		}
	}
	if !found {
		t.Error("CREATE_DELETE_SNAPSHOT not found among advertised capabilities")
	}
}
