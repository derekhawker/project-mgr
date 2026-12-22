package repositories

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode"
)

const CloneWorkspaceChoice = "__clone_repository_from_url__"

func RepositoryLocationFromURL(raw string) (string, string, error) {
	url := strings.TrimSpace(raw)
	remotePath := url
	if _, rest, found := strings.Cut(url, "://"); found {
		if _, path, ok := strings.Cut(rest, "/"); ok {
			remotePath = path
		} else {
			remotePath = ""
		}
	} else if _, path, found := strings.Cut(url, ":"); found {
		remotePath = path
	}
	if before, _, found := strings.Cut(remotePath, "?"); found {
		remotePath = before
	}
	if before, _, found := strings.Cut(remotePath, "#"); found {
		remotePath = before
	}
	var segments []string
	for _, segment := range strings.Split(remotePath, "/") {
		if segment != "" {
			segments = append(segments, segment)
		}
	}
	if len(segments) < 2 {
		return "", "", errors.New("Repository URL must include an organization and repository name.")
	}
	organization := segments[len(segments)-2]
	repository := strings.TrimSuffix(segments[len(segments)-1], ".git")
	for _, segment := range []string{organization, repository} {
		if segment == "" || segment == "." || segment == ".." || strings.Contains(segment, "\\") ||
			strings.IndexFunc(segment, unicode.IsControl) >= 0 {
			return "", "", errors.New("Repository URL has an invalid organization or repository name.")
		}
	}
	return organization, repository, nil
}

func WorkspaceTitleFromGitURL(raw string) string {
	_, repository, err := RepositoryLocationFromURL(raw)
	if err != nil || repository == "" {
		return ""
	}
	return app.WorkspaceTitleFromRepositoryName(repository)
}

func GithubCLIPath() (string, error) {
	for _, dir := range filepath.SplitList(os.Getenv("PATH")) {
		if dir == "" {
			continue
		}
		candidate := filepath.Join(dir, "gh")
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate, nil
		}
	}
	for _, candidate := range []string{"/opt/homebrew/bin/gh", "/usr/local/bin/gh"} {
		if info, err := os.Stat(candidate); err == nil && info.Mode().IsRegular() {
			return candidate, nil
		}
	}
	return "", errors.New("GitHub CLI (gh) is required to clone GitHub repositories. Install it, then run `gh auth login -h github.com`.")
}

func CloneEnvironment(base []string) []string {
	drop := map[string]bool{
		"GH_PROMPT_DISABLED": true,
		"GH_TOKEN":           true, "GITHUB_TOKEN": true,
		"GH_ENTERPRISE_TOKEN": true, "GITHUB_ENTERPRISE_TOKEN": true,
	}
	result := make([]string, 0, len(base)+1)
	for _, entry := range base {
		key, _, _ := strings.Cut(entry, "=")
		if drop[key] {
			continue
		}
		result = append(result, entry)
	}
	return append(result, "GH_PROMPT_DISABLED=1")
}

func CloneWithGitHubCLI(repositoryURL, destination string) error {
	gh, err := GithubCLIPath()
	if err != nil {
		return err
	}
	command := exec.Command(gh, "repo", "clone", repositoryURL, destination)
	command.Env = CloneEnvironment(os.Environ())
	_, err = command.Output()
	if err == nil {
		return nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		detail := strings.TrimSpace(string(exitErr.Stderr))
		if detail == "" {
			return fmt.Errorf("gh repo clone failed with status %s.", exitErr.ProcessState.String())
		}
		return fmt.Errorf("gh repo clone failed: %s", detail)
	}
	return fmt.Errorf("Could not run gh repo clone: %v", err)
}

// cloneRepositoryIntoLibrary clones into <library>/<organization>/<repository>.
// A failure or cancel leaves any partially created directory in place for the
// user to inspect; this helper never deletes a clone directory.
func CloneRepositoryIntoLibrary(dbPath, repositoryURL string, clone func(repositoryURL, destination string) error) (string, error) {
	organization, repository, err := RepositoryLocationFromURL(repositoryURL)
	if err != nil {
		return "", err
	}
	rawRoot, err := managementdb.ConfiguredRepositoryLibraryRoot(dbPath)
	if err != nil {
		return "", err
	}
	libraryRoot, err := managementdb.ResolveRepositoryLibraryRoot(rawRoot)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(libraryRoot, 0o755); err != nil {
		return "", fmt.Errorf("Could not create repository library: %v", err)
	}
	libraryRoot, err = filepath.EvalSymlinks(libraryRoot)
	if err != nil {
		return "", fmt.Errorf("Could not resolve repository library: %v", err)
	}
	organizationPath := filepath.Join(libraryRoot, organization)
	if info, err := os.Lstat(organizationPath); err == nil {
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("Organization path is not a regular directory.")
		}
	} else if os.IsNotExist(err) {
		if err := os.Mkdir(organizationPath, 0o755); err != nil {
			return "", fmt.Errorf("Could not create organization directory: %v", err)
		}
	} else {
		return "", fmt.Errorf("Could not inspect organization directory: %v", err)
	}
	organizationPath, err = filepath.EvalSymlinks(organizationPath)
	if err != nil {
		return "", fmt.Errorf("Could not resolve organization directory: %v", err)
	}
	if !app.PathWithin(organizationPath, libraryRoot) || organizationPath == libraryRoot {
		return "", errors.New("Organization directory is outside the repository library.")
	}
	destination := filepath.Join(organizationPath, repository)
	if _, err := os.Lstat(destination); err == nil {
		return "", fmt.Errorf("Repository destination already exists: %s", destination)
	} else if !os.IsNotExist(err) {
		return "", fmt.Errorf("Could not inspect repository destination: %v", err)
	}
	if err := clone(repositoryURL, destination); err != nil {
		return "", err
	}
	return destination, nil
}

func CreateClonedRepositoryWorkspace(dbPath, name, repositoryURL string) (app.Workspace, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return app.Workspace{}, errors.New("Workspace name is required.")
	}
	if err := app.ValidateSafeName(name); err != nil {
		return app.Workspace{}, err
	}
	if strings.TrimSpace(repositoryURL) == "" {
		return app.Workspace{}, errors.New("Repository URL is required.")
	}
	destination, err := CloneRepositoryIntoLibrary(dbPath, repositoryURL, CloneWithGitHubCLI)
	if err != nil {
		return app.Workspace{}, err
	}
	inspection, err := InspectRepositoryForDiscovery(destination)
	if err != nil {
		return app.Workspace{}, fmt.Errorf("repository cloned at %s but inspection failed: %v; directory retained", destination, err)
	}
	if filepath.Clean(inspection.CanonicalRoot) != filepath.Clean(destination) {
		return app.Workspace{}, errors.New("Cloned path is not an independent Git repository checkout.")
	}
	independent, err := IsIndependentRepositoryCheckout(inspection)
	if err != nil || !independent {
		return app.Workspace{}, errors.New("Cloned path is not an independent Git repository checkout.")
	}
	deleted, err := RepositoryIsSoftDeleted(dbPath, inspection.CanonicalRoot)
	if err != nil {
		return app.Workspace{}, err
	}
	if deleted {
		return app.Workspace{}, errors.New("Cloned repository is not available for Workspace creation.")
	}
	disallowed, err := RepositoryIsDisallowedByPath(dbPath, inspection.CanonicalRoot)
	if err != nil {
		return app.Workspace{}, err
	}
	if disallowed {
		return app.Workspace{}, errors.New("Cloned repository is not available for Workspace creation.")
	}
	slug, err := SuggestUniqueWorkspaceSlug(dbPath, name)
	if err != nil {
		return app.Workspace{}, err
	}
	now := time.Now().UnixMilli()
	requestID := fmt.Sprintf("%d-%d", now, NextworkspaceSequence())
	workspaceID := "workspace-" + requestID
	repositoryID := "repo-" + requestID
	branch := GitDefaultBranch(inspection.CanonicalRoot)
	uri, err := managementdb.SqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
	if err != nil {
		return app.Workspace{}, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return app.Workspace{}, err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return app.Workspace{}, err
	}
	defer tx.Rollback()
	var slugTaken bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM workspaces WHERE slug = ?)`, slug).Scan(&slugTaken); err != nil {
		return app.Workspace{}, err
	}
	if slugTaken {
		return app.Workspace{}, fmt.Errorf("workspace slug %s is already in use", slug)
	}
	repo, err := CatalogDiscoveredRepositoryDB(ctx, tx, repositoryID, inspection, now)
	if err != nil {
		return app.Workspace{}, fmt.Errorf("Could not register cloned repository: %v", err)
	}
	repositoryID = repo.ID
	if _, err := tx.ExecContext(ctx, `INSERT INTO workspaces(id, name, slug, description, home_path, kind, status, created_at)
		VALUES (?, ?, ?, NULL, ?, 'regular', 'active', ?)`,
		workspaceID, name, slug, inspection.CanonicalRoot, now); err != nil {
		return app.Workspace{}, fmt.Errorf("Could not create Workspace: %v", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO workspace_repositories(
		workspace_id, repository_id, checkout_path, checkout_mode, branch, verification_status,
		source_identity, checkout_identity, default_branch, created_at)
		VALUES (?, ?, ?, 'existing', ?, 'verified', ?, ?, ?, ?)`,
		workspaceID, repositoryID, inspection.CanonicalRoot, branch, inspection.Identity, inspection.Identity, branch, now); err != nil {
		return app.Workspace{}, fmt.Errorf("Could not associate Workspace repository: %v", err)
	}
	if err := tx.Commit(); err != nil {
		return app.Workspace{}, err
	}
	return app.Workspace{ID: workspaceID, Name: name, Slug: slug}, nil
}

func CatalogDiscoveredRepositoryDB(ctx context.Context, tx *sql.Tx, id string, inspection GitRepositoryInspection, now int64) (app.Repository, error) {
	var existingID, existingName, existingIdentity string
	err := tx.QueryRowContext(ctx, `SELECT id, name, repository_identity FROM repository_catalog WHERE repository_path = ? AND deleted_at IS NULL LIMIT 1`, inspection.CanonicalRoot).Scan(&existingID, &existingName, &existingIdentity)
	if err == nil {
		if existingIdentity != inspection.Identity {
			if _, err := tx.ExecContext(ctx, `UPDATE repository_catalog SET repository_identity = ?2, updated_at = ?3 WHERE id = ?1`, existingID, inspection.Identity, now); err != nil {
				return app.Repository{}, err
			}
		}
		return app.Repository{ID: existingID, Name: existingName, Path: inspection.CanonicalRoot, Enabled: true}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return app.Repository{}, err
	}
	candidate := id
	for attempt := 1; ; attempt++ {
		var count int
		if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM repository_catalog WHERE id = ?`, candidate).Scan(&count); err != nil {
			return app.Repository{}, err
		}
		if count == 0 {
			break
		}
		candidate = fmt.Sprintf("%s-%d", id, attempt)
	}
	name := RepositoryDiscoveryName(inspection.CanonicalRoot)
	if _, err := tx.ExecContext(ctx, `INSERT INTO repository_catalog(
		id, name, repository_path, repository_identity, purpose, purpose_status, created_at, updated_at)
		VALUES (?, ?, ?, ?, NULL, 'unavailable', ?, ?)`,
		candidate, name, inspection.CanonicalRoot, inspection.Identity, now, now); err != nil {
		return app.Repository{}, err
	}
	return app.Repository{ID: candidate, Name: name, Path: inspection.CanonicalRoot, Enabled: true}, nil
}
