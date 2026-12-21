# Feature log

Go replacement checklist: add abilities as they are discovered in the current
application. A check means the Go ability is implemented and verified, not just
that a related screen exists. Links provide entry points and workflow context.
This inventory is incomplete and grows throughout development.
The first ten identified follow-up tasks, Change Review, and the newest ten
feature batch are recorded in [next Go feature tasks](features/next-go-journeys.md).
All are implemented in the Go preview candidate with permanent focused
headless/backend tests and remain unchecked pending user usability review and
native visual checks.

## Next ten feature batch (implemented, pending validation)

The following abilities are recorded in
[next Go feature tasks](features/next-go-journeys.md) and implemented in the Go
preview candidate with permanent focused backend/headless tests. They remain
unchecked pending user usability review and native visual checks:

- [ ] Edit a ticket's project label from ticket navigation, with discovered
  labels, filtering, custom creation, and atomic front-matter updates.
- [ ] Rename a Workspace from its ticket heading while synchronizing matching
  ticket labels and rolling back on failure.
- [ ] Delete a Workspace through a two-step modal that archives tickets safely
  first, then removes only its SQLite record and associations.
- [ ] Soft-delete selected repositories from the catalog in a multi-select flow,
  retaining files and Workspace associations and suppressing rediscovery.
- [ ] Inspect and filter listening TCP ports, expand process details, and stop a
  single verified process.
- [ ] Clone a GitHub repository from a URL into the repository library while
  creating a Workspace.
- [ ] Warn and let the user acknowledge when a ticket worktree cannot be
  verified before opening its work session.
- [ ] Browse GitHub Pull Requests with repository/scope selection, persisted
  filters, paging, and search-limit handling.
- [ ] Open a standalone read-only Pull Request diff pinned to its verified
  base/head commits.
- [ ] Surface pending OpenCode permissions and forms across tracked sessions and
  on the work page.

## Application shell and navigation

- [ ] Navigate between Workspaces and the other application destinations.
- [ ] Find session-backed tickets in Recent and open their work sessions.
- [ ] See each Workspace's outstanding ticket count in navigation.
- [ ] Start new work using the Create menu.
- [ ] Select and copy static text cleanly; labels inside clickable controls
  remain non-selectable under the current toolkit.

## Workspace tickets and workbench

- [ ] [Select a Workspace and read one of its tickets](features/workspace-tickets.md).
- [ ] Use the ticket browser and work page at narrow window widths.
- [ ] Refresh the selected Workspace's ticket list while retaining context.
- [ ] Choose an active-ticket sort order: Status, Recently modified, or Title.
- [ ] Browse and read archived tickets in the selected Workspace.
- [ ] Choose and retain a separate sort order for archived tickets.
- [ ] Use **Create and start work** to create a ticket and open its work session.
- [ ] Create and review a ticket draft without starting work.
- [ ] Choose the default model used for new ticket sessions.
- [ ] Start or resume work on a ticket from its Workspace.
- [ ] Cancel an eligible ticket without deleting its conversation.
- [ ] Restore a cancelled archived ticket as a draft.
- [ ] Open a dedicated ticket work page from a ticket link or Work/Resume and
  return to the ticket browser without stopping its session.
- [ ] Use interactive sessions, terminals, Tools, Docs, and Change Review.
- [ ] [Review committed and working-tree changes in Change Review](features/change-review.md)
  across every verified repository: comparison target and merge base,
  branch/local grouping, file statuses and metadata, global search across
  hidden layers, all-populated-layer defaults with **All changes**, explicit
  refresh, and alphabetical layer trees with click/Shift-click selection.
- [ ] Read virtualized continuous multi-file unified or split diffs with
  navigation, keyboard scrolling, one-line adaptive file headers, a
  scroll-tracked pinned header, Viewed progress and **Next unviewed** (viewed
  files hide their diff body), default hiding for changes over 500 changed
  lines with **Show diff**, per-file on-demand full context, copy/open path
  actions, persistent Viewed state, a folder-aligned navigator, and a shared
  resizable Docs/Change Review navigator width with diff mode remembered across
  restarts.
- [ ] Add, edit, remove, and undo readable wildcard category rules from a file
  or folder category choice with live appearance/match preview, wildcard help,
  and repository scope; inspect quiet discovery progress, cancel discovery,
  rediscover, preview, and explicitly accept Workspace rules, or remove saved
  path overrides.
- [ ] Read a ticket in its own work-page tab beside Docs, with a single-block
  terminal loading skeleton while its session opens.
- [ ] Open external tools and run discovered repository commands from the
  ticket browser and work page with matching labels.
- [ ] Create multiple tickets from one idea with recoverable partial saves.
- [ ] Edit a ticket's project label from ticket navigation.
- [ ] Manage Workspace lifecycle actions, including rename and safe deletion.

## Quick Requests

- [ ] Create, open, and manage Quick Requests.
- [ ] See Quick Requests under generated short titles in the sidebar.
- [ ] Search Quick Request titles on the Quick Requests page.

## Other destinations

- [ ] [Browse registered repositories and see their enabled state](features/repository-catalog.md).
- [ ] Search registered repositories by name or path.
- [ ] Refresh the repository catalog without changing it.
- [ ] Browse repositories grouped by saved directories and manage the catalog.
- [ ] Enable or disable a registered repository.
- [ ] Add repository directories and discover their repositories safely.
- [ ] Remove registered repositories from the catalog without touching files or
  Workspace associations.
- [ ] Browse GitHub Pull Requests and review their changes.
- [ ] Inspect listening ports and manage selected processes.
