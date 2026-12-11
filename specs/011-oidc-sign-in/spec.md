# Feature Specification: OpenID Connect Sign-In

Kind: journey
Status: draft
Constitution: v1.1.0

<!--
  Spec-first feature: no code exists. Everything cited below as "planned" is written
  without backticks and without test-name prefixes on purpose — the gate does not
  resolve them until the implementation change claims them. Numbers for migrations are
  placeholders; they are assigned at merge time like every number in this tree.
-->

The maintainer asked for Pocket-ID support "and other similar services". Two research
passes read the Pocket-ID documentation and this codebase, and both reshape the request.

Pocket-ID is an OpenID Connect provider — OAuth 2.0 with the identity layer on top. What
it offers an app is one thing: a discovery URL, a client ID and a client secret, and a
callback URL registered on its side. Authentik, Keycloak, Dex, Zitadel, Auth0 and Okta
offer the same three values through the same protocol. So the feature is not "a Pocket-ID
integration"; it is **ContactsHQ becoming an OpenID Connect relying party**, with Pocket-ID
as the worked example. The design below deliberately names no provider except in examples.

Three facts in this codebase reshape how that has to land:

1. **The existing Google OAuth flow is not a login flow.** It connects a sync provider for
   an already-authenticated user — its routes sit behind the JWT barrier, its state token
   is a provider connection row, and nothing in it ever creates an account. It donates
   patterns (state stored as a database row, PKCE S256, a server-side 307 back into the
   SPA) but none of its semantics — and one wart it does *not* donate: its callback puts
   raw `err.Error()` text into the redirect URL, which this spec forbids outright.
2. **The users table has no notion of an external identity.** `email` is unique,
   `password_hash` is NOT NULL with no default, and every account today is a password
   account. Sign-in through an IdP needs its own durable link — a new table — and needs
   an answer for "an account with no password" that the NOT NULL column can live with.
3. **The bootstrap rule collides with auto-provisioning head-on.** Spec 001's FR-002 says
   the first account created on an instance gets the admin role and *no other code path
   assigns it*. An identity provider that creates accounts on first sign-in would, on a
   fresh instance, mint that first account — and with it, an administrator nobody at the
   instance appointed. The design answers this by refusing to provision at all while the
   instance has zero accounts: the first account is created locally, exactly as FR-001 of
   spec 001 requires, and OIDC sign-in only ever creates regular users.

A five-role review (architect, critic, UX/UI, DevOps, SecOps) passed over the design
before this draft, and four of its findings are load-bearing enough to name up front:

- **The verification library does not check the nonce.** go-oidc's own documentation says
  nonce validation is the caller's responsibility. FR-011 makes this application do it,
  with a test that presents a token carrying a foreign nonce.
- **A one-time exchange code with no browser binding is a 120-second transferable
  login** — anyone the URL leaks to finishes the sign-in as its owner. FR-009 and FR-013
  bind the flow to the browser that started it with a cookie.
- **The redirect URI had no design.** It is now a config key with a request-derived
  fallback, stored in the flow row and reused verbatim at exchange (FR-009).
- **"Upsert the identity" was an account-transfer primitive in disguise.** Linking now
  refuses a cross-account conflict outright (FR-021).

**What this feature is, in one sentence**: an operator points ContactsHQ at an OIDC
provider; people then sign in with that provider instead of (or alongside) their
ContactsHQ password, existing accounts can link the provider in settings, and — if the
operator allows it — a first-time sign-in creates the account.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - A linked user signs in with the provider (Priority: P1)

Ada has already linked her Pocket-ID account to her ContactsHQ account. She opens the
sign-in page, presses "Sign in with Pocket ID", authenticates with her passkey at the
provider, and lands in her contacts. She typed no ContactsHQ password, and the session
she ends up with is the same kind of session a password login produces — same tokens,
same refresh, same behaviour in every other screen.

**Why this priority**: this is the whole feature in its smallest deliverable form; every
other story extends it.

**Independent Test**: with a stub provider, complete a sign-in for a pre-linked account
and confirm the token response is indistinguishable in shape from a password login's, and
that the returned tokens work on a protected route.

**Acceptance Scenarios**:

1. **Given** an account with a linked identity, **When** the provider redirects back with
   a valid code and state, **Then** the browser is sent to the SPA sign-in callback with
   a one-time code, which the page exchanges for a token pair, and the app opens signed
   in.
2. **Given** a sign-in completed, **When** the user reloads the app, **Then** the session
   persists through the same refresh flow a password login uses.
3. **Given** a completed sign-in, **When** the same callback URL is replayed, **Then**
   nothing happens: the state was consumed, the code was consumed, and both are refused.

### User Story 2 - A first-time user signs in and the account is created (Priority: P1)

Grace has never had a ContactsHQ account. The operator allows provisioning. Grace presses
"Sign in with Pocket ID", passes at the provider, and an account appears with her email
and name from the provider — role user, no password, her "Contacts" address book created —
and she is signed into it. Nobody at ContactsHQ typed anything.

**Why this priority**: it is the passwordless deployment — the operator who runs Pocket-ID
*so that* nobody has passwords. Without it the feature asks every member to be
pre-created, which halves its value.

**Independent Test**: with provisioning on and a seeded administrator, sign in as an
unknown subject and confirm an account exists afterwards with role `user`, a default
address book, and a linked identity; then attempt a password login and confirm it is
refused.

**Acceptance Scenarios**:

1. **Given** provisioning enabled and an instance with at least one account, **When** a
   person with no linked identity signs in, **Then** an account is created with the email
   and name the provider asserted, the role is `user`, and the sign-in completes.
2. **Given** an instance with zero accounts, **When** anyone signs in through the
   provider, **Then** no account is created and the callback page explains that the first
   account must be created locally.
3. **Given** provisioning disabled, **When** a person with no linked identity signs in,
   **Then** no account is created and the page names both remedies: sign in with the
   password and link the provider in settings, or ask the administrator.
4. **Given** a provider user whose consent screen left the email scope unticked, **When**
   they sign in where provisioning would be needed, **Then** the page says the sign-in
   carried no email address rather than failing generically.
5. **Given** a provider user whose email equals an existing account's email, **When**
   they sign in where provisioning would be needed, **Then** no second account and no
   take-over is created; the page tells them to sign in with their password and link the
   provider in settings.

### User Story 3 - A password user links, and later unlinks, the provider (Priority: P1)

Ada has a password account and wants passkey sign-in. In settings she opens the
single-sign-on page, presses Connect, passes at the provider, and is returned to the page
showing her linked identity. From then on Story 1 applies to her. Later she can unlink —
unless that would leave her with no way in at all.

**Why this priority**: linking is the only safe bridge for existing accounts (this design
deliberately has no email-based auto-linking), so without it the feature cannot be
adopted by anyone who already has data.

**Independent Test**: link an identity to a password account through a stub provider,
sign in with it (Story 1), then unlink and confirm password sign-in still works.

**Acceptance Scenarios**:

1. **Given** a signed-in password user, **When** she starts the link flow and returns
   from the provider, **Then** the identity is recorded against her account and the
   settings page shows it.
2. **Given** an identity already linked to another account, **When** a second account
   tries to link the same provider subject, **Then** the link is refused with a message
   saying the sign-in is already linked to another account — the identity is never
   re-pointed.
3. **Given** a user with a password, **When** she unlinks her only identity, **Then** the
   unlink succeeds; password sign-in is unaffected.
4. **Given** a user with no password and exactly one identity, **When** she tries to
   unlink it, **Then** the unlink is refused, and the page warned her before she pressed
   — because it could see she has no password.

### User Story 4 - The operator turns OIDC on (Priority: P2)

The operator runs Pocket-ID and ContactsHQ. In Pocket-ID they create a client with
ContactsHQ's callback URL; in ContactsHQ's config they set the issuer, client ID and
client secret, and restart. The log says sign-in is armed. Nothing else changes: password
sign-in still works, CardDAV still works, health still reports green, and if Pocket-ID is
down ContactsHQ still serves — the sign-in button then reports the provider is
unreachable.

**Why this priority**: a login feature that can brick the app when the IdP hiccups is a
worse deal than no feature; the operator story is mostly about what must *not* happen.

**Independent Test**: start the binary with the three values set against a stub provider
and confirm only the OIDC routes appeared; stop the stub, confirm every non-OIDC route
still answers and the start route says the provider is unreachable.

**Acceptance Scenarios**:

1. **Given** an unset issuer, **When** the binary starts, **Then** no OIDC route exists,
   the sign-in page shows no SSO button, and the startup log warns when any user's only
   credential is an OIDC identity.
2. **Given** an issuer with a missing client ID or secret, **When** the binary starts,
   **Then** startup is refused with an error naming the missing key.
3. **Given** OIDC on and the provider unreachable — at startup or mid-flow — **When** any
   non-auth route is called, **Then** it answers exactly as before; the start route
   answers 503, and a callback that cannot reach the provider lands on the
   provider-unreachable message.
4. **Given** OIDC on, **When** the health endpoint is called, **Then** it reports
   database connectivity only, as before — the provider's state is not part of health.

### User Story 5 - A passwordless user sets a password (Priority: P2)

Grace's account was provisioned, so it has no password. She wants one as a fallback —
same page, "Set a password", no current-password field. Once set, the page becomes the
ordinary change-password page, and unlinking her identity is allowed.

**Why this priority**: it closes the lockout loop of Story 3's guard; without it, a
provisioned user who wants to unlink must involve the administrator's CLI.

**Independent Test**: on a provisioned account set a password through the settings page,
then sign in with it and then unlink the identity.

**Acceptance Scenarios**:

1. **Given** an account with no password, **When** its user opens the password page,
   **Then** it asks for a new password only, and stores it.
2. **Given** an account with a password, **When** its user opens the password page,
   **Then** it asks for the current password, as today.
3. **Given** an account with no password, **When** anyone attempts to sign in with a
   password, **Then** the answer is the ordinary invalid-credentials 401.

### Edge Cases

- What happens when the provider redirect arrives hours later, or twice? The state row
  expired or was consumed; the callback page says the sign-in request expired and offers
  to try again. No provider call is made.
- What happens when the SPA callback page is left open past two minutes before
  exchanging, or its URL is reloaded? The one-time code expired or was already used; the
  page says so and points at sign-in.
- What happens when the provider's token endpoint fails mid-callback? The redirect
  carries the provider-unreachable code; no session, user or identity exists afterwards.
- What happens when the user declines consent at the provider? The provider redirects
  back with an OAuth error and no code; the page says access was declined at the
  provider and nothing was shared.
- What happens when the provider's signing keys rotate? The key set is refreshed from the
  provider on its own schedule; sign-ins keep working.
- What happens when the sign-in is started in one tab while another tab has a flow in
  flight? The second start's cookie replaces the first's, and the first tab's callback
  fails the binding check with an expired-request message; retrying heals it. Last start
  wins, and only while its ten-minute window is open.
- What happens when a user's subject at the provider changes (a provider reinstall)?
  Their identity no longer matches; sign-in lands on "no account linked". Recovery is a
  password sign-in (or the set-password CLI) plus a relink — recorded as a Known
  Divergence.
- What happens on sign-in attempts with a provider that drops the requested scopes
  silently? Claims are read from what actually arrives; when a required claim is missing,
  the specific missing claim is named.

## Requirements *(mandatory)*

### Functional Requirements

**Switch-on and configuration**

- **FR-001**: OIDC sign-in MUST be off unless `oidc.issuer`, `oidc.client_id` and
  `oidc.client_secret` are all set; when any of the three is empty the sign-in service is
  not constructed, none of its routes are registered, and the public configuration
  reports the feature as absent. (planned: internal/config/config.go, cmd/server/main.go,
  internal/handler/handler.go — the nil-gate the Google sync service already uses)
- **FR-002**: A configuration that sets some of the three but not all MUST be refused at
  startup by config validation with an error naming the missing key; a set issuer with an
  empty client ID or secret is a misconfiguration, not a disabled feature. A configured
  scope list that omits `openid` MUST likewise be refused — an operator who drops it gets
  a boot error, not a flow that silently cannot produce an ID token.
  (planned: internal/config/config.go)
- **FR-003**: The keys `oidc.issuer`, `oidc.client_id`, `oidc.client_secret`,
  `oidc.redirect_url`, `oidc.display_name`, `oidc.scopes`, `oidc.allow_provisioning`,
  `oidc.allow_insecure_endpoint` and `oidc.skip_tls_verify` MUST be configurable through
  both YAML and the `CHQ_` environment — each key present in the explicit env-binding
  list, whose absence silently ignores the variable — with defaults: redirect_url empty
  (derived per request), display_name "Single sign-on", scopes "openid profile email",
  allow_provisioning `false`, allow_insecure_endpoint `false`, skip_tls_verify `false`.
  Provisioning is governed by `oidc.allow_provisioning` alone and MUST NOT be coupled to
  `auth.allow_registration`: the public registration endpoint and a provider-gated
  sign-in are different trust boundaries. (planned: internal/config/config.go — spec 008
  amendment)
- **FR-004**: The issuer MUST be a URL with a host and without userinfo, query or
  fragment; a path is allowed (Keycloak realms are paths); the scheme MUST be https
  unless `oidc.allow_insecure_endpoint` is set — the same deliberate leniency the sync
  engine's endpoint validation carries. When set, `oidc.redirect_url` MUST be an absolute
  http or https URL with a host and without userinfo or fragment. The `openid` scope MUST
  be requested on every authorization attempt regardless of the configured scope list.
- **FR-005**: The client secret MUST NOT appear in any API response, log line, or error
  message, and MUST never be accepted as a command-line argument.

**Provider discovery and network behaviour**

- **FR-006**: Provider metadata MUST be obtained by OIDC discovery from the issuer at
  first use, then cached for the process; a failure to discover or a provider that is
  unreachable MUST answer the start route with `503` and a plain error, MUST NOT be
  retried against on other routes, MUST NOT affect `/health`, and MUST NOT prevent any
  other feature — password sign-in included — from working. (planned:
  internal/service/oidc.go)
- **FR-007**: Every call to the provider — discovery, token exchange **and key-set
  fetches**, which take their HTTP client from the request context, not from a library
  default — MUST use an HTTP client with a bounded timeout, MUST refuse redirects that
  cross to a different host (the rule the sync provider client already enforces), and
  MUST honor `oidc.skip_tls_verify`, which exists for the self-signed-certificate LAN
  deployment and carries the same accepted risk as the sync engine's identically named
  credential option: an unverified channel is a channel where the client secret can be
  read. The issuer URL is also validated at config load; one check without the other is
  how stored configuration turns into an unvalidated connection. (planned:
  internal/service/oidc.go)

**The sign-in flow**

- **FR-008**: `POST /api/v1/auth/oidc/start` MUST be public and rate-limited at 10
  requests per minute per IP, and MUST create a login flow: a state token that is a
  random value of at least 122 bits, a PKCE S256 verifier, a nonce, and a ten-minute
  expiry, all stored server-side. The response MUST carry only the authorization URL,
  assembled from the discovered endpoints, the client ID, the configured scopes, the
  state, the code challenge and the nonce. Creating a flow MUST purge flow rows whose
  expiry has passed. (planned: internal/handler/oidc_handler.go,
  internal/service/oidc.go)
- **FR-009**: The redirect URI used in the authorization request MUST be
  `oidc.redirect_url` when set, else derived from the request's own host and scheme
  honouring the trusted-proxy configuration — so one binary serves any deployment
  hostname without per-host configuration — and the resolved value MUST be stored in the
  flow row and reused verbatim at the token exchange, never re-derived. The start route
  MUST also set the flow's browser binding: a `HttpOnly`, `SameSite=Lax` cookie scoped to
  the OIDC route path, ten-minute max age, `Secure` when the request arrived over https,
  whose value is random and whose hash is stored in the flow row. Without the binding a
  one-time exchange code is a 120-second transferable login — anyone the redirect URL
  leaks to finishes the sign-in as its owner.
- **FR-010**: `GET /api/v1/auth/oidc/callback` MUST be public and rate-limited at 20
  requests per minute per IP, and MUST consume the state row exactly once, where
  "once" is a property of the write, not of intent: a conditional update whose success
  is its row count, never a read followed by a write. An unknown, expired or
  already-consumed state MUST redirect with the expired-request error code and MUST NOT
  call the provider. A provider that redirects back with an OAuth error and no code
  (consent declined) MUST land on the consent-declined code with the state consumed and
  no provider call. The callback MUST require the browser-binding cookie and MUST compare
  its value against the row's stored hash in constant time.
- **FR-011**: The callback MUST exchange the authorization code for tokens and verify the
  ID token before any other decision. Signature, issuer, audience (equal to the client
  ID) and expiry are verified by the OIDC library; **the nonce is this application's own
  responsibility — the library explicitly does not check it — and MUST be compared in
  constant time against the flow row's nonce, refusing on mismatch.** The exchange MUST
  present the flow row's stored redirect URI verbatim. Any failure at any step MUST
  redirect with an error code and MUST leave no session, no account and no identity
  behind. (planned: internal/service/oidc.go)
- **FR-012**: For a resolved user the callback MUST NOT hand tokens to the browser; it
  MUST redirect to the SPA sign-in callback carrying a one-time exchange code — a random
  value of at least 122 bits, valid for 120 seconds, stored **hashed** (SHA-256 suffices
  for a value this short-lived) against the resolved user, and bound to the same browser
  cookie as the flow.
- **FR-013**: `POST /api/v1/auth/oidc/token` MUST be public and rate-limited at 10
  requests per minute per IP. It MUST require the browser-binding cookie, compared in
  constant time; it MUST consume the exchange code by a conditional write whose success
  is its row count (two concurrent posts, one pair — never two); and it MUST mint the
  token pair through the same code path that mints password-login pairs, returning a
  response byte-for-byte the shape of `POST /api/v1/auth/login`. The binding cookie is
  cleared on completion. An unknown or expired code MUST answer `401`. Access tokens,
  refresh tokens and ID tokens MUST never appear in a URL, a URL fragment, or a log line.
  (planned: internal/handler/oidc_handler.go, internal/service/oidc.go — spec 001
  amendment for the shared mint point)
- **FR-014**: Every flow row MUST be single-use and expiring, and "single-use" MUST be
  enforced by conditional writes at both consumptions: replaying a consumed state, a
  consumed exchange code, or a completed link flow fails closed with no side effects —
  including under concurrent requests on both database drivers.

**Identity matching and provisioning**

- **FR-015**: A sign-in MUST resolve the account solely on the pair (issuer, subject)
  taken from the verified ID token. Email MUST NOT be used to match an existing account
  under any configuration — provider-asserted emails are not a trust boundary this
  application is willing to take on.
- **FR-016**: When no identity matches and provisioning is disabled, the callback MUST
  redirect with an error whose message names both remedies: sign in with the password and
  link the provider in settings, or ask the administrator.
- **FR-017**: Provisioning MUST require `oidc.allow_provisioning`, MUST be refused while
  the instance has zero accounts, and MUST create the account with the `user` role. No
  OIDC code path — provisioning included — assigns the admin role; the bootstrap
  administrator is and remains a local registration (spec 001, FR-001/FR-002). The race
  argument is written down: the role decision reads a user count that must exceed zero
  for provisioning to proceed at all, so no interleaving of a concurrent registration can
  turn a provisioned account into the first account.
- **FR-018**: Provisioning MUST require an `email` claim, trimmed and lower-cased — a
  deliberately stricter boundary than registration's, which stores the email exactly as
  typed — because a case-variant claim must not slip past the email uniqueness check; and
  MUST refuse when `email_verified` is present and `false`; an email already claimed by an
  existing account MUST be refused with a message that points at password sign-in and
  linking — never by creating a second account, renaming either account, or silently
  taking the existing one over.
- **FR-019**: A provisioned account MUST have no usable password — the stored hash is
  empty and password sign-in MUST answer the ordinary invalid-credentials `401` — and
  otherwise MUST behave exactly like a registered account: default address book, facets,
  sync, backups, app passwords, all of it. (planned: internal/service/oidc.go,
  internal/service/auth.go — the empty-hash convention, spec 001 amendment)
- **FR-020**: A provisioned account's display name MUST be taken from the profile claims
  in order `name`, else `preferred_username`, else the email.

**Linking and unlinking**

- **FR-021**: An authenticated user MUST be able to start a link flow at
  `POST /api/v1/auth/oidc/link` — JWT-protected, sharing the start route's rate limit —
  whose state row is bound to the initiating account (the BACKLOG's standing decision
  that state binds to a user wherever a user exists) and to the initiating browser
  exactly as a login flow is. The callback MUST record the identity from the verified
  (issuer, subject) against that account. When the pair already exists on a **different**
  account, the link MUST be refused with the already-linked error code — the identity is
  never re-pointed, never re-homed, never "updated"; the only idempotent case is the pair
  already belonging to the same user. (planned: internal/service/oidc.go)
- **FR-022**: `GET /api/v1/auth/oidc/identities` MUST list the caller's identities with
  issuer, subject and link date and no secrets; `DELETE /api/v1/auth/oidc/identities/:id`
  MUST delete only the caller's own identity (anything else is `404`) and MUST cascade
  nothing else.
- **FR-023**: Unlinking MUST be refused with `409` when the account has no usable
  password and the identity is its last one; the message MUST say to set a password
  first. A user mid-sign-in elsewhere is unaffected — identities are match keys, not
  sessions.
- **FR-024**: An account with no password MUST be able to set a first password through
  `PUT /users/me/password` without presenting a current password; once a password is set,
  the current-password requirement applies again unchanged. The empty stored hash is the
  sole marker of "no password": verifying any password against an empty hash MUST always
  fail. The trade this accepts is stated: a stolen one-hour access token can set a
  permanent password on a passwordless account — accepted because token theft already
  implies the 168-hour refresh chain, and the alternative strands passwordless users.
  (planned: internal/service/auth.go, internal/handler/user_handler.go — spec 001
  amendment)
- **FR-025**: `GET /users/me` MUST report whether a password is set (`has_password`), so
  the interface can offer "set a password" rather than "change password", and the unlink
  guard can be explained before it fires. (spec 001 amendment)

**Errors, logging and invariants**

- **FR-026**: The OIDC callback MUST NEVER put internal error text into a redirect URL —
  not library errors, not database errors, not provider responses (the Google callback's
  behaviour here is a divergence to refuse to inherit, per the constitution's
  errors-leak-nothing principle). Redirects and responses carry exactly one code from a
  closed set, and adding a code to the set is a spec amendment:

  | Code | When | What the sign-in callback page says (essence) |
  |---|---|---|
  | `state_invalid` | state unknown, expired or already used | The sign-in request expired — try again. |
  | `cookie_missing` | binding cookie absent or mismatched | Sign-in needs cookies for this site — enable them and try again. |
  | `consent_refused` | provider redirected with an OAuth error, no code | Access was declined at the provider; nothing was shared. |
  | `idp_unavailable` | discovery or exchange unreachable | The provider could not be reached — try again in a moment. |
  | `token_invalid` | ID token verification failed, nonce included | The provider's sign-in could not be verified. |
  | `email_missing` | provisioning needed, no email claim | The sign-in carried no email address — retry and allow the email scope. |
  | `email_unverified` | email claim present, verified false | The provider reports that email as unverified. |
  | `email_taken` | provisioning needed, email already claimed | An account with this email exists — sign in with its password and link SSO in settings. |
  | `bootstrap_refused` | provisioning needed, instance has zero accounts | The first account on a fresh instance must be created locally. |
  | `not_linked` | no identity, provisioning disabled | No account is linked to this sign-in — sign in with your password and link SSO in settings, or ask your administrator. |
  | `already_linked` | link flow, pair belongs to another account | That sign-in is already linked to another account. |
  | `code_invalid` | exchange code unknown, expired or used | The sign-in window closed — start again. |

  The SPA maps every code to its message; detail beyond the code goes to the log with the
  request, not to the browser.
- **FR-027**: Sign-in, provisioning, linking, unlinking and provider-unreachable events
  MUST be logged at info with the account ID and issuer — never the state, code, PKCE
  verifier, nonce, authorization code, ID token, client secret, or any query string of an
  OIDC route. At startup the server MUST log that OIDC sign-in is armed (issuer,
  provisioning state), and when it is NOT armed MUST log a warning naming how many users
  would be locked out by that — accounts whose only credential is an OIDC identity — so
  disabling SSO or changing the issuer identifier is a visible decision, not a silent
  incident. (planned: internal/service/oidc.go, cmd/server/main.go — spec 008 amendment)

**Public surface and screens**

- **FR-028**: `GET /api/v1/auth/config` MUST carry an `oidc` block — display name and
  whether provisioning is on — exactly when the feature is enabled, and nothing about it
  when it is not; no issuer URL, no client ID. The sign-in page MUST render one
  provider button from that block (one provider in this release), navigate the top-level
  window to the authorization URL, and MUST NOT render the button when the block is
  absent. (planned: internal/handler/auth_handler.go — spec 001 amendment;
  web/src/views/LoginView.vue)
- **FR-029**: The SPA MUST provide a public sign-in callback route that shows progress
  while it exchanges the code, stores the pair exactly as password login does, strips the
  code from the URL (a reload must not resend a dead code), is served with a no-referrer
  policy, and on any error shows the specific FR-026 message with a way back to the
  sign-in page; the exchange code MUST NOT be persisted anywhere beyond the exchange
  request. (planned: web/src/views/OidcCallbackView.vue, web/src/api/oidc.ts,
  web/src/router/index.ts — spec 010 amendment for the public route)
- **FR-030**: The settings area MUST provide a single sign-on page listing the caller's
  linked identities, offering connect when the feature is enabled, and unlinking where
  the FR-023 guard is surfaced as a pre-warning (the page knows `has_password`) rather
  than a surprise refusal. When the feature is disabled the page MUST say so and offer
  nothing. (planned: web/src/views/settings/SsoSettingsView.vue)

### Key Entities *(include if the feature involves persisted data)*

- **OIDC identity**: the durable link between one local account and one person at one
  issuer. Its key is the pair (issuer, subject) — the issuer being the exact configured
  issuer URL the ID token's `iss` was verified against, the subject that issuer's stable
  identifier for the person. One pair links at most one account; an account may hold
  several identities; an identity dies with its account (cascade).
- **Sign-in flow**: the transient, single-use negotiation between a browser, the provider
  and this server. Its id is the state token sent to the provider; it carries the PKCE
  verifier, the nonce, the resolved redirect URI and a hash of the browser-binding cookie
  while waiting for the redirect, and after a successful login-phase callback it carries
  the hash of the one-time exchange code for the two minutes the browser has to finish.
  Every row expires; nothing about a flow survives its use.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: A person with a linked identity goes from the sign-in page to their
  contacts with one provider round-trip and no ContactsHQ password, and their session is
  indistinguishable from a password login's in lifetime, refresh and permissions.
- **SC-002**: Connecting a fresh instance to a running provider takes three values and a
  callback URL exchanged between two config surfaces, and no code change.
- **SC-003**: With the feature on, every pre-existing path — password sign-in, token
  refresh, CardDAV, sync, imports, backups, MCP — behaves exactly as it did with the
  feature off.
- **SC-004**: No sequence of provider sign-ins can produce an administrator or a first
  account on an instance that has none.
- **SC-005**: Every failed sign-in ends on a page that names what went wrong and the way
  forward; none ends on a blank screen, a stack trace, or a raw provider error.
- **SC-006**: Replaying any completed sign-in artifact — the state, the redirect, the
  exchange code, in another browser or the same one — fails closed with no side effects.

## Assumptions

- The provider is an OIDC-certified-class implementation of the Authorization Code flow
  with a confidential client and a discovery endpoint; Pocket-ID v3, Authentik, Keycloak,
  Dex, Zitadel, Auth0 and Okta all qualify. Public-client-only or implicit-flow providers
  are out of scope.
- Who may sign in is the provider's decision (Pocket-ID's per-client group allow-lists,
  Keycloak's client scopes); this application deliberately runs no domain or group
  allow-list of its own, and `oidc.allow_provisioning` is the only gate it adds.
- No mail is ever sent by ContactsHQ and no password reset exists; an email is an
  identifier label. This is why a missing `email_verified` claim is tolerated while a
  present-and-false one is not.
- Sessions are the existing local JWT pairs; the provider session is consulted exactly
  once per sign-in and never after. There is no intent to couple local session lifetime
  to the provider's — a deliberate cut whose consequence (the 168-hour local refresh
  chain keeps working after the IdP deactivates the account) is recorded as a Known
  Divergence, not discovered later.
- One provider per instance in this release. The identity table is keyed by issuer, and
  the routes carry no provider segment, so a multi-provider future is additive rather
  than a rewrite; when it comes, the config grows a list and the YAML-list / env-string
  duality follows the `trusted_proxies` precedent.
- ID token verification is delegated to a maintained, certified-ecosystem client library
  (coreos/go-oidc v3 planned) rather than hand-rolled JWKS handling on top of the JWT
  package. Dependency verdict, recorded for the next bumper: go-oidc v3 requires
  go-jose/v4 v4.1.8 — whose only advisory, GO-2025-3485, is fixed since 4.0.5 — and
  golang.org/x/oauth2 v0.36.0, already the exact version in go.mod; Apache-2.0, no fork
  needed. The nonce stays this application's job (FR-011); signature algorithms come from
  the discovery document and `none` is not accepted; `exp` is checked with no leeway.
- Single-instance deployments, the project's standing posture; flow rows live in the
  shared database, not in process memory, so nothing here regresses that posture either
  way.
- CardDAV clients, the iOS profile endpoint and MCP are untouched by this feature: they
  authenticate with app passwords and JWTs exactly as today, and an SSO-only account
  reaching for iOS is pointed at app passwords by one sentence in the docs.

## Status

draft — **both stages are complete on this branch** (backend, then the SPA); the spec
stays `draft` until the release tags it shipped. The two stages, each shippable alone:

| Stage | Scope | Exit condition |
|---|---|---|
| 1 | backend complete: config keys and validation, discovery, start/callback/token with browser binding, provisioning, link/unlink, identities API, error contract, logging, migrations — testable against a stub provider with curl | all FR-001–FR-027 green against the stub; password paths regression-green |
| 2 | the SPA: config-driven sign-in button, callback page, settings page, set-first-password UX, `has_password` on users/me | FR-028–FR-030 green; stories 1–5 walkable in a browser against the stub |

Sibling-spec amendments land with the implementation, not with this draft, because their
citations must resolve: **spec 001** (LoginView, the `/auth/config` block, the
rate-limit constants, the shared token mint, the empty-hash convention, `has_password`,
the first-password rule, and **FR-014's public-route exception list**, which is false the
day three public OIDC routes appear), **spec 008** (`oidc.*` keys and env bindings, route
registration before the JWT barrier, the two migrations, the expected-tables list, the
startup log lines, route-count prose in AGENTS.md), **spec 010** (the public callback
route and the settings route, under its route-coverage rule). Their FR numbers are theirs
to choose.

## Code Paths

Owned by this spec (each claimed in the same change that added it):

- `internal/service/oidc.go` — discovery, flow, exchange, provisioning, linking
- `internal/service/oidc_test.go`
- `internal/handler/oidc_handler.go` — start, callback, token, identities, link, unlink
- `internal/handler/oidc_handler_test.go` — over the real router with the stub provider
- `internal/domain/oidc.go` — the identity and flow-state entities
- `internal/repository/bun_oidc_identity.go`
- `internal/repository/bun_oidc_flow_state.go`
- `internal/oidctest/provider.go` — the controllable stub IdP both test suites drive
  (a non-test package on purpose: the handler suite needs the same protocol surface)
- `migrations/026_oidc_identities.up.sql`
- `migrations/026_oidc_identities.down.sql`
- `migrations/027_oidc_flow_states.up.sql`
- `migrations/027_oidc_flow_states.down.sql`
- `web/src/api/oidc.ts`
- `web/src/api/oidc.spec.ts`
- `web/src/stores/auth.oidc.spec.ts`
- `web/src/views/OidcCallbackView.vue`
- `web/src/views/OidcCallbackView.spec.ts`
- `web/src/views/settings/SsoSettingsView.vue`

## References

- `specs/001-identity-and-credentials/spec.md` — owns the password world this extends:
  token minting, `/auth/config`, LoginView, the rate-limit constants, FR-014's public-route
  list, the bootstrap rule this spec must not violate (FR-001/FR-002 there)
- `specs/008-runtime-configuration-and-delivery/spec.md` — owns config.go, handler.go
  route registration, migrations policy, the expected-tables test, startup behaviour
- `specs/010-web-shell-and-design-system/spec.md` — owns the router and the design system
  the new screens build in, and the route-coverage rule the two new routes must join
- `specs/006-sync-engine-and-providers/spec.md` — the Google flow whose patterns (state
  row, PKCE, 307 into the SPA) this design borrows, whose semantics it deliberately does
  not, and whose error-text-in-redirect wart it refuses to inherit; also the
  `skip_tls_verify` precedent
- `specs/000-speckit-adoption/spec.md` and
  `.specify/memory/constitution.md` — the amendment discipline the sibling edits follow,
  and the errors-leak-nothing principle FR-026 enforces
- `specs/BACKLOG.md` — the standing decision that OAuth state binds to the initiating
  user where one exists
- `docs/configuration.md`, `docs/api.md` — updated with the implementation; configuration
  gains the operator warning that disabling SSO or changing the issuer locks out
  passwordless accounts, recoverable with `contactshq set-password`
- Pocket-ID documentation (pocket-id.org) — the worked provider example: discovery URL,
  client ID, secret, callback URL, per-client group allow-lists, and the consent screen
  that can withhold the email scope
- go-oidc v3 source (verify.go) — the documentation line this spec designs around:
  "Verify does NOT do nonce validation, which is the caller's responsibility"

## Enforced By

All of the following are planned and land with stage 1 or 2; none exists yet, so none is
backticked:

- OIDC start builds an authorization URL with state, PKCE challenge and nonce, stores the
  resolved redirect URI, and sets the binding cookie (internal/service/oidc_test.go)
- the callback consumes the state once — two concurrent callbacks, one winner
  (internal/service/oidc_test.go)
- the ID token with a foreign nonce is refused (internal/service/oidc_test.go)
- the exchange without the binding cookie is refused, and two concurrent exchanges mint
  exactly one pair (internal/service/oidc_test.go)
- the token exchange returns the login response shape and mints through the password
  login's mint point (internal/service/oidc_test.go)
- provisioning refuses the empty instance, the taken email and the false-verified email,
  and never yields the admin role (internal/service/oidc_test.go)
- linking refuses a cross-account conflict instead of re-homing the identity
  (internal/service/oidc_test.go)
- an empty password hash always fails verification (internal/service/auth_test.go,
  extending the existing suite)
- the first-password rule: current password required iff one is set
  (internal/handler/user_handler_test.go or the registration-policy suite)
- start/callback/token are public, rate-limited and registered before the JWT barrier
  (internal/handler/oidc_handler_test.go over the real router)
- callback redirects carry only codes from the closed set — an internal error never
  reaches a redirect URL (internal/handler/oidc_handler_test.go)
- link binds state to the initiating user; unlink refuses the last method
  (internal/handler/oidc_handler_test.go)
- the two migrations are additive and the new tables appear in the PostgreSQL
  schema-comparison test (internal/repository, the existing TestPostgres migration suite)
- the config keys are env-bound and half-configuration is refused at boot (the existing
  env-binding suite, extended)
- the SPA callback page exchanges, errors with the mapped message, strips the code from
  the URL and never persists it (web/src/views/__tests__ or the existing view-spec
  pattern; web/src/api/oidc.spec.ts)
- the sign-in page renders the provider button from /auth/config only when the block
  exists, and navigates the top-level window (web/src/views/LoginView spec, extending the
  existing one)

## Known Divergences

- No single logout: signing out of ContactsHQ does not end the provider session, so the
  next SSO sign-in is one confirmation. Local logout remains local — and one-tap
  re-login from the surviving provider session is intended behaviour, not an accident.
- No group or role mapping: claims like `groups` are not read; roles stay manual (the
  first-account rule plus `set-role`), which keeps the bootstrap invariant untouched.
- One provider per instance; the schema is multi-provider-ready, the config is not.
- The local 168-hour refresh chain is deliberately independent of the provider: a
  deactivated IdP account keeps its ContactsHQ session until the chain or the signing
  secret expires. This is the standing no-denylist trade of spec 001 applied to SSO.
- A passwordless user whose subject changes at the provider (reinstall, migration) loses
  SSO sign-in. Recovery: `contactshq set-password` as administrator, sign in, relink.
  There is no self-service reattach — deliberately, since (issuer, subject) is the only
  match key and nothing trustworthy links the old subject to the new one.
- Disabling SSO, or changing the issuer identifier (a trailing slash is a different
  identity space), strands passwordless accounts with no UI path back; the startup
  warning (FR-027) and the CLI are the answer. The issuer is matched exactly.
- The provider can withhold the email scope at consent; provisioning then fails with the
  missing-claim message. The user can retry and tick the scope. Nothing can be done about
  a consent screen the user themself narrowed.
- The exchange code lives two minutes; a device that sleeps mid-callback must sign in
  again. Codes shorter than lives was the point.
- Two sign-in flows started in the same browser: the second start's cookie replaces the
  first's, so the earlier tab's callback fails the binding check with an
  expired-request message and must be restarted. Last start wins.
- The first-password rule (FR-024) accepts that a stolen one-hour access token can set a
  permanent password on a passwordless account. Token theft already implies the 168-hour
  refresh chain; the alternative strands passwordless users on the CLI.
- Provider metadata (discovery document) is cached for the process lifetime; signing keys
  rotate underneath it on their own schedule, but a changed authorization or token
  endpoint needs a restart.
- `exp` on ID tokens is checked with zero leeway (only `nbf` gets any), per the
  verification library's rules; small clock skew between this server and the provider is
  a sign-in failure with `token_invalid`.
- `/auth/config` remains un-rate-limited (spec 001's standing Known Divergence 10) and now
  also exposes the `oidc` block — same trade, one more public bit.
- There is no administrator surface for other users' identities: linking and unlinking
  are self-service, and the set-password CLI remains the administrator's tool.

## Amendments

| Date | Tag | Change | Issue/PR |
|------|-----|--------|----------|
| 2026-12-11 | unreleased | Initial draft. Five-role reviewed (architect, critic, UX/UI, DevOps, SecOps) before writing; the zero-users provisioning refusal and the no-email-matching rule are the review's load-bearing outputs. | — |
| 2026-12-11 | unreleased | Review round folded in: nonce verification is explicitly this application's (go-oidc does not check it); the redirect URI gained a config key, a derivation rule and storage in the flow row; linking refuses cross-account conflicts instead of upserting; the exchange code is browser-bound via a flow cookie and stored hashed; single-use became a conditional-write property at both consumptions; the callback error contract became a closed code set with a message table (internal text never enters a redirect); `oidc.redirect_url` and `oidc.skip_tls_verify` keys added; startup arming and lockout logging added; spec 001's FR-014 public-route list added to the amendment plan. | — |
| 2026-12-11 | unreleased | Planning correction: FR-018's email normalisation no longer claims parity with registration, because registration normalises nothing — the claim is trimmed and lower-cased as a deliberately stricter boundary than registration's. | — |
