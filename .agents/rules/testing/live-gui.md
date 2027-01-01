---
paths:
  - "project-manager-go/internal/livecontrol/**/*.go"
  - "project-manager-go/cmd/pm-live/**/*.go"
  - "project-manager-go/cmd/pmctl/**/*.go"
  - "project-manager-go/internal/ui/main.go"
  - "docs/live-gui-control.md"
  - "docs/go-gui-testing-debugging.md"
  - "project-manager-go/README.md"
---

# Live GUI testing

- For live GUI testing, use the documented programmatic control API:
  `cmd/pm-live` for launch/placement (native Wayland `-output NAME` fullscreen
  or X11 `-position X,Y`) and `cmd/pmctl` (or `internal/livecontrol/protocol`)
  for human-level `snapshot`, `click`, `focus`, `type`, `key`, `tab`, `scroll`,
  and observation-only `wait`. Use `pm-live -app-data <disposable fixture>` and
  a non-primary output when testing on a live desktop.
- Do not add env-gated capture paths, fixed-coordinate/testing clicks, OS
  pointer/keyboard hijacking, or direct app-state/SQLite/ticket-file updates
  for live testing. Controller actions must go through go-gui public widget
  events and `Test*` APIs; only the documented `EventFocused` controller focus
  exception may bypass compositor focus.
- Keep control logic isolated in `internal/livecontrol` and `cmd/pm-live`/
  `cmd/pmctl`; `internal/livecontrol` may import only the standard library and
  go-gui's public `*gui.Window` API (never `internal/ui`, `internal/app`,
  `internal/managementdb`, or `internal/ticketfiles`). The normal app
  `main.go` must not import control packages; use only the generic
  `ui.MainWithOptions` seam.
- Keep protocol errors structured and bounded; never log prompts, user text,
  or other session content. Headless tests should use `gui.NewTestWindow` with
  an immediate UI runner, while live fixture runs must create disposable app
  data and leave user data untouched.
