# Select a Workspace and read a ticket

## Context and entry

In the existing app, the persistent Ticket Sidebar has **Recent** and
**Workspaces** tabs. Choose **Workspaces**, then select a Workspace name to open
its Tickets view. Selecting a Workspace is distinct from clicking a ticket
shortcut, which starts work. See `app/src/views/workspace/navigation/WorkspaceNavigation.tsx`
and `app/src/main.ts` (`selectWorkspace`). The Go preview now follows the later
UI feedback instead: Workspaces is a top-level destination reached from the
far-left navigation menu, and the Ticket Sidebar shows recent tickets in a
separate Tickets panel (with a screen-reader-only **Tickets** heading) without
a Recent/Workspaces tab bar.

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

- **Ticket Sidebar:** the Quick Requests recent rail shows generated short
  titles with no button linking to the full Quick Requests page. A small gap
  and a separate Tickets panel separate it from recent tickets, which list
  session-backed active tickets globally by modification time, grouped only by
  consecutive display label, so a label can appear in several groups when other
  tickets fall between its rows. The page-grey outer sidebar column adds no
  padding of its own; both stacked panels span the full 280px sidebar width and
  use the shared 8px pane padding, matching the panel edges and content inset
  of Pull Requests and Workspaces. The **Quick Requests** and **Tickets**
  section headings are visually hidden screen-reader headings. Group labels are
  non-clickable bold muted headings with space before their tickets; rows have
  no per-ticket chevron arrows or tree connectors, have extra internal left
  padding, and instead use a low-opacity partial-width bottom rule between
  adjacent tickets. There is no Recent/Workspaces tab bar. Clicking a ticket
  enters Work/resume for its owning Workspace; the ticket sidebar auto-collapses
  to a 24px gutter with an expand/collapse button only on the Change Review
  subpage, while every other workbench tab auto-expands the full sidebar.
  Manual toggles reset on tab switches, and going back to the ticket browser
  restores the sidebar in full. Quick Request pages, standalone session pages,
  and browser tool terminals without a ticket identity keep the sidebar visible.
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
  compact padding, a shared numbered step indicator, a progress panel directly
  below the heading with short summaries, a segmented prompt choice when
  applicable, pinned step/status/Workspace context above the scrollable form,
  a pinned start-work switch above a fixed footer that stays visible on errors
  with quiet Cancel/Close on the left and wizard Back + primary action on the
  right. Multiline inputs auto-grow with wrapped content from compact minimums
  to explicit caps before scrolling internally. Activity stacks show at most four rows;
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

The Go screen uses a far-left **navigation rail** that defaults to short text
labels and remembers its expansion to icons with full labels. Rail
destinations and Create show no hover tooltips, expanded icons stay on a fixed
left column, and Create keeps a full-width `+` trigger when collapsed. The top-level destinations are Tickets,
Quick requests, Workspaces, Pull requests, Ports, and Repositories, with the
**Create…** menu at the bottom of the rail. The Tickets view title is
**Tickets** with a small destination-accent vertical bar and standard dark
title text on the flat page grey, placed above both the
ticket sidebar and right-side content using the same shared page-heading frame
as other destinations (with a **Browse Workspaces** action before a
Workspace is selected). Top-level destination pages use consistent single-level
destination breadcrumbs (**Tickets**, **Quick Requests**, **Workspaces**,
**Pull requests**, **Ports**, **Repositories**), while nested views add
ancestors: a selected Workspace's browser reads
`Workspaces / <name> / Tickets` with **Workspaces** clickable back to the
Workspaces page. Ticket
actions sit in each list row; the header row holds Create ticket and the default
model control, while the list toolbar right-aligns the icon-only Refresh button
and the sorted sort selection beside an Active/Archived button-style scope
switch (Active first, Archived second). Shared icon-only buttons and compact
labeled/icon actions live in `buttons.go`; fixed-size icon buttons center a
glyph inside a stable square hit target, while labeled icon actions size to
their content so icons never clip, and SVG icons are tinted from their button
variant's label hue at a quieter opacity. At narrow widths (below 1000px) the
browser stacks its list above the reader instead of clipping row actions, and
its header wraps long model errors onto a separate line while keeping Tools
right-aligned. Selecting a ticket in the browser shows its reader. Starting or
resuming work replaces the ticket browser with a dedicated ticket work page; its
breadcrumb reads `Workspaces / <name> / Tickets / <ticket title>`, and selecting
the Workspaces crumb opens the Workspaces page while the Workspace name or
**Tickets** returns to that Workspace's ticket browser with the ticket still
selected and the session preserved. On the work page the ticket sidebar
auto-collapses to a 24px expandable gutter only on Change Review and auto-expands
on Ticket, OpenCode, tool terminal, and Docs tabs; the heading stays outside
loading and error states,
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
selection, proposal JSON validation, and idle-check classification. Focused
headless tests also cover the short-label default and remembered expansion of
the navigation rail, stable expanded icon alignment, Workspaces toolbar
tooltips and no navigation-rail tooltips, the sidebar gap between the Quick
Requests and Tickets panels, screen-reader-only sidebar headings, ticket-sidebar
partial bottom separators, extra row left padding, and group spacing, a flat
page-grey destination heading with an accent vertical bar and standard dark
title text on the shared page-heading frame with zero masthead top padding
spanning above the sidebar and content, single-level top-level destination
breadcrumbs and nested workspace breadcrumb navigation, shared top action bar
alignment across Workspaces/Repositories/Ports/Quick Requests/Tickets, ticket
sidebar auto-collapse only on Change Review with auto-expand on other tabs,
ticket-sidebar panel edges and content inset matching the shared Pull Requests
and Workspaces pane padding, Tools menu section headings and indented
blue/ochre source-coded script groups, Quick Request destination and sidebar
entry behavior, and button icon tinting.
Ticket-watcher tests exercise external archive/restore moves, sessionless draft
creation, archived-scope edits, and Workspace-count/sidebar refreshes against
real temporary directories. Native visual and interaction validation of the
running preview remains pending.
