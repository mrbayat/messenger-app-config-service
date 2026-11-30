package postgres

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type poolRole string

const (
	rolePrimary poolRole = "primary"
	roleReplica poolRole = "replica"
)

func buildPool(ctx context.Context, role poolRole, node NodeConfig, tuning PoolTuning, appName string, query QueryConfig) (*pgxpool.Pool, error) {
	dsn, err := buildDSN(node, appName)
	if err != nil {
		return nil, fmt.Errorf("build %s dsn: %w", role, err)
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse %s pool config: %w", role, err)
	}

	cfg.MaxConns = tuning.MaxConns
	cfg.MinConns = tuning.MinConns
	cfg.MaxConnLifetime = tuning.MaxConnLifetime
	cfg.MaxConnIdleTime = tuning.MaxConnIdleTime
	cfg.HealthCheckPeriod = tuning.HealthCheckPeriod

	if tuning.MaxConnLifetime > 0 {
		cfg.MaxConnLifetimeJitter = tuning.MaxConnLifetime / 10
	}

	cfg.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	if cfg.ConnConfig.RuntimeParams == nil {
		cfg.ConnConfig.RuntimeParams = make(map[string]string)
	}
	if appName != "" {
		cfg.ConnConfig.RuntimeParams["application_name"] = appName
	}

	if role == roleReplica {
		cfg.ConnConfig.RuntimeParams["default_transaction_read_only"] = "on"
	}

	cfg.ConnConfig.Tracer = buildTracer(string(role), query)

	connectTimeout := tuning.ConnectTimeout
	if connectTimeout <= 0 {
		connectTimeout = 5 * time.Second
	}
	pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(pingCtx, cfg)
	if err != nil {
		return nil, fmt.Errorf("connect %s postgres: %w", role, err)
	}
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping %s postgres: %w", role, err)
	}
	return pool, nil
}

func buildDSN(node NodeConfig, appName string) (string, error) {
	if strings.TrimSpace(node.Host) == "" || strings.TrimSpace(node.User) == "" || strings.TrimSpace(node.Database) == "" || node.Port < 1 || node.Port > 65535 {
		return "", fmt.Errorf("host, valid port, user and database are required")
	}
	q := url.Values{}
	sslmode := strings.TrimSpace(node.SSLMode)
	if sslmode == "" {
		sslmode = "disable"
	}
	q.Set("sslmode", sslmode)
	if strings.TrimSpace(appName) != "" {
		q.Set("application_name", strings.TrimSpace(appName))
	}
	u := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(node.User, node.Password),
		Host:     net.JoinHostPort(node.Host, strconv.Itoa(node.Port)),
		Path:     "/" + node.Database,
		RawQuery: q.Encode(),
	}
	return u.String(), nil
}
