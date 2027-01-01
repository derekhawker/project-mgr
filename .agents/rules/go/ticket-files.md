---
paths:
  - "project-manager-go/internal/ui/views/**/*.go"
  - "project-manager-go/internal/ui/ticket_watcher.go"
  - "project-manager-go/internal/ui/ticket_management.go"
  - "project-manager-go/internal/ui/ticket_actions.go"
  - "project-manager-go/internal/ui/ticket_views.go"
  - "project-manager-go/internal/ui/ticket_status.go"
  - "project-manager-go/internal/ui/ticket_auto_archive.go"
  - "project-manager-go/internal/ui/work_ticket.go"
  - "project-manager-go/internal/ui/workspaces.go"
  - "project-manager-go/internal/ui/workspaces_page.go"
  - "project-manager-go/internal/ui/workspace_counts.go"
  - "project-manager-go/internal/ui/recent.go"
  - "project-manager-go/internal/ui/recent_tickets_page.go"
  - "project-manager-go/internal/ui/sidebar.go"
  - "project-manager-go/internal/ui/main.go"
  - "project-manager-go/internal/ui/workflow.go"
---

# Go ticket files and watching

- Treat `workspace-tickets/` as externally editable: the Go app must watch it
  recursively with `fsnotify`, add watches for newly created subdirectories,
  and treat `.md` create/write/remove/rename events as refresh triggers. Coalesce
  bursts with a short minimum delay (250ms) and a maximum interval since the
  last refresh (1s), then refresh on the UI thread.
- A filesystem refresh updates the selected Workspace's active or archived
  ticket list, Workspace outstanding-ticket counts, and the session-backed
  sidebar/Workspaces panels. `refreshTickets` must keep the selected ticket when
  it is still present in the current scope and clear selection when it was
  archived, restored, moved, or removed.
- Never let a ticket refresh supersede an in-progress initial Workspace load:
  that load owns `workspaceCheckout` and `pendingWorkName`. Defer
  `refreshTickets` into `pendingTicketRefresh` and consume it after
  `applyWorkspaceLoad`; keep Workspace counts and recent-ticket refreshes
  independent. An Active/Archived scope switch is not an initial Workspace load.
- Track directory watches and retry failed subtree watches; reconcile with a
  refresh after a retry attaches watches because edits may have occurred while
  the subtree was unwatched.
- The Tickets browser lists every active `.md` ticket, including sessionless
  drafts. The sidebar Recent list and Workspaces ticket disclosures are
  intentionally session-backed (`HasWorkSession`, excluding done/cancelled), so
  do not apply that filter to the ticket browser.
- Stop the watcher in `OnCloseRequest` and do not let queued refresh callbacks
  mutate state after the watcher has stopped.
- Derive ticket sidebar/list OpenCode session indicators and active-session row
  actions from live OpenCode reconciliation keyed by exact `work_session_id`,
  not from `opencode-status` frontmatter. Go never writes that status field for
  runtime updates; stale persisted values can contradict the live session.
  Poll into presentation state without rewriting ticket Markdown, and expose
  `reconnecting`/`unknown` when live evidence is unavailable.
