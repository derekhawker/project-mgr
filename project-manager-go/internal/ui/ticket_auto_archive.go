package ui

import (
	"context"
	"fmt"
	"strings"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

type ticketAutoArchiveState struct {
	stop    chan struct{}
	done    chan struct{}
	running bool
	pending bool
}

type ticketAutoArchiveMove struct {
	WorkspaceID   string
	WorkspaceName string
	Filename      string
	Status        string
}

type ticketAutoArchiveResult struct {
	moved    []ticketAutoArchiveMove
	failures []string
}

// ticketAutoArchivePass is a seam for focused coordinator tests that need to
// hold a pass open while triggers and shutdown arrive.
var ticketAutoArchivePass = passTicketAutoArchive

func passTicketAutoArchive(stop <-chan struct{}, ticketRoot string, workspaces []workspace) ticketAutoArchiveResult {
	var result ticketAutoArchiveResult
	select {
	case <-stop:
		return result
	default:
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	targets := make([]ticketfiles.WorkspaceTicketDirectory, 0, len(workspaces))
	for _, w := range workspaces {
		targets = append(targets, ticketfiles.WorkspaceTicketDirectory{ID: w.ID, Name: w.Name, Slug: w.Slug})
	}
	archive := ticketfiles.ArchiveTerminalTicketsInWorkspaces(ctx, ticketRoot, targets)
	for _, moved := range archive.Moved {
		result.moved = append(result.moved, ticketAutoArchiveMove{
			WorkspaceID: moved.WorkspaceID, WorkspaceName: moved.WorkspaceName, Filename: moved.Name, Status: moved.Status,
		})
	}
	for _, failure := range archive.Failures {
		if failure.Name != "" {
			result.failures = append(result.failures, fmt.Sprintf("%s / %s: %v", failure.WorkspaceName, failure.Name, failure.Err))
		} else {
			result.failures = append(result.failures, fmt.Sprintf("%s: %v", failure.WorkspaceName, failure.Err))
		}
	}
	return result
}

// startTicketAutoArchive wires the background coordinator at application
// startup. A stopped coordinator is not restarted implicitly.
func (s *appState) startTicketAutoArchive(window *gui.Window) {
	if s.ticketArchive.stop != nil {
		return
	}
	s.ticketArchive.stop = make(chan struct{})
	s.triggerTicketAutoArchive(window)
}

// triggerTicketAutoArchive is called on the UI thread. It captures the current
// active Workspace list and coalesces triggers while a pass is already running.
func (s *appState) triggerTicketAutoArchive(window *gui.Window) {
	if s.ticketArchive.stop == nil {
		return
	}
	if s.ticketArchive.running {
		s.ticketArchive.pending = true
		return
	}
	s.beginTicketAutoArchivePass(window)
}

func (s *appState) beginTicketAutoArchivePass(window *gui.Window) {
	stop := s.ticketArchive.stop
	if stop == nil {
		return
	}
	root := s.ticketRoot
	workspaces := append([]workspace(nil), s.workspaces...)
	done := make(chan struct{})
	s.ticketArchive.running = true
	s.ticketArchive.pending = false
	s.ticketArchive.done = done
	go func() {
		defer close(done)
		result := ticketAutoArchivePass(stop, root, workspaces)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.ticketArchive.stop != stop {
				return
			}
			current.applyTicketAutoArchiveResult(window, stop, result)
		})
	}()
}

func (s *appState) applyTicketAutoArchiveResult(window *gui.Window, stop chan struct{}, result ticketAutoArchiveResult) {
	if s.ticketArchive.stop != stop {
		return
	}
	s.ticketArchive.running = false
	s.ticketArchive.done = nil
	if len(result.failures) > 0 {
		s.ticketArchiveNotice = "Could not archive finished tickets: " + strings.Join(result.failures, "; ")
	} else {
		s.ticketArchiveNotice = ""
	}
	if len(result.moved) > 0 {
		s.reconcileOpenWorkTicketAfterArchive(window, result.moved)
		s.refreshTicketData(window)
	}
	if s.ticketArchive.pending && s.ticketArchive.stop == stop {
		s.ticketArchive.pending = false
		s.triggerTicketAutoArchive(window)
	}
}

// reconcileOpenWorkTicketAfterArchive keeps an open workbench attached to its
// ticket when auto-archiving moves that file underneath it. The session and
// terminal stay open; only the ticket's scope/completion and Ticket tab path
// change so Retry, loading, and tab close use archived storage.
func (s *appState) reconcileOpenWorkTicketAfterArchive(window *gui.Window, moves []ticketAutoArchiveMove) {
	if !s.work.Active || s.work.Standalone || s.work.WorkspaceID == "" || s.work.TicketName == "" {
		return
	}
	for _, move := range moves {
		if move.WorkspaceID != s.work.WorkspaceID || move.Filename != s.work.TicketName {
			continue
		}
		s.work.scopeRevision++
		s.work.Archived = true
		s.work.Completed = move.Status == "done"
		s.work.Cancelled = move.Status == "cancelled"
		if ws, ok := findWorkspace(s.workspaces, move.WorkspaceID); ok {
			s.loadWorkTicket(window, s.work.generation, move.Filename, ws, true)
		}
		return
	}
}

func (s *appState) stopTicketAutoArchive() {
	if s.ticketArchive.stop == nil {
		return
	}
	stop := s.ticketArchive.stop
	done := s.ticketArchive.done
	close(stop)
	s.ticketArchive = ticketAutoArchiveState{}
	s.ticketArchiveNotice = ""
	if done != nil {
		<-done
	}
}
