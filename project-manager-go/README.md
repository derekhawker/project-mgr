# Go Project Manager

This is the Go/go-gui replacement project. It is separate from the current Tauri
application while the replacement is developed.

## Development

Requires Go 1.26 or newer and Python 3. go-gui is pinned in `go.mod`.

From this directory:

```sh
make dev
```

Close any separately launched Go preview before starting `make dev`. It builds
and opens one preview, watches application sources, and rebuilds on save. A
successful rebuild restarts only its own preview; a failed build leaves the last
preview running. Closing the preview or pressing Ctrl-C stops the watcher. This
is a process restart, not hot reload: navigation state is not retained. Do not
use this restart loop for live sessions or processes whose interruption would be
unsafe. Pass a fixture with `make dev ARGS='-app-data /path/to/data'`.

`make build` builds once; `make run` runs once. After validating the task's UI,
use `make test` for focused automated checks before delivery.

For UI inspection, prefer the non-production F12 inspector overlay (layout
tree, properties, and bounds) or a headless `gui.NewTestWindow`/`TestRender`
layout tree over repeated screenshots. See
[testing and debugging](../docs/go-gui-testing-debugging.md) for the
inspector, clipboard-emulation, and accessibility-tree notes.

## Current Go slice

This is a developing partial replacement, not full application parity. The
current preview implements:

- **Application shell and navigation:** a stacked C64 gray-bridge theme with
  dark chrome for the rail, a page-grey ticket sidebar without a dark frame,
  page grey behind ordinary pages, raised grey interior controls, C64
  destination accents, and a 2px maximum corner radius. Panels and sections step through the stacked greys instead of
  dark outline borders, and raised action buttons use an offset box shadow for
  depth rather than a heavy outline. A far-left `SidePanel` navigation rail sits beside the
  ticket sidebar, which collapses to a 24px gutter with an expand/collapse
  button while a ticket work session occupies the work page (default collapsed
  each time the workbench opens) and returns in full when the user goes back to
  the ticket browser. The rail defaults to 76px with short labels
  (**Tix**, **QRs**, **Wksp**, **PRs**, **Ports**, **Repo**) and no hover
  tooltips; its top toggle expands it to 196px with icons and full labels, and
  the expanded state is remembered in presentation preferences. It navigates
  between Tickets, Quick requests, Workspaces, Pull requests, Ports, and
  Repositories, with the active item and page-heading marker sharing that
  destination's C64 accent, the page heading kept flat on the page grey with a
  small accent vertical bar and standard dark title text (no colored title
  text), and no top heading padding. All destinations share the same heading
  frame inset. Selected nav items stay flat, shadowless accent fills with the
  outside focus glow instead of a white inset selection border; shadowed action
  buttons keep the theme's inset focus outline. **Create…** is a raised C64 blue
  action pinned at the bottom (a compact `+` trigger when collapsed), with
  expanded icons on a fixed left column with the toggle and Create.
- **Workspaces destination:** a full page title **Workspaces** with a
  **Workspaces toolbar** holding **New workspace** and a refresh action for
  Workspace counts and recent tickets, both with tooltips, active-ticket count
  badges, per-Workspace
  session disclosures, and shared project-label groups. Selecting a Workspace
  opens its Tickets view. Its breadcrumb reads `Workspaces / <name> / Tickets`
  with **Workspaces** clickable back to the Workspaces page; the work page
  breadcrumb reads `Workspaces / <name> / Tickets / <ticket title>` with
  **Workspaces**, the Workspace name, and **Tickets** clickable.
- **Ticket Sidebar:** the Quick Requests recent panel sits above a small gap
  and a separate Tickets panel on the page-grey background without a dark frame;
  the **Quick Requests** and **Tickets** section
  headings are screen-reader-only semantics, with no Recent/Workspaces tab bar
  and no sidebar button linking to the full Quick Requests page. Recent
  session-backed tickets are ordered globally by modification time and grouped
  by consecutive display label, so equal labels can form separate groups when
  non-adjacent. Group labels are non-clickable bold muted headings with
  breathing room; ticket rows use no per-ticket chevron arrows, have extra
  internal left padding, and adjacent rows are separated by a low-opacity
  partial-width bottom rule rather than tree connectors. The Tickets page
  heading uses the same shared page heading frame as other destinations and
  spans above both the ticket sidebar and right-side content. Rows use compact
  contextual-menu padding without a wasted wrapper inset. Selecting a ticket
  enters the real Work/resume flow for its Workspace, collapsing the ticket
  sidebar until the user returns to the ticket browser.
- **Workspace tickets:** active and archived lists selected by an
  Active/Archived button-style switch in a compact aligned table with inline
  Work/Resume actions and a per-row hamburger menu for Change label and eligible
  Cancel or Restore actions; Create ticket actions remain visible in archived
  scope; active-session rows keep Cancel unavailable and explain why in the
  menu; a shared icon-button component for icon-only Refresh and disclosure
  actions plus content-sized labeled icon actions, with SVG icons tinted from
  each button variant's label hue at a quieter opacity; sorted dropdowns that
  become filterable comboboxes above seven items; a resizable list/reader
  split with a right-aligned list toolbar, stacking the list above the reader
  below 1000px with a wrapping header and wrapped model-error detail; a reader
  with status-badge header and stacked key/value metadata whose text is
  selectable and copies cleanly; an app-wide OpenCode default model selector;
  cancel and restore lifecycle actions that preserve ticket files; and a Create
  ticket wizard built on the shared application modal frame (compact padding,
  shared numbered step indicator, progress panel directly under the heading,
  fixed footer with quiet Cancel/Close left and Back + primary right,
  scrollable body, in-place error/activity slot) with an OpenCode proposal,
  review/edit step, exclusive draft save, and optional start-work switch in the
  body. The Workspace toolbar groups ticket creation in a **Create…** menu,
  then danger-styled **Delete workspace…** with a leading trash icon, then
  **Edit** with a pencil icon. Ticket editing uses shared named modal sizes
  (small, medium, large, extra large), with create flows getting extra large
  room and the label editor showing only the first current label as a disabled
  input. Unverifiable ticket or retained-session worktrees resume silently via
  the recorded or fallback directory without a warning alert or metadata
  rewrite. The app watches `workspace-tickets/` recursively for Markdown file
  changes and, after coalescing bursts, refreshes the selected Workspace's
  active or archived list, Workspace counts, and session-backed navigation
  panels. Sessionless draft tickets appear in the Tickets browser list even
  though the sidebar and Workspaces disclosures remain session-backed.
- **Ticket work page:** a dedicated full work page opened from sidebar ticket
  links, Recent rows, and Work/Resume. Its breadcrumb reads `Workspaces /
  <name> / Tickets / <ticket title>`; the Workspaces crumb opens the Workspaces
  page, while the Workspace name and Tickets return to that Workspace's ticket
  browser without stopping the session or losing the selected ticket. The
  ticket sidebar collapses to a 24px gutter with an expand/collapse button while
  the work page is open and returns in full in the browser. A single compact
  toolbar row combines an icon-only New
  session control left of sidebar-style underline tabs (Ticket first, then
  OpenCode, tool terminals, Change Review, and Docs) with refresh, Retry, and
  Tools at the right. The Ticket tab is its own page and is no longer listed in Docs. The
  page embeds the ticket's exact OpenCode session in an interactive PTY
  terminal (go-term v0.18.0) that receives keyboard focus for typing, with
  closeable OpenCode and tool terminal tabs, Restart for exited terminals, and
  one large terminal-shaped skeleton while opening. Routine session status
  messages are not shown above the OpenCode terminal; recoverable errors stay
  visible. Resumed sessions use OpenCode's session location directory, while
  new sessions, Tools, and Docs use the ticket's validated worktree.
  **Create and start work** attaches the visible terminal and waits for it to
  stay alive before setting the model and sending the starting prompt; a
  delivery failure keeps the session bound and recoverable in the terminal.
  Closing a tab clears the ticket binding without deleting the OpenCode
  conversation; New session binds its replacement before closing the old
  terminal. The terminal page uses the flush page frame so the terminal reaches
  the right and bottom window edges without a gap.
- **Tools and Docs:** the ticket browser and work page Tools menus are widened
  (~300px) custom popovers offering OS handoffs; the work page adds an in-app
  shell terminal and grouped discovered `package.json` scripts and `Makefile`
  targets, each opening an independent tool terminal tab, with automatic
  once-per-checkout `npm install` when `node_modules` is missing. Menu labels
  follow Tauri tab titles (`<repo> · npm run <script>`, `<repo> · make
  <target>`, `<repo> · npm install`) without directory suffixes. Tools sits in
  the same header location on the browser and ticket work page. The work page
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
  The navigator offers layer selection (click/Shift-click), alphabetical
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
  holds a raised C64 blue **Create…** menu offering Quick Request, Ticket,
  Ticket from current session, Multiple Tickets, and Create Workspace;
  collapsed it keeps a `+` icon trigger that opens the same actions from a
  compact popover, and the expanded labeled trigger keeps the Create icon on
  the rail's shared icon column.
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
  separators stay visible while filtering. The Quick Request terminal
  breadcrumb returns to that page.
- **Text selection:** static text in lists, readers, metadata, and Markdown is
  selectable and copyable with clean copied content (no invisible break
  characters). Labels inside clickable controls such as buttons, menus, and
  tabs remain non-selectable in the pinned go-gui widgets; that limitation is
  documented in `.agents/rules/go/controls.md`.
- **Repositories:** a directory tree grouped from saved scan directories with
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
- **Ports:** a destination above Repositories with labeled **Refresh** and an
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
