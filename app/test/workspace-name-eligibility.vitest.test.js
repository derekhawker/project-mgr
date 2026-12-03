import assert from "node:assert/strict";
import { test } from "vitest";
import { canEditWorkspaceName } from "../src/views/workspace/workspaceNameEligibility.ts";

test("workspace name editing is independent of selected ticket state", () => {
  const workspace = { kind: "regular", name: "Example Workspace" };

  assert.equal(
    canEditWorkspaceName(workspace, false, "Example Workspace"),
    true,
  );
});

test("workspace name editing is unavailable outside a regular Workspace", () => {
  assert.equal(
    canEditWorkspaceName(
      { kind: "quick_requests", name: "Quick Requests" },
      true,
      "Quick Requests",
    ),
    false,
  );
  assert.equal(canEditWorkspaceName(null, false, "Example Workspace"), false);
  assert.equal(
    canEditWorkspaceName(
      { kind: "regular", name: "Example Workspace" },
      false,
      "Another owner",
    ),
    false,
  );
});
