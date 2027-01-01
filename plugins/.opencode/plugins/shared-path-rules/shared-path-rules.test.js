import assert from "node:assert/strict";
import { mkdtemp, mkdir, readdir, rm, writeFile } from "node:fs/promises";
import { registerHooks } from "node:module";
import { tmpdir } from "node:os";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import test from "node:test";
import { discoverRules, matchesPath, observedFilePaths, parseRule } from "./rules.js";

const hook = registerHooks({
  resolve(specifier, context, next) {
    if (specifier === "@opencode/plugin") return { url: "data:text/javascript,export const Plugin = { define: x => x }", shortCircuit: true };
    return next(specifier, context);
  },
});
const { setup } = await import("./index.js");
hook.deregister();

async function fixture(t) {
  const directory = await mkdtemp(join(tmpdir(), "shared-path-rules-"));
  t.after(() => rm(directory, { recursive: true, force: true }));
  return directory;
}

test("recursively discovers markdown rules and skips hidden directories", async (t) => {
  const directory = await fixture(t);
  await mkdir(join(directory, ".agents/rules/nested"), { recursive: true });
  await mkdir(join(directory, ".agents/rules/.hidden"));
  await writeFile(join(directory, ".agents/rules/nested/rule.mdc"), "---\npaths: [\"src/**/*.ts\"]\n---\nBody");
  await writeFile(join(directory, ".agents/rules/.hidden/ignored.md"), "hidden");
  await writeFile(join(directory, ".agents/rules/ignored.txt"), "not markdown");
  const rules = await discoverRules(directory);
  assert.equal(rules.length, 1);
  assert.equal(rules[0].content, "Body");
  assert.deepEqual(rules[0].patterns, ["src/**/*.ts"]);
});

test("paths and globs aliases match relative file paths; unscoped rules are global", () => {
  const paths = parseRule("---\npaths:\n  - 'src/**/*.ts'\n---\nrule", "/rules/a.md");
  const globs = parseRule("---\nglobs: [\"**/*.rs\"]\n---\nrust", "/rules/b.md");
  const global = parseRule("# Always\nbody", "/rules/global.md");
  assert.equal(matchesPath(paths, "src/nested/app.ts", "/project"), true);
  assert.equal(matchesPath(paths, "docs/app.ts", "/project"), false);
  assert.equal(matchesPath(globs, "src/lib.rs", "/project"), true);
  assert.equal(global.globallyApplicable, true);
  assert.equal(paths.globallyApplicable, false);
});

test("only successful supported file tools produce observations", () => {
  assert.deepEqual(observedFilePaths({ tool: "read", input: { filePath: "a.ts" }, status: "completed" }), ["a.ts"]);
  assert.deepEqual(observedFilePaths({ tool: "read", input: { filePath: "a.ts" }, status: "error" }), []);
  assert.deepEqual(observedFilePaths({ tool: "bash", input: { path: "a.ts" }, status: "completed" }), []);
  assert.deepEqual(observedFilePaths({ tool: "apply_patch", input: { patchText: "*** Begin Patch\n*** Update File: src/a.ts\n@@\n-x\n+y\n*** End Patch" }, status: "completed" }), ["src/a.ts"]);
});

test("injects global and newly matched rules once through V2 hooks", async (t) => {
  const directory = await fixture(t);
  await mkdir(join(directory, ".agents/rules"), { recursive: true });
  await writeFile(join(directory, ".agents/rules/global.md"), "# Global\nAlways");
  await writeFile(join(directory, ".agents/rules/typescript.md"), "---\npaths:\n  - '**/*.ts'\n---\n# TS\nTyped");

  const hooks = {};
  const messages = [];
  const ctx = {
    location: { directory },
    session: {
      hook: async (name, callback) => { hooks[`session.${name}`] = callback; return { dispose: async () => {} }; },
      synthetic: async (message) => { messages.push(message); },
    },
    tool: {
      hook: async (name, callback) => { hooks[`tool.${name}`] = callback; return { dispose: async () => {} }; },
    },
  };
  const cleanup = await setup(ctx);
  await hooks["session.prompt"]({ sessionID: "ses_test" });
  await hooks["session.prompt"]({ sessionID: "ses_test" });
  assert.equal(messages.length, 1);
  assert.match(messages[0].text, /Always/);
  assert.doesNotMatch(messages[0].text, /paths:/);
  assert.equal(messages[0].description, "Rule loaded: .agents/rules/global.md");
  assert.equal(messages[0].resume, false);

  await hooks["tool.execute.after"]({ tool: "read", sessionID: "ses_test", input: { filePath: "/repo/src/app.ts" }, status: "error" });
  assert.equal(messages.length, 1);
  // Relative tool paths are interpreted relative to this plugin's project root.
  await hooks["tool.execute.after"]({ tool: "read", sessionID: "ses_test", input: { filePath: "src/app.ts" }, status: "completed" });
  await hooks["tool.execute.after"]({ tool: "read", sessionID: "ses_test", input: { filePath: "src/app.ts" }, status: "completed" });
  assert.equal(messages.length, 2);
  assert.doesNotMatch(messages[0].text, /Typed/);
  assert.match(messages[1].text, /Typed/);
  assert.doesNotMatch(messages[1].text, /paths:/);
  assert.equal(messages[1].description, "Rule loaded: .agents/rules/typescript.md");
  assert.equal(messages[1].resume, false);
  await cleanup();
});

test("retries rule injection after synthetic admission fails", async (t) => {
  const directory = await fixture(t);
  await mkdir(join(directory, ".agents/rules"), { recursive: true });
  await writeFile(join(directory, ".agents/rules/rule.md"), "---\nglobs: ['**/*.ts']\n---\nRule body");
  let attempts = 0;
  const messages = [];
  let after;
  const ctx = {
    location: { directory },
    session: {
      hook: async () => ({ dispose: async () => {} }),
      synthetic: async (message) => {
        attempts++;
        if (attempts === 1) throw new Error("temporarily unavailable");
        messages.push(message);
      },
    },
    tool: { hook: async (_name, callback) => { after = callback; return { dispose: async () => {} }; } },
  };
  const cleanup = await setup(ctx);
  const event = { tool: "read", sessionID: "ses_retry", input: { path: "src/main.ts" }, status: "completed" };
  await after(event);
  await after(event);
  assert.equal(attempts, 2);
  assert.equal(messages.length, 1);
  assert.equal(messages[0].description, "Rule loaded: .agents/rules/rule.md");
  await cleanup();
});

async function goTestFiles(directory) {
  const entries = await readdir(directory, { withFileTypes: true });
  const files = [];
  for (const entry of entries) {
    if (entry.name.startsWith(".")) continue;
    const path = join(directory, entry.name);
    if (entry.isDirectory()) files.push(...await goTestFiles(path));
    else if (entry.isFile() && entry.name.endsWith("_test.go")) files.push(path);
  }
  return files;
}

test("repository rules activate only their intended source files", async () => {
  const directory = join(dirname(fileURLToPath(import.meta.url)), "../../../..");
  const rules = await discoverRules(directory);
  const activated = (file) => rules
    .filter((rule) => matchesPath(rule, `project-manager-go/${file}`, directory))
    .map((rule) => relative(directory, rule.filePath).replaceAll("\\", "/").replace(/^\.agents\/rules\//, ""))
    .sort();
  const expected = {
    "internal/ui/widgets/theme.go": ["go/controls.md", "go/development.md"],
    "internal/ui/widgets/modal_component.go": ["go/controls.md", "go/development.md", "go/modals.md"],
    "internal/ui/widgets/loading_region.go": ["go/controls.md", "go/development.md", "go/loading-states.md"],
    "internal/ui/views/ticket_views.go": ["go/controls.md", "go/development.md", "go/page-layout.md", "go/ticket-files.md"],
    "internal/ui/views/settings/settings.go": ["go/controls.md", "go/development.md", "go/page-layout.md", "go/sidebar.md"],
    "internal/ui/theme_test.go": ["go/development.md", "testing/behavioral-tests.md"],
    "internal/ui/modal_escape.go": ["go/development.md", "go/modals.md"],
    "internal/prtools/pr_tool_discovery.go": ["go/architecture.md", "go/pull-request-tools.md"],
    "internal/prtools/pull_request_worktree.go": ["go/architecture.md", "go/pull-request-tools.md", "go/terminals.md"],
    "third_party/go-term/term/widget_mouse.go": ["go/terminals.md"],
    "internal/repotools/discovery.go": ["go/architecture.md"],
    "internal/ui/ticket_views.go": ["go/controls.md", "go/development.md", "go/ticket-files.md"],
    "internal/ui/ticket_watcher.go": ["go/development.md", "go/ticket-files.md"],
    "internal/ui/ports.go": ["go/controls.md", "go/development.md", "go/loading-states.md", "go/page-layout.md"],
    "internal/ui/workspace_counts.go": ["go/development.md", "go/loading-states.md", "go/ticket-files.md"],
  };
  for (const [file, want] of Object.entries(expected)) {
    assert.deepEqual(activated(file), want, file);
  }
  assert.deepEqual(activated("internal/changereview/change_review.go"), ["go/architecture.md"]);
  assert.deepEqual(activated("internal/ports/ports_test.go"), ["go/architecture.md", "testing/behavioral-tests.md"]);
});

test("repository Go tests never activate production UI rules", async () => {
  const directory = join(dirname(fileURLToPath(import.meta.url)), "../../../..");
  const rules = await discoverRules(directory);
  const productionUIRules = new Set([
    "go/controls.md",
    "go/loading-states.md",
    "go/modals.md",
    "go/page-layout.md",
    "go/pull-request-tools.md",
    "go/sidebar.md",
    "go/terminals.md",
    "go/ticket-files.md",
  ]);
  const files = await goTestFiles(join(directory, "project-manager-go"));
  assert.ok(files.length > 0, "expected repository Go test files");
  for (const file of files) {
    const observed = relative(directory, file).split("\\").join("/");
    const activated = rules
      .filter((rule) => matchesPath(rule, observed, directory))
      .map((rule) => relative(directory, rule.filePath).replaceAll("\\", "/").replace(/^\.agents\/rules\//, ""))
      .sort();
    assert.ok(activated.includes("testing/behavioral-tests.md"), observed);
    assert.deepEqual(activated.filter((name) => productionUIRules.has(name)), [], observed);
  }
});
