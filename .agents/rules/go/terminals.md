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
