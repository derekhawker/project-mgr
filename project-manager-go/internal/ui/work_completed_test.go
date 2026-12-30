package ui

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

func waitForWorkTicketLoaded(t *testing.T, w *gui.Window, description string) *appState {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if !current.workTicket.loading && current.workTicket.loaded {
			return current
		}
		time.Sleep(2 * time.Millisecond)
	}
	current := gui.State[appState](w)
	t.Fatalf("%s: work ticket=%+v", description, current.workTicket)
	return nil
}

func TestWorkTicketTabLoadsAndRetriesArchivedTicket(t *testing.T) {
	root := t.TempDir()
	ticketRoot := filepath.Join(root, "tickets")
	archivedPath := filepath.Join(ticketRoot, "alpha", "archived", "done.md")
	content := "---\ntitle: Archived Done\nstatus: done\nwork_session_id: ses_done\narchived_at: \"2026-01-02T03:04:05.000Z\"\n---\nArchived body\n"
	featureWriteFile(t, archivedPath, content)
	state := &appState{
		ticketRoot: ticketRoot,
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		work: workbenchState{
			Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
			TicketName: "done.md", TicketTitle: "Archived Done",
			Archived: true, Completed: true, ActiveTab: "ticket", generation: 1,
		},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				current := gui.State[appState](win)
				return current.workTicketPanel(win, current)
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)

	state.loadWorkTicket(w, state.work.generation, "done.md", state.workspaces[0], true)
	current := waitForWorkTicketLoaded(t, w, "archived ticket tab load")
	if current.workTicket.err != nil {
		t.Fatalf("archived ticket load error: %v", current.workTicket.err)
	}
	if current.workTicket.path != archivedPath || current.workTicket.content != content {
		t.Fatalf("archived ticket tab read %q with %q", current.workTicket.path, current.workTicket.content)
	}

	// The Ticket tab's Retry action keeps the recorded archived scope.
	current.workTicket = workTicketState{loaded: true, err: errors.New("temporary read failure")}
	layout := w.TestRender(nil)
	retryIDs := w.ResolveID("retry-work-ticket")
	if len(retryIDs) == 0 {
		t.Fatalf("retry work ticket missing: %v", w.EffectiveIDs())
	}
	_ = layout
	if err := w.TestClick(retryIDs[0]); err != nil {
		t.Fatal(err)
	}
	current = waitForWorkTicketLoaded(t, w, "archived ticket retry")
	if current.workTicket.err != nil || current.workTicket.path != archivedPath || current.workTicket.content != content {
		t.Fatalf("archived ticket retry: err=%v path=%q content=%q", current.workTicket.err, current.workTicket.path, current.workTicket.content)
	}
}

func TestCompletedTicketClosePreservesSessionBinding(t *testing.T) {
	root := t.TempDir()
	ticketRoot := filepath.Join(root, "tickets")
	archivedPath := filepath.Join(ticketRoot, "alpha", "archived", "done.md")
	content := "---\ntitle: Done\nstatus: done\nwork_session_id: ses_done\n---\nDone body\n"
	featureWriteFile(t, archivedPath, content)
	state := &appState{
		ticketRoot: ticketRoot,
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		work: workbenchState{
			Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
			TicketName: "done.md", TicketTitle: "Done",
			SessionID: "ses_done", Archived: true, Completed: true,
			OpenSessions:    []workSessionTab{{SessionID: "ses_done", Directory: root, Label: "OpenCode"}},
			ActiveSessionID: "ses_done", generation: 1,
		},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 300, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Label("work", gui.TextStyle{}) })
		},
	})
	w.TestRender(nil)
	state.closeTicketSessionTab(w, "ses_done")
	if got := featureReadFile(t, archivedPath); got != content {
		t.Fatalf("closing completed ticket tab cleared its session binding:\n%s", got)
	}
	if state.work.SessionID != "" || len(state.work.OpenSessions) != 0 || state.work.ActiveSessionID != "" {
		t.Fatalf("completed tab close state: %+v", state.work)
	}

	// Closing a non-completed ticket's tab keeps the existing clear-binding
	// behavior.
	draftPath := filepath.Join(ticketRoot, "alpha", "draft.md")
	draftContent := "---\ntitle: Draft\nstatus: in_progress\nwork_session_id: ses_draft\n---\nDraft body\n"
	featureWriteFile(t, draftPath, draftContent)
	draftState := &appState{
		ticketRoot: ticketRoot,
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		work: workbenchState{
			Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
			TicketName: "draft.md", TicketTitle: "Draft",
			SessionID: "ses_draft", OpenSessions: []workSessionTab{{SessionID: "ses_draft", Directory: root, Label: "OpenCode"}},
			ActiveSessionID: "ses_draft", generation: 1,
		},
	}
	state2 := draftState
	w2 := gui.NewTestWindow(t, gui.WindowCfg{
		State: state2, Width: 300, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Label("work", gui.TextStyle{}) })
		},
	})
	w2.TestRender(nil)
	state2.closeTicketSessionTab(w2, "ses_draft")
	updated := featureReadFile(t, draftPath)
	if strings.Contains(updated, "work_session_id:") || !strings.Contains(updated, "status: in_progress") {
		t.Fatalf("non-completed tab close did not clear binding:\n%s", updated)
	}
}

func TestArchivedNonCompletedTicketCloseClearsArchivedBinding(t *testing.T) {
	root := t.TempDir()
	ticketRoot := filepath.Join(root, "tickets")
	archivedPath := filepath.Join(ticketRoot, "alpha", "archived", "progress.md")
	content := "---\ntitle: Progress\nstatus: in_progress\nwork_session_id: ses_arch\n---\nBody\n"
	featureWriteFile(t, archivedPath, content)
	state := &appState{
		ticketRoot: ticketRoot,
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		work: workbenchState{
			Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
			TicketName: "progress.md", TicketTitle: "Progress",
			SessionID: "ses_arch", Archived: true, Completed: false,
			OpenSessions:    []workSessionTab{{SessionID: "ses_arch", Directory: root, Label: "OpenCode"}},
			ActiveSessionID: "ses_arch", generation: 1,
		},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 300, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Label("work", gui.TextStyle{}) })
		},
	})
	w.TestRender(nil)
	state.closeTicketSessionTab(w, "ses_arch")
	if state.work.ActionError != nil {
		t.Fatalf("archived tab close error: %v", state.work.ActionError)
	}
	updated := featureReadFile(t, archivedPath)
	if strings.Contains(updated, "work_session_id:") || !strings.Contains(updated, "status: in_progress") {
		t.Fatalf("archived tab close did not clear archived binding:\n%s", updated)
	}
	if _, err := os.Stat(filepath.Join(ticketRoot, "alpha", "progress.md")); !os.IsNotExist(err) {
		t.Fatalf("archived tab close created active storage: %v", err)
	}
}

func TestStartWorkSameTicketReusesSessionAcrossScope(t *testing.T) {
	root := t.TempDir()
	ticketRoot := filepath.Join(root, "tickets")
	archivedPath := filepath.Join(ticketRoot, "alpha", "archived", "done.md")
	content := "---\ntitle: Done\nstatus: done\nwork_session_id: ses_done\n---\nDone body\n"
	featureWriteFile(t, archivedPath, content)
	state := &appState{
		ticketRoot: ticketRoot,
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		work: workbenchState{
			Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
			TicketName: "done.md", TicketTitle: "Done",
			SessionID: "ses_done", Directory: root,
			Archived: false, Completed: false,
			OpenSessions:    []workSessionTab{{SessionID: "ses_done", Directory: root, Label: "OpenCode"}},
			ActiveSessionID: "ses_done", generation: 1,
		},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 300, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Label("work", gui.TextStyle{}) })
		},
	})
	w.TestRender(nil)
	state.startWork(w, state.workspaces[0], "done.md", workSessionOptions{Archived: true})
	current := waitForWorkTicketLoaded(t, w, "reused scope ticket load")
	if !current.work.Archived || !current.work.Completed || current.work.SessionID != "ses_done" || len(current.work.OpenSessions) != 1 {
		t.Fatalf("same-ticket reuse across scope: %+v", current.work)
	}
	if current.workTicket.path != archivedPath || current.workTicket.content != content {
		t.Fatalf("reused scope ticket read: path=%q err=%v", current.workTicket.path, current.workTicket.err)
	}
}

func TestAutoArchiveReconcilesOpenWorkbenchAndPreservesBinding(t *testing.T) {
	root := t.TempDir()
	ticketRoot := filepath.Join(root, "tickets")
	archivedPath := filepath.Join(ticketRoot, "alpha", "archived", "ticket.md")
	content := "---\ntitle: Finished\nstatus: done\nwork_session_id: ses_done\narchived_at: \"2026-01-02T03:04:05.000Z\"\n---\nDone body\n"
	featureWriteFile(t, archivedPath, content)
	state := &appState{
		ticketRoot:        ticketRoot,
		workspaces:        []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		selectedWorkspace: "ws1",
		work: workbenchState{
			Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
			TicketName: "ticket.md", TicketTitle: "Finished",
			SessionID: "ses_done", Directory: root, ActiveTab: "ticket",
			OpenSessions:    []workSessionTab{{SessionID: "ses_done", Directory: root, Label: "OpenCode"}},
			ActiveSessionID: "ses_done", generation: 1,
		},
		workTicket: workTicketState{loaded: true},
	}
	stop := make(chan struct{})
	state.ticketArchive.stop = stop
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				current := gui.State[appState](win)
				return current.workTicketPanel(win, current)
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	state.applyTicketAutoArchiveResult(w, stop, ticketAutoArchiveResult{
		moved: []ticketAutoArchiveMove{{WorkspaceID: "ws1", WorkspaceName: "Alpha", Filename: "ticket.md", Status: "done"}},
	})
	current := waitForWorkTicketLoaded(t, w, "reconciled archived ticket load")
	if !current.work.Archived || !current.work.Completed || current.work.SessionID != "ses_done" {
		t.Fatalf("reconciled workbench state: %+v", current.work)
	}
	if current.workTicket.err != nil || current.workTicket.path != archivedPath || current.workTicket.content != content {
		t.Fatalf("reconciled ticket tab: err=%v path=%q", current.workTicket.err, current.workTicket.path)
	}
	current.closeTicketSessionTab(w, "ses_done")
	if got := featureReadFile(t, archivedPath); got != content {
		t.Fatalf("reconciled completed tab close changed binding:\n%s", got)
	}
}

func TestStartWorkPreservesArchiveReconciliationDuringOpen(t *testing.T) {
	previous := openWorkSessionForUI
	t.Cleanup(func() { openWorkSessionForUI = previous })

	root := t.TempDir()
	ticketRoot := filepath.Join(root, "tickets")
	archivedPath := filepath.Join(ticketRoot, "alpha", "archived", "ticket.md")
	content := "---\ntitle: Finished\nstatus: done\nwork_session_id: ses_done\narchived_at: \"2026-01-02T03:04:05.000Z\"\n---\nDone body\n"
	featureWriteFile(t, archivedPath, content)
	started := make(chan struct{})
	release := make(chan struct{})
	openWorkSessionForUI = func(_ string, _ string, w workspace, filename string, options workSessionOptions) (workResult, error) {
		close(started)
		<-release
		return workResult{
			WorkspaceID: w.ID, WorkspaceName: w.Name, TicketName: filename,
			TicketTitle: "Finished", Archived: options.Archived, Completed: false,
		}, nil
	}
	state := &appState{
		ticketRoot:        ticketRoot,
		workspaces:        []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		selectedWorkspace: "ws1",
	}
	stop := make(chan struct{})
	state.ticketArchive.stop = stop
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 300, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Label("work", gui.TextStyle{}) })
		},
	})
	w.TestRender(nil)
	state.startWork(w, state.workspaces[0], "ticket.md", workSessionOptions{})
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("work open did not start")
	}
	state.applyTicketAutoArchiveResult(w, stop, ticketAutoArchiveResult{
		moved: []ticketAutoArchiveMove{{WorkspaceID: "ws1", WorkspaceName: "Alpha", Filename: "ticket.md", Status: "done"}},
	})
	close(release)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if !current.work.Loading && !current.workTicket.loading && current.workTicket.loaded {
			if !current.work.Archived || !current.work.Completed {
				t.Fatalf("stale open overwrote reconciliation: %+v", current.work)
			}
			if current.workTicket.err != nil || current.workTicket.path != archivedPath || current.workTicket.content != content {
				t.Fatalf("stale open ticket tab: err=%v path=%q", current.workTicket.err, current.workTicket.path)
			}
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("start work callback did not finish")
}

func TestNewTicketSessionErrorPreservesCompletedState(t *testing.T) {
	previous := openWorkSessionForUI
	t.Cleanup(func() { openWorkSessionForUI = previous })
	openWorkSessionForUI = func(_ string, _ string, w workspace, filename string, options workSessionOptions) (workResult, error) {
		return workResult{
			WorkspaceID: w.ID, WorkspaceName: w.Name, TicketName: filename,
			Archived: options.Archived, Completed: true,
		}, errors.New("Completed tickets cannot start a new session; resume the recorded session instead.")
	}
	state := &appState{
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		work: workbenchState{
			Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
			TicketName: "done.md", TicketTitle: "Done",
			Archived: true, Completed: false, generation: 1,
		},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 300, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Label("work", gui.TextStyle{}) })
		},
	})
	w.TestRender(nil)
	state.newTicketSession(w)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if current.work.ActionError != nil && !current.work.NewSessionBusy {
			if !current.work.Completed || !current.work.Archived {
				t.Fatalf("new session error lost completed state: %+v", current.work)
			}
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatal("new ticket session error did not apply")
}

func TestStartWorkSameTicketKeepsReconciledArchivedScopeOnStaleActiveCall(t *testing.T) {
	root := t.TempDir()
	ticketRoot := filepath.Join(root, "tickets")
	archivedPath := filepath.Join(ticketRoot, "alpha", "archived", "done.md")
	content := "---\ntitle: Done\nstatus: done\nwork_session_id: ses_done\n---\nDone body\n"
	featureWriteFile(t, archivedPath, content)
	state := &appState{
		ticketRoot: ticketRoot,
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		work: workbenchState{
			Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
			TicketName: "done.md", TicketTitle: "Done",
			SessionID: "ses_done", Directory: root,
			Archived: true, Completed: true,
			OpenSessions:    []workSessionTab{{SessionID: "ses_done", Directory: root, Label: "OpenCode"}},
			ActiveSessionID: "ses_done", generation: 1,
		},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 300, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Label("work", gui.TextStyle{}) })
		},
	})
	w.TestRender(nil)
	state.startWork(w, state.workspaces[0], "done.md", workSessionOptions{Archived: false})
	current := waitForWorkTicketLoaded(t, w, "stale active reuse ticket load")
	if !current.work.Archived || !current.work.Completed || current.work.SessionID != "ses_done" {
		t.Fatalf("stale active call overwrote reconciled scope: %+v", current.work)
	}
	if current.workTicket.err != nil || current.workTicket.path != archivedPath || current.workTicket.content != content {
		t.Fatalf("stale active reuse ticket read: err=%v path=%q", current.workTicket.err, current.workTicket.path)
	}
}

func TestCancelledTicketClosePreservesSessionBindingAndHidesNewSession(t *testing.T) {
	root := t.TempDir()
	ticketRoot := filepath.Join(root, "tickets")
	archivedPath := filepath.Join(ticketRoot, "alpha", "archived", "cancelled.md")
	content := "---\ntitle: Cancelled\nstatus: cancelled\nwork_session_id: ses_cancelled\n---\nCancelled body\n"
	featureWriteFile(t, archivedPath, content)
	state := &appState{
		ticketRoot: ticketRoot,
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		work: workbenchState{
			Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
			TicketName: "cancelled.md", TicketTitle: "Cancelled",
			SessionID: "ses_cancelled", Directory: root, Archived: true, Cancelled: true,
			ActiveTab:       "terminal",
			OpenSessions:    []workSessionTab{{SessionID: "ses_cancelled", Directory: root, Label: "OpenCode"}},
			ActiveSessionID: "ses_cancelled", generation: 1,
		},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return workbenchView(win, gui.State[appState](win))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	if ids := w.ResolveID("new-ticket-session"); len(ids) != 0 {
		t.Fatalf("cancelled ticket should not expose New session: %v", ids)
	}
	state.newTicketSession(w)
	if state.work.ActionError == nil || !strings.Contains(state.work.ActionError.Error(), "Cancelled tickets cannot start a new session") {
		t.Fatalf("cancelled newTicketSession guard: %+v", state.work.ActionError)
	}
	state.work.ActionError = nil
	state.closeTicketSessionTab(w, "ses_cancelled")
	if got := featureReadFile(t, archivedPath); got != content {
		t.Fatalf("closing cancelled ticket tab cleared its session binding:\n%s", got)
	}
	if state.work.SessionID != "" || len(state.work.OpenSessions) != 0 || state.work.ActiveSessionID != "" {
		t.Fatalf("cancelled tab close state: %+v", state.work)
	}
}

func TestCompletedTicketNewSessionHiddenAndGuarded(t *testing.T) {
	state := &appState{
		workspaces:        []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		selectedWorkspace: "ws1",
		work: workbenchState{
			Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
			TicketName: "done.md", TicketTitle: "Done",
			SessionID: "ses_done", Archived: true, Completed: true,
			ActiveTab:       "terminal",
			OpenSessions:    []workSessionTab{{SessionID: "ses_done", Directory: "/tmp", Label: "OpenCode"}},
			ActiveSessionID: "ses_done", generation: 1,
		},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return workbenchView(win, gui.State[appState](win))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	if ids := w.ResolveID("new-ticket-session"); len(ids) != 0 {
		t.Fatalf("completed ticket should not expose New session: %v", ids)
	}
	state.newTicketSession(w)
	if state.work.ActionError == nil || !strings.Contains(state.work.ActionError.Error(), "Completed tickets cannot start a new session") {
		t.Fatalf("newTicketSession guard: %+v", state.work.ActionError)
	}
	if state.work.NewSessionBusy {
		t.Fatal("guarded newTicketSession should not mark busy")
	}
}

func TestWorkbenchRetryPreservesTerminalStateWhenActiveListLacksArchivedTicket(t *testing.T) {
	for _, terminal := range []struct {
		name      string
		status    string
		completed bool
		cancelled bool
	}{
		{name: "done", status: "done", completed: true},
		{name: "cancelled", status: "cancelled", cancelled: true},
	} {
		t.Run(terminal.name, func(t *testing.T) {
			binDir := t.TempDir()
			homeDir := t.TempDir()
			t.Setenv("PATH", binDir)
			t.Setenv("HOME", homeDir)
			t.Setenv("OPENCODE_BIN", "")
			ticketRoot := t.TempDir()
			filename := terminal.name + ".md"
			archivedPath := filepath.Join(ticketRoot, "alpha", "archived", filename)
			content := "---\ntitle: " + terminal.name + "\nstatus: " + terminal.status + "\nwork_session_id: ses_" + terminal.name + "\n---\nBody\n"
			featureWriteFile(t, archivedPath, content)
			state := &appState{
				ticketRoot:        ticketRoot,
				selectedWorkspace: "ws1",
				archived:          true,
				workspaces:        []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
				work: workbenchState{
					Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
					TicketName: filename, TicketTitle: terminal.name, Archived: true,
					Completed: terminal.completed, Cancelled: terminal.cancelled,
					ActiveTab: "ticket", Error: errors.New("could not open ticket"), generation: 1,
				},
				workTicket: workTicketState{loaded: true},
			}
			w := gui.NewTestWindow(t, gui.WindowCfg{
				State: state, Width: 900, Height: 600,
				OnInit: func(w *gui.Window) {
					w.SetView(func(win *gui.Window) gui.View {
						return workbenchView(win, gui.State[appState](win))
					})
				},
			})
			w.SetSvgParser(featureSVGParser{})
			w.TestRender(nil)
			state.startWork(w, state.workspaces[0], filename, workSessionOptions{Archived: true})
			deadline := time.Now().Add(3 * time.Second)
			for time.Now().Before(deadline) {
				w.PumpFrame()
				w.TestRender(nil)
				if !state.work.Loading {
					break
				}
				time.Sleep(2 * time.Millisecond)
			}
			if state.work.Loading {
				t.Fatal("offline retry did not finish")
			}
			if state.work.Completed != terminal.completed || state.work.Cancelled != terminal.cancelled {
				t.Fatalf("retry lost terminal state: %+v", state.work)
			}
			if ids := w.ResolveID("new-ticket-session"); len(ids) != 0 {
				t.Fatalf("terminal ticket retry exposed New session: %v", ids)
			}
		})
	}
}

func TestWorkbenchRetryPreservesArchivedScope(t *testing.T) {
	binDir := t.TempDir()
	homeDir := t.TempDir()
	t.Setenv("PATH", binDir)
	t.Setenv("HOME", homeDir)
	t.Setenv("OPENCODE_BIN", "")
	ticketRoot := t.TempDir()
	state := &appState{
		ticketRoot: ticketRoot,
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		archived:   true,
		tickets: []ticket{
			{Name: "done.md", Title: "Done", Status: "done", HasWorkSession: true, WorkSessionID: "ses_done"},
		},
		work: workbenchState{
			Active: true, WorkspaceID: "ws1", WorkspaceName: "Alpha",
			TicketName: "done.md", TicketTitle: "Done",
			Archived: true, Completed: true, ActiveTab: "ticket",
			Error: errors.New("could not open ticket"), generation: 1,
		},
		workTicket: workTicketState{loaded: true},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return workbenchView(win, gui.State[appState](win))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	retryIDs := w.ResolveID("retry-workbench")
	if len(retryIDs) == 0 {
		t.Fatalf("workbench retry missing: %v", w.EffectiveIDs())
	}
	if err := w.TestClick(retryIDs[0]); err != nil {
		t.Fatal(err)
	}
	if !state.work.Archived || !state.work.Completed {
		t.Fatalf("retry did not carry archived/completed scope into work state: %+v", state.work)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		if !state.work.Loading {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if state.work.Loading {
		t.Fatal("offline retry did not finish")
	}
	if !state.work.Archived || state.work.WorkspaceID != "ws1" || state.work.TicketName != "done.md" {
		t.Fatalf("retry lost archived ticket identity: %+v", state.work)
	}
	if state.work.Error == nil || !strings.Contains(state.work.Error.Error(), "OpenCode") {
		t.Fatalf("expected offline OpenCode error, got %v", state.work.Error)
	}
	// Keep the archived directory untouched too.
	if _, err := os.Stat(filepath.Join(ticketRoot, "alpha", "archived")); !os.IsNotExist(err) {
		t.Fatalf("retry created archived storage: %v", err)
	}
}
