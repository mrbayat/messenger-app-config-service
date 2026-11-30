package grpc

import (
	"time"

	"github.com/matfagroup/otelkit/grpckit"
	gogrpc "google.golang.org/grpc"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/grpc/reflection"

	"app-config-service/internal/application/port"
	grpchealth "app-config-service/internal/interfaces/grpc/health"
	"app-config-service/internal/interfaces/grpc/interceptor"
)

type ServerConfig struct {
	APIKey                       string
	MaxRecvMsgSize               int
	MaxSendMsgSize               int
	MaxConcurrentStreams         uint32
	ReflectionEnabled            bool
	KeepaliveTime                time.Duration
	KeepaliveTimeout             time.Duration
	KeepaliveMinTime             time.Duration
	KeepalivePermitWithoutStream bool
}

func NewServer(cfg ServerConfig, checker port.HealthChecker) *gogrpc.Server {
	authCfg := interceptor.AuthConfig{
		APIKey:            cfg.APIKey,
		ReflectionEnabled: cfg.ReflectionEnabled,
	}

	opts := []gogrpc.ServerOption{
		grpckit.ServerOption(),
		gogrpc.MaxRecvMsgSize(cfg.MaxRecvMsgSize),
		gogrpc.MaxSendMsgSize(cfg.MaxSendMsgSize),
		gogrpc.MaxConcurrentStreams(cfg.MaxConcurrentStreams),
		gogrpc.KeepaliveParams(keepalive.ServerParameters{
			Time:    cfg.KeepaliveTime,
			Timeout: cfg.KeepaliveTimeout,
		}),
		gogrpc.KeepaliveEnforcementPolicy(keepalive.EnforcementPolicy{
			MinTime:             cfg.KeepaliveMinTime,
			PermitWithoutStream: cfg.KeepalivePermitWithoutStream,
		}),
		gogrpc.ChainUnaryInterceptor(
			interceptor.UnaryRecovery(),
			interceptor.UnaryLogging(),
			interceptor.UnaryAuth(authCfg),
			interceptor.UnaryErrors(),
		),
		gogrpc.ChainStreamInterceptor(
			interceptor.StreamRecovery(),
			interceptor.StreamLogging(),
			interceptor.StreamAuth(authCfg),
			interceptor.StreamErrors(),
		),
	}

	srv := gogrpc.NewServer(opts...)
	healthpb.RegisterHealthServer(srv, grpchealth.NewHandler(checker))
	if cfg.ReflectionEnabled {
		reflection.Register(srv)
	}
	return srv
}
