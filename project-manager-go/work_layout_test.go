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
				return workPageHeadingSpec(destinationTickets, "Work", "Workspace", nil, nil).layout(probe("terminal-probe"), true)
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
				return pageLayout(destinationTickets, "Page", nil, gui.Column(gui.ContainerCfg{ID: "padded-probe", Sizing: gui.FillFill, Padding: gui.NoPadding}))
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

func TestWorkspaceShellOwnsContentPaddingAndFlush(t *testing.T) {
	probe := func(id string) gui.View {
		return gui.Column(gui.ContainerCfg{ID: id, Sizing: gui.FillFill, Padding: gui.NoPadding})
	}
	for _, tc := range []struct {
		name      string
		flush     bool
		wantX     float32
		wantRight float32
		wantBot   float32
	}{
		{"padded", false, 291, 989, 689},
		{"flush", true, 282, 998, 698},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := gui.NewTestWindow(t, gui.WindowCfg{
				Width: 1000, Height: 700,
				OnInit: func(w *gui.Window) {
					w.SetView(func(*gui.Window) gui.View {
						sidebar := gui.Column(gui.ContainerCfg{Width: 280, Sizing: gui.FixedFill, Padding: gui.NoPadding})
						return workspaceShellPageLayout(
							simplePageHeading(destinationTickets, "Tickets", nil),
							sidebar, probe("shell-probe"), tc.flush,
						)
					})
				},
			})
			layout := w.TestRender(nil)
			content := findChangeReviewTestLayout(layout, "shell-probe")
			if content == nil || content.Shape == nil {
				t.Fatal("shell probe missing")
			}
			shape := content.Shape
			if shape.X < tc.wantX-0.01 || shape.X > tc.wantX+0.01 {
				t.Fatalf("shell content x = %.2f, want %.2f", shape.X, tc.wantX)
			}
			if right := shape.X + shape.Width; right < tc.wantRight-0.01 || right > tc.wantRight+0.01 {
				t.Fatalf("shell content right = %.2f, want %.2f", right, tc.wantRight)
			}
			if bottom := shape.Y + shape.Height; bottom < tc.wantBot-0.01 || bottom > tc.wantBot+0.01 {
				t.Fatalf("shell content bottom = %.2f, want %.2f", bottom, tc.wantBot)
			}
		})
	}
}

func TestPageHeadingFrameMatchesAcrossShellAndStandalonePages(t *testing.T) {
	type sample struct {
		name   string
		render func(*gui.Window) gui.View
	}
	samples := []sample{
		{"standalone", func(*gui.Window) gui.View {
			return pageLayout(destinationWorkspaces, "Workspaces", nil,
				gui.Column(gui.ContainerCfg{ID: "standalone-body", Sizing: gui.FillFill, Padding: gui.NoPadding}))
		}},
		{"workspace shell", func(*gui.Window) gui.View {
			sidebar := gui.Column(gui.ContainerCfg{Width: 280, Sizing: gui.FixedFill, Padding: gui.NoPadding})
			return workspaceShellPageLayout(
				simplePageHeading(destinationTickets, "Tickets", nil), sidebar,
				gui.Column(gui.ContainerCfg{ID: "shell-body", Sizing: gui.FillFill, Padding: gui.NoPadding}), false,
			)
		}},
	}
	var wantFrameX, wantFrameY, wantHeadingX, wantHeadingY float32
	for index, tc := range samples {
		w := gui.NewTestWindow(t, gui.WindowCfg{
			Width: 1000, Height: 700,
			OnInit: func(w *gui.Window) {
				w.SetView(func(w *gui.Window) gui.View { return tc.render(w) })
			},
		})
		layout := w.TestRender(nil)
		heading := findChangeReviewTestLayout(layout, "page-heading")
		if heading == nil || heading.Shape == nil || heading.Parent == nil || heading.Parent.Parent == nil ||
			heading.Parent.Parent.Shape == nil {
			t.Fatalf("%s page heading frame missing: %+v", tc.name, heading)
		}
		frame := heading.Parent.Parent.Shape
		if padding := frame.Padding; padding.Top != 8 || padding.Right != 8 || padding.Bottom != 0 || padding.Left != 8 {
			t.Fatalf("%s heading frame padding = %+v, want top 8 right 8 bottom 0 left 8", tc.name, padding)
		}
		if padding := heading.Parent.Shape.Padding; padding.Top != 0 {
			t.Fatalf("%s masthead row top padding = %+v, want zero", tc.name, padding)
		}
		if index == 0 {
			wantFrameX, wantFrameY = frame.X, frame.Y
			wantHeadingX, wantHeadingY = heading.Shape.X, heading.Shape.Y
			continue
		}
		if frame.X != wantFrameX || frame.Y != wantFrameY || heading.Shape.X != wantHeadingX || heading.Shape.Y != wantHeadingY {
			t.Fatalf("%s heading origin = (%.1f,%.1f) heading=(%.1f,%.1f), want same frame=(%.1f,%.1f) heading=(%.1f,%.1f)",
				tc.name, frame.X, frame.Y, heading.Shape.X, heading.Shape.Y, wantFrameX, wantFrameY, wantHeadingX, wantHeadingY)
		}
	}
}
