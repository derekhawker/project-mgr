# Workspace Ticket Workflow

## Status and safety

Keep the canonical ticket current. `draft` means evaluation is open, not that
work must wait; `in_progress` means useful work is underway; `blocked` records an
external dependency; `done` / `cancelled` preserve the outcome. Follow the request
and project rules. Get authorization before risking user data, live services, or
irreversible changes.

## Checkout and checkpoints

Inspect relevant evidence; use a small experiment when it teaches more than
discussion. State an observable evaluation gate, and ask only about unresolved
material choices or risks.

Use the ticket worktree and branch; never implement on `main`. On resume, compare
ticket metadata with the actual checkout and diff; preserve uncertain state. New
worktrees start detached: branch from the project base, move the session, then
verify root, branch, and status. Preserve other changes; don't transfer them
without asking. Never symlink `node_modules`.

When work starts, set `in_progress`, add concise `## Tasks`, and record
`worktree_path`, `worktree_branch`, and exact `work_session_id`. Update the ticket
at checkpoints; remove stale tasks and keep experiments distinct from decisions.
Delegate bounded work when useful; verify the result.

## Verify and close

Check the evaluation gate with focused evidence and review the full diff. Record
failed or unavailable checks; they are not passes. Follow project delivery rules.
Get explicit user confirmation before closeout. For `done`, deliver, move the
session out, remove the worktree and branch, then record terminal metadata. If
delivery or cleanup fails, preserve resources and don't mark terminal. Archive
only terminal tickets.
