package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/matfagroup/confkit"
	"github.com/matfagroup/otelkit/logkit"

	"app-config-service/internal/bootstrap"
	"app-config-service/internal/infrastructure/config"
	"app-config-service/internal/infrastructure/observability"
)

const (
	defaultConfigLoadTimeout   = 60 * time.Second
	defaultOtelShutdownTimeout = 5 * time.Second
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "health" {
		os.Exit(runHealthProbe())
	}
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}

	bootCtx, cancelBoot := context.WithTimeout(context.Background(), cfg.Server.BootTimeout.Duration())
	defer cancelBoot()

	provider, err := observability.New(bootCtx, observability.Config{
		ServiceName:    cfg.Otel.ServiceName,
		ServiceVersion: cfg.Otel.ServiceVersion,
		Environment:    cfg.Otel.DeploymentEnvironment,
		Namespace:      cfg.Otel.Namespace,
		OTLPEndpoint:   cfg.Otel.OTLPEndpoint,
		OTLPInsecure:   cfg.Otel.OTLPInsecure,
		SampleRatio:    cfg.Otel.TracesSamplerArg,
	})
	if err != nil {
		slog.Error("otel setup failed", slog.String("error", err.Error()))
		return fmt.Errorf("setup observability: %w", err)
	}

	app, err := bootstrap.Build(bootCtx, cfg)
	if err != nil {
		logkit.Error(bootCtx, "bootstrap build failed", err, logkit.Component("system"))
		_ = shutdownProvider(provider)
		return fmt.Errorf("bootstrap build: %w", err)
	}

	defer func() {
		if r := recover(); r != nil {
			logkit.Error(context.Background(),
				fmt.Sprintf("uncaught panic: %v\n%s", r, debug.Stack()),
				panicToError(r),
				logkit.Component("system"),
			)
			_ = shutdownProvider(provider)
			os.Exit(1)
		}
	}()

	runCtx, stopSignals := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopSignals()

	slog.InfoContext(runCtx, "starting service",
		slog.String("service", cfg.Identity.ServiceName),
		slog.String("env", cfg.Identity.Environment),
		slog.String("version", cfg.Otel.ServiceVersion),
		logkit.Component("system"),
	)

	startErr := app.Start(runCtx)
	if startErr != nil {
		logkit.Error(context.Background(), "service runtime error", startErr, logkit.Component("system"))
	}

	shutdownErr := shutdown(app, provider, cfg.Server.ShutdownTimeout.Duration())
	if startErr != nil {
		return startErr
	}
	return shutdownErr
}

func loadConfig() (*config.Config, error) {
	ctx, cancel := context.WithTimeout(context.Background(), defaultConfigLoadTimeout)
	defer cancel()

	opts, err := confkit.OptionsFromEnv()
	if err != nil {
		return nil, fmt.Errorf("confkit options: %w", err)
	}
	loader, err := confkit.New(ctx, opts)
	if err != nil {
		return nil, fmt.Errorf("confkit init: %w", err)
	}
	defer func() { _ = loader.Close() }()

	cfg, loadErr := config.Load(ctx, loader)
	revokeErr := loader.RevokeSelf(ctx)
	config.ClearOTLPProcessEnv()

	if loadErr != nil {
		if revokeErr != nil {
			return nil, fmt.Errorf("load config: %w (revoke: %v)", loadErr, revokeErr)
		}
		return nil, fmt.Errorf("load config: %w", loadErr)
	}
	if revokeErr != nil {
		return nil, fmt.Errorf("revoke vault token: %w", revokeErr)
	}
	return cfg, nil
}

func shutdown(app *bootstrap.App, provider *observability.Provider, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	start := time.Now()
	slog.InfoContext(ctx, "initiating graceful shutdown",
		slog.String("timeout", timeout.String()),
		logkit.Component("system"),
	)

	appErr := app.Shutdown(ctx)
	dur := time.Since(start)
	if appErr != nil {
		logkit.Error(ctx, "graceful shutdown completed with errors", appErr,
			slog.String("duration", dur.String()),
			logkit.Component("system"),
		)
	} else {
		slog.InfoContext(ctx, "graceful shutdown completed",
			slog.String("duration", dur.String()),
			logkit.Component("system"),
		)
	}

	otelErr := shutdownProvider(provider)
	if appErr != nil {
		return fmt.Errorf("app shutdown: %w", appErr)
	}
	if otelErr != nil {
		return fmt.Errorf("otel shutdown: %w", otelErr)
	}
	return nil
}

func shutdownProvider(provider *observability.Provider) error {
	ctx, cancel := context.WithTimeout(context.Background(), defaultOtelShutdownTimeout)
	defer cancel()
	return provider.Shutdown(ctx)
}

func panicToError(v any) error {
	if err, ok := v.(error); ok {
		return err
	}
	return fmt.Errorf("%v", v)
}
