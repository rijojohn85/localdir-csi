//go:build integration

package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

func requireCluster(t *testing.T) (*kubernetes.Clientset, *rest.Config) {
	t.Helper()

	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	restConfig, err := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		loadingRules,
		&clientcmd.ConfigOverrides{},
	).ClientConfig()
	if err != nil {
		t.Skipf("no useable kubeconfig (%v) - run agaisnt a real kind cluster with driver deployed", err)
	}
	clientset, err := kubernetes.NewForConfig(restConfig)
	require.NoError(t, err)

	_, err = clientset.Discovery().ServerVersion()
	require.NoError(t, err)
	return clientset, restConfig
}

func waitFor(t *testing.T, timeout time.Duration, what string, condition wait.ConditionWithContextFunc) {
	t.Helper()
	if err := wait.PollUntilContextTimeout(t.Context(), 500*time.Millisecond, timeout, true, condition); err != nil {
		t.Fatalf("timedout waiting for %s: %v", what, err)
	}
}
