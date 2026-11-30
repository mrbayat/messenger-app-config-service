# Phase 2 — Database Schema, Migrations, Domain Models & PostgreSQL Repositories

> Service: `app-config-service` (`messenger-app-config-service`)
> Database: PostgreSQL (`messenger_app_config`)
> Architecture: Clean Architecture + CQRS (Primary/Replica) + Unit of Work
> Prerequisite: Phase 1 foundation (`main` at `bb59984`)

---

## 1. Objective

Implement the complete PostgreSQL persistence layer for the Client Config Service:

1. SQL migrations (`up` and `down`) for all 6 core tables, version sequence, constraints, indexes, and DB-level immutability trigger.
2. Pure Go domain entities and value objects (`Platform`, `BundleStatus`, `Bundle`, `Setting`, `Revision`, `ActiveVersion`, `FeatureFlagDefinition`, `FeatureFlag`).
3. Application-layer repository port interfaces and typed `port.TxRepos`.
4. PostgreSQL repository implementations using `postgres.Executor` (automatic CQRS routing via `*postgres.DB` and transactional Primary execution via `pgx.Tx`).
5. PostgreSQL error translation into `internal/domain/errors`.
6. Unit tests (and optional integration test helpers guarded by env var) + migration verification.

---

## 2. Out of Scope for Phase 2

Do **NOT** implement the following in Phase 2 (they belong to Phases 3–5):

- Business Use Cases (Create/Update/Publish/Rollback/GetActiveClientConfig) — Phase 3
- JSON Deep Merge (`all` + platform) and Config JSON Schema Validator — Phase 3
- Redis Cache implementation and invalidation — Phase 4
- Proto definitions, gRPC handlers, and `bootstrap` wiring of use cases — Phase 5
- Seed data inside migrations (migrations are schema-only)

---

## 3. Architectural Decisions (Locked)

1. **Per-platform published bundles**:
   - A `draft` bundle has `platform = NULL` and holds per-platform draft settings in `config_settings` (`all`, `android`, `ios`, `web`, `desktop`).
   - Publishing a draft for target platforms creates one independent `published` row in `config_bundles` per target platform, with `platform` set to that client platform, `source_bundle_id` pointing to the source draft, a unique monotonic `version` from `config_bundle_version_seq`, and the final merged JSONB snapshot in `config`.
2. **Optimistic locking on drafts**:
   - `config_bundles` has `lock_version INTEGER NOT NULL DEFAULT 0` and `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`.
   - Draft updates check `WHERE id = $1 AND status = 'draft' AND lock_version = $2` and increment `lock_version = lock_version + 1`. Zero affected rows must return `errors.KindConflict` (or `KindNotFound`/`KindPrecondition` as appropriate).
3. **DB-level immutability**:
   - A PostgreSQL `BEFORE UPDATE OR DELETE` trigger on `config_bundles` blocks any modification of `config`, `version`, `platform`, `source_bundle_id`, `published_at`, or deletion when `OLD.status = 'published'`.
   - The only allowed `UPDATE` on a `published` row is transitioning `status` from `'published'` to `'archived'` (and updating `updated_at`), **only if** the bundle is not currently referenced in `config_active_versions`.
4. **CQRS via `postgres.Executor`**:
   - Repositories depend on `postgres.Executor` (already defined in `src/internal/infrastructure/postgres/executor.go`).
   - Outside a transaction, repositories receive `*postgres.DB` (reads go to Replica, writes go to Primary).
   - Inside `UnitOfWork.Do`, `txRepoSet` constructs repositories with `pgx.Tx` (all reads and writes run on Primary inside the transaction).
5. **No raw DB errors leaked**:
   - `pgx.ErrNoRows` and `*pgconn.PgError` must be translated to `internal/domain/errors` in the repository layer.

---

## 4. Target Directory & File Layout

```text
src/
├── migrations/
│   ├── 000001_init_schema.up.sql
│   └── 000001_init_schema.down.sql
└── internal/
    ├── domain/
    │   └── config/
    │       ├── platform.go
    │       ├── platform_test.go
    │       ├── bundle.go
    │       ├── setting.go
    │       ├── revision.go
    │       ├── active_version.go
    │       └── feature_flag.go
    ├── application/
    │   └── port/
    │       ├── unit_of_work.go          # update TxRepos to typed interface
    │       └── repository.go            # all 5 repository port interfaces
    └── infrastructure/
        └── postgres/
            ├── unit_of_work.go          # update txRepoSet to implement port.TxRepos
            └── repo/
                ├── errors.go
                ├── errors_test.go
                ├── bundle_repo.go
                ├── setting_repo.go
                ├── revision_repo.go
                ├── active_version_repo.go
                └── feature_flag_repo.go
```

Remove `src/migrations/.gitkeep` once `000001_init_schema.{up,down}.sql` are added.

---

## 5. Detailed Specifications

### 5.1 SQL Migrations (`src/migrations/000001_init_schema.{up,down}.sql`)

`000001_init_schema.up.sql` must create, in dependency order:

1. **Sequence**:
   ```sql
   CREATE SEQUENCE config_bundle_version_seq AS BIGINT START WITH 1 INCREMENT BY 1 NO CYCLE;
   ```

2. **Table `config_bundles`**:
   - `id UUID PRIMARY KEY DEFAULT gen_random_uuid()`
   - `version BIGINT NOT NULL UNIQUE DEFAULT nextval('config_bundle_version_seq')`
   - `platform VARCHAR(20)` — nullable for `draft`, required for `published`/`archived`
   - `source_bundle_id UUID REFERENCES config_bundles(id) ON DELETE SET NULL`
   - `config JSONB NOT NULL DEFAULT '{}'::jsonb`
   - `status VARCHAR(20) NOT NULL DEFAULT 'draft'`
   - `description TEXT NOT NULL DEFAULT ''`
   - `lock_version INTEGER NOT NULL DEFAULT 0`
   - `created_by UUID`
   - `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
   - `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
   - `published_at TIMESTAMPTZ`
   - Constraints:
     - `chk_config_bundles_status`: `status IN ('draft', 'published', 'archived')`
     - `chk_config_bundles_platform`: `platform IS NULL OR platform IN ('android', 'ios', 'web', 'desktop')`
     - `chk_config_bundles_platform_by_status`: `(status = 'draft' AND platform IS NULL) OR (status IN ('published', 'archived') AND platform IS NOT NULL)`
     - `chk_config_bundles_config_object`: `jsonb_typeof(config) = 'object'`
     - `chk_config_bundles_published_at`: `(status = 'published' AND published_at IS NOT NULL) OR status <> 'published'`
     - `chk_config_bundles_lock_version`: `lock_version >= 0`
   - Indexes:
     - `idx_config_bundles_status` on `(status)`
     - `idx_config_bundles_platform_status` on `(platform, status, version DESC)`
     - `idx_config_bundles_created_at` on `(created_at DESC)`
     - `idx_config_bundles_source_bundle_id` on `(source_bundle_id)` WHERE `source_bundle_id IS NOT NULL`

3. **Table `config_settings`**:
   - `id UUID PRIMARY KEY DEFAULT gen_random_uuid()`
   - `bundle_id UUID NOT NULL REFERENCES config_bundles(id) ON DELETE CASCADE`
   - `platform VARCHAR(20) NOT NULL`
   - `config JSONB NOT NULL DEFAULT '{}'::jsonb`
   - `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
   - `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
   - Constraints:
     - `uq_config_settings_bundle_platform` UNIQUE `(bundle_id, platform)`
     - `chk_config_settings_platform`: `platform IN ('all', 'android', 'ios', 'web', 'desktop')`
     - `chk_config_settings_config_object`: `jsonb_typeof(config) = 'object'`
   - Index: `idx_config_settings_bundle_id` on `(bundle_id)`

4. **Table `config_revisions`**:
   - `id UUID PRIMARY KEY DEFAULT gen_random_uuid()`
   - `bundle_id UUID NOT NULL REFERENCES config_bundles(id) ON DELETE CASCADE`
   - `revision_number INTEGER NOT NULL`
   - `config JSONB NOT NULL`
   - `changed_by UUID`
   - `description TEXT NOT NULL DEFAULT ''`
   - `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
   - Constraints:
     - `uq_config_revisions_bundle_number` UNIQUE `(bundle_id, revision_number)`
     - `chk_config_revisions_number`: `revision_number > 0`
     - `chk_config_revisions_config_object`: `jsonb_typeof(config) = 'object'`
   - Index: `idx_config_revisions_bundle_created` on `(bundle_id, revision_number DESC)`

5. **Table `config_active_versions`**:
   - `platform VARCHAR(20) PRIMARY KEY`
   - `bundle_id UUID NOT NULL REFERENCES config_bundles(id) ON DELETE RESTRICT`
   - `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
   - Constraint: `chk_config_active_versions_platform`: `platform IN ('android', 'ios', 'web', 'desktop')`
   - Index: `idx_config_active_versions_bundle_id` on `(bundle_id)`

6. **Table `feature_flag_definitions`**:
   - `id UUID PRIMARY KEY DEFAULT gen_random_uuid()`
   - `title VARCHAR(150) NOT NULL`
   - `flag_key VARCHAR(150) NOT NULL UNIQUE`
   - `description TEXT NOT NULL DEFAULT ''`
   - `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
   - `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`

7. **Table `feature_flags`**:
   - `id UUID PRIMARY KEY DEFAULT gen_random_uuid()`
   - `definition_id UUID NOT NULL REFERENCES feature_flag_definitions(id) ON DELETE RESTRICT`
   - `is_enabled BOOLEAN NOT NULL DEFAULT FALSE`
   - `platforms JSONB NOT NULL DEFAULT '["android", "ios", "web", "desktop"]'::jsonb`
   - `created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
   - `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`
   - Constraints:
     - `uq_feature_flags_definition` UNIQUE `(definition_id)`
     - `chk_feature_flags_platforms_array`: `jsonb_typeof(platforms) = 'array'`

8. **Immutability Trigger on `config_bundles`**:
   - Function `enforce_config_bundle_immutability()` (`RETURNS TRIGGER`):
     - On `DELETE`: if `OLD.status = 'published'`, `RAISE EXCEPTION 'published config bundle cannot be deleted' USING ERRCODE = 'P0001'`.
     - On `UPDATE`: if `OLD.status = 'published'`:
       - Reject if any of `version`, `platform`, `source_bundle_id`, `config`, `published_at`, `created_by`, `created_at` changed (`IS DISTINCT FROM`).
       - Reject if `NEW.status` is not `'archived'`.
       - Reject if `EXISTS (SELECT 1 FROM config_active_versions WHERE bundle_id = OLD.id)` (active bundle cannot be archived).
       - Otherwise allow (updating `status = 'archived'` and `updated_at`).
   - Trigger `trg_config_bundles_immutability` `BEFORE UPDATE OR DELETE ON config_bundles FOR EACH ROW EXECUTE FUNCTION enforce_config_bundle_immutability()`.

`000001_init_schema.down.sql` must cleanly drop the trigger, function, tables in reverse dependency order (`feature_flags`, `feature_flag_definitions`, `config_active_versions`, `config_revisions`, `config_settings`, `config_bundles`), and `config_bundle_version_seq`.

---

### 5.2 Domain Models (`src/internal/domain/config/`)

Pure Go only — zero imports from `pgx`, `redis`, `grpc`, or `infrastructure`. Use `github.com/google/uuid` (add to `go.mod` if not present) and `encoding/json` (`json.RawMessage`).

- **`platform.go`**:
  - `type Platform string`
  - Constants: `PlatformAll = "all"`, `PlatformAndroid = "android"`, `PlatformIOS = "ios"`, `PlatformWeb = "web"`, `PlatformDesktop = "desktop"`.
  - Methods/helpers: `IsValid() bool` (any of the 5), `IsClientPlatform() bool` (excludes `all`), `ParsePlatform(string) (Platform, error)`, `ParseClientPlatform(string) (Platform, error)`, `AllClientPlatforms() []Platform`.
- **`bundle.go`**:
  - `type BundleStatus string` (`StatusDraft`, `StatusPublished`, `StatusArchived`) + `IsValid() bool`.
  - `type Bundle struct` with: `ID uuid.UUID`, `Version int64`, `Platform *Platform`, `SourceBundleID *uuid.UUID`, `Config json.RawMessage`, `Status BundleStatus`, `Description string`, `LockVersion int32`, `CreatedBy *uuid.UUID`, `CreatedAt time.Time`, `UpdatedAt time.Time`, `PublishedAt *time.Time`.
  - Helper `ETag() string` returning `fmt.Sprintf("\"config-%d\"", b.Version)`.
- **`setting.go`**:
  - `type Setting struct` with: `ID uuid.UUID`, `BundleID uuid.UUID`, `Platform Platform`, `Config json.RawMessage`, `CreatedAt time.Time`, `UpdatedAt time.Time`.
- **`revision.go`**:
  - `type Revision struct` with: `ID uuid.UUID`, `BundleID uuid.UUID`, `RevisionNumber int32`, `Config json.RawMessage`, `ChangedBy *uuid.UUID`, `Description string`, `CreatedAt time.Time`.
- **`active_version.go`**:
  - `type ActiveVersion struct` with: `Platform Platform`, `BundleID uuid.UUID`, `UpdatedAt time.Time`.
- **`feature_flag.go`**:
  - `type FeatureFlagDefinition struct` (`ID`, `Title`, `FlagKey`, `Description`, `CreatedAt`, `UpdatedAt`).
  - `type FeatureFlag struct` (`ID`, `DefinitionID`, `IsEnabled`, `Platforms []Platform`, `CreatedAt`, `UpdatedAt`).
  - `type FeatureFlagWithDefinition struct` combining both for publish/admin reads.

---

### 5.3 Application Ports (`src/internal/application/port/`)

1. **`repository.go`**:
   Define clean, minimal interfaces (no ORM-style bloat):
   - `BundleRepository`:
     - `CreateDraft(ctx, *config.Bundle) (*config.Bundle, error)`
     - `CreatePublished(ctx, *config.Bundle) (*config.Bundle, error)`
     - `GetByID(ctx, id uuid.UUID) (*config.Bundle, error)`
     - `GetByVersion(ctx, version int64) (*config.Bundle, error)`
     - `ListPublished(ctx, platform *config.Platform, limit, offset int) ([]*config.Bundle, error)`
     - `TouchDraftWithLock(ctx, id uuid.UUID, expectedLockVersion int32, description *string) (*config.Bundle, error)` (increments `lock_version` and `updated_at`; returns `KindConflict` on mismatch)
     - `Archive(ctx, id uuid.UUID) error`
   - `SettingRepository`:
     - `Upsert(ctx, *config.Setting) (*config.Setting, error)`
     - `GetByBundleAndPlatform(ctx, bundleID uuid.UUID, platform config.Platform) (*config.Setting, error)`
     - `ListByBundleID(ctx, bundleID uuid.UUID) ([]*config.Setting, error)`
     - `DeleteByBundleAndPlatform(ctx, bundleID uuid.UUID, platform config.Platform) error`
   - `RevisionRepository`:
     - `Create(ctx, *config.Revision) (*config.Revision, error)`
     - `NextRevisionNumber(ctx, bundleID uuid.UUID) (int32, error)`
     - `ListByBundleID(ctx, bundleID uuid.UUID, limit, offset int) ([]*config.Revision, error)`
   - `ActiveVersionRepository`:
     - `GetByPlatform(ctx, platform config.Platform) (*config.ActiveVersion, error)`
     - `GetActiveBundleByPlatform(ctx, platform config.Platform) (*config.Bundle, error)` (single JOIN query returning the active `published` bundle for the platform)
     - `ListAll(ctx) ([]*config.ActiveVersion, error)`
     - `Upsert(ctx, platform config.Platform, bundleID uuid.UUID) (*config.ActiveVersion, error)`
   - `FeatureFlagRepository`:
     - `CreateDefinition(ctx, *config.FeatureFlagDefinition) (*config.FeatureFlagDefinition, error)`
     - `GetDefinitionByID(ctx, id uuid.UUID) (*config.FeatureFlagDefinition, error)`
     - `GetDefinitionByKey(ctx, flagKey string) (*config.FeatureFlagDefinition, error)`
     - `ListDefinitions(ctx) ([]*config.FeatureFlagDefinition, error)`
     - `UpdateDefinition(ctx, *config.FeatureFlagDefinition) (*config.FeatureFlagDefinition, error)`
     - `UpsertFlag(ctx, *config.FeatureFlag) (*config.FeatureFlag, error)`
     - `GetFlagByDefinitionID(ctx, definitionID uuid.UUID) (*config.FeatureFlag, error)`
     - `ListAllWithDefinitions(ctx) ([]*config.FeatureFlagWithDefinition, error)`

2. **`unit_of_work.go`**:
   Update `TxRepos` from `interface{}` to:
   ```go
   type TxRepos interface {
       Bundles() BundleRepository
       Settings() SettingRepository
       Revisions() RevisionRepository
       ActiveVersions() ActiveVersionRepository
       FeatureFlags() FeatureFlagRepository
   }
   ```

---

### 5.4 PostgreSQL Repositories (`src/internal/infrastructure/postgres/repo/`)

- **`errors.go`**:
  - `mapPGError(err error, resource string) error`:
    - `nil` → `nil`
    - `errors.Is(err, pgx.ErrNoRows)` → `domerr.NotFound(...)`
    - `*pgconn.PgError`:
      - `23505` (`unique_violation`) → `domerr.Conflict(...)`
      - `23503` (`foreign_key_violation`) → `domerr.Precondition(...)`
      - `23514` (`check_violation`) → `domerr.Validation(...)`
      - `22P02` (`invalid_text_representation`) → `domerr.Validation(...)`
      - `P0001` (`raise_exception`, immutability trigger) → `domerr.Precondition(...)`
    - fallback → `domerr.New(domerr.KindInternal, ...)` wrapping `err`.
- **All 5 repository implementations**:
  - Accept `postgres.Executor` in constructor (`NewBundleRepo(ex postgres.Executor)`).
  - Use explicit column lists in every `SELECT` and `RETURNING` clause (never `SELECT *`).
  - Keep every file under 200 lines and clean, idiomatic Go.
  - Validate `limit`/`offset` bounds defensively (e.g. default limit 50, max 200, offset >= 0).
  - Always close `pgx.Rows` (`defer rows.Close()`) and check `rows.Err()`.
- **Update `src/internal/infrastructure/postgres/unit_of_work.go`**:
  - Wire `txRepoSet` to return the 5 repos constructed with `tx` (implementing `port.TxRepos`).

---

## 6. Testing & Verification

1. **Unit tests**:
   - `internal/domain/config/platform_test.go`: valid/invalid platforms, `IsClientPlatform`, `ParsePlatform`, `ParseClientPlatform`, `Bundle.ETag()`.
   - `internal/infrastructure/postgres/repo/errors_test.go`: `pgx.ErrNoRows`, `23505`, `23503`, `23514`, `22P02`, `P0001`, unknown error → verify `domerr.KindOf(err)`.
2. **Build & static checks**:
   - `cd src && go vet ./...`
   - `cd src && go test -race ./...`
   - `make build && make build-migrate`
3. **Migration check** (if local PostgreSQL is available, verify `migrate up` → `migrate down` → `migrate up`).

---

## 7. Definition of Done

- [ ] `000001_init_schema.up.sql` and `.down.sql` implement all 6 tables, sequence, constraints, indexes, and immutability trigger.
- [ ] `internal/domain/config` has zero infrastructure imports.
- [ ] `port.TxRepos` and all 5 repository interfaces are defined in `internal/application/port`.
- [ ] All 5 PostgreSQL repositories use `postgres.Executor` and explicit column lists.
- [ ] `UnitOfWork` exposes all 5 transactional repositories via `port.TxRepos`.
- [ ] PG error mapping translates all constraint/not-found/trigger errors to `internal/domain/errors`.
- [ ] `go vet ./...`, `go test -race ./...`, `make build`, and `make build-migrate` all pass cleanly.
