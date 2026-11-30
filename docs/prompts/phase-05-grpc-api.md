# Phase 5 — gRPC Proto, Handler & Full Bootstrap Wiring

> Service: `app-config-service` (`messenger-app-config-service`)
> Prerequisites: Phases 1–4 and migrations `000001`–`000011` are committed on `main`.
> Transport: gRPC-only (API Gateway handles HTTP, `If-None-Match` parsing, and `304 Not Modified`).

---

## 1. Objective

Expose the `GetActiveClientConfig` RPC over gRPC and wire the full read path end-to-end in `bootstrap`:

1. Define `client_config.proto` and generate Go protobuf + gRPC stubs.
2. Update `Makefile` `proto` target and remove `src/proto/.gitkeep`.
3. Implement the gRPC handler (`internal/interfaces/grpc/clientconfig/handler.go`) + unit tests.
4. Register `ClientConfigService` on the gRPC server (`internal/interfaces/grpc/server.go`).
5. Wire `ActiveVersionRepo` (CQRS Replica) + `redis.ConfigCache` (with `cfg.Redis.ActiveConfigTTL`) + `GetActive` use case + gRPC handler in `internal/bootstrap/`.

---

## 2. Out of Scope for Phase 5

- Admin write/publish RPCs (no write APIs in this milestone).
- HTTP server (gRPC-only).

---

## 3. Target Files

```text
Makefile                                                      # update proto target
src/
├── proto/
│   └── clientconfig/v1/
│       └── client_config.proto                               # gRPC service contract
├── gen/proto/
│   └── clientconfig/v1/
│       ├── client_config.pb.go                               # generated
│       └── client_config_grpc.pb.go                          # generated
└── internal/
    ├── interfaces/grpc/
    │   ├── server.go                                         # register ClientConfigService
    │   └── clientconfig/
    │       ├── handler.go                                    # gRPC handler
    │       └── handler_test.go                               # unit tests
    └── bootstrap/
        ├── app.go                                            # hold wired use case/handler (if needed)
        └── grpc.go                                           # wire repo + cache + GetActive + handler
```

Remove `src/proto/.gitkeep`.

---

## 4. Detailed Specifications

### 4.1 Proto Contract (`src/proto/clientconfig/v1/client_config.proto`)

```protobuf
syntax = "proto3";

package messenger.appconfig.v1;

option go_package = "app-config-service/gen/proto/clientconfig/v1;clientconfigv1";

import "google/protobuf/timestamp.proto";

service ClientConfigService {
  rpc GetActiveClientConfig(GetActiveClientConfigRequest) returns (GetActiveClientConfigResponse);
}

message GetActiveClientConfigRequest {
  string platform = 1;
  int64 if_none_match_version = 2;
}

message GetActiveClientConfigResponse {
  bool not_modified = 1;
  string etag = 2;
  int64 version = 3;
  string platform = 4;
  google.protobuf.Timestamp published_at = 5;
  bytes config_json = 6;
}
```

> Why `bytes config_json`? The bundle JSON is already validated and stored as JSONB in PostgreSQL. Returning raw UTF-8 JSON bytes avoids unnecessary `google.protobuf.Struct` marshal/unmarshal overhead and lets the API Gateway forward the exact JSON payload directly.

### 4.2 `Makefile` `proto` Target

Update `proto:` in `Makefile` to generate Go files into `src/gen/proto`:

```makefile
proto:
	@mkdir -p src/gen/proto
	@protoc \
		-I src/proto \
		--go_out=src/gen/proto --go_opt=paths=source_relative \
		--go-grpc_out=src/gen/proto --go-grpc_opt=paths=source_relative \
		src/proto/clientconfig/v1/client_config.proto
```

Run `make proto` and commit the generated `*.pb.go` and `*_grpc.pb.go` files (add `google.golang.org/protobuf` to `src/go.mod` via `go mod tidy` if needed).

### 4.3 gRPC Handler (`src/internal/interfaces/grpc/clientconfig/handler.go`)

- Struct `Handler` embedding `clientconfigv1.UnimplementedClientConfigServiceServer` and holding `getActive *appclientconfig.GetActive`.
- Constructor `NewHandler(getActive *appclientconfig.GetActive) *Handler`.
- `GetActiveClientConfig(ctx context.Context, req *clientconfigv1.GetActiveClientConfigRequest) (*clientconfigv1.GetActiveClientConfigResponse, error)`:
  1. If `req == nil`, return `nil, domerr.Validation("request is required")`.
  2. Call `h.getActive.Execute(ctx, appclientconfig.GetActiveInput{Platform: req.GetPlatform(), IfNoneMatchVersion: req.GetIfNoneMatchVersion()})`.
  3. If `err != nil`, return `nil, err` (the existing `interceptor.UnaryErrors()` maps `domerr.Error` to gRPC status codes automatically — do **not** convert to `status.Error` manually inside the handler).
  4. Build `*clientconfigv1.GetActiveClientConfigResponse`:
     - `NotModified: out.NotModified`
     - `Etag: out.ETag`
     - `Version: out.Version`
     - `Platform: string(out.Platform)`
     - If `!out.NotModified`:
       - `ConfigJson: out.Config`
       - If `!out.PublishedAt.IsZero()`: `PublishedAt: timestamppb.New(out.PublishedAt)`
  5. Return response, `nil`.

### 4.4 gRPC Server Registration (`src/internal/interfaces/grpc/server.go`)

- Update `NewServer` signature to accept a `Services` struct (keeps `NewServer` extensible for future RPC services):
  ```go
  type Services struct {
      Health       port.HealthChecker
      ClientConfig clientconfigv1.ClientConfigServiceServer
  }

  func NewServer(cfg ServerConfig, services Services) *gogrpc.Server
  ```
- Register `healthpb.RegisterHealthServer(srv, grpchealth.NewHandler(services.Health))`.
- If `services.ClientConfig != nil`, register `clientconfigv1.RegisterClientConfigServiceServer(srv, services.ClientConfig)`.

### 4.5 Bootstrap Wiring (`src/internal/bootstrap/grpc.go`)

In `initGRPC()`:
1. Construct `activeRepo := repo.NewActiveVersionRepo(a.postgres)` (CQRS Replica for reads).
2. Construct `configCache := redis.NewConfigCache(a.redis, a.cfg.Redis.ActiveConfigTTL.Duration())`.
3. Construct `getActiveUC := appclientconfig.NewGetActive(activeRepo, configCache)`.
4. Construct `clientConfigHandler := grpcclientconfig.NewHandler(getActiveUC)`.
5. Pass both `Health: a.healthChecker` and `ClientConfig: clientConfigHandler` into `grpciface.NewServer(...)`.

---

## 5. Tests & Verification

1. **`src/internal/interfaces/grpc/clientconfig/handler_test.go`**:
   - Full config response: verifies `NotModified == false`, `Etag`, `Version`, `Platform`, `PublishedAt`, and `ConfigJson`.
   - `NotModified` response: verifies `NotModified == true`, `Etag`, `Version`, `Platform`, `PublishedAt == nil`, `ConfigJson == nil`.
   - Nil request: returns error with `domerr.KindOf(err) == domerr.KindValidation`.
   - Invalid platform / missing active bundle: returns `KindValidation` / `KindNotFound` respectively.
2. **Verification commands**:
   ```bash
   make proto
   cd src && go mod tidy && go vet ./...
   cd src && go test -race -count=1 ./...
   make build && make build-migrate
   ```

---

## 6. Definition of Done

- [ ] `src/proto/clientconfig/v1/client_config.proto` defined and Go stubs generated under `src/gen/proto/clientconfig/v1/`.
- [ ] `Makefile` `proto` target works cleanly; `src/proto/.gitkeep` removed.
- [ ] `internal/interfaces/grpc/clientconfig/handler.go` + `handler_test.go` implemented and passing.
- [ ] `ClientConfigService` registered in `internal/interfaces/grpc/server.go` and wired in `internal/bootstrap/grpc.go` with `ActiveVersionRepo` + `redis.ConfigCache` (`cfg.Redis.ActiveConfigTTL`).
- [ ] `go vet ./...`, `go test -race -count=1 ./...`, `make build`, and `make build-migrate` all pass cleanly.
