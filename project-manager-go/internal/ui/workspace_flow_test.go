package ui

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
	_ "modernc.org/sqlite"
)

func TestSelectWorkspaceClearsSelectionAndLoadsByID(t *testing.T) {
	root := t.TempDir()
	for slug, title := range map[string]string{"first-slug": "First ticket", "second-slug": "Second ticket"} {
		dir := filepath.Join(root, slug)
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "shared.md"), []byte("---\ntitle: "+title+"\nstatus: draft\n---\nBody\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	s := &appState{ticketRoot: root, workspaces: []workspace{
		{ID: "first-id", Name: "First", Slug: "first-slug"},
		{ID: "second-id", Name: "Second", Slug: "second-slug"},
		{ID: "missing-id", Name: "Missing", Slug: "missing-slug"},
	}}
	if err := s.selectWorkspace("first-id"); err != nil {
		t.Fatal(err)
	}
	if s.selectedWorkspace != "first-id" || len(s.tickets) != 1 || s.tickets[0].Title != "First ticket" {
		t.Fatalf("first workspace: id=%q tickets=%+v", s.selectedWorkspace, s.tickets)
	}
	s.selected = []string{"shared.md"}
	if err := s.selectWorkspace("second-id"); err != nil {
		t.Fatal(err)
	}
	if s.selectedWorkspace != "second-id" || len(s.selected) != 0 || len(s.tickets) != 1 || s.tickets[0].Title != "Second ticket" {
		t.Fatalf("second workspace: id=%q selected=%v tickets=%+v", s.selectedWorkspace, s.selected, s.tickets)
	}
	s.selected = []string{"shared.md"}
	if err := os.WriteFile(filepath.Join(root, "missing-slug"), []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := s.selectWorkspace("missing-id"); err == nil {
		t.Fatal("expected ticket directory error")
	}
	if len(s.selected) != 0 || len(s.tickets) != 0 {
		t.Fatalf("stale state after directory error: selected=%v tickets=%+v", s.selected, s.tickets)
	}

	if err := s.selectWorkspace("first-id"); err != nil {
		t.Fatal(err)
	}
	s.selected = []string{"shared.md"}
	if err := s.selectWorkspace("second-slug"); err == nil {
		t.Fatal("slug must not be accepted as a workspace ID")
	}
	if len(s.selected) != 0 || len(s.tickets) != 0 {
		t.Fatalf("stale state after unknown ID: selected=%v tickets=%+v", s.selected, s.tickets)
	}
}

func TestWorkspaceNavigationOpensTicketList(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "alpha"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "alpha", "ticket.md"), []byte("---\ntitle: Ticket\nstatus: draft\n---\nBody\n"), 0600); err != nil {
		t.Fatal(err)
	}
	state := &appState{ticketRoot: root, workspaces: []workspace{{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}}}
	w := gui.NewTestWindow(t, gui.WindowCfg{State: state, Width: 1100, Height: 720, OnInit: func(w *gui.Window) { w.SetView(ticketView) }})
	w.TestRender(nil)
	navIDs := w.ResolveID("nav-workspaces")
	if len(navIDs) == 0 {
		t.Fatalf("Workspaces destination missing: %v", w.EffectiveIDs())
	}
	if err := w.TestClick(navIDs[0]); err != nil {
		t.Fatalf("%v; ids: %v", err, w.EffectiveIDs())
	}
	w.TestRender(nil)
	if ids := w.ResolveID("workspace-alpha-id"); len(ids) == 0 {
		t.Fatalf("Workspace button missing: %v", w.EffectiveIDs())
	} else if err := w.TestClick(ids[0]); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(time.Second)
	for state.loading && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		w.PumpFrame()
		w.TestRender(nil)
	}
	if state.loading {
		t.Fatal("Workspace load did not complete")
	}
	if state.selectedWorkspace != "alpha-id" || len(state.tickets) != 1 || state.tickets[0].Title != "Ticket" {
		t.Fatalf("workspace navigation did not load ticket: %+v", state)
	}
	w.TestRender(nil)
	selectIDs := w.ResolveID(stableWidgetID("ticket-select", "ticket.md"))
	if len(selectIDs) == 0 {
		t.Fatalf("ticket select row missing: %v", w.EffectiveIDs())
	}
	if err := w.TestClick(selectIDs[0]); err != nil {
		t.Fatal(err)
	}
	if len(state.selected) != 1 || state.selected[0] != "ticket.md" {
		t.Fatalf("ticket selection: %v", state.selected)
	}
}

func TestReadWorkspacesActiveRegularOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "management.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	// Use the workspace table from the real management migration.
	migration, err := os.ReadFile(filepath.Join("..", "..", "..", "app", "src-tauri", "src", "migrations", "0001_management.sql"))
	if err != nil {
		t.Fatal(err)
	}
	schema, _, found := strings.Cut(string(migration), "CREATE UNIQUE INDEX")
	if !found {
		t.Fatal("workspace schema boundary not found")
	}
	if _, err := db.Exec(schema); err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`INSERT INTO workspaces (id, name, slug, home_path, kind, status, created_at, completed_at) VALUES
		('regular-id', 'Regular', 'regular-slug', '/fixture/regular', 'regular', 'active', 1, NULL),
		('completed-id', 'Completed', 'completed-slug', '/fixture/completed', 'regular', 'completed', 1, 2),
		('quick-id', 'Quick', 'quick-slug', '/fixture/quick', 'quick_requests', 'active', 1, NULL)`)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := readWorkspaces(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "regular-id" || got[0].Name != "Regular" || got[0].Slug != "regular-slug" {
		t.Fatalf("unexpected workspaces: %+v", got)
	}
}

func TestReadWorkspacesMissingDatabaseDoesNotCreateFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing.sqlite")
	if _, err := readWorkspaces(path); err == nil {
		t.Fatal("expected missing database error")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("database was created or stat failed: %v", err)
	}
}

func TestLateWorkspaceLoadCannotReplaceCurrentSelection(t *testing.T) {
	s := &appState{generation: 2, selectedWorkspace: "second", loading: true}
	s.applyWorkspaceLoad(1, &appState{tickets: []ticketfiles.Ticket{{Title: "First"}}}, nil)
	if len(s.tickets) != 0 || !s.loading || s.selectedWorkspace != "second" {
		t.Fatalf("stale result applied: %+v", s)
	}
	s.applyWorkspaceLoad(2, &appState{tickets: []ticketfiles.Ticket{{Title: "Second"}}}, nil)
	if s.loading || len(s.tickets) != 1 || s.tickets[0].Title != "Second" {
		t.Fatalf("current result lost: %+v", s)
	}
}
