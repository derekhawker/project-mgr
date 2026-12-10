import assert from "node:assert/strict";
import { test, afterAll } from "vitest";
import { render } from "solid-js/web";
import { createComponent, createSignal } from "solid-js";
import { FilterableSelect, Select } from "../index.js";

function mount(factory) {
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(factory, host);
  return { host, dispose() { dispose(); host.remove(); } };
}

afterAll(async () => { await window.happyDOM.abort(); });

test("Select generates unique accessible IDs when id is omitted", () => {
  const mounted = mount(() => [
    createComponent(Select, { label: "State", options: [{ value: "open", label: "Open" }] }),
    createComponent(Select, { label: "Priority", options: [{ value: "high", label: "High" }] }),
  ]);
  const controls = mounted.host.querySelectorAll('[role="combobox"]');
  assert.equal(controls.length, 2);
  assert.notEqual(controls[0].id, controls[1].id);
  assert.equal(mounted.host.querySelector(`label[for="${controls[0].id}"]`).textContent, "State");
  assert.ok(document.getElementById(controls[0].getAttribute("aria-labelledby").split(" ")[0]));
  mounted.dispose();
});

test("inline labels preserve names, values and searchable selection", async () => {
  let chosen;
  const mounted = mount(() => [
    createComponent(Select, { label: "State", inlineLabel: true, value: "open", options: [{ value: "open", label: "Open" }] }),
    createComponent(FilterableSelect, { label: "Author", searchLabel: "Filter authors", inlineLabel: true, value: "all", options: [{ value: "all", label: "All authors" }, { value: "ada", label: "Ada" }], onChange: value => { chosen = value; } }),
  ]);
  const select = mounted.host.querySelector('summary[role="combobox"]');
  assert.equal(select.getAttribute("aria-label"), "State: Open");
  assert.match(select.textContent, /State: Open/);
  const input = mounted.host.querySelector('input[role="combobox"]');
  assert.equal(input.getAttribute("aria-label"), "Filter authors");
  assert.equal(input.value, "All authors");
  assert.equal(mounted.host.querySelector(`label[for="${input.id}"]`).textContent, "Author: ");
  input.click();
  input.value = "ada";
  input.dispatchEvent(new Event("input", { bubbles: true }));
  await window.happyDOM.whenAsyncComplete();
  assert.equal(document.querySelector('[role="listbox"]').textContent.trim(), "Ada");
  input.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
  assert.equal(chosen, "ada");
  mounted.dispose();
});

test("inline Select updates its accessible name and submitted value after selection", async () => {
  const [value, setValue] = createSignal("recent");
  const mounted = mount(() => createComponent(Select, {
    label: "Scope", inlineLabel: true, name: "scope",
    get value() { return value(); },
    options: [{ value: "recent", label: "Recently updated tickets" }, { value: "all", label: "All" }],
    onChange: setValue,
  }));
  try {
    const control = mounted.host.querySelector('[role="combobox"]');
    assert.equal(control.getAttribute("aria-label"), "Scope: Recently updated tickets");
    assert.match(control.textContent, /Scope: Recently updated tickets/);
    control.click();
    await window.happyDOM.whenAsyncComplete();
    const options = [...document.querySelectorAll('[role="option"]')];
    assert.equal(options.find(option => option.textContent.trim() === "Recently updated tickets").getAttribute("aria-selected"), "true");
    options.find(option => option.textContent.trim() === "All").click();
    assert.equal(value(), "all");
    assert.equal(control.getAttribute("aria-label"), "Scope: All");
    assert.match(control.textContent, /Scope: All/);
    assert.equal(mounted.host.querySelector('input[name="scope"]').value, "all");
    control.click();
    await window.happyDOM.whenAsyncComplete();
    [...document.querySelectorAll('[role="option"]')].find(option => option.textContent.trim() === "Recently updated tickets").click();
    assert.equal(value(), "recent");
    assert.equal(control.getAttribute("aria-label"), "Scope: Recently updated tickets");
    assert.equal(mounted.host.querySelector('input[name="scope"]').value, "recent");
  } finally { mounted.dispose(); }
});

test("inline FilterableSelect retains long and short author choices after keyboard search", async () => {
  const [value, setValue] = createSignal("all");
  const mounted = mount(() => createComponent(FilterableSelect, {
    label: "Author", searchLabel: "Filter authors", inlineLabel: true,
    get value() { return value(); },
    options: [{ value: "all", label: "All" }, { value: "ada", label: "Ada Lovelace, contributor" }, { value: "alan", label: "Alan Turing" }],
    onChange: setValue,
  }));
  try {
    const input = mounted.host.querySelector('input[role="combobox"]');
    const key = key => input.dispatchEvent(new KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
    assert.equal(input.value, "All");
    key("ArrowDown");
    input.value = "ada";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    await window.happyDOM.whenAsyncComplete();
    assert.equal(document.querySelector('[role="listbox"]').textContent.trim(), "Ada Lovelace, contributor");
    key("Enter");
    assert.equal(value(), "ada");
    assert.equal(input.value, "Ada Lovelace, contributor");
    assert.equal(input.getAttribute("aria-expanded"), "false");
    key("ArrowDown");
    input.value = "all";
    input.dispatchEvent(new Event("input", { bubbles: true }));
    key("Enter");
    assert.equal(value(), "all");
    assert.equal(input.value, "All");
    assert.equal(input.getAttribute("aria-label"), "Filter authors");
  } finally { mounted.dispose(); }
});

test("FilterableSelect popup is outside its layout root and remains keyboard accessible", async () => {
  let chosen;
  const mounted = mount(() => createComponent(FilterableSelect, {
    id: "authors", label: "Author", options: [{ value: "ada", label: "Ada" }],
    onChange: (value) => { chosen = value; },
  }));
  const input = mounted.host.querySelector('[role="combobox"]');
  input.click();
  await window.happyDOM.whenAsyncComplete();
  const popup = document.querySelector('[role="listbox"]');
  assert.ok(popup);
  assert.equal(mounted.host.contains(popup), false);
  assert.equal(document.activeElement, input);
  input.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
  assert.equal(chosen, "ada");
  assert.equal(input.getAttribute("aria-expanded"), "false");
  mounted.dispose();
});

test("FilterableSelect popup remains in a containing dialog", async () => {
  const dialog = document.createElement("dialog");
  document.body.append(dialog);
  const mounted = mount(() => createComponent(FilterableSelect, {
    id: "dialog-options", label: "Owner", options: [{ value: "a", label: "A" }],
  }));
  dialog.append(mounted.host);
  mounted.host.querySelector("input").click();
  await window.happyDOM.whenAsyncComplete();
  assert.ok(dialog.querySelector('[role="listbox"]'));
  assert.equal(dialog.hasAttribute("data-ui-popup-open"), true);
  mounted.dispose();
  dialog.remove();
});
