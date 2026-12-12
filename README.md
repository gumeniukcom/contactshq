# ContactsHQ

A self-hosted contact management hub with a CardDAV server, multi-provider sync engine, and
a modern web UI — the single source of truth for all your contacts, no matter where they
originally live.

[![Release](https://img.shields.io/github/v/release/gumeniukcom/contactshq?style=flat-square&color=indigo)](https://github.com/gumeniukcom/contactshq/releases)
[![CI](https://img.shields.io/github/actions/workflow/status/gumeniukcom/contactshq/ci.yml?branch=master&style=flat-square)](https://github.com/gumeniukcom/contactshq/actions/workflows/ci.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/gumeniukcom/contactshq?style=flat-square)](https://goreportcard.com/report/github.com/gumeniukcom/contactshq)
[![License: Elastic 2.0](https://img.shields.io/badge/license-Elastic%20License%202.0-blue?style=flat-square)](LICENSE)

One Go binary with the Vue app embedded, SQLite or PostgreSQL behind it — nothing else to
deploy. [CHANGELOG.md](CHANGELOG.md) lists what changed in each release and what to check
before upgrading.

| Dashboard | Contacts |
|---|---|
| ![Dashboard, light theme](docs/screenshots/dashboard-light.png) | ![Contacts list, light theme](docs/screenshots/contacts-light.png) |
| ![Dashboard, dark theme](docs/screenshots/dashboard-dark.png) | ![Contacts list, dark theme](docs/screenshots/contacts-dark.png) |

The screenshots are generated from a throwaway instance with demo data —
`node scripts/screenshots.mjs` from `web/` — never from real contacts.

## What it does

- **Centralized address book** — full vCard 4.0 support: names, emails, phones, addresses,
  IMs, URLs, categories, dates, and more
- **CardDAV server** — a standard endpoint for macOS Contacts, iOS, Thunderbird and any
  CardDAV client, with CTag and RFC 6578 collection sync so devices fetch only what changed
  ([connecting devices](docs/carddav-clients.md))
- **Sync pipelines** — move contacts between external providers (Fastmail, iCloud,
  Nextcloud, Google) and your address book on a schedule or on demand; each step is an
  import, an export, or a two-way sync ([how it works](docs/sync.md))
- **Incremental sync & three-way merge** — providers that support it send only what changed
  since the last run; concurrent edits merge field-by-field, and unresolvable conflicts
  queue for review instead of being overwritten
- **Conflict resolution UI** — inspect field-level diffs between base/local/remote and
  resolve each field individually
- **Duplicate detection & merging** — pairs matched by a shared email or a normalised
  phone, merged value by value, with a 30-day undo history ([details](docs/duplicates.md))
- **Import / export** — vCard (.vcf) and CSV in; vCard, CSV, or JSON out
- **Backup & restore** — scheduled or on-demand, optional gzip, configurable retention,
  merge/replace restore modes ([details](docs/backups.md))
- **QR codes** — a scannable vCard payload for any contact
- **Single sign-on (OpenID Connect)** — sign in through Pocket-ID, Authentik, Keycloak,
  Dex, Auth0, or Okta; accounts match strictly on the provider's (issuer, subject) pair —
  never on an email the provider asserts
- **AI assistant access (MCP)** — an optional Model Context Protocol endpoint lets tools
  such as Claude Code search and edit your contacts, off by default ([details](docs/mcp.md))
- **Multi-user & self-hosted** — isolated address books per user, the first registered
  account is the administrator, and it all runs as a single binary or via Docker Compose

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

To let people sign in through an OpenID Connect provider, add the three `CHQ_OIDC_*` keys —
along with every other setting (YAML keys, `CHQ_` environment variables, limits, the
sign-up policy) — that's [docs/configuration.md](docs/configuration.md).

Prebuilt binaries and building from source are covered in
[docs/installation.md](docs/installation.md). HTTPS is required for mobile CardDAV clients;
see [docs/reverse-proxy.md](docs/reverse-proxy.md) for Caddy and nginx setups.

## The web UI

Built Vue-first on [shadcn-vue](https://www.shadcn-vue.com/) / [Reka UI](https://reka-ui.com/)
primitives over oklch design tokens: a grouped sidebar with pending-count badges, a dark
theme applied before first paint, skeletons while data loads, and the URL as the state of
the contacts screen — filters, search, page and sort survive a refresh. No serious or
critical axe violations in either theme, and `prefers-reduced-motion` disables every
remaining transition.

The operator's guide — forgotten passwords, no administrator left, session revocation,
vCard repair, schedules in UTC, log request-ids — is
[docs/administration.md](docs/administration.md).

## Documentation

| Page | Covers |
|---|---|
| [docs/installation.md](docs/installation.md) | Compose, the release binary, source builds, upgrading |
| [docs/configuration.md](docs/configuration.md) | Every setting and limit, sign-up policy, single sign-on |
| [docs/authentication.md](docs/authentication.md) | JWT pairs, OIDC sign-in, app passwords; rate limits |
| [docs/errors.md](docs/errors.md) | Every HTTP status and OIDC error code, and what to do |
| [docs/glossary.md](docs/glossary.md) | The vocabulary of the address book, CardDAV and the sync engine |
| [docs/carddav-clients.md](docs/carddav-clients.md) | iOS, macOS, Thunderbird; app passwords; the iOS profile |
| [docs/sync.md](docs/sync.md) | Pipelines, conflicts, incremental sync, endpoint safeguards |
| [docs/backups.md](docs/backups.md) | Schedules, restore modes, retention, backup health |
| [docs/duplicates.md](docs/duplicates.md) | Detection, the value-by-value merge, undo |
| [docs/mcp.md](docs/mcp.md) | The MCP endpoint for AI assistants |
| [docs/administration.md](docs/administration.md) | Users, passwords, sessions, CLI subcommands, logs |
| [docs/api.md](docs/api.md) | The REST surface under `/api/v1/` |
| [docs/reverse-proxy.md](docs/reverse-proxy.md) | TLS termination with Caddy or nginx |

The same pages are published as a searchable site —
<https://gumeniukcom.github.io/contactshq/> — with navigation, local search and dark mode,
rebuilt whenever `docs/` changes.

## Tech stack

**Backend** — Go (patch pinned in `go.mod`), [Fiber v2](https://github.com/gofiber/fiber),
[Bun](https://bun.uptrace.dev), SQLite (development) / PostgreSQL 16 (production), a
[go-webdav fork](https://github.com/gumeniukcom/go-webdav) for CardDAV,
[go-vcard](https://github.com/emersion/go-vcard) behind a per-property encoder, JWT +
Argon2id, [Viper](https://github.com/spf13/viper),
[gocron v2](https://github.com/go-co-op/gocron), [zap](https://github.com/uber-go/zap),
[go-oidc](https://github.com/coreos/go-oidc) for sign-in. Migrations are embedded SQL,
applied transactionally at startup.

**Frontend** — Vue 3 (Composition API), TypeScript, Vite, Tailwind CSS v4, shadcn-vue on
Reka UI, Pinia, Axios. The SPA is embedded into the Go binary via `go:embed` and served
directly from the server — no separate frontend deployment needed.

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
