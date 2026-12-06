# OpenCode assets

This directory contains the repository's globally reusable OpenCode assets in
`.opencode/`. The app's ticket-worktree plugin is managed separately by the app.

## Migration

If your setup still points at the former repository-level `opencode/` directory,
follow the [plugin and asset migration guide](../docs/opencode-plugin-location-migration.md).
It covers updating skill/agent links, fixing plugin configuration, and removing
stale files without deleting unrelated content.

## Plugins

- [Agent loop](.opencode/plugins/agent-loop/README.md) — optional ticket-bound
  continuation workflow.
- [Shared path rules](.opencode/plugins/shared-path-rules/README.md) — loads
  path-scoped project rules.
- [Agent-loop model gate](.opencode/plugins/agent-loop-model-gate/README.md) —
  isolated experiment.
