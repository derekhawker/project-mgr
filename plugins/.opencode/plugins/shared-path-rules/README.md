# Shared path-scoped rules for OpenCode V2

This focused plugin reads Markdown rules from the active project's
`.agents/rules/` directory. It accepts Claude Code's `paths:` frontmatter and
the OpenCode-rules-compatible `globs:` spelling, then injects the rule body
when a matching file is successfully accessed or changed during the session.
Rules without either path field apply globally. Frontmatter is removed before
delivery.

## Install globally

Configure the plugin using its real directory path from the repository's main
worktree. Do not put a symlinked plugin directory in `plugins`: OpenCode's
watcher cannot watch that path.

```bash
repo="$(cd /path/to/project-mgr && pwd -P)"
printf '%s\n' "$repo/plugins/.opencode/plugins/shared-path-rules"
```

Add the printed absolute path to the `plugins` array in
`${XDG_CONFIG_HOME:-$HOME/.config}/opencode/opencode.jsonc`, preserving existing
entries. Reload OpenCode with `/reload`. No npm install is needed. To uninstall,
remove the plugin entry.

## Rule files

Rules are discovered recursively from `.agents/rules/`. `.md` and `.mdc` files
are supported; hidden files and directories are skipped. Example:

```markdown
---
paths:
  - "src/**/*.ts"
  - "src/**/*.tsx"
---

# TypeScript guidance

Apply these conventions when working in matching source files.
```

`globs:` accepts the same list syntax and matching behavior:

```yaml
---
globs:
  - "**/*.rs"
---
```

Patterns are matched against slash-separated paths relative to the project
root. `*` matches within one path segment, `**` matches across segments, and
`?` matches one character within a segment. Rules with no `paths:` or `globs:`
field are injected globally. If both fields are present, either field's
patterns can match. A matching rule is injected once per session, on the first
user prompt for global rules or after the first successful matching file
observation for scoped rules. Failed tool calls do not activate scoped rules;
reading a filename in prose or seeing it only in old conversation history does
not count as an observation.

The plugin observes successful `read`, `write`, `edit`, `apply_patch`, and
`lsp` tool calls. When a rule is successfully delivered, it appears in the chat
as an inline synthetic notice whose description names the rule's project-relative
path (`Rule loaded: <path>`), and the active session's TUI also shows a live
toast with the same path. Toasts are live notifications, not a history; a
disconnected or background session can miss them, while the inline notice
remains in the session transcript. The plugin does not implement other
`opencode-rules` conditions or live reload of rule files during an already
loaded session.

## Tests

Run the focused tests with `npm test --prefix plugins/.opencode/plugins/shared-path-rules`.
