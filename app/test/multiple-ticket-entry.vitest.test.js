import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent } from "solid-js";
import { insert, render } from "solid-js/web";
import { createNewWork } from "../src/features/new-work/createNewWork.ts";
import { WorkspaceNavigation } from "../src/views/workspace/navigation/WorkspaceNavigation.tsx";

test("Create menu opens ticket flows and multiple tickets require a Workspace and description", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => {
    const root = document.createElement("div");
    const newWork = createNewWork({ owner: {} });
    root.append(newWork.menu());
    insert(root, createComponent(WorkspaceNavigation, {
      data: () => ({
        workspaces: [
          { id: "alpha", name: "Alpha", kind: "regular", status: "active" },
          { id: "beta", name: "Beta", kind: "regular", status: "active" },
        ],
        workspaceTickets: {},
      }),
      busy: () => false,
      selected: () => null,
      viewMode: () => "tickets",
      onSelect: () => {},
      onWork: () => {},
    }));
    return root;
  }, host);
  try {
    await new Promise((resolve) => setTimeout(resolve, 0));
    const menu = host.querySelector("#new-work-menu details");
    menu.open = true;
    const multiple = [...menu.querySelectorAll("button")].find(
      (button) => button.textContent.trim() === "Create Multiple Tickets",
    );
    assert.ok(multiple, "New work offers a distinct multiple-ticket action");
    multiple.click();
    await new Promise((resolve) => setTimeout(resolve, 0));
    const dialog = [...host.querySelectorAll("dialog")].find((item) => item.open);
    assert.ok(dialog);
    assert.match(dialog.textContent, /Create multiple tickets/);
    const review = [...dialog.querySelectorAll("button")].find(
      (button) => button.textContent.trim() === "Generate proposals",
    );
    const idea = dialog.querySelector("textarea");
    const workspace = dialog.querySelector('[role="combobox"]');
    assert.ok(workspace);
    assert.equal(review.disabled, true);
    idea.value = "Capture both tasks";
    idea.dispatchEvent(new Event("input", { bubbles: true }));
    assert.equal(review.disabled, true, "a description alone cannot select a Workspace");
    workspace.click();
    const options = [...dialog.querySelectorAll('[role="option"]')];
    assert.deepEqual(options.map((option) => option.textContent.trim()).sort(), ["Alpha", "Beta"]);
    options.find((option) => option.textContent.trim() === "Beta").click();
    assert.equal(workspace.value, "Beta");
    assert.equal(review.disabled, false);
    idea.value = "  ";
    idea.dispatchEvent(new Event("input", { bubbles: true }));
    assert.equal(review.disabled, true, "whitespace is not a description");
    dialog.querySelector('button[aria-label="Close dialog"]').click();

    menu.open = true;
    multiple.click();
    const sidebarDialog = [...host.querySelectorAll("dialog")].find((item) => item.open);
    assert.ok(sidebarDialog);
    assert.equal(sidebarDialog.querySelector("textarea").value, "");
    assert.equal(sidebarDialog.querySelector('[role="combobox"]').value, "");
    sidebarDialog.querySelector('button[aria-label="Close dialog"]').click();
    menu.open = true;
    [...menu.querySelectorAll("button")].find((button) => button.textContent.trim() === "Create Ticket").click();
    assert.ok([...host.querySelectorAll("dialog")].find((item) => item.open && item.textContent.includes("Create a ticket")));
  } finally {
    dispose();
    host.remove();
  }
});
