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

func TestSegmentedControlTrackBackgroundDefaultsAndOverrides(t *testing.T) {
	render := func(cfg appSegmentedControlConfig) (*gui.Window, *gui.Layout) {
		t.Helper()
		w := gui.NewTestWindow(t, gui.WindowCfg{
			Width: 240, Height: 80,
			OnInit: func(w *gui.Window) {
				w.SetView(func(*gui.Window) gui.View {
					return appSegmentedControl(cfg)
				})
			},
		})
		return w, w.TestRender(nil)
	}
	options := []appSegmentOption{
		{ID: "scope-active", Label: "Active", Value: "active", Selected: true},
		{ID: "scope-archived", Label: "Archived", Value: "archived"},
	}
	w, layout := render(appSegmentedControlConfig{
		ID: "scope", A11YLabel: "Scope", Options: options,
	})
	track := sidebarTestNode(t, w, layout, "scope")
	if !track.Shape.Color.Eq(torOSPage) {
		t.Fatalf("default segmented control track fill = %+v, want torOSPage %+v", track.Shape.Color, torOSPage)
	}
	if track.Shape.SizeBorder != 1 || !track.Shape.ColorBorder.Eq(torOSControlBorder) {
		t.Fatalf("default segmented control border = %.1f/%+v, want shared 1px %+v",
			track.Shape.SizeBorder, track.Shape.ColorBorder, torOSControlBorder)
	}
	if track.Shape.Height != appSegmentedControlHeight || track.Shape.Radius != appButtonCornerRadius {
		t.Fatalf("default segmented control height/radius = %.1f/%.1f, want %.1f/%g",
			track.Shape.Height, track.Shape.Radius, appSegmentedControlHeight, appButtonCornerRadius)
	}

	customBackground := gui.Hex(0xEEEEEE)
	w, layout = render(appSegmentedControlConfig{
		ID: "scope", A11YLabel: "Scope", Background: customBackground, Options: options,
	})
	track = sidebarTestNode(t, w, layout, "scope")
	if !track.Shape.Color.Eq(customBackground) || track.Shape.Color.Eq(torOSPage) {
		t.Fatalf("custom segmented control track fill = %+v, want explicit background %+v",
			track.Shape.Color, customBackground)
	}
	if track.Shape.SizeBorder != 1 || !track.Shape.ColorBorder.Eq(torOSControlBorder) {
		t.Fatalf("custom background must keep shared border: %g/%+v",
			track.Shape.SizeBorder, track.Shape.ColorBorder)
	}
	selected := sidebarTestNode(t, w, layout, "scope-active")
	if !selected.Shape.Color.Eq(torOSControlWhite) || !selected.Shape.ColorBorder.Eq(torOSControlBorder) ||
		selected.Shape.SizeBorder != 1 {
		t.Fatalf("selected segment = %+v border %.1f/%+v, want shared white default face with light border",
			selected.Shape.Color, selected.Shape.SizeBorder, selected.Shape.ColorBorder)
	}
	inactive := sidebarTestNode(t, w, layout, "scope-archived")
	if inactive.Shape.Color.A != 0 || inactive.Shape.ColorBorder.A != 0 {
		t.Fatalf("inactive segment = fill %+v border %+v, want transparent flat face",
			inactive.Shape.Color, inactive.Shape.ColorBorder)
	}
}

func TestSidebarSwitcherUsesSharedSegmentedControlStyling(t *testing.T) {
	state := navigationTestState(t)
	state.quickRequests.loaded = true
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	mode := sidebarTestNode(t, w, layout, "sidebar-mode-control")
	if !mode.Shape.Color.Eq(torOSPage) {
		t.Fatalf("sidebar switcher track fill = %+v, want torOSPage %+v", mode.Shape.Color, torOSPage)
	}
	if mode.Shape.SizeBorder != 1 || !mode.Shape.ColorBorder.Eq(torOSControlBorder) {
		t.Fatalf("sidebar switcher track border = %.1f/%+v, want shared 1px %+v",
			mode.Shape.SizeBorder, mode.Shape.ColorBorder, torOSControlBorder)
	}
	if mode.Shape.Height != appSegmentedControlHeight || mode.Shape.Radius != appButtonCornerRadius {
		t.Fatalf("sidebar switcher height/radius = %.1f/%.1f, want shared %.1f/%g",
			mode.Shape.Height, mode.Shape.Radius, appSegmentedControlHeight, appButtonCornerRadius)
	}
	selected := sidebarTestNode(t, w, layout, "sidebar-mode-tickets")
	if !selected.Shape.Color.Eq(torOSControlWhite) || !selected.Shape.ColorBorder.Eq(torOSControlBorder) ||
		selected.Shape.SizeBorder != 1 || selected.Shape.Radius != appButtonCornerRadius {
		t.Fatalf("selected sidebar segment = fill %+v border %.1f/%+v radius %.1f, want shared white default face",
			selected.Shape.Color, selected.Shape.SizeBorder, selected.Shape.ColorBorder, selected.Shape.Radius)
	}
	inactive := sidebarTestNode(t, w, layout, "sidebar-mode-qrs")
	if inactive.Shape.Color.A != 0 || inactive.Shape.ColorBorder.A != 0 {
		t.Fatalf("inactive sidebar segment = fill %+v border %+v, want flat transparent face",
			inactive.Shape.Color, inactive.Shape.ColorBorder)
	}

	// Inactive segments use the shared light-control hover/press fill even
	// inside the sidebar scope.
	x, y := inactive.Shape.X+inactive.Shape.Width/2, inactive.Shape.Y+inactive.Shape.Height/2
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: x, MouseY: y})
	hover := sidebarTestNode(t, w, w.TestRender(nil), "sidebar-mode-qrs").Shape.Color
	if !hover.Eq(torOSControlHover) {
		t.Fatalf("inactive sidebar segment hover fill = %+v, want shared %+v", hover, torOSControlHover)
	}
	w.EventFn(&gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
	pressed := sidebarTestNode(t, w, w.TestRender(nil), "sidebar-mode-qrs").Shape.Color
	if !pressed.Eq(torOSActive) {
		t.Fatalf("inactive sidebar segment pressed fill = %+v, want shared %+v", pressed, torOSActive)
	}
	w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: 1, MouseY: 1})
	w.TestRender(nil)
}
