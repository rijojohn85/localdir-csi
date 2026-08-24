//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestCreateVolume_ViaPVC(t *testing.T) {
	clientset, _ := requireCluster(t)
	ctx := t.Context()
	pvcs := clientset.CoreV1().PersistentVolumeClaims("default")

	_, err := pvcs.Create(ctx, demoPVC("it-demo-claim"), metav1.CreateOptions{})
	require.NoError(t, err)
	t.Cleanup(func() {
		// t.Context() is already canceled by the time Cleanup runs, so
		// deleting with ctx here would silently no-op — use a fresh
		// context instead.
		pvcs.Delete(context.Background(), "it-demo-claim", metav1.DeleteOptions{})
	})
	var bound *corev1.PersistentVolumeClaim

	waitFor(t, 30*time.Second, "PVC it-demo-claim to bind", func(ctx context.Context) (done bool, err error) {
		pvc, err := pvcs.Get(ctx, "it-demo-claim", metav1.GetOptions{})
		if err != nil {
			return false, err
		}
		if pvc.Status.Phase == corev1.ClaimBound {
			bound = pvc
			return true, nil
		}
		return false, nil
	})
	require.NotEmpty(t, bound.Spec.VolumeName)

	pv, err := clientset.CoreV1().PersistentVolumes().Get(ctx, bound.Spec.VolumeName, metav1.GetOptions{})
	require.NoError(t, err)
	require.Equal(t, corev1.VolumeBound, pv.Status.Phase)
}
