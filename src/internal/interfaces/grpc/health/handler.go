package health

import (
	"context"

	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"app-config-service/internal/application/port"
)

const livenessServiceName = "liveness"

type Handler struct {
	healthpb.UnimplementedHealthServer
	checker port.HealthChecker
}

func NewHandler(checker port.HealthChecker) *Handler {
	return &Handler{checker: checker}
}

func (h *Handler) Check(ctx context.Context, req *healthpb.HealthCheckRequest) (*healthpb.HealthCheckResponse, error) {
	if h.checker == nil {
		return &healthpb.HealthCheckResponse{
			Status: healthpb.HealthCheckResponse_NOT_SERVING,
		}, nil
	}

	var report port.HealthReport
	if req.GetService() == livenessServiceName {
		report = h.checker.Live()
	} else {
		report = h.checker.Ready(ctx)
	}

	servingStatus := healthpb.HealthCheckResponse_NOT_SERVING
	if report.Healthy() {
		servingStatus = healthpb.HealthCheckResponse_SERVING
	}
	return &healthpb.HealthCheckResponse{Status: servingStatus}, nil
}

func (h *Handler) Watch(_ *healthpb.HealthCheckRequest, _ healthpb.Health_WatchServer) error {
	return status.Error(codes.Unimplemented, "health watch is not supported")
}
