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

func TestWorkspaceShellUsesSharedPageLayout(t *testing.T) {
	probe := func(id string) gui.View {
		return gui.Column(gui.ContainerCfg{ID: id, Sizing: gui.FillFill, Padding: gui.NoPadding})
	}
	for _, tc := range []struct {
		name  string
		flush bool
	}{
		{"padded", false},
		{"flush", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := gui.NewTestWindow(t, gui.WindowCfg{
				Width: 1000, Height: 700,
				OnInit: func(w *gui.Window) {
					w.SetView(func(*gui.Window) gui.View {
						return simplePageHeading(destinationTickets, "Tickets", nil).Layout(probe("shell-probe"), tc.flush)
					})
				},
			})
			layout := w.TestRender(nil)
			content := findChangeReviewTestLayout(layout, "shell-probe")
			if content == nil || content.Shape == nil {
				t.Fatal("shell probe missing")
			}
			shape := content.Shape
			if shape.X < 0 || shape.X > 2.01 {
				t.Fatalf("shell content x = %.2f, want near the window left edge", shape.X)
			}
			if right := shape.X + shape.Width; right < 995 || right > 1000.01 {
				t.Fatalf("shell content right = %.2f, want near 1000", right)
			}
			if bottom := shape.Y + shape.Height; bottom < 695 || bottom > 700.01 {
				t.Fatalf("shell content bottom = %.2f, want near 700", bottom)
			}
		})
	}
}

func TestTicketWorkSidebarStaysFixed(t *testing.T) {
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
	layout := w.TestRender(nil)

	sidebar := findChangeReviewTestLayout(layout, "ticket-sidebar")
	if sidebar == nil || sidebar.Shape == nil || sidebar.Shape.Width != secondSidebarWidth {
		t.Fatalf("ticket work sidebar = %+v, want width %.1f", sidebar, secondSidebarWidth)
	}
	if len(w.ResolveID("ticket-sidebar-controls")) != 0 || len(w.ResolveID("ticket-sidebar-title")) != 0 {
		t.Fatal("ticket work sidebar should not show the removed Active Sessions strip")
	}
	if len(w.ResolveID("ticket-work-sidebar-toggle")) != 0 || len(w.ResolveID("ticket-sidebar-gutter")) != 0 {
		t.Fatalf("ticket sidebar should not render collapse controls: %v", w.EffectiveIDs())
	}
	if got, want := navigatorContentWidth(w), float32(1100)-secondSidebarColumnWidth; got != want {
		t.Fatalf("ticket work navigator content width = %.1f, want %.1f", got, want)
	}

	state.setTicketWorkActiveTab("changeReview")
	layout = w.TestRender(nil)
	sidebar = findChangeReviewTestLayout(layout, "ticket-sidebar")
	if sidebar == nil || sidebar.Shape == nil || sidebar.Shape.Width != secondSidebarWidth {
		t.Fatalf("Change Review sidebar = %+v, want fixed width %.1f", sidebar, secondSidebarWidth)
	}
	if len(w.ResolveID("ticket-work-toolbar")) == 0 {
		t.Fatal("ticket work toolbar missing on Change Review")
	}

	// Clicking the Tickets work heading crumb returns to the browser while
	// keeping the session and persistent sidebar.
	navigationTestClick(t, w, gui.ScopeID("page-heading", "crumb", "ancestor-2"))
	if state.showWorkPage {
		t.Fatal("clicking Tickets breadcrumb did not return to the ticket browser")
	}
	if state.activeQuickRequestID != "" || !state.work.Active {
		t.Fatalf("Tickets breadcrumb should keep the ticket session active: quick=%q work=%+v", state.activeQuickRequestID, state.work)
	}
	w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar")) == 0 {
		t.Fatalf("returning to the ticket browser should keep the ticket sidebar: %v", w.EffectiveIDs())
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
			if got, want := navigatorContentWidth(w), float32(1100)-secondSidebarColumnWidth; got != want {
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
		{"quick requests", "top-level", destinationQuickRequests, "new-quick-request", "quick-request-controls", false},
		{"tickets", "top-level", destinationTickets, "recent-tickets-browse-workspaces", "recent-tickets-toolbar", true},
		{"workspaces", "top-level", destinationWorkspaces, "new-workspace", "workspaces-toolbar", false},
		{"settings repositories", "settings", destinationRepositories, "add-repository-directories", "repository-toolbar", false},
		{"settings ports", "settings", destinationPorts, "ports-refresh", "ports-toolbar", false},
	}
	type origin struct {
		x, y, h, barY float32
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
		var tabsBar *gui.Layout
		if tc.dest == destinationWorkspaces {
			tabsBar = findChangeReviewTestLayout(layout, "workspaces-tabs")
			if tabsBar == nil || tabsBar.Shape == nil || tabsBar.Shape.Height != 32 {
				t.Fatalf("%s tabs bar missing or wrong height: %+v", tc.name, tabsBar)
			}
		}
		base, ok := origins[tc.group]
		if !ok {
			origins[tc.group] = origin{
				x: button.Shape.X, y: button.Shape.Y,
				h: button.Shape.Height, barY: toolbar.Shape.Y,
			}
		} else {
			wantY := base.y
			if tc.dest == destinationWorkspaces {
				// The Workspaces tab row sits at the shared action-bar
				// origin, pushing the Workspaces toolbar directly below it.
				if tabsBar.Shape.Y != base.barY {
					t.Fatalf("%s tabs bar y=%.1f, want shared action-bar top %.1f",
						tc.name, tabsBar.Shape.Y, base.barY)
				}
				wantY += 32
			} else if toolbar.Shape.Y != base.barY {
				t.Fatalf("%s action bar y=%.1f, want shared action-bar top %.1f",
					tc.name, toolbar.Shape.Y, base.barY)
			}
			if button.Shape.Y != wantY || button.Shape.Height != base.h {
				t.Fatalf("%s primary action at y=%.1f h=%.1f, want y=%.1f h=%.1f",
					tc.name, button.Shape.Y, button.Shape.Height, wantY, base.h)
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
			return simplePageHeading(destinationTickets, "Tickets", nil).Layout(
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
		if frame.SizeBorder != 0 || frame.ColorBorder.A != 0 {
			t.Fatalf("%s heading frame should be borderless: %.1f/%+v",
				tc.name, frame.SizeBorder, frame.ColorBorder)
		}
		bar := heading.Parent.Shape
		if padding := bar.Padding; padding.Top != 0 {
			t.Fatalf("%s masthead row top padding = %+v, want zero", tc.name, padding)
		}
		if !bar.Color.Eq(torOSPage) || bar.Height != appSegmentedControlHeight ||
			bar.SizeBorder != 0 || bar.Radius != appButtonCornerRadius {
			t.Fatalf("%s masthead bar = fill %+v height %.1f border %.1f radius %.1f, want light-grey %.1fpx flat bar",
				tc.name, bar.Color, bar.Height, bar.SizeBorder, bar.Radius, appSegmentedControlHeight)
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
