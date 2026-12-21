---
paths:
  - "project-manager-go/**/*.go"
---

# Page layout

- Compose each Go page with `pageLayout`, supplying its title and breadcrumb
  context. Keep the heading outside the page's loading, error, and content
  branches so changes to those states do not remove or move it. The top-level
  Workspaces page uses title **Workspaces**; the Tickets destination uses title
  **Tickets**.
- Use `workspaceTicketsPageLayout` for a Workspace's ticket browser and
  `workPageLayout` for its ticket work page so the **Workspaces** crumb (and the
  Workspace name on the work page) stays clickable. `pageLayout` keeps all
  ancestor crumbs disabled.
- `pageLayout` keeps an 8px frame around ordinary pages. Terminal-bearing work
  pages use `pageLayoutFlush`, `pageLayoutViewFlush`, or `workPageLayout`: keep
  the breadcrumb inset, but let the terminal surface reach the right and bottom
  window edges with no gap.
- Keep navigator geometry panel-aware: subtract the current navigation rail
  width in every helper; workspace Change Review and Docs also subtract the
  ticket sidebar width, while standalone pages (including Pull Request review)
  subtract only the rail and page content padding.
