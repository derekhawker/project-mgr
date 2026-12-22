package ui

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"sort"
	"strings"
	"time"

	app "github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	repoops "github.com/derekhawker/project-mgr/project-manager-go/internal/repositories"
	"github.com/go-gui-org/go-gui/gui"
)

type repositoryPageData struct {
	Directories  []repositoryDirectory
	Repositories []repository
	LibraryRoot  string
}

// readRepositories reads the existing catalog without scanning or modifying it.
func readRepositories(path string) ([]repository, error) {
	page, err := readRepositoryPage(path)
	if err != nil {
		return nil, err
	}
	return page.Repositories, nil
}

func readRepositoryPage(path string) (repositoryPageData, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return repositoryPageData{}, err
	}
	uri := (&url.URL{Scheme: "file", Path: absolute, RawQuery: "mode=ro"}).String()
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return repositoryPageData{}, err
	}
	defer db.Close()
	directoryRows, err := db.Query(`SELECT path FROM repository_scan_directories ORDER BY path`)
	if err != nil {
		return repositoryPageData{}, fmt.Errorf("load repository directories: %w", err)
	}
	var directories []repositoryDirectory
	for directoryRows.Next() {
		var path string
		if err := directoryRows.Scan(&path); err != nil {
			directoryRows.Close()
			return repositoryPageData{}, err
		}
		directories = append(directories, repositoryDirectory{Path: path})
	}
	if err := directoryRows.Err(); err != nil {
		directoryRows.Close()
		return repositoryPageData{}, err
	}
	directoryRows.Close()
	rows, err := db.Query(`SELECT r.id, r.name, r.repository_path,
		NOT EXISTS (SELECT 1 FROM repository_disallowed d WHERE d.repository_id = r.id)
		FROM repository_catalog r WHERE r.deleted_at IS NULL ORDER BY r.name COLLATE NOCASE, r.repository_path COLLATE NOCASE`)
	if err != nil {
		return repositoryPageData{}, fmt.Errorf("load repository catalog: %w", err)
	}
	defer rows.Close()
	var repositories []repository
	for rows.Next() {
		var r repository
		if err := rows.Scan(&r.ID, &r.Name, &r.Path, &r.Enabled); err != nil {
			return repositoryPageData{}, err
		}
		repositories = append(repositories, r)
	}
	if err := rows.Err(); err != nil {
		return repositoryPageData{}, err
	}
	for _, r := range repositories {
		bestIndex := -1
		bestDepth := -1
		for index, directory := range directories {
			if directory.Path == "" || !app.PathWithin(r.Path, directory.Path) {
				continue
			}
			depth := len(repoops.RepositoryPathParts(directory.Path))
			if depth > bestDepth {
				bestDepth = depth
				bestIndex = index
			}
		}
		if bestIndex >= 0 {
			directories[bestIndex].Repositories = append(directories[bestIndex].Repositories, r)
		}
	}
	libraryRoot := managementdb.DefaultRepositoryLibraryRoot
	var storedLibraryRoot string
	switch err := db.QueryRow(`SELECT value FROM settings WHERE key = 'repository_library_root'`).Scan(&storedLibraryRoot); {
	case err == nil:
		if strings.TrimSpace(storedLibraryRoot) != "" {
			libraryRoot = storedLibraryRoot
		}
	case errors.Is(err, sql.ErrNoRows):
	default:
		return repositoryPageData{}, fmt.Errorf("load repository library location: %w", err)
	}
	return repositoryPageData{Directories: directories, Repositories: repositories, LibraryRoot: libraryRoot}, nil
}

type repositoryPageState struct {
	repositories      []repository
	directories       []repositoryDirectory
	search            string
	loading, loaded   bool
	hasSnapshot       bool
	err               error
	generation        uint64
	loadGeneration    uint64
	pendingID         string
	mutationError     error
	scanning          bool
	scanGeneration    uint64
	scanError         error
	scanNotice        string
	collapsed         map[string]bool
	libraryPath       string
	librarySavedPath  string
	libraryDirty      bool
	librarySaving     bool
	libraryGeneration uint64
	libraryTimerSeq   uint64
	libraryError      error
	libraryStatus     string
	deleteMode        bool
	selectedDelete    map[string]bool
	deleteConfirm     bool
	deleting          bool
	deleteError       error
}

// setRepositoryEnabled makes one catalog-only change; it never touches Git or
// creates the management database. Check active identity within the transaction.
func setRepositoryEnabled(path, id string, enabled bool) error {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	uri := (&url.URL{Scheme: "file", Path: absolute, RawQuery: "mode=rw&_pragma=busy_timeout%283000%29"}).String()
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
	var found bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM repository_catalog WHERE id = ? AND deleted_at IS NULL)`, id).Scan(&found); err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("repository is no longer in the catalog")
	}
	if enabled {
		_, err = tx.ExecContext(ctx, `DELETE FROM repository_disallowed WHERE repository_id = ?`, id)
	} else {
		_, err = tx.ExecContext(ctx, `INSERT INTO repository_disallowed(repository_id, created_at) VALUES (?, ?) ON CONFLICT(repository_id) DO NOTHING`, id, time.Now().UnixMilli())
	}
	if err != nil {
		return err
	}
	return tx.Commit()
}

func updateRepositoryEnabledInState(state *repositoryPageState, id string, enabled bool) {
	for index := range state.repositories {
		if state.repositories[index].ID == id {
			state.repositories[index].Enabled = enabled
		}
	}
	for directoryIndex := range state.directories {
		repositories := state.directories[directoryIndex].Repositories
		for index := range repositories {
			if repositories[index].ID == id {
				repositories[index].Enabled = enabled
			}
		}
	}
}

func (s *appState) applyRepositoryPageResult(state *repositoryPageState, result repositoryPageData) {
	state.repositories = result.Repositories
	state.directories = result.Directories
	state.hasSnapshot = true
	state.librarySavedPath = result.LibraryRoot
	if !state.libraryDirty {
		state.libraryPath = result.LibraryRoot
	}
}

func (s *appState) changeRepositoryEnabled(window *gui.Window, repo repository) {
	p := &s.repositoryState
	if p.pendingID != "" || p.loading || p.scanning || p.deleting {
		return
	}
	previous := repo.Enabled
	target := !previous
	p.pendingID, p.mutationError = repo.ID, nil
	p.generation++
	mutationGeneration := p.generation
	// Auto-sync controls keep the loaded catalog in place: reflect the desired
	// state optimistically, disable the controls while it persists, and roll
	// back without inserting a loader row if the write fails. Bumping the
	// generation invalidates any earlier read still in flight.
	updateRepositoryEnabledInState(p, repo.ID, target)
	path := s.dataPath
	go func() {
		writeErr := setRepositoryEnabled(path, repo.ID, target)
		var result repositoryPageData
		var readErr error
		if writeErr == nil {
			result, readErr = readRepositoryPage(path)
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.repositoryState
			if p.pendingID != repo.ID {
				return
			}
			p.pendingID = ""
			if p.generation != mutationGeneration {
				if writeErr != nil {
					p.mutationError = writeErr
				} else if readErr != nil {
					p.mutationError = readErr
				}
				return
			}
			if writeErr != nil {
				updateRepositoryEnabledInState(p, repo.ID, previous)
				p.mutationError = writeErr
				return
			}
			p.mutationError = nil
			if readErr != nil {
				p.mutationError = readErr
				return
			}
			current.applyRepositoryPageResult(p, result)
		})
	}()
}

func (s *appState) loadRepositories(window *gui.Window) {
	p := &s.repositoryState
	if p.deleting {
		return
	}
	p.generation++
	generation, path := p.generation, s.dataPath
	p.loadGeneration++
	loadGeneration := p.loadGeneration
	p.loading, p.err = true, nil
	go func() {
		result, err := readRepositoryPage(path)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.repositoryState
			// A newer load owns the loading flag and the page snapshot. An
			// older load still clears the flag when no newer load replaced it
			// (for example after a delete invalidated this generation), so a
			// stale result cannot wedge the page in its loading state.
			if p.loadGeneration == loadGeneration {
				p.loading = false
			}
			if p.generation != generation {
				return
			}
			p.loaded, p.err = true, err
			if err == nil {
				current.applyRepositoryPageResult(p, result)
			}
		})
	}()
}

// reloadRepositoriesQuietly refreshes the catalog after an explicit action
// without replacing content with a loading view or shifting the page.
func (s *appState) reloadRepositoriesQuietly(window *gui.Window) {
	p := &s.repositoryState
	if p.pendingID != "" || p.deleting {
		return
	}
	p.generation++
	generation, path := p.generation, s.dataPath
	go func() {
		result, err := readRepositoryPage(path)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.repositoryState
			if p.generation != generation {
				return
			}
			if err != nil {
				p.mutationError = fmt.Errorf("refresh repositories: %w", err)
				return
			}
			current.applyRepositoryPageResult(p, result)
		})
	}()
}

func (s *appState) openAddDirectoryPicker(window *gui.Window) {
	if s.repositoryState.scanning {
		return
	}
	s.repositoryState.scanError = nil
	s.repositoryState.scanNotice = ""
	startDir := managementdb.RepositoryPickerStartDir(s.dataPath)
	window.NativeFolderDialog(gui.NativeFolderDialogCfg{
		Title: "Add repository directories", StartDir: startDir,
		OnDone: func(result gui.NativeDialogResult, window *gui.Window) {
			if result.Status == gui.DialogCancel {
				return
			}
			if result.Status == gui.DialogError {
				message := result.ErrorMessage
				if message == "" {
					message = result.ErrorCode
				}
				window.QueueCommand(func(window *gui.Window) {
					defer window.InvalidateLayout()
					current := gui.State[appState](window)
					current.repositoryState.scanError = fmt.Errorf("folder picker failed: %s", message)
				})
				return
			}
			paths := result.PathStrings()
			if len(paths) == 0 {
				return
			}
			window.QueueCommand(func(window *gui.Window) {
				defer window.InvalidateLayout()
				gui.State[appState](window).scanRepositoryDirectories(window, paths)
			})
		},
	})
}

func (s *appState) chooseRepositoryLibrary(window *gui.Window) {
	if s.repositoryState.librarySaving || s.repositoryState.loading {
		return
	}
	s.repositoryState.libraryError = nil
	s.repositoryState.libraryStatus = ""
	startDir := managementdb.RepositoryPickerStartDir(s.dataPath)
	window.NativeFolderDialog(gui.NativeFolderDialogCfg{
		Title: "Choose repository library location", StartDir: startDir,
		OnDone: func(result gui.NativeDialogResult, window *gui.Window) {
			if result.Status == gui.DialogCancel {
				return
			}
			if result.Status == gui.DialogError {
				message := result.ErrorMessage
				if message == "" {
					message = result.ErrorCode
				}
				window.QueueCommand(func(window *gui.Window) {
					defer window.InvalidateLayout()
					gui.State[appState](window).repositoryState.libraryError = errors.New("folder picker failed: " + message)
				})
				return
			}
			paths := result.PathStrings()
			if len(paths) == 0 {
				return
			}
			window.QueueCommand(func(window *gui.Window) {
				defer window.InvalidateLayout()
				current := gui.State[appState](window)
				p := &current.repositoryState
				p.libraryPath = paths[0]
				p.libraryDirty = p.libraryPath != p.librarySavedPath
				current.commitRepositoryLibrary(window)
			})
		},
	})
}

// scheduleRepositoryLibrarySave commits typed library paths after five
// seconds without further changes; OnTextCommit and folder selection save
// immediately and cancel the pending timer.
func (s *appState) scheduleRepositoryLibrarySave(window *gui.Window) {
	p := &s.repositoryState
	p.libraryTimerSeq++
	seq := p.libraryTimerSeq
	if !p.libraryDirty || p.librarySaving || p.loading {
		return
	}
	time.AfterFunc(5*time.Second, func() {
		window.QueueCommand(func(win *gui.Window) {
			cur := gui.State[appState](win)
			p := &cur.repositoryState
			if p.libraryTimerSeq != seq || !p.libraryDirty || p.librarySaving || p.loading {
				return
			}
			cur.commitRepositoryLibrary(win)
		})
	})
}

func (s *appState) commitRepositoryLibrary(window *gui.Window) {
	p := &s.repositoryState
	p.libraryTimerSeq++
	if p.librarySaving || p.loading {
		return
	}
	raw := p.libraryPath
	if raw == p.librarySavedPath {
		p.libraryDirty = false
		p.libraryError = nil
		return
	}
	p.libraryGeneration++
	generation := p.libraryGeneration
	p.librarySaving = true
	p.libraryError = nil
	p.libraryStatus = "Saving repository library location…"
	dbPath := s.dataPath
	go func() {
		saved, err := managementdb.SaveRepositoryLibraryRoot(dbPath, raw)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.repositoryState
			if p.libraryGeneration != generation {
				return
			}
			p.librarySaving = false
			if err != nil {
				p.libraryStatus = ""
				p.libraryError = err
				return
			}
			p.librarySavedPath = saved
			if p.libraryPath == raw {
				p.libraryPath = saved
			}
			p.libraryDirty = p.libraryPath != saved
			p.libraryStatus = "Repository library location saved."
			p.libraryError = nil
			if p.libraryDirty {
				current.scheduleRepositoryLibrarySave(window)
			}
		})
	}()
}

func (s *appState) scanRepositoryDirectories(window *gui.Window, paths []string) {
	p := &s.repositoryState
	if p.scanning {
		return
	}
	p.scanGeneration++
	generation := p.scanGeneration
	p.scanning = true
	p.scanError, p.scanNotice = nil, ""
	dbPath := s.dataPath
	go func() {
		result, err := repoops.ScanRepositories(dbPath, paths)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.repositoryState
			if p.scanGeneration != generation {
				return
			}
			p.scanning = false
			if err != nil {
				p.scanError = err
				return
			}
			if len(result.Errors) > 0 {
				p.scanError = fmt.Errorf("%s", strings.Join(result.Errors, "; "))
			}
			if len(result.Repositories) > 0 {
				p.scanNotice = fmt.Sprintf("Discovered %d repositories.", len(result.Repositories))
			} else {
				p.scanNotice = "Scan finished; no new repositories were discovered."
			}
			current.reloadRepositoriesQuietly(window)
		})
	}()
}

func matchingRepositories(repositories []repository, search string) []repository {
	query := strings.ToLower(strings.TrimSpace(search))
	var matches []repository
	for _, r := range repositories {
		if strings.Contains(strings.ToLower(r.Name), query) || strings.Contains(strings.ToLower(r.Path), query) {
			matches = append(matches, r)
		}
	}
	return matches
}

// softDeleteRepositories marks selected catalog rows deleted in one transaction.
// Files, Workspace associations, and OpenCode sessions are untouched.
func softDeleteRepositories(dbPath string, ids []string, deletedAt int64) error {
	seen := map[string]bool{}
	var unique []string
	for _, id := range ids {
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return errors.New("select at least one repository to delete")
	}
	uri, err := managementdb.SqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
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
	for _, id := range unique {
		var exists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM repository_catalog WHERE id = ?)`, id).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return fmt.Errorf("repository %s was not found", id)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE repository_catalog SET deleted_at = ?2 WHERE id = ?1 AND deleted_at IS NULL`, id, deletedAt); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *appState) startRepositoryDeleteMode(id string) {
	p := &s.repositoryState
	if p.pendingID != "" || p.loading || p.scanning || p.deleting {
		return
	}
	p.deleteMode = true
	p.deleteConfirm = false
	p.deleteError = nil
	p.selectedDelete = map[string]bool{id: true}
}

func (s *appState) cancelRepositoryDeleteMode() {
	p := &s.repositoryState
	if p.deleting {
		return
	}
	p.deleteMode = false
	p.deleteConfirm = false
	p.selectedDelete = nil
	p.deleteError = nil
}

func (s *appState) toggleRepositoryDelete(id string) {
	p := &s.repositoryState
	if p.deleting {
		return
	}
	if p.selectedDelete == nil {
		p.selectedDelete = map[string]bool{}
	}
	if p.selectedDelete[id] {
		delete(p.selectedDelete, id)
	} else {
		p.selectedDelete[id] = true
	}
	p.deleteConfirm = false
}

func (s *appState) deleteSelectedRepositories(window *gui.Window) {
	p := &s.repositoryState
	if !p.deleteMode || p.deleting || len(p.selectedDelete) == 0 {
		return
	}
	ids := make([]string, 0, len(p.selectedDelete))
	for id, selected := range p.selectedDelete {
		if selected {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	p.deleting = true
	p.deleteConfirm = false
	p.deleteError = nil
	p.generation++
	generation := p.generation
	dbPath := s.dataPath
	window.InvalidateLayout()
	go func() {
		writeErr := softDeleteRepositories(dbPath, ids, time.Now().UnixMilli())
		var result repositoryPageData
		var readErr error
		if writeErr == nil {
			result, readErr = readRepositoryPage(dbPath)
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.repositoryState
			// This delete is the only in-flight delete (delete mode blocks a
			// second one), so its completion always releases the busy flag,
			// even when another action has invalidated the page generation.
			p.deleting = false
			if writeErr != nil {
				p.deleteError = fmt.Errorf("Delete repositories: %v", writeErr)
				return
			}
			// The mutation committed. Leave delete mode and clear the
			// selection before reconciling the catalog, regardless of whether
			// this result can still be applied to the current snapshot.
			p.deleteMode = false
			p.deleteConfirm = false
			p.selectedDelete = nil
			p.deleteError = nil
			if p.generation != generation {
				current.reloadRepositoriesQuietly(window)
				current.loadWorkspaceCounts(window)
				return
			}
			if readErr != nil {
				current.reloadRepositoriesQuietly(window)
				current.loadWorkspaceCounts(window)
				return
			}
			current.applyRepositoryPageResult(p, result)
			current.loadWorkspaceCounts(window)
		})
	}()
}
