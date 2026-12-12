# Glossary

The vocabulary this documentation uses, one meaning per term. Where a term has a life
outside ContactsHQ (CardDAV, vCard), the definition says what it means *here*.

| Term | Definition |
|---|---|
| **Address book** | The per-user collection of contacts — one instance holds many isolated books. Every user has exactly one, also exposed as their CardDAV address book. |
| **Contact** | One person or organisation in an address book: a stored vCard plus the fields the API projects (names, email, phone, organisation, note…). Identified by its `id`; the vCard's `UID` is stable across sync systems. |
| **vCard** | The contact's canonical representation, a `text/vcard` document (vCard 4.0). Stored verbatim; the API's `fields` object is a projection of it, and `GET /contacts/:id/vcard` returns the card itself. |
| **ETag** | A per-contact version marker that changes on every write. Conditional writes present it back (`If-Match`); a mismatch is a `412`, never a silent overwrite. |
| **CTag** | The address book's collection-level version marker (the CalendarServer extension). A CardDAV client compares CTags to decide whether anything changed before listing cards. |
| **sync-collection** | RFC 6578: a CardDAV report that returns only what changed since a client-supplied sync token, instead of the whole book. |
| **App password** | A full-trust, non-expiring per-device credential used as HTTP Basic auth on CardDAV and the MCP endpoint. Revocation is instant; one per client. |
| **Provider** | An external contact source or destination the sync engine talks to: another CardDAV server, Google Contacts. A pipeline step names one. |
| **Pipeline** | A named sequence of sync steps plus an optional schedule. `direction` is per step, not per pipeline. |
| **Step** | One source→destination pair inside a pipeline. Source is always an external provider, destination is always `internal`; a step is an `import`, an `export`, or a `two_way` (legacy `pull`/`push`/`bidirectional` still parse but are deprecated). |
| **Credential** | A stored provider login (username/password or OAuth) referenced by a pipeline step. Its endpoint is validated at every entry point, including at pipeline runtime. |
| **Incremental sync** | A run that transfers only what changed since the last run — Google's sync token, CardDAV's RFC 6578. Providers without a delta fall back to a full listing. |
| **Conflict** | A contact modified both locally and on a remote since the last successful sync. The engine merges field-by-field; what it cannot merge is queued. |
| **Base / local / remote** | The three versions a conflict compares: base is the last agreed state, local is the instance's edit, remote is the provider's edit. |
| **Field conflict** | A per-property diff inside one conflict — base/local/remote values for a single field, resolved individually in the UI. |
| **Duplicate pair** | Two contacts in one book matched by a shared email address or a normalised phone number (the pair says which). |
| **Merge** | Combining a duplicate pair value by value; the discarded card is snapshotted in the merge log for a 30-day undo. |
| **Provisioning** | Creating an account on first OIDC sign-in (passwordless, never an administrator, never on an empty instance). Gated by `oidc.allow_provisioning`. |
| **Issuer / subject** | The pair that identifies an OIDC identity: who issued the token, and their identifier for the user. The only match key for SSO accounts. |
| **Principal** | The CardDAV/WebDAV per-user root (`/dav/{email}/`) — the URL a client starts discovery from. |
| **MCP endpoint** | The optional Model Context Protocol server the instance exposes for AI assistants, authenticated with an app password. Off by default. |
