import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { insert, render } from "solid-js/web";
import { createNewWork } from "../src/features/new-work/createNewWork.ts";
import { proposeTicketFromSession } from "../src/services/workspaceTicketBatch.ts";
import { CreateTicketIdeaModal } from "../src/views/workspace/tickets/CreateTicketIdeaModal.tsx";

const tick = () => new Promise((resolve) => setTimeout(resolve, 0));
const button = (host, text) => [...host.querySelectorAll("button")].find((item) => item.textContent.trim().toLowerCase() === text.toLowerCase());
const input = (element, value) => {
  element.value = value;
  element.dispatchEvent(new Event("input", { bubbles: true }));
};

function setup(inferredWorkspace = "beta") {
  const host = document.createElement("div");
  document.body.append(host);
  const calls = [];
  const created = [];
  let setSession;
  const dispose = render(() => {
    const [session, updateSession] = createSignal(null);
    setSession = updateSession;
    const root = document.createElement("div");
    root.append(createNewWork({ owner: {}, activeSessionId: session }).menu());
    insert(root, createComponent(CreateTicketIdeaModal, {
      hideTrigger: true,
      openEvent: "open-ticket-from-session",
      sessionMode: true,
      workspaceSelector: true,
      workspaceGroups: () => [{ label: "Workspaces", options: [
        { value: "alpha", label: "Alpha" }, { value: "beta", label: "Beta" },
      ] }],
      onPropose: (sessionId, idea, startWork) => proposeTicketFromSession(async (command, args) => {
        calls.push({ command, args });
        return { workspaceId: inferredWorkspace, proposal: { title: "Proposed", body: "Body" } };
      }, sessionId, idea, startWork, "request-1"),
      onCreate: async (...args) => { created.push(args); return { ticket: { filename: "ticket.md" } }; },
    }));
    return root;
  }, host);
  return { host, calls, created, setSession, cleanup: () => { dispose(); host.remove(); } };
}

test("Create menu offers creating a ticket from the current session", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => createNewWork({ owner: {} }).menu(), host);
  try {
    await new Promise((resolve) => setTimeout(resolve, 0));
    const menu = host.querySelector("#new-work-menu details");
    assert.ok(menu);
    menu.open = true;
    assert.ok([...menu.querySelectorAll("button")].find(
      (button) => button.textContent.trim().toLowerCase() === "create from current session",
    ));
  } finally {
    dispose();
    host.remove();
  }
});

for (const startWork of [false, true]) {
  test(`session snapshot and corrected destination reach creation (startWork=${startWork})`, async () => {
    const view = setup();
    try {
      await tick();
      const action = button(view.host, "Create from current session");
      assert.equal(action.disabled, true);
      view.setSession("session-original");
      assert.equal(action.disabled, false);
      view.host.querySelector("#new-work-menu details").open = true;
      action.click();
      await tick();
      assert.ok(view.host.querySelector("dialog").open);
      view.setSession("session-other");
      window.dispatchEvent(new CustomEvent("open-ticket-from-session", { detail: { sessionId: "session-other" } }));
      input(view.host.querySelector("#ticket-idea"), "  Exact idea\ntext  ");
      if (startWork) view.host.querySelector('input[type="checkbox"]').click();
      button(view.host, "Generate proposal").click();
      await tick();
      assert.deepEqual(view.calls, [{ command: "workspace_ticket_proposal_from_session", args: { request: {
        sessionId: "session-original", idea: "  Exact idea\ntext  ", startWork, requestId: "request-1",
      } } }]);
      assert.deepEqual(view.created, [], "review must not create a ticket");
      const workspace = view.host.querySelector('[role="combobox"]');
      assert.equal(workspace.value, "Beta", "review shows the inferred destination");
      workspace.click();
      [...view.host.querySelectorAll('[role="option"]')].find((item) => item.textContent.trim() === "Alpha").click();
      input(view.host.querySelector("#ticket-title"), "Edited title");
      input(view.host.querySelector("#ticket-body"), "Edited body");
      button(view.host.querySelector("dialog"), startWork ? "Create and start work" : "Create ticket").click();
      await tick();
      assert.deepEqual(view.created, [["Edited title", "Edited body", startWork, "alpha"]]);
    } finally { view.cleanup(); }
  });
}

test("an unavailable inferred Workspace requires an explicit destination before creation", async () => {
  const view = setup("missing");
  try {
    await tick();
    view.setSession("session");
    button(view.host, "Create from current session").click();
    input(view.host.querySelector("#ticket-idea"), "An idea");
    button(view.host, "Generate proposal").click();
    await tick();
    const workspace = view.host.querySelector('[role="combobox"]');
    assert.equal(workspace.value, "");
    const create = button(view.host.querySelector("dialog"), "Create ticket");
    assert.equal(create.disabled, true);
    create.click();
    assert.deepEqual(view.created, []);
    workspace.click();
    [...view.host.querySelectorAll('[role="option"]')].find((item) => item.textContent.trim() === "Beta").click();
    assert.equal(create.disabled, false);
    create.click();
    await tick();
    assert.deepEqual(view.created, [["Proposed", "Body", false, "beta"]]);
  } finally { view.cleanup(); }
});
