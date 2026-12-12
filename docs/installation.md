# Installation

ContactsHQ ships as a single binary with the web UI embedded, or as a Docker image backed by
PostgreSQL. Both need one secret to start. Every deployment is single-instance: one process,
one database — that assumption is baked into the sync engine and the backup reconciliation,
and multi-instance setups are not supported.

## Docker Compose (recommended)

```bash
git clone https://github.com/gumeniukcom/contactshq
cd contactshq

# Required: generate a signing secret. Compose refuses to start without it.
cp .env.example .env
echo "CHQ_AUTH_JWT_SECRET=$(openssl rand -hex 32)" > .env

docker compose up -d
```

The app will be available at `http://localhost:8080`. The first account you register becomes
the administrator; after that, public sign-up is closed unless you
[open it](configuration.md#who-can-create-an-account).

Compose runs PostgreSQL and keeps the database in a named volume. The JWT secret lives in
`.env`, which is gitignored and excluded from the Docker build context.

## Prebuilt binary

Each [release](https://github.com/gumeniukcom/contactshq/releases) carries static binaries
for `linux/amd64` and `linux/arm64`, with checksums. The binary embeds the web UI, so there
is nothing else to deploy.

```bash
# Check the releases page for the current version.
VERSION=0.8.0
curl -LO "https://github.com/gumeniukcom/contactshq/releases/download/v${VERSION}/contactshq_${VERSION}_linux_amd64.tar.gz"
tar xzf "contactshq_${VERSION}_linux_amd64.tar.gz"

export CHQ_AUTH_JWT_SECRET="$(openssl rand -hex 32)"
./contactshq
```

Without further configuration it uses SQLite and creates `contactshq.db` beside the binary.
Migrations are applied automatically at startup. A subcommand that touches the database
refuses to run against an unmigrated one (exit 5) — start the server once first; it owns
migration, and a second process racing it has no upside.

## Build from source

Requires Go (the exact patch is pinned in `go.mod`) and Node.js for the frontend:

```bash
make build    # builds the frontend and embeds it into the Go binary
./contactshq  # or: make run
```

`make build` runs Vite and `go build` — the SPA lands in `internal/web/static/spa/` and is
embedded via `go:embed`, so a rebuilt binary is a complete deployment. If you change
frontend code and re-run only the Go build, the old UI is what gets embedded — rebuild
through the Makefile target.

## Behind a reverse proxy

HTTPS is required for mobile CardDAV clients. See [reverse-proxy.md](reverse-proxy.md) for
Caddy and nginx configurations, and set `CHQ_SERVER_TRUSTED_PROXIES` when proxying so
client IPs and `X-Request-Id` pass through correctly.

## Upgrading

1. Read [CHANGELOG.md](https://github.com/gumeniukcom/contactshq/blob/master/CHANGELOG.md) — it lists what changed *and what to check before
   upgrading*; entries call out configuration or schema changes explicitly.
2. Take a backup. Schema migrations are **forward-only**: `.down.sql` files exist but nothing
   applies them, so the way back from a migration is a database restore, not a rollback.
3. Replace the binary (or pull the image) and restart — migrations run transactionally at
   startup.

The `/health` endpoint reports the applied `schema_version`, which answers "did the migration
run?" after an upgrade. See [administration.md](administration.md#health).
