package ui

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func breadcrumbTextStyle(t *testing.T, w *gui.Window, layout *gui.Layout, crumbID string) gui.TextStyle {
	t.Helper()
	ids := w.ResolveID(gui.ScopeID("page-heading", "crumb", crumbID))
	if len(ids) == 0 {
		t.Fatalf("breadcrumb %q missing: %v", crumbID, w.EffectiveIDs())
	}
	node, ok := layout.FindByID(ids[0])
	if !ok || node == nil || node.Shape == nil {
		t.Fatalf("breadcrumb %q layout missing", crumbID)
	}
	var findText func(*gui.Layout) *gui.Layout
	findText = func(l *gui.Layout) *gui.Layout {
		if l == nil {
			return nil
		}
		if l.Shape != nil && l.Shape.TC != nil && l.Shape.TC.TextStyle != nil {
			return l
		}
		for i := range l.Children {
			if found := findText(&l.Children[i]); found != nil {
				return found
			}
		}
		return nil
	}
	text := findText(node)
	if text == nil {
		t.Fatalf("breadcrumb %q text style missing", crumbID)
	}
	return *text.Shape.TC.TextStyle
}

func sameAncestorStyle(a, b gui.TextStyle) bool {
	return a.Size == b.Size && a.Color.Eq(b.Color) && a.Typeface == b.Typeface &&
		a.LetterSpacing == b.LetterSpacing && a.Family == b.Family
}

func TestBreadcrumbAncestorsShareExplicitDisabledStyleAcrossHeadingVariants(t *testing.T) {
	render := func(name string, view func(*gui.Window) gui.View) *gui.Window {
		t.Helper()
		w := gui.NewTestWindow(t, gui.WindowCfg{
			Width: 900, Height: 240,
			OnInit: func(w *gui.Window) { w.SetView(view) },
		})
		w.SetSvgParser(featureSVGParser{})
		return w
	}

	simpleState := navigationTestState(t)
	simpleW := render("simple", func(win *gui.Window) gui.View {
		return pageLayout(destinationWorkspaces, "Simple page", []string{"Workspaces"}, gui.Column(gui.ContainerCfg{Sizing: gui.FillFill}))
	})
	simpleLayout := simpleW.TestRender(nil)
	simpleAncestor := breadcrumbTextStyle(t, simpleW, simpleLayout, "ancestor-0")
	simpleTitle := breadcrumbTextStyle(t, simpleW, simpleLayout, "title")
	_ = simpleState

	browserState := navigationTestState(t)
	browserState.selectedWorkspace = "alpha-id"
	browserState.workspace = "Alpha"
	browserW := navigationTestWindow(t, browserState)
	browserLayout := browserW.TestRender(nil)
	browserWorkspaces := breadcrumbTextStyle(t, browserW, browserLayout, "ancestor-0")
	browserWorkspace := breadcrumbTextStyle(t, browserW, browserLayout, "ancestor-1")
	browserTitle := breadcrumbTextStyle(t, browserW, browserLayout, "title")

	workState := navigationTestState(t)
	workState.selectedWorkspace = "alpha-id"
	workState.workspace = "Alpha"
	workState.showWorkPage = true
	workState.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket",
		ActiveTab: "ticket", generation: 1,
	}
	workState.workTicket.loaded = true
	workW := navigationTestWindow(t, workState)
	workLayout := workW.TestRender(nil)
	workWorkspaces := breadcrumbTextStyle(t, workW, workLayout, "ancestor-0")
	workWorkspace := breadcrumbTextStyle(t, workW, workLayout, "ancestor-1")
	workTickets := breadcrumbTextStyle(t, workW, workLayout, "ancestor-2")
	workTitle := breadcrumbTextStyle(t, workW, workLayout, "title")

	ancestorStyles := []struct {
		name  string
		style gui.TextStyle
	}{
		{"simple disabled", simpleAncestor},
		{"browser enabled Workspaces", browserWorkspaces},
		{"browser disabled workspace", browserWorkspace},
		{"work Workspaces", workWorkspaces},
		{"work workspace", workWorkspace},
		{"work Tickets", workTickets},
	}
	base := browserWorkspaces
	for _, item := range ancestorStyles[1:] {
		if !sameAncestorStyle(item.style, base) {
			t.Fatalf("%s style %+v does not match enabled ancestor style %+v", item.name, item.style, base)
		}
	}
	if simpleAncestor.Size != base.Size || simpleAncestor.Color.Eq(c64GrayBridgeText) {
		t.Fatalf("disabled ancestor should keep small muted ancestor typography: %+v vs %+v", simpleAncestor, base)
	}
	for _, item := range []struct {
		name  string
		style gui.TextStyle
	}{
		{"simple title", simpleTitle},
		{"browser title", browserTitle},
		{"work title", workTitle},
	} {
		if item.style.Size != 13 || !item.style.Color.Eq(c64GrayBridgeText) {
			t.Fatalf("%s style = %+v, want 13px dark selected title", item.name, item.style)
		}
		if sameAncestorStyle(item.style, base) {
			t.Fatalf("%s must stay visually distinct from ancestor crumbs", item.name)
		}
	}
}

func TestTopLevelDestinationBreadcrumbsUseSingleDestinationTitle(t *testing.T) {
	for _, tc := range []struct {
		name        string
		destination string
		title       string
	}{
		{"tickets", destinationTickets, "Tickets"},
		{"quick requests", destinationQuickRequests, "Quick Requests"},
		{"workspaces", destinationWorkspaces, "Workspaces"},
		{"pull requests", destinationPullRequests, "Pull requests"},
		{"ports", destinationPorts, "Ports"},
		{"repositories", destinationRepositories, "Repositories"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := navigationTestState(t)
			state.showTicketsDestination = tc.destination == destinationTickets
			state.showWorkspaces = tc.destination == destinationWorkspaces
			state.showRepositories = tc.destination == destinationRepositories
			state.showPorts = tc.destination == destinationPorts
			state.showQuickRequests = tc.destination == destinationQuickRequests
			state.showPullRequests = tc.destination == destinationPullRequests
			state.repositoryState.loaded = true
			state.quickRequests.loaded = true
			w := secondSidebarTestWindow(t, state, 1100)
			layout := w.TestRender(nil)
			if ids := w.ResolveID(gui.ScopeID("page-heading", "crumb", "ancestor-0")); len(ids) != 0 {
				t.Fatalf("%s top-level page should not render ancestor crumbs: %v", tc.name, ids)
			}
			heading := findChangeReviewTestLayout(layout, "page-heading")
			if heading == nil || !portsTestHasText(heading, tc.title) {
				t.Fatalf("%s top-level page heading missing %q", tc.name, tc.title)
			}
		})
	}
}

func TestWorkspaceTicketBreadcrumbsKeepClickableLeadingCrumbsAndDisabledWorkspaceLocation(t *testing.T) {
	state := navigationTestState(t)
	state.selectedWorkspace = "alpha-id"
	state.workspace = "Alpha"
	w := navigationTestWindow(t, state)
	w.TestRender(nil)

	// Workspace location crumb is a styled non-interactive location: it has
	// no click handler.
	if ids := w.ResolveID(gui.ScopeID("page-heading", "crumb", "ancestor-1")); len(ids) > 0 {
		if err := w.TestClick(ids[0]); err == nil {
			t.Fatal("workspace location crumb should not be clickable")
		}
	}
	if state.showWorkspaces || state.selectedWorkspace != "alpha-id" {
		t.Fatalf("workspace location crumb should not be interactive: workspaces=%v selected=%q", state.showWorkspaces, state.selectedWorkspace)
	}
	// Workspaces crumb remains clickable.
	navigationTestClick(t, w, gui.ScopeID("page-heading", "crumb", "ancestor-0"))
	if !state.showWorkspaces || state.currentDestination() != destinationWorkspaces {
		t.Fatal("Workspaces crumb did not open the Workspaces destination")
	}

	// Work page leading crumbs all remain clickable; workspace/Tickets return
	// to the browser without closing the active work session.
	workState := navigationTestState(t)
	workState.selectedWorkspace = "alpha-id"
	workState.workspace = "Alpha"
	workState.showWorkPage = true
	workState.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket", SessionID: "ses_alpha",
		ActiveTab: "ticket", generation: 1,
	}
	workState.workTicket.loaded = true
	workW := navigationTestWindow(t, workState)
	workW.TestRender(nil)
	navigationTestClick(t, workW, gui.ScopeID("page-heading", "crumb", "ancestor-1"))
	if workState.showWorkPage || workState.showTicketsDestination {
		t.Fatalf("workspace crumb should return to the ticket browser: work=%v destination=%v", workState.showWorkPage, workState.showTicketsDestination)
	}
	if !workState.work.Active || workState.work.SessionID != "ses_alpha" {
		t.Fatalf("workspace crumb closed the active work session: %+v", workState.work)
	}
	workState.showWorkPage = true
	workW.TestRender(nil)
	navigationTestClick(t, workW, gui.ScopeID("page-heading", "crumb", "ancestor-2"))
	if workState.showWorkPage || !workState.work.Active || workState.work.SessionID != "ses_alpha" {
		t.Fatalf("Tickets crumb should return to browser keeping the session: show=%v work=%+v", workState.showWorkPage, workState.work)
	}
	workState.showWorkPage = true
	workW.TestRender(nil)
	navigationTestClick(t, workW, gui.ScopeID("page-heading", "crumb", "ancestor-0"))
	if !workState.showWorkspaces || workState.currentDestination() != destinationWorkspaces {
		t.Fatal("Workspaces crumb on the work page did not open Workspaces")
	}
}
