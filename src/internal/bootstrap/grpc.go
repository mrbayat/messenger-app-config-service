package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"net"

	appclientconfig "app-config-service/internal/application/clientconfig"
	apphealth "app-config-service/internal/application/health"
	"app-config-service/internal/application/port"
	"app-config-service/internal/infrastructure/config"
	"app-config-service/internal/infrastructure/postgres/repo"
	"app-config-service/internal/infrastructure/redis"
	grpciface "app-config-service/internal/interfaces/grpc"
	grpcclientconfig "app-config-service/internal/interfaces/grpc/clientconfig"
)

func (a *App) initHealthChecker() {
	probes := []port.HealthProbe{
		{Name: "redis", Check: a.redis.HealthCheck},
		{Name: "postgres", Check: a.postgres.HealthCheck},
	}

	a.healthChecker = apphealth.NewChecker(
		a.cfg.Identity.ServiceName,
		a.cfg.Otel.ServiceVersion,
		a.cfg.Health.ProbeTimeout.Duration(),
		probes,
	)
}

func (a *App) initGRPC() error {
	addr := a.cfg.GRPC.Address()
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen grpc %s: %w", addr, err)
	}

	activeRepo := repo.NewActiveVersionRepo(a.postgres)
	configCache := redis.NewConfigCache(a.redis, a.cfg.Redis.ActiveConfigTTL.Duration())
	getActiveUC := appclientconfig.NewGetActive(activeRepo, configCache)
	clientConfigHandler := grpcclientconfig.NewHandler(getActiveUC)

	srv := grpciface.NewServer(mapGRPCConfig(a.cfg.GRPC), grpciface.Services{
		Health:       a.healthChecker,
		ClientConfig: clientConfigHandler,
	})
	a.grpcServer = srv
	a.grpcListener = lis

	a.lifecycle.Register("grpc-server", func(ctx context.Context) error {
		if !a.grpcServing.Load() {
			if err := lis.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
				return fmt.Errorf("close grpc listener: %w", err)
			}
			return nil
		}
		done := make(chan struct{})
		go func() {
			srv.GracefulStop()
			close(done)
		}()
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			srv.Stop()
			return nil
		}
	})
	return nil
}

func mapGRPCConfig(cfg config.GRPCConfig) grpciface.ServerConfig {
	return grpciface.ServerConfig{
		APIKey:                       cfg.APIKey,
		MaxRecvMsgSize:               cfg.MaxRecvMsgSize,
		MaxSendMsgSize:               cfg.MaxSendMsgSize,
		MaxConcurrentStreams:         cfg.MaxConcurrentStreams,
		ReflectionEnabled:            cfg.ReflectionEnabled,
		KeepaliveTime:                cfg.KeepaliveTime.Duration(),
		KeepaliveTimeout:             cfg.KeepaliveTimeout.Duration(),
		KeepaliveMinTime:             cfg.KeepaliveMinTime.Duration(),
		KeepalivePermitWithoutStream: cfg.KeepalivePermitWithoutStream,
	}
}
