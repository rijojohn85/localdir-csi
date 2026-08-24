//go:build integration

package integration

import (
	"context"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const kindNodeContainer = "csi-dev-control-plane"

func TestNodePublishVolume_ViaPod(t *testing.T) {
	clientset, restConfig := requireCluster(t)
	ctx := t.Context()
	pvcs := clientset.CoreV1().PersistentVolumeClaims("default")
	pods := clientset.CoreV1().Pods("default")

	_, err := pvcs.Create(ctx, demoPVC("it-mount-claim"), metav1.CreateOptions{})
	require.NoError(t, err)

	_, err = pods.Create(ctx, demoPod("it-mount-pod", "it-mount-claim"), metav1.CreateOptions{})
	require.NoError(t, err)
	t.Cleanup(func() {
		bg := context.Background()
		pods.Delete(bg, "it-mount-pod", metav1.DeleteOptions{})
		pvcs.Delete(bg, "it-mount-claim", metav1.DeleteOptions{})
	})

	waitFor(t, 60*time.Second, "it-mount-pod to be come running", func(ctx context.Context) (done bool, err error) {
		pod, err := pods.Get(ctx, "it-mount-pod", metav1.GetOptions{})
		if err != nil {
			return false, err
		}
		return pod.Status.Phase == corev1.PodRunning, nil
	})

	execInPod(ctx, t, restConfig, clientset, "default", "it-mount-pod", "app", []string{"sh", "-c", "echo integration-test > /data/hello.txt"})

	fromPod := execInPod(ctx, t, restConfig, clientset, "default", "it-mount-pod", "app", []string{"cat", "/data/hello.txt"})

	require.Equal(t, "integration-test", strings.TrimSpace(fromPod))

	pvc, err := pvcs.Get(ctx, "it-mount-claim", metav1.GetOptions{})
	require.NoError(t, err)
	nodePath := "/var/lib/localdir-csi/data/" + pvc.Spec.VolumeName + "/hello.txt"
	out, err := exec.Command("docker", "exec", kindNodeContainer, "cat", nodePath).Output()
	require.NoError(t, err)
	require.Equal(t, "integration-test", strings.TrimSpace(string(out)))
}
