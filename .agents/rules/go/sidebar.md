---
paths:
  - "project-manager-go/**/*.go"
---

# Sidebar presentation

- Keep the ticket sidebar's width stable when switching tabs. Workspace rows
  fill the available width, remain clickable across the row, and wrap long names.
- Use compact, explicit padding and spacing for navigation; go-gui defaults can
  make rows and containers much larger than the existing application. Keep the
  Workspace list vertically scrollable without horizontal scrolling.
- Recent ticket groups follow the global modification-time order: group only
  consecutive equal display labels and allow the same label to appear in more
  than one group when tickets are not adjacent. Do not regroup by label first.
- The Workspaces tab keeps shared project-label groups (labels used across more
  than one Workspace, unless the label names a Workspace) and shows each
  Workspace's session-backed draft, in-progress, and blocked tickets under an
  independent disclosure. Sort Workspace ticket children by modification time
  (milliseconds, filename tie-break) and show the owning Workspace inline when
  a ticket is grouped away from its owner.
- Inspect synthetic screenshots at normal and narrow sizes, including long names
  and selected/unselected rows; native visual review is still required.
