# Workspace Ticket Workflow

## Authority and location

Tickets are `<slug>.md` in the canonical Workspace ticket directory, outside the
repository; closed tickets move to `archived/<slug>.md`. The ticket owns status,
outcomes, scope, decisions, session ID, checkout, and a concise `## Tasks`
checklist. Keep notes to current state, material decisions, blockers, and
verification. Put evidence in tests or artifacts and reference it only when it
affects acceptance.

## Status lifecycle

- `draft`: captured or being groomed; not approved for execution.
- `in_progress`: approved work is underway.
- `blocked`: a recorded external blocker prevents progress; keep the last useful
  state and next step. Return to `in_progress` when resolved.
- `done`: approved work and required checks are complete.
- `cancelled`: abandoned; record the reason and disposition of completed and
  remaining work.

Status lives in the ticket Markdown. Return to `draft` if evidence requires
renewed grooming. The application displays status and does not change it; the
Work action does not change it either.

## Start work

Applies before the first edit, build, test run, commit, or implementation
subagent. Investigation-only turns (reading, searching, reproducing without
changing files) skip it. Reproducing a bug by running tests in main is not
investigation; implementation that an investigation prompt allows still passes
this gate.

1. **Approval.** Establish outcomes, scope, non-goals, and acceptance from the
   ticket, request, and available evidence. Give each ask a disposition (in
   scope, follow-up, needs clarification, or not applicable); don't drop one.
   Reuse prior decisions or a go-ahead only when they cover the bounded work;
   don't ask twice. Otherwise obtain approval before starting. Research tickets
   need a question and answer format. Experiment
   approval covers only the experiment.
2. **Reuse.** `worktree_list()`. If the ticket records a worktree and branch that
   exist, resume there: run steps 5–7. Reconcile the ticket's existing status,
   tasks, and approval with the actual checkout; preserve valid work and do not
   rewrite the approved scope.
3. **Create.** `worktree_create({ name })` with `name` = `<repo>-<ticket-slug>`
   (for example `project-mgr-ticket-sidebar`); add a disambiguating suffix only
   if taken. It leaves a detached HEAD at the main checkout's current HEAD,
   which may itself be a detached verification candidate or stale, so never
   build on it.
4. **Branch.** In the worktree: `git switch -c <ticket-slug> <base>`. The base is
   the project's policy; where it is silent, the local default branch (so a later
   fast-forward of it works), after `git fetch origin` and checking whether the
   remote is ahead. Project-mgr: local `main`.
5. **Move.** `session_move({ directory })` in its own `execute` call. It takes
   effect at the next safe boundary, not within that call or necessarily the
   rest of the turn. Until the move is confirmed, give every command an absolute
   path or `workdir` set to the worktree; never use relative paths or the
   original checkout.
6. **Verify.** Once moved (or using `git -C <worktree>` before): `git rev-parse
   --show-toplevel`, `git branch --show-current`, `git status`.
7. **Ticket.** For new work, set `status: in_progress` and write `## Tasks` from
   approved scope. For resumed work, reconcile existing tasks with approved
   outcomes and the actual checkout without discarding valid tasks or evidence.
   The app's observer may already have written `worktree_path` when
   `worktree_create` ran; check before writing, add the missing
   `worktree_branch`, and quote values. If a legacy `<slug>.todo` companion is
   linked, incorporate its relevant open tasks and blockers, then leave the
   companion unchanged. If any step fails, leave the ticket `draft` or `blocked`
   with the reason.

If edits already exist on the main checkout, inspect and preserve them. Do not
revert, move, or otherwise alter changes you did not make. If the work requires
moving or reapplying existing changes, ask before doing so. Never symlink
`node_modules`; install dependencies in the worktree.

A replacement session resumes from the recorded worktree and branch: compare
recorded progress with the actual diff and branch, and record its new exact
session ID as `work_session_id`. Resuming does not widen approved scope. The
application owns the session's `workspace-ticket` instruction entry (ticket
identity, path, status, directories); it holds no ticket body, so read the
canonical file for content.

## Execute

Follow the [ticket-management skill's research-first rule](../SKILL.md) when a
question arises. Work in coherent journeys; at checkpoints reconcile ticket
status, `## Tasks`, and the recorded checkout against approved outcomes and the
actual checkout, then continue the next ready task. Pause work that depends on an
unresolved material decision; ask about it and continue independent ready tasks.
Keep the ticket `in_progress` while approved work remains ready; return it to
`draft` only when its scope or acceptance needs renewed grooming. Add tasks for
open acceptance checks; completion requires every check to pass.
Record new decisions and defer affected out-of-scope work pending approval.

Triage review findings together; fix in-scope defects and record unrelated ideas
as follow-ups. After fixes, check affected behavior and review the fixes and
their impact. Preserve required final review and verification gates.

If two rounds uncover new substantive issues, reassess the design, acceptance
criteria, and test coverage before continuing. Do not treat the limit as
permission to leave defects unresolved.

Park unapproved ideas under `### Explore later` (or `### Follow-ups`,
`### Deferred`) inside `## Tasks`; the agent loops ignore those. Promote one
only after approval.

Checkpoint after approval, a material plan change, a blocker, a failed check that
changes readiness, each round of user decisions, and before stopping. Record net
state, not activity history.

### Orchestration

The main session is the orchestrator: it holds the plan and the ticket, makes
design decisions, and reviews results. Delegate bounded work to an inexpensive
model subagent. Prefer a Luna model, or another available low-cost model such as
Haiku. Do not use the current session model for implementation delegation. Good
candidates: mechanical edits, scoped implementation, test runs, searches,
inventories.

- Give each delegate: the worktree path (it must `cd` or use `workdir` there;
  subagents do not inherit the session move), the file scope, the expected
  result, and a proof command.
- Keep design choices, ambiguous work, and tiny edits in the main session.
- Delegate independent work in parallel. Verify returned work yourself
  (diff, tests) before treating it as done.
- Use a stronger model only for review or a problem a cheap model has failed.
- Project rules for review and tester agents still apply.
- Do not wait on a delegate for specs or other output you could write faster
  yourself.

## Verify (UI work)

For projects with a UI, test against an already-running live build that
hot-reloads; reuse it rather than starting another or restarting it. Skip this
section for projects without a UI.

1. When the work nears completion, commit the candidate in the ticket worktree.
2. Locate the main worktree (`git worktree list`) and confirm it is clean; if
   dirty, preserve its changes and ask only if switching would affect them.
3. Check out that exact commit in main, detached (`git checkout --detach
   <commit>`). The live build hot-reloads it. Never check out the ticket branch
   and never edit in main.
4. On each round of user feedback: fix and commit in the ticket worktree, then
   point main at the new commit. Repeat until accepted.
5. If the live build cannot show the candidate after its normal reload, stop and
   report the blocker; do not restart it or use another lane.
6. Record the verified commit and result in the ticket. A changed candidate needs
   re-verification before completion.

Committing the candidate on the ticket branch and checking it out in main are
part of approved ticket work; do not ask for separate approval.

Follow project instructions where they differ. Use a browser or other tools for
checks the environment allows, and record checks that could not run. A tool
limitation is not a pass, and an unavailable required check leaves the work
incomplete: record its impact and next action.

## Closeout

Obtain the user's explicit confirmation to begin (`/end-ticket` counts); it
covers the whole sequence, not each action.

For completion: finish required checks, verification, delivery, and cleanup
before closing. Follow project delivery instructions; assume a pull request flow
unless those instructions specify otherwise. If an unanticipated error or warning
arises, preserve the worktree and ticket and record the reason and next step.

Cleanup: use OpenCode's `session_move` and `worktree_remove` tools to move the
session out of the worktree and remove it. OpenCode creates and manages these
resources; if its tools do not work, fall back to Git. Delete the local branch
according to project policy. Record verification and any remaining-work
disposition, then persist `done` and a quoted RFC 3339 `completed_at` timestamp
for that transition together. When reopening a completed ticket, remove
`completed_at`; on a later completion, write the new transition time. Never
infer a missing historical completion time from file modification time.

For cancellation: record why work stopped, progress and evidence, and the
disposition of completed and remaining work; persist `cancelled`.

After a terminal status, add `archived_at` (quoted ISO 8601 date-time) to the
front matter and move the ticket to `archived/<slug>.md`. Never archive an
active ticket.
