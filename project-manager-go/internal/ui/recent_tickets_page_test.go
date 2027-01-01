package ui

import (
	"errors"
	"testing"
	"time"
)

func TestTicketsDestinationListsRecentTicketsInModificationOrderAndOpensOne(t *testing.T) {
	state := navigationTestState(t)
	alpha := state.workspaces[0]
	beta := state.workspaces[1]
	state.showTicketsDestination = true
	state.recent = recentState{
		loaded: true,
		entries: []recentTicketEntry{
			{
				Workspace: alpha,
				Ticket:    ticket{Name: "ticket.md", Title: "Alpha ticket", Status: "draft", HasWorkSession: true, WorkSessionID: "ses_alpha"},
				Modified:  time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC),
			},
			{
				Workspace: beta,
				Ticket:    ticket{Name: "ticket.md", Title: "Beta ticket", Status: "in_progress", HasWorkSession: true, WorkSessionID: "ses_beta"},
				Modified:  time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC),
			},
		},
	}
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	if len(w.ResolveID("recent-tickets-page")) == 0 {
		t.Fatalf("Tickets destination did not render the recent tickets screen: %v", w.EffectiveIDs())
	}
	first, firstOK := layout.FindByID(w.ResolveID(stableWidgetID("recent-ticket-page-row", alpha.ID+"\x00ticket.md"))[0])
	second, secondOK := layout.FindByID(w.ResolveID(stableWidgetID("recent-ticket-page-row", beta.ID+"\x00ticket.md"))[0])
	if !firstOK || !secondOK || first.Shape == nil || second.Shape == nil {
		t.Fatal("recent ticket destination rows missing")
	}
	if first.Shape.Y >= second.Shape.Y {
		t.Fatalf("recent tickets not ordered by modification time: alpha y=%.1f beta y=%.1f", first.Shape.Y, second.Shape.Y)
	}
	for _, want := range []string{"Alpha ticket", "Alpha", "Draft", "Beta ticket", "Beta", "In progress"} {
		if !portsTestHasText(layout, want) {
			t.Fatalf("recent tickets screen missing %q", want)
		}
	}

	navigationTestClick(t, w, stableWidgetID("recent-ticket-page-row", alpha.ID+"\x00ticket.md"))
	navigationTestWaitWorkspace(t, w, state, alpha.ID)
	if !state.showWorkPage || !state.work.Active || state.work.TicketName != "ticket.md" {
		t.Fatalf("clicking a recent ticket did not open its workbench: show=%v work=%+v", state.showWorkPage, state.work)
	}
	if state.showTicketsDestination {
		t.Fatal("opening a recent ticket should leave the top-level Tickets screen")
	}
}

func TestClickingTicketsLeavesWorkPageDisplayWithoutClosingActiveSession(t *testing.T) {
	state := navigationTestState(t)
	state.selectedWorkspace = "alpha-id"
	state.workspace = "Alpha"
	state.showWorkPage = true
	state.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket", SessionID: "ses_alpha",
		ActiveTab: "terminal", generation: 1,
	}
	state.workTicket.loaded = true
	w := navigationTestWindow(t, state)
	if len(w.ResolveID("ticket-sidebar")) == 0 || len(w.ResolveID("ticket-sidebar-gutter")) != 0 {
		t.Fatalf("non-review ticket work tab should keep the persistent sidebar: %v", w.EffectiveIDs())
	}
	state.selectDestination(destinationTickets, w)
	w.TestRender(nil)
	if state.showWorkPage {
		t.Fatal("clicking Tickets did not leave the work page display")
	}
	if !state.showTicketsDestination || state.currentDestination() != destinationTickets {
		t.Fatalf("Tickets destination not selected: destination=%q show=%v", state.currentDestination(), state.showTicketsDestination)
	}
	if !state.work.Active || state.work.SessionID != "ses_alpha" || state.work.TicketName != "ticket.md" {
		t.Fatalf("clicking Tickets destroyed active work state: %+v", state.work)
	}
	layout := w.TestRender(nil)
	if len(w.ResolveID("recent-tickets-page")) == 0 {
		t.Fatalf("Tickets destination screen missing: %v", w.EffectiveIDs())
	}
	if len(w.ResolveID("ticket-sidebar")) == 0 {
		t.Fatalf("leaving work page should restore the full ticket sidebar: %v", w.EffectiveIDs())
	}
	if toolbar := findChangeReviewTestLayout(layout, "ticket-work-toolbar"); toolbar != nil {
		t.Fatal("work page toolbar should be hidden after clicking Tickets")
	}
}

func TestClickingTicketsFromOtherDestinationsAlwaysShowsTicketsScreen(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	for _, destination := range []string{destinationWorkspaces, destinationPullRequests, destinationQuickRequests} {
		state.selectDestination(destination, w)
		w.TestRender(nil)
		wantDestination := destination
		if destination == destinationPullRequests {
			// Pull Requests is a Workspaces tab; its destination maps to Workspaces.
			wantDestination = destinationWorkspaces
		}
		if state.currentDestination() != wantDestination {
			t.Fatalf("%s destination not selected: got %q want %q", destination, state.currentDestination(), wantDestination)
		}
		state.selectDestination(destinationTickets, w)
		w.TestRender(nil)
		if state.currentDestination() != destinationTickets || !state.showTicketsDestination {
			t.Fatalf("selecting Tickets from %s did not select Tickets: destination=%q show=%v",
				destination, state.currentDestination(), state.showTicketsDestination)
		}
		if len(w.ResolveID("recent-tickets-page")) == 0 {
			t.Fatalf("selecting Tickets from %s did not show the recent tickets screen: %v", destination, w.EffectiveIDs())
		}
	}
}

func TestRecentTicketsDestinationLoadingEmptyErrorAndActions(t *testing.T) {
	state := navigationTestState(t)
	state.showTicketsDestination = true
	state.recent = recentState{loading: true}
	w := navigationTestWindow(t, state)
	if !portsTestHasText(w.TestRender(nil), "Loading recent tickets…") {
		t.Fatal("loading recent tickets skeleton missing")
	}

	state.recent = recentState{loaded: true}
	if !portsTestHasText(w.TestRender(nil), "No recently worked-on tickets across your Workspaces.") {
		t.Fatal("empty recent tickets message missing")
	}

	state.recent = recentState{loaded: true, err: errors.New("disk unavailable")}
	if !portsTestHasText(w.TestRender(nil), "Unable to load recent tickets: disk unavailable") {
		t.Fatal("recent tickets error message missing")
	}
	navigationTestHoverShowsTooltip(t, w, "refresh-recent-tickets", "Refresh recent tickets")
	navigationTestHoverShowsTooltip(t, w, "recent-tickets-browse-workspaces", "Browse Workspaces")

	// Retrying after an initial failure must show loading instead of claiming
	// the list is empty while entries have not loaded yet.
	state.recent = recentState{loaded: true, loading: true}
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, "Loading recent tickets…") {
		t.Fatal("retry loading skeleton missing")
	}
	if portsTestHasText(layout, "No recently worked-on tickets across your Workspaces.") {
		t.Fatal("retry loading should not show the empty state")
	}

	state.recent = recentState{loaded: true}
	state.err = errors.New("database locked")
	layout = w.TestRender(nil)
	if !portsTestHasText(layout, "Unable to load Workspace tickets: database locked") {
		t.Fatal("Workspace database load error missing from Tickets destination")
	}
	if portsTestHasText(layout, "No recently worked-on tickets across your Workspaces.") {
		t.Fatal("Workspace error should not be hidden behind an empty state")
	}
	state.err = nil

	before := state.recent.generation
	navigationTestClick(t, w, "refresh-recent-tickets")
	if state.recent.generation <= before {
		t.Fatal("refresh recent tickets did not start a new load")
	}
	navigationTestClick(t, w, "recent-tickets-browse-workspaces")
	if !state.showWorkspaces || state.currentDestination() != destinationWorkspaces {
		t.Fatalf("Browse Workspaces action did not open Workspaces: destination=%q", state.currentDestination())
	}
	if len(w.ResolveID("workspaces-page")) == 0 {
		t.Fatal("Workspaces page missing after Browse Workspaces")
	}
}

func TestClickingTicketsLeavesQuickRequestPagePreservingRecordAndPageState(t *testing.T) {
	state := navigationTestState(t)
	record := quickRequestRecord{
		TaskID: "qr-1", WorkspaceID: "qr-workspace", Name: "Send weekly report",
		OriginalPrompt: "Send the weekly report", SessionID: "ses_qr", Directory: "/tmp/qr",
	}
	state.showQuickRequests = true
	state.activeQuickRequestID = record.TaskID
	state.quickPage = quickRequestPageState{
		TaskID: "qr-1", Name: record.Name, SessionID: record.SessionID,
		Directory: record.Directory, generation: 7,
	}
	state.quickRequests = quickRequestState{loaded: true, recent: []quickRequestRecord{record}}
	w := navigationTestWindow(t, state)
	if !portsTestHasText(w.TestRender(nil), record.Name) {
		t.Fatal("Quick Request page should be displayed before clicking Tickets")
	}

	state.selectDestination(destinationTickets, w)
	w.TestRender(nil)
	if state.activeQuickRequestID != "" {
		t.Fatalf("selecting Tickets should leave the Quick Request page: active=%q", state.activeQuickRequestID)
	}
	if state.showQuickRequests || !state.showTicketsDestination || state.currentDestination() != destinationTickets {
		t.Fatalf("Tickets destination not selected: destination=%q showQuickRequests=%v showTickets=%v",
			state.currentDestination(), state.showQuickRequests, state.showTicketsDestination)
	}
	if state.quickPage.TaskID != "qr-1" || state.quickPage.Name != record.Name ||
		state.quickPage.SessionID != "ses_qr" || state.quickPage.Directory != "/tmp/qr" ||
		state.quickPage.generation != 7 {
		t.Fatalf("clicking Tickets discarded Quick Request page state: %+v", state.quickPage)
	}
	if len(state.quickRequests.recent) != 1 || state.quickRequests.recent[0].TaskID != "qr-1" {
		t.Fatalf("clicking Tickets discarded Quick Request records: %+v", state.quickRequests.recent)
	}
	if len(w.ResolveID("recent-tickets-page")) == 0 {
		t.Fatalf("recent tickets screen missing after leaving Quick Request page: %v", w.EffectiveIDs())
	}
}

func TestTicketsNavFromWorkspaceBrowserShowsRecentScreenPreservingSelection(t *testing.T) {
	state := navigationTestState(t)
	state.selectedWorkspace = "alpha-id"
	state.workspace = "Alpha"
	state.selected = []string{"ticket.md"}
	w := navigationTestWindow(t, state)
	if len(w.ResolveID("workspace-ticket-controls")) == 0 {
		t.Fatal("workspace ticket browser should render before clicking Tickets")
	}
	state.selectDestination(destinationTickets, w)
	w.TestRender(nil)
	if len(w.ResolveID("recent-tickets-page")) == 0 {
		t.Fatalf("selecting Tickets did not show the top-level recent tickets screen: %v", w.EffectiveIDs())
	}
	if state.selectedWorkspace != "alpha-id" || len(state.selected) != 1 || state.selected[0] != "ticket.md" {
		t.Fatalf("Tickets nav lost underlying workspace selection: workspace=%q selected=%v", state.selectedWorkspace, state.selected)
	}
}
