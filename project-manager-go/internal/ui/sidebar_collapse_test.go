package ui

import (
	"errors"
	"testing"
)

func sidebarCollapseTestWorkState(t *testing.T) *appState {
	t.Helper()
	state := navigationTestState(t)
	state.selectedWorkspace = "alpha-id"
	state.showWorkPage = true
	state.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket",
		ActiveTab: "ticket", SessionID: "ses_alpha", generation: 1,
	}
	state.workTicket.loaded = true
	return state
}

func TestPersistentSidebarHasNoRailOrCollapseControls(t *testing.T) {
	state := sidebarCollapseTestWorkState(t)
	w := navigationTestWindow(t, state)
	for _, id := range []string{
		"app-navigation-rail", "navigation-toggle",
		"ticket-sidebar-gutter", "ticket-work-sidebar-toggle",
		"ticket-sidebar-controls", "ticket-sidebar-title",
	} {
		if ids := w.ResolveID(id); len(ids) != 0 {
			t.Fatalf("removed navigation control %q still rendered: %v", id, ids)
		}
	}
}

func TestTicketSidebarRemains280PixelsOnEveryWorkTab(t *testing.T) {
	for _, tab := range []string{"ticket", "docs", "terminal", "changeReview"} {
		t.Run(tab, func(t *testing.T) {
			state := sidebarCollapseTestWorkState(t)
			state.setTicketWorkActiveTab(tab)
			w := navigationTestWindow(t, state)
			layout := w.TestRender(nil)

			sidebarIDs := w.ResolveID("ticket-sidebar")
			if len(sidebarIDs) == 0 {
				t.Fatalf("%s tab dropped the persistent ticket sidebar: %v", tab, w.EffectiveIDs())
			}
			sidebar, ok := layout.FindByID(sidebarIDs[0])
			if !ok || sidebar.Shape == nil {
				t.Fatalf("%s tab ticket sidebar layout missing", tab)
			}
			if sidebar.Shape.Width != secondSidebarWidth {
				t.Fatalf("%s tab sidebar width = %.1f, want %.1f", tab, sidebar.Shape.Width, secondSidebarWidth)
			}
			for _, id := range []string{
				"ticket-sidebar-gutter", "ticket-work-sidebar-toggle",
				"ticket-sidebar-controls", "ticket-sidebar-title",
			} {
				if ids := w.ResolveID(id); len(ids) != 0 {
					t.Fatalf("%s tab rendered removed control %q: %v", tab, id, ids)
				}
			}
			heading := findChangeReviewTestLayout(layout, "page-heading")
			if heading == nil || heading.Shape == nil {
				t.Fatalf("%s tab work heading missing", tab)
			}
			if heading.Shape.X < sidebar.Shape.X+sidebar.Shape.Width-0.5 {
				t.Fatalf("%s tab page heading x=%.1f overlaps sidebar right=%.1f",
					tab, heading.Shape.X, sidebar.Shape.X+sidebar.Shape.Width)
			}
			if got, want := navigatorContentWidth(w), float32(1100)-secondSidebarColumnWidth; got != want {
				t.Fatalf("%s tab navigator content width = %.1f, want %.1f", tab, got, want)
			}
		})
	}
}

func TestSidebarIsPresentOnEveryDestination(t *testing.T) {
	cases := []struct {
		name  string
		apply func(*appState)
	}{
		{"tickets", func(*appState) {}},
		{"workspaces", func(s *appState) {
			s.showTicketsDestination = false
			s.showWorkspaces = true
		}},
		{"pull requests tab", func(s *appState) {
			s.showTicketsDestination = false
			s.showWorkspaces = true
			s.showPullRequests = true
			s.pullRequests.initialized = true
		}},
		{"quick requests page", func(s *appState) {
			s.showTicketsDestination = false
			s.showQuickRequests = true
			s.quickRequests.loaded = true
		}},
		{"quick request terminal", func(s *appState) {
			s.showTicketsDestination = false
			s.showQuickRequests = true
			s.activeQuickRequestID = "qr1"
			s.quickPage = quickRequestPageState{TaskID: "qr1", Name: "Fix build", Error: errors.New("session unavailable")}
			s.quickRequests.loaded = true
		}},
		{"settings models", func(s *appState) {
			s.showTicketsDestination = false
			s.showSettings = true
			s.settingsSection = settingsSectionModels
		}},
		{"settings ports", func(s *appState) {
			s.showTicketsDestination = false
			s.showSettings = true
			s.settingsSection = settingsSectionPorts
		}},
		{"settings repositories", func(s *appState) {
			s.showTicketsDestination = false
			s.showSettings = true
			s.settingsSection = settingsSectionRepositories
			s.repositoryState.loaded = true
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := navigationTestState(t)
			state.quickRequests.loaded = true
			state.repositoryState.loaded = true
			state.model = modelState{loaded: true, catalog: settingsTestCatalog()}
			tc.apply(state)
			w := navigationTestWindow(t, state)
			layout := w.TestRender(nil)
			sidebarIDs := w.ResolveID("ticket-sidebar")
			if len(sidebarIDs) == 0 {
				t.Fatalf("%s dropped the ticket sidebar: %v", tc.name, w.EffectiveIDs())
			}
			sidebar, ok := layout.FindByID(sidebarIDs[0])
			if !ok || sidebar.Shape == nil {
				t.Fatalf("%s ticket sidebar layout missing", tc.name)
			}
			if sidebar.Shape.Width != secondSidebarWidth {
				t.Fatalf("%s sidebar width = %.1f, want %.1f", tc.name, sidebar.Shape.Width, secondSidebarWidth)
			}
			// The 1px window frame sits before the sidebar, so it starts at x=0
			// or x=1 while remaining the leftmost column.
			if sidebar.Shape.X < 0 || sidebar.Shape.X > 1.5 {
				t.Fatalf("%s sidebar x = %.1f, want leftmost column", tc.name, sidebar.Shape.X)
			}
			if len(w.ResolveID("app-navigation-rail")) != 0 {
				t.Fatalf("%s still renders the removed navigation rail", tc.name)
			}
			for _, id := range []string{"global-create-menu-toggle", "sidebar-mode-tickets", "sidebar-mode-qrs", "nav-workspaces", "nav-ports", "nav-repositories", "nav-settings"} {
				if len(w.ResolveID(id)) == 0 {
					t.Fatalf("%s sidebar missing %q: %v", tc.name, id, w.EffectiveIDs())
				}
			}
		})
	}
}
