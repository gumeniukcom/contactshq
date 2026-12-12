# Feature Specification: Spec Kit Adoption

Kind: meta
Status: shipped
Constitution: v1.0.0

Written against the tree at `23a167c` (`v0.4.0`) and amended as the adoption landed, which it now
has: every requirement below cites a file that can be read today. `## Status` lists what shipped
and in which commit, `## Known Divergences` states what the tree still cannot check about itself,
and `tasks.md` beside this file records the order it was built in. This is the only spec in the
tree that carries a `tasks.md`.

## User Scenarios & Testing *(mandatory)*

The "users" of this feature are the maintainer and the AI agents working in this repository.
There is no runtime behaviour and no end-user surface.

### User Story 1 - Find the spec that owns the file I am about to change (Priority: P1)

A contributor (human or agent) opens `internal/service/backup.go` and needs to know which
specification states the intended behaviour, so the change is checked against a written
intent rather than against whatever the code happens to do.

**Why this priority**: This is the entire reason the tree exists. Without a path→spec lookup
the specs are prose that nobody consults, and the second the code moves they are wrong. Every
other story in this feature exists to keep this one true.

**Independent Test**: With only `specs/` present and no lint package, ask "who owns
`internal/service/backup.go`?" and answer it by reading exactly one `## Code Paths` section.

**Acceptance Scenarios**:

1. **Given** any tracked file in the repository, **When** a contributor searches the
   `## Code Paths` sections of `specs/*/spec.md`, **Then** exactly one spec claims it, or
   `specs/UNCLAIMED.md` lists it with a written reason.
2. **Given** a file inside one of the dense trees (`internal/handler`, `internal/service`,
   `internal/repository`, `internal/domain`, `web/src`), **When** the contributor looks it up,
   **Then** it is claimed by an explicit file entry, never by a bare directory claim on the
   tree — those trees hold 19, 35, 36, 17 and 106 entries respectively and serve several
   domains each (verified by `ls` / `find`).
3. **Given** a file whose behaviour spans two domains, **When** ownership is assigned,
   **Then** the file is split so each part has a single owner (see FR-018..FR-020), rather
   than being claimed twice.

---

### User Story 2 - The map fails the build when it stops being true (Priority: P1)

A contributor adds `internal/service/webhook.go` and forgets to claim it. CI fails with a
message naming the unowned path and the two ways to resolve it.

**Why this priority**: A documentation map with no enforcement decays within weeks. The
enforcement is what separates this from the `docs/` directory the project already has. It is
P1 alongside Story 1 because Story 1 without Story 2 is a one-off snapshot.

**Independent Test**: Add an empty `.go` file in a claimed tree, run the lint target, observe
a non-zero exit naming the file. Delete it, observe a pass.

**Acceptance Scenarios**:

1. **Given** a tracked path claimed by no spec and absent from `specs/UNCLAIMED.md`,
   **When** the ownership check runs, **Then** it fails and names the path.
2. **Given** a path claimed by two specs, **When** the check runs, **Then** it fails and
   names both claimants.
3. **Given** a spec with `Status: draft`, **When** the check runs, **Then** content
   assertions against that spec are skipped, so a half-written spec never reddens the build.
4. **Given** a path listed in `specs/UNCLAIMED.md` with a reason, **When** the check runs,
   **Then** it passes — the deferral is recorded, not hidden.
5. **Given** a `## Code Paths` claim naming a path that no longer exists, **When** the check
   runs, **Then** it fails, naming the claim and the two ways to resolve it: correct the claim,
   or restore the file (FR-026).

---

### User Story 3 - Run a `/speckit-*` command against the spec I mean (Priority: P2)

A contributor runs `/speckit-plan` and it operates on the spec they intended, not on whatever
spec the last session happened to touch.

**Why this priority**: A real footgun, but it costs a wasted command rather than a wrong
merge. Below the two integrity stories.

**Independent Test**: Point the session at spec A, run a planning command, confirm the output
lands in spec A's directory; repoint to B and repeat.

**Acceptance Scenarios**:

1. **Given** a fresh clone or a new machine, **When** a contributor runs `/speckit-plan`
   without first selecting a spec, **Then** the session-state file is absent or stale and the
   selection step (`make specs-use`) is the documented prerequisite.
2. **Given** `make specs-use <slug>` has been run, **When** any of `/speckit-plan`,
   `/speckit-tasks`, `/speckit-analyze`, `/speckit-checklist`, `/speckit-implement` runs,
   **Then** it acts on that spec.
3. **Given** two machines sharing the repository, **When** each selects a different spec,
   **Then** neither overwrites the other's selection in version control — the state file is
   per-machine and untracked (`.gitignore:68` ignores `.specify/feature.json`).

---

### User Story 4 - Know which document owns a statement (Priority: P2)

A contributor has a fact to record — a new env var, a breaking change, a rule about
migrations — and needs to know where it goes, without duplicating it in four places that
then drift.

**Why this priority**: The repository already carries six documentation surfaces
(`AGENTS.md`, `README.md`, `CHANGELOG.md`, `docs/sync.md`, `docs/reverse-proxy.md`, and now
`specs/`). Adding a seventh without an ownership rule makes the drift worse, not better.

**Independent Test**: Take three recent facts from `CHANGELOG.md` v0.4.0 and place each
using the table in FR-002 alone.

**Acceptance Scenarios**:

1. **Given** the document-ownership table, **When** a contributor has a fact to record,
   **Then** the table names exactly one primary home for it.
2. **Given** a fact that legitimately appears in two documents, **When** it changes,
   **Then** the table names which copy is authoritative.

---

### User Story 5 - Add a new spec without colliding with a parallel branch (Priority: P3)

Two branches each add a spec. Neither silently reuses the other's number.

**Why this priority**: Low frequency, cheap to fix at rebase time, but the failure mode
(two different `009-` directories merged into one tree) is confusing enough to be worth a
written rule. The project has been bitten by exactly this shape of problem before, with
migration numbers (`AGENTS.md`, "Numbers are assigned at merge time, not planning time").

**Independent Test**: Create a spec on a branch, create another on a second branch, rebase
the second, confirm the rule produces distinct numbers.

**Acceptance Scenarios**:

1. **Given** the highest existing spec number is N, **When** a new spec is created,
   **Then** it takes N+1.
2. **Given** a spec has been merged, **When** anything about it changes, **Then** its number
   never changes — it is a permanent identifier.
3. **Given** a branch's spec number collides on rebase, **When** the branch is rebased,
   **Then** the branch's spec is renumbered, not the merged one.

---

### User Story 6 - Amend a template without forking upstream (Priority: P3)

The project needs a `## Code Paths` section that upstream Spec Kit does not have. A future
`specify` upgrade must not silently discard it.

**Why this priority**: Only bites at upgrade time, and the damage is recoverable from git
history. But an amendment placed in the upstream-owned file is guaranteed to be lost.

**Independent Test**: Place an amended template in the overrides directory, confirm the
resolver prefers it over the upstream copy.

**Acceptance Scenarios**:

1. **Given** an amended template exists in the overrides directory, **When** a `/speckit-*`
   command resolves a template, **Then** the override is used — `resolve_template()` checks
   `$repo_root/.specify/templates/overrides/<name>.md` first and returns on a hit
   (`.specify/scripts/bash/common.sh:406-413`).
2. **Given** the upstream toolkit is re-run or upgraded, **When** it rewrites its own
   template files, **Then** the overrides directory is untouched.

---

### Edge Cases

- **What happens when a tracked path is claimed by no spec?** The ownership check must fail
  and name exactly two remedies: claim it, or record it in `specs/UNCLAIMED.md` with a reason
  (FR-010). Silence is not an option, because a silently unowned path is indistinguishable
  from a deliberate deferral.
- **What happens when a path is claimed by two specs?** It fails and names both claimants
  (FR-008). It is never resolved by preferring the lower spec number — two claims mean the
  boundary itself is wrong.
- **What happens when a spec is still being written?** `draft` waives content assertions but
  **not** ownership assertions (FR-013): a draft spec still claims paths, or the map has holes
  exactly where work is happening.
- **What happens to a path that is generated, vendored or ignored?** `internal/web/static/spa`
  is produced by the frontend build and `.specify/feature.json` is per-machine and untracked;
  neither is a source of intent, so the check operates on tracked paths only.
- **What happens when a spec is deleted?** Its claims vanish with it and every path it owned
  becomes unowned, which the check reports on the next run. That is the intended behaviour: a
  removed spec must not leave its map entries behind.
- **What happens when a spec claims a path that does not exist?** The ownership check fails and
  names the claim (FR-026). A claim is added in the same change that adds the file, never ahead
  of it: written blind, it adopts whatever later appears at that path, and it is how a deleted
  file keeps a spec asserting that it exists.

## Requirements *(mandatory)*

### Functional Requirements

> **Traceability note.** Each parenthetical names the artefact the requirement lives in, and
> every one of them is committed (see `## Status`). FR-018..FR-023 constrain files that were
> already committed at `23a167c` and cite them with line numbers. FR-024..FR-025 are coverage
> requirements on the rest of the tree. While the adoption was in progress these parentheticals
> carried `[present, uncommitted]` and `[not built]` markers; they were removed once none was
> true.

**The tree and its meaning**

- **FR-001**: The repository MUST carry a `specs/` directory whose purpose, artefact
  vocabulary and gates are stated in `specs/README.md`, so a newcomer can understand the tree
  without reading the tooling. (`specs/README.md`)

- **FR-002**: `specs/README.md` MUST carry a document-ownership table assigning exactly one
  primary home to each kind of statement. The constitution already carries the authoritative
  copy of this table (`.specify/memory/constitution.md`, "Where a fact lives"); `specs/README.md`
  points at it rather than restating it. The eleven surfaces and their roles:

  | Document | Owns | Verified |
  |---|---|---|
  | `.specify/memory/constitution.md` | Non-negotiable engineering rules that outrank any single spec | exists; seven principles, "Where a fact lives", "Language", "Governance" |
  | `specs/NNN-*/spec.md` | What one domain does and why, plus its `## Code Paths` ownership claim | exists; `000`–`011` |
  | `README.md` | The front door an operator lands on: install in three commands, the feature tour, screenshots, links into `docs/` | exists; `## Getting started`, `## Documentation`, `## Development` |
  | `docs/*.md` | Deep operational explanation of one subsystem | exists; `docs/sync.md`, `docs/reverse-proxy.md`, the nine pages of the v0.7.0-era restructure, and the four pages of the 2026-12-12 agent-fit pass (authentication, errors, glossary, license) with an index |
  | the docs site (`docs/.vitepress/`, `docs/package.json`, `.github/workflows/docs.yml`) | The published rendering of `docs/*.md` — the same pages with navigation, local search and dark mode, deployed to GitHub Pages on every push that touches `docs/` | exists; a VitePress build from `docs/` as srcDir, a path-filtered deploy workflow, and no fact on the site that `docs/` does not state |
  | `CHANGELOG.md` | What changed in each release, and what breaks | exists; `[0.7.0]`, `[0.6.0]`, `[0.5.0]`, `[0.4.0]`, `[0.3.0]`, `[0.2.0]`, `[0.1.0]` |
  | `AGENTS.md` | Conventions and gotchas an agent must know before editing | exists; "Conventions & gotchas" |
  | `CONTRIBUTING.md` | How a change is built, gated and landed in this repo | exists; spec-first workflow, gates, migration rules |
  | `SECURITY.md` | How to report a security problem, and what is in scope | exists; supported versions, reporting channels |
  | `SUPPORT.md` | Where a question of each kind should go | exists; the routing table |
  | `CODE_OF_CONDUCT.md` | The conduct expected of participants | exists; reporting address |

- **FR-003**: Where the same fact appears in two documents, the table MUST name which copy is
  authoritative. Satisfied in the constitution ("When these conflict, the code wins, and
  whichever document was wrong gets fixed in the same change that discovered it");
  `specs/README.md` MUST NOT contradict it. (`specs/README.md`)

**Numbering and identity**

- **FR-004**: A new spec directory MUST take the highest existing number plus one.
  (`specs/README.md`)
- **FR-005**: A spec's number MUST be permanent once merged; it is the spec's identifier.
  (`specs/README.md`)
- **FR-006**: When two branches claim the same number, the branch being rebased MUST be
  renumbered. This mirrors the migration-numbering rule already enforced by convention
  (`AGENTS.md`, "Numbers are assigned at merge time, not planning time"; 25 migration pairs
  verified in `migrations/`, and the same rule restated as constitution Principle I).
  (`specs/README.md`)

**Ownership**

- **FR-007**: Each `specs/NNN-*/spec.md` MUST carry a `## Code Paths` section, and that
  section MUST be the authoritative statement of which code the spec owns. No other file may
  assert ownership. Restated as constitution Principle VII.
  (`.specify/templates/overrides/spec-template.md:92-106`)
- **FR-008**: Every tracked path MUST be claimed by exactly **one** spec. Two claims on the
  same path is a failure, not a merge. (`internal/speckit/ownership_test.go`:
  `TestEveryTrackedPathIsClaimed`, `TestNoPathIsClaimedTwice`)
- **FR-009**: A `## Code Paths` entry MUST NOT be a bare directory claim on any of
  `internal/handler`, `internal/service`, `internal/repository`, `internal/domain`, `web/src`.
  Those trees are dense and cross-domain — verified counts 19, 35, 36, 17 entries and 106 files
  respectively; `internal/service` alone holds auth, contacts, backup, import/export,
  duplicates, merge, Google OAuth and sync-conflict logic. Entries there MUST be per file or
  per subpackage. (`internal/speckit/ownership_test.go`: `TestNoBareDenseDirectoryClaim`;
  the tree list is fixed by constitution
  Principle VII — see Known Divergences for the earlier four-tree wording this replaces)
- **FR-010**: An unowned path MUST fail the ownership check. The failure MUST be resolvable in
  exactly two ways: claim the path in a spec's `## Code Paths`, or list it in
  `specs/UNCLAIMED.md` with a written reason. (`internal/speckit/ownership_test.go`:
  `TestEveryTrackedPathIsClaimed`; `specs/UNCLAIMED.md`)
- **FR-011**: The ownership check MUST be runnable locally through a `make` target and MUST
  run in CI. `make specs` runs it alone (`Makefile`); CI runs the same checks inside
  `go test ./... -count=1 -race` (`.github/workflows/ci.yml`). No separate CI step was added —
  it would run the package twice for the same signal.

**Status lifecycle**

- **FR-012**: A spec's `Status` MUST be one of `draft`, `shipped`, or `partial`. `draft` MUST
  waive content assertions, so an unfinished spec never fails the build. `partial` MUST state
  in the spec body what is and is not built. The template already encodes this
  (`.specify/templates/overrides/spec-template.md:4,25-26,88-90`).
  (`specs/README.md`; `internal/speckit/shape_test.go`: `TestSpecHeaderIsWellFormed`)
- **FR-013**: Ownership assertions (FR-008, FR-009, FR-010) MUST apply regardless of status —
  a draft spec still claims paths, or the map has holes exactly where work is happening.
  (`internal/speckit/ownership_test.go` — the ownership tests read no Status field)

**Toolchain**

- **FR-014**: The toolkit version MUST be pinned and recorded, together with the init options
  it was materialised with. Verified on disk: `speckit_version` `0.15.1.dev0`, `script` `sh`,
  `here: true`, `ai: claude`, `ai_skills: true`, `feature_numbering: sequential`
  (`.specify/init-options.json`), and `invoke_separator` `-` — hence `/speckit-plan`, not
  `/speckit.plan` (`.specify/integration.json`).
- **FR-015**: Command surface: ten skills at `.agents/skills/speckit-*/SKILL.md`, each invoked
  as `/speckit-<verb>`. `.claude/skills/` carries one symlink per skill pointing back at the
  real folder, because Claude Code — unlike Codex, Gemini CLI, Copilot, Cursor and OpenCode —
  does not read `.agents/`, but does follow a symlinked skill directory. Verified on disk, all
  ten carrying exactly one `SKILL.md`: `analyze`, `checklist`, `clarify`, `constitution`,
  `converge`, `implement`, `plan`, `specify`, `tasks`, `taskstoissues`. Two of these
  (`converge`, `taskstoissues`) are beyond the upstream set, which is why the count is ten and
  not eight. [unblocked by FR-021]
- **FR-016**: Session state MUST live in `.specify/feature.json` and MUST be treated as
  per-machine. A spec MUST be selected with `make specs-use <slug>` before every
  `/speckit-plan`, `/speckit-tasks`, `/speckit-analyze`, `/speckit-checklist` or
  `/speckit-implement`. `.gitignore:68` ignores `.specify/feature.json` with the reason written
  above it. The target takes the slug as a variable — `make specs-use SPEC=004` — because a bare
  positional argument to `make` is a phony target, and a prefix that matches more than one spec
  is an error rather than a guess. `make specs-current` prints the selection. (`Makefile`)
- **FR-017**: Template amendments MUST live in `.specify/templates/overrides/`, because
  `resolve_template()` checks that directory before any preset or upstream copy and returns on
  the first hit (`.specify/scripts/bash/common.sh:406-413`). Editing the upstream template in
  place is forbidden — an upgrade overwrites it.
  (`.specify/templates/overrides/spec-template.md`)

**Prerequisite changes to files that exist today**

- **FR-018**: `internal/carddav/server.go` MUST be split so that credential verification is
  separable from WebDAV request routing. Done: the authentication surface moved to
  `internal/carddav/auth.go` (owned by 001), leaving the transport surface with 004. It was one
  file of 328 lines, holding both the
  transport surface (`ServeHTTP:71`, `serveSyncExtensions:118`, `isAddressBookPath:145`) and
  the authentication surface (`authenticate:160`, `verifyCredentials:190`,
  `verifyAppPassword:221`, `VerifyArgon2id:260`). The CardDAV domain and the auth domain
  cannot both claim this path under FR-008.
- **FR-019**: `cmd/server/startup.go` MUST be split along the backup/sync seam. Done:
  `pruneSyncRuns` moved to `cmd/server/startup_sync.go` (owned by 006). It was one file of 168
  lines, holding `reconcileInterruptedRuns:27` and `catchUpMissedBackups:78`
  (backup domain) alongside `pruneSyncRuns:53` (sync domain).
- **FR-020**: `cmd/server/cli.go` MUST be split so the `set-password` command is separable
  from subcommand dispatch. Done: `set-password` and its helpers moved to
  `cmd/server/set_password.go` (owned by 001). It was one file of 257 lines, holding the
  dispatch table
  (`subcommands:34`, `looksLikeSubcommand:43`, `runCLI:49`, `parseInterleaved:69`,
  `printUsage:84`) alongside `runSetPassword:138`, `setPasswordEpilogue:200` and
  `readNewPassword:214`, which belong to the auth domain.
- **FR-021**: `.gitignore` MUST stop excluding the committed command skills. At `23a167c` line
  48 was a bare `.claude/`, which ignored the entire directory and made the skills
  uncommittable. Satisfied by an allowlist written twice — once for `.claude/` and once for
  `.agents/`, where the skills actually live: `!.claude/`, `.claude/*`, `!.claude/skills/`,
  `!.agents/`, `.agents/*`, `!.agents/skills/` (`.gitignore:67-72`) — with a star rather than
  a trailing slash because Git cannot re-include a path under an excluded directory, and as an
  allowlist rather than an enumeration because `.claude/` keeps accumulating per-tool session
  state that must never be committed.
- **FR-022**: `.dockerignore` MUST exclude `specs/` and `.specify/` from the build context.
  `Dockerfile:20` is `COPY . .`, and the build context does not honour `.gitignore`; this is
  the same hole that once leaked `configs/config.yaml` into the image (`.dockerignore:1-5`).
  Satisfied: `.dockerignore:16-18` excludes both under the comment
  "Spec-driven development artefacts: documentation, never inputs to the build", beside the
  existing `.git`, `.github`, `.gitignore`, `.claude`, `.agents`, `.serena` block — the skills
  are tooling for agents, never inputs to the image, whichever directory they sit in.
- **FR-023**: `AGENTS.md` MUST point an agent at `specs/README.md` before it edits code, or
  the tree is invisible to the readers it was written for. The pointer sits directly under the
  one-line description, above every other section, and states what `AGENTS.md` is *not* — the
  traps of editing, never a behavioural specification. (`AGENTS.md`)

**Coverage**

- **FR-024**: Eight retrospective specs (`001`–`008`) MUST cover the shipped product surface,
  written in risk order with `003` and `006` first. Verified present:
  `001-identity-and-credentials`, `002-contact-record-and-catalog`, `003-vcard-representation`,
  `004-carddav-service`, `005-bulk-transfer-and-backup`, `006-sync-engine-and-providers`,
  `007-duplicate-detection-and-merge`, `008-runtime-configuration-and-delivery`.
- **FR-025**: A project constitution MUST record the rules that outrank any individual spec.
  Verified present with seven principles: forward-only migrations, bulk repairs as commands,
  errors that leak nothing, memory-bounding limits versus policy limits, one writer per
  representation, a spec says where it lies, exactly one spec owns a path
  (`.specify/memory/constitution.md`, ratified 2026-08-07, v1.0.0).

**Ownership, in the other direction**

- **FR-026**: Every `## Code Paths` claim MUST match at least one path git would keep — a tracked
  file, or an untracked one that is not ignored — wherever in the repository that path sits.
  A claim that matches nothing owns nothing: it is how a deleted file keeps a spec asserting
  that it exists, and it adopts whatever later appears at that path without anyone having looked
  at it. The failure MUST be resolvable in exactly two ways: correct the claim, or restore the
  file. A claim is therefore added in the same change that adds the file, never ahead of it, and
  the rule holds for a `draft` spec as well (FR-013).
  (`internal/speckit/ownership_test.go`: `TestEveryClaimOwnsAFile`)

### Key Entities

- **Spec directory** — `specs/NNN-slug/`, containing `spec.md` and, for this spec only,
  `tasks.md`. `NNN` is permanent (FR-005). Attributes: number, slug, title, kind, status,
  code-path claims.
- **Code Paths claim** — a line inside a spec's `## Code Paths` naming one repository path.
  Relationship: many claims per spec; exactly one claim per path across the whole tree
  (FR-008).
- **Unclaimed entry** — a line in `specs/UNCLAIMED.md` naming a path plus a written reason.
  Mutually exclusive with a Code Paths claim for the same path.
- **Constitution** — `.specify/memory/constitution.md`. Rules that apply across all specs and
  outrank any one of them. Carries a version line that every spec header cites.
- **Session state** — `.specify/feature.json`. Per-machine, untracked, names the currently
  selected spec. Not shared state; two machines hold independent values.
- **Template override** — a file in `.specify/templates/overrides/` shadowing an upstream
  template of the same name (FR-017).
- **Ownership checker** — the `internal/speckit` Go package. Runs as a normal Go test so it
  needs no new CI tooling: `.github/workflows/ci.yml:25` already runs
  `go test ./... -count=1 -race` (verified).

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: 100% of tracked repository paths resolve to exactly one owning spec or to a
  reasoned entry in the unclaimed list. The surface to be covered, measured at `23a167c`:
  **112 non-test Go files**, **75 Go test files**, **106 files under `web/src`**, **25
  migration pairs** (`find`/`ls` counts).
- **SC-002**: Zero paths are claimed by two specs.
- **SC-003**: Zero bare directory claims exist on the dense trees — `internal/handler`
  (19 entries), `internal/service` (35), `internal/repository` (36), `internal/domain` (17),
  `web/src` (106 files).
- **SC-004**: A contributor can name the owning spec for any changed file by reading spec
  headers alone, without opening a source file.
- **SC-005**: A newly added source file that no spec claims causes the ownership check to fail
  on its first run, and the failure message names the file and both remedies.
- **SC-006**: A spec whose status is `draft` never causes a check failure for incomplete
  content; it can still fail for ownership gaps.
- **SC-007**: Re-running or upgrading the toolkit leaves every file in
  `.specify/templates/overrides/` byte-identical.
- **SC-008**: The eight product domains (`001`–`008`) are all present, with `003` and `006`
  written first.
- **SC-009**: The ownership check adds no new CI dependency — it runs inside the existing
  `go test ./...` step.
- **SC-010**: Neither `specs/` nor `.specify/` appears in the built container image.
- **SC-011**: Zero `## Code Paths` claims match no path git would keep.

No performance criterion applies. The only cost is checker runtime, and against a surface of
a few hundred files it is not a number worth committing to.

## Assumptions

- **Single maintainer, single machine per session.** `.specify/feature.json` being per-machine
  and untracked is safe under this assumption and unsafe if two people ever share a checkout
  concurrently — matching the project's existing single-instance stance (`AGENTS.md`,
  "Startup reconciliation is bounded by process start time … Real leases are the
  multi-instance answer and this project does not support that configuration").
- **The primary reader is an AI agent, not a newcomer.** This is why enforcement is mechanical
  and why `AGENTS.md` must link the tree (FR-023): an agent that is not told to read
  `specs/README.md` will not.
- **A retrospective spec's value is its traceability, not its completeness.** A spec that
  honestly records an open question is more useful than one that rationalises an accident into
  a requirement. This spec applies that rule to itself; the questions it cannot close are in
  `## Known Divergences`, not smoothed away.
- **The eight product domains partition the shipped surface without gaps.** Not verifiable
  from this spec — `000` does not know the other eight boundaries. If they do not partition
  it, the difference lands in `specs/UNCLAIMED.md`, which is the designed outcome rather than
  a failure.
- **Out of scope: any shipped product behaviour.** Contacts, authentication, CardDAV, sync,
  backup, import/export, duplicates and the web UI are the subject of specs `001`–`008`. This
  spec covers only the specs tree, the toolchain that operates on it, and the gates that keep
  it honest.
- **Depends on Spec Kit `0.15.1.dev0`**, materialised in place (`here: true`) with `sh`
  scripts and `-` as the invoke separator (FR-014). No other new tooling: the checker is a Go
  test package and the Go toolchain is already in CI (`.github/workflows/ci.yml:25`).
- **Ordering the work.** FR-018, FR-019 and FR-020 (the three file splits) block FR-008;
  FR-021 blocked FR-015 and is now satisfied; the constitution (FR-025) landed before the
  eight retrospective specs so they could defer to it instead of restating the same rules
  eight times.

## Status

`shipped`, in `d31c2c9` (scaffold, constitution, nine specs), `79bc642` (the ownership gate),
`356df1e` (the gate's audit surface), `0f4513c` (`specs/README.md` and the `CLAUDE.md` pointer)
and `b8b65d4` (the backlog and the UNCLAIMED.md parser fix), on top of `v0.4.0`.

**Built and enforced:**

- `.specify/` — `memory/constitution.md` (v1.0.0), `templates/`,
  `templates/overrides/spec-template.md`, `scripts/bash/`, `init-options.json`,
  `integration.json` (FR-007, FR-014, FR-017, FR-025)
- `.agents/skills/speckit-*/SKILL.md` — all ten, with a symlink per skill back in
  `.claude/skills/` (FR-015)
- `specs/000-speckit-adoption/spec.md` and the eight product specs `001`–`008` (FR-024)
- The `.gitignore` allowlist (FR-021) and the `.dockerignore` exclusions (FR-022)
- `specs/UNCLAIMED.md`
- `specs/BACKLOG.md` (FR-010)
- `internal/speckit/` — the ownership gate (FR-008, FR-009, FR-010, FR-013, FR-026), plus
  house-shape, English-only and cited-enforcer checks the original requirements did not ask for
- `make specs`, and CI running the same checks inside `go test ./...` (FR-011)
- `specs/README.md` (FR-001, FR-002, FR-003, FR-004, FR-005, FR-006, FR-012)
- The `AGENTS.md` pointer at `specs/README.md` (FR-023)

- `make specs-use` / `make specs-current` (FR-016), writing the `.specify/feature.json` shape
  `common.sh` reads
- The three file splits (FR-018, FR-019, FR-020): the auth surface to `internal/carddav/auth.go`
  and `set-password` to `cmd/server/set_password.go`, both owned by 001; `pruneSyncRuns` to
  `cmd/server/startup_sync.go`, owned by 006
- `specs/000-speckit-adoption/tasks.md`

**Not built:** nothing. Two questions were deliberately left open rather than answered — who is
the owner of record for a shared registry, and whether the `0.15.1.dev0` pin is authoritative for
this repository — and both live in `specs/BACKLOG.md` rather than here.

**What the gate does not check.** It reads `## Code Paths`, the section set, the header and the
cited test names. It does not and cannot check that this section is true — the failure this spec
already suffered twice: it went on claiming `UNCLAIMED.md` and `internal/speckit` were unbuilt
for two days after they shipped, and it kept eight closed divergences in its own
`## Known Divergences` until 2026-12-06. `## Status` is maintained by hand and should be read
with that in mind.

## Code Paths

Owned by this spec:

- `specs/README.md`
- `specs/UNCLAIMED.md`
- `specs/000-speckit-adoption/`
- `.specify/memory/constitution.md`
- `.specify/templates/`
- `.specify/scripts/bash/`
- `.specify/init-options.json`
- `.specify/integration.json`
- `.specify/integrations/claude.manifest.json`
- `.specify/integrations/speckit.manifest.json`
- `.specify/workflows/workflow-registry.json`
- `.specify/workflows/speckit/workflow.yml`
- `.specify/memory/.constitution-template.json`
- `.claude/skills/speckit-*` — the ten symlinks, one per skill, pointing back at the real
  folders in `.agents/skills/` so Claude Code can find them (FR-015)
- `.agents/skills/speckit-*/SKILL.md` — the ten real skill folders (FR-015)
- `internal/speckit/`

## References

Touched by this spec, owned elsewhere:

- `cmd/server/startup.go` — FR-019 requires it split; each half is claimed by its product spec
- `cmd/server/cli.go` — FR-020, same
- `internal/carddav/server.go` — FR-018, same
- `Makefile` — FR-011 and FR-016 add `specs-*` targets
- `.gitignore` — FR-021 adds the `.claude/skills` and `.agents/skills` allowlists
- `.dockerignore` — FR-022 adds `specs`, `.specify` and `.agents`
- `AGENTS.md` — FR-023 adds the pointer to `specs/README.md`

## Enforced By

The ownership rules are enforced. The documentation-hygiene rules are not, and are listed as
gaps below rather than dressed up as conventions.

- `TestEveryTrackedPathIsClaimed` (`internal/speckit/ownership_test.go`) — FR-008, FR-010.
  Every tracked path under `cmd/`, `internal/`, `migrations/`, `web/src/`, `.specify/` and
  `.claude/` resolves to exactly one spec or to a reasoned entry in `specs/UNCLAIMED.md`.
- `TestNoPathIsClaimedTwice` (`internal/speckit/ownership_test.go`) — FR-008. Checks both
  identical claims and overlapping ones of different shapes, which is the form that hid a
  duplicate claim on `.specify/templates/overrides/`.
- `TestNoBareDenseDirectoryClaim` (`internal/speckit/ownership_test.go`) — FR-009.
- `TestClaimsAreLiteralPaths` (`internal/speckit/ownership_test.go`) — added after seven
  brace-expansion entries (`migrations/013_x.{up,down}.sql`) silently owned nothing.
- `TestEveryClaimOwnsAFile` (`internal/speckit/ownership_test.go`) — FR-026, SC-011. The
  direction the checks above do not walk: a claim that matches no path fails the build.
  `TestDanglingClaims_ReportsOnlyAClaimThatOwnsNothing` covers the rule itself.
- `TestSpecHeaderIsWellFormed`, `TestSpecCarriesTheHouseSections`,
  `TestSpecHasNoTemplatePlaceholders` (`internal/speckit/shape_test.go`) — FR-012 and the
  section set the checks above read.
- `TestSpecArtefactsAreEnglish` (`internal/speckit/shape_test.go`) — constitution "Language".
- `TestCitedEnforcersExist` (`internal/speckit/enforcers_test.go`) — every `Test…` named in any
  spec's `## Enforced By` resolves to a real function, so a rename cannot silently downgrade a
  claim to fiction.
- `TestShippedSpecDeclaresItsDivergences` (`internal/speckit/enforcers_test.go`) —
  constitution Principle VI: a shipped spec may not leave `## Known Divergences` blank.
- `make specs` (`Makefile:25-26`) runs the gate locally; CI runs it as part of
  `go test ./... -count=1 -race` (`.github/workflows/ci.yml:25`), so FR-011 holds in both
  directions without a duplicated step.

Per constitution Principle VI, the requirements below are stated as gaps rather than as
review-only conventions, because a gap is what they are:

- SC-004..SC-006, SC-009 — no enforcer. These measure adoption over time (how often the map is
  consulted, whether specs stay current) and no test can observe them.
- FR-001..FR-006, FR-012, FR-023 — no automated enforcer; true by inspection of
  `specs/README.md` and of the pointer in `AGENTS.md`.
- FR-007, FR-014, FR-015, FR-017, FR-024, FR-025 — no automated enforcer for what they say;
  true by inspection of the files cited in each requirement. Nothing would notice if one of
  those files were deleted, except where this spec claims its path: there FR-026 does.
- FR-021 — enforced sideways by FR-026. This spec claims `.claude/skills/speckit-*/SKILL.md`,
  so a negation that leaves those files out of a fresh checkout fails the build there — in CI,
  for instance — instead of waiting for someone to clone by hand.
- FR-022, SC-010 — no enforcer. The Docker job asserts only that `configs/config.yaml` did not
  reach the image (`.github/workflows/ci.yml:145-149`); nothing asserts the absence of
  `specs/` or `.specify/`, even though that assertion would be one more line in the same step.
- FR-018, FR-019, FR-020 — no enforcer. The splits landed, and the ownership check demanded an
  owner for each new file the moment it existed; nothing prevents a file from growing a second
  domain's code again.
- SC-007 — no enforcer, and none is cheap: it needs an actual toolkit upgrade to observe.

## Known Divergences

- **The gate reads structure, not truth, and a non-blank section passes it.** It can prove that
  every audited path is claimed once and that every claim names a path. It cannot prove that
  `## Status` or this section says something true, and `TestShippedSpecDeclaresItsDivergences`
  asks only that the section not be blank — which rewards leaving a closed divergence in place
  over deleting it. This spec showed both limits: it claimed `UNCLAIMED.md` and
  `internal/speckit` were unbuilt for two days after they shipped, and it kept eight closed
  divergences here until 2026-12-06.
- **`path:line` citations rot, and nothing checks them.** The gate verifies that a cited test
  exists, not that a cited line does. After the FR-018..FR-020 splits moved code out of
  `internal/carddav/server.go` and `cmd/server/cli.go`, 33 citations across four specs pointed
  past the end of the file they named, 24 of them in spec 001. Either the citations drop their
  line numbers or the gate learns to read them; neither has happened.
- **Coverage is bounded by seven prefixes.** `auditedPrefixes` in `internal/speckit/speckit.go`
  is `cmd/`, `internal/`, `migrations/`, `web/src/`, `.specify/`, `.claude/` and `.agents/`. A
  tracked file outside them — `web/package.json`, `configs/`, `.githooks/` — is never asked for
  an owner, and a claim out there is held to name a path that exists (FR-026) but not to be the
  only claimant: `TestNoPathIsClaimedTwice` looks for overlapping claims of different shapes
  among audited files only.
- **Shared files have no owner this model can express.** `Makefile`, `.gitignore`,
  `.dockerignore` and `AGENTS.md` are each amended by this feature and owned by whichever spec
  owns build and release. Ownership granularity is the path, so the lines this feature
  contributes to those files are invisible to the check. Spec 008 now claims `Makefile`,
  `Dockerfile`, `docker-compose.yml`, `.goreleaser.yaml` and `.github/workflows/ci.yml`;
  `.githooks/` and `scripts/` are owned by no spec. This spec cannot assign them because it
  does not know the other eight domains' boundaries.
- **A `## Code Paths` list is a claim, not a proof of correctness.** The check can prove that
  every path is claimed exactly once and that every claim names a path. It cannot prove that
  the claiming spec describes what that file actually does. Content accuracy stays a human
  review property, permanently.
- **`specs/UNCLAIMED.md` will be abused if it is free.** The written reason is the only
  friction, and there is no mechanism for expiring entries. A path in the table's first column
  exempts everything beneath it, dense tree or not, and the parser cannot read an exception
  written beside it: the row for the Vite output says "except `.gitkeep`" and exempts the
  placeholder anyway. Open: should entries carry an owner and a review date, and should the
  check cap their number?
- **The pinned toolkit `0.15.1.dev0` is a development build.** Pinning to a `.dev0` version
  means the pin cannot be re-fetched from a released artefact if the local copy is lost. Open:
  is `0.15.1.dev0` reproducible from a tag or commit, and where is that recorded?
- **Nothing detects a spec left at `draft` indefinitely.** `draft` waiving content assertions
  is a deliberate weakening: it buys the ability to land a spec skeleton without breaking
  master, and it costs the guarantee that a merged spec is complete. Open: should the check
  warn on a spec that has been `draft` across more than one release?

## Amendments

| Date | Tag | Change | Issue/PR |
|------|-----|--------|----------|
| 2026-12-12 | unreleased | The docs site gained its machine-consumer surfaces (an agentfit.dev audit drove the list): `docs/scripts/postbuild.mjs` runs after `vitepress build` and emits `llms.txt`, `llms-full.txt` and the `.md` twin of every page from the same sources (it fails the build when a page and the index disagree, so the index cannot lie), the config adds sitemap/canonical/OpenGraph/JSON-LD/keywords through `transformPageData`, `robots.txt` states the AI-crawler policy explicitly, and the page prose is rewritten into `<article>`. Four pages joined `docs/`: authentication (the three credential mechanisms and the real rate-limit buckets, previously only in code comments), an error reference (every HTTP status the handlers return, plus the closed OIDC error-code set), a glossary, and a license page — the documentation prose is declared CC BY 4.0 while the code stays Elastic License 2.0, so the AI-scraping policy the page states has a license behind it. `docs/api.md` gained conventions, the listing-parameter table and worked curl + Python examples; the legacy pipeline `direction` aliases are now marked deprecated where they parse. The Verified column above follows the page count. | — |
| 2026-12-12 | unreleased | The docs site: `docs/` renders as a published site — VitePress with `docs/` as srcDir (`README.md` rewritten to the index, screenshots as hashed assets), local search, dark mode and edit-links, deployed to GitHub Pages by `.github/workflows/docs.yml` on every push to master that touches `docs/`. The site is a rendering, never a second home for a fact: the constitution's "Where a fact lives" table gains the row (v1.2.0) and FR-002's restated copy and Verified column follow — eleven surfaces now. Two relative links in `docs/` that leave the directory (`../README.md`, `../CHANGELOG.md`, the screenshots folder link) became absolute GitHub links, because VitePress resolves nothing outside srcDir; on GitHub both forms land on the same page. FR-002's Verified column also said `000`–`008` while the tree has carried `000`–`011` since spec 011 shipped — fixed here, in the change that discovered it. | — |
| 2026-12-11 | unreleased | Documentation restructure. `README.md` is now the front door — three-command quickstart, feature tour, screenshots from a demo instance, an index into `docs/` — and the operational depth it carried moved to `docs/`: an index plus installation, configuration, CardDAV clients, backups, duplicates, MCP, administration and API pages, joining the existing `sync.md` and `reverse-proxy.md`. Four community files were added: `CONTRIBUTING.md` (the spec-first workflow a contributor follows), `SECURITY.md`, `SUPPORT.md` and `CODE_OF_CONDUCT.md`, with issue and PR templates under `.github/`. The constitution's "Where a fact lives" table gains a row per new surface (v1.1.0), and FR-002's restated copy and its Verified column follow: the README's `## Configuration` and `## Testing` sections are now pages in `docs/` and sections of `CONTRIBUTING.md`, which is what the Verified column said they were. | — |
| 2026-12-11 | unreleased | The ten `/speckit-*` skills moved to `.agents/skills/` — the Agent Skills interop directory that Codex, Gemini CLI, Copilot, Cursor and OpenCode read natively — and `.claude/skills/` keeps one symlink per skill, because Claude Code does not read `.agents/` but follows a symlinked skill directory. FR-015 and FR-021 re-worded for both locations, FR-022's `.dockerignore` block gains `.agents`, the audit surface gains the `.agents/` prefix (the six-prefix divergence is now seven), and `## Code Paths` claims the pattern in both places. `.specify/integrations/claude.manifest.json` is untouched: it is spec-kit's own record of what it wrote on 2026-07-31, not a claim about where files sit now — a future `speckit` upgrade would reinstall into `.claude/skills/` and show up as a diff against the symlinks. | — |
| 2026-12-06 | unreleased | A one-line `CLAUDE.md` is back, containing `@AGENTS.md` and nothing else. Claude Code older than v2.1.277 reads no `AGENTS.md` and starts without a warning when a project has none of the file it does read; the import is the supported bridge. `AGENTS.md` remains the only file with content: OpenCode ignores a `CLAUDE.md` beside an `AGENTS.md`, and current Claude Code follows the import, so nothing is loaded twice. `.gitignore` re-includes the shim, because a user-level ignore commonly hides `**/CLAUDE.md`. | — |
| 2026-12-06 | unreleased | `CLAUDE.md` renamed to `AGENTS.md` — the cross-tool filename, and the one OpenCode reads natively; Claude Code reads it from v2.1.277 when no `CLAUDE.md` is present. The content did not change. FR-023 and every present-tense citation in the tree now name `AGENTS.md`; a row that records what an earlier commit did keeps the name that commit used. The constitution's "Where a fact lives" table follows the rename, and its version line moves to v1.0.1. | — |
| 2026-12-06 | unreleased | Added FR-026 and SC-011: a `## Code Paths` claim must match a path git would keep, in any spec and at any status. The gate had only ever walked from files to claims, so `internal/web/static/spa/.gitkeep` was deleted in `c5172ac` while spec 008 kept claiming it, a fresh clone did not compile, and every check passed. Removed the eight divergences this spec still carried after they had closed — the tree unenforced, nothing committed, the dense-tree list unchecked, two `.specify/` directories unclaimed, the splits deferred, the `CLAUDE.md` pointer missing, no way to select a spec, no `tasks.md` — and the eleven `[present, uncommitted]` markers; each is recorded in `## Status` or in the 2026-08-11 row below. Recorded two gaps found on the way: `path:line` citations nothing checks, and coverage bounded by six prefixes. | — |
| 2026-08-11 | unreleased | Closed the last three requirements and promoted the spec to `shipped`. FR-016: `make specs-use SPEC=<number-or-slug>` writes the `.specify/feature.json` shape `common.sh` reads, with ambiguity an error rather than a guess, plus `make specs-current` — the wording moved from a positional argument to a variable because a bare positional to `make` is a phony target. FR-018/019/020: the three splits landed, so `internal/carddav/auth.go` and `cmd/server/set_password.go` belong to 001 and `cmd/server/startup_sync.go` to 006; the gate demanded owners for all three the moment they existed, which is that phase's acceptance signal. Added `tasks.md`. | — |
| 2026-08-07 | — | Initial spec, reconstructed from the implementation at `23a167c`. | — |
| 2026-08-07 | — | Rewritten to the house template: header replaced (Kind/Status/Constitution; `Feature Branch` and `Input` removed), `Dependencies` and `Out of Scope` folded into Assumptions, `Status`/`Code Paths`/`References`/`Enforced By`/`Known Divergences`/`Amendments` added in template order. Ownership narrowed to an explicit path list. Every admission moved out of Edge Cases into Known Divergences. Status `Draft` → `partial`. Five open questions closed against files now on disk (FR-014, FR-015, FR-017, FR-024, FR-025); four left open in Known Divergences. FR-009/SC-003 aligned with the constitution's five dense trees. Status vocabulary lowercased to match the template header. | — |
