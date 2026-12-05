import assert from "node:assert/strict";
import test from "node:test";
import { createSingleTicket, createTicketBatch, proposeSingleTicket, proposeTicketBatch } from "../src/services/workspaceTicketBatch.ts";
import { invokeBrowserFixture } from "../src/fixtures/browserFixture.ts";

const drafts = [
  { title: "First", body: "First body", startInvestigation: true },
  { title: "Second", body: "Second body", startInvestigation: false },
  { title: "Third", body: "Third body", startInvestigation: true },
];
const tickets = drafts.map((draft, index) => ({
  filename: `${index + 1}.md`, title: draft.title, content: `# ${draft.title}`,
  status: "draft", hasWorkSession: false, opencodeStatus: null,
  projectLabel: null, modifiedAt: 0, archivedAt: null,
}));
const result = (created, overrides = {}) => ({
  created: created.map((ticket) => ({ ticket, investigationSessionId: null, investigationStarted: false, investigationFailureStage: null, investigationFailureMessage: null, investigationSessionBound: null })),
  failedIndex: null, saveError: null, startBlocked: null, ...overrides,
});

test("single proposal uses list contract and carries start intent", async () => {
  const calls = [];
  const invoke = async (...args) => { calls.push(args); return { status: "success", tickets: [{ title: "First", body: "Body" }] }; };
  assert.deepEqual(await proposeSingleTicket(invoke, "ws-1", "idea", true), { title: "First", body: "Body" });
  assert.deepEqual(calls[0][1].request, { workspaceId: "ws-1", idea: "idea", multiple: false, startWork: true });
  await assert.rejects(() => proposeSingleTicket(async () => ({ status: "insufficient_information", reason: "Need details" }), "ws-1", "idea", false), /Need details/);
});

test("single creation saves as a batch without starting a duplicate session", async () => {
  const calls = [];
  const invoke = async (...args) => { calls.push(args); return result([tickets[0]]); };
  assert.deepEqual(await createSingleTicket(invoke, "ws-1", "First", "Body"), { ticket: tickets[0], startBlocked: null });
  assert.deepEqual(calls[0][1].request.tickets, [{ title: "First", body: "Body", startInvestigation: false }]);
  await assert.rejects(() => createSingleTicket(async () => result([], { failedIndex: 0, saveError: "Disk full" }), "ws-1", "First", "Body"), /Disk full/);
});

test("single save retains a post-save start block rather than offering a retry", async () => {
  const actual = await createSingleTicket(async () => result([tickets[0]], {
    startBlocked: "The saved ticket changed; no work was started.",
  }), "ws-1", "First", "Body");
  assert.equal(actual.ticket.filename, tickets[0].filename);
  assert.match(actual.startBlocked, /changed/);
});

test("batch sends the exact reviewed drafts and maps successful creations", async () => {
  const calls = [];
  const invoke = async (...args) => { calls.push(args); return result(tickets); };
  const actual = await createTicketBatch(invoke, "ws-1", drafts, []);
  assert.deepEqual(calls, [["workspace_ticket_create_batch", {
    request: { workspaceId: "ws-1", tickets: drafts, previouslySaved: [] },
  }]]);
  assert.deepEqual(actual.created, tickets);
  assert.deepEqual(actual.remaining, []);
  assert.ok(!actual.error);
  assert.deepEqual(actual.startFailures, []);
});

test("partial saves retry only the unsaved suffix while retaining saved content and selections", async () => {
  const calls = [];
  const invoke = async (...args) => {
    calls.push(args);
    return calls.length === 1
      ? result([tickets[0]], { failedIndex: 1, saveError: "Disk full" })
      : result(tickets);
  };
  const first = await createTicketBatch(invoke, "ws-1", drafts, []);
  assert.deepEqual(first.created, [tickets[0]]);
  assert.deepEqual(first.remaining, drafts.slice(1));
  assert.match(String(first.error), /Disk full/);
  const saved = [{ ticket: tickets[0], startInvestigation: true }];
  const second = await createTicketBatch(invoke, "ws-1", first.remaining, saved);
  assert.deepEqual(calls[1], ["workspace_ticket_create_batch", { request: {
    workspaceId: "ws-1", tickets: drafts.slice(1),
    previouslySaved: [{ filename: tickets[0].filename, content: tickets[0].content, startInvestigation: true }],
  } }]);
  assert.deepEqual(second.created, tickets.slice(1));
  assert.deepEqual(second.remaining, []);
});

test("failure at the first save leaves the whole batch available for retry", async () => {
  const actual = await createTicketBatch(async () => result([], {
    failedIndex: 0, saveError: "Permission denied",
  }), "ws-1", drafts, []);
  assert.deepEqual(actual.created, []);
  assert.deepEqual(actual.remaining, drafts);
  assert.match(String(actual.error), /Permission denied/);
  assert.deepEqual(actual.startFailures, []);
});

test("individual investigation failures do not make saved tickets retryable", async () => {
  const response = result(tickets);
  response.created[0].investigationFailureStage = "session_creation";
  response.created[2].investigationFailureStage = "prompt_submission";
  response.created[2].investigationFailureMessage = "Session not bound; recover it before retrying.";
  response.created[2].investigationSessionId = "ses_retained";
  response.created[2].investigationSessionBound = false;
  const actual = await createTicketBatch(async () => response, "ws-1", drafts, []);
  assert.deepEqual(actual.created, tickets);
  assert.deepEqual(actual.remaining, []);
  assert.equal(actual.startFailures.length, 2);
  assert.match(actual.startFailures[1].error, /not bound.*ses_retained/);
});

test("blocked starts after all saves are reported without retrying saved tickets", async () => {
  const actual = await createTicketBatch(async () => result(tickets, {
    startBlocked: "A saved ticket changed; no investigations were started.",
  }), "ws-1", drafts, []);
  assert.deepEqual(actual.created, tickets);
  assert.deepEqual(actual.remaining, []);
  assert.ok(actual.startFailures.length >= 1);
  assert.match(JSON.stringify(actual.startFailures), /changed|blocked|no investigations/i);
});

test("browser fixture supports batch proposals and creation", async () => {
  const proposal = await proposeTicketBatch(invokeBrowserFixture, "fixture-workspace", "Two ideas");
  assert.equal(proposal.status, "success");
  assert.equal(proposal.tickets.length, 2);
  const reviewed = proposal.tickets.map((ticket) => ({ ...ticket, startInvestigation: false }));
  const created = await createTicketBatch(invokeBrowserFixture, "fixture-workspace", reviewed, []);
  assert.equal(created.created.length, 2);
  assert.deepEqual(created.remaining, []);
});
