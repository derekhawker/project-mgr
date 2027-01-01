# Workspace Ticket Workflow

## Status and safety

Keep the canonical ticket current. `draft` means evaluation is open, not that
work must wait; `in_progress` means useful work is underway; `blocked` records an
external dependency; `done` / `cancelled` preserve the outcome. Follow the request
and project rules. Get authorization before risking user data, live services, or
irreversible changes.

## Checkout and checkpoints

For a draft proposal, investigate the request and current behavior, clarify
unclear requirements from available evidence, and consult relevant project and
reference documents. Explore workable approaches and recommend a concrete
solution with an observable evaluation gate. Compare alternatives and recommend
technology when they help resolve the proposal; explain why the direction fits
the evidence. Identify choices that genuinely require the user's intent,
judgment, or authorization; resolve routine design details yourself. Keep
exploring before the approach checkpoint rather than asking the user to design
the solution.

Use the ticket worktree and branch; never implement on `main`. On resume, compare
ticket metadata with the checkout and diff. If path or branch is missing, locate
the branch and inspect changes before editing; if state is uncertain or missing,
preserve it and report before editing. Start from the current project base (check
remote divergence); new worktrees start detached. Move the session, then verify
root, branch, and status. Preserve other changes; don't transfer them without
asking. Install worktree dependencies; never symlink `node_modules`. If code
navigation indexing is available, initialize the worktree's index for its
languages before exploring code (for CodeSitter:
`codesitter index --path . --force --lang <project languages>`).

When work starts, set `in_progress`, add concise `## Tasks`, and record
`worktree_path`, `worktree_branch`, and exact `work_session_id`. Update the
session ID when replacing a session; carry open legacy `.todo` tasks/blockers
forward without changing companion files. Update the ticket at checkpoints;
remove stale tasks and keep experiments distinct from decisions. Delegate
bounded work when useful; verify the result.

## User checkpoints

Pause twice during active work:

These checkpoints build shared understanding of the intended work and its
result; they are not meant to narrow exploration or prescribe the eventual
output.

1. **Approach:** once discovery supports a workable direction and before
   implementation, summarize the intended outcome, clarified scope, proposed
   direction, and how success will be evaluated. Include meaningful alternatives,
   relevant technology choices, and genuinely user-owned decisions where they
   help explain the proposal. Ask the user to correct or confirm that the
   outcome, scope, and direction match their intent. Do not treat sign-off as
   approval of every implementation detail; continue resolving those details as
   evidence emerges. Do not implement until the user signs off on the proposal.
2. **Implementation completion:** after implementation and any needed checks,
   summarize what changed and the evidence, then ask the user to verify and
   explicitly approve completion before code review or closeout. After approval,
   run one code-review round on the approved work. Handle actionable findings
   and commit-level closeout validation autonomously, then revalidate without
   seeking approval again; report any findings that remain unresolved instead of
   scheduling another review round. Reopen discussion only for a material change
   in scope, approach, risk, or required authorization.

## Verify and close

Check the evaluation gate with focused evidence, testing only when needed, and
inspect the full diff. Record failed or unavailable checks; they are not passes.
Follow project delivery rules.
Compare the ticket's original idea with its findings and decisions, and review
user corrections from the work. Capture reusable lessons in the project's
scoped rules when appropriate. Ticket differences are leads, not automatic
rules: distinguish task-specific decisions from guidance for future work, and
omit private session content.
For `done`, proceed to delivery after the completion checkpoint and the single
code-review round, once checks pass and actionable findings are resolved. Report
any unresolved findings; if one is material, reopen discussion rather than
scheduling another review round. Ask earlier only for an unresolved material
decision or required authorization.
For `cancelled`, record why and what remains. For either terminal status, move
the session out and remove the worktree and branch; set `completed_at` only for
`done` (clear it if reopened). If delivery or cleanup fails, preserve resources
and don't mark terminal. Archive only terminal tickets; set `archived_at` when
moving the file to `archived/<slug>.md`.
