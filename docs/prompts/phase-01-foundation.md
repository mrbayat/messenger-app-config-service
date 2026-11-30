# Phase 1 — Foundation, Clean Architecture & Core Infrastructure (`app-config-service`)

## 1. Objective

Build the production-grade foundational skeleton and core infrastructure for **`app-config-service`** (`messenger-app-config-service`), a **pure gRPC**, **CQRS-ready** Go microservice backed by **Dual-Pool PostgreSQL (Primary/Replica)** and **Redis**.

At the end of Phase 1, the service must compile cleanly, pass all unit tests with `-race`, validate configuration/secrets via `confkit`, initialize OpenTelemetry via `otelkit`, connect fail-fast to Redis and PostgreSQL (Primary + Replica), expose gRPC Health (`grpc.health.v1.Health`) and optional gRPC Reflection with full production interceptors, support database migrations via `cmd/migrate`, and ship with production `Makefile`, `Dockerfile`, and `docker-compose.yml`.

---

## 2. Reference Services (Source of Truth for Conventions)

Follow the organization's established conventions from these reference services:

1. **Overall Architecture, Bootstrap, Config/Vault, Observability, gRPC Server, Interceptors & Domain Errors**:
   - `/Users/mrbayat/Workspace/matfa-project/messenger/microservices/1.messenger-chat-group/group-messaging-service`
2. **Dual-Pool PostgreSQL (Primary/Replica CQRS Routing), `UnitOfWork`, Pool Metrics/Slow-Query Tracer & `cmd/migrate`**:
   - `/Users/mrbayat/Workspace/matfa-project/messenger/microservices/1.messenger-chat-group/signal-keys-service`
3. **Group DevOps & Naming Conventions (`7.messenger-configs-group`)**:
   - `/Users/mrbayat/Workspace/matfa-project/messenger/microservices/7.messenger-configs-group/messenger-app-version-service`

---

## 3. Scope & Non-Goals

### In Scope (Phase 1)
- Go module setup (`src/go.mod`, Go `1.25.0`)
- Clean Architecture directory structure prepared for CQRS (`command` / `query`)
- Configuration & Vault secret management (`confkit` + strict YAML + fail-fast validation)
- Observability provider (`otelkit`: traces, metrics, logs)
- Redis client with `rediskit` instrumentation and health check
- Dual-Pool PostgreSQL manager (`Primary` for writes/transactions, `Replica` for reads with `default_transaction_read_only = on`), `pgkit` metrics & tracer, slow-query logging, `Executor` abstraction, and `UnitOfWork` scaffold
- Domain error taxonomy (`Kind`, structured `Error`, `ValidationError`)
- Health check aggregator (`Live` / `Ready`) probing `redis` and `postgres` concurrently
- Pure gRPC server with `grpckit`, keepalive settings, `grpc.health.v1.Health`, optional reflection, and full Unary + Stream interceptor chains (`Recovery`, `Logging`, `Auth`, `Errors`)
- Composition root (`internal/bootstrap`) with LIFO `Lifecycle` graceful shutdown and startup rollback
- Entrypoints: `cmd/server` (including `health` subcommand), `cmd/configcheck`, `cmd/migrate`
- Environment configs: `config/config.{local,develop,qa}.yaml` and `src/.env.example`
- Tooling & DevOps: `Makefile`, `.gitignore`, `.dockerignore`, `devops/dockerfiles/Dockerfile`, `devops/docker-compose.yml`
- Unit tests for domain errors, config loading/validation, postgres config/DSN, health checker, and gRPC interceptors (`auth`, `errors`)

### Out of Scope (Deferred to Later Phases)
- **NO** HTTP/Gin server (pure gRPC only)
- **NO** Kafka, Cassandra, Outbox, or GeoIP
- **NO** domain entities, SQL schema migrations for client configs, or business `.proto` services yet (leave `src/migrations/.gitkeep` and `src/proto/.gitkeep`)
- **NO** integration test suite yet

---

## 4. Service Identity & Naming Standards

| Property | Value |
|---|---|
| Go Module (`src/go.mod`) | `app-config-service` |
| Go Version | `1.25.0` |
| `CONFKIT_SERVICE` / `identity.service_name` | `app-config-service` |
| `otel.service_name` | `app-config-service` |
| `otel.namespace` | `messaging` |
| `postgres.application_name` | `app-config-service` |
| PostgreSQL Database (`primary` & `replica`) | `messenger_app_config` |
| Local gRPC Port (`config.local.yaml`) | `9096` |
| Develop / QA gRPC Port (`config.develop.yaml`, `config.qa.yaml`) | `50051` |
| Docker Binary Names | `app-config-service`, `migrate` |
| Docker Vault Secret File | `/opt/messenger/secrets/app-config-service` (mounted at `/run/secrets/vault_secret_id`) |
| Redis Key Prefix | `appcfg:` |

---

## 5. Target Directory & File Structure

Create the exact structure below. Keep files focused, modular, and clean (prefer small, single-responsibility files).

```text
messenger-app-config-service/
├── .dockerignore
├── .gitignore
├── Makefile
├── config/
│   ├── config.develop.yaml
│   ├── config.local.yaml
│   └── config.qa.yaml
├── devops/
│   ├── docker-compose.yml
│   └── dockerfiles/
│       └── Dockerfile
└── src/
    ├── .env.example
    ├── go.mod
    ├── go.sum
    ├── migrations/
    │   └── .gitkeep
    ├── proto/
    │   └── .gitkeep
    ├── cmd/
    │   ├── configcheck/
    │   │   └── main.go
    │   ├── migrate/
    │   │   └── main.go
    │   └── server/
    │       ├── health.go
    │       └── main.go
    └── internal/
        ├── domain/
        │   └── errors/
        │       ├── errors.go
        │       ├── errors_test.go
        │       ├── validation.go
        │       └── validation_test.go
        ├── application/
        │   ├── health/
        │   │   ├── checker.go
        │   │   └── checker_test.go
        │   ├── identity/
        │   │   └── context.go
        │   └── port/
        │       ├── cache.go
        │       ├── database.go
        │       ├── health.go
        │       └── unit_of_work.go
        ├── infrastructure/
        │   ├── config/
        │   │   ├── config.go
        │   │   ├── config_test.go
        │   │   ├── duration.go
        │   │   ├── load.go
        │   │   ├── mask.go
        │   │   ├── otel.go
        │   │   ├── secrets.go
        │   │   ├── validate.go
        │   │   └── validate_stores.go
        │   ├── observability/
        │   │   └── otel.go
        │   ├── postgres/
        │   │   ├── config.go
        │   │   ├── config_test.go
        │   │   ├── db.go
        │   │   ├── executor.go
        │   │   ├── pool.go
        │   │   ├── stats.go
        │   │   ├── tracer.go
        │   │   └── unit_of_work.go
        │   └── redis/
        │       ├── client.go
        │       ├── config.go
        │       └── keys.go
        ├── interfaces/
        │   └── grpc/
        │       ├── server.go
        │       ├── health/
        │       │   └── handler.go
        │       └── interceptor/
        │           ├── auth.go
        │           ├── auth_test.go
        │           ├── errors.go
        │           ├── errors_test.go
        │           ├── logging.go
        │           ├── recovery.go
        │           └── request_id.go
        └── bootstrap/
            ├── app.go
            ├── grpc.go
            ├── lifecycle.go
            ├── postgres.go
            └── redis.go
```

---

## 6. Architecture & Dependency Rules

Enforce strict Clean Architecture + CQRS boundaries from day one:

1. **`internal/domain`** has **zero** imports from `application`, `infrastructure`, `interfaces`, `bootstrap`, gRPC, SQL, or Redis.
2. **`internal/application`** depends **only** on `internal/domain` and `internal/application/port` (interfaces). Future phases will add `internal/application/command/<usecase>` (writes via Primary / `UnitOfWork`) and `internal/application/query/<usecase>` (reads via Replica / Cache).
3. **`internal/infrastructure`** implements `internal/application/port` interfaces. Keep infrastructure sub-packages decoupled from `internal/infrastructure/config` — each package (`redis`, `postgres`, `observability`) owns its own `Config` struct, and `internal/bootstrap` maps from `infrastructure/config` into each package's config.
4. **`internal/interfaces/grpc`** translates between gRPC transport and `internal/application` ports/use cases. Never leak raw SQL/Redis/internal errors across gRPC boundaries.
5. **`internal/bootstrap`** is the **sole composition root**. It initializes dependencies in deterministic order, registers closers in `Lifecycle` (closed in LIFO order on shutdown), and calls `rollback` if any initialization step fails.

---

## 7. Detailed Implementation Specifications

### 7.1 Go Module (`src/go.mod`)

Use `module app-config-service` and `go 1.25.0`. Core direct dependencies (aligned with `group-messaging-service` and `signal-keys-service`):
- `github.com/matfagroup/confkit v1.1.0`
- `github.com/matfagroup/otelkit v1.1.0`
- `github.com/jackc/pgx/v5 v5.10.0`
- `github.com/golang-migrate/migrate/v4 v4.19.1`
- `github.com/redis/go-redis/v9 v9.21.0`
- `google.golang.org/grpc v1.82.1`
- `google.golang.org/protobuf v1.36.11`
- `google.golang.org/genproto/googleapis/rpc` (for `errdetails.BadRequest`)
- `gopkg.in/yaml.v3 v3.0.1`

Run `go mod tidy` after implementing all files so `go.sum` is clean and complete.

---

### 7.2 Configuration & Secrets (`internal/infrastructure/config` + `config/*.yaml`)

Follow `group-messaging-service/src/internal/infrastructure/config` with Postgres config/secrets adopted from `signal-keys-service`:

1. **`config.go`**:
   - `Config` structs:
     - `ServerConfig`: `BootTimeout`, `ShutdownTimeout`
     - `IdentityConfig`: `ServiceName`, `Environment`
     - `OtelConfig`: `ServiceName`, `Namespace`, `DeploymentEnvironment`, `OTLPInsecure`, `TracesSamplerArg`, plus `yaml:"-"` fields `OTLPEndpoint`, `ServiceVersion`
     - `GRPCConfig`: `Host`, `Port`, `MaxRecvMsgSize`, `MaxSendMsgSize`, `MaxConcurrentStreams`, `ReflectionEnabled`, `KeepaliveTime`, `KeepaliveTimeout`, `KeepaliveMinTime`, `KeepalivePermitWithoutStream`, plus `yaml:"-"` field `APIKey` and `Address() string`
     - `HealthConfig`: `ProbeTimeout`
     - `RedisConfig`: `DialTimeout`, `ReadTimeout`, `WriteTimeout`, `PoolSize`, `MaxRetries`, plus `yaml:"-"` fields `Host`, `Port`, `Password`, `DB` and `Address() string`
     - `PostgresConfig`: `Primary` (`PostgresEndpointConfig`), `Replica` (`PostgresEndpointConfig`), `ApplicationName`, `DefaultQueryTimeout`, `DefaultTransactionTimeout`, `LogSlowQueryDuration`, `EnableQueryLogging`, `EnablePoolStats`
     - `PostgresEndpointConfig`: `Database`, `SSLMode`, `MaxConns`, `MinConns`, `MaxConnLifetime`, `MaxConnIdleTime`, `HealthCheckPeriod`, `ConnectTimeout`, plus `yaml:"-"` fields `Host`, `Port` (`int`), `User`, `Password`
     - Non-YAML metadata: `Secrets Secrets`, `YAMLPath string`

2. **`secrets.go`**:
   - Group structs by Vault path so `confkit.Loader.Into` reads each path once:
     - `PostgresSecrets`:
       - `PrimaryHost` (`vault:"shared/postgres:POSTGRES_PRIMARY_HOST"`)
       - `PrimaryPort` (`vault:"shared/postgres:POSTGRES_PRIMARY_PORT"`)
       - `PrimaryUser` (`vault:"shared/postgres:POSTGRES_PRIMARY_USER"`)
       - `PrimaryPassword` (`vault:"shared/postgres:POSTGRES_PRIMARY_PASSWORD"`)
       - `ReplicaHost` (`vault:"shared/postgres:POSTGRES_REPLICA_HOST"`)
       - `ReplicaPort` (`vault:"shared/postgres:POSTGRES_REPLICA_PORT"`)
       - `ReplicaUser` (`vault:"shared/postgres:POSTGRES_REPLICA_USER"`)
       - `ReplicaPassword` (`vault:"shared/postgres:POSTGRES_REPLICA_PASSWORD"`)
     - `RedisSecrets`: `shared/redis:REDIS_{HOST,PORT,PASSWORD,DB}`
     - `OtelSecrets`: `shared/otel:OTEL_EXPORTER_OTLP_ENDPOINT`, `shared/otel:OTEL_SERVICE_VERSION`
     - `GRPCSecrets`: `self/config:GRPC_API_KEY`

3. **`load.go`**:
   - Resolve `config.<env>.yaml` searching `config/` and `../config/`.
   - Decode YAML strictly (`dec.KnownFields(true)`) and reject trailing YAML documents.
   - Load secrets via `loader.Into(ctx, &secrets)`.
   - Apply secrets (parsing ports & Redis DB, normalizing OTLP endpoint via `NormalizeOTLPEndpoint`; if `https://`, force `OTLPInsecure = false`).
   - Run `cfg.Validate(loader.Service(), loader.Env())`.

4. **`validate.go` & `validate_stores.go`**:
   - Aggregate **all** validation errors at once before returning.
   - Verify `identity.service_name == CONFKIT_SERVICE` and `identity.environment == APP_ENV`.
   - Validate all TCP ports (`1..65535`), positive durations, `otel.traces_sampler_arg` in `[0,1]`, non-empty required secrets (`GRPC_API_KEY`, OTLP endpoint/version, Redis credentials, Postgres primary & replica host/port/user/password).
   - Validate Postgres pool invariants for both `primary` and `replica`: `database` & `sslmode` non-empty, `max_conns >= 1`, `0 <= min_conns <= max_conns`, positive pool/connect/query/transaction/slow-query durations.

5. **`duration.go`, `mask.go`, `otel.go`**:
   - YAML `Duration` wrapper (`time.ParseDuration`), `Mask(value)` (`"**** (%d chars)"`), `NormalizeOTLPEndpoint`, `ClearOTLPProcessEnv`.

6. **YAML Files (`config/config.{local,develop,qa}.yaml`) & `src/.env.example`**:
   - `config.local.yaml`: `environment: local`, `grpc.port: 9096`, `reflection_enabled: true`, `postgres.{primary,replica}.database: messenger_app_config`, `sslmode: disable`, sensible pool sizes (primary `max_conns: 20, min_conns: 2`; replica `max_conns: 40, min_conns: 4`), `enable_pool_stats: false`.
   - `config.develop.yaml`: `environment: develop`, `grpc.port: 50051`, `reflection_enabled: true`, `enable_pool_stats: true`.
   - `config.qa.yaml`: `environment: qa`, `grpc.port: 50051`, `reflection_enabled: false`, `enable_pool_stats: true`.
   - `src/.env.example`: document all local env/secret keys (`POSTGRES_PRIMARY_*`, `POSTGRES_REPLICA_*`, `REDIS_*`, `OTEL_*`, `GRPC_API_KEY`).

---

### 7.3 Domain Errors (`internal/domain/errors`)

Follow `group-messaging-service/src/internal/domain/errors`:
- `Kind` enum: `KindInternal`, `KindValidation`, `KindNotFound`, `KindPermission`, `KindPrecondition`, `KindConflict`, `KindUnavailable`, `KindUnauthenticated`.
- Sentinel errors: `ErrInternal`, `ErrValidation`, `ErrNotFound`, `ErrPermission`, `ErrPrecondition`, `ErrConflict`, `ErrUnavailable`, `ErrUnauthenticated`.
- Structured `Error{Kind, Code, Message, Err}` implementing `Error()`, `Unwrap()`, `Is(target)`.
- Constructors: `New`, `NewWithCode`, `Validation`, `NotFound`, `Permission`, `Precondition`, `Conflict`, `Unavailable`, `Unauthenticated`, and `KindOf(err)`.
- `ValidationError` with `FieldViolation{Field, Description}`, `Add(field, description)`, `Empty()`, `Error()`, `Is(target)`, `Err()`.
- Do **not** copy group-specific errors (`ErrGroupNotFound`, etc.); keep Phase 1 domain errors generic and clean.

---

### 7.4 Application Ports, Identity & Health (`internal/application`)

1. **`port/health.go`**: `HealthStatus{OK,Unhealthy,Up,Down}`, `ComponentHealth`, `HealthReport` (`Healthy() bool`), `HealthProbe{Name, Check}`, `HealthChecker` (`Live()`, `Ready(ctx)`).
2. **`port/cache.go`**: `CacheHealth` (`HealthCheck(ctx) error`, `Close() error`).
3. **`port/database.go`**: `DatabaseHealth` (`HealthCheck(ctx) error`, `Close() error`).
4. **`port/unit_of_work.go`**:
   - Define the CQRS transactional boundary for future write commands:
     ```go
     type TxRepos interface{}

     type UnitOfWork interface {
         Do(ctx context.Context, fn func(ctx context.Context, repos TxRepos) error) error
     }
     ```
   - Keep `TxRepos` clean and minimal in Phase 1 so Phase 2 can add typed repository accessors directly without breaking the `UnitOfWork` contract.
5. **`identity/context.go`**: `WithUserID`, `UserIDFromContext` (for future user-scoped client RPCs).
6. **`health/checker.go`**: Concurrent bounded-timeout readiness probes with per-probe panic recovery, matching `group-messaging-service`.

---

### 7.5 Observability (`internal/infrastructure/observability/otel.go`)

Thin wrapper around `github.com/matfagroup/otelkit` (`New(ctx, Config)` and `Shutdown(ctx)`), matching `group-messaging-service`.

---

### 7.6 Redis Infrastructure (`internal/infrastructure/redis`)

Follow `group-messaging-service/src/internal/infrastructure/redis`:
- `config.go`: `Config` + `Validate()`.
- `client.go`:
  - `goredis.NewClient` with `MaintNotificationsConfig: &maintnotifications.Config{Mode: maintnotifications.ModeDisabled}`.
  - Instrument via `rediskit.Instrument(raw)`.
  - Fail-fast startup `Ping` respecting context deadline or `DialTimeout`.
  - Expose `Raw() *goredis.Client`, `HealthCheck(ctx) error` (compile-time check `var _ port.CacheHealth = (*Client)(nil)`), idempotent `Close() error`.
- `keys.go`: Define shared key namespace prefix (`const keyPrefix = "appcfg:"`) and helper for building consistent Redis keys.

---

### 7.7 Dual-Pool PostgreSQL & CQRS Persistence (`internal/infrastructure/postgres`)

Adopt the exact dual-pool CQRS design from `signal-keys-service/src/internal/infrastructure/persistence/postgres`, refined to stay decoupled from `infrastructure/config`:

1. **`config.go`**:
   - `NodeConfig{Host, Port, User, Password, Database, SSLMode}` (`Port int` or formatted string; be consistent and explicit).
   - `PoolTuning{MaxConns, MinConns, MaxConnLifetime, MaxConnIdleTime, HealthCheckPeriod, ConnectTimeout}`.
   - `QueryConfig{DefaultQueryTimeout, DefaultTransactionTimeout, LogSlowQueryDuration, EnableQueryLogging, EnablePoolStats}`.
   - `Config{ApplicationName, Primary, PrimaryPool, Replica, ReplicaPool, Query}` with `Validate() error` and `PrimaryDSN() string`.

2. **`executor.go`**:
   - Export `Executor` interface (`Exec`, `Query`, `QueryRow`, `SendBatch`, `CopyFrom`) so repository sub-packages under `internal/infrastructure/postgres/<repo>` can accept either `*postgres.DB` (CQRS auto-routing) or `pgx.Tx` (inside `UnitOfWork`).

3. **`pool.go`**:
   - Build primary and replica `pgxpool.Pool` instances using `pgxpool.ParseConfig(dsn)`.
   - Apply pool tuning + `MaxConnLifetimeJitter = MaxConnLifetime / 10`.
   - Set `RuntimeParams["application_name"] = appName`.
   - On **replica pool**, set `RuntimeParams["default_transaction_read_only"] = "on"` (defense-in-depth against accidental writes on the read pool).
   - Attach combined `QueryTracer` (`buildTracer`).
   - Fail-fast `Ping` with `ConnectTimeout`.

4. **`tracer.go`**:
   - `multiTracer` fanning out to `pgkit.NewTracer()` and optional `observabilityTracer` (logs slow queries >= `LogSlowQueryDuration` at `Warn`, or all queries at `Debug` when `EnableQueryLogging` is enabled, including `db.role`, `duration`, `sql`, `error`).

5. **`stats.go`**:
   - `PoolStatSnapshot`, `StatsSnapshot{Primary, Replica}`, and `snapshotPool`.

6. **`db.go`**:
   - Compile-time interface assertions: `var _ Executor = (*DB)(nil)` and `var _ port.DatabaseHealth = (*DB)(nil)`.
   - `New(ctx, cfg)`: creates both pools, registers `pgkit.RecordStats(primary)` and `pgkit.RecordStats(replica)`, optionally starts periodic 30s pool-stats logging goroutine, logs readiness with `slog.InfoContext` + `logkit.Component("postgres")`.
   - **CQRS Routing**:
     - `Exec`, `SendBatch`, `CopyFrom`, `Begin`, `BeginTx`, `WithTx`, `WithTxOptions` → **Primary**.
     - `Query`, `QueryRow` → **Replica** (using `cancellableRows` / `cancellableRow` so query timeout context is canceled on `Close`/`Scan`, never prematurely).
   - Escape hatches: `Primary() *pgxpool.Pool`, `Replica() *pgxpool.Pool`, `Stats() StatsSnapshot`.
   - `WithTxOptions`: panic-safe rollback using `context.Background()` so rollbacks complete even if the caller context expired.
   - `HealthCheck(ctx)` (and `Ping(ctx)`): verifies **both** Primary and Replica pools are reachable.
   - Idempotent `Close()` stopping stats goroutine and closing both pools.

7. **`unit_of_work.go`**:
   - `UnitOfWork` wrapping `*DB`, implementing `port.UnitOfWork` via `db.WithTx(ctx, ...)`.
   - Define `txRepoSet` holding `ex Executor` (ready to instantiate transactional repositories in Phase 2).

---

### 7.8 gRPC Server, Health & Interceptors (`internal/interfaces/grpc`)

Follow `group-messaging-service/src/internal/interfaces/grpc`:

1. **`server.go`**:
   - `ServerConfig` (`APIKey`, `MaxRecvMsgSize`, `MaxSendMsgSize`, `MaxConcurrentStreams`, `ReflectionEnabled`, `KeepaliveTime`, `KeepaliveTimeout`, `KeepaliveMinTime`, `KeepalivePermitWithoutStream`).
   - `NewServer(cfg ServerConfig, checker port.HealthChecker) *gogrpc.Server`:
     - `grpckit.ServerOption()`
     - Message size limits, max concurrent streams, keepalive params & enforcement policy
     - Unary & Stream interceptor chains in exact order:
       1. `Recovery` (outermost — catches panics and returns `codes.Internal`)
       2. `Logging` (ensures/generates `x-request-id`, sets response header, logs completion/rejection/failure with `slog`/`logkit`, suppresses noisy OK health logs)
       3. `Auth` (exempts `/grpc.health.v1.Health/` and `/grpc.reflection.` when enabled; validates `x-api-key` using `subtle.ConstantTimeCompare`; clean helper structure so per-service auth modes like `x-user-id` can be added cleanly in Phase 2)
       4. `Errors` (innermost — maps `domain/errors` to gRPC status codes, attaches `errdetails.BadRequest` for `ValidationError`, maps `context.DeadlineExceeded`/`Canceled`, logs internal errors with `request_id` without leaking raw messages)
     - Register `healthpb.RegisterHealthServer(srv, grpchealth.NewHandler(checker))`.
     - Conditionally register `reflection.Register(srv)` when `cfg.ReflectionEnabled`.

2. **`health/handler.go`**:
   - `Check`: if `req.GetService() == "liveness"` call `checker.Live()`, else `checker.Ready(ctx)`. Map `Healthy()` to `SERVING` / `NOT_SERVING`.
   - `Watch`: return `codes.Unimplemented`.

3. **`interceptor/*`**:
   - `request_id.go`, `recovery.go`, `logging.go`, `auth.go`, `errors.go`.
   - No domain-specific error mappings (no group/fence errors).

---

### 7.9 Bootstrap & Lifecycle (`internal/bootstrap`)

Follow `group-messaging-service/src/internal/bootstrap`:
- **`lifecycle.go`**: Thread-safe LIFO closer registry (`Register(name, fn)`, `CloseAll(ctx)`).
- **`redis.go`**: `initRedis(ctx)` maps `cfg.Redis` -> `redis.Config`, connects, registers closer.
- **`postgres.go`**: `initPostgres(ctx)` maps `cfg.Postgres` -> `postgres.Config`, connects both Primary & Replica pools, initializes `UnitOfWork`, registers closer.
- **`grpc.go`**:
  - `initHealthChecker()`: registers `redis` (`a.redis.HealthCheck`) and `postgres` (`a.postgres.HealthCheck`) probes.
  - `initGRPC()`: opens TCP listener, builds gRPC server, registers graceful-stop closer (falls back to `srv.Stop()` if shutdown context expires).
- **`app.go`**:
  - `Build(ctx, cfg)`: validates `cfg != nil`, initializes Redis → Postgres → HealthChecker → gRPC Server; rolls back all initialized resources on any failure.
  - `Start(ctx)`: starts `grpcServer.Serve(grpcListener)` in a goroutine, waits on `ctx.Done()` or serve error.
  - `Shutdown(ctx)`: calls `lifecycle.CloseAll(ctx)`.

---

### 7.10 Entrypoints (`src/cmd/`)

1. **`cmd/server/main.go`**:
   - If `len(os.Args) > 1 && os.Args[1] == "health"`, exit with `runHealthProbe()`.
   - Load config with `confkit.OptionsFromEnv()` -> `confkit.New` -> `config.Load` -> `loader.RevokeSelf` -> `config.ClearOTLPProcessEnv()`.
   - Initialize `observability.New(bootCtx, ...)`.
   - Build app via `bootstrap.Build(bootCtx, cfg)` (shutdown OTel on failure).
   - Install panic recovery guard.
   - Listen for `SIGINT`/`SIGTERM`, run `app.Start(runCtx)`, then execute graceful `shutdown(app, provider, cfg.Server.ShutdownTimeout.Duration())`.

2. **`cmd/server/health.go`**:
   - Standalone gRPC health probe client (`GRPC_HOST` default `127.0.0.1`, `GRPC_PORT` default `50051`, 3s timeout) calling `grpc.health.v1.Health/Check` and returning `0` on `SERVING`, `1` otherwise.

3. **`cmd/configcheck/main.go`**:
   - Loads config + Vault secrets, prints `reads`, revokes Vault token, clears OTLP env, prints `yaml_path`, raw YAML, and masked secrets (`Postgres` primary/replica, `Redis`, `Otel`, `GRPC.APIKey`).

4. **`cmd/migrate/main.go`**:
   - Adopt from `signal-keys-service/src/cmd/migrate/main.go`:
   - Flags: `-path` (default `file://migrations`), `-cmd` (`up | down | goto | version | force`), `-arg`.
   - Loads config via `confkit`, revokes Vault token, builds `postgres.Config` from `cfg.Postgres`, runs `golang-migrate` against `pgCfg.PrimaryDSN()`.

---

### 7.11 Makefile & DevOps

1. **`Makefile`**:
   - Targets: `build`, `build-migrate`, `run`, `configcheck`, `health`, `test`, `vet`, `fmt`, `proto`, `migrate-up`, `migrate-down`, `migrate-version`, `migrate-force`, `migrate-goto`, `clean`.
   - `BINARY := bin/app-config-service`, `MIGRATE_BINARY := bin/migrate`.
   - `health` defaults `GRPC_PORT` to `9096`.
   - `test` runs `cd src && go test -race -count=1 ./...`.

2. **`devops/dockerfiles/Dockerfile`**:
   - Multi-stage build using `registry.hamdocker.ir/matfa/docker-images/golang:1.25.0` and `registry.hamdocker.ir/matfa/docker-images/alpine:3.20-tools`.
   - `ENV GOPROXY=https://mirror.abrha.net/repository/go/,direct`.
   - Build static binaries: `app-config-service` (`./cmd/server`) and `migrate` (`./cmd/migrate`).
   - Copy `migrations/` and `config/config.*.yaml` (removing `config.local.yaml`).
   - `EXPOSE 50051`, `CMD ["./app-config-service"]`.

3. **`devops/docker-compose.yml`**:
   - Service `app-config-service`: `APPLICATION_IMAGE`, `restart: always`, `shared_network`, `confkit` env vars, gRPC healthcheck `["CMD", "./app-config-service", "health"]`, secret `app_config_secret_id` -> `/run/secrets/vault_secret_id`.
   - Service `app-config-migrate`: `APPLICATION_IMAGE`, `container_name: app-config-migrate`, `restart: "no"`, `command: ["./migrate", "-cmd", "up", "-path", "file://migrations"]`, same network/env/secret.
   - External secret file: `/opt/messenger/secrets/app-config-service`.

4. **`.gitignore` & `.dockerignore`**:
   - Match `group-messaging-service` conventions (ignore `bin/`, `.env`, `.env.*` except `.env.example`, `secrets/`, coverage artifacts, editor files, etc.).

---

## 8. Unit Tests Required in Phase 1

Write fast, deterministic, race-free unit tests (no live Postgres/Redis/Vault required):

1. `internal/domain/errors/errors_test.go` & `validation_test.go`:
   - `Is`, `Unwrap`, `KindOf`, `NewWithCode`, `ValidationError` formatting/emptiness/sentinel matching.
2. `internal/infrastructure/config/config_test.go`:
   - Valid config passes `Validate`; mismatched `service_name`/`environment` fails; invalid ports/durations/pool invariants (`min_conns > max_conns`, `max_conns < 1`) fail; unknown YAML fields fail; `NormalizeOTLPEndpoint` and `Mask` behavior.
3. `internal/infrastructure/postgres/config_test.go`:
   - `Config.Validate()` checks for missing primary/replica fields and pool invariants; `PrimaryDSN()` URL-encoding (including special characters in passwords and `application_name`/`sslmode`).
4. `internal/application/health/checker_test.go`:
   - `Live()` returns OK; `Ready()` returns OK when all probes pass, Unhealthy when any probe errors, recovers from panicking probe, respects probe timeout.
5. `internal/interfaces/grpc/interceptor/auth_test.go` & `errors_test.go`:
   - Health & reflection exemption (and reflection blocked when disabled), missing/wrong/valid `x-api-key` (constant-time check), unary & stream paths.
   - Mapping every `domain/errors.Kind` to expected `codes.Code`, `ValidationError` -> `codes.InvalidArgument` with `errdetails.BadRequest`, context `DeadlineExceeded`/`Canceled`, unknown errors -> `codes.Internal` without leaking details.

---

## 9. Coding Standards & Constraints

- No `fmt.Println` / `log.Print` in `internal/` packages — always use structured `slog` + `logkit`.
- Never log secrets, passwords, DSNs with passwords, or API keys.
- No global mutable singletons for DB, Redis, or config — pass dependencies explicitly via constructors.
- Keep every file clean, idiomatic Go, well-factored, and free of unused code or dead abstractions.
- Preserve strict `gofmt -s` formatting and pass `go vet ./...` with zero warnings.

---

## 10. Verification Checklist (Definition of Done)

Before reporting completion for review, verify all of the following succeed with zero errors:

```bash
cd src && go mod tidy
make fmt
make vet
make test
make build
make build-migrate
```

Ensure:
- `git status` contains only the intended Phase 1 files (no build binaries in `bin/` committed, no `.env` committed).
- All unit tests pass under `-race`.
- Both `bin/app-config-service` and `bin/migrate` build cleanly.
