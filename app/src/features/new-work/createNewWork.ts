import { createComponent, createSignal } from "solid-js";
import { NewWorkModal } from "./modal/NewWorkModal.tsx";
import { NewWorkMenu } from "./NewWorkMenu.tsx";
import { createNewWorkModalController } from "./modal/newWorkModalController.ts";
import { createNewWorkProposalController } from "./modal/newWorkProposalController.ts";
import { createWorkspaceCreationController } from "./modal/workspaceCreationController.ts";
import {
  CLONE_WORKSPACE_REPOSITORY,
  EMPTY_WORKSPACE_REPOSITORY,
} from "./modal/workspaceCreationController.ts";
import { createQuickRequestCreationController } from "./modal/quickRequestCreationController.ts";
import {
  repositoryNameFromGitUrl,
  workspaceTitleFromRepositoryName,
} from "./modal/workspaceTitle.ts";
import { prepareProposalReview } from "./modal/newWorkProposalReview.ts";
import { handleEnterToSubmit } from "../../lib/formKeyboard.ts";
import { workspaceProgressPresentation } from "./modal/workspaceSetupProgress.ts";
import {
  startNewWorkProposal,
  runNewWorkProposal,
  closeNewWorkProposal,
  createWorkspace,
  selectCreatedWorkspace,
  resolveQuickRequestDirectory,
  submitResolvedQuickRequestFlow,
  retryResolvedQuickRequestFlow,
  formatWorkspaceError,
} from "../../services/shell.ts";

// Composes direct Workspace creation with the separate Quick Request proposal flow.
export function createNewWork({
  invoke,
  openDirectoryPicker,
  getCatalog,
  getNavigationData,
  refreshCatalog,
  refreshNavigation,
  selectWorkspace,
  selectQuickRequest,
  showSession,
  finishSession,
  waitForTerminal,
  forgetProposalSession,
  refreshRequests,
  isModelsReady,
  activeSessionId,
  owner,
  setCommandResultMessage,
  setAppNotice,
}) {
  const [newWorkView, setNewWorkView] = createSignal("closed");
  const [newWorkType, setNewWorkType] = createSignal("workspace");
  const [quickRequestDirectories, setQuickRequestDirectories] = createSignal(
    [],
  );
  const [quickRequestDirectoryId, setQuickRequestDirectoryId] =
    createSignal("");
  const [quickRequestDirectoryPath, setQuickRequestDirectoryPath] =
    createSignal("");
  const [customQuickDirectory, setCustomQuickDirectory] = createSignal(null);
  const [defaultQuickDirectory, setDefaultQuickDirectory] = createSignal("");
  const [proposalView, setProposalView] = createSignal({
    workType: "workspace",
    title: "Check the proposed context",
    workspaceName: "",
    workspaceDirectory: "",
    originalPrompt: "",
    startingPrompt: "",
    createLabel: "Create",
  });
  const [quickRequestPromptChoice, setQuickRequestPromptChoice] =
    createSignal("suggested");
  const [quickRequestSuggestedPrompt, setQuickRequestSuggestedPrompt] =
    createSignal("");
  const [progressVisible, setProgressVisible] = createSignal(false);
  const [progressRows, setProgressRows] = createSignal(new Map());
  const [newWorkCaptureError, setNewWorkCaptureError] = createSignal("");
  const [proposalError, setProposalError] = createSignal("");
  const [quickRequestRecoveryRecord, setQuickRequestRecoveryRecord] =
    createSignal(null);
  const [quickRequestRecoveryBusy, setQuickRequestRecoveryBusy] =
    createSignal(false);
  const [workspaceError, setWorkspaceError] = createSignal("");
  const [workspaceRepositoryChoice, setWorkspaceRepositoryChoice] =
    createSignal("");
  const [workspaceName, setWorkspaceName] = createSignal("");
  const [workspaceCloneUrl, setWorkspaceCloneUrl] = createSignal("");
  const [workspaceSuggestedName, setWorkspaceSuggestedName] = createSignal("");
  const [workspaceDescription, setWorkspaceDescription] = createSignal("");
  const [workspaceCatalogLoading, setWorkspaceCatalogLoading] =
    createSignal(false);
  const [workspaceRepositories, setWorkspaceRepositories] = createSignal([]);
  const [proposalCreateDisabled, setProposalCreateDisabled] =
    createSignal(true);
  const [proposalModelDisabled, setProposalModelDisabled] = createSignal(true);
  const [proposalModels, setProposalModels] = createSignal([]);
  const [proposalSelectedModel, setProposalSelectedModel] = createSignal("");
  const [newWorkCaptureDisabled, setNewWorkCaptureDisabled] =
    createSignal(false);
  const [newWorkPromptValue, setNewWorkPromptValue] = createSignal("");
  let newWorkModal;
  let newWorkPrompt;
  let currentProposal = null;
  let quickRequestDirectoryReady = false;
  let proposalSessionId = null;
  let proposalClosePromise = null;
  let progressProposalSessionId = null;
  let modalGeneration = 0;

  function resetProgress(sessionId = null) {
    progressProposalSessionId = sessionId;
    setProgressRows(new Map());
    setProgressVisible(true);
  }

  function setProgress(key, label, status, detail = null) {
    setProgressRows((rows) =>
      new Map(rows).set(key, { label, status, detail }),
    );
  }

  function closeNewWorkModal() {
    setNewWorkView("closed");
  }

  function resetOpenScopedState() {
    currentProposal = null;
    quickRequestDirectoryReady = false;
    setNewWorkCaptureError("");
    setProposalError("");
    setWorkspaceError("");
    setNewWorkPromptValue("");
    setQuickRequestDirectories([]);
    setQuickRequestDirectoryId("");
    setQuickRequestDirectoryPath("");
    setCustomQuickDirectory(null);
    setDefaultQuickDirectory("");
    setProposalView({
      workType: "workspace",
      title: "Check the proposed context",
      workspaceName: "",
      workspaceDirectory: "",
      originalPrompt: "",
      startingPrompt: "",
      createLabel: "Create",
    });
    setProposalCreateDisabled(true);
    setQuickRequestPromptChoice("suggested");
    setQuickRequestSuggestedPrompt("");
    setNewWorkCaptureDisabled(false);
    setProgressVisible(false);
    setProgressRows(new Map());
    progressProposalSessionId = null;
  }

  function closeProposalSession() {
    if (proposalClosePromise) return proposalClosePromise;
    const sessionId = proposalSessionId;
    if (!sessionId) return Promise.resolve();
    const request = (async () => {
      try {
        await closeNewWorkProposal(invoke, sessionId);
      } catch (error) {
        const message = formatWorkspaceError("Close proposal terminal", error);
        owner.setStatus(message);
        setCommandResultMessage(message);
        throw error;
      }
      if (!(await forgetProposalSession(sessionId))) return;
      if (proposalSessionId === sessionId) proposalSessionId = null;
      owner.setProposalMode(false);
      owner.syncSessions();
      owner.syncPendingPrompt();
    })();
    proposalClosePromise = request.finally(() => {
      if (proposalClosePromise === wrapped) proposalClosePromise = null;
    });
    const wrapped = proposalClosePromise;
    return wrapped;
  }

  const modalController = createNewWorkModalController({
    getProposalSessionId: () => proposalSessionId,
    setWorkType: setNewWorkType,
    setView: setNewWorkView,
    setPrompt: setNewWorkPromptValue,
    setCaptureError: setNewWorkCaptureError,
    resetWorkspaceFields: () => {
      setWorkspaceRepositoryChoice("");
      setWorkspaceName("");
      setWorkspaceCloneUrl("");
      setWorkspaceSuggestedName("");
      setWorkspaceDescription("");
      setWorkspaceError("");
    },
    focusPrompt: () => newWorkPrompt?.focus(),
    focusWorkspace: () =>
      newWorkModal?.querySelector("#workspace-repository-select")?.focus(),
    closeProposalSession,
    isBusy: quickRequestRecoveryBusy,
  });

  async function refreshQuickRequestDirectoryPath() {
    const requestedRepositoryId = quickRequestDirectoryId() || null;
    setQuickRequestDirectoryPath("Resolving directory…");
    quickRequestDirectoryReady = false;
    setProposalCreateDisabled(true);
    try {
      const resolvedPath = await resolveQuickRequestDirectory(
        invoke,
        requestedRepositoryId,
      );
      if ((quickRequestDirectoryId() || null) !== requestedRepositoryId) return;
      setQuickRequestDirectoryPath(resolvedPath);
      quickRequestDirectoryReady = true;
      setProposalCreateDisabled(false);
    } catch (error) {
      if ((quickRequestDirectoryId() || null) !== requestedRepositoryId) return;
      setQuickRequestDirectoryPath(
        formatWorkspaceError("Resolve Quick Request directory", error),
      );
    }
  }

  async function renderProposal(
    proposal,
    originalPrompt,
    isCurrent = () => true,
  ) {
    if (!isCurrent()) return;
    const review = prepareProposalReview(proposal, originalPrompt, {
      repositoryCatalog: getCatalog(),
    });
    currentProposal = proposal;
    setQuickRequestPromptChoice("suggested");
    setQuickRequestSuggestedPrompt(proposal.suggestedPrompt || "");
    setQuickRequestPromptChoice("suggested");
    setQuickRequestSuggestedPrompt(proposal.suggestedPrompt);
    setProposalCreateDisabled(false);
    setProposalView(review);
    if (review.workType === "quick_request") {
      setQuickRequestDirectories(review.quickRequestDirectories);
      setQuickRequestDirectoryId(review.quickRequestDirectoryId);
      if (customQuickDirectory()) {
        setQuickRequestDirectoryPath(customQuickDirectory());
        quickRequestDirectoryReady = true;
      } else {
        await refreshQuickRequestDirectoryPath();
        if (!isCurrent()) return;
      }
    }
  }

  const proposalController = createNewWorkProposalController({
    getGeneration: () => modalGeneration,
    isOpen: () => newWorkView() !== "closed",
    getOriginalPrompt: newWorkPromptValue,
    getExplicitDirectory: () =>
      customQuickDirectory() !== null ? customQuickDirectory() : undefined,
    getSelectedModel: proposalSelectedModel,
    getProposalSessionId: () => proposalSessionId,
    setProposalSessionId: (id) => {
      proposalSessionId = id;
    },
    invoke,
    startNewWorkProposal,
    runNewWorkProposal,
    refreshCatalog,
    clearError: () => setNewWorkCaptureError(""),
    setCaptureError: setNewWorkCaptureError,
    setBusy: setNewWorkCaptureDisabled,
    resetProgress,
    setProgress,
    setProposalMode: owner.setProposalMode,
    closePriorProposalSession: closeProposalSession,
    renderProposal,
    showReview: () => setNewWorkView("review"),
    formatWorkspaceError,
  });

  const workspaceCreation = createWorkspaceCreationController({
    getGeneration: () => modalGeneration,
    getRepositoryChoice: workspaceRepositoryChoice,
    getWorkspaceName: workspaceName,
    getWorkspaceDescription: workspaceDescription,
    getRepositoryUrl: workspaceCloneUrl,
    invoke,
    createWorkspace,
    navigationData: getNavigationData,
    refreshNavigation,
    selectWorkspace,
    selectCreatedWorkspace,
    setBusy: setNewWorkCaptureDisabled,
    setError: setWorkspaceError,
    setNotice: setAppNotice,
    setView: setNewWorkView,
    closeModal: closeNewWorkModal,
    formatWorkspaceError,
  });

  const quickRequestCreation = createQuickRequestCreationController({
    getGeneration: () => modalGeneration,
    getProposal: () => currentProposal,
    modelsReady: isModelsReady,
    quickRequestDirectoryReady: () => quickRequestDirectoryReady,
    getOriginalPrompt: newWorkPromptValue,
    getStartingPrompt: () =>
      quickRequestPromptChoice() === "original"
        ? newWorkPromptValue()
        : quickRequestSuggestedPrompt() || newWorkPromptValue(),
    getQuickRequestSummary: () => currentProposal?.summary,
    getSelectedModel: proposalSelectedModel,
    getRepositoryId: () =>
      customQuickDirectory() === defaultQuickDirectory()
        ? null
        : quickRequestDirectoryId(),
    getDirectory: () =>
      customQuickDirectory() === defaultQuickDirectory()
        ? null
        : customQuickDirectory(),
    proposalSessionId: () => proposalSessionId,
    invoke,
    submitResolvedQuickRequestFlow,
    retryResolvedQuickRequestFlow,
    waitForTerminal,
    onCreated: (record) => {
      const data = getNavigationData();
      const workspace = data.workspaces.find(
        (entry) => entry.id === record.task.workspaceId,
      ) || {
        id: record.task.workspaceId,
        name: "Quick Requests",
        kind: "quick_requests",
        status: "active",
      };
      selectQuickRequest(record.task, workspace, data, {
        deferRestore: true,
        deferReveal: true,
      });
    },
    showSession,
    setRecoveryRecord: setQuickRequestRecoveryRecord,
    setRecoveryBusy: setQuickRequestRecoveryBusy,
    finishQuickRequestStartup: async (record) => {
      const data = getNavigationData();
      const workspace = data.workspaces.find(
        (entry) => entry.id === record.task.workspaceId,
      ) || {
        id: record.task.workspaceId,
        name: "Quick Requests",
        kind: "quick_requests",
        status: "active",
      };
      selectQuickRequest(record.task, workspace, data, { deferRestore: true });
      const sessionId = record.session?.openCodeSessionId;
      if (!sessionId) throw new Error("Quick Request has no recorded session.");
      await finishSession(sessionId);
    },
    refreshRequests,
    setCreateDisabled: setProposalCreateDisabled,
    setOwnerSetupBusy: owner.setSetupBusy,
    setProposalError,
    clearOwnerSetupNotice: owner.clearSetupNotice,
    setProgressProposalSession: (id) => {
      progressProposalSessionId = id;
    },
    setNewWorkView,
    clearProposal: () => {
      currentProposal = null;
    },
    closeModal: closeNewWorkModal,
    closeProposalSession,
    setOwnerStatus: owner.setStatus,
    formatWorkspaceError,
    setAppNotice,
    clearPendingPromptAction: owner.clearPendingPrompt,
    syncPendingPrompt: owner.syncPendingPrompt,
  });

  async function createProposedWork() {
    if (
      !currentProposal ||
      currentProposal.workType !== "quick_request" ||
      !isModelsReady() ||
      !quickRequestDirectoryReady
    )
      return;
    await quickRequestCreation.createQuickRequest();
  }

  function openNewWork(type) {
    if (type === "ticket_from_session") {
      const sessionId = activeSessionId?.();
      if (sessionId) window.dispatchEvent(new CustomEvent("open-ticket-from-session", { detail: { sessionId } }));
      return;
    }
    if (type === "ticket") {
      window.dispatchEvent(new Event("open-ticket-idea"));
      return;
    }
    if (type === "multiple_tickets") {
      window.dispatchEvent(new Event("open-multiple-tickets"));
      return;
    }
    if (quickRequestRecoveryBusy()) return;
    if (type !== "workspace" && type !== "quick_request") return;
    if (quickRequestRecoveryRecord()) {
      modalGeneration++;
      setNewWorkType("quick_request");
      setProposalError("");
      setNewWorkView("review");
      return;
    }
    modalGeneration++;
    const generation = modalGeneration;
    const isCurrentOpen = () =>
      modalGeneration === generation && newWorkView() !== "closed";
    resetOpenScopedState();
    if (type === "quick_request") {
      void resolveQuickRequestDirectory(invoke)
        .then((directory) => {
          if (isCurrentOpen()) setDefaultQuickDirectory(directory);
        })
        .catch(
          (error) =>
            isCurrentOpen() &&
            setDefaultQuickDirectory(
              formatWorkspaceError("Resolve Quick Request directory", error),
            ),
        );
    } else if (type === "workspace") {
      setWorkspaceRepositories(getCatalog() || []);
      setWorkspaceCatalogLoading(true);
      void refreshCatalog()
        .then((repositories) => {
          if (isCurrentOpen()) setWorkspaceRepositories(repositories);
        })
        .catch((error) => {
          if (isCurrentOpen())
            setWorkspaceError(formatWorkspaceError("Load repositories", error));
        })
        .finally(() => {
          if (isCurrentOpen()) setWorkspaceCatalogLoading(false);
        });
    }
    const result = modalController.open(type);
    return result;
  }
  async function cancelNewWork() {
    if (quickRequestRecoveryBusy()) return;
    modalGeneration++;
    await modalController.cancel();
  }
  function createNewWorkModalElement() {
    return createComponent(NewWorkModal, {
      setModal: (modal) => {
        newWorkModal = modal;
      },
      setPromptElement: (element) => {
        newWorkPrompt = element;
      },
      proposal: proposalView,
      promptChoice: quickRequestPromptChoice,
      onPromptChoiceChange: setQuickRequestPromptChoice,
      originalPrompt: newWorkPromptValue,
      suggestedPrompt: quickRequestSuggestedPrompt,
      onSuggestedPromptChange: setQuickRequestSuggestedPrompt,
      workspaceVisible: () => newWorkView() === "workspace",
      workspaceRepositoryChoice,
      workspaceRepositories,
      workspaceCatalogLoading,
      workspaceEmptySelected: () =>
        workspaceRepositoryChoice() === EMPTY_WORKSPACE_REPOSITORY,
      workspaceCloneSelected: () =>
        workspaceRepositoryChoice() === CLONE_WORKSPACE_REPOSITORY,
      emptyWorkspaceChoice: EMPTY_WORKSPACE_REPOSITORY,
      cloneWorkspaceChoice: CLONE_WORKSPACE_REPOSITORY,
      workspaceCloneUrl,
      onWorkspaceCloneUrlChange: (url) => {
        setWorkspaceCloneUrl(url);
        const suggestion = workspaceTitleFromRepositoryName(
          repositoryNameFromGitUrl(url),
        );
        if (!workspaceName() || workspaceName() === workspaceSuggestedName())
          setWorkspaceName(suggestion);
        setWorkspaceSuggestedName(suggestion);
        setWorkspaceError("");
      },
      onWorkspaceRepositoryChange: (repositoryId) => {
        setWorkspaceRepositoryChoice(repositoryId);
        setWorkspaceCloneUrl("");
        setWorkspaceSuggestedName("");
        const repository = workspaceRepositories().find(
          (item) => item.id === repositoryId,
        );
        if (repository)
          setWorkspaceName(workspaceTitleFromRepositoryName(repository.name));
        else if (
          repositoryId === EMPTY_WORKSPACE_REPOSITORY ||
          repositoryId === CLONE_WORKSPACE_REPOSITORY
        )
          setWorkspaceName("");
        setWorkspaceError("");
      },
      workspaceName,
      setWorkspaceName,
      workspaceDescription,
      setWorkspaceDescription,
      workspaceError,
      workspaceCreateDisabled: () =>
        newWorkCaptureDisabled() ||
        workspaceCatalogLoading() ||
        !workspaceRepositoryChoice(),
      onWorkspaceSubmit: workspaceCreation.create,
      workType: newWorkType,
      captureVisible: () => newWorkView() === "capture",
      reviewVisible: () => newWorkView() === "review",
      progressVisible,
      progressRows,
      captureError: newWorkCaptureError,
      proposalError,
      quickRequestRecoveryRecord,
      quickRequestRecoveryBusy,
      ownerSetupBusy: quickRequestRecoveryBusy,
      proposalCreateDisabled,
      proposalModelDisabled,
      proposalModels,
      proposalSelectedModel,
      setProposalSelectedModel,
      captureDisabled: newWorkCaptureDisabled,
      prompt: newWorkPromptValue,
      setPrompt: setNewWorkPromptValue,
      onCapture: proposalController.handleNewWorkCapture,
      onEnterToSubmit: handleEnterToSubmit,
      onBack: modalController.backToCapture,
      onCancel: cancelNewWork,
      onConfirm: createProposedWork,
      onRetryQuickRequest: quickRequestCreation.retryQuickRequest,
      onDirectoryChange: (event) => {
        setCustomQuickDirectory(null);
        setQuickRequestDirectoryId(event.currentTarget.value);
        void refreshQuickRequestDirectoryPath();
      },
      directories: quickRequestDirectories,
      directoryId: quickRequestDirectoryId,
      directoryPath: quickRequestDirectoryPath,
      defaultDirectory: defaultQuickDirectory,
      customDirectory: customQuickDirectory,
      onCustomDirectoryInput: (value) => {
        setCustomQuickDirectory(value);
        if (newWorkView() === "review") {
          setQuickRequestDirectoryPath(value);
          quickRequestDirectoryReady = Boolean(value.trim());
          setProposalCreateDisabled(!quickRequestDirectoryReady);
        }
      },
      onChooseDirectory: async () => {
        try {
          const selected = await openDirectoryPicker({
            directory: true,
            multiple: false,
            title: "Choose working directory",
          });
          if (selected) {
            setCustomQuickDirectory(selected);
            setQuickRequestDirectoryPath(selected);
            quickRequestDirectoryReady = true;
            setProposalCreateDisabled(false);
          }
        } catch (error) {
          setNewWorkCaptureError(
            formatWorkspaceError("Choose working directory", error),
          );
        }
      },
      onResetDirectory: () => {
        setCustomQuickDirectory(defaultQuickDirectory());
        setQuickRequestDirectoryId("");
        setQuickRequestDirectoryPath(defaultQuickDirectory());
        quickRequestDirectoryReady = Boolean(defaultQuickDirectory());
        setProposalCreateDisabled(!quickRequestDirectoryReady);
      },
    });
  }
  return {
    open: openNewWork,
    hide: () => {
      if (newWorkView() !== "closed") void cancelNewWork();
    },
    proposalSessionId: () => proposalSessionId,
    setModels(options, selected) {
      setProposalModels(options);
      setProposalSelectedModel(selected);
      setProposalModelDisabled(false);
    },
    onSetupProgress(payload) {
      if (!payload || payload.proposalSessionId !== progressProposalSessionId)
        return;
      const presentation = workspaceProgressPresentation(
        payload,
        [],
        getCatalog(),
      );
      setProgress(
        payload.key,
        presentation.label,
        payload.status,
        presentation.detail,
      );
    },
    menu: () => NewWorkMenu({ onChoose: openNewWork, activeSessionId }),
    modal: createNewWorkModalElement,
  };
}
