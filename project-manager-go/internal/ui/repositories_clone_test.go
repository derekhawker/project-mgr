package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	repoops "github.com/derekhawker/project-mgr/project-manager-go/internal/repositories"
	"github.com/go-gui-org/go-gui/gui"
)

func TestSoftDeleteRepositoriesIsAtomicAndHidesCatalogRows(t *testing.T) {
	dbPath := featureDB(t)
	featureExec(t, dbPath, `INSERT INTO repository_catalog(id, name, repository_path, repository_identity, created_at, updated_at)
		VALUES ('r1', 'One', '/repos/one', 'id1', 1, 1),
		       ('r2', 'Two', '/repos/two', 'id2', 1, 1)`)
	featureExec(t, dbPath, `INSERT INTO repository_scan_directories(path, created_at, updated_at) VALUES ('/repos', 1, 1)`)
	featureExec(t, dbPath, `INSERT INTO repository_disallowed(repository_id, reason) VALUES ('r1', 'disabled')`)
	featureExec(t, dbPath, `INSERT INTO workspaces(id, name, slug, home_path, kind, status, created_at)
		VALUES ('ws1', 'Workspace', 'workspace', '/home', 'regular', 'active', 1)`)
	featureExec(t, dbPath, `INSERT INTO workspace_repositories(workspace_id, repository_id, checkout_path, checkout_mode, branch, verification_status, source_identity, checkout_identity, default_branch, created_at)
		VALUES ('ws1', 'r1', '/repos/one', 'existing', 'main', 'verified', 'id1', 'id1', 'main', 1)`)

	page, err := readRepositoryPage(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Repositories) != 2 || len(page.Directories) != 1 || len(page.Directories[0].Repositories) != 2 {
		t.Fatalf("initial page: %+v", page)
	}
	if err := softDeleteRepositories(dbPath, nil, 10); err == nil || err.Error() != "select at least one repository to delete" {
		t.Fatalf("empty selection: %v", err)
	}
	// A missing ID later in the transaction must roll back an earlier update.
	if err := softDeleteRepositories(dbPath, []string{"r1", "missing"}, 10); err == nil {
		t.Fatal("expected missing repository error")
	}
	if got := featureQueryString(t, dbPath, `SELECT COALESCE(deleted_at, '') FROM repository_catalog WHERE id = 'r1'`); got != "" {
		t.Fatalf("failed transaction deleted r1: %q", got)
	}
	if err := softDeleteRepositories(dbPath, []string{"r1", "r1"}, 1234); err != nil {
		t.Fatal(err)
	}
	if got := featureQueryString(t, dbPath, `SELECT deleted_at FROM repository_catalog WHERE id = 'r1'`); got != "1234" {
		t.Fatalf("deleted_at: %q", got)
	}
	page, err = readRepositoryPage(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Repositories) != 1 || page.Repositories[0].ID != "r2" || len(page.Directories[0].Repositories) != 1 {
		t.Fatalf("page after soft delete: %+v", page)
	}
	if got := featureQueryString(t, dbPath, `SELECT COUNT(*) FROM workspace_repositories WHERE repository_id = 'r1'`); got != "1" {
		t.Fatalf("workspace association removed: %q", got)
	}
	if deleted, err := repoops.RepositoryIsSoftDeleted(dbPath, "/repos/one"); err != nil || !deleted {
		t.Fatalf("repositoryIsSoftDeleted: %v, %v", deleted, err)
	}
	if deleted, err := repoops.RepositoryIsSoftDeleted(dbPath, "/repos/two"); err != nil || deleted {
		t.Fatalf("repositoryIsSoftDeleted r2: %v, %v", deleted, err)
	}
	if disallowed, err := repoops.RepositoryIsDisallowedByPath(dbPath, "/repos/one"); err != nil || disallowed {
		t.Fatalf("soft-deleted repository should not remain disallowed: %v, %v", disallowed, err)
	}
}

func TestRepositoryLocationFromURLAndTitle(t *testing.T) {
	valid := []struct {
		url, org, repo string
	}{
		{"https://github.com/example/my-repo.git", "example", "my-repo"},
		{"git@github.com:example/my_repo.git", "example", "my_repo"},
		{"ssh://git@github.com/example/repo", "example", "repo"},
		{"https://github.com/example/repo/?tab=readme#top", "example", "repo"},
		{"  https://github.com/example/repo  ", "example", "repo"},
	}
	for _, item := range valid {
		org, repo, err := repoops.RepositoryLocationFromURL(item.url)
		if err != nil || org != item.org || repo != item.repo {
			t.Fatalf("%q: got %q/%q, %v", item.url, org, repo, err)
		}
	}
	for _, invalid := range []string{
		"", "https://github.com/example", "https://github.com/../repo",
		"https://github.com/example/.git", "https://github.com/exa\\mple/repo",
		"https://github.com/example/re\npo", "https://github.com/example/repo\x00",
	} {
		if _, _, err := repoops.RepositoryLocationFromURL(invalid); err == nil {
			t.Fatalf("expected invalid URL error for %q", invalid)
		}
	}
	if title := repoops.WorkspaceTitleFromGitURL("https://github.com/example/my-repo.git"); title != "My Repo" {
		t.Fatalf("workspace title: %q", title)
	}
	if title := repoops.WorkspaceTitleFromGitURL("https://github.com/example"); title != "" {
		t.Fatalf("invalid URL title: %q", title)
	}
}

func TestCloneEnvironmentRemovesTokensAndOverridesPrompt(t *testing.T) {
	got := repoops.CloneEnvironment([]string{
		"PATH=/usr/bin", "GH_TOKEN=secret", "GITHUB_TOKEN=secret2",
		"GH_ENTERPRISE_TOKEN=secret3", "GITHUB_ENTERPRISE_TOKEN=secret4",
		"GH_PROMPT_DISABLED=0", "HOME=/home/test",
	})
	joined := strings.Join(got, "\n")
	for _, removed := range []string{"GH_TOKEN=", "GITHUB_TOKEN=", "GH_ENTERPRISE_TOKEN=", "GITHUB_ENTERPRISE_TOKEN="} {
		if strings.Contains(joined, removed) {
			t.Fatalf("clone environment retained %s: %q", removed, joined)
		}
	}
	if strings.Count(joined, "GH_PROMPT_DISABLED=") != 1 || !strings.Contains(joined, "GH_PROMPT_DISABLED=1") {
		t.Fatalf("GH_PROMPT_DISABLED not normalized: %q", joined)
	}
	if !strings.Contains(joined, "PATH=/usr/bin") || !strings.Contains(joined, "HOME=/home/test") {
		t.Fatalf("clone environment dropped unrelated variables: %q", joined)
	}
}

func TestCloneWithGitHubCLIReportsStderrOnly(t *testing.T) {
	bin := t.TempDir()
	script := filepath.Join(bin, "gh")
	featureWriteFile(t, script, "#!/bin/sh\necho 'stdout noise'\necho 'fatal: repo denied' >&2\nexit 1\n")
	if err := os.Chmod(script, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	err := repoops.CloneWithGitHubCLI("https://github.com/acme/widget", filepath.Join(t.TempDir(), "widget"))
	if err == nil || !strings.Contains(err.Error(), "fatal: repo denied") || strings.Contains(err.Error(), "stdout noise") {
		t.Fatalf("clone error: %v", err)
	}
	if err := repoops.CloneWithGitHubCLI("https://github.com/acme/widget", ""); err == nil {
		// The fake gh still fails; this assertion documents that gh is resolved from PATH.
		t.Fatal("expected fake gh failure")
	}
}

func initFeatureGitRepo(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	reviewTestGit(t, dir, "init", "-b", "main")
	reviewTestGit(t, dir, "config", "user.name", "Test")
	reviewTestGit(t, dir, "config", "user.email", "test@example.com")
}

func TestCloneRepositoryIntoLibraryAndWorkspaceRegistration(t *testing.T) {
	dbPath := featureDB(t)
	library := filepath.Join(t.TempDir(), "library")
	featureExec(t, dbPath, `INSERT INTO settings(key, value, updated_at) VALUES ('repository_library_root', ?, 1)`, library)

	var clonedURL, clonedDestination string
	destination, err := repoops.CloneRepositoryIntoLibrary(dbPath, "https://github.com/acme/widget.git",
		func(repositoryURL, destination string) error {
			clonedURL, clonedDestination = repositoryURL, destination
			initFeatureGitRepo(t, destination)
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	if clonedURL != "https://github.com/acme/widget.git" || clonedDestination != destination {
		t.Fatalf("clone callback: %q -> %q", clonedURL, clonedDestination)
	}
	if filepath.Base(filepath.Dir(destination)) != "acme" || filepath.Base(destination) != "widget" {
		t.Fatalf("destination layout: %q", destination)
	}
	if info, err := os.Stat(filepath.Join(filepath.Dir(destination), filepath.Base(destination), ".git")); err != nil || !info.IsDir() {
		t.Fatalf("cloned repo missing .git: %v", err)
	}
	// Existing destination is never overwritten or removed.
	if _, err := repoops.CloneRepositoryIntoLibrary(dbPath, "https://github.com/acme/widget.git",
		func(string, string) error {
			t.Fatal("clone must not run when destination exists")
			return nil
		}); err == nil || !strings.Contains(err.Error(), "Repository destination already exists") {
		t.Fatalf("existing destination error: %v", err)
	}
	if _, err := repoops.CloneRepositoryIntoLibrary(dbPath, "https://github.com/acme", func(string, string) error {
		t.Fatal("clone must not run for invalid URL")
		return nil
	}); err == nil {
		t.Fatal("expected invalid URL error")
	}

	// A regular directory at the organization path is rejected.
	linkRoot := filepath.Join(t.TempDir(), "linklib")
	featureExec(t, dbPath, `UPDATE settings SET value = ? WHERE key = 'repository_library_root'`, linkRoot)
	featureWriteFile(t, filepath.Join(linkRoot, "acme"), "not a directory")
	if _, err := repoops.CloneRepositoryIntoLibrary(dbPath, "https://github.com/acme/widget", func(string, string) error {
		t.Fatal("clone must not run for invalid organization path")
		return nil
	}); err == nil || !strings.Contains(err.Error(), "Organization path is not a regular directory") {
		t.Fatalf("organization path error: %v", err)
	}
}

func TestCreateClonedRepositoryWorkspaceRegistersRepositoryAndBinding(t *testing.T) {
	dbPath := featureDB(t)
	library := filepath.Join(t.TempDir(), "library")
	featureExec(t, dbPath, `INSERT INTO settings(key, value, updated_at) VALUES ('repository_library_root', ?, 1)`, library)
	if err := os.MkdirAll(library, 0755); err != nil {
		t.Fatal(err)
	}
	resolvedLibrary, err := filepath.EvalSymlinks(library)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", featureFakeGHPath(t)+string(os.PathListSeparator)+os.Getenv("PATH"))

	ws, err := repoops.CreateClonedRepositoryWorkspace(dbPath, "My Widget", "https://github.com/acme/my-widget.git")
	if err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(resolvedLibrary, "acme", "my-widget")
	if ws.Name != "My Widget" || ws.Slug != "my-widget" {
		t.Fatalf("workspace: %+v", ws)
	}
	if got := featureQueryString(t, dbPath, `SELECT home_path FROM workspaces WHERE id = ?`, ws.ID); got != destination {
		t.Fatalf("workspace home path: %q want %q", got, destination)
	}
	if got := featureQueryString(t, dbPath, `SELECT repository_path FROM repository_catalog WHERE repository_path = ?`, destination); got != destination {
		t.Fatalf("repository catalog row missing: %q", got)
	}
	if got := featureQueryString(t, dbPath, `SELECT verification_status FROM workspace_repositories WHERE workspace_id = ?`, ws.ID); got != "verified" {
		t.Fatalf("binding verification: %q", got)
	}
	if got := featureQueryString(t, dbPath, `SELECT branch FROM workspace_repositories WHERE workspace_id = ?`, ws.ID); got != "main" {
		t.Fatalf("binding branch: %q", got)
	}

	// A soft-deleted path remains unavailable after cloning and is retained on disk.
	if _, err := os.Stat(destination); err != nil {
		t.Fatal(err)
	}
	blockedDB := featureDB(t)
	blockedLibrary := filepath.Join(t.TempDir(), "blocked-library")
	featureExec(t, blockedDB, `INSERT INTO settings(key, value, updated_at) VALUES ('repository_library_root', ?, 1)`, blockedLibrary)
	if err := os.MkdirAll(blockedLibrary, 0755); err != nil {
		t.Fatal(err)
	}
	blockedRoot, err := filepath.EvalSymlinks(blockedLibrary)
	if err != nil {
		t.Fatal(err)
	}
	blockedDestination := filepath.Join(blockedRoot, "acme", "blocked")
	featureExec(t, blockedDB, `INSERT INTO repository_catalog(id, name, repository_path, repository_identity, created_at, updated_at, deleted_at)
		VALUES ('old', 'Blocked', ?, 'old-identity', 1, 1, 5)`, blockedDestination)
	t.Setenv("PATH", featureFakeGHPath(t)+string(os.PathListSeparator)+os.Getenv("PATH"))
	if _, err := repoops.CreateClonedRepositoryWorkspace(blockedDB, "Blocked", "https://github.com/acme/blocked.git"); err == nil ||
		err.Error() != "Cloned repository is not available for Workspace creation." {
		t.Fatalf("soft-deleted clone error: %v", err)
	}
	if _, err := os.Stat(blockedDestination); err != nil {
		t.Fatalf("cloned directory was removed: %v", err)
	}
	if got := featureQueryString(t, blockedDB, `SELECT COUNT(*) FROM workspaces`); got != "0" {
		t.Fatalf("blocked workspace created: %q", got)
	}
	if _, err := repoops.CreateClonedRepositoryWorkspace(dbPath, "", "https://github.com/acme/x"); err == nil {
		t.Fatal("expected workspace name error")
	}
	if _, err := repoops.CreateClonedRepositoryWorkspace(dbPath, "Name", "  "); err == nil {
		t.Fatal("expected repository URL error")
	}
}

// featureFakeGHPath writes a gh stand-in that clones by initializing a Git
// repository at the requested destination.
func featureFakeGHPath(t *testing.T) string {
	t.Helper()
	bin := t.TempDir()
	script := filepath.Join(bin, "gh")
	content := "#!/bin/sh\nset -e\n[ \"$1\" = repo ] && [ \"$2\" = clone ]\ndest=\"$4\"\nmkdir -p \"$dest\"\ngit -C \"$dest\" init --quiet -b main\n"
	featureWriteFile(t, script, content)
	if err := os.Chmod(script, 0755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func TestRepositoryDeleteCompletionReleasesBusyStateAcrossGenerations(t *testing.T) {
	dbPath := featureDB(t)
	featureExec(t, dbPath, `INSERT INTO repository_catalog(id, name, repository_path, repository_identity, created_at, updated_at)
		VALUES ('r1', 'One', '/repos/one', 'id1', 1, 1),
		       ('r2', 'Two', '/repos/two', 'id2', 1, 1)`)
	state := &appState{dataPath: dbPath}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 500, Height: 300,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Text(gui.TextCfg{Text: "Repositories"}) })
		},
	})
	w.TestRender(nil)
	state.repositoryState.deleteMode = true
	state.repositoryState.selectedDelete = map[string]bool{"r1": true}
	state.deleteSelectedRepositories(w)

	current := gui.State[appState](w)
	if !current.repositoryState.deleting {
		t.Fatal("delete did not mark deleting")
	}
	// A quiet reload must not invalidate the delete in flight.
	before := current.repositoryState.generation
	current.reloadRepositoriesQuietly(w)
	if current.repositoryState.generation != before {
		t.Fatalf("quiet reload bumped generation while deleting: %d -> %d", before, current.repositoryState.generation)
	}
	// Simulate another action superseding the page snapshot before the delete
	// callback runs. The completion must still release delete mode and reload.
	current.repositoryState.generation++
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current = gui.State[appState](w)
		p := &current.repositoryState
		if !p.deleting && !p.deleteMode && p.selectedDelete == nil && len(p.repositories) == 1 && p.repositories[0].ID == "r2" {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("delete state did not converge: %+v", current.repositoryState)
}

func TestRepositoryLoadClearsLoadingWhenSupersededByDelete(t *testing.T) {
	dbPath := featureDB(t)
	featureExec(t, dbPath, `INSERT INTO repository_catalog(id, name, repository_path, repository_identity, created_at, updated_at)
		VALUES ('r1', 'One', '/repos/one', 'id1', 1, 1)`)

	state := &appState{dataPath: dbPath}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 500, Height: 300,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Text(gui.TextCfg{Text: "Repositories"}) })
		},
	})
	w.TestRender(nil)
	state.loadRepositories(w)
	current := gui.State[appState](w)
	if !current.repositoryState.loading {
		t.Fatal("load did not set loading")
	}
	// Supersede the load generation as a delete would, without starting a
	// newer load, and verify the queued stale result releases loading.
	current.repositoryState.generation++
	current.repositoryState.deleteMode = true
	current.repositoryState.selectedDelete = map[string]bool{"r1": true}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current = gui.State[appState](w)
		if !current.repositoryState.loading {
			if len(current.repositoryState.repositories) != 0 {
				t.Fatalf("superseded load applied its stale result: %+v", current.repositoryState)
			}
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("superseded load left loading set: %+v", current.repositoryState)
}
