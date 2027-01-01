# UX Glossary

> **Transition in progress:** The approved ticket-first model and remaining
> proof are recorded in [`../workspace-ticket-workflow-proposal.md`](../workspace-ticket-workflow-proposal.md).

Use these terms consistently in user-facing copy, UX specifications, and product
discussions. For workflow behavior beyond the UX vocabulary, see
[`../application-workflows.md`](../application-workflows.md).

## Work and context

- **Workspace:** A project grouping coupled to one repository. Existing source
  checkouts stay where they are unless the user chooses otherwise.
- **Ticket:** A Workspace-owned Markdown work record outside Git. Selection sets
  context; the separate **Work** action opens or resumes its OpenCode session.
- **Ticket idea proposal:** Transient OpenCode-generated title and Markdown
  content shown for review before Rust creates a new `draft` ticket. It is not a
  ticket record or an interactive session.
- **Create and start work:** The ticket-creation choice that generates an
  actionable proposal, then starts an interactive implementation session and
  opens the ticket workbench after the user confirms the reviewed ticket.
- **Legacy Task record:** A retained pre-refactor database record, not a target
  product concept or a creation option. Existing archived metadata remains
  internal compatibility data and is not exposed as an in-app destination.
- **Quick Request:** A named one-off tracked item under the special Quick
  Requests workspace. It is important work with its own status and lifecycle,
  not a generic label for a user's text or an OpenCode interaction.
- **Prompt:** Text supplied to OpenCode. Call the initial user text the
  **original prompt** and text prepared for a new session the **starting
  prompt**. A prompt is not itself a product record; Quick Requests retain their
  original prompt as a field on the tracked request.
- **Repository context:** The single repository associated with a Workspace and
  used as the working directory for its ticket sessions and tools.

## OpenCode interaction

- **OpenCode session:** One OpenCode conversation, with history owned by
  OpenCode. Except for internal proposal steps, a session runs attached to an
  interactive terminal.
- **Waiting for input:** An OpenCode session with one or more pending question
  forms or permission decisions. This is a session attention state, separate from
  the ticket's workflow status; the user responds in the interactive terminal.
- **Interactive terminal:** The user's live interface to an OpenCode session or
  interactive tool process. Users watch progress and handle follow-ups,
  approvals, input, and changes there. The terminal is not an app-rendered
  transcript or a background-only process. Links open on Ctrl+click or
  Cmd+click, including while a child program enables mouse reporting; non-link
  Ctrl+click still reaches the child.
- **Terminal tab:** The application entry for an attached interactive terminal.
  Tabs belong to a Workspace, a temporary legacy Task record, a ticket
  workbench, a temporary Pull Request tool surface, or a Quick Request.
  Switching to another destination keeps the tab and process open; closing the
  tab stops its process. Ticket workbench tool tabs are owned by their exact
  ticket: navigating to another ticket or page keeps them alive for the app
  session (including across Workspace switches) but hides them from other
  tickets' workbenches, and they are cleaned up when the owning Workspace is
  deleted, its ticket is cancelled/restored, the tab is closed, the process
  exits, or the app shuts down. Non-OpenCode tool tabs auto-close when their process exits and
  show no Restart or exited-state UI, while OpenCode session terminals retain
  their Restart path.

## Screens and controls

- **Navigation rail:** The far-left collapsible application menu. It defaults
  to a 76px rail with short destination labels (**Tix**, **QRs**, **Wksp**,
  **PRs**, **Ports**, **Repo**) and no hover tooltips; the top toggle expands
  it to a 196px rail with icons and full destination labels.
  The expanded state is remembered. The rail body uses the light-grey
  `torOSNavPanel` (`#DDDDDD`) surface with dark rail ink and light-grey
  hover/press, while the rail header uses a seamless TorOS window-title
  treatment (`torOSTitleBarFill` borderless strip, bold title, ribbed expanded
  field, and a flat clickable heading strip with a chevron disclosure
  indicator: right when collapsed, left when expanded). A single 3px opaque black right-edge
  shadow separates the rail from every page, with page and sidebar content
  starting after the full shadow band so the border stays uninterrupted for
  the full height. The active
  destination uses the neutral `torOSSelectionFill` (`#CCCCC6`) selection fill
  with a uniformly 2px dark outer border; destination accents
  (Tickets blue, Quick requests ochre, Workspaces green, Pull requests
  lavender, Ports cyan, Repositories purple, Settings ochre) color the expanded icons and the
  selected breadcrumb icon. The expanded rail shows a **Settings** group
  heading with a right-aligned gear action that opens Settings > Models, and
  no separate Settings destination row; when collapsed, the heading and gear are
  hidden and only the divider remains. Ports and Repositories follow beneath it in the same order as the
  Settings sidebar (Models, Ports, Repositories). Page headings are inline breadcrumb trails with
  transparent crumbs, colored icons, and subtle 1px slanted separators on the
  light-grey `#DDDDDD` page, with standard dark title text (no colored title
  text), no far-left marker, and no top heading padding. All destinations share
  the same page-heading frame inset. Selected items stay flat, shadowless
  neutral fills with the outside focus glow and no inset focus outline;
  shadowed action buttons keep the inset focus outline. **Create** fills the
  rail row in both states: it is a full-width 62×28px white raised `+` button
  when collapsed and a 182px labeled white raised **Create…** button when
  expanded. Rail destinations, Create, and the collapse/expand toggle show no
  hover tooltips.
- **Ticket Sidebar:** The persistent left-hand pane beside the navigation rail.
  It shows recent Quick Requests above recent session-backed tickets as two
  warm-grey (`#C2C2BC`) framed panels (2px border plus the shared elevation
  shadow) inside a darker `torOSSidebarSeam` outer column that adds no padding
  of its own. The panels span the full fixed 280px pane width and use the
  shared 8px pane padding, matching the panel edge and content inset of Pull
  Requests (Workspaces uses the same flush frame and panel treatment as one
  full-width pane). Sidebar widgets resolve the scoped sidebar theme:
  dark ink, subtle dark hover/press overlays, fill-only lighter neutral-grey selected
  rows with no border, and white inputs with dark text. There is no
  Recent/Workspaces tab bar and no visible panel section headings; **Quick
  Requests** and **Tickets** remain screen-reader-only headings. On a ticket
  work page the sidebar control strip uses the warm-grey `torOSSidebar`
  fill and displays the visible bold **Active Sessions** title beside a flat
  borderless 24×24 chevron collapse toggle centered in both the strip and the
  24px collapsed gutter. The current ticket row keeps one `#DDDDDD` fill in every
  hover/press/focus state and is marked by 1px black rules along just its top
  and bottom edges; the navigation rail's 3px black right border stays
  continuous for the full height and is never interrupted by the row. The
  rules sit inside the row bounds, scroll and clip with the list, and end at
  the flush ticket-list scrollbar, which stays fully visible over the row's
  trailing edge instead of being covered. Hovering or selecting an inactive row
  fills the full row edge to edge. Group labels sit on the
  `torOSSidebarRowLine` divider fill so they recede into the pane and apart
  from ticket rows; ticket rows have extra internal left padding, and adjacent
  ticket rows are separated by a full-width 2px darker `torOSSidebarRowLine`
  bottom rule instead of chevron arrows or tree connectors. The Tickets page title spans above the sidebar and right-side
  content using the same shared page-heading frame as other destinations. This
  is distinct from the Workspaces page and its full ticket browser. Selecting
  a ticket enters its work page directly without flashing the Workspace
  ticket-browser loading state.
- **Recent Tickets screen:** The top-level **Tickets** destination, distinct
  from a Workspace's ticket browser. It lists recently worked-on session-backed
  tickets across all Workspaces in modification-time order with title,
  Workspace, status/ticket indicators, modified time, Refresh, Browse
  Workspaces, and loading/empty/error states; selecting a row opens or resumes
  that ticket's workbench.
- **Settings page:** The unified **Settings** page holds app settings in a
  dedicated 280px sub-navigation sidebar matching the Ticket Sidebar shell: an
  unframed darker seam column with a visible **Settings** heading strip styled
  like the ticket sidebar's **Active Sessions** strip above a framed warm-grey
  pane. Its sections are **Models**, **Ports**, and **Repositories**; Models
  edits the session **Default model** and the **Proposal model** used for
  internal Quick Request and ticket proposals. The Settings group gear opens
  Models, and the Ports and Repositories rail shortcuts open those same unified
  Settings sections with the Settings sidebar.
- **Breadcrumb trail:** The page-location trail in the heading frame, using one
  muted style for leading/disabled ancestor crumbs and a bold dark style for the
  selected title. Top-level destination landing pages show a single-level
  destination breadcrumb: **Tickets**, **Quick Requests**, **Workspaces**, or
  **Pull requests**. The **Settings** destination and its Ports and Repositories
  rail shortcuts use nested Settings crumbs: `Settings / Models`,
  `Settings / Ports`, or `Settings / Repositories`. Other nested views add
  ancestor crumbs: a Quick Request detail reads `Quick Requests / <name>`, a Pull
  Request review reads `Pull requests / Pull request review`, a Workspace
  ticket browser reads `Workspaces / <name> / Tickets`, and a ticket work page
  adds ` / <ticket title>`. See also **Navigation rail**.
- **Workspaces toolbar:** The horizontal action bar at the top of the
  Workspaces page, containing **New workspace** and a refresh icon action that
  reloads each Workspace's active-ticket count and recent tickets. Both actions
  expose hover tooltips. Top-level destination action rows share the same
  32px-high `pageActionBar` origin and alignment directly below the heading
  frame.
- **Create menu:** The dropdown at the bottom of the navigation rail offering
  Quick Request, Ticket, Ticket from current session, Multiple Tickets, and
  Workspace creation. It uses the same explicit 232px popover width and
  full-width item rows in both rail states; the collapsed trigger is a
  full-width 62×28px `+` button and the expanded trigger is a labeled white
  **Create…** button filling the 182px rail inner width; both triggers turn
  golden yellow with a blue menu outline while the Create pane is open.
- **New Work modal:** The dialog over the current destination used to capture
  and review a new Workspace or Quick Request. It is distinct from the New Work
  Create menu that opens it.
- **Workspace screen:** The main work area for a selected Workspace,
  including its session tabs, terminal, and toolbar. Distinct from the
  Workspace terminal page opened from browser Tools.
- **Workspace terminal page:** The full-height page opened by Tools → **Open in
  terminal** from the Workspace ticket browser. It owns closeable shell tabs
  for its Workspace, keeps the full ticket sidebar and Tools menu, uses the
  `Workspaces / <Workspace> / Tickets / Terminal` breadcrumb and stays
  independent from the ticket workbench. Navigating away hides the page while
  keeping its shells alive; Tools → **Open in terminal** reopens it. Switching
  to another Workspace or deleting it closes its shells and clears the page;
  closing or exiting the last shell returns to the ticket browser.
- **Change Review:** The single name for the repository-diff destination. Use it
  in toolbar labels and prose. Change Review is separate from OpenCode's
  interactive terminal.
- **Docs reader:** The destination for reading the selected ticket and discovered
  Markdown or text files by source-relative paths. The ticket is a special
  read-only item outside the repository; Docs is not a general file browser or
  editor.
- **Tools menu:** The menu opened by **Tools** in the Workspace Tickets view,
  Workspace terminal page, or ticket-workbench toolbar. The Workspace menu
  works without a selected ticket, offers **Open in terminal**, **Open in
  external terminal**, **Open in IntelliJ**, and **Show in folder**, and targets
  the Workspace repository checkout. **Open in terminal** launches an app-owned
  shell on the Workspace terminal page. The ticket-workbench menu includes
  project commands and uses the ticket worktree when recorded, otherwise the
  Workspace checkout; its labels match the Workspace menu, including **Open in
  terminal**. Discovered commands are grouped under yellow-menu-blended
  headings labeled **package.json scripts** and **Makefile targets**; script
  rows are indented under their heading and every clickable row carries a
  black `torOSMenuInk` right-facing play icon.

## Avoid as product vocabulary

- **Request** by itself: ambiguous. Use **Quick Request** for the tracked item
  and **prompt** for text.
- **View** by itself: too generic to identify a destination. Name the thing:
  **interactive terminal**, **Change Review**, or **Docs reader**.
