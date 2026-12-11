# Configuration

ContactsHQ reads YAML config and environment variables through Viper. Every setting has a
sane default except one: the JWT signing secret, which has **no default** — the server
refuses to start without it.

Copy `configs/config.example.yaml` to `configs/config.yaml`, or use environment variables
with the `CHQ_` prefix (env wins over the file):

```yaml
server:
  port: 8080

database:
  driver: sqlite          # sqlite | postgres
  dsn: contactshq.db     # file path for SQLite, or a PostgreSQL DSN

auth:
  jwt_secret: ""          # required, min 32 chars — openssl rand -hex 32
  token_ttl: 1h
  refresh_ttl: 168h
```

## The signing secret

`auth.jwt_secret` / `CHQ_AUTH_JWT_SECRET` must be at least 32 characters and must not be a
known placeholder such as `change-me-in-production` — the server refuses to start otherwise.
Anyone who knows the secret can mint tokens for any account, including administrators, so
generate it (`openssl rand -hex 32`) rather than inventing it.

The secret is also the session kill-switch: there is no token denylist, so rotating the
secret and restarting is the supported way to invalidate every session at once. See
[administration.md](administration.md#revoking-every-session-at-once).

## Environment variables

| Env variable | Description |
|---|---|
| `CHQ_DATABASE_DRIVER` | `sqlite` or `postgres` |
| `CHQ_DATABASE_DSN` | SQLite file path or PostgreSQL connection string |
| `CHQ_AUTH_JWT_SECRET` | **Required.** JWT signing secret, min 32 chars |
| `CHQ_AUTH_ALLOW_REGISTRATION` | Open public sign-up (default `false` — see below) |
| `CHQ_AUTH_TOKEN_TTL` | Access-token lifetime (default `1h`) |
| `CHQ_AUTH_REFRESH_TTL` | Refresh-token lifetime (default `168h`) |
| `CHQ_SERVER_PORT` | HTTP port (default `8080`) |
| `CHQ_SERVER_TRUSTED_PROXIES` | Comma-separated proxy IPs/CIDRs whose `X-Forwarded-For` to trust (set behind a reverse proxy) |
| `CHQ_BACKUP_MAX_RESTORE_BYTES` | Cap on decompressed restore size (default `134217728`, 128 MiB) |
| `CHQ_MERGE_LOG_RETENTION_DAYS` | How long merge history is kept (default `30`) |
| `CHQ_SYNC_RUNS_RETENTION_DAYS` | How long pipeline run history is kept (default `90`) |
| `CHQ_SYNC_ALLOW_INSECURE_ENDPOINTS` | Permit plain `http` provider URLs (default `false` — see [sync.md](sync.md)) |
| `CHQ_SERVER_MAX_BODY_BYTES` | Largest request body (default `33554432`, 32 MiB) |
| `CHQ_SERVER_MAX_IMPORT_BYTES` | Largest import upload; must not exceed the above |
| `CHQ_SERVER_READ_TIMEOUT` | How long a client may take to send a request (default `30s`) |
| `CHQ_SERVER_IDLE_TIMEOUT` | How long an idle keep-alive connection is held (default `120s`) |
| `CHQ_CARDDAV_MAX_RESOURCE_BYTES` | Largest single vCard a device may upload over CardDAV (default `1048576`, 1 MiB) |
| `CHQ_MCP_ENABLED` | Turn on the MCP endpoint for AI assistants at `/mcp` (default `false` — see [mcp.md](mcp.md)) |

Every key needs an explicit binding in `internal/config/config.go` — if one is missing, its
`CHQ_` variable is silently ignored, and a test enforces that no key ships unbound.

## Timeouts: there is deliberately no write timeout

`CHQ_SERVER_READ_TIMEOUT` and `CHQ_SERVER_IDLE_TIMEOUT` exist; a write timeout does not, and
the server refuses to start if you set one. `POST /backup/restore/:id` and the import
endpoints run synchronously inside the request, so a write deadline would truncate an
operation that is still changing contacts.

## Body limits: what actually bounds memory

`CHQ_SERVER_MAX_BODY_BYTES` is the only limit that bounds memory — fasthttp reads a whole
body before any handler runs, so N concurrent uploads cost N × that value. Set it to what
import genuinely needs, not "with room to spare".

The per-route limits (import, CardDAV PUT) answer 413 with a specific message where a large
body is meaningless. They are policy, not protection: the body has already been read by the
time they refuse it. `CHQ_CARDDAV_MAX_RESOURCE_BYTES` in particular keeps an oversized card
out of the database and gives the device a specific refusal, but a contact that arrives
larger through the API or an import is still stored, and still syncs *down* to devices —
only device edits to it are refused. See [carddav-clients.md](carddav-clients.md).

## Who can create an account

`POST /auth/register` is **closed by default** (`auth.allow_registration`, default `false`).
Creating the *first* account is always allowed — that is how a new instance is bootstrapped,
and the first account becomes the administrator. After that, public sign-up returns `403`
unless `CHQ_AUTH_ALLOW_REGISTRATION=true`.

An administrator can add users at any time from **Admin → Users**, which goes through
`POST /admin/users` and is unaffected by this setting. `GET /auth/config` reports
`{"registration_open": bool, "oidc": {...}?}` without authentication, so you can check what
an instance currently accepts.

## Single sign-on (OIDC)

Sign-in can be delegated to an OpenID Connect provider — Pocket-ID, Authentik, Keycloak,
Dex, Zitadel, Auth0, Okta. Three keys arm it, all three together or none:

```bash
CHQ_OIDC_ISSUER=https://id.example.com        # the issuer URL, exactly as the provider reports it
CHQ_OIDC_CLIENT_ID=<from the provider>
CHQ_OIDC_CLIENT_SECRET=<from the provider>
```

Register the callback URL at the provider: `<scheme>://<host>/api/v1/auth/oidc/callback`
(derived from the request, honouring trusted proxies; `CHQ_OIDC_REDIRECT_URL` overrides it
for fixed-domain deployments). On the provider, restrict who may sign in — Pocket-ID does
it with per-client group allow-lists, Keycloak with client scopes; ContactsHQ runs no
allow-list of its own.

The remaining keys, with their defaults:

| Key | Default | Meaning |
|---|---|---|
| `oidc.display_name` | `Single sign-on` | the sign-in button's label |
| `oidc.scopes` | `openid profile email` | must include `openid` |
| `oidc.allow_provisioning` | `false` | a first sign-in creates a passwordless account. Independent of `auth.allow_registration` — the IdP's own gate is the trust boundary. Never applies to an empty instance (the first account stays local) and never creates an administrator |
| `oidc.allow_insecure_endpoint` | `false` | permit a plain-http issuer (LAN provider) |
| `oidc.skip_tls_verify` | `false` | accept a self-signed provider certificate. Accepted risk, the same as the sync credential's option: the client secret crosses an unverified channel. Prefer importing your CA |

**The lockout warning**: turning SSO off, or changing the issuer identifier (a trailing
slash is a different identity space), strands every account whose only credential was the
provider link. The startup log warns with the count when that is about to happen; the
recovery is `contactshq set-password <email>`, then sign in and relink. See
[api.md](api.md#single-sign-on-oidc) for the flow itself.

## Schedules

Pipeline and backup schedules are five-field cron expressions read in **UTC** — the settings
screen says so, and the container image runs in UTC so there is nothing to configure. If you
run the binary directly on a host in another time zone, `0 2 * * *` still means 02:00 UTC.
See [administration.md](administration.md#schedules-run-in-utc).
