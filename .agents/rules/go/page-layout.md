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

- Compose pages with `pageHeadingSpec` (`masthead`, `layout`) or the
  `pageLayout` wrappers in `internal/ui/widgets/page_layout.go`, supplying the
  destination id, title, and breadcrumb context. Keep the heading outside the
  page's loading, error, and content branches so state changes do not remove or
  move it. All pages share `pageHeadingFrame`/`pageBodyInset`/`pageFrame`; do
  not hand-roll a shell heading wrapper. Keep the `page-heading` root and
  `page-heading:crumb:<id>` scoped crumb IDs, and keep shell/masthead containers
  around the bar ID-less for terminal safety (see `terminals.md`). Visual
  tokens/geometry belong to the design system and shared helpers, not rules.
- Breadcrumb semantics: top-level destinations use a single crumb matching the
  destination name (**Tickets**, **Quick Requests**, **Workspaces**, **Settings**
  sections use `Settings / Models`, `Settings / Ports`,
  `Settings / Repositories`). **Pull requests** is a Workspaces tab, so its
  pages read `Workspaces / Pull requests` and
  `Workspaces / Pull requests / Pull request review` with clickable ancestors.
  Nested views add ancestors: `Quick Requests / <name>`,
  `Workspaces / <name> / Tickets`,
  `Workspaces / <name> / Tickets / Terminal`, and
  `Workspaces / <name> / Tickets / <ticket title>`. Do not add a second
  `Browse`/`All`/`Listening ports` level to a top-level page.
- Use `workspaceTicketsHeadingSpec` for a Workspace ticket browser and
  `workPageHeadingSpec` for its work page so **Workspaces**, Workspace name,
  and **Tickets** stay clickable. On the work page, Workspace and **Tickets**
  return to the ticket browser without closing the ticket work session;
  **Workspaces** opens the Workspaces destination. Simple headings disable
  ancestor crumbs but keep the selected title crumb enabled: go-gui's disabled
  style wins over selected, so leaving the whole trail disabled hides selected
  styling. Set `TextStyleDisabled` to the same small muted ancestor style as
  `TextStyle` so disabled ancestors do not fall back to the theme's differently
  sized disabled style. Keep destination accents in
  `appNavigationDestinations`, derived from destination id, never from
  user-written title/breadcrumb text or hashed project ids/names.
- Use `pageActionBar(id, ...)` for top-level destination action rows; keep
  primary actions there, do not add per-page margins/panel insets, keep toolbar
  panels below the action bar, and do not reserve an empty message row above an
  action bar (show notices/errors below controls). Use `SizeBorder:
  gui.NoBorder` on the page body wrapper and action row so default 1px container
  borders do not shift panel/button origins. On Workspaces, the `workspaces-tabs`
  action bar occupies the shared action-bar origin/height and pushes the landing
  toolbar or PR browser/review directly below it.
- Apply spacing once through the shared helpers in
  `internal/ui/widgets/page_layout.go` (`pageContentInset`,
  `pageMessageInset`, `pageMessageInsetWide`); never stack pane, scroll, and row
  padding. Outer panes, terminal surfaces, list backgrounds, row highlights,
  and dividers stay full-width with zero padding so scrollbars sit flush with
  the pane edge; forms/text/toolbars/messages/content own the inset. Keep list
  panels' horizontal padding zero so dividers reach both edges; use
  `appScrollable`'s inner column for vertical content inset.
- `ticketView` wraps every page and workbench tab with the persistent ticket
  sidebar as the left sibling of the right content column (banners plus page).
  For workspace-shell pages (`workspacePageParts` feeding `workspaceShell`),
  keep the heading inside the right content column via
  `spec.Layout(content, flush)`; never place it across the sidebar. With
  `secondSidebarInset` zero, `pageBodyInset` adds no outer padding, so ordinary
  and terminal pages reach the right/bottom edges below the heading; terminal
  pages still pass flush layout so sidebar alignment stays consistent. The
  sidebar stays at its fixed width on every tab, including Change Review; there
  is no collapsed gutter, collapse state, or static Active Sessions strip.
  Returning to the ticket browser,
  standalone session pages, Quick Request pages, and browser tool terminals
  keep the full sidebar. The Removed navigation rail/title strip/All Tickets
  button are not part of the shell.
- Use the flush second-sidebar helpers in
  `internal/ui/widgets/second_sidebar.go` (`secondSidebarPane`,
  `secondSidebarLayout`, `secondSidebarSinglePane`, and the
  `secondSidebarWidth`/`secondSidebarPadding`/`secondSidebarGap`/
  `secondSidebarInset`/`secondSidebarColumnWidth` constants) instead of
  hand-rolled width/padding/gap values. The persistent app sidebar is separate
  from the second-sidebar pane (see `sidebar.md` for per-destination pane
  usage). Distinct panes separate with their own shared border and elevation
  shadow; full-bleed panel wrappers let scrollbars sit flush.
- Keep navigator geometry panel-aware: subtract the persistent sidebar width in
  every helper (Workspace Change Review/Docs subtract
  `secondSidebarColumnWidth`; read-only PR review uses page content width which
  subtracts the same sidebar plus `workspaceContentPadding`). Reuse
  `navigatorHandleWidth` and the shared sidebar constants instead of new
  literals or obsolete rail helpers.
- The shared Change Review/Pull Request navigator is space-constrained: keep
  one outer inset (`reviewNavigatorInset`), no extra left padding on scroll
  list/layer-files, and root tree rows at `reviewTreeRowLeftInset` so first
  level content starts within 8px of the pane
  (`TestChangeReviewNavigatorUsesCompactLeftInset`). Never stack
  outer/navigator, scroll-list, layer-files, and tree-row left padding; set
  `SizeBorder: gui.NoBorder` on navigator layout columns that do not need a
  visible border. Render one full-height guide per ancestor level via
  `reviewTreeRow`/`reviewTreeGuides` (nested indentation comes only from
  `reviewTreeIndent`). File rows omit sidebar `+N −M` stats and per-row Viewed
  checkboxes; the **Unviewed only** filter, summary totals, and diff-header
  Viewed toggle remain.
- Avoid loose outer margins around panes; use the shared pane border/elevation
  helpers. Sidebar/file panes use the shared sidebar surface/theme (see
  `sidebar.md`).
