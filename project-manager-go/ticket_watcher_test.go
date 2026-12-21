package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/go-gui-org/go-gui/gui"
)

func TestTicketWatchEventClassification(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "ticket.md")
	if err := os.WriteFile(file, []byte("---\ntitle: Ticket\nstatus: draft\n---\nBody\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got, ok := ticketWatchEventNeedsDirectoryWatch(fsnotify.Event{Op: fsnotify.Create, Name: dir}); !ok || got != dir {
		t.Fatalf("directory create: got %q, %v", got, ok)
	}
	if _, ok := ticketWatchEventNeedsDirectoryWatch(fsnotify.Event{Op: fsnotify.Create, Name: file}); ok {
		t.Fatal("file create treated as directory watch")
	}
	for _, op := range []fsnotify.Op{fsnotify.Create, fsnotify.Write, fsnotify.Remove, fsnotify.Rename} {
		if !isTicketMarkdownEvent(fsnotify.Event{Op: op, Name: file}) {
			t.Fatalf("markdown op %v ignored", op)
		}
	}
	if isTicketMarkdownEvent(fsnotify.Event{Op: fsnotify.Chmod, Name: file}) {
		t.Fatal("markdown chmod triggered refresh")
	}
	if isTicketMarkdownEvent(fsnotify.Event{Op: fsnotify.Write, Name: filepath.Join(dir, "notes.txt")}) {
		t.Fatal("non-markdown write triggered refresh")
	}
	if isTicketMarkdownEvent(fsnotify.Event{Op: fsnotify.Write, Name: filepath.Join(dir, "UPPER.MD")}) {
		t.Fatal("uppercase extension does not match ticket reader")
	}
}

func waitForTicketState(t *testing.T, w *gui.Window, description string, ready func(*appState) bool) *appState {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if ready(current) {
			return current
		}
		time.Sleep(5 * time.Millisecond)
	}
	current := gui.State[appState](w)
	t.Fatalf("%s: tickets=%+v selected=%v counts=%+v recent=%+v", description, current.tickets, current.selected, current.workspaceCounts, current.recent)
	return nil
}

func TestTicketWatcherRefreshesExternalArchiveAndDraftCreation(t *testing.T) {
	root := t.TempDir()
	activeDir := filepath.Join(root, "alpha")
	if err := os.MkdirAll(activeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	writeTicket := func(path, title, status string) {
		t.Helper()
		content := "---\ntitle: " + title + "\nstatus: " + status + "\n---\nBody\n"
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	oldPath := filepath.Join(activeDir, "old.md")
	writeTicket(oldPath, "Old ticket", "in_progress")

	state := &appState{
		ticketRoot: root,
		workspaces: []workspace{{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}},
	}
	if err := state.selectWorkspace("alpha-id"); err != nil {
		t.Fatal(err)
	}
	state.selected = []string{"old.md"}

	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 1100, Height: 720,
		OnInit: func(w *gui.Window) {
			w.SetView(ticketView)
			if err := gui.State[appState](w).startTicketWatcherWithDelays(w, 15*time.Millisecond, 30*time.Millisecond); err != nil {
				t.Fatalf("start watcher: %v", err)
			}
		},
	})
	w.SetSvgParser(featureSVGParser{})
	t.Cleanup(func() { gui.State[appState](w).stopTicketWatcher() })
	w.TestRender(nil)
	if ids := w.ResolveID(stableWidgetID("ticket-select", "old.md")); len(ids) == 0 {
		t.Fatalf("initial ticket row missing: %v", w.EffectiveIDs())
	}

	archivedDir := filepath.Join(activeDir, "archived")
	if err := os.MkdirAll(archivedDir, 0o700); err != nil {
		t.Fatal(err)
	}
	archivedPath := filepath.Join(archivedDir, "old.md")
	if err := os.Rename(oldPath, archivedPath); err != nil {
		t.Fatal(err)
	}
	waitForTicketState(t, w, "external archive refresh", func(s *appState) bool {
		count, ok := s.workspaceCounts["alpha-id"]
		return len(s.tickets) == 0 && len(s.selected) == 0 && s.recent.loaded && len(s.recent.entries) == 0 && ok && count.count == 0 && count.err == nil
	})
	if ids := w.ResolveID(stableWidgetID("ticket-select", "old.md")); len(ids) != 0 {
		t.Fatal("archived ticket remained in active list")
	}

	newPath := filepath.Join(activeDir, "new-draft.md")
	writeTicket(newPath, "New draft ticket", "draft")
	current := waitForTicketState(t, w, "external sessionless draft refresh", func(s *appState) bool {
		count, ok := s.workspaceCounts["alpha-id"]
		return len(s.tickets) == 1 && s.tickets[0].Name == "new-draft.md" && s.tickets[0].Title == "New draft ticket" &&
			!s.tickets[0].HasWorkSession && ok && count.count == 1 && count.err == nil
	})
	if current.recent.loading || len(current.recent.entries) != 0 {
		t.Fatalf("sessionless draft entered session-backed sidebar: %+v", current.recent)
	}
	render := w.TestRender(nil)
	if ids := w.ResolveID(stableWidgetID("ticket-select", "new-draft.md")); len(ids) == 0 {
		t.Fatalf("new draft row missing: %v", w.EffectiveIDs())
	}
	if !portsTestHasText(render, "New draft ticket") {
		t.Fatal("new draft title missing from rendered ticket list")
	}
	selectIDs := w.ResolveID(stableWidgetID("ticket-select", "new-draft.md"))
	if err := w.TestClick(selectIDs[0]); err != nil {
		t.Fatalf("select new draft: %v", err)
	}
	w.TestRender(nil)
	if len(current.selected) != 1 || current.selected[0] != "new-draft.md" {
		t.Fatalf("new draft not selected: %v", current.selected)
	}

	// An in-place edit refreshes content and workspace counts without losing
	// the selected ticket.
	writeTicket(newPath, "New draft ticket", "blocked")
	waitForTicketState(t, w, "in-place ticket edit refresh", func(s *appState) bool {
		count, ok := s.workspaceCounts["alpha-id"]
		return len(s.tickets) == 1 && s.tickets[0].Status == "blocked" &&
			len(s.selected) == 1 && s.selected[0] == "new-draft.md" && ok && count.count == 1 && count.err == nil
	})

	// The archived view refreshes on external edits and moves as well, and
	// restoring a selected archived ticket clears the selection.
	current.archived = true
	current.selected, current.tickets, current.options = nil, nil, nil
	current.refreshTickets(w)
	waitForTicketState(t, w, "archived scope initial load", func(s *appState) bool {
		return len(s.tickets) == 1 && s.tickets[0].Name == "old.md"
	})
	archivedSelect := w.ResolveID(stableWidgetID("ticket-select", "old.md"))
	if len(archivedSelect) == 0 {
		t.Fatalf("archived ticket row missing: %v", w.EffectiveIDs())
	}
	if err := w.TestClick(archivedSelect[0]); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	if len(current.selected) != 1 || current.selected[0] != "old.md" {
		t.Fatalf("archived ticket not selected: %v", current.selected)
	}
	writeTicket(archivedPath, "Old ticket", "cancelled")
	waitForTicketState(t, w, "external archived edit refresh", func(s *appState) bool {
		return len(s.tickets) == 1 && s.tickets[0].Status == "cancelled" &&
			len(s.selected) == 1 && s.selected[0] == "old.md"
	})
	if err := os.Rename(archivedPath, filepath.Join(activeDir, "old.md")); err != nil {
		t.Fatal(err)
	}
	waitForTicketState(t, w, "external archived restore refresh", func(s *appState) bool {
		return len(s.tickets) == 0 && len(s.selected) == 0
	})
}

func TestTicketWatcherRefreshesWhenWatchedDirectoryMovesOrIsRecreated(t *testing.T) {
	root := t.TempDir()
	activeDir := filepath.Join(root, "alpha")
	if err := os.MkdirAll(activeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(path, title string) {
		t.Helper()
		if err := os.WriteFile(path, []byte("---\ntitle: "+title+"\nstatus: draft\n---\nBody\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(activeDir, "first.md"), "First")
	state := &appState{
		ticketRoot: root,
		workspaces: []workspace{{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}},
	}
	if err := state.selectWorkspace("alpha-id"); err != nil {
		t.Fatal(err)
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 1100, Height: 720,
		OnInit: func(w *gui.Window) {
			w.SetView(ticketView)
			if err := gui.State[appState](w).startTicketWatcherWithDelays(w, 15*time.Millisecond, 30*time.Millisecond); err != nil {
				t.Fatalf("start watcher: %v", err)
			}
		},
	})
	w.SetSvgParser(featureSVGParser{})
	t.Cleanup(func() { gui.State[appState](w).stopTicketWatcher() })
	w.TestRender(nil)

	if err := os.Rename(activeDir, filepath.Join(t.TempDir(), "alpha-moved")); err != nil {
		t.Fatal(err)
	}
	waitForTicketState(t, w, "watched directory move-out", func(s *appState) bool {
		count, ok := s.workspaceCounts["alpha-id"]
		return len(s.tickets) == 0 && ok && count.count == 0 && count.err == nil
	})

	if err := os.MkdirAll(activeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(activeDir, "recreated.md"), "Recreated")
	waitForTicketState(t, w, "recreated watched directory", func(s *appState) bool {
		return len(s.tickets) == 1 && s.tickets[0].Title == "Recreated"
	})
}

func TestTicketWatcherCoalescesBursts(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "alpha")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	state := &appState{ticketRoot: root}
	refreshes := 0
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 300, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Label("watch", gui.TextStyle{}) })
			if err := gui.State[appState](w).startTicketWatcherWithHandler(w, 250*time.Millisecond, 600*time.Millisecond, func(*gui.Window) {
				refreshes++
			}); err != nil {
				t.Fatalf("start watcher: %v", err)
			}
		},
	})
	t.Cleanup(func() { gui.State[appState](w).stopTicketWatcher() })
	w.TestRender(nil)

	for i := 0; i < 8; i++ {
		path := filepath.Join(dir, "burst-"+string(rune('a'+i))+".md")
		if err := os.WriteFile(path, []byte("---\ntitle: Burst\nstatus: draft\n---\nBody\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		if refreshes > 0 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if refreshes != 1 {
		t.Fatalf("burst produced %d refreshes, want 1", refreshes)
	}
	quietUntil := time.Now().Add(120 * time.Millisecond)
	for time.Now().Before(quietUntil) {
		w.PumpFrame()
		time.Sleep(5 * time.Millisecond)
	}
	if refreshes != 1 {
		t.Fatalf("pending burst events produced extra refreshes: %d", refreshes)
	}

	if err := os.WriteFile(filepath.Join(dir, "later.md"), []byte("---\ntitle: Later\nstatus: draft\n---\nBody\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		if refreshes >= 2 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if refreshes != 2 {
		t.Fatalf("later event produced %d total refreshes, want 2", refreshes)
	}
}

func TestTicketWatcherDefersRefreshDuringWorkspaceLoad(t *testing.T) {
	root := t.TempDir()
	activeDir := filepath.Join(root, "alpha")
	if err := os.MkdirAll(activeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(path, title, status string) {
		t.Helper()
		if err := os.WriteFile(path, []byte("---\ntitle: "+title+"\nstatus: "+status+"\n---\nBody\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(activeDir, "old.md"), "Old", "in_progress")
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: &appState{ticketRoot: root, workspaces: []workspace{{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}}},
		Width: 1100, Height: 720,
		OnInit: func(w *gui.Window) { w.SetView(ticketView) },
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	state := gui.State[appState](w)
	state.loadWorkspace(w, state.workspaces[0])
	loadGeneration := state.generation
	if !state.loading {
		t.Fatal("Workspace load did not start loading")
	}
	write(filepath.Join(activeDir, "new-draft.md"), "New draft", "draft")
	state.refreshFromTicketFilesystem(w)
	if state.generation != loadGeneration {
		t.Fatalf("filesystem refresh superseded in-progress load: generation %d -> %d", loadGeneration, state.generation)
	}
	if !state.pendingTicketRefresh {
		t.Fatal("filesystem refresh was not deferred during Workspace load")
	}
	// Any other refresh path must also defer instead of superseding the load.
	state.refreshTickets(w)
	if state.generation != loadGeneration {
		t.Fatalf("refreshTickets superseded in-progress load: generation %d -> %d", loadGeneration, state.generation)
	}
	waitForTicketState(t, w, "deferred refresh after Workspace load", func(s *appState) bool {
		return !s.loading && !s.refreshing && !s.pendingTicketRefresh && !s.workspaceLoading &&
			s.generation > loadGeneration && len(s.tickets) == 2
	})
}

func TestTicketWatcherStopClearsPendingRefreshDuringLoad(t *testing.T) {
	root := t.TempDir()
	activeDir := filepath.Join(root, "alpha")
	if err := os.MkdirAll(activeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(path, title string) {
		t.Helper()
		if err := os.WriteFile(path, []byte("---\ntitle: "+title+"\nstatus: draft\n---\nBody\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(activeDir, "old.md"), "Old")
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: &appState{ticketRoot: root, workspaces: []workspace{{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}}},
		Width: 1100, Height: 720,
		OnInit: func(w *gui.Window) {
			w.SetView(ticketView)
			if err := gui.State[appState](w).startTicketWatcherWithDelays(w, 15*time.Millisecond, 30*time.Millisecond); err != nil {
				t.Fatalf("start watcher: %v", err)
			}
		},
	})
	w.SetSvgParser(featureSVGParser{})
	t.Cleanup(func() { gui.State[appState](w).stopTicketWatcher() })
	w.TestRender(nil)
	state := gui.State[appState](w)
	state.loadWorkspace(w, state.workspaces[0])
	loadGeneration := state.generation
	write(filepath.Join(activeDir, "late.md"), "Late")
	state.refreshFromTicketFilesystem(w)
	if !state.pendingTicketRefresh {
		t.Fatal("refresh during load was not deferred")
	}
	state.stopTicketWatcher()
	if state.pendingTicketRefresh {
		t.Fatal("stopping watcher left deferred refresh pending")
	}
	waitForTicketState(t, w, "workspace load after watcher stop", func(s *appState) bool {
		return !s.loading && !s.workspaceLoading
	})
	state = gui.State[appState](w)
	if state.generation != loadGeneration || state.pendingTicketRefresh {
		t.Fatalf("watcher refresh ran after stop: generation %d want %d, pending=%v", state.generation, loadGeneration, state.pendingTicketRefresh)
	}
}

func TestTicketWatcherRefreshDuringScopeSwitchIsNotLost(t *testing.T) {
	root := t.TempDir()
	activeDir := filepath.Join(root, "alpha")
	archivedDir := filepath.Join(activeDir, "archived")
	if err := os.MkdirAll(archivedDir, 0o700); err != nil {
		t.Fatal(err)
	}
	write := func(path, title string) {
		t.Helper()
		if err := os.WriteFile(path, []byte("---\ntitle: "+title+"\nstatus: draft\n---\nBody\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(activeDir, "active.md"), "Active")
	write(filepath.Join(archivedDir, "archived.md"), "Archived")
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: &appState{ticketRoot: root, workspaces: []workspace{{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}}},
		Width: 1100, Height: 720,
		OnInit: func(w *gui.Window) {
			w.SetView(ticketView)
			if err := gui.State[appState](w).startTicketWatcherWithDelays(w, 15*time.Millisecond, 30*time.Millisecond); err != nil {
				t.Fatalf("start watcher: %v", err)
			}
		},
	})
	w.SetSvgParser(featureSVGParser{})
	t.Cleanup(func() { gui.State[appState](w).stopTicketWatcher() })
	w.TestRender(nil)
	state := gui.State[appState](w)
	if err := state.selectWorkspace("alpha-id"); err != nil {
		t.Fatal(err)
	}

	// Start an active-to-archived scope refresh, then deliver a filesystem
	// event before that refresh completes.
	state.archived = true
	state.selected, state.tickets, state.options = nil, nil, nil
	state.loading = true
	state.refreshTickets(w)
	scopeGeneration := state.generation
	write(filepath.Join(archivedDir, "late-draft.md"), "Late draft")
	state.refreshFromTicketFilesystem(w)
	if state.workspaceLoading {
		t.Fatal("scope switch should not be treated as initial Workspace load")
	}
	if state.pendingTicketRefresh {
		t.Fatal("filesystem refresh was deferred and could be lost during scope switch")
	}
	if state.generation != scopeGeneration+1 {
		t.Fatalf("filesystem refresh did not supersede scope refresh: generation %d -> %d", scopeGeneration, state.generation)
	}
	waitForTicketState(t, w, "scope switch with filesystem event", func(s *appState) bool {
		if s.loading || s.refreshing || s.pendingTicketRefresh || len(s.tickets) != 2 {
			return false
		}
		for _, ticket := range s.tickets {
			if ticket.Name == "late-draft.md" {
				return true
			}
		}
		return false
	})
}

func TestTicketWatcherRefreshDuringWorkspaceSwitchPreservesCounts(t *testing.T) {
	root := t.TempDir()
	for _, slug := range []string{"alpha", "beta"} {
		if err := os.MkdirAll(filepath.Join(root, slug), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	write := func(path, title string) {
		t.Helper()
		if err := os.WriteFile(path, []byte("---\ntitle: "+title+"\nstatus: draft\n---\nBody\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(root, "alpha", "alpha.md"), "Alpha")
	write(filepath.Join(root, "beta", "beta.md"), "Beta")
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: &appState{ticketRoot: root, workspaces: []workspace{
			{ID: "alpha-id", Name: "Alpha", Slug: "alpha"},
			{ID: "beta-id", Name: "Beta", Slug: "beta"},
		}},
		Width: 1100, Height: 720,
		OnInit: func(w *gui.Window) { w.SetView(ticketView) },
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	state := gui.State[appState](w)
	state.loadWorkspace(w, state.workspaces[0])
	if !state.workspaceLoading {
		t.Fatal("alpha load did not start")
	}
	write(filepath.Join(root, "alpha", "late.md"), "Late alpha")
	state.refreshFromTicketFilesystem(w)
	if !state.pendingTicketRefresh {
		t.Fatal("refresh during alpha load was not deferred")
	}
	state.loadWorkspace(w, state.workspaces[1])
	if state.pendingTicketRefresh {
		t.Fatal("switching Workspaces retained a stale deferred list refresh")
	}
	waitForTicketState(t, w, "beta load after alpha switch", func(s *appState) bool {
		count, ok := s.workspaceCounts["alpha-id"]
		return s.selectedWorkspace == "beta-id" && !s.loading && len(s.tickets) == 1 &&
			s.tickets[0].Title == "Beta" && ok && count.count == 2 && count.err == nil
	})
}
