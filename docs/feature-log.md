# Feature log

Go replacement checklist: add abilities as they are discovered in the current
application. A check means the Go ability is implemented and verified, not just
that a related screen exists. Links provide entry points and workflow context.
This inventory is incomplete and grows throughout development.
The first ten identified follow-up tasks and the current upcoming batch's entry
points are recorded in [next Go feature tasks](features/next-go-journeys.md).
They are implemented in the Go preview candidate but remain unchecked here
pending user usability review and focused automated tests. Change Review is
also implemented in the same candidate and remains unchecked pending that
review and focused tests.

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
- [ ] [Review committed and working-tree changes in Change Review](features/change-review.md):
  comparison target and merge base, branch/local grouping, search, and
  alphabetical layer trees with click/Shift-click selection.
- [ ] Inspect, rediscover, preview, and explicitly accept Workspace Change
  Review rules, or set and clear file/folder category overrides.
- [ ] Read unified or split diffs with full-context loading and persistent
  Viewed state, and resize the shared Docs/Change Review navigator width
  with the diff mode remembered across restarts.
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
