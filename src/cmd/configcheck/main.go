package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/matfagroup/confkit"

	"app-config-service/internal/infrastructure/config"
)

const configCheckTimeout = 60 * time.Second

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "configcheck failed: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), configCheckTimeout)
	defer cancel()

	opts, err := confkit.OptionsFromEnv()
	if err != nil {
		return fmt.Errorf("confkit options: %w", err)
	}
	loader, err := confkit.New(ctx, opts)
	if err != nil {
		return fmt.Errorf("confkit init: %w", err)
	}
	defer func() { _ = loader.Close() }()

	cfg, loadErr := config.Load(ctx, loader)
	fmt.Printf("reads: %d\n", loader.SecretReads())

	revokeErr := loader.RevokeSelf(ctx)
	config.ClearOTLPProcessEnv()

	if loadErr != nil {
		if revokeErr != nil {
			return fmt.Errorf("load: %w; revoke: %v", loadErr, revokeErr)
		}
		return loadErr
	}
	if revokeErr != nil {
		return fmt.Errorf("revoke: %w", revokeErr)
	}

	raw, err := os.ReadFile(cfg.YAMLPath)
	if err != nil {
		return fmt.Errorf("read yaml: %w", err)
	}

	fmt.Printf("yaml_path: %s\n", cfg.YAMLPath)
	fmt.Println("--- public yaml ---")
	fmt.Print(string(raw))
	fmt.Println("--- secrets ---")
	printSecret("Postgres.PrimaryHost", cfg.Secrets.Postgres.PrimaryHost)
	printSecret("Postgres.PrimaryPort", cfg.Secrets.Postgres.PrimaryPort)
	printSecret("Postgres.PrimaryUser", cfg.Secrets.Postgres.PrimaryUser)
	printSecret("Postgres.PrimaryPassword", cfg.Secrets.Postgres.PrimaryPassword)
	printSecret("Postgres.ReplicaHost", cfg.Secrets.Postgres.ReplicaHost)
	printSecret("Postgres.ReplicaPort", cfg.Secrets.Postgres.ReplicaPort)
	printSecret("Postgres.ReplicaUser", cfg.Secrets.Postgres.ReplicaUser)
	printSecret("Postgres.ReplicaPassword", cfg.Secrets.Postgres.ReplicaPassword)
	printSecret("Redis.Host", cfg.Secrets.Redis.Host)
	printSecret("Redis.Port", cfg.Secrets.Redis.Port)
	printSecret("Redis.Password", cfg.Secrets.Redis.Password)
	printSecret("Redis.DB", cfg.Secrets.Redis.DB)
	printSecret("Otel.ExporterOTLPEndpoint", cfg.Secrets.Otel.ExporterOTLPEndpoint)
	printSecret("Otel.ServiceVersion", cfg.Secrets.Otel.ServiceVersion)
	printSecret("GRPC.APIKey", cfg.Secrets.GRPC.APIKey)
	fmt.Println("revoked: ok")
	return nil
}

func printSecret(name, value string) {
	fmt.Printf("%s: %s\n", name, config.Mask(value))
}
