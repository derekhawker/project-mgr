---
paths:
  - "app/src-tauri/src/change_review.rs"
  - "app/src-tauri/src/change_review_rules.rs"
---

# Change Review classification

- Classify by normalized repository path, never diff contents. Evaluate `linguist-generated` with `git check-attr --source <analyzed-ref> -z --stdin`; working-tree `.gitattributes` can differ from the ref being reviewed, and negation must be honored. See `generated_attribute_uses_analyzed_head_and_honors_negation`.
- Discovery pruning is only for model input; never use it to hide changed files from Change Review.
- When recursive ignore hints cover nested dependency/build outputs, prune only with a matching local technology marker; preserve walk limits and treat negated ignore hints conservatively. See `inventory_prunes_nested_node_outputs_with_recursive_ignore_hints` and `inventory_prunes_nested_cargo_outputs_with_recursive_ignore_hints`.
- Apply persisted file/directory category overrides before generated attributes, fixed baseline rules, or Workspace-discovered rules. Directory matching must use a `/` path boundary; exact-file overrides win, then the deepest directory override.
- Classify Agent assets only from recognized instruction/plugin conventions (`AGENTS.md`, `CLAUDE.md`, `.agents/`, `.claude/`, `.claude-plugin/`, `.opencode/`, and the repository's global `plugins/.opencode/` bundle). Do not treat arbitrary `agent`, `claude`, or `opencode` path text as sufficient; keep ordinary docs and source in Docs and Source code. See `agent_assets_use_recognized_tool_conventions_without_swallowing_docs_or_code`.
- Classify recognized Agent assets ahead of test and fixture conventions, while retaining lockfile/generated and manual-override precedence. See `agent_assets_take_precedence_over_tests_and_fixtures`.
- Migrate saved rules in memory on load; do not write a migrated snapshot over a concurrent accepted proposal. Rediscovery may ignore invalid rule contents, but must preserve the file until explicit acceptance and surface filesystem read errors. See `rediscovery_recovers_invalid_rules_without_overwriting_them`.
