# Application Workflows

> **Ticket-workflow transition:** The approved single-repository, ticket-first
> requirements and implementation progress are recorded in
> [workspace-ticket-workflow-proposal.md](workspace-ticket-workflow-proposal.md).
> They supersede conflicting regular-Workspace descriptions below. Workspace
> creation is a direct registered-repository link or a new repository in the
> configured repository library; it does not use the historical proposal/clone/
> symlink flow. Quick Request proposal behavior remains current.

> **Workspace-only contract:** `workspace-refactor-target.md` is authoritative
> for regular work. Most detailed sequences below document the former
> Workspace/Task product and are retained as historical implementation context;
> they are not current UI flows. Current ticket-first requirements and remaining
> transition proof are tracked in `workspace-ticket-workflow-proposal.md`.

This specification defines the actors, state changes, and sequence flows for
the application. It is the durable reference for application behavior and
for the boundaries between the GUI, Rust core, OpenCode, Git, SQLite, and the
filesystem.

## Direct Workspace creation

The New Work menu keeps **Workspace** and **Quick Request** as separate flows.
Workspace opens a direct form with choices to link a repository registered in
the Repositories view, create an empty repository, or **Clone a repository from
URL**. The title is editable and is suggested from the selected or cloned
repository name by splitting hyphens, underscores, and lowercase-to-uppercase
boundaries. Empty-repository creation also requires a short description.

Rust owns validation and persistence. A registered choice is re-inspected and
identity-checked, then associated directly; no clone or symlink is made. For an
empty Workspace, Rust initializes and registers a repository at
`<configured repository-library root>/<username>/<workspace-slug>/`, creating
the username directory if needed. The Workspace has no separate home directory,
and its session/ticket working directory is the linked repository root.
For a cloned Workspace, Rust runs `git clone` with the supplied URL and a
destination of `<configured repository-library root>/<org>/<repo>`, then
inspects and registers the clone through the repository discovery sync logic
before associating it with the Workspace. The final two URL path components
provide `<org>/<repo>`; Git receives the original URL unchanged. Git uses the
user's configured authentication through the GitHub CLI (`gh`), which must be
installed and authenticated with `gh auth login`. Inherited `GH_TOKEN`,
`GITHUB_TOKEN`, `GH_ENTERPRISE_TOKEN`, and `GITHUB_ENTERPRISE_TOKEN` values are
removed for the clone process so stale shell tokens cannot override that login.
This URL-clone flow supports GitHub and Enterprise hosts authenticated by `gh`;
other Git hosts are not supported. Clone or setup errors are shown to the user;
partial directories are not cleaned up.
Workspace creation does not start or require OpenCode. On success, the app
selects the Workspace and shows its ticket view; **Work** starts or resumes the
ticket's OpenCode session later. Errors leave the form open and are shown to the
user.

The detailed New-work proposal and repository-provisioning sequences later in
this document describe the retired Workspace path. They are historical only;
the independent Quick Request proposal and session flow remains current.

## Pull Requests

The **Pull requests** tab at the top of the **Workspaces** destination opens the PR browser, not a ticket workbench; its breadcrumb reads `Workspaces / Pull requests`, and review reads `Workspaces / Pull requests / Pull request review` with Back returning to the PR list inside the Workspaces tab. A compact searchable Workspace and GitHub repository list sits beside the selected Workspace's PR list, following the Workspace Tickets split-list pattern. Recent options have an active draft, in-progress, or blocked ticket, or a ticket created, archived, or completed in the last 30 days; All Workspaces includes older options. Completion requires a valid RFC 3339 `completed_at` on a done ticket; an unarchived historic done ticket without it does not qualify by completion, even if recently edited. Archived tickets use `archived_at`, falling back to file mtime when unavailable. The ticket-management workflow writes `completed_at` on completion; the app does not infer or backfill it.

GitHub PR results load in bounded pages through `gh`. State, author, draft, and sort filters are global preferences; changing a filter starts a new query. Author options come from loaded PRs rather than a separate lookup. Selecting a PR opens its locally generated merge-base-to-head diff in a standalone read-only Change Review panel without local working-tree changes. The shared panel provides the navigator, layers, search, local in-memory Viewed toggles, split/continuous virtualized diff, line-change counts, and merge-base-to-head full-context loading while hiding workspace-only Refresh, Rules, and context menus; Back restores the list and its place. The existing ticket Change Review remains independent.

## Workspace ticket browser and ticket creation

Renaming a Workspace updates its SQLite display name without changing its
stable slug or persisted home path. For regular Workspaces, Rust also updates
active and archived ticket `project_label` frontmatter values that match the old
Workspace name (case-insensitively). Other explicit labels remain independent;
tickets without an explicit label continue to derive their label from the
Workspace name. Ticket frontmatter is preflighted before writes, and a failed
rename rolls back label changes where the files remain unchanged.
The edit action appears beside the Workspace name in the ticket-list/reader
heading, including when a ticket is selected; it is not shown in the ticket
workbench masthead.

The ticket browser uses the app-wide remembered OpenCode default configured
under Settings > Models. Its model list comes from OpenCode's enabled catalog.
Work on a ticket uses the saved model only when Rust creates a new session; a
valid recorded session is resumed without model lookup or change. If the saved
model is no longer available, Settings > Models shows it as unavailable and the
user must select an available model there. Proposal generation uses the separate
Proposal model setting under Settings > Models rather than the session default.

The Workspace ticket browser's **Tools** menu is available even when no ticket is
selected. Under **Open in…** it offers **Open in terminal**, **Open in external
terminal**, **Open in IntelliJ**, and **Show in folder**, all targeting the
Workspace's verified repository checkout; the browser and Workspace
terminal-page menus have no project-command actions. **Open in terminal** validates the checkout and launches an app-owned interactive shell
PTY in a full-height Workspace terminal page independent of the ticket
workbench. In the ticket workbench, tools,
Change Review, and repository documents in Docs use the selected ticket's
verified worktree when one is recorded, falling back to the Workspace checkout
only when the ticket has no worktree. Opening the workbench **Ticket** tab or
**Tools** menu reloads the canonical ticket Markdown from active or archived
storage and refreshes that verified worktree target, so fresh title, status,
metadata, and Tools handoffs/discovered commands stay current; an unavailable
or invalid recorded worktree keeps the current safe directory, and an
already-loaded Docs tab reloads for a changed directory. The workbench
Tools menu uses the same labels and also offers discovered repository commands.
The Ticket tab reads the selected ticket's canonical Markdown from
Workspace-owned ticket storage outside the repository, using the same
application ticket-content component as the Workspace ticket reader.
Nested project commands run from and show the directory containing their `package.json`
or Makefile.

The Workspace terminal page owns closeable shell tabs separately from ticket
workbench and Pull Request tool terminals. It keeps the full ticket sidebar
and Tools menu, disambiguates duplicate shell tab labels with numeric suffixes,
and shows the `Workspaces / <Workspace> / Tickets / Terminal` breadcrumb. Its
shells never appear in the ticket workbench tab strip, and opening the ticket
workbench hides the page without stopping them; the **Tickets** breadcrumb
also returns to the ticket browser, and Tools → **Open in terminal** reopens the
page. Navigating to another sidebar destination or selecting the Workspace
from the Workspaces page hides the page while keeping its shells alive; Tools →
**Open in terminal** reopens the page with those shells. Switching to another Workspace or
deleting it closes its Workspace terminals and clears the page. Closing a tab
stops that shell and selects a neighboring tab; closing or exiting the last
shell returns to the ticket browser without Restart or exited-state UI.
Validation and launch failures are shown inline in the browser or terminal
page.

The Workspace Tickets toolbar groups ticket creation in one **Create…** menu
offering **Create ticket…** and **Create multiple tickets…**. A danger-styled
**Delete workspace…** button with a trash icon before its label follows the
menu, then **Edit** with a pencil icon edits the Workspace name. The delete
action always opens a warning flow. Its first step lists every ticket Markdown file in the active
ticket directory by title and status. Confirming moves those files to
`archived/`; non-done tickets are cancelled using the normal ticket lifecycle,
while done ticket contents and status remain unchanged. Ticket files are never
deleted. A second confirmation permanently removes the Workspace's SQL record
and app-side SQL associations only. The linked repository checkout and
OpenCode-owned conversations are retained. The final destructive button uses
the shared trash SVG icon and destructive styling; the toolbar trigger remains
neutral.

Creating a ticket uses a two-step dialog. The first step captures the user's
idea and chooses **Create ticket** (default) or **Create and start work** before
asking OpenCode for a proposal in the Workspace's sole verified repository. The
request explicitly invokes the ticket-management skill's capture and format
guidance, treats the idea as untrusted input, and requests JSON ticket content
only. Rust creates a non-interactive OpenCode proposal session with scoped web
search, web fetch and ticket-guidance access; other tools are denied. It submits
the request through the normal session prompt endpoint and collects the completed
assistant text from session history. The proposal response is a strict list of
title/body objects or a structured request for more information. A single ticket
uses the same list contract with exactly one item. Proposal sessions are retained
for inspection whether they succeed or fail; their exact IDs are logged as
metadata without prompt or response content. No
terminal, application session association, or ticket is created during proposal
generation. Prompt content is transient and is not written to application logs;
failures log only session and error-category metadata.

The Create menu also offers **Create from current session** when an OpenCode
session is open. The user describes the desired ticket; a separate proposal uses
the current session and project as reference without interrupting that session.
The retained proposal session contains conversational text from the source
session; tool results are excluded. If conversation history is unavailable or
exceeds the retrieval limit, proposal generation stops without creating a ticket.
Review shows the discovered destination Workspace and lets the user correct it;
if discovery is inconclusive, the user chooses one. The same **Create and start
work** choice and reviewed-ticket save and recovery behavior apply.

When the configured Git origin unambiguously identifies a GitHub repository, a
sanitized HTTPS address is provided as an unverified source hint. Unsafe, missing,
or ambiguous origins are omitted; raw Git configuration is not logged.

While preparing tickets, both creation dialogs show a compact activity area above
the Workspace selector and idea input, centered. It shows up to four tool-name-only rows and updates each row's
status; older rows are dropped. Skill and guidance reads are grouped under the
general preparation indicator. Progress is scoped to the exact request, never
includes tool inputs or outputs, and is not persisted. Unexpected pending forms
or permissions stop the wait with an error and retain the proposal session.

The proposal prompt is mode-specific. **Create ticket** preserves the existing
capture behavior and leaves unspecified scope and acceptance checks open.
**Create and start work** asks for a concise actionable implementation ticket
with an observable outcome and acceptance checks when supported by the idea;
it preserves material uncertainty and does not turn routine implementation
details into questions. The review step lets the user edit the title and
Markdown body; `status: draft` is displayed read-only, and the selected mode
survives Back navigation. Canceling creates no ticket.

Confirmation rechecks the active regular Workspace and verified repository,
derives a safe filename from the reviewed title, and creates a new Markdown file
exclusively under the Workspace's canonical external ticket directory. Existing
files are never overwritten. In **Create ticket** mode, the draft is selected
without a session. In **Create and start work** mode, the app immediately opens
the ticket workbench and starts a new interactive ticket session with an initial
implementation prompt. Rust records the exact session ID in the draft before
prompt delivery; it attaches the terminal and waits until it is ready before
sending the prompt. A resumed session never receives a duplicate initial
prompt. The implementation prompt directs OpenCode to follow the reviewed ticket,
use existing project patterns for routine details, and stop only for a material
requirement or safety decision not resolved by the ticket or project guidance.
The ticket remains `draft`.

If ticket creation fails, the review step and edits remain visible. If a failure
occurs after ticket creation, the draft remains selected and is not recreated;
any session binding remains recoverable through **Work**, and the UI reports
that startup failed. Prompt delivery failures log only session and error-category
metadata, never prompt contents.

The explicit **Create multiple tickets** flow selects one Workspace and reviews
editable proposals in a split pane with a ticket list and selected-ticket editor.
For requests based on several source items, proposals capture those concrete items
rather than a single ticket to review the source. **Start all tickets** selects or clears each
individual **Start work** choice. Rust saves every reviewed Markdown file before
starting selected implementation-work sessions; successful batch creation
returns to the Workspace ticket view. If a save fails partway through, no work
starts, saved tickets and their start choices remain identifiable, and only the
unsaved suffix is offered for retry. A potentially incomplete file from a failed
write is preserved for inspection and blocks an ordinary retry. Recovery can be
reopened or explicitly abandoned without deleting saved files.

Each ticket tracks at most one OpenCode work session in `work_session_id`.
Starting **New session** creates and attaches the replacement before updating
that ticket binding; only after the new session is attached does the app close
the previous session's terminal. Closing the terminal does not delete the old
OpenCode conversation. Older `work_session_ids` front matter is normalized to
the one active binding when the ticket is worked. For a completed (`done`)
ticket, **New session** is unavailable and guarded: a completed or cancelled
ticket can only resume its recorded OpenCode session. Closing a resumed done or
cancelled ticket's OpenCode tab keeps the recorded `work_session_id` binding so
the same session can be resumed again.

The Workspace ticket list keeps separate sort selections for active and archived
tickets. Active tickets retain the **Status**, **Recently modified**, and
**Title** options with **Status** as the default. Archived tickets offer
**Status**, **Archive time**, and **Title**, defaulting to **Archive time**;
changing one list's sort does not change the other. Archived rows show the
archive date in the third column. Rust reads `archived_at` from ticket YAML
front matter as an ISO 8601 date-time string. When an archived list is loaded,
Rust backfills missing or invalid timestamps from each non-done ticket file's
current modification time. Done ticket Markdown is otherwise left unchanged; a
temporary read-time compatibility backfill may add `created_at` while preserving
its status, body, and file modification time. Missing `created_at` is set from
`archived_at` for archived tickets when available, otherwise from file mtime;
active tickets use file mtime. This approximate metadata backfill does not affect
Recent ordering and must preserve file mtime. If a done ticket's archive
timestamp is missing or invalid, the list falls back to modification time for
display and ordering.

The Workspace ticket browser exposes **Work/Resume** for draft, in-progress,
and blocked tickets and **Resume** for any ticket with a recorded
`work_session_id`, including `done` and `cancelled` tickets, in both Active and
Archived scopes. A ticket without a recorded session exposes Work only when it
is active and not done or cancelled; done and cancelled tickets without a
session expose no Work/Resume action, and an archived cancelled ticket without
a session keeps Restore as its only lifecycle action. Resuming a done or cancelled ticket
reattaches its exact recorded OpenCode session without sending a prompt. If
session existence check reports OpenCode HTTP 404 or the binding is absent, the
resume fails with a clear error and never creates a replacement session.
Archived scope is carried through opening the session and the work page Ticket
tab so archived Markdown is read from `archived/` and Retry keeps that scope.
Creating a non-completed replacement rechecks the ticket source before and
after session creation and discards the newly created session if binding
replacement conflicts; a concurrent status change to `done` or `cancelled`, or
a changed session/worktree binding, is never bound.

A background coordinator started with the app and triggered by the coalesced
ticket filesystem watcher automatically moves active ticket Markdown whose
front-matter status is exactly `done` or `cancelled` into `archived/`. Each
moved file gets a quoted UTC millisecond `archived_at` while every other byte,
including CRLF line endings, status, `work_session_id`, `completed_at`, and
body, is preserved; session bindings and status are not cleared or changed.
The coordinator creates `archived/` only when an eligible file exists, uses the
current active regular Workspace slugs (excluding invalid slugs, inactive or
Quick Requests workspaces), skips directories, symlinks, non-Markdown files,
and missing, malformed, unknown, or non-terminal front matter, and uses
collision-safe and concurrent-edit-safe moves. Destination collisions and
concurrent source changes leave the source file in place without overwriting
the destination or blocking other eligible tickets. After moves it refreshes
the selected active/archived ticket list, Workspace counts, and recent/sidebar
data; moves trigger watcher events, but the next pass finds no eligible files
so the coordinator does not loop. Per-file failures appear in a dismissible
app-wide notice while failed source files remain in place. If a move affects a
ticket open in the work page, the open workbench switches to archived scope and
terminal state without closing its session or terminal, so its Ticket tab,
Retry, and tab close read and preserve the archived file. Stopping the app
cancels in-flight passes and ignores stale results.

The Workspace Tickets view offers cancellation for tickets not marked done
once their OpenCode session is idle; an active-session row explains why Cancel
is unavailable in its menu. Cancellation archives the ticket, clears its
session binding, and removes it from left navigation without stopping or
deleting the OpenCode conversation. The archived view offers uncancellation,
which restores the ticket to the active list as a draft without a linked
session and closes an open workbench for that ticket so its old resumed session
cannot remain attached; closing a tab whose ticket binding was already cleared
also succeeds cleanly. Moves reject destination collisions; external writers
can still race the idle check and move.

For tickets with a `work_session_id`, Rust subscribes to OpenCode's volatile
`GET /api/event` stream and reconciles the exact session after connecting, after
each reconnect. A periodic pass snapshots `/api/session/active` once every 30
seconds and reconciles every ticket session, including settled or unknown
sessions, so missed events are repaired even when a prior transition was not
observed.
Relevant session execution/status and form/permission events trigger an
immediate reconciliation. For each ticket session, reconciliation combines its
pending form and permission lists, session outcome, a small history sample, and
durable session events with the shared active-session snapshot. Pending forms or
permissions take precedence over the active-session `running` signal and mean
the session is waiting for human input. Replied/cancelled events trigger a fresh
pending-input snapshot, so another outstanding request keeps the session in
that state. SSE is an update path, not replay; periodic and reconnect snapshots
repair missed events.

The ticket-specific `opencode-status` frontmatter is app-maintained and records
`starting`, `running`, `waiting_for_input`, `idle`, `retrying`,
`ready_for_review`, `reconnecting`, `unknown`, or `failed` only when the value
changes. Absence from `/api/session/active` is not enough to infer idle or
completion: explicit idle evidence means idle; successful execution plus
session history means ready for review; failed/interrupted evidence means
failed; otherwise the result is unknown. If OpenCode cannot provide a complete
reconciliation snapshot, the state is reconnecting and is retried. These states
never change the ticket's workflow status.

The ticket Markdown watcher refreshes navigation and the ticket reader. Blocked
tickets keep their blocked icon; `in_progress` tickets without a
`work_session_id` show an error/caution indicator. Session details collapse to
four user-facing states: `starting`, `running`, and `retrying` show no icon;
`waiting_for_input` shows a question-bubble icon; `idle` and
`ready_for_review` show a pause icon; and `failed`, `reconnecting`, or
`unknown` show an error/caution indicator. These session indicators appear in
both navigation and the ticket reader independently of ticket workflow status.
The status field stays hidden from reader metadata. If API reconciliation fails,
the status becomes `reconnecting`; a later successful snapshot restores the
current state. The Go app keeps this runtime session status in presentation
state keyed by exact `work_session_id` and polls live OpenCode evidence rather
than writing `opencode-status` frontmatter or trusting stale values left by
Tauri; unavailable evidence shows `reconnecting`, and a missing exact session
shows `unknown`.

The application uses Tauri, Rust, raw HTML/CSS/JavaScript, a Rust-managed PTY,
xterm.js, and OpenCode's shared local background server. Rust discovers the
server from OpenCode's private service registration and starts it through the
OpenCode CLI only when no service is registered. The server/API and CLI
contracts are recorded in [`opencode-v2-contract.md`](opencode-v2-contract.md);
historical v1 evidence remains in the prototype notes. OpenCode conversation
history remains in OpenCode; SQLite stores only application associations and
lifecycle state.

Rust validates direct Workspace repository associations and legacy Task
branches/worktrees before opening user-facing sessions. OpenCode owns
conversation history and performs requested implementation work; it does not
provision application-managed repositories or worktrees.

## 2. Actors

| Actor                   | Responsibility                                                                                                                                                  | Does not own                                                                      |
| ----------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| User                    | Chooses work, supplies prompts, reviews results, answers requests, and changes lifecycle state.                                                                 | Direct database, process, or Git bookkeeping.                                     |
| GUI                     | Renders navigation, forms, status, terminal views, history, and lifecycle controls. Sends explicit commands to Rust.                                            | OpenCode history, authoritative associations, or filesystem validation.           |
| Tauri/Rust core         | Owns application commands, validation, SQLite writes, attached TUI/PTY child processes, OpenCode API calls, event forwarding, recovery, and cleanup scheduling. | Shared OpenCode service lifecycle, conversation content, or model decisions.      |
| SQLite management store | Persists workspaces, tasks, repositories, associations, sessions, settings, lifecycle state, and cleanup state.                                                 | Notes, resources, Git history, or duplicate conversation transcripts.             |
| Filesystem              | Stores workspace/task home folders, notes, resources, and the default Quick Request directory.                                                                  | Lifecycle truth for records; SQLite remains authoritative for management state.   |
| Git                     | Identifies repositories and branches and reports worktree cleanliness and usage.                                                                                | Workspace/task lifecycle or OpenCode conversation history.                        |
| OpenCode server         | Creates sessions, accepts prompts, owns conversation history, exposes history/status/events, and performs model-backed work.                                    | GUI management state and the application's authoritative repository associations. |
| OpenCode TUI            | Provides the interactive terminal experience, including follow-ups, approvals, and user-input requests.                                                         | Application navigation, lifecycle records, and cleanup decisions.                 |
| PTY/runtime             | Runs one attached OpenCode TUI per session and carries terminal bytes, input, resize, and exit events.                                                          | Session identity resolution.                                                      |
| Recovery/cleanup worker | Reconciles sessions and schedules or performs eligible worktree cleanup while the app remains alive.                                                            | User decisions and conversation history.                                          |
| OS/tray                 | Keeps the Tauri process available while its window is hidden and exposes show/quit actions.                                                                     | Application state and cleanup policy.                                             |

The GUI never infers a regular session from the newest session in a directory.
The owning workspace, task, or Quick Request record stores the exact OpenCode
session ID and working directory.

## 3. Canonical Storage Layout

### 3.1 Management state

The app stores management state in SQLite in the normal OS application-data
location. It does not require a shared Git repository.

SQLite records include:

- Workspaces and their lifecycle state.
- Tasks and their owning workspace and lifecycle state.
- Repository catalog entries and repository identity.
- Workspace repository bindings, source identities, and independent clone paths.
- Task repository bindings, branches, and worktree paths.
- OpenCode session IDs, session owners, working directories, and last-known
  status.
- Quick Request creation time, original prompt, and selected starting prompt; deletion removes the app-owned
  request/prompt/session association while preserving OpenCode conversation data.
- Original and selected starting Quick Request prompts in a dedicated task-linked table; regular
  workspace/task prompts remain transient inputs.
- Cleanup jobs, attempts, deferrals, and failure details.
- User preferences, including the project-home root.

SQLite does not store a second copy of conversation messages. Quick Requests
store both the original prompt and the selected starting prompt in a dedicated
table linked to the request. The original is used for history/list display; the
selected starting prompt is used for initial delivery and retry. Workspace/task
original and starting prompts remain transient.

### 3.2 User project home

Regular work is rooted in the user's home folder at the persisted
project-home setting. Its default value is:

```text
~/OpenCode Projects/
```

The application creates the configured directory when regular work is first
created. The default name is intentionally specific to this application rather
than the generic `workspaces`; a custom project-home value must remain inside
the user's home folder.

A regular workspace uses this conceptual layout:

```text
~/OpenCode Projects/<workspace>/
├── notes/
├── repos/
└── tasks/
    └── <task>/
        ├── notes/
        └── worktrees/
```

Existing source repositories remain at their current locations. Workspace setup
creates or reuses a managed base clone in the configured repository library,
creates a Workspace-specific branch and worktree from its reviewed committed
state, then symlinks the Workspace's `repos/` entry to that worktree. Dirty
source files remain untouched and are not copied. The catalog continues to
identify the source checkout. Existing bindings keep their recorded checkout
paths and are not rewritten by migration.

### 3.3 Quick Requests

Quick Requests are tasks under a special workspace and do not get individual
home folders. Each request uses the working directory resolved from a registered
repository; when none is identified, it uses the shared `Quick Requests/` folder
under the configured OpenCode Projects root (normally `~/OpenCode Projects/`).
This shared folder is a deliberate exception to regular workspace/task home
placement, not a temporary directory. Changing the configured root updates the
shared Quick Requests workspace/task paths; existing session working directories
remain exact and are still restorable. Their management records and session IDs
belong in SQLite. In the GUI, show requests created
in the last 24 hours in the top Quick Requests section of persistent navigation.
The separate full-list destination shows all retained Quick Requests, including
older items. Each row has an **Open** button beside non-clickable prompt text and
one **Delete** action with confirmation. Opening one
shows its dedicated page: the terminal fills the available main work area, the
app shell/navigation remain visible, and there are no session tabs or
workspace/task controls. Persistent navigation returns to the list without
closing the terminal or stopping its process.

## 3.4 Navigation and workspace focus

### 3.4.1 Workspace screen Tools and OS handoff

For an active regular Workspace or Task, the workspace screen Tools menu starts with
OS handoff actions, regardless of repository count. Rust resolves the target
from the selected owner's persisted home path and verifies it before use; the
GUI does not provide a filesystem path. **Open in terminal** starts a new
app-owned interactive shell PTY in that home and adds a closeable terminal tab
to the owner without changing or stopping other tabs. **Open in IntelliJ** and
**Show in folder** launch the platform application with the same home path.
Linux uses `idea` and `xdg-open`; macOS uses `open -a "IntelliJ IDEA"` and
`open`. Windows handoff is not part of this delivery. A failed validation or
launch is returned through the command and shown inline in Tools; existing
sessions remain untouched.

The Workspace renders OpenCode sessions, open tool terminals, Docs, and Change
Review in one shared tablist. Selection changes presentation only; readers do
not recreate terminal surfaces or stop their processes. Each closeable session
has its own close button; Docs and Change Review are not closeable. Closing an
inactive session does not activate it. Restart remains a separate action for
the selected terminal. Keyboard tab
activation preserves focus on the tab rather than moving it into xterm; direct
terminal input remains available by focusing the terminal.

Keep the Workspace → Task tree prominent in persistent left navigation. Show
all open workspaces, including idle ones, with tasks nested directly under their
workspace. Do not require a separate all-workspaces summary screen: selecting a
workspace renders its working area in the main pane. Provide a **New work**
dropdown in navigation. Its choices start workspace, task, or Quick Request
flows; do not put a work-type selector inside the prompt form. The Task flow
always shows a Workspace selector. Right-clicking a Workspace in the navigation
tree also offers **New Task**, with that Workspace preselected in the same
selector; the user may change it. Do not provide a separate name-first workspace
path or a standalone **+ Task** button.
In a selected workspace, keep available controls compact and give the
interactive OpenCode terminal almost all of the main/right pane.
The selected workspace and its tasks show the verified workspace repository
bindings, including checkout path, branch, and verification state; the catalog
and attachment controls are available at workspace scope.
Show the Quick Requests heading above the recent requests list with a separate
chevron-only button that opens the complete Quick Requests destination. Below it,
the **Ticket Sidebar** has **Recent** and **Workspaces** tabs; Recent is the
default and is session-local. Recent is an uncapped flat list of tickets with a
`work_session_id` across active Workspaces, ordered by file modification time,
newest first. Give each eligible session-backed ticket its own compact tree
group, without merging equal labels elsewhere in the list. Exclude done and
cancelled tickets. The tiny 11px with 14px line height group heading shows `project_label` or, when
absent, the owning Workspace name. The title is the indented child row with the
same right-arrow marker as Workspaces; do not repeat the label inline. The child
row starts Work. Keep the list compact. Put **Create ticket** above the Recent
list only. It opens the existing two-step create-ticket dialog, titled **Create a
ticket**, with a required Workspace selector; the Workspace ticket browser opens
that dialog with its current Workspace fixed and no selector. The selector groups
up to 20 active Workspaces with completed tickets first, ranked by the newest
completed ticket's file-modification time, then all remaining Workspaces sorted
alphabetically without regard to capitalization. Workspace groups in the sidebar
also sort alphabetically without regard to capitalization. The Workspace-creation
Repository selector in New Work is filterable too. Both filterable selectors
focus their query when opened and support Arrow Up/Down, Home/End, Enter, and
Escape.

Workspaces preserves the existing main-branch grouped layout: shared
project-label groups appear first as plain headings with ticket rows beneath and
the owning Workspace inline; Workspace groups then show their existing count,
selection action, and independent disclosure. Tickets matching another
Workspace's name group beneath that Workspace; otherwise tickets stay beneath
their owner. Require a `work_session_id` for every ticket in either tab. In
Workspaces, preserve the existing status rules too: show `in_progress`,
`blocked`, and `draft` tickets with a session; do not add done or cancelled
tickets to Workspace groups. Keep the existing grouped presentation and
spacing. Label editing remains available from both tabs. Keep
the Ticket Sidebar as its own scroll area; Ports, Repositories, and New work
remain in navigation, with the Ports and Repositories shortcuts opening the
unified Settings sections, including the Settings sub-navigation sidebar.

## 4. Core Invariants

1. The hierarchy is exactly `Workspace -> Task`.
2. Every task belongs to exactly one workspace.
3. Quick Requests are tasks under the special Quick Requests workspace.
4. A task may use multiple repositories and multiple sessions.
5. A workspace with zero repositories has one workspace-home session; one
   repository has one clone-rooted session; multiple repositories have one
   empty clone-rooted session per repository.
6. Each task repository has an independent task worktree and an empty OpenCode
   session rooted at that worktree; there is no task-home coordinator session.
7. A task's sessions are coordinated by the user across separate interactive
   terminals; each session is associated with both the task and its repository.
8. OpenCode owns conversation history; SQLite stores associations only.
9. Regular workspace/task original and starting prompts are transient command
   inputs. The application does not persist them in SQLite or files; OpenCode
   owns any submitted conversation history. A Quick Request stores its original
   and selected starting prompts in `quick_request_prompts`, linked to its task,
   while OpenCode continues to own the conversation history.
10. A new session means a new OpenCode conversation in the same owner context;
    it does not create a child task.
11. Completed tasks cannot be reopened. Further work starts as a new task.
12. Completing a task does not commit, merge, or discard code.
13. A workspace cannot be completed while it has active tasks.
14. A completed task's clean worktree is removable only when no session uses it.
15. Removing a worktree never removes its branch.
16. Dirty worktrees and worktrees containing new files remain in place.
17. Hiding a terminal view or the main window does not stop OpenCode work.
18. Full application quit stops app-owned TUI/PTY children but leaves the shared OpenCode service running for other clients.
19. A failed event subscription, session creation, PTY attachment, or required
    validation stops the affected flow with a visible error.

## 5. Common Session Flow

Interactive session types use the same terminal runtime. Only the context
resolver changes how the owner, session ID, and working directory are found.
The internal ticket-proposal session and the opt-in ticket-investigation session
are non-interactive API prompt flows: proposals are temporary, while
investigations persist their exact session ID in the ticket and can be opened
later through **Work**.

### 5.1 Create and start a new session

For the installed OpenCode v2.0.27 contract, Rust uses the authenticated v2
session API and launches the root TUI against the returned session ID and exact
directory. See [`opencode-v2-contract.md`](opencode-v2-contract.md) for the
versioned route and response details. The session is associated with its owner
before generation starts. The GUI must show an explicit model choice from the
enabled OpenCode model catalog. The app-owned default setting (`default_model`,
fallback `openai/gpt-6-luna`) preselects the choice; it must never trigger
fallback to OpenCode's model default. A separate `proposal_model` setting
(fallback `opencode/deepseek-v4.1-flash-free`) selects the model for internal
Quick Request and ticket proposals without changing the interactive session
model. Settings > Models edits both settings from the enabled catalog. Rust
validates the chosen model and binds it to the session both at creation and
immediately before the initial prompt.

```http
POST /api/session
{"title":"...","location":{"directory":"/absolute/path"},"model":{"providerID":"openai","id":"gpt-6-luna"}}
```

The response is wrapped as `{"data":{"id":"ses_...", ...}}`. Rust then
starts the interactive TUI with:

```sh
opencode --server "$SERVER_URL" --session "$SESSION_ID" "$DIRECTORY"
```

Only after the matching TUI is open and its output path is ready does Rust send
the initial prompt with `POST /api/session/{sessionID}/prompt` and a
`{"text":"..."}` body. Rust reads the generated shared-service password from
OpenCode's private registration and owns the API client. It passes the password
only to TUI child processes that need it and never exposes it to the WebView.

| Step | Actor    | Action                                                                                                                                                         | Result                                                                                              |
| ---: | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------- |
|    1 | User     | Chooses an available model and submits a workspace, task, or Quick Request prompt.                                                                             | The GUI disables duplicate submission and shows session startup.                                    |
|    2 | GUI      | Sends a typed command to Rust containing the owner ID, prompt, selected model, and relevant preferences.                                                       | Rust receives explicit owner and model choices, not a foreground-session or OpenCode-default guess. |
|    3 | Rust     | Validates the owner, prompt, selected model, working directory, and repository/worktree context. Creates the directory if the flow requires it.                | Invalid input fails before a model prompt is sent.                                                  |
|    4 | Rust     | Connects to OpenCode's registered shared service, starting it through the OpenCode CLI only when no service is registered; validates authenticated API health. | The shared server is ready before session creation, with no duplicate app-owned server.             |
|    5 | Rust     | Calls authenticated OpenCode `POST /api/session` with the exact `location.directory` and selected `model`.                                                     | OpenCode returns an exact session ID in the `data` response wrapper.                                |
|    6 | Rust     | Writes the session association to SQLite before starting generation.                                                                                           | The owner can recover the exact session after a restart.                                            |
|    7 | Rust     | Allocates a PTY and launches the root TUI as `opencode --server <url> --session <id> <directory>`.                                                             | One TUI process is attached to the exact session and directory.                                     |
|    8 | Rust     | Starts reading PTY output immediately and emits ordered output and exit events.                                                                                | Output cannot be lost because the GUI is still constructing its terminal.                           |
|    9 | GUI      | Registers terminal event listeners, creates xterm, registers the XTGETTCAP handler, opens the terminal, and replays buffered output.                           | The user can see the TUI before generation begins.                                                  |
|   10 | Rust     | Confirms the attached TUI is alive and the output path is ready.                                                                                               | The initial prompt is not sent to a missing terminal.                                               |
|   11 | Rust     | Revalidates and sets the selected model through `POST /api/session/{sessionID}/model`.                                                                         | The exact user choice is active on the session; OpenCode's default is not consulted.                |
|   12 | Rust     | Calls authenticated `POST /api/session/{sessionID}/prompt` with the initial prompt as `text`.                                                                  | Generation begins in the already visible TUI.                                                       |
|   13 | OpenCode | Generates, runs tools, requests approval/input when necessary, and updates the session.                                                                        | The TUI streams the real interactive response.                                                      |
|   14 | Rust/GUI | Forwards output, status events, PTY exit, and errors to the matching session view.                                                                             | The user sees the session's current state without an app transcript.                                |

### 5.2 Resume an existing session

| Step | Actor    | Action                                                                                                     | Result                                                               |
| ---: | -------- | ---------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
|    1 | User     | Selects a workspace, task, or Quick Request session to restore.                                            | The GUI asks Rust for that owner's stored session.                   |
|    2 | Rust     | Reads the exact session ID and working directory from SQLite.                                              | No newest-session heuristic is used for regular work.                |
|    3 | Rust     | Checks whether the session's TUI/PTY is already owned by the app.                                          | Existing runtime is reused when possible.                            |
|    4 | Rust     | Otherwise allocates a PTY and launches the root TUI with `--server`, `--session`, and the exact directory. | The same OpenCode conversation is reopened.                          |
|    5 | GUI      | Creates the terminal, registers protocol handlers, and replays any buffered output.                        | Existing TUI history is visible.                                     |
|    6 | Rust/GUI | Reconciles current OpenCode status, pending input, and event cursor.                                       | The GUI reports running, waiting, ready, failed, or uncertain state. |
|    7 | Rust     | Does not call the initial-prompt endpoint.                                                                 | Restore never generates a duplicate response.                        |

If OpenCode's authenticated session lookup returns HTTP 404, Rust creates a new
empty session in the same owner directory using the configured app default
model, persists it, and attaches its interactive terminal. Task replacements
retain the same Task/repository association. The stale record is marked missing
and is not restored again; its OpenCode history is not deleted. A completed
Task cannot receive a replacement session. Network, authentication, server,
validation, and terminal-attachment failures are not treated as a missing
session and remain visible errors. Replacement never submits a prompt.

### 5.3 Follow-up, approval, or user input

| Step | Actor        | Action                                                      | Result                                                          |
| ---: | ------------ | ----------------------------------------------------------- | --------------------------------------------------------------- |
|    1 | User         | Types into the focused xterm session.                       | Input is associated with the selected exact session ID.         |
|    2 | GUI          | Sends terminal bytes to Rust.                               | Rust receives raw TUI input, including control sequences.       |
|    3 | Rust         | Writes and flushes bytes to that session's PTY.             | OpenCode's TUI receives the follow-up or selection.             |
|    4 | OpenCode TUI | Submits the follow-up or answers an approval/question flow. | OpenCode continues the same conversation.                       |
|    5 | OpenCode     | Produces output or opens another input request.             | The same terminal streams the next state.                       |
|    6 | Rust/GUI     | Updates status and preserves the OpenCode-owned history.    | No new Quick Request, task, or duplicate transcript is created. |

### 5.4 Session status and event recovery

The GUI exposes these application-level states:

| State             | Meaning                                                             | Entry evidence                                     |
| ----------------- | ------------------------------------------------------------------- | -------------------------------------------------- |
| Starting          | The app is creating or attaching the session.                       | Rust command is in progress.                       |
| Running           | OpenCode is actively executing the session.                         | A current status/event indicates active execution. |
| Waiting for input | OpenCode needs an approval, permission, form, or terminal response. | A pending request or TUI input state is present.   |
| Ready for review  | The current turn has ended and the session has usable output.       | Completion/idle evidence plus no pending request.  |
| Reconnecting      | The event stream or PTY is temporarily unavailable.                 | Connection or child recovery is underway.          |
| Unknown           | The app has insufficient evidence to classify the session.          | Events were lost and reconciliation is incomplete. |
| Failed            | The session or its runtime ended with a known failure.              | API, process, or execution failure is confirmed.   |

`inactive` alone is never treated as completed. On an event disconnect, Rust
reconnects and reconciles API status, pending requests, session history, and
the last event cursor before changing the displayed state.

Global pending-input refresh checks current tracked sessions only. Session
records retired as `missing` are excluded, and an OpenCode HTTP 404 for any
session is treated as having no pending input for that session; it must not
prevent pending-input state for other sessions from loading. Other API errors
remain visible. A later successful refresh clears the matching
pending-input-unavailable notice without clearing unrelated startup or recovery
notices.

## 6. Application Startup and Recovery

| Step | Actor          | Action                                                                                                                                                                                    | Result                                                                               |
| ---: | -------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
|    1 | OS/Tauri       | Starts the application process.                                                                                                                                                           | One application instance owns management state and child processes.                  |
|    2 | Rust           | Opens SQLite and validates the schema.                                                                                                                                                    | The app knows the owners and associations before rendering them.                     |
|    3 | Rust           | Loads the user project-home setting and ensures the default `~/OpenCode Projects/` root exists when needed.                                                                               | Regular work has a stable location.                                                  |
|    4 | Rust           | Recovers interrupted cleanup claims and marks stored sessions uncertain.                                                                                                                  | Local recovery finishes without starting terminals or waiting for OpenCode.           |
|    5 | Rust           | Discovers the registered shared OpenCode service, or starts it through the OpenCode CLI when needed, and checks its contract.                                                             | Integration failures remain visible without blocking shell initialization.            |
|    6 | Rust           | Reconciles non-archived ticket session statuses in the background, prioritizing recently modified tickets.                                                                               | The sidebar is updated without restoring every terminal at startup.                  |
|    7 | GUI            | Registers event listeners before enabling session actions.                                                                                                                                | PTY output cannot be silently dropped due to missing capability.                     |
|    8 | Rust/GUI       | Reattaches visible or requested sessions and reconciles their state.                                                                                                                      | The GUI displays current work and uncertainty explicitly.                            |
|    9 | Cleanup worker | Resumes eligible cleanup jobs without deleting dirty or in-use worktrees.                                                                                                                 | Interrupted cleanup is safe to retry.                                                |

Startup recovers cleanup claims and marks stored sessions uncertain without
reconciling or attaching every terminal. Ticket status monitoring independently
reconciles non-archived ticket sessions; opening a ticket or Quick Request
restores its terminal on demand. Cleanup defers when the active-session snapshot
is unavailable rather than assuming no session is using a worktree.

If a previous app process still owns children, the recovery flow must not create
a second owner for the same session. It should either reconnect to the existing
runtime or report a recoverable conflict for the user.

## 7. Repository Catalog and Discovery

### 7.0 Inspect listening ports

The unified Settings > Ports section (opened from the sidebar Ports shortcut or
Settings > Ports, always with the Settings sidebar) inspects TCP listeners on Linux and macOS without elevation. It
refreshes on open and on explicit refresh. The OS may hide process
details from the current user; unknown or inaccessible fields remain explicitly
unavailable. Results group sockets by PID and expose only fields reported by the
OS. Bind wildcard addresses are marked as listening on all interfaces, not as
proof of external reachability. A persisted user preference filters the result
to a default set of individual ports and ranges; users can edit/reset it or show
all accessible listener results.

Stopping a listener signals only its individual process, never its process
group. Rust verifies the captured process start identity before signaling and
again before escalation. Linux uses a pidfd to bind both signals to the same
kernel process despite PID reuse. macOS rechecks the kernel-reported
microsecond-resolution process start identity immediately before each signal;
macOS offers no pidfd-equivalent conditional signal API, so a narrow
check-to-signal PID-reuse race remains on that platform. Rust first sends graceful termination, waits
five seconds, then attempts force termination only if the same process remains.
Failures are returned to the UI. Process command lines may contain secrets and
are displayed only in the local UI; they must never be logged. Listener cwd is
not reliable ownership evidence, so no Workspace/repository association is
inferred.

### 7.1 Add user-selected repository directories

| Step | Actor    | Action                                                                                                                                                                                                        | Result                                                                                                                                                                                                                              |
| ---: | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
|    1 | User     | Opens the unified **Settings > Repositories** section from the sidebar Repositories shortcut or Settings and uses **Add directories** to select one or more folders with the native folder picker.                                                      | The GUI sends only those explicit paths to Rust.                                                                                                                                                                                    |
|    2 | Rust     | Runs traversal and Git discovery on a bounded blocking worker; canonicalizes selected roots, but does not follow child directory symlinks.                                                                    | The UI/startup thread remains available while filesystem work runs.                                                                                                                                                                 |
|    3 | Rust/Git | Prunes common dependency, generated-output, and build directory names during broad traversal; stops at Git markers and verifies candidates with one `git rev-parse --show-toplevel --git-common-dir` process. | The managed project and repository-library trees are excluded; invalid or ambiguous/non-UTF-8 Git output is not cataloged; linked worktrees and submodules are excluded, while independent separate-Git-dir checkouts are eligible. |
|    4 | Rust     | De-duplicates by canonical repository path and retires absent active entries only after a complete scan; incomplete roots do not trigger cleanup.                                                             | A move creates a path-keyed entry at the new location; old catalog history and workspace bindings remain attached to the old entry. Repository files are never deleted.                                                             |
|    5 | OpenCode | Generates a concise purpose description from repository content or metadata when requested by the discovery flow.                                                                                             | The description is proposed content, not repository identity.                                                                                                                                                                       |
|    6 | User     | Reviews or edits the purpose description.                                                                                                                                                                     | The catalog stores the accepted concise purpose.                                                                                                                                                                                    |
|    7 | Rust     | Writes the repository catalog entry and discovery result to SQLite.                                                                                                                                           | The shared catalog is additional context to any New-work proposal; discovery alone does not attach a repo to a workspace.                                                                                                           |

Saved scan roots persist and startup rescans each root asynchronously on the
bounded blocking worker pool; startup does not wait for scan completion. Broad
traversal prunes common names such as `node_modules`, `vendor`, `target`, `dist`,
`build`, `release`, and language/tool output directories. A selected root itself
is always eligible regardless of its name. These name-based rules apply only to
descendants and may leave repositories inside a pruned directory undiscovered.
Repository paths discovered under overlapping roots are shown only once under
the most-specific root. For catalogs with at most 20 entries, the Repositories
page keeps its existing grouping: compatible saved roots may merge under their
shortest shared parent when the group has at most five repositories, and child
folders containing at most five repositories collapse into the parent. Larger
groups remain separate; a lone scan root keeps its own path. For catalogs above
20 entries, saved roots never merge and no child folders collapse. The threshold
counts all catalog entries, including disabled repositories, and does not
change while searching. In either mode, sibling roots, folders, and repositories
sort by case-insensitive name. Search stays in place and matches repository
names or full paths case-insensitively, retaining only the ancestor folders
needed to display matches. Individual
repository checkboxes persist enabled/disabled state. Only
enabled repositories are included in the initial New-work proposal context and
can be selected as a Quick Request working directory; the user's original
prompt remains unchanged.

The repository library location is loaded when Repositories opens. Typing or
choosing a new location saves it after five seconds without further changes, or
immediately when the text field loses focus. Rust validates and persists each
saved value.

Deleting repository entries is a confirmed bulk operation. Rust soft-deletes
the selected catalog rows in one transaction; repository files and existing
workspace associations are retained. Active catalog and directory listings
hide deleted entries, and rescans suppress matches at the same canonical path so
deleted repositories do not reappear there. A repository at a different path is
a distinct catalog entry even when Git reports the same common-directory identity.

The configured project-home root is a hard scan exclusion: Rust rejects a
selected path inside it and prunes it when a selected ancestor contains it.
OpenCode receives the catalog as proposal context, but model output cannot
replace Rust's verified path or repository identity.

### 7.2 Attach a repository to a workspace

| Step | Actor    | Action                                                                                                                                                                                                                                 | Result                                                                                                                                                                                                  |
| ---: | -------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
|    1 | User     | Confirms a catalog repository in a new-work proposal.                                                                                                                                                                                  | Rust receives its verified catalog ID, not an arbitrary path or Git command.                                                                                                                            |
|    2 | Rust     | Revalidates source identity, reviewed commits, default branch, and configured upstream fetch URL. Default branch resolution prefers valid `origin/HEAD`, then a local `main` or `master`, then the currently checked-out local branch. | Dirty source working trees are allowed; only committed Git state is cloned. Stale repository facts or repositories with no resolvable branch are rejected before provisioning with an actionable error. |
|    3 | Rust/Git | Creates or reuses a managed base clone in the repository library, then creates the Workspace-specific branch and worktree and symlinks the Workspace `repos/` entry to that worktree.                                                  | The source remains unchanged; dirty working-tree files are not copied.                                                                                                                                  |
|    4 | Rust     | Persists source and base/worktree identities, exact paths, branch, alias, and setup outcome.                                                                                                                                           | Future operations use recorded paths and validated identities.                                                                                                                                          |
|    5 | Rust     | Sets the managed base clone's `origin` to the source's configured upstream fetch URL, or removes the local-path origin when none exists.                                                                                               | The managed clone does not retain the source checkout as its parent remote.                                                                                                                             |

Cloning uses `git clone --no-hardlinks --recurse-submodules`. Git's standard
relative submodule URL resolution is used. Recursive submodule failure leaves
an explicit incomplete setup; do not fetch Git LFS objects. Existing workspace
bindings are not rewritten by this new-work provisioning behavior.

Dirty status in the source checkout does not block Workspace provisioning. The
managed clone and worktree contain the reviewed committed state only. Separate
cleanup checks still preserve dirty or in-use Workspace/task worktrees.

### 7.3 New-work proposal and confirmation

**New** opens a modal over the current destination and captures the original
prompt. Rust sends it to an internal, request/response-only OpenCode proposal
step using the configured `proposal_model`. Proposal sessions grant only the
scoped read access free models need (the temporary proposal root or the source
session directory); all other actions remain denied. This is the one exception
to the rule that OpenCode sessions use an interactive terminal. The proposal
step does not create a terminal tab, product record, repository change, or
normal session association.

For a Workspace, the proposal returns the proposed name, description, selected
repository IDs and reasons. Rust validates the proposal before showing it for
confirmation. The user may edit the workspace name; the form also shows the full
planned home path, which remains fixed when the display name changes. Repository
locations appear as a compact name-and-path list. OpenCode's revised prompt
pre-fills the single editable starting-prompt field; it is not replaced by the
original prompt, and there is no separate proposed-prompt section. For a Task,
the proposal returns task name/purpose and repository IDs selected only from the
workspace's attached clones. Review shows the selected Workspace and Task home
location; the user can edit the Task name, intent, and optional revised prompt.
The original prompt remains read-only. The revised Task prompt is optional
reference text only: it is never sent to a Task session or persisted. The
original prompt is transient extraction/review input and is not sent to task
sessions.

For a Workspace, confirmation provisions selected clones before
creating sessions. With zero repositories, Rust creates one session rooted in
the workspace home; with one repository, one session rooted in its clone; with
multiple repositories, one empty session per repository clone. Only the zero-
and one-repository cases may receive the confirmed starting prompt, and only
when it is nonblank; an empty optional starting prompt skips submission without
failing workspace setup. Multi-repository workspaces receive no prompt fan-out.
Task confirmation creates task worktrees and one empty session per selected
repository, rooted in its worktree; no prompt is sent automatically.

If workspace setup or session startup fails, keep the durable workspace and show
the failed step and details in the New-work dialog with an explicit retry.
Do not leave setup progress, a routine “setup ready” message, or a setup report
on the selected Workspace or Task page. Keep actionable terminal/restore errors
visible inline and do not overwrite them with routine setup refreshes. Navigating
to a workspace later restores all exact tracked sessions rather than selecting
the newest session in a directory. If a terminal process exits, offer restart
for that same session and directory without submitting a prompt.

Task creation uses the same capture-and-review flow from a selected workspace.
The internal proposal uses the attached workspace clone context to identify
task repositories. On confirmation Rust creates task worktrees and one empty
interactive session per selected repo. The user coordinates across those
sessions and enters prompts manually. A task with no selected repositories has
no repo session or terminal until a supported session can be started.

## 8. Workspace Workflows

### 8.1 Read workspace and task documents

The **Docs** tab always appears for a selected Workspace or Task. Rust resolves
the selected Workspace's own home plus its verified clone directories, or a
Task's ready repository worktrees, from persisted owner bindings. It recursively
discovers files with `.md` or `.txt` extensions (case-insensitive), honors
`.gitignore` rules at each search root and nested directories, does not apply
parent-repository or global Git excludes or other ignore files, does not follow
symlinks, skips dot-prefixed directories and common dependency stores
(`node_modules`, `vendor`, `bower_components`, `third_party`, `Pods`,
`Carthage`, `venv`, `virtualenv`, and `site-packages`), and skips the managed
`repos/` and `tasks/` subtrees when scanning the Workspace home. It returns
source-relative paths: Workspace-home files are relative to the Workspace, and
repository files are relative to their repository and grouped under its short
name. The selected UTF-8 file is read separately by repository identity and
relative path; arbitrary absolute paths are rejected. The tab is disabled only
after discovery confirms no matching files. The GUI keeps the source-relative
path list beside the selected contents and selects the first result. A loading
failure or unexpected empty result shows a brief centered message. Switching
to Docs or back to a terminal does not stop, replace, or reattach terminal
processes. The GUI renders `.md` content as sanitized Markdown and `.txt`
content as plain text; repository HTML is never inserted without sanitization.

The command accepts only an owner type and ID; it never accepts a filesystem
path from the GUI. Invalid owners, stale repository roots, and unreadable
documents return errors rather than falling back to arbitrary directories.

### 8.2 Create a workspace through New

| Step | Actor    | Action                                                                                                                                                                               | Result                                                                                                                                 |
| ---: | -------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------- |
|    1 | User     | Chooses **New** and enters a prompt describing the workspace.                                                                                                                        | The GUI preserves the original prompt and disables duplicate submission.                                                               |
|    2 | GUI      | Sends the creation command to Rust.                                                                                                                                                  | Rust owns the transaction.                                                                                                             |
|    3 | Rust     | Normalizes the name into a safe display name and filesystem slug, checking collisions.                                                                                               | The chosen workspace has stable identity and path.                                                                                     |
|    4 | Rust     | Creates the workspace row in SQLite and its home, `notes/`, `repos/`, and `tasks/` directories.                                                                                      | Filesystem and management record are created together or the operation fails visibly.                                                  |
|    5 | Rust     | Initializes the workspace as active with no tasks and no repository bindings.                                                                                                        | The workspace appears in the persistent workspace navigation, even with no tasks.                                                      |
|    6 | Rust/GUI | Provisions selected clones; creates one workspace-home session for zero repos, one clone-rooted session for one repo, or one empty clone-rooted session per repo for multiple repos. | Each workspace terminal has the correct repository context; multi-repo setup opens one tab per repo and sends no prompt automatically. |

A workspace may have no repositories or tasks. Creating it through New starts
its workspace session(s) automatically; a multi-repository workspace starts
empty per-repository sessions and receives no automatic starting prompt. It does
not create a task.

### 8.3 Start or restore a workspace planning session

| Step | Actor    | Action                                                                                                                   | Result                                                                      |
| ---: | -------- | ------------------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------------------- |
|    1 | User     | Selects a workspace.                                                                                                     | The GUI resolves the workspace's exact stored session.                      |
|    2 | Rust     | Resolves the workspace-home directory for zero bindings, one clone for one binding, or each clone for multiple bindings. | OpenCode receives stable workspace/repository context, not a task worktree. |
|    3 | Rust     | Creates or restores every tracked workspace session at its exact directory.                                              | Each repository tab belongs to the workspace and its exact repository.      |
|    4 | OpenCode | Inspects workspace context and edits workspace notes or requirements when requested.                                     | Planning work stays at workspace scope.                                     |
|    5 | User     | Follows up in the selected terminal.                                                                                     | The workspace session remains tracked; repository tabs remain independent.  |

Workspace sessions do not implement task changes in task worktrees. A request
for implementation becomes a task-creation decision.

### 8.4 Complete a workspace

| Step | Actor | Action                                                                                           | Result                                                         |
| ---: | ----- | ------------------------------------------------------------------------------------------------ | -------------------------------------------------------------- |
|    1 | User  | Chooses **Complete workspace**.                                                                  | Rust checks the workspace lifecycle preconditions.             |
|    2 | Rust  | Queries SQLite for active tasks owned by the workspace.                                          | Any active task blocks completion.                             |
|    3 | GUI   | If active tasks exist, shows the blocking tasks and does not change state.                       | The user must complete or otherwise resolve those tasks first. |
|    4 | Rust  | If no active tasks exist, marks the workspace completed and records the timestamp.               | The workspace leaves the active list but remains in history.   |
|    5 | GUI   | Hides the completed workspace from the active navigation and keeps it available through history. | Completion is a visibility/lifecycle change, not deletion.     |

Completing a workspace does not delete its home folder, notes, repositories,
branches, sessions, or task history. The behavior of active workspace-level
sessions at completion is unchanged: they continue running and remain
available from workspace history. A completed workspace must be reactivated
before a new task or workspace session can be created.

## 9. Task Workflows

### 9.1 Create a task from a workspace

| Step | Actor         | Action                                                                                                                                                   | Result                                                                                               |
| ---: | ------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
|    1 | User          | Chooses **Task** from the navigation's **New work** dropdown while a workspace is selected and enters the original task prompt.                          | The workspace context is passed separately; the prompt is preserved exactly.                         |
|    2 | Rust/OpenCode | Interprets the prompt in a transient proposal step using the workspace clones.                                                                           | A task proposal and repository selection are returned without creating a task or terminal.           |
|    3 | User          | Reviews the proposed task, repository selection, and expected effects.                                                                                   | The user can go back and submit a different original prompt; no task starting prompt is generated.   |
|    4 | User          | Confirms the proposal.                                                                                                                                   | Rust receives the exact confirmed task context.                                                      |
|    5 | Rust          | Verifies the workspace is active and creates the task row and task home, `notes/`, and `worktrees/` directories.                                         | The task has a stable owner and working directory.                                                   |
|    6 | Rust          | Persists the exact confirmed repository selection with the task.                                                                                         | Retry cannot silently widen or replace its context.                                                  |
|    7 | Rust/Git      | Creates each deterministic task branch/worktree from its workspace clone and recursively initializes pinned submodules.                                  | Task worktrees are independent, validated Git roots.                                                 |
|    8 | Rust          | Persists each setup result, then creates one empty session per selected repository at its task worktree and associates it with that repository and task. | Every terminal is rooted in exactly one repo worktree; no original or generated prompt is submitted. |
|    9 | Rust/GUI      | Opens the repo sessions as separate interactive terminals and reports any partial startup failure.                                                       | Successful sessions remain usable and failed items remain visible/recoverable.                       |
|   10 | User/OpenCode | Coordinates across terminals and manually enters work prompts.                                                                                           | Each conversation and repository's changes remain independently scoped.                              |

Rust owns task branch, worktree, and session setup. OpenCode performs requested
implementation work only after the user enters it in the matching repo session.

### 9.2 Task setup with multiple repositories

| Step | Actor         | Action                                                                                                                | Result                                                                    |
| ---: | ------------- | --------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------- |
|    1 | Rust/Git      | Sets up each selected repository independently from its workspace clone.                                              | A failure in one repository does not erase successful results for others. |
|    2 | Rust          | Checks branch collisions, existing worktrees, repository identity, path containment, and task ownership.              | Unsafe or ambiguous worktrees are rejected.                               |
|    3 | Rust          | Stores successful associations and an itemized failure record for each unsuccessful repository.                       | The task has an explicit setup report.                                    |
|    4 | Rust/OpenCode | Creates one empty repo-rooted session for each successfully set-up repository and records its repository association. | Partial session startup does not discard other usable sessions.           |
|    5 | GUI           | Shows ready, failed, and pending repositories/sessions separately.                                                    | The user can retry or adjust only affected items.                         |

### 9.3 Partial task setup failure

| Step | Actor        | Action                                                                                   | Result                                                                     |
| ---: | ------------ | ---------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
|    1 | Git/OpenCode | A clone, submodule, branch, worktree, or session startup operation fails.                | The failure includes the repository and attempted operation.               |
|    2 | Rust         | Verifies whether any filesystem or Git side effect occurred.                             | Partial side effects are not hidden.                                       |
|    3 | Rust         | Persists the task as setup-incomplete and records successful and failed items.           | The task remains recoverable without pretending to be ready.               |
|    4 | GUI          | Shows the reason and offers retry, correction, or cancellation according to the failure. | The user can make the next decision with full context.                     |
|    5 | User         | Retries or changes repository selection.                                                 | The retry uses the recorded state and avoids duplicate branches/worktrees. |

The app must not silently create a second task when setup fails. A failed task
creation that has already created a task record remains an explicit task
record until the user cancels or resolves it.

### 9.4 Start another task session

| Step | Actor        | Action                                                                                                       | Result                                                          |
| ---: | ------------ | ------------------------------------------------------------------------------------------------------------ | --------------------------------------------------------------- |
|    1 | User         | Chooses **New session** from an active task.                                                                 | The GUI keeps the same task owner.                              |
|    2 | User         | Chooses a repository associated with the task.                                                               | The new session is assigned to that repository's task worktree. |
|    3 | Rust         | Creates a new OpenCode conversation at the exact worktree and records task, repo, session ID, and directory. | Existing session history remains separate and intact.           |
|    4 | OpenCode/TUI | Opens the new repo-rooted interactive terminal without an initial prompt.                                    | The user can coordinate it with other repo sessions.            |

Starting a new task session never reopens a completed task. The user must
create a new task for further work.

### 9.5 Complete a task

| Step | Actor | Action                                                                                              | Result                                                                  |
| ---: | ----- | --------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------- |
|    1 | User  | Chooses **Complete task**.                                                                          | The GUI explains that completion does not commit or merge code.         |
|    2 | Rust  | Records the completion request and checks the task exists and is active.                            | A completed task cannot be completed twice.                             |
|    3 | Rust  | Marks the task completed and records the timestamp without changing Git content.                    | The task leaves active task lists.                                      |
|    4 | Rust  | Marks associated sessions as completed or requiring reconciliation according to their actual state. | Session history remains associated with the completed task.             |
|    5 | Rust  | Queues cleanup checks for each task worktree.                                                       | Cleanup can run after completion without blocking the lifecycle change. |
|    6 | GUI   | Hides the task from active work and keeps it available in history.                                  | Completion is reversible only as a data-history view, not as reopening. |
|    7 | User  | Needs more work later. Creates a new task in the same workspace.                                    | The new task gets a new identity and new session associations.          |

### 9.6 Cleanup a completed task's worktrees

| Step | Actor          | Action                                                                       | Result                                                   |
| ---: | -------------- | ---------------------------------------------------------------------------- | -------------------------------------------------------- |
|    1 | Cleanup worker | Loads a completed task's cleanup job.                                        | The job has itemized worktree targets.                   |
|    2 | Cleanup worker | Checks whether any session currently uses the worktree.                      | In-use worktrees are deferred and remain associated.     |
|    3 | Git            | Reports cleanliness, including uncommitted changes and new files.            | The worker has evidence for the cleanup decision.        |
|    4 | Cleanup worker | If clean and unused, removes the worktree but retains its branch.            | Storage is reclaimed without losing the branch.          |
|    5 | Cleanup worker | If dirty or containing new files, leaves it in place and records the reason. | User work is not discarded.                              |
|    6 | Cleanup worker | If the worktree is in use, records a deferred retry.                         | A later retry can clean it after sessions stop using it. |
|    7 | GUI            | Shows cleanup state and any retained worktree reason in task history.        | Cleanup is observable rather than silently destructive.  |

No cleanup action deletes uncommitted files, removes a retained branch, or
recreates a missing worktree automatically.

## 10. Quick Request Workflows

### 10.1 Create a Quick Request

| Step | Actor                     | Action                                                                                                                                                                                                                                                                                           | Result                                                                                                                                      |
| ---: | ------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------- |
|    1 | User                      | Chooses **Quick Request**, reviews the prefilled default directory, optionally types or chooses another existing directory, and enters an original prompt.                                                                                                                                       | The directory choice applies only to this request; the shared New-work modal preserves the current destination.                             |
|    2 | GUI/Rust/OpenCode         | Runs an internal proposal using the configured `proposal_model` that creates a descriptive summary of fewer than 15 words, lightly rewrites the prompt, and resolves a directory. An explicit directory must be returned unchanged, without supplying the repository catalog; otherwise the proposal may choose an enabled repository. | Rust validates the summary and exact path or repository; no record or terminal is created.                                                  |
|    3 | User                      | Reviews the original and suggested prompts and directory; chooses which prompt to send, may edit the directory and session model, then confirms. If no directory was explicitly chosen and no repository is identified, the default is `<configured OpenCode Projects root>/Quick Requests/`.     | The suggested prompt is selected by default; the original remains available and unchanged. The **Session model** choice applies only to the created session, not proposal generation. |
|    4 | Rust                      | Ensures the special Quick Requests workspace and resolved directory, then connects to the shared OpenCode service (starting it only if absent).                                                                                                                                                  | The working directory is the identified repository or shared default.                                                                       |
|    5 | Rust                      | Creates the Quick Request task using the generated summary as its task name, stores its original and selected starting prompts in `quick_request_prompts`, and records the OpenCode session ID, working directory, and creation time in one transaction.                                         | The request title, original and selected prompts, and exact session association are durable; the task's generic description remains unused. |
|    6 | Rust/GUI                  | Attaches the exact session in a PTY without revealing its terminal or reconciling owner evidence yet.                                                                                                                                                                                            | The saved request/session remains associated while startup is incomplete.                                                                   |
|    7 | Rust                      | Sends the selected starting prompt through the session.                                                                                                                                                                                                                                          | Prompt acceptance must succeed before the terminal is revealed; retry uses that same selected text.                                         |
|    8 | GUI                       | Reveals the attached session and reconciles its evidence only after prompt acceptance.                                                                                                                                                                                                           | The dedicated page fills the available main work area; navigation remains visible and no session tabs or workspace/task controls are shown. |
|    9 | OpenCode/TUI and Rust/GUI | Streams output, handles tools and input, and stores status without copying transcript content into SQLite.                                                                                                                                                                                       | The user interacts in the same session.                                                                                                     |
|   10 | Rust/GUI                  | Applies the 24-hour creation-time cutoff to recent navigation; follow-ups do not reset it.                                                                                                                                                                                                       | Older requests remain in the full Quick Requests list.                                                                                      |

The proposal is transient: cancellation or proposal failure creates no Quick
Request. If attachment or prompt delivery fails after durable creation, keep the
confirmation modal open with a recovery action for that same request/session.
Retry inspects the exact OpenCode history first: any user message proves the
prompt was accepted and is never resent; ambiguous, unavailable, or incomplete
history records the session as unknown and fails closed. Recovery never creates
a replacement request. After retrying, attach/reuse the exact session, then
reconcile its evidence and reveal its terminal. This recovery covers failures
while the modal remains open only; recovery after application exit/restart is
out of scope. Failure logs contain session/error metadata, never prompt text.

### 10.2 Follow up on a Quick Request

The user enters the follow-up directly in the already attached TUI. The common
follow-up flow sends the input to the same session ID. The GUI does not create a
new Quick Request or call the initial-prompt endpoint again.

### 10.3 Delete a Quick Request

| Step | Actor | Action                                                                                                      | Result                                                                         |
| ---: | ----- | ----------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------ |
|    1 | User  | Chooses **Delete** beside a Quick Request.                                                                  | The GUI asks for confirmation before making changes.                           |
|    2 | User  | Confirms deletion.                                                                                          | The GUI removes the Quick Request from its current list.                       |
|    3 | Rust  | Closes its attached terminal, then transactionally removes its app record, prompt, and session association. | The request is no longer retained by the app; OpenCode's conversation remains. |

The application requires explicit confirmation. Cancel leaves the request
untouched. Search is deferred to Deliverable 3.

### 10.4 Quick Request recent-list cutoff

| Step | Actor    | Action                                                                                                      | Result                                                                     |
| ---: | -------- | ----------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------- |
|    1 | Rust/GUI | Selects recent navigation items by creation time within the last 24 hours. Follow-ups do not reset the age. | Older items are not in recent navigation.                                  |
|    2 | Rust/GUI | Shows every retained Quick Request in the full list regardless of age.                                      | Older requests remain discoverable without a separate History destination. |

The 24-hour cutoff is a presentation filter. It does not terminate a process,
change the request's execution status, or delete data.

## 11. View, Window, and Application Lifecycle

### 11.1 Hide and reopen a terminal view

| Step | Actor | Action                                                                                   | Result                                                 |
| ---: | ----- | ---------------------------------------------------------------------------------------- | ------------------------------------------------------ |
|    1 | User  | Chooses **Hide view** or switches away from a terminal.                                  | The GUI hides presentation only.                       |
|    2 | GUI   | Removes the terminal surface from the visible layout but retains the session tab/record. | The PTY and TUI continue running.                      |
|    3 | Rust  | Continues forwarding or buffering output for that session.                               | Work is not stopped by a view change.                  |
|    4 | User  | Selects the session again.                                                               | The GUI reuses or reconnects to the exact PTY/session. |
|    5 | GUI   | Replays buffered output and refits/focuses xterm.                                        | The same terminal remains usable.                      |

### 11.2 Close and reopen the application window

| Step | Actor    | Action                                                                              | Result                                            |
| ---: | -------- | ----------------------------------------------------------------------------------- | ------------------------------------------------- |
|    1 | User     | Closes the main window.                                                             | Tauri prevents process exit and hides the window. |
|    2 | Rust     | Keeps OpenCode server, TUI processes, PTYs, SQLite state, and cleanup worker alive. | Active work continues.                            |
|    3 | OS/tray  | Keeps a single tray presence with a show action.                                    | The user can return to the same app process.      |
|    4 | User     | Chooses **Show** from the tray.                                                     | The existing window is shown and focused.         |
|    5 | GUI/Rust | Reconnects visible sessions and reconciles status.                                  | Existing work remains associated and interactive. |

### 11.3 Full application quit

| Step | Actor    | Action                                                                   | Result                                                                      |
| ---: | -------- | ------------------------------------------------------------------------ | --------------------------------------------------------------------------- |
|    1 | User     | Chooses **Quit** from the tray or application menu.                      | Rust begins an intentional shutdown.                                        |
|    2 | Rust     | Stops accepting new management commands and marks shutdown in progress.  | No new child process races with teardown.                                   |
|    3 | Rust     | Stops or closes attached TUI/PTY children and waits for them.            | No attached terminal is left orphaned.                                      |
|    4 | Rust     | Leaves the shared OpenCode service running; OpenCode owns its lifecycle. | Other OpenCode clients remain connected and can continue using the service. |
|    5 | Rust     | Flushes SQLite state and cleanup job state.                              | Recovery can distinguish completed shutdown from interruption.              |
|    6 | OS/Tauri | Exits the process.                                                       | The tray icon and application are gone.                                     |

An immediate process exit that skips child cleanup is not acceptable.

## 12. Failure and Recovery Flows

### 12.1 Terminal listener or capability failure

1. Rust/GUI attempts to register output and exit listeners before enabling
   submission.
2. If Tauri capability or listener registration fails, the GUI shows the
   error and disables the affected terminal workflow.
3. The app does not present a healthy-looking session tab with an empty
   terminal.
4. After the configuration is corrected, startup registration is retried.

### 12.2 OpenCode server or CLI incompatibility

1. Rust checks the installed CLI version and the exact version-matched server,
   API, and TUI options required by this specification. The v2.0.27 contract uses
   authenticated `/api/...` routes and root TUI `--server`/`--session` options;
   the v1 `attach` contract is historical only.
2. If the check fails, the GUI shows the detected incompatibility and does not
   create sessions.
3. The error includes the required contract and the detected command output.
4. The app does not silently switch to a separately managed background server,
   a different API generation, or an API-rendered transcript UI.

### 12.3 PTY or TUI startup failure

1. Rust creates the session record only with a state that records startup in
   progress.
2. If PTY allocation, attach, or readiness fails, Rust records the failure
   against the exact session ID.
3. Rust does not send the initial prompt.
4. The GUI shows recovery options such as retry attach, inspect history, or
   abandon the incomplete startup record.
5. If the initial prompt fails, Rust records the session failure, returns an
   actionable error, and appends failure metadata to the OS-specific application
   log. Prompt text is neither persisted by the application nor logged.

### 12.4 Event stream loss

1. Rust detects a disconnected or stale event stream.
2. The GUI changes the session to `Reconnecting` or `Unknown`, not `Ready for
review`.
3. Rust reconnects and reconciles current API status, pending input, history,
   and the event cursor.
4. Rust updates the state only after reconciliation provides sufficient
   evidence.
5. Any missed PTY output is recovered from the TUI/session reattachment path
   where possible; missing output is reported rather than fabricated.

### 12.5 User input required while the view is hidden

1. OpenCode emits a pending input, permission, or TUI state for the exact
   session.
2. Rust records the pending state and keeps the session visible in the active
   work list even if its terminal view is hidden.
3. The GUI notifies the user and provides a direct action to reopen/focus the
   session.
4. The user answers through the real TUI.
5. Rust forwards the answer and returns the session to its reconciled state.

### 12.6 Change Review

Change Review is a read-only view of each repository associated with the
selected Workspace or Task. The app resolves the selected owner's recorded
checkout/worktree paths, validates each as the expected Git repository, and
returns Git status plus the two-way diff against the repository's remote default
branch when that is `origin/main` or `origin/master`. It prefers a valid
`origin/HEAD` pointing to either name; otherwise it tries `origin/main`, then
`origin/master`, then local `main`, then local `master`. The actual target and
whether it is local or remote are returned per repository. When a ticket names
a worktree, that worktree is reviewed only for the repository it belongs to;
other associated repositories are reviewed at their recorded checkouts. The
GUI groups results by repository and displays all repositories without a
filter. Committed divergence from the selected base and Git-reported staged,
unstaged, and untracked, non-ignored files are included; generated files are
not specially filtered. Untracked text files are represented as additions.
Binary or unreadable files remain listed with an indication that a text diff is
unavailable. Conflicts remain listed with their Git status, without a
conflict-resolution interface. If no remote or local `main`/`master` ref is
available for one repository, preserve its status/file list, report the
comparison error, and continue loading other repositories. Review is read-only
and does not create or consume terminal sessions.

Each file carries a Git status (`M`, `A`, `D`, `R`, `C`, `T`, untracked `U`, or
conflict `!`) with a detail distinguishing committed, staged, unstaged, mixed,
and untracked states. The navigator lists changed files by category, and the
diff pane renders all visible files as one continuous scrollable view with
clear/sticky file headers and a pinned current-file header. Selecting a file
scrolls to and pins its section; manual scrolling updates the pinned header to
the file at the top of the viewport without changing navigator selection.
Toolbar controls show Viewed progress, previous and next file navigation, and
**Next unviewed** navigation. With the diff pane focused, the Up/Down arrow
keys and Page Up/Down scroll it and update the pinned header; Home/End jump to
the top or bottom when the diff list itself holds focus. Marking a file viewed
hides its diff body while keeping its header; unchecking
**Viewed** restores the body. Changes over 500 changed lines (additions plus
deletions) hide their diff body by default with a changed-line count and
**Show diff**; turning on **Full file** also reveals them. The continuous diff
virtualizes its rows and caches parsed diffs and statistics so large reviews
scroll without building every diff line each frame. An explicit **Refresh**
action reloads review data without discarding the displayed review if refresh
fails. File headers and the panel summary show line-change counts (`+N −M`) when
available; navigator rows omit them to preserve sidebar space. File headers
show concise status detail,
repository context when multiple repositories exist, Viewed state, an
on-demand full-context toggle, and copy/open path actions; the header keeps its
text on one line, front-truncates long paths, and stacks metadata/actions onto
following rows when the diff pane is narrow. Copy uses the repository-relative
path; open reveals its containing folder without modifying it. Renames track
the old path for diff generation and detail text instead of appearing as
full-file additions.

The app assigns exactly one path-based category to each changed file, using
ordered rules and **Other changes** as the fallback. Categories are Lockfiles,
Generated, Agent assets, Data / fixtures, Tests, Docs, Config / CI,
Dependencies, Source code, and Other changes. Classification does not inspect
changed-file contents. Specific baseline categories precede Workspace rules;
matching Workspace rules can classify source paths and paths that would
otherwise receive only the late generic `.json` fallback. Custom path rules
authored from a file or folder category choice run before saved exact
file/folder overrides and before baseline classification, so they can mark any
path as any category. New custom rules are prepended as highest priority and
stored per Workspace in strict JSON at
`workspace-rules/<workspaceID>/change-review-path-rules.json` (schema v1:
`id`, optional `repositoryId`, `pattern`, `categoryId`, optional `rationale`).
Legacy path overrides remain in `change-review-overrides.json`.

Choosing a category from a file or folder context menu opens a rule editor
instead of silently writing a path override. The editor shows the readable rule
as it will appear, wildcard syntax and examples, the changed files currently
matching the pattern, a warning when the target does not match, and the YAML
form. Saving validates the pattern and optional verified repository, prepends
the rule, reloads the review, retains the target selection, and offers **Undo**.
Rules can be edited or removed from the Rules popover, and undo notices remain
available there while the popover is open.

Workspace-specific discovered rules are stored as strict JSON under app data,
keyed by stable Workspace ID, so renaming a Workspace does not move its rules.
On first Change Review open without saved rules, discovery runs asynchronously;
existing rules load without a model call. Discovery receives repository-relative
paths and a shallow technology profile, with likely dependency/build-output
trees pruned using `.gitignore` only as a clue. It cannot inspect files or use
tools. Discovery can be canceled; cancellation leaves saved rules unchanged and
completion is quiet (a **Rules** badge and review action) rather than opening a
modal automatically. The Rules popover presents readable rules and keeps the
effective configuration YAML behind a disclosure control. Rediscovery previews
proposed rules and effective inventory classifications; only explicit
confirmation replaces saved Workspace rules. Failed discovery, cancellation,
and invalid proposals do not overwrite them.

The selected-category set is transient. The navigator presents each category as
an accordion with its file tree; normal click selects one, Shift-click toggles
additional selected categories, and empty categories are disabled. Each visit
selects and expands all populated categories by default, with an **All changes**
control that restores every populated category. Search matches file paths across
all categories regardless of the current layer filter. A file appears in
exactly one category. Selection does not change ticket-scoped Viewed state. See
[the Change Review screen rules](ux/screen-change-review.md) for the exact
conventions. For a reviewable tracked text file, full context loads on demand
from the file's **Full file** toggle. The app resolves the verified repository
from the Workspace owner and generates one full-context Git patch, limiting
each input and the output to 1 MiB and the output to 20,000 lines. Oversized or
unavailable content reports an error and leaves the compact diff visible;
untracked text is already shown in full, and conflict files do not load full
context.

### 12.7 Repository tools and OS handoff

The workspace screen Tools menu resolves repository paths from the selected owner, not
from UI-supplied directories. A Workspace uses every verified associated clone;
a Task uses only ready task-repository bindings and their exact worktrees. Rust
discovers every named target in the root `GNUmakefile`, `makefile`, or
`Makefile` (following GNU make's filename precedence) and every entry under
`package.json`'s `scripts` object without evaluating either file during
discovery. Repository groups wrap into additional columns as needed.

When Tools is opened, Rust reports whether each `package.json` repository lacks
`node_modules/`. The GUI automatically starts `npm install` for each such
repository in its own interactive terminal. Selecting a Makefile target or
package script starts `make <target>` or `npm run <script>` as separate argv
elements (`make -- <target>` or `npm run -- <script>`), in a new app-owned PTY
rooted at that repository checkout/worktree.
No shell command string is accepted from the WebView. Workbench tool terminals
belong to the selected ticket workbench; Workspace terminal-page shells belong
to their Workspace; Pull Request tool terminals are temporary. Switching
presentation surfaces does not stop a running tool terminal, but a non-OpenCode
tool terminal auto-closes its tab when its process exits: a workbench tab
disappears, a Pull Request temporary terminal returns to the Pull Request review
page, and a Workspace terminal page selects a neighboring tab or returns to the
ticket browser. Exited tool terminals show no Restart or exited-state UI.
Closing a tab or quitting the application stops its process. Failures before
launch appear inline in the Workspace or workbench; failures after launch
appear in the interactive terminal output. An open tool
terminal's exact directory remains in
active-worktree cleanup protection until its tab closes, although it has no
OpenCode session or SQLite record; no command output is copied into application
records.

## 13. Ownership and Operation Map

| Operation                           | Initiator           | Authority                                                      | Mechanism                                                                       |
| ----------------------------------- | ------------------- | -------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| Create workspace                    | User/GUI            | Rust + SQLite + filesystem                                     | Tauri command                                                                   |
| Attach or scan repository           | User/GUI            | Rust + Git + SQLite                                            | Tauri command                                                                   |
| Generate repository purpose         | Rust/OpenCode flow  | Rust stores the generated catalog field                        | OpenCode discovery session/API                                                  |
| Create or restore workspace session | User/GUI            | Rust for association; OpenCode for conversation                | Common session runtime                                                          |
| Create task record and home         | User/GUI            | Rust + SQLite + filesystem                                     | Tauri command                                                                   |
| Select task repositories            | User/GUI            | Rust validates selected workspace bindings                     | Task proposal/confirmation command                                              |
| Create branch/worktree              | Rust                | Rust + Git + SQLite                                            | Validated deterministic Git operations                                          |
| Create repo-rooted task session     | Rust                | Rust + OpenCode + SQLite                                       | Common session runtime with exact worktree directory                            |
| Complete task                       | User/GUI            | Rust + SQLite                                                  | Tauri command                                                                   |
| Clean completed worktree            | Cleanup worker      | Rust + Git                                                     | Background app operation                                                        |
| Complete workspace                  | User/GUI            | Rust + SQLite                                                  | Tauri command                                                                   |
| Follow up or answer input           | User/TUI            | OpenCode                                                       | PTY input                                                                       |
| Report running/waiting/completed    | OpenCode events/API | Rust reconciler                                                | Server events and status API                                                    |
| Delete Quick Request                | User/GUI            | Rust + terminal runtime + SQLite                               | Confirmed Tauri command                                                         |
| Load Change Review                  | User/GUI            | Rust + Git, scoped to the selected Workspace/Task associations | Read-only Tauri command                                                         |
| Discover and run repository tools   | User/GUI            | Rust + verified owner bindings + filesystem + PTY              | Typed Tauri commands; targets/scripts run as argv in a new interactive terminal |

### 13.1 Legacy registration tool contract

The existing registration tool reports setup performed by the current
model-driven Task flow. The provisioning design removes it from Task setup:
Rust will own selection validation, Git side effects, and persistence directly.
Do not extend this reporting contract for new Workspace clones or Task
worktrees; remove/deprecate the task setup command and tool as part of the
vertical migration once no production path depends on them.

The tool accepts one idempotent setup report with:

- The owning workspace ID and task ID, when the report is task-scoped.
- The OpenCode session ID that produced the report.
- A caller-supplied operation ID.
- One result for each repository, branch, or worktree operation.
- The catalog repository ID when known.
- The canonical repository path and Git identity.
- The branch name and worktree path when applicable.
- A `ready`, `failed`, or `not_attempted` result for each item.
- A machine-readable error code and human-readable detail for failures.

Rust validates the report before writing associations:

1. The caller session belongs to the supplied workspace or task.
2. The workspace and task are active and the task belongs to that workspace.
3. The repository path resolves to the expected Git identity.
4. The branch and worktree exist when the result is `ready`.
5. A task worktree is inside the task's allowed worktree location or is an
   explicitly recorded existing location.
6. No worktree or branch is already owned by another active task in conflict
   with Git's worktree rules.
7. The operation ID has not already been applied with different content.

Rust writes accepted items and rejected items independently. A mixed report
therefore preserves successful setup while recording every failure. Repeating
the same operation ID with the same content is a no-op; repeating it with
different content is rejected.

The tool does not create a second conversation history, bypass Rust's path
validation, or delete worktrees. OpenCode performs repository setup through its
normal execution path, then reports the resulting resources through this tool.

### 13.2 Operation boundary rules

1. GUI commands are the only path for user-driven lifecycle changes.
2. OpenCode may select and prepare implementation resources, but Rust decides
   whether those resources become authoritative associations.
3. Git is the source of truth for repository identity, branch existence, and
   worktree cleanliness.
4. OpenCode is the source of truth for conversation history and model execution.
5. SQLite is the source of truth for application ownership, lifecycle state,
   and session associations.
6. Background workers may perform only operations already authorized by a
   recorded lifecycle state, such as cleanup of a completed task.

## 14. Lifecycle and Data Policies

### 14.1 Workspace completion

Only active tasks block workspace completion. Completing a workspace hides it
from active navigation but does not stop its workspace sessions, delete its
home folder, or alter task/session history. A completed workspace can be
reactivated explicitly before a new task or workspace session is created.
Reactivation does not reopen any completed task.

### 14.2 Quick Request deletion

Deletion requires user confirmation. It closes any attached terminal and removes
the Quick Request's task, original prompt, and local session association from the
application database. It does not delete the OpenCode conversation or transcript.
Canceling the confirmation changes nothing.

### 14.3 Quick Request recent-list cutoff

Recent navigation is based on creation time and is never extended by follow-ups.
At 24 hours a request leaves recent navigation and remains in the full Quick
Requests list until the user deletes them. This presentation cutoff does not
terminate a process or delete the request.

### 14.4 Repository checkout placement

The repository catalog records the user-selected source checkout. New Workspace
attachments are independent clones under:

```text
<workspace-home>/repos/<stable-repository-directory>/
```

The Workspace binding records both source identity/path and clone identity/path,
plus the verified default branch. The source remains untouched. Existing
Workspace bindings retain their recorded paths; the clone policy applies to new
attachments.

### 14.5 Branch and worktree authority

Rust creates task branches and worktrees from the validated Workspace clone,
initializes recursive pinned submodules, validates repository identity, branch,
path, ownership, and Git worktree state, and persists the result before creating
repo-rooted task sessions. OpenCode does not provision Git state or report
authoritative setup. Each task session is associated with both its Task and
repository binding.

### 14.6 Incomplete setup

Workspace clone and Task worktree/session setup are itemized. A task with one or
more failed repository items remains active but is marked setup incomplete.
Successful clones, worktrees, and sessions are retained; retries reuse verified
state and do not create a second task or duplicate session for a completed item.
Git artifacts created before a failure are retained until cleanup can prove
removal is safe. Task sessions are created empty. Original prompts used to
propose task metadata and optional revised Task prompts shown during review are
transient, never persisted or logged, and never automatically sent to sessions.

### 14.7 Repository purpose generation

Repository discovery uses an OpenCode discovery session to generate a concise
purpose from verified repository facts. Rust stores the generated text with the
catalog entry. If generation fails, the repository remains in the catalog with
an unavailable-purpose state and can be described later; repository identity
and location do not depend on model output.

### 14.8 Pending input notification

The GUI provides both a session status indicator and a pending-input list.
Selecting an item focuses the exact session's terminal. The list covers
permissions, approvals, forms, and other OpenCode input requests. Answering
always occurs through the real TUI and is associated with that session ID.

### 14.9 Sessions after task completion

Completing a task does not stop its OpenCode sessions. Active sessions continue
until they finish or the user quits the application. Worktree cleanup is
deferred while any session uses the worktree. A completed task is never
reopened; later implementation work is a new task.

### 14.10 Names and filesystem slugs

Workspace and task IDs are immutable unique identifiers. Display names may be
reused, but filesystem slugs must be unique within their parent. A collision
gets a deterministic numeric suffix, while the display name remains unchanged.

### 14.11 Filesystem permission boundary

Rust accepts repository paths that are inside the project home or that the user
has explicitly selected and placed in the repository catalog. Paths are
canonicalized before validation. Registration reports cannot introduce an
unselected repository or escape an owning task's allowed worktree location.

### 14.12 Terminal integration conformance

The shared terminal runtime must provide these behaviors:

- Use the installed, version-checked OpenCode server and TUI contract. For
  v2.0.27, use the app-owned `serve` child, authenticated `/api/info` and
  `/api/session` routes, and root TUI `--server`/`--session` options; do not use
  v1 `attach` or unprefixed `/session` routes.
- Attach every TUI by exact session ID and working directory.
- Register Tauri event listeners before enabling session actions.
- Answer the xterm.js XTGETTCAP query with the supported DCS matcher.
- Stream PTY bytes through the session-specific terminal view.
- Open `http`, `https`, and `mailto` links on Ctrl+click or Cmd/Super+click,
  including while a child program enables mouse reporting, while non-link
  Ctrl+click still reaches the child with its Ctrl modifier bit.
- Restore history without sending a new prompt.
- Keep PTYs and server processes alive when a view or window is hidden.
- Auto-close non-OpenCode tool terminals when their process exits without
  Restart or exited-state UI; keep OpenCode session Restart behavior.
- Stop and wait for app-owned children on full application quit.
