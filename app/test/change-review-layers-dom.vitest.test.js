import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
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

function panelProps(files, visibleLayers, onVisibleLayers = () => {}) {
  return {
    repositories: () => [
      {
        repositoryId: "r",
        name: "Repo",
        path: "/repo",
        comparisonTarget: "main",
        mergeBase: null,
        comparisonError: null,
        files,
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

const paneSelector = '[aria-label="Review layers and changed files"]';

test("navigator shows all seven review layer groups", () => {
  const mounted = mount(() =>
    createComponent(
      ChangeReviewPanel,
      panelProps([file("src/app.js", ["sourceCode"])], undefined),
    ),
  );
  try {
    const pane = mounted.host.querySelector(paneSelector);
    assert.ok(pane);
    for (const label of [
      "Source code",
      "Tests",
      "Dependencies",
      "Tooling",
      "Docs",
      "Generated / mechanical",
      "Other changes",
    ]) {
      assert.ok(pane.textContent.includes(label), `expected ${label}`);
    }
  } finally {
    mounted.dispose();
  }
});

test("normal click selects one layer and Shift-click adds/removes layers", () => {
  const [layers, setLayers] = createSignal(["sourceCode"]);
  const mounted = mount(() =>
    createComponent(
      ChangeReviewPanel,
      panelProps(
        [
          file("src/app.js", ["sourceCode"]),
          file("tests/app.test.js", ["sourceCode", "tests"]),
          file("docs/guide.md", ["docs"]),
        ],
        layers,
        setLayers,
      ),
    ),
  );
  try {
    const pane = mounted.host.querySelector(paneSelector);
    const tests = pane.querySelector(
      '[aria-label="Select Tests layer (1 files)"]',
    );
    tests.click();
    assert.deepEqual(layers(), ["tests"]);

    const docs = pane.querySelector(
      '[aria-label="Select Docs layer (1 files)"]',
    );
    docs.dispatchEvent(
      new MouseEvent("click", { bubbles: true, shiftKey: true }),
    );
    assert.deepEqual(layers(), ["tests", "docs"]);
    tests.dispatchEvent(
      new MouseEvent("click", { bubbles: true, shiftKey: true }),
    );
    assert.deepEqual(layers(), ["docs"]);
  } finally {
    mounted.dispose();
  }
});

test("disclosure toggles independently and empty layers are disabled", () => {
  const mounted = mount(() =>
    createComponent(
      ChangeReviewPanel,
      panelProps([file("src/app.js", ["sourceCode"])], undefined),
    ),
  );
  try {
    const pane = mounted.host.querySelector(paneSelector);
    const selection = pane.querySelector(
      '[aria-label="Select Source code layer (1 files)"]',
    );
    const disclosure = pane.querySelector(
      '[aria-label="Collapse Source code files"]',
    );
    const empty = pane.querySelector(
      '[aria-label="Select Tests layer (0 files)"]',
    );
    const emptyDisclosure = pane.querySelector(
      '[aria-label="Expand Tests files"]',
    );
    assert.equal(empty.disabled, true);
    assert.equal(emptyDisclosure.disabled, true);

    disclosure.click();
    assert.equal(
      pane
        .querySelector('[aria-label="Expand Source code files"]')
        .getAttribute("aria-expanded"),
      "false",
    );
    assert.equal(selection.getAttribute("aria-pressed"), "true");
  } finally {
    mounted.dispose();
  }
});

test("defaults to Source code or the first populated layer and deduplicates overlap", () => {
  const source = mount(() =>
    createComponent(
      ChangeReviewPanel,
      panelProps(
        [
          file("src/shared.js", ["sourceCode", "tests"]),
          file("src/app.js", ["sourceCode"]),
        ],
        undefined,
      ),
    ),
  );
  try {
    const pane = source.host.querySelector(paneSelector);
    assert.equal(
      pane
        .querySelector('[aria-label="Select Source code layer (2 files)"]')
        .getAttribute("aria-pressed"),
      "true",
    );
    assert.equal(pane.textContent.match(/shared\.js/g)?.length, 1);
  } finally {
    source.dispose();
  }

  const fallback = mount(() =>
    createComponent(
      ChangeReviewPanel,
      panelProps([file("tests/a.test.js", ["tests"])], undefined),
    ),
  );
  try {
    const pane = fallback.host.querySelector(paneSelector);
    assert.equal(
      pane
        .querySelector('[aria-label="Select Tests layer (1 files)"]')
        .getAttribute("aria-pressed"),
      "true",
    );
    assert.match(pane.textContent, /a\.test\.js/);
  } finally {
    fallback.dispose();
  }

  const migratedLegacyDefault = mount(() =>
    createComponent(
      ChangeReviewPanel,
      panelProps(
        [file("src/app.js", ["sourceCode"]), file("docs/guide.md", ["docs"])],
        () => [
          "tests",
          "dependencies",
          "tooling",
          "docs",
          "generatedMechanical",
          "otherChanges",
        ],
      ),
    ),
  );
  try {
    const pane = migratedLegacyDefault.host.querySelector(paneSelector);
    assert.equal(
      pane
        .querySelector('[aria-label="Select Source code layer (1 files)"]')
        .getAttribute("aria-pressed"),
      "true",
    );
  } finally {
    migratedLegacyDefault.dispose();
  }
});
