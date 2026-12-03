import { For, Show, createEffect, createMemo, createSignal } from "solid-js";
import styles from "../../../application/workArea.module.css";
import { MultiFileDiffView } from "./MultiFileDiffView.tsx";
import { FileTree } from "../../../components/file-navigation/FileTree.tsx";
import { FileNavigatorDivider } from "../../../components/file-navigation/FileNavigatorDivider.tsx";
import { ReviewLayerNavigator } from "./ReviewLayerNavigator.tsx";
import {
  countReviewLayerFiles,
  effectiveReviewLayers,
  reviewLayersForFile,
} from "./reviewLayers.ts";

export function ChangeReviewPanel(props) {
  const [selectedFile, setSelectedFile] = createSignal(null);
  const [search, setSearch] = createSignal("");
  const repositories = createMemo(() => props.repositories() || []);
  const layerCounts = createMemo(() => countReviewLayerFiles(repositories()));
  const selectedLayerIds = () =>
    effectiveReviewLayers(props.visibleLayers?.(), layerCounts());
  const [expandedLayerIds, setExpandedLayerIds] = createSignal([]);
  let previousSelection = null;
  createEffect(() => {
    const selected = selectedLayerIds();
    const selectionKey = selected.join(":");
    if (selectionKey !== previousSelection) {
      previousSelection = selectionKey;
      setExpandedLayerIds(selected);
    }
  });
  createEffect(() => {
    repositories();
    setSelectedFile(null);
  });
  const visibleFiles = (repository) =>
    repository.files.filter((entry) =>
      reviewLayersForFile(entry).some((layer) =>
        selectedLayerIds().includes(layer),
      ),
    );
  const filteredRepositories = createMemo(() =>
    repositories().map((repository) => ({
      ...repository,
      totalFileCount: repository.files.length,
      files: visibleFiles(repository),
    })),
  );
  const allFiles = () => repositories().flatMap(visibleFiles);
  const file = () =>
    (allFiles().includes(selectedFile()) ? selectedFile() : allFiles()[0]) ||
    null;
  const selectedRepository = () =>
    repositories().find((repository) => repository.files.includes(file())) ||
    (repositories().length === 1 ? repositories()[0] : null);
  const selectLayer = (layerId, shiftKey) => {
    if (layerCounts()[layerId] === 0) return;
    const current = selectedLayerIds();
    let next;
    if (!shiftKey) {
      next = [layerId];
    } else if (current.includes(layerId)) {
      next =
        current.length > 1 ? current.filter((id) => id !== layerId) : current;
    } else {
      next = [...current, layerId];
    }
    if (next.join(":") !== current.join(":")) {
      props.onVisibleLayers(next);
    }
  };
  const toggleLayerExpanded = (layerId) =>
    setExpandedLayerIds((current) =>
      current.includes(layerId)
        ? current.filter((id) => id !== layerId)
        : [...current, layerId],
    );
  const renderLayerFiles = (layerId) => (
    <div class="change-review-layer-files">
      <For each={repositories()}>
        {(repository) => {
          const layerFiles = () =>
            repository.files.filter((entry) =>
              reviewLayersForFile(entry).includes(layerId),
            );
          return (
            <Show when={layerFiles().length > 0}>
              <section class="change-review-layer-repository">
                <Show when={repositories().length > 1}>
                  <h3 title={repository.path}>{repository.name}</h3>
                </Show>
                <For
                  each={[
                    {
                      source: "branch",
                      label: "Branch changes",
                      files: layerFiles().filter(
                        (entry) => entry.changeSource === "branch",
                      ),
                    },
                    {
                      source: "workingTree",
                      label: "Local changes",
                      files: layerFiles().filter(
                        (entry) => entry.changeSource !== "branch",
                      ),
                    },
                  ].filter((group) => group.files.length > 0)}
                >
                  {(group) => {
                    const matchingFiles = createMemo(() =>
                      group.files.filter((entry) =>
                        entry.path
                          .toLocaleLowerCase()
                          .includes(search().trim().toLocaleLowerCase()),
                      ),
                    );
                    return (
                      <details open>
                        <summary>
                          {group.label} ({group.files.length})
                        </summary>
                        <Show
                          when={matchingFiles().length ? matchingFiles() : null}
                          keyed
                          fallback={
                            <p class="change-review-empty-search">
                              No matching files.
                            </p>
                          }
                        >
                          {(files) => (
                            <FileTree
                              files={files}
                              isSelected={(entry) => file() === entry}
                              onSelect={setSelectedFile}
                              renderFile={(entry, name) =>
                                `${name} · ${entry.status}`
                              }
                            />
                          )}
                        </Show>
                      </details>
                    );
                  }}
                </For>
              </section>
            </Show>
          );
        }}
      </For>
    </div>
  );
  return (
    <section
      id="change-review-page"
      class={`change-review-page ${styles.review}`}
      hidden={!props.visible()}
      role="tabpanel"
      aria-labelledby="show-change-review"
      tabindex="0"
    >
      <header class="change-review-heading">
        <Show when={selectedRepository()}>
          {(repository) => (
            <div
              class="change-review-current-repository"
              title={repository().path}
              aria-label={`${repository().name}, ${repository().path}, ${repository().files.length} files`}
            >
              <strong>
                {repository().name} ({repository().files.length})
              </strong>
              <span>
                Compare with: {repository().comparisonTarget || "unavailable"}
                {repository().mergeBase
                  ? ` · merge base ${repository().mergeBase.slice(0, 8)}`
                  : ""}
              </span>
            </div>
          )}
        </Show>
        <Show
          when={!repositories().length && !props.error() && props.summary()}
        >
          <p role="status">{props.summary()}</p>
        </Show>
        <div class="change-review-actions">
          <label class="change-review-mode">
            <span>Split diff</span>
            <input
              type="checkbox"
              role="switch"
              aria-label="Split diff"
              checked={props.mode() === "split"}
              onChange={(event) =>
                props.onMode(event.currentTarget.checked ? "split" : "unified")
              }
            />
          </label>
        </div>
      </header>
      <Show when={!props.loading?.()}>
        <div
          class="change-review-content"
          style={{
            "--navigator-width": `${props.navigatorWidth?.() ?? 285}px`,
          }}
        >
          <aside
            class="change-review-files"
            aria-label="Review layers and changed files"
          >
            <label class="change-review-search">
              <input
                type="search"
                placeholder="Search changed files"
                aria-label="Search changed files"
                value={search()}
                onInput={(event) => setSearch(event.currentTarget.value)}
              />
            </label>
            <For each={repositories()}>
              {(repository) => (
                <Show when={repository.comparisonError}>
                  <p class="change-review-error">
                    {repository.name}: {repository.comparisonError}
                  </p>
                </Show>
              )}
            </For>
            <Show
              when={
                repositories().length > 0 &&
                repositories().every(
                  (repository) => repository.files.length === 0,
                )
              }
            >
              <p>
                {repositories().some((repository) => repository.comparisonError)
                  ? "No working-tree changes to list. Comparison diff is unavailable."
                  : "No changed files against the selected comparison branch or in the working tree."}
              </p>
            </Show>
            <ReviewLayerNavigator
              layerCounts={layerCounts}
              selectedLayers={selectedLayerIds}
              expandedLayers={expandedLayerIds}
              onSelect={selectLayer}
              onToggleExpanded={toggleLayerExpanded}
              renderLayerFiles={renderLayerFiles}
            />
            <Show
              when={
                repositories().some(
                  (repository) => repository.files.length > 0,
                ) && !allFiles().length
              }
            >
              <p>No changes match the selected layers.</p>
            </Show>
            <Show when={!repositories().length}>
              <p>
                {props.error() ||
                  "This workspace has no repositories to review."}
              </p>
            </Show>
          </aside>
          <FileNavigatorDivider
            width={props.navigatorWidth}
            onResize={props.onNavigatorResize}
          />
          <MultiFileDiffView
            repositories={filteredRepositories}
            selectedFile={file}
            mode={props.mode}
            visible={props.visible}
            onFileViewed={props.onFileViewed}
          />
        </div>
      </Show>
    </section>
  );
}
