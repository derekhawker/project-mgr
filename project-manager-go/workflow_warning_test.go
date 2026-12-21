package main

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

type worktreeWarningFixture struct {
	root         string
	repo         string
	worktree     string
	dbPath       string
	ticketRoot   string
	ticketDir    string
	workspace    workspace
	ticketPath   string
	sessionCalls *fakeOpenCodeSession
}

type fakeOpenCodeSession struct {
	mu           sync.Mutex
	directory    string
	locationErr  bool
	getSession   int
	patches      int
	instructions int
	other        []string
}

func (f *fakeOpenCodeSession) handler(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch r.Method + " " + r.URL.Path {
	case "GET /api/session/ses_existing":
		f.getSession++
		if f.locationErr {
			_, _ = fmt.Fprint(w, `{"data":{"location":{}}}`)
			return
		}
		_, _ = fmt.Fprintf(w, `{"data":{"location":{"directory":%q}}}`, f.directory)
	case "PATCH /api/session/ses_existing":
		f.patches++
		w.WriteHeader(http.StatusNoContent)
	case "PUT /api/experimental/session/ses_existing/instructions/entries/workspace-ticket":
		f.instructions++
		w.WriteHeader(http.StatusNoContent)
	default:
		f.other = append(f.other, r.Method+" "+r.URL.Path)
		http.Error(w, "unexpected request", http.StatusInternalServerError)
	}
}

func setupWorktreeWarningFixture(t *testing.T, ticketContent, sessionDirectory string, locationErr bool) worktreeWarningFixture {
	t.Helper()
	root := t.TempDir()
	repo := filepath.Join(root, "repo")
	initFeatureGitRepo(t, repo)
	featureWriteFile(t, filepath.Join(repo, "README.md"), "base\n")
	reviewTestGit(t, repo, "add", "-A")
	reviewTestGit(t, repo, "commit", "-m", "base")
	worktree := filepath.Join(root, "ticket-wt")
	reviewTestGit(t, repo, "worktree", "add", "-b", "ticket/wt", worktree, "main")

	dbPath := featureDB(t)
	featureExec(t, dbPath, `INSERT INTO workspaces(id, name, slug, home_path, kind, status, created_at)
		VALUES ('ws1', 'Alpha', 'alpha', ?, 'regular', 'active', 1)`, root)
	featureExec(t, dbPath, `INSERT INTO repository_catalog(id, name, repository_path, repository_identity, created_at, updated_at)
		VALUES ('r1', 'Repo', ?, 'identity', 1, 1)`, repo)
	featureExec(t, dbPath, `INSERT INTO workspace_repositories(workspace_id, repository_id, checkout_path, checkout_mode, branch, verification_status, source_identity, checkout_identity, default_branch, created_at)
		VALUES ('ws1', 'r1', ?, 'existing', 'main', 'verified', 'identity', 'identity', 'main', 1)`, repo)
	ticketRoot := filepath.Join(root, "appdata", "workspace-tickets")
	ticketDir := filepath.Join(ticketRoot, "alpha")
	ticketPath := filepath.Join(ticketDir, "ticket.md")
	featureWriteFile(t, ticketPath, ticketContent)
	session := &fakeOpenCodeSession{directory: sessionDirectory, locationErr: locationErr}
	return worktreeWarningFixture{
		root: root, repo: repo, worktree: worktree, dbPath: dbPath,
		ticketRoot: ticketRoot, ticketDir: ticketDir,
		workspace:  workspace{ID: "ws1", Name: "Alpha", Slug: "alpha"},
		ticketPath: ticketPath, sessionCalls: session,
	}
}

func (f worktreeWarningFixture) client(t *testing.T) (*openCodeClient, func()) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(f.sessionCalls.handler))
	client := &openCodeClient{baseURL: server.URL, client: server.Client()}
	return client, server.Close
}

func (f worktreeWarningFixture) ticketWithWorktree(path, branch, session string) string {
	return fmt.Sprintf("---\ntitle: Existing\nstatus: in_progress\nworktree_path: %q\nworktree_branch: %q\nwork_session_id: %s\n---\nBody\n",
		path, branch, session)
}

func TestSessionWorktreeValidationHelpers(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	if err := sessionWorktreeValidation(f.repo, f.repo); err != nil {
		t.Fatalf("repository root validation: %v", err)
	}
	if err := sessionWorktreeValidation(f.repo, f.worktree); err != nil {
		t.Fatalf("valid worktree validation: %v", err)
	}
	missing := filepath.Join(f.root, "missing-session-worktree")
	if err := sessionWorktreeValidation(f.repo, missing); err == nil ||
		!strings.Contains(err.Error(), "Could not verify observed worktree") || !strings.Contains(err.Error(), missing) {
		t.Fatalf("missing directory error: %v", err)
	}
	nested := filepath.Join(f.worktree, "nested")
	if err := os.MkdirAll(nested, 0700); err != nil {
		t.Fatal(err)
	}
	if err := sessionWorktreeValidation(f.repo, nested); err == nil ||
		!strings.Contains(err.Error(), "is not its Git worktree root") {
		t.Fatalf("nested path error: %v", err)
	}
	other := filepath.Join(f.root, "other-repo")
	initFeatureGitRepo(t, other)
	if err := sessionWorktreeValidation(f.repo, other); err == nil ||
		!strings.Contains(err.Error(), "belongs to a different Git repository") {
		t.Fatalf("different repository error: %v", err)
	}
	if !pathMissing(missing) || pathMissing(f.worktree) || pathMissing(f.repo) {
		t.Fatal("pathMissing classification failed")
	}
	left := &ticketWorktreePath{Path: f.worktree, Branch: "ticket/wt"}
	if !ticketWorktreeEqual(nil, nil) || ticketWorktreeEqual(nil, left) || ticketWorktreeEqual(left, nil) {
		t.Fatal("nil worktree equality failed")
	}
	if !ticketWorktreeEqual(left, &ticketWorktreePath{Path: f.worktree, Branch: "ticket/wt"}) {
		t.Fatal("matching worktree equality failed")
	}
	if ticketWorktreeEqual(left, &ticketWorktreePath{Path: f.worktree, Branch: "other"}) {
		t.Fatal("different branch equality succeeded")
	}
}

func TestOpenWorkSessionRetainedInvalidSessionDirectoryWarnsAndAcknowledges(t *testing.T) {
	missingDirectory := "placeholder"
	f := setupWorktreeWarningFixture(t, "", "", false)
	missingDirectory = filepath.Join(f.root, "session-outside-repo")
	f.sessionCalls.directory = missingDirectory
	content := f.ticketWithWorktree(f.worktree, "ticket/wt", "ses_existing")
	featureWriteFile(t, f.ticketPath, content)
	client, closeServer := f.client(t)
	defer closeServer()

	_, err := openWorkSessionAcknowledgedWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", false, false, false, client)
	var warning *worktreeWarningError
	if !errors.As(err, &warning) || !strings.Contains(warning.Error(), "Could not verify observed worktree "+missingDirectory) {
		t.Fatalf("expected worktree warning, got %v", err)
	}
	if featureReadFile(t, f.ticketPath) != content {
		t.Fatal("warning changed ticket content")
	}
	if got := featureQueryString(t, f.dbPath, `SELECT COUNT(*) FROM sessions`); got != "0" {
		t.Fatalf("warning recorded a session: %q", got)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.patches != 0 || f.sessionCalls.instructions != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatal("warning prepared session")
	}
	f.sessionCalls.mu.Unlock()

	result, err := openWorkSessionAcknowledgedWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", false, false, true, client)
	if err != nil {
		t.Fatalf("acknowledged warning should open: %v", err)
	}
	if result.SessionID != "ses_existing" || result.Directory != missingDirectory ||
		result.ProjectDirectory != f.repo || result.Created {
		t.Fatalf("acknowledged result: %+v", result)
	}
	if featureReadFile(t, f.ticketPath) != content {
		t.Fatal("acknowledged warning rewrote ticket worktree metadata")
	}
	if got := featureQueryString(t, f.dbPath, `SELECT directory FROM sessions WHERE open_code_session_id = 'ses_existing'`); got != missingDirectory {
		t.Fatalf("recorded session directory: %q", got)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.patches != 1 || f.sessionCalls.instructions != 1 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("acknowledged preparation: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}

func TestOpenWorkSessionSessionDirectoryFailureWarnsAndAcknowledges(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", true)
	content := f.ticketWithWorktree(f.worktree, "ticket/wt", "ses_existing")
	featureWriteFile(t, f.ticketPath, content)
	client, closeServer := f.client(t)
	defer closeServer()

	_, err := openWorkSessionAcknowledgedWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", false, false, false, client)
	var warning *worktreeWarningError
	if !errors.As(err, &warning) || !strings.Contains(warning.Error(), "missing location directory") {
		t.Fatalf("expected session directory warning, got %v", err)
	}
	if featureReadFile(t, f.ticketPath) != content ||
		featureQueryString(t, f.dbPath, `SELECT COUNT(*) FROM sessions`) != "0" {
		t.Fatal("session directory warning changed persisted state")
	}
	result, err := openWorkSessionAcknowledgedWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", false, false, true, client)
	if err != nil {
		t.Fatalf("acknowledged directory failure should open: %v", err)
	}
	if result.Directory != f.repo || result.ProjectDirectory != f.repo {
		t.Fatalf("fallback result: %+v", result)
	}
	if got := featureQueryString(t, f.dbPath, `SELECT directory FROM sessions WHERE open_code_session_id = 'ses_existing'`); got != f.repo {
		t.Fatalf("recorded fallback directory: %q", got)
	}
	if featureReadFile(t, f.ticketPath) != content {
		t.Fatal("acknowledged directory failure rewrote ticket metadata")
	}
}

func TestOpenWorkSessionRemovedRecordedWorktreeResumesAtRepositoryRoot(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	removed := filepath.Join(f.root, "removed-worktree")
	content := f.ticketWithWorktree(removed, "ticket/old", "ses_existing")
	featureWriteFile(t, f.ticketPath, content)
	f.sessionCalls.directory = f.repo
	client, closeServer := f.client(t)
	defer closeServer()

	result, err := openWorkSessionAcknowledgedWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", false, false, false, client)
	if err != nil {
		t.Fatalf("removed recorded worktree should resume at repository root: %v", err)
	}
	if result.SessionID != "ses_existing" || result.Directory != f.repo || result.ProjectDirectory != f.repo {
		t.Fatalf("resumed result: %+v", result)
	}
	if featureReadFile(t, f.ticketPath) != content {
		t.Fatal("removed worktree metadata was rewritten")
	}
	if got := featureQueryString(t, f.dbPath, `SELECT directory FROM sessions WHERE open_code_session_id = 'ses_existing'`); got != f.repo {
		t.Fatalf("recorded session directory: %q", got)
	}
}

func TestOpenWorkSessionNewSessionRejectsMissingRecordedWorktree(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	missing := filepath.Join(f.root, "removed-worktree")
	content := f.ticketWithWorktree(missing, "ticket/old", "")
	featureWriteFile(t, f.ticketPath, content)
	client, closeServer := f.client(t)
	defer closeServer()

	_, err := openWorkSessionAcknowledgedWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", false, false, false, client)
	var warning *worktreeWarningError
	if err == nil || errors.As(err, &warning) ||
		!strings.Contains(err.Error(), "Recorded ticket worktree could not be verified: Recorded ticket worktree is unavailable") ||
		!strings.Contains(err.Error(), "Check the worktree, then use Work to retry.") {
		t.Fatalf("expected hard missing worktree error, got %v", err)
	}
	if featureReadFile(t, f.ticketPath) != content ||
		featureQueryString(t, f.dbPath, `SELECT COUNT(*) FROM sessions`) != "0" {
		t.Fatal("hard worktree error changed persisted state")
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.getSession != 0 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("new session error made HTTP requests: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}

func TestOpenWorkSessionValidRetainedWorktreeNeedsNoWarning(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	content := f.ticketWithWorktree(f.worktree, "ticket/wt", "ses_existing")
	featureWriteFile(t, f.ticketPath, content)
	f.sessionCalls.directory = f.worktree
	client, closeServer := f.client(t)
	defer closeServer()

	result, err := openWorkSessionAcknowledgedWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", false, false, false, client)
	if err != nil {
		t.Fatal(err)
	}
	if result.SessionID != "ses_existing" || result.Directory != f.worktree || result.ProjectDirectory != f.worktree {
		t.Fatalf("valid worktree result: %+v", result)
	}
	if featureReadFile(t, f.ticketPath) != content {
		t.Fatal("valid worktree open rewrote ticket metadata")
	}
}
