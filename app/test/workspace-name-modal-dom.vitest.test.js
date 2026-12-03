import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent } from "solid-js";
import { render } from "solid-js/web";
import { WorkspaceNameModal } from "../src/views/workspace/WorkspaceNameModal.tsx";
import { invokeBrowserFixture } from "../src/fixtures/browserFixture.js";

function mount(props) {
  const host = document.createElement("div");
  document.body.append(host);
  const originalShowModal = HTMLDialogElement.prototype.showModal;
  const originalClose = HTMLDialogElement.prototype.close;
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
    this.dispatchEvent(new Event("close"));
  };
  const dispose = render(
    () => createComponent(WorkspaceNameModal, props),
    host,
  );
  return {
    host,
    dispose: () => {
      dispose();
      host.remove();
      HTMLDialogElement.prototype.showModal = originalShowModal;
      HTMLDialogElement.prototype.close = originalClose;
    },
  };
}

function openEditor(host) {
  host.querySelector('[aria-label="Edit workspace name"]').click();
  return host.querySelector("dialog");
}

test("workspace name editor opens with the current name and saves via Enter or Save", async () => {
  for (const submit of [
    (form) =>
      form.dispatchEvent(
        new KeyboardEvent("keydown", {
          key: "Enter",
          bubbles: true,
          cancelable: true,
        }),
      ),
    (form) =>
      [...form.closest("dialog").querySelectorAll("button")]
        .find((button) => button.textContent === "Save")
        .click(),
  ]) {
    const saved = [];
    const mounted = mount({
      workspaceName: () => "Original name",
      onSave: async (name) => saved.push(name),
    });
    try {
      const dialog = openEditor(mounted.host);
      const input = dialog.querySelector("input");
      assert.equal(input.value, "Original name");
      input.value = "Updated name";
      input.dispatchEvent(new Event("input", { bubbles: true }));
      submit(dialog.querySelector("form"));
      await Promise.resolve();
      await Promise.resolve();
      assert.deepEqual(saved, ["Updated name"]);
      assert.equal(dialog.open, false);
    } finally {
      mounted.dispose();
    }
  }
});

test("Cancel and Escape dismiss without saving", () => {
  const saved = [];
  const mounted = mount({
    workspaceName: () => "Original name",
    onSave: async (name) => saved.push(name),
  });
  try {
    let dialog = openEditor(mounted.host);
    dialog.querySelector("input").value = "Discarded";
    [...dialog.querySelectorAll("button")]
      .find((button) => button.textContent === "Cancel")
      .click();
    assert.equal(dialog.open, false);

    dialog = openEditor(mounted.host);
    dialog.dispatchEvent(
      new Event("cancel", { bubbles: false, cancelable: true }),
    );
    assert.equal(dialog.open, false);
    assert.deepEqual(saved, []);
  } finally {
    mounted.dispose();
  }
});

test("browser fixture retains a renamed workspace in subsequent navigation reads", async () => {
  const created = await invokeBrowserFixture("workspace_create", {
    name: "Before rename",
  });
  await invokeBrowserFixture("workspace_rename", {
    workspaceId: created.id,
    name: "After rename",
  });
  const navigation = await invokeBrowserFixture("workspace_navigation");
  assert.equal(
    navigation.workspaces.find((workspace) => workspace.id === created.id).name,
    "After rename",
  );
});
