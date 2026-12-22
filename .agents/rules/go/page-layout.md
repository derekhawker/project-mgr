---
paths:
  - "project-manager-go/internal/ui/**/*.go"
---

# Page layout

- Compose each Go page with a `pageHeadingSpec` (`masthead`, `layout`) or the
  `pageLayout` wrappers, supplying its destination id, title, and breadcrumb
  context. Keep the heading outside the page's loading, error, and content
  branches so changes to those states do not remove or move it. The top-level
  Workspaces page uses title **Workspaces**; the Tickets destination uses title
  **Tickets**.
- For workspace-shell pages (`workspacePageParts` feeding
  `workspaceShellPageLayout`), place the heading across the full workspace width
  above both the 280px ticket sidebar and the right-side content. Do not put the
  Tickets/work page heading inside the right content column. Non-flush shell
  content keeps its 8px right/bottom/left inset; flush terminal content reaches
  the right and bottom window edges below the heading and right of the sidebar.
  While a non-standalone ticket work session occupies the work page, collapse
  the ticket sidebar to a 24px page-grey gutter with an expand/collapse toggle
  (`ticket-sidebar-gutter`, `ticket-work-sidebar-toggle`) and default it to
  collapsed every time the ticket workbench opens. Expanding restores the 280px
  sidebar with its collapse control; returning to the ticket browser restores
  the full sidebar. Standalone session pages, Quick Request pages, and browser
  tool terminals without a ticket identity keep the full sidebar.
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
  the whole trail disabled would hide the selected title styling.
- `pageLayout` keeps an 8px body frame around ordinary pages. Terminal-bearing
  pages use a flush `pageHeadingSpec.layout(content, true)` (or
  `workspaceShellPageLayout(..., true)`): keep the shared heading inset, but let
  the terminal surface reach the right and bottom window edges with no gap.
- Keep navigator geometry panel-aware: subtract the current navigation rail
  width in every helper; workspace Change Review and Docs subtract the ticket
  sidebar width when visible, or the 24px gutter width while a ticket work page
  has the sidebar collapsed, while standalone pages (including Pull Request
  review) subtract only the rail and page content padding. Use the shared
  `navigatorHandleWidth` (8px), `workspaceSidebarWidth`, and
  `ticketWorkSidebarGutterWidth` constants rather than new literals.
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
