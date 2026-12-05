import assert from "node:assert/strict";
import { test } from "vitest";
import { createComponent } from "solid-js";
import { render } from "solid-js/web";
import { proposeTicketBatch } from "../src/services/workspaceTicketBatch.ts";
import { CreateTicketsModal } from "../src/views/workspace/tickets/CreateTicketsModal.tsx";

const tick = () => new Promise((resolve) => setTimeout(resolve, 0));
const button = (host, label) => [...host.querySelectorAll("button")].find((item) => item.textContent.trim() === label);
const rows = (host) => [...host.querySelectorAll('[aria-label="Preparing tickets"] li')].map((row) => row.textContent.trim());
const emit = (progress, callId, tool, status = "started") => progress({ callId, tool, status, detail: "PRIVATE TOOL INPUT" });

function setup() {
  const attempts = [];
  const host = document.createElement("div");
  document.body.append(host);
  const dispose = render(() => createComponent(CreateTicketsModal, {
    workspaceId: () => "workspace",
    onProposeBatch: (idea, workspace, progress, signal) => {
      let resolve, reject;
      const pending = new Promise((res, rej) => { resolve = res; reject = rej; });
      const invoke = (command, args) => {
        attempts.push({ command, args, progress, signal, resolve, reject });
        return pending;
      };
      return proposeTicketBatch(invoke, workspace, idea, true, false, `request-${attempts.length + 1}`);
    },
  }), host);
  const open = () => button(host, "Create multiple tickets…").click();
  const submit = (text = "Capture both tasks") => {
    const input = host.querySelector("textarea");
    input.value = text;
    input.dispatchEvent(new Event("input", { bubbles: true }));
    button(host, "Review proposals").click();
  };
  return { host, attempts, open, submit, cleanup: () => { dispose(); host.remove(); } };
}

test("preparation shows a rolling four tool calls above the prompt and updates each call in place", async () => {
  const view = setup();
  try {
    view.open(); view.submit();
    const { host, attempts } = view;
    const attempt = attempts[0];
    assert.equal(attempt.command, "workspace_ticket_proposal_batch");
    assert.equal(attempt.args.request.requestId, "request-1");
    const status = host.querySelector('[aria-label="Preparing tickets"]');
    assert.ok(status);
    assert.ok(status.compareDocumentPosition(host.querySelector("textarea")) & Node.DOCUMENT_POSITION_FOLLOWING);
    assert.deepEqual(rows(host), []);
    emit(attempt.progress, "hidden-1", "skill");
    emit(attempt.progress, "hidden-2", "READ");
    emit(attempt.progress, "hidden-3", "assistant prose with spaces");
    assert.deepEqual(rows(host), []);
    for (const [id, tool] of [["1", "websearch"], ["2", "webfetch"], ["3", "glob"], ["4", "grep"]]) emit(attempt.progress, id, tool);
    assert.deepEqual(rows(host), ["websearchRunning", "webfetchRunning", "globRunning", "grepRunning"]);
    emit(attempt.progress, "2", "webfetch", "completed");
    assert.deepEqual(rows(host), ["websearchRunning", "webfetchCompleted", "globRunning", "grepRunning"]);
    emit(attempt.progress, "5", "codesitter");
    emit(attempt.progress, "3", "glob", "failed");
    assert.deepEqual(rows(host), ["webfetchCompleted", "globFailed", "grepRunning", "codesitterRunning"]);
    assert.doesNotMatch(status.textContent, /PRIVATE TOOL INPUT|assistant prose|skill|READ/);
    attempt.resolve({ status: "success", tickets: [{ title: "First", body: "Body" }] });
    await tick();
    assert.equal(host.querySelector('[aria-label="Preparing tickets"]'), null);
    assert.equal(attempt.signal.aborted, true);
    assert.equal(host.querySelector("#batch-title-0").value, "First");
  } finally { view.cleanup(); }
});

test("pending-input errors preserve the prompt; retry and reopen reject old activity and teardown aborts", async () => {
  const view = setup();
  try {
    view.open(); view.submit("Investigate the source");
    const first = view.attempts[0];
    emit(first.progress, "1", "websearch");
    first.reject(new Error("OpenCode is waiting for interactive input. Session ID: ses_retained"));
    await tick();
    assert.match(view.host.textContent, /waiting for interactive input.*ses_retained/s);
    assert.equal(view.host.querySelector("textarea").value, "Investigate the source");
    assert.equal(first.signal.aborted, true);
    button(view.host, "Review proposals").click();
    const second = view.attempts[1];
    emit(first.progress, "old", "stale_tool");
    emit(second.progress, "new", "webfetch");
    assert.deepEqual(rows(view.host), ["webfetchRunning"]);
    second.reject(new Error("Unavailable"));
    await tick();
    button(view.host, "Cancel").click();
    view.open(); view.submit("Try again");
    const third = view.attempts[2];
    emit(second.progress, "old", "stale_tool");
    assert.deepEqual(rows(view.host), []);
    view.cleanup();
    assert.equal(third.signal.aborted, true);
    emit(third.progress, "late", "websearch");
  } finally { view.cleanup(); }
});

test("late and repeated status events do not resurrect an evicted call", () => {
  const view = setup();
  try {
    view.open(); view.submit();
    const { progress } = view.attempts[0];
    for (const [id, tool] of [["1", "websearch"], ["2", "webfetch"], ["3", "glob"], ["4", "grep"], ["5", "codesitter"]]) emit(progress, id, tool);
    emit(progress, "2", "webfetch", "completed");
    emit(progress, "2", "webfetch", "completed");
    assert.deepEqual(rows(view.host), ["webfetchCompleted", "globRunning", "grepRunning", "codesitterRunning"]);
    emit(progress, "1", "websearch", "completed");
    emit(progress, "1", "websearch", "completed");
    assert.deepEqual(rows(view.host), ["webfetchCompleted", "globRunning", "grepRunning", "codesitterRunning"]);
  } finally { view.cleanup(); }
});
