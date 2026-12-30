package ui

import (
	"errors"
	"fmt"

	"github.com/go-gui-org/go-gui/gui"
)

// workspaceToolTerminals returns the Workspace terminal page's tabs in creation
// order. Workbench and PR terminals are tagged differently and never match.
func (s *appState) workspaceToolTerminals(workspaceID string) []*toolTerminal {
	if workspaceID == "" {
		return nil
	}
	var tabs []*toolTerminal
	for _, item := range s.toolTerminals {
		if item != nil && item.WorkspaceID == workspaceID {
			tabs = append(tabs, item)
		}
	}
	return tabs
}

func (s *appState) workspaceActiveToolTerminal() *toolTerminal {
	if s.workspaceTerminal.WorkspaceID == "" || s.workspaceTerminal.ActiveToolID == "" {
		return nil
	}
	for _, item := range s.toolTerminals {
		if item != nil && item.WorkspaceID == s.workspaceTerminal.WorkspaceID && item.ID == s.workspaceTerminal.ActiveToolID {
			return item
		}
	}
	return nil
}

// workspaceTerminalShown reports whether the Workspace terminal page is the
// current Tickets-destination surface. Switching rail destinations or opening
// the ticket workbench hides it without stopping its terminals.
func (s *appState) workspaceTerminalShown() bool {
	if !s.workspaceTerminal.Visible || s.workspaceTerminal.WorkspaceID == "" {
		return false
	}
	if len(s.workspaceToolTerminals(s.workspaceTerminal.WorkspaceID)) == 0 {
		return false
	}
	if s.showRepositories || s.showPullRequests || s.showPorts || s.showWorkspaces || s.showQuickRequests ||
		s.showTicketsDestination || s.activeQuickRequestID != "" {
		return false
	}
	return !(s.work.Active && s.showWorkPage)
}

func (s *appState) focusActiveWorkspaceTerminal(window *gui.Window) {
	if window == nil || window.DialogIsVisible() || !s.workspaceTerminalShown() {
		return
	}
	if entry := s.workspaceActiveToolTerminal(); entry != nil {
		focusTerminal(window, entry.Term)
	}
}

func (s *appState) setWorkspaceTerminalError(err error) {
	s.workspaceTerminal.Error = err
	if s.workspaceTerminalShown() {
		s.ticketActionError = nil
		return
	}
	s.ticketActionError = err
}

func (s *appState) clearWorkspaceTerminalError() {
	s.workspaceTerminal.Error = nil
	s.ticketActionError = nil
}

// openWorkspaceTerminal validates the Workspace checkout and launches an
// in-app shell tab on the Workspace terminal page. It leaves any ticket
// workbench, OpenCode session, and tool terminals untouched.
func (s *appState) openWorkspaceTerminal(window *gui.Window) {
	ws, ok := findWorkspace(s.workspaces, s.selectedWorkspace)
	if !ok {
		s.setWorkspaceTerminalError(errors.New("Workspace not found"))
		if window != nil {
			window.InvalidateLayout()
		}
		return
	}
	if s.workspaceCheckout == "" {
		s.setWorkspaceTerminalError(errors.New("Workspace checkout is unavailable."))
		if window != nil {
			window.InvalidateLayout()
		}
		return
	}
	spec, err := repoLaunchSpec(s.workspaceCheckout, "", "shell", "")
	if err != nil {
		s.setWorkspaceTerminalError(fmt.Errorf("Could not start Terminal: %v", err))
		if window != nil {
			window.InvalidateLayout()
		}
		return
	}
	if s.workspaceTerminal.WorkspaceID != "" && s.workspaceTerminal.WorkspaceID != ws.ID {
		s.closeWorkspaceToolTerminals()
	}
	entry, err := s.launchToolTerminal(window, spec)
	if err != nil {
		s.setWorkspaceTerminalError(fmt.Errorf("Could not start Terminal: %v", err))
		if window != nil {
			window.InvalidateLayout()
		}
		return
	}
	entry.WorkspaceID = ws.ID
	if s.workspaceTerminal.WorkspaceID != ws.ID {
		s.workspaceTerminal = workspaceTerminalState{WorkspaceID: ws.ID, WorkspaceName: ws.Name}
	}
	s.workspaceTerminal.Visible = true
	s.workspaceTerminal.WorkspaceID = ws.ID
	s.workspaceTerminal.WorkspaceName = ws.Name
	s.workspaceTerminal.ActiveToolID = entry.ID
	s.clearWorkspaceTerminalError()
	s.focusActiveWorkspaceTerminal(window)
	if window != nil {
		window.InvalidateLayout()
	}
}

func workspaceTerminalTabLabels(tabs []*toolTerminal) []string {
	labels := make([]string, len(tabs))
	seen := map[string]int{}
	for index, item := range tabs {
		base := item.Spec.Label
		if base == "" {
			base = "Terminal"
		}
		seen[base]++
		if seen[base] == 1 {
			labels[index] = base
		} else {
			labels[index] = fmt.Sprintf("%s %d", base, seen[base])
		}
	}
	return labels
}

// workspaceTerminalPageParts renders the full-height Workspace-owned terminal
// page with closeable tabs and the standard Workspaces / <Workspace> / Tickets
// / Terminal heading.
func (s *appState) workspaceTerminalPageParts(w *gui.Window) (pageHeadingSpec, gui.View, bool) {
	workspaceID := s.workspaceTerminal.WorkspaceID
	workspaceName := s.workspaceTerminal.WorkspaceName
	if ws, ok := findWorkspace(s.workspaces, workspaceID); ok {
		workspaceName = ws.Name
	}
	tabs := s.workspaceToolTerminals(workspaceID)
	labels := workspaceTerminalTabLabels(tabs)
	var tabViews []gui.View
	for index, item := range tabs {
		tool := item
		label := labels[index]
		selected := s.workspaceTerminal.ActiveToolID == tool.ID
		tabViews = append(tabViews, workbenchTab(
			stableWidgetID("workspace-terminal-tab", tool.ID), label, selected, true,
			func(ctx gui.EventCtx) {
				current := gui.State[appState](ctx.Window)
				current.workspaceTerminal.ActiveToolID = tool.ID
				current.clearWorkspaceTerminalError()
				current.focusActiveWorkspaceTerminal(ctx.Window)
				ctx.Window.InvalidateLayout()
				ctx.Consume()
			},
			func(ctx gui.EventCtx) {
				current := gui.State[appState](ctx.Window)
				current.closeToolTerminal(tool.ID)
				current.focusActiveWorkspaceTerminal(ctx.Window)
				ctx.Window.InvalidateLayout()
				ctx.Consume()
			},
		))
	}
	tabList := gui.Wrap(gui.ContainerCfg{
		ID: "workspace-terminal-tab-list", Sizing: gui.FitFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(2), VAlign: gui.VAlignBottom, HAlign: gui.HAlignStart,
		Content: tabViews,
	})
	tools := repositoryToolsMenu(w, s, s.workspaceCheckout, workspaceName, workspaceID, func(win *gui.Window) {
		gui.State[appState](win).openWorkspaceTerminal(win)
	}, false, s.loading)
	toolbar := gui.Row(gui.ContainerCfg{
		ID: "workspace-terminal-toolbar", Sizing: gui.FillFit, Padding: gui.NewPadding(2, 4, 2, 4),
		Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			tabList,
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}),
			tools,
		},
	})
	items := []gui.View{toolbar, gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(2, 0, 2, 0)})}
	if s.workspaceTerminal.Error != nil {
		items = append(items, gui.Column(gui.ContainerCfg{
			ID: "workspace-terminal-error", Sizing: gui.FillFit, Padding: gui.NewPadding(0, 8, 0, 8),
			Content: []gui.View{gui.Text(gui.TextCfg{
				ID: "workspace-terminal-error-text", Text: s.workspaceTerminal.Error.Error(),
				TextStyle: gui.CurrentTheme().TextStyleError,
				Mode:      gui.TextModeWrap, Sizing: gui.FillFit,
				Focusable: true, FocusSkip: true,
			})},
		}))
	}
	active := s.workspaceActiveToolTerminal()
	if active == nil && len(tabs) > 0 {
		active = tabs[0]
	}
	if active == nil || active.Term == nil {
		items = append(items, gui.Label("The terminal is unavailable.", gui.TextStyle{}))
	} else {
		syncTerminalFocus(w, active.Term)
		items = append(items, active.Term.View(w))
	}
	// No explicit ID on any terminal ancestor: go-term focus IDs are unscoped.
	content := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Content: items,
	})
	spec := workPageHeadingSpec(destinationTickets, "Terminal", workspaceName, func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).selectDestination(destinationWorkspaces, ctx.Window)
		ctx.Consume()
	}, func(ctx gui.EventCtx) {
		current := gui.State[appState](ctx.Window)
		current.workspaceTerminal.Visible = false
		current.clearWorkspaceTerminalError()
		ctx.Window.InvalidateLayout()
		ctx.Consume()
	})
	return spec, content, true
}
