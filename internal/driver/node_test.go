package driver

import (
	"testing"

	"github.com/container-storage-interface/spec/lib/go/csi"
)

func TestNodeGetInfo(t *testing.T) {
	d := NewDriver(name, version, nil, nodeID)
	resp, err := d.NodeGetInfo(t.Context(), &csi.NodeGetInfoRequest{})
	if err != nil {
		t.Fatalf("NodeGetInfo returned an error:%v", err)
	}
	if resp.NodeId != nodeID {
		t.Errorf("got %s, want %s", resp.NodeId, nodeID)
	}
}

func TestNodeGetCapabilities(t *testing.T) {
	d := NewDriver(name, version, nil, nodeID)
	resp, err := d.NodeGetCapabilities(t.Context(), &csi.NodeGetCapabilitiesRequest{})
	if err != nil {
		t.Fatalf("NodeGetCapabilities returned an error :%v", err)
	}
	if len(resp.Capabilities) != 0 {
		t.Errorf("got %d Capabilities, want 0", len(resp.Capabilities))
	}
}
