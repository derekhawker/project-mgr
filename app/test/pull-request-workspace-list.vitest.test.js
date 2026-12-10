import { expect, test, vi } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { PullRequestsPage } from "../src/views/pull-requests/PullRequestsPage.tsx";

const button = (host, text) => [...host.querySelectorAll("button")].find((element) => element.textContent.trim() === text);

test("Workspace rows select the PR list and search narrows the Workspaces", () => {
  const host = document.createElement("div");
  document.body.append(host);
  const changed = vi.fn();
  const opened = vi.fn();
  const [workspace, setWorkspace] = createSignal("alpha");
  const rows = {
    alpha: [{ number: 1, title: "Alpha change", author: "alice", state: "open", draft: false }],
    beta: [{ number: 2, title: "Beta change", author: "bob", state: "open", draft: true }],
  };
  const dispose = render(() => createComponent(PullRequestsPage, {
    workspaces: [{ value: "alpha", label: "Alpha Workspace" }, { value: "beta", label: "Beta Workspace" }],
    get workspace() { return workspace(); },
    onWorkspaceChange(value) { changed(value); setWorkspace(value); },
    workspaceScope: "recent", onWorkspaceScopeChange() {},
    filters: { state: "open", author: "all", draft: "all", sort: "recent" },
    stateOptions: [{ value: "open", label: "Open" }], authorOptions: [{ value: "all", label: "All authors" }],
    draftOptions: [{ value: "all", label: "All" }], sortOptions: [{ value: "recent", label: "Recent" }],
    onFilterChange() {}, get pullRequests() { return rows[workspace()]; }, onOpen: opened,
  }), host);
  try {
    expect(button(host, "Alpha Workspace")).toBeTruthy();
    expect(button(host, "Beta Workspace")).toBeTruthy();
    expect(button(host, "Alpha change")).toBeTruthy();
    button(host, "Beta Workspace").click();
    expect(changed).toHaveBeenCalledWith("beta");
    expect(button(host, "Alpha change")).toBeFalsy();
    expect(button(host, "Beta change")).toBeTruthy();
    button(host, "Beta change").click();
    expect(opened).toHaveBeenCalledWith(rows.beta[0]);

    const search = [...host.querySelectorAll('input:not([aria-hidden="true"])')].find((element) => /workspace/i.test(`${element.getAttribute("aria-label")} ${element.placeholder}`));
    expect(search).toBeTruthy();
    search.value = "alpha";
    search.dispatchEvent(new Event("input", { bubbles: true }));
    expect(button(host, "Alpha Workspace")).toBeTruthy();
    expect(button(host, "Beta Workspace")).toBeFalsy();
    expect(button(host, "Beta change")).toBeTruthy();
  } finally { dispose(); host.remove(); }
});

test("workspace rows remain focusable and filter choices update product state", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  const changed = vi.fn();
  const filterChanged = vi.fn();
  const [workspace, setWorkspace] = createSignal("alpha");
  const [filters, setFilters] = createSignal({ state: "open", author: "all", draft: "all", sort: "recent" });
  const dispose = render(() => createComponent(PullRequestsPage, {
    workspaces: [{ value: "alpha", label: "Alpha Workspace" }, { value: "beta", label: "Beta Workspace" }],
    get workspace() { return workspace(); },
    onWorkspaceChange(value) { changed(value); setWorkspace(value); },
    workspaceScope: "recent", onWorkspaceScopeChange() {},
    get filters() { return filters(); },
    stateOptions: [{ value: "open", label: "Open" }, { value: "closed", label: "Closed" }],
    authorOptions: [{ value: "all", label: "All authors" }],
    draftOptions: [{ value: "all", label: "All" }],
    sortOptions: [{ value: "recent", label: "Recent" }],
    onFilterChange(field, value) { filterChanged(field, value); setFilters(current => ({ ...current, [field]: value })); },
    pullRequests: [], onOpen() {},
  }), host);
  try {
    const beta = button(host, "Beta Workspace");
    beta.focus();
    expect(document.activeElement).toBe(beta);
    beta.click();
    expect(changed).toHaveBeenCalledWith("beta");
    expect(button(host, "Beta Workspace").getAttribute("aria-pressed")).toBe("true");

    const stateControl = host.querySelector('[role="combobox"][aria-label="State: Open"]');
    expect(stateControl).toBeTruthy();
    stateControl.click();
    await window.happyDOM.whenAsyncComplete();
    const closed = [...document.body.querySelectorAll("button")].find(option => option.textContent.trim() === "Closed");
    expect(closed).toBeTruthy();
    closed.click();
    expect(filterChanged).toHaveBeenCalledWith("state", "closed");
    expect(host.querySelector('[role="combobox"][aria-label="State: Closed"]')).toBeTruthy();
  } finally { dispose(); host.remove(); }
});
