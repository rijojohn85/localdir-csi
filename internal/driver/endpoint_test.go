package driver

import (
	"testing"
)

func TestSocketPathFromEndpoint(t *testing.T) {
	tests := []struct {
		name     string
		endpoint string
		want     string
		wantErr  bool
	}{
		{
			name: "absolute path, three slashes", endpoint: "unix:///csi/csi.sock",
			want: "/csi/csi.sock",
		},
		{
			name:     "relative path,one colon, no slashes",
			endpoint: "unix:./csi/csi.sock",
			want:     "./csi/csi.sock",
		},
		{
			name:     "wrong scheme is rejected",
			endpoint: "tcp://localhost:8000",
			wantErr:  true,
		},
		{
			name:     "missing scheme is rejected",
			endpoint: "/csi/csi.sock",
			wantErr:  true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SocketPathFromEndpoint(tt.endpoint)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("SocketPathFromEndpoint(%q)=%q,want an error", tt.endpoint, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("SocketPathFromEndpoint(%q) returned an error:%v", tt.endpoint, err)
			}
			if got != tt.want {
				t.Errorf("SocketPathFromEndpoint(%q)=%q, want %q", tt.endpoint, got, tt.want)
			}
		})
	}
}
