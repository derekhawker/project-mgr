import assert from "node:assert/strict";
import { afterAll, test } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { ActionMenu } from "../index.js";

function mount(factory) {
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(factory, host);
  return {
    host,
    dispose() {
      dispose();
      host.remove();
    },
  };
}

afterAll(async () => {
  await window.happyDOM.abort();
});

test("onOpenChange reports controlled trigger and dismissal requests", async () => {
  const [open, setOpen] = createSignal(false);
  const changes = [];
  const mounted = mount(() =>
    createComponent(ActionMenu, {
      label: "Actions",
      get open() {
        return open();
      },
      onOpenChange(nextOpen) {
        changes.push(nextOpen);
        setOpen(nextOpen);
      },
      children: "Action",
    }),
  );

  try {
    mounted.host.querySelector("summary").click();
    await window.happyDOM.whenAsyncComplete();
    assert.deepEqual(changes, [true]);
    assert.equal(mounted.host.querySelector("details").open, true);

    document.body.dispatchEvent(new PointerEvent("pointerdown", { bubbles: true }));
    await window.happyDOM.whenAsyncComplete();
    assert.deepEqual(changes, [true, false]);
    assert.equal(mounted.host.querySelector("details").open, false);
  } finally {
    mounted.dispose();
  }
});

test("onOpenChange reports native disclosure changes", async () => {
  const changes = [];
  const mounted = mount(() =>
    createComponent(ActionMenu, {
      label: "Actions",
      onOpenChange: (nextOpen) => changes.push(nextOpen),
      children: "Action",
    }),
  );

  try {
    const details = mounted.host.querySelector("details");
    const summary = mounted.host.querySelector("summary");
    assert.equal(summary.textContent, "Actions");
    assert.equal(summary.getAttribute("aria-label"), "Actions");
    assert.equal(
      mounted.host.querySelector('[role="group"]').getAttribute("aria-label"),
      "Actions",
    );
    details.open = true;
    await window.happyDOM.whenAsyncComplete();
    details.open = false;
    await window.happyDOM.whenAsyncComplete();
    assert.deepEqual(changes, [true, false]);
  } finally {
    mounted.dispose();
  }
});
