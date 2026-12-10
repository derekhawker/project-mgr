import { expect, test, vi } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { PullRequestsPage } from "../src/views/pull-requests/PullRequestsPage.tsx";

test("pull request filters retain their choices while browsing workspaces", async () => {
  const host = document.createElement("div");
  document.body.append(host);
  const [workspace, setWorkspace] = createSignal("alpha");
  const [scope, setScope] = createSignal("recent");
  const [filters, setFilters] = createSignal({ state: "open", author: "all", draft: "all", sort: "recent" });
  const changed = vi.fn();
  const rows = [
    { number: 1, title: "Alice change", author: "alice", state: "open", draft: false },
    { number: 2, title: "Bob change", author: "bob", state: "open", draft: false },
  ];
  const dispose = render(() => createComponent(PullRequestsPage, {
    workspaces: [{ value: "alpha", label: "Alpha" }, { value: "beta", label: "Beta" }],
    get workspace() { return workspace(); }, onWorkspaceChange: setWorkspace,
    get workspaceScope() { return scope(); }, onWorkspaceScopeChange: setScope,
    get filters() { return filters(); },
    stateOptions: [{ value: "open", label: "Open" }, { value: "closed", label: "Closed" }],
    authorOptions: [{ value: "all", label: "All authors" }, { value: "alice", label: "alice" }, { value: "bob", label: "bob" }],
    draftOptions: [{ value: "all", label: "All" }], sortOptions: [{ value: "recent", label: "Recent" }],
    onFilterChange(field, value) { changed(field, value); setFilters(current => ({ ...current, [field]: value })); },
    get pullRequests() { return rows.filter(row => filters().author === "all" || row.author === filters().author); },
    onOpen() {},
  }), host);
  const button = text => [...document.body.querySelectorAll("button")].find(element => element.textContent.trim() === text);
  try {
    const scopeControl = host.querySelector('[role="combobox"][aria-label="Scope: Recent Workspaces"]');
    expect(scopeControl).toBeTruthy();
    expect(scopeControl.textContent).toContain("Scope: Recent Workspaces");
    scopeControl.click();
    await window.happyDOM.whenAsyncComplete();
    button("All Workspaces").click();
    expect(scope()).toBe("all");
    expect(host.querySelector('[role="combobox"][aria-label="Scope: All Workspaces"]')).toBeTruthy();

    expect(host.querySelector('[role="combobox"][aria-label="State: Open"]')).toBeTruthy();
    expect(host.querySelector('[role="combobox"][aria-label="Filter authors"]')).toBeTruthy();
    expect(host.querySelector('[role="combobox"][aria-label="Draft: All"]')).toBeTruthy();
    expect(host.querySelector('[role="combobox"][aria-label="Sort: Recent"]')).toBeTruthy();

    host.querySelector('[role="combobox"][aria-label="State: Open"]').click();
    await window.happyDOM.whenAsyncComplete();
    button("Closed").click();
    expect(changed).toHaveBeenCalledWith("state", "closed");
    expect(host.querySelector('[role="combobox"][aria-label="State: Closed"]')).toBeTruthy();

    const author = host.querySelector('[role="combobox"][aria-label="Filter authors"]');
    author.click();
    author.value = "ali";
    author.dispatchEvent(new Event("input", { bubbles: true }));
    await window.happyDOM.whenAsyncComplete();
    expect(button("alice")).toBeTruthy();
    expect(button("bob")).toBeFalsy();
    button("alice").click();
    expect(changed).toHaveBeenCalledWith("author", "alice");
    expect(button("Alice change")).toBeTruthy();
    expect(button("Bob change")).toBeFalsy();

    button("Beta").click();
    expect(host.querySelector('[role="combobox"][aria-label="State: Closed"]')).toBeTruthy();
    expect(author.value).toBe("alice");
    expect(button("Alice change")).toBeTruthy();
    expect(button("Bob change")).toBeFalsy();
  } finally { dispose(); host.remove(); }
});
