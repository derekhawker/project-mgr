import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent } from "solid-js";
import { render } from "solid-js/web";
import { createTicketBatch, proposeTicketBatch } from "../src/services/workspaceTicketBatch.ts";
import { CreateTicketsModal } from "../src/views/workspace/tickets/CreateTicketsModal.tsx";

const tick = () => new Promise((resolve) => setTimeout(resolve, 0));
const button = (host, text) => [...host.querySelectorAll("button")].find((item) => item.textContent.trim() === text);
const input = (element, value) => {
  element.value = value;
  element.dispatchEvent(new Event("input", { bubbles: true }));
};
const checkbox = (host, label) => [...host.querySelectorAll("label")]
  .find((item) => item.textContent.trim() === label)?.querySelector('input[type="checkbox"]');

test("review identifies an invalid ticket even when another ticket is selected", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => createComponent(CreateTicketsModal, {
    workspaceId: () => "workspace",
    onProposeBatch: async () => ({ status: "success", tickets: [
      { title: "First", body: "First body" }, { title: "Second", body: "Second body" },
    ] }),
  }), host);
  try {
    button(host, "Create multiple tickets…").click();
    input(host.querySelector("textarea"), "Two tasks");
    button(host, "Review proposals").click();
    await tick();
    input(host.querySelector('textarea[id^="batch-body-"]'), " ");
    button(host, "Second").click();
    assert.ok(button(host, "First (Needs attention)"));
    assert.match(host.textContent, /Complete the title and Markdown body/);
    assert.equal(button(host, "Create tickets").disabled, true);
    button(host, "First (Needs attention)").click();
    input(host.querySelector('textarea[id^="batch-body-"]'), "Restored");
    assert.equal(button(host, "Create tickets").disabled, false);
    assert.ok(button(host, "First"));
  } finally { dispose(); host.remove(); }
});

test("review switches between proposals while retaining edits and independent start choices", async () => {
  const calls = [];
  const invoke = async (command, args) => {
    calls.push({ command, args });
    if (command === "workspace_ticket_proposal_batch") return { status: "success", tickets: [
      { title: "First", body: "First body" }, { title: "Second", body: "Second body" },
    ] };
    return { created: [], failedIndex: 0, saveError: "Disk full", startBlocked: null };
  };
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => createComponent(CreateTicketsModal, {
    workspaceId: () => "workspace",
    onProposeBatch: (idea, workspace) => proposeTicketBatch(invoke, workspace, idea),
    onCreateBatch: (drafts, workspace, saved) => createTicketBatch(invoke, workspace, drafts, saved),
  }), host);
  try {
    button(host, "Create multiple tickets…").click();
    input(host.querySelector("textarea"), "Two tasks");
    button(host, "Review proposals").click();
    await tick();
    assert.ok(button(host, "First"));
    assert.ok(button(host, "Second"));
    assert.equal(button(host, "First").getAttribute("aria-pressed"), "true");
    input(host.querySelector('input[id^="batch-title-"]'), "First edited");
    input(host.querySelector('textarea[id^="batch-body-"]'), "First edited body");
    checkbox(host, "Start all tickets").click();
    button(host, "Second").click();
    assert.equal(button(host, "Second").getAttribute("aria-pressed"), "true");
    assert.equal(host.querySelector('input[id^="batch-title-"]').value, "Second");
    input(host.querySelector('textarea[id^="batch-body-"]'), "Second edited body");
    checkbox(host, "Start work").click();
    assert.equal(checkbox(host, "Start all tickets").checked, false);
    button(host, "First edited").click();
    assert.equal(host.querySelector('textarea[id^="batch-body-"]').value, "First edited body");
    assert.equal(checkbox(host, "Start work").checked, true);
    button(host, "Create tickets").click();
    await tick();
    const request = calls.find(({ command }) => command === "workspace_ticket_create_batch").args.request;
    assert.deepEqual(request.tickets.map(({ title, body, startInvestigation }) => ({ title, body, startInvestigation })), [
      { title: "First edited", body: "First edited body", startInvestigation: true },
      { title: "Second", body: "Second edited body", startInvestigation: false },
    ]);
    assert.match(host.textContent, /Disk full/);
  } finally { dispose(); host.remove(); }
});

test("partial-save review can select saved and remaining tickets without resaving the saved ticket", async () => {
  const calls = [];
  const savedTicket = { title: "First", filename: "first.md", content: "# First", status: "draft", hasWorkSession: false, opencodeStatus: null, projectLabel: null, modifiedAt: 0, archivedAt: null };
  const entry = (ticket) => ({ ticket, investigationSessionId: null, investigationStarted: false, investigationFailureStage: null, investigationFailureMessage: null, investigationSessionBound: null });
  const invoke = async (command, args) => {
    calls.push({ command, args });
    if (command === "workspace_ticket_proposal_batch") return { status: "success", tickets: [
      { title: "First", body: "First body" }, { title: "Second", body: "Second body" },
    ] };
    if (calls.filter((call) => call.command === "workspace_ticket_create_batch").length === 1) {
      return { created: [entry(savedTicket)], failedIndex: 1, saveError: "Disk full", startBlocked: null };
    }
    return { created: [entry(savedTicket), entry({ ...savedTicket, title: "Second", filename: "second.md" })], failedIndex: null, saveError: null, startBlocked: null };
  };
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => createComponent(CreateTicketsModal, {
    workspaceId: () => "workspace",
    onProposeBatch: (idea, workspace) => proposeTicketBatch(invoke, workspace, idea),
    onCreateBatch: (drafts, workspace, saved) => createTicketBatch(invoke, workspace, drafts, saved),
  }), host);
  try {
    button(host, "Create multiple tickets…").click();
    input(host.querySelector("textarea"), "Two tasks");
    button(host, "Review proposals").click();
    await tick();
    checkbox(host, "Start all tickets").click();
    button(host, "Create tickets").click();
    await tick();
    assert.match(host.textContent, /No work was started.*Disk full/s);
    assert.ok(button(host, "First (saved)"));
    assert.ok(button(host, "Second"));
    button(host, "First (saved)").click();
    assert.equal(host.querySelector('input[id^="batch-title-"]'), null);
    checkbox(host, "Start work").click();
    assert.equal(checkbox(host, "Start all tickets").checked, false);
    button(host, "Second").click();
    assert.equal(host.querySelector('input[id^="batch-title-"]').value, "Second");
    assert.equal(checkbox(host, "Start work").checked, true);
    button(host, "Create tickets").click();
    await tick();
    const requests = calls.filter(({ command }) => command === "workspace_ticket_create_batch").map(({ args }) => args.request);
    assert.deepEqual(requests[1].tickets.map(({ title }) => title), ["Second"]);
    assert.deepEqual(requests[1].previouslySaved, [{ filename: "first.md", content: "# First", startInvestigation: false }]);
    assert.equal(requests[1].tickets[0].startInvestigation, true);
  } finally { dispose(); host.remove(); }
});
