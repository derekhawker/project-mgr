package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

type workspaceCount struct {
	count int
	err   error
}

// loadWorkspaceCounts updates each workspace independently, without changing
// the selected workspace or reading from the UI thread.
func (s *appState) loadWorkspaceCounts(window *gui.Window) {
	s.countGeneration++
	generation, root := s.countGeneration, s.ticketRoot
	workspaces := append([]workspace(nil), s.workspaces...)
	if s.workspaceCounts == nil {
		s.workspaceCounts = make(map[string]workspaceCount)
	}
	go func() {
		for _, w := range workspaces {
			result := workspaceCount{}
			if w.Slug == "" || w.Slug == "." || w.Slug == ".." || strings.ContainsAny(w.Slug, `/\`) {
				result.err = fmt.Errorf("invalid Workspace ticket location")
			} else {
				tickets, err := ticketfiles.ReadTickets(filepath.Join(root, w.Slug))
				result.err = err
				for _, ticket := range tickets {
					if ticket.Status == "draft" || ticket.Status == "in_progress" || ticket.Status == "blocked" {
						result.count++
					}
				}
			}
			id := w.ID
			window.QueueCommand(func(window *gui.Window) {
				defer window.InvalidateLayout()
				s := gui.State[appState](window)
				if s.countGeneration == generation {
					s.workspaceCounts[id] = result
				}
			})
		}
	}()
}
