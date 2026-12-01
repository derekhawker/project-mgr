import assert from "node:assert/strict";
import test from "node:test";
import { filterQuickRequests } from "../src/views/quick-requests/quickRequestSearch.js";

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
