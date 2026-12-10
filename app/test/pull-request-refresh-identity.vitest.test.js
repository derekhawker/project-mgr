import { expect, test, vi } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { PullRequestsDestination } from "../src/views/pull-requests/PullRequestsDestination.tsx";

vi.mock("../src/views/workspace/change-review/ChangeReviewPanel.tsx", () => ({ ChangeReviewPanel: () => document.createElement("div") }));

function setup() {
  const [workspaces, setWorkspaces] = createSignal([{ value: "one", label: "First — owner/repo" }]);
  const [hasMore, setHasMore] = createSignal(true);
  const [loading, setLoading] = createSignal(false);
  const [stale, setStale] = createSignal(false);
  const [error, setError] = createSignal("");
  const loadMore = vi.fn();
  const controller = {
    selected: () => null, scope: () => "recent", changeScope() {}, authorOptions: () => [],
    workspaces, workspace: () => "one", changeWorkspace() {},
    filters: () => ({ state: "open", author: "", draft: "ready", sort: "recentlyUpdated" }), changeFilter() {},
    rows: () => [], openReview() {}, back() {}, loading, initializing: () => false,
    stale, error, hasMore, loadMore, reviewLoading: () => false, reviewError: () => "", repositories: () => [],
  };
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestsDestination, { controller }), host);
  const button = text => [...host.querySelectorAll("button")].find(item => item.textContent.includes(text));
  return { host, button, setWorkspaces, setHasMore, setLoading, setStale, setError, loadMore, cleanup: () => { dispose(); host.remove(); } };
}

test("workspace snapshot updates preserve focus and update the displayed label", () => {
  const view = setup();
  try {
    const workspace = view.button("First");
    workspace.focus();
    view.setWorkspaces([{ value: "one", label: "Renamed — new/repo" }, { value: "two", label: "Other" }]);
    expect(view.button("Renamed")).toBe(workspace);
    expect(workspace.textContent).toContain("new/repo");
    expect(document.activeElement).toBe(workspace);
  } finally { view.cleanup(); }
});

test("refresh keeps pagination disabled until fresh results and handles errors", () => {
  const view = setup();
  try {
    const more = view.button("Load more");
    // A filter transition preserves hasMore while invalidating its cursor.
    view.setStale(true);
    expect(view.button("Load more")).toBe(more);
    expect(more.disabled).toBe(true);
    more.click();
    expect(view.loadMore).not.toHaveBeenCalled();
    view.setLoading(true);
    expect(view.button("Load more")).toBe(more);
    expect(more.disabled).toBe(true);
    view.setError("Refresh failed");
    view.setLoading(false);
    expect(view.button("Load more")).toBe(more);
    expect(more.disabled).toBe(true);
    expect(view.host.querySelector('[role="alert"]').textContent).toBe("Refresh failed");
    view.setLoading(true);
    view.setError("");
    view.setStale(false);
    view.setLoading(false);
    expect(view.button("Load more")).toBe(more);
    expect(more.disabled).toBe(false);
    more.click();
    expect(view.loadMore).toHaveBeenCalledOnce();
    view.setLoading(true);
    view.setStale(true);
    expect(view.button("Load more")).toBe(more);
    expect(more.disabled).toBe(true);
    // A successful first page replaces the old pagination state.
    view.setStale(false);
    view.setHasMore(false);
    view.setLoading(false);
    expect(view.button("Load more")).toBeUndefined();
  } finally { view.cleanup(); }
});
