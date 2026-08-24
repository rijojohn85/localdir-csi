package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/container-storage-interface/spec/lib/go/csi"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/rijojohn85/localdir-csi/internal/driver"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"k8s.io/klog/v2"
	mount "k8s.io/mount-utils"
)

const (
	driverName    = "localdir.csi.rijojohn.xyz"
	driverVersion = "0.1.0"
)

func main() {
	endpoint := flag.String("endpoint", "unix:///csi/csi.sock", "gRPC endpoint the driver listens on as a unix:// URI")
	dataDir := flag.String("data-dir", "/data", "directory the health check reads and writes to confirm local storage is usable")
	flag.Parse()
	socketPath, err := driver.SocketPathFromEndpoint(*endpoint)
	if err != nil {
		log.Fatalf("invalid endpoint %v", err)
	}

	nodeID := os.Getenv("NODE_NAME")
	if nodeID == "" {
		hostname, err := os.Hostname()
		if err != nil {
			log.Fatalf("NODE_NAME not set and failed to read hostname as fallback")
		}
		nodeID = hostname
	}
	// If a socket file from a previous run is still sitting there, remove
	// it. Without this, trying to listen on the same path a second time
	// fails with "address already in use" — a file on disk, not an
	// actual network port, but Go's net package still treats it that way.
	if err := os.Remove(socketPath); err != nil && !os.IsNotExist(err) {
		log.Fatalf("failed to remove existing socket:%v", err)
	}
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		log.Fatalf("failed to listen on %s: %v", socketPath, err)
	}
	d := driver.NewDriver(
		driverName,
		driverVersion,
		&driver.LocalDirHealthChecker{Root: *dataDir},
		nodeID,
		*dataDir,
		mount.New(""),
	)
	go func() {
		http.Handle("/metrics", promhttp.Handler())
		if err := http.ListenAndServe(":9090", nil); err != nil {
			klog.ErrorS(err, "metrics server failed")
		}
	}()
	server := grpc.NewServer(grpc.ChainUnaryInterceptor(driver.LoggingInterceptor, driver.MetricsInterceptor))

	// This line connects our Driver struct to gRPC's Identity service
	// machinery. From this point on, whenever a GetPluginInfo /
	// GetPluginCapabilities / Probe call arrives on the socket, gRPC
	// routes it to the matching method on d.
	csi.RegisterIdentityServer(server, d)
	csi.RegisterNodeServer(server, d)
	csi.RegisterControllerServer(server, d)
	// Reflection is a second, separate gRPC service, distinct from
	// Identity, that answers one question: "what services and methods do
	// you have, and what do their messages look like?" A real CSI sidecar
	// never needs to ask that question — it's compiled against the exact
	// same generated csi package we are, so it already knows. A tool like
	// grpcurl, run by a human from a terminal, has no such advance
	// knowledge, and no .proto file handy either, unless it's told where
	// to look. Reflection is how it asks the server directly instead.
	reflection.Register(server)

	log.Printf("localdir-csi listening on %s", socketPath)

	if err := server.Serve(listener); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
