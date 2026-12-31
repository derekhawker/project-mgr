# Feature log

Go replacement checklist: add abilities as they are discovered in the current
application. A check means the Go ability is implemented and verified, not just
that a related screen exists. Links provide entry points and workflow context.
This inventory is incomplete and grows throughout development.
The first ten identified follow-up tasks, Change Review, the newest ten
feature batch, the Go UI/UX feedback batch, and the navigation/sidebar follow-up
are recorded in [next Go feature tasks](features/next-go-journeys.md). They are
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
  [TorOS design system](toros-design-system.md): white page background, a
  pure-white main navigation rail with dark ink, golden active selection, and
  a single 3px opaque black right-edge shadow, a darker-grey ticket-sidebar
  seam (`#BDBDBD`), pale-yellow sidebars/file panes and menus (`#F5F0D0`)
  with golden selection (`#EBCB71`), light-grey chrome (`#DDDDDD`), 2px
  light-grey element separators/borders, and the shared shadow border on
  distinct features such as sidebar panes and workbench tabs. Blue stays a
  small hardware/icon/menu accent, not a large UI surface. The rail title
  strip is seamless white with no outer blue or inner grey frame, carrying the
  bold PM/Project Manager title, ribbed expanded field, and square nested-bevel
  toggle; expanded destination icons use colorful accents, and the active item
  has a golden fill plus a uniformly 2px dark outer border. Sidebars and inputs
  use the flush treatment: pale-yellow framed sidebar/file-tree panes without
  excess outer padding, no right/bottom page padding around content, whitish
  inputs with a 1px blue outline, dark recessed top/left borders, and 2px
  corners. Buttons share one raised shell (26–28px height, 8–10px padding,
  2px radius): default white face with 1px `#C8C8C4` perimeter and hard 2px
  `#858580` right/bottom outset; ghost actions keep that raised shell with a
  transparent face; primary uses `#A0CDF0` face, `#7999DA` perimeter, and
  `#5668AC` outset; danger uses `#EDC3BA` face, `#CF9084` perimeter, and
  `#8C3E34` outset, covering all delete/remove/discard/stop actions including
  icons. Flat rows, tabs, menus, and rail items use dedicated flat controls
  with no raised shell. Keyboard focus uses one external 2px `#454541` ring
  and `ColorBorderFocus`, with no inset focus rectangle or yellow glow.
  Buttons, menu rows, popover/dropdown triggers, breadcrumbs, checkboxes,
  radios, switches, segmented choices, and ticket-row actions activate on
  mouse release inside the pressed control; press shows pressed feedback,
  release outside cancels, and keyboard/assistive activation stays immediate.
  Selected buttons/rows use `appSelectedButton` for the golden fill plus
  one uniform 2px `#454541` outer edge inside the footprint with no label or
  icon shift; selected ticket rows in the ticket sidebar and Workspace ticket
  list use `appListRowButtonHighlight` for the golden highlight fill only with
  no selected-state border or focus perimeter (`appSelectedFillTheme` disables
  the outside FocusRing); workbench tabs use ghost inactive tabs and a white
  active tab with 1px `torOSControlBorder` and the shared outset shadow with no
  dark focus perimeter; selected menu rows use fill alone. Modal Cancel uses the quiet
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
  touching both sides without padding. Menus and popovers use pale-yellow panes
  with 1px blue outlines on custom panes, golden hover/focus/pressed rows, 1px
  golden item separators, dark ink, and a hard 2px black right/bottom border;
  selects and comboboxes share one custom `appDropdown` popover whose pane
  scrolls through the shared scrollbar wrapper with no reserved right gutter
  so menu dividers and list rules reach the right edge; overflowing dropdown
  trigger labels truncate with an ellipsis before the chevron using
  `appTruncateTextEnd`. Ticket status badges
  are subtle 12px labels on white with a 1px colored border, 4px radius, and
  contrasty colored ink (Draft `#858580`/`#454541`, In progress
  `#6E8FD0`/`#273E72`, Blocked `#B87266`/`#78352D`, Done `#6F9B57`/`#365D26`),
  and Workspace Tickets uses one 164×28px neutral segmented Active/Archived
  control with a white selected button face, ghost inactive half, one Tab stop,
  and Left/Right switching that restores each scope's sort. The default model
  selector keeps a compact trigger but opens a 600×550 menu pane for long model
  names. Workbench tabs sit on one neutral strip with ghost inactive tabs and a
  white active tab using the shared border and outset shadow, with no dark focus
  perimeter. Modal bodies are white with 12px
  insets, grey `#F6F6F2` title/footer bars, and pinned regions; dialogs dim the
  window with the dark olive `torOSModalCurtain` scrim instead of a drop
  shadow, wizard steps are 36px soft-blue active circles connected by a 1px
  rule, and Choose a Workspace pins a 28px filter above 36–40px flat rows with
  a golden selected row and 2px dark edge. Component-owned padding aligns
  non-list content at 8px and Recent Tickets/row content at 12px. Scrollable
  regions use a flush
  15px white track with a centered 4px grey groove confined to the middle
  between 20px arrow end zones, 3.8px grey arrow strokes, and an elevated
  light-blue two-tone thumb (1px `#7999DA` top/left, 2px `#5668AC` right/bottom,
  hard 2px shadow) with 1px ridges between 6px clear end bands, hiding idle
  bars; every scroll surface including dropdown lists routes through
  `appScrollable` with no content gutter. Checkboxes use recessed grey
  `#DDDDDD` square wells, 1px blue `#5668AC` outlines, and a crisp 2px black
  X; radios use a recessed grey circle with only a circular blue outline and
  circular darker left/top inset edge (no square border), with a black
  selection circle filling ~85% minus a 2px radius inset; inset borders darken
  left/top only while outset borders darken right/bottom only; switches use a
  custom 34×20px recessed control with a 1px blue inset pill outline, grey off
  track, black on track, constant white thumb, 180ms track-color transition,
  and no focus outline; progress bars use a grey track with a
  light-blue fill; selected Workspace rows use a golden highlight plus the
  shared 2px dark outer border, while selected ticket rows in the ticket
  sidebar and Workspace ticket list use golden highlight fill only with no
  border or focus perimeter; the current workbench ticket is marked
  independently in the sidebar; Markdown readers use the soft warm-grey
  `#EFECE4` surface; breadcrumbs are inline page content with colored icons,
  subtle 1px slanted separators, and no tab fill/border/shadow, far-left
  marker, or right-side ribbing; destination page headings stay flat on the
  white page background with standard dark title text and zero top heading
  padding; sidebar list padding is zero horizontally so dividers touch both
  sides; the collapsed ticket work sidebar gutter, heading, and toggle use
  pale yellow instead of page background; navigation rail items and Create
  show no hover tooltips; pending native visual review.
- [ ] Navigate between Tickets, Quick requests, Workspaces, Pull requests,
  Ports, and Repositories from a far-left short-label menu, expanded to icons
  and full labels with a remembered toggle, with the active item on the golden
  selection fill and the selected breadcrumb icon carrying each destination's
  accent.
- [ ] Open a Workspace from the Workspaces page and return to it from the
  clickable Workspaces breadcrumb.
- [ ] Find session-backed tickets in the separate sidebar Tickets panel (with a
  screen-reader-only heading) using full-width subtle 2px light-grey bottom
  separators between rows, with non-clickable group labels spaced apart from
  ticket text, and open their work sessions.
- [ ] See each Workspace's outstanding ticket count on the Workspaces page.
- [ ] Start new work using the Create menu at the bottom of the navigation.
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
- [ ] Choose the default model used for new ticket sessions.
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
  Cancel or Restore actions into a per-row flat-hamburger Popover menu with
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
  section headings, use full-width 2px light-grey bottom separators and
  spaced non-clickable group labels instead of per-ticket arrows or tree connectors,
  and remove the sidebar button linking to the full Quick Requests page.
- [ ] Move Workspaces to a top-level destination page, open a Workspace's
  Tickets view from it, and make the **Workspaces** breadcrumb clickable.
- [ ] Move the Quick Requests full list to a top-level destination.
- [ ] Replace the top destination bar with a far-left icon navigation menu that
  expands to text labels and remembers its state; pin Create at its bottom.
- [ ] See tooltips on the **Workspaces toolbar** actions (not on navigation
  rail destinations, Create, or the collapse/expand toggle), with rail icons
  staying put when the rail expands.
- [ ] Use short destination labels in the collapsed navigation rail while
  keeping a `+` icon for Create.
- [ ] Collapse the ticket sidebar to a 24px gutter with an expand/collapse
  button only on the Change Review subpage, auto-expand it on every other
  workbench tab, restore the full sidebar on return, and make the **Tickets**
  breadcrumb return to the ticket browser without closing the work session.

## Go UI issue fixes (implemented, pending validation)

Recorded in
[next Go feature tasks](features/next-go-journeys.md#go-ui-issue-fixes-implemented-2026-12-29-pending-validation),
implemented with focused headless/backend tests and native Wayland visual
checks, and unchecked pending user final review:

- [ ] Size the global Create popover consistently at 232px with full-width item
  rows in both navigation-rail states, and fill the rail's inner row width in
  both states: the expanded **Create…** trigger matches destination items, and
  the collapsed trigger is a full-width 62×28px `+` button.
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
- [ ] Auto-collapse the ticket sidebar to its 24px gutter only on the Change
  Review subpage; auto-expand it on Ticket, OpenCode/tool terminal, and Docs
  tabs, reset manual toggles on tab switches, and restore the automatic state
  when reopening the workbench.
- [ ] Open a top-level Recent Tickets screen from the **Tickets** navigation
  entry across all Workspaces, ordered by modification time with Refresh,
  Browse Workspaces, loading/empty/error states, and Open/Resume row actions,
  without closing an active work session when leaving the work page.
- [ ] Keep Create ticket modal progress, steps, errors, and Workspace context
  pinned above the scrolling form and the **Create and start work** switch
  pinned above the footer in both steps; multiline modal inputs grow with
  wrapped content from compact minimums up to explicit caps, then scroll
  internally without moving the pinned regions or footer.
- [ ] Standardize the second sidebar across Workspaces, Pull Requests, and the
  Tickets shell with one shared flush geometry (no outer page frame, 280px
  sidebar pane, 8px internal pane padding, no sidebar/content gap) and framed
  pale-yellow panel treatment (2px light-grey border plus the shared shadow
  border) while preserving the 24px collapsed ticket-work gutter and flush
  terminal pages. The Tickets page's white outer sidebar adds no padding of its
  own: its stacked Quick Requests and Tickets panels span the full 280px pane
  with the same 8px pane padding and content inset as Pull Requests and
  Workspaces.
- [ ] Give Tools menus clear script hierarchy: bold muted section headings and
  yellow-menu-blended group headings labeled **package.json scripts** and
  **Makefile targets**, with scripts indented under their heading text and
  every clickable row carrying a black `torOSMenuInk` right-facing play icon,
  without source bars; omit the redundant Workspace name heading from the
  repository Tools menu.
