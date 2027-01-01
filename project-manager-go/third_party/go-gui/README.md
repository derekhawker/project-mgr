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
