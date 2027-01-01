# Feature log

Go replacement checklist: add abilities as they are discovered in the current
application. A check means the Go ability is implemented and verified, not just
that a related screen exists. Links provide entry points and workflow context.
This inventory is incomplete and grows throughout development.
The first ten identified follow-up tasks, Change Review, the newest ten
feature batch, the Go UI/UX feedback batch, the navigation/sidebar follow-ups,
and the 2027-01-01 navigation reorganization around the ticket sidebar are
recorded in [next Go feature tasks](features/next-go-journeys.md). They are
implemented in the Go preview candidate with permanent focused headless/backend
tests; entries are checked once user usability review and native visual checks
confirm them.

## Next ten feature batch (implemented, pending validation)

The following abilities are recorded in
[next Go feature tasks](features/next-go-journeys.md) and implemented in the Go
preview candidate with permanent focused backend/headless tests. Unchecked
items remain pending user usability review and native visual checks:

- [ ] Edit a ticket's project label from ticket navigation, with discovered
  labels, filtering, custom creation, and atomic front-matter updates.
- [ ] Rename a Workspace from its ticket heading while synchronizing matching
  ticket labels and rolling back on failure.
- [ ] Delete a Workspace through a two-step modal that archives tickets safely
  first, then removes only its SQLite record and associations.
- [ ] Soft-delete selected repositories from the catalog in a multi-select flow,
  retaining files and Workspace associations and suppressing rediscovery.
- [ ] Inspect and filter listening TCP ports, expand process details, and stop a
  single verified process.
- [ ] Clone a GitHub repository from a URL into the repository library while
  creating a Workspace.
- [ ] Resume a ticket work session silently when a recorded worktree cannot be
  verified, using the recorded or fallback repository directory without an
  alert or metadata rewrite.
- [ ] Browse GitHub Pull Requests with repository/scope selection, persisted
  filters, paging, and search-limit handling.
- [ ] Open a standalone read-only Pull Request diff pinned to its verified
  base/head commits, reusing the shared Change Review panel with local
  in-memory Viewed state and merge-base-to-head full context.
- [x] Run discovered Pull Request repository commands in an interactive
  temporary embedded terminal from a verified app-owned detached checkout,
  showing the managed worktree path (and nested working directory), detecting
  pnpm/yarn/npm lockfiles, offering `Run <manager> install` when root
  dependencies are missing, and installing missing dependencies before package
  scripts while failing closed on ambiguous or symlinked lockfiles.
- [ ] Surface pending OpenCode permissions and forms across tracked sessions and
  on the work page.

## Application shell and navigation

- [ ] Use the TorOS-inspired look and feel documented in
  [TorOS design system](toros-design-system.md): `#DDDDDD` page/window/panel/
  title-bar/modal/scrollbar-gutter surfaces, warm-grey sidebars/file
  panes (`#C2C2BC`) with dark ink and a softer seam (`#A8A8A1`), pale-yellow
  menus/popovers/tooltips only (`#F5F0D0`) with golden menu states
  (`#EBCB71`/`#D6AE49`), neutral light-surface selection (`#CCCCC6` fill,
  `#D6D6D0` hover, `#BDBDB7` press, `#454541` edge), 2px visible warm-grey
  element separators/borders (`#B4B4AE`), and the shared shadow border on
  distinct features such as sidebar panes and workbench tabs. Blue stays a
  small hardware/icon/menu accent, not a large UI surface. The persistent ticket
  sidebar's destination icons use colorful accents, the active destination item
  has a neutral `#CCCCC6` fill plus a uniformly 2px dark outer border, and the
  sidebar body uses dark ink with subtle dark hover/press tones. Sidebars and
  inputs use the flush treatment:
  warm-grey framed sidebar/file-tree panes without excess outer padding, no
  right/bottom page padding around content, white inputs with dark text and a
  1px blue outline even inside sidebars, dark recessed top/left borders,
  and 2px corners. Sidebar widgets are built inside the scoped sidebar
  theme: primary/muted dark ink, subtle dark hover/press overlays, lighter neutral-grey
  selected fill (`#D2D2CC`) with no selection border, darkened icon/status
  accents, readable headings/badges, and row/tree rules tuned for the dark
  ground (`#9C9C95` row dividers darker than the `#C2C2BC` pane). The sidebar
  Tickets/QRs switcher uses the shared segmented control styling (28px
  `torOSPage` track with 1px `torOSControlBorder`, white raised selected
  segment, flat transparent inactive segments with light-control hover/press,
  transparent plain-text badge); there is no **All Tickets** button, and in QRs
  mode the standard raised default **All Quick Requests** button sits directly
  below the Create trigger (the top pane height differs by mode while bottom
  destinations stay anchored).
  Ticket workbench and Workspaces/Pull requests
  tabs share the `torOSSidebar` strip with `torOSSidebarRowLine` border, ghost
  inactive tabs, and a raised white selected tab. Buttons share one raised
  shell (26–28px height, 8–10px padding,
  2px radius): default white face with 1px `#C8C8C4` perimeter and hard 2px
  `#858580` right/bottom outset; ghost actions keep that raised shell with a
  transparent face; primary uses `#A0CDF0` face, `#7999DA` perimeter, and
  `#5668AC` outset; danger uses `#EDC3BA` face, `#CF9084` perimeter, and
  `#8C3E34` outset, covering all delete/remove/discard/stop actions including
  icons. Flat rows, tabs, menus, and sidebar destination items use dedicated
  flat controls with no raised shell. Keyboard focus uses one external 2px
  `#454541` ring
  and `ColorBorderFocus`, with no inset focus rectangle or yellow glow.
  Buttons, menu rows, popover/dropdown triggers, breadcrumbs, checkboxes,
  radios, switches, segmented choices, and ticket-row actions activate on
  mouse release inside the pressed control; press shows pressed feedback,
  release outside cancels, and keyboard/assistive activation stays immediate.
  Selected buttons/rows on light surfaces use `appSelectedButton` for the
  neutral `#CCCCC6` fill plus one uniform 2px `#454541` outer edge inside the
  footprint with no label or icon shift; selected Workspace ticket-list rows use
  `appListRowButtonHighlight` for the neutral fill only with no selected-state
  border or focus perimeter (`appSelectedFillTheme` disables the outside
  FocusRing); workbench tabs use ghost inactive tabs and a shared white
  default-button active tab with 1px `torOSControlBorder` and the shared outset
  shadow with no dark focus perimeter; selected rows inside sidebars use
  fill-only neutral grey with dark ink and no selection border or focus
  perimeter; selected menu rows keep the golden fill alone. Modal Cancel uses the quiet
  raised ghost shell. Menu and dropdown triggers use the shared raised default
  shell when closed and turn golden with the 1px blue outline and zero depth
  while open; Tools, global Create, and Workspace Create share one Popover
  chevron trigger (upward chevron on main nav Create, downward on Tools/
  Workspace Create) instead of native triangles, and open-state detection uses
  `appPopoverIsOpen`. Menu-button chevrons rotate over 160ms: closed they point
  toward where the menu will open, and open they point the opposite way. Button
  icons match dark label ink for every non-default variant and whenever text
  sits beside the icon, leaving only icon-only default buttons at 75% ink;
  menu-list icons are always black `torOSMenuInk`, including Tools play icons
  and dropdown options. Popover/menu panes animate open over 140ms with a 0→1
  fade and 0.96→1 scale, and modal frames animate with a 180ms fade and scale.
  Tooltips route through `appTooltip` for the yellow menu card. Every stacked
  list uses full-width subtle `appListDivider` rules
  touching both sides without padding. Menus, popovers, dropdowns, context
  menus, and tooltips are the only pale-yellow panes, with 1px blue outlines
  on custom panes, golden hover/focus/pressed rows, 1px golden item
  separators, dark ink, and a hard 2px black right/bottom border; menus opened
  from sidebars retain that yellow theme. Selects and comboboxes share
  one custom `appDropdown` popover whose pane
  scrolls through the shared scrollbar wrapper with no reserved right gutter
  so menu dividers and list rules reach the right edge; overflowing dropdown
  trigger labels truncate with an ellipsis before the chevron using
  `appTruncateTextEnd` and reveal the full value with a tooltip only when
  actually truncated. Both Settings > Models and Quick Request review model
  selectors are searchable, share a 360px trigger and 600×550 wrapped menu
  pane, auto-focus the filter on open with Up/Down/Enter keyboard selection,
  and group models under flat provider-company headings (`OpenAI`,
  `OpenCode`, `OpenRouter · <Company>`) sorted alphabetically with models
  alphabetical within each key; all catalog entries remain available,
  including duplicate names exposed by different providers. Ticket status badges
  are subtle 12px labels on the `#DDDDDD` page face with a 1px colored border,
  4px radius, and contrasty colored ink (Draft `#858580`/`#454541`, In
  progress `#6E8FD0`/`#273E72`, Blocked `#B87266`/`#78352D`, Done
  `#6F9B57`/`#365D26`), and Workspace Tickets uses one 164×28px neutral
  segmented Active/Archived control with a white selected default-button face,
  ghost inactive half, one Tab stop, and Left/Right switching that restores
  each scope's sort. Workbench tabs sit on one
  neutral `#DDDDDD` strip with ghost inactive tabs and a white active tab using
  the shared border and outset shadow, with no dark focus perimeter. Modal
  root/body/pinned/title/footer surfaces use `#DDDDDD` with 12px body insets
  and pinned regions while modal inputs stay white; dialogs dim the
  window with the dark olive `torOSModalCurtain` scrim instead of a drop
  shadow, wizard steps are 36px soft-blue active circles connected by a 1px
  rule, and Choose a Workspace pins a 28px white filter above 36–40px flat
  rows with the neutral `#CCCCC6` selected row and 2px dark edge. Component-
  owned padding aligns non-list content at 8px and Recent Tickets/row content
  at 12px. Scrollable regions use a flush
  15px `#DDDDDD` track with a centered 4px grey groove confined to the middle
  between 20px arrow end zones, 3.8px grey arrow strokes, and an elevated
  light-blue two-tone thumb (1px `#7999DA` top/left, 2px `#5668AC` right/bottom,
  hard 2px shadow) with 1px ridges between 6px clear end bands, hiding idle
  bars; every scroll surface including dropdown lists routes through
  `appScrollable` with no content gutter. Checkboxes use recessed
  darkened-sidebar grey `#C2C2BC` square wells, 1px blue `#5668AC` outlines,
  and a crisp 2px black X; radios use a recessed `#C2C2BC` circle with only a
  circular blue outline and circular darker left/top inset edge (no square
  border), with a black selection circle filling ~85% minus a 2px radius
  inset; checkbox and radio wells darken to `#B4B4AE` hover and `#A6A6A0`
  press; inset borders darken left/top only while outset borders darken
  right/bottom only; switches use a custom 34×20px recessed control with a
  1px blue inset pill outline, `#C2C2BC` off track (`#B4B4AE` hover, `#A6A6A0`
  press), black on track, constant warm-light `torOSControlHover` thumb, 180ms
  track-color transition, and no focus outline; progress bars use a warm-grey track with a
  light-blue fill; selected Workspace rows use the neutral `#CCCCC6` fill plus
  the shared 2px dark outer border, sidebar bottom destination buttons use the
  standard default raised white button variant (selected keeps the default
  face with dark bold ink and a 2px dark border), selected Workspace ticket-list rows use the
  neutral fill only with no border or focus perimeter, and selected rows in the
  ticket sidebar, Quick Requests pane, Docs/Change Review navigators, and Pull
  Requests left pane use the neutral grey fill-only sidebar fill with dark ink
  and no selection border; the current workbench ticket is marked independently
  in the sidebar; Markdown readers use the soft warm-grey `#EFECE4` surface;
  breadcrumbs are inline page content with colored icons, subtle 1px slanted
  separators, and no tab fill/border/shadow, far-left marker, or right-side
  ribbing; destination page headings sit in a consistent 28px light-grey
  `torOSPage` bar (2px radius, no border) aligned with the sidebar switcher,
  with standard dark title text and zero top heading padding; sidebar list
  padding is zero horizontally so dividers touch both sides; the persistent
  ticket sidebar uses framed light-grey (`#DDDDDD`) top and bottom destination
  panes around the warm-grey middle list inside the unframed `torOSSidebarSeam`
  outer column, with no collapse toggle, gutter, or static Active Sessions
  strip; bottom destinations use two
  rows (full-width Workspaces above compact Ports, Repos, and an icon-only
  26×26 Settings gear sized to its centered black gear with accessible label
  `Settings`); sidebar destination items
  and Create show no hover tooltips; pending native visual review.
- [ ] Navigate from the persistent 280px ticket sidebar on every page and
  workbench tab: Tickets/QRs switches the middle list, QRs shows last-7-days/
  pinned requests grouped Last 48 hours / Last 7 days / Older with a 24-hour
  badge, and in QRs mode a default-style **All Quick Requests** button below
  the Create trigger opens the full Quick Requests page (there is no **All
  Tickets** button). A divider separates the switcher from the full-width
  **Create…** trigger (opens below), and two bottom rows hold Workspaces above
  compact Ports, Repos, and the icon-only 26×26 Settings square sized to its
  centered black gear with the active destination marked by a 2px dark border
  and the selected breadcrumb icon
  carrying each destination's accent.
- [ ] Open Settings with a Ticket-Sidebar-style sub-navigation pane for
  **Models**, **Ports**, and **Repositories**, while the sidebar Ports and
  Repositories buttons open their unified Settings sections. The icon-only
  sidebar Settings gear (26×26 black icon-only square, accessible label
  `Settings`) opens Models.
- [ ] Switch between Workspaces and Pull requests with the shared warm-grey
  workbench tab design on the Workspaces page; Pull requests reuses the PR
  browser/filters/paging and standalone review with `Workspaces / Pull
  requests` and `Workspaces / Pull requests / Pull request review` breadcrumbs
  and Back to the PR list.
- [ ] Choose the default session model and a separate free OpenCode **Proposal
  model** from Settings > Models; use the proposal model for Quick Request,
  ticket, batch-ticket, and from-session proposals with scoped read-only
  permissions, and label the Quick Request review selector **Session model**.
- [ ] Open a Workspace from the Workspaces page and return to it from the
  clickable Workspaces breadcrumb.
- [ ] Find session-backed tickets in the sidebar Tickets mode (with a
  screen-reader-only heading) using full-width subtle 2px `torOSSidebarRowLine`
  bottom separators between rows, with non-clickable group labels spaced apart from
  ticket text, and open their work sessions.
- [ ] See each Workspace's outstanding ticket count on the Workspaces page.
- [ ] Start new work using the Create menu in the ticket sidebar top pane below
  the Tickets/QRs switcher and divider.
- [ ] Select and copy static text cleanly; labels inside clickable controls
  remain non-selectable under the current toolkit.

## Workspace tickets and workbench

- [ ] [Select a Workspace and read one of its tickets](features/workspace-tickets.md).
- [ ] Use the ticket browser and work page at narrow window widths.
- [ ] Refresh the selected Workspace's ticket list while retaining context.
- [ ] Reflect external ticket Markdown changes automatically and show
  sessionless draft tickets in the Tickets browser list.
- [ ] See accurate live OpenCode session indicators in the ticket sidebar and
  ticket list without stale `opencode-status` frontmatter overriding runtime
  state.
- [ ] Choose an active-ticket sort order: Status, Recently modified, or Title.
- [ ] Browse and read archived tickets in the selected Workspace.
- [ ] Choose and retain a separate sort order for archived tickets.
- [ ] Use **Create and start work** to create a ticket and open its work session.
- [ ] Create and review a ticket draft without starting work.
- [ ] Choose the default model used for new ticket sessions from Settings > Models.
- [ ] Start or resume work on a ticket from its Workspace.
- [x] [Resume a ticket with a recorded session](features/workspace-tickets.md#resume-a-ticket-with-a-recorded-session)
  (`done`, `cancelled`, or active work) from active or archived scope, keeping
  archived scope on the Ticket tab and Retry, hiding and guarding New session
  for done/cancelled tickets, rejecting missing sessions without creating a
  replacement, and preserving the session binding when the resumed tab closes.
- [x] [Automatically archive active finished tickets](features/workspace-tickets.md#automatically-archive-finished-tickets)
  (`done` and `cancelled`) with quoted millisecond `archived_at` while preserving
  bytes, status, bindings, and CRLF, using collision-safe moves that do not
  block other tickets and surfacing failures in a dismissible notice while
  refreshing list, counts, and recent data.
- [x] [Refresh the workbench ticket and verified Tools target](features/workspace-tickets.md#refresh-workbench-ticket-and-tools-target)
  when entering the Ticket tab or opening Tools, keeping loaded content while
  refreshing, updating title/status/body/metadata and done/cancelled state, and
  switching Tools and Docs to the freshly verified worktree without rewriting
  ticket Markdown or breaking Tools on reload failure.
- [ ] Cancel an eligible ticket without deleting its conversation.
- [ ] Restore a cancelled archived ticket as a draft.
- [ ] Open a dedicated ticket work page from a ticket link or Work/Resume and
  return to the ticket browser without stopping its session.
- [ ] Use interactive sessions, terminals, Tools, Docs, and Change Review.
- [ ] [Review committed and working-tree changes in Change Review](features/change-review.md)
  across every verified repository: comparison target and merge base,
  branch/local grouping, file statuses and metadata, global search across
  hidden layers, all-populated-layer defaults with **All changes**, explicit
  refresh, and alphabetical layer trees with click/Shift-click selection.
- [ ] Read virtualized continuous multi-file unified or split diffs with
  navigation, keyboard scrolling, one-line adaptive file headers, a
  scroll-tracked pinned header, Viewed progress and **Next unviewed** (viewed
  files hide their diff body), line-change counts in headers and summary
  totals, default hiding for changes over 500 changed lines with
  **Show diff**, per-file on-demand full context, copy/open path actions,
  persistent Viewed state, a compact folder-aligned navigator with a tight
  left inset and subtle 1px indentation guides, and a shared resizable
  Docs/Change Review navigator width with a wide resize handle and diff mode
  remembered across restarts.
- [ ] Add, edit, remove, and undo readable wildcard category rules from a file
  or folder category choice with live appearance/match preview, wildcard help,
  and repository scope; inspect quiet discovery progress, cancel discovery,
  rediscover, preview, and explicitly accept Workspace rules, or remove saved
  path overrides.
- [ ] Read a ticket in its own work-page tab beside Docs, with a single-block
  terminal loading skeleton while its session opens.
- [ ] Open external tools and run discovered repository commands from the
  ticket browser and work page with matching labels.
- [ ] Open an in-app terminal from Workspace Tools in a full-height
  Workspace-owned terminal page with closeable disambiguated tabs, full ticket
  sidebar, independent ticket-workbench state, shells that survive navigation
  and hidden pages, and cleanup when switching or deleting the Workspace.
- [ ] Open terminal links with Ctrl+click or Cmd+click while a child enables
  mouse reporting, keeping non-link Ctrl+click with the child.
- [ ] Auto-close exited non-OpenCode tool terminals without Restart or
  exited-state UI, returning temporary Pull Request tool terminals to review
  and keeping OpenCode Restart behavior.
- [ ] Create multiple tickets from one idea with recoverable partial saves.
- [ ] Edit a ticket's project label from ticket navigation.
- [ ] Manage Workspace lifecycle actions, including rename and safe deletion.

## Quick Requests

- [ ] Create, open, and manage Quick Requests.
- [ ] See Quick Requests under generated short titles in the sidebar without a
  separate all-Quick-Requests button.
- [ ] Search Quick Request titles on the top-level Quick requests page and
  return there from a Quick Request terminal breadcrumb.

## Other destinations

- [ ] [Browse registered repositories and see their enabled state](features/repository-catalog.md).
- [ ] Search registered repositories by name or path.
- [ ] Refresh the repository catalog without changing it.
- [ ] Browse repositories grouped by saved directories and manage the catalog.
- [ ] Enable or disable a registered repository.
- [ ] Add repository directories and discover their repositories safely.
- [ ] Remove registered repositories from the catalog without touching files or
  Workspace associations.
- [ ] Browse GitHub Pull Requests and review their changes.
- [ ] Inspect listening ports and manage selected processes.

## Go UI/UX feedback batch (implemented, pending validation)

Recorded in [next Go feature tasks](features/next-go-journeys.md#go-uiux-feedback-batch-implemented-2026-12-21-pending-validation),
implemented with focused headless/backend tests, and unchecked pending user
usability review and native visual checks:

- [ ] Use consistent width-based named modal sizes with auto height capped to the window viewport and kept capped on resize (explicit height overrides only per usage, clamped on shorter windows), give create flows larger room, and keep
  only the first current label as a disabled input in ticket label editing.
- [ ] Group Workspace ticket creation actions in one menu, place danger-styled
  Delete with a leading trash icon before Edit, and label Edit with a pencil
  icon.
- [ ] Give ticket sidebar rows extra internal left padding while keeping
  seamless zero-spacing rows with full-width bottom separators within a
  group.
- [ ] Browse redesigned Repositories and Ports pages with consistent toolbar
  placement, rows, delete-mode actions, Ports editor header and trailing stop
  icon, and wrap-safe default-ports tooltip formatting.
- [ ] Reuse the shared read-only Change Review panel for Pull Request review and
  show line-change counts in file headers and panel summaries.
- [ ] Polish the shared Change Review/Pull Request navigator with compact
  directory-row icon padding, a tight left inset without stacked padding,
  subtle full-height 1px indentation guides, no sidebar line counts or viewed
  toggles, and an 8px resize handle.
- [ ] Extend ticket, standalone session, and Quick Request terminal pages to the
  right and bottom window edges without a gap.
- [ ] Keep Work/Resume visible on ticket rows and move Change label and eligible
  Cancel or Restore actions into a per-row shared ghost-trigger Popover menu with
  golden separators and muted restriction subtitles.
- [ ] Use dark label-ink button icons for every non-default variant and any
  button with text beside its icon, keep icon-only default buttons at 75% ink,
  and keep every menu-list icon black `torOSMenuInk`.

## Go navigation and sidebar follow-up (implemented, pending validation)

Recorded in
[next Go feature tasks](features/next-go-journeys.md#go-navigation-and-sidebar-follow-up-implemented-2026-12-21-pending-validation),
implemented with focused headless/backend tests, and unchecked pending user
usability review and native visual checks:

- [ ] Simplify the ticket sidebar: remove the Recent/Workspaces tab bar, stack
  a separate Quick Requests panel above a Tickets panel with screen-reader-only
  section headings, use full-width 2px warm-grey bottom separators and
  spaced non-clickable group labels instead of per-ticket arrows or tree connectors.
  (The one-list-per-mode Tickets/QRs switcher and the **All Quick Requests**
  button below Create supersede the stacked-panel and no-link details; see
  Navigation reorganization around the ticket sidebar below.)
- [ ] Move Workspaces to a top-level destination page, open a Workspace's
  Tickets view from it, and make the **Workspaces** breadcrumb clickable.
- [ ] Move the Quick Requests full list to a top-level destination.
- [x] Superseded by Navigation reorganization around the ticket sidebar
  (2027-01-01): the top destination bar and far-left collapsible navigation
  rail/collapse controls were replaced by the persistent 280px ticket sidebar.
- [ ] See tooltips on the **Workspaces toolbar** actions (not on sidebar
  destinations or Create); the persistent sidebar stays fixed at 280px.
- [x] Superseded by Navigation reorganization around the ticket sidebar
  (2027-01-01): no collapsed rail labels or 24px ticket-sidebar gutter remain.
- [ ] Keep the **Tickets** breadcrumb returning to the ticket browser without
  closing the work session.

## Navigation reorganization around the ticket sidebar (implemented, pending validation)

Recorded in
[next Go feature tasks](features/next-go-journeys.md#navigation-reorganization-around-the-ticket-sidebar-implemented-2027-01-01-pending-validation),
implemented with focused headless tests and `go build ./...`, and unchecked
pending user final review and native visual checks:

- [ ] Replace the far-left navigation rail and sidebar collapse/gutter with a
  persistent 280px ticket sidebar on every page and workbench tab: the
  Tickets/QRs switcher sits at the top using the shared segmented control
  styling (28px `torOSPage` track with 1px border, white raised selected
  segment, flat transparent inactive segments), there is no **All Tickets**
  button, and in QRs mode a full-width default **All Quick Requests** button
  sits below the **Create…** trigger (so the top pane height legitimately
  differs by mode while bottom destinations stay anchored). A divider separates
  the switcher block from the full-width **Create…** trigger (opens below), and
  bottom destinations use two rows: Workspaces above a compact
  Ports/Repos/icon-only 26×26 black Settings gear row using default raised
  buttons; all page headings use a consistent light-grey 28px heading bar
  aligned with the sidebar switcher.
- [ ] List eligible Quick Requests from the last 7 days or pinned in sidebar QRs
  mode with created order, visible **Last 48 hours**/**Last 7 days**/**Older**
  groups and dividers, a default-style **All Quick Requests** button below
  Create, active row highlighting, and a 24-hour numeric badge on the QRs
  control omitted at zero.
- [ ] Move Pull Requests under a top Workspaces tab strip using the shared
  warm-grey workbench tab design while reusing the existing PR
  browser/filters/paging/review, retaining state across tab switches, and using
  `Workspaces / Pull requests` and `Workspaces / Pull requests / Pull request
  review` breadcrumbs with review Back.

## Go UI issue fixes (implemented, pending validation)

Recorded in
[next Go feature tasks](features/next-go-journeys.md#go-ui-issue-fixes-implemented-2026-12-29-pending-validation),
implemented with focused headless/backend tests and native Wayland visual
checks, and unchecked pending user final review:

- [x] Size the global Create popover consistently at 232px with full-width item
  rows; the persistent sidebar's expanded **Create…** trigger fills the inner
  row width. (The collapsed 62px rail trigger was superseded by Navigation
  reorganization around the ticket sidebar, 2027-01-01.)
- [ ] Avoid pointer/text-selection cursor flicker over buttons, clickable port
  summaries, Pull Request rows, and selectable text while keeping standalone
  static text selectable and copyable: remove focusable text nested in
  clickable controls, keep `WindowCfg.OnEvent` nil so go-gui idle pointer moves
  preserve the hover cursor, and deliver Escape/Change Review keyboard
  fallbacks through guarded non-global commands.
- [ ] Use one explicit muted ancestor breadcrumb style and bold/dark selected
  title across simple pages, workspace ticket browsers, and ticket work pages.
  Top-level destination pages use single-level destination breadcrumbs
  (**Tickets**, **Quick Requests**, **Workspaces**, **Pull requests**,
  **Ports**, **Repositories**), while nested views add ancestors such as
  `Quick Requests / <name>` and `Workspaces / <name> / Tickets / <ticket title>`.
- [ ] Align top-level page action rows on the shared 32px borderless
  `pageActionBar` origin directly below the heading frame, with Workspaces and
  Recent Tickets toolbars above their panels and Quick Requests no longer
  reserving an empty top message row or extra padding.
- [x] Superseded by Navigation reorganization around the ticket sidebar
  (2027-01-01): the ticket sidebar remains 280px on Change Review and every
  other tab; no collapse toggle or 24px gutter remains.
- [ ] Open a top-level Recent Tickets screen (the top-level **Tickets**
  destination; the sidebar **All Tickets** button was removed) across all
  Workspaces, ordered by modification time with Refresh, Browse Workspaces,
  loading/empty/error states, and Open/Resume row actions, without closing an
  active work session when leaving the work page.
- [ ] Keep Create ticket modal progress, steps, errors, and Workspace context
  pinned above the scrolling form and the **Create and start work** switch
  pinned above the footer in both steps; multiline modal inputs grow with
  wrapped content from compact minimums up to explicit caps, then scroll
  internally without moving the pinned regions or footer.
- [ ] Standardize the second sidebar across Workspaces, Pull Requests, and the
  Tickets shell with one shared flush geometry (no outer page frame, 280px
  sidebar pane, 8px internal pane padding, no sidebar/content gap) and framed
  warm-grey panel treatment (2px border plus the shared shadow border) while
  keeping the persistent 280px ticket sidebar and flush terminal pages. The
  ticket sidebar's warm-grey outer seam adds no padding of its own: its
  stacked light-grey top and destination panes around the warm-grey
  mode-selected middle span the full 280px pane with the same 8px pane padding
  and content inset as Pull Requests and Workspaces.
- [ ] Give Tools menus clear script hierarchy: bold muted section headings and
  yellow-menu-blended group headings labeled **package.json scripts** and
  **Makefile targets**, with scripts indented under their heading text and
  every clickable row carrying a black `torOSMenuInk` right-facing play icon,
  without source bars; omit the redundant Workspace name heading from the
  repository Tools menu.

## Go light-background and sidebar palette correction (implemented, pending validation)

Implemented in the ticket worktree with focused headless/backend tests and
unchecked pending native visual review:

- [ ] Replace white non-input surfaces with `#DDDDDD` (page/window, panels, nav
  rail, title bar, scrollbar gutter, modal root/body/pinned/title/footer,
  explicit diff backgrounds, workbench strip), keep inputs white with dark ink
  and labels from the enclosing theme, and leave default/ghost button styling
  and the white selected workbench tab unchanged. Decouple menus/popovers/dropdowns/context
  menus/tooltips from sidebars so only they keep the pale-yellow `#F5F0D0`
  pane and golden `#EBCB71`/`#D6AE49` states, including menus opened from
  sidebars. Convert ticket sidebar, Quick Requests rail, Docs/Change Review
  navigators, and Pull Requests left pane to the `#C2C2BC` warm-grey theme
  with `#A8A8A1` pane borders (no light outline), dark/muted ink, softer
  hover/press overlays, fill-only neutral grey selected rows with no selection
  border, darker `#9C9C95` row dividers, surface-adaptive scrollbars (dark
  surfaces use `#4A4A46` track, `#9A998F` groove/arrows, `#88AECB` thumb),
  darkened icon/status accents, readable headings/badges,
  and scoped construction so widget factories resolve sidebar defaults. Replace
  non-menu golden selections on light surfaces with neutral `#CCCCC6` fill,
  `#D6D6D0`/`#BDBDB7` hover/press, and dark ink/border. Verified with native
  visual review plus focused behavior tests: `TestAppTheme*` (palette and text
  contrast), `TestSidebarInputsStayWhiteWithDarkInk`,
  `TestActionButtonStateFills`,
  `TestScrollbarsAdaptToThemeSurface`,
  `TestHardwareControlsShowPointerFeedback`,
  `TestTicketRowMenuButtonMatchesActionHeightAndCentersIcon`, and the updated
  button, navigation, sidebar, modal, work-layout, and workspace-loading
  checks. Appearance-only token/layout assertions were kept out of a separate
  broad test suite; the retained checks cover theme scoping, pointer feedback,
  adaptive palettes, and real control geometry. Visible warm-grey `#B4B4AE`
  separators/borders and progress tracks replace the old `#DDDDDD` values that
  vanished on the page grey; docs/review splitters use the same divider.
  Multiline `appInput` fields use the transparent stock track with the
  non-interactive TorOS scrollbar overlay and reserved trailing padding;
  wizard steps use the shared breadcrumb pattern; switch, checkbox, and
  radio wells use the darkened sidebar grey `#C2C2BC` (`#B4B4AE` hover,
  `#A6A6A0` press). The ticket-row hamburger uses the shared
  `appPopoverMenuTrigger` ghost trigger, sized square to the active labeled
  action height with a centered icon. Inputs and the white default raised
  button face stay intentionally white; segmented controls and selected
  workbench tabs use the shared white default-button face over `#DDDDDD`
  tracks, and switch thumbs use warm-light `torOSControlHover`. All Go tests
  pass, including the merged main failures (hover cursor idle moves, expanded
  Create trigger width, flush page-layout expectations, and the removed Tauri
  migration fixture).

## Create modal input, scrollbar, step, and dismissal fixes (implemented and validated 2026-12-31)

Implemented and verified with focused tests and native review:

- [x] Keep text input fills static at `torOSInputFill` across hover, press, and
  focus, with no yellow hover background; render multiline textarea scrollbars
  through a transparent stock track plus a non-interactive `gui.DrawCanvas`
  TorOS overlay; the local go-gui fork fits textarea hit and draw geometry
  inside the input border with full-span single-axis tracks, and trailing
  padding keeps text clear of the bar.
- [x] Route input workflow modals through the reusable `openInputModal` wrapper
  so outside clicks do not dismiss them by default, while Escape, Cancel, and
  close actions still work.
- [x] Replace the circular modal step indicator with shared
  `wizardStepBreadcrumb` navigation: previous steps click back, completed steps
  show `checkmark-o`, future steps are plain and unbolded, and the active step
  uses a light-blue badge; wire back navigation across Create ticket, Create
  multiple tickets, Quick Request, and Workspace deletion flows.
- [x] Keep the cursor stable over modals: modal inputs preserve the I-beam
  across interior pointer moves via the local go-gui hover-static deviation,
  and custom controls/breadcrumbs use static hover cursors with hover fills
  from `IsHovered` in `AmendLayout`.
- [x] Remove checkmark icons from modal footer action buttons, including
  Generate Proposal, while keeping non-check action icons intact. Sources:
  `inputs.go`, `scrollbars.go`, `theme.go`, `modal_component.go`,
  `modal_wizard.go`, `toros_controls.go`, `third_party/go-gui/gui/view_input.go`,
  `input_styles_test.go`, `modal_behavior_test.go`, and
  `cursor_focus_test.go`.

## Top alert redesign (implemented and validated 2026-12-31)

Verified with focused headless tests and native Wayland visual review:

- [x] Redesign the three stacked top alerts with the shared `appAlertBanner`
  component: warm ochre attention alerts with `caution` and brick-red error
  alerts with `circleX`, dark ink contrast >= 4.5:1, 8/12 padding, bold title,
  optional detail and rows, and a shared 24px ghost close X on every alert.
- [x] Simplify top-alert copy: waiting rows show human title, muted context,
  and an explicit **Open session** button without repeated state or request
  IDs (details stay on the work-page panel); check failures show an error
  section above retained rows; archive failures list
  `Workspace · filename — reason` lines with human reasons for known
  collision/concurrent-edit errors; preference failures use
  **Couldn't load/save display preferences** with the setting named in detail.
- [x] Add waiting-input alert dismissal keyed by the current waiting
  signature and message: any waiting/request/message change re-enables it, and
  a later empty pass clears dismissal so a future session shows again. Poller
  timing and archive/preference triggers are unchanged.
- [x] Verified with focused tests
  `TestPendingInputsHelpersAndFailureRetainsBannerRows`,
  `TestPendingInputOrphanClickOpensStandaloneTerminalWorkbench`,
  `TestPendingInputSessionButtonsOpenTicketWorkbenchAndQuickRequestPage`,
  `TestTicketAutoArchiveCoordinatorFailureNoticeAndDismiss`,
  `TestAlertBannersRenderSemanticSurfacesIconsAndDismiss`,
  `TestPendingInputsAlertUsesOpenSessionButtonsAndDismissesUntilStateChanges`,
  `TestPendingInputsAlertFailureRetainsRowsUnderErrorSection`,
  `TestPendingInputsAlertErrorOnlyShowsErrorAlert`,
  `TestPreferenceNoticeUsesErrorBannerAndDismisses`,
  `TestPreferenceLoadFailurePopulatesErrorNoticeAndDismisses`,
  `TestPreferenceSaveFailureUsesErrorCopyAndNamesSetting`,
  `TestTicketArchiveFailureReasonsMapKnownErrorsAndKeepOthers`,
  `TestPendingInputsAlertLayoutStaysInsideNarrowAndWideWindows`,
  `TestTicketArchiveAlertLayoutWrapsMultiFailureLinesAtWideAndNarrowWidths`,
  `TestCombinedPendingInputAlertLayoutAtWideAndNarrowWidths`, and
  `TestTicketAutoArchiveCoordinatorStopIgnoresStaleResults`.


## Ticket work sidebar highlighting and persistent ticket terminals (implemented and validated 2026-12-31)

Implemented in the ticket worktree with focused headless/backend tests and
native visual review of the active sidebar row:

- [x] Keep ticket-started tool terminals and scripts alive for the app session
  while navigating to another ticket (including another Workspace) or page and
  back. Terminals are owned by their exact `(Workspace, ticket)` and appear only
  in that ticket's workbench; Workspace/PR/browser terminals keep their existing
  ownership, and cleanup runs on Workspace deletion, ticket cancel/restore, tab
  close, natural exit, and app shutdown.
- [x] Keep the navigation rail's full 3px black right border visible on every
  page and ticket sidebar: reserve the
  rail-shadow band before opaque page/sidebar content so panes start at
  `railRight + 3`.
- [x] Give the active ticket row a static main-nav (`torOSNavPanel`) fill in
  every hover, press, and focus state with 1px opaque black top and bottom
  rules only (`sidebarActiveTicketRowFrame` / `torOSNavRowBorder`); no
  connector, no side border, no own shadow, no focus perimeter, and no
  scrollbar cover. The border layer lives inside the row's own bounds,
  scrolls/clips with the row, passes pointer events through to the row button,
  and leaves the flush ticket-list scrollbar (painted after content) fully
  visible over the row's trailing edge with nothing extending past it. Wrap
  ticket sidebar rows in the borderless context-menu scope
  (`AppBorderlessContextMenu`) so the ContextMenu wrapper's transparent 1px
  container border is removed only there and hover/selection fills reach both
  row edges with no background ring; standard `AppContextMenu` keeps its
  wrapper border so Change Review navigator rows stay aligned.
- [x] Removed the vestigial **Active Sessions** title strip from the
  ticket-work sidebar after the persistent sidebar replaced the old collapse
  toggle; the active ticket row marks the current session, panel section
  headings remain screen-reader only, and group-label rows use the sidebar
  divider fill (`torOSSidebarRowLine`) so they recede into the pane.
- [x] Use the raised ghost icon button for the ticket-sidebar collapse control
  (1px `torOSControlBorder` perimeter + 2px `appButtonShadow` outset) instead
  of a flat borderless row button; the expanded strip uses 24×24px and the
  collapsed 24px gutter uses 20×20px so the outset stays visible inside it.
- [x] Enter ticket work directly from sidebar and Recent Tickets selections
  without the Workspace ticket-browser loading interstitial: same-Workspace
  clicks call `startWork` directly and cross-Workspace clicks start work
  immediately while the owning Workspace's ticket list loads quietly in the
  background, keeping sidebar controls, title, and active row highlight
  stable.
- [x] Verified with
  `TestSidebarActiveTicketRowUsesRaisedNavSurfaceAndTopBottomBorders`,
  `TestActiveTicketRowBordersClipAndScrollWithRow`,
  `TestActiveTicketRowBordersStayClearOfScrollbar`,
  `TestNavigationRailBorderStaysFullyVisibleAcrossPages`,
  `TestTicketWorkSidebarControlsShowActiveSessionsTitle`,
  `TestTicketSidebarNavigationAvoidsWorkspaceLoadingInterstitial`,
  `TestTicketToolTerminalPersistsAcrossTicketNavigation`,
  `TestTicketToolTerminalCleanupScopes`,
  `TestSidebarTicketRowContextMenuWrapperAddsNoPadding`,
  `TestWorkspaceOpenInTerminalOpensIndependentPageTabsAndPreservesWorkbench`,
  `TestWorkbenchToolTerminalCtrlDClosesTabWithoutOpenCodeRestart`,
  `TestChangeReviewNavigatorUsesCompactLeftInset`, and the focused
  sidebar/navigation/terminal/workspace test groups; full `go test ./...`
  passes.

## Sidebar collapse controls, modal Enter submission, and progress strip (implemented and validated 2026-12-31)

> Sidebar collapse controls and the 24px ticket-work gutter described below were
> superseded on 2027-01-01 by the persistent 280px ticket sidebar in
> Navigation reorganization around the ticket sidebar. Modal Enter submission
> and the progress strip remain current.

Implemented in the ticket worktree with focused headless tests:

- [x] Replace the main navigation title bevel/ghost toggle and the ticket
  sidebar raised ghost toggle with flat disclosure affordances: the entire
  main heading strip is clickable with `chevronRight`/`chevronLeft`
  indicators, and the ticket sidebar uses a flat 24×24 centered toggle in its
  warm-grey controls strip and collapsed gutter.
- [x] Submit workflow modals on unmodified Enter (single-line and multiline
  fields via `modalEnterSubmit`/`SubmitOnEnter`) while Shift+Enter inserts a
  newline in multiline fields; wire Create ticket, Create multiple tickets,
  Quick Request/New work, ticket label, workspace creation, and Change Review
  rule inputs.
- [x] Render all workflow progress information in a full-width `ProgressStrip`
  directly below the modal header with `#454541` background, `#aaa` text, and
  black top/bottom borders across Create ticket, Create multiple tickets, and
  Quick Request.
- [x] Verified with
  `TestNavigationTitleStripIsFlatClickableDisclosure`,
  `TestCollapsedTicketSidebarGutterUsesFlatToggle`,
  `TestTicketWorkSidebarControlsShowActiveSessionsTitle`,
  `TestMultilineInputSubmitsOnEnterAndInsertsNewlineOnShiftEnter`,
  `TestWorkflowModalsSubmitOnEnterAndInsertNewlineOnShiftEnter`,
  `TestSingleLineModalFieldsSubmitOnEnter`,
  `TestCreateTicketModalPinsStatusAndAutoGrowsMultilineInputs`,
  `TestWorkflowModalsRenderProgressInHeaderStrip`, and
  `TestWizardProgressStatusUsesStatusDotAndStripInk`, plus `go build ./...`.

## Live GUI control API for testing (implemented and validated 2027-01-01)

Entry point: separate `cmd/pm-live` launcher and `cmd/pmctl` client over an
opt-in Unix socket, documented in
[live GUI control](live-gui-control.md); normal `main.go` and its import graph
stay free of control code.

- [x] Launch the preview on a non-primary output as a no-focus native Wayland
  layer-shell top surface (`pm-live` with no `-output` or `-output auto`, or
  explicit `-output NAME`) or X11 `-position X,Y`. Auto selection reads
  `kscreen-doctor -j` (`priority` 1 = primary; lowest enabled+connected
  priority > 1 wins) with an `xrandr --listmonitors` fallback (`*` = primary),
  never hardcodes a connector name, and refuses an explicit primary output
  unless `-allow-primary-output` is set. Output mode uses
  `zwlr_layer_shell_v1` anchored to all edges, exclusive zone -1, keyboard
  interactivity none, empty input region, so it fills the non-primary output
  without compositor focus, taskbar entry, or real input; failure exits nonzero
  without falling back to an activating X11 window. Evidence on this KDE
  Wayland desktop: `kscreen-doctor -j` reports HDMI-A-1 priority 1 (primary)
  and eDP-1 priority 2, `xrandr --listmonitors` marks HDMI-A-1 with `*`, and
  a `zwlr_layer_shell_v1` top-layer probe on eDP-1 produced KWin output eDP-1,
  geometry 2048x1280, `active=false`, `skipTaskbar=true`, unchanged active
  window PID, and a ScreenShot2 frame visible fullscreen on eDP-1. A live
  `pm-live` auto run (no `-output`) reproduced the same KWin state on eDP-1
  (`wantsInput=false`, `skipTaskbar=true`, active window PID unchanged before
  and after launch and `pmctl` actions), reported snapshot size 2048x1280,
  filled the output in ScreenShot2, drove real navigation/ticket/Quick
  Requests actions, refused explicit `-output HDMI-A-1` as primary, and routed
  `SIGTERM` through the normal close request so the socket was removed. Focused
  parser/selection tests cover KDE JSON, xrandr fallback, auto selection,
  explicit primary refusal, `-allow-primary-output`, single-output guidance, and
  validation; unknown output names still fail with the available names.
- [x] Drive a running window through the documented `pmctl` human-level
  operations (`snapshot`, `click`, `focus`, `type`, `key`, `tab`, `scroll`)
  and observation-only `wait`, using real widget event dispatch and layout
  observation. Verified with focused headless tests
  (`go test ./internal/livecontrol ./cmd/pm-live ./cmd/pmctl`) and the complete
  live example against a disposable `-app-data` fixture: rail navigation,
  Workspace refresh/open,
  ticket selection/scroll, Quick Request search typing/backspace, and Tab
  traversal, without OS pointer/keyboard hijacking.
- [x] Keep control isolated in `internal/livecontrol` (standard library plus
  public `*gui.Window` API) and the two `cmd` binaries; verified normal app
  dependency listing excludes `internal/livecontrol` and `pmctl` excludes
  go-gui. Closing the live window removes the `0600` socket through normal app
  cleanup.
