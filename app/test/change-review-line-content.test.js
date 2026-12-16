import test from "node:test";
import assert from "node:assert/strict";
import { getPartialDiffLineContent } from "../src/views/workspace/change-review/diffLineContent.ts";

const diff = {
  isPartial: true,
  additionLines: ["context 1", "new 100", "context 101", "new 200"],
  deletionLines: ["old 1", "context 1", "old 200"],
  hunks: [
    {
      additionStart: 1, deletionStart: 1,
      hunkContent: [
        { type: "context", lines: 1, additionLineIndex: 0, deletionLineIndex: 1 },
        { type: "change", additions: 1, additionLineIndex: 1, deletions: 1, deletionLineIndex: 0 },
      ],
    },
    {
      additionStart: 101, deletionStart: 200,
      hunkContent: [
        { type: "context", lines: 1, additionLineIndex: 2, deletionLineIndex: 2 },
        { type: "change", additions: 1, additionLineIndex: 3, deletions: 0, deletionLineIndex: 3 },
      ],
    },
  ],
};

test("partial patch lines map absolute line numbers through multiple hunks", () => {
  // Split and unified views both report file line numbers, never rendered row indexes.
  assert.equal(getPartialDiffLineContent(diff, "additions", 100), undefined);
  assert.equal(getPartialDiffLineContent(diff, "additions", 101), "context 101");
  assert.equal(getPartialDiffLineContent(diff, "additions", 102), "new 200");
  assert.equal(getPartialDiffLineContent(diff, "deletions", 200), "old 200");
});

test("complete file contents use absolute line offsets", () => {
  assert.equal(getPartialDiffLineContent({ isPartial: false, additionLines: Array(100).fill("x") }, "additions", 100), "x");
});
