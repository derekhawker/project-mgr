package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

func workbenchTicketReloadWindow(t *testing.T, state *appState) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 1000, Height: 700,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return workbenchView(win, gui.State[appState](win))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	return w
}

func waitWorkTicketReload(t *testing.T, w *gui.Window, description string) *appState {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if !current.workTicket.loading && current.workTicket.loaded {
			return current
		}
		time.Sleep(5 * time.Millisecond)
	}
	current := gui.State[appState](w)
	t.Fatalf("%s: work ticket=%+v", description, current.workTicket)
	return nil
}

func TestTicketTabReloadRefreshesMarkdownAndWorktreeDirectory(t *testing.T) {
	initial := "---\ntitle: Original\nstatus: in_progress\n---\nOriginal body\n"
	f := setupWorktreeWarningFixture(t, initial, "", false)
	canonicalRepo, err := filepath.EvalSymlinks(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	canonicalWorktree, err := filepath.EvalSymlinks(f.worktree)
	if err != nil {
		t.Fatal(err)
	}
	state := &appState{
		dataPath:          f.dbPath,
		ticketRoot:        f.ticketRoot,
		workspaces:        []workspace{f.workspace},
		selectedWorkspace: f.workspace.ID,
		showWorkPage:      true,
		work: workbenchState{
			Active: true, WorkspaceID: f.workspace.ID, WorkspaceName: f.workspace.Name,
			TicketName: "ticket.md", TicketTitle: "Original",
			SessionID: "ses_existing", Directory: canonicalRepo, ProjectDirectory: canonicalRepo,
			ActiveTab: "terminal", ActiveSessionID: "ses_existing", generation: 1,
			OpenSessions: []workSessionTab{{SessionID: "ses_existing", Directory: canonicalRepo, Label: "OpenCode"}},
		},
		workTicket: workTicketState{loaded: true, content: initial, path: f.ticketPath},
	}
	w := workbenchTicketReloadWindow(t, state)

	updated := fmt.Sprintf("---\ntitle: Updated\nstatus: done\nworktree_path: %q\nworktree_branch: %q\n---\nFresh body\n",
		canonicalWorktree, "ticket/wt")
	featureWriteFile(t, f.ticketPath, updated)

	navigationTestClick(t, w, "work-tab-ticket")
	current := waitWorkTicketReload(t, w, "ticket tab reload")
	if current.workTicket.err != nil || current.workTicket.content != updated || current.workTicket.path != f.ticketPath {
		t.Fatalf("ticket tab reload: err=%v path=%q content=%q", current.workTicket.err, current.workTicket.path, current.workTicket.content)
	}
	if current.work.ProjectDirectory != canonicalWorktree {
		t.Fatalf("work ProjectDirectory = %q, want verified worktree %q", current.work.ProjectDirectory, canonicalWorktree)
	}
	if current.work.TicketTitle != "Updated" || !current.work.Completed || current.work.Cancelled {
		t.Fatalf("work state after reload: title=%q completed=%v cancelled=%v", current.work.TicketTitle, current.work.Completed, current.work.Cancelled)
	}
	if got := featureReadFile(t, f.ticketPath); got != updated {
		t.Fatalf("ticket reload rewrote ticket Markdown:\n%s", got)
	}
	layout := w.TestRender(nil)
	for _, text := range []string{"Updated", "Done", "worktree_path", canonicalWorktree, "worktree_branch", "ticket/wt"} {
		if !portsTestHasText(layout, text) {
			t.Fatalf("refreshed Ticket tab missing %q", text)
		}
	}
}

func TestArchivedTicketTabReloadKeepsArchivedScope(t *testing.T) {
	initial := "---\ntitle: Archived Original\nstatus: cancelled\nwork_session_id: ses_arch\n---\nArchived body\n"
	f := setupWorktreeWarningFixture(t, initial, "", false)
	archivedDir := filepath.Join(f.ticketDir, "archived")
	archivedPath := filepath.Join(archivedDir, "ticket.md")
	featureWriteFile(t, archivedPath, initial)
	if err := os.Remove(f.ticketPath); err != nil {
		t.Fatal(err)
	}
	canonicalRepo, err := filepath.EvalSymlinks(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	canonicalWorktree, err := filepath.EvalSymlinks(f.worktree)
	if err != nil {
		t.Fatal(err)
	}
	state := &appState{
		dataPath:          f.dbPath,
		ticketRoot:        f.ticketRoot,
		workspaces:        []workspace{f.workspace},
		selectedWorkspace: f.workspace.ID,
		showWorkPage:      true,
		work: workbenchState{
			Active: true, WorkspaceID: f.workspace.ID, WorkspaceName: f.workspace.Name,
			TicketName: "ticket.md", TicketTitle: "Archived Original",
			SessionID: "ses_arch", Directory: canonicalRepo, ProjectDirectory: canonicalRepo,
			Archived: true, Cancelled: true, ActiveTab: "terminal",
			ActiveSessionID: "ses_arch", generation: 1,
			OpenSessions: []workSessionTab{{SessionID: "ses_arch", Directory: canonicalRepo, Label: "OpenCode"}},
		},
		workTicket: workTicketState{loaded: true, content: initial, path: archivedPath},
	}
	w := workbenchTicketReloadWindow(t, state)

	updated := fmt.Sprintf("---\ntitle: Archived Updated\nstatus: done\nworktree_path: %q\nworktree_branch: %q\nwork_session_id: ses_arch\n---\nArchived fresh body\n",
		canonicalWorktree, "ticket/wt")
	featureWriteFile(t, archivedPath, updated)

	navigationTestClick(t, w, "work-tab-ticket")
	current := waitWorkTicketReload(t, w, "archived ticket tab reload")
	if current.workTicket.err != nil || current.workTicket.path != archivedPath || current.workTicket.content != updated {
		t.Fatalf("archived ticket reload: err=%v path=%q content=%q", current.workTicket.err, current.workTicket.path, current.workTicket.content)
	}
	if current.work.ProjectDirectory != canonicalWorktree {
		t.Fatalf("archived work ProjectDirectory = %q, want %q", current.work.ProjectDirectory, canonicalWorktree)
	}
	if !current.work.Archived || !current.work.Completed || current.work.Cancelled {
		t.Fatalf("archived reload state: archived=%v completed=%v cancelled=%v", current.work.Archived, current.work.Completed, current.work.Cancelled)
	}
	if current.work.TicketTitle != "Archived Updated" {
		t.Fatalf("archived reload title = %q", current.work.TicketTitle)
	}
}

func waitWorkbenchToolsReload(t *testing.T, w *gui.Window, done func(*appState, *gui.Layout) bool, description string) *gui.Layout {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	var layout *gui.Layout
	for time.Now().Before(deadline) {
		w.PumpFrame()
		layout = w.TestRender(nil)
		current := gui.State[appState](w)
		if done(current, layout) {
			return layout
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("%s: work dir=%q ticket=%+v cache=%v", description, gui.State[appState](w).work.ProjectDirectory, gui.State[appState](w).workTicket, gui.State[appState](w).repoToolsCache)
	return nil
}

func TestWorkbenchToolsOpenReloadsTicketAndDiscoversWorktreeCommands(t *testing.T) {
	initial := "---\ntitle: Existing\nstatus: in_progress\n---\nOld body\n"
	f := setupWorktreeWarningFixture(t, initial, "", false)
	canonicalRepo, err := filepath.EvalSymlinks(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	canonicalWorktree, err := filepath.EvalSymlinks(f.worktree)
	if err != nil {
		t.Fatal(err)
	}
	featureWriteFile(t, filepath.Join(canonicalWorktree, "Makefile"), "new-target:\n\techo new\n")
	featureWriteFile(t, filepath.Join(canonicalWorktree, "package.json"), `{"scripts":{"fresh-script":"echo fresh"}}`)

	state := &appState{
		dataPath:          f.dbPath,
		ticketRoot:        f.ticketRoot,
		workspaces:        []workspace{f.workspace},
		selectedWorkspace: f.workspace.ID,
		showWorkPage:      true,
		work: workbenchState{
			Active: true, WorkspaceID: f.workspace.ID, WorkspaceName: f.workspace.Name,
			TicketName: "ticket.md", TicketTitle: "Existing",
			SessionID: "ses_existing", Directory: canonicalRepo, ProjectDirectory: canonicalRepo,
			ActiveTab: "ticket", ActiveSessionID: "ses_existing", generation: 1,
			OpenSessions: []workSessionTab{{SessionID: "ses_existing", Directory: canonicalRepo, Label: "OpenCode"}},
		},
		workTicket: workTicketState{loaded: true, content: initial, path: f.ticketPath},
		repoToolsCache: map[string]repoDiscoveryEntry{
			f.workspace.ID + "\x00" + canonicalRepo: {
				loaded: true,
				group: repoToolGroup{
					RepositoryID: f.workspace.ID, Name: f.workspace.Name, Path: canonicalRepo,
					Make: []repoToolEntry{{Name: "old-target"}},
				},
			},
		},
	}
	w := workbenchTicketReloadWindow(t, state)

	updated := fmt.Sprintf("---\ntitle: Worktree Ticket\nstatus: in_progress\nworktree_path: %q\nworktree_branch: %q\n---\nUpdated\n",
		canonicalWorktree, "ticket/wt")
	featureWriteFile(t, f.ticketPath, updated)

	navigationTestClick(t, w, "repo-tools-menu-button")
	newKey := f.workspace.ID + "\x00" + canonicalWorktree
	layout := waitWorkbenchToolsReload(t, w, func(current *appState, layout *gui.Layout) bool {
		entry, known := current.repoToolsCache[newKey]
		return !current.workTicket.loading && current.work.ProjectDirectory == canonicalWorktree &&
			known && entry.loaded && entry.err == nil && portsTestHasText(layout, "new-target")
	}, "workbench Tools reload and discovery")
	if !portsTestHasText(layout, "fresh-script") || !portsTestHasText(layout, "new-target") {
		t.Fatal("Tools menu missing discovered worktree commands")
	}
	if portsTestHasText(layout, "old-target") {
		t.Fatal("Tools menu still showed stale repository commands")
	}
	if len(w.ResolveID("tools-shell")) == 0 || len(w.ResolveID("tools-external-terminal")) == 0 {
		t.Fatalf("Tools handoffs missing after reload: %v", w.EffectiveIDs())
	}
}

func TestWorkbenchToolsOpenKeepsMenuUsableWhenTicketReloadFails(t *testing.T) {
	initial := "---\ntitle: Existing\nstatus: in_progress\n---\nOriginal body\n"
	f := setupWorktreeWarningFixture(t, initial, "", false)
	canonicalRepo, err := filepath.EvalSymlinks(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(f.ticketPath); err != nil {
		t.Fatal(err)
	}
	state := &appState{
		dataPath:          f.dbPath,
		ticketRoot:        f.ticketRoot,
		workspaces:        []workspace{f.workspace},
		selectedWorkspace: f.workspace.ID,
		showWorkPage:      true,
		work: workbenchState{
			Active: true, WorkspaceID: f.workspace.ID, WorkspaceName: f.workspace.Name,
			TicketName: "ticket.md", TicketTitle: "Existing",
			SessionID: "ses_existing", Directory: canonicalRepo, ProjectDirectory: canonicalRepo,
			ActiveTab: "ticket", ActiveSessionID: "ses_existing", generation: 1,
			OpenSessions: []workSessionTab{{SessionID: "ses_existing", Directory: canonicalRepo, Label: "OpenCode"}},
		},
		workTicket: workTicketState{loaded: true, content: initial, path: f.ticketPath},
		repoToolsCache: map[string]repoDiscoveryEntry{
			f.workspace.ID + "\x00" + canonicalRepo: {
				loaded: true,
				group: repoToolGroup{
					RepositoryID: f.workspace.ID, Name: f.workspace.Name, Path: canonicalRepo,
					Make: []repoToolEntry{{Name: "existing-target"}},
				},
			},
		},
	}
	w := workbenchTicketReloadWindow(t, state)
	navigationTestClick(t, w, "repo-tools-menu-button")
	layout := waitWorkbenchToolsReload(t, w, func(current *appState, layout *gui.Layout) bool {
		return !current.workTicket.loading && current.workTicket.err != nil &&
			len(w.ResolveID("tools-shell")) > 0 && len(w.ResolveID("tools-external-terminal")) > 0
	}, "workbench Tools menu after ticket reload failure")
	if layout == nil || !portsTestHasText(layout, "Open in…") || !portsTestHasText(layout, "existing-target") {
		t.Fatal("Tools menu did not remain usable after ticket reload failure")
	}
	if state.work.ProjectDirectory != canonicalRepo {
		t.Fatalf("failed reload changed ProjectDirectory to %q", state.work.ProjectDirectory)
	}
	// The previously loaded content stays visible behind a refresh error.
	if state.workTicket.content != initial {
		t.Fatal("failed reload discarded already-loaded ticket content")
	}
}

func TestStaleWorkTicketReloadDoesNotOverwriteNewerLoad(t *testing.T) {
	previous := workTicketAfterRead
	t.Cleanup(func() { workTicketAfterRead = previous })

	initial := "---\ntitle: Old\nstatus: in_progress\n---\nOld body\n"
	f := setupWorktreeWarningFixture(t, initial, "", false)
	canonicalRepo, err := filepath.EvalSymlinks(f.repo)
	if err != nil {
		t.Fatal(err)
	}

	firstRead := make(chan struct{})
	releaseFirst := make(chan struct{})
	var calls atomic.Int32
	workTicketAfterRead = func() {
		if calls.Add(1) == 1 {
			close(firstRead)
			<-releaseFirst
		}
	}

	state := &appState{
		dataPath:          f.dbPath,
		ticketRoot:        f.ticketRoot,
		workspaces:        []workspace{f.workspace},
		selectedWorkspace: f.workspace.ID,
		showWorkPage:      true,
		work: workbenchState{
			Active: true, WorkspaceID: f.workspace.ID, WorkspaceName: f.workspace.Name,
			TicketName: "ticket.md", TicketTitle: "Old",
			SessionID: "ses_existing", Directory: canonicalRepo, ProjectDirectory: canonicalRepo,
			ActiveTab: "ticket", ActiveSessionID: "ses_existing", generation: 1,
			OpenSessions: []workSessionTab{{SessionID: "ses_existing", Directory: canonicalRepo, Label: "OpenCode"}},
		},
		workTicket: workTicketState{loaded: true, content: initial, path: f.ticketPath},
	}
	w := workbenchTicketReloadWindow(t, state)

	// Start the older reload and wait until it has captured the old Markdown.
	state.loadWorkTicket(w, state.work.generation, "ticket.md", f.workspace, false)
	select {
	case <-firstRead:
	case <-time.After(3 * time.Second):
		t.Fatal("first reload did not read")
	}
	fresh := "---\ntitle: Fresh\nstatus: done\n---\nFresh body\n"
	featureWriteFile(t, f.ticketPath, fresh)

	// A newer reload completes while the older one is still in flight.
	state.loadWorkTicket(w, state.work.generation, "ticket.md", f.workspace, false)
	current := waitWorkTicketReload(t, w, "newer ticket reload")
	if current.workTicket.content != fresh || current.work.TicketTitle != "Fresh" || !current.work.Completed {
		t.Fatalf("newer reload did not apply: content=%q work=%+v", current.workTicket.content, current.work)
	}
	close(releaseFirst)
	deadline := time.Now().Add(200 * time.Millisecond)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		time.Sleep(2 * time.Millisecond)
	}
	current = gui.State[appState](w)
	if current.workTicket.content != fresh || current.work.TicketTitle != "Fresh" || !current.work.Completed {
		t.Fatalf("stale reload overwrote newer result: content=%q work=%+v", current.workTicket.content, current.work)
	}
	if strings.Contains(current.workTicket.content, "Old body") {
		t.Fatal("stale reload content remained")
	}
}

func TestTicketTabReloadResolvesWorktreeFallbackAndIgnoresInvalidMetadata(t *testing.T) {
	initial := "---\ntitle: Existing\nstatus: in_progress\n---\nBody\n"
	f := setupWorktreeWarningFixture(t, initial, "", false)
	canonicalRepo, err := filepath.EvalSymlinks(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	canonicalWorktree, err := filepath.EvalSymlinks(f.worktree)
	if err != nil {
		t.Fatal(err)
	}
	state := &appState{
		dataPath:          f.dbPath,
		ticketRoot:        f.ticketRoot,
		workspaces:        []workspace{f.workspace},
		selectedWorkspace: f.workspace.ID,
		showWorkPage:      true,
		work: workbenchState{
			Active: true, WorkspaceID: f.workspace.ID, WorkspaceName: f.workspace.Name,
			TicketName: "ticket.md", TicketTitle: "Existing",
			SessionID: "ses_existing", Directory: canonicalRepo, ProjectDirectory: canonicalWorktree,
			ActiveTab: "ticket", ActiveSessionID: "ses_existing", generation: 1,
			OpenSessions: []workSessionTab{{SessionID: "ses_existing", Directory: canonicalRepo, Label: "OpenCode"}},
		},
		workTicket: workTicketState{loaded: true, content: initial, path: f.ticketPath},
	}
	w := workbenchTicketReloadWindow(t, state)

	// Removing the recorded worktree falls back to the Workspace checkout.
	featureWriteFile(t, f.ticketPath, initial)
	navigationTestClick(t, w, "work-tab-ticket")
	current := waitWorkTicketReload(t, w, "worktree removal reload")
	if current.work.ProjectDirectory != canonicalRepo {
		t.Fatalf("worktree removal ProjectDirectory = %q, want repository %q", current.work.ProjectDirectory, canonicalRepo)
	}

	// A missing recorded worktree keeps the current safe directory instead of
	// switching to an unrelated checkout.
	current.work.ProjectDirectory = canonicalWorktree
	missing := filepath.Join(f.root, "missing-worktree")
	invalid := fmt.Sprintf("---\ntitle: Existing\nstatus: in_progress\nworktree_path: %q\nworktree_branch: %q\n---\nBody\n", missing, "ticket/missing")
	featureWriteFile(t, f.ticketPath, invalid)
	navigationTestClick(t, w, "work-tab-ticket")
	current = waitWorkTicketReload(t, w, "invalid worktree reload")
	if current.workTicket.err != nil || current.workTicket.content != invalid {
		t.Fatalf("invalid worktree reload content: err=%v content=%q", current.workTicket.err, current.workTicket.content)
	}
	if current.work.ProjectDirectory != canonicalWorktree {
		t.Fatalf("invalid worktree switched ProjectDirectory to %q, want existing %q", current.work.ProjectDirectory, canonicalWorktree)
	}
}

func TestTicketTabReloadFollowsExternalScopeMove(t *testing.T) {
	initial := "---\ntitle: Archived Cancelled\nstatus: cancelled\nwork_session_id: ses_arch\n---\nArchived body\n"
	f := setupWorktreeWarningFixture(t, initial, "", false)
	archivedPath := filepath.Join(f.ticketDir, "archived", "ticket.md")
	featureWriteFile(t, archivedPath, initial)
	if err := os.Remove(f.ticketPath); err != nil {
		t.Fatal(err)
	}
	canonicalRepo, err := filepath.EvalSymlinks(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	canonicalWorktree, err := filepath.EvalSymlinks(f.worktree)
	if err != nil {
		t.Fatal(err)
	}
	state := &appState{
		dataPath:          f.dbPath,
		ticketRoot:        f.ticketRoot,
		workspaces:        []workspace{f.workspace},
		selectedWorkspace: f.workspace.ID,
		showWorkPage:      true,
		work: workbenchState{
			Active: true, WorkspaceID: f.workspace.ID, WorkspaceName: f.workspace.Name,
			TicketName: "ticket.md", TicketTitle: "Archived Cancelled",
			SessionID: "ses_arch", Directory: canonicalRepo, ProjectDirectory: canonicalRepo,
			Archived: true, Cancelled: true, ActiveTab: "terminal",
			ActiveSessionID: "ses_arch", generation: 1,
			OpenSessions: []workSessionTab{{SessionID: "ses_arch", Directory: canonicalRepo, Label: "OpenCode"}},
		},
		workTicket: workTicketState{loaded: true, content: initial, path: archivedPath},
	}
	w := workbenchTicketReloadWindow(t, state)

	restored := fmt.Sprintf("---\ntitle: Restored Active\nstatus: draft\nworktree_path: %q\nworktree_branch: %q\n---\nActive body\n",
		canonicalWorktree, "ticket/wt")
	featureWriteFile(t, f.ticketPath, restored)
	if err := os.Remove(archivedPath); err != nil {
		t.Fatal(err)
	}

	navigationTestClick(t, w, "work-tab-ticket")
	current := waitWorkTicketReload(t, w, "scope move reload")
	if current.workTicket.err != nil || current.workTicket.path != f.ticketPath || current.workTicket.content != restored {
		t.Fatalf("scope move reload: err=%v path=%q content=%q", current.workTicket.err, current.workTicket.path, current.workTicket.content)
	}
	if current.work.Archived || current.work.Completed || current.work.Cancelled {
		t.Fatalf("scope move state: archived=%v completed=%v cancelled=%v", current.work.Archived, current.work.Completed, current.work.Cancelled)
	}
	if current.work.TicketTitle != "Restored Active" || current.work.ProjectDirectory != canonicalWorktree {
		t.Fatalf("scope move work state: title=%q dir=%q", current.work.TicketTitle, current.work.ProjectDirectory)
	}

	// The restored file has no binding; closing its old session tab treats the
	// binding as already cleared and removes the tab without an error.
	current.closeTicketSessionTab(w, "ses_arch")
	if current.work.ActionError != nil {
		t.Fatalf("closing restored ticket session tab: %v", current.work.ActionError)
	}
	if current.work.SessionID != "" || current.work.ActiveSessionID != "" || len(current.work.OpenSessions) != 0 {
		t.Fatalf("restored ticket tab close state: %+v", current.work)
	}
	if got := featureReadFile(t, f.ticketPath); got != restored {
		t.Fatalf("closing restored ticket tab changed file:\n%s", got)
	}
}

func TestTicketTabReloadReloadsLoadedDocsForChangedWorktree(t *testing.T) {
	initial := "---\ntitle: Existing\nstatus: in_progress\n---\nBody\n"
	f := setupWorktreeWarningFixture(t, initial, "", false)
	canonicalRepo, err := filepath.EvalSymlinks(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	canonicalWorktree, err := filepath.EvalSymlinks(f.worktree)
	if err != nil {
		t.Fatal(err)
	}
	featureWriteFile(t, filepath.Join(canonicalWorktree, "worktree-guide.md"), "# Worktree guide\n")
	state := &appState{
		dataPath:          f.dbPath,
		ticketRoot:        f.ticketRoot,
		workspaces:        []workspace{f.workspace},
		selectedWorkspace: f.workspace.ID,
		showWorkPage:      true,
		docs: docsState{
			generation: 1, loaded: true, repositoryRoot: canonicalRepo,
			workspaceID: f.workspace.ID, collapsed: map[string]bool{},
			files: []docFile{{Path: "README.md", RepoName: filepath.Base(canonicalRepo), Extension: ".md"}},
		},
		work: workbenchState{
			Active: true, WorkspaceID: f.workspace.ID, WorkspaceName: f.workspace.Name,
			TicketName: "ticket.md", TicketTitle: "Existing",
			SessionID: "ses_existing", Directory: canonicalRepo, ProjectDirectory: canonicalRepo,
			ActiveTab: "ticket", ActiveSessionID: "ses_existing", generation: 1,
			OpenSessions: []workSessionTab{{SessionID: "ses_existing", Directory: canonicalRepo, Label: "OpenCode"}},
		},
		workTicket: workTicketState{loaded: true, content: initial, path: f.ticketPath},
	}
	w := workbenchTicketReloadWindow(t, state)

	updated := fmt.Sprintf("---\ntitle: Existing\nstatus: in_progress\nworktree_path: %q\nworktree_branch: %q\n---\nBody\n",
		canonicalWorktree, "ticket/wt")
	featureWriteFile(t, f.ticketPath, updated)

	navigationTestClick(t, w, "work-tab-ticket")
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		found := false
		for _, file := range current.docs.files {
			if file.Path == "worktree-guide.md" {
				found = true
				break
			}
		}
		if current.work.ProjectDirectory == canonicalWorktree && current.docs.loaded &&
			current.docs.repositoryRoot == canonicalWorktree && found {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	current := gui.State[appState](w)
	t.Fatalf("loaded Docs did not reload for changed worktree: dir=%q docs=%+v", current.work.ProjectDirectory, current.docs)
}

func TestRestoreClosesOpenArchivedWorkbench(t *testing.T) {
	initial := "---\ntitle: Archived Cancelled\nstatus: cancelled\n---\nArchived body\n"
	f := setupWorktreeWarningFixture(t, initial, "", false)
	archivedPath := filepath.Join(f.ticketDir, "archived", "ticket.md")
	featureWriteFile(t, archivedPath, initial)
	if err := os.Remove(f.ticketPath); err != nil {
		t.Fatal(err)
	}
	canonicalRepo, err := filepath.EvalSymlinks(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	state := &appState{
		dataPath:          f.dbPath,
		ticketRoot:        f.ticketRoot,
		workspaces:        []workspace{f.workspace},
		selectedWorkspace: f.workspace.ID,
		archived:          true,
		showWorkPage:      true,
		work: workbenchState{
			Active: true, WorkspaceID: f.workspace.ID, WorkspaceName: f.workspace.Name,
			TicketName: "ticket.md", TicketTitle: "Archived Cancelled",
			Directory: canonicalRepo, ProjectDirectory: canonicalRepo,
			Archived: true, Cancelled: true, ActiveTab: "terminal", generation: 1,
		},
		workTicket: workTicketState{loaded: true, content: initial, path: archivedPath},
	}
	w := workbenchTicketReloadWindow(t, state)
	state.restoreTicketAction(w, ticketfiles.Ticket{Name: "ticket.md", Status: "cancelled"})

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if !current.ticketActionPending && !current.work.Active && !current.showWorkPage {
			if current.ticketActionError != nil {
				t.Fatalf("restore error: %v", current.ticketActionError)
			}
			restored := featureReadFile(t, f.ticketPath)
			if !strings.Contains(restored, "status: draft") || strings.Contains(restored, "status: cancelled") {
				t.Fatalf("restore did not move ticket to active storage as draft:\n%s", restored)
			}
			if _, err := os.Stat(archivedPath); !os.IsNotExist(err) {
				t.Fatalf("archived ticket remained after restore: %v", err)
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	current := gui.State[appState](w)
	t.Fatalf("restore left open workbench active: pending=%v work=%+v page=%v", current.ticketActionPending, current.work, current.showWorkPage)
}
