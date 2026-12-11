# Tasks: OpenID Connect Sign-In

**Input**: `specs/011-oidc-sign-in/` — spec.md, plan.md, research.md, data-model.md,
contracts/api.md, quickstart.md

**Prerequisites**: none — all new code, on the `spec/011-oidc-sign-in` branch.

**Organization**: grouped by the user story each task serves, so a story can be finished
and checked on its own. Delivery order within phases 3–7 is two passes: **backend tasks
first** (stage 1 of the spec's Status table — curl-testable against the stub), **SPA
tasks second** (stage 2). The story grouping says what a task serves; the two passes are
the shipping order.

## Format: `[ID] [P?] [Story] Description`

`[P]` marks tasks that touch disjoint files and may run in parallel.

**Claim rule (the gate enforces it)**: every task that creates a file flips that file's
entry in `specs/011-oidc-sign-in/spec.md`'s Code Paths from plain prose to a backticked
claim **in the same commit** — a tracked file with no owner fails `make specs`. Tasks
that edit 001/008/010-owned files (marked below) add those specs' FR and Amendment rows
in the same commit, with real citations.

## Phase 1: Setup (shared infrastructure)

**Goal**: the dependency, the config surface, and nothing else.

- [ ] T001 Add `github.com/coreos/go-oidc/v3` to `go.mod`; confirm it pulls
      `go-jose/v4 v4.1.8` and reuses the pinned `golang.org/x/oauth2 v0.36.0`; run
      `govulncheck ./...` locally (the CI vulnjob gates it)
- [ ] T002 [P] `internal/config/config.go`: the nine `oidc.*` keys with defaults
      (contracts/api.md), each in `envBoundKeys`; extend `internal/config/env_binding_test.go`
      (`testValueFor` handles the new fields); commented `oidc:` block in
      `configs/config.yaml` — 008-owned file, amendment row in the same commit
- [ ] T003 `internal/config/config.go` `Validate()`: issuer set + empty client_id or
      client_secret → refuse naming the key; scopes without `openid` → refuse; issuer and
      redirect_url URL-shape rules (FR-002/FR-004); cases in `internal/config/config_test.go`

## Phase 2: Foundational (blocking prerequisites)

**Goal**: data layer, the provider connection, and the stub IdP every later task tests
against.

- [ ] T004 [P] `internal/domain/oidc.go`: `OIDCIdentity`, `OIDCFlowState` per
      data-model.md (bun tags, `unique(issuer,subject)` via bun struct tag)
- [ ] T005 [P] `migrations/0NN_oidc_identities.up.sql` + `.down.sql` (number at commit
      time; UNIQUE(issuer,subject), index on user_id, CASCADE)
- [ ] T006 [P] `migrations/0NN_oidc_flow_states.up.sql` + `.down.sql` (exchange_code
      TEXT NULL UNIQUE; `''` defaults on the NOT NULL text columns)
- [ ] T007 `internal/repository/migrate_postgres_test.go`: both tables in
      `expectedTables` and both migration stems in the applied list — same PR as T005/T006
- [ ] T008 [P] `internal/repository/interfaces.go` + `bun_oidc_identity.go`:
      Create/GetByIssuerSubject/ListByUser/Delete(id,userID) per data-model.md
- [ ] T009 `internal/repository/bun_oidc_flow_state.go`: the conditional-write methods —
      `TransitionToExchange` (UPDATE … WHERE id=? AND exchange_code IS NULL, rows-affected
      → bool), `DeleteCAS` (WHERE id=? AND code_verifier=?), `DeleteByExchangeCode`,
      `PurgeExpired`; tests incl. two concurrent consumes → exactly one winner
- [ ] T010 `internal/service/oidc.go` skeleton: `OIDCService`; lazy cached discovery via
      `oidc.ClientContext(ctx, client)` (research D1 — one context line reaches discovery
      AND JWKS); the bounded client (5 s timeout, cross-host redirect refusal per
      `internal/sync/endpoint.go`'s pattern, `skip_tls_verify`); `oauth2.Config` from
      discovered endpoints; failures cached per-request only, never retried on other routes
- [ ] T011 `internal/service/oidc_provider_stub_test.go`: the stub IdP (research D6) —
      discovery/authorize/token/jwks over `httptest.Server`, RSA signing via go-jose,
      claim control (sub/iss/aud/nonce/exp/email/email_verified/name — each mutable per
      test), code_verifier honoured when a challenge was sent

**Checkpoint**: `go test ./internal/repository/ ./internal/service/` green; the stub
mints and verifies tokens end-to-end.

## Phase 3: User Story 1 — a linked user signs in (P1)

**Goal**: the full login round trip, no tokens in URLs, browser-bound, single-use.

**Independent test**: against the stub, a pre-linked account reaches a working token pair
in one round trip; the response is byte-for-byte the login shape (Story 1's test in
spec.md).

- [ ] T012 [US1] `internal/service/oidc.go` StartLogin: purge expired; create the flow
      row (state/verifier/nonce ≥122-bit, resolved redirect, browser-binding hash,
      10-minute expiry); build the authorization URL (PKCE S256, nonce, scopes with
      `openid` forced)
- [ ] T013 [US1] `internal/handler/oidc_handler.go` `POST /api/v1/auth/oidc/start`:
      resolve redirect (config override else `c.Protocol()+"://"+c.Hostname()` —
      google_handler.go:40-44 precedent), set the flow cookie
      (HttpOnly/SameSite=Lax/Path=`/api/v1/auth/oidc`/Max-Age=600/Secure-on-https),
      return `{auth_url}`; 503 with the plain error when discovery fails
- [ ] T014 [US1] `GET /api/v1/auth/oidc/callback`: IdP-error branch (consent_refused,
      state consumed, no provider call); state SELECT + constant-time cookie check;
      code exchange with the row's stored redirect_uri; ID token verification — library
      checks + **this app's nonce comparison** (`crypto/subtle`, research D1); every
      failure → one code from the closed set, never internal text (FR-026)
- [ ] T015 [US1] `internal/service/oidc.go` CompleteLogin: (issuer, subject) lookup →
      identity found: `TransitionToExchange` (hashed code, user_id, +120 s) → 307
      `/app/auth/callback?code=`; not found: `not_linked` redirect (provisioning codes
      land in Phase 4)
- [ ] T016 [US1] `POST /api/v1/auth/oidc/token`: cookie constant-time check,
      `GetByExchangeCode` + `DeleteByExchangeCode` gate, mint via the exported
      `AuthService` pair method — add it to `internal/service/auth.go` (001-owned file:
      FR for the single mint point + amendment row, same commit); response
      `{access_token, refresh_token, expires_at}`; clear the cookie; 401 on
      unknown/expired/used code
- [ ] T017 [US1] `internal/handler/handler.go`: register the three public routes
      **before** `api.Use(middleware.JWTAuth(…))` (008-owned: amendment row);
      `internal/handler/middleware/ratelimit.go`: the three constants (001-owned:
      amendment row); `cmd/server/main.go`: nil-gated construction + the armed startup
      log line (008-owned: amendment row)
- [ ] T018 [US1] `internal/handler/auth_handler.go`: `/auth/config` gains the `oidc`
      block exactly when armed (001-owned: FR-006 extension + amendment row)
- [ ] T019 [US1] SPA: `web/src/api/oidc.ts` (start, exchange), `web/src/stores/auth.ts`
      `exchangeOidcCode` action (001-owned: amendment row), `web/src/views/LoginView.vue`
      SSO button — top-level `location.assign`, rendered only when the config block
      exists (001-owned: amendment row), `web/src/router/index.ts` public
      `/auth/callback` route (010-owned: amendment row), `web/src/views/OidcCallbackView.vue`
      — progress state, exchange, `history.replaceState` strips the code, no-referrer,
      the FR-026 message table
- [ ] T020 [US1] Tests (spec's Enforced By, service + handler suites): stub round trip;
      foreign-nonce token refused; two concurrent callbacks → one winner; two concurrent
      exchanges → one pair; replayed state and code inert; cookie missing → refused;
      response shape identical to login; routes reachable unauthenticated, rate-limited

**Checkpoint**: quickstart Path B passes for Story 1; no token ever appears in a URL,
fragment, or log line (assert in the handler tests).

## Phase 4: User Story 2 — first sign-in provisions the account (P1)

**Goal**: JIT accounts under `oidc.allow_provisioning`, every guard firing with its own
message.

**Independent test**: provisioning on + seeded admin → unknown subject signs in → account
exists (role user, address book present, password login 401).

- [ ] T021 [US2] `internal/service/oidc.go` provisioning: zero-users refusal
      (`bootstrap_refused`); email trim+lower (FR-018 — stricter than registration,
      deliberately); `email_missing`/`email_unverified`/`email_taken` refusals; display
      name `name` → `preferred_username` → email; role user; account + "Contacts"
      address book created through the sequence shared with `register` (extract it —
      001-owned `auth.go`: amendment row); identity row created
- [ ] T022 [US2] The empty-hash convention: `verifyPassword` against `""` always fails —
      explicit test in `internal/service/auth_test.go`; password login on a provisioned
      account answers the ordinary 401 (handler test)
- [ ] T023 [US2] Tests: each refusal against stub claim variants; provisioned account
      has its address book and works on a protected route; the race note holds (role
      decision requires count > 0)

**Checkpoint**: Story 2's five acceptance scenarios green against the stub.

## Phase 5: User Story 3 — link, and later unlink (P1)

**Goal**: the safe bridge for existing accounts, and its guard.

**Independent test**: link a password account via the stub, sign in with it, unlink,
password still works.

- [ ] T024 [US3] `POST /api/v1/auth/oidc/link` (JWT-protected, shares start's limiter):
      link-purpose flow row bound to `c.Locals("userID")` + the browser cookie; same
      auth_url mechanics
- [ ] T025 [US3] Link callback: identity `Create` with the UNIQUE(issuer,subject)
      violation mapped to `already_linked` — never an UPDATE, never a re-point
      (FR-021); idempotent when the pair already belongs to the same user; `DeleteCAS`
      consumption; 307 `/app/settings/sso?linked=true` / `?error=<code>`
- [ ] T026 [US3] `GET /api/v1/auth/oidc/identities` (`[]`, never null; display name from
      config) and `DELETE /api/v1/auth/oidc/identities/:id` (own row else 404;
      `409` set-a-password-first when no usable password and last identity)
- [ ] T027 [US3] `has_password` on `GET /users/me` (`internal/handler/user_handler.go`,
      `web/src/api/users.ts` — 001-owned: amendment rows)
- [ ] T028 [US3] SPA `web/src/views/settings/SsoSettingsView.vue` + route
      `/settings/sso` (010-owned router: amendment row): identity list, connect, unlink
      with the `has_password` pre-warning, the disabled state when OIDC is off
- [ ] T029 [US3] Tests: link round trip; cross-account conflict refused; unlink guards;
      404 on another user's identity id

**Checkpoint**: Story 3's four acceptance scenarios green.

## Phase 6: User Story 4 — the operator turns OIDC on (P2)

**Goal**: three values and a restart, and nothing breaks when the IdP does.

**Independent test**: armed config against the stub → only OIDC routes appeared; stub
stopped → every other route unchanged, start answers 503, `/health` green.

- [ ] T030 [P] [US4] `cmd/server/main.go`: the lockout warning when OIDC is off — count
      users whose only credential is an OIDC identity (identity + empty hash + no app
      password) (008-owned: amendment row)
- [ ] T031 [US4] Test: provider unreachable at start and mid-flow — 503 /
      `idp_unavailable`; password login, `/health`, one protected route all unaffected
- [ ] T032 [P] [US4] Docs: `docs/configuration.md` (nine keys, the lockout warning,
      self-signed guidance), `docs/api.md` (six routes + error codes),
      `.env.example`, `AGENTS.md` (route count, the cookie and error-code traps)

**Checkpoint**: quickstart Path A steps 1–4 and 3's negative checks hold by hand.

## Phase 7: User Story 5 — a passwordless user sets a password (P2)

**Goal**: the lockout loop closed.

**Independent test**: provisioned account sets a password from settings, signs in with
it, unlinks the identity.

- [ ] T033 [US5] `internal/service/auth.go` ChangePassword: current password required
      iff a hash is stored (001-owned: FR amendment row); tests: first set without
      current succeeds, second change without current refused
- [ ] T034 [P] [US5] `web/src/views/PasswordView.vue`: set-a-password copy (no current
      field) vs change-password, driven by `has_password`

**Checkpoint**: Story 5's three acceptance scenarios green.

## Phase 8: Polish & cross-cutting

**Goal**: the tree true, the gates green, the release describable.

- [ ] T035 `specs/011-oidc-sign-in/spec.md`: flip every Code Paths entry to backticked
      claims (each already done per-commit — this task verifies none were missed);
      Enforced By entries get their real backticked test names; Known Divergences
      re-read against the shipped behaviour; Status stays `draft` until the release tags
- [ ] T036 Sibling-spec audit: 001 (LoginView, `/auth/config`, rate-limit constants,
      shared mint, empty-hash, `has_password`, first-password, **FR-014's public-route
      list**), 008 (config keys, route registration, migrations, expectedTables, startup
      lines), 010 (two routes) — every amendment row present, every citation pointing at
      real lines
- [ ] T037 Full gates from the repo root: `make test`, `make lint`, `make specs`,
      `make e2e`; from `web/`: `npm run test` and `npm run build`; CHANGELOG
      `[Unreleased]` updated to the implementation reality
- [ ] T038 Manual walk: quickstart Path A end-to-end against a real Pocket-ID (the
      eight steps including the deliberate guard-firings)

## Dependencies

```text
Phase 1 ──► Phase 2 ──► US1 (Phase 3) ──► US2 (Phase 4) ──► US3 (Phase 5) ──► Phase 8
                                              │                    │
                                              └── US4 (Phase 6) ───┤ (parallel with 5/7 after 4)
                                                                   │
                                                    US5 (Phase 7) ┘ (after 5: needs has_password)
```

- US1 needs Phase 2 wholesale (flow rows, discovery, stub). US2 needs US1's callback
  path. US3 needs US1's flow mechanics. US4 and US5 are independent of each other; US5
  needs US3's `has_password`.
- Parallel inside phases: T002 against T004–T006; T008 against T009; T030 against T032;
  T034 against T033's test writing.

## MVP scope

Spec 011's stage 1: phases 1–5 **backend tasks only** (T001–T018, T021–T023, T024–T027
minus the SPA tasks), curl-testable against the stub — a complete, guarded login
feature. Stage 2 (the SPA tasks) makes it walkable in a browser. US1+US2 backend
already delivers the passwordless sign-in value; US3 backend unlocks existing accounts.
