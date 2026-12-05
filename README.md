# OpenCode Project Manager

## Install the OpenCode project tools

The repository keeps globally installable OpenCode assets in the project-specific
`plugins/.opencode/` bundle. This is not OpenCode's project auto-discovery
`.opencode/` directory or a marketplace manifest. Link the assets manually from
the repository's main worktree. Set `repo` to its absolute path, then run:

```bash
set -e
repo="$(cd /path/to/project-mgr && pwd -P)"
config="${XDG_CONFIG_HOME:-$HOME/.config}/opencode"
mkdir -p "$config/agent" "$config/skills" "$HOME/.agents/skills"

link_if_missing() {
  old_target="${3:-}"
  if [ -L "$2" ] && [ "$(readlink "$2")" = "$1" ]; then
    return 0
  fi
  if [ -n "$old_target" ] && [ -L "$2" ] && [ "$(readlink "$2")" = "$old_target" ]; then
    ln -sfn "$1" "$2"
    return 0
  fi
  if [ -e "$2" ] || [ -L "$2" ]; then
    printf 'Destination exists; inspect before linking: %s\n' "$2" >&2
    return 1
  fi
  ln -s "$1" "$2"
}

link_if_missing "$repo/plugins/.opencode/agents/tester.md" "$config/agent/tester.md" "$repo/opencode/agents/tester.md"
link_if_missing "$repo/plugins/.opencode/agents/code-reviewer.md" "$config/agent/code-reviewer.md" "$repo/opencode/agents/code-reviewer.md"
link_if_missing "$repo/plugins/.opencode/agents/references" "$config/agent/references" "$repo/opencode/agents/references"
link_if_missing "$repo/plugins/.opencode/references" "$config/references" "$repo/opencode/references"
link_if_missing "$repo/plugins/.opencode/skills/ticket-management" "$config/skills/ticket-management" "$repo/opencode/skills/ticket-management"
link_if_missing "$repo/plugins/.opencode/skills/agent-loop" "$config/skills/agent-loop" "$repo/opencode/skills/agent-loop"
link_if_missing "$repo/plugins/.opencode/skills/ticket-management" "$HOME/.agents/skills/ticket-management" "$repo/opencode/skills/ticket-management"
```

These commands create links and update recognized old bundle links; they do not
replace unrelated files or links.
The installer updates a symlink only when it exactly targets the previous
`$repo/opencode/...` location; unrelated files and links are left untouched.
If a command reports that its destination already exists, inspect it and resolve
the conflict yourself. The links point to this checkout, so keep the main
worktree at a stable path. The agent references are split between
`plugins/.opencode/agents/references` and `plugins/.opencode/references`, so link both as shown.

Restart OpenCode or run `/reload` so it discovers the agents and skills.

## Plugins

- **Ticket worktree plugin:** The app installs and updates this plugin and its
  runtime configuration when the app starts. No manual symlink is needed.
- **Agent loop:** This optional plugin is not enabled by default. Review
  [`plugins/.opencode/plugins/agent-loop/README.md`](plugins/.opencode/plugins/agent-loop/README.md)
  and opt in there if you want its ticket-bound continuation commands.
- **Agent-loop model gate:** This is an isolated experiment, not part of normal
  setup. Use its
  [`README`](plugins/.opencode/plugins/agent-loop-model-gate/README.md) and disposable
  test configuration only.
- **Shared path-scoped rules:** Link
  `plugins/.opencode/plugins/shared-path-rules` into your global OpenCode config and add
  it to the `plugins` array. From the repository's main worktree:

  ```bash
  set -e
  repo="$(cd /path/to/project-mgr && pwd -P)"
  config="${XDG_CONFIG_HOME:-$HOME/.config}/opencode"
  mkdir -p "$config/local-plugins"
  destination="$config/local-plugins/shared-path-rules"
  old_target="$repo/opencode/plugins/shared-path-rules"
  if [ -L "$destination" ] && [ "$(readlink "$destination")" = "$old_target" ]; then
    ln -sfn "$repo/plugins/.opencode/plugins/shared-path-rules" "$destination"
  elif [ -e "$destination" ] || [ -L "$destination" ]; then
    printf 'Destination exists; inspect before linking: %s\n' "$destination" >&2
    exit 1
  else
    ln -s "$repo/plugins/.opencode/plugins/shared-path-rules" "$destination"
  fi
  ```

  Add `"./local-plugins/shared-path-rules"` to `$config/opencode.jsonc`,
  preserving existing plugin entries. See the
  [`plugin README`](plugins/.opencode/plugins/shared-path-rules/README.md) for rule
  formats and feature details. The install is global; rules are discovered per
  project from `.agents/rules/`.

If OpenCode is not installed yet, install it before creating these links.
