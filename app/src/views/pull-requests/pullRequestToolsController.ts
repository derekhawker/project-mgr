import { createSignal } from "solid-js";
import {
  handoffPullRequestWorkspace,
  explainPullRequestLine,
  listPullRequestTools,
  startPullRequestShell,
  startPullRequestTool,
} from "../../services/pullRequestToolsUi.ts";
import { repoToolTerminalCommand } from "../../services/repoToolsUi.ts";
import { detachTerminal } from "../../services/shell.ts";

/**
 * Application-lifetime PR tools adapter. Selection is resolved at action time;
 * terminalRuntime must be the same instance used by workspace sessions.
 */
export function createPullRequestToolsController({ invoke, getSelection, getModel = () => null, ensureReviewCheckout, getRuntime, showTerminal, getSelectedTerminal = () => null, reportError = () => {} }) {
  const [groups, setGroups] = createSignal([]);
  const [error, setError] = createSignal("");
  const [open, setOpen] = createSignal(false);
  const [disabled, setDisabled] = createSignal(false);
  const [terminalIds, setTerminalIds] = createSignal([]);
  const [terminalRecords, setTerminalRecords] = createSignal([]);
  const terminals = new Set();

  function selection() {
    const value = getSelection();
    if (!value?.workspaceId || !value?.repositoryId || !Number.isInteger(value.number)) throw new Error("Select a pull request first.");
    return value;
  }
  function ownerKey(owner) { return `${owner.workspaceId}:${owner.repositoryId}:${owner.number}`; }
  function remember(id, kind, owner, label = "") {
    setTerminalRecords((records) => records.some((item) => item.id === id) ? records : [...records, { id, kind, owner: ownerKey(owner), label }]);
  }
  function assertSelection(owner) {
    const current = getSelection();
    if (!current || current.workspaceId !== owner.workspaceId || current.repositoryId !== owner.repositoryId || current.number !== owner.number)
      throw new Error("The pull request changed while preparing its tools. Reopen the pull request and try again.");
  }
  async function provision(owner) {
    if (typeof ensureReviewCheckout !== "function") throw new Error("Pull request checkout provisioning is unavailable.");
    assertSelection(owner);
    await ensureReviewCheckout();
    assertSelection(owner);
  }

  async function attach(started, owner) {
    const id = started?.terminalId;
    if (!id) throw new Error("Terminal start did not return a terminal ID.");
    try {
      setTerminalIds((ids) => ids.includes(id) ? ids : [...ids, id]);
      remember(id, "tool", owner, started.label || "PR tool");
      showTerminal(id);
      await Promise.resolve();
      const runtime = await getRuntime();
      if (!runtime) throw new Error("Terminal runtime is unavailable.");
      const container = document.getElementById(`pr-terminal-${CSS.escape(id)}`);
      if (!container) throw new Error("Pull request terminal surface is not mounted.");
      await runtime.attachExisting(id, container, "repo_tool_terminal");
      terminals.add(id);
      return true;
    } catch (cause) {
      // The process already exists. Keep its owner and host so returning to
      // this PR can retry attachment; only explicit close may stop it.
      throw cause;
    }
  }

  async function explainLine(line) {
    const owner = selection();
    try {
      await provision(owner);
      assertSelection(owner);
      const model = getModel();
      if (!model?.providerId || !model?.id) throw new Error("The configured default OpenCode model is unavailable.");
      const sessionId = await explainPullRequestLine(invoke, {
        ...owner, path: line.path, lineNumber: line.lineNumber,
        selectedLine: line.content,
        prompt: "Explain what this changed line does and how it fits into the surrounding code.",
        model,
      });
      if (!sessionId) throw new Error("Line explanation did not return a session ID.");
      setTerminalIds((ids) => ids.includes(sessionId) ? ids : [...ids, sessionId]);
      remember(sessionId, "opencode", owner, "OpenCode explanation");
      showTerminal(sessionId);
      await Promise.resolve();
      const runtime = await getRuntime();
      if (!runtime) throw new Error("Terminal runtime is unavailable.");
      const container = document.getElementById(`pr-terminal-${CSS.escape(sessionId)}`);
      if (!container) throw new Error("Pull request terminal surface is not mounted.");
      await runtime.attachExisting(sessionId, container, "opencode_terminal");
      terminals.add(sessionId);
    } catch (cause) {
      reportError(`Could not explain changed line: ${String(cause)}`);
      throw cause;
    }
  }

  async function run(repository, kind, name, sourceDirectory = "") {
    const owner = selection();
    const repositoryId = repository?.repositoryId || owner.repositoryId;
    try {
      await provision(owner);
      assertSelection(owner);
      const started = await startPullRequestTool(invoke, owner.workspaceId, repositoryId, owner.number, kind, name, sourceDirectory);
      await attach(started, owner);
    }
    catch (cause) { reportError(`Could not start ${name || kind}: ${String(cause)}`); throw cause; }
  }

  async function install(repository) { return run(repository, "npm_install"); }
  async function handoff(action) {
    const owner = selection();
    try {
      await provision(owner);
      if (action === "shell") { const result = await startPullRequestShell(invoke, owner.workspaceId, owner.repositoryId, owner.number); return await attach(result, owner); }
      const result = await handoffPullRequestWorkspace(invoke, owner.workspaceId, owner.repositoryId, owner.number, action);
      assertSelection(owner);
      return result;
    } catch (cause) { reportError(`Could not open ${action}: ${String(cause)}`); throw cause; }
  }
  async function closeTerminal(id) {
    const record = terminalRecords().find((item) => item.id === id);
    if (!record) return;
    if (record.kind === "tool") await repoToolTerminalCommand(invoke, "cleanup", { terminalId: id });
    else await detachTerminal(invoke, id);
    (await getRuntime())?.forget?.(id);
    setTerminalRecords((items) => items.filter((item) => item.id !== id));
    setTerminalIds((items) => items.filter((item) => item !== id));
    if (getSelectedTerminal() === id) showTerminal(null);
  }
  async function toggle() {
    if (open()) { setOpen(false); return; }
    const owner = getSelection();
    if (!owner) return;
    setDisabled(true); setError("");
    if (!owner?.number) throw new Error("Select a pull request first.");
    try { await provision(owner); const result = await listPullRequestTools(invoke, owner.workspaceId, owner.repositoryId, owner.number); assertSelection(owner); setGroups(result); setOpen(true); }
    catch (cause) { setGroups([]); setError(`Could not load repository tools: ${String(cause)}`); setOpen(true); }
    finally { setDisabled(false); }
  }

  return {
    terminalIds,
    terminalRecords,
    closeTerminal,
    props: {
      groups, error, open, disabled, onToggle: toggle,
      onRun: (...args) => void run(...args).catch(() => {}),
      onInstall: (repository) => void install(repository).catch(() => {}),
      onHandoff: handoff,
      onExplainLine: explainLine,
    },
  };
}
