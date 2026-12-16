import { For, Show, createEffect, createMemo, createSignal } from "solid-js";
import { Portal } from "solid-js/web";
import { Button, Icon, Modal } from "@ui-lib";
import styles from "../../../application/workArea.module.css";
import { MultiFileDiffView } from "./MultiFileDiffView.tsx";
import { FileTree } from "../../../components/file-navigation/FileTree.tsx";
import { FileNavigatorDivider } from "../../../components/file-navigation/FileNavigatorDivider.tsx";
import { ReviewLayerNavigator } from "./ReviewLayerNavigator.tsx";
import { ChangeReviewOverrideMenu } from "./ChangeReviewOverrideMenu.tsx";
import {
  countReviewLayerFiles,
  effectiveReviewLayers,
  reviewLayersForFile,
  REVIEW_LAYERS,
} from "./reviewLayers.ts";

export function ChangeReviewPanel(props) {
  const [selectedFile, setSelectedFile] = createSignal(null);
  let selectedFileKey = null;
  const [prViewed, setPrViewed] = createSignal({});
  let viewedIdentity;
  createEffect(() => {
    const identity = props.reviewIdentity;
    if (identity !== viewedIdentity) {
      viewedIdentity = identity;
      setPrViewed({});
    }
  });
  const [search, setSearch] = createSignal("");
  const [rulesBusy, setRulesBusy] = createSignal(false);
  const [rulesOpen, setRulesOpen] = createSignal(false);
  const [rulesCandidate, setRulesCandidate] = createSignal(null);
  const [rulesActionError, setRulesActionError] = createSignal("");
  const [discoveryWarning, setDiscoveryWarning] = createSignal("");
  const [overrideMenu, setOverrideMenu] = createSignal(null);
  const [overrideBusy, setOverrideBusy] = createSignal(false);
  const [overrideError, setOverrideError] = createSignal("");
  let autoDiscoveryWorkspace = null;
  let reviewVisit = 0;
  let discoveryGeneration = 0;
  let initialSourceExpanded = false;
  let warningWorkspaceId;
  createEffect(() => {
    const workspaceId = props.workspaceId?.();
    if (workspaceId !== warningWorkspaceId) {
      warningWorkspaceId = workspaceId;
      setDiscoveryWarning("");
    }
  });
  const repositories = createMemo(() => props.repositories() || []);
  const layerCounts = createMemo(() => countReviewLayerFiles(repositories()));
  const selectedLayerIds = () =>
    effectiveReviewLayers(props.visibleLayers?.(), layerCounts());
  const [expandedLayerIds, setExpandedLayerIds] = createSignal([]);
  const rulesYaml = createMemo(() => {
    const saved = props.workspaceRules?.();
    const rules = saved?.workspaceRules ?? [];
    const categories = saved?.categories ?? [];
    const baseline = saved?.baselineRules ?? [];
    return [
      `schemaVersion: ${saved?.schemaVersion ?? 2}`,
      `fallbackCategory: ${saved?.fallbackCategory ?? "otherChanges"}`,
      "categories:",
      ...(categories.length
        ? categories.map((category) => `  - id: ${category.id}\n    label: ${JSON.stringify(category.label)}\n    description: ${JSON.stringify(category.description)}`)
        : [
            '  - { id: lockfiles, label: "Lockfiles", description: "Dependency lockfiles and resolved versions." }',
            '  - { id: generated, label: "Generated", description: "Generated or mechanically produced files." }',
            '  - { id: agentAssets, label: "Agent assets", description: "AI agent instructions, skills, agent definitions, and integrations." }',
            '  - { id: dataFixtures, label: "Data / fixtures", description: "Data files and non-executable test fixtures." }',
            '  - { id: tests, label: "Tests", description: "Test code and test-support files." }',
            '  - { id: docs, label: "Docs", description: "Documentation and help text." }',
            '  - { id: configCi, label: "Config / CI", description: "Build, editor, automation, and CI configuration." }',
            '  - { id: dependencies, label: "Dependencies", description: "Dependency manifests and package metadata." }',
            '  - { id: sourceCode, label: "Source code", description: "Application and library implementation." }',
            '  - { id: otherChanges, label: "Other changes", description: "Fallback for paths without a more specific match." }',
          ]),
      "baselineRules:",
      ...(baseline.length
        ? baseline.map((rule) => `  - categoryId: ${rule.categoryId}\n    matcher: ${JSON.stringify(rule.matcher)}\n    description: ${JSON.stringify(rule.description)}`)
        : [
            '  - { categoryId: lockfiles, matcher: "recognized lockfile basenames", description: "Dependency lockfiles and resolved versions." }',
            '  - { categoryId: generated, matcher: "generated path/filename or linguist-generated at HEAD", description: "Generated or mechanically produced files." }',
            '  - { categoryId: agentAssets, matcher: "recognized agent instructions and plugin paths", description: "AI agent assets." }',
            '  - { categoryId: dataFixtures, matcher: "explicit data path segments; generic *.json after specific rules", description: "Data files and non-executable test fixtures." }',
            '  - { categoryId: tests, matcher: "test path/name conventions", description: "Test code and test-support files." }',
            '  - { categoryId: docs, matcher: "docs path segments or documentation extensions", description: "Documentation and help text." }',
            '  - { categoryId: configCi, matcher: "known CI/config paths and basenames", description: "Build, editor, automation, and CI configuration." }',
            '  - { categoryId: dependencies, matcher: "recognized dependency manifest basenames", description: "Dependency manifests and package metadata." }',
            '  - { categoryId: sourceCode, matcher: "recognized source extensions after higher-priority rules", description: "Application and library implementation." }',
          ]),
      "workspaceRules:",
      ...(rules.length
        ? rules.map((rule) => `  - categoryId: ${rule.categoryId}\n    when: ${JSON.stringify(rule.when)}\n    rationale: ${JSON.stringify(rule.rationale)}\n    examples: [${rule.examples.map((path) => JSON.stringify(path)).join(", ")}]`)
        : ["  []"]),
    ].join("\n");
  });
  const candidateYaml = createMemo(() => {
    const candidate = rulesCandidate()?.proposal;
    if (!candidate) return "";
    const rules = candidate.workspaceRules || [];
    return rules.length
      ? `workspaceRules:\n${rules.map((rule) => `  - categoryId: ${rule.categoryId}\n    when: ${JSON.stringify(rule.when)}\n    rationale: ${JSON.stringify(rule.rationale)}\n    examples: [${rule.examples.map((path) => JSON.stringify(path)).join(", ")}]`).join("\n")}`
      : "workspaceRules: []";
  });
  const discoverRules = async () => {
    const visit = reviewVisit;
    const generation = ++discoveryGeneration;
    setRulesBusy(true);
    setRulesActionError("");
    setDiscoveryWarning("");
    const workspaceId = props.workspaceId?.();
    try {
      const proposal = await props.onRediscover?.();
      if (
        generation === discoveryGeneration &&
        visit === reviewVisit &&
        props.visible() &&
        workspaceId &&
        workspaceId === props.workspaceId?.()
      ) {
        setDiscoveryWarning(proposal?.warning || "");
        setRulesCandidate({ workspaceId, proposal, visit });
      }
    } catch (error) {
      if (
        generation === discoveryGeneration &&
        visit === reviewVisit &&
        props.visible() &&
        workspaceId &&
        workspaceId === props.workspaceId?.()
      )
        setRulesActionError(`Could not discover rules: ${String(error)}`);
    } finally {
      if (generation === discoveryGeneration) setRulesBusy(false);
    }
  };
  createEffect(() => {
    if (!props.visible()) {
      reviewVisit++;
      discoveryGeneration++;
      autoDiscoveryWorkspace = null;
      setRulesCandidate(null);
      setRulesBusy(false);
      setRulesActionError("");
      setDiscoveryWarning("");
      props.onVisibleLayers([]);
      initialSourceExpanded = false;
      return;
    }
    const workspaceId = props.workspaceId?.();
    if (
      props.visible() &&
      !props.readOnly &&
      props.rulesReady?.() &&
      !props.rulesError?.() &&
      workspaceId &&
      !props.workspaceRules?.() &&
      autoDiscoveryWorkspace !== workspaceId
    ) {
      autoDiscoveryWorkspace = workspaceId;
      void discoverRules();
    }
  });
  const acceptRules = async () => {
    const candidate = rulesCandidate();
    if (
      !candidate ||
      candidate.workspaceId !== props.workspaceId?.() ||
      candidate.visit !== reviewVisit
    ) {
      setRulesCandidate(null);
      setRulesActionError("Workspace changed; discover rules again before accepting.");
      return;
    }
    setRulesBusy(true);
    setRulesActionError("");
    try {
      await props.onAcceptRules?.(candidate.proposal, candidate.workspaceId);
      setRulesCandidate(null);
    } catch (error) {
      setRulesActionError(`Could not save rules: ${String(error)}`);
    } finally {
      setRulesBusy(false);
    }
  };
  let previousSelection = null;
  createEffect(() => {
    const selected = selectedLayerIds();
    const selectionKey = selected.join(":");
    const includeSource = !initialSourceExpanded && layerCounts().sourceCode > 0;
    if (selectionKey !== previousSelection || includeSource) {
      previousSelection = selectionKey;
      if (includeSource) initialSourceExpanded = true;
      setExpandedLayerIds(includeSource ? [...new Set([...selected, "sourceCode"])] : selected);
    }
  });
  createEffect(() => {
    const next = repositories();
    const selected = selectedFile();
    if (selected && selectedFileKey) {
      const [repositoryId, ...parts] = selectedFileKey.split(":");
      const replacement = next.find((repository) => repository.repositoryId === repositoryId)?.files.find((entry) => entry.path === parts.join(":"));
      if (replacement) setSelectedFile(replacement);
      else { setSelectedFile(null); selectedFileKey = null; }
    }
  });
  const selectFile = (repositoryId, entry) => { selectedFileKey = `${repositoryId}:${entry.path}`; setSelectedFile(entry); };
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
  const categoryLabel = (id) =>
    REVIEW_LAYERS.find((category) => category.id === id)?.label || id;
  const matchingOverride = (repository, path) => {
    const overrides = repository?.pathOverrides || [];
    const exact = overrides.find(
      (entry) => entry.scope === "file" && entry.path === path,
    );
    if (exact) return exact;
    return overrides
      .filter(
        (entry) =>
          entry.scope === "directory" &&
          path.startsWith(`${entry.path}/`),
      )
      .sort((a, b) => b.path.length - a.path.length)[0];
  };
  const directOverride = (menu) =>
    (menu?.repository?.pathOverrides || []).some(
      (entry) => entry.scope === menu.scope && entry.path === menu.path,
    );
  const openOverrideMenu = (event, repository, path, scope, trigger) => {
    event.preventDefault();
    setOverrideError("");
    setOverrideMenu({
      x: event.clientX,
      y: event.clientY,
      repository,
      path,
      scope,
      trigger: trigger || event.currentTarget,
    });
  };
  const saveOverride = async (menu, categoryId) => {
    setOverrideBusy(true);
    setOverrideError("");
    try {
      await props.onSetPathOverride?.(
        menu.repository.repositoryId,
        menu.path,
        menu.scope,
        categoryId,
      );
    } catch (error) {
      setOverrideError(`Could not update category override: ${String(error)}`);
    } finally {
      setOverrideBusy(false);
    }
  };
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
                    const tree = () => (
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
                              onSelect={(entry) => selectFile(repository.repositoryId, entry)}
                              onFileContextMenu={props.readOnly ? undefined : (event, entry) =>
                                openOverrideMenu(
                                  event,
                                  repository,
                                  entry.path,
                                  "file",
                                )
                              }
                              onFolderContextMenu={props.readOnly ? undefined : (event, path) =>
                                openOverrideMenu(
                                  event,
                                  repository,
                                  path,
                                  "directory",
                                )
                              }
                            />
                          )}
                        </Show>
                    );
                    return group.source === "branch" ? tree() : (
                      <details open>
                        <summary>{group.label} ({group.files.length})</summary>
                        {tree()}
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
      role={props.readOnly ? "region" : "tabpanel"}
      aria-label={props.readOnly ? "Pull request changes" : undefined}
      aria-labelledby={props.readOnly ? undefined : "show-change-review"}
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
          <Show when={overrideError()}>
            <span role="alert">{overrideError()}</span>
          </Show>
          <Show when={!props.readOnly}><div class="change-review-rules">
            <Button status={rulesActionError() || props.rulesError?.() ? "error" : discoveryWarning() || props.rulesWarning?.() ? "warning" : undefined} aria-expanded={rulesOpen()} aria-controls="change-review-rules-popover" onClick={() => setRulesOpen(!rulesOpen())}>
              Rules <Icon name="chevron" />
            </Button>
            <Show when={rulesOpen()}>
            <div id="change-review-rules-popover" class="change-review-rules-popover">
              <div class="change-review-rules-content">
              <Show
                when={!props.rulesError?.()}
                fallback={
                  <p role="status">
                    Saved rules could not be loaded; no saved-rules configuration is shown.
                  </p>
                }
              >
                <pre aria-label="Effective Change Review rules" aria-hidden={rulesBusy()} classList={{ "is-loading": rulesBusy() }}>{rulesYaml()}</pre>
              </Show>
              <Show when={rulesBusy()}><div class="change-review-rules-loading" role="status">Discovering new file rules...</div></Show>
              </div>
              <Show when={props.rulesError?.() || rulesActionError()}>
                <div class="change-review-rules-errors" tabindex="0">
                  <Show when={props.rulesError?.()}><p role="alert">{props.rulesError()}</p></Show>
                  <Show when={rulesActionError()}><p role="alert">{rulesActionError()}</p></Show>
                </div>
              </Show>
              <Show when={props.rulesWarning?.()}><p role="status">{props.rulesWarning()}</p></Show>
              <Show when={discoveryWarning()}><p role="status">{discoveryWarning()}</p></Show>
              <Button
                type="button"
                disabled={rulesBusy()}
                onClick={discoverRules}
              >
                Rediscover rules
              </Button>
            </div>
            </Show>
          </div></Show>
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
      <Portal>
        <Modal
          open={() => Boolean(rulesCandidate())}
          title="Review proposed Change Review rules"
          closeDisabled={rulesBusy()}
          onCloseRequest={() => setRulesCandidate(null)}
          footer={() => (
            <>
              <Button
                type="button"
                variant="secondary"
                disabled={rulesBusy()}
                onClick={() => setRulesCandidate(null)}
              >
                Cancel
              </Button>
              <Button type="button" disabled={rulesBusy()} onClick={acceptRules}>
                Replace Workspace rules
              </Button>
            </>
          )}
        >
          <p>Inventory preview using the proposed rules. Confirm to replace this Workspace’s saved rules.</p>
          <Show when={discoveryWarning()}><p role="status">{discoveryWarning()}</p></Show>
          <ul aria-label="Proposed category preview">
            <For each={rulesCandidate()?.proposal?.preview || []}>
              {(category) => (
                <li>
                  {REVIEW_LAYERS.find((entry) => entry.id === category.categoryId)?.label || category.categoryId}
                  {` (${category.count})`}
                  <Show when={category.examples?.length}>
                    {`: ${category.examples.join(", ")}`}
                  </Show>
                </li>
              )}
            </For>
          </ul>
          <pre aria-label="Proposed Workspace rules">{candidateYaml()}</pre>
        </Modal>
      </Portal>
      <Portal>
        <ChangeReviewOverrideMenu
          menu={overrideMenu}
          onClose={() => setOverrideMenu(null)}
          categories={REVIEW_LAYERS}
          categoryLabel={categoryLabel}
          busy={overrideBusy}
          directOverride={() => directOverride(overrideMenu())}
          effectiveOverride={() => {
            const menu = overrideMenu();
            return menu ? matchingOverride(menu.repository, menu.path) : null;
          }}
          onChoose={saveOverride}
        />
      </Portal>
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
            onLocalFileViewed={(repositoryId, path, source, viewed) => setPrViewed((current) => ({ ...current, [`${repositoryId}:${source}:${path}`]: viewed }))}
            localViewed={prViewed}
            onLoadDiffFiles={props.onLoadDiffFiles}
            readOnly={props.readOnly}
            onFunctionLookup={props.onFunctionLookup}
            onExplainLine={props.onExplainLine}
          />
        </div>
      </Show>
    </section>
  );
}
