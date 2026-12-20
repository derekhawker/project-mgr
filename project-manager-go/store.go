package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	_ "modernc.org/sqlite"
)

const (
	defaultModelKey              = "openai/gpt-6-luna"
	defaultRepositoryLibraryRoot = "~/OpenCode Projects/Repositories/"
)

func sqliteFileURI(path, query string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return (&url.URL{Scheme: "file", Path: absolute, RawQuery: query}).String(), nil
}

func readSetting(dbPath, key string) (string, bool, error) {
	uri, err := sqliteFileURI(dbPath, "mode=ro")
	if err != nil {
		return "", false, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return "", false, err
	}
	defer db.Close()
	var value string
	err = db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("read setting %s: %w", key, err)
	}
	return value, true, nil
}

func writeSetting(dbPath, key, value string) error {
	uri, err := sqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, time.Now().UnixMilli())
	if err != nil {
		return err
	}
	return tx.Commit()
}

func configuredDefaultModel(dbPath string) (modelReference, error) {
	raw, found, err := readSetting(dbPath, "default_model")
	if err != nil {
		return modelReference{}, err
	}
	if !found || strings.TrimSpace(raw) == "" {
		raw = defaultModelKey
	}
	providerID, id, ok := strings.Cut(raw, "/")
	if !ok || strings.TrimSpace(providerID) == "" || strings.TrimSpace(id) == "" {
		return modelReference{}, fmt.Errorf("Invalid configured OpenCode model `%s`.", raw)
	}
	return modelReference{ProviderID: providerID, ID: id}, nil
}

func configuredRepositoryLibraryRoot(dbPath string) (string, error) {
	raw, found, err := readSetting(dbPath, "repository_library_root")
	if err != nil {
		return "", err
	}
	if !found || strings.TrimSpace(raw) == "" {
		return defaultRepositoryLibraryRoot, nil
	}
	return raw, nil
}

func resolveRepositoryLibraryRoot(raw string) (string, error) {
	if strings.TrimSpace(raw) == "" {
		return "", errors.New("repository library must be a non-empty path without control characters")
	}
	for _, character := range raw {
		if unicode.IsControl(character) {
			return "", errors.New("repository library must be a non-empty path without control characters")
		}
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("user home unavailable: %w", err)
	}
	expanded := raw
	if strings.HasPrefix(raw, "~/") {
		expanded = filepath.Join(home, strings.TrimPrefix(raw, "~/"))
	} else if !filepath.IsAbs(raw) {
		return "", errors.New("repository library must be absolute or start with ~/")
	}
	for _, part := range strings.Split(filepath.ToSlash(expanded), "/") {
		if part == ".." {
			return "", errors.New("repository library cannot contain parent directory traversal")
		}
	}
	return canonicalizeOrResolveMissing(expanded)
}

func saveRepositoryLibraryRoot(dbPath, raw string) (string, error) {
	if _, err := resolveRepositoryLibraryRoot(raw); err != nil {
		return "", err
	}
	if err := writeSetting(dbPath, "repository_library_root", raw); err != nil {
		return "", err
	}
	return raw, nil
}

func repositoryPickerStartDir(dbPath string) string {
	raw, err := configuredRepositoryLibraryRoot(dbPath)
	if err != nil {
		return ""
	}
	resolved, err := resolveRepositoryLibraryRoot(raw)
	if err != nil {
		return ""
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return ""
	}
	return resolved
}

// workspaceRepositoryBinding returns the workspace identity and the sole
// verified repository checkout required for ticket creation and work.
func workspaceRepositoryBinding(dbPath, workspaceID string) (workspace, string, error) {
	uri, err := sqliteFileURI(dbPath, "mode=ro")
	if err != nil {
		return workspace{}, "", err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return workspace{}, "", err
	}
	defer db.Close()
	var w workspace
	var kind, status string
	err = db.QueryRow(`SELECT id, name, slug, kind, status FROM workspaces WHERE id = ?`, workspaceID).
		Scan(&w.ID, &w.Name, &w.Slug, &kind, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return workspace{}, "", errors.New("Workspace was not found.")
	}
	if err != nil {
		return workspace{}, "", err
	}
	if kind != "regular" || status != "active" {
		return workspace{}, "", errors.New("Ticket creation requires an active regular Workspace.")
	}
	rows, err := db.Query(`SELECT checkout_path, verification_status FROM workspace_repositories
		WHERE workspace_id = ? ORDER BY repository_id`, workspaceID)
	if err != nil {
		return workspace{}, "", err
	}
	type binding struct{ path, status string }
	var bindings []binding
	for rows.Next() {
		var b binding
		if err := rows.Scan(&b.path, &b.status); err != nil {
			rows.Close()
			return workspace{}, "", err
		}
		bindings = append(bindings, b)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return workspace{}, "", err
	}
	rows.Close()
	if len(bindings) != 1 || bindings[0].status != "verified" {
		return workspace{}, "", errors.New("Workspace must have exactly one verified repository before creating or working on a ticket.")
	}
	root, err := validateRepoRoot(bindings[0].path)
	if err != nil {
		return workspace{}, "", err
	}
	return w, root, nil
}

func validateRepoRoot(path string) (string, error) {
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("Workspace repository unavailable: %v", err)
	}
	canonical, err = filepath.Abs(canonical)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(canonical)
	if err != nil || !info.IsDir() {
		return "", errors.New("Recorded repository path is not a directory.")
	}
	cmd := exec.Command("git", "-C", canonical, "rev-parse", "--show-toplevel")
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0")
	output, err := cmd.Output()
	if err != nil {
		return "", errors.New("Recorded repository path is not a Git repository root.")
	}
	reported, err := filepath.EvalSymlinks(strings.TrimSpace(string(output)))
	if err != nil {
		return "", errors.New("Recorded repository root could not be resolved.")
	}
	reported, err = filepath.Abs(reported)
	if err != nil {
		return "", err
	}
	if filepath.Clean(reported) != filepath.Clean(canonical) {
		return "", errors.New("Recorded path is not the repository root.")
	}
	return canonical, nil
}

// recordWorkspaceSession persists the exact OpenCode session as owned by the
// Workspace. Existing rows are left untouched; a session owned by another
// Workspace is rejected rather than silently reassigned.
func recordWorkspaceSession(dbPath, workspaceID, sessionID, directory, modelKey string) error {
	if !validTicketSessionID(sessionID) {
		return errors.New("Invalid OpenCode session ID")
	}
	uri, err := sqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var existingOwner sql.NullString
	err = tx.QueryRowContext(ctx, `SELECT owner_workspace_id FROM sessions WHERE open_code_session_id = ?`, sessionID).Scan(&existingOwner)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if errors.Is(err, sql.ErrNoRows) {
		now := time.Now().UnixMilli()
		var selectedModel any
		if strings.TrimSpace(modelKey) != "" {
			selectedModel = modelKey
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO sessions(
			open_code_session_id, owner_workspace_id, owner_task_id, directory,
			last_known_status, created_at, updated_at, reconciliation_status,
			reconciliation_uncertain, selected_model)
			VALUES (?, ?, NULL, ?, 'starting', ?, ?, 'reconciling', 1, ?)`,
			sessionID, workspaceID, directory, now, now, selectedModel)
		if err != nil {
			return err
		}
	} else if existingOwner.String != workspaceID {
		return errors.New("OpenCode session is already associated with a different owner")
	}
	return tx.Commit()
}

// resolveProjectHomeRoot resolves the configured OpenCode Projects exclusion
// directory, tolerating a not-yet-created directory.
func resolveProjectHomeRoot(dbPath string) (string, error) {
	raw, found, err := readSetting(dbPath, "project_home_root")
	if err != nil {
		return "", err
	}
	if !found || strings.TrimSpace(raw) == "" {
		raw = "~/OpenCode Projects/"
	}
	if raw == "~" || strings.HasPrefix(raw, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		raw = filepath.Join(home, strings.TrimPrefix(raw, "~/"))
	}
	return canonicalizeOrResolveMissing(raw)
}

func canonicalizeOrResolveMissing(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	probe := absolute
	var suffix []string
	for {
		resolved, err := filepath.EvalSymlinks(probe)
		if err == nil {
			parts := append([]string{resolved}, suffix...)
			return filepath.Clean(filepath.Join(parts...)), nil
		}
		if !os.IsNotExist(err) {
			return "", err
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			return filepath.Clean(absolute), nil
		}
		suffix = append([]string{filepath.Base(probe)}, suffix...)
		probe = parent
	}
}
