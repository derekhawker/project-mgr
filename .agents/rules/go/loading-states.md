---
paths:
  - "project-manager-go/internal/ui/widgets/loading_region.go"
  - "project-manager-go/internal/ui/batch_tickets.go"
  - "project-manager-go/internal/ui/change_review_prefs.go"
  - "project-manager-go/internal/ui/change_review_ui.go"
  - "project-manager-go/internal/ui/create_ticket.go"
  - "project-manager-go/internal/ui/docs.go"
  - "project-manager-go/internal/ui/main.go"
  - "project-manager-go/internal/ui/model_state.go"
  - "project-manager-go/internal/ui/newwork.go"
  - "project-manager-go/internal/ui/pending_inputs.go"
  - "project-manager-go/internal/ui/ports_editor.go"
  - "project-manager-go/internal/ui/ports.go"
  - "project-manager-go/internal/ui/pull_requests.go"
  - "project-manager-go/internal/ui/pull_request_tools.go"
  - "project-manager-go/internal/ui/quick_requests.go"
  - "project-manager-go/internal/ui/recent.go"
  - "project-manager-go/internal/ui/recent_tickets_page.go"
  - "project-manager-go/internal/ui/repositories.go"
  - "project-manager-go/internal/ui/repository_page.go"
  - "project-manager-go/internal/ui/repo_tools.go"
  - "project-manager-go/internal/ui/settings.go"
  - "project-manager-go/internal/ui/sidebar.go"
  - "project-manager-go/internal/ui/ticket_actions.go"
  - "project-manager-go/internal/ui/ticket_auto_archive.go"
  - "project-manager-go/internal/ui/ticket_management.go"
  - "project-manager-go/internal/ui/ticket_status.go"
  - "project-manager-go/internal/ui/work_ticket.go"
  - "project-manager-go/internal/ui/workflow.go"
  - "project-manager-go/internal/ui/workspace_terminal.go"
  - "project-manager-go/internal/ui/workspace_counts.go"
  - "project-manager-go/internal/ui/workspaces.go"
  - "project-manager-go/internal/ui/workspaces_page.go"
---

# Go loading states

- Compose initial loading with a skeleton in each independently loading region
  through a shared application-level pattern, not ad hoc placeholders. Keep
  headings, navigation, controls, and already-loaded regions visible. Size
  placeholders like eventual content and use stable bounded regions so
  surrounding UI and scroll position do not jump. Give each meaningful region
  one contextual status; avoid announcing every placeholder or moving focus.
  Replace each skeleton as soon as its region resolves; show distinct empty and
  error states with recovery where available, preserve prior content on refresh
  failure, and never delay ready content merely to prolong a skeleton.
- Prefer static placeholders or respect reduced motion. The pinned go-gui
  `Skeleton` always shimmers and exposes each shape as a live progress bar; do
  not assume grouped announcements or reduced motion. Read
  [research](../../../docs/go-skeleton-loading-research.md) before using it.
- During refresh, retain existing content, controls, and scroll position where
  safe with a localized refreshing status; disable only unavailable actions and
  identify stale data when it could mislead. Use a skeleton only when no content
  exists.
- Local auto-sync mutations (toggles, inline saves, row actions) must not
  replace the loaded region with a loader or insert/remove rows. Keep layout and
  content fixed: apply optimistically when safe, disable affected controls
  while persisting, reserve a stable message/status line, and roll back with an
  inline error on failure. Use a control's inline `Loading` state when it keeps
  its width. Reload quietly after success without clearing the snapshot. For
  long waits provide meaningful status or real progress, never fabricated
  percentages; avoid flashing indicators for short waits.
- `Window.QueueCommand` runs a callback on the UI thread but does not itself
  rebuild layout. Async results applied from a worker must also schedule
  `window.InvalidateLayout()` inside the queued callback, or the state change
  stays invisible until an unrelated event forces a frame. Keep request
  generation checks in the same callback.
