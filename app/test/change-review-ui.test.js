import assert from "node:assert/strict";
import test from "node:test";
import {
  loadChangeReview,
  loadFullDiff,
  setChangeReviewFileViewed,
  setChangeReviewPathOverride,
} from "../src/views/workspace/change-review/changeReviewUi.ts";

const sample = [
  {
    repositoryId: "r1",
    name: "Alpha",
    path: "/repos/alpha",
    comparisonTarget: "origin/main",
    mergeBase: "abc123",
    comparisonError: null,
    pathOverrides: [],
    files: [
      {
        path: "src/a.js",
        layers: ["otherChanges"],
        status: "M",
        changeSource: "branch",
        viewed: false,
        diff: "--- a/src/a.js\n+++ b/src/a.js\n-old\n+new\n",
        diffError: null,
      },
    ],
  },
  {
    repositoryId: "r2",
    name: "Beta",
    path: "/repos/beta",
    comparisonTarget: null,
    mergeBase: null,
    comparisonError:
      "Cannot resolve origin/main, origin/master, local main, or local master",
    pathOverrides: [],
    files: [
      {
        path: "new.txt",
        layers: ["otherChanges"],
        status: "untracked",
        changeSource: "workingTree",
        viewed: false,
        diff: "+hello\n",
        diffError: null,
      },
    ],
  },
];

test("Change Review adapter sends the selected owner and validates repository response", async () => {
  let sent;
  const result = await loadChangeReview(
    async (name, payload) => {
      sent = { name, payload };
      return sample;
    },
    "task",
    "task-7",
  );
  assert.deepEqual(sent, {
    name: "change_review_load",
    payload: { request: { ownerType: "task", ownerId: "task-7" } },
  });
  assert.equal(result[1].files[0].status, "untracked");
  await assert.rejects(
    () =>
      loadChangeReview(
        async () => [{ ...sample[0], extra: true }],
        "workspace",
        "w1",
      ),
    /unknown field/,
  );
});

test("category override adapter validates assignment and direct clearing", async () => {
  const sent = [];
  const invoke = async (name, payload) => {
    sent.push({ name, payload });
    return payload.request.categoryId
      ? [{
          repositoryId: payload.request.repositoryId,
          path: payload.request.path,
          scope: payload.request.scope,
          categoryId: payload.request.categoryId,
        }]
      : [];
  };
  await setChangeReviewPathOverride(invoke, {
    workspaceId: "w1",
    repositoryId: "r1",
    path: "src/app",
    scope: "directory",
    categoryId: "agentAssets",
  });
  await setChangeReviewPathOverride(invoke, {
    workspaceId: "w1",
    repositoryId: "r1",
    path: "src/app/main.ts",
    scope: "file",
    categoryId: null,
  });
  assert.deepEqual(sent, [
    {
      name: "change_review_override_set",
      payload: {
        request: {
          workspaceId: "w1",
          repositoryId: "r1",
          path: "src/app",
          scope: "directory",
          categoryId: "agentAssets",
        },
      },
    },
    {
      name: "change_review_override_set",
      payload: {
        request: {
          workspaceId: "w1",
          repositoryId: "r1",
          path: "src/app/main.ts",
          scope: "file",
          categoryId: null,
        },
      },
    },
  ]);
  await assert.rejects(
    () => setChangeReviewPathOverride(invoke, {
      workspaceId: "w1",
      repositoryId: "r1",
      path: "src/app",
      scope: "folder",
      categoryId: "agentAssets",
    }),
    /Invalid change_review_override_set command contract/,
  );
});

test("viewed-file adapter sends ticket-scoped identity and validates its state", async () => {
  let sent;
  const result = await setChangeReviewFileViewed(
    async (name, payload) => {
      sent = { name, payload };
      return { headCommit: "head-2", viewedFiles: ["src/a.js"] };
    },
    "workspace",
    "w1",
    "r1",
    "src/a.js",
    true,
    "ticket-a.md",
  );
  assert.deepEqual(sent, {
    name: "change_review_file_viewed_set",
    payload: {
      request: {
        ownerType: "workspace",
        ownerId: "w1",
        repositoryId: "r1",
        path: "src/a.js",
        viewed: true,
        ticketFilename: "ticket-a.md",
      },
    },
  });
  assert.deepEqual(result, { headCommit: "head-2", viewedFiles: ["src/a.js"] });
  await assert.rejects(
    () =>
      setChangeReviewFileViewed(
        async () => ({ headCommit: "head-2", viewedFiles: [2] }),
        "workspace",
        "w1",
        "r1",
        "src/a.js",
        true,
      ),
    /must be string/,
  );
});

test("full-context adapter sends only owner, repository and relative path and validates the result", async () => {
  let sent;
  const result = await loadFullDiff(
    async (name, payload) => {
      sent = { name, payload };
      return "patch";
    },
    "workspace",
    "w1",
    "r1",
    "src/a.js",
  );
  assert.equal(result, "patch");
  assert.deepEqual(sent, {
    name: "change_review_full_diff",
    payload: {
      request: {
        ownerType: "workspace",
        ownerId: "w1",
        repositoryId: "r1",
        path: "src/a.js",
      },
    },
  });
  await assert.rejects(
    () =>
      loadFullDiff(async () => ({ diff: "bad" }), "workspace", "w1", "r1", "a"),
    /must be string/,
  );
  await assert.rejects(
    () =>
      loadFullDiff(
        async () => {
          throw new Error("limit exceeded");
        },
        "workspace",
        "w1",
        "r1",
        "a",
      ),
    /limit exceeded/,
  );
});
