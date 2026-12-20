package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func workspaceSlugBase(name string) string {
	var builder strings.Builder
	pendingSeparator := false
	for _, r := range name {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			if pendingSeparator && builder.Len() > 0 {
				builder.WriteByte('-')
			}
			if r >= 'A' && r <= 'Z' {
				r = r - 'A' + 'a'
			}
			builder.WriteRune(r)
			pendingSeparator = false
		} else {
			pendingSeparator = true
		}
	}
	slug := strings.TrimRight(builder.String(), "-")
	if slug == "" {
		slug = "item"
	}
	if len(slug) > 96 {
		slug = strings.TrimRight(slug[:96], "-")
	}
	return slug
}

func suggestUniqueWorkspaceSlug(dbPath, name string) (string, error) {
	base := workspaceSlugBase(name)
	if !safeSlug(base) {
		return "", errors.New("Could not derive a safe Workspace slug.")
	}
	uri, err := sqliteFileURI(dbPath, "mode=ro")
	if err != nil {
		return "", err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return "", err
	}
	defer db.Close()
	taken := func(slug string) bool {
		var exists bool
		if err := db.QueryRow(`SELECT EXISTS(SELECT 1 FROM workspaces WHERE slug = ?)`, slug).Scan(&exists); err != nil {
			return true
		}
		return exists
	}
	if !taken(base) {
		return base, nil
	}
	for suffix := 2; suffix < 100000; suffix++ {
		candidate := fmt.Sprintf("%s-%d", base, suffix)
		if len(candidate) > 110 {
			candidate = strings.TrimRight(base[:110-len(fmt.Sprintf("-%d", suffix))], "-") + fmt.Sprintf("-%d", suffix)
		}
		if !taken(candidate) {
			return candidate, nil
		}
	}
	return "", errors.New("Workspace slug is unavailable.")
}

func gitDefaultBranch(path string) string {
	run := func(args ...string) string {
		cmd := exec.Command("git", append([]string{"-C", path}, args...)...)
		cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0")
		output, err := cmd.Output()
		if err != nil {
			return ""
		}
		return strings.TrimSpace(string(output))
	}
	if value := run("symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); value != "" {
		value = strings.TrimPrefix(value, "origin/")
		if safeBranchName(value) {
			return value
		}
	}
	if value := run("symbolic-ref", "--quiet", "--short", "HEAD"); value != "" && safeBranchName(value) {
		return value
	}
	return "main"
}

func safeBranchName(value string) bool {
	if value == "" || strings.HasPrefix(value, "-") || strings.ContainsAny(value, " ~^:?*[\\") || strings.Contains(value, "..") {
		return false
	}
	return true
}

type newWorkspaceInput struct {
	Name         string
	Description  string
	RepositoryID string
	Empty        bool
}

func createSingleRepositoryWorkspace(dbPath string, input newWorkspaceInput) (workspace, error) {
	name := strings.TrimSpace(input.Name)
	if name == "" {
		return workspace{}, errors.New("Workspace name is required.")
	}
	if err := validateSafeName(name); err != nil {
		return workspace{}, err
	}
	description := strings.TrimSpace(input.Description)
	if input.Empty && description == "" {
		return workspace{}, errors.New("a short description is required for an empty workspace.")
	}
	if !input.Empty && strings.TrimSpace(input.RepositoryID) == "" {
		return workspace{}, errors.New("Choose a registered repository or create an empty workspace.")
	}
	if !input.Empty && description != "" {
		// Existing-repository workspaces do not carry a separate description.
		description = ""
	}
	slug, err := suggestUniqueWorkspaceSlug(dbPath, name)
	if err != nil {
		return workspace{}, err
	}
	now := time.Now().UnixMilli()
	requestID := fmt.Sprintf("%d-%d", now, nextWorkspaceSequence())
	workspaceID := "workspace-" + requestID

	var repositoryID, repositoryName, repoPath, repoIdentity, branch string
	createdPath := ""
	if !input.Empty {
		uri, err := sqliteFileURI(dbPath, "mode=ro")
		if err != nil {
			return workspace{}, err
		}
		db, err := sql.Open("sqlite", uri)
		if err != nil {
			return workspace{}, err
		}
		var enabled int
		err = db.QueryRow(`SELECT r.id, r.name, r.repository_path, r.repository_identity,
			NOT EXISTS(SELECT 1 FROM repository_disallowed d WHERE d.repository_id = r.id)
			FROM repository_catalog r WHERE r.id = ? AND r.deleted_at IS NULL`, input.RepositoryID).
			Scan(&repositoryID, &repositoryName, &repoPath, &repoIdentity, &enabled)
		db.Close()
		if errors.Is(err, sql.ErrNoRows) {
			return workspace{}, fmt.Errorf("enabled repository %s was not found", input.RepositoryID)
		}
		if err != nil {
			return workspace{}, err
		}
		if enabled == 0 {
			return workspace{}, fmt.Errorf("enabled repository %s was not found", input.RepositoryID)
		}
		inspection, err := inspectRepositoryForDiscovery(repoPath)
		if err != nil {
			return workspace{}, fmt.Errorf("Repository %s is unavailable: %v", repositoryName, err)
		}
		if inspection.Identity != repoIdentity {
			return workspace{}, errors.New("repository identity mismatch: catalog identity no longer matches the checkout")
		}
		if filepath.Clean(inspection.CanonicalRoot) != filepath.Clean(repoPath) {
			return workspace{}, errors.New("catalogued path is not the repository root")
		}
		repoPath = inspection.CanonicalRoot
		branch = gitDefaultBranch(repoPath)
	} else {
		rawRoot, err := configuredRepositoryLibraryRoot(dbPath)
		if err != nil {
			return workspace{}, err
		}
		libraryRoot, err := resolveRepositoryLibraryRoot(rawRoot)
		if err != nil {
			return workspace{}, err
		}
		username := os.Getenv("USER")
		if username == "" {
			username = os.Getenv("USERNAME")
		}
		if username == "" {
			username = "user"
		}
		validUser := username != "" && username != "." && username != ".."
		for _, r := range username {
			if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-' || r == '.') {
				validUser = false
				break
			}
		}
		if !validUser {
			return workspace{}, errors.New("username is unsafe for repository path construction")
		}
		if err := os.MkdirAll(libraryRoot, 0o755); err != nil {
			return workspace{}, fmt.Errorf("Could not create repository library: %v", err)
		}
		libraryRoot, err = filepath.EvalSymlinks(libraryRoot)
		if err != nil {
			return workspace{}, fmt.Errorf("Could not resolve repository library: %v", err)
		}
		usernameDir := filepath.Join(libraryRoot, username)
		if info, err := os.Lstat(usernameDir); err == nil {
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return workspace{}, fmt.Errorf("repository username path is not a regular directory: %s", usernameDir)
			}
		} else if os.IsNotExist(err) {
			if err := os.Mkdir(usernameDir, 0o755); err != nil {
				return workspace{}, err
			}
		} else {
			return workspace{}, err
		}
		usernameDir, err = filepath.EvalSymlinks(usernameDir)
		if err != nil || !pathWithin(usernameDir, libraryRoot) || usernameDir == libraryRoot {
			return workspace{}, errors.New("repository username directory escapes the configured repository library")
		}
		destination := filepath.Join(usernameDir, slug)
		if _, err := os.Lstat(destination); err == nil {
			return workspace{}, fmt.Errorf("repository destination already exists: %s", destination)
		} else if !os.IsNotExist(err) {
			return workspace{}, err
		}
		if err := os.Mkdir(destination, 0o755); err != nil {
			return workspace{}, err
		}
		createdPath = destination
		cmd := exec.Command("git", "init", destination)
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0")
		if output, err := cmd.CombinedOutput(); err != nil {
			_ = os.RemoveAll(destination)
			return workspace{}, fmt.Errorf("git init failed: %s", strings.TrimSpace(string(output)))
		}
		inspection, err := inspectRepositoryForDiscovery(destination)
		if err != nil {
			return workspace{}, fmt.Errorf("repository created at %s but inspection failed: %v; directory retained", destination, err)
		}
		repoPath = inspection.CanonicalRoot
		repoIdentity = inspection.Identity
		repositoryName = name
		repositoryID = "repo-" + requestID
		branch = gitDefaultBranch(repoPath)
	}
	uri, err := sqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
	if err != nil {
		return workspace{}, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return workspace{}, err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return workspace{}, err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, `PRAGMA foreign_keys = ON`); err != nil {
		return workspace{}, err
	}
	var slugTaken bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM workspaces WHERE slug = ?)`, slug).Scan(&slugTaken); err != nil {
		return workspace{}, err
	}
	if slugTaken {
		return workspace{}, fmt.Errorf("workspace slug %s is already in use", slug)
	}
	if input.Empty {
		_, err = tx.ExecContext(ctx, `INSERT INTO repository_catalog(
			id, name, repository_path, repository_identity, purpose, purpose_status, created_at, updated_at)
			VALUES (?, ?, ?, ?, NULL, 'available', ?, ?)`,
			repositoryID, repositoryName, repoPath, repoIdentity, now, now)
		if err != nil {
			return workspace{}, fmt.Errorf("Could not register new repository: %v", err)
		}
	}
	var descriptionValue any
	if input.Empty {
		descriptionValue = description
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO workspaces(id, name, slug, description, home_path, kind, status, created_at)
		VALUES (?, ?, ?, ?, ?, 'regular', 'active', ?)`,
		workspaceID, name, slug, descriptionValue, repoPath, now)
	if err != nil {
		if createdPath != "" {
			_ = os.RemoveAll(createdPath)
		}
		return workspace{}, fmt.Errorf("Could not create Workspace: %v", err)
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO workspace_repositories(
		workspace_id, repository_id, checkout_path, checkout_mode, branch, verification_status,
		source_identity, checkout_identity, default_branch, created_at)
		VALUES (?, ?, ?, 'existing', ?, 'verified', ?, ?, ?, ?)`,
		workspaceID, repositoryID, repoPath, branch, repoIdentity, repoIdentity, branch, now)
	if err != nil {
		if createdPath != "" {
			_ = os.RemoveAll(createdPath)
		}
		return workspace{}, fmt.Errorf("Could not associate Workspace repository: %v", err)
	}
	if err := tx.Commit(); err != nil {
		if createdPath != "" {
			_ = os.RemoveAll(createdPath)
		}
		return workspace{}, err
	}
	return workspace{ID: workspaceID, Name: name, Slug: slug}, nil
}

var workspaceSequence int

func nextWorkspaceSequence() int {
	workspaceSequence++
	return workspaceSequence
}
