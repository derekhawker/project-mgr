import { test, expect } from "vitest";
import { createComponent } from "solid-js";
import { render } from "solid-js/web";
import { ChangeReviewPanel } from "../src/views/workspace/change-review/ChangeReviewPanel.tsx";
import { buildReviewItems, createReviewHeaderPrefix } from "../src/views/workspace/change-review/reviewItems.ts";
import { createReviewDiffFilesLoader } from "../src/views/workspace/change-review/MultiFileDiffView.tsx";


test("standalone review omits ticket rules and category actions", () => {
  const host = document.createElement("div");
  document.body.append(host);
  const file = { path: "app.js", layers: ["sourceCode"], changeSource: "branch", diff: "", viewed: false };
  const dispose = render(() => createComponent(ChangeReviewPanel, {
    readOnly: true, repositories: () => [{ repositoryId: "r", name: "Repo", path: "/repo", files: [file] }],
    visible: () => true, loading: () => false, error: () => "", summary: () => "", mode: () => "unified",
    visibleLayers: () => [], onVisibleLayers: () => {}, onMode: () => {},
  }), host);
  try {
    expect(host.querySelector('[aria-label="Pull request changes"]')).not.toBeNull();
    expect(host.textContent).not.toContain("Rediscover rules");
    expect([...host.querySelectorAll("button")].some(button => button.textContent.trim() === "Rules")).toBe(false);
    const row = [...host.querySelectorAll("button")].find(button => button.textContent.includes("app.js"));
    expect(row).toBeTruthy();
    row.dispatchEvent(new MouseEvent("contextmenu", { bubbles: true, cancelable: true }));
    expect(document.body.textContent).not.toContain("Category override");
  } finally { dispose(); host.remove(); }
});

test("standalone diff headers expose a local viewed control", () => {
  const diff = {};
  const entry = { repository: { repositoryId: "r" }, file: { path: "app.js", changeSource: "branch" } };
  const item = { id: "a", collapsed: false };
  const calls = [];
  const viewer = { setItems: () => {} };
  const prefix = createReviewHeaderPrefix({ fileByDiff: new Map([[diff, entry]]), fileByDiffKey: new Map(), itemByFile: new Map([[entry.file, "a"]]), items: [item], viewer, onViewedChange: (...args) => calls.push(args), localViewed: true, styles: {} })(diff);
  const checkbox = prefix.querySelector('[aria-label="Viewed app.js"]');
  expect(checkbox).not.toBeNull();
  expect(prefix.textContent).toContain("Branch");
  checkbox.checked = true;
  checkbox.dispatchEvent(new Event("change"));
  return Promise.resolve().then(() => {
    expect(item.collapsed).toBe(true);
    expect(calls).toEqual([["r", "app.js", "branch", true]]);
    checkbox.checked = false;
    checkbox.dispatchEvent(new Event("change"));
    return Promise.resolve();
  }).then(() => {
    expect(item.collapsed).toBe(false);
    expect(calls.at(-1)).toEqual(["r", "app.js", "branch", false]);
  });
});

test("standalone viewed state survives item rebuild/reopen and can be cleared", async () => {
  const file = { path: "app.js", changeSource: "branch", diff: "patch", viewed: false };
  const repository = { repositoryId: "pr-one", files: [file] };
  const localViewed = {};
  const calls = [];
  const parse = () => [{ files: [{ cacheKey: "file-diff" }] }];
  const renderHeader = (review) => createReviewHeaderPrefix({
    ...review,
    viewer: { setItems() {} },
    onViewedChange: (repositoryId, path, source, viewed) => {
      calls.push([repositoryId, path, source, viewed]);
      localViewed[`${repositoryId}:${source}:${path}`] = viewed;
    },
    localViewed,
    styles: {},
  })({ reviewKey: "file-diff" });

  let review = buildReviewItems([repository], parse, localViewed);
  let checkbox = renderHeader(review).querySelector("input");
  checkbox.checked = true;
  checkbox.dispatchEvent(new Event("change"));
  await Promise.resolve();
  expect(review.items[0].collapsed).toBe(true);

  // Rebuilding after a reactive render and reopening the PR must use the local map,
  // not the stale source-file flag.
  review = buildReviewItems([repository], parse, localViewed);
  checkbox = renderHeader(review).querySelector("input");
  expect(checkbox.checked).toBe(true);
  expect(review.items[0].collapsed).toBe(true);
  checkbox.checked = false;
  checkbox.dispatchEvent(new Event("change"));
  await Promise.resolve();
  review = buildReviewItems([repository], parse, localViewed);
  checkbox = renderHeader(review).querySelector("input");
  expect(checkbox.checked).toBe(false);
  expect(review.items[0].collapsed).toBe(false);
  expect(calls.map((call) => call.at(-1))).toEqual([true, false]);
});

test("unchanged-context loader returns only verified callback contents and rejects stale reads", async () => {
  const diff = {};
  const entry = {
    repository: { repositoryId: "repo" },
    file: { path: "src/a.js", changeSource: "branch" },
  };
  const errors = [];
  let current = true;
  const loader = createReviewDiffFilesLoader({
    resolveEntry: () => entry,
    loadContents: async (...args) => {
      expect(args).toEqual(["repo", "src/a.js", "branch"]);
      return { oldContents: "verified base", newContents: "live worktree" };
    },
    isCurrent: () => current,
    onError: (...args) => errors.push(args),
  });

  await expect(loader(diff)).resolves.toEqual({
    oldFile: { name: "src/a.js", contents: "verified base" },
    newFile: { name: "src/a.js", contents: "live worktree" },
  });
  current = false;
  await expect(loader(diff)).rejects.toThrow("review changed");
  expect(errors).toHaveLength(1);
});

test("unchanged-context loader rejects absent and incomplete content rather than inventing it", async () => {
  const diff = {};
  const entry = { repository: { repositoryId: "r" }, file: { path: "a.js" } };
  const loader = createReviewDiffFilesLoader({
    resolveEntry: () => entry,
    loadContents: async () => ({ oldContents: "base" }),
    isCurrent: () => true,
  });
  await expect(loader(diff)).rejects.toThrow("incomplete contents");
  await expect(createReviewDiffFilesLoader({
    resolveEntry: () => undefined,
    loadContents: async () => ({ oldContents: "", newContents: "" }),
  })(diff)).rejects.toThrow("unavailable");
});
