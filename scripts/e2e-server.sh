#!/bin/sh
# e2e-server.sh — boot the built binary for a Playwright run.
#
# Scratch database, a fresh JWT secret, insecure provider endpoints allowed so the
# mock CardDAV server (plain HTTP on 127.0.0.1) is a legal sync source. The binary
# must already be built (make build); Playwright starts and stops this process.
set -eu

PORT="${1:?usage: e2e-server.sh <port>}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
DB_DIR="$(mktemp -d "${TMPDIR:-/tmp}/chq-e2e.XXXXXX")"

cd "$ROOT"
exec env \
  CHQ_SERVER_PORT="$PORT" \
  CHQ_DATABASE_DRIVER=sqlite \
  CHQ_DATABASE_DSN="$DB_DIR/contactshq.db" \
  CHQ_AUTH_JWT_SECRET="$(openssl rand -hex 32)" \
  CHQ_SYNC_ALLOW_INSECURE_ENDPOINTS=true \
  ./contactshq
