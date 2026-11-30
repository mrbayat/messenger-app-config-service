#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")"

if [[ -f .env ]]; then
  set -a
  # shellcheck disable=SC1091
  source .env
  set +a
elif [[ -f ../.env ]]; then
  set -a
  # shellcheck disable=SC1091
  source ../.env
  set +a
else
  echo "missing .env (expected src/.env with Vault-shaped secret keys)" >&2
  exit 1
fi

export APP_ENV="${APP_ENV:-local}"
export CONFKIT_SERVICE="${CONFKIT_SERVICE:-app-config-service}"

if [[ $# -gt 0 ]]; then
  exec "$@"
fi

exec go run ./cmd/server
