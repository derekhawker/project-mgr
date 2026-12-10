import { test, expect, vi } from "vitest";
import { createComponent, createRoot, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { createPullRequestsController } from "../src/views/pull-requests/pullRequestsController.ts";
import { PullRequestsDestination } from "../src/views/pull-requests/PullRequestsDestination.tsx";

vi.mock("../src/services/commandContract.ts", () => ({ invokeCommand: (invoke, ...args) => invoke(...args) }));
vi.mock("../src/views/workspace/change-review/ChangeReviewPanel.tsx", () => ({ ChangeReviewPanel: () => document.createElement("div") }));
const deferred = () => { let resolve; const promise = new Promise(r => { resolve = r; }); return { promise, resolve }; };
const flush = async () => { for (let i = 0; i < 20; i++) await Promise.resolve(); };
const candidate = { workspaceId: "w", workspaceName: "Workspace", repositoryId: "r", repositoryNameWithOwner: "org/repo", hasEligibleTickets: true };
const snapshot = (filters = { state: "closed", author: "saved", draft: "all", sort: "newest" }) => ({ revision: 1, candidates: [candidate], scope: "recent", selected: null, filters, authors: [], rows: [], cursor: null, hasMore: false, totalCount: null, searchLimitReached: false, loading: false, stale: false, error: null });

test("delayed initialization rejects changes and restores saved filters without fetching", async () => {
  const opening = deferred(), calls = [];
  const invoke = (name, payload) => { calls.push({ name, payload }); if (name === "pull_request_browser_open") return opening.promise; return Promise.resolve(null); };
  let dispose; const c = createRoot(d => { dispose = d; return createPullRequestsController({ invoke, navigate() {}, beforeOpen() {} }); });
  try {
    const opened = c.open(); await flush();
    expect(c.initializing()).toBe(true);
    c.changeWorkspace(JSON.stringify(["w", "r"])); c.changeFilter("state", "merged");
    opening.resolve({ browserId: 1, state: snapshot() }); await opened;
    expect(c.initializing()).toBe(false); expect(c.workspace()).toBe("");
    expect(c.filters()).toEqual({ state: "closed", author: "saved", draft: "all", sort: "newest" });
    expect(c.authorOptions()).toContainEqual({ value: "saved", label: "saved" });
    expect(calls.filter(call => call.name === "pull_request_browser_transition")).toHaveLength(0);
  } finally { dispose(); }
});

test("reopening waits for an accepted filter write before restoring preferences", async () => {
  const write = deferred(), calls = []; let opens = 0;
  const saved = snapshot();
  const invoke = (name, payload) => {
    calls.push({ name, payload });
    if (name === "pull_request_browser_open") return Promise.resolve({ browserId: ++opens, state: opens === 1 ? snapshot({ ...saved.filters, state: "open" }) : saved });
    if (name === "pull_request_browser_close") return Promise.resolve(null);
    if (payload.request.action.type === "filters") return write.promise;
    if (payload.request.action.type === "refresh") return Promise.resolve({ state: { ...saved, revision: 3 }, pendingToken: null });
    throw new Error("Unexpected action");
  };
  let dispose; const c = createRoot(d => { dispose = d; return createPullRequestsController({ invoke, navigate() {}, beforeOpen() {} }); });
  try {
    await c.open(); c.changeFilter("state", "closed"); await flush();
    const reopening = c.open(); await flush();
    expect(c.initializing()).toBe(true); expect(opens).toBe(1);
    expect(calls.some(call => call.name === "pull_request_browser_close")).toBe(false);
    write.resolve({ state: { ...saved, revision: 2 }, pendingToken: null }); await reopening; await flush();
    expect(opens).toBe(2); expect(c.filters().state).toBe("closed");
    expect(calls.filter(call => call.name === "pull_request_browser_transition")[0].payload.request.action.filters.state).toBe("closed");
    expect(calls.some(call => call.name === "pull_request_browser_close" && call.payload.browserId === 1)).toBe(true);
  } finally { dispose(); }
});

test("appending and replacing snapshots preserves the focused existing pull request", () => {
  const pr = number => ({ number, title: `PR ${number}`, author: { login: "alice" }, state: "OPEN", isDraft: false });
  const [rows, setRows] = createSignal([pr(1)]);
  const c = {
    selected: () => null, scope: () => "recent", changeScope() {}, authorOptions: () => [], workspaces: () => [], workspace: () => "w", changeWorkspace() {},
    filters: () => ({ state: "open", author: "", draft: "ready", sort: "recentlyUpdated" }), changeFilter() {}, rows, openReview() {}, back() {},
    loading: () => false, initializing: () => false, stale: () => false, error: () => "", hasMore: () => true, loadMore() {},
    reviewLoading: () => false, reviewError: () => "", repositories: () => [],
  };
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestsDestination, { controller: c }), host);
  try {
    const first = [...host.querySelectorAll("button")].find(button => button.textContent === "PR 1");
    expect(first).toBeTruthy(); first.focus();
    setRows([pr(1), pr(2)]);
    expect([...host.querySelectorAll("button")].find(button => button.textContent === "PR 1")).toBe(first);
    expect(document.activeElement).toBe(first);
    setRows([{ ...pr(1), title: "Updated PR 1" }, pr(2)]);
    expect([...host.querySelectorAll("button")].find(button => button.textContent === "Updated PR 1")).toBe(first);
    expect(document.activeElement).toBe(first);
  } finally { dispose(); host.remove(); }
});

test("refresh remains focused and unavailable during an in-place retry", () => {
  const [loading, setLoading] = createSignal(false); let retries = 0;
  const c = {
    selected: () => null, scope: () => "recent", changeScope() {}, authorOptions: () => [], workspaces: () => [], workspace: () => "w", changeWorkspace() {},
    filters: () => ({ state: "open", author: "", draft: "ready", sort: "recentlyUpdated" }), changeFilter() {}, rows: () => [], openReview() {}, back() {},
    loading, initializing: () => false, stale: () => false, error: () => loading() ? "" : "Refresh the list to retry.", hasMore: () => false, loadMore() {},
    refresh() { retries++; setLoading(true); }, reviewLoading: () => false, reviewError: () => "", repositories: () => [],
  };
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestsDestination, { controller: c }), host);
  try {
    const button = [...host.querySelectorAll("button")].find(item => item.textContent === "Refresh pull requests");
    const list = host.querySelector('section[aria-label="Pull request list"] ul');
    expect(host.querySelector('[role="alert"]').textContent).toContain("retry");
    button.focus(); button.click(); button.click();
    expect(retries).toBe(1); expect(button.getAttribute("aria-disabled")).toBe("true");
    expect(document.activeElement).toBe(button); expect(host.querySelector('section[aria-label="Pull request list"] ul')).toBe(list);
    expect(list.getAttribute("aria-busy")).toBe("true");
    setLoading(false); expect(button.getAttribute("aria-disabled")).toBe("false");
  } finally { dispose(); host.remove(); }
});
