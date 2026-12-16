import { test, expect, vi } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { PullRequestsDestination } from "../src/views/pull-requests/PullRequestsDestination.tsx";

vi.mock("../src/views/workspace/change-review/ChangeReviewPanel.tsx", () => ({ ChangeReviewPanel: (props) => {
  const button = document.createElement("button");
  button.textContent = "Select function in diff";
  button.onclick = () => props.onFunctionLookup?.("run");
  return button;
} }));

test("back restores the same mounted list after viewing a pull request", async () => {
  const [selected, setSelected] = createSignal(null);
  const [terminalActive, setTerminalActive] = createSignal(false);
  const controller = {
    selected, scope: () => "recent", changeScope() {}, authorOptions: () => [{ value: "", label: "All authors" }],
    workspaces: () => [], workspace: () => "", changeWorkspace() {},
    filters: () => ({ state: "open", author: "", draft: "ready", sort: "recentlyUpdated" }), changeFilter() {},
    rows: () => [{ number: 1, title: "Example", author: { login: "alice" }, state: "OPEN", isDraft: false }],
    openReview: () => setSelected({ number: 1, title: "Example", headRefOid: "fresh-head" }), back: () => setSelected(null),
    lookupDefinitions: vi.fn(async () => ({ candidates: [{ path: "src/example.js", line: 1, column: 10, name: "run", label: "Possible definition" }], incomplete: false })),
    readSource: vi.fn(async candidate => ({ path: candidate.path, content: "function run() {}" })),
    loading: () => false, initializing: () => false, stale: () => false, error: () => "", hasMore: () => false, loadMore() {}, refresh() {},
    reviewLoading: () => false, reviewRefreshing: () => false, refreshReview() {}, reviewError: () => "", repositories: () => [],
  };
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestsDestination, { controller, terminalActive }), host);
  try {
    const list = host.querySelector('section[aria-label="Pull requests"]');
    expect(list.hidden).toBe(false);
    [...list.querySelectorAll("button")].find(button => button.textContent === "Example").click();
    expect(list.hidden).toBe(true);
    const review = host.querySelector(".change-review-page");
    expect(review.hidden).toBe(false);
    setTerminalActive(true);
    expect(review.hidden).toBe(true);
    expect(host.querySelector(".change-review-page")).toBe(review);
    setTerminalActive(false);
    expect(review.hidden).toBe(false);
    expect(host.querySelector('section[aria-label="Pull requests"]')).toBe(list);
    [...host.querySelectorAll("button")].find(button => button.textContent === "Select function in diff").click();
    await Promise.resolve(); await Promise.resolve();
    expect(controller.lookupDefinitions).toHaveBeenCalledWith("run");
    const definition = [...host.querySelectorAll("button")].find(button => button.textContent === "Possible definition: src/example.js:1");
    expect(definition).toBeTruthy();
    definition.click();
    await Promise.resolve(); await Promise.resolve();
    expect(controller.readSource).toHaveBeenCalledWith(expect.objectContaining({ path: "src/example.js" }));
    expect(document.body.textContent).toContain("function run() {}");
    [...document.body.querySelectorAll("button")].find(button => button.textContent === "Back to diff").click();
    expect(host.querySelector('section[aria-label="Function navigation"]')).toBeTruthy();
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
    stale: () => false, error: () => "", hasMore: () => false, loadMore() {}, refresh() {},
    reviewLoading: () => false, reviewRefreshing: () => false, refreshReview() {}, reviewError: () => "", repositories: () => [],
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
