# Feature Specification: Web Application Shell and Design System

Kind: component
Status: draft
Constitution: v1.0.1

<!--
  Spec-first feature: no code exists yet. The gate requires every Code Paths claim to
  match a file even for a draft, so the ownership transfer from spec 008 described under
  Code Paths happens in the first implementation PR, not here. Planned tests are described
  without Test-prefixed names for the same reason.
-->

The maintainer asked for a complete redesign of the web admin UI after
github.com/satnaing/shadcn-admin — "its css, js, layout and everything else". A two-role
research pass read both codebases and found three things that reshape the request. The
current SPA already carries the shadcn token architecture, so the visible difference is
the shell — collapsible sidebar, grouped navigation, real dropdowns and dialogs — not the
stylesheet. shadcn-admin's JavaScript is React demo logic for tasks, apps and chats that a
contacts app deletes on day one; what is portable is its 102-line token file, its
primitives and its layout patterns. And a faithful MIT Vue port of all of that exists, so
the look is reachable without rewriting 62 working components and seven specs' worth of
path claims. This spec adopts the vocabulary in Vue, ships it in phases that each release,
and fixes first the defects that currently lie to the owner or cost data — because no
reskin touches those.

## User Scenarios & Testing *(mandatory)*

### Consumer Story 1 - The owner moves around the app (Priority: P1)

A self-hoster opens the console to do one thing — find a person, check a backup, fix a
sync — and needs to get there and back without thinking. The shell is a persistent,
collapsible sidebar on desktop and a sheet on mobile, a single header carrying global
search-as-command, the theme switch and the account menu, and a main region that receives
focus on every route change.

**Why this priority**: every other screen lives inside the shell; shipping it alone
changes the product's feel more than any single screen.

**Independent Test**: keyboard-only traversal of the sidebar, with the active item
announced, the closed mobile sheet unreachable, and the skip link landing on main.

**Acceptance Scenarios**:

1. **Given** a viewport at least 1024px wide, **When** the owner collapses the sidebar,
   **Then** it stays collapsed across reloads and the main region widens.
2. **Given** a viewport under 1024px, **When** the sidebar is closed, **Then** nothing
   inside it is tabbable and it opens as a sheet from the header.
3. **Given** any authenticated page, **When** the owner presses Cmd/Ctrl+K, **Then** the
   command menu opens over the content, lists navigation (admin entries only for admins),
   theme and sign-out, and filters as the owner types.
4. **Given** a page change, **When** it completes, **Then** focus moves to the main region
   and the document title names the screen.

### Consumer Story 2 - The owner works the contacts list (Priority: P1)

The owner has 1,214 contacts and looks for one person, or cleans up many. The list is a
server-paginated data table (cards as the alternative view) with debounced search, facet
filters, whitelisted sorting, row selection with an honest bulk bar, and a per-row actions
menu. Going into a contact and coming back restores exactly what was on screen.

**Why this priority**: it is the screen the owner lives in.

**Independent Test**: search, filter, sort and page, open a contact, go back — the same
rows, page and scroll position come back, and the URL carries the state.

**Acceptance Scenarios**:

1. **Given** the list, **When** the owner types in search, **Then** the request fires once
   after 300ms of quiet and the page resets to 1.
2. **Given** 1,214 contacts, **When** the owner presses the bulk bar's select-all,
   **Then** the button's label states its true scope — every row on the current page —
   and selects exactly that.
3. **Given** a failed request, **When** the list renders, **Then** it shows an error with a
   retry action, never "No contacts found".
4. **Given** a row, **When** the owner focuses it and presses Enter, **Then** the contact
   opens; pressing the menu key opens the row actions.

### Consumer Story 3 - The owner creates or edits a contact (Priority: P1)

The form is the most dangerous screen in the product: `fields` is a full replacement of
the properties it covers, so a form that submits a partial object clears what it omitted.
The redesigned form keeps the one payload builder as the only way to submit, refuses to
render an editable form when the load failed, and warns before leaving with unsaved
changes.

**Why this priority**: this is where the redesign could silently lose data.

**Independent Test**: an untouched GEO round-trips through a mounted form; a failed load
shows an error state with no Update button.

**Acceptance Scenarios**:

1. **Given** an existing contact, **When** the edit form loads, **Then** every managed
   property the form does not show is carried through unchanged on save.
2. **Given** the load failed, **When** the screen renders, **Then** it shows the error with
   a retry action and no editable fields.
3. **Given** unsaved changes, **When** the owner navigates away or closes the tab,
   **Then** the app asks before discarding.
4. **Given** a failed save, **When** the form renders, **Then** the error is near the
   field that caused it or in an alert at the top, the input is kept, and focus moves to
   the first invalid field.

### Consumer Story 4 - The owner reads the dashboard and settings (Priority: P2)

The dashboard shows real numbers — contacts, duplicates, last backup, sync state — and
settings is a section with its own secondary navigation (profile, password, app passwords,
devices, Google).

**Independent Test**: every dashboard figure equals the API's answer; nothing is a literal.

**Acceptance Scenarios**:

1. **Given** the dashboard, **When** a count request fails, **Then** that card shows an
   error, not a number.
2. **Given** settings, **When** the owner switches sub-pages, **Then** the secondary
   navigation highlights the current one and deep links work.

### Consumer Story 5 - The owner signs in (Priority: P2)

A focused auth layout with email and password, visible labels, an error under the form,
and the access-token keep-alive that spec 001 already requires.

**Acceptance Scenarios**:

1. **Given** wrong credentials, **When** the owner submits, **Then** the error appears
   under the form, the password field keeps its label, and focus lands on the alert.
2. **Given** a 429 from the login limiter, **Then** the server's text is shown as-is.

### Consumer Story 6 - The rest of the console (Priority: P3)

Duplicates and merge, sync and conflicts, backup, pipelines, credentials, import/export,
admin and devices are restyled by substitution — templates only — with their logic frozen
(see FR-012).

### Edge Cases

- **Token collision.** ContactsHQ's `--accent` is the indigo brand colour (84 uses across
  31 files); in shadcn it is the grey hover surface. Pasting the theme in turns every link
  and active nav item grey-on-grey. A brand token is introduced before the theme swaps.
- **A failed request looks like an empty list** on six screens today. Every list gains an
  explicit error state.
- **"Select all 1,214"** today selects one page. The label states its scope until the bulk
  API can take more ids than its cap allows.
- **A closed mobile sidebar stays tabbable** today. It is inert when closed.
- **The restore modal closes mid-restore** today on Escape or backdrop click. While a
  restore runs the modal cannot be dismissed.
- **The light-theme flash** on load: the theme is read before first paint.
- **Danger styled as primary**: filled red buttons sit next to the primary action. Danger
  is a distinct variant, separated, and initial focus in a destructive dialog lands on
  Cancel.

## Requirements *(mandatory)*

### Functional Requirements

#### The decision

- **FR-001**: The SPA stays Vue 3. A migration to React is rejected: it rewrites 62 SFCs
  (7,277 lines) plus router, stores and composables (481), loses 39 of 155 tests, grows
  runtime dependencies from 5 to 42, and forces a big-bang because 78 `web/src` path claims
  across seven specs name `.vue` files. Estimated 15–19 engineer-weeks to parity with
  nothing releasable before week 12, against 11–14 weeks for this plan with the first
  release in week 3. The only argument for React is the maintainer's own preference; the
  spec records the choice so it is made once, deliberately.
- **FR-002**: The visual vocabulary is shadcn-admin's: its `theme.css` is copied verbatim
  (102 lines of oklch tokens, light and dark), its primitives come from shadcn-vue
  (`new-york`, on Reka UI), and its layout patterns are lifted from the MIT Vue port
  `Whbbit1999/shadcn-vue-admin` (v3.2.0 at the time of writing — leaf SFCs only, the source
  commit recorded in each lifted file, never its build or plugins). shadcn-admin's demo
  features are not ported.

#### Design system

- **FR-003**: Two token files, in this order. `theme.css` carries shadcn-admin's tokens
  unchanged; a brand layer defines `--brand` (the existing indigo) and maps it to
  `--primary`, so links, active navigation and the progress bar read as brand rather than
  as hover-grey. `--success`, `--warning` and `--info` are added as semantic tokens;
  components never carry raw palette utilities.
- **FR-004**: The sixteen `App*` primitives are re-implemented on shadcn-vue with the same
  names and props, so every screen picks up the new look with zero edits in the first
  release and per-screen work becomes polish rather than migration. `useToast()` wraps
  vue-sonner and keeps its 39 call sites; `ConfirmDialog` keeps `requireText` and its 35.
- **FR-005**: A repository test fails the build on any raw Tailwind palette utility
  (`bg-slate-…`, `text-red-…` and the like) in `web/src` outside the token and primitive
  layers, and on any import of a palette colour by hex.
- **FR-006**: Typography loads no third-party font: Inter is self-hosted or replaced by
  the system stack, so a self-hosted contacts app makes no request to a font CDN and the
  theme does not flash on load.

#### Shell

- **FR-007**: The sidebar is persistent and collapsible at 1024px and above and a sheet
  below that; navigation items are links with both an icon and a text label; the current
  route is marked with `aria-current="page"`; a closed sheet is `inert`. Groups: Contacts
  (list, duplicates, import, export), Sync (pipelines, conflicts), Backup, Settings
  (profile, password, app passwords, devices, Google), and Admin for administrators only.
- **FR-008**: The header is rendered once in the application layout — today it is copied
  into six screens — and carries the sidebar toggle, the command-menu trigger, the theme
  switch and the account dropdown. The theme is light, dark or system, persisted, read
  before first paint, and never toggled by a page.
- **FR-009**: A skip link is the first tabbable element and lands on the main region; on
  every route change focus moves to main and the document title names the screen.
- **FR-010**: The command menu opens on Cmd/Ctrl+K, offers navigation (admin entries only
  for administrators), theme switching and sign-out, filters as the owner types, and
  closes on Escape returning focus to the trigger. It does not search contacts in v1.
- **FR-011**: Sign-out asks for confirmation; the account dropdown shows the signed-in
  email and role. An expired session follows spec 001's keep-alive (cross-reference, not
  restated here).
- **FR-012**: A route progress bar (already shipped) stays; page transitions do not
  animate content beyond the progress bar, and `prefers-reduced-motion` disables every
  remaining transition.

#### Data table contract

- **FR-013**: List screens that read from a paginated endpoint use one table kit with
  server-side pagination, sorting and filtering: the page size, the whitelisted sort
  columns, and the filters are the server's, not the client's. Contacts: page size per the
  current pagination (server caps `limit` at 200), sorts `name | email | org | created_at
  | updated_at`, filters category, org, has-email, has-phone. Phone and tags are not
  server-sortable and carry no sort control.
- **FR-014**: Table state lives in the URL — query, page, sort, filters, view — so going
  into a row and coming back restores the same rows, and a link to a filtered list works.
- **FR-015**: Row selection raises a bulk bar whose select-all label states its true scope
  (every row on the current page) and selects exactly that. Selecting every match across
  pages requires a bulk API that accepts more ids than its current cap; until then the
  control does not offer it.
- **FR-016**: Each row has an actions menu — view, edit, download vCard, QR code, delete —
  reachable by keyboard. (This changes spec 002's screen description and amends it in the
  same PR.)
- **FR-017**: Headers are keyboard-sortable buttons with `aria-sort`; rows are focusable
  and open on Enter; the table exposes a table alternative to the card view, never
  replacing it.

#### State, forms and destructive actions

- **FR-018**: Every list screen distinguishes loading (skeleton rows or cards after
  300ms), empty ("No contacts yet" with the action that creates one), filtered-empty ("No
  contacts match your filters" with a clear-filters action) and error (what failed and a
  retry). A failed request never renders as an empty list.
- **FR-019**: Forms have a visible label per field, validate on blur, show the error below
  the field with `aria-invalid` and `aria-describedby`, keep the input on failure, move
  focus to the first invalid field on submit, and announce errors through a live region.
- **FR-020**: An edit form never renders when its load failed — the screen shows the error
  and a retry, with no Update button — because submitting a blank form wipes the contact's
  managed properties. An edit form with unsaved changes asks before route leave and before
  tab close.
- **FR-021**: The contact form's payload is built by `utils/contact-form.ts` and nothing
  else; a schema-driven form library must not be introduced on this form, because a schema
  written from visible inputs would drop `geo` and clear GEO on every edit.
- **FR-022**: Destructive actions use a distinct danger variant, are visually separated
  from the primary action, and are confirmed in a dialog whose initial focus is Cancel;
  replace-restore and delete-all keep the typed-word gate.
- **FR-023**: Deleting one contact is undoable for a few seconds: the request is deferred
  while a toast with an Undo action shows; dismissing the toast or letting it expire
  sends the request. Bulk delete keeps its confirm dialog and is not undoable.
- **FR-024**: A running operation that must not be interrupted — a restore, an import —
  locks its dialog against Escape and backdrop click until it finishes, and shows the
  result counts or an inline error that stays mounted.

#### Frozen flows

- **FR-025**: These keep their logic byte-identical and receive template token
  substitution only: the merge flow (`ContactMergeView` and its three Merge components),
  quick-merge in `DuplicatesView`, `SyncConflictDetailView` including its whole-card
  wildcard buttons, the restore modal in `BackupView`, `utils/contact-form.ts`, and
  `api/client.ts`. A CI check compares each frozen file's script block against the
  committed hash and fails on any difference. Logic changes to these ship in their own
  PRs, with their domain spec amended.

#### Fixes before the restyle

- **FR-026**: These defects are behaviour bugs, not design: they ship first, with no
  visual change, each amending its domain spec. (a) a failed contact load shows a blank
  edit form whose Update wipes managed properties; (b) a failed request renders as an
  empty state on contacts, backups, duplicates and conflicts; (c) import reports a clean
  run that partly failed; (d) create-contact, save-backup-settings and conflict-load fail
  silently; (e) the restore modal can be closed mid-restore; (f) select-all's label
  overstates its scope; (g) going back from a contact loses search and page.

#### Accessibility

- **FR-027**: The console meets WCAG 2.1 AA: text contrast at least 4.5:1 in both themes
  (today's accent links sit at 4.47:1, the bulk bar at 3.97:1, danger buttons at 3.76:1);
  a visible focus ring on every interactive element; icon-only buttons carry an
  accessible name; no interactive element nests another; touch targets are at least 44px;
  toasts are announced through `aria-live="polite"` and never take focus.

### Sequence diagrams

The flows below are behaviour locks: the redesign must preserve them, and the smoke tests
under Enforced By are written from them against the current app before any restyle.

#### Sign-in and keep-alive (spec 001 FR-051/052)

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
        B-->>A: access + refresh tokens
        A-->>S: tokens
        S->>S: persist both
        S->>A: GET /users/me
        A-->>S: user
        S-->>L: authenticated
        L->>L: route to the redirect target
    else 401 or 429
        B-->>A: error body
        A-->>S: reject
        S-->>L: error
        L->>L: alert under the form, focus the alert, keep the email
    end
```

Any later request that receives 401 takes the refresh detour spec 001 owns: with no
refresh token the store clears the session and redirects to the login route; otherwise one
single-flight `POST /auth/refresh` runs and the queued requests replay, and a failed
refresh clears the session and redirects. On that last path the page unloads, so unsaved
form input is lost — the unsaved-changes guard of FR-020 cannot help there and says so.

#### Contacts list (spec 002 FR-044 to FR-055)

```mermaid
sequenceDiagram
    actor O as Owner
    participant V as Contacts list
    participant ST as Contacts store
    participant A as API client
    participant B as Server
    O->>V: open /contacts
    V->>ST: fetch(params from URL)
    par
        ST->>A: GET /contacts?q&limit&offset&sort&filters
        A->>B: GET /contacts
    and
        V->>A: GET /contacts/facets
        A->>B: GET /contacts/facets
    end
    V->>V: skeleton rows after 300ms
    B-->>A: page + total
    B-->>A: categories, orgs
    A-->>ST: contacts, total
    A-->>V: facets
    alt total > 0
        V->>V: render table or cards, pagination
    else no filters
        V->>V: empty state with the create action
    else filters active
        V->>V: filtered-empty state with clear-filters
    end
    O->>V: type in search
    V->>V: debounce 300ms
    V->>V: page := 1, write URL
    V->>ST: fetch(new params)
    O->>V: check rows
    V->>V: bulk bar: N selected, select-all states its page scope
    O->>V: bulk delete, confirm
    V->>A: POST /contacts/bulk-delete {ids}
    A-->>V: deleted count
    V->>ST: refetch
```

A failed `GET /contacts` renders the error state with a retry action; the facets failing
only disables the filter controls.

#### Contact create and edit (spec 002 FR-047/048)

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
        F->>F: formFromContact, keep unshown managed values
        O->>F: edit, save
        F->>P: toFieldsPayload(form)
        P-->>F: fields object, complete
        F->>A: PUT /contacts/:id {fields}
        A-->>F: 200 updated contact
        F->>F: success toast, route to the contact
    else load failed
        A-->>F: error
        F->>F: error state with retry, no editable fields
    else save failed
        A-->>F: 400 with field errors
        F->>F: errors under fields, keep input, focus first invalid
    end
    O->>F: navigate away with unsaved changes
    F->>O: confirm discard
```

The payload builder and its fourteen tests remain the only way a form submits. A calendar
control yields a date string, never a JavaScript Date.

#### Duplicate merge (spec 007 FR-050 to FR-061)

```mermaid
sequenceDiagram
    actor O as Owner
    participant D as Duplicates list
    participant M as Merge view
    participant A as API client
    participant B as Server
    O->>D: open /contacts/duplicates
    D->>A: GET /contacts/duplicates
    A-->>D: pairs with keep flags
    alt quick merge allowed
        O->>D: press quick merge
        D->>A: POST /contacts/merge {pair, resolution: {}}
        A-->>D: merged
        D->>A: GET /contacts/duplicates
    else advanced
        O->>D: open the pair
        M->>A: GET /contacts/duplicates/:id
        alt 200
            A-->>M: both contacts
            M->>M: build the model locally, survivor default
            O->>M: pick the survivor and fields
            M->>M: preview and discarded values computed locally
            O->>M: confirm
            M->>A: POST /contacts/merge {selection}
            A-->>M: merged
            M->>M: toast, route back
        else 404 or 403
            M->>M: "this pair no longer exists"
        else other error
            M->>M: "could not load" with retry
        end
    end
```

A failed merge keeps the view mounted with the selection intact.

#### Sync-conflict resolution (spec 006 FR-084 to FR-086)

```mermaid
sequenceDiagram
    actor O as Owner
    participant C as Conflict detail
    participant U as parseFieldDiffs
    participant A as API client
    participant B as Server
    O->>C: open /sync/conflicts/:id
    C->>A: GET /sync/conflicts/:id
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
        C->>C: toast, route to the list
    else error
        C->>C: inline error, selection kept
    end
```

#### Backup create and restore (spec 005 FR-044 to FR-056)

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
    A-->>V: runs, settings, health
    V->>V: health line from the three answers
    O->>V: create backup
    V->>V: creating state
    V->>A: POST /backup/create
    A-->>V: run with size
    V->>V: toast with the size, refetch list
    O->>V: restore, pick mode
    alt mode replace
        V->>V: require typing "replace"
    end
    O->>V: confirm
    V->>A: POST /backup/restore/:id?mode
    V->>V: restoring: dialog locked against Escape and backdrop
    A-->>V: result counts
    V->>V: counts shown, dialog dismissable again
```

#### Delete one contact with undo (FR-023)

```mermaid
sequenceDiagram
    actor O as Owner
    participant R as Row actions
    participant T as Toast
    participant A as API client
    O->>R: delete
    R->>T: show "Contact deleted" with Undo, start a timer
    alt Undo pressed or timer running
        T->>R: cancel the deferred request, restore the row
    else timer expired or toast dismissed
        T->>A: DELETE /contacts/:id
        A-->>T: done
        T->>T: refetch on failure, report the error
    end
```

#### Command menu (FR-010)

```mermaid
sequenceDiagram
    actor O as Owner
    participant H as Header
    participant K as Command menu
    participant R as Router
    O->>H: Cmd/Ctrl+K
    H->>K: open, focus the search input
    K->>K: groups: navigation (role-filtered), theme, sign-out
    O->>K: type
    K->>K: filter items
    alt navigation item
        K->>R: push the route
    else theme
        K->>K: set and persist the theme
    else sign-out
        K->>K: confirm dialog
    end
    O->>K: Escape
    K->>H: close, return focus to the trigger
```

### Screen inventory

- **FR-028**: The shell and these five screens are designed in this spec: contacts list,
  contact view, contact create/edit, dashboard, sign-in. The remaining screens are
  restyled by template substitution against this checklist: primitives in place of
  `App*` where an adapter does not already cover them; the three list states of FR-018;
  danger variant on every destructive action; labels and errors per FR-019; the settings
  screens gain the secondary navigation of Story 4; errors (403, 404, general) follow the
  shell's error pages. The frozen flows of FR-025 are touched only where a token name
  changes.

| Screen | Pattern from shadcn-admin | What changes |
|---|---|---|
| Shell | sidebar, header, command menu, theme switch, profile dropdown, sign-out confirm | new |
| Contacts list | data-table page (row actions, bulk bar, primary buttons) | table kit, URL state, honest select-all, list states |
| Contact view | detail page in the main region | primitives, actions menu |
| Contact create/edit | form dialog pattern adapted to a page | labels and errors, load-failed guard, unsaved guard |
| Dashboard | overview cards | real numbers, per-card error state |
| Sign-in | auth layout, sign-in form | labels, error under the form |
| Settings ×5 | settings section with sidebar-nav | secondary navigation, forms |
| Duplicates, merge, conflicts, restore | existing screens | tokens only — frozen |
| Pipelines, credentials, import/export, admin, devices | existing screens | substitution checklist |

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Every screen renders from one design system: zero imports of the retired
  `App*` adapters and zero raw palette utilities in feature code when the last phase
  closes.
- **SC-002**: The seven smoke flows pass against the built binary before the first restyle
  and after every phase, unchanged.
- **SC-003**: All 155 existing unit tests pass at every phase; the 37 component tests are
  adapted, never deleted.
- **SC-004**: An axe scan in a real browser reports no serious or critical violation on the
  shell and the five designed screens, in both themes.
- **SC-005**: Each phase releases on its own: after the first release every screen already
  wears the new primitives; after the second the shell is the new one.
- **SC-006**: Text contrast is at least 4.5:1 on every text token pair in both themes.
- **SC-007**: Going into a contact and back restores the list's rows, page and scroll
  position.

## Assumptions

- The SPA stays one Vite build embedded in the Go binary; a phase lands on main and ships
  in the next release — there is no long-lived redesign branch.
- The Vue port donor moves fast (it already sits on newer Vite, vue-router and TypeScript
  than this project); only leaf SFCs are lifted and the source commit is recorded in each.
- Server caps make virtualization unnecessary: the list is paginated at the server, which
  refuses a page size above 200. The owner's 1,214 contacts are a few dozen pages.
- Facet counts are not available from the API (it returns names without counts), so filter
  badges show no counts; adding them is an API change outside this spec.
- No chart library is adopted: the dashboard shows counts, and no time-series endpoint
  exists.
- TanStack Query is not adopted; the existing stores and axios client stay.
- shadcn-admin is a template, not a starter, and has had no functional release since
  v2.2.1 (2025-11); nothing is "pulled from upstream" after the lift — the primitives have
  their own upgrade channel through the shadcn-vue CLI.

## Status

draft. Nothing is implemented. The delivery plan, each phase releasing on its own:

| Phase | Scope | Exit condition | Est. |
|---|---|---|---|
| 0 | Guardrails: the seven smoke flows written against the current app; axe wiring; the brand token pre-migration; the FR-026 bug fixes | flows green on today's app; bugs shipped with their spec amendments | 1.5–2 wk |
| 1 | Design system: tokens, primitives, the sixteen adapters, vue-sonner, typed-word confirm, the palette lint | every screen wears the new primitives with no view edited — release | 1 wk |
| 2 | Shell: sidebar, header, command menu, theme switch, sign-out confirm, skip link, focus management | shell tests green — release | 2 wk |
| 3 | Table kit: server pagination, sorting, filters, row selection, bulk bar, URL state | the contacts list runs on it | 1.5 wk |
| 4 | Screens by priority: contacts list; contact view and form; duplicates and merge; conflicts and sync; backup; pipelines and credentials; settings, admin, import/export, dashboard | each screen ships alone | 5–7 wk |
| 5 | Close: delete the adapters, promote this spec to shipped, sweep the seven specs' citations | zero `App*` imports remain | 1 wk |

Decisions the maintainer ratifies before Phase 0: the brand colour (keep indigo as the
brand token, or go monochrome like shadcn-admin — this spec defaults to keeping indigo);
row actions and the sign-out confirmation (default: both); Inter self-hosted versus the
system stack (default: self-hosted).

## Code Paths

None claimed yet. The first implementation PR transfers ownership by moving claims, not
by adding overlapping ones: this spec takes spec 008's in-app shell claims — the
application entry, the style sheet, the router, the composables, `components/layout`,
`components/ui`, the cron, date and format utilities, and the not-found view — and spec
008 withdraws its shell requirements as labelled cross-references while keeping the Go
side, the build files, the embed directory and the `.gitkeep`. Domain views stay with
their specs: a restyle changes no owner, and any behaviour change on a screen is an
amendment to its domain spec in the same PR. Until that PR, no path in the tree is owned
by this spec.

## References

- `github.com/satnaing/shadcn-admin` — the visual vocabulary: `src/styles/theme.css`,
  `src/components/layout`, `src/components/command-menu.tsx`, `src/components/data-table`,
  the users and settings features as page patterns. MIT.
- `github.com/Whbbit1999/shadcn-vue-admin` — the Vue port the shell SFCs are lifted from.
  MIT. Leaf components only.
- `shadcn-vue` (unovue) — the primitives on Reka UI for Tailwind v4.
- `web/src/style.css` — today's tokens, already the shadcn variable names in hex.
- `web/src/utils/contact-form.ts`, `web/src/api/client.ts` — frozen by FR-025.
- Spec 001 (sign-in and keep-alive), 002 (contacts), 005 (backup), 006 (sync conflicts),
  007 (duplicates and merge), 008 (the shell this spec will take over).

## Enforced By

Nothing yet; every enforcer below is planned and is cited by name in the phase that lands
it. The existing 155 unit tests stay green at every phase and are the floor, not the
proof: 116 are framework-free, 37 mount components, and spec 008's own divergences say
the shell has no tests.

- Seven Playwright smoke flows — sign-in, contacts list with back-restoration, contact
  edit with an untouched GEO round-trip, merge, conflict resolution, replace-restore,
  delete with undo — written against the current app in Phase 0 and run against the built
  binary inside the docker CI job, which already boots the image and registers a user.
- An axe scan in a real browser through the same Playwright run, on the shell and the five
  designed screens, both themes.
- Shell tests: the sidebar by role with the active item announced and the closed sheet
  unreachable; the command menu's filtering and role gating; the typed-word confirm
  dialog's disabled state, Escape and focus return; theme persistence; the table kit's
  contract (server page clamp, URL state, select-all scope).
- The palette lint of FR-005 and the frozen-script hash check of FR-025, both in CI.
- The request-body assertions for the five risky flows at the axios boundary, so a
  restyled form provably sends what the old one sent.

## Known Divergences

- **React was requested; Vue is specified.** The maintainer's words were "take its css,
  js, layout and everything else". The research found the css to be 102 lines, the js to
  be demo logic a contacts app deletes, and a faithful Vue port to exist; the rewrite
  would cost four to five more engineer-weeks to reach the same pixels and retype every
  screen's behaviour. If the maintainer still chooses React, FR-001 is the line to amend
  and the phasing collapses into one big-bang branch.
- **The command menu does not search contacts.** shadcn-admin's searches nothing either —
  it navigates static entries. Contact search from the palette is a new flow and a new
  endpoint's worth of thought; it is left out of v1 rather than half-built.
- **Select-all is page-scoped.** The bulk-delete endpoint caps the ids it accepts, so
  "select all 1,214" cannot be honoured honestly today; the control says what it does.
- **Filter badges carry no counts.** The facets endpoint returns names only.
- **No visual-regression baselines.** The target is a different application, so there is
  no oracle to diff against; each phase gate is a side-by-side review against the
  shadcn-admin demo in light, dark and mobile.
- **Frozen screens wear the new tokens but not the new patterns.** The merge and conflict
  screens keep their hand-built layouts because their logic is spec-protected and their
  tests are the only witnesses to decisions recorded in comments.
- **Inter is loaded from Google Fonts today**; FR-006 replaces that, and the choice between
  self-hosting and the system stack is the maintainer's.

## Amendments

| Date | Tag | Change | Issue/PR |
|------|-----|--------|----------|
| 2026-12-09 | unreleased | Initial draft, written spec-first after a two-role research pass (architecture, critic) and before any code. | — |
