# Duplicates and merging

Contacts accumulate copies — the same person imported twice, or synced in from two
providers. ContactsHQ finds the pairs, shows what makes them a pair, and merges them
value by value rather than picking a winner.

## How pairs are found

Duplicate detection reads two narrow `(contact_id, value)` projections of the child tables
— never a relation load, never a join — so it stays fast at ten thousand contacts.

A pair is reported when the two contacts share:

- an email address, or
- a normalised phone number (normalised: formatting and country prefixes folded).

Every address and number a contact holds counts, not just the first. Each pair says *what*
it matched on ("Same email: a@b.c") rather than a similarity percentage.

A value shared by more than 500 contacts is treated as saying nothing about identity (a
contact-center number, a shared inbox): its whole group is skipped, with a log warning and
nothing in the UI.

Detection runs when you ask — from the **Duplicates** screen or `POST
/contacts/duplicates/detect` — and results are stored with per-pair dismissals, so
dismissing a pair sticks. Settings control whether matching keys include secondary values.

## Merging

The merge screen resolves the result **value by value**: the work address from one record
and the home address from the other is expressible. The merge is one transaction that:

- transfers sync state to the surviving contact,
- tombstones the discarded one (so a sync export doesn't resurrect it, and a sync import
  updates the survivor instead of recreating the copy),
- keeps a 30-day history of every merge.

One decision to know about before your first merge: **"Apply remote" replaces the contact
outright**, discarding anything that exists only locally. It asks first, and there is no
undo in the app for that path.

## Undoing a merge

Every merge is recorded in the merge log with a snapshot of the discarded card
(`GET /contacts/merge-log`). Within `CHQ_MERGE_LOG_RETENTION_DAYS` (30 by default) you can
reconstruct the discarded side by hand from that snapshot; after that the log rows are
pruned. For a guaranteed recovery path, restore from a [backup](backups.md).
