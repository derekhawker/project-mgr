package repositories

import (
	"bytes"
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
	"unicode/utf8"
)

var prunedRepositoryDirectoryNames = map[string]bool{
	"node_modules": true, "bower_components": true, "vendor": true, "third_party": true,
	"pods": true, "carthage": true, "target": true, "dist": true, "build": true,
	"release": true, "out": true, "coverage": true, "bin": true, "obj": true,
	".next": true, ".nuxt": true, ".turbo": true, ".cache": true, ".gradle": true,
	"deriveddata": true, ".tox": true, "__pycache__": true, ".pytest_cache": true,
	".mypy_cache": true, ".ruff_cache": true, "venv": true, ".venv": true,
	"virtualenv": true, "site-packages": true, "_build": true, "deps": true,
}

type GitRepositoryInspection struct {
	CanonicalRoot      string
	CanonicalCommonDir string
	Identity           string
}

func ScanRepositoryDirs(root, projectHome, libraryRoot string, found, pruned *[]string, visited map[string]bool) (string, error) {
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return "", fmt.Errorf("%s is not a directory", root)
	}
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("could not resolve %s: %v", root, err)
	}
	canonical, err = filepath.Abs(canonical)
	if err != nil {
		return "", err
	}
	if app.PathWithin(canonical, projectHome) {
		return "", fmt.Errorf("Cannot scan inside the configured OpenCode Projects directory: %s", projectHome)
	}
	if app.PathWithin(canonical, libraryRoot) {
		return "", fmt.Errorf("Cannot scan inside the configured repository library: %s", libraryRoot)
	}
	scanRoot := canonical
	stack := []string{canonical}
	for len(stack) > 0 {
		path := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if visited[path] {
			continue
		}
		if path == projectHome || path == libraryRoot {
			visited[path] = true
			continue
		}
		_, markerErr := os.Lstat(filepath.Join(path, ".git"))
		if markerErr == nil {
			*found = append(*found, path)
			visited[path] = true
			continue
		}
		if !os.IsNotExist(markerErr) {
			return "", fmt.Errorf("could not inspect %s: %v", path, markerErr)
		}
		entries, err := os.ReadDir(path)
		if err != nil {
			return "", fmt.Errorf("could not read %s: %v", path, err)
		}
		for _, entry := range entries {
			name := entry.Name()
			if name == ".git" {
				continue
			}
			if entry.Type()&os.ModeSymlink != 0 || !entry.IsDir() {
				continue
			}
			child := filepath.Join(path, name)
			if prunedRepositoryDirectoryNames[strings.ToLower(name)] {
				*pruned = append(*pruned, child)
				continue
			}
			if !app.PathWithin(child, projectHome) && !app.PathWithin(child, libraryRoot) {
				stack = append(stack, child)
			}
		}
		visited[path] = true
	}
	return scanRoot, nil
}

func GitScanOutput(path string, arguments ...string) ([]byte, error) {
	args := append([]string{"-C", path}, arguments...)
	cmd := exec.Command("git", args...)
	env := append(os.Environ(),
		"GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0",
		"GIT_CONFIG_COUNT=2",
		"GIT_CONFIG_KEY_0=core.fsmonitor", "GIT_CONFIG_VALUE_0=false",
		"GIT_CONFIG_KEY_1=core.untrackedCache", "GIT_CONFIG_VALUE_1=false",
	)
	cmd.Env = env
	return cmd.Output()
}

func ParseGitDiscoveryPaths(output []byte) (string, string, error) {
	if !bytes.HasSuffix(output, []byte("\n")) {
		return "", "", errors.New("rev-parse returned incomplete path output")
	}
	if !utf8.Valid(output) {
		return "", "", errors.New("rev-parse returned non-UTF-8 paths")
	}
	lines := strings.Split(strings.TrimSuffix(string(output), "\n"), "\n")
	if len(lines) != 2 {
		return "", "", errors.New("rev-parse returned ambiguous path output")
	}
	for _, line := range lines {
		if line == "" || strings.ContainsRune(line, '\r') {
			return "", "", errors.New("rev-parse returned ambiguous path output")
		}
	}
	return lines[0], lines[1], nil
}

func InspectRepositoryForDiscovery(path string) (GitRepositoryInspection, error) {
	canonicalCandidate, err := filepath.EvalSymlinks(path)
	if err != nil {
		return GitRepositoryInspection{}, err
	}
	canonicalCandidate, err = filepath.Abs(canonicalCandidate)
	if err != nil {
		return GitRepositoryInspection{}, err
	}
	output, err := GitScanOutput(canonicalCandidate, "rev-parse", "--show-toplevel", "--git-common-dir")
	if err != nil {
		return GitRepositoryInspection{}, fmt.Errorf("git rev-parse could not inspect %s", path)
	}
	rootText, commonText, err := ParseGitDiscoveryPaths(output)
	if err != nil {
		return GitRepositoryInspection{}, err
	}
	canonicalRoot, err := filepath.EvalSymlinks(rootText)
	if err != nil {
		return GitRepositoryInspection{}, err
	}
	commonPath := commonText
	if !filepath.IsAbs(commonPath) {
		commonPath = filepath.Join(canonicalCandidate, commonPath)
	}
	canonicalCommon, err := filepath.EvalSymlinks(commonPath)
	if err != nil {
		return GitRepositoryInspection{}, err
	}
	canonicalRoot, _ = filepath.Abs(canonicalRoot)
	canonicalCommon, _ = filepath.Abs(canonicalCommon)
	return GitRepositoryInspection{
		CanonicalRoot:      canonicalRoot,
		CanonicalCommonDir: canonicalCommon,
		Identity:           "git-common-dir:" + canonicalCommon,
	}, nil
}

func IsIndependentRepositoryCheckout(inspection GitRepositoryInspection) (bool, error) {
	marker := filepath.Join(inspection.CanonicalRoot, ".git")
	info, err := os.Lstat(marker)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if info.Mode().IsRegular() {
		output, err := GitScanOutput(inspection.CanonicalRoot, "rev-parse", "--git-dir")
		if err != nil {
			return false, err
		}
		gitDir := strings.TrimSpace(string(output))
		if !filepath.IsAbs(gitDir) {
			gitDir = filepath.Join(inspection.CanonicalRoot, gitDir)
		}
		canonical, err := filepath.EvalSymlinks(gitDir)
		if err != nil {
			return false, err
		}
		canonical, _ = filepath.Abs(canonical)
		if canonical != inspection.CanonicalCommonDir {
			return false, nil
		}
	}
	superproject, err := GitScanOutput(inspection.CanonicalRoot, "rev-parse", "--show-superproject-working-tree")
	if err != nil {
		return false, err
	}
	if !utf8.Valid(superproject) {
		return false, errors.New("git returned non-UTF-8 superproject path")
	}
	return strings.TrimSpace(string(superproject)) == "", nil
}

func AddRepositoryScanDirectory(dbPath, path string, now int64) (string, error) {
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", fmt.Errorf("repository scan directory unavailable: %v", err)
	}
	canonical, err = filepath.Abs(canonical)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(canonical)
	if err != nil || !info.IsDir() {
		return "", errors.New("repository scan directory is not a directory")
	}
	projectHome, err := managementdb.ResolveProjectHomeRoot(dbPath)
	if err != nil {
		return "", err
	}
	if app.PathWithin(canonical, projectHome) {
		return "", fmt.Errorf("cannot add a scan directory inside OpenCode Projects (%s)", projectHome)
	}
	rawLibrary, err := managementdb.ConfiguredRepositoryLibraryRoot(dbPath)
	if err != nil {
		return "", err
	}
	libraryRoot, err := managementdb.ResolveRepositoryLibraryRoot(rawLibrary)
	if err != nil {
		return "", err
	}
	if app.PathWithin(canonical, libraryRoot) {
		return "", fmt.Errorf("cannot add a scan directory inside the repository library (%s)", libraryRoot)
	}
	uri, err := managementdb.SqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
	if err != nil {
		return "", err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return "", err
	}
	defer db.Close()
	_, err = db.Exec(`INSERT INTO repository_scan_directories(path, created_at, updated_at)
		VALUES (?, ?, ?) ON CONFLICT(path) DO UPDATE SET updated_at = excluded.updated_at`,
		canonical, now, now)
	if err != nil {
		return "", err
	}
	return canonical, nil
}

func RepositoryIsDisallowedByPath(dbPath, repositoryPath string) (bool, error) {
	uri, err := managementdb.SqliteFileURI(dbPath, "mode=ro")
	if err != nil {
		return false, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return false, err
	}
	defer db.Close()
	var exists bool
	err = db.QueryRow(`SELECT EXISTS(
		SELECT 1 FROM repository_disallowed d
		JOIN repository_catalog r ON r.id = d.repository_id
		WHERE r.repository_path = ? AND r.deleted_at IS NULL)`, repositoryPath).Scan(&exists)
	return exists, err
}

func RepositoryIsSoftDeleted(dbPath, repositoryPath string) (bool, error) {
	uri, err := managementdb.SqliteFileURI(dbPath, "mode=ro")
	if err != nil {
		return false, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return false, err
	}
	defer db.Close()
	var exists bool
	err = db.QueryRow(`SELECT EXISTS(SELECT 1 FROM repository_catalog WHERE repository_path = ? AND deleted_at IS NOT NULL)`,
		repositoryPath).Scan(&exists)
	return exists, err
}

func RepositoryDiscoveryName(path string) string {
	name := filepath.Base(path)
	if name == "" || name == "." || name == string(filepath.Separator) {
		return "Repository"
	}
	return name
}

func CatalogDiscoveredRepository(dbPath, id string, inspection GitRepositoryInspection, purpose *string, now int64) (app.Repository, error) {
	uri, err := managementdb.SqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
	if err != nil {
		return app.Repository{}, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return app.Repository{}, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return app.Repository{}, err
	}
	defer tx.Rollback()
	var existingID, existingName, existingIdentity string
	err = tx.QueryRow(`SELECT id, name, repository_identity FROM repository_catalog WHERE repository_path = ? AND deleted_at IS NULL LIMIT 1`,
		inspection.CanonicalRoot).Scan(&existingID, &existingName, &existingIdentity)
	if err == nil {
		identityChanged := existingIdentity != inspection.Identity
		if purpose == nil && !identityChanged {
			// Nothing changed: do not write or bump updated_at.
			if err := tx.Commit(); err != nil {
				return app.Repository{}, err
			}
			return app.Repository{ID: existingID, Name: existingName, Path: inspection.CanonicalRoot, Enabled: true}, nil
		}
		var newPurpose any
		if purpose != nil {
			newPurpose = *purpose
		}
		if _, err := tx.Exec(`UPDATE repository_catalog
			SET repository_identity = ?2,
			    purpose = CASE WHEN ?3 IS NULL THEN purpose ELSE ?3 END,
			    purpose_status = CASE WHEN ?3 IS NULL THEN purpose_status ELSE 'available' END,
			    updated_at = ?4
			WHERE id = ?1`, existingID, inspection.Identity, newPurpose, now); err != nil {
			return app.Repository{}, err
		}
		if err := tx.Commit(); err != nil {
			return app.Repository{}, err
		}
		return app.Repository{ID: existingID, Name: existingName, Path: inspection.CanonicalRoot, Enabled: true}, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return app.Repository{}, err
	}
	// Ensure a unique generated ID even inside the same millisecond.
	candidate := id
	for attempt := 0; ; attempt++ {
		if attempt > 0 {
			candidate = fmt.Sprintf("%s-%d", id, attempt)
		}
		var count int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM repository_catalog WHERE id = ?`, candidate).Scan(&count); err != nil {
			return app.Repository{}, err
		}
		if count == 0 {
			break
		}
	}
	name := RepositoryDiscoveryName(inspection.CanonicalRoot)
	purposeStatus := "unavailable"
	if purpose != nil {
		purposeStatus = "available"
	}
	_, err = tx.Exec(`INSERT INTO repository_catalog(
		id, name, repository_path, repository_identity, purpose, purpose_status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		candidate, name, inspection.CanonicalRoot, inspection.Identity, purpose, purposeStatus, now, now)
	if err != nil {
		return app.Repository{}, err
	}
	if err := tx.Commit(); err != nil {
		return app.Repository{}, err
	}
	return app.Repository{ID: candidate, Name: name, Path: inspection.CanonicalRoot, Enabled: true}, nil
}

func RetireMissingDiscoveredRepositories(dbPath, scanRoot string, discovered map[string]bool, pruned []string, now int64) error {
	uri, err := managementdb.SqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.Query(`SELECT id, repository_path FROM repository_catalog WHERE deleted_at IS NULL`)
	if err != nil {
		return err
	}
	type entry struct{ id, path string }
	var candidates []entry
	for rows.Next() {
		var e entry
		if err := rows.Scan(&e.id, &e.path); err != nil {
			rows.Close()
			return err
		}
		candidates = append(candidates, e)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, e := range candidates {
		if !app.PathWithin(e.path, scanRoot) || discovered[e.path] {
			continue
		}
		insidePruned := false
		for _, prunedPath := range pruned {
			if prunedPath != scanRoot && app.PathWithin(prunedPath, scanRoot) && app.PathWithin(e.path, prunedPath) {
				insidePruned = true
				break
			}
		}
		if insidePruned {
			continue
		}
		if _, err := tx.Exec(`UPDATE repository_catalog SET deleted_at = ?2 WHERE id = ?1 AND deleted_at IS NULL`, e.id, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type RepositoryScanResult struct {
	Repositories []app.Repository
	Errors       []string
}

func ScanRepositories(dbPath string, paths []string) (RepositoryScanResult, error) {
	if len(paths) == 0 {
		return RepositoryScanResult{}, errors.New("Choose at least one folder to scan.")
	}
	projectHome, err := managementdb.ResolveProjectHomeRoot(dbPath)
	if err != nil {
		return RepositoryScanResult{}, err
	}
	rawLibrary, err := managementdb.ConfiguredRepositoryLibraryRoot(dbPath)
	if err != nil {
		return RepositoryScanResult{}, err
	}
	libraryRoot, err := managementdb.ResolveRepositoryLibraryRoot(rawLibrary)
	if err != nil {
		return RepositoryScanResult{}, err
	}
	var candidates, pruned, completeRoots, errorsList []string
	visited := map[string]bool{}
	for _, path := range paths {
		scanRoot, err := ScanRepositoryDirs(path, projectHome, libraryRoot, &candidates, &pruned, visited)
		if err != nil {
			errorsList = append(errorsList, err.Error())
			continue
		}
		if _, err := AddRepositoryScanDirectory(dbPath, path, time.Now().UnixMilli()); err != nil {
			errorsList = append(errorsList, err.Error())
			continue
		}
		completeRoots = append(completeRoots, scanRoot)
	}
	var repositories []app.Repository
	seen := map[string]bool{}
	discovered := map[string]bool{}
	var failedCandidates []string
	for index, path := range candidates {
		if seen[path] {
			continue
		}
		seen[path] = true
		inspection, err := InspectRepositoryForDiscovery(path)
		if err != nil {
			failedCandidates = append(failedCandidates, path)
			errorsList = append(errorsList, fmt.Sprintf("%s: %v", path, err))
			continue
		}
		if inspection.CanonicalRoot != path {
			failedCandidates = append(failedCandidates, path)
			errorsList = append(errorsList, fmt.Sprintf("%s is not the verified Git repository root", path))
			continue
		}
		independent, err := IsIndependentRepositoryCheckout(inspection)
		if err != nil {
			failedCandidates = append(failedCandidates, path)
			errorsList = append(errorsList, fmt.Sprintf("%s: %v", path, err))
			continue
		}
		if !independent {
			continue
		}
		discovered[path] = true
		disallowed, err := RepositoryIsDisallowedByPath(dbPath, path)
		if err != nil {
			return RepositoryScanResult{}, err
		}
		if disallowed {
			continue
		}
		deleted, err := RepositoryIsSoftDeleted(dbPath, path)
		if err != nil {
			return RepositoryScanResult{}, err
		}
		if deleted {
			continue
		}
		now := time.Now().UnixMilli()
		id := fmt.Sprintf("repo-%d-%d", now, index)
		repo, err := CatalogDiscoveredRepository(dbPath, id, inspection, nil, now)
		if err != nil {
			failedCandidates = append(failedCandidates, path)
			errorsList = append(errorsList, fmt.Sprintf("%s: %v", path, err))
			continue
		}
		repositories = append(repositories, repo)
	}
	for _, scanRoot := range completeRoots {
		rootFailed := false
		for _, failed := range failedCandidates {
			if app.PathWithin(failed, scanRoot) {
				rootFailed = true
				break
			}
		}
		if rootFailed {
			continue
		}
		if err := RetireMissingDiscoveredRepositories(dbPath, scanRoot, discovered, pruned, time.Now().UnixMilli()); err != nil {
			errorsList = append(errorsList, err.Error())
		}
	}
	return RepositoryScanResult{Repositories: repositories, Errors: errorsList}, nil
}
