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
- Style the rail header as a seamless TorOS window-title strip:
  `navigation-title-bar` and `navigation-rail-top` are white,
  borderless/transparent-faced strips with **no** blue outer frame or grey
  inner bevel frame. Show a bold 12px title (**PM** collapsed, **Project
  Manager** expanded), the square nested-bevel toggle button
  (`appBevelIconButton`, 28×28 with an 18×18 inner white bevel box and 14px
  dark icon), and, when expanded, the grey vertical tick field
  (`torOSWindowTitleBarRibbing`). Add the former 2px frame inset to the strip
  padding (`4px` vertical, `9px` horizontal) so the toggle keeps the same left
  inset and shared rail icon column in both rail states.
- Keep the expanded rail icons on one fixed left column alongside the top
  toggle and bottom Create trigger, and check the collapsed short labels fit
  inside the rail width. Use `HAlignStart` and fixed start padding rather than
  centering so expansion does not shift controls. Expanded destination icons
  use their destination accent color (pressed shade when selected); the label
  ink stays dark. Active destination items use the golden selection fill plus a
  uniformly 2px `torOSAccent` outer border and no inset focus outline; reduce
  their horizontal padding by 1px to compensate for the 2px versus resting 1px
  border so icons stay on the shared column.
- Put **Create…** at the bottom of the navigation rail. Both rail states use the
  same `Popover` menu so the trigger ID and icon column stay stable. Both
  triggers fill the rail's inner destination-item width and keep the icon on
  the fixed left column: when collapsed the trigger is a full-width 62px,
  28px-tall white inline `+` button (no label) with a plus icon in the quieter
  default icon-only ink, and when expanded it is a 182px-wide labeled white
  inline **Create…** button with the plus icon matching its dark label ink.
  Both states use the shared `appPopoverMenuTrigger` helper with a trailing
  animated `appChevronIcon` chevron: closed it points up because the menu opens
  above the button, and open it rotates down over 160ms, matching the Tools
  menu implementation and never a native `MenuButton` triangle. Do not replace
  the collapsed `+`
  with a short text label, do not shrink it to a square icon button, and do not
  use `MenuButton` here: its disclosure arrow and default padding overflow the
  collapsed rail. While the Create popover is open, both rail-state triggers
  turn golden (`torOSMenuHighlight`) with the blue `torOSMenuBorder` outline
  like an open dropdown trigger. Keep rail destination items, the Create
  trigger, and the collapse/expand toggle free of hover tooltips. Both rail
  states use the same explicit Create popover width (`createMenuWidth`, 232px),
  4px outer popover/menu padding including the 1px `createMenuBorderWidth` blue
  `torOSMenuBorder` outline, and a borderless item area so the menu geometry
  does not jump on expansion. The popover uses the TorOS pale-yellow pane,
  1px golden item separators (`appMenuSeparator`), and hard 2px black
  right/bottom `torOSMenuShadow`. Derive the inner content width and inset from
  `createMenuWidth`, `createMenuPadding`, and `createMenuBorderWidth` rather
  than hard-coding border pixels; `collapsedCreateTriggerWidth` and
  `expandedCreateTriggerWidth` derive from each rail width minus 14px.
- Keep each destination's label, shortcut, icon, and accent in
  `appNavigationDestinations`. The page-heading selected breadcrumb icon uses
  that destination accent, derived from the destination id, while the active
  rail item uses the shared golden `torOSMenuHighlight` selection fill with
  dark ink and a uniformly 2px dark outer border. Never hash project ids or
  names into per-project colors; every
  Workspace row stays visually uniform. The rail body is pure white
  (`torOSNavPanel`, `gui.White`) with dark rail ink (`torOSRailInk` `#15150F`)
  and light-grey hover/press tones (`torOSRailHover` `#ECECE8`,
  `torOSRailPressed` `#DCDCD8`), with a single **3px opaque black right-edge
  shadow** (`torOSNavRailShadow`, no blur, no `torOSElevationShadow`, and no
  separate divider strip) separating it from every page surface in both rail
  states; the white TorOS title bar stays at the top and the active item keeps
  the golden selection fill. Rail destination items use the flat button
  treatment (`appFlatButton`) and never a raised shell. The ticket sidebar's
  outer column is the darker-grey seam (`torOSSidebarSeam` `#BDBDBD`); its
  stacked side panels are pale-yellow framed surfaces.
- Do not place an explicit `ID` on shell containers that wrap terminal pages;
  go-term's focus IDs are unscoped and inherit ID-bearing ancestors.
- Keep the ticket sidebar's 280px width stable while it is visible. Its top
  region is the Quick Requests recent panel with no button linking to the full
  page; after a gap a separate **Tickets** panel shows recent tickets. The
  outer page-background sidebar column is only the layout/fill wrapper and must add
  no padding of its own; both pale-yellow panels are full-width
  `secondSidebarPane` surfaces flush with the column's 280px edges. Sidebar
  panes use the pale-yellow `torOSSidebar` fill and carry the shared 2px
  light-grey border (`torOSDivider`) plus `torOSElevationShadow` shadow
  border; the outer ticket sidebar column itself is an unframed darker-grey
  seam so each stacked panel reads as its own framed feature and the gap
  between Quick Requests and Tickets is darker grey instead of white. To keep
  scrollbars flush against the pane edges, the pane wrappers carry zero outer
  padding and their scrollable content columns carry only vertical
  `secondSidebarPadding` (zero horizontal sidebar padding) so list dividers
  reach both outer sides (`appScrollable`), matching the Recent Tickets page. Do not stack outer and inner sidebar padding on the Tickets page:
  panel edges and content inset stay aligned with the other second sidebars.
  There is no Recent/Workspaces tab bar in the sidebar. While a non-standalone
  ticket work session occupies the work page, collapse the sidebar to a 24px
  pale-yellow gutter (`torOSSidebar`, not page background) with an
  expand/collapse control only on **Change Review**; all other workbench tabs
  auto-expand the 280px sidebar with its collapse control in the padded
  `ticket-sidebar-controls` heading strip. Both the collapsed gutter and its
  heading/control strip use `torOSSidebar` yellow, the toggle is a centered
  24×24px flat target with chevronLeft/chevronRight and golden hover/press
  (no raised shell), and the chevron stays visible in the yellow gutter. Tab
  switches reset any manual override to this automatic state. Standalone
  session pages, Quick Request pages, and browser tool terminals without a
  ticket identity keep the full sidebar visible, and returning to the ticket
  browser restores it.
- Keep the Quick Requests and Tickets panel section headings screen-reader
  only: use zero-size `AccessRoleHeading` containers with accessible labels
  (`quick-requests-heading`, `ticket-sidebar-heading`) and do not render visible
  section titles. Assistive tech keeps the hierarchy while the panels separate
  visually by their framed pale-yellow panes, 2px light-grey borders, and
  spacing.
- Ticket sidebar rows have no per-ticket chevron arrows and no tree-connector
  gutter. Group labels are non-clickable, compact bold muted headings with
  padding before their ticket rows. Ticket rows use extra internal left padding
  (`16px` left vs `8px` right) to indent them from the sidebar edge. The
  current workbench ticket marks its sidebar row independently of the rail
  destination with a flat full-row golden `torOSMenuHighlight` highlight fill
  and no selected-state border (`appListRowButtonHighlight` /
  `appSelectedFillButton`), with the outside focus ring also disabled so
  clicking or focusing the row never adds a dark perimeter; text and icons do
  not shift when selection changes.
  Workspace rows and disclosure chevrons stay flat (`appFlatButton` /
  `appIconButton{Flat: true}`); selected Workspace rows use
  `appSelectedButton` for the golden fill plus 2px accent edge. Separate
  adjacent tickets with the shared full-width 2px light-grey `appListDivider`
  rule (`torOSRowLine` `#DDDDDD`, no horizontal padding or inset, touching both
  sides) under non-final rows only; `sidebarRowDivider` delegates to that
  helper. Keep row spacing zero within a group and separate groups with block
  spacing.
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
- **Quick requests** is a top-level destination page for the retained list
  with the single-level **Quick Requests** breadcrumb; selecting a Quick Request
  opens its terminal page with `Quick Requests / <name>` and the parent
  breadcrumb returns to that list.
- The top-level **Tickets** destination always opens the Recent Tickets screen:
  a cross-Workspace modification-time list with refresh, Browse Workspaces,
  loading/empty/error states, and rows that open the ticket's workbench. It is
  distinct from a Workspace's ticket browser. Selecting Tickets from the rail,
  including from a ticket browser or active work page, shows this destination,
  leaves the work page display without closing the active session/terminal,
  and preserves the underlying Workspace/ticket selection. The workspace
  **Tickets** breadcrumb still returns to that Workspace's ticket browser.
- The ticket browser and work page breadcrumbs start with clickable leading
  crumbs: `Workspaces / <name> / Tickets` and
  `Workspaces / <name> / Tickets / <ticket title>`. **Workspaces** opens the
  Workspaces destination; the Workspace name and **Tickets** return to the
  ticket browser without closing the work session. Top-level destination pages
  use a single breadcrumb matching the destination name (for example
  **Workspaces**, **Repositories**, **Ports**, **Pull requests**, **Quick
  Requests**, **Tickets**); do not add a second crumb to a top-level page.
- Workspaces, Pull Requests, and the Tickets shell share the flush
  second-sidebar geometry from `second_sidebar.go`: no outer page frame
  (`secondSidebarInset` 0), 280px sidebar pane (fixed beside content for
  Tickets/Pull Requests; Workspaces uses one full-width pane), 8px internal pane
  padding, and no sidebar/content gap (`secondSidebarGap` 0). Distinct panes
  separate with their own 2px light-grey border and shared
  `torOSElevationShadow` rather than loose outer whitespace. Use
  `secondSidebarPane`, `secondSidebarLayout`, and `secondSidebarSinglePane`
  instead of hand-rolled width/padding/gap values. Component content applies
  padding once (8px via `pageContentInset`/`pageMessageInset`; 12px for Recent
  Tickets rows/messages) while list backgrounds, highlights, and dividers stay
  full-width. The ticket sidebar outer
  column stays a darker-grey `torOSSidebarSeam` with zero padding and no
  frame; its stacked Quick Requests/Tickets pale-yellow panels share the full 280px pane
  width and 8px pane padding used by the Workspaces/PR panel surfaces, each
  carrying the shared 2px light-grey border and shadow border. On single-pane
  destinations such as Workspaces and Recent Tickets, place the shared
  `pageActionBar` above the pane with its shared compact spacing so its actions
  align with other top-level pages instead of inheriting pane padding/margins.
- Use compact, explicit padding and spacing for navigation; go-gui defaults can
  make rows and containers much larger than the existing application. Keep
  lists vertically scrollable without horizontal scrolling.
- Inspect layouts with headless `TestRender` bounds at normal and narrow sizes,
  including long names and selected/unselected rows; native visual review is
  still required.
- The Change Review and Docs file navigators are also TorOS pale-yellow
  sidebar/file panes (`torOSSidebar`) framed by the shared 2px light-grey
  border and `torOSElevationShadow` shadow border, keeping their splitter
  handles and flush scrollbars intact.
