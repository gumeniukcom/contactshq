# Contributing to ContactsHQ

Thank you for considering a contribution. This project is spec-first: a behaviour change
starts as a requirement in a spec, not as a pull request. That workflow keeps the
documentation true, and it is enforced by the build — read
[specs/README.md](specs/README.md) and [.specify/memory/constitution.md](.specify/memory/constitution.md)
before your first change.

## Development setup

- **Go** — the exact patch version is pinned in `go.mod`; your toolchain follows it.
- **Node.js** — for the web frontend.

```bash
make build    # frontend + binary (the SPA is embedded via go:embed)
make run      # build and run against SQLite
```

The [AGENTS.md](AGENTS.md) file carries the traps an agent (human or otherwise) hits while
editing this repository — the Go/fork/encoder/migration gotchas. Skim it before touching
Go code.

## Making a change

1. **Find the spec that owns the file.** Every path under `cmd/`, `internal/`,
   `migrations/`, `web/src/`, `.specify/`, `.claude/` and `.agents/` is owned by exactly
   one spec; `make specs` fails the build when that stops being true. If you are changing
   behaviour, the change is a new or amended requirement in that spec — with an
   `## Enforced By` citation and a row in its `## Amendments` table — not only in the code.
2. **Migration? Forward-only, additive-only.** `CREATE TABLE`, `CREATE INDEX`, and
   `ADD COLUMN` with a DEFAULT are allowed; `DROP COLUMN`, renames, `NOT NULL` without a
   default and `CREATE INDEX CONCURRENTLY` are not (migrations run inside a transaction,
   and nothing ever applies the `.down.sql` halves). Numbers are assigned at merge time,
   not planning time — renumber on rebase. A new table means a new line in `expectedTables`
   (`internal/repository/migrate_postgres_test.go`) in the same PR.
3. **vCard output goes through `internal/vcard` only.** `EncodeCard` is the single writer;
   calling `gvcard.NewEncoder` elsewhere corrupts PHOTO/URL/CATEGORIES values. Changing the
   encoder moves `ContentHash` and `LocalETag` for affected cards — treat it as a
   maintenance-window change.
4. **Run the gates.**

   ```bash
   make test      # Go suite — run with -race the way CI does: go test ./... -race
   make lint      # golangci-lint
   make specs     # the spec ownership gate
   make e2e       # Playwright against a scratch server (cd web && npx playwright install chromium first)
   ```

   Frontend gates run from `web/`, never the repository root (the `@/` alias does not
   resolve there):

   ```bash
   cd web
   npm run lint && npm run format:check && npm run test
   ```

5. **Update [CHANGELOG.md](CHANGELOG.md)** under `[Unreleased]`, in
   Keep-a-Changelog style. Say what changed *and what an operator must check*.

## Tests

- The Go suite runs against in-memory SQLite. A test that must pass on PostgreSQL lives in
  package `repository`, is named `TestPostgres…`, and CI runs it against a real PostgreSQL —
  anywhere else it simply never runs against PostgreSQL.
- The frontend has unit tests (Vitest) and an e2e suite (Playwright) with an axe scan over
  every authenticated route in both themes — keep both clean.

## Commit and pull-request conventions

- History is linear: maintainers merge **fast-forward only**, and feature branches are
  deleted after merge. Keep your branch rebased on `master`.
- One concern per PR, described in terms of the spec requirement it implements or amends.
- Commits are scanned for secrets (gitleaks) by the pre-push hook and CI; never put a
  credential in code, config or history. `CHQ_AUTH_JWT_SECRET` has no default and no
  placeholder for exactly this reason.
- Error messages that reach a client are deliberate: never return an internal error's text
  from an API handler — the error handler answers a fixed message for anything that is not
  a `*fiber.Error`.

## Reporting issues

Bugs and feature requests go to [GitHub Issues](https://github.com/gumeniukcom/contactshq/issues).
Security reports are **not** for the issue tracker — see [SECURITY.md](SECURITY.md).

## License

By contributing, you agree that your contributions are licensed under the
[Elastic License 2.0](LICENSE) that covers the project.
