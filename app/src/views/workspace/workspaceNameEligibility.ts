export function canEditWorkspaceName(
  workspace,
  quickRequestSelected,
  ownerTitle,
) {
  return Boolean(
    workspace &&
    workspace.kind === "regular" &&
    !quickRequestSelected &&
    workspace.name === ownerTitle,
  );
}
