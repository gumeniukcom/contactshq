# Research: OpenID Connect Sign-In (Phase 0)

Every decision below is grounded in the actual sources — the go-oidc v3 source was read
line-by-line for the wiring questions, the repo's own code for the precedents. Format:
decision, rationale, alternatives rejected.

## D1 — OIDC client library: coreos/go-oidc v3 on top of golang.org/x/oauth2

**Decision**: `github.com/coreos/go-oidc/v3` for discovery, ID token verification and the
token exchange, composed with the `oauth2.Config` the Google flow already uses.

**Rationale (verified in source, `oidc/oidc.go` and `oidc/verify.go`)**:

- `oidc.NewProvider(ctx, issuer)` fetches `issuer + "/.well-known/openid-configuration"`
  and **rejects a discovery document whose `issuer` differs from the configured one**
  (`IssuerMismatchError`) — exact-match issuer validation comes free.
- **HTTP client wiring is a context value, not a constructor argument**:
  `ctx = oidc.ClientContext(ctx, client)` sets the same context key
  `golang.org/x/oauth2` uses (`oauth2.HTTPClient`). Discovery reads it via `doRequest`,
  the provider stores the client, and the lazily-created remote key set
  (`p.remoteKeySet()`) attaches the same client to a `context.Background()`. One context
  line therefore reaches discovery **and** JWKS; `oauth2.Config.Exchange` honours the same
  key. Without it, discovery works but JWKS fetches fall back to `http.DefaultClient` —
  unbounded timeouts. This is exactly the trap the five-role review flagged.
- **Nonce is the caller's job** — the `IDToken.Nonce` field carries the doc comment
  "This package does NOT provide verification on the value of this field". Spec FR-011
  stands on this.
- Signature algorithms: the verifier accepts only RS/ES/PS/EdDSA, intersected with what
  discovery advertises. `none` and HS-family are structurally impossible — no extra
  configuration needed. `exp` is checked with zero leeway (recorded as a Known
  Divergence in the spec).
- Dependency verdict for govulncheck: go-oidc v3 requires `go-jose/v4 v4.1.8` (only
  advisory GO-2025-3485, fixed since 4.0.5) and `x/oauth2 v0.36.0` — **the exact version
  already pinned in this repo's go.mod**. Apache-2.0. No fork, no churn.

**Alternatives rejected**: `zitadel/oidc` (client+server SDK; we need a fraction of it,
and it would pull its own opinionated session machinery); hand-rolled JWKS on
`golang-jwt/v5` (more security-sensitive code to own for zero benefit); `ory/fosite`
(an OP library — wrong side of the wire).

## D2 — Getting the session into the SPA: one-time exchange code, not tokens in URLs

**Decision**: the callback redirects to `/app/auth/callback?code=<one-time>`; the SPA
exchanges the code at `POST /api/v1/auth/oidc/token` for the JWT pair.

**Rationale**: the SPA at the callback moment is unauthenticated (fresh browser, no
localStorage tokens — unlike the Google sync callback, which lands in an already-signed-in
session). Tokens must cross from server to browser somehow; the honest options are a URL
fragment (the implicit-flow delivery — leaks via history, extensions, shoulder-surfing,
and can't be single-use) or a server-held claim ticket. A one-time code with a 120-second
expiry, deleted on use, is the ticket: it grants exactly one mint, and if the URL leaks it
is inert after use (and bound to the browser, see D3).

**Alternatives rejected**: URL fragment (above); a short-lived session cookie minting the
pair on the SPA's first `/users/me` (invisible coupling, breaks the SPA's explicit
login-store model, harder to test); returning tokens on the callback redirect as query
params (worst of both).

## D3 — Browser binding: the flow cookie

**Decision**: `/start` sets a cookie — `HttpOnly`, `SameSite=Lax`,
`Path=/api/v1/auth/oidc`, `Max-Age=600`, `Secure` when the request arrived over https —
holding a random value whose SHA-256 hash is stored in the flow row. The callback and the
exchange both compare (constant time) the presented cookie against the row.

**Rationale**: without it the exchange code is a 120-second transferable login — the
review's S2. The IdP's redirect back is a top-level GET navigation, which `SameSite=Lax`
cookies ride on; the SPA's exchange POST is same-origin with a matching path, which they
also ride on. Everything else fails closed. The cookie is not a session: it proves "the
browser that started this flow is the browser finishing it", nothing more. Cost: the
"cookies disabled" case becomes an explicit error (`cookie_missing`) rather than a
mystery; and two concurrent flows in one browser race (last start wins, the earlier tab
errors and retries — recorded in the spec's Known Divergences).

**Alternatives rejected**: binding to IP (mobile networks switch mid-flow); binding
only at the exchange (a stolen code would still work if the thief's browser presents no
cookie — we'd be comparing absent to absent); declining the binding and documenting it
(the review's argument that it wouldn't survive scrutiny is accepted).

## D4 — Single-use as a conditional write, on both database drivers

**Decision**: "consumed" is decided by a conditional write whose row count is the gate,
never by read-then-write. Concretely:

- **State consumption (callback)**: `SELECT` the row by the state id, do the provider
  exchange and ID token verification, then the gate — for a login flow
  `UPDATE … SET exchange_code=?, user_id=?, code_verifier='', nonce='', expires_at=now+120s
  WHERE id=? AND exchange_code IS NULL`; for a link flow
  `DELETE … WHERE id=? AND code_verifier=?` (a compare-and-swap). Rows affected = 1 means
  this request owns the flow; 0 means state replay.
- **Code consumption (exchange)**: `SELECT` the row by the exchange code hash, then the
  gate `DELETE … WHERE exchange_code=?`. Rows affected = 1 means this request may mint.

**Rationale**: two concurrent requests both `SELECT` successfully; exactly one wins the
conditional write, because SQLite serialises writes per connection and PostgreSQL
per row; rows-affected is a single round trip. The provider's own authorization code is
additionally single-use at the IdP, so the gate protects our state row, not the code.
`DELETE … RETURNING` would collapse the two statements but buys nothing here and adds a
driver-support question (modernc SQLite ≥ 3.35 supports it, but the SELECT-then-gate form
works identically everywhere Bun runs).

**Alternatives rejected**: a `consumed` boolean flag set after checks (the classic
read-then-write double-mint); in-process mutexes (multi-driver, multi-connection, and
flow rows live in the shared database precisely so they don't belong to one process).

## D5 — Redirect URI: config override, request-derived fallback, stored in the row

**Decision**: `oidc.redirect_url` when set; otherwise `c.Protocol() + "://" + c.Hostname()
+ "/api/v1/auth/oidc/callback"` — the exact derivation `google_handler.go:40-44` uses,
which honours Fiber's trusted-proxy handling (`X-Forwarded-Proto`/`Host` only from
trusted addresses, set in `cmd/server/main.go`). The resolved value is stored in the flow
row and replayed verbatim at the token exchange, never re-derived (the trick
`google_oauth.go` plays by storing the redirect in `ProviderConnection.Endpoint`).

**Rationale**: the token exchange must present the same `redirect_uri` the authorization
request used, byte-for-byte — some providers validate it. Deriving it twice from two
different requests (start, callback) is a race against proxy headers; storing it once
removes the race. The operator override covers the fixed-domain case and the
"localhost vs container name" compose case.

**Alternatives rejected**: derive at callback only (mismatch risk); require the config
key always (breaks the zero-config same-host deployment the Google flow already
supports).

## D6 — The stub provider for tests

**Decision**: `oidc_provider_stub_test.go` in `internal/service` — an `httptest.Server`
plus a signing RSA key and helpers, exposing:

- `/.well-known/openid-configuration` — issuer = the stub's own URL, endpoints on itself;
- `/authorize` — parses the authorization request, records state/code_challenge/nonce,
  and 302s to the client's `redirect_uri` with a fresh code and the state echoed;
- `/token` — validates the code, honours `code_verifier` when the request carried a
  challenge (the stub records it), and returns `access_token` + a signed `id_token`
  with controllable claims (`sub`, `iss`, `aud`, `nonce`, `email`, `email_verified`,
  `name`, `exp` — every field a test needs to make **invalid** on purpose: wrong nonce,
  wrong audience, expired, foreign issuer);
- `/jwks.json` — the public key.

**Rationale**: the service's contract is "talk to a provider that follows the spec, and
refuse one that doesn't" — a controllable fake of exactly that boundary is the whole test
surface. Handler tests drive the full browser-less round trip against the real router:
POST start → follow the stub's authorize with the returned URL → GET our callback with
the stub's redirect → POST the exchange with the cookie from the start response
(`app.Test` surfaces cookies via the response headers; the callback/exchange requests
re-present them).

**Alternatives rejected**: a real Pocket-ID in CI (an entire second service to keep
healthy for six routes); mocking at the library boundary (would test our mocks, not the
protocol — and would have missed D1's nonce and client-wiring facts, both found by
reading the real library's source).

## D7 — Email at the provisioning boundary

**Decision**: trim + lower-case the claim, then uniqueness-check via `GetByEmail`.
Registration stores email exactly as typed — no normalisation exists anywhere in
`internal/service/auth.go` — so the OIDC boundary is deliberately **stricter** than
registration's, because a case-variant claim must not manufacture a second account.

**Rationale**: `GetByEmail` compares with `=` on TEXT, case-sensitive on both SQLite and
PostgreSQL. Registration's lack of normalisation is a pre-existing fact of spec 001, not
something this feature inherits quietly.

**Alternatives rejected**: parity with registration ("as registration normalises" — the
phrase was written before checking, and the check found there is nothing to be parallel
to); fixing registration's normalisation here (a behaviour change belonging to spec 001's
owners, not this feature's change).

## D8 — Provisioning reuses the account-creation sequence

**Decision**: the provisioning path creates the user row (empty `password_hash`, role
`user`, display name from claims) and the "Contacts" address book in the same sequence
`register` uses — extracted or called so there is **one** place that knows "an account
comes with an address book".

**Rationale**: FR-019 says a provisioned account behaves exactly like a registered one;
duplicating the sequence guarantees eventual drift. The policy around it (registration
policy, admin bootstrap) stays in `register`; provisioning deliberately bypasses the
registration policy (it is gated by `oidc.allow_provisioning` and the IdP) but never the
bootstrap rule (zero-users refusal, FR-017).

## D9 — The empty-password convention

**Decision**: a provisioned user is inserted with `password_hash = ""` (the NOT NULL
column is satisfied; the empty string is the marker for "no password").
`verifyPassword` against an empty stored hash always fails — argon2id parsing of the
empty string errors before any comparison — and this becomes an explicit test, because
the whole convention stands on it. `PUT /users/me/password` accepts a missing
current-password **iff** the stored hash is empty; `GET /users/me` reports
`has_password: stored hash != ""`.

**Rationale**: the schema cannot change to nullable without a migration the constitution
forbids (NOT NULL without default — the column already exists); the empty-string marker
is data-compatible on both drivers and checkable in one place.

**Alternatives rejected**: a sentinel hash like `!oidc!` (a magic string indistinguishable
from a real hash by code that doesn't know the convention; argon2 parse failure is
already the behaviour we want); a schema migration adding a nullable column (rejected by
constitution Principle I's spirit — a whole column for one boolean the hash already
encodes).

## D10 — Rate limits

**Decision**: three new constants in `internal/handler/middleware/ratelimit.go`
(001's file, amended): start 10/min/IP, callback 20/min/IP, exchange 10/min/IP — each
its own `RateLimiter` instance, so no OIDC flood can lock the password-login bucket
shared by register+login.

**Rationale**: the callback is hit by the browser's redirect (twice on double-submit);
20/min absorbs that without sharing a bucket with the argon2-weighted credential limit.
Sharing was considered and rejected: an OIDC spray would then become a password-login
denial of service.

## D11 — Startup behaviour

**Decision**: no network at boot (lazy discovery, FR-006). At boot, when armed, log
`oidc sign-in enabled (issuer=…, provisioning=…)`; when not armed, log a warning with the
count of users whose only credential is an OIDC identity (users with an
`oidc_identities` row and an empty `password_hash` and no app passwords — the exact query
is a count join, cheap at boot).

**Rationale**: the armed line follows the spec-009 "mounted and gated" logging pattern;
the lockout warning turns the two silent incidents the critic found (SSO disabled by a
lost env var; issuer changed) into a log line an operator greps for. `/health` stays
database-only — an IdP outage must not restart the container.

**Alternatives rejected**: fail-fast discovery at boot (an IdP hiccup becomes a
ContactsHQ outage — the contacts hub must outlive its login provider); an IdP probe in
`/health` (same failure mode, via the container health check).

## D12 — What the SPA does with the code

**Decision**: `OidcCallbackView` reads `?code=`, POSTs the exchange (the axios client's
`/auth/` prefix already exempts it from the refresh-detour logic), stores the pair
through the auth store's existing token-handling, then `history.replaceState` strips the
query (a reload must not resend a dead code). Errors render from the closed code table
(FR-026) as `role=alert` copy, the LoginView alert pattern. The start button navigates
the **top-level window** (`location.assign(authUrl)`) — not fetch-then-window-open,
which would land the callback in a tab that never started the flow.

**Rationale**: the axios interceptor's terminal-endpoint check keys on the `/auth/`
prefix — `/api/v1/auth/oidc/token` is exempt automatically; no client.ts change needed
(fewer 001-owned files touched).

## Resolved NEEDS CLARIFICATION

None remain: the spec's three open trade-offs (provisioning default, single vs multi
provider, cookie binding) were decided during specification and review; no technical
unknown survived Phase 0 — D1's source-reading closed the last one (library wiring and
nonce responsibility).
