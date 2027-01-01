# go-gui testing and debugging

Use the [preview loop](../project-manager-go/README.md#development) to get UI
changes in front of the user. Add or run automated tests only when needed for the
change's behavior or risk; if needed, run focused checks after the user validates
the UI. Headless tests do not replace native visual or interaction checks.

- **Inspection over screenshots:** Prefer inspecting the live UI with the
  non-production **F12 inspector** (available unless the preview was built with
  `-tags prod`) or by querying the rendered layout tree in a headless test
  (`gui.NewTestWindow` + `(*Window).TestRender`, returning `*gui.Layout` with
  IDs, bounds, roles, and text). Take screenshots only when appearance or native
  Wayland rendering is the question. The AT-SPI tree currently exposes only the
  Tauri app, not the Go preview, so do not rely on it for Go UI inspection.
- **Testing:** `gui.NewTestWindow`, `TestRender`, and ID-based actions such as
  `TestClick`, `TestFocus`, `TestKey`, and `TestType` exercise interactions
  without a desktop. Resolve effective IDs with `(*Window).ResolveID` and
  `(*Layout).FindByID`; assert the resulting state and reacquire the rendered
  tree after changes. Assert state, IDs, roles, labels, and required bounds—not
  theme colors or style tokens. If a config change breaks a token assertion,
  remove it rather than refreshing the constant. Headless windows have no text
  measurer, so widths and wrapping are approximate; use the tree for structure,
  IDs, and state, and native checks for pixel layout. See the [Testing wiki](https://github.com/go-gui-org/go-gui/wiki/Testing).
- **Live GUI control:** To drive a running preview on the auto-selected
  non-primary output as a no-focus native Wayland layer-shell surface without
  stealing focus, entering the taskbar, or hijacking OS pointer/keyboard input,
  use the [live GUI control API](live-gui-control.md): `cmd/pm-live` plus
  `cmd/pmctl` over an opt-in Unix socket. Prefer its human-level `snapshot`/
  `click`/`focus`/`type`/`key`/`tab`/`scroll`/`wait` operations over env-gated
  capture paths, fixed-coordinate clicks, or direct app-state updates.
- **Clipboard tests:** set `GOGUI_EMULATE_CLIPBOARD=1` so a headless window
  keeps its own clipboard/PRIMARY buffers (`SetClipboard`/`GetClipboard`) without
  touching the system clipboard. Without it, headless copy appears empty. On
  the live Wayland desktop, read the clipboard with
  `qdbus6 org.kde.klipper /klipper org.kde.klipper.klipper.getClipboardContents`.
- **Debugging:** set `GOGUI_DEBUG=1` on the preview to report issues such as
  duplicate widget IDs. It adds per-frame work, so leave it off normally. See
  the [Debugging wiki](https://github.com/go-gui-org/go-gui/wiki/Debugging).

The wikis track upstream. Check the go-gui version pinned in
`project-manager-go/go.mod` before relying on an API.
