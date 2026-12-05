import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { CreateTicketsModal } from "../src/views/workspace/tickets/CreateTicketsModal.tsx";

const tick = () => new Promise((resolve) => setTimeout(resolve, 0));
const button = (host, label) =>
  [...host.querySelectorAll("button")].find((item) => item.textContent.trim() === label);

test("first save failure keeps reviewed edits and workspace across close", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  let workspace = "original";
  const dispose = render(() => createComponent(CreateTicketsModal, {
    workspaceId: () => workspace,
    onProposeBatch: async () => ({ status: "success", tickets: [{ title: "Original", body: "Body" }] }),
    onCreateBatch: async (items) => ({ created: [], remaining: items, error: "Unavailable" }),
  }), host);
  try {
    button(host, "Create multiple tickets…").click();
    const idea = host.querySelector("textarea");
    idea.value = "Initial idea";
    idea.dispatchEvent(new Event("input", { bubbles: true }));
    button(host, "Review proposals").click();
    await tick();
    const title = host.querySelector("#batch-title-0");
    title.value = "Reviewed title";
    title.dispatchEvent(new Event("input", { bubbles: true }));
    button(host, "Create tickets").click();
    await tick();
    button(host, "Cancel").click();
    workspace = "other";
    button(host, "Create multiple tickets…").click();
    assert.equal(host.querySelector("#batch-title-0").value, "Reviewed title");
    assert.match(host.textContent, /Workspace: original/);
    assert.match(host.textContent, /Unavailable/);
    assert.ok(button(host, "Discard unsaved proposals…"));
  } finally {
    dispose();
    host.remove();
  }
});

test("partial save retains only unsaved tickets for retry", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  const calls = [];
  const notifications = [];
  const dispose = render(
    () => createComponent(CreateTicketsModal, {
      workspaceId: () => "workspace",
      onProposeBatch: async () => ({ status: "success", tickets: [
        { title: "First", body: "First body" },
        { title: "Second", body: "Second body" },
      ] }),
      onCreateBatch: async (items, workspace, saved) => {
        calls.push({ items: items.map (item => ({ ...item })), workspace, saved });
        if (calls.length === 1) return {
          created: [{ title: "First" }], remaining: [items[1]], error: "Save failed",
        };
        return { created: [{ title: "Second" }], remaining: [] };
      },
      onTicketsCreated: (created) => notifications.push(created),
    }),
    host,
  );
  try {
    button(host, "Create multiple tickets…").click();
    const idea = host.querySelector("textarea");
    idea.value = "Capture both ideas";
    idea.dispatchEvent(new Event("input", { bubbles: true }));
    button(host, "Review proposals").click();
    await tick();
    host.querySelector('input[type="checkbox"]').click();
    button(host, "Create tickets").click();
    await tick();
    assert.match(host.textContent, /No work was started/);
    assert.deepEqual(notifications, [], "partial saves must not navigate away from recovery");
    assert.match(host.textContent, /Saved tickets: First/);
    assert.equal(host.querySelector("#batch-title-0").value, "Second");
    assert.equal(button(host, "Back"), undefined);
    const checkboxes = [...host.querySelectorAll('input[type="checkbox"]')];
    assert.equal(checkboxes[0].checked, true);
    checkboxes[0].click();
    assert.equal(checkboxes[1].checked, false, "clear all includes unsaved tickets");
    button(host, "First (saved)").click();
    const savedCheckbox = host.querySelectorAll('input[type="checkbox"]')[1];
    assert.equal(savedCheckbox.checked, false, "clear all includes saved tickets");
    savedCheckbox.click();
    assert.equal(checkboxes[0].checked, false, "saved ticket can be selected independently");
    button(host, "Create tickets").click();
    await tick();
    assert.deepEqual(calls.map(({ items }) => items.map((item) => item.title)), [
      ["First", "Second"], ["Second"],
    ]);
    assert.deepEqual(calls[1].saved, [
      { ticket: { title: "First" }, startInvestigation: true },
    ]);
    assert.equal(calls[1].items[0].startInvestigation, false);
    assert.deepEqual(notifications.map((items) => items.map((item) => item.title)), [["First", "Second"]]);
  } finally {
    dispose();
    host.remove();
  }
});

test("repeated partial saves preserve every earlier start selection", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  const calls = [];
  const dispose = render(
    () => createComponent(CreateTicketsModal, {
      workspaceId: () => "workspace",
      onProposeBatch: async () => ({ status: "success", tickets: [
        { title: "First", body: "A" },
        { title: "Second", body: "B" },
        { title: "Third", body: "C" },
      ] }),
      onCreateBatch: async (items, workspace, saved) => {
        calls.push({ items: items.map((item) => ({ ...item })), saved: [...saved] });
        return {
          created: [{ title: items[0].title }],
          remaining: items.slice(1),
          error: items.length > 1 ? "Save failed" : undefined,
        };
      },
    }),
    host,
  );
  try {
    button(host, "Create multiple tickets…").click();
    const idea = host.querySelector("textarea");
    idea.value = "Capture three ideas";
    idea.dispatchEvent(new Event("input", { bubbles: true }));
    button(host, "Review proposals").click();
    await tick();
    host.querySelector('input[type="checkbox"]').click();
    for (let attempt = 0; attempt < 3; attempt++) {
      button(host, "Create tickets").click();
      await tick();
    }
    assert.deepEqual(calls.map(({ items }) => items.map((item) => item.title)), [
      ["First", "Second", "Third"], ["Second", "Third"], ["Third"],
    ]);
    assert.deepEqual(calls[2].saved, [
      { ticket: { title: "First" }, startInvestigation: true },
      { ticket: { title: "Second" }, startInvestigation: true },
    ]);
  } finally {
    dispose();
    host.remove();
  }
});

test("cannot dismiss the dialog while ticket creation is pending", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  let finish;
  const dispose = render(
    () => createComponent(CreateTicketsModal, {
      workspaceId: () => "workspace",
      onProposeBatch: async () => ({ status: "success", tickets: [
        { title: "First", body: "A" },
      ] }),
      onCreateBatch: () => new Promise((resolve) => { finish = resolve; }),
    }),
    host,
  );
  try {
    button(host, "Create multiple tickets…").click();
    const idea = host.querySelector("textarea");
    idea.value = "Capture an idea";
    idea.dispatchEvent(new Event("input", { bubbles: true }));
    button(host, "Review proposals").click();
    await tick();
    button(host, "Create tickets").click();
    assert.equal(button(host, "Cancel").disabled, true);
    host.querySelector('button[aria-label="Close dialog"]').click();
    assert.ok(host.querySelector("dialog").open);
    finish({ created: [], remaining: [{ title: "First", body: "A" }], error: "Save failed" });
    await tick();
    assert.match(host.textContent, /No work was started/);
    assert.equal(button(host, "Cancel").disabled, false);
  } finally {
    dispose();
    host.remove();
  }
});

test("persistent dialog recovers a pending partial save across navigation and acknowledges start failures", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  let finish;
  const calls = [];
  const notifications = [];
  const dispose = render(() => createComponent(CreateTicketsModal, {
    hideTrigger: true, openEvent: "test-open-batch", workspaceSelector: true,
    onProposeBatch: async () => ({ tickets: [
      { title: "First", body: "A" }, { title: "Second", body: "B" },
    ] }),
    onCreateBatch: (items, workspace, saved) => {
      calls.push({ items, workspace, saved });
      if (calls.length === 1) return new Promise((resolve) => { finish = resolve; });
      return Promise.resolve({ created: [{ title: "Second" }], remaining: [],
        startFailures: [{ title: "Second", error: "Unavailable" }] });
    },
    onTicketsCreated: (items, workspace) => notifications.push({ items, workspace }),
  }), host);
  const open = (workspaceId) => window.dispatchEvent(new CustomEvent("test-open-batch", { detail: { workspaceId } }));
  try {
    open("one");
    const idea = host.querySelector("textarea");
    idea.value = "Two ideas";
    idea.dispatchEvent(new Event("input", { bubbles: true }));
    button(host, "Review proposals").click();
    await tick();
    button(host, "Create tickets").click();
    // A different route requests a dialog while the original operation is pending.
    open("two");
    button(host, "Creating…").click();
    assert.equal(calls.length, 1);
    finish({ created: [{ title: "First" }], remaining: [{ title: "Second", body: "B" }], error: "Save failed" });
    await tick();
    button(host, "Close").click();
    open("two");
    assert.match(host.textContent, /Saved tickets: First/);
    button(host, "Create tickets").click();
    await tick();
    assert.equal(calls[1].workspace, "one");
    assert.deepEqual(calls[1].items.map((item) => item.title), ["Second"]);
    assert.match(host.textContent, /work could not start/);
    assert.equal(notifications.length, 0);
    button(host, "Close").click();
    assert.equal(notifications[0].workspace, "one");
    assert.deepEqual(notifications[0].items.map((item) => item.title), ["First", "Second"]);
  } finally {
    dispose(); host.remove();
  }
});

test("recovery opens without a model and can explicitly discard only unsaved proposals", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  const [disabled, setDisabled] = createSignal(false);
  const calls = [];
  const notifications = [];
  const dispose = render(() => createComponent(CreateTicketsModal, {
    hideTrigger: true, openEvent: "test-abandon-batch", workspaceSelector: true,
    disabled,
    workspaceGroups: () => [{ label: "Workspaces", options: [
      { value: "one", label: "Original Workspace" }, { value: "two", label: "Other Workspace" },
    ] }],
    onProposeBatch: async () => ({ tickets: [
      { title: "First", body: "A" }, { title: "Second", body: "B" },
    ] }),
    onCreateBatch: async (items) => {
      calls.push(items);
      return { created: [{ title: "First" }], remaining: [items[1]], error: "Failed" };
    },
    onTicketsCreated: (items, workspace) => notifications.push({ items, workspace }),
  }), host);
  const open = (workspaceId) => window.dispatchEvent(new CustomEvent("test-abandon-batch", { detail: { workspaceId } }));
  try {
    open("one");
    const idea = host.querySelector("textarea");
    idea.value = "Two ideas";
    idea.dispatchEvent(new Event("input", { bubbles: true }));
    button(host, "Review proposals").click();
    await tick();
    button(host, "Create tickets").click();
    await tick();
    button(host, "Close").click();
    setDisabled(true);
    open("two");
    assert.match(host.textContent, /Workspace: Original Workspace/);
    button(host, "Discard unsaved proposals…").click();
    assert.match(host.textContent, /Already-saved tickets remain/);
    button(host, "Keep proposals").click();
    assert.equal(host.querySelector("#batch-title-0").value, "Second");
    button(host, "Discard unsaved proposals…").click();
    button(host, "Confirm discard").click();
    assert.equal(calls.length, 1);
    assert.deepEqual(notifications, [{ items: [{ title: "First" }], workspace: "one" }]);
    open("two");
    assert.match(host.textContent, /Select an available model/);
    assert.equal(host.querySelector("#batch-title-0"), null);
  } finally {
    dispose(); host.remove();
  }
});
