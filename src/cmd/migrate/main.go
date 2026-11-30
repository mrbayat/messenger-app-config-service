package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"time"

	"github.com/golang-migrate/migrate/v4"
	pgmigrate "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/matfagroup/confkit"

	"app-config-service/internal/bootstrap"
	"app-config-service/internal/infrastructure/config"
)

const migrateConfigTimeout = 60 * time.Second

func main() {
	var (
		migrationsPath = flag.String("path", "file://migrations", "migrations source URL (e.g. file://migrations)")
		command        = flag.String("cmd", "up", "command: up | down | goto | version | force")
		arg            = flag.String("arg", "", "command argument (e.g. version number / steps)")
	)
	flag.Parse()

	cfg, err := loadAndRevoke()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}

	pgCfg := bootstrap.MapPostgresConfig(cfg.Postgres)
	if err := pgCfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to validate postgres config: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("migrate: cmd=%s yaml=%s target=%s:%d/%s (primary)\n",
		*command, cfg.YAMLPath,
		cfg.Postgres.Primary.Host, cfg.Postgres.Primary.Port, cfg.Postgres.Primary.Database)

	connCfg, err := pgx.ParseConfig(pgCfg.PrimaryDSN())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to parse postgres DSN: %v\n", err)
		os.Exit(1)
	}
	connCfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	sqlDB := stdlib.OpenDB(*connCfg)
	defer func() { _ = sqlDB.Close() }()

	driver, err := pgmigrate.WithInstance(sqlDB, &pgmigrate.Config{})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize postgres migration driver: %v\n", err)
		os.Exit(1)
	}

	m, err := migrate.NewWithDatabaseInstance(*migrationsPath, cfg.Postgres.Primary.Database, driver)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize migrator: %v\n", err)
		os.Exit(1)
	}
	defer func() { _, _ = m.Close() }()

	switch *command {
	case "up":
		err := m.Up()
		if err != nil && err != migrate.ErrNoChange {
			exitErr(err)
		}
		if err == migrate.ErrNoChange {
			fmt.Println("migrate: no change")
		} else {
			v, dirty, _ := m.Version()
			fmt.Printf("migrate: applied successfully version=%d dirty=%t\n", v, dirty)
		}
	case "down":
		var err error
		if *arg == "" {
			err = m.Down()
		} else {
			steps, ok := parseRequiredInt(*arg)
			if !ok || steps <= 0 {
				usageAndExit()
			}
			err = m.Steps(-steps)
		}
		if err != nil && err != migrate.ErrNoChange {
			exitErr(err)
		}
	case "goto":
		v, ok := parseRequiredInt(*arg)
		if !ok || v < 0 {
			usageAndExit()
		}
		if err := m.Migrate(uint(v)); err != nil && err != migrate.ErrNoChange {
			exitErr(err)
		}
	case "version":
		v, dirty, err := m.Version()
		if err == migrate.ErrNilVersion {
			fmt.Println("version=0 dirty=false")
			return
		}
		if err != nil {
			exitErr(err)
		}
		fmt.Printf("version=%d dirty=%t\n", v, dirty)
	case "force":
		v, ok := parseRequiredInt(*arg)
		if !ok {
			usageAndExit()
		}
		if err := m.Force(v); err != nil {
			exitErr(err)
		}
	default:
		usageAndExit()
	}
}

func loadAndRevoke() (*config.Config, error) {
	opts, err := confkit.OptionsFromEnv()
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), migrateConfigTimeout)
	defer cancel()

	loader, err := confkit.New(ctx, opts)
	if err != nil {
		return nil, err
	}
	defer func() { _ = loader.Close() }()

	cfg, loadErr := config.Load(ctx, loader)
	revokeErr := loader.RevokeSelf(ctx)
	config.ClearOTLPProcessEnv()

	if loadErr != nil {
		if revokeErr != nil {
			return nil, fmt.Errorf("load: %w; revoke: %v", loadErr, revokeErr)
		}
		return nil, loadErr
	}
	if revokeErr != nil {
		return nil, fmt.Errorf("revoke: %w", revokeErr)
	}
	slog.Info("migrate loaded yaml", "path", cfg.YAMLPath)
	return cfg, nil
}

func usageAndExit() {
	fmt.Fprintln(os.Stderr, "Usage: go run ./cmd/migrate -cmd <up|down|goto|version|force> [-arg N] [-path file://migrations]")
	os.Exit(2)
}

func exitErr(err error) {
	fmt.Fprintf(os.Stderr, "Migration error: %v\n", err)
	os.Exit(1)
}

func parseRequiredInt(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	i, err := strconv.Atoi(s)
	return i, err == nil
}
