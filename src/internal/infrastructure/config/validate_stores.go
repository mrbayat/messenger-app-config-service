package config

import (
	"fmt"
	"strings"
)

func (r RedisConfig) validate() []string {
	var errs []string
	if strings.TrimSpace(r.Host) == "" {
		errs = append(errs, "redis host is required")
	}
	if err := validatePort("redis.port", r.Port); err != nil {
		errs = append(errs, err.Error())
	}
	if strings.TrimSpace(r.Password) == "" {
		errs = append(errs, "redis password is required")
	}
	if r.DB < 0 {
		errs = append(errs, fmt.Sprintf("redis db %d must be >= 0", r.DB))
	}
	if r.PoolSize <= 0 {
		errs = append(errs, "redis.pool_size must be > 0")
	}
	if r.MaxRetries < 0 {
		errs = append(errs, "redis.max_retries must be >= 0")
	}
	if r.DialTimeout.Duration() <= 0 {
		errs = append(errs, "redis.dial_timeout must be > 0")
	}
	if r.ReadTimeout.Duration() <= 0 {
		errs = append(errs, "redis.read_timeout must be > 0")
	}
	if r.WriteTimeout.Duration() <= 0 {
		errs = append(errs, "redis.write_timeout must be > 0")
	}
	if r.ActiveConfigTTL.Duration() <= 0 {
		errs = append(errs, "redis.active_config_ttl must be > 0")
	}
	return errs
}

func (p PostgresConfig) validate() []string {
	var errs []string
	errs = append(errs, p.Primary.validate("postgres.primary")...)
	errs = append(errs, p.Replica.validate("postgres.replica")...)
	if strings.TrimSpace(p.ApplicationName) == "" {
		errs = append(errs, "postgres.application_name is required")
	}
	if p.DefaultQueryTimeout.Duration() <= 0 {
		errs = append(errs, "postgres.default_query_timeout must be > 0")
	}
	if p.DefaultTransactionTimeout.Duration() <= 0 {
		errs = append(errs, "postgres.default_transaction_timeout must be > 0")
	}
	if p.LogSlowQueryDuration.Duration() <= 0 {
		errs = append(errs, "postgres.log_slow_query_duration must be > 0")
	}
	return errs
}

func (e PostgresEndpointConfig) validate(prefix string) []string {
	var errs []string
	if strings.TrimSpace(e.Host) == "" {
		errs = append(errs, prefix+".host is required")
	}
	if err := validatePort(prefix+".port", e.Port); err != nil {
		errs = append(errs, err.Error())
	}
	if strings.TrimSpace(e.User) == "" {
		errs = append(errs, prefix+".user is required")
	}
	if e.Password == "" {
		errs = append(errs, prefix+".password is required")
	}
	if strings.TrimSpace(e.Database) == "" {
		errs = append(errs, prefix+".database is required")
	}
	if strings.TrimSpace(e.SSLMode) == "" {
		errs = append(errs, prefix+".sslmode is required")
	}
	if e.MaxConns < 1 {
		errs = append(errs, prefix+".max_conns must be >= 1")
	}
	if e.MinConns < 0 {
		errs = append(errs, prefix+".min_conns must be >= 0")
	}
	if e.MaxConns >= 1 && e.MinConns > e.MaxConns {
		errs = append(errs, prefix+".min_conns must be <= "+prefix+".max_conns")
	}
	if e.MaxConnLifetime.Duration() <= 0 {
		errs = append(errs, prefix+".max_conn_lifetime must be > 0")
	}
	if e.MaxConnIdleTime.Duration() <= 0 {
		errs = append(errs, prefix+".max_conn_idle_time must be > 0")
	}
	if e.HealthCheckPeriod.Duration() <= 0 {
		errs = append(errs, prefix+".health_check_period must be > 0")
	}
	if e.ConnectTimeout.Duration() <= 0 {
		errs = append(errs, prefix+".connect_timeout must be > 0")
	}
	return errs
}
