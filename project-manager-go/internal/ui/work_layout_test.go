package ui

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

func TestTicketWorkCollapsesSidebarAndTicketsBreadcrumbRestoresIt(t *testing.T) {
	state := navigationTestState(t)
	state.selectedWorkspace = "alpha-id"
	state.showWorkPage = true
	state.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket",
		ActiveTab: "ticket", generation: 1,
	}
	state.workTicket.loaded = true
	w := navigationTestWindow(t, state)

	layout := w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar")) != 0 || len(w.ResolveID("ticket-sidebar-tickets")) != 0 {
		t.Fatalf("ticket work page should collapse the ticket sidebar: %v", w.EffectiveIDs())
	}
	gutterIDs := w.ResolveID("ticket-sidebar-gutter")
	if len(gutterIDs) == 0 || len(w.ResolveID("ticket-work-sidebar-toggle")) == 0 {
		t.Fatalf("collapsed ticket work page should keep a 24px gutter and toggle: %v", w.EffectiveIDs())
	}
	gutter := findChangeReviewTestLayout(layout, gutterIDs[0])
	if gutter == nil || gutter.Shape == nil || gutter.Shape.Width != ticketWorkSidebarGutterWidth {
		t.Fatalf("collapsed sidebar gutter = %+v, want width %.1f", gutter, ticketWorkSidebarGutterWidth)
	}
	if len(w.ResolveID("ticket-work-toolbar")) == 0 {
		t.Fatal("ticket work toolbar missing while sidebar is collapsed")
	}
	workingWidth := navigatorContentWidth(w)
	if want := float32(1100) - navigationRailWidthForWindow(w) - ticketWorkSidebarGutterWidth; workingWidth != want {
		t.Fatalf("working navigator content width = %.1f, want %.1f with 24px gutter", workingWidth, want)
	}
	toolbar := findChangeReviewTestLayout(layout, "ticket-work-toolbar")
	if toolbar == nil || toolbar.Shape == nil {
		t.Fatal("ticket work toolbar layout missing")
	}
	railWidth := navigationRailWidthForWindow(w)
	if toolbar.Shape.X > railWidth+ticketWorkSidebarGutterWidth+16 || toolbar.Shape.X+toolbar.Shape.Width < 1090 {
		t.Fatalf("collapsed work content should span the workspace width beside the gutter: x=%.1f width=%.1f rail=%.1f",
			toolbar.Shape.X, toolbar.Shape.Width, railWidth)
	}

	navigationTestClick(t, w, gui.ScopeID("page-heading", "crumb", "ancestor-2"))
	if state.showWorkPage {
		t.Fatal("clicking Tickets breadcrumb did not return to the ticket browser")
	}
	if state.activeQuickRequestID != "" || !state.work.Active {
		t.Fatalf("Tickets breadcrumb should keep the ticket session active: quick=%q work=%+v", state.activeQuickRequestID, state.work)
	}
	w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar")) == 0 {
		t.Fatalf("returning to the ticket browser should restore the ticket sidebar: %v", w.EffectiveIDs())
	}
	wantDelta := workspaceSidebarWidth - ticketWorkSidebarGutterWidth
	if after := navigatorContentWidth(w); workingWidth-after != wantDelta {
		t.Fatalf("navigator width changed by %.1f after sidebar returned, want %.1f", workingWidth-after, wantDelta)
	}
}

func TestTicketWorkSidebarGutterToggleAndDefaultCollapse(t *testing.T) {
	state := navigationTestState(t)
	state.selectedWorkspace = "alpha-id"
	state.showWorkPage = true
	state.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket",
		ActiveTab: "ticket", SessionID: "ses_alpha", generation: 1,
	}
	state.workTicket.loaded = true
	w := navigationTestWindow(t, state)

	navigationTestClick(t, w, "ticket-work-sidebar-toggle")
	if !state.ticketWorkSidebarExpanded {
		t.Fatal("gutter toggle did not expand the ticket sidebar")
	}
	layout := w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar-gutter")) != 0 {
		t.Fatalf("expanded sidebar should replace the gutter: %v", w.EffectiveIDs())
	}
	sidebarIDs := w.ResolveID("ticket-sidebar")
	if len(sidebarIDs) == 0 || len(w.ResolveID("ticket-sidebar-controls")) == 0 {
		t.Fatalf("expanded work sidebar should show panels and collapse control: %v", w.EffectiveIDs())
	}
	sidebar := findChangeReviewTestLayout(layout, sidebarIDs[0])
	if sidebar == nil || sidebar.Shape == nil || sidebar.Shape.Width != workspaceSidebarWidth {
		t.Fatalf("expanded work sidebar = %+v, want width %.1f", sidebar, workspaceSidebarWidth)
	}
	if got, want := navigatorContentWidth(w), float32(1100)-navigationRailWidthForWindow(w)-workspaceSidebarWidth; got != want {
		t.Fatalf("expanded navigator content width = %.1f, want %.1f", got, want)
	}
	if len(w.ResolveID("ticket-work-sidebar-toggle")) == 0 {
		t.Fatal("expanded work sidebar should keep the collapse toggle")
	}
	controls := findChangeReviewTestLayout(layout, "ticket-sidebar-controls")
	toggle := findChangeReviewTestLayout(layout, "ticket-work-sidebar-toggle")
	if controls == nil || controls.Shape == nil || toggle == nil || toggle.Shape == nil {
		t.Fatal("expanded work sidebar controls missing")
	}
	if controls.Shape.Width < workspaceSidebarWidth-4 {
		t.Fatalf("sidebar control row width = %.1f, want near %.1f", controls.Shape.Width, workspaceSidebarWidth)
	}
	if toggle.Shape.X < controls.Shape.X+controls.Shape.Width-28 {
		t.Fatalf("collapse toggle x=%.1f should sit at the sidebar's trailing edge", toggle.Shape.X)
	}

	navigationTestClick(t, w, "ticket-work-sidebar-toggle")
	if state.ticketWorkSidebarExpanded {
		t.Fatal("sidebar toggle did not collapse the ticket sidebar")
	}
	w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar-gutter")) == 0 || len(w.ResolveID("ticket-sidebar")) != 0 {
		t.Fatalf("collapsed sidebar should show only the gutter: %v", w.EffectiveIDs())
	}

	// Reopening the ticket workbench always starts collapsed, even after the
	// sidebar was expanded earlier.
	state.ticketWorkSidebarExpanded = true
	state.showWorkPage = false
	state.startWork(w, state.workspaces[0], "ticket.md", false)
	if !state.showWorkPage || state.ticketWorkSidebarExpanded {
		t.Fatalf("reopening ticket work should start with a collapsed sidebar: show=%v expanded=%v",
			state.showWorkPage, state.ticketWorkSidebarExpanded)
	}
	w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar-gutter")) == 0 || len(w.ResolveID("ticket-sidebar")) != 0 {
		t.Fatalf("reopened ticket work should render the collapsed gutter: %v", w.EffectiveIDs())
	}
}

func TestTicketSidebarStaysVisibleOutsideTicketWork(t *testing.T) {
	for _, tc := range []struct {
		name  string
		state *appState
	}{
		{"standalone work page", &appState{
			showWorkPage: true,
			work: workbenchState{
				Active: true, Standalone: true, TicketTitle: "OpenCode session",
				ActiveTab: "terminal", SessionID: "ses_standalone",
			},
		}},
		{"browser tool without ticket", &appState{
			showWorkPage: true,
			work: workbenchState{
				Active: true, ActiveTab: "terminal", ActiveToolID: "tool-1",
			},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.state.activeQuickRequestID != "" {
				t.Fatal("test setup should not use a Quick Request")
			}
			w := navigationTestWindow(t, tc.state)
			if len(w.ResolveID("ticket-sidebar")) == 0 {
				t.Fatalf("%s should keep the persistent ticket sidebar: %v", tc.name, w.EffectiveIDs())
			}
			if got, want := navigatorContentWidth(w), float32(1100)-navigationRailWidthForWindow(w)-workspaceSidebarWidth; got != want {
				t.Fatalf("navigator content width = %.1f, want %.1f with sidebar", got, want)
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
