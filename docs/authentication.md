# Authentication & rate limits

There are three ways to authenticate to a ContactsHQ instance, each for a different kind of
caller: a JWT pair for the web UI and API scripts, OpenID Connect single sign-on for
people, and app passwords for protocol clients (CardDAV) and AI assistants (MCP).

## The JWT pair

`POST /api/v1/auth/login` with an email and password returns:

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs…",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs…",
  "expires_at": 1797000000,
  "user": { "id": "…", "email": "ada@example.com", "role": "admin", "display_name": "Ada" }
}
```

- The **access token** goes in `Authorization: Bearer <access_token>` on every protected
  call. It lives **1 hour** (`auth.token_ttl`).
- The **refresh token** lives **168 hours** (`auth.refresh_ttl`) and is exchanged at
  `POST /api/v1/auth/refresh` for a fresh pair. Refreshing is cheap (an HMAC check), so it
  is limited generously — see the rate-limit table below.
- There is no token denylist: these lifetimes **are** the revocation window. The only way
  to cut every session at once is rotating `CHQ_AUTH_JWT_SECRET` — every issued token dies
  immediately, including app-password sessions that cache a minted token.
- Passwords are hashed with Argon2id; login and register are expensive on purpose
  (a ~64 MiB hash), which is why they share the tightest rate-limit bucket.

## Single sign-on (OIDC)

When `oidc.issuer`, `oidc.client_id` and `oidc.client_secret` are set, sign-in can be
delegated to an OpenID Connect provider — Pocket-ID, Authentik, Keycloak, Dex, Zitadel,
Auth0, Okta. The three keys arm it; see
[configuration.md](configuration.md#single-sign-on-oidc) for the details.

The flow is Authorization Code + PKCE: `POST /auth/oidc/start` returns the provider's
authorization URL and sets an HttpOnly cookie binding that flow to the browser; the
provider redirects back to `GET /auth/oidc/callback`, which answers a 307 to the SPA with
a **one-time exchange code**; the SPA trades it at `POST /auth/oidc/token` for the same
JWT pair password login returns. No token ever appears in a URL. Failures surface as one
code from a closed set — the [error reference](errors.md#single-sign-on-error-codes) lists
them all.

- Accounts match strictly on the provider's **(issuer, subject)** pair. Email is never a
  match key — a provider asserting someone else's email cannot take over an account.
- With `oidc.allow_provisioning` on, a first sign-in creates a passwordless account —
  never on an instance with zero users, never with the administrator role. A passwordless
  account sets its first password from Settings → Password without a current password.
- An existing account links a provider from Settings → Single Sign-On, and unlinking the
  last sign-in method is refused with `409` until a password exists.

## App passwords

An app password is a separate credential minted from Settings → App Passwords, shown once,
usable as HTTP Basic authentication where the API expects it: the **CardDAV** endpoints and
the **MCP endpoint**. See [carddav-clients.md](carddav-clients.md#use-an-app-password-not-your-account-password).

An app password is **full trust for that account** — it is not scoped, and it does not
expire. Deleting it revokes access on the very next request. Use one password per client
so each can be revoked independently; the account password itself is deliberately refused
on those endpoints.

## Rate limits

Per client IP, one-minute windows. The body of a `429` is always
`{"error": "too many attempts, try again later"}`.

| Bucket | Requests/min | Covers |
|---|---|---|
| Credentials | 10 | `POST /auth/login`, `POST /auth/register` — shared, so a spray on one spends the other |
| Refresh | 60 | `POST /auth/refresh` |
| Expensive operations | 5 | import, export, backup create/restore, duplicate detection, pipeline triggers — deliberately **one shared bucket**: the point is to bound the total CPU and memory, not each door into it |
| OIDC start/link | 10 | `POST /auth/oidc/start`, `POST /auth/oidc/link` — its own bucket, so an OIDC spray cannot lock the password-login bucket |
| OIDC callback | 20 | `GET /auth/oidc/callback` (double-submits count) |
| OIDC exchange | 10 | `POST /auth/oidc/token` |

Behind a reverse proxy every request can arrive with the proxy's address, which makes the
bucket shared by all clients — the limits are chosen to stay clear of normal use even
then. See [reverse-proxy.md](reverse-proxy.md).
