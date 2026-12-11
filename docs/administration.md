# Running an instance

Everything an operator needs after installation: users, passwords, sessions, subcommands,
logs and health.

## Users and roles

- Each user has an isolated address book. Multi-user is the point: one instance, many
  independent books, all served from one CardDAV endpoint and one sync engine.
- The **first registered account becomes the administrator** — no other code assigns the
  role.
- An instance always keeps at least one administrator: demoting or deleting the last one is
  refused with `409`. The guard is a count followed by a write, so two simultaneous requests
  can still get past it.
- Public registration is closed by default; administrators add users from **Admin → Users**
  regardless. See [configuration.md](configuration.md#who-can-create-an-account).

## Forgotten password

There is no email-based reset — the server sends no mail. Recover access from the machine
that runs it, using a subcommand of the same binary:

```bash
# Prompts twice, without echoing.
./contactshq set-password you@example.com

# Or read it from a pipe, for scripted use.
printf '%s\n' "$NEW_PASSWORD" | ./contactshq set-password you@example.com --stdin
```

Under Docker, run it inside the same container — the SQLite file belongs to uid 10001, and a
second process outside the container would be pointing at a different filesystem:

```bash
printf '%s\n' "$NEW_PASSWORD" | docker compose exec -T app ./contactshq set-password you@example.com --stdin
```

The password is never taken as a command-line argument — argv is visible in `ps`, shell
history and `docker inspect`.

Two things the command deliberately does not do, and says so when it runs:

- **Existing sessions stay signed in.** Access tokens keep working for their full lifetime
  (`auth.token_ttl`, 1h by default), refresh tokens for theirs (`auth.refresh_ttl`, 168h).
  The command prints the values *it* read, so run it where the server's configuration is —
  inside the container, not beside it.
- **A running server keeps its cached CardDAV verdicts for up to 5 minutes**, because the
  subcommand runs in its own process. Restart the server to drop the cache at once. A
  password changed through the web UI takes effect for CardDAV immediately.

Exit codes: `0` success, `2` usage error, `3` no such user, `4` database unreachable,
`5` database has no schema yet (start the server once so it can migrate). The database is
checked before the password is asked for.

## No administrator left

If an instance has no administrator — it lost one before the last-admin rule existed, or
the only one can no longer sign in — appoint one from the machine that runs it:

```bash
./contactshq set-role you@example.com admin
```

The role must be `admin` or `user`. Sessions that are already open keep the role they
started with until their access token expires; signing in again applies the new one.

## Revoking every session at once

There is no token denylist — checking one would mean a database read on every authenticated
request. The token lifetime is therefore the revocation window: an access token is valid
for an hour, a refresh token for a week.

To cut every session immediately, change the signing secret and restart:

```bash
CHQ_AUTH_JWT_SECRET=$(openssl rand -hex 32)   # then restart the server
```

Every issued token stops verifying at once and everyone signs in again. This is the
supported answer to "a token leaked" and to "I want everyone out now".

## Repairing vCards written by an older version

Releases before the per-property encoder escaped every vCard value the same way, which
corrupted three kinds of value: photo and URL data (`PHOTO:data:image/jpeg;base64\,…`,
which stopped photos rendering on iOS), category separators (`CATEGORIES:work\,friends` —
one category, not two), and values containing a carriage return. New and edited contacts
are written correctly from 0.5.0 on; cards already stored are not touched until you ask:

```bash
./contactshq reencode-vcards                                   # dry run: reports, changes nothing
./contactshq reencode-vcards --apply --reconcile-sync-state    # rewrites
```

**Before running it with `--apply`:**

1. Take a database dump. There is no undo.
2. Disable your sync pipelines, and re-enable them afterwards.
3. Expect every CardDAV client to re-download the address book — rewritten cards get new
   ETags.

`--reconcile-sync-state` is required rather than optional on purpose. Rewriting cards moves
`contacts.etag` while `sync_states.local_etag` still holds the old value, so the sync engine
would read the whole address book as locally modified and push all of it to Google or
CardDAV on the next run. The flag brings the sync state back in line in the same pass.
Running it twice is safe: the second pass reports nothing to do.

## Schedules run in UTC

A schedule is a five-field cron expression, and it is read in UTC — as the settings screen
says. The container image runs in UTC, so there is nothing to configure. If you run the
binary directly on a host in another time zone, the schedule still means what it says:
`0 2 * * *` runs at 02:00 UTC.

## Finding a request in the log

Every request is logged with an id, taken from `X-Request-Id` when a reverse proxy supplies
one and minted otherwise, and echoed back in the response header. That is the handle for
"it failed at 14:32": ask for the id from the response, then grep the log for it.

A *successful* `/health` check is not logged. The container health check polls it every 30
seconds, and an idle instance's log would otherwise consist of nothing else. A failing one
is always logged.

## Health

`GET /health` is public and reports:

- database connectivity — `503` with `"status":"degraded"` when unreachable; this is what
  the container's `HEALTHCHECK` and a monitoring probe should watch,
- the build version,
- the applied `schema_version` — the first question after an upgrade,
- `queue_depth`, so a backlog is distinguishable from an idle system. A deep queue is
  reported, never fatal: answering `503` for it would make the health check restart the
  process, and a restart is exactly what loses the queued jobs.

It carries nothing per-user: backup health lives behind authentication at
`GET /backup/status` (see [backups.md](backups.md)).
