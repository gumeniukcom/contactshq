# Feature Specification: MCP Service (Model Context Protocol)

Kind: component
Status: shipped
Constitution: v1.0.1

<!--
  Spec-first feature: nothing here is implemented yet. While Status stays draft, the
  content assertions are waived by the gate. Planned file paths and test names are
  deliberately written WITHOUT backticks and without Test-prefixed names so the
  ownership and enforcer checks do not resolve them; they become real claims in the
  same PR that lands the code.
-->

A self-hoster's contacts live in ContactsHQ; their assistant lives elsewhere. Today the
only ways to connect the two are screen-scraping the SPA or exporting a vCard dump —
neither answers "what's Anna's phone number" safely, and the export path hands the whole
address book to a cloud provider in one file. This spec adds an MCP (Model Context
Protocol) endpoint: the protocol assistants such as Claude Code speak, scoped to one
instance's own credentials, so the decision of which model provider sees contact data
stays with the person operating the instance. The mitigation this server owns is data
minimisation — summaries without photos, structured views without raw vCards — because
everything a tool returns is delivered to whatever model the connecting client uses.

## User Scenarios & Testing *(mandatory)*

### Consumer Story 1 - An AI assistant reads the address book (Priority: P1)

A person connects an MCP client (Claude Code, a desktop assistant, a custom script) to
their ContactsHQ instance. The client presents a static Authorization header — Basic
email:app-password for anything expected to live past an hour (access tokens expire
after one), or a pasted Bearer access token for throwaway use — completes the MCP
handshake, and can list, search and fetch contacts, so "what's Anna's phone number" gets
a sourced answer.

**Why this priority**: read access alone already delivers the core value — an assistant
that can answer questions about the user's contacts — with zero write risk. App-password
auth ships in the same first cut because no MCP client runs a login/refresh dance: a
Bearer-only first release would expire one hour into the user's first session.

**Independent Test**: initialize + tools/list + a list_contacts and get_contact round
trip against a running server, using an unmodified MCP client library, authenticated
both with a Bearer token and with Basic app-password credentials.

**Acceptance Scenarios**:

1. **Given** a user with 12 contacts, **When** the client calls list_contacts with no
   arguments, **Then** it receives page one (50 per page) with the total count.
2. **Given** contacts named "Anna Smith" and "Ann Pavlova", **When** the client calls
   list_contacts with query "ann", **Then** both are returned and nothing else.
3. **Given** a contact id from list_contacts, **When** the client calls get_contact with
   it, **Then** the full structured contact comes back — every property update_contact's
   fields object accepts, plus id and etag, and no photo blob or raw vCard.

### Consumer Story 2 - An AI assistant edits contacts (Priority: P2)

The connected assistant creates new contacts ("save this number for the garage"), updates
existing ones, and deletes them on request, passing through the same validation the HTTP
API applies and gated by the etag it just read.

**Why this priority**: writes complete the assistant use case, but they add risk, so they
ship after reads are proven.

**Independent Test**: create → update → delete round trip through tool calls, asserting
the same contact is visible through the HTTP API afterwards, and that a stale etag
blocks both the update and the delete.

**Acceptance Scenarios**:

1. **Given** a connected client, **When** it calls create_contact with a first and last
   name, **Then** the tool returns the created contact's id and the contact appears in
   the HTTP API.
2. **Given** a contact, **When** the client calls update_contact with its current etag and
   a new phone, **Then** the stored contact carries the new phone, no other user-visible
   field changes (etag and updated_at do change), and the tool returns the updated contact.
3. **Given** a contact, **When** the client calls delete_contact with its current etag,
   **Then** the HTTP API answers 404 for that id afterwards; with a stale etag the answer
   is a conflict tool error and the contact is untouched.

### Consumer Story 3 - An automation connects with its own app password (Priority: P2)

An automation (script, agent runner, scheduled job) gets an app password minted for it
alone, so the credential it holds is revocable without touching anything else the account
uses. The owner knows the password is account-wide: it opens /dav and /mcp, read and
write, until per-credential scoping exists.

**Why this priority**: one credential per automation is the containment this feature
offers in v1; revocation must be immediate and observable.

**Independent Test**: a tool call authenticated with Basic email + app password, and a
401 on the very next call after that app password is deleted — no TTL grace.

**Acceptance Scenarios**:

1. **Given** an app password for user U, **When** a client calls any tool with Basic
   email:app-password, **Then** the call executes as U.
2. **Given** a previously successful call, **When** that app password is deleted, **Then**
   the next call answers 401 immediately.

### Consumer Story 4 - An operator turns MCP on (Priority: P3)

MCP ships off. An operator who wants an assistant endpoint sets one config key and
restarts; an operator who does not, never learns /mcp exists.

**Why this priority**: opt-in is the default's whole job; the audience is operators, not
users.

**Independent Test**: with mcp disabled, /mcp answers 404 and the rest of the app is
unaffected; with it enabled, the startup log states the mount.

### Edge Cases

- No Authorization header → 401 with WWW-Authenticate, before any MCP parsing — and
  before the 405 the transport would answer for a bad verb: the wrapper runs first.
- Expired Bearer token, a refresh token, or the account password over Basic → 401
  indistinguishable in status, body and timing from a wrong password.
- Unknown email over Basic → one dummy argon2 verification, so timing does not reveal
  which accounts exist.
- Tool arguments that fail input-schema validation → a JSON-RPC error from the SDK before
  the handler runs; arguments that pass the schema but are semantically wrong (unknown id,
  stale etag) → a tool result with isError and a client-safe message.
- A POST whose body is a top-level JSON array → 400 with static text before the SDK parses
  it: exactly one JSON-RPC message per request, so a batch cannot amplify one body into
  thousands of tool calls.
- A POST whose Content-Type is not application/json → 415 before the SDK parses it. This
  gate is the CSRF barrier: the server ships no CORS, and a browser cannot attach
  Authorization cross-origin without a preflight nothing will approve.
- A POST whose Accept header allows neither application/json nor text/event-stream → 400
  from the SDK, per the streamable-HTTP transport spec; do not "fix" it.
- Tool argument payload above the body cap → 413 from the SDK's request-body limit, before
  any dispatch.
- Page size out of range → reset to 50, exactly as GET /api/v1/contacts does.
- A contact whose serialized result would exceed the result bound → a tool result with
  isError pointing at the HTTP API for that id; never a truncated body.
- A contact field containing text that reads as instructions → returned as data. The
  server never interpolates contact content or argument values into anything the client
  executes or reads as instruction.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: The server MUST expose a single MCP endpoint at /mcp, speaking the Model
  Context Protocol over the streamable HTTP transport, built on the official Go SDK
  (github.com/modelcontextprotocol/go-sdk; MIT for existing code, Apache-2.0 for new
  contributions — both permissive), pinned in go.mod as a direct dependency whose version
  bump is a protocol-affecting change gated on the end-to-end enforcer below. The endpoint
  is mounted into the existing Fiber app through the gofiber adaptor bridge, the same
  net/http-to-Fiber pattern /dav uses; no second listener, no second port — a second
  server would buy per-request cancellation and native flush semantics (both irrelevant to
  stateless JSON) at the price of a second port, shutdown path and proxy surface. The
  build version is injected at handler construction (the handler.Services pattern);
  the fallback value is "dev".
- **FR-002**: The MCP handler MUST run in stateless mode with JSON responses: the SDK's
  streamable-HTTP options MUST explicitly set stateless operation and JSON responses (the
  options the SDK names Stateless and JSONResponse) — the SDK's default response
  format is text/event-stream, and without the JSON option this requirement is silently
  violated while the SDK's own client still connects, so only an explicit content-type
  assertion catches it. Consequences, stated as the testable claims: no Mcp-Session-Id
  header is ever issued, no persistent session state exists (the SDK's internal
  per-request session is ephemeral and closed by defer), GET and DELETE on /mcp are
  answered 405 with Allow: POST by the SDK's own stateless behaviour, and every POST
  response is application/json. Protocol-version negotiation is the SDK's, per its
  compatibility table; the 2026-07-28 protocol revision requires exactly this stateless
  mode, which the SDK supports.
- **FR-003**: The initialize response MUST identify the server as implementation name
  "contactshq" with the injected build version, and advertise the tools capability only.
  Prompts and resources capabilities MUST NOT be advertised: prompts would interpolate
  contact content into model instructions, and resources widen the read surface beyond
  what five bounded tools already cover. No sampling, roots or logging in v1 (deprecated
  by SEP-2577 in the 2026-07-28 protocol anyway). The initialize handshake exists only
  for clients on pre-2026-07-28 protocol revisions — 2026-07-28 clients require stateless
  operation and send no initialize — and the SDK serves both generations.
- **FR-004**: v1 MUST expose exactly five tools, and their names are the stable contract:
  list_contacts, get_contact, create_contact, update_contact, delete_contact.
  - **FR-004.1**: list_contacts takes an optional query string, optional limit and offset,
    and optional filters mirroring the query surface of GET /api/v1/contacts: category (an
    array, OR-matched), org (exact match), has_email, has_phone, sort_by (one of name,
    email, org, created_at, updated_at; anything else falls back to name), sort_dir (asc
    or desc). With a query it searches; without it lists. Limit is normalised exactly as
    the HTTP handler normalises it: default 50, values ≤ 0 or > 200 reset to 50. It
    returns an object with contacts, total, limit and offset, where each contact summary
    carries exactly: id, first_name, last_name, org, title, the primary email, the primary
    phone, etag, updated_at.
  - **FR-004.2**: get_contact takes an id and returns the full structured contact — every
    property update_contact's fields object accepts, plus the flat fields, id and etag —
    with vcard_data and photo blobs omitted: an LLM cannot consume a base64 photo, a
    single one can exceed the whole result budget, and the raw card duplicates every
    structured property. The shape makes a read-modify-write round trip lossless. A
    nonexistent or cross-user id is a tool error.
  - **FR-004.3**: create_contact takes the same input shape POST /api/v1/contacts takes —
    flat fields plus the structured fields object, which takes precedence over the flat
    fields when both are present, exactly as the HTTP input does — minus vcard_data,
    which MUST NOT be accepted: an MCP input that swaps whole cards hands an LLM
    wholesale card-writing power with none of the encoder's guarantees. It returns the
    created contact in the get_contact shape.
  - **FR-004.4**: update_contact takes an id, the etag of the contact as last seen, and
    the same partial input shape PUT /api/v1/contacts/:id takes (flat partial keys, or the
    structured fields object), again minus vcard_data. The fields object stays in the
    input because multi-value properties — emails, phones, addresses, urls — are only
    editable through it; the flat keys cannot express them. The tool layer MUST fetch the
    stored contact, compare etags, and answer a conflict tool error with no mutation on
    mismatch. The fields object keeps its full-replacement semantics — omitting a
    property clears it — and the tool's description MUST say so: "fields replaces every
    property it covers; keys you omit are cleared — get first, submit the complete
    object." The etag gate exists to force exactly that get-first pattern.
  - **FR-004.5**: delete_contact takes an id and the current etag, with the same
    precondition and conflict behaviour. Delete is immediate and permanent: no undo, no
    server-side confirmation (the protocol surface offers none), changes propagate to
    connected sync providers, and recovery is a backup restore. The tool's description
    MUST state all of this.
  - **FR-004.6**: Tool metadata is part of the contract: every tool carries a description
    and an input schema written for a model reader, with the enums above and the warnings
    from FR-004.4/FR-004.5. Unknown argument keys MUST be rejected by the schema —
    parity with the HTTP API's strict JSON decoding — never silently dropped; a
    typo'd field that vanishes is a silent no-op create.
- **FR-005**: Tool handlers MUST call ContactService methods with the same arguments the
  HTTP handlers pass, except where a Known Divergence records otherwise (the etag
  precondition, the excluded vcard_data input, the defined result projections). The MCP
  layer MUST NOT touch repositories directly, MUST NOT construct vCards itself (EncodeCard
  stays the single writer, via the service — constitution V), and MUST NOT accept any user
  identifier in tool arguments: the acting user comes from the authenticated request
  context and nowhere else.
- **FR-006**: /mcp MUST be authenticated by exactly two schemes, with one prohibition:
  - **FR-006.1**: Authorization: Bearer <token> accepts access tokens only, obtained from
    POST /auth/login and validated by the same AuthService token validation the JWT
    middleware uses. Refresh tokens MUST be rejected: a week-long credential pasted into
    a client config file is exactly what app passwords exist to avoid.
  - **FR-006.2**: Authorization: Basic email:app-password is served by the same
    authenticator /dav uses, extracted into a package owned by spec 001 (amended in the
    same PR) and imported by both mounts. The properties, each individually checkable:
    - *Shared mechanism.* One argon2id verifier, one verdict cache, one per-IP failure
      throttle, one argon2 concurrency bound, one invalidation hook. A third copy of the
      argon2id verifier is forbidden — two deliberately-divergent copies already exist,
      and the code's own comments say they must move together.
    - *Account-password policy.* The authenticator is parameterised by whether the
      account password is tried: /dav accepts it, /mcp MUST NOT (a client capable of
      Basic with the account password is capable of the login flow). The rejection MUST
      be indistinguishable from a wrong password in status, body, timing and logs — a
      distinguishable one is an oracle confirming the master password. The verdict cache
      key MUST include the policy, or a positive /dav account-password verdict replays
      on /mcp.
    - *Failure economics.* The per-IP failure throttle (429 + Retry-After) and the shared
      argon2 slot pool apply to /mcp's Basic path exactly as to /dav's: an
      unauthenticated POST with garbage credentials must not become the cheapest way to
      starve the process-wide hash budget both endpoints share. Unknown emails run one
      dummy argon2 verification for timing parity, so response time does not reveal
      which accounts exist.
    - *Proxies.* The trusted-proxy list MUST reach the /mcp mount the same way it
      reaches /dav: adaptor-borne requests never see Fiber's own proxy handling, and
      without it everyone behind the recommended reverse proxy shares one throttle
      bucket.
    - *Revocation.* Invalidation MUST be wired in the composition root so a changed
      password or a deleted app password stops opening /mcp immediately, not after the
      cache TTL — Story 3 depends on it.
    - *Attribution.* The authenticator reports which credential matched (kind, and
      app-password id for Basic) for the audit line in FR-009.1.
  - **FR-006.3**: Unauthenticated requests MUST get 401 with WWW-Authenticate (Basic
    realm="ContactsHQ", Bearer) before any MCP parsing happens, and before any 405 the
    transport would answer — the wrapper's precedence is part of the contract.
    Authenticated identity MUST propagate to tool handlers via the request context
    (context values cross the adaptor bridge; see Assumptions).
- **FR-007**: A single config key gates the endpoint: mcp.enabled, default **false** —
  opt-in, matching the project's closed-by-default precedent for exposure-widening keys
  (auth.allow_registration). Nothing can depend on /mcp existing yet. The flip to
  default-on is a recorded decision, not a vague intention: it is indexed in the backlog
  and gated on two conditions — the endpoint shipping with no authentication incident,
  and per-credential scoping or a read-only mode existing so "enabled" is not the only
  containment an operator has. When false the route is not mounted and /mcp answers 404.
  When the server starts it logs one line stating whether /mcp is mounted, so an operator
  can confirm the flag took effect without probing the endpoint. The key MUST be
  env-bound as CHQ_MCP_ENABLED with an entry in envBoundKeys. /health MUST NOT reflect
  the flag: a disabled optional endpoint is not degraded health, and flipping the compose
  healthcheck on a config flag would restart-loop otherwise-healthy containers.
- **FR-008**: /mcp carries the same body policy cap as ordinary JSON endpoints (2 MiB) by
  setting the SDK handler's request-body limit to that value; the SDK's default is 4 MiB
  and MUST be overridden. The SDK answers 413 before JSON-RPC dispatch. This is policy,
  not protection — the memory bound remains server.max_body_bytes, which fasthttp applies
  before any handler runs (constitution IV). The Fiber BodyLimit middleware on /api/v1
  does not see /mcp (app-level mount) and is not extended to cover it; the SDK option is
  this policy's single carrier, so no second, conflicting body-limit middleware appears.
- **FR-009**: The /mcp mount MUST be registered after the recover and request-logger
  middleware so requests are logged and panics are recovered — a panic inside the adapted
  handler is answered by the app-level recover middleware with a plain 500, which is
  acceptable and MUST NOT be "fixed" by removing the middleware. Request logs never carry
  tool arguments or results — they are contact data; the request logger's
  method/path/status/latency/ip shape already satisfies this, and the SDK's logging hook
  MUST stay unwired or be routed to the project logger at a level that cannot emit message
  payloads.
  - **FR-009.1**: Each tools/call is logged as exactly one structured line: request_id,
    tool name, authenticated user id and email (from the request context — never from
    arguments), credential kind (JWT or app password, with the app-password id for
    Basic), isError, and duration. Mutating calls (create, update, delete) additionally
    log the target contact id and outcome. Without this, every call is an identical
    POST /mcp line and "who deleted this contact" is unanswerable. Argument and result
    content remains excluded. Error causes may appear in server-side error logs (the
    project-wide convention) but never in the audit line or the response.
- **FR-010**: Error handling follows constitution III, with the duty stated per surface,
  because the SDK publishes what a tool handler returns:
  - Wrapper errors (401, 405, 413, 415, 400 from FR-006/FR-002/FR-008/FR-013): static
    text, written by the wrapper, which owns these bytes.
  - SDK protocol errors (malformed JSON-RPC, unknown methods, invalid params, version
    errors): generated by the SDK outside the wrapper's control — the enforcers MUST
    send such frames and assert the responses carry no Go internals, paths, or input
    reflection beyond the JSON-RPC error code.
  - Tool errors: a tool handler MUST classify every error before returning it — the SDK's
    typed handlers pack a returned error's text verbatim into the tool result. Service
    sentinel errors map to the same client-safe messages the HTTP API returns, from a
    single shared mapping extracted from the contact handler in the implementation PR
    (the strings currently live inline, per handler); every other error is logged with
    its cause and returned as an isError tool result with the fixed text "internal server
    error", so the model's conversation survives an internal failure. Tool error
    messages are selected from a static table keyed by failure reason: interpolation of
    argument values or stored contact values into messages, tool descriptions or
    initialize responses is forbidden — argument names may appear, values may not.
- **FR-011**: Results stay within the body policy cap by construction, not by a runtime
    byte check (the SDK writes the response and there is no post-hoc shrink): at most 200
    summaries per page of the fixed FR-004.1 shape, and blob fields excluded from every
    tool result. Result sets beyond the page cap are paginated, never truncated silently —
    the total count tells the client there is more. A single contact whose serialized
    result would still exceed the cap (only possible via a path that stored an oversized
    card) returns an isError tool result with static text pointing at the HTTP API for
    that id.
- **FR-012**: The MCP layer adds no persisted state: no table, no migration, no
    background goroutine, nothing to reconcile at startup, nothing to drain at shutdown
    (verified against the SDK's stateless mode: no session map is populated, and
    in-flight POSTs drain under the existing graceful shutdown).
- **FR-013**: The wrapper MUST gate two things before the SDK parses anything, because
    both are cheaper and safer as HTTP-level refusals: a POST whose body is a top-level
    JSON array is answered 400 with static text (exactly one JSON-RPC message per
    request — the SDK implements batch handling for legacy protocol revisions, and
    nothing else bounds a 2 MiB array of thousands of calls), and a POST whose
    Content-Type is not application/json is answered 415. The content-type gate is the
    CSRF barrier: the server ships no CORS, so a browser cannot send a credentialed
    cross-origin POST without a preflight that fails.
- **FR-014**: The rollout owes operator-facing artefacts, as requirements not implicit
    consequences: the CHANGELOG entry names the endpoint, its default-off state, the
    enable knob (CHQ_MCP_ENABLED=true + restart), its auth model, and the egress
    consequence (tool results go to whatever model provider the connecting client uses).
    The README operator section covers what /mcp is, how to enable and disable it, how to
    mint an app password with an explicit statement that it is account-wide — it opens
    CardDAV and MCP, read and write, with no scoping in v1 — how to point a client at it
    (URL + Authorization header, no OAuth discovery), where tool activity appears in logs
    (FR-009.1), an env-table row, and a mcp block in the example config. The same PR adds
    amendment rows to specs 001, 002, 004 and 008, whose owned files it touches (the
    authenticator extraction; the error-message mapping extraction; the CardDAV mount's
    consumption of the shared package; the mount, config key and startup line). Rollback
    is two-legged and both legs are clean: config-only
    (mcp.enabled=false, binary unchanged) and binary (previous release — no migration, no
    state, per FR-012).

### Key Entities *(include if the feature involves persisted data)*

- None. The MCP service is a protocol veneer over the existing contact and credential
  entities; it owns no data. Spec 002 owns contacts, spec 001 owns credentials and (by
  amendment) the shared authenticator, and nothing here changes either.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: An unmodified MCP client library, connected over HTTP, completes
  initialize → tools/list → tools/call round trips for all five tools against a running
  instance, with every tool response carrying Content-Type application/json.
- **SC-002**: Every tool call operates exclusively on the authenticated user's address
  book; cross-user ids are indistinguishable from nonexistent ones.
- **SC-003**: Without credentials /mcp answers 401; disabled it answers 404; enabled, the
  startup log says so; the rest of the server is unaffected by either state.
- **SC-004**: No new database tables, no migration, no change to the backup set.
- **SC-005**: An app password has no expiry: a Basic-authenticated client authenticates
  successfully after the access-token TTL has elapsed and after a server restart, and
  revocation is immediate (Story 3, acceptance 2).
- **SC-006**: A stale etag blocks both update_contact and delete_contact with a conflict
  tool error and zero mutations.

## Assumptions

- Tool results are delivered to the assistant and its model provider; the instance cannot
  control their retention. The mitigation this spec owns is data minimisation: summaries
  without photos, structured views without raw vCards. Per-tool redaction is backlog.
- Single-instance deployments only (an existing constraint of the whole project), which is
  what makes stateless MCP sufficient: no session state needs to survive anywhere.
- Target MCP clients can attach an Authorization header to their HTTP calls (Claude Code
  can). Clients that require full OAuth 2.1 discovery are out of scope in v1 — see Known
  Divergences.
- Prompt injection is the client's problem at the boundary this spec draws: contact
  content is returned as data and never interpolated into anything instructional. What a
  model does with the data afterwards is outside the server's control and inside the
  operator's decision to connect a model at all.
- The SDK's protocol compatibility table (2025-06-18 and newer clients) covers the client
  population worth serving in v1.
- Request cancellation does not cross the adaptor bridge (the fasthttp request context's
  Done channel never fires), so a tools/call runs to completion even if the peer
  vanishes — the same posture every other endpoint has. Context values do cross, which is
  what FR-006.3 relies on.
- Backlog, not v1: OAuth 2.1 resource-server metadata, sessions with SSE push, a
  read-only mode and per-credential scoping (the named next feature — see Story 3), a
  tool-execution concurrency semaphore (authenticated writes via /mcp are bounded exactly
  as the HTTP API's are: not at all — parity, not an oversight), tools for import,
  export, duplicates and pipelines.

## Status

shipped at v0.6.0. It was reviewed by a five-role panel (code review, critic,
architecture, devops, secops) before any implementation, and the findings are folded in.

## Code Paths

- `internal/mcp`

## References

- `github.com/modelcontextprotocol/go-sdk` — the official MCP Go SDK; the module, its
  licence and its protocol-compatibility table are the provenance of every protocol claim
  above. Its streamable-HTTP handler options (stateless operation, JSON responses,
  request-body limit, default 4 MiB) are relied on by FR-002 and FR-008.
- `cmd/server/main.go` (owned by spec 008) — the /dav adaptor mount and middleware order
  this spec's mount slots into, the credential-invalidator wiring FR-006.2 depends on, and
  the config wiring.
- `internal/config/config.go` (owned by spec 008) — where mcp.enabled and its
  envBoundKeys entry land.
- `internal/handler/middleware/auth.go` (owned by spec 001) — the Bearer/JWT validation
  pattern FR-006.1 reuses.
- `internal/carddav/auth.go`, `internal/carddav/authcache.go`,
  `internal/carddav/throttle.go` (owned by spec 001) — the Basic + app-password
  machinery FR-006.2 extracts into a shared package; the CardDAV server itself is spec
  004's.
- `internal/service/contact.go` (owned by spec 002) — the five operations every tool
  wraps, and the input shapes FR-004 mirrors.
- `internal/handler/contact_handler.go` (owned by spec 002) — the pagination
  normalisation and inline error strings FR-004.1 and FR-010 align with.
- `README.md`, `configs/config.example.yaml`, `docker-compose.yml` — the operator-facing
  artefacts FR-014 requires when this ships.

## Enforced By

- `TestMCPEndToEnd` (`internal/mcp/server_test.go`) — the official SDK client drives
  initialize, tools/list and a tools/call for every one of the five tools against the
  real handler over the real service layer, asserting the application/json responses,
  the five-tool contract with descriptions and schemas, the blob-free result shape, and
  that create → update → delete round trips are visible through the HTTP service —
  FR-001/002/003/004, SC-001.
- `TestMCPClientBasicAuth` (`internal/mcp/server_test.go`) — the same round trip
  authenticated with an app password — FR-006.2, SC-005's no-expiry half.
- `TestHandler_UnauthenticatedRequestsAreRefusedBeforeParsing`,
  `TestHandler_RefreshTokenIsRejected`, `TestHandler_ValidBearerPasses`,
  `TestHandler_BasicWithAppPasswordPassesAndAccountPasswordDoesNot`,
  `TestHandler_GarbageBasicFloodIsThrottled` (`internal/mcp/handler_test.go`) — the
  wrapper's auth surface: 401 before any MCP parsing with both challenges advertised,
  refresh tokens refused, the account password indistinguishable from a wrong password,
  deletion revoking on the very next request (no TTL grace), and garbage Basic
  eventually throttled with Retry-After — FR-006, SC-003's first half.
- `TestHandler_NonJSONContentTypeIsRefused`,
  `TestHandler_TopLevelArrayIsRefused`,
  `TestHandler_ResponsesAreApplicationJSON`,
  `TestHandler_BadVerbsGet401Before405WhenUnauthenticated`,
  `TestHandler_AuthenticatedBadVerbGets405` (`internal/mcp/handler_test.go`) — the
  pre-SDK gates: 415 for a non-JSON content type (the CSRF barrier), 400 for a
  top-level array, application/json on responses, and 401-before-405 precedence —
  FR-002, FR-013.
- `TestHandler_MalformedFramesGetStaticErrors` (`internal/mcp/handler_test.go`) —
  malformed frames, unknown methods and missing jsonrpc members get SDK answers that
  carry no internals — FR-010's second surface.
- `TestTools_CrossUserIdsAreNonexistent` (`internal/mcp/server_test.go`) — every tool
  called as user A against user B's contact behaves exactly as for a nonexistent id —
  FR-005, SC-002.
- `TestTools_StaleETagBlocksMutations` (`internal/mcp/server_test.go`) — a stale etag
  blocks both update_contact and delete_contact with a conflict error and zero
  mutations — FR-004.4/FR-004.5, SC-006.
- `TestTools_AuditLineRecordsIdentityNotContent` (`internal/mcp/server_test.go`) — a
  create leaves exactly one structured line with tool, user, credential kind and
  app-password id, and a sentinel argument value never appears in any captured log
  line — FR-009, FR-009.1.
- `TestTools_ResultBound` (`internal/mcp/server_test.go`) — a projection over the
  configured bound is an explicit error naming the HTTP API, never truncation —
  FR-011.
- `TestTools_UnknownArgumentKeyIsRejected` (`internal/mcp/server_test.go`) — a typo'd
  argument key fails the call naming only the argument, and nothing is created —
  FR-004.6.
- `TestAdvertisedMetadata` (`internal/mcp/server_test.go`) — the descriptions carry
  the full-replacement warning, the etag gate and the permanence of delete — FR-004.6.
- `TestEnvBinding_NoDefaultedKeyIsLeftUnbound` (`internal/config/env_binding_test.go`) —
  the env-bound half of FR-007.
- Job **Docker image**: the "MCP endpoint mounted and gated" step — mounted and
  enabled, /mcp answers 401 through the real composed binary; with the flag unset, the
  route is not mounted and answers 404 — FR-001, FR-007, SC-003's second half, and the
  only place the real composition is exercised.

## Known Divergences

Deliberate divergences from what the MCP HTTP transport specification recommends or from
the HTTP API's own behaviour, kept here so nobody mistakes them for gaps:

- No OAuth 2.1: the spec's native recommendation for HTTP transports is OAuth 2.1 with
  protected-resource metadata discovery. v1 instead accepts the instance's own credentials
  (login tokens and app passwords). Generic MCP clients that hard-require OAuth discovery
  will not connect; that population is traded away for not building an authorization
  server inside a contacts app.
- Opt-in by default: the endpoint ships disabled (FR-007), against the CardDAV precedent
  of always-mounted. The flip to default-on is a backlog-indexed decision with two gates
  — no authentication incident since shipping, and per-credential scoping or a read-only
  mode existing — not a version number nobody owns.
- Stateless only: no GET SSE stream, no server-initiated messages, no progress
  notifications, no tools/list_changed. A client that wants change notification re-lists.
- Authenticated tool calls carry no request-rate limiter of their own — parity with
  /api/v1's contact routes, not an oversight — while unauthenticated Basic attempts
  inherit the CardDAV per-IP throttle and shared argon2 bound. A tool-execution
  semaphore is backlog.
- The account password is not accepted over Basic on /mcp, unlike /dav: an MCP
  credential should not be the master password. The rejection is indistinguishable from
  a wrong password (FR-006.2), so the divergence is invisible to an attacker and
  documented for operators.
- update_contact and delete_contact require an etag the HTTP API does not (FR-004.4/
  FR-004.5), and vcard_data is not accepted as tool input (FR-004.3): both narrow the
  write surface to what a model caller can use safely.
- delete_contact is permanent — no undo, no server-side confirmation; the tool
  description says so, and client-side tool approval is the only guard.
- No CORS or origin validation on /mcp, matching the rest of the app: the server ships
  no CORS policy, a browser cannot present credentials cross-origin without a preflight
  that fails, the SDK's localhost rebinding check is inert under the adaptor bridge, and
  per-request auth is the control. The content-type gate (FR-013) is the deliberate
  barrier. Revisit if a browser client ever ships.
- A single result can still exceed the result bound if a card that big was stored through
  some other path; the answer is an explicit error, not truncation (FR-011).

## Amendments

| Date | Tag | Change | Issue/PR |
|------|-----|--------|----------|
| 2026-12-08 | unreleased | Initial draft, written spec-first before any code. | — |
| 2026-12-08 | unreleased | Implementation landed: internal/mcp claimed, Enforced By cites real tests, the docker job gates the mounted endpoint, specs 001/002/004/008 amended for the extraction and the mount. | — |
| 2026-12-08 | unreleased | Five-role review folded in: the authenticator extraction and full CardDAV auth posture (FR-006.2), JSON-response and body-limit SDK options (FR-002, FR-008), pinned result shapes and blob exclusion (FR-004, FR-011), etag-gated mutations (FR-004.4/5), error-surface enumeration (FR-010), the audit line (FR-009.1), pre-SDK batch and content-type gates (FR-013), default-off (FR-007), rollout obligations (FR-014), auth timing parity and the problem statement. | — |
| 2026-12-08 | v0.6.0 | Shipped. The endpoint is off by default; the default-flip decision stays gated in the BACKLOG. | — |
