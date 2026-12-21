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

- **Ticket Sidebar:** Recent session-backed tickets ordered globally by
  modification time and grouped by consecutive display label, so equal labels
  can form separate groups when non-adjacent. Workspaces show active-ticket
  counts as compact badges with expandable, modification-ordered ticket rows
  and shared project-label groups. Selecting a ticket enters the real
  Work/resume flow for its Workspace.
- **Workspace tickets:** active and archived lists selected by an
  Active/Archived button-style switch in a compact aligned table with row-level
  Work/Resume, Cancel and Restore actions; Create ticket actions remain visible
  in archived scope; active-session rows keep Cancel disabled; a shared
  icon-button
  component for icon-only Refresh and disclosure actions plus content-sized
  labeled icon actions; sorted dropdowns that
  become filterable comboboxes above seven items; a resizable list/reader
  split with a right-aligned list toolbar, stacking the list above the reader
  below 1000px with a wrapping header and wrapped model-error detail; a reader
  with status-badge header and stacked key/value metadata whose text is
  selectable and copies cleanly; an app-wide OpenCode default model selector;
  cancel and restore lifecycle actions that preserve ticket files; and a Create
  ticket wizard built on the shared application modal frame (compact padding,
  shared circular step indicator, progress panel directly under the heading,
  fixed footer with quiet Cancel/Close left and Back + primary right,
  scrollable body, in-place error/activity slot) with an OpenCode proposal,
  review/edit step, exclusive draft save, and optional start-work switch in the
  body.
- **Ticket work page:** a dedicated full work page opened from sidebar ticket
  links, Recent rows, and Work/Resume. Its breadcrumb reads `Workspace /
  <name> / Tickets / <ticket title>`, and the Workspace name returns to that
  Workspace's ticket browser without stopping the session or losing the
  selected ticket. A single compact toolbar row combines an icon-only New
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
  terminal.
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
  and persisted Viewed state (viewed files hide their diff body). The navigator
  offers layer selection (click/Shift-click), alphabetical
  expandable layer trees, branch/local grouping, search, and right-click
  category overrides for files and folders. A Rules popover shows effective
  YAML and runs asynchronous default-model OpenCode discovery with strict
  validation and preview before explicitly replacing Workspace rules. Docs and
  Change Review share a persisted resizable navigator width, and the diff
  layout persists, with storage failures shown as a dismissible app notice.
- **Create menu and New work modals:** a top-navigation **Create…** menu offers
  Quick Request, Ticket, Ticket from current session, Multiple Tickets, and
  Create Workspace. The interim top-navigation placement is a shell adaptation;
  moving it to the bottom of the left sidebar remains a follow-up decision.
  Workspace pickers focus their filter on open, rank up to 20 Workspaces with
  recent completed tickets first then sort the rest alphabetically, and support
  Arrow Up/Down, Home/End, Enter, and Escape. Wizard modals share a circular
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
  (not the original prompt), and a full retained-list page provides literal
  title search, explicit Open, pin/unpin, and bulk delete with confirmation;
  group headings and separators stay visible while filtering.
- **Text selection:** static text in lists, readers, metadata, and Markdown is
  selectable and copyable with clean copied content (no invisible break
  characters). Labels inside clickable controls such as buttons, menus, and
  tabs remain non-selectable in the pinned go-gui widgets; that limitation is
  documented in `.agents/rules/go/controls.md`.
- **Repositories:** a directory tree grouped from saved scan directories with
  independent disclosure, aligned folder icons and row checkboxes at each
  nested level, search that retains ancestor folders, per-row enabled/disabled
  toggles with optimistic in-place saving, a repository
  library location form with the default `~/OpenCode Projects/Repositories/`
  and folder picker, and an **Add directories** native picker that scans for
  Git repositories with exclusions, identity checks, and incomplete-scan
  safety. **Refresh** rereads SQLite without scanning. Auto-sync and refresh
  actions keep the loaded tree in place instead of showing loader rows.

Change Review is implemented in the preview candidate but remains unchecked
pending user usability review and focused automated tests. Repository
deletion/cloning, Workspace rename/delete, ticket label editing, Pull Requests,
ports, and the sidebar placement of the Create menu are not implemented yet. See
[the next Go journeys](../docs/features/next-go-journeys.md) and the
[feature log](../docs/feature-log.md). Platform backend requirements are
documented by [go-gui](https://github.com/go-gui-org/go-gui/blob/main/llms.txt);
the initial development target is Linux.
