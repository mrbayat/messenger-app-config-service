package port

import "context"

const (
	HealthStatusOK        = "ok"
	HealthStatusUnhealthy = "unhealthy"
	HealthStatusUp        = "up"
	HealthStatusDown      = "down"
)

type ComponentHealth struct {
	Status string
	Error  string
}

type HealthReport struct {
	Status  string
	Service string
	Version string
	Checks  map[string]ComponentHealth
}

func (r HealthReport) Healthy() bool {
	return r.Status == HealthStatusOK
}

type HealthProbe struct {
	Name  string
	Check func(ctx context.Context) error
}

type HealthChecker interface {
	Live() HealthReport
	Ready(ctx context.Context) HealthReport
}
