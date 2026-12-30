---
paths:
  - "project-manager-go/internal/ui/**/*.go"
---

# Page layout

- Compose each Go page with a `pageHeadingSpec` (`masthead`, `layout`) or the
  `pageLayout` wrappers, supplying its destination id, title, and breadcrumb
  context. Keep the heading outside the page's loading, error, and content
  branches so changes to those states do not remove or move it. Top-level
  destination landing pages use single-level destination breadcrumbs with no
  ancestors: **Tickets**, **Quick Requests**, **Workspaces**, **Pull requests**,
  **Ports**, and **Repositories**. Do not give a top-level page a second
  `Settings` / `Browse` / `All` / `Listening ports` level. Nested views add
  ancestors: `Quick Requests / <name>`, `Pull requests / Pull request review`,
  `Workspaces / <name> / Tickets`, `Workspaces / <name> / Tickets / Terminal`,
  and `Workspaces / <name> / Tickets / <ticket title>`. The top-level Tickets destination shows the Recent Tickets
  screen with title **Tickets**, while a Workspace's ticket browser keeps its
  clickable Workspace breadcrumb.
- Top-level destination action rows share `pageActionBar(id, ...)`: a
  borderless, fixed 32px-high row placed directly at the page body frame origin
  with explicit `NoPadding`. Keep primary actions in `pageActionBar` rather than
  adding per-page top/left margins or panel inset around the toolbar. Toolbar
  panels such as `workspaces-page` and `recent-tickets-page` sit below the
  action bar, not around it. Do not reserve an empty message row above an action
  bar; show errors/notices below the controls when present. The primary button
  shape should align on the same top-left origin across Workspaces, Repositories,
  Ports, and Quick Requests; use `SizeBorder: gui.NoBorder` on the page body
  wrapper and action row so default 1px container borders do not shift panel or
  button origins.
- Workspaces, Pull Requests, and Tickets share the second-sidebar geometry from
  `second_sidebar.go`: `secondSidebarWidth` (280), `secondSidebarPadding` (8),
  `secondSidebarGap` (8), and `secondSidebarInset` (8). Use
  `secondSidebarPane`, `secondSidebarLayout`, and `secondSidebarSinglePane`
  rather than hand-rolled width, padding, or gap values; `secondSidebarColumnWidth`
  (296) is the frame + sidebar + gap consumed on split pages, and
  `ticketWorkSidebarColumnWidth` (40) includes the collapsed 24px gutter in the
  same frame/gap. The ticket sidebar's page-grey outer column has no padding;
  its stacked Quick Requests/Tickets panels span the full 280px column width
  and use `secondSidebarPadding` themselves, matching the Pull Requests pane
  edge and content inset instead of compounding outer and inner padding.
- For workspace-shell pages (`workspacePageParts` feeding
  `workspaceShellPageLayout`), place the heading across the full workspace width
  above both the 280px ticket sidebar and the right-side content. Do not put the
  Tickets/work page heading inside the right content column. Non-flush shell
  content keeps its 8px right/bottom/left inset through `pageBodyInset`; flush
  terminal content reaches the right and bottom window edges below the heading
  and right of the sidebar while `secondSidebarFlushSidebar` keeps the sidebar's
  shared left/bottom 8px inset. While a non-standalone ticket work session
  occupies the work page, the ticket sidebar collapses to a 24px page-grey
  gutter with an expand/collapse toggle (`ticket-sidebar-gutter`,
  `ticket-work-sidebar-toggle`) **only on the Change Review tab**; every other
  workbench tab (Ticket, OpenCode/session terminals, tool terminals, Docs)
  auto-expands the 280px sidebar. Centralize tab switches through
  `setTicketWorkActiveTab` so the automatic state resets on each tab change,
  and keep `ticketWorkSidebarManual` only for a user's in-tab toggle override;
  reopening the ticket workbench resets to the automatic state for the current
  tab. Returning to the ticket browser, standalone session pages, Quick Request
  pages, and browser tool terminals without a ticket identity keep the full
  sidebar.
- The heading marker and active rail item use the destination accent's `Fill`
  (`appAccentForDestination`), while the selected title stays standard dark
  theme text (no destination-colored title text); the masthead stays flat on
  the page grey with no background band, tint, border, or shadow. Keep the
  masthead row's top padding at zero with compact horizontal padding. All pages
  share `pageHeadingFrame`/`pageBodyInset`/`pageFrame` from `page_layout.go`;
  do not hand-roll a shell heading wrapper. The shared frame gives every
  destination heading the same 8px top and side inset (zero bottom inset),
  including workspace-shell pages whose heading spans the sidebar and content.
  Marker colors come from the supplied destination id, never from user-written
  title or breadcrumb text. Destination accents are Tickets blue, Quick
  requests ochre, Workspaces green, Pull requests lavender, Ports cyan, and
  Repositories purple.
- Use `workspaceTicketsHeadingSpec` for a Workspace's ticket browser and
  `workPageHeadingSpec` for its ticket work page so the **Workspaces**,
  Workspace name, and **Tickets** crumbs stay clickable. On the work page the
  Workspace name and **Tickets** return to the ticket browser without closing
  the ticket work session; **Workspaces** opens the Workspaces destination.
  Simple page headings disable ancestor crumbs but keep the selected title crumb
  enabled; Breadcrumb's disabled style wins over the selected style, so leaving
  the whole trail disabled would hide the selected title styling. Explicitly set
  `TextStyleDisabled` to the same small muted ancestor style as `TextStyle` so
  disabled ancestors do not fall back to the theme's differently sized disabled
  style.
- `pageLayout` keeps an 8px body frame around ordinary pages. Terminal-bearing
  pages use a flush `pageHeadingSpec.layout(content, true)` (or
  `workspaceShellPageLayout(..., true)`): keep the shared heading inset, but let
  the terminal surface reach the right and bottom window edges with no gap.
- Keep navigator geometry panel-aware: subtract the current navigation rail
  width in every helper; workspace Change Review and Docs subtract
  `secondSidebarColumnWidth` (296 = 8px frame + 280px sidebar + 8px gap) when
  the sidebar is visible, or `ticketWorkSidebarColumnWidth` (40 = 8px frame +
  24px gutter + 8px gap) while a ticket work page has the sidebar collapsed.
  Standalone pages (including Pull Request review) subtract only the rail and
  shared page content padding (`2 * secondSidebarInset`). Use the shared
  `navigatorHandleWidth`, `secondSidebarWidth`, `secondSidebarInset`,
  `secondSidebarGap`, `secondSidebarColumnWidth`, `ticketWorkSidebarGutterWidth`,
  and `ticketWorkSidebarColumnWidth` constants rather than new literals.
- Keep the shared Change Review/Pull Request navigator compact: directory rows
  use 1px vertical button padding and 11px chevron/folder icons; file rows omit
  sidebar `+N −M` stats and per-row Viewed checkboxes (the **Unviewed only**
  filter, summary totals, and diff-header Viewed toggle remain). Render one
  subtle full-height 1px `c64GrayBridgeTreeLine` guide per ancestor level
  through the shared `reviewTreeRow`/`reviewTreeGuides` helpers so file and
  folder rows stay aligned.
- Treat horizontal space in the shared Change Review/Pull Request navigator as
  scarce. Keep its outer inset at `reviewNavigatorInset` (4px), leave the scroll
  list and layer-files column without extra left padding, and keep root tree
  rows at `reviewTreeRowLeftInset` (2px) so first-level directory/file content
  starts within 8px of the navigator pane (`TestChangeReviewNavigatorUsesCompactLeftInset`).
  Never stack outer/navigator, scroll-list, layer-files, and tree-row left
  padding. Set `SizeBorder: gui.NoBorder` on navigator layout columns that do
  not need a visible border so default 1px borders do not compound the inset;
  nested indentation comes only from `reviewTreeIndent` guides.
