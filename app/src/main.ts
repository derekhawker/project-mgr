import "@xterm/xterm/css/xterm.css";
import { invokeCommand } from "./services/commandContract.ts";
import { withSelectedTicketContext } from "./services/workspaceTicketCommandContext.ts";
import { withProposalProgress as runWithProposalProgress } from "./services/proposalProgress.ts";
import { createSingleTicket, createTicketBatch, proposeSingleTicket, proposeTicketBatch, proposeTicketFromSession } from "./services/workspaceTicketBatch.ts";
import { listen as tauriListen } from "@tauri-apps/api/event";
import { open as tauriOpenDirectoryPicker } from "@tauri-apps/plugin-dialog";
import {
  loadApplicationShell,
  loadWorkspaceNavigation,
  listWorkspaceTickets,
  cancelWorkspaceTicket,
  uncancelWorkspaceTicket,
  archiveWorkspaceTicketsForRemoval,
  previewWorkspaceTicketsForRemoval,
  deleteWorkspace,
  renameWorkspace,
  listWorkspaceTicketLabels,
  setWorkspaceTicketLabel,
  workOnWorkspaceTicket,
  setDefaultModel,
  createWorkspaceTicketSession,
  submitNewWorkStartingPrompt,
  formatWorkspaceError,
} from "./services/shell.ts";
import "./styles.css";
import { cleanupErrorText } from "./lib/errorEvents.ts";
import {
  createQuickRequestFormView,
  createQuickRequestSubmitHandler,
} from "./views/quick-requests/quickRequestForm.ts";
import { createQuickRequestSelection } from "./views/quick-requests/quickRequestSelection.ts";
import { createWorkspaceNavigationController } from "./views/workspace/navigation/workspaceNavigationController.ts";
import { createPendingStartingPromptController } from "./views/workspace/sessions/pendingStartingPromptController.ts";
import {
  initializeModelSelector,
  modelSelectorChoices,
} from "./lib/modelSelector.ts";
import {
  loadChangeReview,
  loadChangeReviewRules,
  discoverChangeReviewRules,
  acceptChangeReviewRules,
  setChangeReviewPathOverride,
  loadFullDiff,
  setChangeReviewFileViewed,
} from "./views/workspace/change-review/changeReviewUi.ts";
import {
  loadPresentationPreferences,
  saveFileNavigatorWidth,
  saveChangeReviewMode,
} from "./services/presentationPreferences.ts";
import { createChangeReviewController } from "./views/workspace/change-review/changeReviewController.ts";
import {
  createRepositoryToolsActionForwarders,
  createRepositoryToolsController,
  isRepositoryToolsMenuOpen,
} from "./views/workspace/repository-tools/repositoryToolsController.ts";
import { createDocsController } from "./views/workspace/docs/docsController.ts";
import { createDocsView } from "./views/workspace/docs/docsView.ts";
import {
  listRepositoryTools,
  launchWorkspaceOsHandoff,
} from "./services/repoToolsUi.ts";
import { handleEnterToSubmit } from "./lib/formKeyboard.ts";
import { createSignal } from "solid-js";
import { render } from "solid-js/web";
import { attachReplacementBeforeClosingPrevious } from "./views/workspace/sessions/ticketSessionScope.ts";
import { createApplicationLifetime } from "./application/applicationLifetime.ts";
import { createWorkspaceTicketCache } from "./views/workspace/tickets/workspaceTicketCache.ts";
import { recordUiDiagnostic } from "./lib/uiDiagnostics.ts";
import { ChangeReviewPanel } from "./views/workspace/change-review/ChangeReviewPanel.tsx";
import { DocsPane } from "./views/workspace/docs/DocsPane.tsx";
import { RepositoryToolsMenu } from "./views/workspace/repository-tools/RepositoryToolsMenu.tsx";
import { WorkspaceOwnerPanel } from "./views/workspace/sessions/WorkspaceOwnerPanel.tsx";
import { TerminalSurface } from "./views/workspace/sessions/TerminalSurface.tsx";
import { ApplicationShellStatus } from "./application/ApplicationShellStatus.tsx";
import { createApplicationShellView } from "./application/applicationShellView.ts";
import { AppNotice } from "./application/AppNotice.tsx";
import { WorkspaceShell } from "./views/workspace/WorkspaceShell.tsx";
import { NoSelection } from "./application/NoSelection.tsx";
import { isBrowserFixture } from "./lib/runtimeMode.ts";
import { ApplicationRoot } from "./application/ApplicationRoot.tsx";
import { createNewWork } from "./features/new-work/createNewWork.ts";
import { createDirectories } from "./views/directories/createDirectories.ts";
import { createQuickRequests } from "./views/quick-requests/createQuickRequests.ts";
import { createWorkspaceSessions } from "./views/workspace/sessions/createWorkspaceSessions.ts";
import { createPortsController } from "./views/ports/portsController.ts";
import { PortsPage } from "./views/ports/PortsPage.tsx";
import { PortsNavigationButton } from "./views/ports/PortsNavigationButton.tsx";
import { createPullRequestsController } from "./views/pull-requests/pullRequestsController.ts";
import { PullRequestsDestination, PullRequestsNavigationButton } from "./views/pull-requests/PullRequestsDestination.tsx";
import { createApplicationRouter } from "./application/applicationRouter.ts";
import { canEditWorkspaceName } from "./views/workspace/workspaceNameEligibility.ts";
import { createPullRequestToolsController } from "./views/pull-requests/pullRequestToolsController.ts";
import { PullRequestTerminalSurface } from "./views/pull-requests/PullRequestTerminalSurface.tsx";

const browserFixture = isBrowserFixture(
  import.meta.env.DEV,
  Boolean(window.__TAURI_INTERNALS__),
);
const listen = browserFixture
  ? async (name, callback) => {
      const handler = (event) => callback({ payload: event.detail });
      window.addEventListener(name, handler);
      return () => window.removeEventListener(name, handler);
    }
  : tauriListen;
const openDirectoryPicker = browserFixture
  ? async () => {
      throw new Error("Browser fixture does not access local directories.");
    }
  : tauriOpenDirectoryPicker;

async function withProposalProgress(run, onProgress, signal) {
  return runWithProposalProgress(listen, run, onProgress, signal);
}

// Application lifetime and cross-screen composition. Feature-local state and
// actions live in views/; no feature mounts its own Solid root.
const appLifetime = createApplicationLifetime({
  render,
  listen,
  windowTarget: window,
  onError: (error) => {
    console.error(error);
    setAppNotice(
      `Application event subscription/cleanup failed: ${String(error)}`,
    );
  },
});
if (import.meta.hot) import.meta.hot.dispose(() => appLifetime.dispose());
const rightPaneRouter = createApplicationRouter("no-selection");
const [quickRequestTerminalPage, setQuickRequestTerminalPageState] =
  createSignal(false);
function setQuickRequestTerminalPage(value) {
  setQuickRequestTerminalPageState(value);
  if (value) {
    rightPaneRouter.navigate("quick-request", {
      workspaceId: selectedWorkspace?.id ?? null,
      requestId: selectedQuickRequest()?.id ?? null,
    });
  }
}
// Command-boundary client.  Raw Tauri invoke is intentionally not available
// in this module or any other production presentation module.
const invoke = (name, payload) => {
  // Pending UI continuations must not issue cleanup/start commands after unload
  // or HMR. Already-running Rust work remains owned by Rust, not this page.
  if (appLifetime.disposed)
    return Promise.reject(
      new Error("Application presentation has been disposed."),
    );
  payload = withSelectedTicketContext(
    name,
    payload,
    ticketWorkbenchActive() ? selectedTicketFilename() : undefined,
  );
  return payload === undefined
    ? invokeCommand(name)
    : invokeCommand(name, payload);
};
let quickRequestSubmitHandler;
function handleQuickRequestSubmit(event) {
  return quickRequestSubmitHandler?.(event);
}

// Workspace presentation and the retained Quick Request form adapter.
const [ownerTitle, setOwnerTitle] = createSignal("");
const [ownerStatus, setOwnerStatus] = createSignal("");
const [sessionStatusMessage, setSessionStatusMessage] = createSignal("");
const [pendingPromptVisible, setPendingPromptVisible] = createSignal(false);
const [pendingPromptDisabled, setPendingPromptDisabled] = createSignal(false);
const [pendingPromptText, setPendingPromptText] = createSignal("");
const [pendingPromptLabel, setPendingPromptLabel] = createSignal(
  "Start workspace session",
);
const pendingStartingPromptController = createPendingStartingPromptController({
  getPendingAction: () => pendingPromptAction,
  getPromptText: pendingPromptText,
  invoke,
  showSession: (...args) => showSession(...args),
  submitStartingPrompt: submitNewWorkStartingPrompt,
  setOwnerStatus,
  formatError: formatWorkspaceError,
  getOwnerSetupNotice: () => ownerSetupNotice,
  clearPendingAction: () => {
    pendingPromptAction = null;
  },
  setPromptVisible: setPendingPromptVisible,
  setPromptText: setPendingPromptText,
  setDisabled: setPendingPromptDisabled,
});
const [quickModelOptions, setQuickModelOptions] = createSignal([]);
const [quickSelectedModel, setQuickSelectedModel] = createSignal("");
const [quickModelDisabled, setQuickModelDisabled] = createSignal(true);
const [quickModelBusy, setQuickModelBusy] = createSignal(true);
const [quickModelError, setQuickModelError] = createSignal("");
const [ticketModelSelected, setTicketModelSelected] = createSignal("");
const [ticketModelBusy, setTicketModelBusy] = createSignal(true);
const [ticketModelError, setTicketModelError] = createSignal("");
const [quickRequestError, setQuickRequestError] = createSignal("");
const quickRequestFormView = createQuickRequestFormView();
const [terminalRuntimeStartupFailed, setTerminalRuntimeStartupFailed] =
  createSignal(false);
const [proposalMode, setProposalMode] = createSignal(false);
const workspaceOwnerView = () =>
  WorkspaceOwnerPanel({
    status: ownerStatus,
    pendingPromptVisible,
    pendingPromptDisabled,
    pendingPromptText,
    pendingPromptLabel,
    terminalRuntimeStartupFailed,
    modelOptions: quickModelOptions,
    selectedModel: quickSelectedModel,
    modelDisabled: quickModelDisabled,
    modelBusy: quickModelBusy,
    modelError: quickModelError,
    quickRequestError,
    quickPrompt: quickRequestFormView.getPrompt,
    onQuickPromptInput: quickRequestFormView.setPrompt,
    quickRequestBusy: quickRequestFormView.isBusy,
    onModelChange: (value) => setQuickSelectedModel(value),
    onEnterToSubmit: handleEnterToSubmit,
    proposalMode,
    onSubmitStartingPrompt: () => submitPendingStartingPrompt(),
    onPendingPromptTextInput: setPendingPromptText,
    onQuickRequestSubmit: handleQuickRequestSubmit,
  });
const terminalSurface = (visible) =>
  TerminalSurface({
    sessionStatus: sessionStatusMessage,
    pendingInputs: sessions.pendingInputs,
    setTerminalViews: sessions.setTerminalViews,
    visible,
  });

const shellView = createApplicationShellView();
const setCommandResultMessage = shellView.setResult;
const applicationStatus = () =>
  ApplicationShellStatus({ state: shellView.state });
const [appNoticeMessage, setAppNoticeMessage] = createSignal("");
const appNotice = () =>
  AppNotice({
    message: appNoticeMessage,
    onDismiss: () => setAppNoticeMessage(""),
  });
const [directoriesVisible, setDirectoriesVisibleState] = createSignal(false);
const [portsVisible, setPortsVisibleState] = createSignal(false);
function setDirectoriesVisible(value) {
  setDirectoriesVisibleState(value);
  if (value)
    rightPaneRouter.navigate("directories", {
      workspaceId: selectedWorkspace?.id ?? null,
    });
}
function setPortsVisible(value) {
  setPortsVisibleState(value);
  if (value) rightPaneRouter.navigate("ports");
}

function setAppNotice(message) {
  setAppNoticeMessage(message);
}

// Shared selection and navigation context. These are presentation snapshots;
// Rust owns the authoritative records, lifecycle and session associations.
let selectedWorkspace = null;
let repositoryCatalog;
const quickRequestSelection = createQuickRequestSelection();
const { selectedQuickRequest, setSelectedQuickRequest } = quickRequestSelection;
let navigationData = {
  workspaces: [],
  tasks: [],
  sessions: [],
  workspaceRepositories: [],
  workspaceSessionContexts: [],
};
const [ticketViewerVisible, setTicketViewerVisibleState] = createSignal(false);
function setTicketViewerVisible(value) {
  setTicketViewerVisibleState(value);
  if (value) {
    rightPaneRouter.navigate("workspace-tickets", {
      workspaceId: selectedWorkspace?.id ?? null,
      filename: selectedTicketFilename(),
    });
  }
}
const [ticketItems, setTicketItems] = createSignal([]);
const [ticketLoading, setTicketLoading] = createSignal(false);
const [ticketRefreshing, setTicketRefreshing] = createSignal(false);
const [ticketWorking, setTicketWorking] = createSignal(false);
const [ticketWorkWarning, setTicketWorkWarning] = createSignal(null);
const [ticketError, setTicketError] = createSignal("");
const [selectedTicketFilename, setSelectedTicketFilename] = createSignal(null);
const [ticketSessionScope, setTicketSessionScope] = createSignal(null);
const [ticketArchived, setTicketArchived] = createSignal(false);
const [ticketWorkbenchActive, setTicketWorkbenchActive] = createSignal(false);
const [workspaceTicketView, setWorkspaceTicketView] = createSignal("tickets");
const workspaceTicketCache = createWorkspaceTicketCache(
  async (workspaceId, archived) => {
    recordUiDiagnostic("WorkspaceTicketList", "load-start");
    try {
      const tickets = await listWorkspaceTickets(invoke, workspaceId, archived);
      recordUiDiagnostic("WorkspaceTicketList", "load-success");
      return tickets;
    } catch (error) {
      recordUiDiagnostic("WorkspaceTicketList", "load-error");
      throw error;
    }
  },
  (workspaceId, archived, tickets) => {
    if (
      selectedWorkspace?.id === workspaceId &&
      ticketArchived() === archived
    ) {
      setTicketItems(tickets);
      setTicketLoading(false);
      setTicketError("");
    }
  },
);
function showCachedTicketList(archived = ticketArchived()) {
  const workspaceId = selectedWorkspace?.id;
  if (!workspaceId) return;
  setTicketRefreshing(false);
  const tickets = workspaceTicketCache.get(workspaceId, archived);
  setTicketError("");
  if (tickets) {
    setTicketItems(tickets);
    setTicketLoading(false);
  } else {
    setTicketItems([]);
    setTicketLoading(true);
  }
}
async function preloadWorkspaceTicketLists(workspaces) {
  const results = await workspaceTicketCache.preload(workspaces);
  showCachedTicketList(ticketArchived());
  const failed = results.find(
    (result) =>
      result.error &&
      result.workspaceId === selectedWorkspace?.id &&
      result.archived === ticketArchived(),
  );
  if (failed) {
    setTicketLoading(false);
    setTicketError(
      formatWorkspaceError("Load Workspace tickets", failed.error),
    );
  }
}
async function refreshTicketList(archived = ticketArchived()) {
  const workspaceId = selectedWorkspace?.id;
  if (!workspaceId) return;
  const hasCachedList = Boolean(
    workspaceTicketCache.get(workspaceId, archived),
  );
  if (hasCachedList || !ticketLoading()) setTicketRefreshing(true);
  else setTicketLoading(true);
  setTicketError("");
  try {
    await workspaceTicketCache.load(workspaceId, archived, { force: true });
  } catch (error) {
    if (
      selectedWorkspace?.id === workspaceId &&
      ticketArchived() === archived
    ) {
      setTicketError(formatWorkspaceError("Load Workspace tickets", error));
      setTicketLoading(false);
    }
  } finally {
    if (selectedWorkspace?.id === workspaceId && ticketArchived() === archived)
      setTicketRefreshing(false);
  }
}
async function workWorkspaceTicket(
  workspaceId,
  filename,
  acknowledgeUnavailableWorktree = false,
  startWork = false,
) {
  if (ticketWorking() || !workspaceId) return;
  const workspace = navigationData.workspaces.find(
    (item) =>
      item.id === workspaceId &&
      item.kind === "regular" &&
      item.status === "active",
  );
  if (!workspace) return;
  if (selectedWorkspace?.id !== workspaceId)
    selectWorkspace(workspace, navigationData);
  setSelectedTicketFilename(filename);
  setTicketViewerVisible(false);
  setDirectoriesVisible(false);
  setPortsVisible(false);
  setFullRequestVisible(false);
  setQuickRequestTerminalPage(false);
  setWorkspaceShellVisible(true);
  const route = rightPaneRouter.navigate("workspace-owner", {
    workspaceId,
    filename,
  });
  const isCurrent = () =>
    rightPaneRouter.isCurrent(route) &&
    selectedWorkspace?.id === workspaceId &&
    selectedTicketFilename() === filename;
  setTicketWorking(true);
  setTicketError("");
  try {
    recordUiDiagnostic("WorkspaceTicketWork", "command-start");
    const result = await workOnWorkspaceTicket(
      invoke,
      workspaceId,
      filename,
      acknowledgeUnavailableWorktree,
      startWork,
    );
    recordUiDiagnostic("WorkspaceTicketWork", "command-success");
    if (!isCurrent()) return;
    if (result.warning) {
      setTicketWorkbenchActive(false);
      setTicketViewerVisible(true);
      setWorkspaceShellVisible(false);
      setTicketWorkWarning({
        workspaceId,
        filename,
        message: result.warning.message,
      });
      return;
    }
    setTicketWorkWarning(null);
    rememberWorkspaceSession(result.session);
    setTicketSessionScope(filename);
    setTicketWorkbenchActive(true);
    setTicketViewerVisible(false);
    setWorkspaceShellVisible(true);
    void refreshDocsAvailability();
    await showSession(result.session.openCodeSessionId);
  } catch (error) {
    recordUiDiagnostic("WorkspaceTicketWork", "command-error");
    if (!isCurrent()) return;
    setTicketViewerVisible(true);
    setWorkspaceShellVisible(false);
    const detail = formatWorkspaceError("Work on ticket", error);
    setTicketError(
      startWork
        ? `Ticket created, but work could not be started. Use Work to reopen its session and continue. ${detail}`
        : detail,
    );
  } finally {
    setTicketWorking(false);
  }
}
async function changeTicketCancellation(filename, restore) {
  const workspaceId = selectedWorkspace?.id;
  const archived = ticketArchived();
  if (!workspaceId || ticketWorking()) return;
  setTicketWorking(true);
  setTicketError("");
  try {
    await (restore ? uncancelWorkspaceTicket : cancelWorkspaceTicket)(
      invoke,
      workspaceId,
      filename,
      archived,
    );
    workspaceTicketCache.invalidate();
    await refreshNavigation();
    if (selectedWorkspace?.id === workspaceId) {
      if (selectedTicketFilename() === filename)
        setSelectedTicketFilename(null);
      await refreshTicketList();
    }
  } catch (error) {
    if (selectedWorkspace?.id === workspaceId)
      setTicketError(
        formatWorkspaceError(
          restore ? "Uncancel ticket" : "Cancel ticket",
          error,
        ),
      );
  } finally {
    setTicketWorking(false);
  }
}
async function saveTicketDefaultModel(value) {
  if (!value || ticketModelBusy()) return;
  const model = JSON.parse(value);
  setTicketModelBusy(true);
  setTicketModelError("");
  try {
    const saved = await setDefaultModel(invoke, model);
    const selected = JSON.stringify({
      providerId: saved.providerId,
      id: saved.id,
    });
    setTicketModelSelected(selected);
    setQuickSelectedModel(selected);
    newWork.setModels(quickModelOptions(), selected);
  } catch (error) {
    setTicketModelError(`Could not save the default model: ${String(error)}`);
  } finally {
    setTicketModelBusy(false);
  }
}
async function startNewWorkspaceTicketSession() {
  const workspaceId = selectedWorkspace?.id;
  const filename = selectedTicketFilename();
  if (ticketWorking() || !workspaceId || !filename || ticketArchived()) return;
  setTicketWorking(true);
  const replacedSessionId = sessions.ticketSessionId();
  try {
    const session = await createWorkspaceTicketSession(
      invoke,
      workspaceId,
      filename,
    );
    await attachReplacementBeforeClosingPrevious(
      replacedSessionId,
      session.openCodeSessionId,
      async () => {
        if (
          selectedWorkspace?.id === workspaceId &&
          selectedTicketFilename() === filename
        ) {
          rememberWorkspaceSession(session);
          setTicketSessionScope(filename);
          setTicketWorkbenchActive(true);
          setTicketViewerVisible(false);
          setWorkspaceShellVisible(true);
          rightPaneRouter.navigate("workspace-owner", {
            workspaceId,
            filename,
          });
          void refreshDocsAvailability();
          await sessions.showSession(session.openCodeSessionId);
        }
      },
      (oldSessionId) => sessions.closeReplacedTicketSession(oldSessionId),
    );
  } catch (error) {
    setOwnerStatus(formatWorkspaceError("Create ticket session", error));
  } finally {
    setTicketWorking(false);
  }
}
async function handleTicketCreated({ ticket, workspaceId, startWork, startBlocked }) {
  if (startBlocked) {
    startWork = false;
    setAppNotice("Ticket saved, but work could not be started safely. Open the ticket to review it before starting work.");
  }
  const workspace = (navigationData.workspaces || []).find(
    (item) => item.id === workspaceId && item.kind === "regular",
  );
  if (!workspace) {
    setAppNotice(
      "Ticket created, but its Workspace is no longer available in navigation. Refresh Workspaces to reload it.",
    );
    return;
  }
  if (
    selectedWorkspace?.id !== workspaceId ||
    !ticketViewerVisible() ||
    ticketWorkbenchActive()
  )
    selectWorkspace(workspace, navigationData);
  setTicketArchived(false);
  workspaceTicketCache.invalidate();
  setTicketItems([]);
  setTicketLoading(true);
  setTicketError("");
  let loadError = "";
  try {
    await workspaceTicketCache.load(workspaceId, false);
  } catch (error) {
    loadError = formatWorkspaceError("Load Workspace tickets", error);
    setTicketError(loadError);
    setTicketLoading(false);
  }
  if (selectedWorkspace?.id !== workspaceId) {
    if (startWork)
      await workWorkspaceTicket(workspaceId, ticket.filename, false, true);
    return;
  }
  setSelectedTicketFilename(ticket.filename);
  if (!loadError) setTicketError("");
  if (startWork)
    await workWorkspaceTicket(workspaceId, ticket.filename, false, true);
}

function canRenameSelectedWorkspace() {
  return canEditWorkspaceName(
    selectedWorkspace,
    Boolean(selectedQuickRequest()),
    ownerTitle(),
  );
}

async function renameSelectedWorkspace(name) {
  const updated = await renameWorkspace(invoke, selectedWorkspace.id, name);
  selectedWorkspace = updated;
  setOwnerTitle(updated.name);
  await refreshNavigation();
}

const workspaceTicketViewerProps = {
  workspaceId: () => selectedWorkspace?.id ?? "",
  workspaceName: ownerTitle,
  canRenameWorkspace: canRenameSelectedWorkspace,
  onRenameWorkspace: renameSelectedWorkspace,
  tickets: ticketItems,
  selectedFilename: selectedTicketFilename,
  loading: ticketLoading,
  refreshing: ticketRefreshing,
  archived: ticketArchived,
  working: ticketWorking,
  error: ticketError,
  modelOptions: quickModelOptions,
  selectedModel: ticketModelSelected,
  modelBusy: ticketModelBusy,
  modelError: ticketModelError,
  onModelChange: (value) => {
    void saveTicketDefaultModel(value);
  },
  toolsMenu: () => repositoryTools("ticket-view-show-repo-tools"),
  onSelect: (filename) => {
    docsController.showTerminal();
    setSelectedTicketFilename(filename);
    rightPaneRouter.navigate("workspace-tickets", {
      workspaceId: selectedWorkspace?.id ?? null,
      filename,
    });
    setTicketSessionScope(filename);
    setTicketWorkbenchActive(false);
    sessions.hide();
    setWorkspaceShellVisible(false);
    syncOwnerSessions({ focus: false });
    syncChangeReviewAvailability();
    syncRepositoryToolsAvailability();
    if (filename && !ticketArchived()) void refreshDocsAvailability();
  },
  onArchiveChange: (archived) => {
    setTicketArchived(archived);
    showCachedTicketList(archived);
  },
  onRefresh: () => void refreshTicketList(),
  onWork: (filename) => workWorkspaceTicket(selectedWorkspace?.id, filename),
  onCancel: (filename) => void changeTicketCancellation(filename, false),
  onUncancel: (filename) => void changeTicketCancellation(filename, true),
  onLoadDeletionTickets: () => {
    const workspaceId = selectedWorkspace?.id;
    if (!workspaceId) throw new Error("Select a Workspace first.");
    return previewWorkspaceTicketsForRemoval(invoke, workspaceId);
  },
  onArchiveTicketsForDeletion: () => {
    const workspaceId = selectedWorkspace?.id;
    if (!workspaceId) throw new Error("Select a Workspace first.");
    return archiveWorkspaceTicketsForRemoval(invoke, workspaceId);
  },
  onDeleteWorkspace: () => {
    const workspaceId = selectedWorkspace?.id;
    if (!workspaceId) throw new Error("Select a Workspace first.");
    return deleteWorkspace(invoke, workspaceId);
  },
  onWorkspaceDeleted: async () => {
    workspaceTicketCache.invalidate();
    selectedWorkspace = null;
    clearActiveNavigationItems();
    setTicketViewerVisible(false);
    setWorkspaceShellVisible(false);
    setWorkspaceSelected(false);
    setNoSelectionVisible(true);
    await refreshNavigation();
  },
  onProposeTicket: async (
    idea,
    startWork,
    requestedWorkspaceId = selectedWorkspace?.id,
    onProgress = undefined,
    signal = undefined,
  ) => {
    const workspaceId = requestedWorkspaceId;
    if (!workspaceId) throw new Error("Select a Workspace first.");
    if (!ticketModelSelected())
      throw new Error(
        "Choose an enabled OpenCode model before creating a ticket.",
      );
    return withProposalProgress((requestId) => proposeSingleTicket(invoke, workspaceId, idea, startWork, requestId), onProgress, signal);
  },
  onCreateTicket: async (
    title,
    body,
    startWork,
    requestedWorkspaceId = selectedWorkspace?.id,
  ) => {
    const workspaceId = requestedWorkspaceId;
    if (!workspaceId) throw new Error("Select a Workspace first.");
    const result = await createSingleTicket(
      invoke,
      workspaceId,
      title,
      body,
    );
    workspaceTicketCache.invalidate();
    return { ...result, workspaceId, startWork };
  },
  onCreateTicketBatch: async (tickets, workspaceId, saved) => {
    const result = await createTicketBatch(invoke, workspaceId, tickets, saved);
    workspaceTicketCache.invalidate();
    return result;
  },
  onProposeTicketBatch: async (idea, workspaceId, onProgress, signal) => {
    if (!workspaceId) throw new Error("Select a Workspace first.");
    if (!ticketModelSelected()) throw new Error("Choose an enabled OpenCode model before creating tickets.");
    return withProposalProgress((requestId) => proposeTicketBatch(invoke, workspaceId, idea, true, false, requestId), onProgress, signal);
  },
  onTicketsCreated: async (tickets, workspaceId) => {
    if (!tickets.length) return;
    workspaceTicketCache.invalidate();
    const workspace = (navigationData.workspaces || []).find(
      (item) => item.id === workspaceId && item.kind === "regular",
    );
    if (!workspace) {
      setAppNotice("Tickets created, but their Workspace is no longer available in navigation.");
      return;
    }
    selectWorkspace(workspace, navigationData);
    try {
      await Promise.all([refreshNavigation(), workspaceTicketCache.load(workspaceId, false)]);
    } catch (error) {
      if (selectedWorkspace?.id === workspaceId)
        setTicketError(formatWorkspaceError("Load Workspace tickets", error));
    }
  },
  onTicketCreated: handleTicketCreated,
};
const [fullRequestVisible, setFullRequestVisibleState] = createSignal(false);
function setFullRequestVisible(value) {
  setFullRequestVisibleState(value);
  if (value) {
    rightPaneRouter.navigate("quick-request-history");
  }
}
const [workspaceNavigation, setWorkspaceNavigation] = createSignal({
  data: navigationData,
  selected: null,
});
const [navigationBusy, setNavigationBusy] = createSignal(true);
const workspaceNavigationProps = {
  data: () => workspaceNavigation().data,
  selected: () => workspaceNavigation().selected,
  busy: navigationBusy,
  ticketCreateDisabled: () => ticketModelBusy() || !ticketModelSelected(),
  onProposeTicket: workspaceTicketViewerProps.onProposeTicket,
  onProposeTicketFromSession: (sessionId, idea, startWork, onProgress, signal) =>
    withProposalProgress((requestId) => proposeTicketFromSession(invoke, sessionId, idea, startWork, requestId), onProgress, signal),
  onCreateTicket: workspaceTicketViewerProps.onCreateTicket,
  onCreateTicketBatch: workspaceTicketViewerProps.onCreateTicketBatch,
  onProposeTicketBatch: workspaceTicketViewerProps.onProposeTicketBatch,
  onTicketsCreated: workspaceTicketViewerProps.onTicketsCreated,
  onTicketCreated: handleTicketCreated,
  viewMode: workspaceTicketView,
  onViewChange: setWorkspaceTicketView,
  onSelect: (workspace) => selectWorkspace(workspace, navigationData),
  onSelectTicket: (workspace, ticket) =>
    selectWorkspaceTicket(workspace, ticket),
  onWork: (workspace, filename) => workWorkspaceTicket(workspace.id, filename),
  isTicketCurrent: (workspace, ticket) =>
    selectedWorkspace?.id === workspace.id &&
    selectedTicketFilename() === ticket.filename,
  onLoadLabels: () => listWorkspaceTicketLabels(invoke),
  onSetTicketLabel: async (workspace, filename, label) => {
    await setWorkspaceTicketLabel(invoke, workspace.id, filename, label);
    await refreshNavigation();
  },
};

function clearActiveNavigationItems() {
  setSelectedQuickRequest(null);
  setSelectedTicketFilename(null);
  setWorkspaceNavigation({ data: navigationData, selected: null });
}
// One page-scoped session presentation, shared by all work destinations.
const sessions = createWorkspaceSessions({
  invoke,
  appLifetime,
  getRuntime: () => terminalRuntime,
  getNavigationData: () => navigationData,
  getCatalog: () => repositoryCatalog,
  selectedOwnerKey,
  selectedQuickRequest,
  proposalSessionId: () => newWork.proposalSessionId(),
  getToolsOwner: repositoryToolsOwner,
  getSessionScope: ticketSessionScope,
  showOwnerTerminal: () => {
    setTicketViewerVisible(false);
    rightPaneRouter.navigate("workspace-owner", {
      workspaceId: selectedWorkspace?.id ?? null,
      filename: selectedTicketFilename(),
    });
    showOwnerTerminal();
  },
  setOwnerStatus,
  ownerStatus,
  setCommandResultMessage,
  setSessionStatus,
  notice: { get: appNoticeMessage, set: setAppNotice },
});
const {
  showSession,
  restoreTrackedOwnerSession,
  syncOwnerSessions,
  forgetProposalSession,
  forgetDeletedQuickRequestTerminal,
  refreshGlobalPendingInputs,
} = sessions;
let modelsReady = false;
let pendingPromptAction = null;
let ownerSetupNotice = "";
let ownerSetupBusy = false;
const [noSelectionVisible, setNoSelectionVisibleState] = createSignal(true);
function setNoSelectionVisible(value) {
  setNoSelectionVisibleState(value);
  if (value) rightPaneRouter.navigate("no-selection");
}
const [workspaceSelected, setWorkspaceSelected] = createSignal(false);
const noSelection = () =>
  NoSelection({ visible: noSelectionVisible, workspaceSelected });
const [workspaceShellVisible, setWorkspaceShellVisible] = createSignal(false);
// Workspace-only readers and tools use the same selected owner and terminal host.
const [changeReviewAvailable, setChangeReviewAvailable] = createSignal(false);
const [changeReviewSelected, setChangeReviewSelectedState] =
  createSignal(false);
function setChangeReviewSelected(value) {
  setChangeReviewSelectedState(value);
  if (value)
    rightPaneRouter.navigate("change-review", {
      workspaceId: selectedWorkspace?.id ?? null,
    });
}
const [changeReviewDisabled, setChangeReviewDisabled] = createSignal(false);
const docsView = createDocsView();
const {
  buttonDisabled: docsDisabled,
  buttonSelected: docsButtonSelected,
  setButtonSelected: setDocsButtonSelectedState,
} = docsView;
function setDocsButtonSelected(value) {
  setDocsButtonSelectedState(value);
  if (value)
    rightPaneRouter.navigate("docs", {
      workspaceId: selectedWorkspace?.id ?? null,
      filename: selectedTicketFilename(),
    });
}
const workspaceShell = () =>
  WorkspaceShell({
    visible: workspaceShellVisible,
    workspaceName: ownerTitle,
    ticketTitle: () =>
      ticketItems().find(
        (ticket) => ticket.filename === selectedTicketFilename(),
      )?.title,
    onWorkspaceClick: () => {
      docsController.showTerminal();
      setSelectedTicketFilename(null);
      setTicketSessionScope(null);
      setTicketWorkbenchActive(false);
      setWorkspaceShellVisible(false);
      setTicketViewerVisible(true);
      sessions.hide();
    },
    workspaceRepositoryCount: () =>
      (workspaceNavigation().data.workspaceRepositories || []).filter(
        (binding) =>
          binding.workspaceId === selectedWorkspace?.id &&
          binding.verificationStatus === "verified",
      ).length,
    changeReviewAvailable,
    changeReviewSelected,
    changeReviewDisabled,
    docsDisabled,
    docsButtonSelected,
    onOpenDocs: () => void docsController.open(),
    onOpenChangeReview: (event) => {
      setTicketViewerVisible(false);
      void handleChangeReviewClick(event);
    },
    selectedSessionId: sessions.selectedSessionId,
    sessionTabs: sessions.tabs,
    newSessionDisabled: ticketWorking,
    onNewSession: startNewWorkspaceTicketSession,
    repositoryTools,
  });
const [changeReviewVisible, setChangeReviewVisible] = createSignal(false);
const [changeReviewLoading, setChangeReviewLoading] = createSignal(false);
const [changeReviewRepositories, setChangeReviewRepositories] = createSignal(
  [],
);
const [workspaceChangeReviewRules, setWorkspaceChangeReviewRules] = createSignal(null);
const [changeReviewRulesReady, setChangeReviewRulesReady] = createSignal(false);
const [changeReviewRulesError, setChangeReviewRulesError] = createSignal("");
const [changeReviewError, setChangeReviewError] = createSignal("");
const [changeReviewMode, setChangeReviewMode] = createSignal("unified");
const [changeReviewVisibleLayers, setChangeReviewVisibleLayers] = createSignal(
  [],
);
const [changeReviewSummary, setChangeReviewSummary] = createSignal("");
const [navigatorWidth, setNavigatorWidth] = createSignal(285);
let navigatorWidthChanged = false;
let changeReviewModeChanged = false;
let preferenceSave = Promise.resolve();
void loadPresentationPreferences(invoke)
  .then((preferences) => {
    if (!navigatorWidthChanged)
      setNavigatorWidth(preferences.shared.fileNavigator.width);
    if (!changeReviewModeChanged)
      setChangeReviewMode(preferences.changeReview.mode);
  })
  .catch(() => setAppNotice("Could not load display preferences."));
function savePreference(operation, message) {
  preferenceSave = preferenceSave
    .catch(() => {})
    .then(operation)
    .catch(() => setAppNotice(message));
}
function resizeNavigator(width, commit) {
  navigatorWidthChanged = true;
  setNavigatorWidth(width);
  if (commit) {
    savePreference(
      () => saveFileNavigatorWidth(invoke, width),
      "Could not save file navigator width.",
    );
  }
}
function selectChangeReviewMode(mode) {
  changeReviewModeChanged = true;
  setChangeReviewMode(mode);
  savePreference(
    () => saveChangeReviewMode(invoke, mode),
    "Could not save diff layout.",
  );
}
function selectChangeReviewVisibleLayers(visibleLayers) {
  setChangeReviewVisibleLayers(visibleLayers);
}
const changeReview = () =>
  ChangeReviewPanel({
    repositories: changeReviewRepositories,
    visible: changeReviewVisible,
    loading: changeReviewLoading,
    error: changeReviewError,
    mode: changeReviewMode,
    visibleLayers: changeReviewVisibleLayers,
    summary: changeReviewSummary,
    workspaceRules: workspaceChangeReviewRules,
    rulesReady: changeReviewRulesReady,
    workspaceId: () => selectedWorkspace?.id,
    rulesError: changeReviewRulesError,
    onRediscover: () => {
      const workspaceId = selectedWorkspace?.id;
      if (!workspaceId) throw new Error("Select a Workspace first.");
      return discoverChangeReviewRules(invoke, workspaceId);
    },
    onAcceptRules: async (proposal, workspaceId) => {
      if (!workspaceId) throw new Error("Select a Workspace first.");
      const rules = {
        schemaVersion: proposal.schemaVersion,
        workspaceRules: proposal.workspaceRules,
        workspaceId,
      };
      await acceptChangeReviewRules(invoke, rules);
      if (selectedWorkspace?.id === workspaceId) {
        setWorkspaceChangeReviewRules(rules);
        setChangeReviewRulesError("");
      }
      const ticketFilename = selectedTicketFilename();
      if (ticketFilename) {
        try {
          const repositories = await loadChangeReview(
            invoke,
            "workspace",
            workspaceId,
            ticketFilename,
          );
          if (
            selectedWorkspace?.id === workspaceId &&
            selectedTicketFilename() === ticketFilename
          )
            setChangeReviewRepositories(repositories);
        } catch (error) {
          setChangeReviewRulesError(
            `Rules were saved, but the current review could not be refreshed: ${String(error)}`,
          );
        }
      }
    },
    onSetPathOverride: async (repositoryId, path, scope, categoryId) => {
      const ownerId = selectedWorkspace?.id;
      const ticketFilename = selectedTicketFilename();
      if (!ownerId || !ticketFilename)
        throw new Error("Select a ticket before changing category overrides.");
      await setChangeReviewPathOverride(invoke, {
        workspaceId: ownerId,
        repositoryId,
        path,
        scope,
        categoryId,
      });
      if (
        selectedWorkspace?.id !== ownerId ||
        selectedTicketFilename() !== ticketFilename
      )
        return;
      const repositories = await loadChangeReview(
        invoke,
        "workspace",
        ownerId,
        ticketFilename,
      );
      if (
        selectedWorkspace?.id === ownerId &&
        selectedTicketFilename() === ticketFilename
      )
        setChangeReviewRepositories(repositories);
    },
    navigatorWidth,
    onNavigatorResize: resizeNavigator,
    onMode: selectChangeReviewMode,
    onVisibleLayers: selectChangeReviewVisibleLayers,
    onFileViewed: async (repositoryId, path, viewed) => {
      const ownerId = selectedWorkspace?.id;
      const ticketFilename = selectedTicketFilename();
      if (!ownerId || !ticketFilename)
        throw new Error("Select a ticket before reviewing files.");
      const state = await setChangeReviewFileViewed(
        invoke,
        "workspace",
        ownerId,
        repositoryId,
        path,
        viewed,
        ticketFilename,
      );
      if (
        selectedWorkspace?.id !== ownerId ||
        selectedTicketFilename() !== ticketFilename
      )
        return;
      setChangeReviewRepositories((repositories) =>
        repositories.map((repository) =>
          repository.repositoryId !== repositoryId
            ? repository
            : {
                ...repository,
                files: repository.files.map((file) => ({
                  ...file,
                  viewed: state.viewedFiles.includes(file.path),
                })),
              },
        ),
      );
    },
    onFullDiff: async (repositoryId, path) => {
      const ownerId = selectedWorkspace?.id;
      if (!ownerId) throw new Error("No workspace selected.");
      const diff = await loadFullDiff(
        invoke,
        "workspace",
        ownerId,
        repositoryId,
        path,
      );
      if (selectedWorkspace?.id !== ownerId)
        throw new Error("Workspace changed while loading context.");
      return diff;
    },
  });
const docsPane = () =>
  DocsPane({
    ...docsView,
    ticketMetadata: () =>
      ticketItems().find(
        (ticket) => ticket.filename === selectedTicketFilename(),
      ),
    navigatorWidth,
    onNavigatorResize: resizeNavigator,
    onSelect: (file) => void docsController.select(file),
  });
const docsController = createDocsController({
  invoke,
  getOwner: () =>
    selectedWorkspace && selectedTicketFilename() && !ticketArchived()
      ? {
          type: "workspace",
          id: selectedWorkspace.id,
          ticketFilename: selectedTicketFilename(),
        }
      : null,
  view: docsView,
  onOpen: () => {
    rightPaneRouter.navigate("docs", {
      workspaceId: selectedWorkspace?.id ?? null,
      filename: selectedTicketFilename(),
    });
    setTicketViewerVisible(false);
    changeReviewController.cancelPendingReview();
    setChangeReviewVisible(false);
    setChangeReviewSelected(false);
  },
});
const [repositoryToolGroups, setRepositoryToolGroups] = createSignal([]);
const [repositoryToolLoadError, setRepositoryToolLoadError] = createSignal("");
const [repositoryToolsOpen, setRepositoryToolsOpen] = createSignal(false);
const [repositoryToolsTriggerId, setRepositoryToolsTriggerId] =
  createSignal(null);
const [repositoryToolsAvailable, setRepositoryToolsAvailable] =
  createSignal(false);
const [repositoryToolsDisabled, setRepositoryToolsDisabled] =
  createSignal(false);
const [repositoryToolActions, setRepositoryToolActions] = createSignal({
  onRun: () => {},
  onInstall: () => {},
  onHandoff: () => {},
});
const repositoryTools = (triggerId = "show-repo-tools") =>
  RepositoryToolsMenu({
    groups: repositoryToolGroups,
    error: repositoryToolLoadError,
    open: () =>
      isRepositoryToolsMenuOpen(
        repositoryToolsOpen(),
        repositoryToolsTriggerId(),
        triggerId,
      ),
    available: repositoryToolsAvailable,
    disabled: repositoryToolsDisabled,
    triggerId,
    contentId:
      triggerId === "show-repo-tools" ? "repo-tools-menu" : `${triggerId}-menu`,
    externalActionsOnly: triggerId === "ticket-view-show-repo-tools",
    onToggle: () => {
      setRepositoryToolsTriggerId(triggerId);
      void toggleRepositoryTools({
        includeProjectTools: triggerId !== "ticket-view-show-repo-tools",
      });
    },
    ...createRepositoryToolsActionForwarders(repositoryToolActions),
  });
const repositoryToolsController = createRepositoryToolsController({
  invoke,
  listRepositoryTools,
  getOwner: repositoryToolsOwner,
  isOpen: repositoryToolsOpen,
  setOpen: setRepositoryToolsOpen,
  setDisabled: setRepositoryToolsDisabled,
  setGroups: setRepositoryToolGroups,
  setError: setRepositoryToolLoadError,
  setActions: setRepositoryToolActions,
  openRepositoryToolTerminal: sessions.openRepositoryToolTerminal,
  openWorkspaceShellTerminal: sessions.openWorkspaceShellTerminal,
  launchWorkspaceOsHandoff,
  installStarted: sessions.installStarted,
  reportHandoffError: setAppNotice,
});
let selectedOwnerRepositoryCount = 0;

function setSessionStatus(message) {
  setSessionStatusMessage(message);
}

const changeReviewController = createChangeReviewController({
  invoke,
  loadChangeReview,
  loadChangeReviewRules,
  getSelectedWorkspace: () => selectedWorkspace,
  getSelectedTicketFilename: () => selectedTicketFilename(),
  getSelectedOwnerRepositoryCount: () =>
    selectedTicketFilename() && !ticketArchived()
      ? selectedOwnerRepositoryCount
      : 0,
  isTicketViewerVisible: ticketViewerVisible,
  getSelectedQuickRequest: selectedQuickRequest,
  getRepositoryToolsOwner: repositoryToolsOwner,
  syncRepositoryToolsAvailability,
  docsController,
  setChangeReviewAvailable,
  setChangeReviewSelected,
  setChangeReviewDisabled,
  setChangeReviewVisible,
  setChangeReviewSummary,
  setChangeReviewError,
  setChangeReviewRepositories,
  setWorkspaceChangeReviewRules,
  setChangeReviewRulesReady,
  setChangeReviewRulesError,
  setChangeReviewLoading,
  setDocsButtonSelected,
});
const {
  showOwnerTerminal,
  syncChangeReviewAvailability,
  refreshDocsAvailability,
  handleChangeReviewClick,
} = changeReviewController;

function repositoryToolsOwner() {
  if (!selectedWorkspace || selectedQuickRequest()?.quickRequest) return null;
  const filename = selectedTicketFilename();
  const ticketWorkbench =
    ticketWorkbenchActive() && filename && !ticketArchived();
  return {
    type: "workspace",
    id: selectedWorkspace.id,
    ...(ticketWorkbench ? { ticketFilename: filename } : {}),
  };
}

function syncRepositoryToolsAvailability() {
  const available = Boolean(repositoryToolsOwner());
  setRepositoryToolsAvailable(available);
  if (!available) setRepositoryToolsOpen(false);
}

const { toggleRepositoryTools } = repositoryToolsController;

function setModelControls(ready) {
  modelsReady = ready;
}

setModelControls(false);

function selectedOwnerKey() {
  if (newWork.proposalSessionId() && proposalMode()) return "proposal";
  if (selectedQuickRequest()) return `task:${selectedQuickRequest().id}`;
  if (selectedWorkspace) return `workspace:${selectedWorkspace.id}`;
  return null;
}

function syncPendingPrompt() {
  setPendingPromptVisible(
    !ownerSetupBusy &&
      Boolean(pendingPromptAction) &&
      pendingPromptAction.ownerKey === selectedOwnerKey(),
  );
  setPendingPromptDisabled(ownerSetupBusy);
  setPendingPromptLabel(
    pendingPromptAction?.type === "quick_request"
      ? "Start Quick Request"
      : "Start workspace session",
  );
}

const workspaceNavigationController = createWorkspaceNavigationController({
  getSelectedWorkspace: () => selectedWorkspace,
  getSelectedQuickRequest: selectedQuickRequest,
  setNavigationData: (data) => {
    navigationData = data;
  },
  setWorkspaceNavigation,
  setWorkspaceSelected,
  setNavigationBusy,
  setSelectedOwnerRepositoryCount: (count) => {
    selectedOwnerRepositoryCount = count;
  },
  syncChangeReviewAvailability,
});
const { renderNavigation } = workspaceNavigationController;

// Directories needs initialized destination signals and navigation/Docs actions,
// not placeholders captured before those dependencies exist.
const directories = createDirectories({
  invoke,
  picker: openDirectoryPicker,
  setRepositoryCatalog: (repositories) => {
    repositoryCatalog = repositories;
  },
  refreshNavigation,
  confirm: (message) => window.confirm(message),
  beforeOpen: () => {
    clearActiveNavigationItems();
    setTicketViewerVisible(false);
    changeReviewController.cancelPendingReview();
    docsController.showTerminal();
    setChangeReviewVisible(false);
  },
  destination: {
    visible: directoriesVisible,
    setters: {
      setFullRequestVisible,
      setDirectoriesVisible,
      setPortsVisible,
      setNoSelectionVisible,
      setWorkspaceShellVisible,
      setQuickRequestTerminalPage,
      setWorkspaceSelected,
    },
  },
});

const ports = createPortsController({
  invoke,
  visible: portsVisible,
  setVisible: setPortsVisible,
  onOpen: () => {
    clearActiveNavigationItems();
    setTicketViewerVisible(false);
    changeReviewController.cancelPendingReview();
    docsController.showTerminal();
    setChangeReviewVisible(false);
    setDirectoriesVisible(false);
    setFullRequestVisible(false);
    setNoSelectionVisible(false);
    setWorkspaceShellVisible(false);
    setQuickRequestTerminalPage(false);
  },
});

const pullRequests = createPullRequestsController({
  invoke,
  navigate: () => rightPaneRouter.navigate("pull-requests"),
  beforeOpen: () => {
    clearActiveNavigationItems();
    setTicketViewerVisible(false);
    changeReviewController.cancelPendingReview();
    docsController.showTerminal();
    setChangeReviewVisible(false);
    setDirectoriesVisible(false);
    setPortsVisible(false);
    setFullRequestVisible(false);
    setNoSelectionVisible(false);
    setWorkspaceShellVisible(false);
    setQuickRequestTerminalPage(false);
  },
});
// PR tool terminals use the shared app TerminalRuntime and remain mounted
// outside RouteOutlet so navigating away does not destroy their xterm state.
const [pullRequestTerminalId, setPullRequestTerminalId] = createSignal(null);
const pullRequestTools = createPullRequestToolsController({
  invoke,
  getModel: () => {
    try { return JSON.parse(ticketModelSelected()); } catch { return null; }
  },
  getSelection: () => {
    try {
      const [workspaceId, repositoryId] = JSON.parse(pullRequests.workspace() || "[]");
      const selected = pullRequests.selected();
      const number = selected?.number;
      const expectedHead = selected?.headRefOid;
      return workspaceId && repositoryId && number && expectedHead ? { workspaceId, repositoryId, number, expectedHead } : null;
    } catch { return null; }
  },
  ensureReviewCheckout: () => pullRequests.ensureSelectedReviewCheckout(),
  getRuntime: () => terminalRuntime,
  showTerminal: setPullRequestTerminalId,
  getSelectedTerminal: pullRequestTerminalId,
  reportError: setAppNotice,
});
const pullRequestTerminalsForSelection = () => pullRequestTools.terminalRecords().filter((item) => {
    try { const [workspaceId, repositoryId] = JSON.parse(pullRequests.workspace() || "[]"); return item.owner === `${workspaceId}:${repositoryId}:${pullRequests.selected()?.number}`; } catch { return false; }
  });
const pullRequestTerminalActive = () => rightPaneRouter.location().destination === "pull-requests" && pullRequestTerminalsForSelection().some((item) => item.id === pullRequestTerminalId());
const pullRequestTerminalSurface = () => PullRequestTerminalSurface({
  terminals: pullRequestTerminalsForSelection,
  allTerminals: pullRequestTools.terminalRecords,
  selected: pullRequestTerminalId,
  onSelect: pullRequestTools.selectTerminal,
  onRetry: pullRequestTools.retryAttach,
  onClose: pullRequestTools.closeTerminal,
  onBack: () => setPullRequestTerminalId(null),
  active: pullRequestTerminalActive,
});

function selectWorkspace(workspace, data = navigationData) {
  // Commit the destination first. The browser cannot paint Solid's updates until
  // this click handler returns, so keep the pre-paint path to selection and pane
  // visibility; terminal/repository setup can follow on the next task.
  changeReviewController.cancelPendingReview();
  docsController.showTerminal();
  setDirectoriesVisible(false);
  setPortsVisible(false);
  setFullRequestVisible(false);
  setWorkspaceShellVisible(false);
  setChangeReviewVisible(false);
  setChangeReviewSelected(false);
  setQuickRequestTerminalPage(false);
  setProposalMode(false);
  selectedWorkspace = workspace;
  recordUiDiagnostic("WorkspaceNavigation", "workspace-selected");
  setSelectedQuickRequest(null);
  setSelectedTicketFilename(null);
  setWorkspaceNavigation({ data, selected: workspace });
  setNoSelectionVisible(false);
  setWorkspaceSelected(true);
  setWorkspaceShellVisible(false);
  setTicketArchived(false);
  setSelectedTicketFilename(null);
  setTicketSessionScope(null);
  setTicketWorkbenchActive(false);
  setTicketViewerVisible(true);
  showCachedTicketList(false);
  newWork.hide();
  setOwnerTitle(workspace.name);
  setOwnerStatus("");
  sessions.hide();
  setTimeout(() => {
    if (selectedWorkspace?.id !== workspace.id || selectedQuickRequest())
      return;
    selectedOwnerRepositoryCount = (data.workspaceRepositories || []).filter(
      (binding) =>
        binding.workspaceId === workspace.id &&
        binding.verificationStatus === "verified",
    ).length;
    syncChangeReviewAvailability();
    syncRepositoryToolsAvailability();
    renderNavigation(data);
  }, 0);
}

function selectWorkspaceTicket(workspace, ticket) {
  selectWorkspace(workspace, navigationData);
  const archived = Boolean(ticket.archived);
  setTicketArchived(archived);
  setSelectedTicketFilename(ticket.filename);
  showCachedTicketList(archived);
  void workspaceTicketCache.load(workspace.id, archived).catch((error) => {
    if (
      selectedWorkspace?.id === workspace.id &&
      ticketArchived() === archived
    ) {
      setTicketError(formatWorkspaceError("Load Workspace tickets", error));
      setTicketLoading(false);
    }
  });
}

function selectQuickRequest(
  task,
  workspace,
  data = navigationData,
  { deferRestore = false, deferReveal = false } = {},
) {
  if (!task.quickRequest) return;
  docsController.showTerminal();
  setTicketViewerVisible(false);
  setDirectoriesVisible(false);
  setPortsVisible(false);
  setFullRequestVisible(false);
  const isQuickRequest = Boolean(task.quickRequest);
  setWorkspaceShellVisible(!isQuickRequest);
  setQuickRequestTerminalPage(isQuickRequest && !deferReveal);
  setProposalMode(false);
  setOwnerStatus("");
  selectedWorkspace = workspace;
  recordUiDiagnostic("WorkspaceNavigation", "quick-request-selected");
  setSelectedQuickRequest(task);
  setSelectedTicketFilename(null);
  setWorkspaceNavigation({ data, selected: null });
  selectedOwnerRepositoryCount = 0;
  if (!deferReveal) showOwnerTerminal();
  if (deferReveal) {
    setChangeReviewVisible(false);
    setChangeReviewAvailable(false);
    setChangeReviewSelected(false);
  } else syncChangeReviewAvailability();
  syncRepositoryToolsAvailability();
  setNoSelectionVisible(false);
  setWorkspaceSelected(false);
  setWorkspaceShellVisible(!isQuickRequest);
  if (!deferReveal) newWork.hide();
  setOwnerTitle(task.name);
  rightPaneRouter.navigate(
    isQuickRequest ? "quick-request" : "workspace-owner",
    {
      workspaceId: workspace?.id ?? null,
      requestId: isQuickRequest ? task.id : null,
      filename: null,
    },
  );
  renderNavigation(data);
  syncOwnerSessions();
  syncPendingPrompt();
  if (!isQuickRequest) void refreshDocsAvailability();
  if (!deferRestore)
    void restoreTrackedOwnerSession({ type: "task", id: task.id });
}
let navigationRefreshInFlight = null;
let navigationRefreshQueued = false;
async function runNavigationRefresh() {
  let data;
  do {
    navigationRefreshQueued = false;
    data = await loadWorkspaceNavigation(invoke);
    recordUiDiagnostic("WorkspaceNavigation", "command-response");
    renderNavigation(data);
    void preloadWorkspaceTicketLists(data.workspaces);
  } while (navigationRefreshQueued);
  return data;
}
function refreshNavigation() {
  recordUiDiagnostic("WorkspaceNavigation", "refresh-request");
  if (navigationRefreshInFlight) {
    recordUiDiagnostic("WorkspaceNavigation", "refresh-coalesced");
    navigationRefreshQueued = true;
    return navigationRefreshInFlight;
  }
  const request = runNavigationRefresh();
  navigationRefreshInFlight = request;
  const clearInFlight = () => {
    if (navigationRefreshInFlight === request) navigationRefreshInFlight = null;
  };
  void request.then(clearInFlight, clearInFlight);
  return request;
}
function rememberWorkspaceSession(session) {
  const sessionId = session?.openCodeSessionId;
  if (!sessionId) return;
  const sessions = (navigationData.sessions || []).filter(
    (item) => item.openCodeSessionId !== sessionId,
  );
  navigationData = { ...navigationData, sessions: [...sessions, session] };
  renderNavigation(navigationData);
}
let ticketChangeRefreshTimer = null;
let lastTicketRefreshAt = 0;
function handleWorkspaceTicketChange() {
  recordUiDiagnostic("WorkspaceNavigation", "ticket-change-event");
  if (ticketChangeRefreshTimer !== null) return;
  const delay = Math.max(250, 1000 - (Date.now() - lastTicketRefreshAt));
  ticketChangeRefreshTimer = setTimeout(() => {
    ticketChangeRefreshTimer = null;
    lastTicketRefreshAt = Date.now();
    recordUiDiagnostic("WorkspaceNavigation", "ticket-refresh-start");
    // Invalidate once per coalesced filesystem burst, not once per raw watcher
    // notification. Invalidating in the event handler can stale every in-flight
    // ticket fetch before it has a chance to populate the cache.
    workspaceTicketCache.invalidate();
    void refreshNavigation().catch((error) =>
      setAppNotice(formatWorkspaceError("Workspace ticket refresh", error)),
    );
  }, delay);
}
// New Work owns capture/review state; the application connects its outcomes to
// shared navigation and the page-scoped terminal presentation.
const newWork = createNewWork({
  invoke,
  openDirectoryPicker,
  getCatalog: () => repositoryCatalog,
  getNavigationData: () => navigationData,
  refreshCatalog,
  refreshNavigation,
  selectWorkspace,
  selectQuickRequest,
  showSession,
  finishSession: sessions.finishSessionStartup,
  waitForTerminal: async () => {
    if (!(await terminalRuntime))
      throw new Error("Terminal runtime is unavailable.");
  },
  forgetProposalSession,
  refreshRequests: (...args) => refreshRequests(...args),
  isModelsReady: () => modelsReady,
  activeSessionId: () => sessions.activeOpenCodeSessionId(),
  owner: {
    setStatus: setOwnerStatus,
    setSetupBusy: (value) => {
      ownerSetupBusy = value;
    },
    clearSetupNotice: () => {
      ownerSetupNotice = "";
    },
    clearPendingPrompt: () => {
      pendingPromptAction = null;
    },
    syncPendingPrompt,
    setProposalMode,
    syncSessions: syncOwnerSessions,
  },
  setCommandResultMessage,
  setAppNotice,
});
const openNewWork = newWork.open;
const submitPendingStartingPrompt =
  pendingStartingPromptController.submitPendingStartingPrompt;
async function refreshCatalog() {
  return directories.refreshCatalog();
}
async function scanSavedRepositoryDirectories() {
  return directories.scanSavedDirectories();
}
// Quick Request lists share selection with the dedicated terminal destination.
const quickRequests = createQuickRequests({
  invoke,
  selection: quickRequestSelection,
  getNavigationData: () => navigationData,
  selectQuickRequest,
  showSession,
  forgetDeletedQuickRequestTerminal,
  confirm: (message) => window.confirm(message),
  setAppNotice,
  setOwnerStatus,
  setError: setQuickRequestError,
  refreshNavigation,
  openNewWork,
  destination: {
    visible: fullRequestVisible,
    isQuickRequestVisible: quickRequestTerminalPage,
    clearSelectedRequest: () => {
      docsController.showTerminal();
      setSelectedQuickRequest(null);
      selectedWorkspace = null;
      setQuickRequestTerminalPage(false);
      setNoSelectionVisible(!fullRequestVisible());
      setWorkspaceSelected(false);
      setWorkspaceShellVisible(false);
    },
    showHistory: () => {
      clearActiveNavigationItems();
      setTicketViewerVisible(false);
      changeReviewController.cancelPendingReview();
      docsController.showTerminal();
      setChangeReviewVisible(false);
      setDirectoriesVisible(false);
      setPortsVisible(false);
      setFullRequestVisible(true);
      setNoSelectionVisible(false);
      setWorkspaceShellVisible(false);
      setQuickRequestTerminalPage(false);
      rightPaneRouter.navigate("quick-request-history");
    },
  },
});
const { refreshRequests } = quickRequests;

quickRequestSubmitHandler = createQuickRequestSubmitHandler({
  view: quickRequestFormView,
  getSelectedModel: quickSelectedModel,
  setErrorMessage: setQuickRequestError,
  invoke,
  isReady: () => modelsReady,
  waitForTerminal: async () => {
    // Do not enable the Rust startup flow until both terminal listeners are
    // registered; otherwise PTY bytes could be lost before xterm mounts.
    const runtime = await terminalRuntime;
    if (!runtime) throw new Error("Terminal runtime is unavailable.");
  },
  showSession,
  refreshRequests,
});

// Launch phase: the application tree, state bindings, and actions are wired.
// Terminal listener readiness remains independent of model loading; session
// display and explicit creation readiness guards await this promise.
const rightContentProps = {
  location: rightPaneRouter.location,
  subscribe: rightPaneRouter.subscribe,
  quickRequestName: ownerTitle,
  changeReview,
  quickRequestHistory: quickRequests.historyPage,
  directoriesPage: directories.page,
  portsPage: () => PortsPage(ports),
  pullRequestsPage: () => PullRequestsDestination({ controller: pullRequests, terminalActive: pullRequestTerminalActive, toolsProps: { ...pullRequestTools.props, terminals: () => pullRequestTools.terminalRecords().filter((item) => { try { const [workspaceId, repositoryId] = JSON.parse(pullRequests.workspace() || "[]"); return item.owner === `${workspaceId}:${repositoryId}:${pullRequests.selected()?.number}`; } catch { return false; } }), onShowTerminal: () => { const first = pullRequestTools.terminalRecords().find((item) => { try { const [workspaceId, repositoryId] = JSON.parse(pullRequests.workspace() || "[]"); return item.owner === `${workspaceId}:${repositoryId}:${pullRequests.selected()?.number}`; } catch { return false; } }); if (first) pullRequestTools.selectTerminal(first.id); } }, mode: changeReviewMode, visibleLayers: changeReviewVisibleLayers, navigatorWidth, onNavigatorResize: resizeNavigator, onMode: selectChangeReviewMode, onVisibleLayers: selectChangeReviewVisibleLayers }),
  pullRequestTerminalSurface,
  noSelection,
  ticketViewerProps: workspaceTicketViewerProps,
  docsPane,
  workspaceOwnerView,
  terminalSurface,
  proposalMode,
};
appLifetime.mount(
  () =>
    ApplicationRoot({
      quickRequestHistoryButton: quickRequests.historyButton,
      quickRequestList: quickRequests.recentList,
      workspaceNavigation: workspaceNavigationProps,
      pullRequestReviewSelected: () => rightPaneRouter.location().destination === "pull-requests" && Boolean(pullRequests.selected()),
      directoriesNavigationButton: directories.navigationButton,
      pullRequestsNavigationButton: () => PullRequestsNavigationButton({ onOpen: () => void pullRequests.open() }),
      portsNavigationButton: () =>
        PortsNavigationButton({ onOpen: () => void ports.open() }),
      newWorkMenu: newWork.menu,
      workspaceShell,
      rightContentProps,
      applicationStatus,
      appNotice,
      newWorkModal: newWork.modal,
      ticketWorkWarning: () => ticketWorkWarning()?.message,
      ticketWorkBusy: ticketWorking,
      onTicketWorkWarningCancel: () => setTicketWorkWarning(null),
      onTicketWorkWarningContinue: () => {
        const warning = ticketWorkWarning();
        if (!warning) return;
        setTicketWorkWarning(null);
        void workWorkspaceTicket(warning.workspaceId, warning.filename, true);
      },
    }),
  document.getElementById("app-root"),
);
export const terminalRuntime = appLifetime
  .start({
    loadTerminalRuntime: () => import("./terminal/terminalRuntime.ts"),
    terminalOptions: {
      invoke,
      listenEvent: listen,
      onExit: sessions.onExit,
      onError: ({ sessionId, operation, message }) => {
        const text = `Session ${sessionId} terminal ${operation} failed: ${message}`;
        setSessionStatus(text);
      },
    },
    subscriptions: [
      ["workspace-tickets-changed", handleWorkspaceTicketChange],
      [
        "workspace-setup-progress",
        ({ payload }) => {
          newWork.onSetupProgress(payload);
        },
      ],
      [
        "session-recovery-error",
        ({ payload }) => {
          const text = `Session recovery failed (${payload?.sessionId || "unknown"}): ${payload?.message || "unknown error"}`;
          setAppNotice(text);
          setSessionStatus(text);
        },
      ],
      [
        "startup-recovery-error",
        ({ payload }) => {
          setAppNotice(
            `Startup recovery failed: ${payload?.message || "unknown error"}`,
          );
        },
      ],
      [
        "cleanup-recovery-error",
        ({ payload }) => {
          setAppNotice(cleanupErrorText("cleanup-recovery-error", payload));
        },
      ],
      [
        "cleanup-job-error",
        ({ payload }) => {
          setAppNotice(cleanupErrorText("cleanup-job-error", payload));
        },
      ],
      [
        "cleanup-worker-error",
        ({ payload }) => {
          setAppNotice(cleanupErrorText("cleanup-worker-error", payload));
        },
      ],
    ],
    poll: sessions.poll,
  })
  .catch((error) => {
    if (!appLifetime.disposed) {
      console.error(error);
      const message = `Terminal startup failed: ${String(error)}`;
      setSessionStatus(message);
      setTerminalRuntimeStartupFailed(true);
    }
    return null;
  });

void loadApplicationShell({ invoke, view: shellView });
void refreshRequests().catch((error) => {
  setQuickRequestError(String(error));
});
void refreshNavigation().catch((error) => {
  setQuickRequestError(String(error));
});
void scanSavedRepositoryDirectories().catch((error) => {
  setOwnerStatus(`Repository scan unavailable: ${String(error)}`);
});

void initializeModelSelector({
  invoke,
  view: {
    loading: () => {
      setQuickModelBusy(true);
      setQuickModelDisabled(true);
    },
    ready: (models, defaultModel) => {
      const { options, selected, configuredDefaultIsAvailable } =
        modelSelectorChoices(models, defaultModel);
      setQuickModelOptions(options);
      setQuickSelectedModel(selected);
      setTicketModelSelected(configuredDefaultIsAvailable ? selected : "");
      setTicketModelError(
        configuredDefaultIsAvailable
          ? ""
          : `Configured default model ${defaultModel.providerId}/${defaultModel.id} is unavailable; choose an available model.`,
      );
      setTicketModelBusy(false);
      setQuickModelBusy(false);
      setQuickModelDisabled(false);
      setQuickModelError("");
      newWork.setModels(options, selected);
      setModelControls(true);
    },
    error: (error) => {
      setQuickModelOptions([]);
      setQuickSelectedModel("");
      setTicketModelSelected("");
      setTicketModelBusy(false);
      setTicketModelError(`Models unavailable: ${String(error)}`);
      setQuickModelBusy(false);
      setQuickModelDisabled(true);
      setQuickModelError(`Models unavailable: ${String(error)}`);
    },
  },
  onReady: () => {
    setModelControls(true);
  },
  onDefaultUnavailable: ({ providerId, id }) => {
    setQuickRequestError(
      `Configured default model ${providerId}/${id} is unavailable; choose an available model.`,
    );
  },
  onError: (error) => {
    setQuickModelError(`Models unavailable: ${String(error)}`);
    setModelControls(false);
    setQuickRequestError(`Models unavailable: ${String(error)}`);
  },
});

void refreshGlobalPendingInputs();
