# Go application architecture

This is the direction for the Go replacement, including capabilities not yet
implemented. The current app has a thin `package main` entry point with go-gui
application code in `internal/ui` (shell, screens and state), pure ticket
presentation helpers in `internal/ui/views` and unified Settings presentation
in `internal/ui/views/settings`, shared theme, controls,
page/modal layout and loading components in `internal/ui/widgets`, and
GUI-free domain/storage/adapter packages under `internal/` (`app`,
`changereview`, `gitcli`, `managementdb`, `opencode`, `ports`, `prtools`,
`repositories`, `repotools`, `ticketfiles`). The structure below remains the
responsibility target; split further when a real journey or boundary needs it.
Grow it through complete user journeys, preserving the existing Tauri app and
its data. Use [application workflows](application-workflows.md) and the
[feature log](feature-log.md) for behavior and parity, not this document.

## Responsibilities

| Area | Owns | Does not own |
| --- | --- | --- |
| Entry point | Configuration, app-data location, wiring concrete dependencies, starting the window and coordinating shutdown. | Feature rules or widget construction. |
| Application UI | Shell, navigation, page frames, Workspace ticket browser, reader and eventual workbench. Map display state to views and named user actions. | SQL, file access, session routing or process launch. |
| go-gui additions | Toolkit-neutral controls and layout behavior that could serve other applications. | Ticket statuses, Workspace rules, app routing or product-specific labels. |
| Application workflows and domain | Workspace and ticket concepts, validation, use cases, operation ordering and results. Selection and starting work are distinct actions. | go-gui widgets, SQL statements, filesystem formats or concrete OpenCode clients. |
| Storage adapters | SQLite schema, queries and transactions; ticket paths, Markdown/frontmatter and safe file operations in their respective modules. | UI state or workflow decisions spanning stores. |
| OpenCode and process adapters | Service discovery and protocol translation; separately, owned child processes, terminal integration and lifecycle as needed. | Choosing which ticket/session to work on or presenting workflow decisions. |

Keep a single Go module. A likely evolution is `internal/ui`, `internal/app`,
`internal/managementdb` and `internal/ticketfiles`, with runtime adapters added
when needed. These are responsibilities first, not required directory names or
empty packages. Keep the single-binary entry point simple; move code when the
seam makes a real journey clearer or safer.

The entry point wires UI, workflows and concrete adapters. UI depends on
workflows and go-gui; adapters implement the workflow's needs using its values.
Workflows do not import the UI or concrete adapters. Prefer small,
consumer-owned interfaces where a real substitution or test needs one; avoid a
generic repository framework or a layer that merely forwards calls.

## UI composition and toolkit additions

Build high-level application modules around recognizable product concepts:
for example, a page frame, Workspace navigation, ticket list and ticket reader.
Give each a clear interface and concentrate its layout, interaction and related
presentation state there. Compose pages from those modules instead of repeating
ad hoc widget trees. Keep the shared `pageLayout` heading outside loading and
error branches; it is an application convention, not a generic go-gui control.

Use go-gui primitives before adding toolkit-level controls. Extract a neutral
control only when its behavior is reusable without Project Manager concepts;
document its interaction, keyboard and accessibility contract. Consider an
upstream contribution when the gap is general, supported by a minimal example
and interaction tests. The pinned go-gui
[custom-listbox example](https://github.com/go-gui-org/go-gui/blob/6f7a82773502/examples/showcase/demo_selection.go#L394)
demonstrates custom presentation, not necessarily independent action-button
semantics. Verify selection, disclosure, focus and accessibility rather than
assuming a widget's visual resemblance proves parity.

## State and asynchronous work

The window/UI thread owns presentation state. Capture request identity and a
generation there, perform blocking work away from the UI thread, and queue plain
results back with `Window.QueueCommand`. Apply a result only if it still belongs
to the current request. Cancel superseded work where practical, but retain the
generation check: cancellation does not establish completion order. The pinned
go-gui [data example](https://github.com/go-gui-org/go-gui/blob/6f7a82773502/examples/showcase/demo_data.go#L672)
illustrates queued updates and stale-result handling.

For example, selecting a Workspace establishes its identity and clears the
previous selection; a workflow loads ticket data for that Workspace and scope;
the UI applies the current result and renders the list and reader. Switching
active/archive scope also clears selection. Refresh instead keeps the current
reader visible until replacement data arrives, or reports an error without
substituting another Workspace's data. Keep stable widget IDs and use Workspace
identity, scope and filename together when identifying a ticket in the browser.

Today `workspaces.go` mixes SQL, UI state and separate loading paths. A useful
first extraction is one GUI-free, context-aware ticket query shared by initial
load, refresh and archive switching, while retaining the distinct UI behavior
above. Move startup database I/O off the UI path when implementing visible
startup loading. Put sorting policy in one place; formatting belongs in UI.

## Data and runtime ownership

Workspace ID identifies the Workspace; its slug locates its ticket files. The
SQLite adapter owns schema compatibility and transactions; the ticket-file
adapter owns path validation, active/archive locations and file formats. The
current reader uses read-only SQLite and must not backfill ticket metadata as a
side effect of browsing. Before introducing writes, establish ownership while
Tauri coexists, and specify recovery for partial failures: SQLite and Markdown
files cannot share one transaction. Use isolated fixtures for risky experiments.
Before writing existing ticket files, inspect current lifecycle and concurrency
behavior; preserve unrelated fields and surface conflicts rather than overwriting
concurrent edits.

Workflows decide the verified Workspace, working directory and exact session.
An OpenCode adapter handles the installed protocol, discovery, authentication and
reconnection; terminal UI handles display and input, not session selection.
Process modules track and reap only processes the application owns. Reuse the
shared OpenCode service according to the [integration contract](opencode-v2-contract.md);
do not stop it on app shutdown. Verify the installed contract when integrating.
Resume must not resend an initial prompt. Treat event streams as notifications,
not proof of completion; reconcile state after reconnect and expose partial
failures. Follow the relevant current workflow documentation for ordering and
recovery before implementing work or write operations. For session ordering and
reconciliation risks, also consult
[session warning ordering research](session-warning-ordering-research.md).

## Adding and checking a journey

1. Trace the entry, state transitions, errors and outcome in the current app and
   [workflow notes](features/workspace-tickets.md); update the feature log.
2. Place behavior in the owning workflow or adapter and compose the UI from
   named application modules. Introduce seams for demonstrated needs, not every
   hypothetical dependency.
3. Exercise workflow decisions and failures through their interfaces, and use
   isolated real-format fixtures for storage compatibility and read-only checks.
   Drive UI behavior by stable IDs; control asynchronous completions to test
   stale loads and refresh races. Check native focus, appearance and terminal
   interaction separately where relevant.

Follow the [development loop](../project-manager-go/README.md#development) and
[testing/debugging notes](go-gui-testing-debugging.md). User usability review
and automated checks provide different evidence; neither substitutes for the
other.
