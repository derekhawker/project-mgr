---
paths:
  - "project-manager-go/internal/ui/terminal.go"
  - "project-manager-go/internal/ui/workspace_terminal.go"
  - "project-manager-go/internal/ui/pull_request_tools.go"
  - "project-manager-go/internal/prtools/pull_request_worktree.go"
  - "project-manager-go/internal/ui/ticket_actions.go"
  - "project-manager-go/internal/ui/workflow.go"
  - "project-manager-go/internal/ui/quick_requests.go"
  - "project-manager-go/internal/ui/repo_tools.go"
  - "project-manager-go/internal/ui/main.go"
  - "project-manager-go/go.mod"
  - "project-manager-go/third_party/go-term/term/widget_mouse.go"
---

# Embedded terminals

- go-term's `Term.View` re-asserts window focus on every layout rebuild while
  its `focused` flag is true. Before rendering an embedded terminal, call
  `syncTerminalFocus(window, term)` so go-term focused state matches
  `window.FocusID() == term.FocusID()`. Move focus into a terminal only when
  starting, reopening/switching to, or clicking its canvas; otherwise terminal
  redraws close open menus/popovers as focus leaves them.
- go-term's `Term.FocusID()` is unscoped (for example `term-1`). Do not place a
  terminal view under any container with an explicit `gui.ContainerCfg.ID`:
  go-gui prefixes such descendants with the ancestor ID, so the terminal's
  `SetFocus(FocusID())` misses, focus repair jumps to the first window control
  (the sidebar Create trigger), and terminal keystrokes fail. Keep terminal
  ancestor containers ID-less and focus terminal surfaces explicitly with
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
  cancellation on `EventMouseDown` and `EventScrollBegan` (widget click handling
  does not cancel momentum), and lost mouse-up/resize drag recovery and
  click-count resets. Document and preserve this tradeoff rather than restoring
  a shared handler; if those signals become necessary, deliver them per widget
  or from the backend without `OnEvent`.
- go-term is patched locally under `project-manager-go/third_party/go-term`
  (wired with a `go.mod` replace) so Ctrl/Cmd hover and Ctrl/Cmd+click open
  links even while the child enables mouse reporting; upstream go-term still
  recognizes only Cmd/Super for hover and press interception. Preserve this
  patch when editing or upgrading go-term, keep the replacement pinned to the
  local copy, and run the focused link regression tests. See
  `project-manager-go/third_party/go-term/README.md` for the deviation list.
- Non-OpenCode tool terminals auto-close when their process exits: call
  `closeToolTerminal`, clean install keys, and select the neighbor tab
  (workspace page), return to review (PR), or fall back in the workbench. Do not
  reintroduce exited-state or Restart UI for them; OpenCode session terminals
  keep their exited/Restart flow.
- Tool terminals started from a ticket workbench are owned by that exact
  `(TicketWorkspaceID, TicketName)` and persist for the app session across
  ticket switches (including another Workspace), sidebar/page navigation, and
  returning to the owning ticket; `workbenchTabs` and
  `workbenchTerminalSurface` show only the current ticket's tool terminals
  through `ticketWorkToolTerminal`/`activeWorkToolTerminal`. Do not close
  ticket-owned terminals on Workspace switches (`loadWorkspace` or
  `openTicketForWork`): deleting the owning Workspace, cancelling/restoring
  that ticket, closing the tab, natural process exit, and app shutdown clean up
  ticket-owned terminals (`closeTicketToolTerminals`,
  `closeWorkspaceTicketToolTerminals`, `closeWorkToolTerminals`). Workspace
  deletion must clean up that Workspace's ticket terminals even when another
  Workspace is selected. `startWork`/`closeWorkTerminals` must not kill
  ticket-owned tool terminals; only untagged/standalone workbench terminals are
  closed there. OpenCode session terminals keep the exact-session resume flow,
  and Workspace/PR tool terminals keep their existing ownership.
