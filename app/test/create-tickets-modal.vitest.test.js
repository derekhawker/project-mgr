import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent } from "solid-js";
import { render } from "solid-js/web";
import { CreateTicketsModal } from "../src/views/workspace/tickets/CreateTicketsModal.tsx";

const tick = () => new Promise((resolve) => setTimeout(resolve, 0));
const button = (host, label) => [...host.querySelectorAll("button")].find(
  (item) => item.textContent.trim() === label,
);
const input = (element, value) => {
  element.value = value;
  element.dispatchEvent(new Event("input", { bubbles: true }));
};
function setup(callbacks) {
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => createComponent(CreateTicketsModal, {
    workspaceId: () => "workspace",
    ...callbacks,
  }), host);
  button(host, "Create multiple tickets…").click();
  return { host, cleanup: () => { dispose(); host.remove(); } };
}

test("insufficient information and malformed JSON errors preserve the description for retry", async () => {
  const calls = [];
  const { host, cleanup } = setup({
    onProposeBatch: async (idea, workspace) => {
      calls.push({ idea, workspace });
      if (calls.length === 1) return { status: "insufficient_information", reason: "Which product?" };
      if (calls.length === 2) throw new Error("Malformed JSON proposal response");
      return { status: "success", tickets: [{ title: "First", body: "Body" }] };
    },
  });
  try {
    const prompt = "Capture the work from the product page";
    input(host.querySelector("textarea"), prompt);
    button(host, "Review proposals").click();
    await tick();
    assert.match(host.textContent, /More information is needed: Which product\?/);
    assert.equal(host.querySelector("textarea").value, prompt);
    button(host, "Review proposals").click();
    await tick();
    assert.match(host.textContent, /Could not prepare ticket proposals:.*Malformed JSON/);
    assert.doesNotMatch(host.textContent, /More information is needed/);
    assert.equal(host.querySelector("textarea").value, prompt);
    button(host, "Review proposals").click();
    await tick();
    assert.equal(host.querySelector("#batch-title-0").value, "First");
    assert.deepEqual(calls, Array(3).fill({ idea: prompt, workspace: "workspace" }));
  } finally { cleanup(); }
});

test("review edits and start-all and individual selections reach creation", async () => {
  const calls = [];
  const { host, cleanup } = setup({
    onProposeBatch: async () => ({ status: "success", tickets: [
      { title: "First", body: "First body" },
      { title: "Second", body: "Second body" },
    ] }),
    onCreateBatch: async (items, workspace, saved) => {
      calls.push({ items: items.map((item) => ({ ...item })), workspace, saved });
      return { created: items, remaining: [] };
    },
  });
  try {
    input(host.querySelector("textarea"), "Two related tasks");
    button(host, "Review proposals").click();
    await tick();
    input(host.querySelector("#batch-title-0"), "Edited title");
    button(host, "Second").click();
    input(host.querySelector("#batch-body-1"), "Edited body");
    const [all, second] = host.querySelectorAll('input[type="checkbox"]');
    assert.deepEqual([all.checked, second.checked], [false, false]);
    all.click();
    assert.deepEqual([all.checked, second.checked], [true, true]);
    second.click();
    assert.deepEqual([all.checked, second.checked], [false, false]);
    button(host, "Edited title").click();
    assert.equal(host.querySelectorAll('input[type="checkbox"]')[1].checked, true);
    button(host, "Create tickets").click();
    await tick();
    assert.deepEqual(calls, [{ workspace: "workspace", saved: [], items: [
      { title: "Edited title", body: "First body", startInvestigation: true },
      { title: "Second", body: "Edited body", startInvestigation: false },
    ] }]);
    assert.equal(host.querySelector("dialog").open, false);
  } finally { cleanup(); }
});
