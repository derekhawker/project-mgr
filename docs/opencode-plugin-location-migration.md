# Migrate OpenCode assets to `plugins/.opencode/`

The repository's globally reusable OpenCode assets moved from `opencode/` to
`plugins/.opencode/`. Use this guide for an existing setup; new installs should
follow [`plugins/README.md`](../plugins/README.md).

## New locations

| Asset | Current location |
| --- | --- |
| Agents | `plugins/.opencode/agents/` |
| Agent references | `plugins/.opencode/agents/references/` and `plugins/.opencode/references/` |
| Skills | `plugins/.opencode/skills/` |
| Plugins | `plugins/.opencode/plugins/` |

The old `<repo>/opencode/` paths are not compatibility shims. Do not restore
plugin files there to silence a stale-path error.

## Update links and plugin configuration

For global agent, reference, and skill links, update only links whose targets
exactly use the old `<repo>/opencode/...` paths. Point them to the corresponding
`<repo>/plugins/.opencode/...` paths. Keep unrelated files and links unchanged;
the setup commands in the root README perform this exact-target migration.

Plugin directories need different handling: **do not configure a symlink to a
plugin directory** through `./local-plugins/...`. OpenCode's watcher can fail on
those directory symlinks with `inotify_add_watch ... Not a directory`. Instead,
edit the `plugins` array in `$XDG_CONFIG_HOME/opencode/opencode.jsonc` (or
`~/.config/opencode/opencode.jsonc`) and replace each old plugin entry with the
absolute path to its real directory, for example:

```jsonc
{
  "plugins": [
    "/absolute/path/to/project-mgr/plugins/.opencode/plugins/shared-path-rules"
  ]
}
```

Preserve unrelated entries. After updating the config, remove only the obsolete
plugin-directory symlinks that are no longer referenced. Leave app-managed
plugin files and configuration alone; the app installs and updates its
ticket-worktree plugin.

## Clean up the old location

Inspect `<repo>/opencode/` before removing anything. Once no live files are
needed and all links/configuration point to the new bundle, remove only known
generated indexes or empty directories. Do not recursively delete the old
directory if it contains files you have not identified.

## Verify

1. Confirm each skill/agent symlink resolves to `plugins/.opencode/`.
2. Confirm each configured plugin path is a real directory, not a symlink.
3. Run `/reload` or let OpenCode reload the changed config. If the server still
   tries to load a removed `opencode/plugins/...` path, restart the OpenCode
   service and inspect the new server log entries.
