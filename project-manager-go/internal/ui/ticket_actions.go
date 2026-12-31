package ui

import (
	"errors"
	"fmt"
	"path/filepath"

	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

func (s *appState) workspaceTicketDirectory(workspaceID string) (workspace, string, error) {
	w, ok := findWorkspace(s.workspaces, workspaceID)
	if !ok {
		return workspace{}, "", errors.New("Workspace not found")
	}
	if !ticketfiles.ValidWorkspaceSlug(w.Slug) {
		return workspace{}, "", errors.New("invalid Workspace ticket location")
	}
	return w, filepath.Join(s.ticketRoot, w.Slug), nil
}

// lazyTicketIdleChecker only contacts OpenCode when the ticket actually has
// session bindings that must be checked; invalid or done tickets fail without
// starting the shared service.
func lazyTicketIdleChecker() func(string) error {
	var client *opencode.OpenCodeClient
	var initErr error
	initialized := false
	return func(id string) error {
		if !initialized {
			initialized = true
			client, initErr = opencode.NewOpenCodeClient()
		}
		if initErr != nil {
			return errors.New("Cannot verify that the ticket session is idle. Try again when OpenCode is available.")
		}
		return client.CheckTicketSessionIdle(id)
	}
}

func (s *appState) cancelTicketAction(window *gui.Window, t ticketfiles.Ticket) {
	if s.ticketActionPending {
		return
	}
	workspaceID, archived := s.selectedWorkspace, s.archived
	_, directory, err := s.workspaceTicketDirectory(workspaceID)
	if err != nil {
		s.ticketActionError = err
		return
	}
	s.ticketActionPending = true
	s.ticketActionError, s.ticketActionNotice = nil, ""
	go func() {
		err := ticketfiles.CancelTicket(directory, t.Name, archived, lazyTicketIdleChecker())
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			current.ticketActionPending = false
			sameContext := current.selectedWorkspace == workspaceID && current.archived == archived
			if err != nil {
				if sameContext {
					current.ticketActionError = err
				}
				return
			}
			if sameContext {
				current.ticketActionNotice = "Ticket cancelled and archived."
				current.selected = nil
				if current.work.Active && current.work.TicketName == t.Name && current.work.WorkspaceID == workspaceID {
					current.closeWorkbench()
				}
				current.refreshTickets(window)
			}
			current.loadWorkspaceCounts(window)
			current.loadRecentTickets(window)
		})
	}()
}

func (s *appState) restoreTicketAction(window *gui.Window, t ticketfiles.Ticket) {
	if s.ticketActionPending {
		return
	}
	workspaceID, archived := s.selectedWorkspace, s.archived
	_, directory, err := s.workspaceTicketDirectory(workspaceID)
	if err != nil {
		s.ticketActionError = err
		return
	}
	s.ticketActionPending = true
	s.ticketActionError, s.ticketActionNotice = nil, ""
	go func() {
		err := ticketfiles.UncancelTicket(directory, t.Name, archived, lazyTicketIdleChecker())
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			current.ticketActionPending = false
			sameContext := current.selectedWorkspace == workspaceID && current.archived == archived
			if err != nil {
				if sameContext {
					current.ticketActionError = err
				}
				return
			}
			if sameContext {
				current.ticketActionNotice = "Ticket restored as a draft."
				current.selected = nil
				current.refreshTickets(window)
			}
			if current.work.Active && !current.work.Standalone &&
				current.work.WorkspaceID == workspaceID && current.work.TicketName == t.Name {
				current.closeWorkbench()
			}
			current.loadWorkspaceCounts(window)
			current.loadRecentTickets(window)
		})
	}()
}

func workspaceTicketToolbar(window *gui.Window, state *appState) gui.View {
	if state.selectedWorkspace == "" {
		return nil
	}
	createDisabled := state.create.open || state.create.saving || state.create.generating
	multipleDisabled := state.batch.open || state.loading
	var createItems []gui.MenuItemCfg
	if !createDisabled {
		createItems = append(createItems, gui.MenuItemCfg{
			ID: "new-ticket", Text: "Create ticket…",
			Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
				s := gui.State[appState](ctx.Window)
				ws, ok := findWorkspace(s.workspaces, s.selectedWorkspace)
				if !ok {
					s.ticketActionError = errors.New("Workspace not found")
					return
				}
				s.openCreateDialog(ctx.Window, ws)
			},
		})
	}
	if !multipleDisabled {
		createItems = append(createItems, gui.MenuItemCfg{
			ID: "new-multiple-tickets", Text: "Create multiple tickets…",
			Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
				s := gui.State[appState](ctx.Window)
				ws, ok := findWorkspace(s.workspaces, s.selectedWorkspace)
				if !ok {
					s.ticketActionError = errors.New("Workspace not found")
					return
				}
				s.openBatchDialog(ctx.Window, ws)
			},
		})
	}
	var createRows []gui.View
	for index, item := range createItems {
		createRows = append(createRows, appPopoverActionRow("workspace-create-menu", item))
		if index < len(createItems)-1 {
			createRows = append(createRows, appMenuSeparator())
		}
	}
	create := appPopover(window, gui.PopoverCfg{
		ID:         "workspace-create-menu",
		OverlayCfg: gui.OverlayCfg{Placement: gui.PlacementBottomStart},
		A11YCfg:    gui.A11YCfg{A11YLabel: "Create ticket or tickets in this Workspace"},
		Padding:    gui.NoPadding,
		Colors:     appMenuPopoverColors(),
		SizeBorder: gui.BorderThin, Radius: gui.RadiusPx(appButtonCornerRadius),
		Trigger: func(toggle func(gui.EventCtx)) gui.View {
			return appPopoverMenuTrigger("workspace-create-menu", appPopoverMenuTriggerConfig{
				ID: "workspace-create-menu-button", Label: "Create…",
				A11YLabel:        "Create ticket or tickets in this Workspace",
				LeadingIcon:      "plus",
				LeadingIconColor: appButtonIconColor(gui.ButtonPrimary),
				Variant:          gui.ButtonPrimary,
				Disabled:         len(createItems) == 0,
			}, toggle)
		},
		Content: []gui.View{gui.Column(gui.ContainerCfg{
			Sizing: gui.FitFit, Padding: gui.NewPadding(4, 4, 4, 4),
			Spacing: gui.SpacingPx(1), SizeBorder: gui.NoBorder, Content: createRows,
		})},
	})
	deleteButton := appLabeledIconButton(appLabeledIconButtonConfig{
		ID: "delete-workspace", Icon: "trash", Label: "Delete workspace…",
		A11YLabel: "Delete workspace", Variant: gui.ButtonDanger,
		Disabled: state.workspaceDelete.open,
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).openWorkspaceDelete(ctx.Window)
			ctx.Consume()
		},
	})
	rename := appLabeledIconButton(appLabeledIconButtonConfig{
		ID: "rename-workspace", Icon: "pencil", Label: "Edit", A11YLabel: "Edit workspace name",
		Disabled: state.workspaceRename.open,
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).openWorkspaceRename(ctx.Window)
			ctx.Consume()
		},
	})
	// Creation lives in one menu; destructive Workspace action follows it, then
	// the Workspace editor. Spacing separates the action groups visually.
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FitFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
		Content: []gui.View{create, deleteButton, rename},
	})
}

func ticketWorkPage(w *gui.Window, state *appState) gui.View {
	spec, content, flush := ticketWorkPageParts(w, state)
	return spec.layout(content, flush)
}

// ticketWorkPageParts returns the masthead and full-bleed terminal body for a
// ticket work page so the workspace shell can place the heading above the
// sidebar and workbench together.
func ticketWorkPageParts(w *gui.Window, state *appState) (pageHeadingSpec, gui.View, bool) {
	title := state.work.TicketTitle
	if title == "" {
		title = state.work.TicketName
	}
	if title == "" {
		if state.work.Standalone {
			title = "OpenCode session"
		} else {
			title = "Ticket"
		}
	}
	if state.work.Standalone {
		return simplePageHeading(destinationTickets, title, nil), workbenchView(w, state), true
	}
	spec := workPageHeadingSpec(destinationTickets, title, state.work.WorkspaceName, func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).selectDestination(destinationWorkspaces, ctx.Window)
		ctx.Consume()
	}, func(ctx gui.EventCtx) {
		current := gui.State[appState](ctx.Window)
		current.leaveChangeReview(ctx.Window)
		current.showWorkPage = false
		current.showTicketsDestination = false
		ctx.Consume()
	})
	return spec, workbenchView(w, state), true
}

// workbenchTab renders one tab inside the shared recessed workbench strip.
// Inactive tabs stay flat; only the selected tab rises with a white face and
// a single 2px dark outer edge. A closeable tab keeps its 20px close target
// inside the same tab footprint without activating the tab.
func workbenchTab(w *gui.Window, id, label string, selected, closable bool, onClick func(gui.EventCtx), onClose func(gui.EventCtx)) gui.View {
	labelStyle := gui.CurrentTheme().TextStyleBodySmall
	labelStyle.Size = 12
	boldStyle := labelStyle.Bold()
	// Reserve the bold label width in both states so selecting a tab never
	// shifts adjacent tabs or the close target.
	minWidth := float32(0)
	if w != nil {
		minWidth = w.TextWidth(label, boldStyle)
	}
	if selected {
		labelStyle = boldStyle
	}
	tabColors := gui.ColorSet{
		Base: gui.ColorTransparent, Hover: torOSRailHover, Click: torOSActive, Focus: gui.ColorTransparent,
		Border: gui.ColorTransparent, BorderFocus: gui.ColorTransparent,
	}
	if selected {
		tabColors = gui.ColorSet{
			Base: gui.White, Hover: gui.White, Click: gui.White, Focus: gui.White,
			Border: gui.ColorTransparent, BorderFocus: gui.ColorTransparent,
		}
	}
	mainCfg := gui.ButtonCfg{
		ID: id, A11YCfg: gui.A11YCfg{A11YLabel: "Open " + label},
		Content: []gui.View{gui.Text(gui.TextCfg{Text: label, TextStyle: labelStyle, Sizing: gui.FitFit, MinWidth: minWidth})},
		Sizing:  gui.FitFit, Padding: gui.NewPadding(2, 7, 2, 7),
		Colors: tabColors, OnClick: onClick,
	}
	if selected {
		mainCfg.A11YState = gui.AccessStateSelected
	}
	parts := []gui.View{appFlatButton(mainCfg)}
	if closable {
		parts = append(parts, appFlatButton(gui.ButtonCfg{
			ID: stableWidgetID("close-tab", id), A11YCfg: gui.A11YCfg{A11YLabel: "Close " + label},
			Sizing: gui.FixedFixed, Width: 20, Height: 20,
			Padding: gui.NoPadding, HAlign: gui.Some(gui.HAlignCenter), VAlign: gui.Some(gui.VAlignMiddle),
			Content: []gui.View{appIcon("close", 10, torOSMenuInk)},
			Colors: gui.ColorSet{
				Base: gui.ColorTransparent, Hover: torOSRailHover, Click: torOSActive, Focus: gui.ColorTransparent,
				Border: gui.ColorTransparent, BorderFocus: gui.ColorTransparent,
			},
			OnClick: onClose,
		}))
	}
	borderColor := gui.ColorTransparent
	if selected {
		borderColor = torOSAccent
	}
	fill := gui.ColorTransparent
	if selected {
		fill = gui.White
	}
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FitFit, Height: 28, Padding: gui.NoPadding, Spacing: gui.NoSpacing,
		VAlign: gui.VAlignMiddle, HAlign: gui.HAlignCenter,
		Color: fill, SizeBorder: gui.BorderPx(torOSDividerWidth), ColorBorder: borderColor,
		Radius: gui.RadiusPx(appButtonCornerRadius), Content: parts,
	})
}

func workbenchTabs(w *gui.Window, state *appState) []gui.View {
	work := &state.work
	var tabs []gui.View
	openTicketTab := func(ctx gui.EventCtx) {
		s := gui.State[appState](ctx.Window)
		s.leaveChangeReview(ctx.Window)
		if s.work.ActiveTab != "ticket" {
			s.setTicketWorkActiveTab("ticket")
		}
		s.reloadActiveWorkTicket(ctx.Window)
		ctx.Consume()
	}
	openChangeReviewTab := func(ctx gui.EventCtx) {
		s := gui.State[appState](ctx.Window)
		if s.work.Loading || s.changeReview.loading {
			ctx.Consume()
			return
		}
		if s.work.ActiveTab != "changeReview" {
			s.setTicketWorkActiveTab("changeReview")
		}
		s.startChangeReviewVisit(ctx.Window)
		ctx.Consume()
	}
	openDocsTab := func(ctx gui.EventCtx) {
		s := gui.State[appState](ctx.Window)
		s.leaveChangeReview(ctx.Window)
		if s.work.ActiveTab != "docs" {
			s.setTicketWorkActiveTab("docs")
		}
		ctx.Consume()
	}
	if !work.Standalone {
		tabs = append(tabs, workbenchTab(w, "work-tab-ticket", "Ticket", work.ActiveTab == "ticket", false, openTicketTab, nil))
	}
	for index, tab := range work.OpenSessions {
		label := "OpenCode"
		if len(work.OpenSessions) > 1 && index > 0 {
			label = fmt.Sprintf("OpenCode %d", index+1)
		}
		sessionTab := tab
		selected := work.ActiveTab == "terminal" && work.ActiveToolID == "" && work.ActiveSessionID == sessionTab.SessionID
		tabs = append(tabs, workbenchTab(
			w, stableWidgetID("work-tab-opencode", sessionTab.SessionID), label, selected, true,
			func(ctx gui.EventCtx) {
				s := gui.State[appState](ctx.Window)
				s.leaveChangeReview(ctx.Window)
				if s.work.ActiveTab != "terminal" || s.work.ActiveToolID != "" || s.work.ActiveSessionID != sessionTab.SessionID {
					s.setTicketWorkActiveTab("terminal")
				}
				s.work.ActiveToolID = ""
				s.work.ActiveSessionID = sessionTab.SessionID
				s.focusActiveWorkTerminal(ctx.Window)
				ctx.Consume()
			},
			func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).closeTicketSessionTab(ctx.Window, sessionTab.SessionID)
				ctx.Consume()
			},
		))
	}
	for _, item := range state.toolTerminals {
		if item.PullRequest || item.WorkspaceID != "" {
			continue
		}
		tool := item
		selected := work.ActiveTab == "terminal" && work.ActiveToolID == tool.ID
		tabs = append(tabs, workbenchTab(
			w, stableWidgetID("work-tab-tool", tool.ID), tool.Spec.Label, selected, true,
			func(ctx gui.EventCtx) {
				s := gui.State[appState](ctx.Window)
				s.leaveChangeReview(ctx.Window)
				if s.work.ActiveTab != "terminal" || s.work.ActiveToolID != tool.ID {
					s.setTicketWorkActiveTab("terminal")
				}
				s.work.ActiveToolID = tool.ID
				s.focusActiveWorkTerminal(ctx.Window)
				ctx.Consume()
			},
			func(ctx gui.EventCtx) {
				s := gui.State[appState](ctx.Window)
				s.closeToolTerminal(tool.ID)
				s.focusActiveWorkTerminal(ctx.Window)
				ctx.Consume()
			},
		))
	}
	if !work.Standalone {
		tabs = append(tabs, workbenchTab(w, "work-tab-change-review", "Change Review", work.ActiveTab == "changeReview", false, openChangeReviewTab, nil))
		docsDisabled := !state.docs.loading && state.docs.loaded && len(state.docs.files) == 0 && state.docs.err == nil
		if docsDisabled {
			tabs = append(tabs, gui.Row(gui.ContainerCfg{Sizing: gui.FitFit, Padding: gui.NewPadding(4, 8, 4, 8), Content: []gui.View{gui.Text(gui.TextCfg{Text: "Docs", TextStyle: gui.CurrentTheme().TextStyleDisabled, Sizing: gui.FitFit})}}))
		} else {
			tabs = append(tabs, workbenchTab(w, "work-tab-docs", "Docs", work.ActiveTab == "docs", false, openDocsTab, nil))
		}
	}
	return tabs
}

func workbenchTerminalSurface(w *gui.Window, state *appState) gui.View {
	work := &state.work
	if work.ActiveToolID != "" {
		var selected *toolTerminal
		for _, item := range state.toolTerminals {
			if item.ID == work.ActiveToolID {
				selected = item
				break
			}
		}
		if selected == nil || selected.Term == nil {
			return gui.Label("The tool terminal is unavailable.", gui.TextStyle{})
		}
		syncTerminalFocus(w, selected.Term)
		// No ID on terminal ancestors: go-term focus IDs are unscoped.
		return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: []gui.View{selected.Term.View(w)}})
	}
	sessionID := state.activeWorkSessionID()
	if sessionID == "" {
		message := "No OpenCode session is attached. Use New session to start one."
		if work.Completed || work.Cancelled {
			message = "No OpenCode session is attached."
		} else if work.SessionID == "" && work.Error == nil && !work.Loading {
			message = "No OpenCode session is attached. Use New session to start one."
		}
		return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NewPadding(12, 12, 12, 12), Content: []gui.View{gui.Label(message, gui.TextStyle{})}})
	}
	entry := state.terminals[sessionID]
	if entry == nil {
		return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NewPadding(12, 12, 12, 12), Content: []gui.View{gui.Label("The OpenCode terminal is unavailable. Use Restart to attach this session.", gui.TextStyle{})}})
	}
	if entry.Loading {
		return terminalLoadingSkeleton("Opening OpenCode terminal…")
	}
	directory := entry.Directory
	if entry.Err != nil || entry.Term == nil {
		message := "The OpenCode terminal is unavailable. Use Restart to attach this session."
		if entry.Err != nil {
			message = "Could not start the OpenCode terminal: " + entry.Err.Error()
		}
		return gui.Column(gui.ContainerCfg{ID: "work-opencode-terminal", Sizing: gui.FillFill, Padding: gui.NewPadding(12, 12, 12, 12), Spacing: gui.SpacingPx(8), Content: []gui.View{
			gui.Label(message, gui.TextStyle{}),
			appActionButton(gui.ButtonCfg{ID: "restart-work-terminal", Label: "Restart", Padding: gui.NewPadding(2, 8, 2, 8), OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).restartWorkTerminal(ctx.Window, sessionID, directory)
				ctx.Consume()
			}}),
		}})
	}
	var items []gui.View
	if entry.Exited {
		items = append(items, gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 4, 8), Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Content: []gui.View{
			gui.Label("Terminal exited. Restart reuses the same OpenCode session.", gui.TextStyle{}),
			appActionButton(gui.ButtonCfg{ID: "restart-work-terminal", Label: "Restart", Padding: gui.NewPadding(2, 8, 2, 8), OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).restartWorkTerminal(ctx.Window, sessionID, directory)
				ctx.Consume()
			}}),
		}}))
	}
	syncTerminalFocus(w, entry.Term)
	items = append(items, entry.Term.View(w))
	// No ID on terminal ancestors: go-term focus IDs are unscoped.
	return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: items})
}

// workbenchStrip wraps tab lists in the shared shallow TorOS recessed well:
// #DDDDDD face, 1px #7F7F7A top/left edge, white bottom/right highlight.
func workbenchStrip(id string, content []gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFit, Padding: gui.NewPadding(0, 1, 1, 0),
		Color: gui.White, SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2),
		Content: []gui.View{gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NewPadding(1, 0, 0, 1),
			Color: torOSControlRecess, SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2),
			Content: []gui.View{gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFill, Padding: gui.NewPadding(2, 4, 2, 4),
				Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle,
				Color: torOSControlWell, SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2),
				Content: content,
			})},
		})},
	})
}

func workbenchView(w *gui.Window, state *appState) gui.View {
	work := &state.work
	var newSession gui.View
	if !work.Standalone && !work.Completed && !work.Cancelled {
		newSession = appIconButton(appIconButtonConfig{
			ID: "new-ticket-session", Icon: "plus", A11YLabel: "Start a new ticket session",
			Disabled: work.Loading || work.NewSessionBusy, Loading: work.NewSessionBusy,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).newTicketSession(ctx.Window)
				ctx.Consume()
			},
		})
	}
	tabList := gui.Wrap(gui.ContainerCfg{
		ID: "work-session-tab-list", Sizing: gui.FitFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(2), VAlign: gui.VAlignBottom, HAlign: gui.HAlignStart,
		Content: workbenchTabs(w, state),
	})
	var rightActions []gui.View
	if !work.Standalone {
		refreshDisabled := work.Loading || work.Polling
		refreshLoading := work.Polling
		refreshLabel := "Refresh session"
		if work.ActiveTab == "changeReview" {
			refreshDisabled = state.refreshChangeReviewBlocked()
			refreshLoading = state.changeReview.refreshing
			refreshLabel = "Refresh review"
		}
		rightActions = append(rightActions, appIconButton(appIconButtonConfig{ID: "refresh-workbench", Icon: "refresh", A11YLabel: refreshLabel, Disabled: refreshDisabled, Loading: refreshLoading, OnClick: func(ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			if s.work.ActiveTab == "changeReview" {
				s.refreshChangeReview(ctx.Window)
			} else {
				s.refreshWorkbench(ctx.Window, s.work.generation)
			}
			ctx.Consume()
		}}))
		if work.Error != nil && !work.Loading {
			rightActions = append(rightActions, appLabeledIconButton(appLabeledIconButtonConfig{
				ID: "retry-workbench", Label: "Retry", A11YLabel: "Retry opening ticket session", OnClick: func(ctx gui.EventCtx) {
					s := gui.State[appState](ctx.Window)
					ws, ok := findWorkspace(s.workspaces, s.work.WorkspaceID)
					if !ok || s.work.TicketName == "" {
						return
					}
					s.startWork(ctx.Window, ws, s.work.TicketName, workSessionOptions{Archived: s.work.Archived})
					ctx.Consume()
				},
			}))
		}
		if work.ProjectDirectory != "" {
			rightActions = append(rightActions, repositoryToolsMenu(w, state, work.ProjectDirectory, work.WorkspaceName, work.WorkspaceID, func(win *gui.Window) {
				s := gui.State[appState](win)
				spec, err := repoLaunchSpec(s.work.ProjectDirectory, "", "shell", "")
				if err != nil {
					s.work.ToolError = err
					win.InvalidateLayout()
					return
				}
				s.startTool(win, spec)
			}, true, work.Loading))
		}
	}
	// Keep recoverable errors visible, but do not show routine session status
	// text above the OpenCode terminal.
	statusLine := ""
	if !work.Loading {
		switch {
		case work.Error != nil:
			statusLine = "Work failed: " + work.Error.Error()
		case work.ActionError != nil:
			statusLine = work.ActionError.Error()
		case work.HistoryError != nil:
			statusLine = work.HistoryError.Error()
		case work.ToolError != nil:
			statusLine = work.ToolError.Error()
		}
	}
	toolbarContent := []gui.View{tabList}
	if newSession != nil {
		toolbarContent = append([]gui.View{newSession}, toolbarContent...)
	}
	toolbarContent = append(toolbarContent, gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}))
	if len(rightActions) > 0 {
		toolbarContent = append(toolbarContent, gui.Row(gui.ContainerCfg{Sizing: gui.FitFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), VAlign: gui.VAlignMiddle, Content: rightActions}))
	}
	items := []gui.View{workbenchStrip("ticket-work-toolbar", toolbarContent)}
	if statusLine != "" {
		items = append(items, gui.Column(gui.ContainerCfg{ID: "work-status-line", Sizing: gui.FillFit, Padding: gui.NewPadding(0, 8, 0, 8), Content: []gui.View{gui.Text(gui.TextCfg{Text: statusLine, TextStyle: gui.CurrentTheme().TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit})}}))
	}
	if work.Loading {
		loadingText := "Opening ticket session…"
		if work.Standalone {
			loadingText = "Opening OpenCode terminal…"
		}
		items = append(items, terminalLoadingSkeleton(loadingText))
		return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: items})
	}
	if pendingView := workPagePendingInputsView(state); pendingView != nil {
		items = append(items, pendingView)
	}
	var surface gui.View
	if work.Standalone {
		surface = workbenchTerminalSurface(w, state)
	} else if work.Error != nil && len(work.OpenSessions) == 0 {
		surface = gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NewPadding(12, 12, 12, 12), Content: []gui.View{gui.Label("Work could not start. Retry above to try this ticket again.", gui.TextStyle{})}})
	} else if work.ActiveTab == "ticket" {
		surface = state.workTicketPanel(w, state)
	} else if work.ActiveTab == "changeReview" {
		surface = state.changeReviewPanel(w, state)
	} else if work.ActiveTab == "docs" {
		surface = state.docsPanel(w, state)
	} else {
		surface = workbenchTerminalSurface(w, state)
	}
	items = append(items, surface)
	// No ID on terminal ancestors: go-term focus IDs are unscoped.
	return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: items})
}
