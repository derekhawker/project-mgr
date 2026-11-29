import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { ReviewLayerControls } from "../src/views/workspace/change-review/ReviewLayerControls.jsx";
import { ChangeReviewPanel } from "../src/views/workspace/change-review/ChangeReviewPanel.jsx";

function mount(factory) {
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(factory, host);
  return {
    host,
    dispose: () => {
      dispose();
      host.remove();
    },
  };
}

const file = (path, layers, changeSource = "branch") => ({
  path,
  layers,
  changeSource,
  status: "M",
  viewed: false,
  diff: "",
  diffError: null,
});

function panelProps(visibleLayers, onVisibleLayers = () => {}) {
  return {
    repositories: () => [
      {
        repositoryId: "r",
        name: "Repo",
        path: "/repo",
        comparisonTarget: "main",
        mergeBase: null,
        comparisonError: null,
        files: [
          file("src/shared.js", ["tests", "docs"]),
          file("README.md", ["otherChanges"]),
        ],
      },
    ],
    visibleLayers,
    onVisibleLayers,
    visible: () => true,
    loading: () => false,
    error: () => "",
    summary: () => "",
    mode: () => "unified",
    onMode: () => {},
    onFileViewed: () => {},
  };
}

test("review layers filter overlapping files once and use Other Changes for missing layers", () => {
  const [layers, setLayers] = createSignal(["tests"]);
  const mounted = mount(() =>
    createComponent(ChangeReviewPanel, panelProps(layers)),
  );
  try {
    assert.match(mounted.host.textContent, /shared\.js/);
    assert.doesNotMatch(mounted.host.textContent, /README\.md/);
    setLayers(["otherChanges"]);
    assert.match(mounted.host.textContent, /README\.md/);
    assert.doesNotMatch(mounted.host.textContent, /shared\.js/);
    setLayers([]);
    assert.match(
      mounted.host.textContent,
      /No changes match the visible layers/,
    );
  } finally {
    mounted.dispose();
  }
});

test("layer controls report toggles and Show all emits every supported layer", () => {
  const calls = [];
  const mounted = mount(() =>
    createComponent(ReviewLayerControls, {
      visibleLayers: () => ["tests"],
      onToggle: (...args) => calls.push(["toggle", ...args]),
      onChange: (value) => calls.push(["all", value]),
    }),
  );
  try {
    const docs = mounted.host.querySelector('[aria-label="Show Docs layer"]');
    docs.checked = true;
    docs.dispatchEvent(new Event("change", { bubbles: true }));
    mounted.host.querySelector("button").click();
    assert.deepEqual(calls, [
      ["toggle", "docs", true],
      [
        "all",
        [
          "tests",
          "dependencies",
          "tooling",
          "docs",
          "generatedMechanical",
          "otherChanges",
        ],
      ],
    ]);
  } finally {
    mounted.dispose();
  }
});
