# Workspace Ticket Workflow

## Ticket and status

The canonical Markdown ticket is the source of truth for scope, decisions,
status, tasks, evidence, checkout, and session. Keep it current; don't infer a
different ticket from the repository or UI.

- `draft`: an initial idea is captured, but its evaluation is not yet clear.
  Status describes idea maturity, not permission: it neither grants permission
  nor requires waiting. Follow the user's request and ordinary safety boundaries
  to investigate or experiment toward an evaluation gate.
- `in_progress`: useful work toward the outcome is underway, including a
  bounded experiment or implementation.
- `blocked`: an external dependency prevents useful progress; record what is
  needed and the next step. Return to `in_progress` when resolved.
- `done` / `cancelled`: work is complete / abandoned; preserve the result and
  disposition of anything unfinished.

Use the request and project rules to choose safe steps. Get authorization before
risking user data, live services, or irreversible changes.

## Explore, then evaluate

Read the ticket and request, then inspect the code, documentation, tests, and
diagnostics that can answer open questions. Don't ask for facts that inspection
can settle. When a small experiment, prototype, or focused test will teach more
than discussion, use it in the appropriate isolated checkout and explain what it
shows. Keep exploratory results distinct from accepted product behavior.

Use evidence to define an evaluation gate: state the observable outcome and how
to check it. A complete plan is not a prerequisite for discovery. Treat missing
details as investigation tasks; choose a bounded, evidence-supported approach.
Ask only when materially different outcomes or risks remain unresolved; continue
independent work meanwhile.

## Work and checkpoint

Follow repository checkout, implementation, test, review, and delivery rules.
Use OpenCode's worktree tools. On resume, verify the recorded path and branch
exist. If either is missing, locate the branch and inspect existing changes; if
uncertain, preserve state and report before editing. New
worktrees start detached; branch from the project base, not initial HEAD
(Project Manager: local `main` after `git fetch origin` and checking whether
origin is ahead). Move the session there; use absolute paths until confirmed,
then verify root, branch, and status.
Keep implementation out of `main` and preserve others' changes. Ask before
moving or reapplying changes from another checkout. Install worktree
dependencies; never symlink `node_modules`.

When active work begins, set `in_progress`, add concise `## Tasks`, and record
the `worktree_path`, `worktree_branch`, and exact `work_session_id` in the ticket.
Update `work_session_id` when replacing the session. Carry open legacy `.todo`
tasks/blockers; leave companion files unchanged.
On resume, compare ticket status, tasks, checkout, and progress with the actual
branch and diff; preserve valid work and evidence.

At checkpoints, update ticket outcomes, decisions, evidence, blockers, next
steps, and tasks; remove obsolete steps and leave unrelated ideas as follow-ups.

Delegate bounded work when useful; state checkout, scope, result, and proof,
then verify the result.

## Verify and close

Check the evaluation gate with focused tests or other evidence appropriate to
the change. Review the complete diff against the ticket and project rules. A
failed or unavailable required check is not a pass; record its impact and next
step. Follow project instructions for any required manual verification and
delivery.

Get the user's explicit confirmation before closeout; it covers delivery and
cleanup. Complete evaluation and required checks; for cancellation, record why
and what remains. For `done`, deliver. Then move the session out with
`session_move`, remove the ticket worktree with `worktree_remove`, and delete its
branch per project policy. If delivery or cleanup fails, preserve the ticket and
resources and report why; don't mark it terminal. Then persist terminal status
and metadata: write `completed_at` with `done`, clearing it if reopened. Archive
only terminal tickets: set quoted ISO 8601 `archived_at` and move to
`archived/<slug>.md`.
