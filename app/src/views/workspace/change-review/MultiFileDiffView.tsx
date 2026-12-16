import { createEffect, createSignal, onCleanup, Show } from "solid-js";
import styles from "./MultiFileDiffView.module.css";
import { buildReviewItems, createReviewHeaderPrefix } from "./reviewItems.ts";
import { getPartialDiffLineContent } from "./diffLineContent.ts";

export function createReviewDiffFilesLoader({ resolveEntry, loadContents, isCurrent, onError, onSuccess }) {
  return async (fileDiff) => {
    const entry = resolveEntry(fileDiff);
    const file = entry?.file;
    try {
      if (!entry || !loadContents) throw new Error("Full file contents are unavailable.");
      const contents = await loadContents(
        entry.repository.repositoryId,
        file.path,
        file.changeSource || "workingTree",
      );
      if (!isCurrent(entry, fileDiff)) throw new Error("The review changed while loading file contents.");
      if (
        typeof contents?.oldContents !== "string" ||
        typeof contents?.newContents !== "string"
      )
        throw new Error("The file-content provider returned incomplete contents.");
      onSuccess?.();
      return {
        oldFile: { name: file.path, contents: contents.oldContents },
        newFile: { name: file.path, contents: contents.newContents },
      };
    } catch (error) {
      onError?.(file?.path || fileDiff.name || "file", error);
      throw error;
    }
  };
}

export function MultiFileDiffView(props) {
  const [loadError, setLoadError] = createSignal("");
  const [viewerReady, setViewerReady] = createSignal(false);
  let root;
  let viewer;
  let viewerOptions;
  let viewerItems = [];
  let itemByFile = new Map();
  let fileByDiff = new Map();
  let fileByDiffKey = new Map();
  let generation = 0;
  let lastSelectedFile;

  createEffect(() => {
    const visible = props.visible();
    const repositories = props.repositories() || [];
    const localViewed = props.localViewed?.() || {};
    if (!visible || !root) return;

    const request = ++generation;
    setLoadError("");
    void import("@pierre/diffs")
      .then(({ CodeView, parsePatchFiles, createGutterUtilityContentNode }) => {
        if (request !== generation || !root) return;
        if (!viewer) {
          viewerOptions = {
            theme: { dark: "pierre-dark", light: "pierre-light" },
            stickyHeaders: true,
            diffStyle: props.mode(),
            loadDiffFiles: props.onLoadDiffFiles && createReviewDiffFilesLoader({
              resolveEntry: (fileDiff) => {
                const key = fileDiff.reviewKey || fileDiff.cacheKey;
                return fileByDiff.get(fileDiff) || fileByDiffKey.get(key);
              },
              loadContents: props.onLoadDiffFiles,
              isCurrent: (entry, fileDiff) =>
                Boolean(root) &&
                (fileByDiff.get(fileDiff) || fileByDiffKey.get(fileDiff.reviewKey || fileDiff.cacheKey)) === entry,
              onError: (path, error) => {
                if (root)
                  setLoadError(`Could not expand unchanged context for ${path}: ${String(error)}`);
              },
              onSuccess: () => setLoadError(""),
            }),
            layout: { paddingTop: 8, paddingBottom: 16, gap: 12 },
            renderHeaderPrefix: (fileDiff) =>
              createReviewHeaderPrefix({
                fileByDiff,
                fileByDiffKey,
                itemByFile,
                items: viewerItems,
                viewer,
                onViewedChange: props.readOnly ? props.onLocalFileViewed : props.onFileViewed,
                localViewed: props.readOnly ? props.localViewed?.() || {} : undefined,
                onError: (error) =>
                  setLoadError(`Could not save viewed state: ${String(error)}`),
                onSuccess: () => setLoadError(""),
                styles,
              })(fileDiff),
            enableGutterUtility: Boolean(props.onExplainLine),
            renderGutterUtility: (getHoveredLine, context) => {
              if (!props.onExplainLine) return;
              const container = createGutterUtilityContentNode();
              const button = document.createElement("button");
              button.type = "button";
              button.className = "diffs-gutter-utility-button";
              button.setAttribute("aria-label", "Ask OpenCode to explain this line");
              button.textContent = "Explain";
              container.append(button);
              button.addEventListener("click", () => {
                const hovered = getHoveredLine();
                const fileDiff = context.item?.fileDiff;
                const entry = fileDiff && (fileByDiff.get(fileDiff) || fileByDiffKey.get(fileDiff.reviewKey || fileDiff.cacheKey));
                if (!root || !entry || !hovered || !props.onExplainLine) return;
                const content = getPartialDiffLineContent(fileDiff, hovered.side, hovered.lineNumber);
                if (typeof content !== "string") return;
                props.onExplainLine({
                  path: entry.file.path,
                  lineNumber: hovered.lineNumber,
                  side: hovered.side,
                  content,
                });
              });
              return container;
            },
          };
          viewer = new CodeView(viewerOptions);
          viewer.setup(root);
          setViewerReady(true);
        }
        const review = buildReviewItems(repositories, parsePatchFiles, localViewed);
        itemByFile = review.itemByFile;
        fileByDiff = review.fileByDiff;
        fileByDiffKey = review.fileByDiffKey;
        viewerItems = review.items;
        viewer.setItems(review.items);
        if (props.selectedFile()) scrollToFile(props.selectedFile());
      })
      .catch((error) => {
        if (request === generation)
          setLoadError(`Could not load the diff viewer: ${String(error)}`);
      });

    onCleanup(() => {
      generation++;
    });
  });

  createEffect(() => {
    const mode = props.mode();
    if (viewerReady()) {
      viewerOptions = { ...viewerOptions, diffStyle: mode };
      viewer?.setOptions(viewerOptions);
    }
  });

  createEffect(() => {
    const selected = props.selectedFile();
    if (selected && selected !== lastSelectedFile && viewer)
      scrollToFile(selected);
    lastSelectedFile = selected;
  });

  onCleanup(() => {
    generation++;
    viewer?.cleanUp();
    viewer = undefined;
  });

  function scrollToFile(file) {
    const id = itemByFile.get(file);
    if (!id || !viewer) return;
    viewer.scrollTo({ type: "item", id, behavior: "smooth-auto" });
  }

  return (
    <section
      class={`change-review-diff-pane ${styles.pane}`}
      aria-label="All changed-file diffs"
      onDblClick={(event) => {
        if (!props.onFunctionLookup) return;
        // The renderer uses shadow roots. Prefer its local selection when the
        // browser exposes it; window selection is the cross-browser fallback.
        const target = event.composedPath()[0];
        const tree = target?.getRootNode?.();
        const selection = tree?.getSelection?.() || window.getSelection();
        const name = selection?.toString().trim();
        if (name) props.onFunctionLookup(name);
      }}
    >
      <Show when={loadError()}>
        <p role="alert">{loadError()}</p>
      </Show>
      <div class={styles.viewport} ref={(element) => (root = element)} />
    </section>
  );
}
