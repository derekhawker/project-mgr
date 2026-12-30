# Local go-term copy

This directory is a minimal copy of `github.com/go-gui-org/go-term`
**v0.18.0**, wired into the Go module with:

```go.mod
replace github.com/go-gui-org/go-term => ./third_party/go-term
```

Only the files required to build package `github.com/go-gui-org/go-term/term`
(non-test `term/*.go`, `term/themes_bundled.txt`, `internal/atomicfile`,
`internal/opener`, `internal/recfmt`, `LICENSE`, `go.mod`, and `go.sum`) are
kept. Examples, workspace/docs, and upstream tests are omitted.

## Local deviation

Upstream v0.18.0 recognizes only `ModSuper` (Cmd/Super) for link hover,
modifier hover re-sync, and mouse-reporting link press interception, while
release already accepts both `ModSuper` and `ModCtrl`. On Linux/macOS the
desktop often consumes Super, and OpenCode enables mouse reporting, so
Ctrl+click reached the child instead of opening links.

`term/widget_mouse.go` adds `linkModifierHeld(m gui.Modifier) bool` returning
true for `ModSuper` or `ModCtrl`, and uses it consistently for:

- pointer hover tracking (`onMouseMove`),
- modifier hover re-sync (`syncHoverForModifiers`),
- mouse-reporting link press interception (`onClick` `cmdLink`),
- link release handling (`onMouseUp`).

Non-link Ctrl+click still reports to the child with the SGR Ctrl modifier bit
intact. The URL scheme allowlist (`http`, `https`, `mailto`) and non-shell OS
opener behavior are unchanged.

When updating go-term, carry this deviation forward (or drop this copy once
upstream accepts Ctrl for the same link gestures). Run the focused regression
test in `term/` after any change:

```sh
cd project-manager-go/third_party/go-term && go test ./term -run LinkGesture -count=1
```
