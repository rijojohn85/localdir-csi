//go:build integration

package integration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

func controllerPodName(t *testing.T, clientset *kubernetes.Clientset) string {
	t.Helper()
	pods, err := clientset.CoreV1().Pods("default").List(t.Context(), metav1.ListOptions{
		LabelSelector: "app=localdir-csi-controller",
	})
	require.NoError(t, err)
	require.Greater(t, len(pods.Items), 0)
	return pods.Items[0].Name
}

func TestCreateSnapshot_IdempotentRetry(t *testing.T) {
	clientset, restConfig := requireCluster(t)
	ctx := t.Context()
	podName := controllerPodName(t, clientset)
	grpcurl := func(ctx context.Context, data, method string) string {
		return execInPod(ctx, t, restConfig, clientset, "default", podName, "localdir-csi", []string{
			"/tmp/grpcurl", "-plaintext", "-d", data,
			"unix:///csi/csi.sock", "csi.v1.Controller/" + method,
		})
	}
	t.Cleanup(func() {
		bg := context.Background()
		grpcurl(bg, `{"snapshot_id":"it-snap-demo"}`, "DeleteSnapshot")
		grpcurl(bg, `{"volume_id":"it-snap-source"}`, "DeleteVolume")
	})

	grpcurl(ctx, `{
        "name": "it-snap-source",
        "capacity_range": {"required_bytes": 1048576},
        "volume_capabilities": [{"mount": {}, "access_mode": {"mode": "SINGLE_NODE_WRITER"}}]
    }`, "CreateVolume")

	execInPod(ctx, t, restConfig, clientset, "default", podName, "localdir-csi",
		[]string{"sh", "-c", "echo real data > /data/it-snap-source/hello.txt"})

	first := grpcurl(ctx, `{
        "source_volume_id": "it-snap-source",
        "name": "it-snap-demo"
    }`, "CreateSnapshot")

	second := grpcurl(ctx, `{
        "source_volume_id": "it-snap-source",
        "name": "it-snap-demo"
    }`, "CreateSnapshot")

	if first != second {
		t.Errorf("CreateSnapshot retry returned a different response:\nfirst:  %s\nsecond: %s", first, second)
	}
}
