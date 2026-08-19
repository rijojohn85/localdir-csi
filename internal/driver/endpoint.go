package driver

import (
	"fmt"
	"net/url"
)

// SocketPathFromEndpoint extracts a filesystem path
// from a "unix:" endpoint URI. This is delibreately
// the same parsing rule grpc-go's own unix
// resolver uses internally - url.Path for a
// "unix://" form with the double slash("unix://abs/path"),
// falling back to url.Opaque for the single colon form
// without one ("unix:relative/path")- so a value that
// behaves correctly as a grpcurl target also behaves correctly here
func SocketPathFromEndpoint(endpoint string) (string, error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("parsing endpoint %q: %w", endpoint, err)
	}
	if u.Scheme != "unix" {
		return "", fmt.Errorf("endpoint %q has scheme %q, want \"unix\"", endpoint, u.Scheme)
	}
	path := u.Path
	if path == "" {
		path = u.Opaque
	}
	if path == "" {
		return "", fmt.Errorf("endpoint %q has no socket path", endpoint)
	}
	return path, nil
}
