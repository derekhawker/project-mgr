import { recordUiDiagnostic } from "../../../lib/uiDiagnostics.ts";

export function createWorkspaceNavigationController({
  getSelectedWorkspace,
  getSelectedQuickRequest,
  setNavigationData,
  setWorkspaceNavigation,
  setWorkspaceSelected,
  setNavigationBusy,
  setSelectedOwnerRepositoryCount,
  syncChangeReviewAvailability,
}) {
  function renderNavigation(data) {
    recordUiDiagnostic("WorkspaceNavigation", "data-update");
    setNavigationData(data);
    const selectedWorkspace = getSelectedWorkspace();
    const selectedQuickRequest = getSelectedQuickRequest();
    setWorkspaceNavigation({ data, selected: selectedWorkspace });
    if (selectedWorkspace && !selectedQuickRequest) {
      setSelectedOwnerRepositoryCount(
        (data.workspaceRepositories || []).filter(
          (binding) =>
            binding.workspaceId === selectedWorkspace.id &&
            binding.verificationStatus === "verified",
        ).length,
      );
      syncChangeReviewAvailability();
    }
    setWorkspaceSelected(Boolean(selectedWorkspace && !selectedQuickRequest));
    setNavigationBusy(false);
  }

  return { renderNavigation };
}
