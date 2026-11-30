package config

import (
	"fmt"
	"strings"
)

func (c *Config) Validate(service, env string) error {
	var errs []string
	errs = append(errs, c.validateCore(service, env)...)
	errs = append(errs, c.GRPC.validate()...)
	errs = append(errs, c.Redis.validate()...)
	errs = append(errs, c.Postgres.validate()...)
	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("invalid configuration:\n%s", strings.Join(errs, "\n"))
}

func (c *Config) validateCore(service, env string) []string {
	var errs []string
	if c.Server.BootTimeout.Duration() <= 0 {
		errs = append(errs, "server.boot_timeout must be > 0")
	}
	if c.Server.ShutdownTimeout.Duration() <= 0 {
		errs = append(errs, "server.shutdown_timeout must be > 0")
	}
	if c.Identity.ServiceName == "" {
		errs = append(errs, "identity.service_name is required")
	} else if c.Identity.ServiceName != service {
		errs = append(errs, fmt.Sprintf("identity.service_name %q != CONFKIT_SERVICE %q", c.Identity.ServiceName, service))
	}
	if c.Identity.Environment == "" {
		errs = append(errs, "identity.environment is required")
	} else if c.Identity.Environment != env {
		errs = append(errs, fmt.Sprintf("identity.environment %q != APP_ENV %q", c.Identity.Environment, env))
	}
	if strings.TrimSpace(c.Otel.ServiceName) == "" {
		errs = append(errs, "otel.service_name is required")
	}
	if strings.TrimSpace(c.Otel.Namespace) == "" {
		errs = append(errs, "otel.namespace is required")
	}
	if strings.TrimSpace(c.Otel.DeploymentEnvironment) == "" {
		errs = append(errs, "otel.deployment_environment is required")
	}
	if c.Otel.TracesSamplerArg < 0 || c.Otel.TracesSamplerArg > 1 {
		errs = append(errs, fmt.Sprintf("otel.traces_sampler_arg %v is outside [0,1]", c.Otel.TracesSamplerArg))
	}
	if c.Otel.OTLPEndpoint == "" {
		errs = append(errs, "otel OTLP endpoint is required")
	}
	if c.Otel.ServiceVersion == "" {
		errs = append(errs, "otel service version is required")
	}
	if c.Health.ProbeTimeout.Duration() <= 0 {
		errs = append(errs, "health.probe_timeout must be > 0")
	}
	return errs
}

func (g GRPCConfig) validate() []string {
	var errs []string
	if strings.TrimSpace(g.Host) == "" {
		errs = append(errs, "grpc.host is required")
	}
	if err := validatePort("grpc.port", g.Port); err != nil {
		errs = append(errs, err.Error())
	}
	if strings.TrimSpace(g.APIKey) == "" {
		errs = append(errs, "grpc API key is required")
	}
	if g.MaxRecvMsgSize <= 0 {
		errs = append(errs, "grpc.max_recv_msg_size must be > 0")
	}
	if g.MaxSendMsgSize <= 0 {
		errs = append(errs, "grpc.max_send_msg_size must be > 0")
	}
	if g.MaxConcurrentStreams == 0 {
		errs = append(errs, "grpc.max_concurrent_streams must be > 0")
	}
	if g.KeepaliveTime.Duration() <= 0 {
		errs = append(errs, "grpc.keepalive_time must be > 0")
	}
	if g.KeepaliveTimeout.Duration() <= 0 {
		errs = append(errs, "grpc.keepalive_timeout must be > 0")
	}
	if g.KeepaliveMinTime.Duration() <= 0 {
		errs = append(errs, "grpc.keepalive_min_time must be > 0")
	}
	return errs
}

func validatePort(field string, port int) error {
	if port < 1 || port > 65535 {
		return fmt.Errorf("%s %d is outside 1..65535", field, port)
	}
	return nil
}
