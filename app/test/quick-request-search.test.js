import assert from "node:assert/strict";
import test from "node:test";
import { filterQuickRequests } from "../src/views/quick-requests/quickRequestSearch.ts";
import { quickRequestTitle } from "../src/views/quick-requests/quickRequestTitle.ts";

const records = [
  {
    task: { id: "one", name: "Compare APIs" },
    prompt: "Compare API approaches",
  },
  {
    task: { id: "two", name: "Review update" },
    prompt: "Review dependency update",
  },
  { task: { id: "three", name: "Untitled" }, prompt: null },
];

test("Quick Request search uses a trimmed, case-insensitive literal substring of the title", () => {
  assert.deepEqual(filterQuickRequests(records, "  API  "), [records[0]]);
  assert.deepEqual(filterQuickRequests(records, "API.*"), []);
  assert.deepEqual(filterQuickRequests(records, "   "), records);
  assert.deepEqual(filterQuickRequests(records, "dependency"), []);
});

test("Quick Request search matches the title when the prompt is unavailable", () => {
  assert.deepEqual(filterQuickRequests(records, "untitled"), [records[2]]);
});

test("generic legacy titles use a short prompt-derived title for display and search", () => {
  const legacy = {
    task: { id: "legacy", name: "Quick Request" },
    prompt:
      "Investigate repeated tool failures and identify why the OpenCode agent stops before finishing all ticket tasks.",
  };

  assert.equal(
    quickRequestTitle(legacy),
    "Investigate repeated tool failures and identify why the OpenCode agent stops before finishing all",
  );
  assert.equal(quickRequestTitle(legacy).split(/\s+/u).length, 14);
  assert.deepEqual(filterQuickRequests([legacy], "repeated tool failures"), [
    legacy,
  ]);
  assert.deepEqual(filterQuickRequests([legacy], "unmatched suffix"), []);
});
