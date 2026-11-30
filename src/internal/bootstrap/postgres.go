package bootstrap

import (
	"context"
	"fmt"

	"app-config-service/internal/infrastructure/config"
	"app-config-service/internal/infrastructure/postgres"
)

func (a *App) initPostgres(ctx context.Context) error {
	db, err := postgres.New(ctx, MapPostgresConfig(a.cfg.Postgres))
	if err != nil {
		return fmt.Errorf("init postgres: %w", err)
	}
	a.postgres = db
	a.uow = postgres.NewUnitOfWork(db)
	a.lifecycle.Register("postgres", func(context.Context) error {
		return db.Close()
	})
	return nil
}

func MapPostgresConfig(cfg config.PostgresConfig) postgres.Config {
	return postgres.Config{
		ApplicationName: cfg.ApplicationName,
		Primary: postgres.NodeConfig{
			Host:     cfg.Primary.Host,
			Port:     cfg.Primary.Port,
			User:     cfg.Primary.User,
			Password: cfg.Primary.Password,
			Database: cfg.Primary.Database,
			SSLMode:  cfg.Primary.SSLMode,
		},
		PrimaryPool: mapPoolTuning(cfg.Primary),
		Replica: postgres.NodeConfig{
			Host:     cfg.Replica.Host,
			Port:     cfg.Replica.Port,
			User:     cfg.Replica.User,
			Password: cfg.Replica.Password,
			Database: cfg.Replica.Database,
			SSLMode:  cfg.Replica.SSLMode,
		},
		ReplicaPool: mapPoolTuning(cfg.Replica),
		Query: postgres.QueryConfig{
			DefaultQueryTimeout:       cfg.DefaultQueryTimeout.Duration(),
			DefaultTransactionTimeout: cfg.DefaultTransactionTimeout.Duration(),
			LogSlowQueryDuration:      cfg.LogSlowQueryDuration.Duration(),
			EnableQueryLogging:        cfg.EnableQueryLogging,
			EnablePoolStats:           cfg.EnablePoolStats,
		},
	}
}

func mapPoolTuning(e config.PostgresEndpointConfig) postgres.PoolTuning {
	return postgres.PoolTuning{
		MaxConns:          e.MaxConns,
		MinConns:          e.MinConns,
		MaxConnLifetime:   e.MaxConnLifetime.Duration(),
		MaxConnIdleTime:   e.MaxConnIdleTime.Duration(),
		HealthCheckPeriod: e.HealthCheckPeriod.Duration(),
		ConnectTimeout:    e.ConnectTimeout.Duration(),
	}
}
