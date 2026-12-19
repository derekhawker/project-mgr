# Ticket Format

Use a short lowercase kebab-case slug as the stable filename `<slug>.md` in the
canonical Workspace ticket directory. Closed tickets use
`archived/<slug>.md`.

New tickets start in `draft` and include YAML front matter with a title and
status. Keep the Markdown file the source of truth for status and session
identity. Front-matter keys:

- `title`, `status`: required.
- `work_session_id`: the exact OpenCode session ID that resumes the ticket. Use
  this key only (not `session`); the app reads and writes it.
- `worktree_path`, `worktree_branch`: the ticket's checkout. Record both when work
  starts; a branch without a path is invalid.
- `project_label`: optional grouping label.
- `completed_at`: quoted RFC 3339 time of the latest transition to `done`;
  absent while reopened or when a historical completion time is unknown.
- `opencode-status`: app-owned; do not edit.
- `archived_at`: quoted ISO 8601 date-time set when archiving.

A concise initial ticket can use:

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

As the idea develops, record useful evidence, decisions, an evaluation gate, and
any constraints that shape the work. The ticket remains authoritative for its
identity, status, scope, decisions, session, and tasks. Use `## Tasks` for the
current next steps; update or remove them as learning changes the plan. Keep
notes concise and current. For cancellation, record why and what remains.
