# Connecting CardDAV clients

ContactsHQ includes a CardDAV server. Connect your iPhone, iPad, Mac or Thunderbird and the
address book stays in step: clients that support the CTag extension or RFC 6578
collection sync fetch only what changed, not the whole book on every poll.

Paths:

- CardDAV principal: `/dav/{email}/`
- Address book: `/dav/{email}/addressbooks/contacts/`
- Discovery: `/.well-known/carddav` → `/dav/` (RFC 6764)

## Use an app password, not your account password

Create one under **Settings → App Passwords** per device (or per assistant). Revoking it
takes effect on the next request, and it keeps your real password out of the device's
credential store. An app password is full trust for that account — CardDAV *and* the
[MCP endpoint](mcp.md), read and write — so mint one per consumer and revoke exactly the
one that should stop working.

## iOS and iPadOS

The fastest route is the built-in profile generator: visit `/setup` on your instance for
step-by-step instructions, or go to **Settings → Connect Devices** in the app for a
one-tap profile download (`GET /setup/ios-profile`) that pre-fills the account.

Manual setup: add a CardDAV account with the server URL of your instance and your email +
app password.

HTTPS is required — iOS refuses CardDAV over plain HTTP. Terminate TLS in front of the
server with [reverse-proxy.md](reverse-proxy.md); Caddy does certificates for you.

## macOS Contacts

Add an account of type "CardDAV Manually", server URL as above, username your email,
password an app password.

## Thunderbird

Address Book → Add CardDAV Address Book, and paste the address book URL
`https://your-host/dav/{email}/addressbooks/contacts/`.

## The size limit on device uploads

A card a device uploads must fit `CHQ_CARDDAV_MAX_RESOURCE_BYTES` (1 MiB by default) or the
`PUT` is refused with `413`. An embedded photo is the usual way a contact gets that large.

The limit binds the CardDAV write path only: a bigger contact can still arrive through the
API, an import or an inbound sync, and it will still sync *down* to the phone — but the
phone can then never save an edit to it, and most CardDAV clients retry silently rather
than say so. If you have such contacts, raise the limit rather than leaving them read-only
on every device.
