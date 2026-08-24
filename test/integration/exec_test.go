//go:build integration

package integration

import (
	"bytes"
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/remotecommand"
)

// execInPod takes an explicit ctx rather than always using t.Context()
// internally — t.Context() is canceled just before Cleanup-registered
// functions run, so a cleanup that calls this via t.Context() would
// always fail with "operation was canceled". Callers inside the test
// body can pass t.Context(); callers inside t.Cleanup must pass
// context.Background() instead.
func execInPod(ctx context.Context, t *testing.T, restConfig *rest.Config, clientset *kubernetes.Clientset, ns, podName, container string, command []string) string {
	t.Helper()
	req := clientset.CoreV1().RESTClient().Post().
		Resource("pods").
		Namespace(ns).Name(podName).SubResource("exec")
	req.VersionedParams(&corev1.PodExecOptions{
		Container: container,
		Command:   command,
		Stdout:    true,
		Stderr:    true,
	}, scheme.ParameterCodec)

	executor, err := remotecommand.NewSPDYExecutor(restConfig, "POST", req.URL())
	require.NoError(t, err)

	var stdout, stderr bytes.Buffer

	err = executor.StreamWithContext(ctx, remotecommand.StreamOptions{
		Stdout: &stdout,
		Stderr: &stderr,
	})
	require.NoError(t, err)

	return stdout.String() + stderr.String()
}
