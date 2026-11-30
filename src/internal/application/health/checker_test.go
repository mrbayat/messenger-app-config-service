package health

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"app-config-service/internal/application/port"
)

func TestChecker_Live(t *testing.T) {
	t.Parallel()

	c := NewChecker("app-config-service", "1.0.0", time.Second, nil)
	report := c.Live()

	if !report.Healthy() {
		t.Fatalf("expected Live() to be healthy")
	}
	if report.Service != "app-config-service" || report.Version != "1.0.0" {
		t.Fatalf("unexpected report identity: %+v", report)
	}
	if report.Checks["process"].Status != port.HealthStatusUp {
		t.Fatalf("expected process check to be up")
	}
}

func TestChecker_Ready_AllHealthy(t *testing.T) {
	t.Parallel()

	c := NewChecker("app-config-service", "1.0.0", time.Second, []port.HealthProbe{
		{Name: "redis", Check: func(context.Context) error { return nil }},
		{Name: "postgres", Check: func(context.Context) error { return nil }},
	})

	report := c.Ready(context.Background())
	if !report.Healthy() {
		t.Fatalf("expected Ready() to be healthy, got %+v", report)
	}
	if report.Checks["redis"].Status != port.HealthStatusUp || report.Checks["postgres"].Status != port.HealthStatusUp {
		t.Fatalf("expected all probes up, got %+v", report.Checks)
	}
}

func TestChecker_Ready_ProbeFailure(t *testing.T) {
	t.Parallel()

	c := NewChecker("app-config-service", "1.0.0", time.Second, []port.HealthProbe{
		{Name: "redis", Check: func(context.Context) error { return nil }},
		{Name: "postgres", Check: func(context.Context) error { return errors.New("connection refused") }},
	})

	report := c.Ready(context.Background())
	if report.Healthy() {
		t.Fatalf("expected Ready() to be unhealthy")
	}
	if report.Status != port.HealthStatusUnhealthy {
		t.Fatalf("status = %q, want %q", report.Status, port.HealthStatusUnhealthy)
	}
	if report.Checks["postgres"].Status != port.HealthStatusDown || report.Checks["postgres"].Error != "connection refused" {
		t.Fatalf("unexpected postgres check: %+v", report.Checks["postgres"])
	}
}

func TestChecker_Ready_RecoversFromPanic(t *testing.T) {
	t.Parallel()

	c := NewChecker("app-config-service", "1.0.0", time.Second, []port.HealthProbe{
		{Name: "panicky", Check: func(context.Context) error { panic("boom") }},
	})

	report := c.Ready(context.Background())
	if report.Healthy() {
		t.Fatalf("expected panicking probe to mark report unhealthy")
	}
	if !strings.Contains(report.Checks["panicky"].Error, "boom") {
		t.Fatalf("expected panic message in probe error, got %+v", report.Checks["panicky"])
	}
}

func TestChecker_Ready_RespectsProbeTimeout(t *testing.T) {
	t.Parallel()

	c := NewChecker("app-config-service", "1.0.0", 50*time.Millisecond, []port.HealthProbe{
		{
			Name: "slow",
			Check: func(ctx context.Context) error {
				<-ctx.Done()
				return ctx.Err()
			},
		},
	})

	start := time.Now()
	report := c.Ready(context.Background())
	elapsed := time.Since(start)

	if report.Healthy() {
		t.Fatalf("expected timed-out probe to be unhealthy")
	}
	if elapsed > time.Second {
		t.Fatalf("expected probe timeout to trigger quickly, took %v", elapsed)
	}
}
