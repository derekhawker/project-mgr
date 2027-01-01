# Go Project Manager

This is the Go/go-gui replacement project. It is separate from the current Tauri
application while the replacement is developed.

## Development

Requires Go 1.26 or newer and Python 3. go-gui is pinned in `go.mod` and
replaced by the minimal local copy in `third_party/go-gui`; see its README for
the carried cursor-hover deviation.

From this directory:

```sh
make dev
```

It builds and opens its own preview, watches application sources, and rebuilds
on save. Multiple `make dev` instances can run concurrently from the same
checkout or separate worktrees; each manages only the preview it launched. A
successful rebuild restarts only its own preview; a failed build leaves the last
preview running. Closing the preview or pressing Ctrl-C stops the watcher. This
is a process restart, not hot reload: navigation state is not retained. Do not
use this restart loop for live sessions or processes whose interruption would be
unsafe. Pass a fixture with `make dev ARGS='-app-data /path/to/data'`.

`make build` builds once; `make run` runs once. Run automated tests only when
needed for the change's behavior or risk; use `make test` for focused checks when
they are warranted.

For UI inspection, prefer the non-production F12 inspector overlay (layout
tree, properties, and bounds) or a headless `gui.NewTestWindow`/`TestRender`
layout tree over repeated screenshots. See
[testing and debugging](../docs/go-gui-testing-debugging.md) for the
inspector, clipboard-emulation, and accessibility-tree notes.

For live end-to-end testing, launch the separate `cmd/pm-live` binary; by
default it selects the non-primary output from `kscreen-doctor -j` (priority 1
is primary; `xrandr --listmonitors` fallback) and creates a no-focus native
Wayland layer-shell top surface there, or use `-position X,Y` on X11. Drive the
running window through `cmd/pmctl` human-level actions (`snapshot`, `click`,
`focus`, `type`, `key`, `tab`, `scroll`, `wait`) over an opt-in Unix socket.
Never target the primary output unless `-allow-primary-output` is explicitly
justified. See the [live GUI control API](../docs/live-gui-control.md); the
normal app does not import the control code.

## Current Go slice

This is a developing partial replacement, not full application parity. The
current preview implements:

- **Application shell and navigation:** the [TorOS design
  system](../docs/toros-design-system.md): a light-grey page/window, panel,
  rail, title-bar, modal, and scrollbar-gutter palette (`#DDDDDD`),
  warm-grey sidebars and file panes (`#C2C2BC`) with dark ink, pale-yellow
  menus/popovers/tooltips only (`#F5F0D0`) with golden menu states
  (`#EBCB71`), neutral light-surface selection (`#CCCCC6`), light-grey window
  chrome, 2px warm-grey element separators/borders, and the shared shadow
  border elevating distinct features such as the navigation rail, framed
  sidebar panes, and ticket workbench tabs. The rail uses dark rail ink with a
  right border/shadow; its header is a seamless TorOS window-title-bar strip
  (`#DDDDDD` face, bold title, ribbed expanded field, and a square
  nested-bevel toggle). Expanded destination icons use colorful accents, while
  blue stays a small hardware/icon/menu accent rather than a large UI surface.
  Inputs are white with dark text and a 1px blue outline everywhere, including
  inside sidebars; dropdowns open pale-yellow panes with golden
  highlighted rows while their fields stay white. Ghost buttons match their
  parent background; default buttons stay white raised controls with a 1px
  border, 2px corner radius, subtle darker bottom shadow, and a sunken pressed
  state (darker border, alpha fill, 1px content shift). Primary and danger
  buttons share that inline face with blue/red colored icons; high-level
  action wrappers centralize the role styles. Menus, popovers, context menus,
  and tooltips are the only pale-yellow surfaces, with golden
  hover/focus/pressed rows, 1px golden item separators, dark ink, a hard 2px
  black right/bottom border, and (for custom popovers/dropdowns) a 1px blue
  outline; menus opened from sidebars keep this yellow theme. Scrollable
  regions use a flush 15px `#DDDDDD` track with a centered 4px grey groove
  confined between 20px arrow zones and an elevated light-blue two-tone thumb
  with 1px ridges and hard shadow (idle bars hide when content fits). Checkboxes
  and radios use darkened `#C2C2BC` wells with 1px blue outlines and black
  X/center-dot marks; switches use the same grey/blue hardware palette;
  progress bars use a grey track with a light-blue fill; selected rows on light
  surfaces (nav rail, workspace picker, Workspace ticket list) use the neutral
  `#CCCCC6` selection fill/border with dark ink, while selected sidebar
  rows (ticket sidebar, Quick Requests rail, Docs and Change Review navigators,
  Pull Requests left pane) use lighter neutral grey `#D2D2CC` with dark ink and no
  selection border; the scrollbar hardware adapts to the surface behind it, so
  light surfaces (including the `#C2C2BC` sidebar) use the light
  track/groove/thumb while dark surfaces use a matching dark palette; breadcrumbs
  stay flat inline page
  content with colored icons and no right-side ribbing. A far-left `SidePanel`
  navigation rail sits beside the ticket sidebar, which auto-collapses to a
  24px gutter with an expand/collapse button only on the Change Review subpage
  while a ticket work session occupies the work page; every other workbench
  tab auto-expands it, manual toggles reset on tab switches, and it returns in
  full when the user goes back to the ticket browser. The rail defaults to 76px
  with short labels (**Tix**, **QRs**, **Wksp**, **PRs**, **Ports**, **Repo**)
  and no hover tooltips; its top toggle expands it to 196px with icons and full
  labels, and the expanded state is remembered in presentation preferences. It
  navigates between Tickets, Quick requests, Workspaces, Pull requests, and the
  Settings group (a **Settings** heading with a gear action opening Models,
  followed by Ports and Repositories shortcuts in sidebar order), with the
  active item on the neutral selection fill and the
  page-heading selected crumb carrying that destination's accent; the page
  heading stays flat on the light-grey page background with standard dark
  title text (no colored title text), and no top heading padding. All
  destinations share the same heading frame inset; top-level
  destination landing pages use single-level destination breadcrumbs
  (**Tickets**, **Quick Requests**, **Workspaces**, **Pull requests**) while
  nested views add ancestors, including unified **Settings / Models**, **Settings
  / Ports**, and **Settings / Repositories** pages. Top-level
  page action rows share a borderless 32px `pageActionBar` at the body frame
  origin so primary buttons align across pages. Selected nav items stay flat,
  shadowless neutral `#CCCCC6` fills with a 2px dark outer border and the
  outside focus glow instead of a white inset selection border; shadowed
  action buttons keep the theme's inset focus outline. **Create…** is a white
  raised inline action with a blue plus icon pinned at
  the bottom that fills the rail's inner row width in both states: collapsed it
  is a 62×28px `+` button, expanded it is a labeled **Create…** button, with
  icons on a fixed left column with the toggle and Create; its popover uses
  one shared 232px width with full-width item rows and golden separators in
  both rail states. The final destination rail item, **Tickets**, always opens
  the top-level Recent Tickets screen.
- **Workspaces destination:** a full page title **Workspaces** with a
  **Workspaces toolbar** holding **New workspace** and a refresh action for
  Workspace counts and recent tickets, both with tooltips, active-ticket count
  badges, per-Workspace
  session disclosures, and shared project-label groups. Selecting a Workspace
  opens its Tickets view. Its breadcrumb reads `Workspaces / <name> / Tickets`
  with **Workspaces** clickable back to the Workspaces page; the work page
  breadcrumb reads `Workspaces / <name> / Tickets / <ticket title>` with
  **Workspaces**, the Workspace name, and **Tickets** clickable. Breadcrumb
  ancestors share one explicit muted style while the selected title stays bold
  and dark.
- **Ticket Sidebar:** the Quick Requests recent panel sits above a small
  `#A8A8A1` seamless gap and a separate Tickets panel, both warm-grey
  (`#C2C2BC`) framed panes under the scoped sidebar theme; the **Quick
  Requests** and **Tickets** section
  headings are screen-reader-only semantics, with no Recent/Workspaces tab bar
  and no sidebar button linking to the full Quick Requests page. Recent
  session-backed tickets are ordered globally by modification time and grouped
  by consecutive display label, so equal labels can form separate groups when
  non-adjacent. Group labels are non-clickable bold muted dark-ink headings
  with breathing room; ticket rows use no per-ticket chevron arrows, have extra
  internal left padding, and adjacent rows are separated by a full-width 2px
  darker `#9C9C95` `torOSSidebarRowLine` bottom rule rather than tree
  connectors. Selected rows use lighter neutral grey `#D2D2CC` with dark ink and no
  selection border. Workspaces, Pull
  Requests, and the Tickets shell share one flush second-sidebar layout
  component with no outer page frame, 280px sidebar panes, 8px internal pane
  padding, no sidebar/content gap, and framed panes carrying a 2px
  `torOSSidebarSeam` border plus the shared elevation shadow; Pull Requests
  and the
  Tickets sidebar use a fixed 280px sidebar pane while Workspaces uses one
  full-width single pane. The ticket sidebar's outer `torOSSidebarSeam` column
  adds no padding of its own: its Quick Requests and Tickets panels span the
  full 280px pane flush with the shared frame, so their 8px pane padding and
  content inset match the Pull Requests and Workspaces panes instead of
  stacking outer and inner padding. Content and panes reach the right and
  bottom window edges without extra outer padding. The Tickets page heading
  uses the same shared page heading frame as other destinations and spans
  above both the ticket sidebar and right-side content. The top-level
  **Tickets** destination
  shows the Recent Tickets screen: recently worked-on session-backed tickets
  across all Workspaces in modification-time order with Refresh, Browse
  Workspaces, loading/empty/error states, and Open/Resume row actions. Clicking
  Tickets from a work page leaves the work-page display without closing the
  active session or terminal; a Workspace's ticket browser and its clickable
  **Tickets** breadcrumb remain separate. Rows use compact contextual-menu
  padding without a wasted wrapper inset. Selecting a ticket enters the real
  Work/resume flow for its Workspace; the ticket sidebar auto-collapses only on
  Change Review and stays expanded on the other workbench tabs.
- **Workspace tickets:** active and archived lists selected by an
  Active/Archived button-style switch in a compact aligned table with inline
  Work/Resume actions and a per-row hamburger menu for Change label and eligible
  Cancel or Restore actions; any ticket with a recorded `work_session_id`
  (including `done` and `cancelled`) exposes enabled Resume in both scopes,
  while done and cancelled tickets without a session have no Work/Resume
  action; Create ticket actions remain visible in archived
  scope; active-session rows keep Cancel unavailable and explain why in the
  menu; a shared icon-button component for icon-only Refresh and disclosure
  actions plus content-sized labeled icon actions, with SVG icons tinted from
  each button variant's label hue at a quieter opacity; sorted dropdowns that
  become filterable comboboxes above seven items; a resizable list/reader
  split with a right-aligned list toolbar, stacking the list above the reader
  below 1000px with a wrapping header; a reader
  with status-badge header and stacked key/value metadata whose text is
  selectable and copies cleanly; Settings > Models selectors for the default
  session model and the separate free-model proposal model; cancel and restore
  lifecycle actions that preserve ticket files; and a Create
  ticket wizard built on the shared application modal frame (compact padding,
  shared numbered step indicator, progress/status, error slot, and Workspace
  label pinned above the scrolling form, fixed footer with quiet Cancel/Close
  left and Back + primary right, and optional **Create and start work** switch
  pinned above the footer in both steps) with an OpenCode proposal, review/edit
  step, and exclusive draft save. Multiline modal inputs grow with wrapped
  content from compact minimum heights up to explicit caps, then scroll
  internally. The Workspace toolbar
  groups ticket creation in a **Create…** menu,
  then danger-styled **Delete workspace…** with a leading trash icon, then
  **Edit** with a pencil icon. Ticket editing uses shared width-based named
  modal sizes (small, medium, large, extra large) with auto height that fits
  content and caps 24px inside the current window viewport on resize (per-usage
  height overrides only where needed and clamped on shorter windows), with
  create flows getting extra large room and the label editor showing only the
  first current label as a disabled input. Unverifiable ticket or retained-session worktrees resume silently via
  the recorded or fallback directory without a warning alert or metadata
  rewrite. The app watches `workspace-tickets/` recursively for Markdown file
  changes and, after coalescing bursts, refreshes the selected Workspace's
  active or archived list, Workspace counts, and session-backed navigation
  panels. Sessionless draft tickets appear in the Tickets browser list even
  though the sidebar and Workspaces disclosures remain session-backed. A
  background auto-archive coordinator started with the app and triggered by
  the watcher moves active `done` and `cancelled` ticket files into
  `archived/` with a quoted UTC millisecond `archived_at`, preserving all
  other bytes, status, session bindings, and CRLF; it skips ineligible entries,
  leaves destination collisions or concurrent-edit failures in place without
  blocking other moves, refreshes the selected active/archived list, counts,
  and recent/sidebar data after moves, and surfaces per-file failures in a
  dismissible app-wide notice without looping on watcher events.
- **Ticket work page:** a dedicated full work page opened from sidebar ticket
  links, Recent rows, and Work/Resume. Its breadcrumb reads `Workspaces /
  <name> / Tickets / <ticket title>`; the Workspaces crumb opens the Workspaces
  page, while the Workspace name and Tickets return to that Workspace's ticket
  browser without stopping the session or losing the selected ticket. On the
  work page the ticket sidebar auto-collapses to a 24px gutter with an
  expand/collapse button only on Change Review, auto-expands on Ticket,
  OpenCode, tool terminal, and Docs tabs, and returns in full in the browser. A single compact
  toolbar row combines an icon-only New
  session control left of a neutral tab strip (Ticket first, then OpenCode,
  tool terminals, Change Review, and Docs; ghost inactive tabs and a white
  active default-button tab with border and outset shadow) with refresh, Retry,
  and Tools at the right. The Ticket tab is its own page and is no longer listed in Docs. The
  page embeds the ticket's exact OpenCode session in an interactive PTY
  terminal (locally patched go-term v0.18.0) that receives keyboard focus for
  typing, with closeable OpenCode and tool terminal tabs, Ctrl/Cmd+click links,
  Restart for exited OpenCode terminals, and one large terminal-shaped skeleton
  while opening. Non-OpenCode tool terminal tabs auto-close when their process
  exits without Restart UI. Routine session status messages are not shown above
  the OpenCode terminal; recoverable errors stay visible. Resumed sessions use
  OpenCode's session location directory, while new sessions, Tools, and Docs
  use the ticket's validated worktree. Entering the Ticket tab or opening Tools
  reloads canonical Markdown from active or archived storage, updates title,
  status, metadata, and done/cancelled state without rewriting the ticket file,
  and refreshes the git-verified worktree directory so Tools handoffs and
  discovered commands follow external worktree edits; invalid or unavailable
  worktrees keep the current safe directory, and loaded Docs reload for a
  changed directory.
  **Create and start work** attaches the visible terminal and waits for it to
  stay alive before setting the model and sending the starting prompt; a
  delivery failure keeps the session bound and recoverable in the terminal.
  Closing a tab clears the ticket binding without deleting the OpenCode
  conversation, except closing a resumed `done` or `cancelled` ticket's tab
  keeps its recorded `work_session_id` so it can be resumed again; New session
  binds its replacement before closing the old terminal, is hidden for done
  and cancelled tickets, and is guarded so those tickets never create a
  replacement session. Archived tickets keep their archived scope for the
  Ticket tab and Retry; a missing recorded OpenCode session (including HTTP 404)
  fails clearly without creating a replacement. The terminal page uses the flush
  page frame so the terminal reaches
  the right and bottom window edges without a gap.
- **Tools and Docs:** the ticket browser, Workspace terminal page, and work page
  Tools menus are widened (~300px) custom popovers starting with **Open in…**
  and offering **Open in terminal**, **Open in external terminal**, **Open in
  IntelliJ**, and **Show in folder**. From the ticket browser, **Open in
  terminal** starts an app-owned shell in the Workspace checkout on a
  full-height Workspace terminal page with closeable tabs, the full ticket
  sidebar, a `Workspaces / <name> / Tickets / Terminal` breadcrumb, and state
  independent from the ticket workbench; closing or exiting the last tab returns
  to the ticket browser. The work page adds grouped discovered `package.json`
  scripts and `Makefile` targets for its current verified worktree target,
  refreshed when Tools opens and keyed by directory so a changed worktree
  reselects its commands; each opens an independent tool terminal tab that
  auto-closes on process exit, with automatic once-per-checkout `npm
  install` when `node_modules` is missing. Tools menus use bold muted section
  headings blended into the yellow pane labeled **package.json
  scripts** and **Makefile targets**; script rows indent under the group heading
  and every clickable row carries a black `torOSMenuInk` right-facing play
  icon, while ordinary actions stay unmarked at the normal row inset; the
  repository Tools menu omits a redundant Workspace name heading. Menu labels
  follow Tauri tab titles (`<repo> · npm run <script>`, `<repo> · make
  <target>`, `<repo> · npm install`) without directory suffixes. Tools sits in
  the same header location on the browser, Workspace terminal page, and ticket
  work page. The work page
  Docs tab discovers repository Markdown/text files in a collapsible
  source-relative tree beside a resizable rendered reader, with loading, empty,
  error, and disabled states; the ticket itself lives in its own tab.
- **Change Review:** a non-closable workbench tab before Docs that loads the
  ticket's repository comparison against `origin/main`, `origin/master`, local
  `main`, or local `master`, lists committed branch changes and staged,
  unstaged, and untracked files, classifies them into the ten review layers
  with ordered Workspace rules and path overrides, and renders virtualized
  unified or split diffs with one-line adaptive headers, default hiding for
  changes over 500 changed lines, full-context loading for tracked text files,
  and persisted Viewed state (viewed files hide their diff body). File headers
  and panel summaries show `+N −M` line-change counts; navigator rows omit them
  and per-row Viewed controls, use compact directory rows with subtle
  full-height 1px indentation guides, and share an 8px resize handle with Docs.
  The navigator is a warm-grey (`#C2C2BC`) panel under the scoped sidebar
  theme with dark ink, neutral hover overlays, fill-only neutral grey selected
  rows with no border, and white inputs; its diff surfaces use the `#DDDDDD` page
  grey. It offers layer selection (click/Shift-click), alphabetical
  expandable layer trees, branch/local grouping, search, and right-click
  category overrides for files and folders. A Rules popover shows effective
  YAML and runs asynchronous default-model OpenCode discovery with strict
  validation and preview before explicitly replacing Workspace rules. Docs and
  Change Review share a persisted resizable navigator width, and the diff
  layout persists, with storage failures shown as a dismissible app notice.
  Standalone Pull Request review reuses this same panel read-only, hiding
  workspace-only Refresh, Rules, and context menus while keeping shared
  navigator, layers, search, local in-memory Viewed toggles, split/continuous
  virtualized diff, merge-base-to-head full context, and line counts.
- **Create menu and New work modals:** the bottom of the left navigation rail
  holds a white raised **Create…** menu with a blue plus icon offering Quick Request, Ticket,
  Ticket from current session, Multiple Tickets, and Create Workspace;
  collapsed it is a full-width 62×28px `+` button that opens the same actions
  from a shared 232px popover, and the expanded labeled trigger fills the 182px
  inner width; both keep the Create icon on the rail's shared icon column and
  popover item rows fill the menu width in both states.
  Workspace pickers focus their filter on open, rank up to 20 Workspaces with
  recent completed tickets first then sort the rest alphabetically, and support
  Arrow Up/Down, Home/End, Enter, and Escape. Wizard modals share a numbered
  step indicator, progress panel directly under the heading with short
  summaries, a segmented `Prompt to send` control, and the shared footer
  layout. The Quick Request working directory defaults to OpenCode's live
  default directory. Create from current session captures the idea first,
  infers a destination Workspace from the conversation and candidate
  Workspaces, and lets the user correct or choose the Workspace in review.
  Create Workspace chooses an enabled repository through a
  filterable combobox with a suggested editable title, or creates an empty
  Workspace with title and description. Create Multiple Tickets reviews
  editable proposals and Start work choices in split panes, saves drafts before
  starting work, and preserves saved tickets, remaining drafts, and
  incomplete-file recovery across retries and close.
- **Quick Requests:** capture an original prompt and working directory, review
  an editable suggested prompt selected by default (or choose the read-only
  original), and create a tracked session whose terminal page opens only after
  startup acceptance. Startup retry reads history first and fails closed without
  resending an accepted prompt; recovery blocks cancellation until resolved. The
  sidebar rail shows recent Quick Requests under their generated short title
  (not the original prompt); the top-level **Quick requests** destination
  provides the full retained-list page with literal title search, explicit
  Open, pin/unpin, and bulk delete with confirmation; group headings and
  separators stay visible while filtering. The full-list page uses the
  single-level **Quick Requests** breadcrumb, and a Quick Request terminal page
  reads `Quick Requests / <name>` with the parent breadcrumb returning to that
  page.
- **Text selection:** static text in lists, readers, metadata, and Markdown is
  selectable and copyable with clean copied content (no invisible break
  characters). Text nested inside clickable controls (such as port summary
  rows and Pull Request row metadata) is not focusable, keeping the pointer
  cursor stable instead of flickering to a text caret; labels painted by
  clickable controls such as buttons, menus, and tabs remain non-selectable in
  the pinned go-gui widgets. That limitation is documented in
  `.agents/rules/go/controls.md`.
- **Settings destination:** the unified page for **Models**, **Ports**, and
  **Repositories**, with a 280px sub-navigation sidebar matching the Ticket
  Sidebar shell: an unframed darker seam column, a visible **Settings** heading
  strip styled like the ticket sidebar's **Active Sessions** strip, and a
  framed warm-grey section pane. Models exposes the default session model and
  the free OpenCode proposal model used by Quick Request, ticket, batch-ticket,
  and from-session proposals. The rail's Settings group has no separate
  Settings row; a gear action beside the Settings heading opens Models, and
  the Ports and Repositories rail shortcuts open the same unified Settings
  sections with the Settings sidebar rather than separate pages. Section
  presentation lives under `internal/ui/views/settings`. Proposal sessions
  grant free models scoped read-only access to the temporary proposal root or
  source session directory.
- **Repositories:** a Settings section also reachable from its rail shortcut: a directory tree grouped from saved scan directories with
  independent disclosure, aligned folder icons and row checkboxes at each
  nested level, search that retains ancestor folders, per-row enabled/disabled
  toggles with optimistic in-place saving, a repository library location form
  card with inline error, and an **Add directories** primary action left of a
  260px search field and labeled **Refresh** action, plus a folder picker and
  native multi-folder scan with exclusions, identity checks, and incomplete-scan
  safety. Rows show bold names with muted paths and trailing trash/status
  actions; delete mode shows an action bar with Cancel and danger **Delete
  selected (n)** plus separate confirmation, preserving multi-select soft-delete.
  **Refresh** rereads SQLite without scanning. Auto-sync and refresh actions
  keep the loaded tree in place instead of showing loader rows.
- **Ports:** a Settings section also reachable from its rail shortcut, with labeled **Refresh** and an
  owning **All listening ports** checkbox left of Reset/help, last-updated
  status below, a **Ports** editor header with tag/plain-text mode toggle,
  removable editable tags with in-place range editing, and process rows with a
  left disclosure summary and trailing danger stop icon. Expanded rows replace
  the summary identity line with labeled details; the default-ports tooltip
  uses spaced commas and ranges so it wraps inside its card.
- **Terminal flush layout:** ticket work pages, standalone session pages, and
  Quick Request pages keep the breadcrumb heading inset while the terminal
  content reaches the right and bottom window edges without a gap.

All current preview features, including Change Review, Pull Requests, Ports,
repository management, and the recent UI/UX corrections, are implemented in the
preview candidate but remain unchecked pending user usability review and native
visual checks. See
[the next Go journeys](../docs/features/next-go-journeys.md) and the
[feature log](../docs/feature-log.md). Platform backend requirements are
documented by [go-gui](https://github.com/go-gui-org/go-gui/blob/main/llms.txt);
the initial development target is Linux.
