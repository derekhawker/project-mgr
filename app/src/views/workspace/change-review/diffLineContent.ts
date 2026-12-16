// The renderer reports absolute file line numbers, while parsed patches retain
// only hunk lines. Map through the hunk segments instead of using that number
// as a partial-array offset.
export function getPartialDiffLineContent(fileDiff, side, lineNumber) {
  if (!Number.isInteger(lineNumber) || lineNumber < 1) return undefined;
  const isAddition = side === "additions";
  const lines = isAddition ? fileDiff?.additionLines : fileDiff?.deletionLines;
  if (!Array.isArray(lines)) return undefined;
  if (fileDiff.isPartial === false) return lines[lineNumber - 1];

  for (const hunk of fileDiff.hunks || []) {
    let fileLine = isAddition ? hunk.additionStart : hunk.deletionStart;
    for (const segment of hunk.hunkContent || []) {
      const count = segment.type === "context"
        ? segment.lines
        : isAddition ? segment.additions : segment.deletions;
      const index = isAddition ? segment.additionLineIndex : segment.deletionLineIndex;
      if (lineNumber >= fileLine && lineNumber < fileLine + count)
        return lines[index + lineNumber - fileLine];
      fileLine += count;
    }
  }
  return undefined;
}
