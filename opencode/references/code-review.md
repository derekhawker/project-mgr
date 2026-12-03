# Code review principles

Applies to any codebase. Project instructions override where they differ.

## Minimal change

Prefer the smallest diff that delivers the outcome. Work like a surgeon: touch
only what the outcome requires.

- Don't rewrite, rename, reformat, reorder, or modernize existing code, including
  tests, that the change doesn't need. A more idiomatic form is not a reason to
  edit it. It adds review cost and risk.
- An existing test keeps its structure and style. Edit it only when the behavior
  it asserts must change, and then change only the lines that must change. Add new
  tests instead of reshaping old ones.
- No drive-by fixes, or helpers shared across unrelated call sites. Record such
  ideas as follow-ups.
- If a change forces edits to many existing lines, ask whether a different
  approach avoids them, such as keeping the old behavior available or adding an
  opt-in path. If the churn is unavoidable, isolate it in its own commit.
- Review only what the change touches. Don't flag untouched code because you would
  write it differently.

## Duplicated logic

Before accepting new logic, look for existing code that already does the job. Two
paths for one behavior (a second handler, a parallel helper, a copy with small
differences) is a finding. Prefer extending the existing path.

## Tests

For changes that add or modify tests, judge them against
[testing principles](testing.md). A test at the wrong level, a circular
assertion, or a test of configuration or of an external library is a finding.
Apply these to new and changed tests. Report an existing test at the wrong level
as a follow-up, not a required rewrite.
