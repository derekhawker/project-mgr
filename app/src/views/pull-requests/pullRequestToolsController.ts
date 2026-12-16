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
  const attaching = new Map();
  const owners = new Map();

  function selection() {
    const value = getSelection();
    if (!value?.workspaceId || !value?.repositoryId || !Number.isInteger(value.number) || typeof value.expectedHead !== "string" || !value.expectedHead) throw new Error("Select a pull request first.");
    return value;
  }
  function ownerKey(owner) { return `${owner.workspaceId}:${owner.repositoryId}:${owner.number}`; }
  function remember(id, kind, owner, label = "") {
    owners.set(id, { ...owner });
    setTerminalRecords((records) => records.some((item) => item.id === id) ? records : [...records, { id, kind, owner: ownerKey(owner), label, attachError: "" }]);
  }
  async function attachExisting(id, allowDifferentOwner = false) {
    if (terminals.has(id)) return true;
    if (attaching.has(id)) return attaching.get(id);
    const record = terminalRecords().find((item) => item.id === id);
    if (!record) return false;
    // A retained terminal may only be retried from the PR that created it.
    const current = getSelection();
    const originalOwner = owners.get(id);
    if (!allowDifferentOwner && (!current || ownerKey(current) !== record.owner || current.expectedHead !== originalOwner?.expectedHead)) return false;
    const operation = (async () => {
      try {
        const activeOwner = getSelection();
        if (activeOwner && ownerKey(activeOwner) === record.owner && activeOwner.expectedHead === originalOwner?.expectedHead) showTerminal(id);
        await Promise.resolve();
        const runtime = await getRuntime();
        if (!runtime) throw new Error("Terminal runtime is unavailable.");
        const container = document.getElementById(`pr-terminal-${CSS.escape(id)}`);
        if (!container) throw new Error("Pull request terminal surface is not mounted.");
        await runtime.attachExisting(id, container, record.kind === "tool" ? "repo_tool_terminal" : "opencode_terminal");
        terminals.add(id);
        setTerminalRecords((records) => records.map((item) => item.id === id ? { ...item, attachError: "" } : item));
        return true;
      } catch (cause) {
        const message = String(cause);
        setTerminalRecords((records) => records.map((item) => item.id === id ? { ...item, attachError: message } : item));
        return false;
      } finally { attaching.delete(id); }
    })();
    attaching.set(id, operation);
    return operation;
  }
  function selectTerminal(id) { showTerminal(id); if (id) void attachExisting(id).then((ok) => { if (!ok) { const error = terminalRecords().find((item) => item.id === id)?.attachError; if (error) reportError(`Could not attach terminal: ${error}`); } }); }
  function assertSelection(owner) {
    const current = getSelection();
    if (!current || current.workspaceId !== owner.workspaceId || current.repositoryId !== owner.repositoryId || current.number !== owner.number || current.expectedHead !== owner.expectedHead)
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
    // The process already exists. Keep its owner and host so returning to
    // this PR can retry attachment; only explicit close may stop it.
    setTerminalIds((ids) => ids.includes(id) ? ids : [...ids, id]);
    remember(id, "tool", owner, started.label || "PR tool");
    if (!(await attachExisting(id, true))) throw new Error(terminalRecords().find((item) => item.id === id)?.attachError || "Could not attach terminal.");
    return true;
  }

  async function explainLine(line) {
    const owner = selection();
    try {
      await provision(owner);
      assertSelection(owner);
      const model = getModel();
      if (!model?.providerId || !model?.id) throw new Error("The configured default OpenCode model is unavailable.");
      const result = await explainPullRequestLine(invoke, {
        ...owner, path: line.path, lineNumber: line.lineNumber,
        selectedLine: line.content,
        prompt: "Explain what this changed line does and how it fits into the surrounding code.",
        model,
      });
      const sessionId = result?.sessionId;
      if (!sessionId || !["submitted", "submissionFailed"].includes(result.promptStatus)) throw new Error("Line explanation did not return a valid session result.");
      setTerminalIds((ids) => ids.includes(sessionId) ? ids : [...ids, sessionId]);
      remember(sessionId, "opencode", owner, "OpenCode explanation");
      if (!(await attachExisting(sessionId, true))) throw new Error(terminalRecords().find((item) => item.id === sessionId)?.attachError || "Could not attach terminal.");
      if (result.promptStatus === "submissionFailed") {
        reportError("The explanation prompt may not have been received. The session is open for inspection; it was not retried.");
      }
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
      const started = await startPullRequestTool(invoke, owner.workspaceId, repositoryId, owner.number, owner.expectedHead, kind, name, sourceDirectory);
      await attach(started, owner);
    }
    catch (cause) { reportError(`Could not start ${name || kind}: ${String(cause)}`); throw cause; }
  }

  async function install(repository) { return run(repository, "npm_install"); }
  async function handoff(action) {
    const owner = selection();
    try {
      await provision(owner);
      assertSelection(owner);
      if (action === "shell") { const result = await startPullRequestShell(invoke, owner.workspaceId, owner.repositoryId, owner.number, owner.expectedHead); return await attach(result, owner); }
      const result = await handoffPullRequestWorkspace(invoke, owner.workspaceId, owner.repositoryId, owner.number, owner.expectedHead, action);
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
    owners.delete(id);
    setTerminalIds((items) => items.filter((item) => item !== id));
    if (getSelectedTerminal() === id) showTerminal(null);
  }
  async function toggle() {
    if (open()) { setOpen(false); return; }
    const owner = getSelection();
    if (!owner) return;
    setDisabled(true); setError("");
    if (!owner?.number) throw new Error("Select a pull request first.");
    try { await provision(owner); assertSelection(owner); const result = await listPullRequestTools(invoke, owner.workspaceId, owner.repositoryId, owner.number, owner.expectedHead); assertSelection(owner); setGroups(result); setOpen(true); }
    catch (cause) { setGroups([]); setError(`Could not load repository tools: ${String(cause)}`); setOpen(true); }
    finally { setDisabled(false); }
  }

  return {
    terminalIds,
    terminalRecords,
    selectTerminal,
    retryAttach: attachExisting,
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
