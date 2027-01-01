package ui

import (
	"fmt"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

// ticketSessionStatus returns the live OpenCode status for a ticket's bound
// session. Stale opencode-status frontmatter is not runtime evidence.
func ticketSessionStatus(state *appState, t ticketfiles.Ticket) string {
	if state == nil || !t.HasWorkSession || t.WorkSessionID == "" {
		return ""
	}
	return state.ticketStatus.statuses[t.WorkSessionID]
}

func ticketListRowView(w *gui.Window, state *appState, t ticketfiles.Ticket) gui.View {
	selected := len(state.selected) > 0 && state.selected[0] == t.Name
	opencodeStatus := ticketSessionStatus(state, t)
	columns := []gui.View{
		ticketListStatusCell(t.Status),
		ticketListIndicatorCell(t, opencodeStatus),
		gui.Text(gui.TextCfg{Text: t.Title, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
	}
	selectCfg := gui.ButtonCfg{
		ID:      stableWidgetID("ticket-select", t.Name),
		A11YCfg: gui.A11YCfg{A11YLabel: "Select ticket: " + t.Title},
		Content: []gui.View{gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), VAlign: gui.VAlignMiddle, Content: columns})},
		Variant: gui.ButtonGhost, Sizing: gui.FillFit, Padding: gui.NewPadding(8, 12, 8, 12),
		SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			s.selected = []string{t.Name}
			s.ticketActionError, s.ticketActionNotice = nil, ""
			ctx.Consume()
		},
	}
	if selected {
		selectCfg.A11YState = gui.AccessStateSelected
	}
	selectButton := appListRowButtonHighlight(selectCfg)
	var actions []gui.View
	ws, hasWorkspace := findWorkspace(state.workspaces, state.selectedWorkspace)
	var menuItems []gui.MenuItemCfg
	if hasWorkspace {
		menuItems = append(menuItems, gui.MenuItemCfg{
			ID:   stableWidgetID("ticket-label", t.Name),
			Text: "Change label…",
			Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).openTicketLabelEditor(ctx.Window, ws, t)
			},
		})
	}
	archivedScope := state.archived
	appendWorkAction := func() {
		workLabel := "Work"
		workA11Y := "Work ticket: " + t.Title
		if t.HasWorkSession {
			workLabel = "Resume"
			workA11Y = "Resume ticket: " + t.Title
		}
		workIcon := ""
		if t.HasWorkSession {
			workIcon = "terminal"
		}
		actions = append(actions, appLabeledIconButton(appLabeledIconButtonConfig{
			ID: stableWidgetID("ticket-work", t.Name), Label: workLabel, Icon: workIcon,
			A11YLabel: workA11Y, MinWidth: 88, Disabled: state.work.Loading,
			OnClick: func(ctx gui.EventCtx) {
				s := gui.State[appState](ctx.Window)
				if s.work.Loading {
					return
				}
				ws, ok := findWorkspace(s.workspaces, s.selectedWorkspace)
				if !ok {
					s.ticketActionError = fmt.Errorf("Workspace not found")
					ctx.Consume()
					return
				}
				s.selected = []string{t.Name}
				s.ticketActionError, s.ticketActionNotice = nil, ""
				s.startWork(ctx.Window, ws, t.Name, workSessionOptions{Archived: archivedScope})
				ctx.Consume()
			},
		}))
	}
	hasSession := t.HasWorkSession && t.WorkSessionID != ""
	if !archivedScope {
		switch {
		case hasSession:
			appendWorkAction()
		case t.Status != "done" && t.Status != "cancelled":
			appendWorkAction()
		}
		eligible := t.Status != "done" && t.Status != "cancelled"
		switch {
		case eligible && !ticketRowActiveSession(t, opencodeStatus):
			menuItems = append(menuItems, gui.MenuItemCfg{
				ID:   stableWidgetID("ticket-cancel", t.Name),
				Text: "Cancel ticket",
				Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).cancelTicketAction(ctx.Window, t)
				},
			})
		case eligible && ticketRowActiveSession(t, opencodeStatus):
			menuItems = append(menuItems, gui.MenuSubtitle("Cancel ticket unavailable while the session is active."))
		}
	} else {
		if date := ticketArchivedDateLabel(t); date != "" {
			actions = append(actions, gui.Label(date, gui.CurrentTheme().TextStyleBodySmall))
		}
		if hasSession {
			appendWorkAction()
		}
		if t.Status == "cancelled" {
			menuItems = append(menuItems, gui.MenuItemCfg{
				ID:   stableWidgetID("ticket-restore", t.Name),
				Text: "Restore ticket",
				Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).restoreTicketAction(ctx.Window, t)
				},
			})
		}
	}
	if len(menuItems) > 0 {
		actions = append(actions, ticketRowActionsMenu(w, t, state.ticketActionPending, menuItems))
	}
	rowContent := []gui.View{selectButton}
	if len(actions) > 0 {
		rowContent = append(rowContent, gui.Row(gui.ContainerCfg{Sizing: gui.FitFit, Padding: gui.NewPadding(2, 4, 2, 4), Spacing: gui.SpacingPx(4), VAlign: gui.VAlignMiddle, Content: actions}))
	}
	rowColor := gui.Color{}
	if selected {
		rowColor = appSelectionFillColor()
	}
	return gui.Row(gui.ContainerCfg{
		ID: stableWidgetID("ticket-row", t.Name), Sizing: gui.FillFit, Color: rowColor,
		Radius: gui.RadiusPx(2), Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		VAlign: gui.VAlignMiddle, Content: rowContent,
	})
}

func ticketListRowsView(w *gui.Window, state *appState) gui.View {
	var rows []gui.View
	for _, t := range state.tickets {
		rows = append(rows, ticketListRowView(w, state, t))
	}
	if len(rows) == 0 {
		empty := "No active tickets."
		if state.archived {
			empty = "No archived tickets."
		}
		rows = append(rows, gui.Label(empty, gui.TextStyle{}))
	}
	return appScrollable(gui.ContainerCfg{
		ID: "tickets", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly,
	}, gui.NewPadding(2, 10, 2, 2), 1, appJoinListDividers(rows))
}
