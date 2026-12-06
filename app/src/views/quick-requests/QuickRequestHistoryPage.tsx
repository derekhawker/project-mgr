import { createMemo, createSignal, For, Show } from "solid-js";
import { Button, Input } from "@ui-lib";
import { AppPageLayout } from "../../components/page/AppPageLayout.tsx";
import { QuickRequestList } from "./QuickRequestList.tsx";
import { groupQuickRequests } from "./quickRequestGroups.ts";
import pageStyles from "./QuickRequestHistoryPage.module.css";
import styles from "../../application/workArea.module.css";

export function QuickRequestHistoryPage(props) {
  const [localQuery, setLocalQuery] = createSignal("");
  const query = () => props.query?.() ?? localQuery();
  const [deleteMode, setDeleteMode] = createSignal(false);
  const [selectedIds, setSelectedIds] = createSignal(new Set());
  const groups = createMemo(() => groupQuickRequests(props.records()));
  const startDelete = (record) => {
    setSelectedIds(new Set([record.task.id]));
    setDeleteMode(true);
  };
  const toggleDelete = (id) =>
    setSelectedIds((current) => {
      const next = new Set(current);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  const cancelDelete = () => {
    setDeleteMode(false);
    setSelectedIds(new Set());
  };
  return (
    <section
      id="quick-request-full-list"
      class={`quick-request-full-list ${pageStyles.page} ${styles.quickRequests}`}
      hidden={!props.visible()}
      aria-labelledby="quick-request-full-title"
    >
      <AppPageLayout
        type="Quick Requests"
        name="All"
        id="quick-request-full-title"
      >
        <div class={pageStyles.pageActions}>
          <Button
            id="new-quick-request"
            variant="primary"
            onClick={props.onNew}
          >
            New Quick Request
          </Button>
        </div>
        <label class="visually-hidden" for="quick-request-search">
          Search Quick Request titles
        </label>
        <Input
          id="quick-request-search"
          type="search"
          value={query()}
          placeholder="Search Quick Request titles…"
          autocomplete="off"
          onInput={(event) => {
            setLocalQuery(event.currentTarget.value);
            props.onSearch?.(event.currentTarget.value);
          }}
        />
        <Show when={deleteMode()}>
          <div class={pageStyles.bulkActions}>
            <Button onClick={cancelDelete}>Cancel</Button>
            <Button
              variant="danger"
              disabled={!selectedIds().size}
              onClick={() => {
                void props.onDeleteMany([...selectedIds()]).then(cancelDelete);
              }}
            >
              Delete selected ({selectedIds().size})
            </Button>
          </div>
        </Show>
        <For each={groups()}>
          {(group) => (
            <section class={pageStyles.group} aria-label={group.label}>
              <h2 class={pageStyles.groupHeading}>{group.label}</h2>
              <ul class="quick-request-full-items">
                <QuickRequestList
                  records={() => group.records}
                  history={() => true}
                  query={query}
                  selectedId={props.selectedId}
                  onOpen={props.onOpen}
                  onDelete={startDelete}
                  onPin={props.onPin}
                  deleteMode={deleteMode}
                  selectedDeleteIds={selectedIds}
                  onToggleDelete={toggleDelete}
                />
              </ul>
            </section>
          )}
        </For>
        <Show when={query().trim() && props.records().length === 0}>
          <p>No Quick Requests match your search.</p>
        </Show>
      </AppPageLayout>
    </section>
  );
}
