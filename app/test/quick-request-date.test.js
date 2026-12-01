import assert from "node:assert/strict";
import test from "node:test";
import { formatQuickRequestDate } from "../src/views/quick-requests/quickRequestDate.js";

test("Quick Request date omits the year when it is the current year", () => {
  const now = new Date(2026, 5, 1).getTime();
  const timestamp = new Date(2026, 5, 12).getTime();
  const result = formatQuickRequestDate(timestamp, now);

  assert.equal(result.dateTime, new Date(timestamp).toISOString());
  assert.doesNotMatch(result.label, /2026/);
  assert.ok(result.label.length > 0);
});

test("Quick Request date includes a year when it is not the current year", () => {
  const now = new Date(2026, 5, 1).getTime();
  const timestamp = new Date(2025, 5, 12).getTime();
  const result = formatQuickRequestDate(timestamp, now);

  assert.equal(result.dateTime, new Date(timestamp).toISOString());
  assert.match(result.label, /2025/);
});
