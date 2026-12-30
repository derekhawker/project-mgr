---
paths:
  - "project-manager-go/internal/ui/pull_request_tools.go"
  - "project-manager-go/internal/ui/pull_request_worktree.go"
  - "project-manager-go/internal/ui/pr_tool_discovery.go"
  - "project-manager-go/internal/ui/terminal.go"
---

# Pull request tools

- PR tool terminals are temporary embedded terminals over the verified
  app-owned detached checkout. Show the full managed worktree path in the
  terminal page (plus the nested working directory when the command runs below
  the checkout root) and never add persistent workbench tabs or OS handoffs.
- Run every PR tool (package script, Make target, dependency install) in an
  interactive terminal: execute the selected argv in its target directory, then
  `exec "$SHELL" -i` from the target directory. Use a constant `/bin/sh -c`
  wrapper receiving paths, program, args, and shell as positional parameters;
  never interpolate user values into shell source. Trap SIGINT in the wrapper so
  Ctrl-C stops the command and still drops into the shell.
- Detect pnpm/yarn/npm from `pnpm-lock.yaml`, `yarn.lock`,
  `package-lock.json`, or `npm-shrinkwrap.json` at the selected package
  directory or nearest ancestor within the checkout; fall back to npm in the
  package directory. Install only when the install directory lacks a real
  (non-symlink) `node_modules` directory. Package scripts run
  `<manager> install` before `npm run -- <script>` when dependencies are
  missing; a failed install skips the script but still opens the shell. Make
  targets do not auto-install.
- Fail closed on multiple lockfiles in one directory or symlinked/non-regular
  lockfiles, in Git-object discovery and at launch. Never inspect lockfiles
  outside the managed checkout. Keep head re-verification, ownership/lock
  checks, definition-clean validation, and checkout reuse intact.
- Closing a PR tool terminal (Back or leaving Pull Requests) must kill the PTY
  process group so interactive shells and running tool children do not leak.
