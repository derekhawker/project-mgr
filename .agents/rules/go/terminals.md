---
paths:
  - "project-manager-go/internal/ui/**/*.go"
---

# Embedded terminals

- go-term's `Term.View` re-asserts window focus on every layout rebuild while
  its `focused` flag is true. Before rendering an embedded terminal, call
  `syncTerminalFocus(window, term)` so go-term focused state matches
  `window.FocusID() == term.FocusID()`. Move focus into a terminal only when
  starting, reopening/switching to, or clicking its canvas; otherwise terminal
  redraws close open menus/popovers as focus leaves them.
- go-term's `Term.FocusID()` is unscoped (for example `term-1`). Do not place
  a terminal view under any container with an explicit `gui.ContainerCfg.ID`:
  go-gui prefixes such descendants with the ancestor ID, so the terminal's
  `SetFocus(FocusID())` misses, focus repair jumps to the first window control
  (the navigation rail), and terminal keystrokes fail. Keep terminal ancestor
  containers ID-less and focus terminal surfaces explicitly with
  `focusTerminal` when starting, reopening, switching to, or clicking one.
- Keep `term.Cfg.NoWindowHandler` true and leave `gui.WindowCfg.OnEvent` nil.
  Multiple embedded terminals share one window, and a window `OnEvent` handler
  disables go-gui idle pointer moves and brings back cursor flicker; go-term's
  standalone mode would also chain itself onto `w.OnEvent`. Widget-level
  terminal mouse, keyboard, copy, and scrollbar handlers stay active, but
  window-level `Term.HandleWindowEvent` signals are not delivered: shell focus
  reporting (`CSI I`/`CSI O`), go-term window-focus tracking
  (`EventFocused`/`EventUnfocused`, which otherwise pauses cursor blinking and
  gates long-running command notifications; `winFocused` stays true), momentum
  cancellation on `EventMouseDown` and `EventScrollBegan` (widget click
  handling does not cancel momentum), and lost mouse-up/resize drag recovery
  and click-count resets. Document and preserve this tradeoff rather than
  restoring a shared handler; if those signals become necessary, deliver them
  per widget or from the backend without `OnEvent`.
