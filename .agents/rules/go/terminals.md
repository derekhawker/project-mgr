---
paths:
  - "project-manager-go/**/*.go"
---

# Embedded terminals

- go-term's `Term.View` re-asserts window focus on every layout rebuild while
  its `focused` flag is true. Before rendering an embedded terminal, call
  `syncTerminalFocus(window, term)` so go-term focused state matches
  `window.FocusID() == term.FocusID()`. Move focus into a terminal only when
  starting it or clicking its canvas; otherwise terminal redraws close open
  menus/popovers as focus leaves them.
