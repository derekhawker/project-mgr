package ui

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	changereview "github.com/derekhawker/project-mgr/project-manager-go/internal/changereview"
	"github.com/go-gui-org/go-gui/gui"
)

type changeReviewFixture struct {
	appData  string
	dbPath   string
	repo1    string
	repo2    string
	worktree string
	ticket   string
}

func reviewTestGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com",
		"GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func initReviewTestRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	reviewTestGit(t, dir, "init", "-b", "main")
	reviewTestGit(t, dir, "config", "user.name", "Test")
	reviewTestGit(t, dir, "config", "user.email", "test@example.com")
}

func writeChangeReviewTestFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func setupChangeReviewFixture(t *testing.T) changeReviewFixture {
	t.Helper()
	tmp := t.TempDir()
	f := changeReviewFixture{
		appData:  filepath.Join(tmp, "appdata"),
		repo1:    filepath.Join(tmp, "repo1"),
		repo2:    filepath.Join(tmp, "repo2"),
		worktree: filepath.Join(tmp, "wt1"),
	}
	f.dbPath = filepath.Join(f.appData, "management.sqlite")
	initReviewTestRepo(t, f.repo1)
	writeChangeReviewTestFile(t, f.repo1, "README.md", "base\n")
	writeChangeReviewTestFile(t, f.repo1, "old.txt", "rename me\n")
	writeChangeReviewTestFile(t, f.repo1, "delete.txt", "bye\n")
	reviewTestGit(t, f.repo1, "add", "-A")
	reviewTestGit(t, f.repo1, "commit", "-m", "base")
	reviewTestGit(t, f.repo1, "worktree", "add", "-b", "ticket/foo", f.worktree, "main")
	writeChangeReviewTestFile(t, f.worktree, "README.md", "base\nbranch\n")
	if err := os.Rename(filepath.Join(f.worktree, "old.txt"), filepath.Join(f.worktree, "renamed.txt")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(f.worktree, "delete.txt")); err != nil {
		t.Fatal(err)
	}
	writeChangeReviewTestFile(t, f.worktree, "docs/new.md", "new doc\n")
	reviewTestGit(t, f.worktree, "add", "-A")
	reviewTestGit(t, f.worktree, "commit", "-m", "branch changes")
	writeChangeReviewTestFile(t, f.worktree, "README.md", "base\nbranch\nwork\n")
	writeChangeReviewTestFile(t, f.worktree, "scratch.tmp", "scratch\n")

	initReviewTestRepo(t, f.repo2)
	writeChangeReviewTestFile(t, f.repo2, "app.go", "package main\n")
	reviewTestGit(t, f.repo2, "add", "-A")
	reviewTestGit(t, f.repo2, "commit", "-m", "base")
	writeChangeReviewTestFile(t, f.repo2, "app.go", "package main\n// work\n")
	writeChangeReviewTestFile(t, f.repo2, "new.txt", "untracked\n")
	writeChangeReviewTestFile(t, f.repo2, "staged.txt", "staged\n")
	reviewTestGit(t, f.repo2, "add", "staged.txt")

	ticketDir := filepath.Join(f.appData, "workspace-tickets", "ws-slug")
	if err := os.MkdirAll(ticketDir, 0700); err != nil {
		t.Fatal(err)
	}
	f.ticket = "ticket.md"
	ticket := "---\ntitle: Review fixture\nstatus: in_progress\nworktree_path: \"" + f.worktree + "\"\nworktree_branch: \"ticket/foo\"\n---\nBody\n"
	if err := os.WriteFile(filepath.Join(ticketDir, f.ticket), []byte(ticket), 0600); err != nil {
		t.Fatal(err)
	}

	db, err := sql.Open("sqlite", f.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range []string{
		`CREATE TABLE workspaces (id TEXT PRIMARY KEY, name TEXT, slug TEXT, home_path TEXT, kind TEXT, status TEXT, created_at INTEGER, completed_at INTEGER)`,
		`CREATE TABLE repository_catalog (id TEXT PRIMARY KEY, name TEXT, repository_path TEXT, repository_identity TEXT, purpose TEXT, purpose_status TEXT, created_at INTEGER, updated_at INTEGER)`,
		`CREATE TABLE workspace_repositories (workspace_id TEXT, repository_id TEXT, checkout_path TEXT, checkout_mode TEXT, branch TEXT, verification_status TEXT, created_at INTEGER, PRIMARY KEY (workspace_id, repository_id))`,
		`INSERT INTO workspaces VALUES ('ws1', 'Workspace One', 'ws-slug', '/tmp/ws1', 'regular', 'active', 1, NULL)`,
		`INSERT INTO repository_catalog VALUES ('r1', 'Repo One', '` + f.repo1 + `', 'id1', NULL, 'unavailable', 1, 1)`,
		`INSERT INTO repository_catalog VALUES ('r2', 'Repo Two', '` + f.repo2 + `', 'id2', NULL, 'unavailable', 1, 1)`,
		`INSERT INTO workspace_repositories VALUES ('ws1', 'r1', '` + f.repo1 + `', 'existing', 'main', 'verified', 1)`,
		`INSERT INTO workspace_repositories VALUES ('ws1', 'r2', '` + f.repo2 + `', 'existing', 'main', 'verified', 1)`,
	} {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("sql %q: %v", statement, err)
		}
	}
	return f
}

func findChangeReviewTestFile(repos []changereview.ReviewRepository, repoID, source, path string) *changereview.ReviewFile {
	for i := range repos {
		if repos[i].RepositoryID != repoID {
			continue
		}
		for j := range repos[i].Files {
			file := &repos[i].Files[j]
			if file.Path == path && (source == "" || file.ChangeSource == source) {
				return file
			}
		}
	}
	return nil
}

func changeReviewTestOverride(category changereview.ReviewLayer) *changereview.ReviewLayer {
	return &category
}

func TestChangeReviewMultiRepositoryRulesAndStatuses(t *testing.T) {
	f := setupChangeReviewFixture(t)
	repos, err := changereview.LoadChangeReview(f.dbPath, f.appData, "ws1", f.ticket)
	if err != nil {
		t.Fatal(err)
	}
	if len(repos) != 2 || repos[0].RepositoryID != "r1" || repos[1].RepositoryID != "r2" {
		t.Fatalf("repositories: %+v", repos)
	}
	if repos[0].Name != "Repo One" || repos[0].Path != f.worktree {
		t.Fatalf("repo1 context: name=%q path=%q want path %q", repos[0].Name, repos[0].Path, f.worktree)
	}
	if repos[1].Path != f.repo2 {
		t.Fatalf("repo2 should review its checkout path, got %q", repos[1].Path)
	}
	for _, want := range []struct{ source, path, status, detail, oldPath, diffText string }{
		{"branch", "README.md", "M", "Committed modification", "", "branch"},
		{"branch", "renamed.txt", "R", "Committed rename from old.txt", "old.txt", "rename from old.txt"},
		{"branch", "delete.txt", "D", "Committed deletion", "", "delete.txt"},
		{"branch", "docs/new.md", "A", "Committed new file", "", "new doc"},
		{"workingTree", "README.md", "M", "Unstaged modification", "", "work"},
		{"workingTree", "scratch.tmp", "untracked", "Untracked file", "", "scratch"},
	} {
		file := findChangeReviewTestFile(repos, "r1", want.source, want.path)
		if file == nil {
			t.Fatalf("missing r1 %s %s", want.source, want.path)
		}
		if file.Status != want.status || file.StatusDetail != want.detail || file.OldPath != want.oldPath {
			t.Fatalf("%s %s: status=%q detail=%q oldPath=%q want %q %q %q", want.source, want.path, file.Status, file.StatusDetail, file.OldPath, want.status, want.detail, want.oldPath)
		}
		if file.Diff == nil || *file.Diff == "" || file.DiffError != nil || !strings.Contains(*file.Diff, want.diffText) {
			t.Fatalf("%s %s diff missing %q: err=%v diff=%v", want.source, want.path, want.diffText, file.DiffError, file.Diff)
		}
	}
	appFile := findChangeReviewTestFile(repos, "r2", "workingTree", "app.go")
	if appFile == nil || appFile.Status != "M" || appFile.StatusDetail != "Unstaged modification" {
		t.Fatalf("repo2 app.go: %+v", appFile)
	}
	untracked2 := findChangeReviewTestFile(repos, "r2", "workingTree", "new.txt")
	if untracked2 == nil || untracked2.Status != "untracked" {
		t.Fatalf("repo2 new.txt: %+v", untracked2)
	}
	staged2 := findChangeReviewTestFile(repos, "r2", "workingTree", "staged.txt")
	if staged2 == nil || staged2.Status != "A" || staged2.StatusDetail != "Staged new file" {
		t.Fatalf("repo2 staged.txt: %+v", staged2)
	}
	for _, raw := range []struct{ xy, status, detail string }{
		{"UU", "conflicted", "Merge conflict"},
		{"MM", "M", "Staged and unstaged changes"},
		{" D", "D", "Unstaged deletion"},
	} {
		status, detail := changereview.ClassifyWorkingStatus(raw.xy)
		if status != raw.status || detail != raw.detail {
			t.Fatalf("classifyWorkingStatus(%q) = %q %q, want %q %q", raw.xy, status, detail, raw.status, raw.detail)
		}
	}

	// Escaped patterns generated from literal filenames must compile and match literally.
	pattern := reviewRulePatternForTarget("weird[1]*.go", "file")
	if _, err := changereview.CompilePathPattern(pattern); err != nil {
		t.Fatalf("escaped pattern %q: %v", pattern, err)
	}
	if !changereview.PathPatternMatches(pattern, "weird[1]*.go") || changereview.PathPatternMatches(pattern, "weird1x.go") {
		t.Fatalf("escaped pattern %q did not match literally", pattern)
	}
	dirPattern := reviewRulePatternForTarget("docs[old]", "directory")
	if !changereview.PathPatternMatches(dirPattern, "docs[old]/a.md") || changereview.PathPatternMatches(dirPattern, "docs/old/a.md") {
		t.Fatalf("directory pattern %q did not match literally", dirPattern)
	}

	// A custom rule outranks a saved legacy override and baseline classification.
	if _, err := changereview.OverrideSetForWorkspace(f.dbPath, f.appData, "ws1", "r1", "docs/new.md", "file", changeReviewTestOverride(changereview.LayerDocs)); err != nil {
		t.Fatal(err)
	}
	if _, err := changereview.OverrideSetForWorkspace(f.dbPath, f.appData, "ws1", "r1", "scratch.tmp", "file", changeReviewTestOverride(changereview.LayerDocs)); err != nil {
		t.Fatal(err)
	}
	rules := []changereview.PathPatternRule{
		{ID: "rule-docs", Pattern: "docs/**", CategoryID: changereview.LayerConfigCi},
		{ID: "rule-go", RepositoryID: "r1", Pattern: "**/*.go", CategoryID: changereview.LayerDocs},
	}
	if _, err := changereview.DecodeStoredPathRules([]byte(`{"schemaVersion":1,"workspaceId":"ws1","rules":[],"unexpected":true}`)); err == nil {
		t.Fatal("expected unknown path-rule field to be rejected")
	}
	if _, err := changereview.DecodeStoredPathRules([]byte(`{"schemaVersion":1,"workspaceId":"ws1","rules":[],"rules":[]}`)); err == nil {
		t.Fatal("expected duplicate path-rule field to be rejected")
	}
	if err := changereview.SaveWorkspacePathRules(f.dbPath, f.appData, "ws1", rules); err != nil {
		t.Fatal(err)
	}
	loadedRules, err := changereview.LoadPathRules(f.appData, "ws1")
	if err != nil || len(loadedRules) != 2 || loadedRules[0].ID != "rule-docs" {
		t.Fatalf("loaded path rules: %+v err=%v", loadedRules, err)
	}
	compiled, err := changereview.CompilePathRules(loadedRules)
	if err != nil {
		t.Fatal(err)
	}
	if got := changereview.ClassifyLayersWithPathRules("docs/new.md", "", nil, false, "r1", nil, nil, compiled); len(got) != 1 || got[0] != changereview.LayerConfigCi {
		t.Fatalf("custom rule classification: %v", got)
	}
	loadedOverrides, err := changereview.LoadOverrides(f.appData, "ws1")
	if err != nil {
		t.Fatal(err)
	}
	if got := changereview.ClassifyLayersWithPathRules("scratch.tmp", "", nil, false, "r1", loadedOverrides, nil, compiled); len(got) != 1 || got[0] != changereview.LayerDocs {
		t.Fatalf("legacy override should outrank baseline classification: %v", got)
	}
	if got := changereview.ClassifyLayersWithPathRules("app.go", "", nil, false, "r1", nil, nil, compiled); len(got) != 1 || got[0] != changereview.LayerDocs {
		t.Fatalf("repo-scoped custom rule classification: %v", got)
	}
	if got := changereview.ClassifyLayersWithPathRules("app.go", "", nil, false, "r2", nil, nil, compiled); len(got) != 1 || got[0] != changereview.LayerSourceCode {
		t.Fatalf("other repo baseline classification: %v", got)
	}
	if err := changereview.SaveWorkspacePathRules(f.dbPath, f.appData, "ws1", []changereview.PathPatternRule{{ID: "bad", Pattern: "docs/**", RepositoryID: "missing", CategoryID: changereview.LayerDocs}}); err == nil {
		t.Fatal("expected unverified repository validation error")
	}
	if err := changereview.SaveWorkspacePathRules(f.dbPath, f.appData, "ws1", []changereview.PathPatternRule{{ID: "bad", Pattern: "[open", CategoryID: changereview.LayerDocs}}); err == nil {
		t.Fatal("expected invalid pattern validation error")
	}
	repos, err = changereview.LoadChangeReview(f.dbPath, f.appData, "ws1", f.ticket)
	if err != nil {
		t.Fatal(err)
	}
	docFile := findChangeReviewTestFile(repos, "r1", "branch", "docs/new.md")
	if docFile == nil || len(docFile.Layers) == 0 || docFile.Layers[0] != changereview.LayerConfigCi {
		t.Fatalf("loaded docs/new.md branch layers: %+v", docFile)
	}
	readme := findChangeReviewTestFile(repos, "r1", "branch", "README.md")
	if readme == nil || len(readme.Layers) == 0 || readme.Layers[0] != changereview.LayerDocs {
		t.Fatalf("loaded README.md branch layers: %+v", readme)
	}
	scratch := findChangeReviewTestFile(repos, "r1", "workingTree", "scratch.tmp")
	if scratch == nil || len(scratch.Layers) == 0 || scratch.Layers[0] != changereview.LayerDocs {
		t.Fatalf("loaded scratch.tmp override layers: %+v", scratch)
	}

	// Viewed state is tracked per repository; full context works for both repos.
	if _, err := changereview.SetTicketFileViewed(f.dbPath, f.appData, "ws1", f.ticket, "r2", "app.go", true); err != nil {
		t.Fatal(err)
	}
	repos, err = changereview.LoadChangeReview(f.dbPath, f.appData, "ws1", f.ticket)
	if err != nil {
		t.Fatal(err)
	}
	if file := findChangeReviewTestFile(repos, "r2", "workingTree", "app.go"); file == nil || !file.Viewed {
		t.Fatalf("repo2 app.go viewed=%v", file)
	}
	if file := findChangeReviewTestFile(repos, "r1", "branch", "README.md"); file == nil || file.Viewed {
		t.Fatal("repo1 README should not be viewed")
	}
	full1, err := changereview.FullDiffForTicket(f.dbPath, f.appData, "ws1", f.ticket, "r1", "README.md", "", "branch")
	if err != nil || !strings.Contains(full1, "branch") || strings.Contains(full1, "+work") {
		t.Fatalf("full diff repo1 branch: err=%v text=%q", err, full1)
	}
	fullWorking, err := changereview.FullDiffForTicket(f.dbPath, f.appData, "ws1", f.ticket, "r1", "README.md", "", "workingTree")
	if err != nil || !strings.Contains(fullWorking, "+work") || fullWorking == full1 {
		t.Fatalf("full diff repo1 working tree: err=%v text=%q", err, fullWorking)
	}
	full2, err := changereview.FullDiffForTicket(f.dbPath, f.appData, "ws1", f.ticket, "r2", "app.go", "", "workingTree")
	if err != nil || !strings.Contains(full2, "// work") {
		t.Fatalf("full diff repo2: err=%v text=%q", err, full2)
	}

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := changereview.DiscoverChangeReviewRules(canceled, f.dbPath, filepath.Join(f.appData, "workspace-tickets"), f.appData, "ws1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled discovery error: %v", err)
	}
}

func TestChangeReviewHeadlessWorkflow(t *testing.T) {
	f := setupChangeReviewFixture(t)
	repos, err := changereview.LoadChangeReview(f.dbPath, f.appData, "ws1", f.ticket)
	if err != nil {
		t.Fatal(err)
	}
	state := &appState{
		dataPath: f.dbPath,
		work:     workbenchState{WorkspaceID: "ws1", TicketName: f.ticket, ActiveTab: "changeReview", generation: 1},
	}
	state.changeReview = changeReviewState{
		visible: true, loaded: true, visit: 1,
		rulesReady: true, rules: &changereview.StoredRules{SchemaVersion: 4, WorkspaceID: "ws1"},
		expandedLayers: map[changereview.ReviewLayer]bool{}, collapsedFolders: map[string]bool{},
		collapsedLocal: map[string]bool{}, viewedBusy: map[string]bool{},
	}
	state.changeReview.repos = repos
	state.applyChangeReviewRepositories(repos)
	wantLayers := changeReviewDefaultLayers(reviewLayerCounts(repos))
	if len(state.changeReview.selectedLayers) != len(wantLayers) || len(wantLayers) < 3 {
		t.Fatalf("default layers: got %v want %v", state.changeReview.selectedLayers, wantLayers)
	}
	for _, layer := range wantLayers {
		if !state.changeReview.expandedLayers[layer] {
			t.Fatalf("default layer %s not expanded", layer)
		}
	}

	w := gui.NewTestWindow(t, gui.WindowCfg{State: state, Width: 1200, Height: 760, OnInit: func(w *gui.Window) {
		w.SetView(func(w *gui.Window) gui.View {
			s := gui.State[appState](w)
			return s.changeReviewPanel(w, s)
		})
	}})
	w.TestRender(nil)
	for _, id := range []string{"change-review-all-layers", "change-review-progress-bar", "change-review-prev-file", "change-review-next-file", "change-review-next-unviewed", "change-review-diff-scroll", "change-review-search"} {
		if ids := w.ResolveID(id); len(ids) == 0 {
			t.Fatalf("missing UI id %s", id)
		}
	}

	// Selecting a single layer limits visible files; All changes restores every populated layer.
	selectID := stableWidgetID("change-review-layer-select", string(changereview.LayerSourceCode))
	if ids := w.ResolveID(selectID); len(ids) == 0 {
		t.Fatal("source layer button missing")
	} else {
		w.ScrollToView(ids[0])
		w.TestRender(nil)
		if err := w.TestClick(ids[0]); err != nil {
			t.Fatal(err)
		}
	}
	w.TestRender(nil)
	if len(state.changeReview.selectedLayers) != 1 || state.changeReview.selectedLayers[0] != changereview.LayerSourceCode {
		t.Fatalf("select source layer: %v", state.changeReview.selectedLayers)
	}
	allIDs := w.ResolveID("change-review-all-layers")
	if err := w.TestClick(allIDs[0]); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	if len(state.changeReview.selectedLayers) != len(wantLayers) {
		t.Fatalf("all changes layers: got %v want %v", state.changeReview.selectedLayers, wantLayers)
	}

	// Search ignores hidden layers and shows matching files across layers.
	state.changeReview.selectedLayers = []changereview.ReviewLayer{changereview.LayerSourceCode}
	state.changeReview.search = "scratch"
	w.TestRender(nil)
	if entries := state.changeReview.visibleEntries(); len(entries) != 1 || entries[0].File.Path != "scratch.tmp" {
		t.Fatalf("search entries: %+v", entries)
	}
	if len(w.ResolveID("change-review-search-scope")) == 0 || len(w.ResolveID("change-review-search-empty")) != 0 {
		t.Fatal("search scope UI missing or misleading")
	}
	state.changeReview.search = ""
	state.changeReview.selectedLayers = wantLayers
	state.changeReview.lastSelectionKey = reviewLayerListKey(wantLayers)
	w.TestRender(nil)

	// Open the rule editor from a category choice, inspect live preview, save and undo.
	state.openChangeReviewRuleEditor(w, "r1", "scratch.tmp", "file", changereview.LayerDocs)
	w.TestRender(nil)
	if state.changeReview.ruleEditor == nil || !state.changeReview.ruleEditor.open {
		t.Fatal("rule editor did not open")
	}
	for _, id := range []string{"change-review-rule-modal", "change-review-rule-pattern", "change-review-rule-category", "change-review-rule-repo", "change-review-rule-preview-summary", "change-review-rule-wildcards", "change-review-rule-matches-title"} {
		if ids := w.ResolveID(id); len(ids) == 0 {
			t.Fatalf("rule editor missing %s", id)
		}
	}
	if len(w.ResolveID("change-review-rule-target-warning")) != 0 {
		t.Fatal("unexpected target warning for default pattern")
	}
	state.changeReview.ruleEditor.pattern = "docs/**"
	w.TestRender(nil)
	if len(w.ResolveID("change-review-rule-target-warning")) == 0 || len(w.ResolveID("change-review-rule-matches-title")) == 0 {
		t.Fatal("live rule preview did not update for docs/**")
	}
	state.changeReview.ruleEditor.pattern = "scratch.tmp"
	w.TestRender(nil)
	saveID := w.ResolveID("change-review-rule-save")
	if len(saveID) == 0 {
		t.Fatal("save button missing")
	}
	if err := w.TestClick(saveID[0]); err != nil {
		t.Fatalf("click save: %v", err)
	}
	waitChangeReview := func(done func() bool) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for !done() && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
			w.PumpFrame()
			w.TestRender(nil)
		}
		if !done() {
			t.Fatal("Change Review async action did not finish")
		}
	}
	waitChangeReview(func() bool {
		return !state.changeReview.ruleBusy && state.changeReview.ruleEditor == nil
	})
	if len(state.changeReview.pathRules) != 1 || state.changeReview.pathRules[0].Pattern != "scratch.tmp" {
		t.Fatalf("saved rules: %+v", state.changeReview.pathRules)
	}
	if state.changeReview.ruleUndo == nil || state.changeReview.ruleNotice == "" {
		t.Fatalf("undo/notice missing: undo=%+v notice=%q", state.changeReview.ruleUndo, state.changeReview.ruleNotice)
	}
	targetFile := findChangeReviewTestFile(state.changeReview.repos, "r1", "workingTree", "scratch.tmp")
	if targetFile == nil || len(targetFile.Layers) == 0 || targetFile.Layers[0] != changereview.LayerDocs {
		t.Fatalf("saved rule was not applied to scratch.tmp: %+v", targetFile)
	}
	if !strings.Contains(state.changeReview.selected, "scratch.tmp") {
		t.Fatalf("target file not selected after save: %q", state.changeReview.selected)
	}
	w.TestRender(nil)
	undoID := w.ResolveID("change-review-rule-undo")
	if len(undoID) == 0 {
		t.Fatal("undo button missing after save")
	}
	if err := w.TestClick(undoID[0]); err != nil {
		t.Fatalf("click undo: %v", err)
	}
	waitChangeReview(func() bool { return !state.changeReview.ruleBusy && len(state.changeReview.pathRules) == 0 })
	targetFile = findChangeReviewTestFile(state.changeReview.repos, "r1", "workingTree", "scratch.tmp")
	if targetFile == nil || len(targetFile.Layers) == 0 || targetFile.Layers[0] != changereview.LayerOtherChanges {
		t.Fatalf("undo did not restore scratch.tmp category: %+v", targetFile)
	}

	// Next unviewed skips viewed files, including when no file is selected yet.
	state.changeReview.setSelectedFileKey("")
	entries := state.changeReview.visibleEntries()
	if len(entries) < 2 {
		t.Fatalf("fixture needs at least two visible files: %d", len(entries))
	}
	state.changeReview.repos[entries[0].RepoIndex].Files[entries[0].FileIndex].Viewed = true
	state.stepChangeReviewFile(w, 1, true)
	if state.changeReview.selected != entries[1].Key {
		t.Fatalf("next unviewed selected %q, want %q", state.changeReview.selected, entries[1].Key)
	}
	state.changeReview.repos[entries[0].RepoIndex].Files[entries[0].FileIndex].Viewed = false

	// Full-context toggle on the pinned header loads the full file diff.
	state.changeReview.fullContextOn = map[string]bool{}
	state.changeReview.setSelectedFileKey(reviewFileKey("r1", changereview.ReviewFile{Path: "README.md", ChangeSource: "branch"}))
	w.TestRender(nil)
	fullID := stableWidgetID("pinned-file-header-full", state.changeReview.selected)
	ids := w.ResolveID(fullID)
	if len(ids) == 0 {
		t.Fatal("full context button missing")
	}
	if err := w.TestClick(ids[0]); err != nil {
		t.Fatalf("click full context: %v", err)
	}
	fullKey := "r1\x00branch\x00README.md"
	waitChangeReview(func() bool {
		entry := state.changeReview.fullDiff[fullKey]
		return entry != nil && entry.loaded
	})
	if entry := state.changeReview.fullDiff[fullKey]; entry == nil || entry.err != nil || !strings.Contains(entry.text, "branch") || strings.Contains(entry.text, "+work") {
		t.Fatalf("full context entry: %+v", entry)
	}
	if !state.changeReview.fullContextOn[fullKey] {
		t.Fatal("full context toggle did not turn on")
	}
	if state.changeReview.fullContextOn["r1\x00workingTree\x00README.md"] {
		t.Fatal("branch full-context toggle leaked into working-tree entry")
	}

	// A failed rule save reports one dismissible error row without duplicating it.
	rulesDir := filepath.Join(f.appData, "workspace-rules", "ws1")
	rulesBackup := rulesDir + "-backup"
	if err := os.Rename(rulesDir, rulesBackup); err != nil {
		t.Fatalf("prepare blocked rules directory: %v", err)
	}
	if err := os.WriteFile(rulesDir, []byte("not a directory"), 0600); err != nil {
		t.Fatalf("block rules directory: %v", err)
	}
	state.applyChangeReviewPathRules(w, []changereview.PathPatternRule{{
		ID: "rule-save-failure", Pattern: "*.md", CategoryID: changereview.LayerDocs,
	}}, "Rule saved.", nil, "", "")
	waitChangeReview(func() bool { return !state.changeReview.ruleBusy })
	if err := os.Remove(rulesDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(rulesBackup, rulesDir); err != nil {
		t.Fatal(err)
	}
	if state.changeReview.ruleError == "" || state.changeReview.actionError != "" {
		t.Fatalf("failed save notice: ruleError=%q actionError=%q", state.changeReview.ruleError, state.changeReview.actionError)
	}
	state.changeReview.ruleNotice = ""
	state.changeReview.ruleUndo = nil
	state.changeReview.actionNotice = ""
	layout := w.TestRender(nil)
	if ids := w.ResolveID("change-review-rule-error"); len(ids) != 1 {
		t.Fatalf("rule error rows: got %d want 1", len(ids))
	}
	if ids := w.ResolveID("change-review-action-error"); len(ids) != 0 {
		t.Fatalf("duplicate action error rows: got %d", len(ids))
	}
	contentLayout := findChangeReviewTestLayout(layout, "change-review-content")
	overlayLayout := findChangeReviewTestLayout(layout, "change-review-notice-overlay")
	if contentLayout == nil || overlayLayout == nil {
		t.Fatalf("notice overlay/content layout missing: content=%v overlay=%v", contentLayout != nil, overlayLayout != nil)
	}
	if overlayLayout.Shape.Width >= contentLayout.Shape.Width || overlayLayout.Shape.Height >= contentLayout.Shape.Height {
		t.Fatalf("notice overlay covers content: overlay %.0fx%.0f content %.0fx%.0f",
			overlayLayout.Shape.Width, overlayLayout.Shape.Height, contentLayout.Shape.Width, contentLayout.Shape.Height)
	}
	dismissID := w.ResolveID("change-review-notice-dismiss")
	if len(dismissID) == 0 {
		t.Fatal("notice dismiss button missing")
	}
	if err := w.TestClick(dismissID[0]); err != nil {
		t.Fatalf("click dismiss: %v", err)
	}
	w.TestRender(nil)
	if state.changeReview.ruleError != "" || len(w.ResolveID("change-review-rule-error")) != 0 {
		t.Fatalf("rule error survived dismiss: %q", state.changeReview.ruleError)
	}
}

func findChangeReviewTestLayout(layout *gui.Layout, id string) *gui.Layout {
	if layout == nil {
		return nil
	}
	if layout.Shape != nil && layout.Shape.ID == id {
		return layout
	}
	for i := range layout.Children {
		if found := findChangeReviewTestLayout(&layout.Children[i], id); found != nil {
			return found
		}
	}
	return nil
}
