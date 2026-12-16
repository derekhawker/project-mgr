import { test, expect } from "vitest";
import { createComponent } from "solid-js";
import { render } from "solid-js/web";
import { ChangeReviewPanel } from "../src/views/workspace/change-review/ChangeReviewPanel.tsx";
import { createReviewHeaderPrefix } from "../src/views/workspace/change-review/reviewItems.ts";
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

test("standalone diff headers omit viewed control", () => {
  const diff = {};
  const entry = { repository: { repositoryId: "r" }, file: { path: "app.js", changeSource: "branch" } };
  const prefix = createReviewHeaderPrefix({ fileByDiff: new Map([[diff, entry]]), fileByDiffKey: new Map(), readOnly: true, styles: {} })(diff);
  expect(prefix.querySelector("input")).toBeNull();
  expect(prefix.textContent).toContain("Branch");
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
