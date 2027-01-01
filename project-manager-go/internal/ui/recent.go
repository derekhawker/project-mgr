package ui

import (
	"fmt"
	"path/filepath"
	"sort"
	"time"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

type recentTicketEntry struct {
	Workspace workspace
	Ticket    ticketfiles.Ticket
	Label     string
	Modified  time.Time
}

type recentTicketGroup struct {
	Label   string
	Entries []recentTicketEntry
}

type recentState struct {
	entries    []recentTicketEntry
	loading    bool
	loaded     bool
	err        error
	generation uint64
}

func collectRecentTickets(ticketRoot string, workspaces []workspace) ([]recentTicketEntry, error) {
	var entries []recentTicketEntry
	for _, w := range workspaces {
		if !ticketfiles.ValidWorkspaceSlug(w.Slug) {
			continue
		}
		tickets, err := ticketfiles.ReadTickets(filepath.Join(ticketRoot, w.Slug))
		if err != nil {
			return nil, fmt.Errorf("%s: %w", w.Name, err)
		}
		for _, t := range tickets {
			if !t.HasWorkSession || t.WorkSessionID == "" || t.Status == "done" || t.Status == "cancelled" {
				continue
			}
			label := sidebarDisplayLabel(w, t)
			entries = append(entries, recentTicketEntry{Workspace: w, Ticket: t, Label: label, Modified: t.Modified})
		}
	}
	sort.SliceStable(entries, func(i, j int) bool {
		a, b := entries[i], entries[j]
		am, bm := ticketModifiedMillis(a.Modified), ticketModifiedMillis(b.Modified)
		if am != bm {
			return am > bm
		}
		if a.Ticket.Name != b.Ticket.Name {
			return a.Ticket.Name < b.Ticket.Name
		}
		return a.Workspace.ID < b.Workspace.ID
	})
	return entries, nil
}

// groupRecentTickets groups only consecutive entries with the same label.
// Recent order is modification time first, so equal labels can appear in
// separate groups when other tickets fall between them.
func groupRecentTickets(entries []recentTicketEntry) []recentTicketGroup {
	var groups []recentTicketGroup
	lastKey := ""
	for _, entry := range entries {
		display := sidebarDisplayLabel(entry.Workspace, entry.Ticket)
		if display == "" {
			display = entry.Workspace.Name
		}
		key := sidebarLabelKey(display)
		if len(groups) == 0 || key != lastKey {
			groups = append(groups, recentTicketGroup{Label: display})
			lastKey = key
		}
		groups[len(groups)-1].Entries = append(groups[len(groups)-1].Entries, entry)
	}
	return groups
}

func (s *appState) loadRecentTickets(window *gui.Window) {
	s.recent.generation++
	generation := s.recent.generation
	s.recent.loading = true
	s.recent.err = nil
	root := s.ticketRoot
	workspaces := append([]workspace(nil), s.workspaces...)
	go func() {
		entries, err := collectRecentTickets(root, workspaces)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.recent.generation != generation {
				return
			}
			current.recent.loading = false
			current.recent.loaded = true
			current.recent.err = err
			if err == nil {
				current.recent.entries = entries
			}
		})
	}()
}

// openTicketForWork leaves transient destinations and enters the ticket work
// flow for the exact ticket. Selecting a ticket never shows the Workspace
// tickets loading interstitial: same-Workspace clicks start work directly, and
// cross-Workspace clicks start work immediately while the owning Workspace's
// ticket list loads quietly in the background.
func (s *appState) openTicketForWork(window *gui.Window, w workspace, filename string) {
	s.pendingWorkName = ""
	s.activeQuickRequestID = ""
	s.quickPage = quickRequestPageState{}
	s.showQuickRequests = false
	s.quickRequests.deleteMode = false
	s.quickRequests.selectedDelete = nil
	s.closePullRequestToolTerminal()
	s.leaveChangeReview(window)
	s.showRepositories = false
	s.showPullRequests = false
	s.showPorts = false
	s.showWorkspaces = false
	s.showTicketsDestination = false
	s.workspaceTerminal.Visible = false
	s.workspaceTerminal.Error = nil
	s.ticketActionError, s.ticketActionNotice = nil, ""

	if s.selectedWorkspace == w.ID {
		if s.work.Active && !s.work.Standalone && s.work.WorkspaceID == w.ID &&
			s.work.TicketName == filename && s.work.Loading {
			// The ticket is already opening; reveal its work page while the
			// pending launch completes.
			s.showWorkPage = true
			s.resetTicketWorkSidebarForTab()
			s.selected = []string{filename}
			s.focusActiveWorkTerminal(window)
			return
		}
		if s.work.Active && !s.work.Standalone && s.work.WorkspaceID == w.ID &&
			s.work.TicketName == filename {
			s.startWork(window, w, filename, workSessionOptions{})
			return
		}
		s.closeWorkbench()
		s.startWork(window, w, filename, workSessionOptions{})
		return
	}

	// Switching Workspaces keeps ticket-owned tool terminals alive for their
	// owning tickets (Workspace deletion or ticket cancellation cleans them up).
	// The previous Workspace's terminal page and workbench close, then the ticket
	// opens immediately while the new Workspace's ticket list is read off the UI
	// thread without hiding the work page behind a loading skeleton.
	s.closeWorkbench()
	s.closeWorkspaceToolTerminals()
	s.beginWorkspaceTicketLoad(window, w)
	s.startWork(window, w, filename, workSessionOptions{})
}

func findWorkspace(workspaces []workspace, id string) (workspace, bool) {
	for _, w := range workspaces {
		if w.ID == id {
			return w, true
		}
	}
	return workspace{}, false
}
