package ui

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestSegmentedControlKeyboardFocusShowsAccentBorder(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		Width: 240, Height: 60,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return appSegmentedControl(appSegmentedControlConfig{
					ID: "scope", A11YLabel: "Scope",
					Options: []appSegmentOption{
						{ID: "scope-active", Label: "Active", Value: "active", Selected: true},
						{ID: "scope-archived", Label: "Archived", Value: "archived"},
					},
				})
			})
		},
	})
	w.TestRender(nil)
	w.SetFocus("scope")
	layout := w.TestRender(nil)
	track, ok := layout.FindByID("scope")
	if !ok || track.Shape == nil {
		t.Fatal("scope segmented control missing from layout")
	}
	if track.Shape.ColorBorder != torOSAccent {
		t.Fatalf("focused segmented control border = %v, want accent %v", track.Shape.ColorBorder, torOSAccent)
	}
}
