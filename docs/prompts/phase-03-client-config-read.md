# Phase 3 — Read Path Application Layer (`GetActiveClientConfig`)

> Service: `app-config-service` (`messenger-app-config-service`)
> Prerequisites: Phase 1 (foundation) and Phase 2 (schema, domain models, repositories, `queryRowWrite`) are committed on `main`. Migrations `000008` and `000009` are committed.
> Architecture: Clean Architecture + CQRS (reads go to Replica through `*postgres.DB`).

---

## 1. Objective

Implement the application-layer read use case that returns the active published Config Bundle for a client platform, with ETag-based "not modified" support.

This phase is **read-only**. There are no write APIs, no publish flow, and no Redis cache yet.

---

## 2. Scope

### In scope

1. `application/clientconfig` package with the `GetActive` use case.
2. Input and output DTOs owned by the application layer.
3. Typed errors from `internal/domain/errors` for every failure path.
4. Unit tests with an in-memory fake of `port.ActiveVersionRepository`.

### Out of scope (do NOT implement in this phase)

- Any write use case (create, update, publish, rollback, revisions, feature flag management).
- Deep merge of `all` and platform settings, and the Config JSON validator. These are needed only for the write path, which comes later.
- Redis cache (Phase 4).
- Proto definitions, gRPC handlers, and bootstrap wiring of the use case (Phase 5).
- Any new migration.
- Any dependency on `identity` (the client endpoint is anonymous; the gateway handles authentication).
- Any dependency on `port.UnitOfWork` (this is a read path and must not open a transaction).

---

## 3. Architectural Rules for This Phase

1. The use case depends **only** on `port.ActiveVersionRepository` (interface in `internal/application/port/repository.go`). It must not import `infrastructure` packages.
2. The use case must not import `pgx`, `redis`, `grpc`, or `postgres`.
3. The use case is read-only and must not call `UnitOfWork.Do`.
4. Platform input is validated with `config.ParseClientPlatform` from `internal/domain/config/platform.go`. The `all` platform is rejected.
5. ETag semantics come from `config.Bundle.ETag()`. The client sends the version it has (`IfNoneMatchVersion`). The gateway is responsible for parsing `"config-<n>"` from the HTTP `If-None-Match` header into an integer before calling this use case. This use case works with the integer only.
6. The config JSON is returned as stored. No validation or transformation happens on the read path. The `CHECK (jsonb_typeof(config) = 'object')` constraint in the database already guarantees it is an object.

---

## 4. Target Files

```text
src/internal/application/clientconfig/
├── get_active.go          # GetActive use case: constructor, Execute method
├── dto.go                 # GetActiveInput and GetActiveOutput
├── get_active_test.go     # table-driven unit tests
└── fakes_test.go          # in-memory fake of port.ActiveVersionRepository
```

No other files should be created or modified in this phase. In particular, do not modify `port/repository.go`, `domain/config/*`, or `infrastructure/*`, unless a compile error makes it strictly necessary. If that happens, stop and report it before changing anything.

---

## 5. Specification

### 5.1 `dto.go`

```go
type GetActiveInput struct {
    Platform            string
    IfNoneMatchVersion  int64
}

type GetActiveOutput struct {
    NotModified bool
    ETag        string
    Version     int64
    Platform    config.Platform
    PublishedAt time.Time
    Config      json.RawMessage
}
```

Rules:

- `IfNoneMatchVersion <= 0` means the client sent no ETag.
- When `NotModified` is `true`, `Config` must be `nil`. Only `ETag` and `Version` are populated.
- `PublishedAt` is taken from `Bundle.PublishedAt` when it is non-nil. Otherwise use `Bundle.UpdatedAt`.

### 5.2 `get_active.go`

- Constructor: `NewGetActive(repo port.ActiveVersionRepository) *GetActive`.
- Method: `Execute(ctx context.Context, in GetActiveInput) (*GetActiveOutput, error)`.

Execution steps, in order:

1. Validate `in.Platform` with `config.ParseClientPlatform`. On error, return it as is. It is already a `domerr.Validation` error.
2. Call `repo.GetActiveBundleByPlatform(ctx, platform)`. On error, return it wrapped with the operation name. Keep the typed domain error so `domerr.KindOf` still works. Use `errors.As` or return the error unchanged. Do not wrap an existing `*domerr.Error` in a new `Internal` error.
3. If the returned bundle is `nil`, return `domerr.NotFound("active config bundle not found for platform")`. Never choose a Draft or a different platform's bundle as a fallback.
4. If `in.IfNoneMatchVersion > 0` and equals `bundle.Version`, return `&GetActiveOutput{NotModified: true, ETag: bundle.ETag(), Version: bundle.Version, Platform: platform}`.
5. Otherwise return the full output: `ETag`, `Version`, `Platform`, `PublishedAt`, and `Config` (the bundle's raw JSON).

Code style rules (from project rules):

- No logging of any kind (`slog`, `fmt.Print`, etc.).
- No comments above functions or methods. Only add inline comments if they explain a non-obvious decision.
- Each file must stay under 150 lines.
- Use `camelCase` for functions and variables, `PascalCase` for exported types, and kebab-case file names.

### 5.3 Typed errors

| Situation | Error returned |
|---|---|
| Invalid or `all` platform | `domerr.Validation` (from `ParseClientPlatform`) |
| No active row for the platform, or the joined bundle is not `published` | `domerr.NotFound` |
| Repository database failure | Propagated unchanged (already mapped to `KindInternal` by `mapPGError`) |

---

## 6. Tests

### 6.1 `fakes_test.go`

- A struct `fakeActiveVersionRepo` that implements **all four methods** of `port.ActiveVersionRepository`:
  - `GetByPlatform`
  - `GetActiveBundleByPlatform`
  - `ListAll`
  - `Upsert`
- Only `GetActiveBundleByPlatform` needs real behaviour. It returns a configurable `*config.Bundle` and `error`, and it records the platform it was called with.
- The other three methods return `nil, nil` or `nil, errors.New("not implemented in fake")`.

### 6.2 `get_active_test.go` (table-driven)

Cover at least these cases:

| Case | Input | Expected |
|---|---|---|
| Valid android, no ETag | `Platform: "android", IfNoneMatchVersion: 0` | Full output, `NotModified == false`, `Config` equals bundle config, `ETag == "\"config-<v>\""` |
| Valid, ETag matches | `IfNoneMatchVersion == bundle.Version` | `NotModified == true`, `Config == nil`, `ETag` set |
| Valid, ETag differs | `IfNoneMatchVersion == bundle.Version - 1` | Full output |
| Platform uppercase and spaces (`" ANDROID "`) | normalised by `ParseClientPlatform` | Full output with `Platform == android` |
| Invalid platform (`"linux"`) | | `KindOf == KindValidation`, repository not called |
| Platform `all` | | `KindOf == KindValidation`, repository not called |
| Empty platform | | `KindOf == KindValidation` |
| Repository returns `nil` bundle, `nil` error | | `KindOf == KindNotFound` |
| Repository returns `domerr.NotFound` | | `KindOf == KindNotFound` |
| Repository returns a generic error | | error returned, `KindOf == KindInternal` |
| `PublishedAt` nil | | `PublishedAt == UpdatedAt` |

Use `t.Parallel()` where it is safe. Use `errors.Is` or `domerr.KindOf` for error assertions. Do not compare error strings.

---

## 7. Verification

Run these commands from `src/`:

```bash
gofmt -l ./internal/application/clientconfig
go vet ./...
go test -race -count=1 ./internal/application/clientconfig/...
go test -race -count=1 ./...
```

Then from the project root:

```bash
make build
```

All commands must succeed with no output from `gofmt -l`.

---

## 8. Definition of Done

- [ ] `src/internal/application/clientconfig/` contains exactly the four files listed in section 4.
- [ ] `GetActive` depends only on `port.ActiveVersionRepository`.
- [ ] No `infrastructure`, `pgx`, `redis`, `grpc`, or `identity` imports in the new package.
- [ ] No `UnitOfWork` usage.
- [ ] All cases in section 6.2 are covered and pass.
- [ ] No logging, no comments above functions, every file under 150 lines.
- [ ] `gofmt`, `go vet`, `go test -race ./...`, and `make build` all pass.
- [ ] No files outside `src/internal/application/clientconfig/` are modified. This prompt file is excluded.
