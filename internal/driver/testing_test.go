package driver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// newTestDriver builds a Driver wired to the package test constants.
// Pass "" for dataDir when the test does not need one, and nil for mount
// when the call path never reaches the mounter.
func newTestDriver(t *testing.T, dataDir string, mount Mounter) *Driver {
	t.Helper()
	return NewDriver(name, version, nil, nodeID, dataDir, mount)
}

// newTestDriverInTempDir is the common case: a fresh temp dataDir and no
// mounter. Each call gets its own t.TempDir(), so tests are isolated.
func newTestDriverInTempDir(t *testing.T) *Driver {
	t.Helper()
	return newTestDriver(t, t.TempDir(), nil)
}

// makeVolumeDir creates a fake volume directory named volName inside
// dataDir and returns its path. Fails the test if the mkdir fails.
func makeVolumeDir(t *testing.T, dataDir, volName string) string {
	t.Helper()
	p := filepath.Join(dataDir, volName)
	if err := os.Mkdir(p, 0o750); err != nil {
		t.Fatalf("creating fake volume dir %q: %v", p, err)
	}
	return p
}

// requireStatusCode asserts that err carries the given gRPC code. req is
// included in the failure message for debugging.
func requireStatusCode(t *testing.T, err error, want codes.Code, req any) {
	t.Helper()
	if got := status.Code(err); got != want {
		t.Fatalf("code = %v, want %v (req=%+v)", got, want, req)
	}
}

// mountCapabilityWithMode returns a mount VolumeCapability using the
// given access mode. mountCapability() is the common SINGLE_NODE_WRITER
// case; tests that need a different mode call this directly.
func mountCapabilityWithMode(mode csi.VolumeCapability_AccessMode_Mode) *csi.VolumeCapability {
	return &csi.VolumeCapability{
		AccessType: &csi.VolumeCapability_Mount{
			Mount: &csi.VolumeCapability_MountVolume{},
		},
		AccessMode: &csi.VolumeCapability_AccessMode{Mode: mode},
	}
}

// mountCapability returns the default mount capability used across the
// controller and node tests.
func mountCapability() *csi.VolumeCapability {
	return mountCapabilityWithMode(csi.VolumeCapability_AccessMode_SINGLE_NODE_WRITER)
}

// validationCase is one row of a table-driven validation test: a request
// that should be rejected with codes.InvalidArgument.
type validationCase[T any] struct {
	name string
	req  T
}

// runValidation runs a table of validation cases against call. For each
// case it builds a fresh driver via newDriver, invokes call, and asserts
// the error is InvalidArgument. newDriver is called inside the subtest,
// so per-test temp dirs and contexts stay scoped to that subtest.
func runValidation[T any](
	t *testing.T,
	cases []validationCase[T],
	newDriver func(t *testing.T) *Driver,
	call func(t *testing.T, d *Driver, req T) error,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := newDriver(t)
			err := call(t, d, tc.req)
			requireStatusCode(t, err, codes.InvalidArgument, tc.req)
		})
	}
}
