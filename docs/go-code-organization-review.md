# Go code organization and OpenCode rules activation

Review of `project-manager-go/` against the repository's path-scoped rules in
`.agents/rules/` and the `shared-path-rules` plugin. Based on commit `af546c3`;
the package refactor and rule re-scoping described here are implemented in the
same change.

## Summary

The path-scoped Go rules did not distinguish Go code areas because the Go code
was one flat `package main` directory. All eight Go rules matched all 69 Go
files, so the first successful Go file read in a session injected every rule at
once, including UI rules for GUI-free domain and adapter code.

The implemented fix is the package split anticipated in
[Go application architecture](go-architecture.md), paired with narrower rule
paths: GUI-free code moved into core packages, go-gui application code moved
into `internal/ui`, and the root entry point is now a thin wiring wrapper.

## Implemented layout

| Package | Files / ownership | Rules activated on source files |
| --- | --- | --- |
| `project-manager-go/main.go` | `main()` calls `ui.Main()` | `development.md` |
| `internal/app` | shared domain types (`Workspace`, `Repository`, `RepositoryDirectory`, `ModelReference`) and path/name helpers (including `IsDir` existence check) | `architecture.md`, `development.md` |
| `internal/changereview` | `change_review.go`, `change_review_rules.go`, `review_yaml.go` | `architecture.md`, `development.md` |
| `internal/gitcli` | hardened Git command execution and bounded output | `architecture.md`, `development.md` |
| `internal/managementdb` | SQLite settings/storage helpers from `store.go` | `architecture.md`, `development.md` |
| `internal/opencode` | OpenCode service discovery, HTTP client, models, sessions | `architecture.md`, `development.md` |
| `internal/ports` | listener parsing and platform process inspection/stop, plus listener/process tests | `architecture.md`, `development.md` (plus `behavioral-tests.md` on tests) |
| `internal/repositories` | repository scan, workspace create/clone, directory tree model | `architecture.md`, `development.md` |
| `internal/ticketfiles` | ticket Markdown/frontmatter, safe moves, worktree resolution, origin helpers, and ticket tests | `architecture.md`, `development.md` (plus `behavioral-tests.md` on tests) |
| `internal/ui` | all go-gui screens, shared controls/modals/loading, state, workbench wiring, and remaining UI/mixed tests | six UI rules, `ticket-files.md`, `development.md` (plus `behavioral-tests.md` on tests) |

Rule paths now live in `.agents/rules/go/`: the six UI rules and
`ticket-files.md` use `project-manager-go/internal/ui/**/*.go`; the new
`architecture.md` targets the core packages; `development.md` remains
module-wide. The plugin matching check confirms a core package source file
activates only `architecture.md` and `development.md`, while a UI source file
activates the UI guidance and a UI test still activates `behavioral-tests.md`.

UI code is currently one `internal/ui` package. Splitting it into per-feature
subpackages requires decomposing the shared `appState` and its cross-file
methods, so that remains a follow-up refinement; the current boundary already
stops UI rules from activating on GUI-free code and gives future feature rules
a narrower target than the old module-wide glob. Feature-level SQL still inside
`internal/ui` is also pending extraction into `internal/managementdb`; only the
shared `store.go` helpers moved in this change. Pure ticket and port tests
moved with their packages, while mixed UI/core tests remain in `internal/ui`.

## How rules activate

`plugins/.opencode/plugins/shared-path-rules/` discovers Markdown files under
`.agents/rules/`, reads `paths:` or `globs:` frontmatter, and matches them
against slash-separated paths relative to the project root.

- Rules without a `paths:` or `globs:` field apply globally on the first prompt.
- Scoped rules are delivered once per session after a successful observed
  `read`, `write`, `edit`, `apply_patch`, or `lsp` tool call.
- `grep`, `glob`, shell commands, and `codesitter` calls do not activate rules.
  An edit-first workflow receives an edit-triggered rule only after the edit
  completes.
- Delivery is visible as a TUI toast with the project-relative rule path. A
  disconnected or background session can miss the toast.

Effective activation for Go work therefore means two things: touching a Go file
delivers the guidance for that file's responsibility, and it does not deliver
unrelated area rules. The plugin mechanics also make early activation depend on
reading the relevant source file rather than only inspecting it through
unobserved tools.

## Where organization and activation diverge

### 1. Every Go rule matches every Go file

The current rules use only two Go path shapes:

| Rule | Path scope | Topic |
| --- | --- | --- |
| `go/controls.md` | `project-manager-go/**/*.go` | shared controls, icons, selection, tooltips |
| `go/loading-states.md` | `project-manager-go/**/*.go` | skeleton and refresh states |
| `go/modals.md` | `project-manager-go/**/*.go` | application modal frame and wizards |
| `go/page-layout.md` | `project-manager-go/**/*.go` | page frames, breadcrumbs, panel widths |
| `go/sidebar.md` | `project-manager-go/**/*.go` | navigation rail, sidebar, Workspaces |
| `go/terminals.md` | `project-manager-go/**/*.go` | embedded terminal focus and IDs |
| `go/ticket-files.md` | `project-manager-go/**/*.go` | ticket watcher, ticket file lists |
| `go/development.md` | `project-manager-go/**` | Go preview loop |
| `testing/behavioral-tests.md` | `**/*_test.go` (among other globs) | test behavior |

Matching the rules with the plugin's own `discoverRules` and `matchesPath`
against all 69 Go files gives the same result for every file:

- 48 non-test Go files match all eight Go rules.
- 21 Go test files match all eight Go rules plus `behavioral-tests.md`.

`ticket-files.md` is the clearest example of the problem. It was added as a
focused session learning about the ticket watcher and ticket lists, but its
path scope is identical to the UI rules, so it activates for port adapters,
Change Review JSON decoding, and every other Go file.

### 2. A third of non-test Go code is GUI-free but receives UI rules

Thirteen non-test Go files (9,106 of 30,699 non-test lines) do not import
`go-gui-org` at all, yet they all match `controls`, `loading-states`, `modals`,
`page-layout`, `sidebar`, and `terminals`:

| Files | Lines | Current responsibility |
| --- | ---: | --- |
| `change_review.go`, `change_review_rules.go` | 3,871 | Change Review classification, git diffs, rule storage/discovery |
| `opencode.go` | 1,959 | OpenCode service discovery, CLI checks, HTTP client, models and sessions |
| `ticket_markdown.go`, `tickets.go` | 1,033 | ticket frontmatter, safe moves, cancellation, sorting and parsing |
| `repository_scan.go`, `workspace_create.go`, `workspace_clone.go`, `repository_tree.go` | 1,453 | repository discovery, workspace provisioning, directory tree model |
| `ports_process_linux.go`, `ports_process_darwin.go`, `ports_process_other.go` | 452 | OS process inspection and verified stop |
| `store.go` | 338 | SQLite settings and bindings |

Reading `change_review_rules.go` activates modal, sidebar, terminal, and
loading-state rules even though the file has no UI. The same is true for
`opencode.go`, `ticket_markdown.go`, and the port process adapters.

### 3. Feature and UI files are monolithic, so narrower file globs are brittle

Most UI code lives in a few large files that mix screens, state, actions, and
sometimes storage:

| File | Lines | Mixed responsibilities |
| --- | ---: | --- |
| `change_review_ui.go` | 4,943 | Change Review state, layout, virtualized diff view, rule editor |
| `pull_requests.go` | 1,919 | Pull Request list/detail state and UI, SQLite persistence, OpenCode calls |
| `newwork.go` | 1,428 | Quick Request and Workspace dialogs, proposal flow, session startup |
| `quick_requests.go` | 1,385 | Quick Request UI, storage, session lifecycle |
| `ticket_management.go` | 1,017 | ticket browser actions, SQLite updates, UI |
| `batch_tickets.go` | 990 | batch proposal/save flow and modal UI |
| `ports.go`, `ports_editor.go` | 1,560 | port UI and editor plus process interactions |
| `workflow.go` | 758 | workbench state, terminal tabs, Docs/Change Review wiring |
| `repositories.go` | 667 | catalog UI and SQLite operations |

Modal frame guidance applies to dialog code in `newwork.go`,
`quick_requests.go`, `create_ticket.go`, `batch_tickets.go`,
`ports_editor.go`, and others, not to one filename pattern. Sidebar,
terminal, loading, and control guidance are likewise cross-cutting. Narrow
file-name globs would need sprawling file lists and would miss new files.

### 4. Rule concerns do not map to the architecture's target areas

[Go application architecture](go-architecture.md) names responsibilities and a
likely evolution of `internal/ui`, `internal/app`, `internal/managementdb`,
and `internal/ticketfiles`, with runtime adapters added where needed. Today
every file is in `package main`, so no rule path can name those boundaries.
Rules also reference specific files by name (`buttons.go`,
`modal_component.go`, `loading_region.go`); those references will need updating
whenever code moves.

There is also no scoped Go rule for storage or process ownership, core
Change Review logic, or the OpenCode adapter. Adding such a rule today would
give it the same `project-manager-go/**/*.go` scope as all UI rules, so it
would not target the affected code either.

## Refactor suggestions

### Recommended: extract packages, then scope rules to packages

Follow the architecture's direction and make each extraction a complete slice
with its rule-path update.

#### Phase 1: extract GUI-free core packages

These packages do not need go-gui and can be extracted before moving UI code.
Identifiers used by `package main` must be exported, and tests for moved code
must move with them or be adapted.

| Proposed package | Current files | Lines | Rule scope after move |
| --- | --- | ---: | --- |
| `internal/changereview` | `change_review.go`, `change_review_rules.go` | 3,871 | Change Review domain/git/rules guidance; no UI rules |
| `internal/opencode` | `opencode.go` | 1,959 | OpenCode adapter guidance; no UI rules |
| `internal/ticketfiles` | `ticket_markdown.go`, `tickets.go` | 1,033 | ticket file-format guidance; no UI rules (`ticket-files.md` stays with the UI watcher) |
| `internal/repositories` | `repository_scan.go`, `workspace_create.go`, `workspace_clone.go`, `repository_tree.go` | 1,453 | repository discovery/provisioning guidance; no UI rules |
| `internal/ports` | `ports_process_*.go` and GUI-free process logic from `ports.go` | 452+ | process ownership guidance; no UI rules |
| `internal/managementdb` | `store.go` and SQL helpers split out of feature files (feature SQL extraction deferred) | 338+ | storage/schema guidance; no UI rules |

Phase 1 reduces activation noise most for the least UI risk: pure rule or
adapter edits stop pulling in modal, sidebar, terminal, and page-layout
guidance. `change_review.go` depends on ticket-worktree helpers in
`ticket_markdown.go` and OpenCode service helpers in `opencode.go`, so its
extraction needs a clean consumer-owned boundary rather than copying all
package-main helpers along.

#### Phase 2: move UI under `internal/ui`

Implemented: all go-gui application code moved into `internal/ui`, including
shared shell/widgets, feature screens, state, and tests. The root `main.go`
now only calls `ui.Main()`. Splitting `internal/ui` further into shared shell
and per-feature packages is a follow-up: most screens attach methods to the
shared `appState` type, so that decomposition needs a separate state-boundary
refactor.

#### Rule scopes paired with the new packages (implemented)

- Re-scoped the six UI rules and `ticket-files.md` to
  `project-manager-go/internal/ui/**/*.go`.
- Kept `development.md` at `project-manager-go/**`.
- Added `.agents/rules/go/architecture.md` targeting the core packages, with
  durable guidance for domain values, storage/ticket formats, adapters, and
  Change Review logic.
- Kept cross-cutting UI conventions at the UI-package level; narrower UI rule
  scopes can follow once `internal/ui` is decomposed.
- File-name references in rule bodies (`buttons.go`, `modal_component.go`,
  `loading_region.go`) remain valid because those files moved together into
  `internal/ui`.

### Alternative: narrow existing file globs without moving code

Changing rule patterns to lists like `project-manager-go/*_modal*.go` or
explicit filenames could avoid some UI-rule activation immediately. It is a
stopgap, not the recommended fix: cross-cutting rules span files whose names
do not express their responsibility, monolithic files still contain mixed
concerns, and new files will not inherit their area's scope unless every rule
is edited again.

### Alternative: make Go rules global

Removing path scopes would make activation predictable but worsens the noise
and abandons path-scoped guidance. Not recommended.

## Evaluation gate

Evaluate activation with the plugin behavior, not by asserting rule file text:

1. Load the repository's `.agents/rules/` and check representative paths with
   the plugin matching and delivery path. Reading
   `internal/changereview/...`, `internal/opencode/...`, or
   `internal/ticketfiles/...` must not deliver modal/sidebar/terminal rules;
   reading UI files under `internal/ui/...` must still deliver the intended UI
   rules; reading a Go test file must still deliver `behavioral-tests.md`.
2. Run focused Go tests for the extracted package and its callers. For package
   moves, confirm the resulting module builds and the moved tests pass.
3. Verify in a real session that the TUI toast reports the narrowed rule paths
   after a matching file read. Preserve running app processes and user data.

## Implementation outcome

The core and UI package extraction, thin `main.go` entry point, and rule
re-scoping are implemented. The full Go test suite passes from the module root,
and the plugin matching check recorded the per-package activation sets above. A
standalone real session reading `internal/changereview/change_review.go`
received only `architecture.md` and `development.md`; reading
`internal/ui/buttons.go` then received the UI rules, `ticket-files.md`, and
`development.md`, confirming the delivery path (session synthetic messages;
the standalone run has no TUI, so the toast visual itself was not observed).

Remaining follow-up: decompose `internal/ui` into shared shell/widget packages
and feature-screen packages if finer UI activation is needed, and extract the
remaining feature-level SQL from `internal/ui` into `internal/managementdb`.
The UI split requires first separating the shared `appState`.
