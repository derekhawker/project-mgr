# Workspace screen

> **Workspace-only refactor in progress:** Workspace is the sole regular work
> record. Legacy Task metadata is retained internally for compatibility, but
> archived records are not listed or restored in the UI. See
> [`../workspace-refactor-target.md`](../workspace-refactor-target.md).

## Ticket browser and workspace

Selecting a Workspace opens its ticket browser. The browser presents a compact,
sortable list beside a separate selected-ticket reader. Each row starts with a
tag-style status, then the title (which selects the ticket), and an icon-only
folder action that starts **Work** on active tickets. Rows have no body previews,
and selection is visually distinct. The list can grow to half the ticket pane,
up to 800px. The default sort is `blocked`,
`in_progress`, `draft`, then other statuses, with newest modification first
within each status. **Status**, **Recently modified**, and **Title** are the
available sort choices in a compact ActionMenu. Active/Archived uses a shared
binary switch, and Refresh stays beside it in the list toolbar. Keep the ticket
list flat, without an enclosing card or border; use a primary **Create ticket**
action above it. List and reader scroll independently. The reader shows
the full sanitized Markdown body followed by formatted ticket frontmatter.
The ticket-list `ul` owns shared grid columns: content-sized status tags, a
flexible title, and a fixed action column. Long wrapped titles expand their row
without forcing horizontal page overflow.
The browser uses the shared page masthead, `Workspace / <workspace name> / Tickets`;
the selected ticket title appears in the reader, not in this container heading.
Place the Workspace name edit action beside this masthead title and keep it
available when a ticket is selected. Do not place it in the post-Work masthead.

Model choices live in **Settings > Models** rather than the Workspace ticket
browser header: **Default model** selects the session model and **Proposal
model** selects the internal ticket/Quick Request proposal model, both from
OpenCode's enabled catalog. If a saved model is unavailable, Settings > Models
shows an explicit unavailable state and keeps the value visible instead of
silently selecting another model. The primary **Create ticket** action opens a two-step
dialog. Its progress indicator shows connected numbered circles **1** and **2**,
fills both circles, colors the active circle with the primary accent, leaves the
other grey, and places one summary below:
**Description** or **Review**. The first step captures an idea and offers an
unchecked **Create and start work** option; this choice selects a tailored
actionable-ticket proposal prompt. The second step displays an editable title
and Markdown body with the app-managed `draft` status read-only. **Back** retains
the selected mode. Cancel creates no file. Confirmation creates the ticket in
external Workspace storage. In create-and-start mode, the app immediately opens
the ticket workbench, starts an interactive implementation session, and sends
its initial prompt only after the terminal is ready. Ticket-creation failure
keeps the review step and edits visible. A failure after ticket creation leaves
the draft selected and recoverable without inviting duplicate submission.

The ticket browser's **Tools** menu is available even with no selected ticket.
It offers only external-terminal, IntelliJ, and folder actions, using the
Workspace's verified repository checkout. It has no in-app terminal or
project-command actions. Selecting a ticket establishes context but does
not show the session tabs. Activating **Work** opens or resumes its interactive session. The heading is
`Workspace / <workspace name> / Tickets / <shortened ticket title>`; the
workspace name is a button that returns to the ticket list without closing the
session.

The ticket workbench starts with a **New session** button immediately before the
session/view tab strip. It creates a fresh conversation for the selected ticket.
The workbench shows one session tab labeled **OpenCode**. Starting a new session
attaches the replacement before changing the ticket binding, then closes the old
terminal without deleting its OpenCode conversation. Closing the tab closes the
terminal and clears the ticket's session binding; it does not delete OpenCode's
conversation history.

## Purpose and layout

The workspace screen is the main application surface for a Workspace and its
Workspace-owned interactive sessions. The persistent Ticket Sidebar is the
app-wide primary navigation on every page and workbench tab. Its Tickets / QRs
segmented control switches the middle list; the Tickets-mode top pane has no
mode destination button (there is no **All Tickets** button), while QRs mode
shows **All Quick Requests** below the Create trigger. There is no navigation
rail and no sidebar collapse.

The **Tickets** mode is selected by default and shows recent session-backed
tickets across active Workspaces, newest modification first, grouped only by
consecutive display label. The **QRs** mode shows visible Quick Requests from
the last 7 days or pinned, newest first, with the main page's **Last 48
hours**, **Last 7 days**, and **Older** groups and dividers, plus the
default-style **All Quick Requests** button directly below the **Create…**
trigger. The QRs top pane therefore grows taller; the middle list fills the remaining height and the
bottom destination pane stays anchored. Sidebar bottom buttons use two rows:
**Workspaces** above a compact **Ports**, **Repos**, **Settings** gear row;
the Settings destination is a 26×26 icon-only square sized to its centered
black gear with accessible label **Settings** and no visible text.

Tickets includes eligible ticket statuses with a linked work session; done and
cancelled tickets are excluded from the sidebar/Workspaces recent groups and
remain available in the Workspace ticket browser.

Keep the app shell anchored to the window. Only the selected main pane scrolls.
The post-Work shell starts with the shared masthead, showing the Workspace name
and ticket breadcrumb in a consistent light-grey heading bar aligned with the
sidebar switcher. It stays visible across terminal, Docs, and Change Review
views. Long names wrap rather than widening the work area. The compact
Workspace/session toolbar sits below the masthead, followed by the full-size interactive
terminal. The terminal viewport reaches the work-area edges without an extra
title strip or inset padding. C64-inspired color is reserved for navigation selection
and focused controls. It remains the primary work area without an app transcript
or persistent status panel.

New ticket-session terminals open in the ticket's recorded, Git-verified
worktree, or in the Workspace repository checkout when no worktree is recorded.
A stale or foreign recorded path is reported instead of silently routing to a
different checkout. Native OpenCode worktree creation may update the ticket's
current associated path; shell-created worktrees are not automatically tracked.
Ticket-workbench Tools, Change Review, and Docs use that same selected-ticket
directory. The workbench Tools menu offers both its in-app terminal and a
separate external-terminal action; discovered commands identify their source
directory and run there. With no selected ticket, only the Tickets-view Tools
menu is shown and it offers external actions targeting the Workspace repository
checkout.
The ticket workspace after Work has no Workspace options collapsible or its
controls. Clear the workspace-loading status after the terminal opens.

The persistent left Ticket Sidebar is the primary navigation: the Tickets / QRs
segmented control at the top, a divider, the full-width **Create…** popover
trigger (menu opens below), in QRs mode the default-style **All Quick
Requests** button directly below Create, the mode-selected middle list, and
bottom destinations in two rows: **Workspaces** above a compact **Ports**,
**Repos**, and **Settings** gear row. The switcher uses the shared segmented
control styling: a light-grey `torOSPage` track with a 1px border, a white
raised selected segment, and flat transparent inactive segments with
light-control hover/press. Its outer column is a darker `torOSSidebarSeam` seam
with framed light-grey top and destination panes around the warm-grey middle
list. Labels use normal case and restrained weight; bottom destinations use the
standard default raised white button variant, with a 2px dark border and bold
dark ink when selected; the **Settings** destination is a 26×26 icon-only square sized to
its centered black gear while keeping accessible label `Settings` and no
visible text. Sidebar destinations and Create have no
hover tooltips. Use compact outlined controls with
near-square corners. Long Workspace names stay on one line and truncate
visually while retaining their full accessible name. OpenCode sessions, open
terminals, Change Review, Docs, and the Workspaces/Pull requests tabs share the
warm-grey `torOSSidebar` workbench tab strip: inactive tabs are flat ghost
buttons, the selected tab uses the white default face with light border and
outset shadow, and tabs wrap when needed.
Inactive tabs stay regular weight on the warm-grey strip; the selected tab is
bold on the white raised face. Size the tab for the bold label in both states
so selection does not shift adjacent tabs. Unused strip space keeps the solid
warm-grey background, not a gradient.
Each closeable session has an × beside its own label, including inactive tabs.
Docs and Change Review have no close button. Closing an inactive session does
not select it first. Restart remains a separate action for the selected
terminal. These controls are never nested inside tab buttons. Tools stays outside the tablist in
the same compact toolbar. Use a restrained monospace face for navigation labels and
controls, with one shared button height and padding. Ghost buttons stay flat
until hovered; then use only a slight lift and soft shadow. Pressing a button
should feel gently inset. Keep menu rows flat. The empty state is simple and
centered, without console-style labels.

Navigation, toolbars, menus, and inline panels use the shared whole-CSS-pixel
[spacing weights](../../app/packages/ui-lib/spacing.md). The terminal itself
remains edge-to-edge; consistent spacing must not add an inset around it.

Keep the selected session identity in the session tab and let that tab own the
primary selection fill. The Workspace masthead belongs to the shell, not the
terminal surface; do not add another terminal title strip. Quick Requests use
their own destination masthead instead.

## Workspace behavior

Rust watches ticket Markdown files and refreshes the navigation data when they
change. The visual controls, tiny ticket-group headings, arrow indentation and
native Wayland appearance remain manual acceptance.

- The New work menu offers Workspace and Quick Request. Workspace confirmation
  selects the new Workspace and opens every required session, even when the
  optional starting prompt is blank.
- Workspace sessions use persisted roles and repository associations for their
  tab labels: **Workspace** with no repositories, the repository name for each
  worker, and **Orchestrator** for multi-repository workspaces.
- Tabs belong to the selected Workspace. Restore exact recorded OpenCode session
  IDs and working directories; do not guess from the newest session in a
  directory. Navigate to the Workspace immediately, show loading status in its
  work area while sessions attach, and keep restore failures visible there.
  Users interact with OpenCode in the attached terminal.
- Left/Right arrows move focus and selection through the selected Workspace's
  visible, enabled session and document/review tabs, wrapping at either end;
  Home/End choose the first/last. Focus stays on the activated tab so repeated
  navigation works; Tab reaches the per-tab close buttons and selected terminal's
  Restart action. If closing removes the focused ×, focus returns to the selected
  tab rather than a hidden terminal.
  Loading a reader keeps its selected tab focusable while duplicate opens are
  blocked.
  Hidden tabs belonging to other owners never participate. Returning to an owner
  retains its remembered session, including a still-open tool terminal.
- Change Review appears only when the Workspace has associated repositories.
  Docs is always listed, disabled after discovery confirms no documents. It
  lists Workspace-home and verified repository files. Both destinations
  leave terminal sessions available and return without stopping them.
- Tools presents Workspace OS handoff actions before repository tools.
  The **Open in…** section sits above the repository scripts, separated by a
  horizontal divider. Its buttons stack vertically, one full-width button per row.
  Repository script groups may sit side by side below it. When there are no
  associated repositories, omit the repository section and its divider.
  The menu sizes to its contents with a modest minimum width, not the work area's
  width; it stays within the viewport and wraps repository groups when needed.
  Tools and New work share the purple menu surface and flat, left-aligned action
  rows, not outlined buttons. Light-cyan section headings and light-lavender
  script subheadings distinguish the hierarchy; each group's items are indented
  beneath its heading. Shared menu items, groups, and dividers own this treatment
  in the UI library. Items retain native Tab and Enter/Space behavior.
  Rust resolves and validates Workspace-owned paths; the GUI does not supply paths.
  Tools uses the same disclosure menu as New work. Clicking outside closes it;
  Escape closes it and returns focus to Tools. Tool action status remains visible
  in the menu while an action runs.
  Tool terminals are separate interactive sessions and closing one stops only
  its process.
- Workspace completion is a lifecycle change, not a commit, merge, or discard.
  It preserves the Workspace and its OpenCode history. Any worktree cleanup must
  preserve dirty or in-use data.

## Quick Requests

Quick Requests keep their existing separate destination and lifecycle. The
Ticket Sidebar's QRs mode lists visible requests from the last 7 days or pinned,
with a 24-hour numeric badge on the QRs control and a default-style **All Quick
Requests** button below the Create trigger to the full list. Opening one shows its exact tracked OpenCode session
in a dedicated terminal page, with the sidebar visible and its QRs row
highlighted. It has no Workspace tabs, repository controls, or Workspace
lifecycle actions.

## Compatibility boundary

Legacy Task records and backend commands remain during the staged refactor, but
the regular workspace screen does not select or operate on those records. Their
legacy-data compatibility behavior is specified in
[`../workspace-refactor-target.md`](../workspace-refactor-target.md) and is
deferred to the final migration stage.

## Acceptance

Layout, rendering, terminal, window, tray, lifecycle, and Wayland behavior are
manual acceptance checks. Automated command and DOM tests do not establish
native Tauri or visual acceptance.
