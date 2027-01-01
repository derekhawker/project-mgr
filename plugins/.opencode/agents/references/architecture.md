# Architecture reference

- The desktop app is Go with go-gui under `project-manager-go/`. It has a thin `package main` entry point that wires configuration, app-data location, concrete dependencies, the window, and shutdown.
- Application screens and UI-thread presentation state live in `project-manager-go/internal/ui`, with pure ticket presentation helpers in `internal/ui/views` and shared controls/components in `internal/ui/widgets`. Follow `docs/go-architecture.md` for UI composition, state, async work, and naming rules; keep display state, user-facing mapping, and named user actions in these UI modules.
- GUI-free workflow, domain, and adapter packages live under `project-manager-go/internal/`: `app`, `changereview`, `gitcli`, `managementdb`, `opencode`, `ports`, `prtools`, `repositories`, `repotools`, and `ticketfiles`. Core packages must not import `internal/ui` or present product UI state.
- Go owns validation, application state changes, persistence, and process ownership. Go integrates with SQLite, Git, the filesystem, and OpenCode's HTTP API/CLI. Treat each as a boundary with failure and compatibility behavior.
- OpenCode owns conversation history; the app stores session associations and lifecycle state, not duplicate transcripts.

## Persistence compatibility

When adding or changing persisted fields, check existing SQLite databases and Markdown/frontmatter records: old data must still parse and remain usable. Provide safe defaults or an explicit migration for missing values. Initialization and backfill must run through a reliable startup/read path, not depend on a UI action that may be unavailable when old data lacks the field.
