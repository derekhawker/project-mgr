# Session failure vs resumed activity: ordering research

**Scope:** OpenCode session outcomes/events and safe ordering for failure warnings across reconciliation and reconnect. Repository integration is pinned in `docs/opencode-v2-contract.md` to OpenCode v2.1.4. The event-log API is experimental.

## Verified facts

- OpenCode separates a session's terminal `outcome` (`succeeded`, `failed`, or `interrupted`) from its active-session snapshot. `/api/session/active` absence means inactive, not successful completion. See [the repository's v2 contract](opencode-v2-contract.md#api-routes-and-payloads) and the official [v2 API](https://opencode.ai/v2/docs/api), `Session.Info` and `SessionActive` schemas.
- The API has explicit `session.execution.started`, `.succeeded`, `.failed`, and `.interrupted` events. Session-scoped durable event log is `GET /api/experimental/session/{sessionID}/log`; its `after` cursor is exclusive, and the endpoint can follow live activity. The route/schema are experimental. See [official API reference](https://opencode.ai/v2/docs/api) (Session log operation; `Session.Event.Durable`, `SessionLogItem`) and [repository v2 contract](opencode-v2-contract.md#api-routes-and-payloads).
- In this repository, reconciliation fetches history, outcome, pending requests, active-session state, and durable events as separate calls (`app/src-tauri/src/opencode.rs`, `reconcile_session_with_active_and_event`, lines 951–994). It passes a saved cursor as `after`, parses SSE `id:` or event `cursor`/`seq`, then saves the latest cursor (lines 903–923, 1354–1375). The local classifier uses the order of events in the returned array, not timestamps (`latest_session_event_status`, lines 304–337).
- The existing local rule is to let newer execution activity supersede a prior failure, but keep a later failure visible; tests cover failed→started, started→failed, and an unaffected separate session (`app/src-tauri/src/opencode.rs`, lines 2175–2234; `.agents/rules/rust/session-status.md`).

## Ordering and resume conclusion

Use the durable log's per-session sequence/cursor as the ordering authority for events. Do **not** compare event timestamps or assume snapshot request/response order equals server-side state order. The documented cursor is an opaque exclusive replay cursor; event envelopes may have an `Event.Seq` integer, but the API reference does not promise a timestamp suitable for ordering or a transactional snapshot spanning event log, outcome, and active status. The current repository parser accepts string cursor/seq fields; this behavior is local implementation, not proof of all server wire formats.

On resume, OpenCode may still return the prior turn's failed outcome while a subsequent turn has begun. The active snapshot can establish current running state but cannot distinguish whether it reflects a start before or after a failure. A durable `session.execution.started` after the failure's event sequence does establish later execution; a subsequent `session.execution.failed` remains the latest failure. Idle/status events are execution status, not terminal outcome (see [`opencode-input-waiting-status-research.md`](opencode-input-waiting-status-research.md#opencode-v2-contracts-and-source)).

## Safe implementable strategy

1. Read the ordered per-session durable log on reconciliation and reconnect. The ticket status worker already requests the full log; cursor persistence is not required for this fix. If later optimized to incremental replay, retain the high-water cursor only after applying the batch.
2. Derive the warning from the latest relevant execution event in that ordered log: a later `started` clears an earlier failure warning; a later `failed`/`interrupted` restores it. Treat the session `outcome` and active map as snapshots/fallback evidence, not as ordered events. In particular, do not let an old `outcome: failed` overwrite a later logged `started`.
3. Reconcile again after volatile events or connection recovery. If no durable execution event can establish ordering (for example, the log is unavailable or the cursor cannot be replayed), keep the state uncertain/reconciling rather than infer that a snapshot failure is newer than resumed activity. Use active state to show running only as current execution evidence; it cannot order a failure against a start.

Snapshot endpoints and event-log reads are independent; the API does not document a cross-endpoint atomic snapshot. The fix relies on execution lifecycle events being durable and on the log returning them in sequence. [The pinned schema](https://github.com/anomalyco/opencode/blob/v2.0.27/packages/schema/src/session-event.ts) declares all four execution lifecycle events durable. If incremental replay is introduced, resetting the cursor to the newest value before consuming events can miss the decisive start/failure edge.

## Limits / uncertainty

- CLI-managed OpenCode v2.0.27 and v2.1.4 servers do not enable event persistence by default: the bus defaults `persist` to false ([v2.1.4 bus](https://github.com/anomalyco/opencode/blob/v2.1.4/packages/core/src/bus.ts#L208)), and the [managed service start](https://github.com/anomalyco/opencode/blob/v2.1.4/packages/cli/src/commands/handlers/service/start.ts#L8-L13) does not pass an events-persistence option. A replay log alone cannot recover missed events in this configuration; a custom server may differ.
- With persistence enabled, outcome projection and durable event insertion share one transaction ([v2.0.27 bus](https://github.com/anomalyco/opencode/blob/v2.0.27/packages/core/src/bus.ts#L315-L442)); a subsequent full-log read can order the outcome against its event. With persistence disabled, the projection can exist without a stored event.
- The public API describes the durable log as experimental and documents the exclusive cursor, but does not specify retention, cursor-expiry recovery, a total ordering across sessions, or atomicity with outcome/active snapshots. Do not rely on those properties without a version-pinned source/test.
- A timestamp's presence/meaning and clock monotonicity are not established here. Sequence/cursor ordering applies within one session log, not across sessions.
- Official current API docs can evolve independently of the repository's v2.1.4 integration pin. Verify any wire-format details against the deployed OpenCode version before depending on them.

## Sources

- OpenCode official [v2 API reference](https://opencode.ai/v2/docs/api) (experimental session log, event and session schemas; accessed 2026-12-07).
- Repository's versioned contract and source links: [`opencode-v2-contract.md`](opencode-v2-contract.md#api-routes-and-payloads), especially its pinned `v2.0.27` session contract and v2.1.4 installed-service context.
- Local implementation: [`app/src-tauri/src/opencode.rs`](../app/src-tauri/src/opencode.rs), reconciliation (903–994), event parsing (1354–1375), classification (212–337), and resume ordering tests (2175–2234).
- Local status invariant: [`.agents/rules/rust/session-status.md`](../.agents/rules/rust/session-status.md).
