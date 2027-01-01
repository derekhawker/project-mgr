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
				return workPageHeadingSpec(destinationTickets, "Work", "Workspace", nil, nil).Layout(probe("terminal-probe"), true)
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

func TestRegularPageLayoutKeepsFlushContentFrame(t *testing.T) {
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
	if shape.X > 1.01 || shape.X+shape.Width < 998.99 || shape.Y+shape.Height < 698.99 {
		t.Fatalf("regular page content should stay flush to the window frame: x=%.1f width=%.1f right=%.1f bottom=%.1f", shape.X, shape.Width, shape.X+shape.Width, shape.Y+shape.Height)
	}
}

func TestWorkspaceShellKeepsContentFlush(t *testing.T) {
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
		{"padded", false, 281, 999, 699},
		{"flush", true, 281, 999, 699},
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

func TestTicketWorkSidebarAutoCollapsesOnlyOnChangeReview(t *testing.T) {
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

	// Non-review tabs expand the sidebar automatically.
	w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar")) == 0 || len(w.ResolveID("ticket-sidebar-gutter")) != 0 {
		t.Fatalf("ticket tab should auto-expand the ticket sidebar: %v", w.EffectiveIDs())
	}
	if got, want := navigatorContentWidth(w), float32(1100)-navigationRailWidthForWindow(w)-secondSidebarColumnWidth; got != want {
		t.Fatalf("expanded navigator content width = %.1f, want %.1f", got, want)
	}

	// Change Review is the only tab that auto-collapses the sidebar.
	state.setTicketWorkActiveTab("changeReview")
	layout := w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar")) != 0 || len(w.ResolveID("ticket-sidebar-tickets")) != 0 {
		t.Fatalf("Change Review should collapse the ticket sidebar: %v", w.EffectiveIDs())
	}
	gutterIDs := w.ResolveID("ticket-sidebar-gutter")
	if len(gutterIDs) == 0 || len(w.ResolveID("ticket-work-sidebar-toggle")) == 0 {
		t.Fatalf("collapsed Change Review should keep a 24px gutter and toggle: %v", w.EffectiveIDs())
	}
	gutter := findChangeReviewTestLayout(layout, gutterIDs[0])
	if gutter == nil || gutter.Shape == nil || gutter.Shape.Width != ticketWorkSidebarGutterWidth {
		t.Fatalf("collapsed sidebar gutter = %+v, want width %.1f", gutter, ticketWorkSidebarGutterWidth)
	}
	if len(w.ResolveID("ticket-work-toolbar")) == 0 {
		t.Fatal("ticket work toolbar missing while sidebar is collapsed")
	}
	workingWidth := navigatorContentWidth(w)
	if want := float32(1100) - navigationRailWidthForWindow(w) - ticketWorkSidebarColumnWidth; workingWidth != want {
		t.Fatalf("working navigator content width = %.1f, want %.1f with 24px gutter", workingWidth, want)
	}
	toolbar := findChangeReviewTestLayout(layout, "ticket-work-toolbar")
	if toolbar == nil || toolbar.Shape == nil {
		t.Fatal("ticket work toolbar layout missing")
	}
	railWidth := navigationRailWidthForWindow(w)
	if toolbar.Shape.X < railWidth+ticketWorkSidebarColumnWidth || toolbar.Shape.X > railWidth+ticketWorkSidebarColumnWidth+16 || toolbar.Shape.X+toolbar.Shape.Width < 1090 {
		t.Fatalf("collapsed work content should span the workspace width beside the gutter: x=%.1f width=%.1f rail=%.1f",
			toolbar.Shape.X, toolbar.Shape.Width, railWidth)
	}

	// Clicking another tab returns to the expanded sidebar.
	state.setTicketWorkActiveTab("docs")
	w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar")) == 0 || len(w.ResolveID("ticket-sidebar-gutter")) != 0 {
		t.Fatalf("Docs tab should auto-expand the ticket sidebar: %v", w.EffectiveIDs())
	}
	state.setTicketWorkActiveTab("terminal")
	w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar")) == 0 || len(w.ResolveID("ticket-sidebar-gutter")) != 0 {
		t.Fatalf("OpenCode terminal tab should auto-expand the ticket sidebar: %v", w.EffectiveIDs())
	}

	// The Tickets breadcrumb returns to the browser and restores the sidebar
	// even when leaving the collapsed Change Review view.
	state.setTicketWorkActiveTab("changeReview")
	w.TestRender(nil)
	navigationTestClick(t, w, gui.ScopeID("page-heading", "crumb", "ancestor-2"))
	if state.showWorkPage {
		t.Fatal("clicking Tickets breadcrumb did not return to the ticket browser")
	}
	if state.activeQuickRequestID != "" || !state.work.Active {
		t.Fatalf("Tickets breadcrumb should keep the ticket session active: quick=%q work=%+v", state.activeQuickRequestID, state.work)
	}
	w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar")) == 0 || len(w.ResolveID("ticket-sidebar-gutter")) != 0 {
		t.Fatalf("returning to the ticket browser should restore the ticket sidebar: %v", w.EffectiveIDs())
	}
	wantDelta := workspaceSidebarWidth - ticketWorkSidebarGutterWidth
	if after := navigatorContentWidth(w); workingWidth-after != wantDelta {
		t.Fatalf("navigator width changed by %.1f after sidebar returned, want %.1f", workingWidth-after, wantDelta)
	}
}

func TestTicketWorkSidebarToggleAndAutoState(t *testing.T) {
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

	// Non-review tabs start expanded, but the manual toggle can still collapse them.
	w.TestRender(nil)
	navigationTestClick(t, w, "ticket-work-sidebar-toggle")
	if !ticketWorkSidebarCollapsed(state) {
		t.Fatal("sidebar toggle did not collapse the ticket sidebar")
	}
	w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar-gutter")) == 0 || len(w.ResolveID("ticket-sidebar")) != 0 {
		t.Fatalf("collapsed sidebar should show only the gutter: %v", w.EffectiveIDs())
	}

	// Clicking the already-selected tab keeps the manual override.
	navigationTestClick(t, w, "work-tab-ticket")
	if !ticketWorkSidebarCollapsed(state) || !state.ticketWorkSidebarManual {
		t.Fatalf("clicking the selected tab should preserve the manual sidebar override: collapsed=%v manual=%v",
			ticketWorkSidebarCollapsed(state), state.ticketWorkSidebarManual)
	}

	// Switching tabs restores the automatic state: non-review expands, while
	// Change Review collapses.
	state.setTicketWorkActiveTab("docs")
	w.TestRender(nil)
	if ticketWorkSidebarCollapsed(state) || len(w.ResolveID("ticket-sidebar")) == 0 {
		t.Fatalf("switching to Docs should auto-expand the sidebar: collapsed=%v ids=%v",
			ticketWorkSidebarCollapsed(state), w.EffectiveIDs())
	}
	state.setTicketWorkActiveTab("changeReview")
	layout := w.TestRender(nil)
	if !ticketWorkSidebarCollapsed(state) || len(w.ResolveID("ticket-sidebar-gutter")) == 0 {
		t.Fatalf("switching to Change Review should auto-collapse the sidebar: collapsed=%v ids=%v",
			ticketWorkSidebarCollapsed(state), w.EffectiveIDs())
	}

	// Manual expansion on Change Review remains possible until the next tab switch.
	navigationTestClick(t, w, "ticket-work-sidebar-toggle")
	layout = w.TestRender(nil)
	if ticketWorkSidebarCollapsed(state) {
		t.Fatal("gutter toggle did not expand the Change Review sidebar")
	}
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
	controls := findChangeReviewTestLayout(layout, "ticket-sidebar-controls")
	toggle := findChangeReviewTestLayout(layout, "ticket-work-sidebar-toggle")
	if controls == nil || controls.Shape == nil || toggle == nil || toggle.Shape == nil {
		t.Fatal("expanded work sidebar controls missing")
	}
	if controls.Shape.Width < workspaceSidebarWidth-0.1 {
		t.Fatalf("sidebar control row width = %.1f, want full sidebar width %.1f", controls.Shape.Width, workspaceSidebarWidth)
	}
	wantToggleRight := controls.Shape.X + controls.Shape.Width - secondSidebarPadding
	toggleRight := toggle.Shape.X + toggle.Shape.Width
	if toggleRight < wantToggleRight-0.5 || toggleRight > wantToggleRight+0.5 {
		t.Fatalf("collapse toggle right=%.1f, want shared pane padding inset %.1f", toggleRight, wantToggleRight)
	}

	navigationTestClick(t, w, "ticket-work-sidebar-toggle")
	w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar-gutter")) == 0 || len(w.ResolveID("ticket-sidebar")) != 0 {
		t.Fatalf("manual toggle should collapse the expanded sidebar: %v", w.EffectiveIDs())
	}

	// Manual overrides reset on tab switch, and reopening work restores the
	// automatic state for the current tab.
	state.setTicketWorkActiveTab("terminal")
	if ticketWorkSidebarCollapsed(state) {
		t.Fatal("terminal tab should auto-expand the sidebar")
	}
	state.ticketWorkSidebarManual = true
	state.ticketWorkSidebarExpanded = false
	state.showWorkPage = false
	state.startWork(w, state.workspaces[0], "ticket.md", workSessionOptions{})
	if !state.showWorkPage || ticketWorkSidebarCollapsed(state) {
		t.Fatalf("reopening ticket work on the terminal tab should auto-expand the sidebar: show=%v collapsed=%v",
			state.showWorkPage, ticketWorkSidebarCollapsed(state))
	}
	w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar")) == 0 || len(w.ResolveID("ticket-sidebar-gutter")) != 0 {
		t.Fatalf("reopened ticket work should render the expanded sidebar: %v", w.EffectiveIDs())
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
			if got, want := navigatorContentWidth(w), float32(1100)-navigationRailWidthForWindow(w)-secondSidebarColumnWidth; got != want {
				t.Fatalf("navigator content width = %.1f, want %.1f with sidebar", got, want)
			}
		})
	}
}

func TestDestinationPageActionBarsShareTopLeftOriginAndHeight(t *testing.T) {
	type pageCase struct {
		name      string
		group     string
		dest      string
		buttonID  string
		toolbarID string
		rightOnly bool
	}
	cases := []pageCase{
		{"workspaces", "top-level", destinationWorkspaces, "new-workspace", "workspaces-toolbar", false},
		{"quick requests", "top-level", destinationQuickRequests, "new-quick-request", "quick-request-controls", false},
		{"tickets", "top-level", destinationTickets, "recent-tickets-browse-workspaces", "recent-tickets-toolbar", true},
		{"settings repositories", "settings", destinationRepositories, "add-repository-directories", "repository-toolbar", false},
		{"settings ports", "settings", destinationPorts, "ports-refresh", "ports-toolbar", false},
	}
	type origin struct {
		x, y, h float32
	}
	origins := map[string]origin{}
	for _, tc := range cases {
		state := navigationTestState(t)
		state.showTicketsDestination = tc.dest == destinationTickets
		state.showWorkspaces = tc.dest == destinationWorkspaces
		if section, ok := settingsSectionForDestination(tc.dest); ok {
			state.showSettings = true
			state.settingsSection = section
		}
		state.showQuickRequests = tc.dest == destinationQuickRequests
		state.repositoryState.loaded = true
		state.quickRequests.loaded = true
		w := secondSidebarTestWindow(t, state, 1100)
		layout := w.TestRender(nil)
		button := findChangeReviewTestLayout(layout, tc.buttonID)
		toolbar := findChangeReviewTestLayout(layout, tc.toolbarID)
		if button == nil || button.Shape == nil || toolbar == nil || toolbar.Shape == nil {
			t.Fatalf("%s page action bar or button missing", tc.name)
		}
		if toolbar.Shape.Height != 32 {
			t.Fatalf("%s action bar height = %.1f, want shared 32", tc.name, toolbar.Shape.Height)
		}
		base, ok := origins[tc.group]
		if !ok {
			origins[tc.group] = origin{x: button.Shape.X, y: button.Shape.Y, h: button.Shape.Height}
		} else {
			if button.Shape.Y != base.y || button.Shape.Height != base.h {
				t.Fatalf("%s primary action at y=%.1f h=%.1f, want shared y=%.1f h=%.1f",
					tc.name, button.Shape.Y, button.Shape.Height, base.y, base.h)
			}
			if tc.rightOnly {
				if button.Shape.X <= 300 {
					t.Fatalf("%s trailing action x=%.1f should sit in the right content pane", tc.name, button.Shape.X)
				}
			} else if button.Shape.X != base.x {
				t.Fatalf("%s primary action x=%.1f, want shared left origin %.1f", tc.name, button.Shape.X, base.x)
			}
		}
		if tc.group == "settings" {
			sidebar := secondSidebarTestNode(t, layout, w, "settings-sidebar")
			if button.Shape.X < sidebar.Shape.X+sidebar.Shape.Width {
				t.Fatalf("%s action should sit beside the Settings sidebar: x=%.1f sidebar right=%.1f",
					tc.name, button.Shape.X, sidebar.Shape.X+sidebar.Shape.Width)
			}
		}
		if tc.dest == destinationQuickRequests {
			if findChangeReviewTestLayout(layout, "quick-request-message") != nil {
				t.Fatal("Quick Requests should not reserve an empty message row above its action bar")
			}
		}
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
