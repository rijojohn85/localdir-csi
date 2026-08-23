package driver

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"k8s.io/klog/v2"
	"k8s.io/klog/v2/textlogger"
)

func TestLoggingInterceptor_LogsSuccess(t *testing.T) {
	var buf bytes.Buffer
	logger := textlogger.NewLogger(textlogger.NewConfig(textlogger.Output(&buf)))
	klog.SetLogger(logger)
	t.Cleanup(klog.ClearLogger)

	handler := func(ctx context.Context, req any) (any, error) {
		return "ok", nil
	}
	info := &grpc.UnaryServerInfo{FullMethod: "/csi/v1.Controller/CreateVolume"}
	_, err := LoggingInterceptor(t.Context(), nil, info, handler)
	require.NoError(t, err)
	got := buf.String()
	require.Contains(t, got, "RPC succeeded")
	require.Contains(t, got, "/csi/v1.Controller/CreateVolume")
}

func TestLoggingInterceptor_LogsFailure(t *testing.T) {
	var buf bytes.Buffer
	logger := textlogger.NewLogger(textlogger.NewConfig(textlogger.Output(&buf)))
	klog.SetLogger(logger)
	t.Cleanup(klog.ClearLogger)

	wantErr := errors.New("volume not found")
	handler := func(ctx context.Context, req any) (any, error) {
		return nil, wantErr
	}
	info := &grpc.UnaryServerInfo{FullMethod: "/csi.v1.Controller/DeleteVolume"}
	_, err := LoggingInterceptor(t.Context(), nil, info, handler)
	require.ErrorIs(t, err, wantErr)

	got := buf.String()
	require.Contains(t, got, "RPC failed")
	require.Contains(t, got, "volume not found")
}
