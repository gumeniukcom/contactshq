# Feature Specification: Web Application Shell and Design System

Kind: component
Status: draft
Constitution: v1.0.1

<!--
  Spec-first feature: no code existed when this spec was written. Release 1's stages are
  now implemented on this spec's branch; the ownership transfer from spec 008 described
  under Code Paths moves with the implementation and completes when Release 1 is tagged.
  Enforcers are cited by name as they land.
-->

The maintainer asked for a complete redesign of the web admin UI after
github.com/satnaing/shadcn-admin — "its css, js, layout and everything else". A two-role
research pass read both codebases and found three facts that reshape the request. The
current SPA already carries the shadcn token architecture, so the visible difference is
the shell — collapsible sidebar, grouped navigation, real dropdowns and dialogs — not the
stylesheet. shadcn-admin's JavaScript is React demo logic for tasks, apps and chats that a
contacts app deletes on day one; what is portable is its 108-line token file, its
primitives and its layout patterns. And a faithful MIT Vue port of all of that exists, so
the look is reachable without rewriting 62 working components and seven specs' worth of
path claims.

**Decision D1 comes first.** The framework question is the maintainer's, not this
document's: FR-001 lays out both paths with symmetric costs and recommends one. Everything
after it is the body for the recommended path.

What "redesign" means here, in one sentence: after the last release the frame, type,
colour, dialogs, the contacts list and the contact view look like shadcn-admin; the other
twenty screens look as they do today in the new clothes. Their layouts are not redesigned
in this spec — if the maintainer wants that, it is a second spec.

Before any of it, about a dozen defects that lie to the owner or cost data ship as small
fixes against their own domain specs, independently of this one (FR-026): a failed load
renders a blank edit form whose Update wipes a contact's managed properties, failed
requests render as empty lists, and a restore dialog can be closed mid-restore. No reskin
touches those, and none of them should wait on a design decision.

## User Scenarios & Testing *(mandatory)*

### Consumer Story 1 - The owner works the contacts list (Priority: P1)

The owner has 1,214 contacts and looks for one person, or cleans up many. The list is a
server-paginated data table (cards as the alternative view) with debounced search, facet
filters, whitelisted sorting, row selection with an honest bulk bar, and a per-row actions
menu. Going into a contact and coming back restores exactly what was on screen.

**Why this priority**: it is the screen the owner lives in; the router itself records
lookup as the common intent.

**Independent Test**: search, filter, sort and page, open a contact, go back — the same
rows, page and scroll position come back, and the URL carries the state.

**Acceptance Scenarios**:

1. **Given** the list, **When** the owner types in search, **Then** the request fires once
   after 300ms of quiet and the page resets to 1, and a response for a superseded state is
   discarded.
2. **Given** 1,214 contacts, **When** the owner presses the bulk bar's select-all,
   **Then** the button's label states its true scope — every row on the current page —
   and selects exactly that.
3. **Given** a failed request, **When** the list renders, **Then** it shows an error with a
   retry action, never "No contacts found".
4. **Given** a row, **When** the owner tabs to the name and presses Enter, **Then** the
   contact opens; the row's checkbox and actions menu are separate tab stops.
5. **Given** a page change, sort or filter, **When** it completes, **Then** focus and
   scroll stay where the owner put them.

### Consumer Story 2 - The owner moves around the app (Priority: P1)

A self-hoster opens the console to do one thing and needs to get there and back without
thinking. The shell is a persistent, collapsible sidebar on desktop and a sheet on mobile,
a single header, and a main region that receives focus when the path changes. It is first
in delivery only because every other screen renders inside it.

**Independent Test**: keyboard-only traversal of the sidebar, with the active item
announced, the closed mobile sheet unreachable, and the skip link landing on main.

**Acceptance Scenarios**:

1. **Given** a viewport at least 768px wide, **When** the owner collapses the sidebar,
   **Then** it stays collapsed across reloads and the main region widens.
2. **Given** a viewport under 768px, **When** the sidebar is closed, **Then** nothing
   inside it is tabbable and it opens as a sheet from the header.
3. **Given** any authenticated page, **When** the owner navigates to another path,
   **Then** focus moves to the main region and the document title names the screen.
4. **Given** the sidebar, **When** an owner who is not an administrator looks at it,
   **Then** no admin entry is shown; every routed screen has an entry or a link from one.

### Consumer Story 3 - The owner reads a contact (Priority: P1)

The owner opened a person and wants every value, organized, with the actions at hand.

**Independent Test**: every property the API returns for the contact is visible or
reachable; a failed load says so.

**Acceptance Scenarios**:

1. **Given** a contact, **When** the view renders, **Then** name, avatar, primary email and
   phone, organization and categories are above the fold; the remaining values are grouped
   in labelled sections.
2. **Given** a failed load, **When** the view renders, **Then** it shows the error with a
   retry action — not "Contact not found" for a 500.

### Consumer Story 4 - The owner creates or edits a contact (Priority: P1 for its safety, P2 for its look)

The form is the most dangerous screen in the product: `fields` is a full replacement of
the properties it covers, so a form that submits a partial object clears what it omitted.
Its layout is not redesigned. Its constraints are P1: the one payload builder stays the
only way to submit, a failed load never renders an editable form, and unsaved changes are
guarded.

**Independent Test**: an untouched GEO round-trips through the mounted form; a failed load
shows an error state with no Update button.

**Acceptance Scenarios**:

1. **Given** an existing contact, **When** the owner saves, **Then** every managed property
   the form does not show is carried through unchanged.
2. **Given** the load failed, **When** the screen renders, **Then** it shows the error with
   a retry action and no editable fields.
3. **Given** unsaved changes, **When** the owner navigates away or closes the tab,
   **Then** the app asks before discarding, and a draft survives a session expiry.
4. **Given** a rejected save, **When** the form renders, **Then** the server's message is
   in an alert at the top, every input is kept, and focus is on the alert.

### Consumer Story 5 - The owner reads the dashboard (Priority: P2)

Four numbers — contacts, duplicates, last backup, sync — and two lists — recent changes
and what needs attention — each a link into its screen.

**Independent Test**: every figure equals the API's answer; nothing is a literal.

**Acceptance Scenarios**:

1. **Given** the dashboard, **When** one count request fails, **Then** that card shows an
   error and the others still render.

### Consumer Story 6 - The owner signs in (Priority: P2)

A focused auth layout with email and password, visible labels, the server's error under
the form, and the access-token keep-alive spec 001 requires.

### Consumer Story 7 - The rest of the console (Priority: P3)

Twenty screens in two tiers. **Re-clothed, layout untouched**: import, export, admin
users, app passwords, profile, password, Google, connect devices, credentials, pipelines,
sync providers, duplicates list, conflicts list, backup — new primitives replace the native
controls, they gain the list and form states of FR-018 and FR-019, and nothing else until
someone asks. **Frozen**: the merge view, the conflict detail and the restore dialog
(FR-025).

### Edge Cases

- **Token collision.** ContactsHQ's `--accent` is the indigo brand colour (84 uses across
  31 files); in shadcn it is the grey hover surface, and the sidebar's active item is
  painted with `--sidebar-accent`, which aliases to it. A brand layer is introduced before
  the theme swaps, and the sidebar tokens are set explicitly.
- **A failed request looks like an empty list** on ten screens today. Every list gains an
  explicit error state.
- **"Select all 1,214"** today selects one page. The label states its scope.
- **Select-all then Export fails on a 100-row page** today: the export endpoint takes
  ids in the query string, and a hundred of them overflow the server's 4 KiB
  request-line buffer (431). Recorded under Known Divergences; the remedy is the
  endpoint's.
- **A closed mobile sidebar stays tabbable** today. It is inert when closed.
- **The restore dialog closes mid-restore** today on Escape or backdrop click. While a
  restore runs it cannot be dismissed.
- **The light-theme flash** on load comes from a hard-coded theme class in `index.html`;
  the theme is read before first paint.
- **Danger styled as primary**: filled red buttons sit in toolbars and on every row. Danger
  is a distinct variant, separated, and initial focus in a destructive dialog is Cancel.

## Requirements *(mandatory)*

### Functional Requirements

#### Decision D1 — the framework (ratify before reading further)

- **FR-001**: The maintainer chooses, in writing, between:

  | | A. Stay Vue, adopt the look (recommended) | B. Rewrite in React |
  |---|---|---|
  | First release that looks new | week 2–3 | week 12 or later, one branch |
  | Parity with today | 11–14 weeks | 15–19 weeks |
  | Code | 62 SFCs restyled in place; 155 tests kept, 37 adapted | 62 SFCs rewritten; 37 component tests rewritten |
  | Runtime dependencies | 5 → about 13–15 | 5 → about 20–35 |
  | Spec tree | the shell claims move from 008 to this spec | 78 `web/src` claims re-pointed; big-bang |
  | Who maintains it | the maintainer, in Vue | the maintainer, in React — as asked |
  | What the owner gains | shadcn-admin's tokens, primitives, shell and table — the same pixels | the same, plus React itself |

  A is recommended because the owner gains nothing visible from B and B costs four to six
  more engineer-weeks to reach the same pixels. B is right if writing React for years is
  worth those weeks to the person who will maintain 7,277 lines — that is a legitimate
  reason for a single-maintainer project, and it is the maintainer's call. The rest of this
  spec is the body for A. If B is chosen, FR-001 is the line to amend and the delivery plan
  collapses into one big-bang branch.

- **FR-002**: Under A, the visual vocabulary is shadcn-admin's: its `theme.css` is copied
  with the overrides FR-003 lists, its primitives come from shadcn-vue (`new-york`, on Reka
  UI), and its layout patterns are lifted from the MIT Vue port
  `Whbbit1999/shadcn-vue-admin` (v3.2.0 at the time of writing — leaf SFCs only, the source
  commit and both donors' MIT notices recorded in each lifted file, never its build or
  plugins). shadcn-admin's demo features are not ported.

#### Decisions to ratify (defaults in parentheses)

- **FR-002a**: Beyond D1, the maintainer ratifies these before Release 1 starts; each
  default is what the spec specifies. D2 — the brand colour stays indigo (yes: pinned to
  accessible values; every primary button, checked checkbox, switch and tooltip is
  indigo, which is not the donor's near-black). D3 — typeface: the system stack (yes: it
  is what the public pages already use, costs no bytes and cannot flash). D4 — the ⌘K
  command menu (optional, after Release 3, and only with contact search). D5 — undo for a
  single delete (no; its semantics are specified in FR-024 in case it is taken). D6 — the
  per-row actions menu (yes). D7 — a sign-out confirmation (no). D8 — the landing route
  after sign-in stays the dashboard (yes; today's behaviour).

#### Design system

- **FR-003**: Tokens land in this order. `theme.css` carries shadcn-admin's tokens with
  these overrides, each listed because the file does not contain it: a `--brand` layer
  pinned to `#4f46e5` — `oklch(0.511 0.230 276.966)` — with a white foreground in light
  (6.3:1) and `#a78bfa` — `oklch(0.709 0.159 293.541)` — with the dark foreground in dark
  (over 6:1), mapped to `--primary` and `--primary-foreground`; `--destructive-foreground`;
  `--sidebar-accent` and `--sidebar-accent-foreground` set to the brand pair, so the active
  navigation item is brand and not the hover grey; `--ring` from the brand; and `--success`,
  `--warning` and `--info` with foregrounds. The existing `#6366f1` is never used as a
  button surface: it measures 4.47:1 on light and 3.97:1 on dark. Before the theme swaps,
  the 84 `accent` uses are classified as brand or as shadcn's subtle-surface meaning and
  rewritten to the token they mean.
- **FR-004**: The sixteen files in `components/ui` are re-implemented on shadcn-vue with
  the same names and a superset of their props (`dismissible`, `aria-invalid`,
  `aria-busy`), so every screen picks up the new look in Release 1 without a view edit.
  `useToast()` wraps vue-sonner and keeps its 12 composable and 29 call sites;
  `ConfirmDialog` keeps `requireText` and its 13 usages. Eight are adapters that retire
  when their import count reaches zero (Button, Card, Input, Badge, Modal, Table,
  Pagination, Toast); eight are app components that stay (ConfirmDialog, FileUpload,
  PageSpinner, RouteProgress, ScheduleInput, SearchBar, SortableHeader, ViewToggle).
- **FR-005**: Two lints, both ratchets against a committed per-file baseline
  (`web/src/design-system/palette-baseline.json`, counts may fall, never rise): raw
  Tailwind palette utilities (215 today in 25 files) and hex literals (the avatar fallback
  is converted to token pairs). The baseline is deleted when the last count is zero.
- **FR-006**: No third-party font is requested. The typeface is the system stack; the
  theme is applied before first paint by an inline script in `index.html` that replaces
  today's hard-coded theme class.
- **FR-007**: Status maps to tokens, not to colours chosen per screen:

  | Status | Token | Badge |
  |---|---|---|
  | run completed, provider connected, backup healthy | success | success |
  | run pending or running | info | info |
  | run failed or interrupted, provider in error, backup failing | destructive | destructive |
  | backup stale or unverified | warning | warning |
  | duplicate confidence | secondary text | outline |
  | conflict pending / resolved | warning / secondary | warning / outline |
  | credential kind | secondary | outline |

#### Shell

- **FR-008**: The sidebar is persistent and collapsible at 768px and above (the registry's
  own breakpoint) and a sheet below that; every item is a link with a Lucide icon and a
  text label; the current route carries `aria-current="page"`; a closed sheet is `inert`.
  Groups and destinations, sixteen in all: Dashboard; Contacts — List, Duplicates, Import,
  Export; Sync — Providers, Pipelines, Conflicts, Credentials; Backup; Settings — Profile,
  Password, App passwords, Connect devices, Google; Admin — Users (administrators only).
  Every authenticated route has an entry or a link from one, and a test fails when one
  does not.
- **FR-009**: The sidebar shows the pending-duplicate and pending-conflict counts from the
  two count endpoints, hidden at zero and hidden on failure — a stale count is a wrong
  number. They refresh on path change and after a merge, dismiss or resolve, never on a
  query-only change.
- **FR-010**: The header is rendered once in the application layout and carries the
  sidebar toggle, the account dropdown (email and role; sign-out without a confirmation)
  and the theme switch. Every screen's title row comes from one PageHeader component
  (title, description, actions slot) — today 25 views hand-roll it. Content is capped at
  1280px with 24px padding.
- **FR-011**: The theme is light, dark or system, follows the system live while in system
  mode, persists under the existing `chq-theme` key, and is never toggled by a page.
- **FR-012**: A skip link is the first tabbable element and lands on the main region.
  When the **path** changes, focus moves to main and the document title names the screen;
  a navigation that changes only the query or the hash moves no focus and resets no
  scroll.
- **FR-013**: The shell owns its error pages, all inside the layout: 403 for a
  non-administrator entering an admin route (today the guard silently redirects to the
  dashboard — this amends spec 008 FR-075), 404, and a general page. A failed lazy-chunk
  load after a redeploy reloads once, then shows the general page.
- **FR-014**: Route transitions show the existing progress bar and nothing else animates;
  `prefers-reduced-motion` disables every remaining transition. Success toasts dismiss
  after four seconds; error toasts persist until dismissed; toasts are announced politely
  and never take focus.

#### The contacts list (the one server-paginated table)

- **FR-015**: The kit clamps `limit` to the endpoint's ceiling before sending — the server
  replaces an oversized limit with its default rather than truncating it. Page sizes are
  20, 50 and 100. Sorts are the server's whitelist (`name | email | org | created_at |
  updated_at`); Phone and Tags carry no sort control. Filters are category, org,
  has-email, has-phone; the category filter is sent comma-joined, because that is what the
  server splits.
- **FR-016**: List state lives in the URL —
  `?q=&page=&limit=&sort=<column>:<asc|desc>&category=a&category=b&org=&has_email=1&view=table`
  — serialized and parsed by one pair in the kit. Mutations of the state use
  `router.replace`; only opening a row pushes. Invalid values are normalised and the URL
  rewritten. The view lives in the URL, which replaces the stored preference of spec 002
  FR-044 (amended in the same PR). Row selection is cleared on navigation and is not
  restored.
- **FR-017**: One watcher derives the request from the URL and issues it; a response for a
  superseded URL state is discarded. Today `resetPage` and the page watcher both load, and
  nothing orders the responses.
- **FR-018**: Row selection raises a bulk bar whose select-all states its scope (every row
  on the current page, at most 100, within the bulk endpoint's 500-id cap) and selects
  exactly that. Exporting a selection of 100 ids fails today with 431; until the export
  endpoint takes ids in a body, the Export action is disabled above the count that fits
  the request line, with a reason.
- **FR-019**: Each row has an actions menu — view, edit, download vCard, QR code, delete —
  as a separate tab stop from the name and the checkbox. The name is a real link; the row
  itself is not a tab stop. This changes spec 002's screen description and amends it in
  the same PR.
- **FR-020**: Headers are keyboard-sortable buttons with `aria-sort`. The table is the
  default at 1024px and above; cards below.

#### State, forms and destructive actions

- **FR-021**: Every list screen distinguishes loading (skeleton rows in tables, skeleton
  cards in cards, shown after 300ms), empty (with the action that creates the first item),
  filtered-empty (with a clear-filters action) and error (what failed and a retry). A
  failed request never renders as an empty list.
- **FR-022**: Forms have a visible label per field; client-side rules are checked on blur
  and named here — required, email shape, URL shape, one value per row — shown below the
  field with `aria-invalid` and `aria-describedby`. The server's error envelope is one
  string and this spec does not change it: a rejected save shows that message in one alert
  at the top of the form, keeps every input, and moves focus to the alert. Field-level
  errors are client-side only.
- **FR-023**: An edit form never renders when its load failed — the screen shows the
  error and a retry, with no Update button — because submitting a blank form wipes the
  contact's managed properties. An edit form with unsaved changes asks before route leave
  and before tab close. A session expiry is a full navigation that fires the tab-close
  guard, but both tokens are already gone by then; the only guard that survives it is a
  sessionStorage draft keyed by contact id, offered when the owner signs back in.
- **FR-023a**: The contact form's payload is built by `utils/contact-form.ts` and nothing
  else; a schema-driven form library is not introduced on this form, because a schema
  written from visible inputs would drop `geo` and clear GEO on every edit. A calendar
  control yields a date string, never a JavaScript Date.
- **FR-023b**: Destructive actions use a distinct danger variant, are visually separated
  from the primary action, and are confirmed in a dialog whose initial focus is Cancel;
  replace-restore and delete-all keep the typed-word gate.
- **FR-023c**: A running operation that must not be interrupted — a restore, an import —
  locks its dialog against Escape and backdrop click until it finishes, and shows the
  result counts, the restore warning when spec 005 ships it, or an inline error that stays
  mounted. This is the one exception to spec 008 FR-081's close-on-escape rule, amended in
  the transfer PR.
- **FR-024**: (D5, default off.) If taken: deleting one contact, from a row's menu or the
  contact view, is undoable for six seconds and is the one exception to FR-023b. The row
  hides at once; the toast reads `Deleting "Jane Doe" — Undo` and never says "deleted"
  before the server answers. The pending id and timer live in the contacts store; a
  pending id is filtered out of every fetched page until its request succeeds. The request
  is sent when the timer fires, the toast is dismissed, or the page hides; the page-hide
  flush is best-effort (`fetch` with `keepalive`), and a flush that cannot be sent leaves
  the contact in place. A refused delete re-shows the row and reports the error. Bulk
  delete keeps its confirm dialog and is not undoable.

#### Frozen flows

- **FR-025**: A restyle under this spec changes no behaviour in: the merge flow
  (`ContactMergeView.vue`, `MergeContactColumn.vue`, `MergeFieldGroup.vue`,
  `MergePreviewCard.vue`), conflict resolution in `SyncConflictDetailView.vue`, and
  `utils/contact-form.ts`. Their templates receive token substitution only. A CI check
  hashes the script content of these wholly frozen files — CRLF-normalised, with `import`
  lines whose specifier starts with `@/components/` removed — against
  `web/src/design-system/frozen-scripts.json`, committed in the PR that lands the last
  FR-026 fix, after it. `DuplicatesView.vue` and `BackupView.vue` are frozen only in part
  (the quick-merge buttons and the restore dialog): they gain error states in the same
  script, so they are locked by request-shape tests, not a hash. `api/client.ts` is spec
  001's and is not listed. Logic changes to any frozen file ship in their own PR with the
  hash or the test updated and the domain spec amended.

#### Fixes before the restyle (not this spec's to own)

- **FR-026**: These are behaviour bugs, not design. Each ships as a small PR against its
  domain spec, independently of this one, and **Release 1 does not start until they are
  merged**. The rule they share: no async handler swallows a rejection, and no failed
  request renders as an empty state. A repository test parses every SFC script block and
  fails on a `try` without a `catch` and on a `catch` that assigns an empty list. The
  instances, each with its evidence:
  - (a) a failed contact load shows a blank edit form whose Update wipes managed properties
    (`ContactDetailView.vue:45-52`; spec 002);
  - (b) a failed request renders as an empty state on contacts (`stores/contacts.ts:46-51`),
    backups (`BackupView.vue:238-246`), duplicates (`DuplicatesView.vue:218-233`),
    conflicts (`SyncConflictsView.vue:121-134`), sync providers (`SyncView.vue:176-186`),
    credentials (`CredentialsView.vue:141-149`), pipelines (`PipelineListView.vue:90-98`),
    admin users (`AdminUsersView.vue:71-79`), app passwords and pipeline runs (specs 002,
    005, 006, 007, 001);
  - (c) import reports a clean run that partly failed (`ImportView.vue:34`;
    `types/index.ts:420-424` declares an array where the server sends a count, and the
    server never increments `Skipped` — spec 005's half);
  - (d) silent failures: 25 `try/finally` blocks without `catch` in 17 files, the worst
    being a refused last-admin demotion that leaves the select showing the role the server
    refused (`AdminUsersView.vue:83-90`), create-contact (`ContactCreateView.vue:28-37`) and
    backup-settings saves;
  - (e) the restore dialog can be closed mid-restore (`AppModal.vue:4`,
    `useFocusTrap.ts:31-35`);
  - (f) select-all's label overstates its scope (`BulkActionBar.vue:7-13`);
  - (g) going back from a contact loses search and page (`ContactListView.vue:211-212`) —
    fixed for now by moving both into the contacts store; Release 2 replaces that with
    FR-016;
  - (h) a failed settings load renders defaults as editable on backup and duplicates;
    saving overwrites the stored schedule (`BackupView` `loadSettings`,
    `DuplicatesView` `loadDedupSettings`);
  - (i) a 401 from the login request itself enters the refresh detour when a refresh token
    exists (`client.ts:45-70` — spec 001 amendment);
  - (j) a failed `/users/me` is swallowed into a silent logout (`stores/auth.ts:38-45`);
  - (k) a provider-connect failure shows the exception's message, never the server's
    reason (`SyncView.vue:239`);
  - (l) the read-only contact view says "Contact not found" for any error, 500 included
    (`ContactViewView.vue:132`);
  - plus the two UI-honesty items already in the backlog: the duplicates screen swallowing
    failures in `runDetect` and `dismiss`, and the unwarned `skip_tls_verify` box (spec
    006).

#### Accessibility

- **FR-027**: The console meets WCAG 2.1 AA and WCAG 2.2 SC 2.5.8: text contrast at least
  4.5:1 in both themes (today's accent links sit at 4.47:1, the bulk bar at 3.97:1, danger
  buttons at 3.76:1); a visible focus ring on every interactive element; icon-only buttons
  carry an accessible name — nine lack one today, on P3 screens too; no interactive element
  nests another (nine `<a><button>` pairs today); targets are at least 24px, and 44px high
  on a coarse pointer; toasts are announced politely and never take focus. Avatar
  fallbacks use token pairs that meet the contrast rule — today white on `#eab308` is
  1.9:1 on the P1 screen. An axe scan in a real browser runs on all 25 authenticated
  routes in both themes.

#### Dependencies and ownership of the build

- **FR-028**: Under A the runtime dependencies grow from 5 to about 13–15: `reka-ui`,
  `@vueuse/core`, `@lucide/vue` (replacing 39 hand-pasted SVGs), `class-variance-authority`,
  `clsx`, `tailwind-merge`, `vue-sonner`, `tw-animate-css`, `@internationalized/date` (the
  registry's), and `@tanstack/vue-table` v9 for the contacts list. Not adopted: TanStack
  Query, any i18n library (lifted `$t()` calls become English literals), any toolchain
  upgrade — the donor already sits on newer vue-router, pinia, Vite and TypeScript than
  this project, and none of that is implied.

#### The public pages

- **FR-029**: The landing and setup pages are server-rendered from a separate 190-line
  stylesheet with their own indigo and system font. They take the brand values and the
  typeface of FR-003 and FR-006, so the product speaks one design language (amends spec 008
  FR-068 and spec 004 FR-033). Their layout is not redesigned.

### Screen designs

The layout of each designed screen. Widths are CSS pixels; "fold" is the first viewport at
1280×800.

#### Shell

```
┌ 56px header ────────────────────────────────────────────────────────────────┐
│ [≡] ContactsHQ                   [⌕ Search… (D4)]        [☾]   [JD ▾ jane@…] │
├ sidebar 256px (56px collapsed) ┬ <main: the scroll container> ───────────────┤
│  Dashboard                    │  PageHeader: title · description · actions  │
│  Contacts                     │  ──────────────────────────────────────────  │
│    List · Duplicates          │  content, max 1280px, 24px padding           │
│    Import · Export            │                                               │
│  Sync                         │                                               │
│    Providers · Pipelines      │                                               │
│    Conflicts · Credentials    │                                               │
│  Backup                       │                                               │
│  Settings (5)      Admin (1)  │                                               │
└───────────────────────────────┴───────────────────────────────────────────────┘
```

Below 768px the sidebar is a sheet from the header toggle, the header is 48px and content
padding is 16px.

#### Contacts list

```
Contacts (1,214)                                   [Delete all…]  [+ Add contact]
[⌕ Search contacts············] [Tags ▾] [Organization ▾] [Has email] [Has phone]  [☰ ▦]
│ ☐  Name ▲ (avatar 32px)     Email               Phone          Organization     ⋮ │
│ ☐  (JD) Jane Doe             jane@example.com    +1 555 0100    Acme             ⋮ │
│    20 rows × 44px · sticky header · no zebra · hover highlights the row          │
1–20 of 1,214                        20 / page ▾                  ‹ 1 2 3 … 61 ›
   ▙ 3 selected · select all 20 on this page · Export · Delete ▙   (when rows are selected)
```

Below 1280px the Tags column is hidden; below 1024px Phone is hidden; below 1024px cards
are the only view. Cards: three columns at 1280, two at 1024, one at 768; each shows
avatar, name, primary email, primary phone, organization, and the same actions menu.

#### Contact view

```
← Contacts                                       [Edit] [⌄ vCard · QR · Delete]
┌──────────────────────────────────────────────────────────────────────────────┐
│  (96px avatar)  Jane Doe                       jane@example.com              │
│                  Acme · Engineer               +1 555 0100 (work)             │
│                  work · friends                                              │
└──────────────────────────────────────────────────────────────────────────────┘
┌ Details ────────────────────┐  ┌ About ───────────────────────────────────────┐
│ Emails       (one row each) │  │ Updated 2026-12-01 · created 2026-03-03     │
│ Phones                      │  │ Change sequence 1,204                      │
│ Addresses                   │  └──────────────────────────────────────────────┘
│ Urls · IMs                  │
│ Organization · Dates · Note │
└─────────────────────────────┘
```

Delete sits in the overflow menu, not as a filled button. Below 1024px the two columns
stack.

#### Contact form (layout unchanged)

Sections in order: Name; Contact (emails, phones, urls, ims — repeating rows); Organization;
Address; Notes and tags. Labels above fields; a sticky footer with Cancel and Save; no
danger-coloured control on the page.

#### Dashboard

```
Dashboard                                                               [Refresh]
┌ Contacts 1,214 ┐ ┌ Duplicates 37 ┐ ┌ Last backup 2h ago ┐ ┌ Sync 2 pipelines ┐
└────────────────┘ └ review →       ┘ └ 4.2 MB · healthy ┘ └ 1 needs attention ┘
┌ Recently updated ─────────────────────┐  ┌ Needs attention ───────────────────┐
│ (five contacts by updated_at, links)  │  │ failing pipelines, stale backups,  │
│                                       │  │ pending conflicts — each a link    │
└───────────────────────────────────────┘  └────────────────────────────────────┘
```

Every figure comes from an existing endpoint (facets, the two count endpoints, backup and
sync status, the contacts list sorted by `updated_at`); no new endpoint is introduced and
a card whose data is unavailable is dropped rather than mocked. Each card has its own
skeleton and its own error state. Four cards in a row at 1280, two at 1024, one at 640.

#### Sign-in

```
                        ┌────────────────────────────────┐
                        │  ContactsHQ                    │
                        │  Sign in to your instance      │
                        │  Email         [·············] │
                        │  Password      [·············] │  (show / hide)
                        │  [         Sign in           ] │
                        │  ⚠ (alert, role=alert: the     │
                        │     server's message)          │
                        └────────────────────────────────┘
```

A 360px card centred on the background, no other chrome; 16px margins on mobile. The
layout must not preclude the bootstrap sign-up form the backlog has decided and not
built.

#### Pinned values

- **FR-030**: Type scale 12 / 14 / 16 / 20 / 24 / 32; 14px is the interface size, 16px the
  reading and input size on mobile (below 16px, iOS zooms on focus). Control heights 36px
  default, 32px small, 40px on a coarse pointer. Spacing on the 4px grid; section gaps of
  24px. Radius from the theme's `--radius` (10px). One icon set (Lucide) at 16px in
  controls and 20px in navigation.

### Sequence diagrams

Eight flows. Each is labelled **LOCK** — behaviour the redesign must preserve, recorded
from the code after the FR-026 fixes land — or **TARGET** — behaviour that lands with the
requirement named and must not change afterwards. The domain specs own the behaviour;
these diagrams show the interface's part in it. Shell-crossing steps are referenced, not
restated: any request may take the refresh detour spec 001 owns.

#### Sign-in — LOCK (after FR-026 i, j)

```mermaid
sequenceDiagram
    actor O as Owner
    participant L as Login form
    participant S as Auth store
    participant A as API client
    participant B as Server
    O->>L: email, password, submit
    L->>S: login()
    S->>A: POST /auth/login
    A->>B: POST /auth/login
    alt 200
        B-->>A: access and refresh tokens
        A-->>S: tokens
        S->>S: persist both
        S->>A: GET /users/me
        alt 200
            A-->>S: user
            S-->>L: authenticated
            L->>L: navigate to the dashboard (D8)
        else failed
            A-->>S: error
            S-->>L: error under the form with a retry, session kept
        end
    else 401 or 429
        B-->>A: error body
        A-->>S: reject, no refresh detour for this request
        S-->>L: error
        L->>L: error under the email field, role=alert, email kept
    end
```

After sign-in the owner lands on the dashboard. Making the keep-alive redirect return to
the original URL is spec 001's (FR-052), not this spec's.

#### Contacts list — TARGET (lands with Release 2)

```mermaid
sequenceDiagram
    actor O as Owner
    participant V as Contacts list
    participant K as Table kit
    participant ST as Contacts store
    participant A as API client
    participant B as Server
    O->>V: open /contacts with its URL state
    V->>K: parse the query
    K->>ST: fetch(params), once
    par
        ST->>A: GET /contacts with q, limit, offset, sort, filters
        A->>B: GET /contacts
    and
        V->>A: GET /contacts/facets
        A->>B: GET /contacts/facets
    end
    V->>V: skeleton rows after 300ms
    B-->>A: page and total
    B-->>A: categories, orgs
    A-->>ST: contacts, total
    A-->>V: facets
    V->>V: discard if the URL state moved on
    alt total > 0
        V->>V: render table or cards, pager, restore scroll
    else no filters
        V->>V: empty state with the create action
    else filters active
        V->>V: filtered-empty state with clear-filters
    else request failed
        V->>V: error state with retry
    end
    O->>V: type in search
    V->>V: debounce 300ms, page := 1, router.replace the URL
    V->>ST: fetch(new params)
    O->>V: check rows
    V->>V: bulk bar: N selected, select-all states its page scope
    O->>V: bulk delete, confirm
    V->>A: POST /contacts/bulk-delete with the ids
    A-->>V: deleted count
    V->>ST: refetch
```

The sidebar counts refresh on path change only, never on these query-only writes.

#### Contact create and edit — LOCK for the payload path; TARGET for the states (Release 3)

```mermaid
sequenceDiagram
    actor O as Owner
    participant F as Contact form
    participant P as toFieldsPayload
    participant A as API client
    participant B as Server
    O->>F: open /contacts/:id/edit
    F->>A: GET /contacts/:id
    alt 200
        A-->>F: contact
        F->>F: formFromContact, unshown managed values kept aside
        O->>F: edit, save
        F->>P: toFieldsPayload(form)
        P-->>F: fields object, complete
        F->>A: PUT /contacts/:id with fields
        alt 200
            A-->>F: updated contact
            F->>F: success toast, navigate to the contact
        else rejected
            A-->>F: one error string
            F->>F: alert at the top, inputs kept, focus on the alert
        end
    else load failed
        A-->>F: error
        F->>F: error state with retry, no editable fields
    end
    O->>F: navigate away with unsaved changes
    F->>O: confirm discard
```

Create is the same without the load: `POST /contacts` with the fields object.

#### Duplicate merge — LOCK

```mermaid
sequenceDiagram
    actor O as Owner
    participant D as Duplicates list
    participant M as Merge view
    participant A as API client
    participant B as Server
    O->>D: open /contacts/duplicates
    D->>A: GET /contacts/duplicates
    A-->>D: pairs with keep flags, or an error state
    alt quick merge allowed
        O->>D: press quick merge
        D->>O: confirm
        O->>D: confirm
        D->>A: POST /contacts/merge with the pair and an empty resolution
        A-->>D: merged, or an error that stays mounted
        D->>A: GET /contacts/duplicates
    else advanced
        O->>D: open the pair
        M->>A: GET /contacts/duplicates/:id
        alt 200
            A-->>M: both contacts
            M->>M: build the model locally, survivor default
            O->>M: pick the survivor and fields
            M->>M: preview and discarded values computed locally, no request
            O->>M: confirm
            M->>A: POST /contacts/merge with the selection
            A-->>M: merged, or an error that keeps the selection intact
            M->>M: navigate back
        else 404 or 403
            M->>M: this pair no longer exists
        else other error
            M->>M: could not load, with retry
        end
    end
```

#### Sync-conflict resolution — LOCK (after FR-026 b)

```mermaid
sequenceDiagram
    actor O as Owner
    participant C as Conflict detail
    participant U as parseFieldDiffs
    participant A as API client
    participant B as Server
    O->>C: open /sync/conflicts/:id
    C->>A: GET /sync/conflicts/:id
    alt 200
        A-->>C: conflict
        C->>U: parseFieldDiffs
        alt field diffs present
            U-->>C: per-field rows, every field defaulting to local
            O->>C: choose local or remote per field
        else no stored diffs
            C->>C: two whole-card buttons, each stating its wildcard
            O->>C: apply remote, confirm first
        end
        O->>C: resolve
        C->>A: POST /sync/conflicts/:id/resolve
        alt 200
            A-->>C: resolved
            C->>C: navigate to the list
        else error
            C->>C: inline error, selection kept
        end
    else load failed
        C->>C: error state with retry, no buttons
    end
```

#### Backup create and restore — create LOCK; the locked dialog TARGET (FR-023c)

```mermaid
sequenceDiagram
    actor O as Owner
    participant V as Backup screen
    participant A as API client
    participant B as Server
    O->>V: open /backup
    par
        V->>A: GET /backup/list
    and
        V->>A: GET /backup/settings
    and
        V->>A: GET /backup/status
    end
    A-->>V: runs, settings, health, or per-request errors
    V->>V: health line from the three answers
    O->>V: create backup
    V->>V: creating state
    V->>A: POST /backup/create
    A-->>V: run with its size, or an error
    V->>V: toast with the size, refetch the list
    O->>V: restore, pick a mode
    alt mode replace
        V->>V: require typing replace
    end
    O->>V: confirm
    V->>A: POST /backup/restore/:id with the mode
    V->>V: restoring: dialog locked against Escape and backdrop
    A-->>V: result counts and, when spec 005 ships it, the warning
    V->>V: shown, dialog dismissable again
```

#### Delete one contact with undo — TARGET only if D5 is ratified

```mermaid
sequenceDiagram
    actor O as Owner
    participant R as Row actions
    participant ST as Contacts store
    participant T as Toast
    participant A as API client
    O->>R: delete
    R->>ST: mark the id pending, hide the row
    ST->>T: show Deleting with Undo, start a 6 s timer
    alt Undo pressed
        T->>ST: clear the pending id, the row returns
    else timer fires, toast dismissed, or page hides
        T->>A: DELETE /contacts/:id, keepalive on page hide
        alt 2xx
            A-->>T: done
        else refused
            A-->>ST: clear the pending id, the row returns, error shown
        end
    end
```

#### Command menu — TARGET only if D4 is ratified

```mermaid
sequenceDiagram
    actor O as Owner
    participant H as Header
    participant K as Command menu
    participant R as Router
    O->>H: Cmd or Ctrl+K
    H->>K: open, focus the search input
    K->>K: groups: contacts search, navigation (role-filtered), theme, sign-out
    O->>K: type
    K->>K: filter items, or show the empty state
    alt a contact query
        K->>R: replace the contacts route with q set
    else navigation item
        K->>R: push the route
    else theme
        K->>K: set and persist the theme
    else sign-out
        K->>K: sign out (D7: no confirmation)
    end
    O->>K: Escape
    K->>H: close, return focus to the trigger
```

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: One design system: zero imports of the retired adapters and zero raw palette
  utilities in feature code when the last release closes.
- **SC-002**: The lock flows — sign-in, merge, conflict resolution, replace-restore, and
  the contact edit's GEO round-trip — are recorded from the code after the FR-026 fixes
  land and pass unchanged after every release. The target flows are written in the release
  that implements their requirement and pass unchanged thereafter.
- **SC-003**: All 155 existing unit tests pass at every release; the 37 component tests are
  adapted, never deleted.
- **SC-004**: An axe scan in a real browser reports no serious or critical violation on the
  25 authenticated routes in both themes.
- **SC-005**: Each release ships on its own: after the first, every screen renders from the
  new primitives; after the second, the contacts list and contact view are the new ones.
- **SC-006**: Text contrast is at least 4.5:1 on every text token pair in both themes,
  avatar fallbacks included.
- **SC-007**: Going into a contact and back restores the list's rows, page, sort and
  filters from the URL, refetched, and the main container's scroll offset after the fetch
  resolves, clamped if the list shrank. No view is kept alive between routes.

## Assumptions

- The SPA stays one Vite build embedded in the Go binary; a release lands on main and
  ships in the next version — there is no long-lived redesign branch.
- The Vue port donor moves fast; only leaf SFCs are lifted and the source commit is
  recorded in each.
- Server pagination makes virtualization unnecessary: the list is paged at the server and
  the owner's 1,214 contacts are a few dozen pages.
- Facet counts are not available from the API, so filter badges show no counts.
- No chart library is adopted: the dashboard shows counts and lists, and no time-series
  endpoint exists.
- The interface stays English; i18n is out of scope.
- shadcn-admin is a template with no functional release since v2.2.1 (2025-11); nothing is
  pulled from it after the lift — the primitives have their own upgrade channel through
  the shadcn-vue CLI.

## Status

complete on `spec/010-web-shell`, unmerged: Releases 1, 2, 3 and 4 — the shell and
design system, the contacts list on the table kit with the contact view, the contact
form's states and guards, the dashboard, the sign-in, and the per-screen re-clothing
(PageHeader on every screen, the native controls already swept in stage 4, the error
states already landed with the FR-026 fixes, the axe pass already clean). The frozen
flows (FR-025) are untouched. Ready to merge and tag. The delivery plan was a
sequence of releases, each shippable in a week or less:

| Release | Scope | Exit condition | Est. |
|---|---|---|---|
| 0 (not this spec's) | the FR-026 fixes, each a PR against its domain spec | merged | days |
| 1 | tokens and brand layer; system typeface; primitives and adapters; the native-control sweep (45 raw inputs, selects, textareas and tables in 19 files); sidebar, header, theme, account menu; sonner; alert dialogs; the pre-paint theme; the public pages' brand and font; the lock flows recorded | all 25 authenticated routes render from the new primitives; axe clean on all | 2 wk |
| 2 | the contacts list on the table kit — table and cards, URL state, selection, row actions — and the contact view | SC-007 | 1–1.5 wk |
| 3 | the contact form's states and guards (FR-022, FR-023) | the GEO round-trip in a browser | 3–4 d |
| 4 | optional: the dashboard, sign-in, and one PR of two days or less per re-clothed screen | — | per PR |

Kill criterion: if Release 1 is not tagged within three weeks of ratification, or a later
release slips by more than a week, the rest is cancelled — the adapters stay, undesigned
screens stay on tokens, and this spec's status becomes `partial`, naming what shipped.

## Code Paths

The transfer from spec 008 completed with Release 1: claims moved, never overlapped —
008 keeps the Go side, the build files (`web/vite.config.ts`,
`web/vitest.config.ts`, `web/vite.gitkeep.spec.ts`), the embed directory, the
`.gitkeep` and `web/src/lib/utils.ts` (the `cn` the registry imports; see
References there).

Owned by this spec:

- `web/src/App.vue`
- `web/src/main.ts`
- `web/src/env.d.ts`
- `web/src/style.css`
- `web/src/types/index.ts`
- `web/src/test/setup.ts`
- `web/src/router/`
- `web/src/composables/`
- `web/src/components/layout/`
- `web/src/components/ui/`
- `web/src/utils/cron.ts`
- `web/src/utils/cron.spec.ts`
- `web/src/utils/date.ts`
- `web/src/utils/format.ts`
- `web/src/utils/format.spec.ts`
- `web/src/views/NotFoundView.vue`
- `web/src/stores/sidebarCounts.ts` — FR-009's pending-count store; new with this spec
  (the gate requires every tracked path to have one owner, and the feature specs own
  only their own stores).
- `web/src/views/ForbiddenView.vue` — FR-013's 403 page; new with this spec.
- `web/src/views/ErrorView.vue` — FR-013's general page; new with this spec.
  `web/src/router/chunk.ts` and its spec sit inside `router/`, this spec's directory
  claim.
- `web/src/components/contacts/list-state.ts` — FR-015/FR-016's URL-state kit for
  the contacts list, with its spec: the one pair that serializes and parses the
  list's query, the clamps and the whitelist. The screen it drives
  (`ContactListView.vue`, the table, the cards) stays spec 002's — a restyle
  changes no owner.
- `web/src/components/contacts/list-state.spec.ts`
- `web/src/components/contacts/form-rules.ts` — FR-022's named client-side rules
  for the contact form (email shape, URL shape, one value per row), with its
  spec. `contact-draft.ts` with its spec and `use-form-guard.ts` are FR-023's:
  the sessionStorage draft keyed by contact id, and the route-leave/tab-close
  guard that parks the navigation in a promise. The form itself
  (`ContactForm.vue`) stays spec 002's.
- `web/src/components/contacts/form-rules.spec.ts`
- `web/src/components/contacts/contact-draft.ts`
- `web/src/components/contacts/contact-draft.spec.ts`
- `web/src/components/contacts/use-form-guard.ts`
  `PageHeader.vue` (FR-010's one title row for every screen — title, description,
  actions slot) lives under `components/ui/`, already claimed by directory.

Spec 008 withdrew FR-075 to FR-086 as labelled cross-references — each restated here
(FR-008 to FR-014) or, for the two that were always spec 001's in disguise
(FR-076 and FR-077), dropped in 001's favour. Files the gate does not audit
(`web/index.html`, `package.json`, `eslint.config.js`, the `tsconfig` files, the new
`components.json`, `playwright.config.ts`, `web/e2e/`) are edited under this spec and
listed under References. Domain views stay with their specs: a restyle changes no owner,
and any behaviour change on a screen is an amendment to its domain spec in the same PR.

Layout: the shadcn-vue registry lives in `web/src/components/ui/<name>/` (the CLI's
default alias) under the vendored-code model spec 000 uses for `.specify` — claimed by
directory, never edited upstream in place; the sixteen existing flat files stay beside it
as adapters until retired (the old `Sidebar.vue` and `NavLink.vue` are the first two
retired, by the registry sidebar); kept app components move to `web/src/components/app/`
when they stop being adapters; `cn` lives in `web/src/lib/`.

## References

- `github.com/satnaing/shadcn-admin` — `src/styles/theme.css`, `src/components/layout`,
  `src/components/command-menu.tsx`, `src/components/data-table`, the users and settings
  features as page patterns. MIT.
- `github.com/Whbbit1999/shadcn-vue-admin` — the Vue port the shell SFCs are lifted from.
  MIT. Leaf components only.
- `shadcn-vue` (unovue) — the primitives on Reka UI for Tailwind v4.
- `web/src/style.css` — today's tokens, already the shadcn variable names in hex.
- `internal/web/static/server.css` — the public pages' stylesheet (FR-029).
- `web/src/utils/contact-form.ts` — frozen by FR-025.
- Spec 001 (sign-in and keep-alive), 002 (contacts), 005 (backup), 006 (sync conflicts),
  007 (duplicates and merge), 008 (the shell this spec will take over), 000 (the
  vendored-code ownership model).

## Enforced By

The speckit gate resolves Go test names only, so no vitest or Playwright enforcer cited
here can ever be verified by it — the frontend and docker CI jobs are their witness, and
the E2E job runs the lock flows and the axe scan against the built binary (one worker, no
retries, one shared login, a scratch database, a mock CardDAV provider for the conflict
flow, `make e2e` locally). The unit tests green at every release are the floor, not the
proof — and spec 008's own divergences said the shell had no tests of its own until this
spec's.

- Landed shell tests (vitest, run by the Frontend CI job):
  `web/src/components/layout/AppSidebar.spec.ts` — the sidebar by role with the active item
  announced (one `aria-current="page"`, longest prefix wins), the closed mobile sheet
  unmounted and therefore unreachable, the sheet opening as a dialog and closing on
  navigation, the desktop collapse persisted through the `sidebar_state` cookie, and the
  counts' refresh discipline — path change only, never a query-only change, hidden at
  zero and on failure (FR-008, FR-009).
  `web/src/components/layout/nav.spec.ts` — the route-to-sidebar coverage rule of FR-008
  (all 25 authenticated routes reachable from the sixteen destinations, no destination
  pointing nowhere).
  `web/src/components/layout/AppLayout.spec.ts` — FR-012's title and focus pair, on the
  first render too: an immediate watch that ran into a temporal-dead-zone error used to
  leave the title "ContactsHQ" and focus on `body` for every fresh page load, and only a
  live browser check caught it.
  `web/src/router/guard.spec.ts` — FR-013's 403: a non-administrator entering an admin
  route lands on the forbidden screen inside the layout (amends 008 FR-075); an
  administrator passes; the 404 catch-all renders inside the layout too.
  `web/src/router/chunk.spec.ts` — FR-013's reload-once rule: the chunk-load failure is
  recognised across the browsers' wordings, the first failure reloads, the second shows
  the general page, and a completed navigation re-arms the retry.
- Landed lock flows and the axe scan (Playwright, run by the E2E CI job):
  `web/e2e/auth.spec.ts` — sign-in: a rejected password surfaces the server's own message
  and a accepted one lands on the dashboard; the one login the whole suite shares.
  `web/e2e/locks.spec.ts` — the GEO round-trip (an edit through the form must not wipe the
  GEO property: `fields` is a full replacement), the merge (detect, choose the survivor,
  confirm, one contact remains), and conflict resolution (a pipeline in manual mode
  records the conflict, the per-field screen resolves it, the local edit survives).
  `web/e2e/restore.spec.ts` — replace-restore: the locked dialog refuses Escape mid-restore
  and reports "Done: N imported".
  `web/e2e/axe.spec.ts` — SC-004: no serious or critical axe violation on the 25
  authenticated routes in both themes.
- Landed enforcers, Release 2 (vitest, run by the Frontend CI job):
  `web/src/components/contacts/list-state.spec.ts` — the table kit's contract:
  the URL round-trip for every state, the limit clamp to the page sizes, the
  server's sort whitelist (Phone and Tags rejected), invalid values normalised,
  the repeated-category params and the comma-joined request (FR-015, FR-016).
  `web/src/stores/contacts.spec.ts` — the stale-response discard (FR-017): a
  superseded response — success or failure — never overwrites the current rows.
  `web/src/components/contacts/BulkActionBar.spec.ts` — select-all's stated
  scope (FR-018's label half); the Export cap is exercised by the same
  component's disabled state.
- Landed enforcers, Release 3 (vitest, run by the Frontend CI job):
  `web/src/components/contacts/form-rules.spec.ts` — FR-022's named rules:
  email shape, URL shape, one value per row (the lone blank placeholder row is
  the fresh form, not an error).
  `web/src/components/contacts/contact-draft.spec.ts` — FR-023's draft: the
  round-trip, per-contact keys, and a corrupt payload reading as no draft
  rather than a crash.
  `web/e2e/locks.spec.ts`'s form-guard flow — a malformed email says so on
  blur and the submit is refused; unsaved changes ask before route leave
  (Stay keeps the form, Leave writes the draft); the draft is offered on
  return, restored, and saving it is a real save.
- Planned enforcers: the typed-word confirm's disabled state, Escape and focus
  return; theme persistence; SC-007's scroll-restore pair.
- The two ratchet lints of FR-005, the frozen-script hash of FR-025 and the no-swallowed-
  rejection parse of FR-026, all in CI.
- Request-body assertions for the contact form, merge, conflict and restore flows at the
  axios boundary, so a restyled screen provably sends what the old one sent.

## Known Divergences

- **React was requested; Vue is recommended.** The maintainer's words were "take its css,
  js, layout and everything else". The research found the css to be a token file, the js to
  be demo logic a contacts app deletes, and a faithful Vue port to exist. FR-001 puts the
  choice to the maintainer with both costs; this document is the body for Vue.
- **Twenty screens keep their layouts.** They are re-clothed, not redesigned; a second spec
  would be needed to redesign them. "Templates only" was the first draft's phrase and was
  false: they also gain error states and labelled fields, which is script.
- **The command menu is optional and searches contacts if taken.** shadcn-admin's palette
  only navigates static entries, which in a contacts app duplicates the sidebar; with the
  URL state of FR-016, contact search is one route replacement onto the existing list
  query.
- **Undo for a single delete is off by default.** It is a feature nobody asked for, and it
  creates a state where the interface says "deleted" while the server still holds the
  contact; the semantics in FR-024 are specified so the decision is informed.
- **Select-all is page-scoped, and a 100-row selection cannot be exported.** The bulk
  endpoint caps ids at 500, which a page always fits; the export endpoint takes ids in the
  query string and a hundred overflow the request line (431). The remedy is the endpoint's
  (spec 005 or 008), not this spec's.
- **Filter badges carry no counts.** The facets endpoint returns names only.
- **No visual-regression baselines.** The target is a different application, so there is no
  oracle to diff against; each release gate is a side-by-side review against the
  shadcn-admin demo in light, dark and mobile — for the screens that have an analogue
  there; the others are reviewed against this spec's layout blocks.
- **The bootstrap sign-up form is undecided.** The backlog decided it on 2026-08-11 and
  nothing built it; there is no `/auth/config`. The auth layout must not preclude it, and
  it is not designed here.
- **Sign-in lands on the dashboard**, as today; `/contacts` would serve lookup better, and
  that is a one-line change for the maintainer to make or leave (D8).

## Amendments

| Date | Tag | Change | Issue/PR |
|------|-----|--------|----------|
| 2026-12-09 | unreleased | Initial draft, written spec-first after a two-role research pass (architecture, critic) and before any code. | — |
| 2026-12-09 | unreleased | Two-role review folded in: Decision D1 moved first with symmetric costs; the data-loss fixes severed from this spec and made a precondition; layout blocks for every designed screen with pinned values; the eight diagrams relabelled LOCK or TARGET and corrected against the code (the sign-in landing, the single-string error envelope, the quick-merge confirmation, the conflict load failure); the brand pinned to accessible values with the sidebar tokens set; the navigation restored to all sixteen destinations; the accessibility target corrected to WCAG 2.2 SC 2.5.8; the palette lints made ratchets; the frozen hash limited to wholly frozen files; the release plan cut to week-sized releases with a kill criterion. | — |
| 2026-12-10 | unreleased | Implementation began: Release 1 stages 1–6 landed on `spec/010-web-shell` (tokens and brand, primitives and adapters, the native-control sweep, the shell with focus and title management, the registry sidebar with the collapsed rail pinned at 56px). FR-009's count store became this spec's first Code Paths claim; the Enforced By list now names the three landed shell specs. A live browser check caught the stage-5 immediate watch dying in a temporal dead zone — the title stayed "ContactsHQ" and focus never reached main on a fresh page load; fixed with the titles table moved above the watch and a regression spec (AppLayout.spec.ts). | — |
| 2026-12-10 | unreleased | FR-029 landed: the public pages' brand values and typeface were already the pins, so spec 008 FR-068 and spec 004 FR-033 were amended to name this spec as the authority — no code changed. FR-013 landed: the admin guard shows a 403 screen inside the layout instead of silently redirecting (amends spec 008 FR-075); the 404 catch-all moved into the layout's children; a failed lazy-chunk load after a redeploy reloads once, then shows the general page. `ForbiddenView.vue` and `ErrorView.vue` claimed. | — |
| 2026-12-10 | unreleased | The lock flows and the axe scan landed as the E2E job and `make e2e`: five flows (sign-in, GEO round-trip, merge, conflict resolution, replace-restore) against the built binary with one worker, no retries, one shared login, and a mock CardDAV provider; the axe scan covers all 25 authenticated routes in both themes. Driving it clean fixed what the scan found: the avatar palette and the success token were below 4.5:1, the merge and conflict screens' tinted panels muted their secondary text into failure, and a sweep for unregistered components found five views that had been silently rendering broken custom elements for want of an import — the conflicts status filter, the backup retention field, both pipeline forms' name fields, the Google step's account select and the contact form's email/phone value fields (amended in specs 002, 005 and 006). | — |
| 2026-12-10 | unreleased | The ownership transfer completed: spec 008 withdrew FR-075 to FR-086 as labelled cross-references and the shell paths moved into this spec's Code Paths. Release 1's scope is complete — awaiting merge and tag. | — |
| 2026-12-10 | unreleased | Release 2: the contacts list on the table kit and the contact view. FR-015/FR-016 land as `components/contacts/list-state.ts` (claimed here — the kit; the screen stays 002's) with `view=table\|cards` in the URL amending 002 FR-044; FR-017 lands as the store's request sequence; FR-018 lands as the bulk bar's Export cap; FR-019 lands as the row actions menu and the name-as-link, amending 002 FR-045; FR-020's headers are keyboard-sortable buttons with `aria-sort`; FR-021's skeletons wait 300ms; the contact view re-clothes to the hero + Details/About layout of the diagram with Delete in the overflow menu. | — |
| 2026-12-11 | unreleased | Release 4's per-screen re-clothing closed: FR-010's PageHeader (title, description, actions slot) replaces the 25 hand-rolled h1 rows; the screens were already re-clothed by the native-control sweep (stage 4), the error states (FR-026), and the axe pass — PageHeader is the last structural piece. The frozen flows (FR-025) keep their headers. | — |
| 2026-12-11 | unreleased | Release 4 (dashboard and sign-in): the dashboard takes the diagram's four cards (contacts, duplicates, last backup, sync pipelines) with per-card skeletons, per-card failures dropping the card, and a Refresh that refetches everything; "Recently updated" lists five contacts by `updated_at` as links, and "Needs attention" links duplicates, conflicts, failed sync runs and alarming backups. Every figure comes from an existing endpoint — no new one was introduced. The sign-in card is 360px with the server's message as a role=alert below the button, not a field error. The SC-007 e2e learned `expect.poll`: the scroll restore lands in a rAF after the rows render, and the old assertion could read before the frame. | — |
| 2026-12-10 | unreleased | Release 3: the contact form's states and guards. FR-022 lands as `form-rules.ts` (blur-checked, below the field, `aria-invalid`/`aria-describedby`) and the one-alert server error with focus moved to it — the toast channel is no longer doubled; the form's sections take the diagram's order with a sticky Cancel/Save footer and no danger-coloured control. FR-023 lands as `use-form-guard.ts` (route-leave asks park the navigation in a promise; tab close asks through beforeunload) and `contact-draft.ts` (the sessionStorage draft, keyed by contact id, offered on return). The ConfirmDialog became fully controlled while making the guard work: Reka's `update:open` fires a frame after a dialog closes (the Presence exit), and that ghost answer was cancelling the next dialog's question; only a person's explicit events — Cancel, the action button, Escape — leave it now, and outside clicks are refused because the click that opens a guard dialog lands outside it. | — |
| 2026-12-11 | unreleased | Two routes and one nav entry for spec 011, stage 2: the public `/auth/callback` (the OIDC sign-in callback page, the only public route besides `/login`) and `/settings/sso` under the authenticated layout; the sidebar gains "Single Sign-On" in the Settings group (the destination count 16→17, the sidebar and nav specs updated with it). `web/src/types/index.ts` gains `has_password` on `User` — computed server-side, consumed by the password and SSO settings screens. | — |
