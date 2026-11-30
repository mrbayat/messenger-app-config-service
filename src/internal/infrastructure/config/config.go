package config

import (
	"net"
	"strconv"
)

type Config struct {
	Server   ServerConfig   `yaml:"server"`
	Identity IdentityConfig `yaml:"identity"`
	Otel     OtelConfig     `yaml:"otel"`
	GRPC     GRPCConfig     `yaml:"grpc"`
	Health   HealthConfig   `yaml:"health"`
	Redis    RedisConfig    `yaml:"redis"`
	Postgres PostgresConfig `yaml:"postgres"`

	Secrets  Secrets `yaml:"-"`
	YAMLPath string  `yaml:"-"`
}

type ServerConfig struct {
	BootTimeout     Duration `yaml:"boot_timeout"`
	ShutdownTimeout Duration `yaml:"shutdown_timeout"`
}

type IdentityConfig struct {
	ServiceName string `yaml:"service_name"`
	Environment string `yaml:"environment"`
}

type OtelConfig struct {
	ServiceName           string  `yaml:"service_name"`
	Namespace             string  `yaml:"namespace"`
	DeploymentEnvironment string  `yaml:"deployment_environment"`
	OTLPInsecure          bool    `yaml:"otlp_insecure"`
	TracesSamplerArg      float64 `yaml:"traces_sampler_arg"`

	OTLPEndpoint   string `yaml:"-"`
	ServiceVersion string `yaml:"-"`
}

type GRPCConfig struct {
	Host                         string   `yaml:"host"`
	Port                         int      `yaml:"port"`
	MaxRecvMsgSize               int      `yaml:"max_recv_msg_size"`
	MaxSendMsgSize               int      `yaml:"max_send_msg_size"`
	MaxConcurrentStreams         uint32   `yaml:"max_concurrent_streams"`
	ReflectionEnabled            bool     `yaml:"reflection_enabled"`
	KeepaliveTime                Duration `yaml:"keepalive_time"`
	KeepaliveTimeout             Duration `yaml:"keepalive_timeout"`
	KeepaliveMinTime             Duration `yaml:"keepalive_min_time"`
	KeepalivePermitWithoutStream bool     `yaml:"keepalive_permit_without_stream"`

	APIKey string `yaml:"-"`
}

func (g GRPCConfig) Address() string {
	return net.JoinHostPort(g.Host, strconv.Itoa(g.Port))
}

type HealthConfig struct {
	ProbeTimeout Duration `yaml:"probe_timeout"`
}

type RedisConfig struct {
	DialTimeout     Duration `yaml:"dial_timeout"`
	ReadTimeout     Duration `yaml:"read_timeout"`
	WriteTimeout    Duration `yaml:"write_timeout"`
	ActiveConfigTTL Duration `yaml:"active_config_ttl"`
	PoolSize        int      `yaml:"pool_size"`
	MaxRetries      int      `yaml:"max_retries"`

	Host     string `yaml:"-"`
	Port     int    `yaml:"-"`
	Password string `yaml:"-"`
	DB       int    `yaml:"-"`
}

func (r RedisConfig) Address() string {
	return net.JoinHostPort(r.Host, strconv.Itoa(r.Port))
}

type PostgresConfig struct {
	Primary                   PostgresEndpointConfig `yaml:"primary"`
	Replica                   PostgresEndpointConfig `yaml:"replica"`
	ApplicationName           string                 `yaml:"application_name"`
	DefaultQueryTimeout       Duration               `yaml:"default_query_timeout"`
	DefaultTransactionTimeout Duration               `yaml:"default_transaction_timeout"`
	LogSlowQueryDuration      Duration               `yaml:"log_slow_query_duration"`
	EnableQueryLogging        bool                   `yaml:"enable_query_logging"`
	EnablePoolStats           bool                   `yaml:"enable_pool_stats"`
}

type PostgresEndpointConfig struct {
	Database          string   `yaml:"database"`
	SSLMode           string   `yaml:"sslmode"`
	MaxConns          int32    `yaml:"max_conns"`
	MinConns          int32    `yaml:"min_conns"`
	MaxConnLifetime   Duration `yaml:"max_conn_lifetime"`
	MaxConnIdleTime   Duration `yaml:"max_conn_idle_time"`
	HealthCheckPeriod Duration `yaml:"health_check_period"`
	ConnectTimeout    Duration `yaml:"connect_timeout"`

	Host     string `yaml:"-"`
	Port     int    `yaml:"-"`
	User     string `yaml:"-"`
	Password string `yaml:"-"`
}
