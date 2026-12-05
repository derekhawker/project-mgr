import assert from "node:assert/strict";
import { test } from "vitest";
import { withProposalProgress } from "../src/services/proposalProgress.ts";

function deferred() {
  let resolve, reject;
  const promise = new Promise((res, rej) => { resolve = res; reject = rej; });
  return { promise, resolve, reject };
}

function listener() {
  let callback;
  let unlistens = 0;
  const listen = async (name, handler) => {
    assert.equal(name, "ticket-proposal-progress");
    callback = handler;
    return () => { unlistens++; };
  };
  return {
    listen,
    emit: (payload) => callback({ payload }),
    get registered() { return Boolean(callback); },
    get unlistens() { return unlistens; },
  };
}

test("subscribes before dispatch, delivers matching IDs only, and ignores events after success", async () => {
  const events = listener();
  const delivered = [];
  let id;
  const result = await withProposalProgress(events.listen, async (requestId) => {
    assert.equal(events.registered, true);
    id = requestId;
    assert.ok(id);
    events.emit({ requestId: "unrelated", tool: "other" });
    events.emit({ requestId: id, tool: "websearch" });
    return "done";
  }, (event) => delivered.push(event));
  assert.equal(result, "done");
  assert.deepEqual(delivered, [{ requestId: id, tool: "websearch" }]);
  assert.equal(events.unlistens, 1);
  events.emit({ requestId: id, tool: "late" });
  assert.equal(delivered.length, 1);
  assert.equal(events.unlistens, 1);
});

test("command failure unsubscribes once and ignores late events", async () => {
  const events = listener();
  const delivered = [];
  let id;
  await assert.rejects(withProposalProgress(events.listen, async (requestId) => {
    id = requestId;
    throw new Error("waiting for interactive input");
  }, (event) => delivered.push(event)), /waiting for interactive input/);
  assert.equal(events.unlistens, 1);
  events.emit({ requestId: id, tool: "late" });
  assert.deepEqual(delivered, []);
});

test("abort during a pending run unsubscribes once and suppresses subsequent events", async () => {
  const events = listener();
  const controller = new AbortController();
  const pending = deferred();
  const started = deferred();
  const delivered = [];
  const result = withProposalProgress(events.listen, (id) => {
    started.resolve(id);
    return pending.promise;
  }, (event) => delivered.push(event), controller.signal);
  const id = await started.promise;
  controller.abort();
  assert.equal(events.unlistens, 1);
  events.emit({ requestId: id, tool: "late" });
  pending.resolve("done");
  assert.equal(await result, "done");
  assert.equal(events.unlistens, 1);
  assert.deepEqual(delivered, []);
});

test("abort before asynchronous listener registration completes prevents dispatch and cleans up", async () => {
  const registration = deferred();
  const controller = new AbortController();
  let callback, runs = 0, unlistens = 0;
  const result = withProposalProgress((name, handler) => {
    assert.equal(name, "ticket-proposal-progress");
    callback = handler;
    return registration.promise;
  }, () => { runs++; }, () => assert.fail("aborted event delivered"), controller.signal);
  controller.abort();
  registration.resolve(() => { unlistens++; });
  await assert.rejects(result, /cancelled/i);
  assert.equal(runs, 0);
  assert.equal(unlistens, 1);
  callback({ payload: { requestId: "stale", tool: "websearch" } });
  assert.equal(unlistens, 1);
});
