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

## Product glossary

| Term | Definition |
| --- | --- |
| Workspace | Project tied to one repository; existing repos stay put unless the user chooses otherwise. |
| Ticket | Workspace-owned Markdown outside Git; selecting it establishes context, and **Work** opens or resumes its session. |
| Create and start work | Ticket-creation choice that starts an interactive implementation session after the user confirms the ticket. |
| Task | Retained legacy record; managed worktrees are under `<task-home>/worktrees/`. |
| Quick Request | Named, tracked work in the special workspace. |
| Quick Requests page | Full-list destination for all retained Quick Requests, distinct from recent navigation. |
| Navigation rail | The far-left collapsible application menu: short destination labels by default, expanding to icons with full labels. |
| Workspaces toolbar | The horizontal action bar at the top of the Workspaces page with **New workspace** and a refresh action that reloads Workspace ticket counts and recent tickets. |
| Prompt | Text supplied to OpenCode, not a product record. Initial user text is the *original prompt*; text prepared for a new session is the *starting prompt*. |
| Interactive terminal | The user's live OpenCode or tool session, including progress, approvals, and follow-ups. |

See [UX glossary](docs/ux/glossary.md) and [screen map](docs/ux/index.md).

## Implementation

- For go-gui APIs and component guidance, consult upstream
  [llms.txt](https://github.com/go-gui-org/go-gui/blob/main/llms.txt); verify
  API details against the version pinned in `project-manager-go/go.mod`.
- For the Go preview loop and post-review tests, see
  [development](project-manager-go/README.md#development) and
  [testing and debugging](docs/go-gui-testing-debugging.md).
- Keep at most one Go app preview running. Stop the exact preview process you
  started before launching a replacement; never stop the user's Tauri runtime.
- Preserve the running Tauri runtime; do not restart it or its app unless
  required, and explain why first.

## Ticket work, review, and delivery

- Follow the ticket-management skill for exploration, checkpoints, and closeout.
- Delegate bounded implementation to a cheaper subagent (prefer a Luna model).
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
  focused checks appropriate to the change. Use a real session or UI when it
  provides evidence tests cannot; preserve running processes and user data.
  Record the commit and result; reverify changes. Do not switch `main` solely
  for verification when the ticket checkout can provide the same evidence.
- After verification, run the code-review agent. For all but the simplest
  work, delegate test writing. Address actionable findings; report any that
  remain unresolved rather than treating review as complete.
- After checks, squash-merge the verified worktree commit onto `main`, publish
  it, confirm clean/current, and clean up resources that are no longer needed
  (for example, the worktree). Don't push the ticket branch or create a PR.

## Testing

- Run only focused tests. Do not run lint manually; the commit hook runs it.
  Avoid full suites and end-to-end tests except where project delivery requires
  them.
- **Never run `node --test` directly or through another shell command.** Use the
  bounded runner: `npm test --prefix app -- <selected test files>`. For plugins,
  use `npm test --prefix plugins/.opencode/plugins/<plugin> -- <test file>`.
  Do not bypass a failed test limit.
- Test UI behavior and semantics. For visual changes, inspect screenshots at
  relevant sizes and native Wayland for platform-specific appearance.
