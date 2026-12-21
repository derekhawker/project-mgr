# UX Glossary

> **Transition in progress:** The approved ticket-first model and remaining
> proof are recorded in [`../workspace-ticket-workflow-proposal.md`](../workspace-ticket-workflow-proposal.md).

Use these terms consistently in user-facing copy, UX specifications, and product
discussions. For workflow behavior beyond the UX vocabulary, see
[`../application-workflows.md`](../application-workflows.md).

## Work and context

- **Workspace:** A project grouping coupled to one repository. Existing source
  checkouts stay where they are unless the user chooses otherwise.
- **Ticket:** A Workspace-owned Markdown work record outside Git. Selection sets
  context; the separate **Work** action opens or resumes its OpenCode session.
- **Ticket idea proposal:** Transient OpenCode-generated title and Markdown
  content shown for review before Rust creates a new `draft` ticket. It is not a
  ticket record or an interactive session.
- **Create and start work:** The ticket-creation choice that generates an
  actionable proposal, then starts an interactive implementation session and
  opens the ticket workbench after the user confirms the reviewed ticket.
- **Legacy Task record:** A retained pre-refactor database record, not a target
  product concept or a creation option. Existing archived metadata remains
  internal compatibility data and is not exposed as an in-app destination.
- **Quick Request:** A named one-off tracked item under the special Quick
  Requests workspace. It is important work with its own status and lifecycle,
  not a generic label for a user's text or an OpenCode interaction.
- **Prompt:** Text supplied to OpenCode. Call the initial user text the
  **original prompt** and text prepared for a new session the **starting
  prompt**. A prompt is not itself a product record; Quick Requests retain their
  original prompt as a field on the tracked request.
- **Repository context:** The single repository associated with a Workspace and
  used as the working directory for its ticket sessions and tools.

## OpenCode interaction

- **OpenCode session:** One OpenCode conversation, with history owned by
  OpenCode. Except for internal proposal steps, a session runs attached to an
  interactive terminal.
- **Waiting for input:** An OpenCode session with one or more pending question
  forms or permission decisions. This is a session attention state, separate from
  the ticket's workflow status; the user responds in the interactive terminal.
- **Interactive terminal:** The user's live interface to an OpenCode session or
  interactive tool process. Users watch progress and handle follow-ups,
  approvals, input, and changes there. The terminal is not an app-rendered
  transcript or a background-only process.
- **Terminal tab:** The application entry for an attached interactive terminal.
  Tabs belong to a Workspace, a temporary legacy Task record, or a Quick Request. Switching to another
  destination keeps the tab and process open; closing the tab stops its process.

## Screens and controls

- **Navigation rail:** The far-left collapsible application menu. It defaults
  to a 76px rail with short destination labels (**Tix**, **QRs**, **Wksp**,
  **PRs**, **Ports**, **Repo**) and no hover tooltips; the top toggle expands
  it to a 196px rail with icons and full destination labels.
  The expanded state is remembered. The active destination uses its C64 accent
  (Tickets blue, Quick requests ochre, Workspaces green, Pull requests
  lavender, Ports cyan, Repositories purple), shared with the page-heading
  marker; the page heading stays flat on the page grey with a small accent
  vertical bar and standard dark title text (no colored title text), with no
  top heading padding. All destinations share the same page-heading frame inset.
  Active items stay flat, shadowless accent fills with the outside focus glow
  instead of a white or light inset focus border; shadowed action buttons keep
  the inset focus outline. **Create** stays a compact `+` trigger when
  collapsed. Rail destinations, Create, and the collapse/expand toggle show no
  hover tooltips.
- **Ticket Sidebar:** The persistent left-hand pane beside the navigation rail.
  It shows recent Quick Requests above recent session-backed tickets as two
  lighter-grey panels on the page-grey background with no dark frame, no
  Recent/Workspaces tab bar and no visible section headings; **Quick Requests**
  and **Tickets** remain screen-reader-only headings. Group labels sit apart
  from ticket rows, ticket rows have extra internal left padding, and adjacent
  ticket rows are separated by a low-opacity partial-width bottom rule instead
  of chevron arrows or tree connectors. The Tickets page title spans above the
  sidebar and right-side content using the same shared page-heading frame as
  other destinations. This is distinct
  from the Workspaces page and its full ticket browser.
- **Workspaces toolbar:** The horizontal action bar at the top of the
  Workspaces page, containing **New workspace** and a refresh icon action that
  reloads each Workspace's active-ticket count and recent tickets. Both actions
  expose hover tooltips.
- **Create menu:** The dropdown at the bottom of the navigation rail offering
  Quick Request, Ticket, Ticket from current session, Multiple Tickets, and
  Workspace creation. It opens as a compact popover when collapsed and shows a
  labeled raised C64 blue **Create…** control when expanded.
- **New Work modal:** The dialog over the current destination used to capture
  and review a new Workspace or Quick Request. It is distinct from the New Work
  Create menu that opens it.
- **Workspace screen:** The main work area for a selected Workspace,
  including its session tabs, terminal, and toolbar.
- **Change Review:** The single name for the repository-diff destination. Use it
  in toolbar labels and prose. Change Review is separate from OpenCode's
  interactive terminal.
- **Docs reader:** The destination for reading the selected ticket and discovered
  Markdown or text files by source-relative paths. The ticket is a special
  read-only item outside the repository; Docs is not a general file browser or
  editor.
- **Tools menu:** The menu opened by **Tools** in the Workspace Tickets view or
  ticket-workbench toolbar. The Tickets-view menu works without a selected
  ticket, offers external terminal/IntelliJ/folder actions only, and targets the
  Workspace repository checkout. The ticket-workbench menu includes project
  commands and uses the ticket worktree when recorded, otherwise the Workspace
  checkout.

## Avoid as product vocabulary

- **Request** by itself: ambiguous. Use **Quick Request** for the tracked item
  and **prompt** for text.
- **View** by itself: too generic to identify a destination. Name the thing:
  **interactive terminal**, **Change Review**, or **Docs reader**.
