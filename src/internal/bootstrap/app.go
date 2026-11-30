package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"sync/atomic"

	"github.com/matfagroup/otelkit/logkit"
	"google.golang.org/grpc"

	apphealth "app-config-service/internal/application/health"
	"app-config-service/internal/application/port"
	"app-config-service/internal/infrastructure/config"
	"app-config-service/internal/infrastructure/postgres"
	"app-config-service/internal/infrastructure/redis"
)

type App struct {
	cfg           *config.Config
	lifecycle     *Lifecycle
	redis         *redis.Client
	postgres      *postgres.DB
	uow           port.UnitOfWork
	healthChecker *apphealth.Checker
	grpcServer    *grpc.Server
	grpcListener  net.Listener
	grpcServing   atomic.Bool
}

func Build(ctx context.Context, cfg *config.Config) (*App, error) {
	if cfg == nil {
		return nil, errors.New("bootstrap: config is nil")
	}

	app := &App{
		cfg:       cfg,
		lifecycle: NewLifecycle(),
	}

	if err := app.initRedis(ctx); err != nil {
		return app.rollback(err)
	}
	if err := app.initPostgres(ctx); err != nil {
		return app.rollback(err)
	}

	app.initHealthChecker()

	if err := app.initGRPC(); err != nil {
		return app.rollback(err)
	}

	return app, nil
}

func (a *App) Start(ctx context.Context) error {
	slog.InfoContext(ctx, "starting gRPC server",
		slog.String("addr", a.grpcListener.Addr().String()),
		slog.Bool("reflection", a.cfg.GRPC.ReflectionEnabled),
		logkit.Component("system"),
	)

	errCh := make(chan error, 1)
	a.grpcServing.Store(true)
	go func() {
		errCh <- a.grpcServer.Serve(a.grpcListener)
	}()

	select {
	case <-ctx.Done():
		return nil
	case err := <-errCh:
		if err != nil && !errors.Is(err, grpc.ErrServerStopped) {
			return fmt.Errorf("grpc serve: %w", err)
		}
		return nil
	}
}

func (a *App) Shutdown(ctx context.Context) error {
	return a.lifecycle.CloseAll(ctx)
}

func (a *App) rollback(cause error) (*App, error) {
	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.Server.ShutdownTimeout.Duration())
	defer cancel()
	_ = a.lifecycle.CloseAll(ctx)
	return nil, cause
}
