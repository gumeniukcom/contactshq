# Implementation Plan: OpenID Connect Sign-In

**Branch**: `spec/011-oidc-sign-in` | **Date**: 2026-12-11 | **Spec**: [spec.md](spec.md)

**Input**: Feature specification from `/specs/011-oidc-sign-in/spec.md`

## Summary

ContactsHQ becomes an OpenID Connect relying party: an operator points it at any certified
provider (Pocket-ID is the worked example) with `oidc.issuer`, `oidc.client_id`,
`oidc.client_secret`; people then sign in through the provider via Authorization Code +
PKCE S256, existing accounts link the provider from settings, and — behind
`oidc.allow_provisioning` — a first sign-in creates a passwordless account. The session
that comes out is the same local JWT pair password login mints, through the same mint
point. Identity matching is strictly (issuer, subject); the browser receives no tokens in
URLs, only a one-time, browser-bound exchange code; provisioning never touches the
bootstrap-admin invariant. Two additive tables, nine config keys, six API routes, three
SPA surfaces. Backend (stage 1) and SPA (stage 2) ship separately.

## Technical Context

**Language/Version**: Go 1.27.4 (patch pin in go.mod) for the server; TypeScript + Vue 3.5
SPA embedded at build time.

**Primary Dependencies**: Fiber v2.52.12 (HTTP), Bun (ORM), coreos/go-oidc v3 **(new)** for
discovery, ID token verification and the OAuth2 exchange; golang.org/x/oauth2 v0.36.0
**(already in go.mod, exact version go-oidc requires)**; go-jose/v4 v4.1.8 **(new,
transitive)**; golang-jwt/jwt/v5 (local tokens, unchanged); Viper (config).

**Storage**: SQLite (default) / PostgreSQL via Bun; two new tables — `oidc_identities`
(durable links) and `oidc_flow_states` (transient negotiation state, both single-use
phases). Migrations are numbered at merge time; `expectedTables` in
`internal/repository/migrate_postgres_test.go` gains both in the same PR.

**Testing**: `go test` — handler tests over the real Fiber router with in-memory SQLite
and real migrations (the `registration_policy_test.go` pattern), service tests with mock
repos plus a **stub OIDC provider** (an `httptest.Server` speaking discovery, authorize,
token and JWKS with a fixed RSA signing key); vitest for the SPA units. CI additionally
runs the `TestPostgres*` suite in `internal/repository`.

**Target Platform**: single self-hosted Linux binary (linux/amd64, linux/arm64) with the
SPA embedded; Docker Compose the primary deployment.

**Performance Goals**: no hot path changes — OIDC touches only its six routes; provider
metadata is discovered once per process and cached; the flow tables are keyed by random
ids and never scanned; self-hosted scale (≤ thousands of users) throughout.

**Constraints**: `server.write_timeout` stays 0 (the token exchange is a network call
inside a request — the standing rule, already enforced by config validation); no CORS
(the flow stays same-origin, SPA-initiated, 307 back into the SPA); no startup dependency
on the provider (lazy discovery, FR-006); `/health` unchanged.

**Scale/Scope**: 9 config keys + env bindings, 2 migrations, 6 routes (3 public + 3
protected), 3 SPA screens/routes, 3 rate-limit constants, ~13 new files, amendments to
specs 001, 008 and 010 landing with the code.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

| Principle | Status | How |
|---|---|---|
| I. Forward-only migrations, additive only | pass | Two `CREATE TABLE`s with `ON DELETE CASCADE`, defaults on every nullable-by-design column, no `DROP`, no bulk `UPDATE`; numbers at merge time; `expectedTables` lines in the same PR |
| II. Bulk repairs are commands, not migrations | pass | No data rewrite exists in this feature |
| III. Errors leak nothing; no secrets in argv | pass | FR-026's closed error-code set (internal text never enters a redirect — the Google callback's wart is deliberately not inherited); the client secret lives in config/env, never in argv, never in responses |
| IV. Memory-bounding limits | pass | No new unbounded reads: flow rows are fetched by exact key and purged expired; request bodies are a few bytes; `write_timeout` stays 0 and validation still refuses a non-zero one |
| V. One vCard writer | pass | Untouched |
| VI. Specs cite code; divergences recorded | pass | Draft carries planned citations that become backticked claims in the same change as the files; sibling amendments to 001/008/010 land with the code, their FR numbers theirs to choose |
| VII. One owner per path | pass | All 13 new files are spec 011's at implementation; every cross-spec edit is an amendment row in the owning spec |

Re-check after Phase 1: unchanged — data model is two additive tables, contracts add
routes without touching an existing route's shape (only additive fields on
`/auth/config` and `/users/me`), and the stub provider lives in `_test.go` files the gate
does not count against ownership.

## Project Structure

### Documentation (this feature)

```text
specs/011-oidc-sign-in/
├── spec.md              # The feature specification (committed; the durable artifact)
├── plan.md              # This file (working document, not committed — house convention)
├── research.md          # Phase 0 output
├── data-model.md        # Phase 1 output
├── quickstart.md        # Phase 1 output
├── contracts/
│   └── api.md           # Phase 1 output: routes, payloads, error codes, config keys
└── tasks.md             # Phase 2 output (/speckit-tasks command)
```

### Source Code (repository root)

```text
# Server (Go) — new files owned by spec 011, claimed when they land
internal/
├── config/
│   └── config.go                      # +oidc keys, env bindings, validation (008's file)
├── domain/
│   └── oidc.go                        # OIDCIdentity, OIDCFlowState
├── repository/
│   ├── interfaces.go                  # +two repo interfaces (008's file)
│   ├── bun_oidc_identity.go
│   └── bun_oidc_flow_state.go
├── service/
│   ├── oidc.go                        # discovery, flow, exchange, provisioning, linking
│   ├── oidc_provider_stub_test.go     # stub IdP: discovery/authorize/token/JWKS + signer
│   ├── oidc_test.go
│   └── auth.go                        # exported pair mint, empty-hash rule (001's file)
├── handler/
│   ├── handler.go                     # route registration before the barrier (008's file)
│   ├── oidc_handler.go
│   ├── oidc_handler_test.go
│   ├── auth_handler.go                # /auth/config oidc block (001's file)
│   └── middleware/ratelimit.go        # three constants (001's file)
└── web/handler.go or a fiber middleware # no — Referrer-Policy set in SPA-serving route

cmd/server/main.go                     # service construction, nil-gate, startup log lines

migrations/
├── 0NN_oidc_identities.up.sql + .down.sql
└── 0NN_oidc_flow_states.up.sql + .down.sql

# SPA (TypeScript/Vue) — new files owned by spec 011
web/src/
├── api/
│   ├── oidc.ts                        # start, exchange, identities, link, unlink
│   └── oidc.spec.ts
├── views/
│   ├── OidcCallbackView.vue           # public: exchange, progress, error table
│   └── settings/SsoSettingsView.vue   # identities, connect, unlink w/ pre-warning
├── views/LoginView.vue                # SSO button from /auth/config (001's file)
├── views/PasswordView.vue             # set vs change copy via has_password
├── router/index.ts                    # public callback route (010's file)
├── stores/auth.ts                     # exchangeOidcCode action
└── api/users.ts                       # has_password passthrough
```

**Structure Decision**: the existing single-binary layout — server packages under
`internal/`, SPA under `web/src/` — unchanged; the feature adds one file per concern in
each layer, mirroring how the Google sync flow (`google_oauth.go` +
`google_handler.go` + `bun_provider_connection.go`) is laid out. The stub provider lives
in a `_test.go` file so it ships in no binary and claims no path.

## Complexity Tracking

No constitution violations to justify. One shape worth recording: the flow-state table
serves two phases (negotiation, then exchange-window) rather than two tables, and its
`user_id` column means "link initiator" in a link flow and "resolved user" in a login
flow's second phase — the data model documents the lifecycle rather than hiding it.
