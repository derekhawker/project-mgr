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
- `opencode-status`, `archived_at`: written by the app or at archival; do not
  edit `opencode-status`.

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

As grooming proceeds, add the relevant high-level outcomes, scope, non-goals,
acceptance checks, validation, material decisions, and approval. The main ticket
remains authoritative for identity, status, outcomes, acceptance criteria, scope,
decisions, session ID, and tasks. For active execution, use a `## Tasks` checklist
in the ticket as the actionable plan. Update task statuses, add or change tasks,
and remove obsolete tasks as needed. Keep status notes concise and current rather
than a history of activity. For cancellation, record the reason and
disposition of completed and remaining work in the ticket.
