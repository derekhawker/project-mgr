import { test, expect, vi } from "vitest";
import { createComponent, createSignal, mergeProps } from "solid-js";
import { render } from "solid-js/web";
import { PossibleDefinitionsPanel } from "../src/views/pull-requests/PossibleDefinitionsPanel.tsx";

const candidate = (path) => ({ path, line: 2, column: 1, name: "run", label: "Possible definition" });
const flush = async () => { await Promise.resolve(); await Promise.resolve(); };
const button = (text) => [...document.body.querySelectorAll("button")].find(item => item.textContent === text);
function mount(overrides = {}) {
  const host = document.createElement("div"); document.body.append(host);
  const lookup = vi.fn(async () => ({ candidates: [candidate("a.rs"), candidate("b.rs")], incomplete: true }));
  const read = vi.fn(async (item) => ({ path: item.path, content: "// local edits\nfn run() {}" }));
  const dispose = render(() => createComponent(PossibleDefinitionsPanel, mergeProps({ contextKey: "pr-1", onLookup: lookup, onReadSource: read }, overrides)), host);
  const search = async () => {
    const input = host.querySelector('input[aria-label="Function name"]');
    input.value = "run"; input.dispatchEvent(new Event("input", { bubbles: true }));
    host.querySelector("form").dispatchEvent(new Event("submit", { bubbles: true, cancelable: true }));
    await flush();
  };
  return { host, lookup, read, search, close: () => { dispose(); host.remove(); } };
}

test("ambiguous matches remain possible and open live source only after selection", async () => {
  const view = mount();
  try {
    await view.search();
    expect(view.lookup).toHaveBeenCalledWith("run");
    expect(view.read).not.toHaveBeenCalled();
    expect(view.host.textContent).toContain("Search incomplete");
    expect(button("Possible definition: a.rs:2")).toBeTruthy();
    button("Possible definition: b.rs:2").click(); await flush();
    expect(view.read).toHaveBeenCalledWith(candidate("b.rs"));
    expect(document.body.textContent).toContain("// local edits");
    expect(document.body.querySelector('[aria-current="location"]').textContent).toContain("fn run()");
    const form = view.host.querySelector("form");
    button("Back to diff").click();
    expect(view.host.querySelector("form")).toBe(form);
    expect(document.body.querySelector('[aria-label="Live worktree source: b.rs"]')).toBeNull();
  } finally { view.close(); }
});

test("empty searches and failures are explicit, not resolved-definition claims", async () => {
  const view = mount({ onLookup: vi.fn().mockResolvedValueOnce({ candidates: [], incomplete: false }).mockRejectedValueOnce("unavailable") });
  try {
    await view.search();
    expect(view.host.textContent).toContain("No possible definitions found");
    await view.search();
    expect(view.host.querySelector('[role="alert"]').textContent).toContain("unavailable");
  } finally { view.close(); }
});

test("a changed PR context drops a pending lookup", async () => {
  const [context, setContext] = createSignal("pr-1");
  let resolve;
  const view = mount({ get contextKey() { return context(); }, onLookup: () => new Promise(done => { resolve = done; }) });
  try {
    await view.search();
    setContext("pr-2");
    resolve({ candidates: [candidate("stale.rs")], incomplete: false }); await flush();
    expect(view.host.textContent).not.toContain("stale.rs");
    expect(view.host.querySelector("input").value).toBe("");
  } finally { view.close(); }
});

test("back cancels a pending source read without reopening it", async () => {
  let resolve;
  const view = mount({ onReadSource: () => new Promise(done => { resolve = done; }) });
  try {
    await view.search(); button("Possible definition: a.rs:2").click();
    button("Back to diff").click();
    resolve({ path: "a.rs", content: "stale content" }); await flush();
    expect(document.body.textContent).not.toContain("stale content");
    expect(document.body.querySelector('[aria-label="Live worktree source: a.rs"]')).toBeNull();
  } finally { view.close(); }
});
