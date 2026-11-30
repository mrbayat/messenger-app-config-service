package postgres

import (
	"fmt"
	"strings"
	"time"
)

type NodeConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
}

type PoolTuning struct {
	MaxConns          int32
	MinConns          int32
	MaxConnLifetime   time.Duration
	MaxConnIdleTime   time.Duration
	HealthCheckPeriod time.Duration
	ConnectTimeout    time.Duration
}

type QueryConfig struct {
	DefaultQueryTimeout       time.Duration
	DefaultTransactionTimeout time.Duration
	LogSlowQueryDuration      time.Duration
	EnableQueryLogging        bool
	EnablePoolStats           bool
}

type Config struct {
	ApplicationName string
	Primary         NodeConfig
	PrimaryPool     PoolTuning
	Replica         NodeConfig
	ReplicaPool     PoolTuning
	Query           QueryConfig
}

func (c Config) Validate() error {
	if err := validateNode("primary", c.Primary); err != nil {
		return err
	}
	if err := validateNode("replica", c.Replica); err != nil {
		return err
	}
	if err := validatePoolTuning("primary", c.PrimaryPool); err != nil {
		return err
	}
	if err := validatePoolTuning("replica", c.ReplicaPool); err != nil {
		return err
	}
	return nil
}

func (c Config) PrimaryDSN() string {
	dsn, err := buildDSN(c.Primary, c.ApplicationName)
	if err != nil {
		return ""
	}
	return dsn
}

func validateNode(role string, n NodeConfig) error {
	if strings.TrimSpace(n.Host) == "" {
		return fmt.Errorf("postgres %s host is required", role)
	}
	if n.Port < 1 || n.Port > 65535 {
		return fmt.Errorf("postgres %s port %d must be between 1 and 65535", role, n.Port)
	}
	if strings.TrimSpace(n.User) == "" {
		return fmt.Errorf("postgres %s user is required", role)
	}
	if n.Password == "" {
		return fmt.Errorf("postgres %s password is required", role)
	}
	if strings.TrimSpace(n.Database) == "" {
		return fmt.Errorf("postgres %s database is required", role)
	}
	return nil
}

func validatePoolTuning(role string, p PoolTuning) error {
	if p.MaxConns < 1 {
		return fmt.Errorf("postgres %s max_conns must be >= 1", role)
	}
	if p.MinConns < 0 || p.MinConns > p.MaxConns {
		return fmt.Errorf("postgres %s min_conns must be between 0 and max_conns", role)
	}
	return nil
}
