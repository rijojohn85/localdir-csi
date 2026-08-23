package driver

import (
	"context"
	"time"

	"google.golang.org/grpc"
	"k8s.io/klog/v2"
)

func LoggingInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	duration := time.Since(start)
	if err != nil {
		klog.ErrorS(err, "RPC failed", "method", info.FullMethod, "duration", duration)
		return resp, err
	}
	klog.InfoS("RPC succeeded", "method", info.FullMethod, "duration", duration)
	return resp, nil
}
