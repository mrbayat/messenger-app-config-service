package health

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"

	"app-config-service/internal/application/port"
)

type stubChecker struct {
	liveReport  port.HealthReport
	readyReport port.HealthReport
	liveCalls   int
	readyCalls  int
}

func (s *stubChecker) Live() port.HealthReport {
	s.liveCalls++
	return s.liveReport
}

func (s *stubChecker) Ready(context.Context) port.HealthReport {
	s.readyCalls++
	return s.readyReport
}

func TestHandler_Check(t *testing.T) {
	t.Parallel()

	t.Run("nil checker returns NOT_SERVING", func(t *testing.T) {
		t.Parallel()
		resp, err := NewHandler(nil).Check(context.Background(), &healthpb.HealthCheckRequest{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.GetStatus() != healthpb.HealthCheckResponse_NOT_SERVING {
			t.Fatalf("status = %v, want NOT_SERVING", resp.GetStatus())
		}
	})

	t.Run("liveness calls Live", func(t *testing.T) {
		t.Parallel()
		checker := &stubChecker{liveReport: port.HealthReport{Status: port.HealthStatusOK}}
		resp, err := NewHandler(checker).Check(context.Background(), &healthpb.HealthCheckRequest{Service: "liveness"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.GetStatus() != healthpb.HealthCheckResponse_SERVING || checker.liveCalls != 1 || checker.readyCalls != 0 {
			t.Fatalf("unexpected result: status=%v live=%d ready=%d", resp.GetStatus(), checker.liveCalls, checker.readyCalls)
		}
	})

	t.Run("readiness healthy returns SERVING", func(t *testing.T) {
		t.Parallel()
		checker := &stubChecker{readyReport: port.HealthReport{Status: port.HealthStatusOK}}
		resp, err := NewHandler(checker).Check(context.Background(), &healthpb.HealthCheckRequest{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.GetStatus() != healthpb.HealthCheckResponse_SERVING || checker.readyCalls != 1 {
			t.Fatalf("unexpected result: status=%v ready=%d", resp.GetStatus(), checker.readyCalls)
		}
	})

	t.Run("readiness unhealthy returns NOT_SERVING", func(t *testing.T) {
		t.Parallel()
		checker := &stubChecker{readyReport: port.HealthReport{Status: port.HealthStatusUnhealthy}}
		resp, err := NewHandler(checker).Check(context.Background(), &healthpb.HealthCheckRequest{})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.GetStatus() != healthpb.HealthCheckResponse_NOT_SERVING {
			t.Fatalf("status = %v, want NOT_SERVING", resp.GetStatus())
		}
	})
}

func TestHandler_WatchUnimplemented(t *testing.T) {
	t.Parallel()

	err := NewHandler(nil).Watch(&healthpb.HealthCheckRequest{}, nil)
	if got := status.Code(err); got != codes.Unimplemented {
		t.Fatalf("status.Code(err) = %v, want Unimplemented", got)
	}
}
