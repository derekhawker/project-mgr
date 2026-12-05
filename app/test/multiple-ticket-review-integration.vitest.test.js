import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent } from "solid-js";
import { render } from "solid-js/web";
import { createTicketBatch, proposeTicketBatch } from "../src/services/workspaceTicketBatch.ts";
import { CreateTicketsModal } from "../src/views/workspace/tickets/CreateTicketsModal.tsx";

const tick = () => new Promise((resolve) => setTimeout(resolve, 0));
const button = (host, label) => [...host.querySelectorAll("button")].find((item) => item.textContent.trim() === label);
const tickets = ["First", "Second"].map((title, i) => ({ title, filename: `${i}.md`, content: `# ${title}`, status: "draft", hasWorkSession: false, opencodeStatus: null, projectLabel: null, modifiedAt: 0, archivedAt: null }));
const entry = (ticket, extra = {}) => ({ ticket, investigationSessionId: null, investigationStarted: false, investigationFailureStage: null, investigationFailureMessage: null, investigationSessionBound: null, ...extra });
const result = (created, extra = {}) => ({ created, failedIndex: null, saveError: null, startBlocked: null, ...extra });

async function setup(createResponses) {
  const calls = [];
  const navigation = [];
  const invoke = async (command, args) => {
    calls.push({ command, args });
    if (command === "workspace_ticket_proposal_batch") return { status: "success", tickets: tickets.map(({ title }) => ({ title, body: `${title} body` })) };
    const response = createResponses.shift();
    if (response instanceof Error) throw response;
    return response;
  };
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => createComponent(CreateTicketsModal, {
    workspaceId: () => "workspace",
    onProposeBatch: (idea, workspace) => proposeTicketBatch(invoke, workspace, idea),
    onCreateBatch: (drafts, workspace, saved) => createTicketBatch(invoke, workspace, drafts, saved),
    onTicketsCreated: (created, workspace) => navigation.push({ created, workspace }),
  }), host);
  button(host, "Create multiple tickets…").click();
  const idea = host.querySelector("textarea");
  idea.value = "Capture both tasks";
  idea.dispatchEvent(new Event("input", { bubbles: true }));
  button(host, "Review proposals").click();
  await tick();
  host.querySelector('input[type="checkbox"]').click();
  return { host, calls, navigation, cleanup: () => { dispose(); host.remove(); } };
}

test("partial save stays in review and retry returns all saved tickets to their Workspace", async () => {
  const view = await setup([
    result([entry(tickets[0])], { failedIndex: 1, saveError: "Disk full" }),
    result(tickets.map((ticket) => entry(ticket))),
  ]);
  try {
    button(view.host, "Create tickets").click();
    await tick();
    assert.deepEqual(view.navigation, []);
    assert.ok(view.host.querySelector("dialog").open);
    assert.match(view.host.textContent, /No work was started.*Disk full/s);
    assert.match(view.host.textContent, /Saved tickets: First/);
    button(view.host, "Create tickets").click();
    await tick();
    const requests = view.calls.filter(({ command }) => command === "workspace_ticket_create_batch").map(({ args }) => args.request);
    assert.deepEqual(requests[1].tickets.map(({ title }) => title), ["Second"]);
    assert.deepEqual(requests[1].previouslySaved, [{ filename: "0.md", content: "# First", startInvestigation: true }]);
    assert.deepEqual(view.navigation, [{ created: tickets, workspace: "workspace" }]);
    assert.equal(view.host.querySelector("dialog").open, false);
  } finally { view.cleanup(); }
});

test("command failure retains review and retries without navigating", async () => {
  const view = await setup([new Error("Connection lost"), result(tickets.map((ticket) => entry(ticket)))]);
  try {
    button(view.host, "Create tickets").click();
    await tick();
    assert.deepEqual(view.navigation, []);
    assert.match(view.host.textContent, /Connection lost/);
    assert.equal(view.host.querySelector("#batch-title-0").value, "First");
    button(view.host, "Create tickets").click();
    await tick();
    assert.deepEqual(view.navigation, [{ created: tickets, workspace: "workspace" }]);
  } finally { view.cleanup(); }
});

test("individual start failure exposes unbound session ID without retrying saved tickets", async () => {
  const view = await setup([result([
    entry(tickets[0]),
    entry(tickets[1], { investigationFailureStage: "prompt_submission", investigationFailureMessage: "Session not bound; recover it before retrying.", investigationSessionId: "ses_recover", investigationSessionBound: false }),
  ])]);
  try {
    button(view.host, "Create tickets").click();
    await tick();
    assert.deepEqual(view.navigation, []);
    assert.ok(view.host.querySelector("dialog").open);
    assert.match(view.host.textContent, /Second:.*not bound.*ses_recover/s);
    assert.match(view.host.textContent, /Saved tickets: First, Second/);
    assert.equal(button(view.host, "Create tickets"), undefined);
  } finally { view.cleanup(); }
});
