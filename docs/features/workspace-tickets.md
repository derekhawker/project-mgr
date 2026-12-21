# Select a Workspace and read a ticket

## Context and entry

In the existing app, the persistent Ticket Sidebar has **Recent** and
**Workspaces** tabs. Choose **Workspaces**, then select a Workspace name to open
its Tickets view. Selecting a Workspace is distinct from clicking a ticket
shortcut, which starts work. See `app/src/views/workspace/navigation/WorkspaceNavigation.tsx`
and `app/src/main.ts` (`selectWorkspace`).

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

- **Ticket Sidebar:** Workspaces show active draft, in-progress and blocked
  counts as compact badges without changing selection. Recent lists
  session-backed active tickets globally by modification time, grouped only by
  consecutive display label, so a label can appear in several groups when
  other tickets fall between its rows. The Workspaces tab keeps shared
  project-label groups and each Workspace's disclosure with its session-backed
  draft, in-progress and blocked tickets sorted by modification time; ticket
  rows show selection arrows and blocked/session indicator icons instead of
  ticket status text. Clicking a ticket enters Work/resume for its owning
  Workspace.
- **Ticket view:** active and archived lists form a compact table with fixed
  status-badge and session-indicator columns so titles align; each row has its
  own Work/Resume, Cancel or Restore action on the same line. The split between
  list and reader is resizable and retains its ratio. An app-wide OpenCode
  default model selector from the enabled catalog uses a filterable combobox
  when the list exceeds seven items. Work/Resume binds the exact session with
  instruction preparation and opens a session workbench showing history
  without a follow-up prompt. Cancel and Restore lifecycle actions preserve
  Markdown bytes and archived conversations. The reader shows a status-badge
  header and stacked key/value metadata whose text is selectable and copies
  cleanly (long session IDs and paths wrap at the full reader width without
  invisible break characters). The Create ticket wizard requests a scoped
  OpenCode proposal, reviews/edits title and Markdown with a read-only status
  badge, saves an exclusive draft, and can optionally start work with
  recoverable session binding. It uses the shared application modal frame:
  compact padding, a shared circular step indicator, a progress panel directly
  below the heading with short summaries, a segmented prompt choice when
  applicable, a scrollable body with the start-work switch, and a fixed footer
  that stays visible on errors with quiet Cancel/Close on the left and wizard
  Back + primary action on the right. Activity stacks show at most four rows;
  retriggered entries move to the end, skill/guidance reads group under
  **Preparing ticket**, and a failure replaces the stack in the same slot so
  the dialog remains closable.

The full Tauri Tickets view still has broader Workspace management, Tools,
Docs, Change Review, interactive terminal, batch ticket creation, and other
actions not yet implemented in Go. Archive tickets still
display their archive date with file-modification fallback; Go reads without
performing Tauri's metadata backfill.

The Go screen uses a breadcrumb for its Workspace / name / Tickets heading and
underline-style tabs for Recent and Workspaces. Ticket actions sit in each list
row, matching the current application layout; the header row holds Create ticket
and the default model control, while the list toolbar right-aligns the
icon-only Refresh button and the sorted sort selection beside an Active/Archived
button-style scope switch (Active first, Archived second).
Shared icon-only buttons and compact labeled/icon actions live in
`buttons.go`; fixed-size icon buttons center a glyph inside a stable square hit
target, while labeled icon actions size to their content so icons never clip.
At narrow widths (below 1000px) the browser stacks its list above the reader
instead of clipping row actions, and its header wraps long model errors onto a
separate line while keeping Tools right-aligned. Selecting a ticket in the
browser shows its reader. Starting or resuming work replaces the ticket browser
with a dedicated ticket work page; its breadcrumb reads `Workspace / <name> /
Tickets / <ticket title>`, and selecting the Workspace name returns to that
Workspace's ticket browser with the ticket still selected and the session
preserved. The work page keeps its heading outside loading and error states,
combines an icon-only New session control and sidebar-like underline tabs
(Ticket, OpenCode, tool terminals, Docs) with Tools in one toolbar row, shows a
single large terminal-shaped skeleton while opening, offers Retry after a
startup failure, keeps recoverable errors visible without routine status text
above the OpenCode terminal, and resumes sessions from OpenCode's session
location while new sessions, Tools, and Docs target the ticket worktree. The
Ticket tab holds the ticket document and is no longer duplicated in Docs.
Active-session rows keep their row action labeled **Cancel** and disabled.
The Create ticket actions stay visible in active and archived scope. Ticket
reader content is capped at 900px wide for a readable measure. Static text in
readers, lists, and metadata is selectable; labels inside clickable controls remain non-selectable
under the pinned go-gui widgets.

## Verification

Isolated fixture checks cover frontmatter byte and CRLF preservation, legacy
session-list cleanup, cancel/restore eligibility, session-idle rejection,
destination collisions, exclusive draft naming, label validation, recent-ticket
selection, proposal JSON validation, and idle-check classification. Native
visual and interaction validation of the running preview remains pending.
