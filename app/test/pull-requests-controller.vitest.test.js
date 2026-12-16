import { test, expect, vi } from "vitest";
import { createRoot } from "solid-js";
import { createPullRequestsController } from "../src/views/pull-requests/pullRequestsController.ts";
vi.mock("../src/services/commandContract.ts", () => ({ invokeCommand: (invoke, ...args) => invoke(...args) }));
const deferred = () => { let resolve, reject; const promise = new Promise((a, b) => { resolve = a; reject = b; }); return { promise, resolve, reject }; };
const flush = async () => { for (let i = 0; i < 20; i++) await Promise.resolve(); };
const candidate = { workspaceId: "w", workspaceName: "Workspace", repositoryId: "r", repositoryNameWithOwner: "org/repo", hasEligibleTickets: true };
const initial = () => ({ revision: 2, candidates: [candidate], scope: "recent", selected: null, filters: { state: "open", author: null, draft: "ready", sort: "recentlyUpdated" }, authors: [], rows: [], cursor: null, hasMore: false, totalCount: null, searchLimitReached: false, loading: false, stale: false, error: null });
function fixture() {
  let state = initial(), latestHead = "head", nextToken = 0, rejectRecovery = false, liveError = null; const calls = [], pending = [], navigation = [], tokens = new Map(), livePending = [];
  const invoke = (name, payload) => {
    calls.push({ name, payload });
    if (name === "pull_request_browser_open") return Promise.resolve({ browserId: 1, state });
    if (name === "pull_request_browser_close") return Promise.resolve(null);
    if (name === "pull_request_review") { const d = deferred(); pending.push({ type: "review", ...d }); return d.promise; }
    if (name === "pull_request_review_live") return liveError ? Promise.reject(liveError) : livePending.length ? livePending.shift().promise : Promise.resolve({ repositoryId: "r", files: [{ path: "a.js" }] });
    if (name === "pull_request_latest_head") return Promise.resolve(latestHead);
    if (name === "pull_request_provision") return Promise.resolve("/managed/pr-7");
    if (name === "pull_request_possible_definitions") return Promise.resolve({ candidates: [], incomplete: false });
    if (name === "pull_request_source_read") return Promise.resolve({ path: payload.request.path, content: "" });
    if (name === "pull_request_diff_contents") { const d = deferred(); pending.push({ type: "diffContents", payload, ...d }); return d.promise; }
    if (name === "pull_request_browser_fetch") {
      const d = deferred(); pending.push({ type: tokens.get(payload.pendingToken), token: payload.pendingToken, ...d }); return d.promise;
    }
    const action = payload?.request?.action;
    if (!action) return Promise.resolve({ state, pendingToken: null });
    if (action.type === "failFetch") {
      if (rejectRecovery) { rejectRecovery = false; return Promise.reject(new Error("recovery unavailable")); }
      if (action.pendingToken === nextToken && state.loading) state = { ...state, revision: state.revision + 1, loading: false, error: "Pull request loading failed." };
      return Promise.resolve({ state, pendingToken: null });
    }
    state = { ...state, revision: state.revision + 1 };
    if (action.type === "select") state = { ...state, selected: action.candidate, rows: [], authors: [], hasMore: false };
    if (action.type === "filters") state = { ...state, filters: action.filters, stale: !!state.rows.length, hasMore: false };
    if (action.type === "scope") state = { ...state, scope: action.scope };
    let pendingToken = null;
    if (action.type === "refresh" || action.type === "nextPage") {
      pendingToken = ++nextToken; tokens.set(pendingToken, action.type);
      state = { ...state, loading: true, error: null };
    } else state = { ...state, loading: false };
    return Promise.resolve({ state, pendingToken });
  };
  let dispose; const controller = createRoot(d => { dispose = d; return createPullRequestsController({ invoke, beforeOpen: () => navigation.push("before"), navigate: () => navigation.push("navigate") }); });
  return { controller, calls, pending, navigation, dispose, state: () => state, setState: next => { state = next; }, setLatestHead: value => { latestHead = value; }, setLiveError: value => { liveError = value; }, delayLive: () => { const d = deferred(); livePending.push(d); return d; }, rejectRecovery: () => { rejectRecovery = true; } };
}
const row = number => ({ number, baseRefOid: "base", headRefOid: "head", author: { login: "alice" } });
test("refresh retries a failed list fetch without changing selection or filters", async () => {
  const f = fixture(), c = f.controller; await c.open();
  c.refresh(); await flush(); expect(f.pending).toHaveLength(0);
  c.changeWorkspace(c.workspaces()[0].value); await flush();
  f.pending[0].reject(new Error("transport failed")); await flush();
  const filters = c.filters(), workspace = c.workspace();
  c.refresh(); c.refresh(); await flush();
  expect(f.pending).toHaveLength(2); expect(f.pending[1].type).toBe("refresh");
  expect(c.workspace()).toBe(workspace); expect(c.filters()).toEqual(filters); expect(c.loading()).toBe(true);
  const done = { ...f.state(), revision: f.state().revision + 1, loading: false, rows: [row(2)] };
  f.pending[1].resolve(done); await flush();
  expect(c.error()).toBe(""); expect(c.rows()).toEqual([row(2)]); f.dispose();
});
test("rejected fetch clears backend loading and a stale rejection cannot cancel newer work", async () => {
  const f = fixture(), c = f.controller; await c.open();
  c.changeWorkspace(c.workspaces()[0].value); await flush();
  f.pending[0].reject(new Error("transport failed")); await flush();
  expect(c.loading()).toBe(false); expect(c.error()).toContain("failed");
  expect(f.state().loading).toBe(false);
  c.changeFilter("state", "closed"); await flush();
  c.changeFilter("state", "merged"); await flush();
  f.pending[1].reject(new Error("old failure")); await flush();
  expect(c.loading()).toBe(true); expect(f.state().loading).toBe(true);
  const done = { ...f.state(), revision: f.state().revision + 1, loading: false, rows: [row(3)] };
  f.setState(done); f.pending[2].resolve(done); await flush();
  expect(c.loading()).toBe(false); expect(c.rows()).toEqual([row(3)]); expect(c.error()).toBe("");
  f.dispose();
});
test("a failed recovery does not trap loading and is retried before the next action", async () => {
  const f = fixture(), c = f.controller; await c.open();
  c.changeWorkspace(c.workspaces()[0].value); await flush();
  f.rejectRecovery(); f.pending[0].reject(new Error("transport failed")); await flush();
  expect(c.loading()).toBe(false); expect(f.state().loading).toBe(true);
  c.changeFilter("state", "closed"); await flush();
  const actions = f.calls.filter(call => call.name === "pull_request_browser_transition").map(call => call.payload.request.action.type);
  expect(actions.slice(-3)).toEqual(["failFetch", "filters", "refresh"]);
  expect(f.pending).toHaveLength(2); expect(c.loading()).toBe(true);
  f.dispose();
});
test("opens a snapshot, refreshes selection and cancels review without losing rows", async () => {
  const f = fixture(), c = f.controller; await c.open();
  expect(f.navigation).toEqual(["before", "navigate"]); expect(c.workspace()).toBe("");
  c.changeWorkspace(c.workspaces()[0].value); await flush(); expect(c.loading()).toBe(true);
  const loaded = { ...f.state(), revision: 5, loading: false, rows: [row(1)], authors: ["alice"], hasMore: true, cursor: "next" }; f.setState(loaded); f.pending[0].resolve(loaded); await flush();
  expect(c.rows()).toEqual([row(1)]); expect(c.authorOptions()).toContainEqual({ value: "alice", label: "alice" });
  const review = c.openReview(row(1)); await flush(); c.back(); f.pending[1].resolve({ files: [] }); await review;
  expect(c.selected()).toBeNull(); expect(c.repositories()).toEqual([]); expect(c.rows()).toEqual([row(1)]);
  f.dispose(); await flush(); expect(f.calls.at(-1)).toEqual({ name: "pull_request_browser_close", payload: { browserId: 1 } });
});
test("definition lookup and source reads send the selected PR head and path/name", async () => {
  const f = fixture(), c = f.controller; await c.open();
  c.changeWorkspace(c.workspaces()[0].value); await flush();
  const loaded = { ...f.state(), revision: 5, loading: false, rows: [row(7)] };
  f.setState(loaded); f.pending[0].resolve(loaded); await flush();
  const opening = c.openReview(row(7)); await flush();
  f.pending[1].resolve({ files: [] }); await opening;
  await c.lookupDefinitions("run");
  await c.readSource({ path: "src/example.js", line: 3 });
  expect(f.calls.filter(call => ["pull_request_latest_head", "pull_request_provision", "pull_request_review_live", "pull_request_possible_definitions", "pull_request_source_read"].includes(call.name))).toEqual([
    ...["pull_request_latest_head", "pull_request_provision", "pull_request_latest_head"].map(name => ({ name, payload: { request: { workspaceId: "w", repositoryId: "r", number: 7, expectedHead: "head" } } })),
    { name: "pull_request_review_live", payload: { request: { workspaceId: "w", repositoryId: "r", number: 7, expectedHead: "head", expectedBase: "base" } } },
    { name: "pull_request_possible_definitions", payload: { request: { workspaceId: "w", repositoryId: "r", number: 7, expectedHead: "head", name: "run" } } },
    ...["pull_request_latest_head", "pull_request_latest_head"].map(name => ({ name, payload: { request: { workspaceId: "w", repositoryId: "r", number: 7, expectedHead: "head" } } })),
    { name: "pull_request_source_read", payload: { request: { workspaceId: "w", repositoryId: "r", number: 7, expectedHead: "head", path: "src/example.js" } } },
  ]);
  f.dispose();
});
test("refresh changes rereads the verified live diff in place and retains it on error", async () => {
  const f = fixture(), c = f.controller; await c.open();
  c.changeWorkspace(c.workspaces()[0].value); await flush();
  const loaded = { ...f.state(), revision: 5, loading: false, rows: [row(7)] };
  f.setState(loaded); f.pending[0].resolve(loaded); await flush();
  const opening = c.openReview(row(7)); await flush(); f.pending[1].resolve({ files: [{ path: "a.js" }] }); await opening;
  expect(c.repositories()[0].files[0].path).toBe("a.js");
  const refreshing = c.refreshReview(); await flush();
  expect(c.repositories()[0].files[0].path).toBe("a.js");
  expect(f.calls.filter(call => call.name === "pull_request_review_live")).toHaveLength(1);
  await refreshing;
  expect(c.reviewRefreshing()).toBe(false);
  expect(c.repositories()[0].files).toEqual([{ path: "a.js" }]);
  f.setLiveError(new Error("live read failed"));
  await c.refreshReview();
  expect(c.reviewError()).toContain("live read failed");
  expect(c.repositories()[0].files).toEqual([{ path: "a.js" }]);
  expect(f.calls.filter(call => call.name === "pull_request_review_live")).toHaveLength(2);
  f.dispose();
});
test("the latest explicit review refresh wins over an older delayed live checkout", async () => {
  const f = fixture(), c = f.controller; await c.open();
  c.changeWorkspace(c.workspaces()[0].value); await flush();
  const loaded = { ...f.state(), revision: 5, loading: false, rows: [row(7)] };
  f.setState(loaded); f.pending[0].resolve(loaded); await flush();
  const opening = c.openReview(row(7)); await flush(); f.pending[1].resolve({ files: [{ path: "initial.js" }] }); await opening;

  const olderLive = f.delayLive(), newerLive = f.delayLive();
  const oldLoad = c.ensureSelectedReviewCheckout(); await flush();
  const refreshing = c.refreshReview(); await flush();
  expect(f.calls.filter(call => call.name === "pull_request_review_live")).toHaveLength(2);
  newerLive.resolve({ repositoryId: "r", files: [{ path: "new.js" }] }); await refreshing;
  expect(c.repositories()[0].files).toEqual([{ path: "new.js" }]);
  olderLive.resolve({ repositoryId: "r", files: [{ path: "old.js" }] }); await expect(oldLoad).rejects.toThrow("review changed");
  expect(c.repositories()[0].files).toEqual([{ path: "new.js" }]);
  expect(c.reviewRefreshing()).toBe(false);
  f.dispose();
});
test("loads full PR diff contents with review identity and rejects stale PR generations", async () => {
  const f = fixture(), c = f.controller; await c.open();
  c.changeWorkspace(c.workspaces()[0].value); await flush();
  const loaded = { ...f.state(), revision: 5, loading: false, rows: [row(7)] };
  f.setState(loaded); f.pending[0].resolve(loaded); await flush();
  const opening = c.openReview(row(7)); await flush();
  f.pending[1].resolve({ files: [] }); await opening;
  const loading = c.loadDiffFiles("r", "src/example.js"); await flush();
  expect(f.calls.at(-1)).toEqual({ name: "pull_request_diff_contents", payload: { request: { workspaceId: "w", repositoryId: "r", number: 7, expectedHead: "head", path: "src/example.js" } } });
  c.back();
  f.pending[2].resolve({ oldContents: "old", newContents: "new", baseSha: "base", headSha: "head" });
  await expect(loading).rejects.toThrow("changed while loading");
  f.dispose();
});
test("deduplicates checkout provisioning for one review and refuses a newer head", async () => {
  const f = fixture(), c = f.controller; await c.open();
  c.changeWorkspace(c.workspaces()[0].value); await flush();
  const loaded = { ...f.state(), revision: 5, loading: false, rows: [row(7)] };
  f.setState(loaded); f.pending[0].resolve(loaded); await flush();
  const opening = c.openReview(row(7)); await flush(); f.pending[1].resolve({ files: [] }); await opening;
  await Promise.all([c.lookupDefinitions("run"), c.readSource({ path: "src/example.js" })]);
  expect(f.calls.filter(call => call.name === "pull_request_provision")).toHaveLength(1);
  f.setLatestHead("new-head");
  await expect(c.loadDiffFiles("r", "src/example.js")).rejects.toThrow("newer head");
  expect(f.calls.filter(call => call.name === "pull_request_diff_contents")).toHaveLength(0);
  f.dispose();
});
test("serializes filter transitions and ignores a reversed older snapshot", async () => {
  const f = fixture(), c = f.controller; await c.open(); c.changeWorkspace(c.workspaces()[0].value); await flush();
  c.changeFilter("state", "closed"); c.changeFilter("draft", "all"); await flush();
  const actions = f.calls.filter(x => x.name === "pull_request_browser_transition").map(x => x.payload.request.action);
  expect(actions.filter(a => a.type === "filters").map(a => [a.filters.state, a.filters.draft])).toEqual([["closed", "ready"], ["closed", "all"]]);
  const current = { ...f.state(), revision: 20, loading: false, rows: [row(2)], stale: false }; f.pending.at(-1).resolve(current); await flush();
  f.pending[0].resolve({ ...initial(), revision: 3, rows: [row(1)] }); await flush();
  expect(c.rows()).toEqual([row(2)]); expect(c.filters().draft).toBe("all"); f.dispose();
});
test("disables review while a filter refresh is pending", async () => {
  const f = fixture(), c = f.controller; await c.open(); c.changeWorkspace(c.workspaces()[0].value); await flush();
  const loaded = { ...f.state(), revision: 5, loading: false, rows: [row(1)] }; f.setState(loaded); f.pending[0].resolve(loaded); await flush();
  c.changeFilter("state", "closed"); expect(c.rows()).toEqual([row(1)]); expect(c.loading()).toBe(true); expect(c.stale()).toBe(true);
  await c.openReview(row(1)); expect(f.pending.some(p => p.type === "review")).toBe(false); f.dispose();
});
test("reopening waits for queued preference changes before closing", async () => {
  const write = deferred(); const calls = [];
  const invoke = (name, payload) => {
    calls.push({ name, payload });
    if (name === "pull_request_browser_open") return Promise.resolve({ browserId: calls.filter(c => c.name === name).length, state: initial() });
    if (name === "pull_request_browser_transition" && payload.request.action.type === "filters") return write.promise;
    return Promise.resolve({ state: initial(), pendingToken: null });
  };
  let dispose; const c = createRoot(d => { dispose = d; return createPullRequestsController({ invoke, beforeOpen() {}, navigate() {} }); });
  await c.open(); c.changeFilter("state", "closed");
  const reopening = c.open(); await flush();
  expect(calls.filter(c => c.name === "pull_request_browser_open")).toHaveLength(1);
  expect(calls.some(c => c.name === "pull_request_browser_close")).toBe(false);
  write.resolve({ state: { ...initial(), revision: 3 }, pendingToken: null }); await reopening;
  expect(calls.filter(c => c.name === "pull_request_browser_open")).toHaveLength(2);
  expect(calls.findIndex(c => c.name === "pull_request_browser_close")).toBeGreaterThan(calls.findIndex(c => c.name === "pull_request_browser_transition"));
  dispose();
});

test("appends a page once, retains rows after a failed page, and retries", async () => {
  const f = fixture(), c = f.controller; await c.open();
  c.changeWorkspace(c.workspaces()[0].value); await flush();
  const first = { ...f.state(), revision: 5, loading: false, rows: [row(1)], authors: ["alice"], cursor: "next", hasMore: true };
  f.setState(first); f.pending[0].resolve(first); await flush();
  c.loadMore(); c.loadMore(); await flush();
  expect(f.pending.filter(p => p.type === "nextPage")).toHaveLength(1);
  expect(c.rows()).toEqual([row(1)]);
  const failed = { ...f.state(), revision: 7, loading: false, error: "page failed" };
  f.setState(failed); f.pending[1].resolve(failed); await flush();
  expect(c.rows()).toEqual([row(1)]); expect(c.error()).toContain("page failed"); expect(c.hasMore()).toBe(true);
  c.loadMore(); await flush();
  const appended = { ...first, revision: 10, rows: [row(1), row(2)], cursor: null, hasMore: false };
  f.pending[2].resolve(appended); await flush();
  expect(c.rows().map(item => item.number)).toEqual([1, 2]);
  expect(c.error()).toBe(""); expect(c.hasMore()).toBe(false);
  c.loadMore(); expect(f.pending.filter(p => p.type === "nextPage")).toHaveLength(2);
  f.dispose();
});

test("a late page cannot overwrite a newer filter snapshot", async () => {
  const f = fixture(), c = f.controller; await c.open();
  c.changeWorkspace(c.workspaces()[0].value); await flush();
  const first = { ...f.state(), revision: 5, loading: false, rows: [row(1)], cursor: "next", hasMore: true };
  f.setState(first); f.pending[0].resolve(first); await flush();
  c.loadMore(); await flush();
  c.changeFilter("state", "closed"); await flush();
  expect(f.pending.map(p => p.type)).toEqual(["refresh", "nextPage", "refresh"]);
  expect(f.pending[1].token).not.toBe(f.pending[2].token);
  expect(f.calls.filter(call => call.name === "pull_request_browser_fetch").map(call => call.payload.pendingToken)).toEqual(f.pending.map(p => p.token));
  const filtered = { ...f.state(), revision: 10, loading: false, rows: [row(3)], cursor: null, hasMore: false };
  f.pending[2].resolve(filtered); await flush();
  f.pending[1].resolve({ ...first, revision: 6, rows: [row(1), row(2)] }); await flush();
  expect(c.rows().map(item => item.number)).toEqual([3]); expect(c.hasMore()).toBe(false);
  expect(c.filters().state).toBe("closed"); f.dispose();
});
