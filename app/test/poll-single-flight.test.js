import assert from "node:assert/strict";
import test from "node:test";
import { createPollSingleFlight } from "../src/views/workspace/sessions/pollSingleFlight.ts";

function deferred() {
  let resolve;
  const promise = new Promise((done) => (resolve = done));
  return { promise, resolve };
}

test("poll single-flight drops overlapping polls and allows the next cadence", async () => {
  const pending = deferred();
  let calls = 0;
  const poll = createPollSingleFlight(() => {
    calls += 1;
    return pending.promise;
  });

  const first = poll();
  assert.equal(poll(), undefined);
  assert.equal(calls, 1);

  pending.resolve();
  await first;
  await poll();
  assert.equal(calls, 2);
});

test("poll single-flight releases its guard after rejection", async () => {
  let calls = 0;
  const poll = createPollSingleFlight(() => {
    calls += 1;
    return calls === 1 ? Promise.reject(new Error("temporary")) : undefined;
  });

  await assert.rejects(poll(), /temporary/);
  await poll();
  assert.equal(calls, 2);
});
