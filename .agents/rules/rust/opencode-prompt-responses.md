---
paths:
  - "app/src-tauri/src/opencode.rs"
---

# OpenCode prompt responses

- For a reused session, wait for an assistant message newer than the submitted prompt ID; otherwise a repair request can return the previous reply. See `prompt_session_text_waits_for_new_reply_on_reused_session`.
