package managementdb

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
import (
	"github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
)

type ModelReference = app.ModelReference
type Workspace = app.Workspace

const (
	DefaultModelKey              = "openai/gpt-6-luna"
	DefaultProposalModelKey      = "opencode/deepseek-v4.1-flash-free"
	DefaultRepositoryLibraryRoot = "~/OpenCode Projects/Repositories/"
)

func SqliteFileURI(path, query string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return (&url.URL{Scheme: "file", Path: absolute, RawQuery: query}).String(), nil
}

func ReadSetting(dbPath, key string) (string, bool, error) {
	uri, err := SqliteFileURI(dbPath, "mode=ro")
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

func WriteSetting(dbPath, key, value string) error {
	uri, err := SqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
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

func ConfiguredDefaultModel(dbPath string) (ModelReference, error) {
	return configuredModel(dbPath, "default_model", DefaultModelKey)
}

func ConfiguredProposalModel(dbPath string) (ModelReference, error) {
	return configuredModel(dbPath, "proposal_model", DefaultProposalModelKey)
}

func configuredModel(dbPath, settingKey, fallback string) (ModelReference, error) {
	raw, found, err := ReadSetting(dbPath, settingKey)
	if err != nil {
		return ModelReference{}, err
	}
	if !found || strings.TrimSpace(raw) == "" {
		raw = fallback
	}
	return parseConfiguredModel(raw)
}

func parseConfiguredModel(raw string) (ModelReference, error) {
	providerID, id, ok := strings.Cut(raw, "/")
	if !ok || strings.TrimSpace(providerID) == "" || strings.TrimSpace(id) == "" {
		return ModelReference{}, fmt.Errorf("Invalid configured OpenCode model `%s`.", raw)
	}
	return ModelReference{ProviderID: providerID, ID: id}, nil
}

func ConfiguredRepositoryLibraryRoot(dbPath string) (string, error) {
	raw, found, err := ReadSetting(dbPath, "repository_library_root")
	if err != nil {
		return "", err
	}
	if !found || strings.TrimSpace(raw) == "" {
		return DefaultRepositoryLibraryRoot, nil
	}
	return raw, nil
}

func ResolveRepositoryLibraryRoot(raw string) (string, error) {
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
	return CanonicalizeOrResolveMissing(expanded)
}

func SaveRepositoryLibraryRoot(dbPath, raw string) (string, error) {
	if _, err := ResolveRepositoryLibraryRoot(raw); err != nil {
		return "", err
	}
	if err := WriteSetting(dbPath, "repository_library_root", raw); err != nil {
		return "", err
	}
	return raw, nil
}

func RepositoryPickerStartDir(dbPath string) string {
	raw, err := ConfiguredRepositoryLibraryRoot(dbPath)
	if err != nil {
		return ""
	}
	resolved, err := ResolveRepositoryLibraryRoot(raw)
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
func WorkspaceRepositoryBinding(dbPath, workspaceID string) (Workspace, string, error) {
	uri, err := SqliteFileURI(dbPath, "mode=ro")
	if err != nil {
		return Workspace{}, "", err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return Workspace{}, "", err
	}
	defer db.Close()
	var w Workspace
	var kind, status string
	err = db.QueryRow(`SELECT id, name, slug, kind, status FROM workspaces WHERE id = ?`, workspaceID).
		Scan(&w.ID, &w.Name, &w.Slug, &kind, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return Workspace{}, "", errors.New("Workspace was not found.")
	}
	if err != nil {
		return Workspace{}, "", err
	}
	if kind != "regular" || status != "active" {
		return Workspace{}, "", errors.New("Ticket creation requires an active regular Workspace.")
	}
	rows, err := db.Query(`SELECT checkout_path, verification_status FROM workspace_repositories
		WHERE workspace_id = ? ORDER BY repository_id`, workspaceID)
	if err != nil {
		return Workspace{}, "", err
	}
	type binding struct{ path, status string }
	var bindings []binding
	for rows.Next() {
		var b binding
		if err := rows.Scan(&b.path, &b.status); err != nil {
			rows.Close()
			return Workspace{}, "", err
		}
		bindings = append(bindings, b)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return Workspace{}, "", err
	}
	rows.Close()
	if len(bindings) != 1 || bindings[0].status != "verified" {
		return Workspace{}, "", errors.New("Workspace must have exactly one verified repository before creating or working on a ticket.")
	}
	root, err := ValidateRepoRoot(bindings[0].path)
	if err != nil {
		return Workspace{}, "", err
	}
	return w, root, nil
}

func ValidateRepoRoot(path string) (string, error) {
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
func RecordWorkspaceSession(dbPath, workspaceID, sessionID, directory, modelKey string) error {
	if !ticketfiles.ValidTicketSessionID(sessionID) {
		return errors.New("Invalid OpenCode session ID")
	}
	uri, err := SqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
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
func ResolveProjectHomeRoot(dbPath string) (string, error) {
	raw, found, err := ReadSetting(dbPath, "project_home_root")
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
	return CanonicalizeOrResolveMissing(raw)
}

func CanonicalizeOrResolveMissing(path string) (string, error) {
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
