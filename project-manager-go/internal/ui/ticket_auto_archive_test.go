package ui

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

func TestTicketAutoArchiveCoordinatorMovesOnStartupAndWatcherTrigger(t *testing.T) {
	root := t.TempDir()
	activeDir := filepath.Join(root, "alpha")
	archivedDir := filepath.Join(activeDir, "archived")
	doneContent := "---\ntitle: Done\nstatus: done\nwork_session_id: ses_done\ncompleted_at: \"2026-01-02T03:04:05.000Z\"\n---\nDone body\n"
	cancelledContent := "---\ntitle: Cancelled\nstatus: cancelled\nwork_session_id: ses_cancel\n---\nCancelled body\n"
	draftContent := "---\ntitle: Draft\nstatus: draft\n---\nDraft body\n"
	progressContent := "---\ntitle: Progress\nstatus: in_progress\nwork_session_id: ses_progress\n---\nProgress body\n"
	featureWriteFile(t, filepath.Join(activeDir, "done.md"), doneContent)
	featureWriteFile(t, filepath.Join(activeDir, "cancelled.md"), cancelledContent)
	featureWriteFile(t, filepath.Join(activeDir, "draft.md"), draftContent)
	featureWriteFile(t, filepath.Join(activeDir, "progress.md"), progressContent)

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
			gui.State[appState](w).startTicketAutoArchive(w)
		},
	})
	w.SetSvgParser(featureSVGParser{})
	t.Cleanup(func() {
		current := gui.State[appState](w)
		current.stopTicketWatcher()
		current.stopTicketAutoArchive()
	})
	w.TestRender(nil)

	current := waitForTicketState(t, w, "startup terminal ticket archive", func(s *appState) bool {
		count, ok := s.workspaceCounts["alpha-id"]
		if len(s.tickets) != 2 || !ok || count.count != 2 || count.err != nil ||
			!s.recent.loaded || len(s.recent.entries) != 1 || s.recent.entries[0].Ticket.Name != "progress.md" {
			return false
		}
		_, doneErr := os.Stat(filepath.Join(archivedDir, "done.md"))
		_, cancelledErr := os.Stat(filepath.Join(archivedDir, "cancelled.md"))
		return doneErr == nil && cancelledErr == nil
	})
	for _, name := range []string{"draft.md", "progress.md"} {
		if _, err := os.Stat(filepath.Join(activeDir, name)); err != nil {
			t.Fatalf("%s should remain active: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(activeDir, "done.md")); !os.IsNotExist(err) {
		t.Fatalf("done ticket remained active: %v", err)
	}
	if _, err := os.Stat(filepath.Join(activeDir, "cancelled.md")); !os.IsNotExist(err) {
		t.Fatalf("cancelled ticket remained active: %v", err)
	}
	archivedDone := featureReadFile(t, filepath.Join(archivedDir, "done.md"))
	if !strings.Contains(archivedDone, "archived_at: \"") || !strings.Contains(archivedDone, "status: done") ||
		!strings.Contains(archivedDone, "work_session_id: ses_done") ||
		!strings.Contains(archivedDone, "completed_at: \"2026-01-02T03:04:05.000Z\"") ||
		!strings.HasSuffix(archivedDone, "Done body\n") {
		t.Fatalf("archived done content:\n%s", archivedDone)
	}
	archivedCancelled := featureReadFile(t, filepath.Join(archivedDir, "cancelled.md"))
	if !strings.Contains(archivedCancelled, "archived_at: \"") || !strings.Contains(archivedCancelled, "status: cancelled") ||
		!strings.Contains(archivedCancelled, "work_session_id: ses_cancel") {
		t.Fatalf("archived cancelled content:\n%s", archivedCancelled)
	}
	if len(current.tickets) != 2 {
		t.Fatalf("active tickets after startup archive: %+v", current.tickets)
	}

	// A new finished ticket written later triggers the coordinator through the
	// coalesced filesystem watcher and refreshes the same views.
	lateDone := "---\ntitle: Late Done\nstatus: done\nwork_session_id: ses_late\n---\nLate body\n"
	featureWriteFile(t, filepath.Join(activeDir, "late-done.md"), lateDone)
	waitForTicketState(t, w, "watcher-triggered terminal archive", func(s *appState) bool {
		if len(s.tickets) != 2 {
			return false
		}
		if _, err := os.Stat(filepath.Join(activeDir, "late-done.md")); !os.IsNotExist(err) {
			return false
		}
		_, err := os.Stat(filepath.Join(archivedDir, "late-done.md"))
		return err == nil
	})
	lateArchived := featureReadFile(t, filepath.Join(archivedDir, "late-done.md"))
	if !strings.Contains(lateArchived, "archived_at: \"") || !strings.Contains(lateArchived, "work_session_id: ses_late") {
		t.Fatalf("watcher-triggered archived content:\n%s", lateArchived)
	}
}

func TestTicketAutoArchivePassValidatesWorkspaceSlugsAndSkipsUnlistedDirectories(t *testing.T) {
	root := t.TempDir()
	done := "---\ntitle: Done\nstatus: done\n---\nBody\n"
	featureWriteFile(t, filepath.Join(root, "alpha", "done.md"), done)
	featureWriteFile(t, filepath.Join(root, "quick-requests", "done.md"), done)
	featureWriteFile(t, filepath.Join(root, "inactive", "done.md"), done)
	workspaces := []workspace{
		{ID: "alpha-id", Name: "Alpha", Slug: "alpha"},
		{ID: "bad-dotdot", Name: "Bad", Slug: ".."},
		{ID: "bad-slash", Name: "Bad Slash", Slug: "a/b"},
		{ID: "duplicate", Name: "Alpha Duplicate", Slug: "alpha"},
	}
	result := passTicketAutoArchive(make(chan struct{}), root, workspaces)
	if len(result.moved) != 1 || result.moved[0].Filename != "done.md" || result.moved[0].Status != "done" || len(result.failures) != 0 {
		t.Fatalf("validated pass result: %+v", result)
	}
	if _, err := os.Stat(filepath.Join(root, "alpha", "archived", "done.md")); err != nil {
		t.Fatalf("alpha terminal ticket not archived: %v", err)
	}
	for _, slug := range []string{"quick-requests", "inactive"} {
		if _, err := os.Stat(filepath.Join(root, slug, "archived")); !os.IsNotExist(err) {
			t.Fatalf("unlisted Workspace %s should not be archived: %v", slug, err)
		}
		if got := featureReadFile(t, filepath.Join(root, slug, "done.md")); got != done {
			t.Fatalf("unlisted Workspace %s ticket changed:\n%s", slug, got)
		}
	}
}

func TestTicketAutoArchivePassHonorsClosedStopWithoutMoving(t *testing.T) {
	root := t.TempDir()
	content := "---\ntitle: Done\nstatus: done\n---\nBody\n"
	featureWriteFile(t, filepath.Join(root, "alpha", "done.md"), content)
	stop := make(chan struct{})
	close(stop)
	result := passTicketAutoArchive(stop, root, []workspace{{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}})
	if len(result.moved) != 0 || len(result.failures) != 0 {
		t.Fatalf("stopped pass result: %+v", result)
	}
	if got := featureReadFile(t, filepath.Join(root, "alpha", "done.md")); got != content {
		t.Fatalf("stopped pass changed source:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(root, "alpha", "archived")); !os.IsNotExist(err) {
		t.Fatalf("stopped pass created archived directory: %v", err)
	}
}

func TestTicketAutoArchiveCoordinatorCoalescesTriggers(t *testing.T) {
	previous := ticketAutoArchivePass
	t.Cleanup(func() { ticketAutoArchivePass = previous })

	var mu sync.Mutex
	calls := 0
	started := make(chan int, 4)
	release := make(chan struct{})
	ticketAutoArchivePass = func(stop <-chan struct{}, root string, workspaces []workspace) ticketAutoArchiveResult {
		mu.Lock()
		calls++
		call := calls
		mu.Unlock()
		started <- call
		if call == 1 {
			<-release
		}
		return ticketAutoArchiveResult{}
	}

	state := &appState{
		ticketRoot: t.TempDir(),
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 300, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Label("archive", gui.TextStyle{}) })
		},
	})
	t.Cleanup(func() { state.stopTicketAutoArchive() })
	w.TestRender(nil)

	state.startTicketAutoArchive(w)
	select {
	case call := <-started:
		if call != 1 {
			t.Fatalf("first pass call = %d", call)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("first archive pass did not start")
	}
	state.triggerTicketAutoArchive(w)
	state.triggerTicketAutoArchive(w)
	if !state.ticketArchive.pending {
		t.Fatal("triggers during a running pass should coalesce as pending")
	}
	mu.Lock()
	if calls != 1 {
		mu.Unlock()
		t.Fatalf("trigger started a concurrent pass: calls=%d", calls)
	}
	mu.Unlock()
	close(release)

	deadline := time.Now().Add(3 * time.Second)
	seenFollowUp := false
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		select {
		case call := <-started:
			if call != 2 {
				t.Fatalf("follow-up pass call = %d", call)
			}
			seenFollowUp = true
		default:
		}
		mu.Lock()
		total := calls
		mu.Unlock()
		if seenFollowUp && total == 2 && !state.ticketArchive.running && !state.ticketArchive.pending {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if !seenFollowUp {
		t.Fatal("coalesced follow-up pass did not start")
	}
	mu.Lock()
	total := calls
	mu.Unlock()
	if total != 2 || state.ticketArchive.running || state.ticketArchive.pending {
		t.Fatalf("coalesced pass state: calls=%d archive=%+v", total, state.ticketArchive)
	}
}

func TestTicketAutoArchiveCoordinatorFailureNoticeAndDismiss(t *testing.T) {
	root := t.TempDir()
	activeDir := filepath.Join(root, "alpha")
	doneContent := "---\ntitle: Done\nstatus: done\nwork_session_id: ses_done\n---\nDone body\n"
	existingArchived := "existing archived content\n"
	featureWriteFile(t, filepath.Join(activeDir, "done.md"), doneContent)
	featureWriteFile(t, filepath.Join(activeDir, "archived", "done.md"), existingArchived)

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
			gui.State[appState](w).startTicketAutoArchive(w)
		},
	})
	w.SetSvgParser(featureSVGParser{})
	t.Cleanup(func() { gui.State[appState](w).stopTicketAutoArchive() })
	w.TestRender(nil)

	current := waitForTicketState(t, w, "archive collision notice", func(s *appState) bool {
		return s.ticketArchiveNotice != ""
	})
	if !strings.Contains(current.ticketArchiveNotice, "Alpha · done.md — destination already exists") {
		t.Fatalf("failure notice missing workspace/file/reason: %q", current.ticketArchiveNotice)
	}
	if got := featureReadFile(t, filepath.Join(activeDir, "done.md")); got != doneContent {
		t.Fatalf("failed source file changed:\n%s", got)
	}
	if got := featureReadFile(t, filepath.Join(activeDir, "archived", "done.md")); got != existingArchived {
		t.Fatalf("existing archived file overwritten:\n%s", got)
	}

	current.displayPreferenceNotice = "Preference notice"
	layout := w.TestRender(nil)
	if len(w.ResolveID("ticket-archive-notice")) == 0 || len(w.ResolveID("ticket-archive-notice-text")) == 0 ||
		len(w.ResolveID("app-notice")) == 0 || len(w.ResolveID("app-notice-text")) == 0 ||
		!portsTestHasText(layout, "Couldn't archive finished tickets") ||
		!portsTestHasText(layout, "Alpha · done.md — destination already exists") ||
		!portsTestHasText(layout, "Preference notice") {
		t.Fatalf("notices missing: %v", w.EffectiveIDs())
	}
	for _, id := range []string{"ticket-archive-notice", "app-notice"} {
		notice, ok := layout.FindByID(w.ResolveID(id)[0])
		if !ok || notice.Shape == nil || !notice.Shape.Color.Eq(torOSAlertErrorFill) {
			t.Fatalf("%s should use the shared error alert surface", id)
		}
	}
	navigationTestClick(t, w, "dismiss-ticket-archive-notice")
	current = gui.State[appState](w)
	if current.ticketArchiveNotice != "" || len(w.ResolveID("ticket-archive-notice")) != 0 {
		t.Fatalf("archive notice not dismissed: %q ids=%v", current.ticketArchiveNotice, w.EffectiveIDs())
	}
	if current.displayPreferenceNotice != "Preference notice" || len(w.ResolveID("app-notice")) == 0 {
		t.Fatalf("preference notice was affected: %q ids=%v", current.displayPreferenceNotice, w.EffectiveIDs())
	}
	navigationTestClick(t, w, "dismiss-app-notice")
	if current.displayPreferenceNotice != "" {
		t.Fatalf("preference notice not dismissed: %q", current.displayPreferenceNotice)
	}
}

func TestTicketAutoArchiveCoordinatorStopIgnoresStaleResults(t *testing.T) {
	previous := ticketAutoArchivePass
	t.Cleanup(func() { ticketAutoArchivePass = previous })

	started := make(chan struct{})
	ticketAutoArchivePass = func(stop <-chan struct{}, root string, workspaces []workspace) ticketAutoArchiveResult {
		close(started)
		<-stop
		return ticketAutoArchiveResult{
			moved:    []ticketAutoArchiveMove{{WorkspaceID: "ws1", Filename: "kept.md", Status: "done"}},
			failures: []ticketArchiveFailure{{WorkspaceName: "Alpha", Filename: "kept.md", Reason: "stale failure"}},
		}
	}

	state := &appState{
		ticketRoot: t.TempDir(),
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		tickets:    []ticket{{Name: "kept.md", Title: "Kept", Status: "draft"}},
		generation: 7,
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 300, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Label("archive", gui.TextStyle{}) })
		},
	})
	w.TestRender(nil)
	state.startTicketAutoArchive(w)
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("archive pass did not start")
	}
	state.stopTicketAutoArchive()
	for i := 0; i < 5; i++ {
		w.PumpFrame()
		w.TestRender(nil)
	}
	current := gui.State[appState](w)
	if current.ticketArchiveNotice != "" {
		t.Fatalf("stopped coordinator applied stale failure notice: %q", current.ticketArchiveNotice)
	}
	if current.generation != 7 || len(current.tickets) != 1 || current.tickets[0].Name != "kept.md" {
		t.Fatalf("stopped coordinator applied stale refresh: generation=%d tickets=%+v", current.generation, current.tickets)
	}
	if current.ticketArchive.running || current.ticketArchive.pending || current.ticketArchive.stop != nil {
		t.Fatalf("stopped coordinator state: %+v", current.ticketArchive)
	}
}
