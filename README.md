# ContactsHQ

A self-hosted contact management hub with a CardDAV server, multi-provider sync engine, and
a modern web UI. Designed to be the single source of truth for all your contacts — no
matter where they originally live.

[![Release](https://img.shields.io/github/v/release/gumeniukcom/contactshq?style=flat-square&color=indigo)](https://github.com/gumeniukcom/contactshq/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/gumeniukcom/contactshq/ci.yml?branch=master&style=flat-square)](https://github.com/gumeniukcom/contactshq/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/gumeniukcom/contactshq?style=flat-square)](https://goreportcard.com/report/github.com/gumeniukcom/contactshq)
[![License: Elastic 2.0](https://img.shields.io/badge/license-Elastic%20License%202.0-blue?style=flat-square)](LICENSE)

One Go binary with the Vue app embedded, SQLite or PostgreSQL behind it — nothing else to
deploy. The current release is **v0.7.0**; [CHANGELOG.md](CHANGELOG.md) lists what changed
and what to check before upgrading.

| Dashboard | Contacts |
|---|---|
| ![Dashboard, light theme](docs/screenshots/dashboard-light.png) | ![Contacts list, light theme](docs/screenshots/contacts-light.png) |
| ![Dashboard, dark theme](docs/screenshots/dashboard-dark.png) | ![Contacts list, dark theme](docs/screenshots/contacts-dark.png) |

The screenshots are generated from a throwaway instance with demo data —
`node scripts/screenshots.mjs` from `web/` — never from real contacts.

## What it does

- **Centralized address book** — store and manage all contacts in one place with full vCard
  4.0 support (names, emails, phones, addresses, IMs, URLs, categories, dates, and more)
- **CardDAV server** — expose your contacts as a standard CardDAV endpoint, compatible with
  macOS Contacts, iOS, Thunderbird, and any CardDAV client; supports CTag and RFC 6578
  collection sync, so clients fetch only what changed
  ([connecting devices](docs/carddav-clients.md))
- **Sync pipelines** — move contacts between external providers (Fastmail, iCloud,
  Nextcloud, Google) and your address book on a schedule or on demand; each step is an
  import, an export, or a two-way sync ([how it works](docs/sync.md))
- **Incremental sync** — providers that support it (Google via a sync token, CardDAV via
  RFC 6578) send only what changed since the last run; exports write conditionally so a
  concurrent edit becomes a conflict rather than being overwritten
- **Three-way merge** — when a contact is modified both locally and on a remote source, the
  engine merges changes field-by-field automatically; unresolvable conflicts are queued for
  manual review
- **Conflict resolution UI** — inspect field-level diffs between base/local/remote versions
  and resolve each field individually; when a conflict has no diff attributable to a single
  property, whole-card actions are offered instead
- **Duplicate detection & merging** — pairs are found by a shared email address or a
  normalised phone number, each pair says which one it matched on, and the merge resolves
  the result value by value with a 30-day undo history
  ([details](docs/duplicates.md))
- **Import / Export** — import vCard (.vcf) and CSV files; export to vCard, CSV, or JSON
- **Backup & restore** — scheduled or on-demand backups with optional gzip compression,
  configurable retention, and merge/replace restore modes
  ([details](docs/backups.md))
- **QR codes** — generate a QR code for any contact (vCard payload, scannable by phones)
- **AI assistant access (MCP)** — an optional Model Context Protocol endpoint lets tools
  such as Claude Code search and edit your contacts, off by default
  ([details](docs/mcp.md))
- **Multi-user** — each user has an isolated address book; the first registered account is
  the administrator
- **Self-hosted** — runs as a single binary or via Docker Compose with PostgreSQL

## Getting started

```bash
git clone https://github.com/gumeniukcom/contactshq
cd contactshq

# Required: generate a signing secret. Compose refuses to start without it.
cp .env.example .env
echo "CHQ_AUTH_JWT_SECRET=$(openssl rand -hex 32)" > .env

docker compose up -d
```

The app will be available at `http://localhost:8080`. The first account you register becomes
the administrator; public sign-up is closed by default, and an administrator adds users from
**Admin → Users**.

Prebuilt binaries and building from source are covered in
[docs/installation.md](docs/installation.md). Every setting — YAML keys, `CHQ_`
environment variables, limits, the sign-up policy — is documented in
[docs/configuration.md](docs/configuration.md).

HTTPS is required for mobile CardDAV clients; see
[docs/reverse-proxy.md](docs/reverse-proxy.md) for Caddy and nginx setups.

## The web UI

The console (every screen you see after signing in) is built Vue-first on
[shadcn-vue](https://www.shadcn-vue.com/) / [Reka UI](https://reka-ui.com/) primitives over
oklch design tokens, after the shadcn-admin layout: a grouped sidebar with pending-count
badges, a working dark theme applied before first paint, skeletons while data loads, and
error states that say what failed instead of pretending it succeeded. The URL is the state
of the contacts screen — filters, search, page and sort survive a refresh and the back
button. `prefers-reduced-motion` disables every remaining transition, and the screens carry
no serious or critical axe violations in either theme.

Forgotten password, no administrator left, session revocation, vCard repair, schedules in
UTC, log request-ids — the operator's guide is
[docs/administration.md](docs/administration.md).

## Documentation

| Page | Covers |
|---|---|
| [docs/installation.md](docs/installation.md) | Compose, the release binary, source builds, upgrading |
| [docs/configuration.md](docs/configuration.md) | Every setting and limit, sign-up policy |
| [docs/carddav-clients.md](docs/carddav-clients.md) | iOS, macOS, Thunderbird; app passwords; the iOS profile |
| [docs/sync.md](docs/sync.md) | Pipelines, conflicts, incremental sync, endpoint safeguards |
| [docs/backups.md](docs/backups.md) | Schedules, restore modes, retention, backup health |
| [docs/duplicates.md](docs/duplicates.md) | Detection, the value-by-value merge, undo |
| [docs/mcp.md](docs/mcp.md) | The MCP endpoint for AI assistants |
| [docs/administration.md](docs/administration.md) | Users, passwords, sessions, CLI subcommands, logs |
| [docs/api.md](docs/api.md) | The REST surface under `/api/v1/` |
| [docs/reverse-proxy.md](docs/reverse-proxy.md) | TLS termination with Caddy or nginx |

## Tech stack

### Backend
| Component | Technology |
|---|---|
| Language | Go (patch pinned in `go.mod`) |
| HTTP framework | [Fiber v2](https://github.com/gofiber/fiber) |
| ORM | [Bun](https://bun.uptrace.dev) |
| Database | SQLite (development) / PostgreSQL 16 (production) |
| CardDAV server | [go-webdav](https://github.com/gumeniukcom/go-webdav) — a fork of emersion/go-webdav carrying two patches (raw stored bytes served verbatim, a sync-collection deleted-response fix) |
| vCard parsing | [go-vcard](https://github.com/emersion/go-vcard) — with a per-property encoder owned by `internal/vcard` |
| Authentication | JWT (golang-jwt/jwt v5) + Argon2id password hashing |
| Configuration | [Viper](https://github.com/spf13/viper) (YAML + env vars) |
| Scheduler | [gocron v2](https://github.com/go-co-op/gocron) |
| Logging | [zap](https://github.com/uber-go/zap) |
| Migrations | Embedded SQL, applied transactionally at startup |

### Frontend
| Component | Technology |
|---|---|
| Framework | Vue 3 (Composition API) |
| Build tool | Vite |
| Styling | Tailwind CSS v4, shadcn-vue on Reka UI |
| State management | Pinia |
| Routing | Vue Router |
| HTTP client | Axios |
| Language | TypeScript |

The SPA is embedded into the Go binary via `go:embed` and served directly from the server —
no separate frontend deployment needed.

## Development

```bash
make build    # build frontend + binary (frontend is embedded via go:embed)
make run      # build and run
make test     # run the Go test suite
make lint     # golangci-lint
make e2e      # end-to-end suite (Playwright against a scratch server)
```

Frontend gates (lint, format, unit tests, the e2e suite) run from `web/`. CI runs Go tests
with `-race`, golangci-lint, the PostgreSQL suite, the frontend gates, `govulncheck`, and a
Docker image build that must come up healthy — on every push and pull request.

Contributions follow the project's spec-first workflow: a behaviour change starts as a
requirement in a spec, not as a pull request. Read
[CONTRIBUTING.md](CONTRIBUTING.md) and [specs/README.md](specs/README.md) before your first
change.

## License

[Elastic License 2.0](LICENSE) — free to use, modify, and self-host (including commercial
internal use); selling access to the service as a SaaS product is not permitted.

© 2026 Stanislav Gumeniuk <i@gumeniuk.com>
