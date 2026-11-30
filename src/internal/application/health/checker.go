package health

import (
	"context"
	"fmt"
	"sync"
	"time"

	"app-config-service/internal/application/port"
)

const defaultProbeTimeout = 2 * time.Second

type Checker struct {
	service string
	version string
	probes  []port.HealthProbe
	timeout time.Duration
}

var _ port.HealthChecker = (*Checker)(nil)

func NewChecker(service, version string, probeTimeout time.Duration, probes []port.HealthProbe) *Checker {
	if probeTimeout <= 0 {
		probeTimeout = defaultProbeTimeout
	}
	copied := make([]port.HealthProbe, len(probes))
	copy(copied, probes)
	return &Checker{
		service: service,
		version: version,
		probes:  copied,
		timeout: probeTimeout,
	}
}

func (c *Checker) Live() port.HealthReport {
	return port.HealthReport{
		Status:  port.HealthStatusOK,
		Service: c.service,
		Version: c.version,
		Checks: map[string]port.ComponentHealth{
			"process": {Status: port.HealthStatusUp},
		},
	}
}

func (c *Checker) Ready(ctx context.Context) port.HealthReport {
	probeCtx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	checks := make(map[string]port.ComponentHealth, len(c.probes))
	var mu sync.Mutex
	var wg sync.WaitGroup
	healthy := true

	for _, probe := range c.probes {
		wg.Add(1)
		go func(p port.HealthProbe) {
			defer wg.Done()
			comp := runProbe(probeCtx, p)
			mu.Lock()
			if comp.Status != port.HealthStatusUp {
				healthy = false
			}
			checks[p.Name] = comp
			mu.Unlock()
		}(probe)
	}
	wg.Wait()

	status := port.HealthStatusOK
	if !healthy {
		status = port.HealthStatusUnhealthy
	}
	return port.HealthReport{
		Status:  status,
		Service: c.service,
		Version: c.version,
		Checks:  checks,
	}
}

func runProbe(ctx context.Context, probe port.HealthProbe) (result port.ComponentHealth) {
	if probe.Check == nil {
		return port.ComponentHealth{
			Status: port.HealthStatusDown,
			Error:  "health probe check function is nil",
		}
	}
	defer func() {
		if r := recover(); r != nil {
			result = port.ComponentHealth{
				Status: port.HealthStatusDown,
				Error:  fmt.Sprintf("probe panic: %v", r),
			}
		}
	}()
	if err := probe.Check(ctx); err != nil {
		return port.ComponentHealth{
			Status: port.HealthStatusDown,
			Error:  err.Error(),
		}
	}
	return port.ComponentHealth{Status: port.HealthStatusUp}
}
