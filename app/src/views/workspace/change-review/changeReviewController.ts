export function createChangeReviewController({
  invoke,
  loadChangeReview,
  loadChangeReviewRules,
  getSelectedWorkspace,
  getSelectedTicketFilename = () => null,
  getSelectedOwnerRepositoryCount,
  getSelectedQuickRequest,
  isTicketViewerVisible = () => false,
  getRepositoryToolsOwner,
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
}) {
  let generation = 0;
  function cancelPendingReview() {
    generation++;
    setChangeReviewLoading(false);
    setChangeReviewDisabled(false);
  }
  function showOwnerTerminal() {
    cancelPendingReview();
    setChangeReviewVisible(false);
    docsController.showTerminal();
    setChangeReviewSelected(false);
  }

  function syncChangeReviewAvailability() {
    const available = Boolean(
      getSelectedWorkspace() &&
      getSelectedOwnerRepositoryCount() > 0 &&
      !getSelectedQuickRequest()?.quickRequest,
    );
    setChangeReviewAvailable(available);
    if (!available) {
      if (isTicketViewerVisible()) {
        cancelPendingReview();
        setChangeReviewVisible(false);
        docsController.showTerminal();
        setChangeReviewSelected(false);
      } else {
        showOwnerTerminal();
      }
    }
    syncRepositoryToolsAvailability();
  }

  async function refreshDocsAvailability() {
    const workspace = getSelectedWorkspace();
    if (!workspace || getSelectedQuickRequest()?.quickRequest) return;
    const owner = getRepositoryToolsOwner() ?? {
      type: "workspace",
      id: workspace.id,
    };
    await docsController.refresh(owner);
  }

  async function handleChangeReviewClick(event) {
    const workspace = getSelectedWorkspace();
    if (!workspace || !getSelectedOwnerRepositoryCount()) return;
    const ownerType = "workspace";
    const ownerId = workspace.id;
    const request = ++generation;
    docsController.showTerminal();
    setChangeReviewRulesReady(false);
    setChangeReviewDisabled(true);
    setChangeReviewSelected(true);
    setChangeReviewVisible(true);
    setChangeReviewSummary("Loading changes…");
    setChangeReviewError("");
    setChangeReviewRepositories([]);
    setWorkspaceChangeReviewRules(null);
    setChangeReviewLoading(true);
    try {
      const ticketFilename = getSelectedTicketFilename();
      const repositories = await loadChangeReview(
        invoke,
        ownerType,
        ownerId,
        ticketFilename,
      );
      if (request !== generation || getSelectedWorkspace()?.id !== ownerId)
        return;
      try {
        const savedRules = await loadChangeReviewRules(invoke, ownerId);
        if (request !== generation || getSelectedWorkspace()?.id !== ownerId)
          return;
        setWorkspaceChangeReviewRules(savedRules);
        setChangeReviewRulesError("");
        setChangeReviewRulesReady(true);
      } catch (rulesError) {
        if (request !== generation || getSelectedWorkspace()?.id !== ownerId)
          return;
        setChangeReviewRulesError(`Could not load rules: ${String(rulesError)}`);
        setChangeReviewRulesReady(true);
      }
      const totalFiles = repositories.reduce(
        (sum, repository) => sum + repository.files.length,
        0,
      );
      setChangeReviewSummary(
        `${repositories.length} ${repositories.length === 1 ? "repository" : "repositories"} · ${totalFiles} ${totalFiles === 1 ? "file" : "files"} changed`,
      );
      setChangeReviewRepositories(repositories);
    } catch (error) {
      if (request !== generation || getSelectedWorkspace()?.id !== ownerId)
        return;
      setChangeReviewSummary(`Could not load changes: ${String(error)}`);
      setChangeReviewError(`Could not load changes: ${String(error)}`);
    } finally {
      if (request === generation) {
        setChangeReviewLoading(false);
        setChangeReviewDisabled(false);
      }
    }
  }

  return {
    showOwnerTerminal,
    cancelPendingReview,
    syncChangeReviewAvailability,
    refreshDocsAvailability,
    handleChangeReviewClick,
  };
}
