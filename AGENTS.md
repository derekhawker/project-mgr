# Project Principles

- For UI component boundaries, app-specific abstractions, and component styling, follow [UI component design](.agents/skills/ui-component-design/SKILL.md).
- **Give coherent UI elements clear component boundaries.** Extract an element when separating its presentation or interaction makes the surrounding screen easier to understand or change. Reuse an existing component when it fits. Put product-neutral components in `app/packages/ui-lib/` and application-specific components in `app/src/components/` or beside their screen. Keep product behavior out of the UI library.
- Put application behavior, validation, state changes, persistence, and process ownership in Rust. Keep raw HTML/CSS/JavaScript as presentation and a Tauri-command adapter.
- Read `docs/application-workflows.md` before changing product behavior.
- Workspace/task prompts are transient inputs, never application database/file records. Log their send failures to Tauri's OS-specific `app_log_dir()/application.log` with session/error metadata only; do not write prompt contents to logs.
- Application-owned logs must contain only necessary diagnostic metadata; never log prompts, PII, credentials, secrets, environment dumps, or process command lines. Review raw diagnostic output for sensitive content before sharing it. See [crash diagnostics](docs/crash-diagnostics.md) for live-run log locations and coverage.

## Scoped Rules

- Read rules under `.agents/rules/<area>/` whose YAML `paths` match the files being changed; the areas are UI, Tauri interface, Rust, OpenCode, and SQL.
- Add or update a scoped rule when implementation exposes a reusable invariant or a hard-won failure, retry, race, migration, or recovery lesson that future work would otherwise miss.
- Put each rule in the narrowest matching area, and write it as a concise, searchable action or invariant with its triggering condition; link to a test when that makes the lesson verifiable.
- Keep task steps, activity history, and broad product requirements in their proper ticket or documentation instead of duplicating them in agent rules.

## Bug Discussions

- **When diagnosing a crash, launch failure, or unexplained runtime behavior, follow [Find the relevant live-run log](docs/crash-diagnostics.md#find-the-relevant-live-run-log) before drawing conclusions from logs.** Match the affected worktree and incident time; use the native PID marker when a coredump PID is available.
- When a bug is discussed, first inspect the reported context and accessible evidence, including relevant logs and errors, without changing user data. Confirm only the material unknowns with the user before relying on assumptions or making changes: for UI bugs, the screen or interaction area, preconditions, reproduction steps, and expected versus actual behavior. Preserve safety and obtain authorization before operations that could affect user data or live services.
- For native initial-prompt failures, inspect Tauri's `app_log_dir()/application.log`: on Linux, `${XDG_DATA_HOME:-$HOME/.local/share}/dev.opencode.projectmgr/logs/application.log`; on macOS, `~/Library/Logs/dev.opencode.projectmgr/application.log`; on Windows, `%LOCALAPPDATA%\dev.opencode.projectmgr\logs\application.log`. An application directory override changes the location to `<override>/logs/application.log`. The file may not exist until a failure is logged; inspect terminal stderr and the UI error too. Never copy prompts, credentials, or other secrets into reports or logs.
- For frontend command failures, inspect `window.appDiagnostics()` in the browser/WebView developer console, or `agent-browser console` in the mock browser. These bounded, in-memory records contain command names and categories only and reset on reload; they do not cover failures before frontend startup. UI and other console/stderr messages may contain sensitive details, so review before sharing.

## UX Terms

- For UI names and locations, consult `docs/ux/glossary.md` and the screen map in `docs/ux/index.md` before asking the user to identify an area.
- **Workspace:** A project grouping coupled to one repository. Existing repositories stay where they are unless the user explicitly chooses otherwise. The ticket-first transition and its remaining proof are tracked in `docs/workspace-ticket-workflow-proposal.md`.
- **Ticket:** A Workspace-owned Markdown work record outside Git. Selecting it establishes context; **Work** opens or resumes its OpenCode session.
- **Task:** A retained legacy record, distinct from a Workspace ticket; managed legacy worktrees live under `<task-home>/worktrees/`.
- **Quick Request:** A named one-off tracked item under the special Quick Requests workspace. It is important work with its own status and lifecycle, not a generic label for a user's text or an OpenCode interaction.
- **Prompt:** Text supplied to OpenCode. The initial user text is the **original prompt**; text prepared for a new session is the **starting prompt**. A prompt is not a product record.
- **Interactive terminal:** The user's live interface to an OpenCode session or interactive tool process. Users watch progress and handle follow-ups, approvals, input, and changes there. The terminal is not an app-rendered transcript or a background-only process.

## Implementation

- Default user-facing Tauri backend commands to async orchestration. Put blocking Rust work on a bounded blocking executor. Make explicit exceptions for UI-thread operations and measured, high-frequency lightweight commands.
- For performance-sensitive Rust/Tauri changes or slow/unresponsive UI reports, consult [Performance Pitfalls and Safe Patterns](docs/performance-pitfalls.md).
- Treat `npm run live --prefix app` as a persistent, user-owned development runtime: reuse it and let frontend changes hot-reload. Preserve its launch script and running process; restart or change either only when the work requires it, and explain why first.
- When adding or moving frontend files, follow [frontend organization and naming](app/README.md#frontend-organization): colocate screen code in `app/src/views/<area>/`, use exact-name PascalCase component files, and keep plain JavaScript modules camelCase.
- Before implementation, understand how the intended behavior could work end to end within the current architecture. Identify whether the feature extends an existing feature or calls for a different organization of code. Refine this understanding as implementation reveals more.

## Code Indexing

- When using Codesitter in this repository, keep the frontend and Rust indexes separate: index `app/` with `--lang js,ts,tsx`, and `app/src-tauri/` with `--lang rust`. These are distinct project roots, each with its own `.codesitter` index; run queries against the matching root and use file paths relative to that root. `app/` is the frontend root because it includes its source, tests, and HTML entry point; `app/src-tauri/` is the Rust root. Codesitter skips generated `target/` directories.

## Review and testing

- After final manual verification passes and before completing or delivering the ticket, run the code-review agent in a subagent. Do not run it after every small change; treat it as the final review gate.
- For all but the simplest tasks, delegate test writing to the tester agent in a subagent.
- Address both agents' findings before proceeding; report any finding left unresolved.

## Final manual verification

- Manual verification is a precondition for completing a ticket, not a requirement after every development step. Finish implementation and relevant automated checks in the ticket worktree first; then verify the final committed candidate before marking the ticket complete.
- Run final manual verification proactively in the main worktree; do not wait for the user to ask where to test. The sequence is: finish implementation and automated checks in the ticket worktree, commit the candidate on its ticket branch, confirm main is clean, then check out that exact commit in main in detached HEAD state. This validation commit is part of approved ticket work, not ticket closeout or publishing; do not ask for separate commit approval. Never implement or commit from main.
- Use the main worktree as the single, serialized manual-verification lane. Keep the existing `npm run live --prefix app` runtime and native app running; checking out the candidate there is the intended way to let frontend changes hot-reload. Use the app's normal reload/navigation behavior. Existing OpenCode sessions or child processes are not by themselves a reason to stop verification: preserve them, and do not restart or close the app or sessions to refresh the UI.
- At final verification time, identify worktrees with `git worktree list`. If working in a ticket worktree, locate main and confirm it is clean before changing its checkout. Check out the exact candidate commit detached; never check out the ticket branch, which is already in use by its worktree. If main is dirty, inspect and preserve its changes; ask before proceeding only if switching would affect them. If the normal live runtime cannot show the candidate after its ordinary reload, stop and report that blocker rather than restarting it or switching to another verification lane.
- Do not implement or commit from the main worktree. Record the candidate commit and manual verification results in the ticket. If the candidate changes after verification, verify the new final candidate before completing the ticket.

## Delivery

- Keep a dedicated branch and worktree for each ticket; multiple ticket worktrees may remain open. Do all implementation and revisions in the ticket worktree.
- Before delivery, ensure the latest changes from `main` are incorporated.
- Do not implement or commit from main, except the delivery squash-merge commit. For ticket work, do not create pull requests or push the ticket branch. After required checks and final manual verification pass, squash-merge the ticket into `main` as a single commit, publish `main`, verify the main worktree is clean and up to date, confirm no undelivered changes remain in the ticket worktree or branch, then force-remove the ticket worktree and local branch.
- Clarification: the user may explicitly authorize a one-off exception to the `main` restriction; proceed only when they give direct permission for that specific action.

## Testing
- Do not run lint manually; the commit hook runs it and reports failures.
- Do not run an entire test suite manually. Consider the scope of the changes and run only relevant, focused tests; the main-branch commit hook runs the full app suite automatically during ticket delivery.
- CSS is configuration, not application behavior: do not add automated tests
  that read CSS files or assert selectors, declarations, computed styles, or
  layout measurements. Test UI semantics and interaction. For visual changes,
  run the app in a browser, capture and inspect screenshots at relevant window
  sizes, and use computed styles only to diagnose a mismatch; use native Wayland
  for final platform-specific appearance checks.
- **NEVER run `node --test` directly or through another shell command in this repository. A runaway test can exhaust RAM and swap and kill the user's session.** For focused app tests, use the bounded runner with selected files, for example `npm test --prefix app -- test/ui-dom.vitest.test.js test/navigation-dom.vitest.test.js`; for a named test, add `--name='pattern'` (a regular expression). Paths can also start with `app/`. Tests run in hard-limited Linux systemd scopes; Vitest files can share a scope. For focused plugin tests, use `npm test --prefix plugins/.opencode/plugins/agent-loop -- filename.test.js` or `npm test --prefix plugins/.opencode/plugins/agent-loop-model-gate -- filename.test.js`; use `-- --name='pattern'` to filter by name. Do not bypass or disable the limit if it fails; stop and report the problem.
- Avoid end-to-end tests; their cost is not justified.
- Test application behavior below the Tauri command-handler layer. Do not call Tauri handlers from tests, since that duplicates framework testing.
- Keep frontend and backend tests within their respective boundaries; do not add tests that span both sides.

### Integration testing
- `npm run live --prefix app` automatically starts `npm run dev`, which provides the mocked integration environment used for integration testing.

## References

### Scoped rules

- [UI](.agents/rules/ui/) — presentation and components.
- [Tauri interface](.agents/rules/tauri-interface/) — commands and events.
- [Rust](.agents/rules/rust/) — backend behavior.
- [OpenCode](.agents/rules/opencode/) — sessions and plugins.
- [SQL](.agents/rules/sql/) — schema and persistence.
