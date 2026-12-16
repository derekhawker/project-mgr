import { test } from "node:test";
import assert from "node:assert/strict";
import { invokeBrowserFixture } from "../src/fixtures/browserFixture.ts";
import {
  createQuickRequest,
  createWorkspaceTicket,
  deleteQuickRequest,
  listWorkspaceTickets,
  listQuickRequests,
  resolveQuickRequestDirectory,
  restoreQuickRequest,
  setQuickRequestPinned,
  startQuickRequestPrompt,
} from "../src/services/shell.ts";
import { invokeCommand } from "../src/services/commandContract.ts";
import { listPullRequestTools, startPullRequestShell, startPullRequestTool, handoffPullRequestWorkspace } from "../src/services/pullRequestToolsUi.ts";

test("browser fixture is deterministic, isolated, and blocks unimplemented effects without logging payloads", async () => {
  const first = await invokeBrowserFixture("workspace_navigation");
  first.workspaces[0].name = "changed";
  assert.equal(
    (await invokeBrowserFixture("workspace_navigation")).workspaces[0].name,
    "Example Workspace",
  );
  const lines = [];
  const original = console.error;
  console.error = (line) => lines.push(line);
  try {
    await assert.rejects(
      invokeBrowserFixture("workbench_os_handoff", {
        prompt: "private sentinel",
      }),
      /no live action/,
    );
    assert.deepEqual(lines, [
      "[browser fixture] blocked unsupported command: workbench_os_handoff",
    ]);
  } finally {
    console.error = original;
  }
});

test("pull request tool fixture returns typed tools and simulates terminal actions safely", async () => {
  const invoke = (name, payload) => invokeBrowserFixture(name, payload);
  const expectedHead = "b".repeat(40);
  await assert.rejects(
    listPullRequestTools(invoke, "fixture-workspace", "fixture-repo", 1, "wrong-head"),
    /unavailable or changed/,
  );
  const tools = await listPullRequestTools(invoke, "fixture-workspace", "fixture-repo", 1, expectedHead);
  assert.deepEqual(tools[0].packageScriptEntries, [{ name: "test", directory: "" }]);
  assert.equal(tools[0].npmInstallNeeded, false);
  const tool = await startPullRequestTool(invoke, "fixture-workspace", "fixture-repo", 1, expectedHead, "package_script", "test");
  const shell = await startPullRequestShell(invoke, "fixture-workspace", "fixture-repo", 1, expectedHead);
  for (const terminal of [tool, shell]) {
    assert.equal(typeof terminal.terminalId, "string");
    assert.equal(terminal.directory, "/fixture/repository");
  }
  assert.equal(await handoffPullRequestWorkspace(invoke, "fixture-workspace", "fixture-repo", 1, expectedHead, "open"), null);
  assert.deepEqual(await invokeBrowserFixture("repo_tool_terminal_replay", { terminalId: tool.terminalId }), {
    replay: [{ kind: "output", sessionId: tool.terminalId, dataBase64: "Rml4dHVyZSB0ZXJtaW5hbDogbm8gcHJvY2VzcyB3YXMgc3RhcnRlZC4NCg==", operation: null, message: null }],
  });
});

test("Ports fixture shows informative default-range listeners and simulates stop without processes", async () => {
  const listeners = await invokeBrowserFixture("ports_list");
  assert.ok(listeners.length >= 2);
  assert.ok(listeners.some((listener) => listener.ports.includes(3000) && listener.command && listener.cwd));
  assert.ok(listeners.some((listener) => listener.ports.includes(5173) && listener.identity));
  assert.ok(listeners.every((listener) => listener.pid && listener.identity && listener.addresses.length));

  const stopped = listeners[0];
  assert.equal(await invokeBrowserFixture("ports_stop", { pid: stopped.pid, identity: stopped.identity }), null);
  const remaining = await invokeBrowserFixture("ports_list");
  assert.equal(remaining.some((listener) => listener.pid === stopped.pid), false);
  assert.equal(remaining.length, listeners.length - 1);
});

test("Quick Request fixture preserves exact in-memory prompt and session through create, start, restore and delete", async () => {
  const invoke = invokeBrowserFixture;
  const model = { providerId: "fixture", id: "model" };
  const prompt = " private fixture prompt \n";
  assert.equal(
    await resolveQuickRequestDirectory(invoke, null),
    "/fixture/Quick Requests",
  );
  assert.equal(
    await resolveQuickRequestDirectory(invoke, "fixture-repo"),
    "/fixture/repository",
  );
  const before = await listQuickRequests(invoke);
  await assert.rejects(
    createQuickRequest(invoke, prompt, model, "unknown"),
    /Unknown fixture repository/,
  );
  assert.deepEqual(await listQuickRequests(invoke), before);
  await assert.rejects(
    startQuickRequestPrompt(invoke, "missing", model),
    /Unknown fixture Quick Request/,
  );
  const record = await createQuickRequest(
    invoke,
    prompt,
    model,
    "fixture-repo",
  );
  const other = await createQuickRequest(
    invoke,
    "Another fixture",
    model,
    null,
  );
  assert.equal(record.prompt, prompt);
  assert.equal(record.session.directory, "/fixture/repository");
  assert.equal(record.session.owner.owner_id, record.task.id);
  await startQuickRequestPrompt(invoke, record.task.id, model);
  assert.deepEqual(await restoreQuickRequest(invoke, record.task.id), record);
  assert.equal(
    (await listQuickRequests(invoke, true)).find(
      (entry) => entry.task.id === record.task.id,
    ).prompt,
    prompt,
  );
  assert.equal(
    (
      await invokeCommand(invoke, "opencode_session_restore", {
        sessionId: record.session.openCodeSessionId,
      })
    ).directory,
    "/fixture/repository",
  );
  assert.equal(
    (
      await invokeCommand(invoke, "opencode_terminal_replay", {
        sessionId: record.session.openCodeSessionId,
      })
    ).replay.length,
    1,
  );
  await deleteQuickRequest(invoke, record.task.id);
  assert.equal(
    (await restoreQuickRequest(invoke, other.task.id)).prompt,
    "Another fixture",
  );
  await deleteQuickRequest(invoke, other.task.id);
  assert.deepEqual(await listQuickRequests(invoke, true), before);
  await assert.rejects(
    restoreQuickRequest(invoke, record.task.id),
    /Unknown fixture Quick Request/,
  );
  await assert.rejects(
    invokeCommand(invoke, "opencode_session_restore", {
      sessionId: record.session.openCodeSessionId,
    }),
    /Unknown fixture session/,
  );
});

test("Quick Request fixture persists sidebar pinning through list refreshes", async () => {
  const invoke = invokeBrowserFixture;
  const model = { providerId: "fixture", id: "model" };
  const record = await createQuickRequest(
    invoke,
    "Pinnable fixture",
    model,
    null,
  );
  const id = record.task.id;
  try {
    const recent = (await listQuickRequests(invoke, true)).find(
      (entry) => entry.task.id === id,
    );
    assert.equal(
      recent.task.quickRequest.pinned,
      true,
      "recent requests are effectively pinned during their first 24 hours",
    );

    await setQuickRequestPinned(invoke, id, false);
    assert.equal(
      (await listQuickRequests(invoke)).some((entry) => entry.task.id === id),
      false,
    );
    const dismissed = (await listQuickRequests(invoke, true)).find(
      (entry) => entry.task.id === id,
    );
    assert.equal(dismissed.task.quickRequest.pinned, false);
    assert.equal(typeof dismissed.task.quickRequest.dismissedAt, "number");

    await setQuickRequestPinned(invoke, id, true);
    const restored = (await listQuickRequests(invoke)).find(
      (entry) => entry.task.id === id,
    );
    assert.equal(restored.task.quickRequest.pinned, true);
    assert.equal(restored.task.quickRequest.dismissedAt, null);
  } finally {
    await deleteQuickRequest(invoke, id);
  }
});

test("fixture creates and reopens a workspace and tool without external operations", async () => {
  const oldFetch = globalThis.fetch;
  globalThis.fetch = () => {
    throw new Error("unexpected network");
  };
  try {
    const created = await invokeBrowserFixture("workspace_create", {
      request: { name: "Fixture created", description: "Fixture" },
    });
    assert.equal(created.name, "Fixture created");
    assert.equal(
      (await invokeBrowserFixture("workspace_navigation")).workspaces.at(-1).id,
      created.id,
    );
    assert.equal(Object.hasOwn(created, "sessions"), false);
    const ticketWork = await invokeBrowserFixture("workspace_ticket_work", {
      workspaceId: created.id, filename: "example.md",
    });
    assert.deepEqual(
      await invokeBrowserFixture("opencode_session_restore", { sessionId: ticketWork.session.openCodeSessionId }),
      ticketWork.session,
    );
    assert.ok(ticketWork.session.openCodeSessionId);
    const extraSession = await invokeBrowserFixture("workspace_ticket_session_create", {
      workspaceId: created.id, filename: "example.md",
    });
    const afterCreate = await invokeBrowserFixture("workspace_ticket_work", {
      workspaceId: created.id, filename: "example.md",
    });
    assert.equal(afterCreate.session.openCodeSessionId, extraSession.openCodeSessionId);
    assert.equal(
      await invokeBrowserFixture("workspace_ticket_session_close", {
        workspaceId: created.id,
        filename: "example.md",
        sessionId: extraSession.openCodeSessionId,
      }),
      null,
    );
    assert.equal(
      (await invokeBrowserFixture("opencode_session_restore", {
        sessionId: extraSession.openCodeSessionId,
      })).openCodeSessionId,
      extraSession.openCodeSessionId,
      "unlinking a ticket session leaves its OpenCode conversation history intact",
    );
    const tools = await invokeBrowserFixture("repo_tools_list", {
      request: { ownerId: "fixture-workspace" },
    });
    assert.deepEqual(tools[0].packageScripts, ["test"]);
    assert.deepEqual(
      await invokeBrowserFixture("repo_tools_list", {
        request: { ownerId: created.id },
      }),
      [],
    );
    const tool = await invokeBrowserFixture("repo_tool_terminal_start", {
      request: { name: "test" },
    });
    assert.match(tool.terminalId, /^fixture-tool-/);
    assert.equal(
      (
        await invokeBrowserFixture("repo_tool_terminal_replay", {
          terminalId: tool.terminalId,
        })
      ).replay.length,
      1,
    );
  } finally {
    globalThis.fetch = oldFetch;
  }
});

test("created ticket fixtures stay scoped to their owning workspace", async () => {
  const created = await invokeBrowserFixture("workspace_create", {
    request: { name: "Ticket fixture scope", description: "Fixture" },
  });
  const workspaceId = created.id;
  const ticket = await createWorkspaceTicket(
    invokeBrowserFixture,
    workspaceId,
    "Scoped ticket",
    "Scoped body",
  );

  const ownerTickets = await listWorkspaceTickets(invokeBrowserFixture, workspaceId);
  const otherTickets = await listWorkspaceTickets(invokeBrowserFixture, "fixture-workspace");
  assert.equal(ownerTickets.some((item) => item.filename === ticket.ticket.filename), true);
  assert.equal(otherTickets.some((item) => item.filename === ticket.ticket.filename), false);
});

test("pull request browser fixture follows the snapshot contract", async () => {
  const opened = await invokeCommand(invokeBrowserFixture, "pull_request_browser_open");
  assert.equal(opened.state.scope, "recent");
  const candidate = opened.state.candidates[0];
  assert.ok(candidate);
  const send = action => invokeCommand(invokeBrowserFixture, "pull_request_browser_transition", { request: { browserId: opened.browserId, action } });
  const fetch = pendingToken => invokeCommand(invokeBrowserFixture, "pull_request_browser_fetch", { browserId: opened.browserId, pendingToken });
  const selected = await send({ type: "select", candidate: { workspaceId: candidate.workspaceId, repositoryId: candidate.repositoryId } });
  assert.equal(selected.pendingToken, null);
  const begin = await send({ type: "refresh" });
  assert.notEqual(begin.pendingToken, null);
  assert.equal(begin.state.loading, true);
  const loaded = await fetch(begin.pendingToken);
  assert.ok(loaded.revision > selected.state.revision);
  assert.ok(loaded.rows.length);
  const filtered = await send({ type: "filters", filters: { ...loaded.filters, state: "closed" } });
  assert.equal(filtered.state.stale, true);
  const refresh = await send({ type: "refresh" });
  const newer = await send({ type: "filters", filters: { ...loaded.filters, state: "all" } });
  assert.equal(newer.state.filters.state, "all");
  const latest = await send({ type: "refresh" });
  const superseded = await fetch(refresh.pendingToken);
  assert.equal(superseded.filters.state, "all");
  assert.equal(superseded.loading, true, "a superseded fetch must not end the newer request");
  const latestLoaded = await fetch(latest.pendingToken);
  assert.equal(latestLoaded.filters.state, "all");
  assert.deepEqual(await fetch(refresh.pendingToken), latestLoaded, "a superseded fetch must not change newer results");
  await invokeCommand(invokeBrowserFixture, "pull_request_browser_close", { browserId: opened.browserId });
  await assert.rejects(send({ type: "snapshot" }), /closed/);
});

test("pull request definition fixture lazily provisions and reads only the verified PR source", async () => {
  const opened = await invokeCommand(invokeBrowserFixture, "pull_request_browser_open");
  const candidate = opened.state.candidates[0];
  const identity = { workspaceId: candidate.workspaceId, repositoryId: candidate.repositoryId, number: 1, expectedHead: "b".repeat(40) };
  const head = await invokeCommand(invokeBrowserFixture, "pull_request_latest_head", { request: identity });
  assert.match(head, /^[a-f0-9]{40}$/);
  const checkout = await invokeCommand(invokeBrowserFixture, "pull_request_provision", { request: identity });
  assert.match(checkout, /head-[a-f0-9]{40}\/checkout$/);
  const liveReview = await invokeCommand(invokeBrowserFixture, "pull_request_review_live", { request: { ...identity, expectedBase: "a".repeat(40) } });
  assert.equal(liveReview.files[0].changeSource, "workingTree");
  await assert.rejects(
    invokeCommand(invokeBrowserFixture, "pull_request_review_live", { request: { ...identity, expectedBase: "c".repeat(40) } }),
    /unavailable or changed/,
  );
  const lookup = await invokeCommand(invokeBrowserFixture, "pull_request_possible_definitions", { request: { ...identity, name: "run" } });
  assert.equal(lookup.candidates[0].path, "src/example.js");
  const source = await invokeCommand(invokeBrowserFixture, "pull_request_source_read", { request: { ...identity, path: lookup.candidates[0].path } });
  assert.match(source.content, /function run/);
  const explanation = await invokeCommand(invokeBrowserFixture, "pull_request_explain_line", { request: { ...identity, path: "src/example.js", lineNumber: 2, selectedLine: "  return 'fixture source';", prompt: "Explain this line.", model: { providerId: "fixture", id: "model" } } });
  assert.deepEqual(explanation, { sessionId: "fixture-explanation-1-2", promptStatus: "submitted" });
  await assert.rejects(
    invokeCommand(invokeBrowserFixture, "pull_request_source_read", { request: { ...identity, repositoryId: "other", path: "src/example.js" } }),
    /unavailable or changed/,
  );
});
