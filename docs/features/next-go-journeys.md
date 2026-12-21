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
  `Workspace / <name> / Tickets / <ticket title>`, and selecting the Workspace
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
  share a circular step indicator with a filled active step, a distinct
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
  wizard uses the shared circular stepper, top progress panel, and footer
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
navigation, single-line adaptive file headers, Viewed progress (viewed files
hide their diff body), next-unviewed, default hiding for changes over 500
changed lines with **Show diff**, and per-file on-demand full context, supports
explicit refresh and copy/open path actions, and searches across all layers.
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
navigator indentation, and bounded layout work for a 5,000-line virtualized
diff. Validation still pending: user usability review in the Go preview,
native visual checks, and interactive discovery against OpenCode. The remaining
limit is that ticket-work creation still requires one verified repository per
Workspace.

Keep the review surfaces aligned with the future separate pull-request feature
by matching pull requests to locally fetched remote branches. Do not design or
implement that pull-request feature now.

Further known abilities already in the feature log but not in this batch:
ticket label editing, Workspace rename/delete, repository soft-delete, Pull
Requests, and Ports.

## Next ten feature batch (implemented 2026-12-21, pending validation)

The ten abilities below are implemented in the Go preview candidate with
permanent focused backend/headless tests in `project-manager-go/`
(`ticket_management_test.go`, `repositories_clone_test.go`, `ports_test.go`,
`workflow_warning_test.go`, `pull_requests_test.go`, and
`pending_inputs_test.go`). They remain unchecked pending user usability review,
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
- [ ] **Ticket worktree warning and acknowledgement:** When a recorded ticket
  worktree or retained session worktree cannot be verified, Work/Resume shows
  **Ticket worktree could not be verified** with the message and Cancel /
  Continue instead of only a hard error. Continue re-runs the work flow with
  acknowledgement, retaining the session/fallback repository directory without
  overwriting ticket worktree metadata. Sources:
  `app/src/components/TicketWorkWarningModal.tsx`,
  `workspace_tickets.rs::work_with_acknowledgement`.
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
  branches or the working tree, classifies files with Workspace Change Review
  rules/overrides, and opens a standalone read-only diff presentation. Back
  restores the PR list selection/place; changed heads are rejected until
  refreshed. Sources: `app/src/views/pull-requests/PullRequestsDestination.tsx`,
  `pull_request_worktree.rs`, `change_review.rs::review_pull_request`.
- [ ] **Pending input attention:** Poll all tracked non-missing OpenCode
  sessions for pending permissions/forms, show an app notice/banner listing
  sessions requiring input, and show current session pending details on the
  work page; a failed global check shows an unavailable notice without clearing
  the page. Clicking a tracked Quick Request item opens its terminal and a Work
  ticket item resumes it. Source: `app/src/views/workspace/sessions/
  PendingInputList.tsx`, `createWorkspaceSessions.ts`,
  `app/src-tauri/src/lib.rs::opencode_pending_inputs_all`.
