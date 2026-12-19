---
name: codesitter-analysis
description: For code structure, definitions, references, callers, callees, importers, or impact analysis, use the dedicated CodeSitter tool before grep or glob; reuse its index and fall back when it cannot answer.
---

# Code analysis with CodeSitter

For code structure and symbol usage, call the dedicated `codesitter` OpenCode
tool before `grep` or `glob`. Do not shell out to the CodeSitter CLI when the
tool is available. Search directly for literal strings, comments, filenames,
configuration, and non-code assets. Read matching source to confirm context.

## Workflow

1. Use the current project/worktree root. Call `codesitter` with
   `action: "status"` to check the existing index and its language coverage.
2. If the index is usable and covers the languages needed, query it. Example:
   `codesitter({ action: "query", intent: "find_declarations", symbol: "Widget" })`.
   Do not reindex just because a new session started.
3. If the index is missing or unusable, or its language scope needs to change,
   call `codesitter` with `action: "index", force: true` and the complete
   language set needed for that project root.
4. After known edits, call `codesitter` with `action: "index", force: true`,
   `files` containing every changed path, and `deletedFiles` containing every
   removed path. Targeted updates check only the supplied paths. If freshness
   drift exists but paths are unknown and complete freshness matters, run full
   reconciliation instead.

Status checks filesystem metadata and can miss same-size edits with preserved
modification times; full reconciliation hashes files. If CodeSitter is
unavailable, locked, or cannot answer, use text search and direct reads. Do not
remove locks without establishing they are stale.

## Queries

Use `action: "query"` with one of these intents:

| Intent | Argument | Use |
| --- | --- | --- |
| `find_declarations` | `symbol` | Definitions and declarations |
| `find_references` | `symbol` | Name references |
| `find_callers` | `symbol` | Potential callers |
| `find_callees` | `symbol` | Potential callees |
| `get_file_outline` | `file` | File symbols |
| `find_importers` | `module` | Potential importers |

Results default to 20; `limit` accepts 1–200. Check `has_more` and coverage
warnings before treating results as complete. Relationships are heuristic, not
compiler-resolved: references and most importers are text matches that can
include comments, strings, and declarations; call targets use name matching.
Verify ambiguous matches and use text search or direct reads to fill gaps.
