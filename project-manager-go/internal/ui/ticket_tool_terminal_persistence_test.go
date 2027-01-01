package ui

import (
	"testing"
)

func TestTicketToolTerminalPersistsAcrossTicketNavigation(t *testing.T) {
	state := ticketSidebarTestState(t)
	state.tickets = []ticket{
		{Name: "ticket.md", Title: "Alpha ticket", Status: "draft"},
		{Name: "second.md", Title: "Second ticket", Status: "draft"},
	}
	ticketSidebarActiveWorkState(state, "alpha-id", "Alpha", "ticket.md", "Alpha ticket")
	state.work.SessionID = "ses_alpha"
	stubTicketSidebarWorkSession(t, map[string]string{
		"alpha-id\x00ticket.md": "Alpha ticket",
		"alpha-id\x00second.md": "Second ticket",
		"beta-id\x00ticket.md":  "Beta ticket",
	})
	w := navigationTestWindow(t, state)
	t.Cleanup(func() { state.closeWorkToolTerminals() })

	script := writeTerminalTestScript(t, "#!/bin/sh\nexec /bin/sleep 30\n")
	state.startTool(w, toolTermSpec{Label: "npm run dev", Executable: script, Directory: t.TempDir()})
	waitTerminalTestUI(t, w, func() bool {
		return len(state.toolTerminals) == 1 && state.toolTerminals[0].Term != nil
	}, "ticket tool terminal did not start")
	tool := state.toolTerminals[0]
	if tool.TicketWorkspaceID != "alpha-id" || tool.TicketName != "ticket.md" {
		t.Fatalf("ticket tool terminal owner = %q/%q, want alpha-id/ticket.md",
			tool.TicketWorkspaceID, tool.TicketName)
	}
	if !tool.Term.Alive() {
		t.Fatal("ticket tool terminal process is not alive")
	}
	toolID := tool.ID
	w.TestRender(nil)
	if len(w.ResolveID(stableWidgetID("work-tab-tool", toolID))) == 0 {
		t.Fatalf("owning ticket workbench missing its tool tab: %v", w.EffectiveIDs())
	}

	// Opening another ticket in the same Workspace keeps the tool terminal
	// alive but hides its tab from the other ticket's workbench.
	state.openTicketForWork(w, state.workspaces[0], "second.md")
	w.TestRender(nil)
	waitTerminalTestUI(t, w, func() bool { return !state.work.Loading }, "second ticket did not finish opening")
	if state.work.TicketName != "second.md" || !state.showWorkPage {
		t.Fatalf("navigation did not open second ticket work: %+v", state.work)
	}
	if len(state.toolTerminals) != 1 || state.toolTerminals[0] != tool || !tool.Term.Alive() {
		t.Fatalf("switching tickets closed the ticket tool terminal: tools=%d alive=%v",
			len(state.toolTerminals), tool.Term.Alive())
	}
	if len(w.ResolveID(stableWidgetID("work-tab-tool", toolID))) != 0 {
		t.Fatal("other ticket's workbench leaked the owning ticket's tool tab")
	}

	// Opening a ticket in another Workspace also keeps the terminal alive and
	// hidden from the new ticket's workbench.
	state.openTicketForWork(w, state.workspaces[1], "ticket.md")
	w.TestRender(nil)
	waitTerminalTestUI(t, w, func() bool {
		return !state.work.Loading && !state.workspaceLoading && !state.loading
	}, "cross-workspace ticket did not finish opening")
	if state.work.WorkspaceID != "beta-id" || !tool.Term.Alive() {
		t.Fatalf("cross-workspace navigation lost the ticket tool terminal: work=%+v alive=%v",
			state.work, tool.Term.Alive())
	}
	if len(state.toolTerminals) != 1 || state.toolTerminals[0] != tool {
		t.Fatalf("cross-workspace navigation changed ticket terminals: %+v", state.toolTerminals)
	}
	if len(w.ResolveID(stableWidgetID("work-tab-tool", toolID))) != 0 {
		t.Fatal("cross-workspace ticket workbench leaked another Workspace ticket's tool tab")
	}

	// Visiting a top-level rail destination keeps running ticket terminals
	// alive; returning to the owning ticket restores its tool tab and process.
	navigationTestClick(t, w, "nav-tickets")
	if !tool.Term.Alive() || len(state.toolTerminals) != 1 || state.toolTerminals[0] != tool {
		t.Fatalf("rail page navigation closed the ticket tool terminal: tools=%d alive=%v",
			len(state.toolTerminals), tool.Term.Alive())
	}
	state.openTicketForWork(w, state.workspaces[0], "ticket.md")
	w.TestRender(nil)
	waitTerminalTestUI(t, w, func() bool {
		return !state.work.Loading && !state.workspaceLoading && !state.loading
	}, "owning ticket did not finish reopening")
	if !tool.Term.Alive() {
		t.Fatal("returning to the owning ticket found its tool terminal dead")
	}
	if len(state.toolTerminals) != 1 || state.toolTerminals[0] != tool {
		t.Fatalf("returning to the owning ticket changed tool terminals: %+v", state.toolTerminals)
	}
	tabIDs := w.ResolveID(stableWidgetID("work-tab-tool", toolID))
	if len(tabIDs) == 0 {
		t.Fatalf("returning to the owning ticket lost its persistent tool tab: %v", w.EffectiveIDs())
	}
	if err := w.TestClick(tabIDs[0]); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	if state.work.ActiveToolID != toolID || state.work.ActiveTab != "terminal" {
		t.Fatalf("selecting persistent tool tab left active tool=%q tab=%q, want %q/terminal",
			state.work.ActiveToolID, state.work.ActiveTab, toolID)
	}
}

func TestTicketToolTerminalCleanupScopes(t *testing.T) {
	state := ticketSidebarTestState(t)
	alphaOne := &toolTerminal{ID: "alpha-one", TicketWorkspaceID: "alpha-id", TicketName: "ticket.md"}
	alphaTwo := &toolTerminal{ID: "alpha-two", TicketWorkspaceID: "alpha-id", TicketName: "second.md"}
	betaOne := &toolTerminal{ID: "beta-one", TicketWorkspaceID: "beta-id", TicketName: "ticket.md"}
	state.toolTerminals = []*toolTerminal{alphaOne, alphaTwo, betaOne}

	state.closeTicketToolTerminals("alpha-id", "ticket.md")
	if len(state.toolTerminals) != 2 || state.toolTerminals[0] != alphaTwo || state.toolTerminals[1] != betaOne {
		t.Fatalf("per-ticket cleanup removed the wrong terminals: %+v", state.toolTerminals)
	}
	state.closeWorkspaceTicketToolTerminals("alpha-id")
	if len(state.toolTerminals) != 1 || state.toolTerminals[0] != betaOne {
		t.Fatalf("Workspace cleanup removed the wrong terminals: %+v", state.toolTerminals)
	}
	state.closeWorkspaceTicketToolTerminals("beta-id")
	if len(state.toolTerminals) != 0 {
		t.Fatalf("Workspace cleanup left ticket terminals: %+v", state.toolTerminals)
	}
}
