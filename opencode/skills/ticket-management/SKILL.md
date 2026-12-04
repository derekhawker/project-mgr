---
name: ticket-management
description: "Use when creating, clarifying, grooming, working, resuming, recovering, verifying, completing, cancelling, or archiving a Workspace ticket, or when a session has a workspace-ticket instruction."
---

# Ticket Management

Workspace tickets are Markdown files owned by the application, outside the
repository. The ticket is authoritative for status, scope, decisions, tasks, and
work-session ID. This is the only workflow skill for ticket work.

Use the Workspace's canonical ticket directory from session instructions. Never
create tickets in the repository or infer ticket identity from the repository or
UI selection. Read the canonical Markdown before acting.

## Route the request

- **Create or clarify:** [capture](references/capture.md) and
  [ticket-format](references/ticket-format.md). Preserve uncertainty; keep `draft`.
- **Groom:** [grooming](references/grooming.md) and the format.
- **Work, resume, verify, recover, complete, cancel, archive:** read
  [workflow](references/workflow.md) in full and the format. Loading this skill
  is not reading the workflow.
- **Investigation only** (research, review, discussion): no checkout, status
  change, or approval ceremony. Report findings and stop.

## Hard rules

1. **Gate before the first edit.** Before the first repository edit, build, test
   run, commit, or implementation subagent, complete "Start work" in the
   workflow. A user's "go ahead" or decisions on a `draft` ticket count as
   approval to start. Never edit the main checkout.
2. **Use OpenCode's tools for checkouts.** They run inside `execute`, so they are
   not in the normal tool list: `tools.opencode.worktree_create({ name })`,
   `worktree_list()`, `worktree_remove({ directory })`, and
   `session_move({ directory })`. Never `git worktree add`; never choose a path
   (OpenCode's `worktree.directory` decides; ignore "sibling directory" advice).
3. **Move the session to do active work.** After creating the worktree, call
   `session_move` into it, in its own `execute` call. The move lands at a later
   boundary, so until confirmed use absolute paths or `workdir` for every
   command. All editing, building, testing, and committing happens from that
   directory. Search, reading, and research need no move.
4. **Keep the ticket current.** After each round of user decisions, and at each
   checkpoint, reconcile status, `## Tasks`, and the recorded checkout in the
   ticket before replying.
5. **Stay inside approved scope.** Record discoveries; do not implement
   unapproved follow-ups. Never mark work done without its proof.
6. **Orchestrate; delegate bounded work to a cheap model.** Set the subagent
   `model` to `RDSec/luna` (or `RDSec/claude-haiku-aws` if unavailable); do not
   use the current session model for implementation delegation. See
   "Orchestration" in the workflow. The main session plans, keeps the ticket, and
   reviews.
7. **Do not end turns asking permission for an inferable next step.** Continue
   ready approved work; ask only for real decisions, blockers, or approvals.
