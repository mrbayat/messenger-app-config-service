package main

import (
	"context"
	"net"
	"os"
	"strings"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

const (
	healthProbeTimeout = 3 * time.Second
	defaultHealthHost  = "127.0.0.1"
	defaultHealthPort  = "50051"
)

func runHealthProbe() int {
	host := strings.TrimSpace(os.Getenv("GRPC_HOST"))
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = defaultHealthHost
	}
	port := strings.TrimSpace(os.Getenv("GRPC_PORT"))
	if port == "" {
		port = defaultHealthPort
	}

	ctx, cancel := context.WithTimeout(context.Background(), healthProbeTimeout)
	defer cancel()

	conn, err := grpc.NewClient(
		net.JoinHostPort(host, port),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return 1
	}
	defer func() { _ = conn.Close() }()

	resp, err := healthpb.NewHealthClient(conn).Check(ctx, &healthpb.HealthCheckRequest{})
	if err != nil || resp.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		return 1
	}
	return 0
}
