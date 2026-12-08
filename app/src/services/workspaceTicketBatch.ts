import { invokeCommand } from "./commandContract.ts";

export function proposeTicketFromSession(invoke, sessionId, idea, startWork, requestId = undefined) {
  return invokeCommand(invoke, "workspace_ticket_proposal_from_session", {
    request: { sessionId, idea, startWork, ...(requestId ? { requestId } : {}) },
  });
}

export function proposeTicketBatch(invoke, workspaceId, idea, multiple = true, startWork = false, requestId = undefined) {
  return invokeCommand(invoke, "workspace_ticket_proposal_batch", {
    request: { workspaceId, idea, multiple, startWork, ...(requestId ? { requestId } : {}) },
  });
}

export async function proposeSingleTicket(invoke, workspaceId, idea, startWork, requestId = undefined) {
  const result = await proposeTicketBatch(invoke, workspaceId, idea, false, startWork, requestId);
  if (result.status === "insufficient_information") {
    throw new Error(`More information is needed: ${result.reason}`);
  }
  if (result.status !== "success" || result.tickets?.length !== 1) {
    throw new Error("OpenCode returned malformed or invalid proposal JSON.");
  }
  return result.tickets[0];
}

// Save through the batch path, but leave startup to the existing interactive
// single-ticket Work flow. Starting here too would submit the prompt twice.
export async function createSingleTicket(invoke, workspaceId, title, body) {
  const result = await createTicketBatch(invoke, workspaceId, [
    { title, body, startInvestigation: false },
  ]);
  if (result.error || result.remaining.length || result.created.length !== 1) {
    const error = new Error(result.error || "The ticket could not be saved.");
    error.incompleteFilename = result.incompleteFilename;
    throw error;
  }
  return { ticket: result.created[0], startBlocked: result.startBlocked };
}

// Keep the earlier saved prefix out of the new-ticket input on retries.
export async function createTicketBatch(invoke, workspaceId, tickets, saved = []) {
  const previouslySaved = saved.map(({ ticket, startInvestigation }) => ({
    filename: ticket.filename,
    content: ticket.content,
    startInvestigation,
  }));
  const result = await invokeCommand(invoke, "workspace_ticket_create_batch", {
    request: { workspaceId, tickets, previouslySaved },
  });
  const created = result.created.slice(saved.length).map((item) => item.ticket);
  const remaining = result.failedIndex == null ? [] : tickets.slice(result.failedIndex);
  const startFailures = result.created
    .filter((item) => item.investigationFailureStage)
    .map((item) => ({
      title: item.ticket.title,
      error: `${item.investigationFailureMessage ?? item.investigationFailureStage}${item.investigationSessionId ? ` Session ID: ${item.investigationSessionId}.` : ""}`,
    }));
  if (result.startBlocked) {
    startFailures.push({ title: "Investigations", error: result.startBlocked });
  }
  return { created, remaining, error: result.saveError, startFailures, startBlocked: result.startBlocked, ...(result.incompleteFilename ? { incompleteFilename: result.incompleteFilename } : {}) };
}
