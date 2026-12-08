---
paths:
  - "app/src-tauri/src/opencode.rs"
---

# OpenCode prompt responses

- For a reused session, wait for an assistant message newer than the submitted prompt ID; otherwise a repair request can return the previous reply. See `prompt_session_text_waits_for_new_reply_on_reused_session`.
- When paging session messages, pass `order` only on the first request; follow `cursor.next` without `order` and fail closed on missing cursor envelopes or bounded-history truncation. See `session_history_pages_use_cursor_without_order_and_require_envelope` and `incomplete_conversation_fails_closed_without_exposing_errors`.
