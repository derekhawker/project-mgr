export function buildReviewItems(repositories, parsePatchFiles, localViewed = {}) {
  const items = [];
  const itemByFile = new Map();
  const fileByDiff = new Map();
  const fileByDiffKey = new Map();

  for (const repository of repositories) {
    for (const file of repository.files) {
      const source = file.changeSource || "workingTree";
      const viewed = localViewed[`${repository.repositoryId}:${source}:${file.path}`] ?? file.viewed;
      const prefix = [repository.repositoryId, source, file.path]
        .map(encodeURIComponent)
        .join(":");
      if (!file.diff || file.diffError) {
        const id = `${prefix}:unavailable`;
        const fileContents = {
          reviewKey: prefix,
          name: file.path,
          contents: `Diff unavailable\n\n${file.diffError || "No text diff is available."}`,
        };
        items.push({
          id,
          type: "file",
          file: fileContents,
          collapsed: viewed,
        });
        itemByFile.set(file, id);
        fileByDiff.set(fileContents, { repository, file });
        fileByDiffKey.set(prefix, { repository, file });
        continue;
      }
      const parsed = parsePatchFiles(file.diff, { cacheKeyPrefix: prefix });
      let fileIndex = 0;
      for (const patch of parsed) {
        for (const fileDiff of patch.files) {
          // Git's untracked patches use `+++ b/path` without a `diff --git`
          // header, so the parser otherwise treats `b/` as part of the path.
          fileDiff.name = file.path;
          fileDiff.reviewKey = fileDiff.cacheKey || `${prefix}:${fileIndex}`;
          const id = `${prefix}:${fileIndex++}`;
          items.push({ id, type: "diff", fileDiff, collapsed: viewed });
          itemByFile.set(file, id);
          fileByDiff.set(fileDiff, { repository, file });
          fileByDiffKey.set(fileDiff.reviewKey, { repository, file });
        }
      }
    }
  }

  return { items, itemByFile, fileByDiff, fileByDiffKey };
}

function reviewKey(fileDiff) {
  return fileDiff?.reviewKey || fileDiff?.cacheKey;
}

export function createReviewHeaderPrefix({
  fileByDiff,
  fileByDiffKey,
  itemByFile,
  items,
  viewer,
  onViewedChange,
  localViewed,
  onError,
  onSuccess,
  styles,
}) {
  return (fileDiff) => {
    const entry =
      fileByDiff.get(fileDiff) || fileByDiffKey.get(reviewKey(fileDiff));
    if (!entry) return undefined;
    const prefix = document.createElement("span");
    prefix.className = styles.reviewHeaderPrefix;
    {
      const label = document.createElement("label");
      label.className = styles.viewedControl;
      const checkbox = document.createElement("input");
      checkbox.type = "checkbox";
      const localViewKey = `${entry.repository.repositoryId}:${entry.file.changeSource || "workingTree"}:${entry.file.path}`;
      const isLocallyTracked = localViewed !== undefined;
      checkbox.checked = Boolean(
        isLocallyTracked
          ? localViewed[localViewKey] ?? entry.file.viewed
          : entry.file.viewed,
      );
      checkbox.setAttribute("aria-label", `Viewed ${entry.file.path}`);
      checkbox.title = "Mark file as viewed";
      checkbox.addEventListener("click", (event) => event.stopPropagation());
      checkbox.addEventListener("change", async () => {
        const viewed = checkbox.checked;
        checkbox.disabled = true;
        const itemId = itemByFile.get(entry.file);
        const item = itemId
          ? items.find((candidate) => candidate.id === itemId)
          : undefined;
        const previous = !viewed;
        if (!isLocallyTracked) entry.file.viewed = viewed;
        if (item) {
          item.collapsed = viewed;
          viewer.setItems(items);
        }
        try {
          if (isLocallyTracked) await onViewedChange?.(entry.repository.repositoryId, entry.file.path, entry.file.changeSource || "workingTree", viewed);
          else await onViewedChange?.(entry.repository.repositoryId, entry.file.path, viewed);
          onSuccess?.();
        } catch (error) {
          checkbox.checked = !viewed;
          if (!isLocallyTracked) entry.file.viewed = previous;
          else await onViewedChange?.(entry.repository.repositoryId, entry.file.path, entry.file.changeSource || "workingTree", previous);
          if (item) {
            item.collapsed = previous;
            viewer.setItems(items);
          }
          onError?.(error);
        } finally {
          checkbox.disabled = false;
        }
      });
      label.append(checkbox);
      label.append(document.createTextNode("Viewed"));
      prefix.append(label);
    }
    const badge = document.createElement("span");
    badge.className = styles.sourceBadge;
    badge.textContent =
      entry.file.changeSource === "branch" ? "Branch" : "Local";
    prefix.append(badge);
    return prefix;
  };
}
