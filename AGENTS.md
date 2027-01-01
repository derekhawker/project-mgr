# Project Principles

## Architecture and product behavior

- For Go screens, reusable controls, workflows, async state, storage or process
  ownership, follow [Go architecture](docs/go-architecture.md).
- For Go loading UI, follow the scoped [loading-state rule](.agents/rules/go/loading-states.md).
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
  actions that could affect user data or live services. Review raw diagnostic
  output for secrets or sensitive content before sharing.
- Workspace prompts are transient, not app records. App logs must exclude prompts,
  PII, credentials, secrets, environment dumps, and process command lines.

## Code analysis

- Before exploring code structure, run `codesitter status --path . --json` against the current project or worktree root. Do not use the main checkout's index from a worktree.
- Treat `usable: true` as covering only the languages in `language_set` and `language_scope`. If the index is missing or unusable, or a language you need is absent, run a full reconciliation once: `codesitter index --path . --force --lang <comma-separated languages for this root>`. Do not fall back to grep because coverage is missing.
- Use the `codesitter` CLI (or dedicated tool when available) for code structure, symbols, definitions, references, callers, callees, importers, and file outlines. Query with an intent: `find_declarations`, `find_references`, `find_callers`, `find_callees`, `get_file_outline`, or `find_importers` (for example `codesitter query find_declarations --path . --symbol Widget --json`).
- Running status and index is setup, not analysis. If the search pattern is an identifier, declaration, call site, or type name, use CodeSitter, not `grep`/`rg`. For multiple symbols, batch them into one lookup instead of running separate commands or `rg` alternation: CLI repeat `--symbol` (`codesitter query find_declarations --path . --symbol Widget --symbol renderPage --json`), or OpenCode tool `symbols: ["Widget", "renderPage"]`. Repeat `--file`/`--module` on the CLI, or pass `files`/`modules` arrays to the tool, for related intents.
- Use `grep`/`rg` only for literal text and non-indexed material: UI copy, style values, docs/rules, configuration, external dependency source, git history, and command output or log filtering. Use CodeSitter when it can answer.
- After edits in OpenCode, do not manually reindex: the CodeSitter freshness plugin updates indexed projects automatically after successful edit/write/patch tool calls. For standalone CLI edits or other tools outside that hook, update known paths in the same turn with `codesitter index --path . --force --file <path>` and `--deleted <path>`. A stale index is not a reason to fall back to `rg` for identifiers. Run full reconciliation only when the index is missing, unusable, language coverage must change, or the changes are unknown.

## Product glossary

| Term | Definition |
| --- | --- |
| Workspace | Project tied to one repository; existing repos stay put unless the user chooses otherwise. |
| Ticket | Workspace-owned Markdown outside Git; selecting it establishes context, and **Work** opens or resumes its session. |
| Create and start work | Ticket-creation choice that starts an interactive implementation session after the user confirms the ticket. |
| Task | Retained legacy record; managed worktrees are under `<task-home>/worktrees/`. |
| Quick Request | Named, tracked work in the special workspace. |
| Quick Requests page | Full-list destination for all retained Quick Requests, distinct from the sidebar QRs list. |
| Ticket sidebar | The persistent 280px left navigation on every page and workbench tab: Create menu, Tickets/QRs control, one mode-selected list, and pinned Workspaces/Ports/Repositories/Settings destinations. |
| Workspaces tabs | The top Workspaces page control switching between **Workspaces** and **Pull requests**. |
| Workspaces toolbar | The horizontal action bar on the Workspaces tab with **New workspace** and a refresh action that reloads Workspace ticket counts and recent tickets. |
| Prompt | Text supplied to OpenCode, not a product record. Initial user text is the *original prompt*; text prepared for a new session is the *starting prompt*. |
| Interactive terminal | The user's live OpenCode or tool session, including progress, approvals, and follow-ups. |
| Live control API | Opt-in Unix-socket system for launching the preview as a no-focus native Wayland layer-shell surface on the auto-selected non-primary output and driving it through human-level actions, documented in `docs/live-gui-control.md`. |

See [UX glossary](docs/ux/glossary.md) and [screen map](docs/ux/index.md).

## Implementation

- For go-gui APIs and component guidance, consult upstream
  [llms.txt](https://github.com/go-gui-org/go-gui/blob/main/llms.txt); verify
  API details against the version pinned in `project-manager-go/go.mod`.
- For the Go preview loop and testing when needed, see
  [development](project-manager-go/README.md#development) and
  [testing and debugging](docs/go-gui-testing-debugging.md).

## Ticket work, review, and delivery

- Follow the ticket-management skill for exploration, checkpoints, and closeout.
- Delegate bounded implementation to a subagent.
  Set the goalposts and how the result will be evaluated before delegating. Let
  the subagent investigate unclear requirements and explore design on its own,
  reporting material choices instead of pausing for approval on every detail.
  The main session verifies the returned work and signs off on it.
- Maintain the [feature log](docs/feature-log.md) throughout discovery and
  delivery. Group user abilities by entry point; link connected workflows to
  notes describing their context, entry, outcome, transitions, and evidence.
  Check an ability only when the Go reproduction is implemented and verified.
  At ticket closeout, maintain the glossary above.
- Commit the candidate in the ticket worktree and verify that exact commit with
  checks appropriate to the change, testing only when needed. Use a real session
  or UI when it provides evidence tests cannot; preserve running processes and
  user data. Record the commit and result; reverify changes. Do not switch `main`
  solely for verification when the ticket checkout can provide the same evidence.
- After the user approves the work, run one code-review round on the approved
  change. Address actionable findings, revalidate, and report any that remain
  unresolved; do not schedule another review round. When tests are needed,
  delegate test writing for nontrivial work.
- After checks, squash-merge the verified worktree commit onto `main`, publish
  it, confirm clean/current, and clean up resources that are no longer needed
  (for example, the worktree). Don't push the ticket branch or create a PR.

## Testing

- Live GUI testing goes through the programmatic control system (`project-manager-go/cmd/pm-live` and `cmd/pmctl`), documented in [live GUI control](docs/live-gui-control.md). Launch with the default auto-selected non-primary no-focus layer-shell surface (never target the primary output), and drive it through `pmctl`.
- Test only when needed, using the smallest check that gives credible evidence:
  behavior changes, regressions, or unclear risk. Documentation-only or
  straightforward changes may need no tests. Do not run lint manually; the
  commit hook runs it. Keep needed tests focused and avoid full suites and
  end-to-end tests except where project delivery requires them.
- **Never run `node --test` directly or through another shell command.** Run
  plugin tests through the bounded runner:
  `npm test --prefix plugins/.opencode/plugins/<plugin> -- <test file>`.
  Do not bypass a failed test limit.
- Test UI behavior and semantics. For visual changes, inspect screenshots at
  relevant sizes and native Wayland for platform-specific appearance.
- When a color/theme/config change breaks a test asserting tokens or style
  values, delete that assertion or test; do not update it to match the new
  configuration (see `.agents/rules/testing/behavioral-tests.md`).
