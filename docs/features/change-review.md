# Change Review

## Context and entry

The existing app's ticket workbench includes **Change Review** between the
session tabs and Docs. Selecting it loads every verified Workspace repository
for the selected ticket, compares each checkout (or the ticket worktree for
the repository it belongs to) against `origin/main`, `origin/master`, local
`main`, or local `master`, and lists committed branch changes plus staged,
unstaged, and untracked working-tree files. Selecting Change Review must not
create, consume, close, or restart the ticket's terminal sessions. See
`docs/application-workflows.md` § 12.6, `docs/ux/screen-change-review.md`, and
`app/src/views/workspace/change-review/`.

## Current Go implementation

Change Review is a non-closable workbench tab. Opening it shows
`Loading changes…`, then a compact summary with repository count, file count,
line-change totals when statistics are available, the selected repository's
comparison target and short merge base, **Refresh**, **Rules**, and **Split
diff**. The ticket worktree applies only to the repository that owns it; other
repositories review their recorded checkout paths. Each repository keeps its own
comparison error if its base cannot be resolved.

### Navigator and layers

The navigator lists changed files by alphabetical review layer (Agent assets,
Config / CI, Data / fixtures, Dependencies, Docs, Generated, Lockfiles, Other
changes, Source code, Tests). Every populated layer is selected and expanded
by default on each visit, with an **All changes** control above the groups.
Clicking a layer selects only that layer, Shift-click adds or removes layers,
and the disclosure control expands or collapses a group without changing
selection. Branch changes render directly, working-tree changes sit under an
expanded `Local changes (N)` group, folders start expanded, and multiple
repositories have headings.

Search matches file paths across every layer, ignoring the layer selection,
and shows a scope line with the match count. Empty layers stay visible with a
zero count and disabled selection; the navigator avoids repeating a
"no matching files" message in every group. An **Unviewed only** filter hides
viewed files. Navigator file rows omit changed-line counts and per-row Viewed
checkboxes to preserve space; summary totals and diff headers keep line counts,
and the header keeps the Viewed toggle. Folder rows use compact 1px vertical
button padding with 11px chevron/folder icons, and nested tree rows draw one
very subtle full-height 1px vertical guide per ancestor level. Horizontal
navigator space stays tight: the outer inset is 4px, the scroll list and
layer-files column add no extra left padding, and root directory/file content
starts within 8px of the navigator pane so the first directory is not pushed
right by stacked insets. The shared navigator resize handle is a grabbable 8px
target in both Change Review and Docs.

File rows and headers show Git statuses (`M`, `A`, `D`, `R`, `C`, `T`,
untracked `U`, or conflict `!`) with a plain-language detail such as
`Committed modification`, `Unstaged modification`, `Staged deletion`,
`Committed rename from <old path>`, `Untracked file`, or `Merge conflict`.
The backend keeps the full detail; file headers display concise single-line
labels such as `Committed new` or `Unstaged edit`. Renames keep the old path
for diff generation so review shows the rename rather than a full-file
addition. File rows indent to the same content start as sibling folders at
their tree level, and their filename control fills the remaining width. Each
file header keeps its path, detail, metadata, and
actions on one line, truncates long paths from the front to preserve the
filename, and stacks metadata and actions onto following rows on a narrow diff
pane, truncating long detail text with an ellipsis so the path, repository
context, and status detail stay readable.

### Classification and rules

Files are classified with the Tauri contract's path-only baseline, saved
Workspace rules, and ordered custom path rules. Baseline classification
includes `linguist-generated` attributes at `HEAD`, explicit Claude plugin
component manifests, generic JSON fallback, and matching Workspace rules.
Custom path rules run before legacy exact file/folder overrides and before
baseline classification, so a rule can mark any path as any category. Custom
rules are stored per Workspace in schema v1
`<app-data>/workspace-rules/<workspaceID>/change-review-path-rules.json`
(`pathPatternRule{ID, RepositoryID, Pattern, CategoryID, Rationale}`); new
rules are prepended as highest priority. Legacy overrides remain stored in
`change-review-overrides.json`.

Right-clicking a file or folder opens a category menu that shows the current
category, the matching custom rule, and any inherited saved override. Choosing
a category opens the **Add Change Review rule** editor rather than writing an
override directly. The editor lets the user choose the appearance category,
all repositories or one verified repository, a wildcard pattern, and an
optional rationale. It shows wildcard help and examples, a live readable
rendering of the rule as it will appear, the changed files that currently
match, a warning when the pattern does not match the target, and the YAML
form. Saving prepends the rule, reloads the review, selects the target file,
and reports the result with **Undo**; invalid patterns or repositories are
rejected with an inline error. The **Rules** popover lists custom rules in
order with **Edit** and **Remove**, lists saved path overrides with removal,
and keeps an undo notice visible inside the popover while it is open.

The **Rules** popover emphasizes readable rules rather than raw YAML. It shows
discovery progress in a fixed status line with stable rediscover/cancel
controls, readable errors, custom and saved Workspace rules, and collapses the
effective YAML behind **Show effective rules (YAML)**. When a Workspace has
no saved rules, opening Change Review starts one asynchronous OpenCode
discovery using the configured default model with all tools and permissions
denied, a strict-JSON path inventory prompt, one validation repair attempt, and
deletion of the temporary OpenCode session. Validation never writes rules;
discovery completion is quiet and marks **Rules** with a **New** badge
instead of opening a modal. **Review…** opens the proposal preview modal with
category counts, examples, and proposed YAML; only **Replace Workspace rules**
writes `workspace-rules/<workspaceID>/change-review.json` after explicit
acceptance. Discovery can be canceled from the popover or its footer using
request context cancellation; cancellation leaves saved rules untouched.

### Shared read-only Pull Request review

Standalone Pull Request review reuses this Change Review panel in read-only
mode instead of keeping a separate diff UI. The Pull Request page retains its
own Back, title, Refresh changes, loading, refreshing, and error states, while
the embedded panel provides the shared header summary and comparison line,
navigator, layers, search, local Viewed toggle, split/continuous virtualized
diff, file headers with line counts, full-context loading, and notices.
Workspace-only **Refresh**, **Rules**, and file/folder context menus are hidden.
Pull Request Viewed state is local to the open review: toggles live in
memory without persistence and survives a same-PR refresh by path. The
comparison line shows the base ref with short ID and short merge base. Full
context expands the merge-base-to-head comparison using the hardened Pull
Request Git inspection environment with the same 1 MiB/20,000-line, UTF-8, and
binary guards as ticket review. Navigator and splitter geometry are
panel-aware: workspace Change Review subtracts the ticket sidebar width when
the sidebar is visible (ticket work pages collapse it to a 24px gutter), while
standalone Pull Request review uses full-page width minus page content padding.

### Continuous diff and verification state

The diff pane renders all visible files as a continuous, vertically scrollable
sequence of diff sections. A pinned header identifies the current file, and a
toolbar shows Viewed progress, **Previous**, **Next**, and **Next unviewed**.
Navigator selection scrolls to and pins that file's header. Manual scrolling
moves the pinned header to the file occupying the top of the viewport while
keeping navigator selection unchanged. Clicking the diff focuses it for
keyboard scrolling with the Up/Down arrow keys and Page Up/Down; Home/End jump
to the top or bottom when the diff list itself holds focus. Diff text renders
tabs as aligned spaces at four-column tab stops. Each file
header shows a status badge and detail, `+N −N` diff statistics, the repository
name when multiple repositories are present, **Viewed**, **Full file** or
**Changes only**, and copy/open path actions. Copying places the
repository-relative path on the clipboard; opening reveals its containing
folder in the system file manager without modifying the file. File headers and
the panel summary include `+N −M` line counts when available; navigator rows
omit them.

The diff renders in unified or split layout; **Split diff** is a persisted
preference stored with the navigator width in the `presentation_preferences`
setting while preserving unknown preference fields. The continuous diff is a
virtualized `gui.VirtualList`: a cached plan flattens visible files into header,
hunk, line/split, notice, and separator rows, and only rows near the viewport
are built and laid out. Parsed hunks, statistics, and split rows are cached per
file and source variant, heights are invalidated when the plan changes, and
file selection scrolls by row index through `ScrollToIndex`. Full file context
is on-demand per file: **Full file** fetches a full-context Git patch up to the
1 MiB input/base/output and 20,000-line limits, retaining the compact diff on
error or when the file is too large; untracked files already show their
complete text patch. Unavailable or binary diffs show **Diff unavailable** with
the backend reason. **Viewed** saves per ticket, repository, and `HEAD` state
in the shared SQLite store, resets viewed marks when `HEAD` changes, and hides
the file's diff body while keeping its header; unchecking **Viewed** restores
the body. Marking all visible files viewed completes the Viewed progress.
Changes exceeding 500 changed lines (additions plus deletions) are hidden by
default with a changed-line count and **Show diff**; turning on **Full file**
also reveals a hidden large change. The threshold uses changed lines rather
than total file length, so a large file with a small edit stays visible.

**Refresh** reloads repositories, rules, and path rules explicitly while
preserving the current review visit selection where possible; the workbench's
refresh action routes to the same refresh when Change Review is active.

Docs and Change Review share one persisted file-navigator width (default 285,
clamped 120–600). Dragging or keyboard-resizing either divider updates the
shared width; saves are debounced and serialized, and save failures show a
dismissible app notice.

## Remaining limits and verification

The ticket-work creation command still requires exactly one verified
repository per Workspace, although Change Review loads and displays every
verified Workspace repository. Pull Request review reuses the shared panel
read-only; its Viewed marks are intentionally in-memory only, unlike persisted
ticket-scoped Change Review Viewed state.

Permanent focused tests in `project-manager-go/change_review_test.go` cover
multi-repository comparison paths, branch and working-tree statuses and
details (including renames and staged changes), strict path-rule decoding,
custom-rule precedence and validation, escaped literal patterns, legacy
override precedence, per-repository Viewed state, source-specific full context
for multiple repositories, canceled discovery, and a headless UI workflow
covering default layers, **All changes**, cross-layer search, the rule editor
preview and save, undo, next-unviewed navigation, and the full-context toggle.
`project-manager-go/change_review_usability_test.go` adds focused coverage for
Viewed hiding and restoring the diff body, changed-line large-change hiding and
**Show diff**/**Full file** reveal, single-line/compact header layout and path
or detail truncation, navigator indentation, full-height guides, compact folder
padding, filename sizing, stale-height handling after an empty pane, split-mode
plan rebuilding, and bounded layout work for a 5,000-line virtualized diff.
`pull_request_review_ui_test.go` covers the shared read-only Pull Request panel,
hidden workspace-only controls, omitted row counts and viewed toggles, local
in-memory Viewed behavior, summary and header line counts, the wide splitter
handle, top-level page navigator geometry, and merge-base-to-head Pull Request
full-context expansion.
Existing preference, classification, diff parsing, rules, and override checks
remain. Native visual review, interactive discovery against OpenCode, and user
usability review in the preview remain pending.
