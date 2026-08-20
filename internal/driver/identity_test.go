package driver

import (
	"reflect"
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
)

const (
	name    = "localdir.csi.rijojohn.xyz"
	version = "0.1.0"
	nodeID  = "test-node"
	dataDir = ""
)

var capabilities = []*csi.PluginCapability{
	{
		Type: &csi.PluginCapability_Service_{
			Service: &csi.PluginCapability_Service{
				Type: csi.PluginCapability_Service_CONTROLLER_SERVICE,
			},
		},
	},
}

func TestGetPluginInfo(t *testing.T) {
	d := NewDriver(name, version, nil, nodeID, dataDir, nil)
	resp, err := d.GetPluginInfo(t.Context(), &csi.GetPluginInfoRequest{})
	if err != nil {
		t.Fatalf("GetPluginInfo returned an error: %v", err)
	}
	if resp.Name != name {
		t.Errorf("Name=%q, want=%q", resp.Name, name)
	}
	if resp.VendorVersion != version {
		t.Errorf("VendorVersion=%q, want=%q", resp.VendorVersion, version)
	}
}

func TestGetPluginCapabilities(t *testing.T) {
	d := NewDriver(name, version, nil, nodeID, dataDir, nil)

	resp, err := d.GetPluginCapabilities(t.Context(), &csi.GetPluginCapabilitiesRequest{})
	if err != nil {
		t.Fatalf("GetPluginCapabilities returned an err: %v", err)
	}
	if len(resp.Capabilities) != len(capabilities) {
		t.Fatalf("got %d Capabilities, want %d", len(resp.Capabilities), len(capabilities))
	}
	for _, cap := range capabilities {
		if !checkCapabilityExistence(cap, resp.Capabilities) {
			t.Errorf("Expected Capability %+v not found in response", cap)
		}
	}
}

func checkCapabilityExistence(reqCapabilities *csi.PluginCapability, capabilities []*csi.PluginCapability) bool {
	for _, cap := range capabilities {
		if reflect.DeepEqual(cap, reqCapabilities) {
			return true
		}
	}
	return false
}

type fakeHealthChecker struct {
	healthy bool
}

func (f *fakeHealthChecker) Healthy() bool {
	return f.healthy
}

func TestProbe(t *testing.T) {
	tests := []struct {
		name    string
		healthy bool
		want    bool
	}{
		{name: "backend is healthy", healthy: true, want: true},
		{name: "backend is unhealthy", healthy: false, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(innerT *testing.T) {
			d := NewDriver(name, version, &fakeHealthChecker{healthy: tt.healthy}, nodeID, dataDir, nil)

			resp, err := d.Probe(innerT.Context(), &csi.ProbeRequest{})
			if err != nil {
				innerT.Fatalf("Probe returned an error: %v", err)
			}
			if resp.GetReady().GetValue() != tt.want {
				innerT.Errorf("Ready =%v, want %v", resp.GetReady().GetValue(), tt.want)
			}
		})
	}
}
