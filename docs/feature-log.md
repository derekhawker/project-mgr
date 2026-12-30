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

- [ ] Use the stacked grey C64 gray-bridge theme (dark chrome rail, page-grey
  ticket sidebar without a dark frame, page grey backgrounds, raised grey
  interiors), C64 destination accent colors, raised
  3D-style action buttons with offset box shadows instead of outlines, 2px
  maximum radius, stacked-grey panel separation without dark section borders,
  active nav items without a white selection border, and flat ghost navigation
  and row controls; destination page headings stay flat on page grey with a
  small accent vertical bar and standard dark title text (no colored title
  text), zero top heading padding, and sit above the ticket sidebar plus
  right-side content on workspace-shell pages using the shared page-heading
  frame; navigation rail
  items and Create show no hover tooltips; pending native visual review.
- [ ] Navigate between Tickets, Quick requests, Workspaces, Pull requests,
  Ports, and Repositories from a far-left short-label menu, expanded to icons
  and full labels with a remembered toggle, with the active item and page
  heading carrying each destination's C64 accent.
- [ ] Open a Workspace from the Workspaces page and return to it from the
  clickable Workspaces breadcrumb.
- [ ] Find session-backed tickets in the separate sidebar Tickets panel (with a
  screen-reader-only heading) using low-opacity partial-width bottom separators
  between rows, with non-clickable group labels spaced apart from ticket text,
  and open their work sessions.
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
  seamless zero-spacing rows with partial-width bottom separators within a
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
  Cancel or Restore actions into a per-row hamburger menu.
- [ ] Tint button SVG icons from each button variant's label hue at a quieter
  opacity.

## Go navigation and sidebar follow-up (implemented, pending validation)

Recorded in
[next Go feature tasks](features/next-go-journeys.md#go-navigation-and-sidebar-follow-up-implemented-2026-12-21-pending-validation),
implemented with focused headless/backend tests, and unchecked pending user
usability review and native visual checks:

- [ ] Simplify the ticket sidebar: remove the Recent/Workspaces tab bar, stack
  a separate Quick Requests panel above a Tickets panel with screen-reader-only
  section headings, use low-opacity partial-width bottom separators and spaced
  non-clickable group labels instead of per-ticket arrows or tree connectors,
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
  Tickets shell with one shared 8px outer page frame, 280px sidebar pane, 8px
  pane padding, 8px sidebar/content gap, and borderless panel treatment while
  preserving the 24px collapsed ticket-work gutter and flush terminal pages.
  The Tickets page's page-grey outer sidebar adds no padding of its own: its
  stacked Quick Requests and Tickets panels span the full 280px pane with the
  same 8px pane padding and content inset as Pull Requests and Workspaces.
- [ ] Give Tools menus clear script hierarchy: bold muted section headings and
  marker-free panel-grey group bands labeled **package.json scripts** and
  **Makefile targets**, with scripts indented under their heading text and
  carrying blue (package scripts) or ochre (Makefile targets) source markers
  while ordinary actions stay unmarked; omit the redundant Workspace name
  heading from the repository Tools menu.
