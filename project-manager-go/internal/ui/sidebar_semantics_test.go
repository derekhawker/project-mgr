package ui

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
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
	clickTab := func(destination string) {
		t.Helper()
		if destination == destinationTickets {
			state.selectDestination(destinationTickets, w)
			w.TestRender(nil)
			return
		}
		ids := w.ResolveID("nav-" + destination)
		if len(ids) == 0 {
			t.Fatalf("navigation destination %s missing: %v", destination, w.EffectiveIDs())
		}
		if err := w.TestClick(ids[0]); err != nil {
			t.Fatalf("click %s destination: %v; ids: %v", destination, err, w.EffectiveIDs())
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
	clickTab("tickets")
	if state.showWorkspaces || state.selectedWorkspace != "alpha-id" || len(state.selected) != 1 || state.selected[0] != "ticket.md" {
		t.Fatalf("switching to Tickets lost selection: workspace=%q tickets=%v", state.selectedWorkspace, state.selected)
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

func TestSidebarTicketRowContextMenuWrapperAddsNoPadding(t *testing.T) {
	entry := recentTicketEntry{
		Workspace: workspace{ID: "ws1", Name: "Alpha", Slug: "alpha"},
		Ticket:    ticketfiles.Ticket{Name: "ticket.md", Title: "A ticket"},
	}
	state := &appState{}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 280, Height: 120,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return sidebarTicketRow(win, gui.State[appState](win), entry, false, true, "recent-ticket")
			})
		},
	})
	layout := w.TestRender(nil)
	ids := w.ResolveID(stableWidgetID("ticket-row-label-menu", "ws1\x00ticket.md"))
	if len(ids) == 0 {
		t.Fatal("ticket row context menu wrapper missing")
	}
	wrapper, ok := layout.FindByID(ids[0])
	if !ok || wrapper.Shape == nil {
		t.Fatal("ticket row context menu wrapper not found in layout")
	}
	padding := wrapper.Shape.Padding
	if padding.Top != 0 || padding.Right != 0 || padding.Bottom != 0 || padding.Left != 0 {
		t.Fatalf("sidebar ticket row wrapper padding should be zero, got %+v", padding)
	}
	if len(wrapper.Children) == 0 || wrapper.Children[0].Shape == nil {
		t.Fatal("ticket row button missing inside wrapper")
	}
	button := wrapper.Children[0].Shape
	// The context-menu scope carries no default container border, so the
	// embedded row fills the wrapper edge to edge and hover/selection never
	// leaves a surface-coloured ring around the fill.
	if wrapper.Shape.SizeBorder != 0 {
		t.Fatalf("ticket row context-menu wrapper border = %g, want 0", wrapper.Shape.SizeBorder)
	}
	if button.X != wrapper.Shape.X || button.Y != wrapper.Shape.Y || button.Width != wrapper.Shape.Width {
		t.Fatalf("ticket row should fill its wrapper: wrapper=(%.1f,%.1f,%.1f) button=(%.1f,%.1f,%.1f)",
			wrapper.Shape.X, wrapper.Shape.Y, wrapper.Shape.Width, button.X, button.Y, button.Width)
	}
}
