package ui

import (
	"fmt"
	"strings"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

func ticketStatusLabel(status string) string {
	switch status {
	case "blocked":
		return "Blocked"
	case "in_progress":
		return "In progress"
	case "draft":
		return "Draft"
	case "done":
		return "Done"
	case "cancelled":
		return "Cancelled"
	default:
		return status
	}
}

func ticketStatusBadge(status string) gui.View {
	border, ink := torOSStatusDraftBorder, torOSStatusDraftInk
	switch status {
	case "blocked":
		border, ink = torOSStatusBlockedBorder, torOSStatusBlockedInk
	case "in_progress":
		border, ink = torOSStatusProgressBorder, torOSStatusProgressInk
	case "done":
		border, ink = torOSStatusDoneBorder, torOSStatusDoneInk
	case "cancelled":
		border, ink = torOSStatusBlockedBorder, torOSStatusBlockedInk
	}
	label := ticketStatusLabel(status)
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FitFit, Padding: gui.NewPadding(1, 4, 1, 4), Color: torOSPage,
		ColorBorder: border, SizeBorder: gui.BorderThin,
		Radius:   gui.RadiusPx(4),
		A11YRole: gui.AccessRoleStaticText,
		A11YCfg:  gui.A11YCfg{A11YLabel: "Status: " + label},
		Content: []gui.View{gui.Text(gui.TextCfg{
			Text: label, TextStyle: gui.TextStyle{Size: 12, Color: ink}, Sizing: gui.FitFit,
		})},
	})
}

// ticketSessionStatus returns the live OpenCode status for a ticket's bound
// session. Stale opencode-status frontmatter is not runtime evidence.
func ticketSessionStatus(state *appState, t ticketfiles.Ticket) string {
	if state == nil || !t.HasWorkSession || t.WorkSessionID == "" {
		return ""
	}
	return state.ticketStatus.statuses[t.WorkSessionID]
}

// ticketIndicator mirrors the Tauri TicketSessionIndicator: it surfaces a
// missing session or OpenCode attention state without adding ticket status text.
func ticketIndicator(t ticketfiles.Ticket, opencodeStatus string) (string, string, gui.Color) {
	defaultColor := mutedIconColor()
	if t.Status == "in_progress" && !t.HasWorkSession {
		return "caution", "Ticket has no work session", gui.CurrentTheme().TextStyleWarning.Color
	}
	switch opencodeStatus {
	case "waiting_for_input":
		return "questionBubble", "OpenCode is waiting for your input", torOSBlue
	case "idle", "ready_for_review":
		return "pause", "OpenCode session is paused", torOSOchre
	case "failed", "reconnecting", "unknown":
		return "caution", "OpenCode session needs attention: " + strings.ReplaceAll(opencodeStatus, "_", " "), gui.CurrentTheme().TextStyleWarning.Color
	}
	return "", "", defaultColor
}

func ticketIndicatorView(t ticketfiles.Ticket, opencodeStatus string, size float32) gui.View {
	name, _, color := ticketIndicator(t, opencodeStatus)
	if name == "" {
		return nil
	}
	icon := appIcon(name, size, color)
	return icon
}

func ticketBlockedIndicator(t ticketfiles.Ticket, size float32) gui.View {
	if t.Status != "blocked" {
		return nil
	}
	return appIcon("circleX", size, torOSRed)
}

func ticketRowActiveSession(t ticketfiles.Ticket, opencodeStatus string) bool {
	if !t.HasWorkSession {
		return false
	}
	switch opencodeStatus {
	case "starting", "running", "retrying", "waiting_for_input":
		return true
	}
	return false
}

func ticketArchivedDateLabel(t ticketfiles.Ticket) string {
	stamp := t.ArchivedAt
	if stamp.IsZero() {
		stamp = t.Modified
	}
	if stamp.IsZero() {
		return ""
	}
	return stamp.Format("Jan 2, 2006")
}

const (
	ticketListStatusColumnWidth = 90
	ticketListIndicatorWidth    = 14
)

func ticketListStatusCell(status string) gui.View {
	return gui.Row(gui.ContainerCfg{
		Width: ticketListStatusColumnWidth, Sizing: gui.FixedFit, Padding: gui.NoPadding,
		VAlign: gui.VAlignMiddle, Content: []gui.View{ticketStatusBadge(status)},
	})
}

func ticketListIndicatorCell(t ticketfiles.Ticket, opencodeStatus string) gui.View {
	var content []gui.View
	if indicator := ticketIndicatorView(t, opencodeStatus, 14); indicator != nil {
		content = append(content, indicator)
	}
	return gui.Row(gui.ContainerCfg{
		Width: ticketListIndicatorWidth, Sizing: gui.FixedFit, Padding: gui.NoPadding,
		VAlign: gui.VAlignMiddle, Content: content,
	})
}

func ticketRowActionsMenu(w *gui.Window, t ticketfiles.Ticket, disabled bool, items []gui.MenuItemCfg) gui.View {
	menuID := stableWidgetID("ticket-actions-menu", t.Name)
	var rows []gui.View
	for _, item := range appMenuSeparatedItems(items) {
		switch {
		case item.Separator:
			rows = append(rows, appMenuSeparator())
		case item.ID == "__subtitle__":
			muted := gui.CurrentTheme().TextStyleBodySmall
			muted.Color = mutedIconColor()
			rows = append(rows, gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 4, 8),
				SizeBorder: gui.NoBorder, A11YRole: gui.AccessRoleStaticText,
				A11YCfg: gui.A11YCfg{A11YLabel: item.Text},
				Content: []gui.View{gui.Text(gui.TextCfg{
					Text: item.Text, TextStyle: muted, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				})},
			}))
		default:
			item := item
			rows = append(rows, appMenuButton(gui.ButtonCfg{
				ID: item.ID, Label: item.Text, A11YCfg: gui.A11YCfg{A11YLabel: item.Text},
				Sizing: gui.FillFit, HAlign: gui.Some(gui.HAlignStart),
				Padding: gui.NewPadding(4, 8, 4, 8),
				OnClick: func(ctx gui.EventCtx) {
					for _, id := range ctx.Window.ResolveID(menuID) {
						gui.PopoverDismiss(id, ctx.Window)
					}
					if item.Action != nil {
						item.Action(&item, ctx)
					}
					ctx.Consume()
				},
			}))
		}
	}
	return appPopover(w, gui.PopoverCfg{
		ID: menuID, A11YCfg: gui.A11YCfg{A11YLabel: "Ticket actions for: " + t.Title},
		Padding: gui.NoPadding, Colors: appMenuPopoverColors(),
		SizeBorder: gui.BorderThin, Radius: gui.RadiusPx(appButtonCornerRadius),
		Trigger: func(toggle func(gui.EventCtx)) gui.View {
			return gui.ViewFunc(func(win *gui.Window) gui.View {
				open := appPopoverIsOpen(win, menuID)
				state := gui.AccessStateNone
				if open {
					state = gui.AccessStateExpanded
				}
				onPress, onClick := appPopoverTriggerHandlers(menuID, toggle, nil)
				if disabled {
					onPress, onClick = nil, nil
				}
				buttonCfg := gui.ButtonCfg{
					ID:        "button",
					A11YCfg:   gui.A11YCfg{A11YLabel: "Ticket actions for: " + t.Title},
					A11YState: state,
					Content:   []gui.View{appIcon("menu", 14, appButtonIconColor(gui.ButtonGhost))},
					Variant:   gui.ButtonGhost,
					Sizing:    gui.FixedFixed, Width: 28, Height: 28,
					Padding: gui.NoPadding, HAlign: gui.Some(gui.HAlignCenter), VAlign: gui.Some(gui.VAlignMiddle),
					Disabled: disabled, OnClick: onClick,
				}
				return appFlatButtonWithPress(buttonCfg, onPress)
			})
		},
		Content: []gui.View{gui.Column(gui.ContainerCfg{
			Sizing: gui.FitFit, Padding: gui.NewPadding(4, 4, 4, 4),
			Spacing: gui.SpacingPx(1), SizeBorder: gui.NoBorder, Content: rows,
		})},
	})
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
		selectCfg.Colors = gui.ColorSet{
			Base: torOSMenuHighlight, Hover: torOSMenuHighlight, Click: torOSMenuPressed,
			Focus: torOSMenuHighlight,
		}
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
		rowColor = torOSMenuHighlight
	}
	return gui.Row(gui.ContainerCfg{
		ID: stableWidgetID("ticket-row", t.Name), Sizing: gui.FillFit, Color: rowColor,
		Radius: gui.RadiusPx(2), Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		VAlign: gui.VAlignMiddle, Content: rowContent,
	})
}

type ticketMetadataPair struct {
	Key   string
	Value string
}

func ticketMetadataPairs(metadata []string) []ticketMetadataPair {
	var pairs []ticketMetadataPair
	for _, line := range metadata {
		key, value, found := strings.Cut(line, ": ")
		if !found {
			key, value, _ = strings.Cut(line, ":")
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if key == "" {
			continue
		}
		// Title, status and label are already shown in the ticket header.
		switch key {
		case "title", "status", "project_label":
			continue
		}
		pairs = append(pairs, ticketMetadataPair{Key: key, Value: value})
	}
	return pairs
}

func ticketMetadataView(metadata []string) gui.View {
	pairs := ticketMetadataPairs(metadata)
	if len(pairs) == 0 {
		return nil
	}
	small := gui.CurrentTheme().TextStyleBodySmall
	keyStyle := small.Bold()
	keyStyle.Color = mutedIconColor()
	rows := []gui.View{gui.Text(gui.TextCfg{ID: "ticket-metadata-heading", Text: "Ticket metadata", TextStyle: keyStyle, Sizing: gui.FillFit, Mode: gui.TextModeWrap, Focusable: true, FocusSkip: true})}
	for index, pair := range pairs {
		value := pair.Value
		if value == "" {
			value = "—"
		}
		// Stack each key above its value so long session IDs and paths get
		// the full reader width and wrap naturally without invisible break
		// characters that would pollute copied text.
		rows = append(rows, gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
			Content: []gui.View{
				gui.Text(gui.TextCfg{ID: fmt.Sprintf("ticket-metadata-key-%d", index), Text: pair.Key, TextStyle: keyStyle, Sizing: gui.FillFit, Mode: gui.TextModeWrap, Focusable: true, FocusSkip: true}),
				gui.Text(gui.TextCfg{ID: fmt.Sprintf("ticket-metadata-value-%d", index), Text: value, TextStyle: small, Sizing: gui.FillFit, Mode: gui.TextModeWrap, Focusable: true, FocusSkip: true}),
			},
		}))
	}
	return gui.Column(gui.ContainerCfg{
		ID: "ticket-metadata", Sizing: gui.FillFit, Padding: gui.NewPadding(5, 8, 5, 8),
		Spacing: gui.SpacingPx(4), Color: gui.CurrentTheme().ColorPanel, Radius: gui.RadiusPx(2),
		Content: rows,
	})
}

func ticketReaderHeader(t ticketfiles.Ticket) gui.View {
	titleStyle := gui.CurrentTheme().TextStyleTitleSmall
	var content []gui.View
	content = append(content, ticketStatusBadge(t.Status))
	if t.Label != "" {
		content = append(content, gui.Label(t.Label, gui.CurrentTheme().TextStyleBodySmall))
	}
	content = append(content, gui.Label("-", gui.TextStyle{Color: mutedIconColor()}))
	content = append(content, gui.Text(gui.TextCfg{ID: "ticket-reader-title", Text: t.Title, TextStyle: titleStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true}))
	return gui.Row(gui.ContainerCfg{
		ID: "ticket-reader-header", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Content: content,
	})
}

func ticketBodyMarkdown(t ticketfiles.Ticket) string {
	lines := strings.Split(t.Body, "\n")
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if heading, ok := strings.CutPrefix(trimmed, "# "); ok {
			heading = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(heading), "#"))
			if strings.EqualFold(heading, strings.TrimSpace(t.Title)) {
				lines = append(lines[:index], lines[index+1:]...)
			}
		}
		break
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

const ticketReaderMaxWidth float32 = 900

// ticketReaderColumn keeps ticket prose and metadata at a comfortable reading
// measure on wide windows while filling narrower reader panes.
func ticketReaderColumn(items []gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		ID: "ticket-reader-content", Sizing: gui.FillFit, MaxWidth: ticketReaderMaxWidth,
		Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), Content: items,
	})
}

func ticketReaderItems(w *gui.Window, t ticketfiles.Ticket) []gui.View {
	items := []gui.View{
		ticketReaderHeader(t),
		gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(4, 0, 4, 0)}),
	}
	if body := ticketBodyMarkdown(t); body != "" {
		items = append(items, w.Markdown(gui.MarkdownCfg{
			ID: "ticket-body-markdown", Source: body, Style: gui.DefaultMarkdownStyle(),
			DisableExternalAPIs: true, Focusable: true,
		}))
	}
	if metadata := ticketMetadataView(t.Metadata); metadata != nil {
		items = append(items, gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(4, 0, 4, 0)}), metadata)
	}
	return items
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
