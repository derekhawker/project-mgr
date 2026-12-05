# OpenCode Project Manager

## Install the OpenCode project tools

The repository includes project-wide agents and skills. Link them manually from
the repository's main worktree. Set `repo` to its absolute path, then run:

```bash
set -e
repo="$(cd /path/to/project-mgr && pwd -P)"
config="${XDG_CONFIG_HOME:-$HOME/.config}/opencode"
mkdir -p "$config/agent" "$config/skills" "$HOME/.agents/skills"

link_if_missing() {
  if [ -L "$2" ] && [ "$(readlink "$2")" = "$1" ]; then
    return 0
  fi
  if [ -e "$2" ] || [ -L "$2" ]; then
    printf 'Destination exists; inspect before linking: %s\n' "$2" >&2
    return 1
  fi
  ln -s "$1" "$2"
}

link_if_missing "$repo/opencode/agents/tester.md" "$config/agent/tester.md"
link_if_missing "$repo/opencode/agents/code-reviewer.md" "$config/agent/code-reviewer.md"
link_if_missing "$repo/opencode/agents/references" "$config/agent/references"
link_if_missing "$repo/opencode/references" "$config/references"
link_if_missing "$repo/opencode/skills/ticket-management" "$config/skills/ticket-management"
link_if_missing "$repo/opencode/skills/agent-loop" "$config/skills/agent-loop"
link_if_missing "$repo/opencode/skills/ticket-management" "$HOME/.agents/skills/ticket-management"
```

These commands create links only; they do not replace existing files or links.
If a command reports that its destination already exists, inspect it and resolve
the conflict yourself. The links point to this checkout, so keep the main
worktree at a stable path. The agent references are split between
`opencode/agents/references` and `opencode/references`, so link both as shown.

Restart OpenCode or run `/reload` so it discovers the agents and skills.

## Plugins

- **Ticket worktree plugin:** The app installs and updates this plugin and its
  runtime configuration when the app starts. No manual symlink is needed.
- **Agent loop:** This optional plugin is not enabled by default. Review
  [`opencode/plugins/agent-loop/README.md`](opencode/plugins/agent-loop/README.md)
  and opt in there if you want its ticket-bound continuation commands.
- **Agent-loop model gate:** This is an isolated experiment, not part of normal
  setup. Use its
  [`README`](opencode/plugins/agent-loop-model-gate/README.md) and disposable
  test configuration only.
- **Shared path-scoped rules:** Link
  `opencode/plugins/shared-path-rules` into your global OpenCode config and add
  it to the `plugins` array. From the repository's main worktree:

  ```bash
  set -e
  repo="$(cd /path/to/project-mgr && pwd -P)"
  config="${XDG_CONFIG_HOME:-$HOME/.config}/opencode"
  mkdir -p "$config/local-plugins"
  destination="$config/local-plugins/shared-path-rules"
  if [ -e "$destination" ] || [ -L "$destination" ]; then
    printf 'Destination exists; inspect before linking: %s\n' "$destination" >&2
    exit 1
  fi
  ln -s "$repo/opencode/plugins/shared-path-rules" "$destination"
  ```

  Add `"./local-plugins/shared-path-rules"` to `$config/opencode.jsonc`,
  preserving existing plugin entries. See the
  [`plugin README`](opencode/plugins/shared-path-rules/README.md) for rule
  formats and feature details. The install is global; rules are discovered per
  project from `.agents/rules/`.

If OpenCode is not installed yet, install it before creating these links.
