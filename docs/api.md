# The HTTP API

All API endpoints live under `/api/v1/`. Authentication uses Bearer JWT tokens: sign in
with `POST /auth/login`, send `Authorization: Bearer <access_token>`, refresh with
`POST /auth/refresh` while the refresh token is valid.

Errors are always `{"error": "..."}`. `GET /health` is public and reports database
connectity, version, schema version and queue depth (see
[administration.md](administration.md#health)).

This is a map, not a generated reference — `internal/handler/handler.go` registers the
authoritative list. The worked examples below cover the calls most integrations start
with; [authentication.md](authentication.md) covers the three credential mechanisms and
the rate-limit buckets, and [errors.md](errors.md) lists every status and code you can
get back.

```
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
GET    /api/v1/auth/config      (public: {"registration_open": bool, "oidc": {...}?})
POST   /api/v1/auth/oidc/start     (public: {"auth_url": "..."}; sets the flow cookie)
GET    /api/v1/auth/oidc/callback  (public: the provider's redirect lands here; always 307)
POST   /api/v1/auth/oidc/token     (public: {code} → the login response shape)

GET    /api/v1/users/me
PUT    /api/v1/users/me
PUT    /api/v1/users/me/password   (current password required iff one is set)
DELETE /api/v1/users/me

GET    /api/v1/auth/oidc/identities        (the caller's linked SSO sign-ins)
POST   /api/v1/auth/oidc/link              (starts a link flow for the caller)
DELETE /api/v1/auth/oidc/identities/:id    (409 when it is the last sign-in method)

GET    /api/v1/contacts
POST   /api/v1/contacts
GET    /api/v1/contacts/:id
PUT    /api/v1/contacts/:id
DELETE /api/v1/contacts/:id
POST   /api/v1/contacts/bulk-delete   (body: {"ids": [...]}, max 500)
DELETE /api/v1/contacts          (delete all)
GET    /api/v1/contacts/:id/vcard
GET    /api/v1/contacts/:id/qrcode
GET    /api/v1/contacts/facets   (categories, organisations and counts for the filter bar)

POST   /api/v1/import/vcard
POST   /api/v1/import/csv
GET    /api/v1/export/vcard      (optional ?ids=id1,id2 to export a selection)
GET    /api/v1/export/csv
GET    /api/v1/export/json

GET    /api/v1/pipelines
POST   /api/v1/pipelines
GET    /api/v1/pipelines/:id
PUT    /api/v1/pipelines/:id
DELETE /api/v1/pipelines/:id
POST   /api/v1/pipelines/:id/trigger
GET    /api/v1/pipelines/:id/runs

GET    /api/v1/sync/conflicts
GET    /api/v1/sync/conflicts/count
GET    /api/v1/sync/conflicts/:id
POST   /api/v1/sync/conflicts/:id/resolve
POST   /api/v1/sync/conflicts/:id/dismiss

GET    /api/v1/contacts/duplicates
GET    /api/v1/contacts/duplicates/count
GET    /api/v1/contacts/duplicates/:id      (one pair, every value of both contacts)
POST   /api/v1/contacts/duplicates/detect
POST   /api/v1/contacts/duplicates/:id/dismiss
GET    /api/v1/contacts/duplicates/settings
PUT    /api/v1/contacts/duplicates/settings
POST   /api/v1/contacts/merge
GET    /api/v1/contacts/merge-log           (with a snapshot of the discarded card)

GET    /api/v1/sync/providers
DELETE /api/v1/sync/providers/:id
POST   /api/v1/sync/carddav/connect
POST   /api/v1/sync/carddav/trigger
GET    /api/v1/sync/status
GET    /api/v1/sync/history

GET    /api/v1/credentials
POST   /api/v1/credentials
GET    /api/v1/credentials/:id
PUT    /api/v1/credentials/:id
DELETE /api/v1/credentials/:id

GET    /api/v1/backup/list
POST   /api/v1/backup/create
POST   /api/v1/backup/restore/:id      (?mode=merge|replace)
GET    /api/v1/backup/download/:id
DELETE /api/v1/backup/:id
GET    /api/v1/backup/settings
PUT    /api/v1/backup/settings
GET    /api/v1/backup/runs             (history, including manual and catch-up runs)
GET    /api/v1/backup/status           (last success, last attempt, next scheduled run)

GET    /api/v1/admin/users             (administrators only)
POST   /api/v1/admin/users
PUT    /api/v1/admin/users/:id/role
DELETE /api/v1/admin/users/:id

POST   /api/v1/app-passwords
GET    /api/v1/app-passwords
DELETE /api/v1/app-passwords/:id

GET    /api/v1/setup/ios-profile

CardDAV principal:    /dav/{email}/
CardDAV address book: /dav/{email}/addressbooks/contacts/
.well-known/carddav → /dav/ (RFC 6764)
```

Google sync is connected through the OAuth flow under `/api/v1/auth/google/*`, not through
the sync endpoints. Pipeline step `direction` values `pull`/`push`/`bidirectional` are
**deprecated** aliases — they still parse, but `import`/`export`/`two_way` are the
documented names.

## Conventions

- **Versioning**: every endpoint is versioned in the URL path — `/api/v1/…`. A breaking
  change will come as `/api/v2/`, never as a silent change under `v1`.
- **Authentication**: `Authorization: Bearer <access_token>`; the token comes from
  `POST /auth/login` or the OIDC flow and lives 1 hour (see
  [authentication.md](authentication.md)).
- **Errors**: always `{"error": "…"}` — see [errors.md](errors.md) for the status codes.
- **Content type**: request bodies are `application/json` (imports and the vCard export
  excepted — they are file uploads/downloads).
- **Lists** paginate with `limit`/`offset` and answer
  `{"contacts": [...], "total": <int>, "limit": <int>, "offset": <int>}`.

Listing parameters (`GET /contacts` and every list endpoint that documents them):

| Parameter | Type | Required | Meaning |
|---|---|---|---|
| `limit` | int | no | Page size, 1–200, default 50 (invalid values fall back to 50) |
| `offset` | int | no | Skip count, default 0 |
| `q` | string | no | Free-text search over names, email, phone, organisation, note |
| `sort_by` | string | no | Sort field, default `name` |
| `sort_dir` | string | no | `asc` (default) or `desc` |
| `org` | string | no | Filter by organisation |
| `category` | string | no | Filter by category, comma-separated for several |
| `has_email` | bool | no | Only contacts with (or without) an email: `true`/`1` |
| `has_phone` | bool | no | Only contacts with (or without) a phone: `true`/`1` |

## Worked examples

Sign in and list a page of contacts (curl):

```bash
TOKEN=$(curl -s -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"ada@example.com","password":"correct horse battery staple"}' \
  | python3 -c 'import json,sys; print(json.load(sys.stdin)["access_token"])')

curl -s 'http://localhost:8080/api/v1/contacts?limit=20&offset=0&sort_by=name&q=gravatar' \
  -H "Authorization: Bearer $TOKEN"
```

The same calls in Python — no SDK exists; `requests` against the JSON API is the supported
integration path:

```python
import requests

base = "http://localhost:8080/api/v1"

resp = requests.post(
    f"{base}/auth/login",
    json={"email": "ada@example.com", "password": "correct horse battery staple"},
)
access_token = resp.json()["access_token"]

session = requests.Session()
session.headers["Authorization"] = f"Bearer {access_token}"

page = session.get(
    f"{base}/contacts",
    params={"limit": 20, "offset": 0, "sort_by": "name", "q": "gravatar"},
).json()
print(page["total"], [c["first_name"] for c in page["contacts"]])
```

Create a contact — the `fields` object covers the projected properties (names, email,
phone, organisation, categories, note, dates; the full set is what the web form submits):

```bash
curl -s -X POST http://localhost:8080/api/v1/contacts \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{
        "fields": {
          "first_name": "Grace",
          "last_name": "Hopper",
          "email": "grace@example.org",
          "org": "US Navy",
          "categories": [" pioneers", "computing"]
        }
      }'
```

The answer is the stored contact, its `id`, and the derived `etag`:

```json
{
  "id": "6a9d3f1e-…",
  "etag": "\"b0391f…\"",
  "first_name": "Grace",
  "last_name": "Hopper",
  "email": "grace@example.org",
  "org": "US Navy",
  "categories": ["pioneers", "computing"]
}
```

Update it — `PUT /contacts/:id` **replaces** the properties the `fields` object covers
(see [Notes on the shape](#notes-on-the-shape)); fetch the current state first, modify,
then submit the whole object:

```bash
curl -s -X PUT http://localhost:8080/api/v1/contacts/6a9d3f1e-… \
  -H "Authorization: Bearer $TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{ "fields": { "first_name": "Grace", "last_name": "Hopper",
                    "email": "grace@navy.mil", "org": "US Navy",
                    "categories": ["pioneers", "computing"] } }'
```

## Single sign-on (OIDC)

Sign-in can be delegated to an OpenID Connect provider — Pocket-ID, Authentik, Keycloak,
Dex, Zitadel, Auth0, Okta; see [configuration.md](configuration.md#single-sign-on-oidc)
for the three keys that arm it. The flow: `POST /auth/oidc/start` returns the provider's
authorization URL and sets a cookie binding the flow to that browser; the provider sends
the browser back to `GET /auth/oidc/callback`, which always answers a 307 — to
`/app/auth/callback?code=<one-time>` on success (the SPA exchanges the code at
`POST /auth/oidc/token` for the same token pair password login returns), or to
`/app/auth/callback?error=<code>` on failure. The error codes form a closed set
(`state_invalid`, `cookie_missing`, `consent_refused`, `idp_unavailable`, `token_invalid`,
`email_missing`, `email_unverified`, `email_taken`, `bootstrap_refused`, `not_linked`,
`already_linked`, `code_invalid`, `signin_failed`) — never internal error text.

Accounts are matched strictly on the provider's (issuer, subject) pair; email is never a
match key. With `oidc.allow_provisioning` on, a first sign-in creates a passwordless
account (never on an empty instance, never an administrator). Existing accounts link the
provider from Settings → Single Sign-On; a provisioned account can set its first password
from Settings → Password and unlink afterwards.

## Notes on the shape

- `PUT /contacts/:id` takes a `fields` object that **replaces** every property it covers: a
  submit that omits `geo` clears `GEO`. Build updates as get → modify → submit the whole
  object. The same rule protects `update_contact` on the [MCP endpoint](mcp.md).
- Deletion propagates to connected sync providers, and has no undo; recovery is a backup
  restore.
- The CardDAV server supports the CalendarServer CTag extension and RFC 6578
  `sync-collection`, so clients fetch only what changed rather than the whole address book
  on every poll. See [carddav-clients.md](carddav-clients.md).
- `POST /backup/restore/:id` and the import endpoints run synchronously inside the request —
  one reason the server has no write timeout ([configuration.md](configuration.md)).
