import { createMemo, createSignal, createUniqueId, For, Show } from "solid-js";
import { Button, FilterableSelect, Input, Select } from "@ui-lib";
import { AppPageLayout } from "../../components/page/AppPageLayout.tsx";
import styles from "./PullRequestsPage.module.css";

export type PullRequestChoice = { value: string; label: string };
export type PullRequestRow = {
  number: number;
  title: string;
  author: string;
  state: string;
  draft: boolean;
  /** Optional repository or other context shown beside the PR number. */
  context?: string;
};
export type PullRequestFilters = {
  state: string;
  author: string;
  draft: string;
  sort: string;
};

/** Controlled presentation only. The caller owns fetching, filtering and navigation. */
export type PullRequestsPageProps = {
  workspaces: PullRequestChoice[];
  workspace: string;
  onWorkspaceChange: (value: string) => void;
  workspaceScope: string;
  onWorkspaceScopeChange: (value: string) => void;
  filters: PullRequestFilters;
  stateOptions: PullRequestChoice[];
  authorOptions: PullRequestChoice[];
  draftOptions: PullRequestChoice[];
  sortOptions: PullRequestChoice[];
  onFilterChange: (field: keyof PullRequestFilters, value: string) => void;
  pullRequests: PullRequestRow[];
  onOpen: (pullRequest: PullRequestRow) => void;
  loading?: boolean;
  initializing?: boolean;
  stale?: boolean;
  hidden?: boolean;
  error?: string | null;
  hasMore?: boolean;
  onLoadMore?: () => void;
  onRefresh?: () => void;
  onBack?: () => void;
};

export function PullRequestsPage(props: PullRequestsPageProps) {
  const id = createUniqueId();
  const [query, setQuery] = createSignal("");
  const visibleWorkspaces = createMemo(() => {
    const search = query().trim().toLocaleLowerCase();
    return props.workspaces.filter((workspace) => workspace.label.toLocaleLowerCase().includes(search));
  });
  const selectedWorkspace = () => props.workspaces.find((workspace) => workspace.value === props.workspace);
  return (
    <section class={styles.page} aria-label="Pull requests" hidden={props.hidden}>
      <AppPageLayout type="Pull requests" name="Browse" fullWidth fill fillContent>
        <div class={styles.browser}>
          <Show when={props.onBack}>
            <div><Button onClick={() => props.onBack?.()}>Back</Button></div>
          </Show>
          <div class={styles.columns}>
            <section class={styles.workspacePane} aria-label="Workspaces">
              <div class={styles.workspaceToolbar}>
                <Select inlineLabel label="Scope" disabled={props.initializing} options={[{ value: "recent", label: "Recent Workspaces" }, { value: "all", label: "All Workspaces" }]} value={props.workspaceScope} onChange={props.onWorkspaceScopeChange} />
                <label for={`${id}-search`}>Search Workspaces</label>
                <Input id={`${id}-search`} type="search" placeholder="Search Workspaces…" value={query()} disabled={props.initializing} onInput={(event) => setQuery(event.currentTarget.value)} />
              </div>
              <ul class={styles.workspaceList} aria-label="Workspace list" aria-busy={!!props.initializing}>
                <Show when={visibleWorkspaces().length} fallback={<li class={styles.emptyWorkspace}>{props.initializing ? "Loading Workspaces…" : "No Workspaces found."}</li>}>
                  <For each={visibleWorkspaces()}>{(workspace) => {
                    const separator = () => workspace.label.lastIndexOf(" — ");
                    return <li>
                      <Button variant="ghost" class={styles.workspaceRow} aria-pressed={props.workspace === workspace.value} disabled={props.initializing} onClick={() => props.onWorkspaceChange(workspace.value)}>
                        <span>{separator() < 0 ? workspace.label : workspace.label.slice(0, separator())}</span>
                        <Show when={separator() >= 0}><span class={styles.repository}>{workspace.label.slice(separator() + 3)}</span></Show>
                      </Button>
                    </li>;
                  }}</For>
                </Show>
              </ul>
            </section>
            <section class={styles.pullRequestPane} aria-label="Pull request list">
              <h2 class={styles.paneHeading}>{selectedWorkspace()?.label ?? "Pull requests"}</h2>
        <div class={styles.filters} aria-label="Pull request filters">
          <Select inlineLabel disabled={props.initializing} id={`${id}-state`} label="State" options={props.stateOptions} value={props.filters.state} onChange={(value: string) => props.onFilterChange("state", value)} />
          <FilterableSelect inlineLabel disabled={props.initializing} id={`${id}-author`} label="Author" searchLabel="Filter authors" options={props.authorOptions} value={props.filters.author} onChange={(value: string) => props.onFilterChange("author", value)} />
          <Select inlineLabel disabled={props.initializing} id={`${id}-draft`} label="Draft" options={props.draftOptions} value={props.filters.draft} onChange={(value: string) => props.onFilterChange("draft", value)} />
          <Select inlineLabel disabled={props.initializing} id={`${id}-sort`} label="Sort" options={props.sortOptions} value={props.filters.sort} onChange={(value: string) => props.onFilterChange("sort", value)} />
          <Button aria-disabled={!!props.loading || !props.workspace || !props.onRefresh} onClick={() => { if (!props.loading && props.workspace) props.onRefresh?.(); }}>Refresh pull requests</Button>
        </div>
        <div class={styles.status} aria-live="polite">
          <Show when={props.loading}>Loading pull requests…</Show>
          <Show when={props.error}><span role="alert">{props.error}</span></Show>
        </div>
        <Show when={!props.loading && !props.error && props.pullRequests.length === 0}>
          <p>{props.workspace ? "No pull requests match these filters." : "Choose a Workspace to browse pull requests."}</p>
        </Show>
        <ul class={styles.list} aria-busy={!!props.loading}>
          <For each={props.pullRequests}>
            {(pr) => (
              <li class={styles.row}>
                <div class={styles.rowContent}>
                  <Button disabled={props.loading || props.stale} variant="ghost" class={styles.title} onClick={() => props.onOpen(pr)}>{pr.title}</Button>
                  <div class={styles.meta}>
                    <span>#{pr.number}</span>
                    <Show when={pr.context}><span>{pr.context}</span></Show>
                    <span>by {pr.author}</span>
                    <span>{pr.state}</span>
                    <Show when={pr.draft}><span>Draft</span></Show>
                  </div>
                </div>
              </li>
            )}
          </For>
        </ul>
        <Show when={props.hasMore}>
          <Button class={styles.loadMore} disabled={props.loading || props.stale || !props.onLoadMore} onClick={() => props.onLoadMore?.()}>Load more</Button>
        </Show>
            </section>
          </div>
        </div>
      </AppPageLayout>
    </section>
  );
}
