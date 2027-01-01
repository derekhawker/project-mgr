---
paths:
  - "project-manager-go/internal/app/**/*.go"
  - "project-manager-go/internal/changereview/**/*.go"
  - "project-manager-go/internal/gitcli/**/*.go"
  - "project-manager-go/internal/managementdb/**/*.go"
  - "project-manager-go/internal/opencode/**/*.go"
  - "project-manager-go/internal/ports/**/*.go"
  - "project-manager-go/internal/prtools/**/*.go"
  - "project-manager-go/internal/repositories/**/*.go"
  - "project-manager-go/internal/repotools/**/*.go"
  - "project-manager-go/internal/ticketfiles/**/*.go"
---

# Go core package boundaries

- Keep `internal/app` values and helpers free of go-gui, SQLite, and HTTP
  dependencies. Only small path helpers such as `IsDir` may touch the
  filesystem. GUI-free workflows and domain types belong in core packages, not
  `internal/ui`.
- `internal/managementdb` owns shared SQLite schema, settings, transactions,
  and storage helpers; put new persistent storage here instead of adding SQL to
  `internal/ui`. Some existing feature SQL in `internal/ui` is pending
  extraction. `internal/ticketfiles` owns ticket Markdown and frontmatter, safe
  file moves, and ticket worktree resolution. Preserve existing persisted
  formats and unrelated fields; surface conflicts instead of overwriting
  concurrent edits.
- `internal/opencode` owns OpenCode service discovery, protocol translation,
  HTTP models, and session requests. `internal/repositories` owns Git discovery,
  cloning, workspace provisioning, and repository tree models. `internal/ports`
  owns listener inspection and verified process stop.
- `internal/changereview` owns Change Review classification, diff inspection,
  and Workspace/path rule parsing and compilation. Keep its classification and
  rule logic GUI-free and deterministic; callers own UI state.
- `internal/gitcli` owns hardened Git command execution and bounded command
  output. Adapters track and stop only processes they own, and reuse the shared
  OpenCode service without stopping it.
- Core packages must not import `internal/ui` or present product UI state.
  Put focused tests for core behavior beside the package they verify; mixed
  UI/core tests still under `internal/ui` are pending relocation.
