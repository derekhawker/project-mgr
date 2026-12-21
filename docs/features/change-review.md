# Change Review

## Context and entry

The existing app's ticket workbench includes **Change Review** between the
session tabs and Docs. Selecting it loads the selected ticket's verified
Workspace repository, compares the current checkout against
`origin/main`, `origin/master`, local `main`, or local `master`, and lists
committed branch changes plus staged, unstaged, and untracked working-tree
files. Selecting Change Review must not create, consume, close, or restart the
ticket's terminal sessions. See `docs/application-workflows.md` § 12.6,
`docs/ux/screen-change-review.md`, and
`app/src/views/workspace/change-review/`.

## Current Go implementation

Change Review is a non-closable workbench tab backed by the repository's
validated working directory for the selected ticket. Opening the tab shows
`Loading changes…`, then the selected repository heading with its comparison
target and short merge base, a searchable file navigator, and a diff pane. The
navigator lists changed files by alphabetical review layer (Agent assets,
Config / CI, Data / fixtures, Dependencies, Docs, Generated, Lockfiles, Other
changes, Source code, Tests). Source code is selected and expanded by default
when populated; otherwise the first populated layer is selected. Clicking a
layer selects it, Shift-click toggles additional layers, and the disclosure
control expands or collapses its file tree. Branch changes render directly,
local changes sit under an expanded `Local changes (N)` group, folders start
expanded, multiple repositories have headings, and search matches file paths
within the selected layers.

Files are classified with the Tauri contract's path-only baseline and ordered
Workspace rules, including `linguist-generated` attributes at `HEAD`, explicit
Claude plugin component manifests, generic JSON fallback, and matching
Workspace rules. Right-clicking a file or folder opens a category menu that
shows the effective inherited override, sets a file or directory override, or
clears a direct override. Overrides are stored per Workspace in
`change-review-overrides.json`.

The **Rules** popover shows the effective rules YAML, rule load errors,
discovery progress and errors, and a **Rediscover rules** action. When a
Workspace has no saved rules, opening Change Review starts one asynchronous
OpenCode discovery using the configured default model with all tools and
permissions denied, a strict-JSON path inventory prompt, one validation repair
attempt, and deletion of the temporary OpenCode session. Validation never
writes rules; the preview modal lists category counts and examples with the
proposed YAML and only **Replace Workspace rules** writes
`workspace-rules/<workspaceID>/change-review.json` after explicit acceptance.
Acceptance reloads the review and reports refresh failures without losing the
saved rules.

The diff pane shows the selected file's red/green patch in unified or split
layout; **Split diff** is a persisted preference stored with the navigator
width in the `presentation_preferences` setting while preserving unknown
preference fields. Tracked files fetch a full-context Git patch up to the 1 MiB
input/base/output and 20,000-line limits, retaining the compact diff and
showing an inline error when full context is unavailable. Untracked files use
their already-complete text patch. Unavailable or binary diffs show **Diff
unavailable** with the backend reason. **Viewed** saves per ticket, repository,
and `HEAD` state in the shared SQLite store, resets viewed marks when `HEAD`
changes, and collapses the file when marked viewed.

Docs and Change Review share one persisted file-navigator width (default 285,
clamped 120–600). Dragging or keyboard-resizing either divider updates the
shared width; saves are debounced and serialized, and save failures show a
dismissible app notice.

## Remaining limits and verification

The ticket-work command currently requires exactly one verified repository per
Workspace, although the Change Review UI and rule model handle multiple
repositories. The diff pane renders one selected file at a time rather than
the Tauri virtualized multi-file scroll list; selecting a file replaces the
diff instead of scrolling a combined view. Pull Requests read-only review is
not implemented yet; the review data shapes and layer/override rules remain
compatible with that future destination.

Isolated temporary checks covered preference parsing/serialization (including
unknown fields, clamping, and trailing-data rejection), classification,
branch/staged/unstaged/untracked collection, Git comparison and merge base,
full-context limits, Viewed persistence, rules save/load classification,
file/directory override precedence, and unified/split diff parsing. A headless
render check covered the Change Review panel in unified and split modes.
Native visual review, interactive discovery against OpenCode, and focused
permanent tests remain pending user usability review.
