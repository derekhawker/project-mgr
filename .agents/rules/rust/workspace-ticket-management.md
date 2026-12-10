---
paths:
  - "app/src-tauri/src/workspace_tickets.rs"
---

# Workspace ticket Markdown management

- `workspace_tickets.rs` owns app-managed Workspace ticket files outside the repository.
- Keep ticket lookup, frontmatter transforms, lifecycle operations, and persistence in this module; other modules call its operations and never write ticket Markdown directly.
- Existing-file mutation: read exact bytes → transform in memory → skip if unchanged → write through `replace_ticket_markdown`.
- `replace_ticket_markdown` checks the original before writing and again before atomic rename; a detected conflict fails without replacing the observed edit.
- OpenCode does not share the app lock; the narrow race after the final reread is accepted. Do not claim cross-process serialization.
- `opencode-status` updates change only that app-owned field; never change workflow `status` or the body. Unchanged values must not rewrite the file.
- App-owned metadata-only replacements such as `opencode-status` and temporary `created_at` backfill preserve file mtime; ordinary ticket edits retain normal mtime behavior.
- Temporary read-time `created_at` backfill uses active file mtime, or archived `archived_at` when available; it preserves ticket status and body, including on done tickets.
- PR candidate completion recency requires explicit valid `completed_at` on a done ticket; never infer completion from mtime. Archived tickets separately use `archived_at` or the archive-list mtime fallback.
- New-ticket creation and ticket moves use their dedicated exclusive-create/move operations, not the existing-file replacement path.
