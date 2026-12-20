package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

func TestSidebarTabsPreserveWorkspaceAndTicketSelection(t *testing.T) {
	root := t.TempDir()
	for _, slug := range []string{"alpha", "beta"} {
		dir := filepath.Join(root, slug)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "ticket.md"), []byte("---\ntitle: "+slug+" ticket\nstatus: draft\n---\nBody\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	state := &appState{ticketRoot: root, workspaces: []workspace{
		{ID: "alpha-id", Name: "Alpha", Slug: "alpha"},
		{ID: "beta-id", Name: "Beta", Slug: "beta"},
	}}
	w := gui.NewTestWindow(t, gui.WindowCfg{State: state, Width: 1100, Height: 720, OnInit: func(w *gui.Window) { w.SetView(ticketView) }})
	w.TestRender(nil)
	clickTab := func(tab string) {
		t.Helper()
		if err := w.TestClick(gui.ScopeID("ticket-sidebar", "ticket-tabs", "tab", tab)); err != nil {
			t.Fatalf("click %s tab: %v; ids: %v", tab, err, w.EffectiveIDs())
		}
		w.TestRender(nil)
	}
	clickWorkspace := func(id, title string) {
		t.Helper()
		ids := w.ResolveID("workspace-" + id)
		if len(ids) == 0 {
			t.Fatalf("workspace %s missing: %v", id, w.EffectiveIDs())
		}
		if err := w.TestClick(ids[0]); err != nil {
			t.Fatalf("click workspace %s: %v", id, err)
		}
		deadline := time.Now().Add(time.Second)
		for state.loading && time.Now().Before(deadline) {
			time.Sleep(time.Millisecond)
			w.PumpFrame()
			w.TestRender(nil)
		}
		if state.loading || state.selectedWorkspace != id || len(state.tickets) != 1 || state.tickets[0].Title != title {
			t.Fatalf("workspace %s not loaded: loading=%v selected=%q tickets=%+v", id, state.loading, state.selectedWorkspace, state.tickets)
		}
		w.TestRender(nil)
	}

	clickTab("workspaces")
	clickWorkspace("alpha-id", "alpha ticket")
	selectIDs := w.ResolveID(stableWidgetID("ticket-select", "ticket.md"))
	if len(selectIDs) == 0 {
		t.Fatalf("ticket select row missing: %v", w.EffectiveIDs())
	}
	if err := w.TestClick(selectIDs[0]); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	if len(state.selected) != 1 || state.selected[0] != "ticket.md" {
		t.Fatalf("ticket not selected: %v", state.selected)
	}
	clickTab("recent")
	if state.showWorkspaces || state.selectedWorkspace != "alpha-id" || len(state.selected) != 1 || state.selected[0] != "ticket.md" {
		t.Fatalf("switching to Recent lost selection: workspace=%q tickets=%v", state.selectedWorkspace, state.selected)
	}
	clickTab("workspaces")
	if !state.showWorkspaces || state.selectedWorkspace != "alpha-id" || len(state.selected) != 1 || state.selected[0] != "ticket.md" {
		t.Fatalf("returning to Workspaces lost selection: workspace=%q tickets=%v", state.selectedWorkspace, state.selected)
	}
	clickWorkspace("beta-id", "beta ticket")
	if len(state.selected) != 0 {
		t.Fatalf("changing workspace retained ticket selection: %v", state.selected)
	}
}
