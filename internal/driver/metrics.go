package driver

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

var rpcRequestsTotal = prometheus.NewCounterVec(
	prometheus.CounterOpts{
		Subsystem: "localdir_csi",
		Name:      "rpc_requests_total",
		Help:      "Total number of RPCs handled, by method and result code.",
	},
	[]string{"method", "code"},
)

var rpcDurationSeconds = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Subsystem: "localdir_csi",
		Name:      "rpc_duration_seconds",
		Help:      "RPC latency in seconds, by method.",
		Buckets:   []float64{.005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10},
	},
	[]string{"method"},
)

func init() {
	prometheus.MustRegister(rpcRequestsTotal, rpcDurationSeconds)
}

func MetricsInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	start := time.Now()
	resp, err := handler(ctx, req)
	duration := time.Since(start).Seconds()

	rpcRequestsTotal.WithLabelValues(info.FullMethod, status.Code(err).String()).Inc()
	rpcDurationSeconds.WithLabelValues(info.FullMethod).Observe(duration)

	return resp, err
}
