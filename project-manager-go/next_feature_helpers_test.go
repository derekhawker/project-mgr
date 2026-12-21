package main

import (
	"database/sql"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

var featureTestSchema = []string{
	`CREATE TABLE settings (key TEXT PRIMARY KEY NOT NULL, value TEXT NOT NULL, updated_at INTEGER NOT NULL)`,
	`CREATE TABLE workspaces (
		id TEXT PRIMARY KEY NOT NULL, name TEXT NOT NULL, slug TEXT NOT NULL UNIQUE,
		description TEXT, home_path TEXT NOT NULL, kind TEXT NOT NULL DEFAULT 'regular',
		status TEXT NOT NULL DEFAULT 'active', created_at INTEGER NOT NULL, completed_at INTEGER)`,
	`CREATE TABLE tasks (
		id TEXT PRIMARY KEY NOT NULL, workspace_id TEXT NOT NULL, name TEXT NOT NULL,
		slug TEXT NOT NULL, description TEXT, home_path TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'active', created_at INTEGER NOT NULL, completed_at INTEGER,
		quick_request_created_at INTEGER, quick_request_dismissed_at INTEGER,
		quick_request_expires_at INTEGER, quick_request_expired_at INTEGER,
		quick_request_promoted_at INTEGER, quick_request_pinned INTEGER NOT NULL DEFAULT 0)`,
	`CREATE TABLE quick_request_prompts (
		task_id TEXT PRIMARY KEY NOT NULL, original_prompt TEXT NOT NULL,
		starting_prompt TEXT NOT NULL, created_at INTEGER, updated_at INTEGER)`,
	`CREATE TABLE repository_catalog (
		id TEXT PRIMARY KEY NOT NULL, name TEXT NOT NULL, repository_path TEXT NOT NULL UNIQUE,
		repository_identity TEXT NOT NULL, purpose TEXT, purpose_status TEXT NOT NULL DEFAULT 'unavailable',
		created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL, deleted_at INTEGER)`,
	`CREATE TABLE repository_scan_directories (
		path TEXT PRIMARY KEY NOT NULL, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL)`,
	`CREATE TABLE repository_disallowed (repository_id TEXT PRIMARY KEY NOT NULL, reason TEXT)`,
	`CREATE TABLE workspace_repositories (
		workspace_id TEXT NOT NULL, repository_id TEXT NOT NULL, checkout_path TEXT NOT NULL,
		checkout_mode TEXT, branch TEXT, verification_status TEXT NOT NULL DEFAULT 'pending',
		source_identity TEXT, checkout_identity TEXT, default_branch TEXT,
		created_at INTEGER NOT NULL, PRIMARY KEY (workspace_id, repository_id))`,
	`CREATE TABLE workspace_repository_setup (
		workspace_id TEXT NOT NULL, repository_id TEXT NOT NULL, setup_status TEXT NOT NULL,
		plan_json TEXT NOT NULL, checkout_identity TEXT, error_code TEXT, error_detail TEXT,
		updated_at INTEGER NOT NULL, PRIMARY KEY (workspace_id, repository_id))`,
	`CREATE TABLE workspace_session_context (
		open_code_session_id TEXT NOT NULL, workspace_id TEXT NOT NULL, role TEXT NOT NULL,
		repository_id TEXT, PRIMARY KEY (open_code_session_id, workspace_id, role))`,
	`CREATE TABLE legacy_task_archives (
		workspace_id TEXT NOT NULL, archived_at INTEGER NOT NULL, task_id TEXT NOT NULL,
		PRIMARY KEY (workspace_id, archived_at, task_id))`,
	`CREATE TABLE sessions (
		open_code_session_id TEXT PRIMARY KEY NOT NULL, owner_workspace_id TEXT,
		owner_task_id TEXT, directory TEXT NOT NULL, last_known_status TEXT NOT NULL,
		created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL,
		reconciliation_status TEXT NOT NULL DEFAULT 'unknown',
		reconciliation_uncertain INTEGER NOT NULL DEFAULT 1, selected_model TEXT)`,
}

func featureDB(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "management.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, statement := range featureTestSchema {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("create test schema: %v\n%s", err, statement)
		}
	}
	return path
}

func featureExec(t *testing.T, dbPath, query string, args ...any) {
	t.Helper()
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatalf("sql %q: %v", query, err)
	}
}

func featureQueryString(t *testing.T, dbPath, query string, args ...any) string {
	t.Helper()
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var value sql.NullString
	if err := db.QueryRow(query, args...).Scan(&value); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	return value.String
}

func featureWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func featureReadFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func featureGitOutput(t *testing.T, dir string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", dir}, args...)...)
	output, err := command.Output()
	if err != nil {
		t.Fatalf("git %v: %v", args, err)
	}
	return string(output)
}

func featureTime(offset time.Duration) int64 {
	return time.Now().Add(offset).UnixMilli()
}
