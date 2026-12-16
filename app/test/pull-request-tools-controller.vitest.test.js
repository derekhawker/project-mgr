import { test, expect, vi } from "vitest";
import { createComponent, createSignal } from "solid-js";
import { render } from "solid-js/web";
import { createPullRequestToolsController } from "../src/views/pull-requests/pullRequestToolsController.ts";
import { PullRequestTerminalSurface } from "../src/views/pull-requests/PullRequestTerminalSurface.tsx";

test("PR shell terminal uses the selected PR identity and shared runtime host", async () => {
  const calls = [];
  const invoke = async (command, payload) => {
    calls.push({ command, payload });
    if (command === "pull_request_workbench_shell_start")
      return { terminalId: "pr-terminal-1", label: "Shell", directory: "/repo" };
    return null;
  };
  const attached = vi.fn(async () => {});
  const runtime = { attachExisting: attached };
  const ensureReviewCheckout = vi.fn(async () => {});
  let owner = { workspaceId: "workspace", repositoryId: "repo", number: 42, expectedHead: "head-42" };
  const controller = createPullRequestToolsController({
    invoke,
    getSelection: () => owner,
    ensureReviewCheckout,
    getRuntime: async () => runtime,
    showTerminal: () => {},
    getSelectedTerminal: () => "pr-terminal-1",
  });
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => createComponent(PullRequestTerminalSurface, {
    terminals: controller.terminalRecords,
    selected: () => "pr-terminal-1",
    active: () => true,
    onSelect: () => {}, onClose: () => {}, onBack: () => {},
  }), host);
  try {
    await controller.props.onHandoff("shell");
    expect(ensureReviewCheckout).toHaveBeenCalledOnce();
    expect(calls[0]).toEqual({
      command: "pull_request_workbench_shell_start",
      payload: { request: { workspaceId: "workspace", repositoryId: "repo", number: 42, expectedHead: "head-42" } },
    });
    expect(controller.props.disabled()).toBe(false);
    expect(attached).toHaveBeenCalledWith(
      "pr-terminal-1",
      host.querySelector("#pr-terminal-pr-terminal-1"),
      "repo_tool_terminal",
    );
    owner = null;
    expect(controller.props.open()).toBe(false);
  } finally { dispose(); host.remove(); }
});

test("closing a PR tool terminal explicitly cleans up its owned process and removes its tab", async () => {
  const calls = [];
  const owner = { workspaceId: "workspace", repositoryId: "repo", number: 42, expectedHead: "head-42" };
  const invoke = async (command, payload) => { calls.push({ command, payload }); if (command === "pull_request_workbench_shell_start") return { terminalId: "pr-terminal-close", label: "Shell", directory: "/repo" }; return null; };
  const runtime = { attachExisting: vi.fn(), forget: vi.fn() };
  let selected = null;
  const controller = createPullRequestToolsController({ invoke, getSelection: () => owner, ensureReviewCheckout: async () => {}, getRuntime: async () => runtime, showTerminal: (id) => { selected = id; }, getSelectedTerminal: () => selected });
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestTerminalSurface, { terminals: controller.terminalRecords, selected: () => selected, active: () => true, onSelect: (id) => { selected = id; }, onClose: controller.closeTerminal, onBack: () => { selected = null; } }), host);
  try {
    await controller.props.onHandoff("shell");
    expect(controller.terminalRecords()).toEqual([{ id: "pr-terminal-close", kind: "tool", owner: "workspace:repo:42", label: "Shell", attachError: "" }]);
    await controller.closeTerminal("pr-terminal-close");
    expect(calls.at(-1)).toEqual({ command: "repo_tool_terminal_cleanup", payload: { terminalId: "pr-terminal-close" } });
    expect(runtime.forget).toHaveBeenCalledWith("pr-terminal-close");
    expect(controller.terminalRecords()).toEqual([]);
    expect(selected).toBeNull();
  } finally { dispose(); host.remove(); }
});

test("a started tool whose host attach fails remains owned and is not silently cleaned up", async () => {
  const owner = { workspaceId: "workspace", repositoryId: "repo", number: 42, expectedHead: "head-42" };
  const calls = [];
  const invoke = async (command, payload) => {
    calls.push({ command, payload });
    if (command === "pull_request_workbench_shell_start") return { terminalId: "started-tool", label: "Shell", directory: "/repo" };
    return null;
  };
  const controller = createPullRequestToolsController({
    invoke, getSelection: () => owner, ensureReviewCheckout: async () => {},
    getRuntime: async () => ({ attachExisting: async () => { throw new Error("attach failed"); } }),
    showTerminal() {}, reportError() {},
  });
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestTerminalSurface, {
    terminals: controller.terminalRecords, allTerminals: controller.terminalRecords,
    selected: () => "started-tool", active: () => true,
    onSelect() {}, onClose: controller.closeTerminal, onBack() {},
  }), host);
  try {
    await expect(controller.props.onHandoff("shell")).rejects.toThrow("attach failed");
    expect(controller.terminalRecords()).toEqual([{ id: "started-tool", kind: "tool", owner: "workspace:repo:42", label: "Shell", attachError: "Error: attach failed" }]);
    expect(host.querySelector("#pr-terminal-started-tool")).not.toBeNull();
    expect(calls.some(({ command }) => command === "repo_tool_terminal_cleanup")).toBe(false);
  } finally { dispose(); host.remove(); }
});

test("selecting a retained failed terminal retries attachment once without restarting or stopping its PR process", async () => {
  const owner = { workspaceId: "workspace", repositoryId: "repo", number: 42, expectedHead: "head-42" };
  let shouldFail = true;
  const calls = [];
  const attachExisting = vi.fn(async () => { if (shouldFail) throw new Error("temporary attach failure"); });
  const errors = [];
  const invoke = async (command) => { calls.push(command); return command === "pull_request_workbench_shell_start" ? { terminalId: "retry-terminal", label: "Shell", directory: "/repo" } : null; };
  const controller = createPullRequestToolsController({ invoke, getSelection: () => owner, ensureReviewCheckout: async () => {}, getRuntime: async () => ({ attachExisting }), showTerminal: vi.fn(), reportError: (message) => errors.push(message) });
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestTerminalSurface, { terminals: controller.terminalRecords, selected: () => "retry-terminal", active: () => true, onSelect: controller.selectTerminal, onRetry: controller.retryAttach, onClose: controller.closeTerminal, onBack: () => {} }), host);
  try {
    await expect(controller.props.onHandoff("shell")).rejects.toThrow("temporary attach failure");
    expect(controller.terminalRecords()[0].attachError).toContain("temporary attach failure");
    shouldFail = false;
    controller.selectTerminal("retry-terminal");
    await controller.retryAttach("retry-terminal");
    expect(attachExisting).toHaveBeenCalledTimes(2);
    expect(controller.terminalRecords()[0].attachError).toBe("");
    expect(calls).toEqual(["pull_request_workbench_shell_start"]);
    expect(calls).not.toContain("repo_tool_terminal_cleanup");
    expect(errors).toHaveLength(1);
  } finally { dispose(); host.remove(); }
});

test("changed-line explanation provisions lazily, sends the selected default model, and attaches returned session", async () => {
  const calls = [];
  const owner = { workspaceId: "workspace", repositoryId: "repo", number: 42, expectedHead: "head-42" };
  const invoke = async (command, payload) => {
    calls.push({ command, payload });
    if (command === "pull_request_explain_line") return { sessionId: "explanation-session", promptStatus: "submitted" };
    return null;
  };
  const attached = vi.fn(async () => {});
  const ensureReviewCheckout = vi.fn(async () => {});
  let selectedTerminal = null;
  const errors = [];
  const controller = createPullRequestToolsController({
    invoke, getSelection: () => owner,
    getModel: () => ({ providerId: "provider", id: "default-model" }),
    ensureReviewCheckout, getRuntime: async () => ({ attachExisting: attached }),
    showTerminal: (id) => { selectedTerminal = id; },
    reportError: (error) => errors.push(error),
  });
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => createComponent(PullRequestTerminalSurface, {
    terminals: controller.terminalRecords,
    selected: () => selectedTerminal,
    active: () => true,
    onSelect: () => {}, onClose: () => {}, onBack: () => {},
  }), host);
  try {
    await controller.props.onExplainLine({ path: "src/a.ts", lineNumber: 7, side: "additions", content: "return value;" });
    expect(ensureReviewCheckout).toHaveBeenCalledOnce();
    expect(calls).toEqual([{
      command: "pull_request_explain_line",
      payload: { request: {
        ...owner, path: "src/a.ts", lineNumber: 7, selectedLine: "return value;",
        prompt: "Explain what this changed line does and how it fits into the surrounding code.",
        model: { providerId: "provider", id: "default-model" },
      } },
    }]);
    expect(selectedTerminal).toBe("explanation-session");
    expect(attached).toHaveBeenCalledWith("explanation-session", host.querySelector("#pr-terminal-explanation-session"), "opencode_terminal");
    expect(errors).toEqual([]);
  } finally { dispose(); host.remove(); }
});

test("changed-line explanation reports failures without clearing selection or cleaning up returned process", async () => {
  const owner = { workspaceId: "workspace", repositoryId: "repo", number: 42, expectedHead: "head-42" };
  let selectedTerminal = null;
  const cleanup = vi.fn();
  const errors = [];
  const controller = createPullRequestToolsController({
    invoke: async (command) => command === "pull_request_explain_line" ? { sessionId: "running-session", promptStatus: "submitted" } : cleanup(),
    getSelection: () => owner,
    getModel: () => ({ providerId: "provider", id: "model" }),
    ensureReviewCheckout: async () => {},
    getRuntime: async () => ({ attachExisting: async () => { throw new Error("attach failed"); } }),
    showTerminal: (id) => { selectedTerminal = id; }, reportError: (error) => errors.push(error),
  });
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestTerminalSurface, { terminals: controller.terminalRecords, selected: () => selectedTerminal, active: () => true, onSelect: () => {}, onClose: () => {}, onBack: () => {} }), host);
  try {
    await expect(controller.props.onExplainLine({ path: "a.ts", lineNumber: 1, content: "x" })).rejects.toThrow("attach failed");
    expect(selectedTerminal).toBe("running-session");
    expect(host.querySelector("#pr-terminal-running-session")).not.toBeNull();
    expect(cleanup).not.toHaveBeenCalled();
    expect(errors).toHaveLength(1);
  } finally { dispose(); host.remove(); }
});

test("ambiguous prompt failure attaches the retained session without retrying", async () => {
  const owner = { workspaceId: "workspace", repositoryId: "repo", number: 42, expectedHead: "head-42" };
  const calls = [];
  let selected = null;
  const attached = vi.fn(async () => {});
  const errors = [];
  const controller = createPullRequestToolsController({
    invoke: async (command) => { calls.push(command); return { sessionId: "retained-session", promptStatus: "submissionFailed" }; },
    getSelection: () => owner, getModel: () => ({ providerId: "provider", id: "model" }),
    ensureReviewCheckout: async () => {}, getRuntime: async () => ({ attachExisting: attached }),
    showTerminal: (id) => { selected = id; }, reportError: (message) => errors.push(message),
  });
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestTerminalSurface, { terminals: controller.terminalRecords, selected: () => selected, active: () => true, onSelect() {}, onClose() {}, onBack() {} }), host);
  try {
    await controller.props.onExplainLine({ path: "a.ts", lineNumber: 1, content: "x" });
    expect(selected).toBe("retained-session");
    expect(attached).toHaveBeenCalledOnce();
    expect(calls).toEqual(["pull_request_explain_line"]);
    expect(errors.join(" ")).toMatch(/may not have been received/);
  } finally { dispose(); host.remove(); }
});

test("changed-line explanation retains a started session under its original PR when selection changes", async () => {
  let owner = { workspaceId: "workspace", repositoryId: "repo", number: 42, expectedHead: "head-42" };
  let finish;
  let started;
  const requestStarted = new Promise(resolve => { started = resolve; });
  const attachExisting = vi.fn();
  const showTerminal = vi.fn();
  const host = document.createElement("div"); document.body.append(host);
  const controller = createPullRequestToolsController({
    invoke: () => new Promise(resolve => { finish = resolve; started(); }),
    getSelection: () => owner,
    getModel: () => ({ providerId: "provider", id: "model" }),
    ensureReviewCheckout: async () => {},
    getRuntime: async () => ({ attachExisting }), showTerminal,
  });
  const dispose = render(() => createComponent(PullRequestTerminalSurface, {
    terminals: controller.terminalRecords, allTerminals: controller.terminalRecords,
    selected: () => "still-running-session", active: () => true,
    onSelect() {}, onClose() {}, onBack() {},
  }), host);
  const operation = controller.props.onExplainLine({ path: "a.ts", lineNumber: 1, content: "x" });
  await requestStarted;
  owner = { ...owner, number: 43, expectedHead: "head-43" };
  finish({ sessionId: "still-running-session", promptStatus: "submitted" });
  await operation;
  expect(attachExisting).toHaveBeenCalledOnce();
  expect(showTerminal).not.toHaveBeenCalled();
  expect(controller.terminalRecords()).toEqual([{ id: "still-running-session", kind: "opencode", owner: "workspace:repo:42", label: "OpenCode explanation", attachError: "" }]);
  expect(controller.terminalIds()).toEqual(["still-running-session"]);
  dispose(); host.remove();
});

test("switching PR filters tabs but keeps every terminal host mounted and offers return access", async () => {
  const [owner, setOwner] = createSignal({ workspaceId: "workspace", repositoryId: "repo", number: 42 });
  const [selected, setSelected] = createSignal(null);
  const records = [
    { id: "first", kind: "tool", owner: "workspace:repo:42", label: "Shell" },
    { id: "second", kind: "tool", owner: "workspace:repo:43", label: "Build" },
  ];
  const all = () => records;
  const visible = () => records.filter((item) => item.owner === `workspace:repo:${owner().number}`);
  const host = document.createElement("div"); document.body.append(host);
  const dispose = render(() => createComponent(PullRequestTerminalSurface, {
    terminals: visible, allTerminals: all, selected, active: () => true,
    onSelect: setSelected, onClose() {}, onBack: () => setSelected(null),
  }), host);
  try {
    setSelected("first");
    expect(host.querySelector("#pr-terminal-first")).not.toBeNull();
    setOwner({ workspaceId: "workspace", repositoryId: "repo", number: 43 });
    expect(host.querySelector("#pr-terminal-first")).not.toBeNull();
    expect([...host.querySelectorAll('[role="tab"]')].map((tab) => tab.textContent)).toEqual(["Build"]);
    setOwner({ workspaceId: "workspace", repositoryId: "repo", number: 42 });
    expect([...host.querySelectorAll('[role="tab"]')].map((tab) => tab.textContent)).toEqual(["Shell"]);
  } finally { dispose(); host.remove(); }
});
