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

- **Create or clarify:** follow [capture](references/capture.md) and
  [ticket-format](references/ticket-format.md); keep new tickets `draft` until
  scope and approval are clear.
- **Groom:** follow [grooming](references/grooming.md) and
  [ticket-format](references/ticket-format.md).
- **Work, resume, verify, recover, complete, cancel, archive:** follow
  [workflow](references/workflow.md) in full and
  [ticket-format](references/ticket-format.md).
- **Read-only investigation:** gather evidence and report; do not change status
  or checkout.

## Hard rules

1. Before the first repository edit, build, test, commit, or implementation
   delegation, complete **Start work** in the workflow. Reuse the user's go-ahead
   or prior decisions as approval for the bounded work.
2. Use OpenCode's worktree tools, not `git worktree add`; create the worktree at
   the tool-provided path and move the session into it before active work. Follow
   the workflow's exact sequence. Edit, build, and test there; use main for
   final verification. Follow project delivery rules; any other modification
   on main needs direct, specific user authorization.
3. Keep the canonical ticket current: after user decisions and at checkpoints,
   reconcile status, `## Tasks`, and the recorded checkout before replying. Stay
   in approved scope and do not mark work done without proof. Continue safe, ready work.
   Research before asking; ask only about unresolved material decisions,
   user-only blockers, or required authorization. Batch independent questions
   when practical.
4. The main session owns the plan, ticket, and review. Delegate bounded tasks
   appropriately and verify returned work; see **Orchestration** in the workflow.
