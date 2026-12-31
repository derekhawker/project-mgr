---
name: codesitter-analysis
description: For code structure, definitions, references, callers, callees, importers, or impact analysis, use the dedicated CodeSitter tool before grep or glob; reuse its index and fall back when it cannot answer.
---

# Code analysis with CodeSitter

For code structure and symbol usage, use the `codesitter` CLI (or the dedicated
`codesitter` OpenCode tool when available) over `grep` or `rg`. Prefer CodeSitter
before any text search for code structure. Search directly with `grep`/`glob`
only for literal strings, comments, filenames, configuration, non-code assets,
or when CodeSitter cannot answer. Read matching source to confirm context.

If the pattern is an identifier, declaration, call site, or type name, use a
CodeSitter query rather than `rg`. Batch several symbols into one lookup
instead of running separate commands or `rg` alternation:

- CLI: repeat `--symbol` (also repeat `--file` or `--module` for other intents).
- OpenCode tool: pass `symbols: [...]` (also `files`/`modules` arrays).

`rg "foo\("` and `rg "func foo"` are not substitutes for references or
declarations. Status and indexing are setup; stale coverage does not justify
falling back to `rg`.

## Workflow

1. Use the current project/worktree root. Run
   `codesitter status --path . --json` to check the existing index and its
   language coverage. `usable: true` means usable only for the languages in
   `language_set` and `language_scope`.
2. If the index is usable and covers the languages needed, query it. Batch
   multiple symbols in one lookup:
   - CLI: `codesitter query find_declarations --path . --symbol Widget --symbol renderPage --json`
   - Tool: `action: "query", intent: "find_declarations", symbols: ["Widget", "renderPage"]`
   Results carry a `query` field and `meta.queries` lists per-operand
   completeness; `--limit` applies per operand. Do not reindex just because a
   new session started.
3. If the index is missing or unusable, or its language scope needs to change,
   run `codesitter index --path . --force --lang <comma-separated languages>`
   with the complete language set needed for that project root.
4. In OpenCode, the CodeSitter freshness plugin runs targeted updates after
   successful edit/write/patch calls, so do not spend a turn manually reindexing
   after `edit`/`write`/`apply_patch`. For standalone CLI edits or other tools
   outside that hook, run `codesitter index --path . --force --file <path> ...`
   with every changed path, and `--deleted <path>` for every removed path.
   Targeted updates check only the supplied paths. If freshness drift exists but
   paths are unknown and complete freshness matters, run full reconciliation
   instead.

Status checks filesystem metadata and can miss same-size edits with preserved
modification times; full reconciliation hashes files. If CodeSitter is
unavailable, locked, or cannot answer, use text search and direct reads. Do not
remove locks without establishing they are stale.

## Queries

Use `codesitter query <intent>` (or `action: "query"` with the tool) and one of
these intents:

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
