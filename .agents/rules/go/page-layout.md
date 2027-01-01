---
paths:
  - "project-manager-go/internal/ui/widgets/page_layout.go"
  - "project-manager-go/internal/ui/widgets/second_sidebar.go"
  - "project-manager-go/internal/ui/widgets/destinations.go"
  - "project-manager-go/internal/ui/views/**/*.go"
  - "project-manager-go/internal/ui/change_review_prefs.go"
  - "project-manager-go/internal/ui/change_review_ui.go"
  - "project-manager-go/internal/ui/docs.go"
  - "project-manager-go/internal/ui/main.go"
  - "project-manager-go/internal/ui/navigation.go"
  - "project-manager-go/internal/ui/ports.go"
  - "project-manager-go/internal/ui/pull_requests.go"
  - "project-manager-go/internal/ui/pull_request_tools.go"
  - "project-manager-go/internal/ui/quick_requests.go"
  - "project-manager-go/internal/ui/recent_tickets_page.go"
  - "project-manager-go/internal/ui/repository_page.go"
  - "project-manager-go/internal/ui/settings.go"
  - "project-manager-go/internal/ui/sidebar.go"
  - "project-manager-go/internal/ui/ticket_actions.go"
  - "project-manager-go/internal/ui/workspace_terminal.go"
  - "project-manager-go/internal/ui/workspaces_page.go"
---

# Page layout

- Compose each Go page with a `pageHeadingSpec` (`masthead`, `layout`) or the
  `pageLayout` wrappers, supplying its destination id, title, and breadcrumb
  context. Keep the heading outside the page's loading, error, and content
  branches so changes to those states do not remove or move it. Top-level
  destination landing pages use single-level destination breadcrumbs with no
  ancestors: **Tickets**, **Quick Requests**, **Workspaces**, and **Pull
  requests**. **Ports** and **Repositories** are unified Settings sections
  even when opened from their rail shortcuts; they always use the Settings
  sidebar and `Settings / Ports` or `Settings / Repositories` breadcrumbs. Do
  not give a top-level page a second `Browse` / `All` / `Listening ports`
  level. Nested views add ancestors: Settings sections use
  `Settings / Models`, `Settings / Ports`, or `Settings / Repositories`,
  `Quick Requests / <name>`, `Pull requests / Pull request review`,
  `Workspaces / <name> / Tickets`, `Workspaces / <name> / Tickets / Terminal`,
  and `Workspaces / <name> / Tickets / <ticket title>`. The top-level Tickets destination shows the Recent Tickets
  screen with title **Tickets**, while a Workspace's ticket browser keeps its
  clickable Workspace breadcrumb.
- Top-level destination action rows share `pageActionBar(id, ...)`: a
  borderless, 32px minimum-height row with the shared 8px horizontal inset
  (`pageContentPadding`), centered vertically. Keep primary actions in
  `pageActionBar`; do not add per-page margins or panel inset around the
  toolbar. Toolbar panels such as `workspaces-page` and `recent-tickets-page`
  sit below the action bar, not around it. Do not reserve an empty message row
  above an action bar; show errors/notices below the controls when present.
  The primary button shape aligns on the same inset across the top-level
  Workspaces and Quick Requests pages and separately across the side-by-side
  unified Settings sections (Ports and Repositories); use
  `SizeBorder: gui.NoBorder` on the page body wrapper and action row so default
  1px container borders do not shift panel or button origins.
- Component-owned padding: outer panes, terminal surfaces, list backgrounds,
  row highlights and dividers stay full-width with zero padding. Forms, text,
  toolbars inside panels, loading/empty/error messages, and page content apply
  their inset **once** through the shared helpers in `internal/ui/widgets/page_layout.go`:
  `pageContentInset` and `pageMessageInset` use 8px all sides/left-right, and
  `pageMessageInsetWide` aligns messages to a 12px row inset. Do not stack pane,
  scroll, and row padding. Main ticket rows carry 8px vertical and 12px
  horizontal padding; the toolbar keeps 2/8 padding. Recent Tickets aligns its
  heading, toolbar, empty/error messages, and row content at 12px from the
  pane's inner edge (and the same trailing inset for Browse Workspaces), with
  subtle 12px status badges on a `torOSPage` light-grey face, 1px colored border, 4px radius,
  and 1px/4px vertical/horizontal padding (see `ticketStatusBadge` and the
  status palette in `controls.md`).
- Workspaces, Pull Requests, Settings, and Tickets share the flush second-sidebar geometry
  from `internal/ui/widgets/second_sidebar.go`: `secondSidebarWidth` (280),
  `secondSidebarPadding` (8, internal content inset), `secondSidebarGap` (0),
  and `secondSidebarInset` (0, no outer page frame). Use `secondSidebarPane`,
  `secondSidebarLayout`, and `secondSidebarSinglePane` rather than hand-rolled
  width, padding, or gap values; `secondSidebarColumnWidth` (280) is the
  sidebar consumed on split pages, and `ticketWorkSidebarColumnWidth` (24)
  includes the collapsed 24px gutter in the same flush geometry. Distinct
  panes carry their own 2px border (`torOSSidebarSeam` on sidebar/file
  panes, `torOSDivider` on light panes) and shared `torOSElevationShadow` so
  they separate without loose outer margins. The
  ticket sidebar's darker `torOSSidebarSeam` outer column has no padding; its
  stacked warm-grey Quick Requests/Tickets panels span the full 280px column
  width. Panel
  wrappers are full-bleed (`Padding: 0`) so scrollbars sit flush with the pane
  edge, and their scrollable content columns carry vertical
  `secondSidebarPadding` with zero horizontal sidebar padding through
  `appScrollable`, matching the Pull Requests pane edge and full-width
  dividers instead of compounding outer and inner padding. The Recent Tickets
  page list uses the same zero horizontal padding so its dividers reach both
  panel edges.
- For workspace-shell pages (`workspacePageParts` feeding
  `workspaceShellPageLayout`), place the heading across the full workspace width
  above both the 280px ticket sidebar and the right-side content. Do not put the
  Tickets/work page heading inside the right content column. With
  `secondSidebarInset` zero, `pageBodyInset` adds no outer padding: non-flush
  shell content and flush terminal content both reach the right and bottom
  window edges below the heading and right of the sidebar, while
  `secondSidebarFlushSidebar` keeps the sidebar aligned with the shared flush
  frame. While a non-standalone ticket work session
  occupies the work page, the ticket sidebar collapses to a 24px warm-grey
  (`torOSSidebar`) gutter with an expand/collapse toggle (`ticket-sidebar-gutter`,
  `ticket-work-sidebar-toggle`) **only on the Change Review tab**; every other
  workbench tab (Ticket, OpenCode/session terminals, tool terminals, Docs)
  auto-expands the 280px sidebar. Centralize tab switches through
  `setTicketWorkActiveTab` so the automatic state resets on each tab change,
  and keep `ticketWorkSidebarManual` only for a user's in-tab toggle override;
  reopening the ticket workbench resets to the automatic state for the current
  tab. Returning to the ticket browser, standalone session pages, Quick Request
  pages, and browser tool terminals without a ticket identity keep the full
  sidebar.
- Keep the page-heading masthead transparent, with no far-left accent marker,
  and leave the space to the right of the breadcrumb empty: do not add
  ribbing, stripes, rails, end caps, or other decoration there. Render the
  trail as inline page content, not buttons or raised tabs: each crumb is
  transparent with no fill, border, radius, or shadow; small colored icons;
  subtle 1px `torOSDivider` slanted separators; muted ancestors; and a
  standard dark bold selected title with the destination-accent icon. Keep
  the `page-heading` root and `page-heading:crumb:<id>` scoped crumb IDs.
- The destination accent's `Fill` (`appAccentForDestination`) colors the
  selected breadcrumb icon, while the active rail item uses the neutral
  `torOSSelectionFill` (`#CCCCC6`) selection fill with dark ink and a
  uniformly 2px dark selected outer border. The selected title stays standard
  dark theme text (no destination-colored title text); the masthead stays flat
  on the `#DDDDDD` page background with no background band, tint, border, or
  shadow.
  Keep the masthead row's top padding at zero with compact horizontal padding.
  All pages share `pageHeadingFrame`/`pageBodyInset`/`pageFrame` from
  `internal/ui/widgets/page_layout.go`; do not hand-roll a shell heading wrapper. The shared frame
  gives every destination heading the same 8px top and side inset (zero bottom
  inset), including workspace-shell pages whose heading spans the sidebar and
  content. Accent colors come from the supplied destination id, never from
  user-written title or breadcrumb text. Destination accents are Tickets blue,
  Quick requests ochre, Workspaces green, Pull requests lavender, Ports cyan,
  Repositories purple, and Settings ochre.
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
- `pageBodyInset` applies `secondSidebarInset` around non-flush page bodies;
  with the current flush shell (`secondSidebarInset = 0`) it adds no outer
  frame, so ordinary pages and terminal-bearing pages both reach the right and
  bottom window edges below the heading. Terminal pages still use
  `pageHeadingSpec.layout(content, true)` or
  `workspaceShellPageLayout(..., true)` so sidebar alignment and any future
  non-zero inset stay consistent.
- Keep navigator geometry panel-aware: subtract the current navigation rail
  width in every helper; workspace Change Review and Docs subtract
  `secondSidebarColumnWidth` (280 = 0px frame + 280px sidebar + 0px gap) when
  the sidebar is visible, or `ticketWorkSidebarColumnWidth` (24 = 0px frame +
  24px gutter + 0px gap) while a ticket work page has the sidebar collapsed.
  Standalone pages (including Pull Request review) subtract only the rail and
  shared page content padding (`2 * secondSidebarInset`). Use the shared
  `navigatorHandleWidth`, `secondSidebarWidth`, `secondSidebarInset`,
  `secondSidebarGap`, `secondSidebarColumnWidth`, `ticketWorkSidebarGutterWidth`,
  and `ticketWorkSidebarColumnWidth` constants rather than new literals.
- Keep the shared Change Review/Pull Request navigator compact: directory rows
  use 1px vertical button padding and 11px chevron/folder icons; file rows omit
  sidebar `+N −M` stats and per-row Viewed checkboxes (the **Unviewed only**
  filter, summary totals, and diff-header Viewed toggle remain). Render one
  subtle full-height 1px `torOSTreeLine` guide per ancestor level (or
  `torOSSidebarTreeLine` inside the dark Change Review/Pull Request navigator)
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
