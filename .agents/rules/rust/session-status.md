---
paths:
  - "app/src-tauri/src/opencode.rs"
  - "app/src-tauri/src/lib.rs"
---

# Session status

- When reconciling session status, let newer execution activity supersede a prior failure, but preserve a later failure; see `resumed_conversation_clears_prior_failure_without_clearing_other_session_failure`.
- Treat session outcome as the last terminal outcome, not necessarily the current execution: a resumed session can be active while its outcome remains failed. Active and outcome snapshots are not atomically ordered; see `docs/session-warning-ordering-research.md`.
- Account for empty durable logs: the managed OpenCode server does not enable event persistence by default, so replay cannot recover missed events; see `docs/session-warning-ordering-research.md`.
- When testing the empty-log fallback, distinguish durable log entries from volatile callbacks: a status, permission, or form callback can be present even when the durable log is empty. Do not let its presence alone restore a stale failed outcome.
- Route OpenCode v2 events by `data.sessionID` and read durable cursors from numeric `durable.seq`; see `ticket_session_event_details_routes_v2_data_and_legacy_properties_by_session` and `durable_failure_resume_snapshot_and_later_failure_reconcile_in_order`.
- When reconciling a stream callback with a durable log, reject callbacks superseded by a later sequence, including from later status adjustment; see `rejected_stale_callback_does_not_apply_idle_status`.
- Unwrap `payload` or `event` before comparing durable sequences; unsequenced activity cannot prove it followed a terminal execution event. See `wrapped_durable_events_sequence_by_payload_and_unsequenced_activity_keeps_failure`.
- When ordering mixed durable and legacy events, order each aggregate by sequence without treating incomparable events as equal in a sort comparator; see `durable_ordering_preserves_unsequenced_and_other_aggregate_positions`.
- When a failed last outcome conflicts with an active snapshot and an empty log, refresh activity after reading the outcome before clearing the warning; see `durable_failure_resume_snapshot_and_later_failure_reconcile_in_order`.
