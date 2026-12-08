import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { ChangeReviewPanel } from "../src/views/workspace/change-review/ChangeReviewPanel.tsx";
import { createChangeReviewController } from "../src/views/workspace/change-review/changeReviewController.ts";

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

test("review categories appear alphabetically", () => {
  const mounted = mount(() => createComponent(ChangeReviewPanel, panelProps([file("src/app.js", ["sourceCode"])], undefined)));
  try {
    const labels = [...mounted.host.querySelectorAll(`${paneSelector} .change-review-layer-select`)]
      .map((button) => button.querySelector("span").textContent);
    assert.deepEqual(labels, ["Agent assets", "Config / CI", "Data / fixtures", "Dependencies", "Docs", "Generated", "Lockfiles", "Other changes", "Source code", "Tests"]);
  } finally {
    mounted.dispose();
  }
});

test("Source code opens by default without a redundant branch group", () => {
  const mounted = mount(() => createComponent(ChangeReviewPanel, panelProps([file("src/app.js", ["sourceCode"])], undefined)));
  try {
    const pane = mounted.host.querySelector(paneSelector);
    assert.equal(pane.querySelector('[aria-label="Collapse Source code files"]')?.getAttribute("aria-expanded"), "true");
    assert.match(pane.textContent, /app\.js/);
    assert.doesNotMatch(pane.textContent, /Branch changes/);
  } finally {
    mounted.dispose();
  }
});

test("changed file rows show only filenames and retain selection and context menus", () => {
  const files = [file("src/first.js", ["sourceCode"]), file("src/second.js", ["sourceCode"])];
  const mounted = mount(() => createComponent(ChangeReviewPanel, panelProps(files, undefined)));
  try {
    const pane = mounted.host.querySelector(paneSelector);
    const first = pane.querySelector('button[title="src/first.js"]');
    const second = pane.querySelector('button[title="src/second.js"]');
    assert.ok(first);
    assert.ok(second);
    assert.equal(first.textContent.trim(), "first.js");
    assert.equal(second.textContent.trim(), "second.js");

    first.click();
    assert.equal(first.getAttribute("aria-current"), "true");
    second.click();
    assert.equal(second.getAttribute("aria-current"), "true");
    assert.equal(first.getAttribute("aria-current"), null);

    second.dispatchEvent(new MouseEvent("contextmenu", { bubbles: true, cancelable: true }));
    assert.ok(document.querySelector('[role="menu"][aria-label="Set category for file src/second.js"]'));
  } finally {
    mounted.dispose();
  }
});

test("branch and local files remain distinguishable when both are present", () => {
  const mounted = mount(() => createComponent(ChangeReviewPanel, panelProps([
    file("src/branch.js", ["sourceCode"]),
    file("src/local.js", ["sourceCode"], "workingTree"),
  ], undefined)));
  try {
    const pane = mounted.host.querySelector(paneSelector);
    assert.doesNotMatch(pane.textContent, /Branch changes/);
    assert.match(pane.textContent, /branch\.js/);
    const local = [...pane.querySelectorAll("summary")].find((entry) => entry.textContent.includes("Local changes"));
    assert.ok(local);
    assert.match(local.parentElement.textContent, /local\.js/);
  } finally {
    mounted.dispose();
  }
});

test("Rules is an accessible expandable button", () => {
  const mounted = mount(() => createComponent(ChangeReviewPanel, {
    ...panelProps([file("src/app.js", ["sourceCode"])], undefined),
    workspaceRules: () => ({ schemaVersion: 1, workspaceRules: [] }),
    rulesReady: () => true,
  }));
  try {
    const button = [...mounted.host.querySelectorAll("button")].find((entry) => entry.textContent.trim() === "Rules");
    assert.ok(button);
    assert.equal(button.getAttribute("aria-expanded"), "false");
    button.click();
    assert.equal(button.getAttribute("aria-expanded"), "true");
    assert.ok(mounted.host.querySelector('[aria-label="Effective Change Review rules"]'));
    button.click();
    assert.equal(button.getAttribute("aria-expanded"), "false");
  } finally {
    mounted.dispose();
  }
});

test("navigator shows all ten review category groups", () => {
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
      "Lockfiles",
      "Generated",
      "Data / fixtures",
      "Tests",
      "Agent assets",
      "Docs",
      "Config / CI",
      "Dependencies",
      "Source code",
      "Other changes",
    ]) {
      assert.ok(pane.textContent.includes(label), `expected ${label}`);
    }
  } finally {
    mounted.dispose();
  }
});

test("Rules shows saved rules and requires confirmation before accepting a proposal", async () => {
  const originalShowModal = HTMLDialogElement.prototype.showModal;
  const originalClose = HTMLDialogElement.prototype.close;
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
    this.dispatchEvent(new Event("close"));
  };
  const accepted = [];
  let discoveries = 0;
  const candidate = {
    schemaVersion: 1,
    workspaceRules: [
      {
        categoryId: "generated",
        when: { op: "repo_glob", pattern: "sdk/generated/**" },
        rationale: "SDK output uses this folder.",
        examples: ["sdk/generated/client.rs"],
      },
    ],
  };
  const mounted = mount(() =>
    createComponent(ChangeReviewPanel, {
      ...panelProps([file("src/app.js", ["sourceCode"])], undefined),
      workspaceId: () => "workspace-id",
      workspaceRules: () => ({ schemaVersion: 1, workspaceRules: [] }),
      rulesReady: () => true,
      onRediscover: async () => {
        discoveries++;
        return candidate;
      },
      onAcceptRules: async (proposal) => accepted.push(proposal),
    }),
  );
  try {
    await Promise.resolve();
    assert.equal(discoveries, 0, "saved rules must suppress auto-discovery");
    mounted.host.querySelector(".change-review-rules > button").click();
    assert.match(
      mounted.host.querySelector('[aria-label="Effective Change Review rules"]').textContent,
      /workspaceRules:\n\s+\[\]/,
    );
    [...mounted.host.querySelectorAll("button")]
      .find((button) => button.textContent === "Rediscover rules")
      .click();
    await Promise.resolve();
    await Promise.resolve();
    const dialog = [...document.querySelectorAll("dialog")].find((entry) =>
      entry.textContent.includes("Review proposed Change Review rules"),
    );
    assert.equal(dialog?.open, true);
    assert.equal(dialog?.getAttribute("aria-labelledby")?.length > 0, true);
    assert.equal(
      dialog?.querySelector(`#${dialog.getAttribute("aria-labelledby")}`)?.textContent,
      "Review proposed Change Review rules",
      "the portaled dialog has an accessible name from its title",
    );
    assert.equal(
      dialog?.closest("#change-review-page"),
      null,
      "confirmation dialog must not be clipped by the Change Review pane",
    );
    dialog.querySelector('[aria-label="Close dialog"]').click();
    await Promise.resolve();
    assert.equal(dialog.open, false, "the accessible close control dismisses the proposal");
    assert.deepEqual(accepted, [], "closing does not accept proposed rules");
    [...mounted.host.querySelectorAll("button")]
      .find((button) => button.textContent === "Rediscover rules")
      .click();
    await Promise.resolve();
    await Promise.resolve();
    assert.equal(dialog.open, true);
    assert.match(dialog.textContent, /sdk\/generated\/\*\*/);
    assert.deepEqual(accepted, []);
    const replaceButton = [...dialog.querySelectorAll("button")].find(
      (button) => button.textContent === "Replace Workspace rules",
    );
    assert.ok(replaceButton, dialog.innerHTML);
    replaceButton.click();
    await Promise.resolve();
    await Promise.resolve();
    assert.deepEqual(accepted, [candidate]);
  } finally {
    mounted.dispose();
    HTMLDialogElement.prototype.showModal = originalShowModal;
    HTMLDialogElement.prototype.close = originalClose;
  }
});

test("rules load errors do not trigger automatic discovery", async () => {
  let discoveries = 0;
  const mounted = mount(() =>
    createComponent(ChangeReviewPanel, {
      ...panelProps([file("src/app.js", ["sourceCode"])], undefined),
      workspaceId: () => "workspace-id",
      workspaceRules: () => null,
      rulesReady: () => true,
      rulesError: () => "Could not load saved rules.",
      onRediscover: async () => {
        discoveries++;
        return { schemaVersion: 1, workspaceRules: [] };
      },
    }),
  );
  try {
    await Promise.resolve();
    assert.equal(discoveries, 0);
    mounted.host.querySelector(".change-review-rules > button").click();
    assert.equal(
      mounted.host.querySelector('[aria-label="Effective Change Review rules"]'),
      null,
      "a rules-load error must not be rendered as an empty saved document",
    );
    assert.match(mounted.host.textContent, /Saved rules could not be loaded/);
  } finally {
    mounted.dispose();
  }
});

test("Rules retains saved rules and disables discovery while loading", async () => {
  let rejectDiscovery;
  const mounted = mount(() => createComponent(ChangeReviewPanel, {
    ...panelProps([file("src/app.js", ["sourceCode"])], undefined),
    workspaceId: () => "workspace-id",
    workspaceRules: () => ({ schemaVersion: 3, workspaceRules: [] }),
    rulesReady: () => true,
    onRediscover: () => new Promise((_, reject) => { rejectDiscovery = reject; }),
  }));
  try {
    const actions = mounted.host.querySelector(".change-review-actions");
    actions.querySelector(".change-review-rules > button").click();
    const popover = actions.querySelector(".change-review-rules-popover");
    assert.ok(popover.querySelector('[aria-label="Effective Change Review rules"]'));
    [...popover.querySelectorAll("button")]
      .find((button) => button.textContent === "Rediscover rules").click();

    assert.equal(popover.querySelector('[role="status"]')?.textContent.trim(), "Discovering new file rules...");
    assert.ok(popover.querySelector('[aria-label="Effective Change Review rules"]'));
    const rediscover = [...popover.querySelectorAll("button")].find((button) => button.textContent === "Rediscover rules");
    assert.ok(rediscover);
    assert.equal(rediscover.disabled, true);
    const outsidePopover = actions.cloneNode(true);
    outsidePopover.querySelector(".change-review-rules-popover").remove();
    assert.doesNotMatch(outsidePopover.textContent, /Discovering new file rules/);

    rejectDiscovery(new Error("inventory is too large"));
    await Promise.resolve();
    await Promise.resolve();
    assert.equal(popover.querySelector('[role="status"]'), null);
    assert.ok(popover.querySelector('[aria-label="Effective Change Review rules"]'));
    assert.ok([...popover.querySelectorAll("button")].some((button) => button.textContent === "Rediscover rules"));
    assert.match(popover.querySelector('[role="alert"]')?.textContent, /inventory is too large/);
  } finally {
    mounted.dispose();
  }
});

test("discovery errors stay in the Rules popover and do not expand the header", async () => {
  const message = "Could not discover rules: Error: inventory is too large";
  const mounted = mount(() =>
    createComponent(ChangeReviewPanel, {
      ...panelProps([file("src/app.js", ["sourceCode"])], undefined),
      workspaceId: () => "workspace-id",
      workspaceRules: () => ({ schemaVersion: 3, workspaceRules: [] }),
      rulesReady: () => true,
      onRediscover: async () => {
        throw new Error("inventory is too large");
      },
    }),
  );
  try {
    mounted.host.querySelector(".change-review-rules > button").click();
    [...mounted.host.querySelectorAll("button")]
      .find((button) => button.textContent === "Rediscover rules")
      .click();
    await Promise.resolve();
    await Promise.resolve();

    const actions = mounted.host.querySelector(".change-review-actions");
    assert.equal(actions.querySelector(":scope > [role=alert]"), null);
    assert.equal(actions.querySelector(".change-review-rules-popover [role=alert]")?.textContent, message);
    assert.equal(actions.querySelector('.change-review-rules > button [role="img"]')?.getAttribute("aria-label"), "Error");
    assert.ok(actions.querySelector(".change-review-mode"));
  } finally {
    mounted.dispose();
  }
});

test("Rules exposes discovery warnings and their details", () => {
  const [warning, setWarning] = createSignal("Inventory was truncated.");
  const [error, setError] = createSignal("");
  const mounted = mount(() => createComponent(ChangeReviewPanel, {
    ...panelProps([], () => []),
    workspaceRules: () => ({ workspaceRules: [] }),
    rulesWarning: warning,
    rulesError: error,
  }));
  try {
    const button = mounted.host.querySelector(".change-review-rules > button");
    assert.equal(button.querySelector('[role="img"]')?.getAttribute("aria-label"), "Warning");
    button.click();
    assert.match(mounted.host.querySelector(".change-review-rules-popover").textContent, /Inventory was truncated/);
    setError("Could not load rules");
    assert.equal(button.querySelector('[role="img"]')?.getAttribute("aria-label"), "Error");
    setError("");
    setWarning("");
    assert.equal(button.querySelector('[role="img"]'), null);
  } finally {
    mounted.dispose();
  }
});

test("discovery result warning appears in the proposal and Rules popover", async () => {
  const originalShowModal = HTMLDialogElement.prototype.showModal;
  const originalClose = HTMLDialogElement.prototype.close;
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; this.dispatchEvent(new Event("close")); };
  const [workspaceId, setWorkspaceId] = createSignal("first");
  const mounted = mount(() => createComponent(ChangeReviewPanel, {
    ...panelProps([], () => []),
    workspaceId,
    workspaceRules: () => ({ workspaceRules: [] }),
    rulesReady: () => true,
    onRediscover: async () => ({ schemaVersion: 1, workspaceRules: [], warning: "Inventory exceeds the recommended limit." }),
  }));
  try {
    const button = mounted.host.querySelector(".change-review-rules > button");
    button.click();
    [...mounted.host.querySelectorAll("button")].find((entry) => entry.textContent === "Rediscover rules").click();
    await Promise.resolve();
    await Promise.resolve();
    const dialog = [...document.querySelectorAll("dialog")].find((entry) => entry.open);
    assert.match(dialog.textContent, /Inventory exceeds the recommended limit/);
    assert.equal(button.querySelector('[role="img"]')?.getAttribute("aria-label"), "Warning");
    assert.match(mounted.host.querySelector(".change-review-rules-popover").textContent, /Inventory exceeds the recommended limit/);
    setWorkspaceId("second");
    assert.equal(button.querySelector('[role="img"]'), null);
  } finally {
    mounted.dispose();
    HTMLDialogElement.prototype.showModal = originalShowModal;
    HTMLDialogElement.prototype.close = originalClose;
  }
});

test("missing rules are rediscovered on each Change Review visit", async () => {
  const [visible, setVisible] = createSignal(true);
  let discoveries = 0;
  const mounted = mount(() =>
    createComponent(ChangeReviewPanel, {
      ...panelProps([file("src/app.js", ["sourceCode"])], undefined),
      visible,
      workspaceId: () => "workspace-id",
      workspaceRules: () => null,
      rulesReady: () => true,
      onRediscover: async () => {
        discoveries++;
        return { schemaVersion: 1, workspaceRules: [] };
      },
    }),
  );
  try {
    await Promise.resolve();
    assert.equal(discoveries, 1);
    setVisible(false);
    await Promise.resolve();
    setVisible(true);
    await Promise.resolve();
    await Promise.resolve();
    assert.equal(discoveries, 2);
  } finally {
    mounted.dispose();
  }
});

test("returning to Change Review waits for saved rules before considering discovery", async () => {
  const [visible, setVisible] = createSignal(false);
  const saved = { schemaVersion: 3, workspaceRules: [] };
  const [rules, setRules] = createSignal(saved);
  const [ready, setReady] = createSignal(true);
  const [rulesError, setRulesError] = createSignal("");
  let resolveRules;
  let discoveries = 0;
  const mounted = mount(() => createComponent(ChangeReviewPanel, {
    ...panelProps([file("src/app.js", ["sourceCode"])], undefined),
    visible, workspaceId: () => "workspace-id", workspaceRules: rules,
    rulesReady: ready, rulesError,
    onRediscover: async () => { discoveries++; return { workspaceRules: [] }; },
  }));
  const noop = () => {};
  const controller = createChangeReviewController({
    invoke: noop, loadChangeReview: async () => [],
    loadChangeReviewRules: () => new Promise((resolve) => { resolveRules = resolve; }),
    getSelectedWorkspace: () => ({ id: "workspace-id" }),
    getSelectedOwnerRepositoryCount: () => 1,
    docsController: { showTerminal: noop },
    setChangeReviewDisabled: noop, setChangeReviewSelected: noop,
    setChangeReviewVisible: setVisible, setChangeReviewSummary: noop,
    setChangeReviewError: noop, setChangeReviewRepositories: noop,
    setWorkspaceChangeReviewRules: setRules, setChangeReviewRulesReady: setReady,
    setChangeReviewRulesError: setRulesError, setChangeReviewLoading: noop,
  });
  try {
    const loading = controller.handleChangeReviewClick();
    await Promise.resolve();
    assert.equal(discoveries, 0);
    resolveRules(saved);
    await loading;
    assert.equal(discoveries, 0);
    assert.equal(rules(), saved);
  } finally {
    mounted.dispose();
  }
});

test("a discovery failure is cleared when leaving Change Review", async () => {
  const [visible, setVisible] = createSignal(true);
  const mounted = mount(() => createComponent(ChangeReviewPanel, {
    ...panelProps([file("src/app.js", ["sourceCode"])], undefined),
    visible, workspaceId: () => "workspace-id",
    workspaceRules: () => ({ schemaVersion: 3, workspaceRules: [] }),
    rulesReady: () => true,
    onRediscover: async () => { throw new Error("inventory error"); },
  }));
  try {
    mounted.host.querySelector(".change-review-rules > button").click();
    [...mounted.host.querySelectorAll("button")]
      .find((button) => button.textContent === "Rediscover rules").click();
    await Promise.resolve();
    await Promise.resolve();
    assert.match(mounted.host.textContent, /inventory error/);
    setVisible(false);
    setVisible(true);
    assert.doesNotMatch(mounted.host.textContent, /inventory error/);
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
          file("tests/app.test.js", ["tests"]),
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

test.each([
  {
    name: "Source code when available",
    files: [file("src/app.js", ["sourceCode"]), file("docs/guide.md", ["docs"])],
    defaultLabel: "Source code",
  },
  {
    name: "the first populated layer when Source code is absent",
    files: [file("tests/app.test.js", ["tests"]), file("docs/guide.md", ["docs"]), file(".agents/skills/a.md", ["agentAssets"])],
    defaultLabel: "Agent assets",
  },
])("re-entering review resets layer selection to $name", ({ files, defaultLabel }) => {
  const [visible, setVisible] = createSignal(true);
  const [layers, setLayers] = createSignal([]);
  const mounted = mount(() => createComponent(ChangeReviewPanel, {
    ...panelProps(files, layers, setLayers),
    visible,
  }));
  try {
    const pane = mounted.host.querySelector(paneSelector);
    const selected = (label) => pane.querySelector(`[aria-label="Select ${label} layer (1 files)"]`).getAttribute("aria-pressed");
    assert.equal(selected(defaultLabel), "true");
    pane.querySelector('[aria-label="Select Docs layer (1 files)"]').click();
    assert.equal(selected("Docs"), "true");
    assert.equal(selected(defaultLabel), "false");

    setVisible(false);
    setVisible(true);
    assert.equal(selected(defaultLabel), "true");
    assert.equal(selected("Docs"), "false");
  } finally {
    mounted.dispose();
  }
});

test("file and folder context menus offer categories, set overrides, and clear direct overrides", async () => {
  let override = { repositoryId: "r", path: "src", scope: "directory", categoryId: "tests" };
  const choices = [];
  const files = [file("src/app.js", ["sourceCode"])];
  const mounted = mount(() =>
    createComponent(ChangeReviewPanel, {
      ...panelProps(files, undefined),
      repositories: () => [{ ...panelProps(files, undefined).repositories()[0], pathOverrides: override ? [override] : [] }],
      categories: () => [],
      onSetPathOverride: async (...choice) => {
        choices.push(choice);
        override = choice[3] ? { repositoryId: "r", path: choice[1], scope: choice[2], categoryId: choice[3] } : null;
      },
    }),
  );
  try {
    const fileButton = [...mounted.host.querySelectorAll("button")].find((button) => button.textContent.includes("app.js"));
    assert.ok(fileButton);
    fileButton.dispatchEvent(new MouseEvent("contextmenu", { bubbles: true, cancelable: true, clientX: 20, clientY: 30 }));
    const fileMenu = document.querySelector('[role="menu"][aria-label="Set category for file src/app.js"]');
    assert.ok(fileMenu);
    for (const label of ["Lockfiles", "Generated", "Data / fixtures", "Tests", "Agent assets", "Docs", "Config / CI", "Dependencies", "Source code", "Other changes"])
      assert.ok([...fileMenu.querySelectorAll('[role="menuitem"]')].some((item) => item.textContent === `Mark as ${label}`), `expected ${label}`);
    fileMenu.querySelector('[role="menuitem"]:not([disabled])').click();
    assert.deepEqual(choices.at(-1), ["r", "src/app.js", "file", "lockfiles"]);
    await Promise.resolve();
    await Promise.resolve();

      const folder = [...mounted.host.querySelectorAll("summary")].find((button) => button.textContent.trim() === "src");
    assert.ok(folder);
      folder.focus();
    folder.dispatchEvent(new KeyboardEvent("keydown", { key: "ContextMenu", bubbles: true, cancelable: true }));
    const folderMenu = document.querySelector('[role="menu"][aria-label="Set category for folder src"]');
    assert.ok(folderMenu, "ContextMenu key opens the folder menu");
    const clear = [...folderMenu.querySelectorAll('[role="menuitem"]')].find((item) => item.textContent === "Clear folder override");
    assert.ok(clear);
    clear.click();
    await Promise.resolve();
    assert.deepEqual(choices.at(-1), ["r", "src", "directory", null]);
  } finally {
    mounted.dispose();
  }
});
