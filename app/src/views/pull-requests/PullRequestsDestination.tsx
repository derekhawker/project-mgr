import { createEffect, createSignal, Show } from "solid-js";
import { createStore, reconcile } from "solid-js/store";
import { Button, Icon } from "@ui-lib";
import styles from "../../application/navigation.module.css";
import { ChangeReviewPanel } from "../workspace/change-review/ChangeReviewPanel.tsx";
import { PullRequestsPage } from "./PullRequestsPage.tsx";
import { PossibleDefinitionsPanel } from "./PossibleDefinitionsPanel.tsx";
import { filterOptions } from "./pullRequestsController.ts";
import { PullRequestTools } from "./PullRequestTools.tsx";
import reviewStyles from "./PullRequestReview.module.css";

export function PullRequestsNavigationButton(props) {
  return <div class={styles.portsSlot}><Button class={styles.directoriesButton} aria-label="Open pull requests" onClick={props.onOpen}><Icon name="branch" muted />Pull requests</Button></div>;
}

export function PullRequestsDestination(props) {
  const c = props.controller;
  const [list, setList] = createStore({ rows: [] });
  const [workspaceOptions, setWorkspaceOptions] = createStore({ items: [] });
  const [showLoadMore, setShowLoadMore] = createSignal(false);
  const [definitionRequest, setDefinitionRequest] = createSignal(null);
  let workspace = "";
  createEffect(() => setWorkspaceOptions("items", reconcile(c.workspaces(), { key: "value" })));
  createEffect(() => {
    const nextWorkspace = c.workspace();
    if (workspace !== nextWorkspace) {
      workspace = nextWorkspace;
      setList("rows", []);
      setShowLoadMore(false);
    }
    setList("rows", reconcile(c.rows().map(pr => ({ number: pr.number, title: pr.title, author: pr.author?.login || "Unknown", state: pr.state, draft: pr.isDraft, context: pr.baseRepository?.nameWithOwner })), { key: "number" }));
  });
  createEffect(() => {
    const hasMore = c.hasMore();
    if (hasMore || (!c.loading() && !c.stale())) setShowLoadMore(hasMore);
  });
  return <>
    <PullRequestsPage hidden={Boolean(c.selected())} workspaceScope={c.scope()} onWorkspaceScopeChange={c.changeScope} authorOptions={c.authorOptions()} workspaces={workspaceOptions.items} workspace={c.workspace()} onWorkspaceChange={c.changeWorkspace} filters={c.filters()} {...filterOptions} onFilterChange={c.changeFilter} pullRequests={list.rows} onOpen={c.openReview} loading={c.loading()} initializing={c.initializing()} stale={c.stale()} error={c.error()} hasMore={showLoadMore()} onLoadMore={c.loadMore} onRefresh={c.refresh} />
   <Show when={c.selected()}>
       <div class={`change-review-page ${reviewStyles.page}`} hidden={Boolean(props.terminalActive?.())}>
          <header class={reviewStyles.heading}><Button onClick={c.back}>Back to pull requests</Button><strong>#{c.selected()?.number} {c.selected()?.title}</strong>
            <Show when={!c.reviewLoading()}><Button type="button" disabled={c.reviewRefreshing()} onClick={c.refreshReview} aria-label="Refresh pull request changes">{c.reviewRefreshing() ? "Refreshing changes…" : "Refresh changes"}</Button></Show>
           <Show when={props.toolsProps?.terminals?.().length}><Button onClick={props.toolsProps.onShowTerminal}>Show terminals</Button></Show>
          <Show when={props.toolsProps}><PullRequestTools class={reviewStyles.tools} {...props.toolsProps} available={() => Boolean(c.selected())} /></Show>
       </header>
      <Show when={c.reviewLoading()}><p role="status">Loading pull request changes…</p></Show>
       <Show when={c.reviewRefreshing()}><p role="status">Refreshing verified pull request changes…</p></Show>
       <Show when={c.reviewError()}><p role="alert">{c.reviewError()}</p></Show>
      <PossibleDefinitionsPanel
        contextKey={JSON.stringify([c.workspace(), c.selected()?.number, c.selected()?.headRefOid])}
        request={definitionRequest}
        onLookup={c.lookupDefinitions}
        onReadSource={c.readSource}
      />
          <ChangeReviewPanel readOnly reviewIdentity={JSON.stringify([c.workspace(), c.selected()?.number, c.selected()?.headRefOid])} repositories={c.repositories} visible={() => true} loading={c.reviewLoading} error={c.reviewError} mode={props.mode} visibleLayers={props.visibleLayers} summary={() => ""} workspaceId={() => null} rulesReady={() => false} navigatorWidth={props.navigatorWidth} onNavigatorResize={props.onNavigatorResize} onMode={props.onMode} onVisibleLayers={props.onVisibleLayers} onFunctionLookup={(name) => setDefinitionRequest({ name })} onLoadDiffFiles={c.loadDiffFiles} onExplainLine={props.toolsProps?.onExplainLine} />
    </div>
  </Show></>;
}
