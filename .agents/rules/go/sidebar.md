---
paths:
  - "project-manager-go/**/*.go"
---

# Sidebar, destinations, and navigation

- The far-left application navigation is a go-gui `SidePanel`
  (`appNavigationRail`) holding the destination menu. It defaults to collapsed
  at 76px with short text labels (from each destination's `Short` field: Tix,
  QRs, Wksp, PRs, Ports, Repo) and full-name tooltips; the top toggle expands
  it to 196px with icons and full labels. Persist the expanded state in the
  `navigation.expanded` presentation preference and subtract the current rail
  width from navigator geometry. Keep `Open` true and switch `Width` because a
  closed `SidePanel` drops its content and the collapsed rail must stay visible.
- Keep the expanded rail icons on one fixed left column alongside the top
  toggle and bottom Create trigger, and check the collapsed short labels fit
  inside the rail width. Use `HAlignStart` and fixed start padding rather than
  centering so expansion does not shift controls.
- Put **Create…** at the bottom of the navigation rail. Both rail states use the
  same `Popover` menu so the trigger ID and icon column stay stable; the
  collapsed trigger stays a compact `+` icon button with a tooltip, and the
  expanded trigger is a labeled **Create…** button. Do not replace the
  collapsed `+` with a short text label, and do not use `MenuButton` here: its
  disclosure arrow and default padding overflow the collapsed rail. Give
  collapsed destination buttons and Create hover tooltips; keep the rail
  collapse/expand toggle free of a tooltip.
- Do not place an explicit `ID` on shell containers that wrap terminal pages;
  go-term's focus IDs are unscoped and inherit ID-bearing ancestors.
- Keep the ticket sidebar's 280px width stable. Its top region is the Quick
  Requests recent rail with no button linking to the full page; after a 12px gap
  and a **Tickets** section heading it shows recent tickets. There is no
  Recent/Workspaces tab bar in the sidebar.
- Recent ticket groups follow the global modification-time order: group only
  consecutive equal display labels and allow the same label to appear in more
  than one group when tickets are not adjacent. Do not regroup by label first.
- **Workspaces** is a top-level destination page. It keeps shared project-label
  groups (labels used across more than one Workspace, unless the label names a
  Workspace) and each Workspace's active-ticket count and independent disclosure
  of session-backed draft, in-progress, and blocked tickets. Sort Workspace
  ticket children by modification time (milliseconds, filename tie-break) and
  show the owning Workspace inline when a ticket is grouped away from its owner.
  Selecting a Workspace opens its Tickets view; rows fill the available width,
  remain clickable across the row, and wrap long names.
- **Quick requests** is a top-level destination page for the retained list;
  selecting a Quick Request opens its terminal page and the Quick Request
  breadcrumb returns to that list.
- The ticket browser and work page breadcrumbs start with a clickable
  **Workspaces** crumb: `Workspaces / <name> / Tickets` and
  `Workspaces / <name> / Tickets / <ticket title>`. The Workspace name returns
  to the ticket browser without closing the work session.
- Use compact, explicit padding and spacing for navigation; go-gui defaults can
  make rows and containers much larger than the existing application. Keep
  lists vertically scrollable without horizontal scrolling.
- Inspect layouts with headless `TestRender` bounds at normal and narrow sizes,
  including long names and selected/unselected rows; native visual review is
  still required.
