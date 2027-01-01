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
  `cmd/pm-live` for launch/placement (native Wayland no-focus layer-shell top
  surface on the auto-selected non-primary output, or X11 `-position X,Y`) and
  `cmd/pmctl` (or `internal/livecontrol/protocol`) for human-level `snapshot`,
  `click`, `focus`, `type`, `key`, `tab`, `scroll`, and observation-only
  `wait`. Use `pm-live -app-data <disposable fixture>`.
- Placement must use the auto-selected non-primary output (omit `-output` or
  use `-output auto`). Never target the primary output: `kscreen-doctor -j`
  priority 1 is primary (`xrandr --listmonitors` `*` marks it), and an
  explicit primary name is refused unless `-allow-primary-output` is given.
  Auto selection fails if outputs cannot be determined; an explicit name is
  passed through only when output information is unavailable (non-KDE
  setups). Never assume a connector name or output order is secondary. The
  live window must be a non-focusable layer-shell surface that does not steal
  focus, enter the taskbar/switcher, or receive real pointer/keyboard input;
  drive it only through `pmctl` synthetic actions and the documented
  `EventFocused` exception. If layer-shell/non-primary setup fails, report the
  error and exit nonzero rather than falling back to an activating X11 window.
- Stop `pm-live` with `SIGINT`/`SIGTERM` so the normal close request runs app
  cleanup and removes the control socket; layer-shell mode has no window
  close control.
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
