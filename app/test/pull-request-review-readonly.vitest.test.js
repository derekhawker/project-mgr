import { test, expect } from "vitest";
import { createComponent } from "solid-js";
import { render } from "solid-js/web";
import { ChangeReviewPanel } from "../src/views/workspace/change-review/ChangeReviewPanel.tsx";
import { createReviewHeaderPrefix } from "../src/views/workspace/change-review/reviewItems.ts";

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
