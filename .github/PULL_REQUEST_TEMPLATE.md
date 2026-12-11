## What changes and why

One or two paragraphs. If this is a behaviour change, name the spec and the requirement
number it implements or amends (e.g. `010-web-shell, FR-015`) — `make specs` must stay green,
and the spec's `## Amendments` table should carry a row for the change.

## How it was tested

The gates you ran. CI runs them all, but the reviewer reads what you actually exercised:

- [ ] `go test ./... -race`
- [ ] `make lint` (golangci-lint)
- [ ] `make specs`
- [ ] `make e2e` (Playwright, from `web/`)
- [ ] `cd web && npm run lint && npm run format:check && npm run test`

## Checklist

- [ ] Behaviour changes have a spec requirement and an `## Amendments` row
- [ ] [CHANGELOG.md](../CHANGELOG.md) has an entry under `[Unreleased]`, including anything
      an operator must check before upgrading
- [ ] A new table carries a line in `expectedTables` (`internal/repository/migrate_postgres_test.go`)
- [ ] No secrets, credentials or real contact data in code, fixtures or screenshots
- [ ] vCard output still goes through `internal/vcard.EncodeCard` only
