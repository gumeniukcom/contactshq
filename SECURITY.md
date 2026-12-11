# Security policy

## Supported versions

The latest release is supported. Security fixes land on `master` and go out with the next
release; check [CHANGELOG.md](CHANGELOG.md) for what an upgrade involves. Schema migrations
are forward-only, so treat "take a backup, then upgrade" as part of applying a fix.

## Reporting a vulnerability

Use GitHub's private vulnerability reporting on this repository (**Security → Report a
vulnerability**), or email **i@gumeniuk.com** with `[contactshq security]` in the subject.

Please include reproduction steps, the versions involved, and any request-ids from your
logs (every request carries one — see [docs/administration.md](docs/administration.md#finding-a-request-in-the-log)).
Do not open a public issue for anything security-relevant.

You will get an acknowledgement within a few days; fixes are released as soon as practical,
and reporters are credited in the release notes unless they prefer otherwise.

## Scope and accepted risk

In scope: the ContactsHQ server — its HTTP surface, CardDAV server, sync engine, storage and
the embedded web app.

Worth knowing when you assess a report — these are documented design decisions, not
oversights:

- **No token denylist.** Token lifetimes are the revocation window (1h access / 168h
  refresh); rotating `CHQ_AUTH_JWT_SECRET` and restarting cuts every session at once.
- **Single-instance assumption.** One process, one database. Startup reconciliation is
  deliberately bounded to runs this process could not have started; multi-instance
  deployments are not supported.
- **Private network CardDAV endpoints are allowed.** LAN CardDAV is a supported setup;
  the sync client refuses cross-host redirects and validates endpoints at every entry
  point instead. Plain-`http` endpoints require an explicit opt-in.
- **App passwords are full trust** for the account (CardDAV and MCP, read and write); there
  is no per-endpoint scoping in this version. Mint one per consumer.
