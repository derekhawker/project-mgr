import { test, expect } from "vitest";
import { createComponent } from "solid-js";
import { render } from "solid-js/web";
import { CreateTicketsModal } from "../src/views/workspace/tickets/CreateTicketsModal.tsx";
import { CreateTicketIdeaModal } from "../src/views/workspace/tickets/CreateTicketIdeaModal.tsx";

const tick = () => new Promise((resolve) => setTimeout(resolve, 0));
const button = (host, label) => [...host.querySelectorAll("button")].find((b) => b.textContent.trim() === label);

test("incomplete file blocks batch retry and survives closing the dialog", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  let calls = 0;
  const dispose = render(() => createComponent(CreateTicketsModal, {
    workspaceId: () => "workspace",
    onProposeBatch: async () => ({ status: "success", tickets: [{ title: "A", body: "Body" }] }),
    onCreateBatch: async (items) => {
      calls++;
      return { created: [], remaining: items, error: "Incomplete file: a.md", incompleteFilename: "a.md" };
    },
  }), host);
  try {
    button(host, "Create multiple tickets…").click();
    const idea = host.querySelector("textarea");
    idea.value = "Idea";
    idea.dispatchEvent(new Event("input", { bubbles: true }));
    button(host, "Review proposals").click();
    await tick();
    button(host, "Create tickets").click();
    await tick();
    expect(host.textContent).toContain("a.md");
    expect(button(host, "Create tickets").disabled).toBe(true);
    expect(button(host, "Cancel").disabled).toBe(true);
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
    expect(button(host, "Create tickets").disabled).toBe(true);
    expect(calls).toBe(1);
    button(host, "Discard unsaved proposals…").click();
    expect(host.textContent).toContain("a.md will remain");
    button(host, "Confirm discard").click();
    button(host, "Create multiple tickets…").click();
    expect(button(host, "Review proposals")).toBeTruthy();
    expect(calls).toBe(1);
  } finally { dispose(); host.remove(); }
});

test("single save cannot be dismissed while pending or while its incomplete file is unresolved", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  let rejectSave;
  let calls = 0;
  const dispose = render(() => createComponent(CreateTicketIdeaModal, {
    workspaceId: () => "workspace",
    onPropose: async () => ({ title: "A", body: "Body" }),
    onCreate: () => { calls++; return new Promise((_, reject) => { rejectSave = reject; }); },
  }), host);
  try {
    button(host, "Create ticket…").click();
    const idea = host.querySelector("textarea");
    idea.value = "Idea";
    idea.dispatchEvent(new Event("input", { bubbles: true }));
    button(host, "Review proposal").click();
    await tick();
    button(host, "Create ticket").click();
    expect(button(host, "Cancel").disabled).toBe(true);
    document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
    rejectSave(Object.assign(new Error("save failed"), { incompleteFilename: "a.md" }));
    await tick();
    expect(host.textContent).toContain("a.md");
    expect(button(host, "Create ticket").disabled).toBe(true);
    expect(button(host, "Cancel").disabled).toBe(true);
    button(host, "Abandon proposal…").click();
    expect(host.textContent).toContain("a.md will remain");
    button(host, "Keep proposal").click();
    expect(button(host, "Create ticket").disabled).toBe(true);
    button(host, "Abandon proposal…").click();
    button(host, "Confirm abandon").click();
    button(host, "Create ticket…").click();
    expect(button(host, "Review proposal")).toBeTruthy();
    expect(calls).toBe(1);
  } finally { dispose(); host.remove(); }
});
