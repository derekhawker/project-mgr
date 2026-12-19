# Ticket Format

Use a stable lowercase kebab-case `<slug>.md` in the canonical ticket directory;
archive terminal tickets under `archived/`. New tickets start `draft` with title
and status in YAML. The Markdown is authoritative. Supported front matter:

- `title`, `status`: required.
- `work_session_id`: exact session ID (not `session`).
- `worktree_path`, `worktree_branch`: record both when work starts; a branch
  without a path is invalid.
- `project_label`: optional grouping label.
- `completed_at`: quoted RFC 3339 time of the latest transition to `done`;
  absent while reopened or when a historical completion time is unknown.
- `opencode-status`: app-owned; do not edit.
- `archived_at`: quoted ISO 8601 date-time set when archiving.

Concise initial form:

```md
---
title: Short title
status: draft
---

# Short title

## Idea

[The user's observation, problem or question, preserving uncertainty.]

## Why It Matters

[The consequence or value stated only from the captured idea.]
```

As it develops, keep evidence, decisions, constraints, evaluation, and `## Tasks`
current. Remove stale steps. For cancellation, record why and what remains.
