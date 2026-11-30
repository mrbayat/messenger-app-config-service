# Integration Tests (`app-config-service`)

End-to-end integration test suite (Node.js >= 22 + `node:test`) covering gRPC Health, `x-user-id` authentication, `X-Client-Platform` header validation, `GetActiveClientConfig` payload & ETag/`not_modified` semantics, PostgreSQL state verification, and Redis cache-aside (24h TTL + fallback).

## Setup

```bash
cd tests/integration
cp .env.example .env
npm install
```

## Run

Ensure PostgreSQL (with migrations `000001`–`000011` applied), Redis, and `app-config-service` are running, then:

```bash
npm test
```

Or from the repository root:

```bash
make integration-test
```

## Targeted Suites

- `npm run test:health`
- `npm run test:auth`
- `npm run test:config`
- `npm run test:cache`
