import assert from "node:assert/strict";
import { mkdtemp, mkdir, rm, writeFile } from "node:fs/promises";
import { registerHooks } from "node:module";
import { tmpdir } from "node:os";
import { join } from "node:path";
import test from "node:test";
import { discoverRules, matchesPath, observedFilePaths, parseRule } from "./rules.js";

const hook = registerHooks({
  resolve(specifier, context, next) {
    if (specifier === "@opencode/plugin") return { url: "data:text/javascript,export const Plugin = { define: x => x }", shortCircuit: true };
    if (specifier === "@opencode/plugin/rpc") return { url: "data:text/javascript,export const Rpc = { define: x => x }", shortCircuit: true };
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
  const notifications = [];
  const ctx = {
    location: { directory },
    rpc: { register: async () => ({ events: { emit: async (_type, event) => notifications.push(event) }, dispose: async () => {} }) },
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
  assert.deepEqual(notifications.map((event) => event.rule), [".agents/rules/global.md", ".agents/rules/typescript.md"]);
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
    rpc: { register: async () => ({ events: { emit: async () => {} }, dispose: async () => {} }) },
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

test("a failed notification does not cause a delivered rule to be injected again", async (t) => {
  const directory = await fixture(t);
  await mkdir(join(directory, ".agents/rules"), { recursive: true });
  await writeFile(join(directory, ".agents/rules/rule.md"), "---\npaths: ['**/*.ts']\n---\nRule body");
  let after;
  const messages = [];
  const ctx = {
    location: { directory },
    rpc: { register: async () => ({ events: { emit: async () => { throw new Error("disconnected"); } }, dispose: async () => {} }) },
    session: { hook: async () => ({ dispose: async () => {} }), synthetic: async (message) => messages.push(message) },
    tool: { hook: async (_name, callback) => { after = callback; return { dispose: async () => {} }; } },
  };
  const cleanup = await setup(ctx);
  const event = { tool: "read", sessionID: "ses_test", input: { path: "src/main.ts" }, status: "completed" };
  await after(event);
  await after(event);
  assert.equal(messages.length, 1);
  assert.match(messages[0].text, /Rule body/);
  assert.equal(messages[0].description, "Rule loaded: .agents/rules/rule.md");
  await cleanup();
});
