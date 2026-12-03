import assert from "node:assert/strict";
import test from "node:test";
import { groupQuickRequests } from "../src/views/quick-requests/quickRequestGroups.ts";

const DAY_MS = 24 * 60 * 60 * 1000;
const now = 10_000 * DAY_MS;

function record(id, age) {
  return {
    task: {
      id,
      createdAt: now - age,
      quickRequest: { createdAt: now - age },
    },
  };
}

test("Quick Requests are newest-first in mutually exclusive rolling age groups", () => {
  const twoDays = record("two-days", 2 * DAY_MS);
  const sevenDays = record("seven-days", 7 * DAY_MS);
  const groups = groupQuickRequests(
    [record("older", 8 * DAY_MS), sevenDays, record("newest", DAY_MS), twoDays],
    now,
  );

  assert.deepEqual(
    groups.map(({ label, records }) => [
      label,
      records.map(({ task }) => task.id),
    ]),
    [
      ["Last 48 hours", ["newest", "two-days"]],
      ["Last 7 days", ["seven-days"]],
      ["Older", ["older"]],
    ],
  );
});

test("empty groups are retained", () => {
  const groups = groupQuickRequests([record("recent", DAY_MS)], now);
  assert.deepEqual(
    groups.map(({ label, records }) => [label, records.length]),
    [
      ["Last 48 hours", 1],
      ["Last 7 days", 0],
      ["Older", 0],
    ],
  );
});

test("rolling windows include exact boundaries and order records newest first", () => {
  const groups = groupQuickRequests(
    [
      record("just-over-seven", 7 * DAY_MS + 1),
      record("exactly-seven", 7 * DAY_MS),
      record("just-over-48-hours", 2 * DAY_MS + 1),
      record("exactly-48-hours", 2 * DAY_MS),
      record("now", 0),
    ],
    now,
  );

  assert.deepEqual(
    groups.map(({ records }) => records.map(({ task }) => task.id)),
    [
      ["now", "exactly-48-hours"],
      ["just-over-48-hours", "exactly-seven"],
      ["just-over-seven"],
    ],
  );
});
