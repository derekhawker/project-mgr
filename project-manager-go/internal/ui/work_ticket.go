package ui

import (
	"errors"
	"fmt"
	"os"

	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

type workTicketState struct {
	loading    bool
	loaded     bool
	err        error
	content    string
	path       string
	generation uint64
}

// workTicketAfterRead is a test seam invoked on the loader goroutine after
// reading the ticket and resolving its directory, before applying the result.
var workTicketAfterRead = func() {}

func (s *appState) resetWorkTicket() {
	s.workTicket = workTicketState{}
}

// loadWorkTicket reads the canonical ticket Markdown for the ticket work page.
// Docs no longer includes the ticket; the Ticket tab owns this reader. A reload
// keeps already-loaded content visible until replacement data arrives.
func (s *appState) loadWorkTicket(window *gui.Window, generation uint64, filename string, w workspace, archived bool) {
	s.workTicket.generation++
	ticketGen := s.workTicket.generation
	if s.workTicket.loaded && (s.workTicket.content != "" || s.workTicket.path != "") {
		s.workTicket.loading = true
		s.workTicket.err = nil
	} else {
		s.workTicket = workTicketState{loading: true, generation: ticketGen}
	}
	ticketRoot, dbPath := s.ticketRoot, s.dataPath
	ws := w
	go func() {
		var content, path string
		var readErr error
		resolvedArchived := archived
		canonical, err := ticketfiles.WorkspaceTicketPath(ticketRoot, ws.Slug, filename, archived)
		if err != nil && errors.Is(err, os.ErrNotExist) {
			if alternate, alternateErr := ticketfiles.WorkspaceTicketPath(ticketRoot, ws.Slug, filename, !archived); alternateErr == nil {
				canonical, err = alternate, nil
				resolvedArchived = !archived
			}
		}
		if err != nil {
			readErr = err
		} else {
			path = canonical
			data, err := os.ReadFile(canonical)
			if err != nil {
				readErr = fmt.Errorf("Could not read ticket: %v", err)
			} else {
				content = string(data)
			}
		}
		projectDirectory := ""
		if readErr == nil && dbPath != "" {
			if resolved, ok := resolveWorkTicketDirectory(dbPath, ws.ID, content); ok {
				projectDirectory = resolved
			}
		}
		workTicketAfterRead()
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.work.generation != generation || current.workTicket.generation != ticketGen {
				return
			}
			current.workTicket.loading = false
			current.workTicket.loaded = true
			current.workTicket.err = readErr
			if readErr == nil || (current.workTicket.content == "" && current.workTicket.path == "") {
				current.workTicket.content = content
				current.workTicket.path = path
			}
			if readErr == nil && current.work.WorkspaceID == ws.ID && current.work.TicketName == filename {
				if current.work.Archived != resolvedArchived {
					current.work.Archived = resolvedArchived
					current.work.scopeRevision++
				}
				parsed := ticketfiles.ParseTicket(filename, content)
				current.work.Completed = parsed.Status == "done"
				current.work.Cancelled = parsed.Status == "cancelled"
				current.work.TicketTitle = parsed.Title
				if projectDirectory != "" {
					current.applyWorkProjectDirectory(window, generation, projectDirectory, ws)
				}
			}
		})
	}()
}

// resolveWorkTicketDirectory verifies a ticket's recorded worktree against its
// Workspace repository binding. A missing binding or invalid worktree leaves
// the current directory unchanged; no recorded worktree resolves to the
// Workspace checkout.
func resolveWorkTicketDirectory(dbPath, workspaceID, markdown string) (string, bool) {
	_, repository, err := managementdb.WorkspaceRepositoryBinding(dbPath, workspaceID)
	if err != nil {
		return "", false
	}
	resolved, err := ticketfiles.ResolveTicketWorktree(repository, markdown)
	if err != nil {
		return "", false
	}
	return resolved, true
}

func (s *appState) applyWorkProjectDirectory(window *gui.Window, generation uint64, directory string, w workspace) {
	if directory == "" || s.work.ProjectDirectory == directory {
		return
	}
	s.work.ProjectDirectory = directory
	if s.docs.repositoryRoot != "" && s.docs.repositoryRoot != directory {
		s.loadWorkDocs(window, generation, directory, w)
	}
}

// reloadActiveWorkTicket refreshes the open ticket workbench's canonical
// Markdown from disk in its current active or archived scope.
func (s *appState) reloadActiveWorkTicket(window *gui.Window) {
	if !s.work.Active || s.work.Standalone || s.work.WorkspaceID == "" || s.work.TicketName == "" {
		return
	}
	ws, ok := findWorkspace(s.workspaces, s.work.WorkspaceID)
	if !ok {
		return
	}
	s.loadWorkTicket(window, s.work.generation, s.work.TicketName, ws, s.work.Archived)
}

func (s *appState) workTicketPanel(window *gui.Window, state *appState) gui.View {
	t := &state.workTicket
	if t.loading && !t.loaded {
		return loadingRows("Loading ticket…", 6)
	}
	hasContent := t.path != "" || t.content != ""
	retryButton := func(ws workspace) gui.View {
		return appButton(gui.ButtonCfg{
			ID: "retry-work-ticket", Label: "Retry", Padding: gui.NewPadding(3, 8, 3, 8),
			OnClick: func(ctx gui.EventCtx) {
				cur := gui.State[appState](ctx.Window)
				cur.loadWorkTicket(ctx.Window, cur.work.generation, cur.work.TicketName, ws, cur.work.Archived)
				ctx.Consume()
			},
		})
	}
	if t.err != nil && !hasContent {
		ws, ok := findWorkspace(state.workspaces, state.work.WorkspaceID)
		items := []gui.View{
			gui.Text(gui.TextCfg{
				ID: "work-ticket-load-error", Text: "Could not load ticket: " + t.err.Error(),
				TextStyle: gui.CurrentTheme().TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				Focusable: true, FocusSkip: true,
			}),
		}
		if ok {
			items = append(items, retryButton(ws))
		}
		return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NewPadding(8, 12, 8, 12), Spacing: gui.SpacingPx(8), Content: items})
	}
	parsed := ticketfiles.ParseTicket(state.work.TicketName, t.content)
	content := gui.Column(gui.ContainerCfg{
		ID: "work-ticket-content", Sizing: gui.FillFill, Scrollable: true, ScrollMode: gui.ScrollVerticalOnly,
		Padding: gui.NewPadding(6, 12, 6, 12), Spacing: gui.SpacingPx(0),
		Content: []gui.View{ticketReaderColumn(ticketReaderItems(window, parsed))},
	})
	if !t.loading && t.err == nil {
		return content
	}
	var status []gui.View
	if t.loading {
		status = append(status, gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NewPadding(4, 12, 4, 12),
			Content: []gui.View{gui.Text(gui.TextCfg{
				ID: "work-ticket-refreshing", Text: "Refreshing ticket…",
				TextStyle: gui.CurrentTheme().TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				Focusable: true, FocusSkip: true,
			})},
		}))
	}
	if t.err != nil {
		ws, ok := findWorkspace(state.workspaces, state.work.WorkspaceID)
		items := []gui.View{gui.Text(gui.TextCfg{
			ID: "work-ticket-refresh-error", Text: "Could not refresh ticket: " + t.err.Error(),
			TextStyle: gui.CurrentTheme().TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		})}
		if ok {
			items = append(items, retryButton(ws))
		}
		status = append(status, gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NewPadding(4, 12, 4, 12),
			Spacing: gui.SpacingPx(6), Content: items,
		}))
	}
	return gui.Column(gui.ContainerCfg{
		ID: "work-ticket-panel", Sizing: gui.FillFill, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(0), Content: append(status, content),
	})
}
