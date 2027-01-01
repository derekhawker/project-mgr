# Go code organization and OpenCode rules activation

Review of `project-manager-go/` against the repository's path-scoped rules in
`.agents/rules/` and the `shared-path-rules` plugin. Based on commit `af546c3`;
the package refactor and rule re-scoping described here were implemented in
that change, and the follow-up section below (widgets, views, service packages,
and positive rule scopes) is the current layout and activation map.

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
| `internal/app` | shared domain types (`Workspace`, `Repository`, `RepositoryDirectory`, `ModelReference`) and path/name helpers (including `IsDir` existence check) | `architecture.md` |
| `internal/changereview` | `change_review.go`, `change_review_rules.go`, `review_yaml.go` | `architecture.md` |
| `internal/gitcli` | hardened Git command execution and bounded output | `architecture.md` |
| `internal/managementdb` | SQLite settings/storage helpers from `store.go` | `architecture.md` |
| `internal/opencode` | OpenCode service discovery, HTTP client, models, sessions | `architecture.md` |
| `internal/ports` | listener parsing and platform process inspection/stop, plus listener/process tests | `architecture.md` (plus `behavioral-tests.md` on tests) |
| `internal/prtools` | pull request tool discovery, verified managed worktrees, package manager detection, bounded Git/GitHub helpers | `architecture.md`, `pull-request-tools.md` (plus `terminals.md` on `pull_request_worktree.go`) |
| `internal/repositories` | repository scan, workspace create/clone, directory tree model | `architecture.md` |
| `internal/repotools` | repository tool discovery/parsing, launch specs, and executable resolution | `architecture.md` |
| `internal/ticketfiles` | ticket Markdown/frontmatter, safe moves, worktree resolution, origin helpers, and ticket tests | `architecture.md` (plus `behavioral-tests.md` on tests) |
| `internal/ui` | feature screens, state, workbench wiring, watchers, stateful ticket row wiring, and remaining UI/mixed tests | per-rule positive scopes in the follow-up section (plus `behavioral-tests.md` on tests) |
| `internal/ui/views` | state-independent ticket presentation helpers (status badges, indicators, row action menu, metadata, reader) | `controls.md`, `page-layout.md`, `ticket-files.md`, and `development.md` |
| `internal/ui/views/settings` | state-independent unified Settings section metadata, breadcrumb heading spec, and sub-navigation sidebar (Models, Ports, Repositories) | `controls.md`, `page-layout.md`, `sidebar.md`, and `development.md` |
| `internal/ui/widgets` | shared theme, controls, layout, modal, loading, alert, and scrollbar components | `controls.md` plus matching shared-component rules and `development.md` |

Rule paths now live in `.agents/rules/go/`. The initial review used
`project-manager-go/internal/ui/**/*.go` for the UI rules and module-wide
`development.md`; the follow-up section below narrows UI rules to positive
per-concern scopes, narrows `development.md` to UI preview-facing files, and
moves shared components into `internal/ui/widgets/`. The plugin matching check
confirms a core package source file activates `architecture.md`, while a UI
test activates `behavioral-tests.md` plus `development.md`.

At the initial split UI application code remained one `internal/ui` package;
the follow-up extracts shared widgets into `internal/ui/widgets`, pure ticket
presentation helpers into `internal/ui/views`, and GUI-free repository/pull
request tooling into `internal/repotools` and `internal/prtools`. Splitting the
remaining feature files into per-feature subpackages requires decomposing the
shared `appState` and its cross-file methods, so that remains a follow-up
refinement. Feature-level SQL still inside `internal/ui` is also pending
extraction into `internal/managementdb`; only the shared `store.go` helpers
moved in this change. Pure ticket and port tests moved with their packages,
while mixed UI/core tests remain in `internal/ui`.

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
| `go/sidebar.md` | `project-manager-go/**/*.go` | persistent ticket sidebar, destinations, Workspaces |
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

#### Phase 2: move UI under `internal/ui` (initial extraction)

All go-gui application code moved into `internal/ui`, including feature
screens, state, and tests; the root `main.go` calls `ui.Main()`. The
follow-up below then extracted shared theme/control/layout/modal/loading files
into `internal/ui/widgets/`. Splitting remaining feature files into per-feature
packages is still a follow-up: most screens attach methods to the shared
`appState` type, so that decomposition needs a separate state-boundary
refactor.

#### Rule scopes paired with the new packages (initial scopes; superseded by follow-up below)

- Initially re-scoped the six UI rules and `ticket-files.md` to
  `project-manager-go/internal/ui/**/*.go`; the follow-up replaces these with
  positive per-concern scopes.
- Added `.agents/rules/go/architecture.md` targeting the core packages, with
  durable guidance for domain values, storage/ticket formats, adapters, and
  Change Review logic.
- The follow-up narrowed `development.md` from `project-manager-go/**` to UI
  preview-facing files and moved shared component files into
  `internal/ui/widgets/`; file references in rule bodies were updated.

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

## Implementation outcome (initial extraction)

The core and UI package extraction, thin `main.go` entry point, and initial
rule re-scoping are implemented. The full Go test suite passes from the module
root, and the plugin matching check recorded the per-package activation sets at
that commit. A standalone real session reading
`internal/changereview/change_review.go` received only `architecture.md` and
`development.md`; reading the then-current `internal/ui/buttons.go` received
the UI rules, `ticket-files.md`, and `development.md`, confirming the delivery
path (session synthetic messages; the standalone run has no TUI, so the toast
visual itself was not observed).

Remaining follow-up after the follow-up section below: decompose feature
screens into per-feature packages if finer UI activation is needed, and extract
the remaining feature-level SQL from `internal/ui` into
`internal/managementdb`. The feature split requires first separating the
shared `appState`.

## Follow-up: widgets, views, service packages, and positive rule scopes

The initial package extraction left all seven UI rules scoped to
`project-manager-go/internal/ui/**/*.go`. Every UI source file and UI test
therefore still activated controls, loading, modal, page-layout, sidebar,
terminal, and ticket-file rules together, including pure helpers such as
`pr_tool_discovery.go`, `pull_request_worktree.go`, and `ticket_watcher.go`.
`development.md` also still matched every file under `project-manager-go/**`.

The follow-up uses only positive `paths:` patterns; the shared-path-rules
plugin was not changed and no exclusion syntax was added.

### Organization

The folder layout adapts the common SPA layering to Go packages:

- `components/` → `project-manager-go/internal/ui/widgets/` for shared,
  state-independent theme, controls, icons, menus, scrollbars, motion,
  components, alerts, loading regions, page/pane geometry, sidebar layout, and
  modal/wizard helpers.
- `views/` → `project-manager-go/internal/ui/views/` for state-independent
  ticket presentation helpers moved out of `internal/ui/ticket_views.go`:
  status labels/badges, session and blocked indicators, row action menu,
  metadata pairs/view, ticket reader header/body/column/items. Its
  `views/settings/` subpackage owns the unified Settings presentation:
  section ids/titles, `Settings / <section>` heading spec, visible sidebar
  heading, and sub-navigation sidebar for Models, Ports, and Repositories.
  Ports and Repositories sidebar shortcuts map to those same Settings sections
  instead of separate pages, so `internal/ui/settings.go` owns only the
  shared `appState` routing and page composition. Stateful ticket row/list
  wiring and `appState` session lookup remain in `internal/ui`.
- `services/` → `project-manager-go/internal/repotools/` for GUI-free
  repository tool discovery/parsing, launch specs, and executable resolution,
  and `project-manager-go/internal/prtools/` for pull request tool discovery,
  verified managed worktrees, package manager detection, and bounded
  Git/GitHub helpers (including the GitHub CLI runner). Existing core
  packages remain the other service/domain layers.
- `store/` → `internal/managementdb/` for persisted storage and `appState` in
  `internal/ui/` for UI-thread presentation state. Go cannot define methods on
  another package's type, so splitting `appState` into per-feature packages
  would require a separate state-boundary refactor; keeping the shared
  presentation store in `internal/ui` avoids duplicate stores or temporary
  compatibility packages.
- router/navigation → destination metadata in
  `internal/ui/widgets/destinations.go`, with `appState`-dependent route
  switching and breadcrumbs remaining in `internal/ui/navigation.go`.

Shared widgets moved into `project-manager-go/internal/ui/widgets/`:

- theme tokens and accents (`theme.go`, `chrome.go`)
- shared controls, icons, menus, scrollbars, motion, and components
  (`buttons.go`, `inputs.go`, `icons.go`, `menus.go`, `scrollbars.go`,
  `motion.go`, `components.go`, `toros_controls.go`, `alerts.go`)
- shared page/pane geometry and destination accents (`page_layout.go`,
  `second_sidebar.go`, `destinations.go`)
- loading regions (`loading_region.go`)
- modal frame and wizard helpers (`modal_component.go`, `modal_wizard.go`)

Feature screens, state ownership, watchers, and session workflows remain in
`internal/ui`. The app-state modal Escape dispatcher moved to
`internal/ui/modal_escape.go`; dropdown filter queries now use go-gui's
per-window state map instead of `appState`; product proposal progress rows stay
in `internal/ui/create_ticket.go`. `internal/ui/widgets_aliases.go`,
`internal/ui/views_aliases.go`, `internal/ui/repotools_aliases.go`, and
`internal/ui/prtools_aliases.go` preserve the short existing internal helper
names for application files and tests.

Further splitting `internal/ui` into feature subpackages was assessed and not
done: feature files attach methods to the shared `appState` and read its fields
directly, so a feature-package split requires a separate state-boundary
refactor. The widgets, views, and service-package extractions let rules target
cohesive folders and keep the remaining scopes as explicit positive file lists.

### Rule scopes

- `controls.md`: the `internal/ui/widgets/` and `internal/ui/views/` folders
  plus UI files that compose controls and pages.
- `loading-states.md`: shared `loading_region.go` plus UI files that render
  loading/refresh states or apply async results.
- `modals.md`: shared modal files/components, modal Escape routing, plus files
  that open or host modals.
- `page-layout.md` and `sidebar.md`: shared geometry/destination/views files
  plus their page, navigator, shell, and workbench callers.
- `terminals.md`: embedded terminal, tool-terminal, workbench, the locally
  patched go-term mouse file, and the PR worktree/tool launch file only.
- `ticket-files.md`: ticket views, ticket watcher, ticket browser/actions,
  sidebar/recent lists, workspace ticket loading, and session-status files
  only.
- `pull-request-tools.md`: the PR-specific `internal/prtools/` folder plus the
  UI PR tools/terminal callers. Shared `internal/repotools/` stays architecture
  scoped so generic repository tool discovery does not pull in PR-only
  guidance.
- `architecture.md`: the GUI-free core packages, including `internal/prtools/`
  and `internal/repotools/`.
- `development.md`: UI package (including `views/` and `widgets/`) and
  preview-facing entry/build/script/go-gui files instead of the whole Go
  module.
- `testing/behavioral-tests.md`: unchanged; UI test files now receive only this
  scoped rule plus `development.md`.

### Activation evidence

Using the plugin's `discoverRules` and `matchesPath` against the repository
rules:

| Representative path | Rules activated |
| --- | --- |
| `internal/ui/widgets/theme.go` | controls, development |
| `internal/ui/widgets/modal_component.go` | controls, modals, development |
| `internal/ui/widgets/loading_region.go` | controls, loading-states, development |
| `internal/ui/views/ticket_views.go` | controls, development, page-layout, ticket-files |
| `internal/ui/views/settings/settings.go` | controls, development, page-layout, sidebar |
| `internal/ui/theme_test.go` | development, behavioral-tests |
| `internal/ui/modal_escape.go` | development, modals |
| `internal/ui/ticket_views.go` | controls, development, ticket-files |
| `internal/prtools/pr_tool_discovery.go` | architecture, pull-request-tools |
| `internal/prtools/pull_request_worktree.go` | architecture, pull-request-tools, terminals |
| `internal/repotools/discovery.go` | architecture only |
| `internal/ui/ticket_watcher.go` | ticket-files, development |
| `internal/ui/ticket_management.go` | controls, loading-states, modals, ticket-files, development |
| `internal/ui/ports.go` | controls, loading-states, page-layout, development |
| `internal/ui/ports_editor.go` | controls, loading-states, development |
| `internal/changereview/change_review.go` | architecture only |
| `internal/ports/ports_test.go` | architecture, behavioral-tests |
| `project-manager-go/Makefile` | development |
| `docs/go-architecture.md` | none |

Validation: `go build ./...`, focused `go test ./internal/ui` runs for
widgets/modals/inputs/sidebar/navigation/tickets/create-and-batch/PR-tools/
repo-tools flows, and the shared-path-rules plugin tests passed. The plugin test
suite now loads the repository `.agents/rules/`, asserts representative
activation sets, and scans every repository Go test file to assert none
activates production UI rules. Scope drift becomes a failing test instead of a
manual-only check; tests added under a folder-scoped UI/service package will
fail until the scopes or test location are corrected.
