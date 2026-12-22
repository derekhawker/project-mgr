---
paths:
  - "project-manager-go/internal/ui/**/*.go"
---

# Sidebar, destinations, and navigation

- The far-left application navigation is a go-gui `SidePanel`
  (`appNavigationRail`) holding the destination menu. It defaults to collapsed
  at 76px with short text labels (from each destination's `Short` field: Tix,
  QRs, Wksp, PRs, Ports, Repo); the top toggle expands it to 196px with icons
  and full labels. No navigation-rail controls show hover tooltips. Persist
  the expanded state in the `navigation.expanded` presentation preference and
  subtract the current rail
  width from navigator geometry. Keep `Open` true and switch `Width` because a
  closed `SidePanel` drops its content and the collapsed rail must stay visible.
- Keep the expanded rail icons on one fixed left column alongside the top
  toggle and bottom Create trigger, and check the collapsed short labels fit
  inside the rail width. Use `HAlignStart` and fixed start padding rather than
  centering so expansion does not shift controls.
- Put **Create…** at the bottom of the navigation rail. Both rail states use the
  same `Popover` menu so the trigger ID and icon column stay stable; the
  collapsed trigger stays a compact `+` icon button, and the expanded trigger
  is a labeled raised C64 blue **Create…** button. Do not replace the collapsed
  `+` with a short text label, and do not use `MenuButton` here: its disclosure
  arrow and default padding overflow the collapsed rail. Keep rail destination
  items, the Create trigger, and the collapse/expand toggle free of hover
  tooltips.
- Keep each destination's label, shortcut, icon, and C64 accent in
  `appNavigationDestinations`. The active rail item and the page-heading
  marker share that destination accent, derived from the destination id.
  Never hash project ids or names into per-project colors; every Workspace row
  stays visually uniform. The rail uses the darker chrome grey stack surface,
  while the ticket sidebar sits on the page-grey background with no dark chrome
  frame.
- Do not place an explicit `ID` on shell containers that wrap terminal pages;
  go-term's focus IDs are unscoped and inherit ID-bearing ancestors.
- Keep the ticket sidebar's 280px width stable while it is visible. Its top
  region is the Quick Requests recent panel with no button linking to the full
  page; after a gap a separate **Tickets** panel shows recent tickets. Both sit
  as lighter grey panel surfaces on a page-grey sidebar with zero outer padding,
  separated by tone and spacing rather than dark borders or a dark frame. There
  is no Recent/Workspaces tab bar in the sidebar. While a non-standalone ticket
  work session occupies the work page, collapse the sidebar to a 24px page-grey
  gutter with an expand/collapse button and start collapsed each time the ticket
  workbench opens; expanding shows the 280px sidebar with its collapse control.
  Standalone session pages, Quick Request pages, and browser tool terminals
  without a ticket identity keep the full sidebar visible, and returning to the
  ticket browser restores it.
- Keep the Quick Requests and Tickets panel section headings screen-reader
  only: use zero-size `AccessRoleHeading` containers with accessible labels
  (`quick-requests-heading`, `ticket-sidebar-heading`) and do not render visible
  section titles. Assistive tech keeps the hierarchy while the panels separate
  visually by stacked grey tone and spacing.
- Ticket sidebar rows have no per-ticket chevron arrows and no tree-connector
  gutter. Group labels are non-clickable, compact bold muted headings with
  padding before their ticket rows. Ticket rows use extra internal left padding
  (`16px` left vs `8px` right) to indent them from the sidebar edge. Separate
  adjacent tickets with a low-opacity partial-width bottom rule
  (`c64GrayBridgeRowLine`, inset horizontally) under non-final rows only; keep
  row spacing zero within a group and separate groups with block spacing.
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
- The ticket browser and work page breadcrumbs start with clickable leading
  crumbs: `Workspaces / <name> / Tickets` and
  `Workspaces / <name> / Tickets / <ticket title>`. **Workspaces** opens the
  Workspaces destination; the Workspace name and **Tickets** return to the
  ticket browser without closing the work session.
- Use compact, explicit padding and spacing for navigation; go-gui defaults can
  make rows and containers much larger than the existing application. Keep
  lists vertically scrollable without horizontal scrolling.
- Inspect layouts with headless `TestRender` bounds at normal and narrow sizes,
  including long names and selected/unselected rows; native visual review is
  still required.
