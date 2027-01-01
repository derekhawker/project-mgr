package ui

import (
	"database/sql"
	"fmt"
	"net/url"
	"path/filepath"

	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
	_ "modernc.org/sqlite"
)

func readWorkspaces(path string) ([]workspace, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	uri := (&url.URL{Scheme: "file", Path: absolute, RawQuery: "mode=ro"}).String()
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id, name, slug FROM workspaces WHERE kind = 'regular' AND status = 'active' ORDER BY name COLLATE NOCASE, id`)
	if err != nil {
		return nil, fmt.Errorf("load Workspaces: %w", err)
	}
	defer rows.Close()
	var result []workspace
	for rows.Next() {
		var w workspace
		if err := rows.Scan(&w.ID, &w.Name, &w.Slug); err != nil {
			return nil, err
		}
		result = append(result, w)
	}
	return result, rows.Err()
}

// loadWorkspace keeps disk I/O off the UI thread. A generation guards against
// an earlier read completing after the user selects a different Workspace.
func (s *appState) loadWorkspace(window *gui.Window, w workspace) {
	if s.selectedWorkspace != w.ID {
		// Ticket-owned tool terminals stay alive across Workspace switches until
		// their Workspace is deleted or their ticket is cancelled/restored.
		s.closeWorkbench()
		s.closeWorkspaceToolTerminals()
	} else {
		// Selecting the Workspace returns to its ticket browser; its terminal
		// page can be reopened from Tools without losing running shells.
		s.workspaceTerminal.Visible = false
		s.workspaceTerminal.Error = nil
	}
	// Leaving a Quick Request destination hides its terminal without stopping it.
	s.activeQuickRequestID = ""
	s.quickPage = quickRequestPageState{}
	s.showQuickRequests = false
	s.quickRequests.deleteMode = false
	s.quickRequests.selectedDelete = nil
	s.closePullRequestToolTerminal()
	s.leaveChangeReview(window)
	s.showWorkPage = false
	s.showTicketsDestination = false
	s.showPullRequests = false
	s.showWorkspaces = false
	s.showSettings = false
	s.settingsSection = ""
	s.sidebarMode = sidebarModeTickets
	s.beginWorkspaceTicketLoad(window, w)
}

// beginWorkspaceTicketLoad selects w and reads its active ticket list off the
// UI thread for the Workspace browser. Callers own page visibility: loadWorkspace
// shows the browser loading state, while ticket navigation leaves the work page
// visible and lets the list fill in behind it.
func (s *appState) beginWorkspaceTicketLoad(window *gui.Window, w workspace) {
	s.pendingTicketRefresh = false
	s.workspaceLoading = true
	s.generation++
	generation := s.generation
	s.selectedWorkspace, s.workspace = w.ID, w.Name
	s.selected, s.tickets, s.options = nil, nil, nil
	s.err, s.loading = nil, true
	s.archived, s.refreshing, s.listError = false, false, nil
	s.ticketActionError, s.ticketActionNotice = nil, ""
	s.workspaceCheckout = ""
	root, dbPath := s.ticketRoot, s.dataPath
	go func() {
		result := &appState{ticketRoot: root, workspaces: []workspace{w}}
		err := result.selectWorkspace(w.ID)
		checkout := ""
		if _, repoPath, bindErr := managementdb.WorkspaceRepositoryBinding(dbPath, w.ID); bindErr == nil {
			checkout = repoPath
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.generation == generation && current.selectedWorkspace == w.ID {
				current.workspaceCheckout = checkout
			}
			current.applyWorkspaceLoad(generation, result, err)
			if err == nil && current.generation == generation && current.pendingWorkName != "" {
				name := current.pendingWorkName
				current.pendingWorkName = ""
				if selected, ok := findWorkspace(current.workspaces, current.selectedWorkspace); ok {
					current.startWork(window, selected, name, workSessionOptions{})
				}
			} else if err != nil {
				current.pendingWorkName = ""
			}
			if current.generation == generation && current.pendingTicketRefresh {
				current.pendingTicketRefresh = false
				if err == nil {
					current.refreshTickets(window)
				}
			}
		})
	}()
}

func (s *appState) applyWorkspaceLoad(generation uint64, result *appState, err error) {
	if s.generation != generation {
		return
	}
	s.tickets, s.options = result.tickets, result.options
	s.err, s.loading, s.workspaceLoading = err, false, false
	if err == nil {
		s.rebuildTicketOptions()
	}
}

func (s *appState) sortMode() string {
	if s.archived {
		if s.archiveSort == "" {
			return "archived"
		}
		return s.archiveSort
	}
	if s.activeSort == "" {
		return "status"
	}
	return s.activeSort
}

func (s *appState) rebuildTicketOptions() {
	ticketfiles.SortTickets(s.tickets, s.sortMode())
	s.options = nil
	for _, t := range s.tickets {
		option := guiTicketOption(t)
		if s.archived {
			date := t.ArchivedAt
			if date.IsZero() {
				date = t.Modified
			}
			option.Name += "   " + date.Format("Jan 2, 2006")
		}
		s.options = append(s.options, option)
	}
}

// refreshTickets preserves the visible list while loading. Earlier reads are
// discarded when the selected Workspace or scope changes.
func (s *appState) refreshTickets(window *gui.Window) {
	if s.workspaceLoading {
		s.pendingTicketRefresh = true
		return
	}
	var selected workspace
	for _, w := range s.workspaces {
		if w.ID == s.selectedWorkspace {
			selected = w
			break
		}
	}
	if selected.ID == "" {
		return
	}
	if !ticketfiles.ValidWorkspaceSlug(selected.Slug) {
		s.listError = fmt.Errorf("invalid Workspace ticket location")
		return
	}
	s.generation++
	generation, archived := s.generation, s.archived
	dir := filepath.Join(s.ticketRoot, selected.Slug)
	if archived {
		dir = filepath.Join(dir, "archived")
	}
	s.refreshing, s.listError = true, nil
	go func() {
		tickets, err := ticketfiles.ReadTickets(dir)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.generation != generation {
				return
			}
			current.refreshing, current.loading, current.listError = false, false, err
			if err != nil {
				return
			}
			current.tickets = tickets
			current.rebuildTicketOptions()
			if len(current.selected) > 0 {
				found := false
				for _, t := range tickets {
					if t.Name == current.selected[0] {
						found = true
						break
					}
				}
				if !found {
					current.selected = nil
				}
			}
		})
	}()
}

func (s *appState) selectWorkspace(id string) error {
	s.selected = nil
	s.selectedWorkspace = ""
	s.tickets = nil
	s.options = nil
	for _, w := range s.workspaces {
		if w.ID != id {
			continue
		}
		if !ticketfiles.ValidWorkspaceSlug(w.Slug) {
			return fmt.Errorf("invalid Workspace ticket location")
		}
		s.selectedWorkspace = w.ID
		s.workspace = w.Name
		tickets, err := ticketfiles.ReadTickets(filepath.Join(s.ticketRoot, w.Slug))
		if err != nil {
			return err
		}
		s.tickets = tickets
		for _, t := range tickets {
			s.options = append(s.options, guiTicketOption(t))
		}
		return nil
	}
	return fmt.Errorf("Workspace not found")
}
