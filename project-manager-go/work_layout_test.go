package main

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestTerminalWorkPageFlushesContentToWindowEdges(t *testing.T) {
	state := &appState{work: workbenchState{TicketTitle: "Work", WorkspaceName: "Workspace"}}
	probe := func(id string) gui.View {
		return gui.Column(gui.ContainerCfg{ID: id, Sizing: gui.FillFill, Padding: gui.NoPadding})
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 1000, Height: 700,
		OnInit: func(w *gui.Window) {
			w.SetView(func(w *gui.Window) gui.View {
				return workPageLayout("Work", "Workspace", nil, nil, probe("terminal-probe"))
			})
		},
	})
	layout := w.TestRender(nil)
	content := findChangeReviewTestLayout(layout, "terminal-probe")
	if content == nil {
		t.Fatal("terminal content missing")
	}
	shape := content.Shape
	if shape.X > 1.01 || shape.X+shape.Width < 998.99 {
		t.Fatalf("terminal content should span the window content width: x=%.1f width=%.1f right=%.1f", shape.X, shape.Width, shape.X+shape.Width)
	}
	if bottom := shape.Y + shape.Height; bottom < 698.99 {
		t.Fatalf("terminal content should reach the window bottom: y=%.1f height=%.1f bottom=%.1f", shape.Y, shape.Height, bottom)
	}
	heading := findChangeReviewTestLayout(layout, "page-heading")
	if heading == nil || heading.Shape.X < 8 {
		t.Fatalf("flush work page heading should keep its inset: %+v", heading)
	}
}

func TestRegularPageLayoutKeepsPaddedContentFrame(t *testing.T) {
	state := &appState{}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 1000, Height: 700,
		OnInit: func(w *gui.Window) {
			w.SetView(func(w *gui.Window) gui.View {
				return pageLayout("Page", nil, gui.Column(gui.ContainerCfg{ID: "padded-probe", Sizing: gui.FillFill, Padding: gui.NoPadding}))
			})
		},
	})
	layout := w.TestRender(nil)
	content := findChangeReviewTestLayout(layout, "padded-probe")
	if content == nil {
		t.Fatal("padded page content missing")
	}
	shape := content.Shape
	if shape.X < 8.99 || shape.X+shape.Width > 991.01 || shape.Y+shape.Height > 691.01 {
		t.Fatalf("regular page content should keep 8px frame: x=%.1f width=%.1f right=%.1f bottom=%.1f", shape.X, shape.Width, shape.X+shape.Width, shape.Y+shape.Height)
	}
}
