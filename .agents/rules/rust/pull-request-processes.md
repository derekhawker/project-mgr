---
paths:
  - "app/src-tauri/src/pull_requests.rs"
  - "app/src-tauri/src/pull_request_worktree.rs"
  - "app/src-tauri/src/pull_request_worktree/**/*.rs"
  - "app/src-tauri/src/lib.rs"
---

# Pull request processes

- Run GitHub CLI API requests in the shared review worker through `gh_api_output`: disable prompts, enforce a deadline, and never surface raw stderr. On Unix, terminate the isolated process group before reaping its leader; signaling after reaping risks hitting a reused group ID. See `gh_stops_descendant_holding_stdout_after_parent_exits`.
- Windows currently terminates only the direct GitHub CLI child. A job assigned after spawning leaves a child-creation race; full containment requires establishing the job atomically at spawn.
- For PR browser requests, acknowledge the ordered begin transition before later transitions; claim its server-owned token only after obtaining a bounded worker permit, and reject invalidated completions.
- Recover a rejected browser fetch with its request token, including after it was claimed; stale recovery must not cancel a newer request. See `rejected_fetch_recovery_is_token_scoped_and_allows_retry`.
- Advance a managed PR worktree only while runtime launches are serialized and all process owners confirm it idle. Require app ownership, matching common directory, a registered detached checkout at its last recorded head, no Git operation/lock, and clean status including ignored files; never reset, clean, or force checkout. See `pull_request_worktree::tests`.
