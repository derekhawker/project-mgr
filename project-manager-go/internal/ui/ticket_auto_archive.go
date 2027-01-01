package ui

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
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

type ticketArchiveFailure struct {
	WorkspaceName string
	Filename      string
	Reason        string
}

type ticketAutoArchiveResult struct {
	moved    []ticketAutoArchiveMove
	failures []ticketArchiveFailure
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
		result.failures = append(result.failures, ticketArchiveFailure{
			WorkspaceName: failure.WorkspaceName,
			Filename:      failure.Name,
			Reason:        ticketArchiveFailureReason(failure.Err),
		})
	}
	return result
}

// ticketArchiveFailureReason maps known safe-move failures to short human
// reasons and otherwise keeps the raw error detail.
func ticketArchiveFailureReason(err error) string {
	if err == nil {
		return "unknown error"
	}
	message := err.Error()
	switch {
	case errors.Is(err, fs.ErrExist):
		return "destination already exists"
	case errors.Is(err, fs.ErrPermission):
		return "permission denied"
	case strings.Contains(message, "Ticket changed during move"),
		strings.Contains(message, "Ticket changed before replacement"):
		return "ticket changed during move"
	case strings.Contains(message, "Could not remove original ticket"),
		strings.Contains(message, "Could not move ticket; both copies were retained"):
		return "original ticket could not be removed"
	case strings.Contains(message, "read ticket:"):
		return "ticket could not be read"
	default:
		return message
	}
}

func ticketArchiveFailureLine(failure ticketArchiveFailure) string {
	workspace := strings.TrimSpace(failure.WorkspaceName)
	if workspace == "" {
		workspace = "Workspace"
	}
	filename := strings.TrimSpace(failure.Filename)
	reason := strings.TrimSpace(failure.Reason)
	if reason == "" {
		reason = "unknown error"
	}
	if filename == "" {
		return fmt.Sprintf("%s — %s", workspace, reason)
	}
	return fmt.Sprintf("%s · %s — %s", workspace, filename, reason)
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
		lines := make([]string, 0, len(result.failures))
		for _, failure := range result.failures {
			lines = append(lines, ticketArchiveFailureLine(failure))
		}
		s.ticketArchiveNotice = strings.Join(lines, "\n")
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
