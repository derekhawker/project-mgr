# Next Go feature tasks

The first ten tasks and the upcoming batch tasks below are implemented in the
Go preview candidate. They remain unchecked in the
[feature log](feature-log.md) until user usability review and focused automated
verification are complete. Change Review is implemented as the standalone
next-round task and remains pending validation. Confirm the current application
behavior before changing any task; preserve the running app and use isolated
data for any write or process tests.

## Ticket Sidebar → Workspace

- [ ] **Outstanding counts (implemented, pending validation):** Show each
  Workspace's count of active draft, in-progress and blocked tickets, including
  Workspaces with none. Refresh the counts without changing the selected
  Workspace. Source: `app/src/views/workspace/navigation/WorkspaceNavigation.tsx`.
- [ ] **Recent ticket navigation (implemented, pending validation):** Show
  session-backed, non-done/non-cancelled tickets ordered by modification time,
  grouped under their display label. Clicking one must enter the real
  Work/resume flow for its owning Workspace; a read-only selection is not
  equivalent. Source: `WorkspaceNavigation.tsx`.

## Workspace → Tickets

- [ ] **Default model (implemented, pending validation):** Display and choose
  the app-wide OpenCode default from the enabled catalog; surface unavailable
  models and errors. A resumed session must not be changed by selecting a model.
  Sources: `WorkspaceTicketViewer.tsx` and `docs/application-workflows.md`
  § Workspace ticket browser.
- [ ] **Work or resume (implemented, pending validation):** Give an active
  ticket a separate Work/Resume action that enters the ticket workbench in its
  exact Workspace and session context. A new session and a resumed session have
  different prompt and readiness rules; failures must remain recoverable. This
  depends on the OpenCode/runtime seam. Sources: `WorkspaceTicketViewer.tsx`,
  `docs/application-workflows.md` §§ Workspace ticket browser and ticket
  creation, `docs/opencode-v2-contract.md`.
- [ ] **Cancel a ticket (implemented, pending validation):** Offer cancellation
  only when allowed, including the active-session restriction; archive it
  without deleting its conversation. Reject collisions and report failures.
  Sources: `TicketActionsMenu.tsx` and `docs/application-workflows.md`
  § Workspace ticket browser.
- [ ] **Restore a cancelled ticket (implemented, pending validation):** From
  archived tickets, restore an eligible cancelled ticket as a draft without a
  linked session, preserving the old conversation and rejecting destination
  collisions. Sources: `TicketActionsMenu.tsx` and
  `docs/application-workflows.md` § Workspace ticket browser.
- [ ] **Create and review a ticket (implemented, pending validation):** From a
  selected Workspace, capture an idea, request a proposal, review/edit title and
  Markdown, and save the confirmed draft exclusively without overwriting a file.
  Keep edits on failure; creating and starting work is a further choice with
  separate session recovery rules: it attaches the visible terminal, waits for
  readiness, then sets the model and sends the starting prompt, keeping the
  session bound if delivery fails. **Create from current session** captures the
  idea first, sends the source conversation and active Workspace candidates to
  a separate proposal session, and shows the inferred destination Workspace in
  a filterable selector during review so the user can correct it or choose one
  when discovery is inconclusive; confirmation switches to the chosen
  Workspace. Source: `docs/application-workflows.md` § Workspace ticket
  creation.

## Repositories

- [ ] **Directory tree (implemented, pending validation):** Replace the flat
  catalog presentation with the existing saved-root/folder grouping and
  independent disclosure. Search retains matching repositories and their
  ancestors; account for the catalog-size grouping threshold. Sources:
  `RepositoryDirectories.tsx`, `RepositoryDirectoryBranch.tsx`, and
  `docs/application-workflows.md` § 7.1.
- [ ] **Enable or disable a repository (implemented, pending validation):**
  Change a catalog entry's persisted enabled state from its row, show
  pending/error state, and reflect its effect on future work selection. Do not
  alter repository files. Sources: `RepositoryRow.tsx` and
  `docs/application-workflows.md` § 7.1.
- [ ] **Add repository directories (implemented, pending validation):** Select
  explicit directories with a native picker, discover repositories in bounded
  background work, and update the catalog only after appropriate scan
  completion. Preserve exclusions, identity checks and incomplete-scan safety.
  Source: `docs/application-workflows.md` § 7.1.

## Upcoming batch tasks

User review clarified that clicking a ticket or **Work/Resume** opens a
dedicated ticket work page, not the Workspace ticket browser. The Go preview now
has the dedicated page and interactive work surfaces below. Each task remains
unchecked until user usability review and focused automated verification are
complete.

- [ ] **Dedicated ticket work page (implemented, pending validation):** Make
  every ticket link, Recent row, and **Work/Resume** action open a full work
  page in the main content area while the left navigation stays visible.
  Replace the ticket browser when work starts; the breadcrumb reads
  `Workspaces / <name> / Tickets / <ticket title>`, and selecting the Workspace
  name returns to its ticket browser without stopping the session. Show
  recoverable startup/loading/error states and keep the selected ticket context
  when returning. The Go preview now renders this dedicated page with a
  clickable Workspace breadcrumb, retaining session state while returning and
  preserving the selected ticket; startup failure offers Retry. Its work
  toolbar and tab row are one compact row with an icon-only New session control
  left of sidebar-like underline tabs (Ticket, OpenCode, tool terminals, Docs),
  refresh/Retry and Tools at the right, and a single large terminal-shaped
  loading skeleton while opening. Ticket is its own tab page; Docs no longer
  lists Ticket. Sources: `app/src/views/workspace/WorkspaceShell.tsx`,
  `app/src/main.ts` (`workWorkspaceTicket`), `SessionTabList.tsx`,
  `WorkspaceTicketContent.tsx`, and `docs/ux/frontend-ui-inventory.md` § 2
  (Ticket workbench, sessions, and tools).
- [ ] **Interactive ticket terminal and session lifecycle (implemented,
  pending validation):** Attach or resume the ticket's exact OpenCode session
  in an embedded interactive PTY terminal that fills the available work area.
  The Go preview adds **New session**, OpenCode and tool tabs with their own
  close controls, tab switching that leaves other sessions running, closing a
  tab and clearing the ticket binding without deleting the OpenCode
  conversation, and **Restart** for an exited terminal reusing the same
  session. New-session replacement binds the new session before closing the
  old terminal. Resuming matches live OpenCode behavior by using the session's
  recorded `location.directory`, while new sessions start in the validated
  ticket worktree. Terminal widgets use the window's real focus so typing
  reaches the terminal and menus or other controls are not displaced when a
  terminal redraws; terminal views stay under ID-less ancestors because
  go-term focus IDs are unscoped. Routine session status text is not shown
  above the OpenCode terminal; recoverable errors remain visible. Sources:
  `app/src/views/workspace/sessions/createWorkspaceSessions.ts`,
  `SessionTabList.tsx`, `TerminalSurface.tsx`, `WorkspaceShell.tsx`, and
  `docs/ux/frontend-ui-inventory.md` § 2.
- [ ] **Ticket work Tools and OS handoffs (implemented, pending validation):**
  The **Tools** menu on the ticket browser offers external terminal, IntelliJ,
  and show folder for the verified Workspace checkout, positioned at the right
  of the browser header in the same location as the ticket work page Tools.
  The work page adds an in-app terminal and grouped discovered `package.json`
  scripts and `Makefile` targets for the validated ticket worktree, with
  section headings grouped by source file, an npm install control, and
  automatic once-per-checkout install when dependencies are missing. Tools is a
  widened (~300px) custom popover; item labels follow Tauri tab titles
  (`<repo> · npm run <script>`, `<repo> · make <target>`, `<repo> · npm
  install`) with no directory suffix. Tool commands open independent closeable
  terminal tabs labelled with the repository and command; failures stay visible
  in the menu or work status, and command lines or secrets are not logged.
  Sources: `app/src/views/workspace/repository-tools/RepositoryToolsMenu.tsx`
  and `docs/application-workflows.md` §§ 3.4.1 and 12.7.
- [ ] **Docs reader tab (implemented, pending validation):** In ticket-work
  context, the Go preview discovers repository Markdown/text files, shows them
  in a collapsible source-relative tree, and renders sanitized Markdown or plain
  text beside it. It shows loading, empty, and error states, keeps the tree
  resizable, and disables the tab when no files are available. The ticket is
  no longer listed in Docs; it has its own Ticket tab page. Sharing the
  remembered navigator width with Change Review follows with that standalone
  round. Sources: `app/src/views/workspace/docs/DocsPane.tsx`,
  `docContent.ts`, and `docs/ux/frontend-ui-inventory.md` § 3.
- [ ] **Global Create menu and New work modal shell (implemented, pending
  validation):** The Go preview adds a **Create…** menu offering Quick Request,
  Ticket, Ticket from current session, Multiple Tickets, and Create Workspace.
  Opening an option presents the shared content-fit modal over the current
  destination; cancel/Escape restores the previous destination and focus. The
  Workspace picker ranks up to 20 Workspaces with recent completed tickets
  first, then orders the rest alphabetically; its filter receives focus on
  open and supports Arrow Up/Down, Home/End, Enter, and Escape. Wizard modals
  share breadcrumb step navigation (previous steps clickable/back, completed
  `checkmark-o`, active badge, plain unbolded future labels), a distinct
  progress panel directly beneath the heading (above all inputs) using short
  summaries, a segmented `Prompt to send` control, and a shared footer layout
  placing quiet Cancel/Close on the left and Back + primary Continue/Create on
  the right (avoiding adjacent Back/Cancel). The Create ticket start-work
  switch sits in the modal body. The Go shell currently keeps **Create…** in the
  top navigation as an interim adaptation; moving it to the bottom of the left
  sidebar remains a follow-up decision. Sources:
  `app/src/features/new-work/NewWorkMenu.tsx`, `createNewWork.ts`,
  `modal/NewWorkModal.tsx`, and `docs/ux/frontend-ui-inventory.md` §§ 1 and 5.
- [ ] **Create Workspace flow (implemented, pending validation):** The Go
  preview lets New Workspace choose an enabled registered repository through a
  filterable combobox with an editable suggested title and direct association,
  or create an empty Workspace with title and required short description. It
  validates names and slugs, creates/registers the managed local Git repository
  under the configured repository library root, username, and slug (no separate
  Workspace home), keeps errors in the content-fit form, and on success selects
  the Workspace and opens its ticket browser without starting OpenCode.
  Sources:
  `app/src/features/new-work/modal/NewWorkModal.tsx`,
  `app/src/features/new-work/createNewWork.ts`,
  `docs/application-workflows.md` § 8.2, and
  `docs/ux/frontend-ui-inventory.md` § 5.
- [ ] **Create Quick Request and open its terminal page (implemented, pending
  validation):** The Go preview captures an original prompt and working
  directory with a folder chooser (defaulting to OpenCode's live actual default
  working directory), resolves the proposed path, and reviews it with a title,
  original read-only selectable prompt, suggested editable prompt selected by
  default through a segmented `Prompt to send` control, working directory, and
  model selector. The chosen original or suggested prompt is the sent prompt.
  Confirming durably saves the tracked Quick Request and creates its session
  before attaching the terminal and revealing the destination only after
  startup acceptance. Startup posts the selected model before the starting
  prompt. Retry startup reads session history first: any user message means
  accepted and is never resent, while unavailable, ambiguous, or incomplete
  evidence marks state unknown and fails closed. While recovery is unresolved,
  cancel, header close, and Escape are blocked and only Retry startup is
  offered. The dedicated page shows the Quick Request masthead and terminal
  without Workspace tabs or tools. Sources:
  `app/src/views/quick-requests/createQuickRequests.ts`, `quickRequestForm.ts`,
  `WorkspaceOwnerPanel.tsx`, `docs/application-workflows.md` §§ 10.1 and 5.1,
  and `docs/ux/frontend-ui-inventory.md` §§ 4 and 5.
- [ ] **Quick Requests navigation and management (implemented, pending
  validation):** The Go preview shows recent Quick Requests in the rail with the
  heading chevron opening a full retained-list destination. The full list
  offers New Quick Request, case-insensitive literal title search with trimmed
  query, explicit Open actions, pin/unpin, and bulk delete mode starting with
  one item preselected, checkboxes on every row, and one confirmation. Its
  Last 48 hours / Last 7 days / Older group headings and separators stay visible
  while filtering, including empty groups, and show an explicit no-match
  message. Cancel exits delete mode; deletion removes the app association and
  closes its terminal without deleting OpenCode history. Reopening a live
  Quick Request reuses its terminal, and a durably saved request appears in the
  rail even while startup recovery is open. The sidebar recent rail shows each
  Quick Request's generated short title rather than its original prompt, and the
  Project Manager ticket `Explore an iterative Go GUI rewrite` appears there as
  expected. Sources:
  `app/src/views/quick-requests/QuickRequestHistoryPage.tsx`,
  `quickRequestHistoryController.ts`, `createQuickRequests.ts`,
  `docs/application-workflows.md` §§ 10.2–10.4, and
  `docs/ux/frontend-ui-inventory.md` § 4.
- [ ] **Multiple ticket creation (implemented, pending validation):** The Go
  preview provides Create Multiple Tickets from the Create menu and Workspace
  ticket browser: capture idea and Workspace, request an OpenCode proposal
  batch, review/edit each ticket and its Start work choice in split panes with
  Start all tickets, and save drafts exclusively. Partial saves retain saved
  items and start choices, never resubmit them, surface remaining drafts and
  incomplete filenames, keep edits for retry, and start work only after all
  drafts save. An incomplete file blocks ordinary retry or close until explicit
  discard confirmation; reopening restores preserved recovery state. Its
  wizard uses the shared numbered stepper, top progress panel, and footer
  layout. Sources:
  `app/src/views/workspace/tickets/CreateTicketsModal.tsx`,
  `docs/application-workflows.md` (Workspace ticket creation), and existing
  `project-manager-go/create_ticket.go` modal/activity patterns.
- [ ] **Selectable static text and narrow ticket browser (implemented, pending
  validation):** Static text in lists, readers, metadata, and Markdown is
  selectable and copies cleanly without invisible break characters; metadata
  stacks each key over its value so long session IDs and paths wrap naturally.
  Labels inside clickable controls (buttons, menus, tabs) remain non-selectable
  in the pinned go-gui widgets, a documented limitation. Below 1000px the ticket
  browser stacks its list above the reader, wraps its header, and moves long
  model errors onto a wrapped line while keeping Tools right-aligned. Sources:
  `app/src/views/workspace/tickets/WorkspaceTicketContent.tsx`,
  `WorkspaceTicketViewer.module.css`, and `gui/view_text.go`.

## Change Review (implemented, pending validation)

Change Review is implemented in the ticket workbench as a non-closable tab
before Docs, with a full description in
[Change Review](change-review.md). It resolves every verified Workspace
repository's comparison base and merge base (using the ticket worktree for its
owning repository), collects committed and working-tree changes with Git
statuses and details, renders a virtualized continuous multi-file diff with
navigation, single-line adaptive file headers, line-change counts in file
headers and summary totals, Viewed progress (viewed files hide their diff
body), next-unviewed, default hiding for changes over 500 changed lines with
**Show diff**, and per-file on-demand full context, supports explicit refresh
and copy/open path actions, and searches across all layers. Standalone Pull
Request review reuses the same read-only panel (navigator, layers, search,
local in-memory Viewed, split/continuous virtualized diff, line counts, and
merge-base-to-head full context with workspace-only controls hidden). The
shared navigator uses compact directory rows, a tight left inset (first-level
rows start within 8px of the navigator pane), subtle full-height 1px
indentation guides, omits sidebar line counts and per-row viewed toggles, and
has an 8px resize handle.
All populated layers are selected and expanded by default with **All changes**
restoring them, while category accordions and click/Shift-click selection stay
available. Classification uses the ten layers, ordered Workspace rules, legacy
path overrides, and new custom wildcard path rules stored separately in
`change-review-path-rules.json`. Choosing a category opens a rule editor with
live readable/match/YAML previews, wildcard help, repository scope, and
reversible edit/remove/undo; the Rules popover emphasizes readable rules and
keeps YAML collapsed. Asynchronous OpenCode discovery has strict validation,
cancelable progress, quiet completion, and explicit preview/accept. The tab
shares a resizable persisted navigator width with Docs and persists
unified/split mode. Its source contracts remain
`docs/ux/screen-change-review.md`, `docs/application-workflows.md` § 12.6,
`app/src/views/workspace/change-review/ChangeReviewPanel.tsx`, and
`docs/ux/frontend-ui-inventory.md` § 3.

Permanent focused tests cover multi-repository review paths, statuses,
custom-rule precedence/validation and escaping, legacy override precedence,
viewed state, full context, canceled discovery, and a headless workflow for
default layers, search, rule editor save/undo, next-unviewed, and full-context
toggle. Usability-focused tests cover Viewed hiding/restoring diff bodies,
changed-line large-change hiding and reveal, single-line/compact headers,
navigator indentation, full-height guides, compact folder padding, compact left
inset, omitted row counts and viewed toggles, the wide splitter handle, summary/header line
counts, bounded layout work for a 5,000-line virtualized diff, and shared
read-only Pull Request review rendering, local Viewed behavior, top-level
geometry, and merge-base-to-head full context.
Validation still pending: user usability review in the Go preview, native
visual checks, and interactive discovery against OpenCode. The remaining limit
is that ticket-work creation still requires one verified repository per
Workspace.

## Next ten feature batch (implemented 2026-12-21, pending validation)

The ten abilities below are implemented in the Go preview candidate with
permanent focused backend/headless tests in `project-manager-go/`
(`ticket_management_test.go`, `repositories_clone_test.go`, `ports_test.go`,
`workflow_warning_test.go`, `pull_requests_test.go`, `pull_request_tools_test.go`, and
`pending_inputs_test.go`; the latest UI/UX corrections are covered by
`pull_request_review_ui_test.go`, `repository_page_test.go`, `ports_ui_test.go`,
`sidebar_semantics_test.go`, and `work_layout_test.go`). They remain unchecked pending user usability review,
native visual checks, and live interactive validation where applicable.

- [ ] **Edit a ticket's project label:** Right-click a ticket in Workspace
  navigation (or use the ticket reader action) to open **Change label…**.
  Discover labels from every regular Workspace name and active/archived ticket
  `project_label` case-insensitively, show current label and counts, filter
  suggestions, allow creating a new label, validate via the shared label rules,
  and atomically rewrite only front matter. Refresh sidebar groups, Recent,
  ticket list, and reader. Sources:
  `app/src/components/TicketLabelEditor.tsx`,
  `app/src-tauri/src/workspace_tickets.rs::list_project_labels`,
  `set_ticket_label`.
- [ ] **Rename a Workspace:** Pencil beside the Workspace ticket heading opens
  **Edit workspace name**. Validate the name, update only SQLite `name` while
  preserving slug/path, preflight active and archived ticket labels matching
  the old name case-insensitively, rewrite them to the new name, leave custom
  and unlabeled tickets alone, and roll back label writes if SQLite update
  fails. Refresh Workspaces, counts, Recent, and work-page masthead. Sources:
  `app/src/views/workspace/WorkspaceNameModal.tsx`,
  `workspace_tickets.rs::rename_workspace`.
- [ ] **Delete a Workspace with guarded ticket archiving:** **Delete
  workspace…** opens a two-step modal. Step 1 lists active tickets and archives
  them: non-done tickets become cancelled, done tickets move byte-for-byte
  unchanged, and no ticket file is deleted. Step 2 confirms removal of the
  Workspace SQLite record and associations only; repository checkout, ticket
  files, and OpenCode conversations remain. Clear selection and refresh
  navigation. Source:
  `app/src/views/workspace/tickets/DeleteWorkspaceModal.tsx`,
  `workspace_tickets.rs::archive_active_for_workspace_removal`.
- [ ] **Soft-delete repositories from the catalog:** Delete icon beside a
  repository enters multi-select mode with that repository selected; rows show
  selection checkboxes, Cancel, and **Delete selected (n)** with confirmation.
  Deletion sets `repository_catalog.deleted_at` only; files and Workspace
  associations remain, and later scans suppress the canonical path. Sources:
  `app/src/views/directories/RepositoryDirectories.tsx`, `RepositoryRow.tsx`,
  `management.rs::soft_delete_repositories`.
- [ ] **Ports destination:** Add the pinned **Ports** destination above
  Repositories. Inspect accessible TCP listeners using `lsof` with Linux `ss`
  fallback, group by process, and show ports, command, name, PID, owner, bind
  addresses, working directory and start time (mark hidden values unavailable
  and call out wildcard binds). Persist the default port/range filter, validate
  edits, offer reset defaults and **All listening ports**, show last refresh
  time and distinct no-listener/no-match empty states. Stop a single verified
  process identity gracefully for 5 seconds before force-killing; never elevate.
  Sources: `app/src/views/ports/*`, `app/src-tauri/src/ports.rs`,
  `docs/ux/screen-ports.md`.
- [ ] **Clone a repository from URL in Create Workspace:** Add a third
  repository choice, **Clone a repository from URL**, with URL input and
  editable title inferred from the repository name. Clone with `gh repo clone`
  into `<library>/<organization>/<repository>`, strip GitHub token environment
  variables from the child, inspect and register the cloned checkout, then
  associate the new Workspace. Retain form errors, do not delete partial clone
  directories, and refresh repositories/Workspaces. Sources:
  `app/src/features/new-work/modal/workspaceCreationController.ts`,
  `app/src-tauri/src/lib.rs::clone_repository_into_library`.
- [ ] **Silent ticket worktree resume:** When a recorded ticket worktree or
  retained session worktree cannot be verified, Work/Resume resumes silently
  using the recorded or fallback repository directory without an alert, blocking
  the user, or rewriting ticket worktree metadata. A missing worktree on a new
  session still reports the hard error. Per user feedback the Go preview does
  not show Tauri's `TicketWorkWarningModal`; sources:
  `project-manager-go/workflow.go` and `workflow_warning_test.go`.
- [ ] **Pull Requests destination list:** Add pinned **Pull Requests** above
  Ports with a searchable Workspace/GitHub repository candidate split list,
  Recent/All scope (Recent requires an active draft/in-progress/blocked ticket
  or ticket created/archived/completed in the last 30 days; completion requires
  valid `completed_at`; archived uses `archived_at` or mtime), persisted
  state/author/draft/sort filters where author options come from loaded rows,
  bounded pages through `gh`, Refresh, Load more, search-limit notice, and stale
  response rejection. Sources: `app/src/views/pull-requests/*`,
  `app/src-tauri/src/pull_requests.rs`, `pull_request_browser.rs`,
  `docs/application-workflows.md § Pull Requests`.
- [ ] **Standalone read-only Pull Request review:** Selecting a PR verifies its
  current base/head SHAs through `gh`, fetches the exact pinned commits into the
  repository, computes a merge-base-to-head diff without changing local
  branches or the working tree, and classifies files with Workspace Change
  Review rules/overrides. The Go preview reuses the shared Change Review panel
  read-only (shared navigator, layers, search, local in-memory Viewed toggles,
  split/continuous virtualized diff, line-change counts, and merge-base-to-head
  full context with workspace-only Refresh/Rules/context menus hidden) behind
  outer Back/title/Refresh/loading/refreshing/error controls. Back restores the
  PR list selection/place; changed heads are rejected until refreshed. Sources:
  `app/src/views/pull-requests/PullRequestsDestination.tsx`,
  `pull_request_worktree.rs`, `change_review.rs::review_pull_request`, and
  `project-manager-go/pull_request_review_ui_test.go`.
- [ ] **Pull Request tools menu:** Add a Tools menu to standalone Pull Request
  review that lazily discovers root and nested `package.json` scripts and
  `Makefile` targets from the pinned head's Git objects without a filesystem
  checkout, detects the root pnpm/yarn/npm lockfile from pinned objects, shows
  `Run <manager> install` only when the root package exists and the managed
  checkout lacks root `node_modules`, and runs selected commands asynchronously
  in an interactive temporary embedded terminal at an app-owned detached
  worktree under `pull-request-worktrees/<repository-id>/pr-<number>/head-<head>/checkout`
  that shows the managed worktree path (plus the nested working directory when
  applicable) and stays open as the user's `$SHELL -i` in the target directory
  after the command. Package scripts detect the lockfile at the selected
  package directory or nearest ancestor within the checkout (falling back to
  npm in the package directory) and run `<manager> install` before
  `npm run -- <script>` when the install directory lacks a real `node_modules`
  directory; failed installs and Ctrl-C stop the command but leave the shell
  open, Make targets stay argv-safe without automatic install, and symlinked or
  ambiguous lockfiles fail closed in discovery and at launch. Re-verify the
  GitHub head before provisioning, fail closed on changed or unowned checkouts,
  reuse a verified managed checkout
  without cleaning or advancing it, stop the terminal on Back or when leaving
  Pull Requests, and omit PR shell/OS handoffs and persistent workbench tabs.
  Sources: `app/src-tauri/src/pull_request_worktree.rs`,
  `project-manager-go/internal/prtools/pull_request_worktree.go`,
  `project-manager-go/internal/prtools/pr_tool_discovery.go`,
  `project-manager-go/internal/ui/pull_request_tools.go`, `terminal.go`, and
  `pull_request_tools_test.go`.
- [ ] **Pending input attention:** Poll all tracked non-missing OpenCode
  sessions for pending permissions/forms, show a dismissible top alert
  (`N sessions need your input`) with each row's human title, muted context
  (`Workspace name`, `Quick Request`, or the session ID under **Untitled
  session**), and an explicit **Open session** button, and show current
  session pending request kind/ID details on the work page. Dismissal lasts
  until the waiting state, request list, or failure message changes; a later
  empty pass clears it so a future waiting session shows again. A failed
  global check shows an error-styled **Can't check which sessions need input**
  section with the error detail above retained rows, without clearing the page.
  Clicking **Open session** opens the tracked Quick Request terminal, resumes
  the Work ticket, or opens a standalone session workbench. Source:
  `app/src/views/workspace/sessions/PendingInputList.tsx`,
  `createWorkspaceSessions.ts`,
  `app/src-tauri/src/lib.rs::opencode_pending_inputs_all`.

## Go UI/UX feedback batch (implemented 2026-12-21, pending validation)

User review of the running Go preview requested these corrections. They are
implemented with focused headless/backend tests and remain unchecked pending
user usability review and native visual checks.

- [ ] **Consistent modal sizes and label editor:** Shared width-based named
  modal sizes (small 480, medium 600 default, large 760, extra large 880) with
  auto height that fits content and caps 24px inside the current window
  viewport (recomputed on resize); explicit per-usage height overrides only
  where needed (Workspace picker 500, clamped on shorter windows). Create
  ticket and create multiple tickets use extra large. Ticket label editing
  shows only the first current label as a disabled input instead of duplicating
  current-label displays.
- [ ] **Workspace ticket toolbar grouping:** Creation actions live in one
  **Create…** menu, followed by danger-styled **Delete workspace…** with a
  leading trash icon, then **Edit** with a pencil icon, with consistent 8px
  action gaps.
- [ ] **Compact ticket sidebar rows:** Remove extra contextual-menu wrapper
  padding from ticket sidebar rows while keeping seamless zero-spacing rows
  with full-width bottom separators within a group and extra internal left
  padding on ticket rows.
- [ ] **Repositories redesign:** Primary **Add directories** left, 260px search
  and labeled **Refresh** right, a library form card with inline error, a page
  failure banner separate from neutral status, bold repository names with muted
  paths and trailing actions, and a delete-mode action bar with danger trash
  controls preserving multi-select and IDs.
- [ ] **Ports redesign and tooltip wrapping:** Labeled **Refresh** and owning
  **All listening ports** checkbox left, Reset/help right, updated status below,
  a **Ports** editor header with the mode toggle, disclosure summary left and
  trailing danger stop icon right, expanded details replacing the summary
  identity line, and a spaced/wrapping default-ports tooltip.
- [ ] **Shared Pull Request review and line counts:** Standalone Pull Request
  review reuses the shared read-only Change Review panel with local in-memory
  Viewed state and merge-base-to-head full context; file headers and panel
  summaries show `+N −M` line counts; panel-aware geometry fits both top-level
  and workspace layouts.
- [ ] **Review navigator polish:** Compact directory-row icon padding and 11px
  icons, a tight left inset without stacked navigator padding, a subtle
  full-height 1px vertical guide per ancestor indentation level, no sidebar line
  counts or per-row viewed toggles, and an 8px resize handle shared by Change
  Review, Pull Request review, and Docs.
- [ ] **Flush terminal pages:** Ticket work pages, standalone session pages, and
  Quick Request pages keep the heading inset while terminal content reaches the
  right and bottom window edges with no gap; ordinary pages retain their 8px
  frame.
- [ ] **Button icon ink:** Button SVG icons use dark label ink whenever the
  button is a non-default variant or has text beside the icon; only icon-only
  default buttons keep the quieter 0.75 opacity through `appButtonIconColor`.
  Menu-list icons are always black `torOSMenuInk`.
- [ ] **Ticket row hamburger menu:** Ticket rows keep Work/Resume inline and
  move Change label and eligible Cancel or Restore actions into a hamburger
  menu; active-session cancellation is unavailable with an explanatory menu
  subtitle, and archived rows retain their archive date with Restore.

## Go navigation and sidebar follow-up (implemented 2026-12-21, pending validation)

Follow-up user review of the running Go preview requested these navigation and
sidebar changes. They are implemented in focused commits with headless/backend
tests and remain unchecked pending user usability review and native visual
checks. Navigation-shell details below (far-left rail, collapsed labels,
24px sidebar gutter, no Quick Requests link) were superseded on 2027-01-01 by
[Navigation reorganization around the ticket sidebar](#navigation-reorganization-around-the-ticket-sidebar-implemented-2027-01-01-pending-validation).

- [ ] **Simplified ticket sidebar:** Remove the Recent/Workspaces tab bar.
  Keep the Quick Requests recent rail at the top without the button linking to
  the full Quick Requests page, add a separate Tickets panel below a small gap,
  and show recent tickets beneath it. Keep the **Quick Requests** and
  **Tickets** section headings screen-reader-only, remove per-ticket chevron
  arrows and tree connectors, give non-clickable group labels bold muted
  spacing before their ticket rows, give ticket rows extra internal left
  padding, and separate adjacent tickets with a full-width 2px
  `torOSSidebarRowLine` bottom rule. Seat the warm-grey framed sidebar panels
  on the darker `torOSSidebarSeam` outer column without a dark frame. On
  workspace-shell pages, place the inline breadcrumb heading (transparent
  crumbs with colored icons and subtle 1px slanted separators, standard dark
  title text, zero masthead top padding) on the `#DDDDDD` page background and
  the same shared page-heading frame as other destinations above both the
  ticket sidebar and right-side content. (Superseded in part by the 2027-01-01
  final feedback: headings now sit in a consistent 28px light-grey `torOSPage`
  bar aligned with the sidebar switcher while the inline crumb styling stays.)
- [ ] **Workspaces destination:** Move Workspaces to a top-level destination
  alongside Ports and Repositories. The **Workspaces** page offers **New
  workspace** and Refresh, shows active-ticket count badges, independent
  session-ticket disclosures, and shared project-label groups, and opens a
  Workspace's Tickets view when selected. The ticket browser title is
  **Tickets** (with **Browse Workspaces** before selection); its breadcrumb is
  `Workspaces / <name> / Tickets`, and the **Workspaces** crumb is clickable to
  the Workspaces page. The work-page breadcrumb is `Workspaces / <name> /
  Tickets / <ticket title>` with all leading crumbs clickable; the Workspace
  name and **Tickets** return to the ticket browser without closing the work
  session. The persistent 280px ticket sidebar stays visible on every page and
  workbench tab, including Change Review (superseding the former 24px gutter).
- [ ] **Quick requests destination:** The full retained Quick Requests list is
  its own top-level destination with search, pin/unpin, Open, and bulk delete.
  The sidebar still shows recent Quick Requests without a link button; opening
  one shows its terminal page, whose Quick Request breadcrumb returns to the
  top-level list.
- [x] **Far-left collapsible navigation menu (superseded 2027-01-01):** Replaced
  by the persistent 280px ticket sidebar in Navigation reorganization around the
  ticket sidebar. The **Workspaces toolbar** actions still show tooltips;
  sidebar destinations and Create show none.

## Go UI issue fixes (implemented 2026-12-29, pending validation)

UI review of the Go preview requested these corrections. They are implemented
with focused headless/backend tests and native Wayland visual checks, and
remain unchecked pending user final review.

- [ ] **Create menu sizing:** Give the global **Create…** popover one explicit
  shared width (`createMenuWidth`, 232px) with full-width item rows. In the
  persistent ticket sidebar the labeled **Create…** trigger fills the inner row
  width beneath the switcher divider; the former collapsed 62×28px `+` rail
  trigger was superseded on 2027-01-01. The trigger uses the same shared
  Popover chevron menu implementation as Tools and Workspace Create, with a
  downward chevron because its menu opens below the button. Sources:
  `project-manager-go/internal/ui/newwork.go`, `menus.go`, `navigation.go`, and
  `navigation_test.go`.
- [ ] **Cursor flicker fix:** Remove focusable text from inside clickable
  controls (the port detail toggle summary/identity and Pull Request row
  metadata) so hovering clickable text keeps the pointer cursor instead of
  flickering to a text caret. Keep `gui.WindowCfg.OnEvent` nil: setting it
  disables go-gui's idle pointer-move handling, so every interior move resets
  the cursor to an arrow before the next frame restores the hover cursor,
  flickering over buttons and selectable text alike. Modal Escape and Change
  Review diff keyboard scrolling remain available through guarded non-global
  `gui.Command`s registered in `window_commands.go` (unmodified Escape closes
  the active modal; Change Review scroll commands activate only when the key
  will actually scroll); embedded terminals keep widget-level handlers with
  `NoWindowHandler` instead of a shared window handler, so window-level
  terminal focus-report, window-focus tracking (cursor blink/command
  notifications), mouse-down/scroll-began momentum cancellation, and
  lost-release/resize drag recovery events are intentionally not delivered.
  Standalone static detail and review text
  remains selectable and copyable, and headless cursor tests verify interior
  pointer moves over a button and selectable text do not reset the cursor.
  Sources: `ports.go`, `pull_requests.go`, `window_commands.go`, `main.go`,
  `terminal.go`, and `cursor_focus_test.go`.
- [ ] **Consistent breadcrumbs:** Set an explicit muted `TextStyleDisabled`
  equal to the ancestor style so disabled ancestors no longer fall back to a
  mismatched theme disabled style, with one bold/dark selected title across
  simple pages, `Workspaces / <name> / Tickets` browser headings, and the
  `Workspaces / <name> / Tickets / <ticket title>` work page. Top-level
  destination pages use single-level destination breadcrumbs (**Tickets**,
  **Quick Requests**, **Workspaces**, **Pull requests**, **Ports**,
  **Repositories**); nested views add ancestors such as
  `Quick Requests / <name>` and `Pull requests / Pull request review`.
  Sources: `page_layout.go`, `workspaces_page.go`, `repository_page.go`,
  `ports.go`, `quick_requests.go`, `pull_requests.go`, `recent_tickets_page.go`,
  and `breadcrumbs_test.go`.
- [ ] **Recent Tickets destination:** The top-level Recent Tickets screen (the
  sidebar **All Tickets** button was removed in the 2027-01-01 sidebar final
  feedback; the screen remains the top-level **Tickets** destination) covers all
  Workspaces, reusing session-backed `state.recent` entries
  in modification-time order with title, Workspace, status/ticket indicators,
  modified time, Refresh (with tooltip), Browse Workspaces (with tooltip),
  loading/empty/error states, and Open/Resume row actions. Workspace database
  load errors remain visible on the screen instead of masquerading as an empty
  list. Opening this destination leaves the work-page display
  (`showWorkPage=false`) and Quick Request/review pages without closing the
  active work session or terminal, while a Workspace's browser and clickable
  **Tickets** breadcrumb continue to show that Workspace's tickets. Sources:
  `recent_tickets_page.go`, `main.go`, `navigation.go`, `quick_requests.go`,
  and `recent_tickets_page_test.go`.
- [ ] **Pinned Create ticket modal controls and auto-growing multiline inputs:**
  Extend the shared modal frame with optional `PinnedTop` and `PinnedBottom`
  regions outside the scrollable body. Create ticket keeps progress/status,
  steps, errors, and the Workspace label in the pinned top, its form in the
  scrollable body, and the **Create and start work** switch in the pinned
  bottom above the footer in both Description and Review steps. Multiline
  inputs use the shared `autoGrowMultilineInput` helper (`FillFit`,
  `Scrollable`, cleared `Height`, explicit minimum and maximum heights) across
  Create ticket, Create multiple tickets, and New work modals so fields start
  compact, grow with wrapped content, cap before scrolling internally, and
  reset when cleared without moving pinned regions or the footer. Sources:
  `modal_component.go`, `create_ticket.go`, `batch_tickets.go`, `newwork.go`,
  and `modal_layout_test.go`.
- [ ] **Consistent page action bars:** Top-level destination pages use the
  shared borderless 32px-high `pageActionBar` directly at the page body frame
  origin with no per-page top/left padding. Workspaces and Recent Tickets place
  their toolbars above their single-pane panels; Repositories, Ports, and Quick
  Requests align their primary actions on the same top-left origin, and Quick
  Requests no longer reserves an empty message row above its action bar.
  Sources: `page_layout.go`, `workspaces_page.go`, `repository_page.go`,
  `ports.go`, `quick_requests.go`, `recent_tickets_page.go`, and
  `work_layout_test.go`.
- [ ] **Tools menu script hierarchy:** Repository and Pull Request Tools
  menus use bold muted section headings and group headings that blend into the
  yellow menu background, labeled **package.json scripts** and **Makefile
  targets**. Script rows indent under the group heading text and every
  clickable row carries a black `torOSMenuInk` right-facing play icon, with no
  source bars. Omit the redundant Workspace name heading from
  the repository Tools menu. Sources: `repo_tools.go`,
  `pull_request_tools.go`, `repo_tools_test.go`, and
  `.agents/rules/go/controls.md`.
- [ ] **TorOS control round 15:** Fix the scrollbar groove to run only between
  the 20px arrow end zones on the `#DDDDDD` track, repeat the thumb ridges across
  the entire 15px-thick blue button, remove the content-heading ribbing to the
  right of breadcrumbs, keep radios circular with only a circular inset border
  (documenting inset=left/top and outset=right/bottom borders), unify Create
  and Tools menu triggers on the shared Popover chevron implementation (upward
  chevron for main-nav Create), and add filled light-blue primary and muted
  brick-red danger button variants with every delete/destructive action using
  danger. Sources: `scrollbars.go`, `toros_controls.go`, `page_layout.go`,
  `menus.go`, `repo_tools.go`, `ticket_actions.go`, `newwork.go`, `buttons.go`,
  `theme.go`, and the TorOS design/rule docs.
- [x] **Change Review-only sidebar auto-collapse (superseded 2027-01-01):**
  Replaced by the persistent 280px ticket sidebar on every workbench tab,
  including Change Review. Sources: `main.go`,
  `ticket_actions.go`, `change_review_ui.go`, `terminal.go`, `repo_tools.go`,
  `workflow.go`, and `work_layout_test.go`.
- [ ] **Create modal input, scrollbar, step, and dismissal fix:** Keep
  `appInput` fills static across hover/press/focus, replace the white stock
  input track with the TorOS scrollbar overlay and reserved trailing padding,
  route input workflow modals through `openInputModal` so outside clicks do not
  dismiss them, render wizard steps as clickable back-navigating breadcrumbs
  with completed `checkmark-o`, active badge, and plain future labels, keep
  modal input I-beams stable through the go-gui hover-static deviation, and
  remove checkmark icons from modal footer actions. Sources:
  `inputs.go`, `scrollbars.go`, `modal_component.go`, `modal_wizard.go`,
  `third_party/go-gui/gui/view_input.go`, `input_styles_test.go`,
  `modal_behavior_test.go`, and `cursor_focus_test.go`.
- [ ] **Shared second-sidebar layout:** Add shared second-sidebar geometry and
  components in `second_sidebar.go` (flush frame with no outer page inset, 280px
  fixed sidebar width, 8px internal pane padding, no sidebar/content gap, and
  warm-grey sidebar panels framed by a 2px border plus the shared elevation
  shadow) and use them on Workspaces (full-width single pane), Pull Requests,
  and the Tickets shell with the persistent 280px ticket sidebar, flush terminal
  pages, and panel-aware navigator geometry (the former 24px collapsed gutter
  was superseded 2027-01-01). The ticket sidebar's `torOSSidebarSeam` outer
  column adds no padding of its own; its stacked light-grey top and destination
  panes around the warm-grey mode-selected middle span the full 280px pane and use the same 8px
  pane padding as Pull Requests and Workspaces, so panel edges and content
  inset align instead of compounding outer and inner padding. Sources:
  `second_sidebar.go`, `page_layout.go`, `workspaces_page.go`,
  `pull_requests.go`, `main.go`, `change_review_prefs.go`,
  `second_sidebar_test.go`, and `work_layout_test.go`.

## Top alert redesign (implemented and validated 2026-12-31)

Top alerts stay as separate stacked strips at the top of the content column
using the shared `appAlertBanner` (`internal/ui/widgets/alerts.go`):

| Alert | Trigger | Clearing |
| --- | --- | --- |
| **Display preference notice** (`app-notice`) | `loadDisplayPreferences` failure (**Couldn't load display preferences**) or serialized preference save failure (**Couldn't save display preferences**, naming the setting in detail). | Shared close X; a later successful save does not clear it. |
| **Finished-ticket archive notice** (`ticket-archive-notice`) | Startup and coalesced watcher-triggered archive passes that leave `done`/`cancelled` tickets unmoved (**Couldn't archive finished tickets**, one `Workspace · filename — reason` line each). | Next pass with no failures, coordinator stop, or shared close X. |
| **Waiting-for-input alert** (`pending-inputs-banner`) | 3-second poll finds tracked non-missing sessions with pending permissions/forms (**N sessions need your input**); a non-404 check error shows **Can't check which sessions need input** above retained rows. | Next successful pass with no pending input, or shared close X; dismissal lasts until the waiting state, request list, or failure message changes, and an empty pass clears it for a future session. |

- [x] **Shared top alert component and copy cleanup:** Attention alerts use the
  warm ochre fill/border with `caution`; errors use the soft brick-red danger
  fill/border with `circleX`; both keep dark ink at 4.5:1 contrast and a 2px
  semantic border. Each strip has 8/12 padding, a bold title, optional detail
  and rows, and a 24px ghost close X with a 14px `close` icon. Waiting rows use
  static title/muted-context layouts plus an explicit **Open session** button,
  omit request kinds/IDs from the top strip, and keep them in the work-page
  panel. Sources: `theme.go`, `alerts.go`, `main.go`, `pending_inputs.go`,
  `ticket_auto_archive.go`, `change_review_prefs.go`, `alerts_test.go`,
  `pending_inputs_test.go`, and `ticket_auto_archive_test.go`.

## Sidebar collapse controls, modal Enter submission, and progress strip (implemented and validated 2026-12-31)

> The nav-rail toggle and ticket-sidebar collapse control/gutter described in
> this section were superseded on 2027-01-01 by the persistent 280px ticket
> sidebar in Navigation reorganization around the ticket sidebar. Modal Enter
> submission and the progress strip remain current.

The modal Enter submission and progress strip changes are implemented with
focused headless tests and browser/session verification:

- [x] **Sidebar collapse controls:** The main navigation heading strip is a
  flat, borderless clickable `navigation-toggle` button with a chevron
  indicator (`chevronRight` collapsed, `chevronLeft` expanded) on the shared
  rail icon column; the ticket sidebar uses a flat borderless 24×24 chevron
  toggle centered in its warm-grey `torOSSidebar` controls strip and 24px
  collapsed gutter. Neither control paints a raised ghost/bevel shell or
  outset shadow. Sources: `navigation.go`, `main.go`,
  `sidebar_collapse_test.go`, and `ticket_sidebar_highlight_test.go`.
- [x] **Modal Enter submission:** Workflow modals submit on unmodified Enter
  across single-line and multiline inputs through `modalEnterSubmit`; the
  local go-gui multiline input's opt-in `SubmitOnEnter` keeps Shift+Enter
  inserting a newline. Sources: `modal_submit.go`, `create_ticket.go`,
  `batch_tickets.go`, `newwork.go`, `ticket_management.go`,
  `change_review_ui.go`, `third_party/go-gui/gui/view_input.go`,
  `view_input_handlers.go`, and `modal_enter_test.go`.
- [x] **Progress strip:** `ProgressStrip` renders a full-width rectangle
  directly below the modal header with `#454541` fill, `#aaa` ink, and black
  top/bottom borders; Create ticket, Create multiple tickets, and Quick
  Request move all displayed progress information into it. Sources:
  `modal_component.go`, `modal_wizard.go`, `theme.go`, `create_ticket.go`,
  `batch_tickets.go`, `newwork.go`, and `modal_layout_test.go`.

## Navigation reorganization around the ticket sidebar (implemented 2027-01-01, pending validation)

The ticket sidebar became the app-wide primary navigation and the far-left
navigation rail, sidebar collapse/gutter, and standalone Pull requests
destination were removed. Implemented with focused headless tests and `go
build ./...`; unchecked pending user final review and native visual checks.

- [ ] **Persistent ticket sidebar shell:** Remove `app-navigation-rail` and the
  collapse/gutter/manual-toggle state; every page and workbench tab (including
  Change Review) renders the fixed 280px `ticket-sidebar` as the left sibling of
  right-side content. Keep `navigation.expanded` load/save compatibility without
  rendering or affecting geometry. The outer sidebar is an unframed
  `torOSSidebarSeam` with zero padding and 6px seam spacing around framed
  light-grey top and bottom destination panes and the warm-grey mode-selected
  middle pane; terminal shells remain ID-less. Sources: `main.go`, `navigation.go`,
  `change_review_prefs.go`, `sidebar_collapse_test.go`, `work_layout_test.go`,
  and `chrome_layout_test.go`.
- [ ] **Sidebar top Tickets/QRs switcher and Create controls:** The
  Tickets/QRs switcher (`sidebar-mode-control`) sits first at the top and
  switches the middle pane between `ticket-sidebar-tickets` (default Tickets)
  and `quick-requests-rail` (QRs); it uses the shared segmented control styling
  with an explicit `torOSPage` track background (28px height
  `AppSegmentedControlHeight`, 1px `torOSControlBorder`, 2px radius, white
  raised selected segment, flat transparent inactive segments with
  light-control hover/press, transparent plain-text badge with caller-provided
  accessible label). There is no **All Tickets** button; the Tickets-mode top
  pane shows only the switcher, divider, and Create. In QRs mode the
  full-width default destination button **All Quick Requests**
  (`sidebar-all-quick-requests`) sits directly below the **Create…** popover
  trigger in the Create block; it opens the full Quick Requests destination. A
  full-width
  `torOSSidebarRowLine` divider separates the switcher block from the
  full-width labeled **Create…** popover trigger
  (`global-create-menu-toggle`), which opens below (`PlacementBottomStart`) with
  a downward chevron and existing entries. The top pane height legitimately
  differs by mode while bottom destinations stay anchored and the middle list
  fills remaining height. The QRs segment shows a numeric `sidebar-qr-badge`
  only when visible non-promoted, non-dismissed requests from the last 24 hours
  exist. Sources: `newwork.go`, `quick_requests.go`, `navigation.go`,
  `widgets/toros_controls.go`, `navigation_test.go`, and
  `sidebar_navigation_reorg_test.go`.
- [ ] **Sidebar Quick Requests list:** Visible non-promoted requests from the
  last 7 days or pinned are ordered CreatedAt descending then TaskID descending,
  grouped with shared `groupQuickRequests` / `quickRequestGroupLabels` headings
  and `appListDivider` boundaries, with pinned older entries under Older. Rows
  keep `quick-request-recent-<TaskID>` and active highlighting;
  `sidebar-all-quick-requests` sits below Create in QRs mode; ticket work, the
  Tickets destination, and Workspace ticket browsers set Tickets mode and Quick
  Request navigation sets QRs mode. Sources: `quick_requests.go`,
  `navigation.go`, `sidebar.go`, `navigation_test.go`, and
  `sidebar_navigation_reorg_test.go`.
- [ ] **Sidebar bottom destinations and Workspaces Pull requests tab:** Pin
  default-variant destination buttons in two rows: full-width Workspaces above
  one compact row of Ports, Repos, and the icon-only Settings gear
  (`nav-workspaces`, `nav-ports`, `nav-repositories`, `nav-settings`) with
  destination metadata, compact labels, and active states (Workspaces active
  for both Workspaces/PR tabs; Ports/Repos/Settings for unified Settings
  sections). Buttons use the standard raised white default variant with
  `torOSControlHover` / `torOSActive` hover/press; selected keeps the default
  face with dark bold ink and a 2px dark `torOSSelectionBorder`. The Settings
  destination is a 26×26 icon-only square sized to its centered black
  (`torOSSidebarInk`) gear with no visible text and accessible label
  `Settings`. Move
  Pull Requests under a top Workspaces tab strip using the shared warm-grey
  `workbenchStrip` / `workbenchTab` design (`workspaces-tab-workspaces`,
  `workspaces-tab-pull-requests`) retaining PR browser/review state across tab
  switches, with `Workspaces / Pull requests` and `Workspaces / Pull requests /
  Pull request review` breadcrumbs and review Back returning to the PR list.
  Remove the standalone PR destination/sidebar entry and update navigator
  geometry to subtract the persistent sidebar. Sources: `navigation.go`,
  `workspaces_page.go`, `pull_requests.go`, `pull_request_tools.go`,
  `change_review_prefs.go`, `navigation_test.go`, `second_sidebar_test.go`,
  and `pull_request_review_ui_test.go`.

## Sidebar and heading final visual feedback (implemented 2027-01-01, pending validation)

Final visual/layout review of the ticket sidebar reorganization requested these
changes. They are implemented in the ticket worktree with focused headless
tests and remain unchecked pending user final review and native visual checks.

- [ ] **Shared Tickets/QRs segmented control styling:** The sidebar switcher
  (`sidebar-mode-control`) uses the shared `appSegmentedControl` styling instead
  of a sidebar-specific two-tone treatment: a 28px `torOSPage` track with a 1px
  `torOSControlBorder`, 2px radius, white raised selected segment, flat
  transparent inactive segments with `torOSControlHover` / `torOSActive`
  hover/press, and a caller-provided badge accessible label. Add
  `AppSegmentedControlConfig.Background` (zero defaults to `TorOSPage`), export
  `AppSegmentedControlHeight = 28`, and use `FillFixed` in `Fill` mode so the
  1px border keeps the outer track exactly 28px high. Sources:
  `widgets/toros_controls.go`, `quick_requests.go`, `widgets_aliases.go`,
  `toros_controls_test.go`, `navigation_test.go`.
- [ ] **Consistent light-grey page heading bar:** Every page heading sits in a
  consistent 28px light-grey `torOSPage` masthead bar aligned with the sidebar
  switcher (in an 1100×720 view: bar x=291 y=11 w=798 h=28, 2px radius, no
  border, no shell IDs; heading content around x=296 and vertically centered).
  Keep `PageHeadingFrameTopInset`/`PageHeadingFrameHorizontalInset` at 8 and
  `PageMastheadHorizontalInset` at 5, and make `PageHeadingFrame` borderless so
  default 1px borders do not shift the bar. Keep breadcrumb styling, IDs,
  accents, and every heading including the Workspaces title **Workspaces** and
  **Workspaces / Pull requests**. Sources: `widgets/page_layout.go`,
  `chrome_layout_test.go`, `work_layout_test.go`, `navigation_test.go`.
- [ ] **Default bottom destinations, light-grey sidebar panes, and icon-only Settings:** Bottom
  destinations (`nav-workspaces`, `nav-ports`, `nav-repositories`,
  `nav-settings`) use the standard raised white default button variant with
  `torOSControlHover` / `torOSActive` hover/press; selected keeps the default
  face with dark bold ink and a 2px dark `torOSSelectionBorder`. Ticket sidebar
  top and bottom destination panes use the former navigation sidebar's
  light-grey `torOSPage` background while the middle list stays warm-grey
  `torOSSidebar`. The Settings destination (`DestinationSettings.CompactLabel`
  empty) is a 26×26 square sized to its centered black (`torOSSidebarInk`) gear
  icon, with no visible `Settings` label and accessible label `Settings`.
  Sources: `navigation.go`, `main.go`, `widgets/destinations.go`,
  `chrome_layout_test.go`, `settings_test.go`.
- [ ] **Remove All Tickets and order QRs destination:** Remove the
  `sidebar-all-tickets` button, `sidebarAllTicketsButton`, and
  `recentTicketsDestinationShown`; Tickets mode's top pane holds only the
  switcher, divider, and Create. In QRs mode the **All Quick Requests** button
  sits directly below the Create trigger; top pane height legitimately differs
  by mode while bottom
  destinations stay anchored and the middle list fills remaining height. Keep
  All Quick Requests selected behavior. Sources: `main.go`, `navigation.go`,
  `quick_requests.go`, `navigation_test.go`,
  `sidebar_navigation_reorg_test.go`.
