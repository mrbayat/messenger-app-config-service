package postgres

import (
	"context"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func validPostgresConfig() Config {
	node := NodeConfig{
		Host:     "127.0.0.1",
		Port:     5432,
		User:     "app_user",
		Password: "p@ss:word/123?x=1",
		Database: "messenger_app_config",
		SSLMode:  "require",
	}
	return Config{
		ApplicationName: "app-config-service",
		Primary:         node,
		PrimaryPool:     PoolTuning{MaxConns: 20, MinConns: 2},
		Replica:         node,
		ReplicaPool:     PoolTuning{MaxConns: 40, MinConns: 4},
	}
}

func TestConfig_Validate(t *testing.T) {
	t.Parallel()

	if err := validPostgresConfig().Validate(); err != nil {
		t.Fatalf("expected valid config, got: %v", err)
	}

	cases := []struct {
		name   string
		mutate func(*Config)
		substr string
	}{
		{
			name:   "missing primary host",
			mutate: func(c *Config) { c.Primary.Host = "" },
			substr: "primary host",
		},
		{
			name:   "invalid primary port",
			mutate: func(c *Config) { c.Primary.Port = 0 },
			substr: "primary port",
		},
		{
			name:   "missing primary user",
			mutate: func(c *Config) { c.Primary.User = "" },
			substr: "primary user",
		},
		{
			name:   "missing primary password",
			mutate: func(c *Config) { c.Primary.Password = "" },
			substr: "primary password",
		},
		{
			name:   "missing replica database",
			mutate: func(c *Config) { c.Replica.Database = "" },
			substr: "replica database",
		},
		{
			name:   "primary max_conns < 1",
			mutate: func(c *Config) { c.PrimaryPool.MaxConns = 0 },
			substr: "primary max_conns",
		},
		{
			name:   "replica min_conns > max_conns",
			mutate: func(c *Config) { c.ReplicaPool.MinConns = 50; c.ReplicaPool.MaxConns = 10 },
			substr: "replica min_conns",
		},
		{
			name:   "negative min_conns",
			mutate: func(c *Config) { c.PrimaryPool.MinConns = -1 },
			substr: "primary min_conns",
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := validPostgresConfig()
			tc.mutate(&cfg)
			err := cfg.Validate()
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.substr)
			}
			if !strings.Contains(err.Error(), tc.substr) {
				t.Fatalf("expected error containing %q, got %q", tc.substr, err.Error())
			}
		})
	}
}

func TestConfig_PrimaryDSN(t *testing.T) {
	t.Parallel()

	cfg := validPostgresConfig()
	dsn := cfg.PrimaryDSN()
	if dsn == "" {
		t.Fatalf("expected non-empty DSN")
	}

	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse DSN: %v", err)
	}
	if parsed.Scheme != "postgres" {
		t.Fatalf("scheme = %q, want postgres", parsed.Scheme)
	}
	if parsed.Host != "127.0.0.1:5432" {
		t.Fatalf("host = %q, want 127.0.0.1:5432", parsed.Host)
	}
	if parsed.Path != "/messenger_app_config" {
		t.Fatalf("path = %q, want /messenger_app_config", parsed.Path)
	}
	pwd, ok := parsed.User.Password()
	if !ok || parsed.User.Username() != "app_user" || pwd != "p@ss:word/123?x=1" {
		t.Fatalf("unexpected userinfo: user=%q pwd=%q ok=%v", parsed.User.Username(), pwd, ok)
	}
	if parsed.Query().Get("sslmode") != "require" {
		t.Fatalf("sslmode = %q, want require", parsed.Query().Get("sslmode"))
	}
	if parsed.Query().Get("application_name") != "app-config-service" {
		t.Fatalf("application_name = %q, want app-config-service", parsed.Query().Get("application_name"))
	}
}

func TestBuildTracer_DisabledObservabilityDoesNotPanic(t *testing.T) {
	t.Parallel()

	tracer := buildTracer("primary", QueryConfig{
		EnableQueryLogging:   false,
		LogSlowQueryDuration: 0,
	})
	if tracer == nil {
		t.Fatalf("expected non-nil tracer")
	}

	ctx := tracer.TraceQueryStart(context.Background(), nil, pgx.TraceQueryStartData{SQL: "SELECT 1"})
	tracer.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{})
}

func TestBuildTracer_EnabledObservabilityDoesNotPanic(t *testing.T) {
	t.Parallel()

	tracer := buildTracer("replica", QueryConfig{
		EnableQueryLogging:   true,
		LogSlowQueryDuration: time.Millisecond,
	})
	if tracer == nil {
		t.Fatalf("expected non-nil tracer")
	}

	ctx := tracer.TraceQueryStart(context.Background(), nil, pgx.TraceQueryStartData{SQL: "SELECT 1"})
	tracer.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{})
}
