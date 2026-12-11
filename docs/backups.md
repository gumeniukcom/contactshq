# Backups and restore

Backups are per user: each user's address book, contacts, pipelines, credentials and app
passwords travel together. A backup can be taken on a schedule or on demand, optionally
gzip-compressed, with configurable retention — old files are deleted as new ones succeed.

## Where the truth lives

Backup history is recorded in the database, not inferred from the files on disk — retention
deletes files, so at `retention: 1` the only file present is always the newest one and
"when did this last succeed?" would have no answer from the filesystem.

- The **Backup** screen opens with one line: healthy, failing, overdue, never run, or off,
  with the error from the last failed attempt when there is one.
- Every attempt is recorded, including a manual one from the UI, so the status cannot
  quietly describe only the scheduled runs.
- `GET /backup/runs` returns the history; `GET /backup/status` returns last success, last
  attempt and the next scheduled run. Both are per user and behind authentication —
  [`/health`](administration.md#health) is public and deliberately carries none of this.

## What happens at startup

Two things, both bounded so they stay safe on the supported single-instance deployment:

- **Interrupted runs are closed.** A process killed mid-backup would otherwise leave rows
  reading "running" forever. Only runs that began before this process started are touched —
  an unbounded reconciliation would mark a *second* instance's live runs as interrupted,
  which is exactly why multi-instance setups are not supported.
- **A missed backup is caught up.** If scheduled backups are on and the last success is
  older than the schedule allows, one backup is queued — recorded with `trigger: catchup`.
  A cron schedule alone does not cover this: if the machine was off overnight, the next
  firing is tomorrow and the day's backup is simply gone.

## Restore

Two modes, chosen per restore:

- **merge** — the backup's contacts are added; existing contacts are untouched unless the
  backup carries a newer revision.
- **replace** — the address book is emptied and refilled from the backup. Everything not in
  the backup is gone; there is no undo, and the UI says so.

Two safeguards:

- A decompressed backup larger than `CHQ_BACKUP_MAX_RESTORE_BYTES` (128 MiB by default) is
  refused — the point is to stop a corrupted or swapped file from exhausting memory.
- Restore is synchronous and cancellable by the server, but cancellation never lands
  between "empty the address book" and "insert the backup's contacts" — a half-restored
  empty book is the failure mode that guard exists to prevent.

`POST /backup/restore/:id?mode=merge|replace` is the API surface; the UI's replace flow
locks its confirmation dialog so it cannot be dismissed mid-restore.

## Take a backup before upgrading

Schema migrations are forward-only — the way back from a migration is a restore, not a
rollback. See [installation.md](installation.md#upgrading).
