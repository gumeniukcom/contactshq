# The HTTP API

All API endpoints live under `/api/v1/`. Authentication uses Bearer JWT tokens: sign in
with `POST /auth/login`, send `Authorization: Bearer <access_token>`, refresh with
`POST /auth/refresh` while the refresh token is valid.

Errors are always `{"error": "..."}`. `GET /health` is public and reports database
connectity, version, schema version and queue depth (see
[administration.md](administration.md#health)).

This is a map, not a generated reference — `internal/handler/handler.go` registers the
authoritative list.

```
POST   /api/v1/auth/register
POST   /api/v1/auth/login
POST   /api/v1/auth/refresh
GET    /api/v1/auth/config      (public: {"registration_open": bool})

GET    /api/v1/users/me
PUT    /api/v1/users/me
PUT    /api/v1/users/me/password
DELETE /api/v1/users/me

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
the sync endpoints.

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
