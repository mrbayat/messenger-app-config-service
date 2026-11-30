# Phase 4 — Redis Cache for Active Client Config (24h TTL + Graceful Fallback)

> Service: `app-config-service` (`messenger-app-config-service`)
> Prerequisites: Phases 1–3 and seed migrations `000008`–`000011` are committed on `main`.
> Default TTL: **24 hours** (`24 * time.Hour`).
> Key prefix: `appcfg:` (via existing `redis.Key(...)` helper → `appcfg:active:{platform}`).

---

## 1. Objective

Add an optional Redis cache layer for the active client config read path (`GetActive`) with:

1. **24-hour default TTL** (`24 * time.Hour`).
2. **Cache-aside pattern**: check Redis first; on miss, read from PostgreSQL Replica and populate Redis.
3. **Graceful degradation**: PostgreSQL remains the source of truth. If Redis is `nil`, unreachable, or returns any error on read or write, `GetActive` must transparently fall back to PostgreSQL and still succeed.
4. **Zero-DB `NotModified` on cache hit**: when a cached bundle matches `IfNoneMatchVersion`, return `NotModified: true` without hitting PostgreSQL.

---

## 2. Out of Scope for Phase 4

- Proto definitions, gRPC handlers, and `bootstrap` wiring (Phase 5).
- Admin write/publish invalidation flows (no write APIs in this milestone; `DeleteActiveBundle` is included on the port for future use).
- New external Go dependencies (keep `go.mod` unchanged).

---

## 3. Target Files

```text
src/internal/
├── application/
│   ├── port/
│   │   └── cache.go                       # add ActiveConfigCache interface
│   └── clientconfig/
│       ├── get_active.go                  # integrate optional ActiveConfigCache
│       ├── fakes_test.go                  # add fakeActiveConfigCache
│       └── get_active_test.go             # add cache hit/miss/error/nil-cache tests
└── infrastructure/
    └── redis/
        ├── config_cache.go                # Redis implementation of port.ActiveConfigCache
        └── config_cache_test.go           # unit tests (key format, TTL default, nil client, JSON round-trip)
```

---

## 4. Detailed Specifications

### 4.1 Port (`src/internal/application/port/cache.go`)

Keep `CacheHealth` intact and add `ActiveConfigCache`:

```go
type ActiveConfigCache interface {
	GetActiveBundle(ctx context.Context, platform config.Platform) (*config.Bundle, bool, error)
	SetActiveBundle(ctx context.Context, platform config.Platform, bundle *config.Bundle) error
	DeleteActiveBundle(ctx context.Context, platform config.Platform) error
}
```

### 4.2 Redis Cache Implementation (`src/internal/infrastructure/redis/config_cache.go`)

- Export `const DefaultActiveConfigTTL = 24 * time.Hour`.
- Struct `ConfigCache` holding `client *Client` and `ttl time.Duration`, with compile-time check `var _ port.ActiveConfigCache = (*ConfigCache)(nil)`.
- Constructor `NewConfigCache(client *Client, ttl time.Duration) *ConfigCache`:
  - If `ttl <= 0`, default to `DefaultActiveConfigTTL` (`24 * time.Hour`).
- Key helper: `activeConfigKey(platform config.Platform) string` returning `Key("active", string(platform))` (produces `appcfg:active:android`, etc.).
- `GetActiveBundle(ctx, platform)`:
  - If `c == nil || c.client == nil || c.client.Raw() == nil`, return `nil, false, nil`.
  - Call `c.client.Raw().Get(ctx, activeConfigKey(platform)).Bytes()`.
  - If `errors.Is(err, goredis.Nil)`, return `nil, false, nil`.
  - If `err != nil`, return `nil, false, fmt.Errorf("redis get active config: %w", err)`.
  - Unmarshal JSON bytes into `config.Bundle`; on unmarshal error, return `nil, false, fmt.Errorf("decode cached active config: %w", err)`.
  - Return `&bundle, true, nil`.
- `SetActiveBundle(ctx, platform, bundle)`:
  - If `c == nil || c.client == nil || c.client.Raw() == nil || bundle == nil`, return `nil`.
  - Marshal `bundle` with `json.Marshal(bundle)`.
  - Call `c.client.Raw().Set(ctx, activeConfigKey(platform), payload, c.ttl).Err()`.
- `DeleteActiveBundle(ctx, platform)`:
  - If `c == nil || c.client == nil || c.client.Raw() == nil`, return `nil`.
  - Call `c.client.Raw().Del(ctx, activeConfigKey(platform)).Err()`.

### 4.3 Application Use Case (`src/internal/application/clientconfig/get_active.go`)

- Update constructor signature:
  ```go
  func NewGetActive(repo port.ActiveVersionRepository, cache port.ActiveConfigCache) *GetActive
  ```
- Execution flow in `Execute(ctx, in)`:
  1. Parse `in.Platform` via `config.ParseClientPlatform`. On error, return immediately (neither cache nor repo called).
  2. Try cache when `u.cache != nil`:
     - `cached, hit, err := u.cache.GetActiveBundle(ctx, platform)`
     - If `err == nil && hit && cached != nil`, use `cached` as `bundle`.
     - If `err != nil`, ignore and fall through to PostgreSQL.
  3. If `bundle == nil` (cache nil, miss, or error):
     - Call `u.repo.GetActiveBundleByPlatform(ctx, platform)`.
     - Propagate error (wrapping with `%w`) or return `domerr.NotFound` if `bundle == nil`.
     - If `u.cache != nil`, call `_ = u.cache.SetActiveBundle(ctx, platform, bundle)` (best-effort; never fail the read).
  4. Apply `IfNoneMatchVersion` check and build `GetActiveOutput` identically to Phase 3.

---

## 5. Tests & Verification

1. **`src/internal/infrastructure/redis/config_cache_test.go`**:
   - `activeConfigKey(config.PlatformAndroid) == "appcfg:active:android"`
   - `NewConfigCache(nil, 0)` defaults `ttl` to `24 * time.Hour`
   - `NewConfigCache(nil, 5*time.Minute)` preserves custom TTL
   - Nil client `GetActiveBundle` returns `(nil, false, nil)`, `SetActiveBundle` and `DeleteActiveBundle` return `nil`
2. **`src/internal/application/clientconfig/get_active_test.go`**:
   - All Phase 3 cases continue to pass (with `nil` cache)
   - Cache hit: returns cached bundle, `repo.called == false`, `cache.setCalls == 0`
   - Cache hit + matching `IfNoneMatchVersion`: returns `NotModified: true`, `Config == nil`, `repo.called == false`
   - Cache miss: calls repo, populates cache (`cache.setCalls == 1`), returns bundle
   - Cache get error: falls back to repo, populates cache, returns bundle without error
   - Cache set error: still returns bundle without error
3. **Verification commands**:
   ```bash
   cd src && gofmt -l ./internal/application/port ./internal/application/clientconfig ./internal/infrastructure/redis
   cd src && go vet ./...
   cd src && go test -race -count=1 ./...
   make build
   ```

---

## 6. Definition of Done

- [ ] `port.ActiveConfigCache` added in `src/internal/application/port/cache.go`.
- [ ] `redis.ConfigCache` implemented with `DefaultActiveConfigTTL = 24 * time.Hour` and `appcfg:active:{platform}` key format.
- [ ] `GetActive` uses cache-aside with graceful fallback on cache errors or nil cache.
- [ ] All unit tests pass with `-race`; `gofmt`, `go vet`, and `make build` pass cleanly.
- [ ] No new dependencies added to `go.mod`.
