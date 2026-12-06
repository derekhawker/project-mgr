---
paths:
  - "app/src-tauri/src/lib.rs"
  - "app/src-tauri/src/startup_recovery.rs"
---

# Startup recovery

- When deferring terminal restoration, require a successful active-session snapshot before cleanup can touch worktrees; see `cleanup_lists_before_snapshot_and_fails_closed_for_pending_jobs`.
- When ticket snapshots overlap session events, prevent stale snapshot writes from replacing event evidence; see `ticket_status_snapshot_skips_event_started_before_generation_capture_until_event_finishes`.
