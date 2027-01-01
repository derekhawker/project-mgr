# UX Index

> **Ticket-first transition:** The approved requirements and current evidence
> are in `../workspace-ticket-workflow-proposal.md`. The screen specifications
> below describe the earlier Workspace screen and may not yet reflect the
> selected-ticket navigation.

This folder records the agreed user experience for the project manager. These
are screen and interaction decisions, not implementation instructions.

## Screen hierarchy

```text
Application shell (fixed to the window)
├── Ticket Sidebar (fixed 280px, persistent primary navigation on every page)
│   ├── Tickets / QRs segmented control (QRs badge: visible non-promoted, non-dismissed QRs from the last 24 hours)
│   ├── Divider, then Create… full-width popover trigger (Quick Request, Ticket, Ticket from current session, Multiple Tickets, Workspace)
│   ├── All Quick Requests destination button below Create in QRs mode only (no All Tickets button)
│   ├── Middle list: recent session-backed Tickets OR visible Quick Requests from the last 7 days/pinned, grouped Last 48 hours / Last 7 days / Older
│   └── Bottom destinations in two rows: Workspaces above compact Ports, Repos, icon-only 26×26 black Settings gear
└── Main work area (only this pane scrolls)
    ├── Settings / Models, Settings / Ports, Settings / Repositories (unified sub-navigation sidebar; sidebar shortcuts open Ports/Repositories sections)
    ├── Repositories section (saved scan roots and enabled/disabled repositories)
    ├── Workspaces page with shared workbench-style Workspaces / Pull requests tabs
    ├── Workspaces / name / Tickets masthead (Tools menu; compact list beside a ticket reader)
    ├── Workspaces / name masthead and warm-grey workbench tab strip (OpenCode, open terminals, Change Review, Docs)
    ├── Full-size interactive terminal occupying the available work area
    ├── Quick Requests / name masthead and terminal (no tabs or task/workspace tools)
    ├── Change Review (only when repositories are associated)
    ├── Docs reader (always shown; disabled when no documents are found)
    └── Ticket-workbench Tools menu (ticket worktree when known, otherwise Workspace checkout)

Modal: New work; leaves the current destination intact
Separate navigation destination: full Quick Requests list (all retained items)
```

## Destinations

Use the terms defined in [UX Glossary](glossary.md). This index maps the
experience; the glossary is the vocabulary reference.

| Screen           | Purpose                                                                                                                                                                                                            | Specification                                        |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ---------------------------------------------------- |
| New              | The navigation dropdown starts a Workspace or Quick Request. Workspace creation reviews an editable proposal and optional starting prompt; Quick Request resolves a directory and starts with the original prompt. | [screen-new-work.md](screen-new-work.md)             |
| Workspace screen | Work in Workspace-owned interactive sessions; multi-repository workspaces have an orchestrator and repo workers.                                                                                                   | [screen-workspace.md](screen-workspace.md)           |
| Quick Requests   | Show visible requests from the last 7 days or pinned in the sidebar QRs list (with a 24-hour badge) and browse all retained requests in a separate destination; open each in a dedicated terminal page. | [screen-quick-requests.md](screen-quick-requests.md) |
| Repositories     | Manage saved scan roots and individually enabled repositories; deduplicate overlaps and scan saved roots at startup.                                                                                               | [screen-directories.md](screen-directories.md)       |
| Pull Requests    | Browse GitHub PRs by Workspace from the Workspaces Pull requests tab and review a selected PR's diff in a standalone review flow.                                                                                  | [application workflows](../application-workflows.md) |
| Ports            | Inspect accessible TCP listeners, filter by saved port/range preferences, and stop a selected process.                                                                                                             | [screen-ports.md](screen-ports.md)                   |
| Settings         | Unified Models, Ports, and Repositories page with a dedicated sub-navigation sidebar; sidebar Ports and Repositories shortcuts open those same sections. Choose the default session model and proposal model. | [application workflows](../application-workflows.md) |
| Change Review    | Review committed and working-tree changes in a conventional file list against remote or local `main`/`master` refs.                                                                                                | [screen-change-review.md](screen-change-review.md)   |
| Docs             | Browse found Markdown and text files by source-relative path beside the selected file.                                                                                                                             | [screen-docs.md](screen-docs.md)                     |
| No selection     | A rare, simple prompt to select work or start something new.                                                                                                                                                       | [screen-no-selection.md](screen-no-selection.md)     |

For a source-grounded description of current frontend features, navigation,
interactions, and implementation imports, see the
[Frontend feature and UX inventory](frontend-ui-inventory.md). Its screenshots
use browser-fixture data and are not native-app acceptance evidence.

## Overarching goals

- **Visual language:** Keep the workspace screen neutral gray. Show the selected
  Workspace navigation item on white without an edge marker. Show its associated
  repository icon in the Workspace screen title, not in left navigation. Use the primary cyan
  (`#265D61`) for action-menu surfaces and primary actions; reserve other
  C64-inspired blue, lavender, and cyan accents for selected items and popups.
  Keep outlines fine, corners
  close to square, except the rounded recessed Workspace tab strip, and button
  depth subtle. Shared buttons use solid fills, modestly rounded gray borders,
  and a layered lavender-gray shadow; default buttons are white and pressed
  controls use an inset shadow. Destructive action buttons use C64 Variant 16
  red (`#BD3A45`); icon-only delete affordances stay neutral. Keep navigation items flat. Avoid gradients and
  pale edge highlights. Primary actions use Variant 16 cyan (`#265D61`), with
  adjacent palette shades for hover and pressed states. This is a light Windows
  95 cue, not pixel-art nostalgia.
  Match primary navigation section headings to the page masthead size; keep
  supporting navigation labels compact.
  Use restrained monospace labels for navigation and controls. For color
  exploration, use the C64 warm-identity palette, Variant 16; primary-button
  alternatives are shown in [the palette options](primary-button-color-options.svg).

- **Repository directories are explicit context.** Users add selected
  directories from **Settings > Repositories**. The app persists each scan root,
  scans saved roots at startup, deduplicates repositories discovered beneath
  overlapping roots, and exposes one enabled checkbox per repository. Only
  enabled repositories enter the initial New-work proposal context. Scan roots
  sharing a filesystem-level path component group at their shortest common
  parent when the combined repository count is at most five; larger groups and
  lone roots keep their individual scan-root paths. Child folders with at most
  five repositories collapse into their parent independently; larger folders
  remain visible as groups.
  Confirmed deletion soft-deletes catalog entries without touching repository
  files or workspace bindings, and later scans keep them hidden. Never scan the
  configured OpenCode Projects root or its contents.
- **Workspace is the sole regular work record.** It is useful with or without
  repositories. New attachments use Workspace-owned branches and worktrees;
  existing source checkouts remain untouched. Zero repositories use one
  Workspace-home session; one repository uses one worker; multiple repositories
  use an outside-repository Orchestrator plus one empty worker per repository.
  A nonblank starting prompt goes only to the matching Workspace session,
  single-repository worker, or multi-repository Orchestrator.
- **Legacy Task data is compatibility data, not a creation flow.** Migration
  snapshots are retained internally for data preservation; the app does not list
  or restore archived legacy records. They do not define Workspace behavior.
- **Capture intent before creating records.** Workspace flow reviews its
  proposal and editable starting prompt. Quick Request resolves and confirms
  only its working directory, then sends the original prompt. Do not create a
  record before confirmation.
- **The terminal gets the available work area.** Do not permanently split it
  with lists, notes, or tool panes. Switching destinations does not itself
  close a terminal tab.
- **Keep the shell quiet and anchored.** The persistent ticket sidebar stays
  fixed while the workspace/ticket list and selected right-hand work area
  scroll in their own areas. Keep Create at the top and Workspaces, Ports,
  Repositories, and the icon-only 26×26 black Settings gear pinned at the bottom; the Ports
  and Repositories shortcuts open the unified Settings sections with the
  Settings sidebar. Do not spend persistent space on decorative branding, environment
  labels, app diagnostics, or a footer.
- **Use compact spacing.** Keep padding on navigation links, list rows, toolbars,
  and buttons restrained so the content, not its surrounding whitespace, sets
  the screen's density. Use the shared whole-CSS-pixel
  [spacing weights](../../app/packages/ui-lib/spacing.md) for consistent insets
  and gaps across screens.
- **Iconography:** Never use Unicode characters or text glyphs as images or
  icons. Use SVG artwork for every icon, kept inline in the shared `Icon`
  component; use CSS only for state changes such as rotation or visibility.
  Icons accompanying visible labels use the shared muted treatment; icon-only
  controls retain their full-strength icons.
- **Creation must not displace current work.** The New dropdown opens over the
  current destination and preserves the existing screen and terminal. The
  resulting workspace or Quick Request destination is selected only after
  confirmation.
- **OpenCode work happens in an interactive terminal.** Except for the internal
  proposal step in New, every OpenCode session is attached to its interactive
  terminal. Navigating to a workspace opens or restores the workspace's tracked
  session in that terminal.
- **Terminal behavior belongs to the terminal.** Interactive terminals own
  process controls and lifecycle. Closing a terminal stops its process and
  closes its tab. Workspace terminals share a compact tab strip with Docs and
  Change Review. Each closeable session has its own ×; Docs and Change Review
  are not closeable. Restart acts on the selected terminal beside the strip.
  Quick Requests fill the available work area without tabs or that bar. If a TUI
  exits, offer restart in the same tab using the exact same OpenCode session.
  Do not show fullscreen controls.
- **Keep navigation visible.** The Ticket Sidebar is the primary navigation on
  every page and workbench tab; its Tickets / QRs control switches only the
  middle list, QRs mode places **All Quick Requests** below the Create trigger
  (there is no **All Tickets** button), and it never collapses to a gutter.
  Legacy Task rows remain stored but are not shown as navigation destinations.
  Navigation stays visible on Quick Request terminal pages. Workspace toolbar
  rows wrap rather than hiding tabs behind overflow.
- **Quick Request is a named product concept; “request” is not a separate work
  type.** Use **prompt** for text supplied to OpenCode and **Quick Request** for
  the one-off tracked item. Preserve the user's original prompt alongside any
  proposed starting prompt and destination for review. Only Workspace has an
  editable starting prompt; clearing it skips prompt submission but never skips
  session startup. New work has no Task creation path.

## Not in scope for these screens

- Regular work history is deferred. Keep a History menu option disabled.
- Repository management lives in the unified **Settings > Repositories**
  section, opened from the sidebar Repositories shortcut or Settings
  sub-navigation. Do not show the repository list in persistent navigation.
- No app-owned terminal emulator controls for stopping/resuming a process beyond
  what the interactive terminal provides.
