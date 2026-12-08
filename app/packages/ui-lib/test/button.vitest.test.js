import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { Button } from "../index.js";

test("button status icons precede content and expose their meaning", () => {
  const [status, setStatus] = createSignal();
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => createComponent(Button, {
    get status() { return status(); },
    children: "Rules",
  }), host);
  try {
    const button = host.querySelector("button");
    assert.equal(button.querySelector('[role="img"]'), null);
    for (const [value, label] of [["error", "Error"], ["warning", "Warning"]]) {
      setStatus(value);
      const icon = button.querySelector('[role="img"]');
      assert.equal(button.firstElementChild, icon);
      assert.equal(icon.getAttribute("aria-label"), label);
      assert.equal(icon.querySelector("svg").getAttribute("aria-hidden"), "true");
      assert.equal(button.textContent, "Rules");
      assert.equal(button.hasAttribute("status"), false);
    }
    setStatus(undefined);
    assert.equal(button.querySelector('[role="img"]'), null);
  } finally {
    dispose();
    host.remove();
  }
});
