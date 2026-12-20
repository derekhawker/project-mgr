---
paths:
  - "project-manager-go/**/*.go"
---

# Page layout

- Compose each Go page with `pageLayout`, supplying its title and breadcrumb
  context. Keep the heading outside the page's loading, error, and content
  branches so changes to those states do not remove or move it.
