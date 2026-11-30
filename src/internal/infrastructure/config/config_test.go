package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func validTestConfig() *Config {
	return &Config{
		Server: ServerConfig{
			BootTimeout:     Duration(60 * time.Second),
			ShutdownTimeout: Duration(30 * time.Second),
		},
		Identity: IdentityConfig{
			ServiceName: "app-config-service",
			Environment: "local",
		},
		Otel: OtelConfig{
			ServiceName:           "app-config-service",
			Namespace:             "messaging",
			DeploymentEnvironment: "local",
			OTLPInsecure:          true,
			TracesSamplerArg:      1.0,
			OTLPEndpoint:          "127.0.0.1:4317",
			ServiceVersion:        "0.1.0-local",
		},
		GRPC: GRPCConfig{
			Host:                         "0.0.0.0",
			Port:                         9096,
			MaxRecvMsgSize:               4194304,
			MaxSendMsgSize:               4194304,
			MaxConcurrentStreams:         1000,
			ReflectionEnabled:            true,
			KeepaliveTime:                Duration(2 * time.Minute),
			KeepaliveTimeout:             Duration(20 * time.Second),
			KeepaliveMinTime:             Duration(30 * time.Second),
			KeepalivePermitWithoutStream: true,
			APIKey:                       "test-api-key",
		},
		Health: HealthConfig{
			ProbeTimeout: Duration(3 * time.Second),
		},
		Redis: RedisConfig{
			DialTimeout:     Duration(5 * time.Second),
			ReadTimeout:     Duration(3 * time.Second),
			WriteTimeout:    Duration(3 * time.Second),
			ActiveConfigTTL: Duration(24 * time.Hour),
			PoolSize:        50,
			MaxRetries:      3,
			Host:         "127.0.0.1",
			Port:         6379,
			Password:     "secret",
			DB:           0,
		},
		Postgres: PostgresConfig{
			Primary: PostgresEndpointConfig{
				Database:          "messenger_app_config",
				SSLMode:           "disable",
				MaxConns:          20,
				MinConns:          2,
				MaxConnLifetime:   Duration(30 * time.Minute),
				MaxConnIdleTime:   Duration(5 * time.Minute),
				HealthCheckPeriod: Duration(30 * time.Second),
				ConnectTimeout:    Duration(5 * time.Second),
				Host:              "127.0.0.1",
				Port:              5432,
				User:              "postgres",
				Password:          "secret",
			},
			Replica: PostgresEndpointConfig{
				Database:          "messenger_app_config",
				SSLMode:           "disable",
				MaxConns:          40,
				MinConns:          4,
				MaxConnLifetime:   Duration(30 * time.Minute),
				MaxConnIdleTime:   Duration(5 * time.Minute),
				HealthCheckPeriod: Duration(30 * time.Second),
				ConnectTimeout:    Duration(5 * time.Second),
				Host:              "127.0.0.1",
				Port:              5432,
				User:              "postgres",
				Password:          "secret",
			},
			ApplicationName:           "app-config-service",
			DefaultQueryTimeout:       Duration(5 * time.Second),
			DefaultTransactionTimeout: Duration(15 * time.Second),
			LogSlowQueryDuration:      Duration(500 * time.Millisecond),
		},
	}
}

func TestConfig_Validate_Valid(t *testing.T) {
	t.Parallel()

	cfg := validTestConfig()
	if err := cfg.Validate("app-config-service", "local"); err != nil {
		t.Fatalf("expected valid config, got error: %v", err)
	}
}

func TestConfig_Validate_IdentityMismatch(t *testing.T) {
	t.Parallel()

	cfg := validTestConfig()
	err := cfg.Validate("other-service", "qa")
	if err == nil {
		t.Fatalf("expected validation error for mismatched service/env")
	}
	msg := err.Error()
	if !strings.Contains(msg, "CONFKIT_SERVICE") || !strings.Contains(msg, "APP_ENV") {
		t.Fatalf("expected both service and env mismatch errors, got: %s", msg)
	}
}

func TestConfig_Validate_InvalidPortsDurationsAndPoolInvariants(t *testing.T) {
	t.Parallel()

	cfg := validTestConfig()
	cfg.GRPC.Port = 0
	cfg.Server.BootTimeout = 0
	cfg.Otel.Namespace = ""
	cfg.Otel.TracesSamplerArg = 1.5
	cfg.Postgres.Primary.MaxConns = 0
	cfg.Postgres.Replica.MinConns = 50
	cfg.Postgres.Replica.MaxConns = 10

	err := cfg.Validate("app-config-service", "local")
	if err == nil {
		t.Fatalf("expected validation error")
	}
	msg := err.Error()
	for _, want := range []string{
		"grpc.port",
		"server.boot_timeout",
		"otel.namespace",
		"otel.traces_sampler_arg",
		"postgres.primary.max_conns",
		"postgres.replica.min_conns",
	} {
		if !strings.Contains(msg, want) {
			t.Fatalf("expected error to mention %q, got:\n%s", want, msg)
		}
	}
}

func TestLoadYAML_RejectsUnknownFields(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "config.local.yaml")
	content := "server:\n  boot_timeout: 10s\n  unknown_field: true\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp yaml: %v", err)
	}

	if _, err := loadYAML(path); err == nil {
		t.Fatalf("expected error for unknown YAML field")
	}
}

func TestLoadYAML_RejectsTrailingDocument(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	path := filepath.Join(dir, "config.local.yaml")
	content := "server:\n  boot_timeout: 10s\n---\nserver:\n  boot_timeout: 20s\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp yaml: %v", err)
	}

	if _, err := loadYAML(path); err == nil {
		t.Fatalf("expected error for trailing YAML document")
	}
}

func TestNormalizeOTLPEndpoint(t *testing.T) {
	t.Parallel()

	cases := []struct {
		in        string
		wantHost  string
		wantHTTPS bool
	}{
		{"https://otel.example.com:4317", "otel.example.com:4317", true},
		{"HTTPS://otel.example.com:4317", "otel.example.com:4317", true},
		{"http://127.0.0.1:4317", "127.0.0.1:4317", false},
		{" 127.0.0.1:4317 ", "127.0.0.1:4317", false},
	}

	for _, tc := range cases {
		gotHost, gotHTTPS := NormalizeOTLPEndpoint(tc.in)
		if gotHost != tc.wantHost || gotHTTPS != tc.wantHTTPS {
			t.Fatalf("NormalizeOTLPEndpoint(%q) = (%q, %v), want (%q, %v)",
				tc.in, gotHost, gotHTTPS, tc.wantHost, tc.wantHTTPS)
		}
	}
}

func TestMask(t *testing.T) {
	t.Parallel()

	if got := Mask("secret"); got != "**** (6 chars)" {
		t.Fatalf("Mask(\"secret\") = %q, want %q", got, "**** (6 chars)")
	}
	if got := Mask(""); got != "**** (0 chars)" {
		t.Fatalf("Mask(\"\") = %q, want %q", got, "**** (0 chars)")
	}
}

func TestRepositoryYAMLConfigs_ParseAndValidate(t *testing.T) {
	t.Parallel()

	secrets := Secrets{
		Postgres: PostgresSecrets{
			PrimaryHost:     "127.0.0.1",
			PrimaryPort:     "5432",
			PrimaryUser:     "postgres",
			PrimaryPassword: "secret",
			ReplicaHost:     "127.0.0.1",
			ReplicaPort:     "5432",
			ReplicaUser:     "postgres",
			ReplicaPassword: "secret",
		},
		Redis: RedisSecrets{
			Host:     "127.0.0.1",
			Port:     "6379",
			Password: "secret",
			DB:       "0",
		},
		Otel: OtelSecrets{
			ExporterOTLPEndpoint: "http://127.0.0.1:4317",
			ServiceVersion:       "0.1.0-test",
		},
		GRPC: GRPCSecrets{
			APIKey: "test-api-key",
		},
	}

	for _, env := range []string{"local", "develop", "qa"} {
		env := env
		t.Run(env, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join("..", "..", "..", "..", "config", "config."+env+".yaml")
			cfg, err := loadYAML(path)
			if err != nil {
				t.Fatalf("loadYAML(%s): %v", path, err)
			}
			if err := cfg.applySecrets(secrets); err != nil {
				t.Fatalf("applySecrets(%s): %v", env, err)
			}
			if err := cfg.Validate("app-config-service", env); err != nil {
				t.Fatalf("Validate(%s): %v", env, err)
			}
		})
	}
}
