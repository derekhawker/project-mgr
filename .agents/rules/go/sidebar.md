---
paths:
  - "project-manager-go/internal/ui/widgets/second_sidebar.go"
  - "project-manager-go/internal/ui/widgets/destinations.go"
  - "project-manager-go/internal/ui/widgets/toros_controls.go"
  - "project-manager-go/internal/ui/views/settings/**/*.go"
  - "project-manager-go/internal/ui/change_review_prefs.go"
  - "project-manager-go/internal/ui/change_review_ui.go"
  - "project-manager-go/internal/ui/docs.go"
  - "project-manager-go/internal/ui/main.go"
  - "project-manager-go/internal/ui/navigation.go"
  - "project-manager-go/internal/ui/newwork.go"
  - "project-manager-go/internal/ui/pull_requests.go"
  - "project-manager-go/internal/ui/pull_request_tools.go"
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

- The persistent ticket sidebar (`ticket-sidebar`) is the app-wide primary
  navigation on every page and every workbench tab. Do not render the removed
  far-left navigation rail, its collapse toggle, or a sidebar gutter. In
  `ticketView`, the sidebar is the left sibling of the right content column
  (banners and page), at fixed shared width on every tab including Change
  Review; keep the shell row and content column that wrap terminals ID-less
  (see `terminals.md`).
- Keep the `navigation.expanded` presentation preference load/save for
  compatibility, but it must not render or affect sidebar/page geometry.
- Sidebar structure invariants: the outer `ticket-sidebar` column is unframed
  with three framed panes (top controls, middle mode list, bottom destinations).
  The top pane holds the mode switcher, a divider, the Create block, and the
  QRs-only **All Quick Requests** destination button. Tickets mode has no mode
  destination button, so the top pane is shorter there; QRs mode grows it to fit
  All Quick Requests. Do not assert a stable top-pane height across mode
  switches. The middle list fills remaining height and shows only the selected
  mode's list (`ticket-sidebar-tickets` or `quick-requests-rail`); never stack
  both. Bottom destinations stay anchored.
  Use the shared widget helpers/themes for surfaces, dividers, spacing, and
  selected/hover treatments rather than adding sidebar-specific visual config.
- Put **Create…** in the Create block below the mode switcher/divider as a
  full-width labeled popover trigger (`global-create-menu-toggle` inside
  `global-create-menu`) with the Quick Request, Ticket, current-session Ticket,
  Multiple Tickets, and Workspace entries, opening with `PlacementBottomStart`.
  The popover trigger wrapper does not propagate Fill, so give the trigger an
  explicit width derived from `secondSidebarWidth`, `torOSDividerWidth`, and
  `secondSidebarPadding`; derive popover inner width/inset from
  `createMenuWidth`, `createMenuPadding`, and `createMenuBorderWidth`. Keep the
  shared menu pane styling and open-state behavior; the trigger has no hover
  tooltip.
- The Tickets / QRs two-state control
  (`sidebar-mode-control`, `appSegmentedControl`, `Fill: true`) sits first at
  the top of the sidebar spanning its inner width; IDs are
  `sidebar-mode-tickets` and `sidebar-mode-qrs`. Use the shared segmented
  control styling (not a sidebar-specific treatment); `BadgeA11YLabel` carries
  the caller-provided accessible sentence (for QRs, `"<count> Quick Requests"`),
  never product copy in the shared widget. `sidebarMode` is session-local state
  defaulting to Tickets. Ticket work, selecting the Tickets destination, and
  opening a Workspace ticket browser (`loadWorkspace`) set Tickets mode; opening
  the Quick Requests destination or a Quick Request page/row sets QRs mode. The
  QRs segment shows `sidebar-qr-badge` only when the count is greater than zero;
  count visible (`quickRequestVisible`: non-promoted, non-dismissed) Quick
  Requests created within the last 24 hours from `quickRequests.all` using
  `time.Now().UnixMilli()`, recomputed from loaded records at existing refresh
  points.
- There is no **All Tickets** sidebar button (`sidebar-all-tickets`,
  `sidebarAllTicketsButton`, `recentTicketsDestinationShown` removed); the
  Tickets/QRs switcher only changes the middle list and does not navigate. In
  QRs mode, `sidebar-all-quick-requests` labeled **All Quick Requests** is a
  full-width standard destination button inside the Create block directly below
  the Create trigger; never a flat list row or pinned to the bottom of the QR
  pane. It opens the full Quick Requests destination and is selected when no
  Quick Request is active.
- QR sidebar eligibility is `quickRequestVisible(record) && (StoredPinned ||
  CreatedAt >= now-7d)`, sorted by `CreatedAt` descending then `TaskID`
  descending via shared `groupQuickRequests`. Sidebar and full page share
  `quickRequestVisible`, `quickRequestGroupLabels` (`Last 48 hours`,
  `Last 7 days`, `Older`), and `groupQuickRequests` so visibility, ordering,
  grouping, and badge boundaries cannot drift. Put `appListDivider` at group
  boundaries and between adjacent rows; pinned entries older than 7 days stay
  under `Older` in global created order. Sidebar QR rows use
  `quick-request-recent-<TaskID>` and are selected when `activeQuickRequestID`
  matches. Keep the full Quick Requests page unchanged, including its search
  field.
- Keep the Tickets and Quick Requests sidebar section headings screen-reader
  only (`ticket-sidebar-heading` and `quick-requests-heading`). The old visible
  `ticket-sidebar-controls` / `ticket-sidebar-title` **Active Sessions** strip
  and collapse/expand toggle are removed; the active ticket row alone marks the
  current work session. Sidebar rows use the scoped sidebar theme (dark ink,
  subtle overlays, fill-only selected rows); white inputs inside sidebars keep
  dark text and placeholder ink, and menus opened from sidebars keep the yellow
  menu theme.
- Bottom destinations reuse the pinned default-variant buttons in two rows
  from `appNavigationDestinations`: full-width **Workspaces**, then compact
  **Ports**, **Repos**, and icon-only **Settings** (gear) in that order, reusing
  IDs `nav-workspaces`, `nav-ports`, `nav-repositories`, `nav-settings` and
  labels/compact labels/icons/accents. Labeled compact buttons show
  `CompactLabel` (`Ports`, `Repos`) while keeping the full `Label`
  (`Repositories`) as accessible name; Settings has no visible label and keeps
  `Settings` as accessible label, `CompactLabel` empty. No Pull Requests or
  Tickets/QRs destination button belongs here. Workspaces is active for the
  Workspaces page and its Pull Requests tab; Ports, Repositories, and Settings
  are active for their unified Settings section. Selecting Workspaces clears
  the Pull Requests tab (`showPullRequests=false`). Selected destinations keep
  the default face with bold ink plus the shared selected outer border,
  compensated with one less pixel of horizontal padding. Destinations have no
  hover tooltips. Keep each destination's label, compact label, icon, and accent
  in `appNavigationDestinations`; page-heading selected breadcrumb icons derive
  accent from destination id, never from hashed project ids/names.
- Ticket sidebar rows have no per-ticket chevron arrows or tree-connector
  gutter. Group labels are non-clickable compact bold muted headings with
  padding before rows and the shared row-line background so they recede into the
  pane. Ticket rows wrap in `appBorderlessContextMenu` (zero container border
  and padding so the row fills the wrapper edge to edge). The active workbench
  ticket marks its sidebar row with constant fill in every state, no own
  shadow/border/focus perimeter, and `sidebarActiveTicketRowFrame` painting two
  opaque 1px top/bottom rules inside the row bounds with no event handlers so
  they scroll/clip with the row and the scrollbar stays painted over the
  trailing edge. Inactive rows stay flat fill-only with sidebar hover/press
  overlays; selected Workspace rows use `appSelectedButton` under the
  sidebar-selected theme. Separate adjacent tickets with the shared full-width
  `appListDivider` under non-final rows only; keep row spacing zero within a
  group and separate groups with block spacing. Build sidebar children inside
  `gui.Themed(appSidebarTheme, ...)` closures because widget factories resolve
  theme defaults at construction.
- Recent ticket groups follow global modification-time order: group only
  consecutive equal display labels and allow the same label to appear in more
  than one group when tickets are not adjacent. Do not regroup by label first.
- Selecting a ticket from the ticket sidebar or Recent Tickets enters the
  ticket work flow without the Workspace ticket-browser loading interstitial:
  within the selected Workspace call `startWork` directly, and across Workspaces
  start work immediately while the owning Workspace's ticket list loads
  off-thread in the background. Keep the sidebar controls strip, **Active
  Sessions** title, and active row highlight visible across both paths; do not
  set `showWorkPage=false` or render the Workspace tickets loading skeleton for
  ticket navigation.
- **Workspaces** is a top-level destination page. It keeps shared project-label
  groups (labels used across more than one Workspace, unless the label names a
  Workspace) and each Workspace's active-ticket count and independent disclosure
  of session-backed draft, in-progress, and blocked tickets. Sort Workspace
  ticket children by modification time (milliseconds, filename tie-break) and
  show the owning Workspace inline when a ticket is grouped away from its owner.
  Selecting a Workspace opens its Tickets view; rows fill available width, stay
  clickable across the row, and wrap long names.
- **Pull Requests** lives under Workspaces as a top tab strip (`workspaces-tabs`
  `pageActionBar` containing `workbenchStrip` with `workspaces-tab-workspaces`
  and `workspaces-tab-pull-requests`, default Workspaces), sharing the
  workbench tab design. The tab calls `openPullRequests` and retains PR
  browser/review state across tab switches: `maybeOpenPullRequests` opens only
  when uninitialized, not loading, and generation is zero. Reuse the existing
  PR candidate/picker, filters, paging, browser pane, and standalone review.
  `selectWorkspacesTab` sets `showWorkspaces=true` and toggles
  `showPullRequests`; `currentDestination` reports `destinationWorkspaces` for
  both tabs, `currentNavigationDestination` highlights Workspaces, and
  `destinationPullRequests` remains the programmatic mapping to the PR tab.
  PR breadcrumbs are `Workspaces / Pull requests` (Workspaces clickable back to
  the tab) and `Workspaces / Pull requests / Pull request review` (both
  ancestors clickable); review **Back** returns to the PR list inside the
  Workspaces tab. Do not render `nav-pullRequests` or a standalone Pull
  Requests destination. Keep the Workspaces landing **New workspace** and
  refresh icon actions in `workspaces-toolbar` on the shared top action-bar
  origin.
- **Quick requests** is a top-level destination page for the retained list with
  a single-level **Quick Requests** breadcrumb; selecting a Quick Request opens
  its terminal page with `Quick Requests / <name>` and the parent breadcrumb
  returns to that list.
- **Settings** is the unified page for **Models**, **Ports**, and
  **Repositories**, with a dedicated sub-navigation pane and
  `Settings / <section>` breadcrumbs. Route the sidebar Ports and Repositories
  shortcuts to those same Settings sections rather than standalone pages; the
  bottom Settings destination opens Models. Mirror the ticket sidebar shell in
  the Settings sidebar using the shared pane/heading helpers. Models owns the
  **Default model** (`default_model`, interactive sessions) and **Proposal
  model** (`proposal_model`, initial Quick Request/ticket proposals) selectors.
- The top-level **Tickets** destination opens the Recent Tickets screen: a
  cross-Workspace modification-time list with refresh, Browse Workspaces,
  loading/empty/error states, and rows opening the ticket workbench. It remains
  distinct from a Workspace's ticket browser. Selecting the Tickets destination
  from a ticket browser or active work page shows this destination, leaves the
  work page display without closing the active session/terminal, and preserves
  the underlying Workspace/ticket selection. The workspace **Tickets**
  breadcrumb still returns to that Workspace's ticket browser.
- The Change Review and Docs navigators, Pull Requests workspace pane, and Quick
  Requests middle list pane are shared sidebar/file panes under
  `appSidebarTheme`, keeping their splitter handles and flush scrollbars
  intact. Use the shared sidebar theme, row helpers, tree guides, and icons
  instead of re-specifying colors; white `appInput` fields inside these panes
  keep dark text/placeholder ink and muted labels, and menus opened from them
  keep the yellow menu theme.
- Use the shared `pageActionBar`, `secondSidebarPane`/`secondSidebarLayout`/
  `secondSidebarSinglePane`, and content inset/message helpers rather than
  hand-rolled padding, width, gap, or outer page frame. Component content
  applies padding once while list backgrounds, highlights, and dividers stay
  full-width. Keep navigation padding compact (go-gui defaults make rows and
  containers much larger) and lists vertically scrollable without horizontal
  scrolling.
- Verify navigation/layout with headless `TestRender` bounds at normal and
  narrow sizes, including long names and selected/unselected rows; native
  visual review is still required.
