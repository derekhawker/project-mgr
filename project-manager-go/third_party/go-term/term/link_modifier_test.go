package term

import (
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

// Link gesture regression tests for the local go-term patch: Ctrl and Super
// must both drive hover and open links even while the child has mouse
// reporting enabled, while non-link Ctrl+click stays the child's mouse event
// with the Ctrl modifier bit intact.

type linkGestureWriter func([]byte) (int, error)

func (f linkGestureWriter) Write(b []byte) (int, error) { return f(b) }

func newLinkGestureTerm(t *testing.T) (*Term, *[]byte) {
	t.Helper()
	buf := make([]byte, 0, 64)
	tm := &Term{
		grid:  newGrid(4, 30),
		cellW: 10,
		cellH: 20,
		pw: linkGestureWriter(func(b []byte) (int, error) {
			buf = append(buf, b...)
			return len(b), nil
		}),
	}
	tm.mouse.lastR = -1
	tm.mouse.lastC = -1
	tm.mouse.lastPX, tm.mouse.lastPY = -1, -1
	tm.mouse.hoverR.Store(-1)
	tm.mouse.hoverC.Store(-1)
	tm.grid.Mu.Lock()
	tm.grid.CursorR, tm.grid.CursorC = 0, 0
	for _, r := range "see https://go.dev now" {
		tm.grid.Put(r)
	}
	tm.grid.MouseTrack = true    // ?1000
	tm.grid.MouseTrackAny = true // ?1003
	tm.grid.MouseSGR = true      // ?1006
	tm.grid.Mu.Unlock()
	return tm, &buf
}

func linkGestureMove(tm *Term, x, y float32, mods gui.Modifier) {
	tm.onMouseMove(gui.EventCtx{Event: &gui.Event{MouseX: x, MouseY: y, Modifiers: mods}, Window: &gui.Window{}})
}

func linkGestureClick(tm *Term, x, y float32, mods gui.Modifier) {
	tm.onClick(gui.EventCtx{Event: &gui.Event{MouseX: x, MouseY: y, MouseButton: gui.MouseLeft, Modifiers: mods}, Window: &gui.Window{}})
}

func linkGestureRelease(tm *Term, x, y float32, mods gui.Modifier) {
	tm.onMouseUp(gui.EventCtx{Event: &gui.Event{MouseX: x, MouseY: y, MouseButton: gui.MouseLeft, Modifiers: mods}, Window: &gui.Window{}})
}

func TestLinkGestureHoverUnderMouseReportingAcceptsCtrlAndSuper(t *testing.T) {
	for _, tc := range []struct {
		name string
		mods gui.Modifier
	}{
		{"ctrl", gui.ModCtrl},
		{"super", gui.ModSuper},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tm, _ := newLinkGestureTerm(t)
			linkGestureMove(tm, 65, 10, tc.mods) // row 0, col 6 — inside the URL

			if tm.mouse.hoverURL != "https://go.dev" {
				t.Fatalf("hoverURL = %q, want https://go.dev", tm.mouse.hoverURL)
			}
			if len(tm.mouse.hoverSpans) == 0 {
				t.Fatal("hover spans missing; draw pass would not highlight the link")
			}
			if !tm.mouse.cmdHeld.Load() {
				t.Fatal("cmdHeld not set; link rendering would not use the hover state")
			}

			// Moving off the link while keeping the modifier clears the resolved
			// link but preserves the held modifier state.
			linkGestureMove(tm, 5, 10, tc.mods)
			if tm.mouse.hoverURL != "" {
				t.Fatalf("off-link hoverURL = %q, want empty", tm.mouse.hoverURL)
			}
			if !tm.mouse.cmdHeld.Load() {
				t.Fatal("cmdHeld cleared while modifier was still held")
			}

			// Releasing the modifier clears cmdHeld; pressing it again without
			// moving re-resolves the stored cell via syncHoverForModifiers.
			linkGestureMove(tm, 65, 10, 0)
			if tm.mouse.cmdHeld.Load() {
				t.Fatal("cmdHeld stayed true after modifier release")
			}
			tm.syncHoverForModifiers(tc.mods, &gui.Window{})
			if !tm.mouse.cmdHeld.Load() || tm.mouse.hoverURL != "https://go.dev" {
				t.Fatalf("syncHoverForModifiers: cmdHeld=%v hoverURL=%q", tm.mouse.cmdHeld.Load(), tm.mouse.hoverURL)
			}
		})
	}
}

func TestLinkGestureCtrlClickOnLinkUnderMouseReportingOpensWithoutReporting(t *testing.T) {
	for _, tc := range []struct {
		name string
		mods gui.Modifier
	}{
		{"ctrl", gui.ModCtrl},
		{"super", gui.ModSuper},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tm, buf := newLinkGestureTerm(t)
			var opened string
			orig := openURLFn
			openURLFn = func(u string) { opened = u }
			t.Cleanup(func() { openURLFn = orig })

			linkGestureClick(tm, 65, 10, tc.mods)
			if got := string(*buf); got != "" {
				t.Fatalf("press report = %q, want nothing for a link click", got)
			}
			if tm.mouse.dragReport {
				t.Fatal("dragReport set, so release would skip the open path")
			}
			linkGestureRelease(tm, 65, 10, tc.mods)
			if opened != "https://go.dev" {
				t.Fatalf("opened = %q, want https://go.dev", opened)
			}
			if got := string(*buf); got != "" {
				t.Fatalf("release report = %q, want nothing for a link click", got)
			}
		})
	}
}

func TestLinkGestureCtrlClickOSC8LinkUnderMouseReportingOpens(t *testing.T) {
	tm, buf := newLinkGestureTerm(t)
	tm.grid.Mu.Lock()
	id := tm.grid.internLink("https://example.com")
	tm.grid.At(0, 6).LinkID = id
	tm.grid.Mu.Unlock()
	var opened string
	orig := openURLFn
	openURLFn = func(u string) { opened = u }
	t.Cleanup(func() { openURLFn = orig })

	linkGestureClick(tm, 65, 10, gui.ModCtrl)
	if got := string(*buf); got != "" {
		t.Fatalf("press report = %q, want nothing", got)
	}
	linkGestureRelease(tm, 65, 10, gui.ModCtrl)
	if opened != "https://example.com" {
		t.Fatalf("opened = %q, want https://example.com", opened)
	}
}

func TestLinkGestureCtrlClickOffLinkStillReportsWithCtrlModifier(t *testing.T) {
	tm, buf := newLinkGestureTerm(t)

	linkGestureClick(tm, 5, 10, gui.ModCtrl) // col 0 — "s" of "see", not a link

	got := string(*buf)
	// SGR left press: button 0 + Ctrl bit 16, col 1, row 1.
	if !strings.Contains(got, "\x1b[<16;1;1M") {
		t.Fatalf("off-link Ctrl+click report = %q, want left press with Ctrl modifier", got)
	}
	if !tm.mouse.dragReport {
		t.Fatal("off-link Ctrl+click did not arm the child's drag reporting")
	}
}
