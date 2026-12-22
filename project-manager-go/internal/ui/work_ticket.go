package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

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

func (s *appState) resetWorkTicket() {
	s.workTicket = workTicketState{}
}

// loadWorkTicket reads the canonical ticket Markdown for the ticket work page.
// Docs no longer includes the ticket; the Ticket tab owns this reader.
func (s *appState) loadWorkTicket(window *gui.Window, generation uint64, filename string, w workspace) {
	s.workTicket.generation++
	ticketGen := s.workTicket.generation
	s.workTicket = workTicketState{loading: true, generation: ticketGen}
	ticketRoot := s.ticketRoot
	ws := w
	go func() {
		var content, path string
		var readErr error
		if ws.Slug == "" || ws.Slug == "." || ws.Slug == ".." || strings.ContainsAny(ws.Slug, `/\`) {
			readErr = fmt.Errorf("invalid Workspace ticket location")
		} else {
			dir := filepath.Join(ticketRoot, ws.Slug)
			canonical, err := ticketfiles.CanonicalTicket(dir, filename)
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
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.work.generation != generation || current.workTicket.generation != ticketGen {
				return
			}
			current.workTicket.loading = false
			current.workTicket.loaded = true
			current.workTicket.err = readErr
			current.workTicket.content = content
			current.workTicket.path = path
		})
	}()
}

func (s *appState) workTicketPanel(window *gui.Window, state *appState) gui.View {
	t := &state.workTicket
	if t.loading && !t.loaded {
		return loadingRows("Loading ticket…", 6)
	}
	if t.err != nil {
		ws, ok := findWorkspace(state.workspaces, state.work.WorkspaceID)
		items := []gui.View{
			gui.Label("Could not load ticket: "+t.err.Error(), gui.CurrentTheme().TextStyleError),
		}
		if ok {
			items = append(items, appButton(gui.ButtonCfg{
				ID: "retry-work-ticket", Label: "Retry", Padding: gui.NewPadding(3, 8, 3, 8),
				OnClick: func(ctx gui.EventCtx) {
					cur := gui.State[appState](ctx.Window)
					cur.loadWorkTicket(ctx.Window, cur.work.generation, cur.work.TicketName, ws)
					ctx.Consume()
				},
			}))
		}
		return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NewPadding(8, 12, 8, 12), Spacing: gui.SpacingPx(8), Content: items})
	}
	parsed := ticketfiles.ParseTicket(state.work.TicketName, t.content)
	content := gui.Column(gui.ContainerCfg{
		ID: "work-ticket-content", Sizing: gui.FillFill, Scrollable: true, ScrollMode: gui.ScrollVerticalOnly,
		Padding: gui.NewPadding(6, 12, 6, 12), Spacing: gui.SpacingPx(0),
		Content: []gui.View{ticketReaderColumn(ticketReaderItems(window, parsed))},
	})
	return content
}
