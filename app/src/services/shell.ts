import { invokeCommand } from "./commandContract.ts";

export function createKeyedSingleFlight(operation, keyOf = (key) => key) {
  const pending = new Map();
  return (...args) => {
    const key = keyOf(...args);
    if (pending.has(key)) return pending.get(key);
    const result = Promise.resolve().then(() => operation(...args));
    pending.set(key, result);
    result.then(
      () => {
        if (pending.get(key) === result) pending.delete(key);
      },
      () => {
        if (pending.get(key) === result) pending.delete(key);
      },
    );
    return result;
  };
}

export function workspaceSessionTabLabel(
  session,
  sessionContexts,
  repositoryCatalog,
) {
  if (session?.owner?.owner_type !== "workspace") return null;
  const context = (sessionContexts || []).find(
    (item) =>
      item.openCodeSessionId === session.openCodeSessionId &&
      item.workspaceId === session.owner.owner_id,
  );
  if (context?.role === "orchestrator") return "Orchestrator";
  if (context?.role === "workspace") return "Workspace";
  if (context?.role === "worker" && context.repositoryId) {
    const repository = (repositoryCatalog || []).find(
      (item) => item.id === context.repositoryId,
    );
    return repository?.name || context.repositoryId;
  }
  return null;
}

export function formatShellResponse(info) {
  if (
    !info ||
    typeof info.appName !== "string" ||
    typeof info.version !== "string" ||
    typeof info.status !== "string" ||
    typeof info.message !== "string"
  ) {
    throw new TypeError(
      "The Rust core returned an invalid application shell response.",
    );
  }

  return `${info.appName} · ${info.status} · ${info.message}`;
}

export async function loadApplicationShell({ invoke, view }) {
  try {
    const info = await invokeCommand(invoke, "app_shell_info");
    const storageUnavailable = info.status === "error";
    view.setState({
      result: formatShellResponse(info),
      version: `Version ${info.version}`,
      connection: storageUnavailable ? "storage-error" : "connected",
      message:
        info.status === "fixture"
          ? "Browser fixture; not connected to Rust"
          : storageUnavailable
            ? "Rust core connected; management storage unavailable"
            : "Connected to the Rust core",
    });
  } catch (error) {
    view.setState({
      connection: "disconnected",
      message: "Could not connect to the Rust core",
      version: "Version —",
      result: String(error),
    });
  }
}

// Kept as a small adapter so the command contract is testable without making
// the shell start OpenCode during ordinary application startup.
export function checkOpenCodeRuntime(invoke) {
  return invokeCommand(invoke, "opencode_runtime_info");
}

export function createSession(invoke, { title, directory, model }) {
  return invokeCommand(invoke, "opencode_session_create", {
    title,
    directory,
    model,
  });
}

export function bindSessionModel(invoke, sessionId, model) {
  return invokeCommand(invoke, "opencode_session_model", { sessionId, model });
}

export function sendInitialPrompt(invoke, sessionId, prompt, model) {
  return invokeCommand(invoke, "opencode_session_prompt", {
    sessionId,
    prompt,
    model,
  });
}

export function replyToPermission(
  invoke,
  sessionId,
  requestId,
  decision,
  message = null,
) {
  return invokeCommand(invoke, "opencode_permission_reply", {
    sessionId,
    requestId,
    decision,
    message,
  });
}

export function replyToForm(invoke, sessionId, requestId, answer) {
  return invokeCommand(invoke, "opencode_form_reply", {
    sessionId,
    requestId,
    answer,
  });
}

export function cancelForm(invoke, sessionId, requestId) {
  return invokeCommand(invoke, "opencode_form_cancel", {
    sessionId,
    requestId,
  });
}

// Session adapters keep the WebView payload deliberately small and explicit.
// Rust remains responsible for validation, authentication, and raw OpenCode
// evidence; rejected invocations are intentionally returned to the caller.
export function getSessionHistory(
  invoke,
  sessionId,
  { order = "asc", limit = 200 } = {},
) {
  return invokeCommand(invoke, "opencode_session_history", {
    sessionId,
    order,
    limit,
  });
}

export function getSessionStatus(invoke, sessionId) {
  return invokeCommand(invoke, "opencode_session_status", { sessionId });
}

export function reconcileSession(invoke, sessionId, cursor = null) {
  return invokeCommand(invoke, "opencode_session_reconcile", {
    sessionId,
    cursor,
  });
}

export function listPendingInputs(invoke, sessionId) {
  return invokeCommand(invoke, "opencode_pending_inputs", { sessionId });
}

export function listSessionPendingInputs(invoke, sessionId) {
  return invokeCommand(invoke, "opencode_session_pending_inputs", {
    sessionId,
  });
}

export function listAllPendingInputs(invoke) {
  return invokeCommand(invoke, "opencode_pending_inputs_all");
}

export const SESSION_STATUS_LABELS = Object.freeze({
  starting: "Starting",
  running: "Running",
  waitingForInput: "Waiting for input",
  idle: "Idle",
  retrying: "Retrying",
  readyForReview: "Ready for review",
  reconnecting: "Reconnecting",
  unknown: "Unknown",
  failed: "Failed",
});

export function sessionStatusLabel(status) {
  const key = typeof status === "string" ? status : status?.applicationStatus;
  return SESSION_STATUS_LABELS[key] || "Unknown";
}

export function createTaskSession(invoke, taskId, repositoryId, model) {
  return invokeCommand(invoke, "task_session_create", {
    taskId,
    repositoryId,
    model,
  });
}

// Reattachment is observation only. In particular, restoring a conversation
// must never reuse the initial-prompt command.
export async function restoreSession(invoke, sessionId, cursor = null) {
  const [history, status, reconciliation] = await Promise.all([
    getSessionHistory(invoke, sessionId),
    getSessionStatus(invoke, sessionId),
    reconcileSession(invoke, sessionId, cursor),
  ]);
  return { history, status, reconciliation };
}

export function attachTerminal(invoke, sessionId, directory) {
  return invokeCommand(invoke, "opencode_terminal_attach", {
    sessionId,
    directory,
  });
}

export function startTerminal(invoke, sessionId, directory) {
  return invokeCommand(invoke, "opencode_terminal_start", {
    sessionId,
    directory,
  });
}

export function writeTerminal(invoke, sessionId, data) {
  return invokeCommand(invoke, "opencode_terminal_write", { sessionId, data });
}

export function restartOpenCodeTerminal(invoke, sessionId) {
  return invokeCommand(invoke, "opencode_terminal_restart", { sessionId });
}

export function resizeTerminal(invoke, sessionId, cols, rows) {
  return invokeCommand(invoke, "opencode_terminal_resize", {
    sessionId,
    cols,
    rows,
  });
}

export function detachTerminal(invoke, sessionId) {
  return invokeCommand(invoke, "opencode_terminal_detach", { sessionId });
}

export function cleanupTerminal(invoke, sessionId) {
  return invokeCommand(invoke, "opencode_terminal_cleanup", { sessionId });
}

export function createQuickRequest(
  invoke,
  prompt,
  model,
  repositoryId = null,
  directory = null,
  startingPrompt = undefined,
  summary = prompt.trim().split(/\s+/u).slice(0, 14).join(" "),
) {
  return invokeCommand(invoke, "quick_request_create", {
    prompt,
    summary,
    ...(startingPrompt === undefined ? {} : { startingPrompt }),
    model,
    repositoryId,
    ...(directory ? { directory } : {}),
  });
}

export function resolveQuickRequestDirectory(invoke, repositoryId = null) {
  return invokeCommand(invoke, "quick_request_resolve_directory", {
    repositoryId,
  });
}

export function startQuickRequestPrompt(invoke, requestId, model) {
  return invokeCommand(invoke, "quick_request_start_prompt", {
    requestId,
    model,
  });
}

// Keep the submit lifecycle in one testable place. In particular, preserve the
// prompt and existing UI state until the runtime has attached, shown the exact
// session, and accepted the initial prompt. Clear through the view only after
// prompt acceptance, before list refresh; startup failure retains recovery text.
export async function submitQuickRequestFlow({
  invoke,
  setPrompt,
  promptText,
  model,
  waitForTerminal,
  showSession,
  refreshRequests,
}) {
  await waitForTerminal();
  const record = await createQuickRequest(invoke, promptText, model);
  const sessionId = record.session?.openCodeSessionId;
  if (!sessionId)
    throw new Error("Quick Request creation returned no session ID.");
  await showSession(sessionId);
  await startQuickRequestPrompt(invoke, record.task.id, model);
  setPrompt("");
  await refreshRequests();
  return record;
}

export async function submitResolvedQuickRequestFlow({
  invoke,
  originalPrompt,
  startingPrompt = originalPrompt,
  summary,
  model,
  repositoryId,
  directory,
  waitForTerminal,
  onCreated,
  showSession,
}) {
  if (!originalPrompt?.trim())
    throw new Error("Enter an original prompt first.");
  await waitForTerminal();
  const record = await createQuickRequest(
    invoke,
    originalPrompt,
    model,
    repositoryId,
    directory,
    startingPrompt === originalPrompt ? undefined : startingPrompt,
    summary,
  );
  onCreated(record);
  const sessionId = record.session?.openCodeSessionId;
  if (!sessionId)
    throw new Error("Quick Request creation returned no session ID.");
  await showSession(sessionId, {
    deferEvidence: true,
    deferReveal: true,
    requireExactSession: true,
  });
  await startQuickRequestPrompt(invoke, record.task.id, model);
  return record;
}

export function retryQuickRequestPrompt(invoke, requestId, model) {
  return invokeCommand(invoke, "quick_request_retry_prompt", {
    requestId,
    model,
  });
}

export async function retryResolvedQuickRequestFlow({
  invoke,
  record,
  model,
  showSession,
}) {
  const sessionId = record?.session?.openCodeSessionId;
  const requestId = record?.task?.id;
  if (!sessionId || !requestId)
    throw new Error("The saved Quick Request session is unavailable.");
  await showSession(sessionId, {
    deferEvidence: true,
    deferReveal: true,
    requireExactSession: true,
  });
  const result = await retryQuickRequestPrompt(invoke, requestId, model);
  if (typeof result?.promptSent !== "boolean")
    throw new Error("Quick Request recovery returned an invalid result.");
  return result;
}

export function sessionTabAttributes(sessionId, selected) {
  return {
    id: `session-tab-${sessionId}`,
    role: "tab",
    "aria-controls": `terminal-${sessionId}`,
    "aria-selected": String(selected),
    tabindex: selected ? "0" : "-1",
  };
}

export function terminalAccessibilityAttributes(sessionId) {
  return {
    role: "tabpanel",
    "aria-labelledby": `session-tab-${sessionId}`,
    "aria-label": `OpenCode terminal for session ${sessionId}`,
    "aria-describedby": "session-status",
    tabindex: "0",
  };
}

export function controlErrorAttributes(errorId) {
  return errorId ? { "aria-describedby": errorId, "aria-invalid": "true" } : {};
}

export function listAvailableModels(invoke) {
  return invokeCommand(invoke, "opencode_models");
}

export function getDefaultModel(invoke) {
  return invokeCommand(invoke, "opencode_model_default");
}

export function setDefaultModel(invoke, model) {
  return invokeCommand(invoke, "opencode_model_default_set", {
    request: model,
  });
}

// This is the production model-loader seam used by the selector.  Keeping the
// fetch, empty-catalog policy, and error transition together prevents a
// healthy-looking selector from being left enabled after a CLI/API failure.
export async function loadModelSelector(invoke, { onModels, onError }) {
  try {
    const models = await listAvailableModels(invoke);
    if (!models.length)
      throw new Error("No enabled OpenCode models are available.");
    onModels(models);
    return models;
  } catch (error) {
    onError(error);
    throw error;
  }
}

export function followUpQuickRequest(invoke, requestId, data) {
  return invokeCommand(invoke, "quick_request_follow_up", { requestId, data });
}

export function restoreQuickRequest(invoke, requestId) {
  return invokeCommand(invoke, "quick_request_restore", { requestId });
}

export function listQuickRequests(invoke, history = false) {
  return invokeCommand(invoke, "quick_request_list", { request: { history } });
}

export function dismissQuickRequest(invoke, requestId) {
  return invokeCommand(invoke, "quick_request_dismiss", { requestId });
}

export function setQuickRequestPinned(invoke, requestId, pinned) {
  return invokeCommand(invoke, "quick_request_set_pinned", {
    requestId,
    pinned,
  });
}

export function deleteQuickRequest(invoke, requestId) {
  return invokeCommand(invoke, "quick_request_delete", { requestId });
}

export function expireQuickRequest(invoke, requestId) {
  return invokeCommand(invoke, "quick_request_expire", { requestId });
}

export function loadWorkspaceNavigation(invoke) {
  return invokeCommand(invoke, "workspace_navigation");
}

export function startNewWorkProposal(invoke, model) {
  return invokeCommand(invoke, "new_work_proposal_start", { model });
}

export function runNewWorkProposal(
  invoke,
  sessionId,
  originalPrompt,
  explicitDirectory = undefined,
) {
  const payload = { sessionId, originalPrompt, workType: "quick_request" };
  if (explicitDirectory !== undefined)
    payload.explicitDirectory = explicitDirectory;
  return invokeCommand(invoke, "new_work_proposal_run", payload);
}

export function closeNewWorkProposal(invoke, sessionId) {
  return invokeCommand(invoke, "new_work_proposal_close", { sessionId });
}

export function workspaceTasks(navigation, workspaceId) {
  return (navigation?.tasks || []).filter(
    (task) => task.workspaceId === workspaceId,
  );
}

export function trackedSessionForOwner(
  navigation,
  ownerType,
  ownerId,
  preferredId,
  openSessionIds = [],
) {
  const tracked = (navigation?.sessions || []).filter(
    (session) =>
      session.owner?.owner_type === ownerType &&
      session.owner?.owner_id === ownerId,
  );
  return (
    tracked.find((session) => session.openCodeSessionId === preferredId) ||
    [...tracked]
      .reverse()
      .find((session) => openSessionIds.includes(session.openCodeSessionId)) ||
    tracked.at(-1) ||
    null
  );
}

export function workspaceNavigationModel(navigation) {
  return (navigation?.workspaces || [])
    .filter((workspace) => workspace.kind === "regular")
    .map((workspace) => ({
      workspace,
      tasks: workspaceTasks(navigation, workspace.id),
    }));
}

export function selectCreatedWorkspace(navigation, createdWorkspace) {
  return (
    navigation?.workspaces?.find(
      (workspace) => workspace.id === createdWorkspace?.id,
    ) || createdWorkspace
  );
}

// Navigation keeps completed tasks in the same Workspace -> Task hierarchy;
// callers can use this lookup for selection without treating history as text.
export function selectWorkspaceTask(navigation, taskId) {
  const task = navigation?.tasks?.find((entry) => entry.id === taskId);
  if (!task) return null;
  const workspace = navigation.workspaces?.find(
    (entry) => entry.id === task.workspaceId,
  );
  return workspace ? { task, workspace } : null;
}

export function createWorkspace(
  invoke,
  name,
  description = null,
  repositoryId = null,
  repositoryUrl = null,
) {
  const request = { name, description, repositoryId };
  if (repositoryUrl !== null) request.repositoryUrl = repositoryUrl;
  return invokeCommand(invoke, "workspace_create", request);
}

export function renameWorkspace(invoke, workspaceId, name) {
  return invokeCommand(invoke, "workspace_rename", { workspaceId, name });
}

export function completeWorkspace(invoke, workspaceId) {
  return invokeCommand(invoke, "workspace_complete", { workspaceId });
}

export function reactivateWorkspace(invoke, workspaceId) {
  return invokeCommand(invoke, "workspace_reactivate", { workspaceId });
}

export function deleteWorkspace(invoke, workspaceId) {
  return invokeCommand(invoke, "workspace_delete", { workspaceId });
}

export function promoteQuickRequest(
  invoke,
  requestId,
  targetWorkspaceId = null,
  newWorkspaceName = null,
  targetSlug = null,
) {
  return invokeCommand(invoke, "quick_request_promote", {
    requestId,
    targetWorkspaceId,
    newWorkspaceName,
    targetSlug,
  });
}

export function createWorkspaceTask(
  invoke,
  workspaceId,
  model,
  name,
  description = undefined,
  repositoryIds = undefined,
) {
  const payload = { workspaceId, model, name };
  if (description !== undefined) payload.description = description;
  if (repositoryIds !== undefined) payload.repositoryIds = repositoryIds;
  return invokeCommand(invoke, "task_create", payload);
}

export function completeTask(invoke, taskId) {
  return invokeCommand(invoke, "task_complete", { taskId });
}

export function listTaskCleanupJobs(invoke, taskId) {
  return invokeCommand(invoke, "task_cleanup_jobs", { taskId });
}

export function retryTaskCleanup(invoke, taskId) {
  return invokeCommand(invoke, "task_cleanup_retry", { taskId });
}

export function submitNewWorkStartingPrompt(invoke, action, prompt) {
  if (!prompt?.trim()) throw new Error("Enter a starting prompt first.");
  if (action?.type === "workspace") {
    return sendInitialPrompt(invoke, action.sessionId, prompt, action.model);
  }
  if (action?.type === "quick_request") {
    return startQuickRequestPrompt(invoke, action.id, action.model);
  }
  throw new Error("The pending starting prompt has no valid owner.");
}

export function getTaskSetupStatus(invoke, taskId) {
  return invokeCommand(invoke, "task_setup_status", { taskId });
}

export function formatTaskSetupStatus(status) {
  const setupStatus = status?.task?.setupStatus || "unknown";
  const items = (status?.repositories || []).map((item) => {
    const parts = [item.repositoryId, item.setupStatus];
    if (item.branch) parts.push(`branch ${item.branch}`);
    if (item.worktreePath) parts.push(item.worktreePath);
    if (item.errorDetail) parts.push(item.errorDetail);
    return parts.join(" · ");
  });
  return [`Setup ${setupStatus}.`, ...items].join(" ");
}

export function taskSetupStatusNotice(status) {
  if (status?.task?.setupStatus === "ready") return null;
  return formatTaskSetupStatus(status);
}

export function cancelTaskSetup(invoke, taskId) {
  return invokeCommand(invoke, "task_setup_cancel", { taskId });
}

export function resumeTaskSetup(invoke, taskId, operationId, sessionId) {
  return invokeCommand(invoke, "task_setup_resume", {
    taskId,
    operationId,
    sessionId,
  });
}

export function retryTaskSetup(invoke, taskId, model) {
  return invokeCommand(invoke, "task_setup_retry", { taskId, model });
}

export function listTaskRegistrationResults(invoke, taskId) {
  return invokeCommand(invoke, "task_registration_results", { taskId });
}

export function scanRepositories(invoke, paths, purposeProposals = null) {
  return invokeCommand(invoke, "repository_scan", { paths, purposeProposals });
}

export async function addRepositoryDirectories(
  invoke,
  openDirectoryPicker,
  onScanStart = () => {},
) {
  const selected = await openDirectoryPicker({
    directory: true,
    multiple: true,
    title: "Add repository directories",
  });
  if (!selected) return null;
  const paths = Array.isArray(selected) ? selected : [selected];
  if (paths.length === 0) return null;
  onScanStart(paths);
  return scanRepositories(invoke, paths);
}

export function listRepositoryCatalog(invoke) {
  return invokeCommand(invoke, "repository_catalog");
}

export function loadRepositoryDirectoryPage(invoke) {
  return invokeCommand(invoke, "repository_directory_page");
}

export function loadRepositoryLibraryRoot(invoke) {
  return invokeCommand(invoke, "repository_library_get");
}

export function saveRepositoryLibraryRoot(invoke, path) {
  return invokeCommand(invoke, "repository_library_set", { path });
}

export function setRepositoryEnabled(invoke, repositoryId, enabled) {
  return invokeCommand(invoke, "repository_enabled_set", {
    repositoryId,
    enabled,
  });
}

export function softDeleteRepositories(invoke, repositoryIds) {
  return invokeCommand(invoke, "repository_soft_delete_many", {
    repositoryIds,
  });
}

export function formatWorkspaceError(action, error) {
  let detail = String(error);
  if (error && typeof error === "object" && !(error instanceof Error)) {
    if (typeof error.message === "string" && error.message.length > 0) {
      detail = error.message;
    } else {
      try {
        detail = JSON.stringify(error) || detail;
      } catch {
        // Keep the fallback string for non-serializable bridge errors.
      }
    }
  }
  return `${action} failed: ${detail}`;
}

export function createWorkspaceSession(invoke, workspaceId, prompt, model) {
  return invokeCommand(invoke, "workspace_session_create", {
    workspaceId,
    prompt,
    model,
  });
}

export function proposeWorkspaceTicket(
  invoke,
  workspaceId,
  idea,
  startWork = false,
) {
  return invokeCommand(invoke, "workspace_ticket_proposal", {
    workspaceId,
    idea,
    startWork,
  });
}

export function createWorkspaceTicket(invoke, workspaceId, title, body) {
  return invokeCommand(invoke, "workspace_ticket_create", {
    workspaceId,
    title,
    body,
  });
}

export function listWorkspaceTickets(invoke, workspaceId, archived = false) {
  return invokeCommand(invoke, "workspace_tickets_list", {
    workspaceId,
    archived,
  });
}

export function cancelWorkspaceTicket(
  invoke,
  workspaceId,
  filename,
  archived = false,
) {
  return invokeCommand(invoke, "workspace_ticket_cancel", {
    workspaceId,
    filename,
    archived,
  });
}

export function uncancelWorkspaceTicket(
  invoke,
  workspaceId,
  filename,
  archived = true,
) {
  return invokeCommand(invoke, "workspace_ticket_uncancel", {
    workspaceId,
    filename,
    archived,
  });
}

export function archiveWorkspaceTicketsForRemoval(invoke, workspaceId) {
  return invokeCommand(invoke, "workspace_tickets_archive_for_removal", {
    workspaceId,
  });
}

export function previewWorkspaceTicketsForRemoval(invoke, workspaceId) {
  return invokeCommand(invoke, "workspace_tickets_removal_preview", {
    workspaceId,
  });
}

export function listWorkspaceTicketLabels(invoke) {
  return invokeCommand(invoke, "workspace_ticket_labels");
}

export function setWorkspaceTicketLabel(invoke, workspaceId, filename, label) {
  return invokeCommand(invoke, "workspace_ticket_label_set", {
    workspaceId,
    filename,
    label,
  });
}

export function workOnWorkspaceTicket(
  invoke,
  workspaceId,
  filename,
  acknowledgeUnavailableWorktree = false,
  startWork = false,
) {
  return invokeCommand(invoke, "workspace_ticket_work", {
    workspaceId,
    filename,
    acknowledgeUnavailableWorktree,
    startWork,
  });
}

export function createWorkspaceTicketSession(invoke, workspaceId, filename) {
  return invokeCommand(invoke, "workspace_ticket_session_create", {
    workspaceId,
    filename,
  });
}

export function closeWorkspaceTicketSession(
  invoke,
  workspaceId,
  filename,
  sessionId,
) {
  return invokeCommand(invoke, "workspace_ticket_session_close", {
    workspaceId,
    filename,
    sessionId,
  });
}
