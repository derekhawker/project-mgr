package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

func TestProjectLabelsListAndEditTickets(t *testing.T) {
	root := t.TempDir()
	ticketRoot := filepath.Join(root, "tickets")
	alpha := filepath.Join(ticketRoot, "alpha")
	beta := filepath.Join(ticketRoot, "beta")
	featureWriteFile(t, filepath.Join(alpha, "first.md"),
		"---\ntitle: First\nstatus: in_progress\nproject_label: \"initiative\"\nowner: team\n---\nFirst body\n")
	featureWriteFile(t, filepath.Join(alpha, "archived", "closed.md"),
		"---\ntitle: Closed\nstatus: done\nproject_label: Zeta\n---\nClosed body\n")
	featureWriteFile(t, filepath.Join(alpha, "unlabeled.md"),
		"---\ntitle: Unlabeled\nstatus: draft\n---\nBody\n")
	featureWriteFile(t, filepath.Join(beta, "second.md"),
		"---\ntitle: Second\nstatus: draft\nproject_label: Initiative\n---\nSecond body\n")

	workspaces := []workspace{
		{ID: "beta-id", Name: "Beta Workspace", Slug: "beta"},
		{ID: "alpha-id", Name: "Alpha Workspace", Slug: "alpha"},
	}
	labels, err := listProjectLabels(ticketRoot, workspaces)
	if err != nil {
		t.Fatal(err)
	}
	if len(labels) != 3 {
		t.Fatalf("labels: %+v", labels)
	}
	byKey := map[string]projectLabelOption{}
	for _, option := range labels {
		byKey[strings.ToLower(option.Label)] = option
	}
	if got := byKey["alpha workspace"]; got.TicketCount != 1 || got.WorkspaceCount != 1 {
		t.Fatalf("default label counts: %+v", got)
	}
	if got := byKey["initiative"]; got.TicketCount != 2 || got.WorkspaceCount != 2 {
		t.Fatalf("case-insensitive combined label counts: %+v", got)
	}
	if got := byKey["zeta"]; got.TicketCount != 1 || got.WorkspaceCount != 1 {
		t.Fatalf("archived label counts: %+v", got)
	}
	if labels[0].Label != "Alpha Workspace" || labels[1].Label != "initiative" || labels[2].Label != "Zeta" {
		t.Fatalf("stable label order: %+v", labels)
	}

	updated := filepath.Join(alpha, "first.md")
	label, err := setTicketLabel(alpha, "first.md", "  Initiative  ")
	if err != nil || label != "Initiative" {
		t.Fatalf("setTicketLabel: %q, %v", label, err)
	}
	content := featureReadFile(t, updated)
	if !strings.Contains(content, "project_label: \"Initiative\"") || !strings.Contains(content, "owner: team") ||
		!strings.HasSuffix(content, "---\nFirst body\n") {
		t.Fatalf("ticket content after label edit:\n%s", content)
	}
	if _, err := setTicketLabel(alpha, "closed.md", "Archived Label"); err != nil {
		t.Fatalf("set archived label: %v", err)
	}
	if got := featureReadFile(t, filepath.Join(alpha, "archived", "closed.md")); !strings.Contains(got, "project_label: \"Archived Label\"") {
		t.Fatalf("archived label not updated:\n%s", got)
	}
	before := featureReadFile(t, updated)
	for _, invalid := range []string{"", " \t ", "bad\nlabel", strings.Repeat("x", 81)} {
		if _, err := setTicketLabel(alpha, "first.md", invalid); err == nil {
			t.Fatalf("expected invalid label error for %q", invalid)
		}
	}
	if featureReadFile(t, updated) != before {
		t.Fatal("invalid label changed ticket content")
	}
	if _, err := setTicketLabel(alpha, "missing.md", "Label"); err == nil {
		t.Fatal("expected missing ticket error")
	}
}

func TestWorkspaceRenameRewritesMatchingLabelsAndRollsBack(t *testing.T) {
	root := t.TempDir()
	dbPath := featureDB(t)
	featureExec(t, dbPath, `INSERT INTO workspaces(id, name, slug, home_path, kind, status, created_at)
		VALUES ('ws1', 'Alpha', 'alpha', ?, 'regular', 'active', 1)`, filepath.Join(root, "home"))
	ticketRoot := filepath.Join(root, "tickets")
	alpha := filepath.Join(ticketRoot, "alpha")
	matching := filepath.Join(alpha, "matching.md")
	archived := filepath.Join(alpha, "archived", "archived.md")
	custom := filepath.Join(alpha, "custom.md")
	unlabeled := filepath.Join(alpha, "unlabeled.md")
	featureWriteFile(t, matching, "---\ntitle: Matching\nstatus: draft\nproject_label: \"alpha\"\n---\nMatching body\n")
	featureWriteFile(t, archived, "---\ntitle: Archived\nstatus: done\nproject_label: \"Alpha\"\n---\nArchived body\n")
	featureWriteFile(t, custom, "---\ntitle: Custom\nstatus: draft\nproject_label: \"Other\"\n---\nCustom body\n")
	featureWriteFile(t, unlabeled, "---\ntitle: Unlabeled\nstatus: draft\n---\nUnlabeled body\n")

	renamed, err := renameWorkspace(dbPath, ticketRoot, "ws1", "  New Name  ")
	if err != nil {
		t.Fatal(err)
	}
	if renamed.Name != "New Name" || renamed.Slug != "alpha" {
		t.Fatalf("renamed workspace: %+v", renamed)
	}
	if got := featureQueryString(t, dbPath, `SELECT name FROM workspaces WHERE id = 'ws1'`); got != "New Name" {
		t.Fatalf("stored name: %q", got)
	}
	if got := featureReadFile(t, matching); !strings.Contains(got, "project_label: \"New Name\"") ||
		!strings.Contains(got, "Matching body") {
		t.Fatalf("matching label not renamed:\n%s", got)
	}
	if got := featureReadFile(t, archived); !strings.Contains(got, "project_label: \"New Name\"") {
		t.Fatalf("archived matching label not renamed:\n%s", got)
	}
	if got := featureReadFile(t, custom); !strings.Contains(got, "project_label: \"Other\"") {
		t.Fatalf("custom label changed:\n%s", got)
	}
	if got := featureReadFile(t, unlabeled); strings.Contains(got, "project_label") {
		t.Fatalf("unlabeled ticket gained a label:\n%s", got)
	}

	if _, err := renameWorkspace(dbPath, ticketRoot, "missing", "Name"); err == nil {
		t.Fatal("expected missing workspace error")
	}
	if _, err := renameWorkspace(dbPath, ticketRoot, "ws1", "bad\nname"); err == nil {
		t.Fatal("expected invalid name error")
	}

	// A failing database update must restore every ticket label written first.
	featureExec(t, dbPath, `UPDATE workspaces SET name = 'Alpha' WHERE id = 'ws1'`)
	featureExec(t, dbPath, `UPDATE workspaces SET name = 'Alpha'`)
	// Restore the ticket labels to the old name before retrying the rename.
	matchingBefore := "---\ntitle: Matching\nstatus: draft\nproject_label: \"Alpha\"\n---\nMatching body\n"
	archivedBefore := "---\ntitle: Archived\nstatus: done\nproject_label: \"Alpha\"\n---\nArchived body\n"
	featureWriteFile(t, matching, matchingBefore)
	featureWriteFile(t, archived, archivedBefore)
	featureExec(t, dbPath, `CREATE TRIGGER reject_workspace_rename BEFORE UPDATE OF name ON workspaces
		BEGIN SELECT RAISE(ABORT, 'rename rejected'); END`)
	if _, err := renameWorkspace(dbPath, ticketRoot, "ws1", "Rollback Name"); err == nil {
		t.Fatal("expected database update failure")
	}
	if got := featureReadFile(t, matching); got != matchingBefore {
		t.Fatalf("matching ticket not rolled back:\n%s", got)
	}
	if got := featureReadFile(t, archived); got != archivedBefore {
		t.Fatalf("archived ticket not rolled back:\n%s", got)
	}
	if got := featureQueryString(t, dbPath, `SELECT name FROM workspaces WHERE id = 'ws1'`); got != "Alpha" {
		t.Fatalf("workspace name changed despite failed update: %q", got)
	}
}

func TestWorkspaceRemovalPreviewArchiveAndRecordDeletion(t *testing.T) {
	root := t.TempDir()
	dbPath := featureDB(t)
	home := filepath.Join(root, "home")
	featureExec(t, dbPath, `INSERT INTO workspaces(id, name, slug, home_path, kind, status, created_at)
		VALUES ('ws1', 'Alpha', 'alpha', ?, 'regular', 'active', 1),
		       ('quick1', 'Quick Requests', 'quick-requests', ?, 'quick_requests', 'active', 1)`, home, home)
	featureExec(t, dbPath, `INSERT INTO repository_catalog(id, name, repository_path, repository_identity, created_at, updated_at)
		VALUES ('r1', 'Repo', '/tmp/repo', 'identity', 1, 1)`)
	featureExec(t, dbPath, `INSERT INTO workspace_repositories(workspace_id, repository_id, checkout_path, checkout_mode, branch, verification_status, source_identity, checkout_identity, default_branch, created_at)
		VALUES ('ws1', 'r1', '/tmp/repo', 'existing', 'main', 'verified', 'identity', 'identity', 'main', 1)`)
	featureExec(t, dbPath, `INSERT INTO sessions(open_code_session_id, owner_workspace_id, owner_task_id, directory, last_known_status, created_at, updated_at)
		VALUES ('ses_workspace', 'ws1', NULL, ?, 'running', 1, 1)`, home)
	featureExec(t, dbPath, `INSERT INTO workspace_repository_setup(workspace_id, repository_id, setup_status, plan_json, updated_at)
		VALUES ('ws1', 'r1', 'ready', '{}', 1)`)
	featureExec(t, dbPath, `INSERT INTO workspace_session_context(open_code_session_id, workspace_id, role, repository_id)
		VALUES ('ses_workspace', 'ws1', 'orchestrator', 'r1')`)

	ticketRoot := filepath.Join(root, "tickets")
	alpha := filepath.Join(ticketRoot, "alpha")
	donePath := filepath.Join(alpha, "finished.md")
	draftPath := filepath.Join(alpha, "draft.md")
	doneContent := "---\ntitle: Finished\nstatus: done\n---\nDone body\n"
	draftContent := "---\ntitle: Draft\nstatus: draft\nwork_session_id: ses_workspace\n---\nDraft body\n"
	featureWriteFile(t, donePath, doneContent)
	featureWriteFile(t, draftPath, draftContent)
	featureWriteFile(t, filepath.Join(alpha, "ignored.txt"), "not a ticket")

	preview, err := previewWorkspaceRemoval(ticketRoot, workspace{ID: "ws1", Name: "Alpha", Slug: "alpha"})
	if err != nil {
		t.Fatal(err)
	}
	if len(preview) != 2 || preview[0].Filename != "draft.md" || preview[0].Title != "Draft" ||
		preview[1].Filename != "finished.md" || preview[1].Status != "done" {
		t.Fatalf("preview: %+v", preview)
	}
	if _, err := previewWorkspaceRemoval(ticketRoot, workspace{ID: "ws1", Name: "Alpha", Slug: "../alpha"}); err == nil {
		t.Fatal("expected invalid slug error")
	}

	// An active session rejects cancellation before any ticket moves.
	if err := archiveActiveTicketsForWorkspaceRemoval(alpha, func(id string) error {
		return os.ErrPermission
	}); err == nil {
		t.Fatal("expected idle-check error")
	}
	if featureReadFile(t, draftPath) != draftContent || featureReadFile(t, donePath) != doneContent {
		t.Fatal("tickets changed after rejected archive")
	}

	if err := archiveActiveTicketsForWorkspaceRemoval(alpha, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(draftPath); !os.IsNotExist(err) {
		t.Fatalf("draft ticket should be archived: %v", err)
	}
	if _, err := os.Stat(donePath); !os.IsNotExist(err) {
		t.Fatalf("done ticket should be archived: %v", err)
	}
	archivedDone := filepath.Join(alpha, "archived", "finished.md")
	if got := featureReadFile(t, archivedDone); got != doneContent {
		t.Fatalf("done ticket content changed:\n%s", got)
	}
	archivedDraft := featureReadFile(t, filepath.Join(alpha, "archived", "draft.md"))
	if !strings.Contains(archivedDraft, "status: cancelled") || !strings.Contains(archivedDraft, "archived_at:") ||
		strings.Contains(archivedDraft, "work_session_id:") {
		t.Fatalf("draft ticket not cancelled:\n%s", archivedDraft)
	}

	// Legacy tasks block deletion and keep the record intact.
	featureExec(t, dbPath, `INSERT INTO tasks(id, workspace_id, name, slug, home_path, created_at)
		VALUES ('task1', 'ws1', 'Legacy', 'legacy', ?, 1)`, home)
	if err := deleteRegularWorkspaceRecord(dbPath, "ws1"); err == nil {
		t.Fatal("expected legacy-task deletion error")
	}
	if got := featureQueryString(t, dbPath, `SELECT COUNT(*) FROM workspaces WHERE id = 'ws1'`); got != "1" {
		t.Fatalf("workspace removed despite legacy tasks: %q", got)
	}
	featureExec(t, dbPath, `DELETE FROM tasks WHERE workspace_id = 'ws1'`)
	if err := deleteRegularWorkspaceRecord(dbPath, "quick1"); err == nil {
		t.Fatal("expected non-regular workspace deletion error")
	}
	if err := deleteRegularWorkspaceRecord(dbPath, "ws1"); err != nil {
		t.Fatal(err)
	}
	if got := featureQueryString(t, dbPath, `SELECT COUNT(*) FROM workspaces WHERE id = 'ws1'`); got != "0" {
		t.Fatalf("workspace row remains: %q", got)
	}
	for _, table := range []string{"workspace_repositories", "workspace_repository_setup"} {
		if got := featureQueryString(t, dbPath, `SELECT COUNT(*) FROM `+table+` WHERE workspace_id = 'ws1'`); got != "0" {
			t.Fatalf("%s rows remain: %q", table, got)
		}
	}
	if got := featureQueryString(t, dbPath, `SELECT COUNT(*) FROM workspace_session_context WHERE workspace_id = 'ws1'`); got != "0" {
		t.Fatalf("session context rows remain: %q", got)
	}
	if got := featureQueryString(t, dbPath, `SELECT COUNT(*) FROM sessions WHERE open_code_session_id = 'ses_workspace'`); got != "0" {
		t.Fatalf("session row remains: %q", got)
	}
}

func TestTicketLabelEditorDiscoversCompletedAndArchivedWorkspaces(t *testing.T) {
	root := t.TempDir()
	dbPath := featureDB(t)
	ticketRoot := filepath.Join(root, "tickets")
	home := filepath.Join(root, "home")
	featureExec(t, dbPath, `INSERT INTO workspaces(id, name, slug, home_path, kind, status, created_at)
		VALUES ('active', 'Active', 'active', ?, 'regular', 'active', 1),
		       ('done', 'Done', 'done', ?, 'regular', 'completed', 2),
		       ('old', 'Old', 'old', ?, 'regular', 'archived', 3),
		       ('quick', 'Quick Requests', 'quick-requests', ?, 'quick_requests', 'active', 4)`,
		home, home, home, home)
	featureWriteFile(t, filepath.Join(ticketRoot, "active", "a.md"),
		"---\ntitle: A\nstatus: draft\nproject_label: ActiveLabel\n---\n")
	featureWriteFile(t, filepath.Join(ticketRoot, "done", "d.md"),
		"---\ntitle: D\nstatus: done\nproject_label: CompletedLabel\n---\n")
	featureWriteFile(t, filepath.Join(ticketRoot, "old", "o.md"),
		"---\ntitle: O\nstatus: done\nproject_label: ArchivedLabel\n---\n")
	featureWriteFile(t, filepath.Join(ticketRoot, "quick-requests", "q.md"),
		"---\ntitle: Q\nstatus: in_progress\nproject_label: QuickLabel\n---\n")

	state := &appState{
		dataPath: dbPath, ticketRoot: ticketRoot,
		workspaces: []workspace{{ID: "active", Name: "Active", Slug: "active"}},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Text(gui.TextCfg{Text: "Tickets"}) })
		},
	})
	w.TestRender(nil)
	state.openTicketLabelEditor(w, workspace{ID: "active", Name: "Active", Slug: "active"}, ticketfiles.Ticket{Name: "a.md", Title: "A"})
	current := gui.State[appState](w)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current = gui.State[appState](w)
		if !current.labelEditor.loading {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if current.labelEditor.loading || current.labelEditor.err != nil {
		t.Fatalf("label editor: %+v", current.labelEditor)
	}
	seen := map[string]bool{}
	for _, option := range current.labelEditor.options {
		seen[option.Label] = true
	}
	for _, want := range []string{"ActiveLabel", "CompletedLabel", "ArchivedLabel"} {
		if !seen[want] {
			t.Fatalf("missing label %q in %+v", want, current.labelEditor.options)
		}
	}
	if seen["QuickLabel"] || seen["Quick Requests"] {
		t.Fatalf("non-regular workspace contributed labels: %+v", current.labelEditor.options)
	}
}

func TestWorkspaceToolbarGroupsCreateAndLabelsDangerDeleteAndEdit(t *testing.T) {
	state := &appState{
		selectedWorkspace: "ws1",
		workspaces:        []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return workspaceTicketToolbar(win, gui.State[appState](win))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	layout := w.TestRender(nil)
	ids := layoutRowChildIDs(layout, "delete-workspace")
	want := []string{"workspace-create-menu", "delete-workspace", "rename-workspace"}
	if strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Fatalf("toolbar order: %v want %v", ids, want)
	}

	deleteIDs := w.ResolveID("delete-workspace")
	if len(deleteIDs) == 0 {
		t.Fatal("delete workspace button missing")
	}
	deleteButton, ok := layout.FindByID(deleteIDs[0])
	if !ok || deleteButton.Shape == nil {
		t.Fatal("delete workspace layout missing")
	}
	if !deleteButton.Shape.Color.Eq(torOSDangerFace) || !deleteButton.Shape.ColorBorder.Eq(torOSDangerEdge) {
		t.Fatalf("delete workspace fill = %+v border = %+v, want danger face %+v border %+v", deleteButton.Shape.Color, deleteButton.Shape.ColorBorder, torOSDangerFace, torOSDangerEdge)
	}
	if !layoutHasResourceContaining(deleteButton, "M3 4h10") || !portsTestHasText(deleteButton, "Delete workspace…") {
		t.Fatalf("delete workspace button missing trash icon or label: %+v", deleteButton.Shape)
	}
	assertIconTint(t, deleteButton, appButtonTextColor(), "delete workspace")

	renameIDs := w.ResolveID("rename-workspace")
	if len(renameIDs) == 0 {
		t.Fatal("edit workspace button missing")
	}
	editButton, ok := layout.FindByID(renameIDs[0])
	if !ok || editButton.Shape == nil {
		t.Fatal("edit workspace layout missing")
	}
	if !layoutHasResourceContaining(editButton, "M10.8 2.2l3 3L6 13l-3.5.5L3 10l7.8-7.8Z") || !portsTestHasText(editButton, "Edit") {
		t.Fatalf("edit workspace button missing pencil icon or label: %+v", editButton.Shape)
	}
	assertIconTint(t, editButton, appButtonTextColor(), "edit workspace")

	// The two creation actions live together in the Create popover menu,
	// using the shared Tools-style inline trigger with a trailing chevron.
	buttonIDs := w.ResolveID("workspace-create-menu-button")
	if len(buttonIDs) == 0 {
		t.Fatalf("create menu button missing: %v", w.EffectiveIDs())
	}
	createButton, ok := layout.FindByID(buttonIDs[0])
	if !ok || createButton.Shape == nil {
		t.Fatal("create menu button layout missing")
	}
	if createButton.Shape.SizeBorder != 1 || createButton.Shape.Radius != appButtonCornerRadius {
		t.Fatalf("create menu button chrome = edge %g radius %g, want inline hairline %g/%g",
			createButton.Shape.SizeBorder, createButton.Shape.Radius, float32(1), appButtonCornerRadius)
	}
	if !createButton.Shape.ColorBorder.Eq(torOSPrimaryEdge) {
		t.Fatalf("create menu button border = %+v, want primary perimeter %+v", createButton.Shape.ColorBorder, torOSPrimaryEdge)
	}
	if !createButton.Shape.Color.Eq(torOSPrimaryFace) {
		t.Fatalf("create menu button fill = %+v, want primary face %+v", createButton.Shape.Color, torOSPrimaryFace)
	}
	assertIconTint(t, createButton, appButtonTextColor(), "create workspace menu")
	if !layoutHasResourceContaining(createButton, "M4 6l4 4 4-4") {
		t.Fatal("create workspace menu button is missing its down chevron")
	}
	if err := w.TestClick(buttonIDs[0]); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	if !portsTestHasText(layout, "Create ticket…") || !portsTestHasText(layout, "Create multiple tickets…") {
		t.Fatal("create menu does not group both creation actions")
	}
	if ids := layoutRowChildIDs(layout, "delete-workspace"); strings.Join(ids, ",") != strings.Join(want, ",") {
		t.Fatalf("toolbar order changed after opening menu: %v", ids)
	}
	if err := w.TestClick(w.ResolveID("new-ticket")[0]); err != nil {
		t.Fatal(err)
	}
	if !gui.State[appState](w).create.open {
		t.Fatal("choosing Create ticket from the menu did not open the create dialog")
	}

	// Confirm button carries the shared trash SVG alongside its label.
	state.workspaceDelete = workspaceDeleteState{open: true, step: 2, workspace: workspace{ID: "ws1", Name: "Alpha", Slug: "alpha"}}
	footerLayout := w.TestRender(func(win *gui.Window) gui.View {
		return gui.Row(gui.ContainerCfg{Content: workspaceDeleteModalConfig(win).Footer})
	})
	confirmID := ""
	for _, id := range w.ResolveID("workspace-delete-confirm-button") {
		confirmID = id
	}
	if confirmID == "" {
		t.Fatal("confirm button missing")
	}
	button, ok := footerLayout.FindByID(confirmID)
	if !ok {
		t.Fatalf("confirm button layout missing for %q", confirmID)
	}
	if !layoutHasResourceContaining(button, "M3 4h10") {
		t.Fatalf("confirm button is missing the shared trash SVG icon: %+v", button.Shape)
	}
	assertIconTint(t, button, appButtonTextColor(), "delete workspace confirm")
}

func layoutRowChildIDs(layout *gui.Layout, targetID string) []string {
	if layout == nil {
		return nil
	}
	for index := range layout.Children {
		if layout.Children[index].Shape != nil && layout.Children[index].Shape.ID == targetID {
			ids := make([]string, 0, len(layout.Children))
			for childIndex := range layout.Children {
				ids = append(ids, layoutBranchWidgetIDs(&layout.Children[childIndex])...)
			}
			return ids
		}
	}
	for index := range layout.Children {
		if ids := layoutRowChildIDs(&layout.Children[index], targetID); ids != nil {
			return ids
		}
	}
	return nil
}

// layoutBranchWidgetIDs returns the first ID-bearing shape in a branch,
// looking through an ID-less layout wrapper such as the raised frame
// around the Create menu button.
func layoutBranchWidgetIDs(layout *gui.Layout) []string {
	if layout == nil {
		return nil
	}
	if layout.Shape != nil && layout.Shape.ID != "" {
		return []string{layout.Shape.ID}
	}
	var ids []string
	for index := range layout.Children {
		ids = append(ids, layoutBranchWidgetIDs(&layout.Children[index])...)
	}
	return ids
}

func TestWorkspaceCreateMenuKeepsKeyboardMenuNavigation(t *testing.T) {
	state := &appState{
		selectedWorkspace: "ws1",
		workspaces:        []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return workspaceTicketToolbar(win, gui.State[appState](win))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	layout := w.TestRender(nil)
	buttonIDs := w.ResolveID("workspace-create-menu-button")
	if len(buttonIDs) == 0 {
		t.Fatal("create menu button missing")
	}
	if err := w.TestKey(buttonIDs[0], gui.KeyEnter, gui.ModNone); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	popupID := gui.ScopeID("workspace-create-menu", "popup")
	popup, ok := layout.FindByID(popupID)
	if !ok || popup.Shape == nil {
		t.Fatalf("create menu popup missing after Enter key: %v", w.EffectiveIDs())
	}
	if popup.Shape.A11YRole != gui.AccessRoleGroup {
		t.Fatalf("create menu role = %v, want popover group", popup.Shape.A11YRole)
	}
	if !strings.HasPrefix(w.FocusID(), popupID) {
		t.Fatalf("focus after opening create menu = %q, want inside %q", w.FocusID(), popupID)
	}
	if err := w.TestKey(w.FocusID(), gui.KeyEscape, gui.ModNone); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	if _, ok := layout.FindByID(popupID); ok {
		t.Fatal("create menu stayed open after Escape")
	}
}

func layoutHasResourceContaining(layout *gui.Layout, text string) bool {
	if layout == nil {
		return false
	}
	if layout.Shape != nil && strings.Contains(layout.Shape.Resource, text) {
		return true
	}
	for index := range layout.Children {
		if layoutHasResourceContaining(&layout.Children[index], text) {
			return true
		}
	}
	return false
}

type featureSVGParser struct{}

func (featureSVGParser) ParseSvg(string) (*gui.SvgParsed, error) {
	return &gui.SvgParsed{Width: 16, Height: 16}, nil
}
func (featureSVGParser) ParseSvgFile(string) (*gui.SvgParsed, error) {
	return &gui.SvgParsed{Width: 16, Height: 16}, nil
}
func (featureSVGParser) ParseSvgDimensions(string) (float32, float32, error) {
	return 16, 16, nil
}
func (featureSVGParser) Tessellate(*gui.SvgParsed, float32) []gui.TessellatedPath {
	return nil
}

func TestAppModalSizesAndLabelModalUsesDisabledCurrentInput(t *testing.T) {
	for _, tc := range []struct {
		name         string
		options      appModalOptions
		wantW, wantH float32
	}{
		{"small default", appModalOptions{Size: appModalSizeSmall}, 480, 0},
		{"small fixed height", appModalOptions{Size: appModalSizeSmall, Height: 260}, 480, 260},
		{"medium", appModalOptions{Size: appModalSizeMedium}, 600, 0},
		{"large", appModalOptions{Size: appModalSizeLarge}, 760, 0},
		{"extra large", appModalOptions{Size: appModalSizeExtraLarge}, 880, 0},
		{"large fixed height", appModalOptions{Size: appModalSizeLarge, Height: 520}, 760, 520},
		{"unspecified fallback", appModalOptions{}, 600, 0},
	} {
		gotW, gotH := tc.options.dimensions()
		if gotW != tc.wantW || gotH != tc.wantH {
			t.Fatalf("%s: dimensions = %vx%v, want %vx%v", tc.name, gotW, gotH, tc.wantW, tc.wantH)
		}
	}
	if appModalSizeExtraLarge.width <= appModalSizeLarge.width {
		t.Fatal("extra-large modal should leave create workflows more horizontal room than large")
	}

	state := &appState{labelEditor: labelEditorState{open: true, current: "Initiative"}}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return gui.Column(gui.ContainerCfg{Content: ticketLabelModalConfig(win).Body})
			})
		},
	})
	layout := w.TestRender(nil)
	ids := w.ResolveID("ticket-label-current")
	if len(ids) == 0 {
		t.Fatal("current label input missing")
	}
	current, ok := layout.FindByID(ids[0])
	if !ok || current.Shape == nil || !current.Shape.Disabled {
		t.Fatalf("current label input should be present and disabled: ok=%v shape=%+v", ok, current)
	}
	var findLeaf func(*gui.Layout, string) bool
	findLeaf = func(l *gui.Layout, id string) bool {
		if l == nil {
			return false
		}
		if l.Shape != nil && l.Shape.ID == id {
			return true
		}
		for i := range l.Children {
			if findLeaf(&l.Children[i], id) {
				return true
			}
		}
		return false
	}
	if findLeaf(layout, "ticket-label-pending") || findLeaf(layout, "ticket-label-current-empty") {
		t.Fatal("label modal still renders redundant current/selected label text")
	}
}
