# Select a Workspace and read a ticket

## Context and entry

In the Go preview, the persistent 280px Ticket Sidebar is the app-wide primary
navigation. Its **Workspaces** destination button opens the Workspaces page
(whose workbench-style top tab strip switches between Workspaces and Pull
requests); selecting a Workspace name opens its Tickets view. Selecting a
Workspace is distinct from clicking a ticket shortcut, which starts work. The
sidebar's Tickets / QRs control switches only its middle list between recent
tickets and Quick Requests; there is no **All Tickets** button, and QRs mode
shows **All Quick Requests** directly below the Create trigger. There is no
navigation rail or Recent/Workspaces sidebar tab bar. See
`app/src/views/workspace/navigation/WorkspaceNavigation.tsx` and
`app/src/main.ts` (`selectWorkspace`) for the original Tauri behavior.

## Journey

The selected Workspace's active tickets appear beside a reader. Select a ticket
to read it; selection does not start an OpenCode session. Before selection, the
reader asks the user to select a ticket. Selecting another Workspace changes
the owner and clears the previous selection. Tickets come from that Workspace's
external Markdown directory; Workspace identity comes from the management
store. Empty or unavailable data must not show another Workspace's ticket.

The full Tickets view also has archive, sort, refresh, creation, management and
Work/Resume actions. They are separate follow-up abilities; a read-only first
slice must not present nonfunctional controls as working features. See
`app/src/views/workspace/tickets/WorkspaceTicketViewer.tsx`,
`WorkspaceTicketContent.tsx`, and `docs/application-workflows.md`.

The Go screen now implements the following ticket-sidebar and ticket-view
abilities in the preview candidate, pending user usability review and focused
automated tests:

- **Ticket Sidebar:** the persistent 280px sidebar is present on every page and
  workbench tab. Its top pane holds the Tickets / QRs two-state control using
  the shared segmented control styling (a 28px `torOSPage` track with a 1px
  border, 2px radius, white raised selected segment, and flat transparent
  inactive segments), a full-width divider, and the full-width labeled
  **Create…** trigger below it (popover opens below with the existing entries).
  There is no **All Tickets** button; Tickets mode's top pane shows only the
  switcher, divider, and Create. In QRs mode the full-width default destination
  button **All Quick Requests** sits directly below the Create trigger, so the
  top pane grows taller while
  the middle list fills the remaining height and the bottom destinations stay
  anchored. It then shows one mode-selected middle list and pinned bottom
  destinations in two rows: **Workspaces** above a compact **Ports**, **Repos**,
  **Settings** gear row (the Settings destination is an icon-only 26×26 square
  sized to its centered black `torOSSidebarInk` gear, with accessible label
  `Settings` and no visible text). The outer `torOSSidebarSeam` column adds no padding and
  holds framed light-grey (`#DDDDDD`) top and bottom destination panes around
  the warm-grey (`#C2C2BC`) middle list pane with 6px seam spacing. Bottom
  destinations use the standard default raised white button variant with a
  2px dark border and bold dark ink when selected and standard hover/press when
  unselected. Tickets mode lists session-backed active tickets globally by
  modification time, grouped only by consecutive display label. Quick Requests
  mode reuses the main page's **Last 48 hours**, **Last 7 days**, and **Older**
  groups and dividers for visible non-promoted, non-dismissed requests from the
  last 7 days or pinned, newest first, with **All Quick Requests** opening the
  full page and a numeric 24-hour badge on the QRs control (omitted at zero).
  The **Quick Requests** and **Tickets** section headings are visually hidden
  screen-reader headings. Group labels are non-clickable bold muted dark-ink
  headings; rows have no per-ticket chevron arrows or tree connectors, have
  extra internal left padding, use dark ink and fill-only neutral grey selection
  with no border when selected, and use a full-width 2px darker
  `torOSSidebarRowLine` bottom rule between adjacent tickets. Clicking a ticket
  enters Work/resume for its owning Workspace. The sidebar remains 280px on
  every workbench tab, including Change Review, with no collapse toggle,
  gutter, or static Active Sessions strip. Quick
  Request pages, standalone session pages, and browser tool terminals without a
  ticket identity keep the sidebar visible.
- **Workspaces destination:** the top-level page titled **Workspaces** offers
  **New workspace** and Refresh, keeps shared project-label groups, and shows
  each active Workspace with its outstanding-ticket count badge and independent
  disclosure of its session-backed draft, in-progress and blocked tickets
  sorted by modification time; ticket rows use partial bottom separators and
  blocked/session indicator icons instead of ticket status text. Clicking a
  Workspace opens its Tickets view.
- **Ticket view:** active and archived lists form a compact table with fixed
  status-badge and session-indicator columns so titles align; each row keeps
  Work/Resume inline and puts Change label and eligible Cancel or Restore
  actions in a hamburger menu, with active-session cancellation explained in
  the menu. The split between
  list and reader is resizable and retains its ratio. Model selection lives in
  **Settings > Models** for both the default session model and the separate
  proposal model; the Workspace ticket header no longer carries a model
  selector. Selected Workspace ticket rows use the neutral
  `#CCCCC6` selection fill without a selected border or focus perimeter, even
  after clicking the row. Work/Resume binds the exact session with
  instruction preparation and opens a session workbench showing history
  without a follow-up prompt. Cancel and Restore lifecycle actions preserve
  Markdown bytes and archived conversations; Restore closes an open workbench
  for that ticket so its resumed session cannot remain attached to the restored
  draft, and closing a session tab succeeds when its binding was already
  cleared. The reader shows a status-badge
  header and stacked key/value metadata whose text is selectable and copies
  cleanly (long session IDs and paths wrap at the full reader width without
  invisible break characters). The Create ticket wizard requests a scoped
  OpenCode proposal, reviews/edits title and Markdown with a read-only status
  badge, saves an exclusive draft, and can optionally start work with
  recoverable session binding. It uses the shared application modal frame:
  compact padding, a shared numbered step indicator, a full-width dark
  progress strip directly below the header (`#454541` fill, `#aaa` ink, black
  top and bottom borders) showing all progress information with short
  summaries, a segmented prompt choice when applicable, pinned
  step/status/Workspace context above the scrollable form, a pinned start-work
  switch above a fixed footer that stays visible on errors with quiet
  Cancel/Close on the left and wizard Back + primary action on the right.
  Pressing Enter submits workflow modals and Shift+Enter inserts a newline in
  multiline fields. Multiline inputs auto-grow with wrapped content from
  compact minimums to explicit caps before scrolling internally. Activity
  stacks show at most four rows;
  retriggered entries move to the end, skill/guidance reads group under
  **Preparing ticket**, and a failure replaces the stack in the same slot so
  the dialog remains closable.

The Go app recursively watches the `workspace-tickets` directory for Markdown
file changes (create, write, remove, rename) and adds watches for newly created
subdirectories. After coalescing bursts like Tauri's watcher, it refreshes the
selected Workspace's active or archived browser list while preserving selection
when the ticket remains in scope, clears selection when a ticket is archived,
restored, or removed, and reloads Workspace outstanding-ticket counts and
session-backed sidebar/Workspaces content. The Tickets browser lists every
active Markdown ticket, including sessionless drafts; the sidebar and Workspaces
disclosures intentionally remain session-backed.

Ticket sidebar and active ticket browser session indicators come from live
OpenCode reconciliation in runtime UI state, keyed by the ticket's exact
`work_session_id`. A 3-second poll snapshots active sessions and classifies each
ticket session from active membership, outcome, pending permissions/forms,
history presence, and durable events using the existing application-status
rules. Starting, running, and retrying sessions show no icon;
`waiting_for_input` shows the question bubble; `idle` and `ready_for_review`
show pause; and `failed`, `reconnecting`, or `unknown` show caution. Stale
`opencode-status` frontmatter written earlier by Tauri is not runtime evidence,
and the Go app does not write runtime status back to ticket Markdown. The same
live status controls active-session Cancel availability. Restarting an OpenCode
session clears its visible warning immediately and keeps the old failure
evidence suppressed until OpenCode reports new session activity.

The full Tauri Tickets view still has broader Workspace management, Tools,
Docs, Change Review, interactive terminal, batch ticket creation, and other
actions not yet implemented in Go. Archive tickets still
display their archive date with file-modification fallback; Go reads without
performing Tauri's metadata backfill.

The Go screen uses the persistent **Ticket Sidebar** as its primary navigation
with no far-left navigation rail. Sidebar destinations and Create show no hover
tooltips. **Create…** sits at the top with the existing popover entries opening
below it. The sidebar bottom links Workspaces, Ports, Repositories, and the
icon-only 26×26 Settings gear sized to its centered black gear (accessible
label `Settings`), with Ports and
Repositories open as unified Settings sections with the Settings sidebar and
section selected. The Workspaces page has a top
Workspaces / Pull requests tab control; Pull requests reuses the PR browser,
filters, paging, and review, with breadcrumbs `Workspaces / Pull requests` and
`Workspaces / Pull requests / Pull request review` and Back returning to the PR
list. The Tickets view title is **Tickets** in a consistent light-grey 28px
heading bar (2px radius, no border) aligned with the sidebar switcher, placed
in the right content column beside the persistent sidebar using the shared
page-heading frame as other destinations (with a **Browse Workspaces** action
before a Workspace is selected). Top-level
destination pages use consistent single-level destination breadcrumbs
(**Tickets**, **Quick Requests**, **Workspaces**), while nested views add
ancestors: unified Settings sections read `Settings / Models`,
`Settings / Ports`, or `Settings / Repositories`; Pull Requests uses
`Workspaces / Pull requests`; a selected Workspace's browser reads
`Workspaces / <name> / Tickets` with **Workspaces** clickable back to the
Workspaces page. Ticket
actions sit in each list row; the header row holds Create ticket and Tools,
while the list toolbar right-aligns the icon-only Refresh button
and the sorted sort selection beside a neutral Active/Archived segmented switch
(Active first, Archived second) with a white selected button value and ghost
inactive value. Settings > Models and Quick Request **Session model** selectors
share a searchable 360px dropdown with flat provider-company headings
(`OpenAI`, `OpenCode`, `OpenRouter · <Company>`), alphabetical models within
each key, and a 600px wide, up-to-550px tall wrapped menu pane for long model
names; opening focuses the filter so typing works immediately, Up/Down move
the highlighted option through the filtered list and Enter selects it; a
truncated trigger shows its full value in a tooltip only when it is actually
truncated. Shared icon-only buttons and compact
labeled/icon actions live in `buttons.go`; fixed-size icon buttons center a
glyph inside a stable square hit target, while labeled icon actions size to
their content so icons never clip, and SVG icons use dark label ink for non-default
variants and labeled buttons (only icon-only default buttons keep the quieter
opacity), while menu-list icons stay black. At narrow widths (below 1000px) the
browser stacks its list above the reader instead of clipping row actions, and
its header keeps Tools right-aligned. Selecting a ticket in the browser shows its reader. Starting or
resuming work replaces the ticket browser with a dedicated ticket work page; its
breadcrumb reads `Workspaces / <name> / Tickets / <ticket title>`, and selecting
the Workspaces crumb opens the Workspaces page while the Workspace name or
**Tickets** returns to that Workspace's ticket browser with the ticket still
selected and the session preserved. On the work page the ticket sidebar stays
280px on every tab, including Change Review, with no collapse toggle, gutter,
or static Active Sessions strip; the heading stays outside loading and
error states,
combines an icon-only New session control and sidebar-like underline tabs
(Ticket, OpenCode, tool terminals, Docs) with Tools in one toolbar row, shows a
single large terminal-shaped skeleton while opening, offers Retry after a
startup failure, keeps recoverable errors visible without routine status text
above the OpenCode terminal, and resumes sessions from OpenCode's session
location while new sessions, Tools, and Docs target the ticket worktree. The
Ticket tab holds the ticket document and is no longer duplicated in Docs;
entering the Ticket tab or opening Tools reloads its canonical Markdown in the
current active or archived scope while keeping already-loaded content visible,
updating title, status, metadata, done/cancelled state, and the git-verified
worktree directory used by Tools and Docs. Tools handoffs and discovered
commands target the refreshed worktree, while an unavailable or invalid
recorded worktree keeps the current safe directory.
Active-session rows keep their row action labeled **Cancel** and disabled.
The Create ticket actions stay visible in active and archived scope. Ticket
reader content is capped at 900px wide for a readable measure. Static text in
readers, lists, and metadata is selectable; labels inside clickable controls remain non-selectable
under the pinned go-gui widgets.

## Refresh workbench ticket and Tools target

**Context and entry.** A ticket workbench can stay open while its canonical
Markdown is edited externally, including new `worktree_path` and
`worktree_branch` metadata. The user can move to the **Ticket** tab or open
**Tools** to bring the workbench back in line with disk.

**Outcome.** Entering the Ticket tab or opening the workbench Tools menu
reloads the canonical Markdown from active or archived storage, including a
ticket moved between scopes outside the app, keeping already-loaded content
visible while refreshing and ignoring stale results by generation. Fresh title,
status, body, metadata, and done/cancelled state update the workbench and Ticket
tab without rewriting the ticket file. Fresh recorded
worktree metadata is git-verified through the Workspace repository binding and
`ResolveTicketDirectory` so Tools handoffs and discovered commands target it;
no recorded worktree resolves to the Workspace checkout, and an unavailable or
invalid worktree keeps the current safe directory. Tools discovery uses the
directory-keyed cache and updates when refresh completes; an already-loaded
Docs tab reloads for the new directory. Reload failures leave the Tools menu
usable and preserve existing content.

**Evidence.** Headless UI tests with isolated fixtures cover Ticket tab reload
in active and archived scope and across scope moves, worktree metadata and
content updates, done/cancelled state, loaded Docs reloading for a changed
worktree, Tools menu discovery switching to a new worktree, missing ticket file
failures, and stale reload generation checks.

## Resume a ticket with a recorded session

**Context and entry.** A `done` or `cancelled` ticket with a recorded
`work_session_id` may still own its OpenCode conversation. The **Resume**
action on an active or archived ticket row opens that conversation without
starting new work.

**Outcome.** Any ticket with a recorded `work_session_id` exposes **Resume** in
active and archived scopes, including done and cancelled tickets. Done and
cancelled tickets without a session expose no Work/Resume action. Resume
reattaches the exact recorded session without a prompt or replacement. A
missing OpenCode session (HTTP 404) reports that the recorded session is
unavailable and creates nothing. Archived scope is carried through the work
page so the Ticket tab and Retry read `archived/`, New session is hidden and
guarded against done and cancelled tickets, and closing the resumed tab keeps
the recorded binding.

**Transitions.** Resuming an active work ticket still creates a replacement
when its recorded session is missing, but the source is rechecked before and
after creation and binding replacement conflicts discard the new session; a
concurrent status change to `done` or `cancelled` or a changed bound
session/worktree does not get bound. Reopening the same ticket in work reuses
its live session even if a stale caller carries the other storage scope,
preferring the still-existing resolved scope and reloading the ticket
(including done/cancelled state). Closing an archived non-terminal ticket's tab
clears its binding from `archived/`.

**Evidence.** Isolated fake-OpenCode workflow tests cover active and archived
done and cancelled resume, missing binding and missing OpenCode session without
replacement, force-new rejection, non-done replacement, and concurrent
status-change cleanup during both session creation and ticket binding.
Headless UI tests cover active/archived row eligibility, archived Ticket tab
and Retry, done and cancelled tab-close preservation, archived non-terminal
tab-close binding cleanup, hidden/guarded New session, same-ticket scope/status
reuse, open-workbench reconciliation after auto-archive, and reconciliation
surviving an in-flight Work open.

## Automatically archive finished tickets

**Context and entry.** Active regular Workspace directories can contain
`done` or `cancelled` Markdown left behind after work finishes. The app starts
a background archiving pass after launch and triggers a coalesced pass when the
existing recursive ticket watcher reports changes.

**Outcome.** Direct `.md` files whose front matter status is exactly `done` or
`cancelled` move to that Workspace's `archived/` directory with a quoted UTC
millisecond `archived_at` added or updated. Status, `work_session_id`,
`completed_at`, body, unrelated bytes, and CRLF line endings are preserved;
bindings are not cleared. Draft, in-progress, blocked, malformed, unknown,
already archived, directory, symlink, non-Markdown, inactive Workspace, and
Quick Requests entries stay untouched. Destination collisions and concurrent
source edits leave the source in place without blocking other moves.

**Transitions.** Moves are collision-safe and concurrent-edit-safe. After
moves the coordinator refreshes the selected active/archived ticket list,
Workspace counts, and recent/sidebar data, and reconciles a ticket open in the
work page to archived/terminal state without closing its session or terminal.
A pass in flight coalesces later triggers into one follow-up pass; stopping the
app cancels passes and ignores stale results. Per-file failures appear in a
dismissible error alert titled **Couldn't archive finished tickets**, with one
`Workspace · filename — reason` line per failure (known collision and
concurrent-edit errors become short human reasons; other errors keep their
detail) while failed sources remain in place.

**Evidence.** Isolated `internal/ticketfiles` tests cover done/cancelled byte
and CRLF preservation, `archived_at` formatting, non-terminal and malformed
skips, collision failures, safe-move concurrent-edit rejection, and
canceled-context no-op. Headless coordinator tests cover startup and
watcher-triggered moves, Workspace slug filtering, trigger coalescing,
dismissible failure notices, stop/stale result handling, closed-stop no-op,
open-workbench reconciliation, and list, count, and recent refreshes.

## Verification

Isolated fixture checks cover frontmatter byte and CRLF preservation, legacy
session-list cleanup, cancel/restore eligibility, session-idle rejection,
destination collisions, exclusive draft naming, label validation, recent-ticket
selection, proposal JSON validation, and idle-check classification. Focused
headless tests also cover the persistent 280px sidebar on every destination and
workbench tab with no removed rail, gutter, toggle, or collapse state; full-width
Create trigger and below-trigger entries; Tickets/QRs mode switching and
screen-reader-only headings; QR eligibility, ordering, 24-hour badge, group
headings/dividers, **All Quick Requests** navigation below Create, absence of
any **All Tickets** button, mode-dependent top pane height with anchored bottom
destinations, and active row highlighting; two-row bottom destination layout
with default-variant raised buttons, selected 2px border, and icon-only Settings gear;
shared workbench-style Workspaces/Pull requests tabs,
state retention, breadcrumbs, and review Back; navigator geometry subtracting
the persistent sidebar; Workspaces toolbar tooltips and no sidebar tooltips;
ticket-sidebar partial bottom separators, extra row left padding, and group
spacing; a consistent light-grey 28px destination heading bar aligned with the
sidebar switcher in the right content column beside the sidebar; single-level
top-level destination breadcrumbs and
nested Settings/Workspace/Pull Requests breadcrumb navigation; shared top action
bar alignment across Workspaces tabs, Quick Requests, and Tickets and separately
across unified Settings Ports/Repositories; ticket-sidebar panel edges and
content inset matching the shared Pull Requests and Workspaces pane padding;
Tools menu section headings and indented blue/ochre/green play-icon script
groups; Quick Request destination and sidebar entry behavior; and button icon
tinting.
Ticket-watcher tests exercise external archive/restore moves, sessionless draft
creation, archived-scope edits, and Workspace-count/sidebar refreshes against
real temporary directories. Native visual and interaction validation of the
running preview remains pending.
