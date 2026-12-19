---
name: ticket-management
description: "Use when creating, clarifying, grooming, working, resuming, recovering, verifying, completing, cancelling, or archiving a Workspace ticket, or when a session has a workspace-ticket instruction."
---

# Ticket Management

Workspace tickets are application-owned Markdown outside the repository. The
canonical ticket is authoritative for its identity, status, decisions, tasks,
checkout, and session. Use the ticket directory and session from the
`workspace-ticket` instruction; don't infer another ticket from UI or repository.

## Start with the idea

Read the ticket and request, then make useful progress. A `draft` is an initial
idea whose evaluation is not yet clear—not a stop sign or a demand for a finished
spec. Inspect relevant code and guidance; try a bounded experiment, prototype,
or test when useful. Use what you learn to define an evaluation gate. Draft
describes idea maturity; it neither grants nor withholds permission. Follow the
request and ordinary safety boundaries; don't treat exploration as acceptance.
Resolve routine scope and approach from evidence instead of turning missing
details into blockers. Choose a bounded, reversible option and record it. Ask
only when materially different outcomes or risks remain unresolved.

Record findings in the ticket; distinguish experiments from accepted outcomes.

## Ticket workflows

- Capture/clarify: [capture](references/capture.md) and
  [format](references/ticket-format.md).
- Groom: [grooming](references/grooming.md).
- Work, resume, recover, verify, or close: [workflow](references/workflow.md).
- Read-only request: report findings without changing ticket, status, or checkout.
- The main session owns scope, decisions, the ticket, and review. Delegate
  bounded work and verify its result.
