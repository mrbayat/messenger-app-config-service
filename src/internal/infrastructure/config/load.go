package config

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/matfagroup/confkit"
	"gopkg.in/yaml.v3"
)

func Load(ctx context.Context, loader *confkit.Loader) (*Config, error) {
	path, err := resolveYAMLPath(loader.Env())
	if err != nil {
		return nil, err
	}

	cfg, err := loadYAML(path)
	if err != nil {
		return nil, err
	}
	cfg.YAMLPath = path

	var secrets Secrets
	if err := loader.Into(ctx, &secrets); err != nil {
		return cfg, fmt.Errorf("load secrets: %w", err)
	}
	cfg.Secrets = secrets

	if err := cfg.applySecrets(secrets); err != nil {
		return cfg, err
	}
	if err := cfg.Validate(loader.Service(), loader.Env()); err != nil {
		return cfg, err
	}
	return cfg, nil
}

func resolveYAMLPath(env string) (string, error) {
	name := fmt.Sprintf("config.%s.yaml", env)
	candidates := []string{
		filepath.Join("config", name),
		filepath.Join("..", "config", name),
	}

	searched := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		abs, err := filepath.Abs(candidate)
		if err != nil {
			searched = append(searched, candidate)
			continue
		}
		searched = append(searched, abs)
		st, err := os.Stat(abs)
		if err == nil && !st.IsDir() {
			return abs, nil
		}
	}
	return "", fmt.Errorf("config file %s not found; searched: %s", name, strings.Join(searched, ", "))
}

func loadYAML(path string) (*Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}

	var cfg Config
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}
	var trailing any
	if err := dec.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("parse config %s: unexpected trailing YAML document", path)
	}
	return &cfg, nil
}

func (c *Config) applySecrets(s Secrets) error {
	var errs []string

	c.Redis.Host = strings.TrimSpace(s.Redis.Host)
	c.Redis.Password = s.Redis.Password
	if port, err := parsePort("redis.port", s.Redis.Port); err != nil {
		errs = append(errs, err.Error())
	} else {
		c.Redis.Port = port
	}
	if db, err := strconv.Atoi(strings.TrimSpace(s.Redis.DB)); err != nil {
		errs = append(errs, fmt.Sprintf("redis.db: invalid REDIS_DB %q", s.Redis.DB))
	} else {
		c.Redis.DB = db
	}

	c.Postgres.Primary.Host = strings.TrimSpace(s.Postgres.PrimaryHost)
	c.Postgres.Primary.User = strings.TrimSpace(s.Postgres.PrimaryUser)
	c.Postgres.Primary.Password = s.Postgres.PrimaryPassword
	if port, err := parsePort("postgres.primary.port", s.Postgres.PrimaryPort); err != nil {
		errs = append(errs, err.Error())
	} else {
		c.Postgres.Primary.Port = port
	}

	c.Postgres.Replica.Host = strings.TrimSpace(s.Postgres.ReplicaHost)
	c.Postgres.Replica.User = strings.TrimSpace(s.Postgres.ReplicaUser)
	c.Postgres.Replica.Password = s.Postgres.ReplicaPassword
	if port, err := parsePort("postgres.replica.port", s.Postgres.ReplicaPort); err != nil {
		errs = append(errs, err.Error())
	} else {
		c.Postgres.Replica.Port = port
	}

	c.GRPC.APIKey = s.GRPC.APIKey

	endpoint, fromHTTPS := NormalizeOTLPEndpoint(s.Otel.ExporterOTLPEndpoint)
	c.Otel.OTLPEndpoint = endpoint
	c.Otel.ServiceVersion = strings.TrimSpace(s.Otel.ServiceVersion)
	if fromHTTPS {
		c.Otel.OTLPInsecure = false
	}

	if len(errs) == 0 {
		return nil
	}
	return fmt.Errorf("apply secrets:\n%s", strings.Join(errs, "\n"))
}

func parsePort(field, raw string) (int, error) {
	n, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("%s: invalid port %q", field, raw)
	}
	if err := validatePort(field, n); err != nil {
		return 0, err
	}
	return n, nil
}
