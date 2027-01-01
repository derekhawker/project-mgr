# Change Review

## Availability and comparison

- Show **Change Review** only for a selected workspace or task with at least one
  associated repository.
- Compare each repository against its remote default branch when that branch is
  `main` or `master`; if unavailable, use local `main` or `master`. Use a
  conventional two-way diff, not a three-way merge.
- Prefer `origin/HEAD` when it points to `origin/main` or `origin/master`; if
  that symbolic ref is missing or unusable, try `origin/main` and then
  `origin/master`. If neither remote ref exists, try local `main`, then local
  `master`. Show whether the selected ref is remote or local for each repository.
- Include committed divergence from the selected base and staged, unstaged,
  and untracked working-tree changes across all owner repositories.
- For a ticket worktree, review the ticket worktree only for the repository it
  belongs to; review other associated repositories at their recorded checkouts.
  Keep each repository's comparison error separate so one unavailable base
  does not hide other changes.

## Layout

Use compact shared controls and the neutral gray workspace screen. Reserve
C64-inspired color for selected file rows and focus indicators. Keep the
Workspace masthead visible above the selected tab; keep toolbar actions grouped
without crowding, and the changed-file list visually distinct from the diff
surface. Use the shared whole-CSS-pixel
[spacing weights](../../app/packages/ui-lib/spacing.md) for file rows, toolbar
gaps, and diff-pane insets. Verify the visual layout on Wayland.

Use a continuous changed-file list beside a scrollable multi-file diff:

```text
┌ Upgrade tonic-one · Change Review · 2 repos · 14 files changed ─┐
│ agentic-frontend · Compare with: origin/main · merge base 1a2b3c4d │
│ [Refresh] [Rules] [Split diff]                                    │
├────────────────────────┬───────────────────────────────────────────┤
│ Search changed files…  │ [Viewed progress] 3 of 14 viewed          │
│ [ ] Unviewed only      │ [Previous] [Next] [Next unviewed]         │
│ All changes 14         │ package.json  M · Committed modification  │
│ ▾ Config / CI 3        │ +4 −2  [Viewed] [Full file] [copy] [open] │
│   package.json         │   - old dependency                        │
│ ▾ Source code 5        │   + updated dependency                    │
│   src/client.ts        │ src/client.ts  M · Unstaged modification  │
│   tonic-one (6)        │ +10 −3 …                                  │
└────────────────────────┴───────────────────────────────────────────┘
```

- Keep every repo and changed file discoverable in the list; do not require
  switching a repo filter to reveal other changes.
- Group each repository's paths in an initially expanded, collapsible folder
  tree with a folder icon beside each folder name. Show just the filename in
  each row with its Git status badge. Pad file rows to start at the same
  indentation as sibling folders and let the filename control fill the remaining
  width so names stay aligned and do not clip. Directory rows use compact 1px
  vertical button padding with 11px chevron/folder icons; nested rows show one
  subtle full-height 1px vertical guide per ancestor level. Keep navigator
  horizontal insets tight: do not stack outer, scroll-list, layer-files, or
  tree-row left padding, and start first-level directory/file content within 8px
  of the navigator pane. Navigator rows omit changed-line counts and per-row
  Viewed controls to preserve sidebar space. For
  multiple repositories, label each group; for a single repository, the toolbar
  identifies the group. The toolbar shows the selected repository, file count,
  comparison target, and short merge base; its repository path is available
  without repeating it in the list.
- Show a loading status while the review is being gathered; do not show an
  empty-repository message or a file-selection prompt until loading finishes.
  Switching away keeps the terminal available and stale results must not replace
  a later review.
- Provide an explicit **Refresh** action in the Change Review header and route
  the workbench refresh action to it while Change Review is active. Preserve
  selection where possible and report refresh errors without discarding the
  displayed review.
- The file navigator has a draggable, keyboard-adjustable 8px divider with a
  panel-grey handle. Its width is shared with Docs and restored when the app
  restarts.
- Render all visible files as one continuous, vertically scrollable diff with
  sticky/clear file headers and a pinned header for the current file. Selecting
  a file in the navigator scrolls to and pins its section; do not replace the
  rest of the diff with a single selected file. Manual scrolling, including
  keyboard scrolling while the diff has focus, moves the pinned header to the
  file at the top of the viewport without changing the navigator selection.
  Render tabs as aligned spaces rather than missing-glyph boxes. Name each file
  once in its header and avoid repeated diff-library headers.
- Show a Viewed progress indicator with `N of M viewed`, previous/next file
  navigation, and **Next unviewed** navigation. Choosing a file scrolls to and
  pins its header. Marking a file viewed hides its diff body while keeping its
  header; unchecking **Viewed** restores the body.
- Hide large changes by default when the changed-line count (additions plus
  deletions) exceeds 500, regardless of total file length. Keep the file header
  and show a notice with the changed-line count and **Show diff**; turning on
  **Full file** also reveals a hidden large change.
- Keep the continuous diff responsive as reviews grow by virtualizing its rows:
  layout only rows near the viewport and scroll to files by row index. Cache
  parsed diffs and derived statistics so ordinary navigation and header updates
  do not reparse every file.
- Keep the session tabs available; switching destinations never closes or stops
  a terminal. Do not add a Back button.
- Make each repository's comparison target visible and allow a conventional
  unified/split presentation. Remember the selected presentation across tab
  switches and application restarts; use unified by default.
- Show line-change counts (`+N −M`) in each file header's metadata and as
  totals in the panel summary when file statistics are available; omit them
  from navigator rows.
- Standalone Pull Request review reuses this shared panel read-only rather than
  duplicating the navigator, layers, search, Viewed state, split/continuous
  virtualized diff, full-context loading, or notices. It hides workspace-only
  Refresh, Rules, and file/folder context menus. The outer Pull Request page
  retains Back, title, Refresh changes, loading, refreshing, and error states.
  Pull Request Viewed marks are local to the review in memory, toggle without
  persistence, and survive a same-PR refresh by path. Its comparison line shows
  the base ref with short ID and the short merge base. Full file context expands
  merge-base-to-head using the hardened PR inspection environment with the same
  size, line, UTF-8, and binary guards. Navigator geometry is panel-aware: the
  PR review page uses its page content width beside the persistent ticket
  sidebar, while workspace Change Review and Docs subtract the persistent
  ticket sidebar width; the sidebar never collapses to a gutter.
- Show category accordion groups in alphabetical order, each containing its
  normal file tree. Show branch files directly, without a redundant Branch
  changes group; retain the Local changes group when present. Keep empty
  groups visible with a zero count but disable selection and expansion. Select
  and expand all populated categories by default on each visit, with an **All
  changes** control above the groups. A normal click selects only that layer;
  Shift-click adds/removes layers. Use a separate disclosure control to
  expand/collapse a group's file tree without changing selection. Search matches
  file paths across every layer and ignores the category selection, showing a
  scope line and match count instead of repeating empty messages. Each changed
  file belongs to exactly one category, determined by ordered path rules;
  category selection does not change its **Viewed** state. A compact **Rules**
  control opens a popover with readable custom and Workspace rules, saved
  overrides, discovery state, and collapsed effective YAML.
  During discovery, keep the popover height, scroll position, and controls
  stable; show progress and a **Cancel**/cancel-discovery control that cancels
  the request. Do not auto-open a modal when discovery completes; mark **Rules**
  with a **New** badge and offer **Review…**. Preview proposed rules and sample
  classifications, then confirm before replacing saved Workspace rules.
  Discovery runs asynchronously and never blocks the diff. Source code
  recognizes these extensions: `.rs`, `.go`, `.js`, `.jsx`, `.mjs`, `.cjs`,
  `.ts`, `.tsx`, `.mts`, `.cts`, `.css`, `.scss`, `.sass`, `.less`, `.html`,
  `.htm`, `.vue`, `.svelte`, `.astro`, `.py`, `.pyi`, `.java`, `.kt`, `.kts`,
  `.swift`, `.c`, `.h`, `.cc`, `.hh`, `.cpp`, `.hpp`, `.cxx`, `.hxx`, `.cs`,
  `.fs`, `.fsx`, `.php`, `.rb`, `.r`, `.scala`, `.sc`, `.clj`, `.cljs`, `.cljc`,
  `.ex`, `.exs`, `.erl`, `.hrl`, `.hs`, `.lhs`, `.lua`, `.sql`, `.pl`, and
  `.pm`. Classification uses paths, never diff contents. The fixed baseline
  prioritizes lockfiles and generated paths, Agent assets, explicit
  data/fixture paths, tests, docs, config/CI, and dependency manifests.
  Matching Workspace rules can classify source-extension paths and paths that
  would otherwise receive only the late generic JSON data fallback; lockfiles
  and other specific baseline categories remain ahead of Workspace rules.
  Unmatched source paths and other paths use their fallbacks. Custom path rules
  apply before saved file/folder overrides and baseline classification, and new
  custom rules are prepended with highest priority. Workspace-specific rules
  are ordered additions and never remove changed files from the review.

## Custom rules

- Choosing a category from a file or folder context menu opens the new-rule
  editor; it does not silently write a path override. The menu shows the
  current category, matching rule, and saved override for context.
- The editor lets the user choose the category and all repositories or one
  verified repository, edit the generated wildcard pattern, and add an optional
  rationale. It shows wildcard syntax and help examples, a readable preview of
  how the rule will appear, the changed files that currently match, a warning
  when the target does not match, and the YAML form.
- Support `*` within a path segment, `**` across folders (including `**/` for
  zero or more leading folders), `?`, character classes, and `{a,b}`
  alternatives. Literal filenames containing wildcard characters are escaped.
- Saving validates the pattern and repository, prepends the rule, reloads the
  review, keeps the target file selected, and reports the saved rule with
  **Undo**. Invalid input shows an inline error and leaves the editor open.
- In the Rules popover, list custom rules in priority order with **Edit** and
  **Remove**, and keep the undo notice visible inside the popover while it is
  open. Removing or undoing restores the previous ordering and classification.

## Diff and file cases

- Show each file header with a status badge and concise plain-language detail,
  `+N −N` diff metadata, repository name when multiple repositories exist,
  **Viewed**, an on-demand **Full file**/**Changes only** toggle for reviewable
  tracked text files, and copy/open path actions. Keep the detail, path, and
  metadata on one line without wrapping: shorten status details for display
  (`Committed new`, `Unstaged edit`, and so on) and truncate long paths from
  the front so the filename remains visible. When the diff pane is too narrow
  for one line, stack metadata and actions onto following rows and truncate
  long detail text with an ellipsis, keeping the path, repository context, and
  status detail readable instead of collapsing or wrapping them. Copying uses
  the repository-relative path; opening reveals its containing folder without
  modifying it.
- Show file statuses for modifications (`M`), additions (`A`), deletions (`D`),
  renames (`R`), copies (`C`), type changes (`T`), untracked (`U`), and
  conflicts (`!`), distinguishing committed, staged, unstaged, mixed, and
  untracked states in the detail text. Renames name the old path and diff
  against both paths so they do not appear as full-file additions.
- Use the light workspace screen palette for the diff, color additions and
  removals distinctly, show line numbers and align split changes. Full file
  context is on-demand via the per-file toggle; the compact diff remains the
  default. Untracked text already appears in full. Wrap long lines to the
  available width; line-number gutters scroll and resize with their rows, and
  split rows stay aligned when either side wraps. If the file or patch exceeds
  1 MiB or the patch exceeds 20,000 lines, show the error and retain the compact
  diff rather than loading an oversized view.
- Change Review is an app destination, not a terminal. It does not consume a
  terminal tab or take over terminal lifecycle.
- Include untracked, non-ignored text files in the changed-file list and show
  their contents as additions. Keep binary or otherwise unreadable files listed
  with a clear indication that no text diff is available.
- Include all changes reported by Git, including generated files; do not infer
  generated status or filter files by naming convention. Git-ignored files are
  not part of the review.
- Keep merge-conflicted files in the list. Keep conflict handling simple: do not
  add a separate conflict-resolution or stage-viewing interface. Change Review
  stays read-only: do not add staging, discard, or commit actions.
- If no remote or local `main`/`master` ref can be resolved for one repository,
  keep that repository and working-tree changes visible, show the comparison
  error for that repository, and allow review of other repositories to continue.
