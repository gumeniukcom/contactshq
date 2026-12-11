# API Contract: OpenID Connect Sign-In (Phase 1)

The interface this feature exposes: six routes (three public, three protected), one
additive block on an existing public endpoint, one additive field on `/users/me`, nine
config keys, one cookie, and a closed error-code set. Everything an operator, a client
author or the SPA needs is on this page. The local token response is byte-for-byte the
password-login shape — `{"access_token", "refresh_token", "expires_at"}` — minted by the
same code path.

## Configuration

YAML under `oidc:`, env via `CHQ_OIDC_*` (every key is in the explicit env-binding list):

| Key | Env | Default | Meaning |
|---|---|---|---|
| `oidc.issuer` | `CHQ_OIDC_ISSUER` | `""` | the provider's issuer URL. **Empty = feature off** |
| `oidc.client_id` | `CHQ_OIDC_CLIENT_ID` | `""` | the OIDC client ID |
| `oidc.client_secret` | `CHQ_OIDC_CLIENT_SECRET` | `""` | the OIDC client secret (confidential client) |
| `oidc.redirect_url` | `CHQ_OIDC_REDIRECT_URL` | `""` | override for the callback URL; empty = derived from the request host |
| `oidc.display_name` | `CHQ_OIDC_DISPLAY_NAME` | `"Single sign-on"` | the button label |
| `oidc.scopes` | `CHQ_OIDC_SCOPES` | `"openid profile email"` | space-separated; **must contain `openid`** (boot error otherwise; `openid` is additionally always sent) |
| `oidc.allow_provisioning` | `CHQ_OIDC_ALLOW_PROVISIONING` | `false` | first sign-in creates the account. Independent of `auth.allow_registration`. Refused on an empty instance; never an admin |
| `oidc.allow_insecure_endpoint` | `CHQ_OIDC_ALLOW_INSECURE_ENDPOINT` | `false` | permit an `http://` issuer |
| `oidc.skip_tls_verify` | `CHQ_OIDC_SKIP_TLS_VERIFY` | `false` | accept the provider's TLS without verification (self-signed LAN case; same accepted risk as the sync credential) |

Validation at boot: issuer set but client_id or client_secret empty → refuse to start,
naming the key; scopes without `openid` → refuse; issuer URL must have a host and no
userinfo/query/fragment, scheme https unless `allow_insecure_endpoint`.

The callback URL to register at the provider (when `redirect_url` is empty):
`<scheme>://<host>/api/v1/auth/oidc/callback` — derived from the request, honouring
trusted proxies.

## Routes

### `POST /api/v1/auth/oidc/start` — public, 10 req/min/IP

Begins a login flow. No body (empty JSON object accepted).

Response `200`:

```json
{"auth_url": "https://id.example.com/authorize?client_id=…&redirect_uri=…&response_type=code&scope=openid+profile+email&state=…&code_challenge=…&code_challenge_method=S256&nonce=…"}
```

Side effects: a flow row (state, verifier, nonce, resolved redirect, 10-minute expiry);
expired rows purged; **sets the flow cookie** (below). The SPA navigates the top-level
window to `auth_url`.

Errors: `503 {"error":"identity provider unreachable"}` (discovery failed — the only
error this route can produce; it makes no other provider call).

### `GET /api/v1/auth/oidc/callback?code=&state=` — public, 20 req/min/IP

The provider redirects the browser here. Not an SPA route; this is the server consuming
the flow. Outcomes are always a `307` redirect:

- login success → `/app/auth/callback?code=<one-time-code>`
- link success → `/app/settings/sso?linked=true`
- any failure → `/app/auth/callback?error=<code>` (login) or
  `/app/settings/sso?error=<code>` (link), where `<code>` is from the closed set below.

The provider may also redirect here with `?error=access_denied` and no code (consent
declined): the flow is consumed, no provider call is made, the redirect carries
`consent_refused`.

### `POST /api/v1/auth/oidc/token` — public, 10 req/min/IP

Exchanges the one-time code for the local session. Body:

```json
{"code": "<the one-time code>"}
```

Response `200` — identical shape to `POST /api/v1/auth/login`:

```json
{"access_token": "…", "refresh_token": "…", "expires_at": 1790000000}
```

Requires the flow cookie (constant-time match). Deletes the code (single use); clears
the cookie. Errors: `401 {"error":"invalid or expired sign-in code"}` (unknown, expired,
used, or cookie mismatch); `400` malformed body.

### `POST /api/v1/auth/oidc/link` — JWT-protected, shares start's limiter

Begins a link flow bound to the caller. No body. Response `200 {"auth_url": "…"}` —
same cookie mechanics as start.

### `GET /api/v1/auth/oidc/identities` — JWT-protected

```json
{"identities": [{"id": "…", "issuer": "https://id.example.com", "subject": "…", "display_name": "Pocket ID", "created_at": "2026-12-11T…"}]}
```

The list is `[]`, never null (the standing slice rule). `display_name` comes from
config, not the row.

### `DELETE /api/v1/auth/oidc/identities/:id` — JWT-protected

Deletes the caller's own identity (another user's id → `404 {"error":"not found"}`).
Success `204`. Refusal `409 {"error":"set a password before removing your last sign-in method"}` —
only when the account has no usable password and this is its last identity.

## Additive changes to existing endpoints

- `GET /api/v1/auth/config` (public) gains, exactly when the feature is armed:

```json
{"registration_open": false, "oidc": {"display_name": "Pocket ID", "allow_provisioning": true}}
```

Absent `oidc` key entirely when off. No issuer URL, no client ID.

- `GET /api/v1/users/me` (protected) gains `"has_password": true|false`.

## The flow cookie

Set by `/start` and `/link`: `HttpOnly`, `SameSite=Lax`, `Path=/api/v1/auth/oidc`,
`Max-Age=600`, `Secure` when the request is https. Name: `chq_oidc_flow` (value ≥122-bit
random). Compared (constant time, against a stored hash) at the callback and at the
exchange; cleared on exchange completion. Not a session — it only proves the browser
finishing the flow started it.

## The closed error-code set

Every failure surfaces as exactly one of these codes — in a redirect query (`?error=`)
for callback-stage failures, or as the exchange's `401` for code-stage failures.
Internal error text never reaches the browser. Adding a code is a spec amendment
(spec 011, FR-026).

| Code | Stage | Meaning (SPA copy essence) |
|---|---|---|
| `state_invalid` | callback | state unknown, expired or already used → "The sign-in request expired — try again." |
| `cookie_missing` | callback / exchange | binding cookie absent or mismatched → "Sign-in needs cookies for this site." |
| `consent_refused` | callback | provider redirected with an OAuth error, no code |
| `idp_unavailable` | callback | provider unreachable during exchange |
| `token_invalid` | callback | ID token failed verification — signature, issuer, audience, expiry, or nonce |
| `email_missing` | callback | provisioning needs an email claim; none came |
| `email_unverified` | callback | `email_verified` present and false |
| `email_taken` | callback | email already claimed by an account |
| `bootstrap_refused` | callback | instance has zero accounts; first account is local |
| `not_linked` | callback | no identity, provisioning off |
| `already_linked` | callback (link) | the (issuer, subject) belongs to another account |
| `code_invalid` | exchange | code unknown, expired, used — `401` at `/token` |

## Rate limits (new constants, 001's ratelimit.go)

| Route | Limit | Bucket |
|---|---|---|
| `POST /auth/oidc/start` | 10/min/IP | own |
| `GET /auth/oidc/callback` | 20/min/IP | own |
| `POST /auth/oidc/token` | 10/min/IP | own |
| `POST /auth/oidc/link` | shares start's | — |

429 body: `{"error":"too many attempts, try again later"}` (the standing shape).

## What deliberately does not change

`POST /auth/login`, `/auth/refresh`, `/auth/register` (a password login attempt on a
passwordless account answers the ordinary `401` invalid credentials); every protected
route's auth middleware; CardDAV Basic auth and app passwords; MCP; the Google sync
flow; `/health`; the axios client's refresh interceptor (`/auth/` prefix already exempts
the new routes). `PUT /users/me/password` changes one rule only: current password is
required **iff** a password is set.
