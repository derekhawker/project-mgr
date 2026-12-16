---
paths:
  - "app/src-tauri/src/change_review.rs"
  - "app/src-tauri/src/change_review_rules.rs"
---

# Change Review classification

- Bound PR Git fetches with a deadline and disable prompts; on Linux kill the isolated process group before reaping its leader, including on success. Never expose transport stderr. See `pr_fetch_deadline_and_success_clean_up_descendants`.
- Disable lazy fetching for PR inspection and attribute checks so missing objects cannot start an unbounded network request; see the partial-clone regression test.
- Classify by normalized repository path, never diff contents. Evaluate `linguist-generated` with `git check-attr --source <analyzed-ref> -z --stdin`; working-tree `.gitattributes` can differ from the ref being reviewed, and negation must be honored. See `generated_attribute_uses_analyzed_head_and_honors_negation`.
- Discovery pruning is only for model input; never use it to hide changed files from Change Review.
- When piping repository paths to `git check-attr`, drain stdout while writing stdin to avoid deadlock on large inventories. See `generated_attribute_handles_input_and_output_larger_than_pipes`.
- Build discovery inventory from Git-tracked paths with bounded output; retain tracked paths even when ignored or deleted in the working tree. See `git_inventory_keeps_tracked_paths_and_excludes_large_ignored_and_untracked_trees`.
- Apply persisted file/directory category overrides before generated attributes, fixed baseline rules, or Workspace-discovered rules. Directory matching must use a `/` path boundary; exact-file overrides win, then the deepest directory override.
- Classify Agent assets only from recognized instruction/plugin conventions (`AGENTS.md`, `CLAUDE.md`, `.agents/`, `.claude/`, `.claude-plugin/`, `.opencode/`, and the repository's global `plugins/.opencode/` bundle). Do not treat arbitrary `agent`, `claude`, or `opencode` path text as sufficient; keep ordinary docs and source in Docs and Source code. See `agent_assets_use_recognized_tool_conventions_without_swallowing_docs_or_code`.
- Classify recognized Agent assets ahead of test and fixture conventions, while retaining lockfile/generated and manual-override precedence. See `agent_assets_take_precedence_over_tests_and_fixtures`.
- Classify Storybook `.stories.*` files as Tests after Agent-asset and fixture checks; manual overrides and generated-file classification still take precedence.
- Migrate saved rules in memory on load; do not write a migrated snapshot over a concurrent accepted proposal. Rediscovery may ignore invalid rule contents, but must preserve the file until explicit acceptance and surface filesystem read errors. See `rediscovery_recovers_invalid_rules_without_overwriting_them`.
