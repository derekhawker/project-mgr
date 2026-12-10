import { test, expect, vi } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { PullRequestsDestination } from "../src/views/pull-requests/PullRequestsDestination.tsx";

vi.mock("../src/views/workspace/change-review/ChangeReviewPanel.tsx", () => ({ ChangeReviewPanel: () => document.createElement("div") }));

test("back restores the same mounted list after viewing a pull request", () => {
  const [selected, setSelected] = createSignal(null);
  const controller = {
    selected, scope: () => "recent", changeScope() {}, authorOptions: () => [{ value: "", label: "All authors" }],
    workspaces: () => [], workspace: () => "", changeWorkspace() {},
    filters: () => ({ state: "open", author: "", draft: "ready", sort: "recentlyUpdated" }), changeFilter() {},
    rows: () => [{ number: 1, title: "Example", author: { login: "alice" }, state: "OPEN", isDraft: false }],
    openReview: () => setSelected({ number: 1, title: "Example" }), back: () => setSelected(null),
    loading: () => false, initializing: () => false, stale: () => false, error: () => "", hasMore: () => false, loadMore() {},
    reviewLoading: () => false, reviewError: () => "", repositories: () => [],
  };
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestsDestination, { controller }), host);
  try {
    const list = host.querySelector('section[aria-label="Pull requests"]');
    expect(list.hidden).toBe(false);
    [...list.querySelectorAll("button")].find(button => button.textContent === "Example").click();
    expect(list.hidden).toBe(true);
    expect(host.querySelector('section[aria-label="Pull requests"]')).toBe(list);
    [...host.querySelectorAll("button")].find(button => button.textContent === "Back to pull requests").click();
    expect(host.querySelector('section[aria-label="Pull requests"]')).toBe(list);
    expect(list.hidden).toBe(false);
  } finally { dispose(); host.remove(); }
});

test("snapshot replacements and page append preserve existing row identity and focus", () => {
  const row = (number, title) => ({ number, title, author: { login: "alice" }, state: "OPEN", isDraft: false });
  const [rows, setRows] = createSignal([row(1, "First")]);
  const controller = {
    selected: () => null, scope: () => "recent", changeScope() {}, authorOptions: () => [],
    workspaces: () => [], workspace: () => "workspace", changeWorkspace() {},
    filters: () => ({ state: "open", author: "", draft: "ready", sort: "recentlyUpdated" }), changeFilter() {},
    rows, openReview() {}, back() {}, loading: () => false, initializing: () => false,
    stale: () => false, error: () => "", hasMore: () => false, loadMore() {},
    reviewLoading: () => false, reviewError: () => "", repositories: () => [],
  };
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestsDestination, { controller }), host);
  try {
    const button = [...host.querySelectorAll("button")].find(item => item.textContent === "First");
    button.focus();
    setRows([row(1, "Updated"), row(2, "Second")]);
    expect([...host.querySelectorAll("button")].find(item => item.textContent === "Updated")).toBe(button);
    expect(document.activeElement).toBe(button);
  } finally { dispose(); host.remove(); }
});
