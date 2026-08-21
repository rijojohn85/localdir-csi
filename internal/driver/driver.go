// Package driver implements the driver struct for csi plugin
package driver

import (
	"github.com/container-storage-interface/spec/lib/go/csi"
)

// HealthChecker describes anything that can report whether the driver's
// backend is usable right now. Identity's Probe method depends on this
// interface — not on any specific way of checking health — so that a
// real filesystem check and a test fake are equally valid things to hand
// it. This is the whole idea behind Dependency Inversion: Driver names
// what it needs, not how that need gets satisfied.
type HealthChecker interface {
	Healthy() bool
}

// Mounter describes the three mount operations Driver actually performs.
// A real *mount-utils mounter satisfies this automatically; tests
// hand it a fake which never touches a real filesystem
type Mounter interface {
	Mount(source, target, fsType string, options []string) error
	Unmount(target string) error
	IsMountPoint(target string) (bool, error)
}

// Driver holds everything our CSI driver needs to answer gRPC calls.
type Driver struct {
	// Embedding UnimplementedIdentityServer is what the csi package
	// requires from every IdentityServer implementation: it supplies stub
	// versions of every method the interface currently requires (each
	// returning a gRPC "not implemented" error), plus the unexported
	// mustEmbedUnimplementedIdentityServer() method that IdentityServer
	// requires and that can only be satisfied by embedding.
	csi.UnimplementedIdentityServer
	csi.UnimplementedNodeServer
	csi.UnimplementedControllerServer

	name    string
	version string
	health  HealthChecker
	nodeID  string
	dataDir string
	mount   Mounter
}

// NewDriver builds a Driver. health can be nil — we guard against that in
// Probe — which is useful for tests that don't care about health checks,
// but main.go always passes a real implementation.
func NewDriver(name, version string, health HealthChecker, nodeID string, dataDir string, mount Mounter) *Driver {
	return &Driver{
		name:    name,
		version: version,
		health:  health,
		nodeID:  nodeID,
		dataDir: dataDir,
		mount:   mount,
	}
}

// Compile-time check: this line does nothing at runtime. It exists purely
// so that if you ever change Driver in a way that breaks the
// IdentityServer interface, the build fails immediately with a clear
// error — instead of failing later, mysteriously, when gRPC tries to
// register your service.
var (
	_ csi.IdentityServer   = (*Driver)(nil)
	_ csi.NodeServer       = (*Driver)(nil)
	_ csi.ControllerServer = (*Driver)(nil)
)
