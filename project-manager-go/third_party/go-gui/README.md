# Local go-gui copy

This directory is a minimal copy of `github.com/go-gui-org/go-gui`
`v0.101.1-0.20261219230049-6f7a82773502`, wired into the Go module with:

```go.mod
replace github.com/go-gui-org/go-gui => ./third_party/go-gui
```

Only the files needed to build and test the Linux packages this repository
imports (`gui`, `gui/backend`, and their dependencies, plus embedded assets,
`LICENSE`, `go.mod`, and `go.sum`) are kept. Upstream tests, examples,
documentation, and non-Linux backend sources are omitted.

## Local deviation

Stock `gui.Input` left its field `OnHover` non-static even though the callback
depends only on hover/focus/press state and never reads the pointer position.
Any pointer move inside an input therefore forced a rebuild and ran
`handleMouseMoveEvent`'s arrow reset before the next frame, flickering the
I-beam cursor.

`gui/view_input.go` sets `hoverStatic: true` on the input field config. Entering
and leaving still rebuild and repaint hover/focus state, and press/focus events
still rebuild, but an interior pointer move is an idle move that keeps the
I-beam cursor until the next frame.

When updating go-gui, carry this deviation forward (or drop this copy once
upstream marks the Input field hover static). Run focused cursor tests in
`project-manager-go/internal/ui` after any change.

## Multiline input scrollbar geometry deviation

Stock scrollbar layout sizes bars from the parent's content padding, so a
multiline `TextArea` that reserves right/bottom padding for its bars cut the
opposite bar short when it was hidden and painted over the input border.
`gui/view_scrollbar.go` lays scrollable `AccessRoleTextArea` bars inside the
field border and stops each bar at the other visible axis, keeping go-gui's
hit/drag geometry aligned with the app's `gui.DrawCanvas` TorOS overlay. Run
the focused multiline scrollbar tests in `project-manager-go/internal/ui`
after any change and carry this deviation forward when updating go-gui.

## Wayland output-targeted fullscreen

For live testing, this fork tracks `wl_output` names (binding v4 when offered)
and adds `Window.SetFullscreenOnOutput(outputName string) error`, which requests
fullscreen on a named wayland output either through xdg-shell or libdecor. It
is a Wayland-only capability; X11 and other platforms return a clear error,
and calls before the native backend attaches also return an error. The
window placement and scrollbar deviations above stay.

## Native Wayland layer-shell windows

`gui.WindowCfg.LayerShell` (`gui/layer_shell.go`,
`LayerShellConfig{Output, Layer}` with `LayerShellBackground`/`Bottom`/`Top`/
`Overlay`) creates a window as a `zwlr_layer_shell_v1` surface instead of an
`xdg_toplevel`. It is native-Wayland-only and requires the compositor to
advertise `zwlr_layer_shell_v1` (bindings added under
`gui/backend/internal/wl`). The surface is anchored to all four edges on the
named output (empty `Output` lets the compositor choose), sets size 0×0,
exclusive zone -1, keyboard interactivity none, an empty input region, is
non-focusable and skipped by taskbars/switchers; it is intended for
unattended and live-testing windows. The configure event is acknowledged with
`ack_configure` and applies the assigned size through the existing rendering,
scale, and presentation path; `closed` dispatches the normal close request.
`SetFullscreen`, `SetFullscreenOnOutput`, minimize/maximize/restore, resize,
and move are safe no-ops/errors on a layer window. When `LayerShell` is set,
window creation never falls back to an activating X11 window: failures return
an error, exposed through the exported `gl.RunE` / `backend.RunE` (used by
`ui.MainWithOptions`) instead of a panic.

The fork additionally exposes `Shape.EffectiveID()` (the scoped ID stamped on
a shape in the last frame) and `Window.TestSettle()` (flush queued commands
and settle layout) for live control observation and actions. The window
placement and scrollbar deviations above stay.
