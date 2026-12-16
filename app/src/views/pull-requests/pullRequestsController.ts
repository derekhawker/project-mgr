import { createMemo, createSignal, onCleanup } from "solid-js";
import { invokeCommand } from "../../services/commandContract.ts";

const defaults = { state: "open", author: "", draft: "ready", sort: "recentlyUpdated" };
const choices = (pairs) => pairs.map(([value, label]) => ({ value, label }));
export const filterOptions = {
  stateOptions: choices([["open", "Open"], ["closed", "Closed"], ["merged", "Merged"], ["all", "All"]]),
  draftOptions: choices([["all", "All"], ["draft", "Draft"], ["ready", "Ready"]]),
  sortOptions: choices([["recentlyUpdated", "Recently updated"], ["leastRecentlyUpdated", "Least recently updated"], ["newest", "Newest"], ["oldest", "Oldest"]]),
};

export function createPullRequestsController({ invoke, navigate, beforeOpen }) {
  const [snapshot, setSnapshot] = createSignal(null);
  const [initializing, setInitializing] = createSignal(false);
  const [busy, setBusy] = createSignal(false);
  const [localError, setLocalError] = createSignal("");
  const [pendingFilters, setPendingFilters] = createSignal(null);
  const [selected, setSelected] = createSignal(null);
  const [repositories, setRepositories] = createSignal([]);
  const [reviewLoading, setReviewLoading] = createSignal(false);
  const [reviewRefreshing, setReviewRefreshing] = createSignal(false);
  const [reviewError, setReviewError] = createSignal("");
  let browserId = null, epoch = 0, openGeneration = 0, reviewGeneration = 0, reviewRefreshGeneration = 0, liveReviewGeneration = 0, operation = 0, filterSequence = 0;
  let transitions = Promise.resolve(), recoveryToken = null;
  let provisioning = null;
  let liveReviewKey = null;
  let liveReviewPromise = null;
  const key = item => JSON.stringify([item.workspaceId, item.repositoryId]);
  const workspaces = createMemo(() => (snapshot()?.candidates || []).map(item => ({ value: key(item), label: `${item.workspaceName} — ${item.repositoryNameWithOwner}` })));
  const workspace = () => snapshot()?.selected ? key(snapshot().selected) : "";
  const scope = () => snapshot()?.scope || "recent";
  const filters = () => pendingFilters() || (snapshot() ? { ...snapshot().filters, author: snapshot().filters.author || "" } : defaults);
  const authorOptions = createMemo(() => choices([["", "All authors"], ...[...new Set([...(snapshot()?.authors || []), filters().author].filter(Boolean))].sort((a, b) => a.localeCompare(b)).map(login => [login, login])]));
  const rows = () => snapshot()?.rows || [];
  const loading = () => initializing() || busy() || Boolean(snapshot()?.loading);
  const stale = () => Boolean(snapshot()?.stale) || busy();
  const hasMore = () => Boolean(snapshot()?.hasMore);
  const error = () => localError() || snapshot()?.error || (snapshot()?.searchLimitReached ? "GitHub search is limited to 1,000 results. Narrow the filters to see more." : "");
  function apply(state, id, currentEpoch) {
    if (epoch !== currentEpoch || browserId !== id || (snapshot() && state.revision < snapshot().revision)) return;
    setSnapshot(state);
    const current = selected();
    const updated = current && state.rows?.find(item => item.number === current.number);
    if (updated && (updated.baseRefOid !== current.baseRefOid || updated.headRefOid !== current.headRefOid)) {
      ++reviewGeneration; ++reviewRefreshGeneration;
      setSelected(null); setRepositories([]); setReviewLoading(false); setReviewRefreshing(false);
      setReviewError("This pull request changed. Open it again to review the latest changes.");
    }
  }
  function close(id) { if (id !== null) void invokeCommand(invoke, "pull_request_browser_close", { browserId: id }).catch(() => {}); }
  onCleanup(() => { ++epoch; ++openGeneration; ++reviewGeneration; close(browserId); browserId = null; });
  async function open() {
    beforeOpen(); navigate();
    const opening = ++openGeneration;
    // Let already accepted preference writes finish before closing the old
    // browser or loading the persisted preferences for the new one.
    setInitializing(true);
    await transitions.catch(() => {});
    if (opening !== openGeneration) return;
    const currentEpoch = ++epoch;
    ++reviewGeneration; ++reviewRefreshGeneration; ++operation; ++filterSequence;
    close(browserId); browserId = null; transitions = Promise.resolve(); recoveryToken = null;
    setSnapshot(null); setPendingFilters(null); setSelected(null); setRepositories([]); setReviewLoading(false);
    setInitializing(true); setBusy(false); setLocalError("");
    try {
      const opened = await invokeCommand(invoke, "pull_request_browser_open");
      if (epoch !== currentEpoch) { close(opened.browserId); return; }
      browserId = opened.browserId; apply(opened.state, browserId, currentEpoch);
    } catch (e) { if (epoch === currentEpoch) setLocalError(String(e)); }
    finally { if (epoch === currentEpoch) setInitializing(false); }
  }
  // Serialize short state transitions in invocation order, but never queue network
  // refreshes behind one another: newer selections/filters must supersede them.
  function transition(action, refresh = false, filterToken = 0) {
    if (browserId === null || initializing()) return;
    const id = browserId, currentEpoch = epoch, token = ++operation;
    setBusy(true); setLocalError("");
    transitions = transitions.catch(() => {}).then(async () => {
      if (epoch !== currentEpoch || browserId !== id) return;
      try {
        if (recoveryToken !== null) {
          const recovered = await invokeCommand(invoke, "pull_request_browser_transition", { request: { browserId: id, action: { type: "failFetch", pendingToken: recoveryToken } } });
          recoveryToken = null; apply(recovered.state, id, currentEpoch);
        }
        let result = await invokeCommand(invoke, "pull_request_browser_transition", { request: { browserId: id, action } });
        apply(result.state, id, currentEpoch);
        if (filterToken && filterToken === filterSequence && epoch === currentEpoch) setPendingFilters(null);
        if (refresh && epoch === currentEpoch && browserId === id) {
          result = await invokeCommand(invoke, "pull_request_browser_transition", { request: { browserId: id, action: { type: "refresh" } } });
          apply(result.state, id, currentEpoch);
        }
        if (result.pendingToken !== null && epoch === currentEpoch && browserId === id) {
          void invokeCommand(invoke, "pull_request_browser_fetch", { browserId: id, pendingToken: result.pendingToken })
            .then(state => apply(state, id, currentEpoch))
            .catch(async e => {
              if (epoch !== currentEpoch || browserId !== id) return;
              const failedToken = result.pendingToken;
              try {
                const recovered = await invokeCommand(invoke, "pull_request_browser_transition", { request: { browserId: id, action: { type: "failFetch", pendingToken: failedToken } } });
                apply(recovered.state, id, currentEpoch);
              } catch {
                if (epoch === currentEpoch && token === operation) {
                  recoveryToken = failedToken;
                  setSnapshot(state => state ? { ...state, loading: false } : state);
                }
              }
              if (epoch === currentEpoch && token === operation) setLocalError(String(e));
            })
            .finally(() => { if (epoch === currentEpoch && token === operation) setBusy(false); });
        } else if (epoch === currentEpoch && token === operation) setBusy(false);
      } catch (e) {
        if (filterToken && filterToken === filterSequence && epoch === currentEpoch) setPendingFilters(null);
        if (epoch === currentEpoch && token === operation) { setLocalError(String(e)); setBusy(false); }
      }
    });
  }
  function changeWorkspace(id) {
    let candidate = null;
    if (id) { const item = (snapshot()?.candidates || []).find(candidate => key(candidate) === id); if (!item) return; candidate = { workspaceId: item.workspaceId, repositoryId: item.repositoryId }; }
    transition({ type: "select", candidate }, Boolean(candidate));
  }
  function changeScope(value) { transition({ type: "scope", scope: value }); }
  function changeFilter(field, value) {
    if (browserId === null || initializing()) return;
    const next = { ...filters(), [field]: value };
    setPendingFilters(next);
    transition({ type: "filters", filters: { ...next, author: next.author || null } }, true, ++filterSequence);
  }
  function loadMore() {
    if (loading() || stale() || !hasMore() || browserId === null) return;
    transition({ type: "nextPage" });
  }
  function refresh() {
    if (loading() || !snapshot()?.selected || browserId === null) return;
    transition({ type: "refresh" });
  }
  async function openReview(row) {
    if (loading() || stale()) return;
    const pr = rows().find(item => item.number === row.number), candidate = snapshot()?.selected;
    if (!pr || !candidate) return;
    const token = ++reviewGeneration;
    setSelected(pr); setRepositories([]); setReviewError(""); setReviewLoading(true);
    try {
      const repository = await invokeCommand(invoke, "pull_request_review", { request: { workspaceId: candidate.workspaceId, repositoryId: candidate.repositoryId, number: pr.number, baseRefOid: pr.baseRefOid, headRefOid: pr.headRefOid } });
      if (token === reviewGeneration) setRepositories([repository]);
    } catch (e) { if (token === reviewGeneration) setReviewError(String(e)); }
    finally { if (token === reviewGeneration) setReviewLoading(false); }
  }
  async function refreshReview() {
    if (!selected() || reviewRefreshing()) return;
    const context = reviewContext();
    const refreshToken = ++reviewRefreshGeneration;
    setReviewRefreshing(true);
    setReviewError("");
    // The live checkout may have changed since it was first displayed. Keep the
    // current diff mounted while fetching a newly verified snapshot.
    ++liveReviewGeneration;
    liveReviewKey = null;
    liveReviewPromise = null;
    try {
      await ensureReviewCheckout(context);
      assertReviewCurrent(context);
    } catch (e) {
      if (refreshToken === reviewRefreshGeneration) setReviewError(String(e));
    } finally {
      if (refreshToken === reviewRefreshGeneration) setReviewRefreshing(false);
    }
  }
  function reviewRequest(extra = {}) {
    const pr = selected();
    const candidate = snapshot()?.selected;
    if (!pr || !candidate) throw new Error("Select a pull request before looking up source.");
    return { workspaceId: candidate.workspaceId, repositoryId: candidate.repositoryId, number: pr.number, expectedHead: pr.headRefOid, ...extra };
  }
  function reviewContext() {
    const pr = selected(), token = reviewGeneration, request = reviewRequest();
    if (!pr) throw new Error("Select a pull request before looking up source.");
    return { pr, token, request };
  }
  function assertReviewCurrent(context) {
    const current = selected();
    if (context.token !== reviewGeneration || !current || current.number !== context.pr.number || current.headRefOid !== context.pr.headRefOid || current.baseRefOid !== context.pr.baseRefOid)
      throw new Error("The pull request review changed. Reopen it before continuing.");
  }
  async function ensureReviewCheckout(context) {
    const liveGeneration = liveReviewGeneration;
    assertReviewCurrent(context);
    const latest = await invokeCommand(invoke, "pull_request_latest_head", { request: context.request });
    assertReviewCurrent(context);
    if (latest !== context.pr.headRefOid) throw new Error("The pull request has a newer head than the displayed diff. Reopen it to review the latest changes.");
    const key = `${context.token}:${context.request.workspaceId}:${context.request.repositoryId}:${context.pr.number}:${context.pr.headRefOid}`;
    if (!provisioning || provisioning.key !== key) {
      const promise = invokeCommand(invoke, "pull_request_provision", { request: context.request });
      provisioning = { key, promise };
      promise.catch(() => { if (provisioning?.promise === promise) provisioning = null; });
    }
    await provisioning.promise;
    assertReviewCurrent(context);
    const verifiedHead = await invokeCommand(invoke, "pull_request_latest_head", { request: context.request });
    assertReviewCurrent(context);
    if (verifiedHead !== context.pr.headRefOid) throw new Error("The pull request changed while preparing its worktree. Reopen it to review the latest changes.");
    if (liveReviewKey !== key) {
      if (!liveReviewPromise || liveReviewPromise.key !== key) {
        const promise = invokeCommand(invoke, "pull_request_review_live", { request: { ...context.request, expectedBase: context.pr.baseRefOid } });
        liveReviewPromise = { key, promise };
        promise.catch(() => { if (liveReviewPromise?.promise === promise) liveReviewPromise = null; });
      }
      const live = await liveReviewPromise.promise;
      assertReviewCurrent(context);
      if (liveGeneration !== liveReviewGeneration) throw new Error("The pull request review changed. Reopen it before continuing.");
      liveReviewKey = key;
      setRepositories([live]);
    }
  }
  async function ensureSelectedReviewCheckout() {
    const context = reviewContext();
    await ensureReviewCheckout(context);
    return { workspaceId: context.request.workspaceId, repositoryId: context.request.repositoryId, number: context.pr.number };
  }
  async function lookupDefinitions(name) {
    const context = reviewContext();
    await ensureReviewCheckout(context);
    return invokeCommand(invoke, "pull_request_possible_definitions", { request: { ...context.request, name } });
  }
  async function readSource(candidate) {
    const context = reviewContext();
    await ensureReviewCheckout(context);
    return invokeCommand(invoke, "pull_request_source_read", { request: { ...context.request, path: candidate.path } });
  }
  async function loadDiffFiles(repositoryId, path) {
    const pr = selected();
    const token = reviewGeneration;
    const context = reviewContext();
    const identity = { ...context.request, path };
    if (!pr || repositoryId !== identity.repositoryId) throw new Error("The pull request review changed while loading file contents.");
    await ensureReviewCheckout(context);
    const result = await invokeCommand(invoke, "pull_request_diff_contents", { request: identity });
    const current = selected();
    if (token !== reviewGeneration || !current || current.number !== pr.number || current.baseRefOid !== pr.baseRefOid || current.headRefOid !== pr.headRefOid || result.baseSha !== pr.baseRefOid || result.headSha !== pr.headRefOid)
      throw new Error("The pull request changed while loading this file. Reopen it to review the latest changes.");
    return result;
  }
  function back() { ++reviewGeneration; ++reviewRefreshGeneration; ++liveReviewGeneration; liveReviewKey = null; liveReviewPromise = null; setSelected(null); setReviewLoading(false); setReviewRefreshing(false); }
  return { workspaces, workspace, scope, changeScope, authorOptions, filters, rows, loading, initializing, stale, error, hasMore, selected, repositories, reviewLoading, reviewRefreshing, reviewError, open, changeWorkspace, changeFilter, loadMore, refresh, openReview, refreshReview, ensureSelectedReviewCheckout, lookupDefinitions, readSource, loadDiffFiles, back };
}
