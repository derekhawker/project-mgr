import { invokeCommand } from "./commandContract.ts";

// These adapters intentionally do not install dependencies. Installation is
// dispatched only by the explicit npm_install action in PullRequestTools.
export function listPullRequestTools(invoke, workspaceId, repositoryId, number) {
  return invokeCommand(invoke, "pull_request_tools_list", {
    request: { workspaceId, repositoryId, number },
  });
}

export function startPullRequestTool(invoke, workspaceId, repositoryId, number, kind, name = "", sourceDirectory = "") {
  return invokeCommand(invoke, "pull_request_tool_terminal_start", {
    request: { workspaceId, repositoryId, number, kind, name, sourceDirectory },
  });
}

export function startPullRequestShell(invoke, workspaceId, repositoryId, number) {
  return invokeCommand(invoke, "pull_request_workbench_shell_start", {
    request: { workspaceId, repositoryId, number },
  });
}

export function explainPullRequestLine(invoke, request) {
  return invokeCommand(invoke, "pull_request_explain_line", { request });
}

export function handoffPullRequestWorkspace(invoke, workspaceId, repositoryId, number, action) {
  return invokeCommand(invoke, "pull_request_os_handoff", {
    request: { workspaceId, repositoryId, number, action },
  });
}
