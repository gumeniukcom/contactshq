# Changelog

All notable changes to this project are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
uses [Semantic Versioning](https://semver.org/). While the major version is `0`, breaking
changes may appear in a minor release.

## [0.8.3] — 2026-12-13

### Fixed

- The documentation site's homepage declared its canonical URL as `/contactshq/index`
  and described itself as a `TechArticle` — after the `README.md` → `index.md` rewrite,
  `relativePath` is `index.md`, which the transform did not account for. The canonical is
  the site root now, and the homepage carries the `WebApplication` JSON-LD (plus the right
  keywords and `og:url`).

## [0.8.2] — 2026-12-12

### Added

- Agent-friendly surfaces for the documentation site: `llms.txt` and `llms-full.txt`
  generated at build time from the same sources, a Markdown twin of every page,
  `sitemap.xml`, `robots.txt` with an explicit AI-crawler policy (allowed), canonical and
  OpenGraph metadata, JSON-LD, per-page keywords, and the page prose wrapped in
  `<article>`. The postbuild script fails when a page and the llms.txt index disagree, so
  the index cannot drift.
- Four documentation pages: **Authentication & Rate Limits** (the three credential
  mechanisms and the real per-IP buckets, previously only in code comments), an
  **Error Reference** (every HTTP status the handlers return plus the closed OIDC
  error-code set), a **Glossary**, and a **License** page — the documentation prose is
  declared CC BY 4.0 while the code stays Elastic License 2.0, which is what makes the
  stated AI-scraping policy a license rather than a wish.
- Worked examples in `docs/api.md`: conventions, the listing-parameter table, and
  curl + Python end-to-end snippets; the legacy pipeline `direction` aliases
  (`pull`/`push`/`bidirectional`) are now marked deprecated where they still parse.

## [0.8.1] — 2026-12-12

### Added

- A published documentation site: the `docs/` pages rendered by VitePress — navigation, local
  search, dark mode, edit links — and deployed to GitHub Pages on every push to master that
  touches `docs/`, at <https://gumeniukcom.github.io/contactshq/>. The site is a rendering
  of `docs/`, never a second home for a fact (constitution, "Where a fact lives", v1.2.0).

### Changed

- README.md refreshed for the v0.8.0-era front door: single sign-on joins the feature tour,
  the hardcoded release version is gone (the release badge is the live source of it), the
  web-UI and tech-stack sections collapsed to a fraction of their length, and
  docs/installation.md takes the release version as a variable instead of naming 0.7.0 in
  the curl example.

## [0.8.0] — 2026-12-11

### Added

- **OpenID Connect sign-in (spec 011).** ContactsHQ is now an OIDC relying party: point it
  at Pocket-ID, Authentik, Keycloak, Dex, Auth0 or Okta with `oidc.issuer`,
  `oidc.client_id` and `oidc.client_secret` (env: `CHQ_OIDC_*`) and people sign in through
  the provider — Authorization Code + PKCE, the same local JWT pair password login mints,
  through the same mint point. Accounts match strictly on the provider's (issuer, subject)
  pair; email is never a match key. Behind `oidc.allow_provisioning` (default off), a
  first sign-in creates a passwordless account — never on an empty instance, never an
  administrator; existing accounts link the provider in Settings → Single Sign-On, and a
  passwordless account sets its first password from Settings → Password. The browser
  never receives tokens in a URL: the callback hands it a one-time, browser-bound
  exchange code (flow cookie, hashed at rest, single-use by conditional write) that the
  SPA trades for the pair. Errors surface as one code from a closed set — never internal
  text. Two new tables (`oidc_identities`, `oidc_flow_states`), six routes (three public
  before the JWT barrier, each in its own rate-limit bucket), the SPA callback page, the
  sign-in button and the SSO settings screen. New dependency: coreos/go-oidc v3
  (go-jose/v4 v4.1.8 transitively; the required x/oauth2 was already pinned). Spec-first
  end to end: `specs/011-oidc-sign-in/` drafted and five-role reviewed before any code,
  with sibling amendments landing in specs 001, 008 and 010.

## [0.7.1] — 2026-12-11

### Added

- **A documentation set under `docs/`**: an index plus installation, configuration,
  CardDAV clients, backups, duplicates, MCP, administration and API pages, joining the
  existing sync and reverse-proxy pages. The README is now the front door — quickstart,
  feature tour, screenshots generated from a demo instance (`node scripts/screenshots.mjs`
  from `web/`, never real data) — with the operational depth it carried moved to the pages
  it links to.
- **Community files**: `CONTRIBUTING.md` (the spec-first workflow a contributor follows,
  the gates, the migration rules), `SECURITY.md` (reporting channels, scope, documented
  accepted risk), `SUPPORT.md`, `CODE_OF_CONDUCT.md`, and issue/PR templates under
  `.github/`.

### Changed

- **The `/speckit-*` skills live in `.agents/skills/` now, with a symlink per skill left in
  `.claude/skills/`.** `.agents/skills/` is the Agent Skills interop directory that Codex,
  Gemini CLI, Copilot, Cursor and OpenCode read natively; Claude Code does not read it, but
  follows the symlinks. The spec ownership gate audits `.agents/` the way it audits `.claude/`.

## [0.7.0] — 2026-12-10

### Changed

- **The web console wears a new shell and design system** — Release 1 of
  [spec 010](specs/010-web-shell-and-design-system/spec.md), the shadcn-admin look on
  shadcn-vue/Reka UI primitives, built Vue-first (framework decision D1) with the
  existing indigo brand pinned to accessible values and a system typeface: no third-party
  font is loaded. Every one of the 25 authenticated screens now renders from the shared
  primitives — buttons, dialogs, selects, tables and toasts — over oklch tokens with a
  working dark theme applied before first paint, and `prefers-reduced-motion` disables
  every remaining transition. The sidebar is the registry sidebar: sixteen grouped
  destinations with icons, `aria-current` on the current route, a 56px collapsed icon
  rail that persists across reloads, a sheet below 768px that is unmounted while closed
  (nothing inside it is tabbable), and pending-duplicate/conflict badges that refresh on
  path change — never on a query-only change — and hide on failure instead of showing a
  stale number. The header carries the theme switch, the account menu and the sidebar
  toggle; main is the scroll container with a 1280px content cap.
- **The shell owns its error pages.** A non-administrator entering an admin route gets a
  403 screen in the layout instead of a silent redirect to the dashboard that read as a
  broken link; the 404 renders inside the shell; and after a redeploy mid-session a lazy
  chunk that fails to load reloads the page once and only then shows a general error page.
  Spec 008's FR-075–FR-086 are withdrawn as cross-references to the new spec, which now
  owns the shell paths.

### Changed (Release 4 — the dashboard and sign-in)

- **The dashboard** wears the diagram's four cards (contacts, duplicates, last backup,
  sync pipelines) with per-card skeletons — a card whose data is unavailable is dropped
  rather than mocked — plus "Recently updated" (five contacts by `updated_at`, as
  links) and "Needs attention" (duplicates, conflicts, failed sync runs, alarming
  backups — each a link). Every figure comes from an existing endpoint; no new one was
  introduced.
- **The sign-in card** is 360px, and the server's refusal is one alert with `role=alert`
  below the button, not a field error.

### Changed (Release 4 — the rest of the console)

- **Every screen's title row comes from one PageHeader** (title, description, actions
  slot), replacing the 25 hand-rolled h1 rows. The screens were already re-clothed by
  the native-control sweep, the error states, and the axe pass — this is the last
  structural piece. The frozen flows (FR-025) keep their existing headers.

### Fixed

- **The document title and focus were dead on every fresh page load.** The watch that
  names the screen and moves focus to main ran into a JavaScript temporal-dead-zone
  error before it could run, silently — caught in a live browser check, fixed with the
  titles table moved above the watch, and pinned by a regression test.
- **Five controls had been inert since the primitive sweep**, rendering as unstyled
  custom elements for want of an import: the conflicts list's status filter, the backup
  retention field, both pipeline forms' name fields, the Google step's account select,
  and the contact form's email/phone value fields. Found by the new axe scan.
- **Accessibility drift found by the axe scan** (all 25 routes, both themes, now clean):
  the avatar palette and the success token sat below 4.5:1, the merge and conflict
  screens' tinted panels muted their secondary text into failure, and selects,
  checkboxes and icon buttons across the screens had no accessible names.

### Added

- **An E2E job and `make e2e`: the lock flows and the axe scan**, run against the built
  binary with one worker, no retries, one shared login and a scratch database — sign-in,
  the contact form's GEO round-trip, the duplicates merge with its typed-word confirm,
  conflict resolution through a mock CardDAV provider, the locked replace-restore
  dialog that refuses Escape mid-restore, and the list's back-restore (URL state, rows
  and scroll).

### Changed (Release 2 — the contacts list and the contact view)

- **The list's state lives in the URL** (`?q&page&limit&sort=name:desc&category=a&category=b&org&has_email&view=cards`):
  one kit parses and normalises it, mutations replace the URL and only opening a row
  pushes, a superseded response is discarded, and going back from a contact restores
  the rows, the page, the sort and the scroll offset. The view/table/cards choice moved
  from a stored preference into the URL. Each row's actions — view, edit, vCard, QR,
  delete — live in a menu that is its own tab stop; the name is a real link and the row
  is not clickable. Headers are keyboard-sortable buttons carrying `aria-sort`.
- **The contact view** wears the target layout: a hero with the 96px avatar and the
  primary values, Details and About columns, and delete in the overflow menu instead of
  a filled red button.

### Changed (Release 3 — the contact form)

- **The form's states and guards**: client-side rules checked on blur (email shape,
  URL shape, one value per row) shown below the field; a rejected save shows the
  server's message in one alert with focus moved to it, instead of a toast; unsaved
  changes ask before route leave and before tab close; and leaving writes a
  sessionStorage draft keyed by contact id, offered when the owner returns. The form's
  sections take the target order with a sticky Cancel/Save footer.
- **The shared confirm dialog is now fully controlled** — only a person's explicit
  Cancel, action click or Escape closes it. Reka emits `update:open` a frame after a
  dialog closes (the Presence exit), and that ghost event was cancelling the next
  dialog the route-leave guard opened before anyone read it.

## [0.6.0] — 2026-12-08

### Added

- **MCP endpoint for AI assistants, off by default.** Set `CHQ_MCP_ENABLED=true` and restart
  to expose the Model Context Protocol at `/mcp` — the protocol Claude Code and other
  assistants speak — with five tools over your contacts: list/search, get, create, update,
  delete. Authentication uses the instance's own credentials: an app password (Basic) or a
  login access token (Bearer); the account password is never accepted. Mutations are gated
  by the contact's `etag`, so a stale read fails instead of overwriting; results are
  data-minimised (structured fields only — never photos or raw vCards, so nothing oversized
  ships to a model). Every tool call leaves one audit line in the log. See
  [specs/009-mcp-service/spec.md](specs/009-mcp-service/spec.md) — the first spec-first
  feature, reviewed by a five-role panel before any code was written — and the README's
  "Connect an AI assistant" section for what enabling it means for where your contact data
  goes. The Basic-auth machinery (argon2id verification, verdict cache, per-IP failure
  throttle, shared hash budget) was extracted from the CardDAV mount into `internal/authn`
  and is shared by both endpoints: one budget for the whole process.

### Fixed

- **The CardDAV read path served corrupted, truncated cards.** Every card a device
  downloaded — GET, the sync delta (multiget), the initial full sync (addressbook-query),
  PROPFIND with address-data — was re-encoded by go-webdav through the vanilla go-vcard
  encoder, which escapes every value uniformly: `PHOTO:…base64\,…` (the corruption that
  once broke photos on iOS), `CATEGORIES:work\,friends` (one category instead of two),
  escaped commas in URLs. The response's `Content-Length` came from the stored bytes
  while the body was re-encoded, so over real HTTP the card was also **truncated** —
  confirmed live: 254 re-encoded bytes served under a 250-byte Content-Length. Stored
  data was never affected, and a device's re-PUT of a card re-normalises it. Fixed by
  serving the stored bytes verbatim on every read surface, via a minimally patched fork
  of go-webdav (`gumeniukcom/go-webdav`, `AddressObject.Data`); the fork also carries an
  upstream v0.8.0 fix for sync-collection deleted responses. Byte-fidelity tests on all
  four address-data surfaces are the enforcers.
- **Searching for text containing `%` or `_` matched the world.** The REST search passed
  the needle to `LIKE` unescaped, so every `%` and `_` acted as a wildcard — searching
  `100%` returned every contact. Needles are now literal text (escaped, behind an
  explicit `ESCAPE` clause), on both SQLite and PostgreSQL.
- **Release binaries no longer report a `+dirty` module version.** The frontend build deleted
  the tracked `internal/web/static/spa/.gitkeep` placeholder on every run (vite's
  `emptyOutDir`), so Go's VCS stamping saw a dirty tree and stamped every release from v0.5.0
  to v0.5.2 as `vX.Y.Z+dirty` — visible in `go version -m` and `debug.ReadBuildInfo`. The
  placeholder is now restored by the build itself, and a local `make build-frontend` no longer
  leaves a tracked deletion in your working tree.

## [0.5.2] — 2026-12-07

### Added

- **`contactshq set-role <email> <role>`** appoints an administrator or steps one down. It is
  the way back for an instance that has none: registration gives the role to the first account
  only, and every later appointment is made through the admin API, which nobody can call by
  then. Before this command the only way back was editing the database by hand.

### Fixed

- **An instance can no longer lose its last administrator.** Setting the only administrator's
  role to `user`, or deleting their account — from the admin screens or through
  `DELETE /api/v1/users/me` — is refused with `409` and nothing changes. It used to succeed.
- **Password hashing is bounded on the API.** Signing in, signing up, changing a password and
  creating an app password now compute at most four argon2id hashes at a time — about 256 MiB.
  Each request that reached a hash used to cost 64 MiB with no limit on how many ran at once, so
  ten simultaneous attempts cost about 640 MiB. A request that waits more than five seconds for
  its turn is now answered with `503` and `Retry-After: 1`. **It is never answered `401`**: a
  correct password is not called wrong because the server is busy. Scripts that call these
  endpoints should treat `503` as "try again".
- **The landing page and the setup guide no longer load Tailwind from a CDN.** Both pages are
  now styled by a small stylesheet the server ships itself, at `/static/server.css`. Until now
  each page's HTML pulled `https://cdn.tailwindcss.com`, which left an air-gapped or offline
  instance serving both unstyled and made every visitor's browser request a third party just to
  view them. The pages look the same; nothing changes for you unless you had blocked that CDN,
  in which case they now render styled again.
- **CardDAV: a missing contact is a `404`, not a `500`.** Reading, deleting or multi-getting a
  contact that is not there used to answer `500` with an internal message, which a syncing
  client retries forever. Most visible case: a contact deleted on another device between your
  phone's listing and its fetch. The phone now settles on the deletion.
- **CardDAV: search filters in an `addressbook-query` are applied.** A query that matched
  nothing used to return *every* contact, because the filter was ignored. The match types
  (`contains`, `equals`, `starts-with`, `ends-with`), `is-not-defined` and TYPE-parameter
  filters now work, so clients that search server-side get the right objects. A query with no
  filter still returns the whole collection.
- **CardDAV: `supported-report-set` is answered on its own.** Client libraries (tsdav, DAVx5)
  probe for RFC 6578 sync support by asking for that property alone; getting a 404 made them
  fall back to re-downloading the whole address book on every poll. They now see the sync
  extension and use incremental sync.
- **CardDAV: `OPTIONS` lists the methods the server answers**, including `GET` and `PUT`
  (previously absent from `Allow`), and creating a second address book is a `403` policy
  refusal rather than a `500`.

### Changed

- **Schedules are read in UTC.** A cron schedule in a backup, duplicate-detection or pipeline
  setting now means UTC on every host, as the settings screen has always said. The container
  image already ran in UTC, so nothing changes there. **If you run the binary directly on a host
  in another time zone, your schedules move on upgrade**: until now they followed that host's
  clock, so `0 2 * * *` ran at 02:00 local time and now runs at 02:00 UTC.
- **A contact create or update with an unknown JSON key is refused with `400`.** `POST
  /api/v1/contacts` and `PUT /api/v1/contacts/:id` used to drop a key they did not recognise and
  answer as if the request had been understood, so a caller that sent `categories`, `addresses`
  or `urls` at the top level got back a contact without them. Those belong inside `fields`. The
  error names the key and says so. **If a script of yours sends keys these endpoints do not
  document, it now gets a `400` instead of a silent partial write.** The web interface is
  unaffected: a test sends everything its form emits and expects a `201`.

### Removed

- **CORS middleware.** The server no longer sends `Access-Control-*` headers or answers preflight
  requests. Nothing in the product needed them — the web interface is served from the same origin
  as the API — but the framework's default was answering every `Origin`. If a page on another
  site calls this API straight from the browser, that now stops: serve it from the same host, or
  add the headers at your reverse proxy.
- **The setting `carddav.path_prefix`, and the `CHQ_CARDDAV_PATH_PREFIX` variable.** The CardDAV
  server is always mounted at `/dav`. The setting could move the server but not the setup profile
  or the connection instructions, which always said `/dav`, so changing it only broke onboarding.
  **If your configuration file still sets `carddav.path_prefix` to anything other than `/dav`, the
  server refuses to start** and says why: remove the key and point your CardDAV clients at
  `/dav`. A value of `/dav` is harmless and can stay.

## [0.5.1] — 2026-12-06

### Changed

- **`CLAUDE.md` is now `AGENTS.md`**, with its content unchanged. `AGENTS.md` is the cross-tool
  filename and the one OpenCode reads by default; Claude Code reads it from v2.1.277 when the
  project has no `CLAUDE.md`. A one-line `CLAUDE.md` containing `@AGENTS.md` stays in the
  repository so that older versions, which read no `AGENTS.md`, still load the instructions
  through the import.

### Fixed

- **Exporting or backing up an imported address book lost every contact but the first.**
  `POST /import/vcard` and a backup restore stored each card with its trailing CRLF stripped, and
  export and backup then wrote the stored cards one after another with nothing between them —
  producing `END:VCARDBEGIN:VCARD` on a single line. Every vCard splitter, this project's
  included, looks for a line *beginning* with `BEGIN:VCARD`, so the rest of the file was
  discarded. Measured on a three-contact import: the exported file re-imported as **0 contacts**,
  and a `replace` restore of a backup deleted all three and inserted one.

  Contacts created through the web form, CardDAV or a merge were always written correctly, which
  is why every existing test passed. If your address book came from an import, **an export or
  backup taken before this release is not a complete copy — take a fresh one.** No data
  migration is needed: the fix is applied when the file is written, so cards already stored
  without a terminator now export correctly.

- **A clean checkout did not compile.** `internal/web/static/spa/.gitkeep` was deleted in
  `a0ab02f`; `go:embed all:static/spa` requires the directory to exist. CI stayed green because
  both Go jobs recreate the file before building. It was restored in `88e70af` and deleted again
  in `c5172ac`, with CI green for the same reason. It is back, the two CI jobs no longer recreate
  it, and the spec gate (`make specs`) now fails on a `## Code Paths` claim that matches no
  tracked file — spec 008 claimed this one throughout.

- **Editing a contact in the web form moved its preferred email, phone or address to the
  first one.** The form sent each row without its `pref` and `label` values, and `fields`
  replaces the managed vCard properties in full, so the server marked the first row as preferred
  on every save. A contact whose preferred address was its second one lost that on its first
  edit from the web UI, and the next sync pushed the loss to Google or CardDAV. Both values now
  survive a form round trip. A preference lost before this fix is not restored by it and has to
  be set again.

- **A `PUT /contacts/:id` that sent flat fields deleted every vCard property it did not
  model.** A request such as `{"first_name":"X"}` rebuilt the card from the modelled properties
  alone, removing `PHOTO`, `KEY`, `X-ABLabel` and anything else the stored card carried. The
  update now merges into the stored card. A rename also left the display name (`FN`) reading the
  old name; it now follows a change to the name, and a display name set deliberately is left
  alone on every other edit.

- **A vCard file cut off mid-card imported as one contact fewer, with no error.** The splitter
  emitted a card only on `END:VCARD`, so a truncated file lost its last contact silently — on a
  backup restore too, where `replace` mode has already deleted the originals. The partial card
  is now parsed and reported as the failure it is. In the same round, a CardDAV `PUT` could
  store a card whose `UID` differed from the one in its URL, and that is the card export and
  sync pushed onward; the `UID` is now made to agree before the card is stored.

- **An empty contact list left the list screen on its loading state.** A search with no matches
  was serialised as JSON `null`, and the list reads `.length` from the response. It is now `[]`.

- **Search ignored case only on SQLite.** `john` did not find `John Smith` on PostgreSQL, which
  docker-compose provisions, because its `LIKE` is case-sensitive where SQLite's is not. Both
  sides of the comparison are now lower-cased.

- **`make clean` deleted the database.** `contactshq.db` is the default location for anyone
  running the bare binary from a checkout, and the target removed it along with the build
  artifacts. It is `make clean-db` now, named for what it destroys; `make clean` keeps the
  database.

- **Backup retention could delete a file that was not a backup.** Retention recognised backups
  by their suffix, so a `.vcf` placed in the backup directory was counted as one and deleted as
  one when the retention limit was reached. Deletion is now limited to the `backup-<timestamp>`
  names the service writes itself; listing and restoring still accept any `.vcf` there.

- **`reencode-vcards` did not reach the clients it repairs.** The command wrote without
  advancing the address book's change counter, which is the `CTAG` clients poll. iOS and other
  CTag-polling clients therefore never fetched the rewritten cards, while the operator was told
  the repair had succeeded. Rewrites now advance the counter once per address book. Cards
  rewritten by an earlier run are fetched the next time that address book changes.

### Security

- **Built with Go 1.27.4, and six dependencies updated.** A `govulncheck` scan of the code as it
  was built before this change — with Go 1.25.0, the version releases were built with — reported
  51 known vulnerabilities reachable from this code: 37 in Go's standard library, and the rest in
  `golang.org/x/net`, `google.golang.org/grpc`, `go.opentelemetry.io/otel` and its `trace`
  package, `github.com/andybalholm/brotli` and `golang.org/x/text`. Every one has a released
  fix, and this change picks them all up: `govulncheck` now reports none reachable. CI runs the
  scan on every push and fails the build on a new one. Building from source now needs Go 1.27.4
  or newer; the container image builds with Go 1.27.

## [0.5.0] — 2026-08-08

### ⚠️ Breaking

- **A CardDAV card larger than `carddav.max_resource_bytes` (1 MiB by default) is now actually
  refused with `413`.** v0.4.0 announced the limit to clients as `CARDDAV:max-resource-size`
  and never compared anything against it; the v0.4.0 entry below claimed the `413` and was
  wrong. It is real now, on `PUT` through `/dav` only.

  **Read this before upgrading if you have ever stored a large contact — one with an embedded
  photo is the usual case.** The limit is checked on the CardDAV write path and nowhere else:
  `POST /api/v1/contacts`, `POST /import/*` and inbound sync can all still store a card above
  it, and `GET` still serves one. So an oversized contact syncs down to a phone perfectly and
  then can never be edited *from* that phone — the phone's save gets a `413`, and most CardDAV
  clients retry it forever rather than tell the user. Find out first:

  ```sql
  -- PostgreSQL: cards above the 1 MiB default
  SELECT id, uid, octet_length(vcard_data) AS bytes
  FROM contacts WHERE octet_length(vcard_data) > 1048576 ORDER BY bytes DESC;
  -- SQLite: use length(CAST(vcard_data AS BLOB)) instead of octet_length(...)
  ```

  If that returns rows, raise `CHQ_CARDDAV_MAX_RESOURCE_BYTES` above the largest of them before
  upgrading, or shrink those contacts' photos. Note the limit is applied to the card **as
  stored** (re-encoded), not to the bytes on the wire, and that it is policy rather than
  protection: `server.max_body_bytes` is still the only limit that bounds memory, because
  fasthttp reads the whole body before any handler runs.

- **A sync credential stored before v0.4.0 with an `http://` endpoint is now refused at run
  time.** v0.4.0 validated endpoints at the four places one can be *entered*, and a pipeline
  step that names a `credential_id` carries no endpoint of its own — so the check found nothing
  to look at and the stored row was used as it stood. Every run of such a step has been sending
  the provider's password, or an OAuth bearer token, in clear text. The endpoint is now
  validated after the credential is resolved, on the value the connection is actually made
  with, which also covers the OAuth path and does so before the token exchange rather than
  after it.

  **If you sync against a CardDAV server over plain http, set
  `CHQ_SYNC_ALLOW_INSECURE_ENDPOINTS=true` (`sync.allow_insecure_endpoints`) before
  upgrading** — the same variable v0.4.0 introduced, which now covers stored credentials too.
  Nothing rewrites your database; the credential is untouched and the variable brings it back.
  The failure is per step: it is recorded against that step in the pipeline's run history and
  logged, and the pipeline's other steps still run. Google credentials are unaffected, as is
  the internal provider.

  Do **not** reach for the credential's `skip_tls_verify` box instead. It is not an answer to
  this: it leaves `https://` in the URL while removing the verification that makes it mean
  anything, so the password reaches an on-path attacker exactly as `http://` did. That box is
  still honoured and is still not validated here.

### Fixed

- **`reencode-vcards` now reaches the devices it exists to repair.** The command rewrote the
  stored cards without advancing the address book's change counter — which is the CTag your
  phone polls — so a device that watches the CTag never asked again and never saw the repair,
  while the command told you every client would re-download. Both the behaviour and the message
  are fixed. If you ran it before this release, run it again: the second run rewrites nothing
  but does move the counter.
- **Backup retention no longer deletes files it did not write.** A `.vcf` placed in the backup
  directory by hand — which the documentation suggests doing — was counted as a backup and
  pruned as one. Retention now recognises only its own `backup-<timestamp>` output. Such files
  are still listed and still restorable.
- **`make clean` no longer deletes `contactshq.db`.** That is the default production database
  for anyone running the bare binary from a checkout. It moved to `make clean-db`.
- **Editing a contact in the browser no longer moves its preferred email or phone.** The form
  sent only the value and type of each row, so the server re-stamped "preferred" onto the first
  one. A contact synced from Google whose preferred address was its second lost that on the
  first save — and the loss went back out to Google on the next sync. There is still no input
  for it: the form carries the stored value through untouched, as it already does for `GEO`.
- **A flat contact update no longer deletes the rest of the card.** `PUT` with only
  `first_name` (or any other flat field) rebuilt the vCard from the properties this application
  models, discarding an embedded photo, a KEY, an `X-ABLabel` written by iOS — anything the card
  arrived with. It merges into the stored card now. Renaming through the same path also left
  `FN` reading the old name while `N` changed; the display name is re-derived when a name
  component changes.
- **A truncated vCard file is reported instead of losing a contact.** A card cut off before
  `END:VCARD` was dropped silently, so an import announced success with one contact fewer — and
  a `replace` restore did the same after deleting the originals. The incomplete card is now
  parsed, rejected and counted.
- **A CardDAV `PUT` stores the card under the UID it is addressed by.** The client's bytes were
  kept unchanged, so a card whose inner UID differed from its path was what export and sync then
  pushed onward.
- **Searching for something that matches nothing no longer blanks the contact list.** An empty
  result was serialised as JSON `null` rather than `[]`, and the list view reads `.length` off
  it. Any filter combination with no matches produced this, not just a first run.
- **Search is no longer case-sensitive on PostgreSQL.** `LIKE` folds ASCII case on SQLite and
  does not on PostgreSQL, so on the engine `docker compose` provisions, searching `john` did not
  find `John Smith`. Both sides of every comparison are now lowered. The folding SQLite performs
  is ASCII-only, so a query in a non-Latin script still matches exactly there.
- **The sync conflict screens no longer render blank.** When a conflict carried no field-level
  diffs — the ordinary manual-mode case, where the two sides edited *different* properties — the
  server stored the diff list as `null` rather than `[]`. `JSON.parse("null")` returns null
  without raising, so the guard the pages already had never fired and both the detail page and,
  through a single such row, the whole conflicts list came up empty. Found while reviewing the
  fix below, which puts a button on the page this bug prevented from rendering. Rows already
  written as `null` are handled by the browser, so no data has to be rewritten.
- **"Apply remote (source wins)" on a sync conflict now actually applies the remote card.**
  When a conflict carried no per-field diffs, the button reported success and changed nothing:
  the browser sent a wildcard instruction meaning "take the remote card wholesale" and the
  server had never implemented its half, so it kept the local card and marked the conflict
  resolved. Every use of that button since it shipped silently kept the local version.
  **Read this before you use it again.** Now that it works, it does the destructive thing it
  always claimed to: the remote card replaces the contact, and any property that exists only
  locally — a note, a title, a phone the remote does not have — is removed, not merged. On the
  ordinary manual-mode conflict, where the two sides edited different fields, that means your
  local edits go away. The button now asks for confirmation and says so.
  There is no undo in the app. The pre-resolution card is still stored on the conflict row
  (`local_vcard`) and is returned by `GET /api/v1/sync/conflicts/:id`, but no screen shows it
  and the row is marked `resolved`, so recovering a mistake means reading that field over the
  API or the database and restoring the contact by hand. Per-field resolution is unaffected.
- **The contact form no longer discards `GEO`.** `GEO` is one of the vCard properties an edit
  replaces wholesale, and the form payload had no field for it, so saving a contact from the
  web UI wrote an empty `GEO` over whatever the card arrived with — and pushed the loss out to
  every synced client on the next run. The form now carries the stored value through untouched.
  There is still no input for it: you cannot set or change a location from the browser, only
  keep the one that is there.
  Note for API callers: `fields` is a full replacement of the properties it covers, so a `PUT`
  whose `fields` object omits `geo` still clears `GEO`, exactly as omitting `note` clears the
  note. Send the value back if you want to keep it.
- **`set-password` was telling operators that a compromised session survives 24 hours when it
  survives one.** The success message quoted "default 24h" for access tokens and "default 720h"
  for refresh tokens; 0.4.0 changed those defaults to `1h` and `168h` and the text was not moved
  with them. Telling an operator how long the old credential outlives the reset is the only job
  that message has, so being wrong by 24× is the whole message failing. It now reads
  `auth.token_ttl` and `auth.refresh_ttl` out of the configuration the command itself loaded,
  and says plainly that those are the values *this* process read: a subcommand cannot see the
  environment of a server it is not running in, so run it where the server's configuration is
  (`docker compose exec`, not a separate `docker run` with a different `-e` set). This is the
  second place those two numbers went stale after 0.4.0; `config.example.yaml` was the first.
- **`set-password` no longer asks for a password before checking that the database has a
  schema.** On an unmigrated database it prompted twice and only then exited `5`. The check
  comes first now. Against a migrated database nothing changes; against an unmigrated one, a run
  that previously reported a usage error (`2` — a missing `--stdin`, say) now reports `5`,
  because the database is reached first.
- **Duplicate detection now looks at every email address and phone number a contact has, not
  just the first one.** It bucketed on the `contacts.email` and `contacts.phone` columns alone,
  so two records for one person who share only a second address or a second number were never
  compared — while the pair list, which reads `contact_emails` and `contact_phones` to decide
  whether a one-click "Keep A" is lossless, was already using exactly that data. The list could
  therefore call a merge provably safe for a pair the detector had never been able to find.

  **Expect the first scan after upgrading to report more pairs than the last one before it.**
  That is the fix working. The scan summary will look odd while it does: "checked" is still the
  number of contacts and is unchanged, while "found" jumps. Nothing is wrong; the pairs were
  always there.

  **A smaller number of duplicates may stop being reported, and this one is worth reading.**
  A value shared by more than 500 contacts is treated as saying nothing about identity and its
  whole group is skipped — that has always been true, but the count now includes secondary
  values. An office number held by 300 people on their contact row and by another 250 as a
  second number is now one group of 550 and is dropped, where the 300 were compared before.
  The skip is a log line (`skipping an implausibly large duplicate bucket`) and appears nowhere
  in the API or the UI, so if pairs you used to see have gone, that warning is where to look.

  Only emails and phone numbers are read from the child tables; addresses, URLs, messaging
  handles, tags and dates are not, because nothing scores a match on them. A scan costs more
  memory than it did — roughly 7 MB instead of 5 MB per 10 000 contacts before any secondary
  values, and about 17 MB for a book where every contact has two of each — and about twice the
  time. It remains milliseconds, not the 39 seconds it cost before v0.3.0.
- **Downloading a backup names the file and reports its own failures.**
  `GET /api/v1/backup/download/:id` sent the bytes with no `Content-Disposition`, leaving every
  client to infer a name from the URL; the three export endpoints have always set one. It now
  answers `attachment; filename="backup-YYYYMMDD-HHMMSS-mmm.vcf.gz"`. The response's
  `Content-Type` is still inferred from the extension rather than chosen, which the exports do
  set — that half is not fixed.
  On the Backup screen the download button had no error path at all: a backup deleted in another
  tab answered `404` and the button did nothing — no message, no console line, nothing to
  distinguish it from a slow download. It now says so.

### Upgrading

No migrations. Before starting the new version:

1. If any sync pipeline reaches a provider over plain `http://` — including through a credential
   saved before v0.4.0, which used to be exempt — set `CHQ_SYNC_ALLOW_INSECURE_ENDPOINTS=true`,
   or those steps will start failing. Turning on a credential's `skip_tls_verify` is not a
   substitute and does not make the transport confidential.
2. If any stored contact is larger than `carddav.max_resource_bytes` (1 MiB by default), raise
   `CHQ_CARDDAV_MAX_RESOURCE_BYTES` above the largest of them or shrink them. The query to find
   them is above. Otherwise those contacts become read-only from every CardDAV device.
3. Expect the first duplicate scan after upgrading to report more pairs. If pairs you used to see
   have instead disappeared, look for `skipping an implausibly large duplicate bucket` in the log.
4. Take a database dump anyway before resolving any sync conflict with **Apply remote (source
   wins)**: that button now does what it always said it did, and the app has no undo for it.

## [0.4.0] — 2026-08-07

Limits, timeouts, and a request-forgery surface closed. Small in code, but three of these
changes will refuse something your deployment currently does, so read **Breaking** before
upgrading.

### ⚠️ Breaking

- **A provider endpoint over plain `http://` is now refused.** A sync request carries the
  provider's username and password, and until now the URL was never checked at all: `file://`,
  `gopher://` and a bare hostname were equally acceptable. Validation runs at all four places
  an endpoint can enter — CardDAV connect, a stored credential, the endpoint inside a pipeline
  step's config, and the one posted to a manual trigger.
  **If you sync against a CardDAV server on your LAN over http, set
  `CHQ_SYNC_ALLOW_INSECURE_ENDPOINTS=true` before upgrading**, or every run will fail.
  Private addresses themselves are *not* filtered: a CardDAV server on the local network is a
  supported setup, and the redirect rule below is what actually prevents the pivot that
  filtering them would target.
- **`server.write_timeout` must be `0`, and the server refuses to start otherwise.** Restore
  and import run synchronously inside the request; a write deadline truncates an operation that
  is still changing contacts. If you set this key, remove it.
- **Access tokens now live 1 hour instead of 24, and refresh tokens 7 days instead of 30.**
  The web UI refreshes transparently. A script that grabs a token and reuses it for a day will
  need to call `POST /auth/refresh`; a session idle for more than a week now requires a login.
- **Request bodies are capped at 32 MiB** (`CHQ_SERVER_MAX_BODY_BYTES`) and imports likewise; a
  larger upload gets a `413` instead of being read into memory. A per-card CardDAV limit of
  1 MiB was *advertised* to clients here, but not enforced until Unreleased above — this entry
  originally claimed the `413` and was wrong.
  Raise the limits if you import bigger files — but note the cap is what bounds memory:
  fasthttp reads a whole body before any handler runs, so N concurrent uploads cost N × that.

### Added

- **Every request gets an id**, reused from `X-Request-Id` when a proxy supplied one and minted
  otherwise, echoed in the response header and attached to the log line. Without it there was
  no way to connect "it failed at 14:32" to anything in the log.
- **`GET /health` reports the schema version** (`025_backup_runs`), which is the first question
  after an upgrade.
- `read_timeout` (30s) and `idle_timeout` (120s), so a connection that opens and says nothing
  no longer occupies the server indefinitely.

### Changed

- **A successful `/health` check is no longer logged.** Docker polls it every 30 seconds, so an
  idle container's log consisted of nothing else and a real line was buried among thousands. A
  *failing* check is always logged — that is exactly when it matters.
- The sync HTTP client follows at most three redirects and refuses to cross hosts. Validating
  the URL a user typed does not stop a permitted host answering `302 → 169.254.169.254`.
  Same-host redirects still work, which is how many servers implement `.well-known`.

### Configuration

New keys, all optional:

| Env variable | Default | Purpose |
|---|---|---|
| `CHQ_SERVER_MAX_BODY_BYTES` | `33554432` | Largest accepted request body |
| `CHQ_SERVER_MAX_IMPORT_BYTES` | `33554432` | Largest accepted import, must not exceed the above |
| `CHQ_SERVER_READ_TIMEOUT` | `30s` | Deadline for reading a request |
| `CHQ_SERVER_IDLE_TIMEOUT` | `120s` | How long an idle keep-alive connection is held |
| `CHQ_CARDDAV_MAX_RESOURCE_BYTES` | `1048576` | Largest accepted single vCard |
| `CHQ_SYNC_ALLOW_INSECURE_ENDPOINTS` | `false` | Permit `http://` provider endpoints |

Changed defaults: `CHQ_AUTH_TOKEN_TTL` `24h` → `1h`, `CHQ_AUTH_REFRESH_TTL` `720h` → `168h`.

### Upgrading

No migrations. Before starting the new version:

1. Set `CHQ_SYNC_ALLOW_INSECURE_ENDPOINTS=true` if any provider endpoint is plain `http`.
2. Remove `server.write_timeout` if you set it — the server will not start with it.
3. Raise `CHQ_SERVER_MAX_IMPORT_BYTES` if you import files larger than 32 MiB.

## [0.3.0] — 2026-08-06

A hardening and observability release. Two defects in here broke shipped features outright,
and one changes a default in a way that requires action on some deployments.

### ⚠️ Breaking

- **Public registration is closed by default.** `POST /auth/register` now returns `403` once
  the instance has an account. Creating the *first* account is still always allowed, so a new
  deployment bootstraps exactly as before, and administrators can add users from
  **Admin → Users** at any time.
  **If your instance relies on open sign-up, set `CHQ_AUTH_ALLOW_REGISTRATION=true` before
  upgrading.** Previously any account was available to anyone who could reach the port.
  `GET /auth/config` reports `{"registration_open": bool}` without authentication.

### Fixed

- **Export to a password-authenticated CardDAV server never worked.** One of the two provider
  constructors left `baseURL` and `httpClient` unset, so the first conditional PUT
  nil-panicked — and the panic was swallowed by the worker's `recover()`, leaving no visible
  error. Both constructors now share one assembly path.
- **Contact photos were corrupted on write.** vCard values were escaped uniformly regardless
  of type, producing `PHOTO:data:image/jpeg;base64\,…` — a payload iOS cannot render. Also
  fixed: `CATEGORIES:work\,friends` collapsing two categories into one, structured values
  (`N`, `ADR`, `ORG`) having their separators escaped, and a bare carriage return travelling
  into the output and making a card unparseable. See `reencode-vcards` below for already-stored
  cards.
- **Per-field choice in the merge screen did nothing.** The UI sent keys like `first_name` and
  `email`; the server resolved by vCard property name, so no key ever matched and the winner's
  value always won. Merging now works per *value*, so "the work address from one record and the
  home address from the other" is expressible.
- **Merging wrote through a path that skipped seven child tables** and did not advance the
  collection's change counter, so CardDAV clients never learned the surviving contact had
  changed. A merge is now one transaction that also tombstones the removed card.
- **The duplicate list could not be paged past its first twenty pairs.** A request for more was
  reset to the minimum instead of clamped to the maximum, making a pair at position 21
  unreachable from the merge screen. Clearing the status filter was equally impossible: an
  empty value was silently replaced by `pending`.
- A developer's local `configs/config.yaml` was baked into the Docker image, leaking its
  secret and silently overriding every value passed through the environment.
- Internal error text (driver messages, file paths) was returned to API clients verbatim.
- A backup could be listed and restored while it was still being written; a partially written
  file is no longer visible until it is complete.
- Shutting down interrupted the job in flight instead of letting it finish, so a backup caught
  by a restart was aborted mid-write.
- `Enqueue` blocked forever on a full queue from the scheduler's goroutine, stalling every
  later scheduled job.
- The avatar on the contact detail page always rendered "?".

### Added

- **`contactshq set-password <email>`** — recover a forgotten password from the machine running
  the server. The password is never taken as a command-line argument. There is still no email
  reset; the server sends no mail.
- **`contactshq reencode-vcards`** — rewrites stored cards with the corrected encoder. Runs as
  a dry run by default and refuses to do half the job: `--apply` requires
  `--reconcile-sync-state`, without which the next export would push the entire address book
  to Google or CardDAV. Take a database dump first; there is no undo.
- **Backup history.** Every attempt is recorded, including manual ones, and the Backup screen
  opens with one line: healthy, failing, overdue, never run, or off — with the error from the
  last failure. `GET /backup/runs` and `GET /backup/status` expose the same data.
  Files on disk could never answer "when did this last succeed": retention deletes them.
- **Interrupted runs are closed at startup**, so a killed container stops leaving history that
  reads "still running" forever.
- **A missed backup is caught up at startup.** If the machine was off overnight, cron alone
  would not help — the next firing is tomorrow and the day's backup is simply gone.
- **Merge history** (`GET /contacts/merge-log`), with a snapshot of the discarded card so a
  merge can be undone by hand. Kept for 30 days by default.
- Per-value merge screen with a result preview and an explicit list of what will be discarded.
- `GET /contacts/duplicates/:id` returns one pair with every value of both contacts.
- The **Sync providers** screen is now reachable. It existed with no route at all, which made
  every `/sync/providers` endpoint invisible from the UI.

### Changed

- **Duplicate detection is roughly 4800× faster.** The scan compared every pair and computed a
  Levenshtein distance for each, then discarded the result: the score threshold was reachable
  only through an exact email or a normalised phone match. Grouping by those keys produces the
  same pairs. On 10 000 contacts a scan went from 39 seconds and 13.6 GB of allocations to
  8 milliseconds and 4.9 MB.
- CardDAV Basic-auth is now bounded: at most four concurrent argon2id verifications, and a
  per-address failure limit. Every miss previously cost a 64 MiB hash, multiplied by the number
  of app passwords on the account, with no rate limiting on `/dav` at all. There is deliberately
  no per-email limit — the email is the CardDAV login and is usually public, so a counter on it
  would be a ready-made way to lock the owner's phone out of sync.
- Changing a password or deleting an app password now takes effect for CardDAV immediately
  rather than after up to five minutes.
- At most 20 app passwords per account.
- The duplicate list explains itself: "Same email: a@b.c" rather than a percentage that only
  ever had two values, and the one-click "keep this one" buttons appear only when the server
  has confirmed the other record holds nothing extra.
- Restore reads at most 128 MiB decompressed (`CHQ_BACKUP_MAX_RESTORE_BYTES`), rejecting an
  oversized archive before deleting anything.
- Sync HTTP requests have a timeout. A host that accepted the connection and then went silent
  used to park a worker goroutine forever — four of those stopped backups and deduplication too.

### Database

Three migrations, applied automatically at startup: `023_merge_log`,
`024_potential_duplicates_unique`, `025_backup_runs`.

Migrations are forward-only — `.down.sql` files exist but nothing applies them. Take a dump
before upgrading.

### Configuration

New keys, all optional:

| Env variable | Default | Purpose |
|---|---|---|
| `CHQ_AUTH_ALLOW_REGISTRATION` | `false` | Open public sign-up |
| `CHQ_BACKUP_MAX_RESTORE_BYTES` | `134217728` | Cap on decompressed restore size |
| `CHQ_MERGE_LOG_RETENTION_DAYS` | `30` | How long merge history is kept |
| `CHQ_SYNC_RUNS_RETENTION_DAYS` | `90` | How long pipeline run history is kept |

### Upgrading

1. Take a database dump.
2. Set `CHQ_AUTH_ALLOW_REGISTRATION=true` if your instance relies on open sign-up.
3. Start the new version; migrations run automatically.
4. Optionally repair previously stored vCards — during a maintenance window, with pipelines
   stopped:
   ```bash
   ./contactshq reencode-vcards                                 # dry run
   ./contactshq reencode-vcards --apply --reconcile-sync-state
   ```
   Every CardDAV client will re-download the address book afterwards, because rewritten cards
   get new ETags.

## [0.2.0]

Incremental sync (RFC 6578 CTag and `sync-collection`, Google sync tokens), conditional
writes, and trusted-proxy support for per-client rate limiting.

## [0.1.0]

First tagged release.

[Unreleased]: https://github.com/gumeniukcom/contactshq/compare/v0.6.0...HEAD
[0.6.0]: https://github.com/gumeniukcom/contactshq/compare/v0.5.2...v0.6.0
[0.5.2]: https://github.com/gumeniukcom/contactshq/compare/v0.5.1...v0.5.2
[0.5.1]: https://github.com/gumeniukcom/contactshq/releases/tag/v0.5.1
[0.5.0]: https://github.com/gumeniukcom/contactshq/releases/tag/v0.5.0
[0.4.0]: https://github.com/gumeniukcom/contactshq/releases/tag/v0.4.0
[0.3.0]: https://github.com/gumeniukcom/contactshq/releases/tag/v0.3.0
[0.2.0]: https://github.com/gumeniukcom/contactshq/releases/tag/v0.2.0
[0.1.0]: https://github.com/gumeniukcom/contactshq/releases/tag/v0.1.0
