# The MCP endpoint (AI assistants)

ContactsHQ speaks the Model Context Protocol — the protocol tools such as Claude Code
connect to — at `/mcp`. It ships **off**: set `CHQ_MCP_ENABLED=true` (or `mcp.enabled: true`
in the config) and restart to turn it on. There is nothing else to configure; the startup
log then says `mcp endpoint mounted`.

## Authentication

The endpoint uses the instance's own credentials, and only these two:

- An **app password** (Settings → App Passwords) — for anything expected to live longer than
  an hour. Create one per assistant or automation, so you can revoke exactly that one when
  it should stop working; revocation takes effect on the next request.
- A **login access token** from `POST /api/v1/auth/login` — for throwaway use; it expires
  after one hour, and there is no MCP client that refreshes it.

The account password is never accepted on `/mcp`, and MCP's native OAuth flow is not
implemented — clients that require OAuth discovery will not connect.

A Claude Code connection points at `/mcp` on your instance with an Authorization header
carrying the credential (there is no OAuth): `Authorization: Basic <base64 of
email:app-password>`.

## What the assistant can do

Five tools, nothing else: list and search your contacts, fetch one in full, create, update
and delete.

`update_contact` and `delete_contact` require the contact's `etag` from a prior
`list_contacts`/`get_contact`, so a stale read fails instead of overwriting. `fields` on
update replaces every property it covers — a proper update is get → modify → submit the
whole object. Deletion is permanent: it has no undo, it propagates to connected sync
providers, and recovery is a backup restore.

## The trust model

**One app password is full trust.** It opens CardDAV *and* MCP, read and write, for the
whole account — there is no per-endpoint or read-only scoping in this version. Treat every
password you mint as the account itself, and mint one per consumer.

**Where the data goes:** everything a tool returns is delivered to whatever model the
connecting client runs, typically a cloud provider. Enabling `/mcp` is your decision to
export contact data there. The server's own part in that is data minimisation — tool results
carry structured contact fields, never photos or raw vCards.

## Audit

Every tool call leaves one line in the server log (`mcp tool call`) with the tool name, your
user id, which credential was used, and how long the call took — never the contact content
itself. `/health` does not reflect the flag: a disabled optional endpoint is not degraded
health.
