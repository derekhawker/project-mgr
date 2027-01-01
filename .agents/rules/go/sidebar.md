---
paths:
  - "project-manager-go/internal/ui/widgets/second_sidebar.go"
  - "project-manager-go/internal/ui/widgets/destinations.go"
  - "project-manager-go/internal/ui/views/settings/**/*.go"
  - "project-manager-go/internal/ui/change_review_prefs.go"
  - "project-manager-go/internal/ui/change_review_ui.go"
  - "project-manager-go/internal/ui/docs.go"
  - "project-manager-go/internal/ui/main.go"
  - "project-manager-go/internal/ui/navigation.go"
  - "project-manager-go/internal/ui/pull_requests.go"
  - "project-manager-go/internal/ui/quick_requests.go"
  - "project-manager-go/internal/ui/recent.go"
  - "project-manager-go/internal/ui/recent_tickets_page.go"
  - "project-manager-go/internal/ui/repo_tools.go"
  - "project-manager-go/internal/ui/settings.go"
  - "project-manager-go/internal/ui/sidebar.go"
  - "project-manager-go/internal/ui/terminal.go"
  - "project-manager-go/internal/ui/ticket_actions.go"
  - "project-manager-go/internal/ui/workflow.go"
  - "project-manager-go/internal/ui/workspace_terminal.go"
  - "project-manager-go/internal/ui/workspaces.go"
  - "project-manager-go/internal/ui/workspaces_page.go"
---

# Sidebar, destinations, and navigation

- The far-left application navigation is a go-gui `SidePanel`
  (`appNavigationRail`) holding the destination menu. It defaults to collapsed
  at 76px with short text labels (from each destination's `Short` field: Tix,
  QRs, Wksp, PRs, Ports, Repo); the top toggle expands it to 196px with icons
  and full labels. The Settings group has no separate Settings destination row:
  its expanded **Settings** heading carries a right-aligned gear action
  (`nav-settings`, raised ghost icon button with `Variant: ButtonGhost` and no
  `Flat`, 26px with an 18px black `torOSRailInk` icon) that opens Models.
  When the rail is collapsed, hide the Settings group heading and gear, leaving
  only its divider. Ports and Repositories follow in the
  same order as the Settings sidebar (Models via gear, then Ports,
  Repositories). No navigation-rail controls show hover tooltips. Persist
  the expanded state in the `navigation.expanded` presentation preference and
  subtract the current rail
  width from navigator geometry. Keep `Open` true and switch `Width` because a
  closed `SidePanel` drops its content and the collapsed rail must stay visible.
- Style the rail header as a seamless TorOS window-title strip:
  `navigation-title-bar` and `navigation-rail-top` use `torOSTitleBarFill`
  (`#DDDDDD`), borderless/transparent-faced strips with **no** blue outer
  frame or grey inner bevel frame. Show a bold 12px title (**PM** collapsed,
  **Project Manager** expanded), a flat borderless/shadowless heading
  disclosure button (`navigation-toggle`, `appFlatButton`) that fills the
  title strip with a `chevronRight` indicator when collapsed and
  `chevronLeft` when expanded, and, when expanded, the grey vertical tick
  field (`torOSWindowTitleBarRibbing`). Clicking anywhere on the heading strip
  toggles the rail. Use padding (`4px` vertical, `16px` left, `9px` right) so
  the chevron stays on the shared rail icon column in both rail states. Never
  restore the raised bevel/ghost toggle shell here.
- Keep the expanded rail icons on one fixed left column alongside the top
  toggle and bottom Create trigger, and check the collapsed short labels fit
  inside the rail width. Use `HAlignStart` and fixed start padding rather than
  centering so expansion does not shift controls. Expanded destination icons
  use their destination accent color (pressed shade when selected); the label
  ink stays dark. Active destination items use the neutral
  `torOSSelectionFill` (`#CCCCC6`) fill, dark ink, plus a uniformly 2px
  `torOSAccent` outer border and no inset focus outline; reduce their
  horizontal padding by 1px to compensate for the 2px versus resting 1px
  border so icons stay on the shared column.
- Put **Create…** at the bottom of the navigation rail. Both rail states use the
  same `Popover` menu so the trigger ID and icon column stay stable. Both
  triggers fill the rail's inner destination-item width and keep the icon on
  the fixed left column: when collapsed the trigger is a full-width 62px,
  28px-tall white raised `+` button (no label) with a plus icon in the quieter
  default icon-only ink, and when expanded it is a 182px-wide labeled white
  raised **Create…** button with the plus icon matching its dark label ink.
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
  rail item uses the shared neutral `torOSSelectionFill` selection fill with
  dark ink and a uniformly 2px dark outer border. Never hash project ids or
  names into per-project colors; every
  Workspace row stays visually uniform. The rail body is light grey
  (`torOSNavPanel` `#DDDDDD`) with dark rail ink (`torOSRailInk` `#15150F`)
  and light-grey hover/press tones (`torOSRailHover` `#ECECE8`,
  `torOSRailPressed` `#DCDCD8`), with a single **3px opaque black right-edge
  shadow** (`torOSNavRailShadow`, no blur, no `torOSElevationShadow`, and no
  separate divider strip) separating it from every page surface in both rail
  states; the `torOSTitleBarFill` TorOS title bar stays at the top and the
  active item keeps the neutral selection fill. Reserve the full 3px shadow
  width before opaque page surfaces: the ticket shell's content column adds a
  1px left inset on top of its own and `PageFrame`'s transparent 1px frame
  borders so page and sidebar fills start at `railRight + 3`, keeping the
  black border full height on every destination, including the ticket
  sidebar's Active Sessions strip. Shell alert banners bypass `PageFrame`, so
  their content column carries the same extra 1px left inset. Rail destination items use the
  flat button treatment (`appFlatButton`) and never a raised shell. The ticket
  sidebar's outer column is the darker seam (`torOSSidebarSeam` `#A8A8A1`);
  its stacked side panels are warm-grey (`torOSSidebar` `#C2C2BC`) framed
  surfaces.
- Do not place an explicit `ID` on shell containers that wrap terminal pages;
  go-term's focus IDs are unscoped and inherit ID-bearing ancestors.
- Keep the ticket sidebar's 280px width stable while it is visible. Its top
  region is the Quick Requests recent panel with no button linking to the full
  page; after a gap a separate **Tickets** panel shows recent tickets. The
  outer page-background sidebar column is only the layout/fill wrapper and must add
  no padding of its own; both warm-grey panels are full-width
  `secondSidebarPane` surfaces flush with the column's 280px edges. Sidebar
  panes use the warm-grey `torOSSidebar` fill (`#C2C2BC`) and carry the
  shared 2px `torOSSidebarSeam` (`#A8A8A1`) border plus `torOSElevationShadow`
  shadow border, never a light-grey outline; the outer ticket
  sidebar column itself is an unframed `torOSSidebarSeam` (`#A8A8A1`) seam so
  each stacked panel reads as its own framed feature and the gap between Quick
  Requests and Tickets is darker than either pane. To keep
  scrollbars flush against the pane edges, the pane wrappers carry zero outer
  padding and their scrollable content columns carry only vertical
  `secondSidebarPadding` (zero horizontal sidebar padding) so list dividers
  reach both outer sides (`appScrollable`), matching the Recent Tickets page.
  `appScrollable` adapts the scrollbar palette to the surface fill, so the
  light `#C2C2BC` sidebar keeps the light palette (track `#DDDDDD`,
  groove/arrows `#AAAAAA`, thumb `#A0CDF0`); darker surfaces get the dark
  palette (track `#4A4A46`, groove/arrows `#9A998F`, thumb `#88AECB`).
  Do not stack outer and inner sidebar padding on the Tickets page:
  panel edges and content inset stay aligned with the other second sidebars.
  There is no Recent/Workspaces tab bar in the sidebar. While a non-standalone
  ticket work session occupies the work page, collapse the sidebar to a 24px
  warm-grey gutter (`torOSSidebar`, not page background) with an
  expand/collapse control only on **Change Review**; all other workbench tabs
  auto-expand the 280px sidebar with its collapse control in the padded
  `ticket-sidebar-controls` heading strip. That strip shows the visible bold
  **Active Sessions** title (`ticket-sidebar-title`) at the left of the
  collapse toggle and uses the warm-grey `torOSSidebar` fill so the strip,
  collapsed gutter, and surrounding sidebar read as one surface. The toggle is
  a flat borderless/shadowless 24×24 icon button
  (`appIconButton{Flat: true, Size: 24, IconSize: 13}` with dark ink and a
  `chevronLeft`/`chevronRight` indicator) right-aligned in the expanded
  controls strip and centered in the 24px collapsed gutter; it must never paint
  a raised ghost/bevel shell or outset shadow. Tab switches reset any manual
  override to this automatic state. Standalone session pages, Quick Request
  pages, and browser tool terminals without a ticket identity keep the full
  sidebar visible, and returning to the ticket browser restores it.
- Keep the Quick Requests and Tickets panel section headings screen-reader
  only: use zero-size `AccessRoleHeading` containers with accessible labels
  (`quick-requests-heading`, `ticket-sidebar-heading`) and do not render visible
  panel section titles (the work-page controls strip's **Active Sessions**
  title is separate). Assistive tech keeps the hierarchy while the panels separate
  visually by their framed warm-grey panes, 2px borders, and spacing.
- Ticket sidebar rows have no per-ticket chevron arrows and no tree-connector
  gutter. Group labels are non-clickable, compact bold muted headings with
  padding before their ticket rows and the `torOSSidebarRowLine` (`#9C9C95`)
  divider fill as their background so they recede into the pane. Ticket rows
  use extra internal left padding
  (`16px` left vs `8px` right) to indent them from the sidebar edge. Rows are
  wrapped by `appBorderlessContextMenu` (`AppBorderlessContextMenu`), whose
  `AppBorderlessContextMenuTheme` has zero default container border and
  padding so the row button fills the wrapper edge to edge and hover/selection
  never leaves a surface-coloured ring; plain `appContextMenu` keeps its 1px
  wrapper border for other embedded rows such as Change Review. The current
  workbench ticket marks its sidebar row as active on the main navigation
  surface: the row button keeps one `torOSNavPanel` (`#DDDDDD`) fill in
  base/hover/press/focus with no hover, press, or focus fill change, no own
  shadow, no selection border, and no focus perimeter
  (`appSidebarSelectedFillTheme`). `sidebarActiveTicketRowFrame` wraps the row
  in an ID-less `gui.Stack` whose top layer paints two 1px opaque black
  (`torOSNavRowBorder`) rules across the row's top and bottom edges only — no
  left/right border, no shell connector, no overlay over the rail border, and
  no scrollbar cover. The rules sit inside the row's own bounds with no event
  handlers so they scroll and clip with the row, clicks pass through to the
  button, and the `recent-tickets` scrollbar (painted after list content)
  stays fully visible over the row's trailing edge; the rules end at the
  scrollbar and never extend past it into the pane border or workbench. Keep
  the main nav rail's 3px black border continuous for the full height. Do not
  reintroduce seamless rail connectors, side borders, or scrollbar covers.
  Inactive rows stay flat
  and fill-only with the sidebar
  hover/press overlays and no shadow or border. Use `torOSSidebarInk` for primary row
  text, `torOSSidebarMutedInk` for group headings, `torOSSidebarHover` /
  `torOSSidebarPressed` overlays for flat-row feedback, and
  `torOSSidebarIcon*` accents for readable icons and status badges.
  Workspace rows and disclosure chevrons stay flat (`appFlatButton` /
  `appIconButton{Flat: true}`); selected Workspace rows use
  `appSelectedButton` under the sidebar-selected theme for the neutral grey fill
  plus 2px dark edge. Separate adjacent tickets with the shared full-width
  2px `appListDivider` rule (`torOSSidebarRowLine` `#9C9C95`, darker than the
  `#C2C2BC` sidebar fill, no horizontal padding or inset, touching both sides)
  under non-final rows
  only; `sidebarRowDivider` delegates to that helper. Keep row spacing zero
  within a group and separate groups with block spacing. Build sidebar
  children inside `gui.Themed(appSidebarTheme, ...)` closures because widget
  factories resolve theme defaults at construction time.
- Recent ticket groups follow the global modification-time order: group only
  consecutive equal display labels and allow the same label to appear in more
  than one group when tickets are not adjacent. Do not regroup by label first.
- Selecting a ticket from the ticket sidebar or Recent Tickets enters the
  ticket work flow without the Workspace ticket-browser loading interstitial:
  within the selected Workspace call `startWork` directly, and across
  Workspaces start work immediately while the owning Workspace's ticket list
  loads off-thread in the background. Keep the ticket sidebar controls strip
  (`ticket-sidebar-controls`), its **Active Sessions** title, and the active
  row highlight visible across both paths; do not set `showWorkPage=false` or
  render the Workspace tickets loading skeleton for ticket navigation.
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
- **Settings** is the unified page for **Models**, **Ports**, and
  **Repositories**, with a dedicated 280px sub-navigation pane and
  `Settings / <section>` breadcrumbs. Keep **Ports** and **Repositories** as
  rail shortcuts, but route them to those same Settings sections rather than
  standalone pages without the Settings sidebar. The Settings group heading
  uses the gear action for Models; do not add a separate Settings nav row, and
  keep rail order matching the sidebar (Models, Ports, Repositories). Mirror the
  ticket sidebar shell in the Settings sidebar: an unframed
  `torOSSidebarSeam` outer column with 6px spacing, a visible **Settings**
  heading strip using the ticket sidebar's **Active Sessions** controls-strip
  treatment (`torOSSidebar` warm-grey fill, 8/8/0/8 padding, bold 12px
  sidebar-ink title, accessible heading role), and a framed warm-grey
  `secondSidebarPane` (`settings-nav-pane`) holding the scrollable section list.
  Active rail shortcuts follow the selected Settings section (gear for Models,
  Ports row for Ports, Repositories row for Repositories); its section
  presentation lives in `internal/ui/views/settings`. Models owns the **Default
  model** (`default_model`, interactive sessions) and **Proposal model**
  (`proposal_model`, initial Quick Request/ticket proposals) selectors.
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
  **Workspaces**, **Pull requests**, **Quick Requests**, **Tickets**); do not
  add a second crumb to a top-level page. **Ports** and **Repositories** are
  unified Settings sections and always use `Settings / Ports` or
  `Settings / Repositories`, including from their rail shortcuts.
- Workspaces, Pull Requests, and the Tickets shell share the flush
  second-sidebar geometry from `internal/ui/widgets/second_sidebar.go`: no outer page frame
  (`secondSidebarInset` 0), 280px sidebar pane (fixed beside content for
  Tickets/Pull Requests; Workspaces uses one full-width pane), 8px internal pane
  padding, and no sidebar/content gap (`secondSidebarGap` 0). Distinct panes
  separate with their own 2px border (`torOSSidebarSeam` on sidebar/file panes) and shared
  `torOSElevationShadow` rather than loose outer whitespace. Use
  `secondSidebarPane`, `secondSidebarLayout`, and `secondSidebarSinglePane`
  instead of hand-rolled width/padding/gap values. Component content applies
  padding once (8px via `pageContentInset`/`pageMessageInset`; 12px for Recent
  Tickets rows/messages) while list backgrounds, highlights, and dividers stay
  full-width. The ticket sidebar outer
  column stays a darker `torOSSidebarSeam` (`#A8A8A1`) with zero padding and no
  frame; its stacked Quick Requests/Tickets warm-grey panels share the full 280px pane
  width and 8px pane padding used by the Workspaces/PR panel surfaces, each
  carrying the shared 2px border (`torOSSidebarSeam` for sidebar/file panes) and
  shadow border. On single-pane
  destinations such as Workspaces and Recent Tickets, place the shared
  `pageActionBar` above the pane with its shared compact spacing so its actions
  align with other top-level pages instead of inheriting pane padding/margins.
- Use compact, explicit padding and spacing for navigation; go-gui defaults can
  make rows and containers much larger than the existing application. Keep
  lists vertically scrollable without horizontal scrolling.
- Inspect layouts with headless `TestRender` bounds at normal and narrow sizes,
  including long names and selected/unselected rows; native visual review is
  still required.
- The Change Review and Docs file navigators, the Pull Requests workspace pane,
  and the Quick Requests rail are also warm-grey TorOS sidebar/file panes
  (`torOSSidebar` `#C2C2BC`) under `appSidebarTheme`, framed by the shared 2px
  border and `torOSElevationShadow` shadow border, keeping their splitter
  handles and flush scrollbars intact. Use dark `torOSSidebarInk` /
  `torOSSidebarMutedInk` text, `torOSSidebarHover` / `torOSSidebarPressed`
  overlays, fill-only `torOSSidebarSelected` selected rows with no selection
  border, `torOSSidebarTreeLine` guides, and darkened `torOSSidebarIcon*`
  accents.
  White `appInput` fields inside these panes keep dark text/placeholder ink and
  muted labels; menus opened from them keep the yellow `appMenuTheme`.
