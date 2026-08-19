package driver

import (
	"os"
	"path/filepath"
)

// LocalDirHealthChecker checks that a given directory exists and is
// writable, by actually writing a small file to it and reading it back.
// It's the "real" implementation of HealthChecker that main.go will use
// — the fakeHealthChecker in identity_test.go exists purely for tests.
type LocalDirHealthChecker struct {
	Root string
}

func (h *LocalDirHealthChecker) Healthy() bool {
	probe := filepath.Join(h.Root, ".health-probe")
	if err := os.WriteFile(probe, []byte("ok"), 0o600); err != nil {
		return false
	}
	defer os.Remove(probe)
	_, err := os.ReadFile(probe)
	return err == nil
}

var _ HealthChecker = (*LocalDirHealthChecker)(nil)
