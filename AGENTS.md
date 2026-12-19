# Project Principles

## Architecture and product behavior

- Put application behavior, validation, persistence, state changes, and process
  ownership in Rust. HTML/CSS/JavaScript present the UI and adapt Tauri commands.
- Follow [application workflows](docs/application-workflows.md). Before changing
  architecture, inspect how the behavior fits the existing design.
- Follow `.agents/rules/<area>/` rules whose YAML `paths` match changed files.
- Capture reusable session learnings and user corrections as scoped rules,
  including hard-won failure, race, retry, migration, or recovery lessons.
  Check for an existing rule first; keep the lesson actionable and put it in
  the narrowest matching area. Keep task history, private session content, and
  broad product requirements in tickets or docs, not rules.

## Research and safety

- Investigate the request, relevant code/docs/tests, and available diagnostics
  before asking. Resolve what evidence can settle; continue safe, independent
  work. Ask when evidence cannot settle a material decision, a user-only blocker,
  or required authorization.
- For bugs, inspect evidence without changing user data. Get authorization before
  actions that could affect user data or live services. For crash or launch
  diagnosis, follow [crash diagnostics](docs/crash-diagnostics.md); review raw
  output for secrets or sensitive content before sharing.
- Workspace prompts are transient, not app records. Log send failures only to
  Tauri's `app_log_dir()/application.log`, with session/error metadata—never the
  prompt. App logs must exclude prompts, PII, credentials, secrets, environment
  dumps, and process command lines.
- For frontend command failures, `window.appDiagnostics()` or `agent-browser
  console` provides bounded in-memory command names and categories. It resets on
  reload and does not cover pre-startup failures; inspect other output carefully.

## Terms

- **Workspace:** project tied to one repository; existing repos stay put unless
  the user chooses otherwise.
- **Ticket:** Workspace-owned Markdown outside Git; selecting it establishes
  context, and **Work** opens or resumes its session.
- **Task:** retained legacy record; managed worktrees are under
  `<task-home>/worktrees/`.
- **Quick Request:** named, tracked work in the special workspace.
- **Prompt:** text supplied to OpenCode, not a product record. Initial user text
  is the *original prompt*; text prepared for a new session is the *starting
  prompt*.
- **Interactive terminal:** the user's live OpenCode or tool session, including
  progress, approvals, and follow-ups.

See [UX glossary](docs/ux/glossary.md) and [screen map](docs/ux/index.md).

## Implementation

- Default user-facing Tauri commands to async orchestration; run blocking Rust
  work on a bounded blocking executor. Exceptions are UI-thread work and
  measured, frequent lightweight commands.
- For performance-sensitive Rust/Tauri work, see
  [performance pitfalls](docs/performance-pitfalls.md).
- Preserve the running `npm run live --prefix app` runtime. Frontend changes
  should hot-reload; do not restart it or its app unless required, and explain
  why first.
- Follow [frontend organization](app/README.md#frontend-organization) when
  adding or moving frontend files. Codesitter indexes stay separate: `app/`
  (`js,ts,tsx`) and `app/src-tauri/` (`rust`); generated `target/` is skipped.

## Ticket work, review, and delivery

- Follow the ticket-management skill. For a draft, explore before asking for a
  complete spec; define a checkable outcome as evidence emerges.
- Use OpenCode's worktree tools and branch for each ticket; move the session
  there before edits. Never implement on `main`. Reuse the ticket checkout and
  incorporate current `main` before delivery; preserve user changes.
- Commit the candidate in the ticket worktree and verify that exact commit with
  focused checks appropriate to the change. Use a real session or UI when it
  provides evidence tests cannot; preserve running processes and user data.
  Record the commit and result; reverify changes. Do not switch `main` solely
  for verification when the ticket checkout can provide the same evidence.
- After verification, run the code-review agent. For all but the simplest
  work, delegate test writing. Address actionable findings; report any that
  remain unresolved rather than treating review as complete.
- After checks, squash-merge to `main`, publish it, confirm clean/current, and
  remove the worktree and branch. Don't push the ticket branch or create a PR;
  exceptions to the `main` restriction need direct permission.

## Testing

- Run only focused tests. Do not run lint manually; the commit hook runs it.
  Avoid full suites and end-to-end tests except where project delivery requires
  them. Do not test through Tauri command handlers or span frontend/backend
  boundaries.
- **Never run `node --test` directly or through another shell command.** Use the
  bounded runner: `npm test --prefix app -- <selected test files>`. For plugins,
  use `npm test --prefix plugins/.opencode/plugins/<plugin> -- <test file>`.
  Do not bypass a failed test limit.
- CSS is configuration: don't test CSS files, selectors, computed styles, or
  layout measurements. Test UI semantics. For visual changes, inspect screenshots
  at relevant sizes; use computed styles only to diagnose mismatches and native
  Wayland for platform-specific appearance. Live build provides mock integration.
