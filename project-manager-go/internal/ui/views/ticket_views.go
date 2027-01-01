package views

import (
	"fmt"
	"strings"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	widgets "github.com/derekhawker/project-mgr/project-manager-go/internal/ui/widgets"
	"github.com/go-gui-org/go-gui/gui"
)

func TicketStatusLabel(status string) string {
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

func TicketStatusBadge(status string) gui.View {
	border, ink := widgets.TorOSStatusDraftBorder, widgets.TorOSStatusDraftInk
	switch status {
	case "blocked":
		border, ink = widgets.TorOSStatusBlockedBorder, widgets.TorOSStatusBlockedInk
	case "in_progress":
		border, ink = widgets.TorOSStatusProgressBorder, widgets.TorOSStatusProgressInk
	case "done":
		border, ink = widgets.TorOSStatusDoneBorder, widgets.TorOSStatusDoneInk
	case "cancelled":
		border, ink = widgets.TorOSStatusBlockedBorder, widgets.TorOSStatusBlockedInk
	}
	label := TicketStatusLabel(status)
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FitFit, Padding: gui.NewPadding(1, 4, 1, 4), Color: widgets.TorOSPage,
		ColorBorder: border, SizeBorder: gui.BorderThin,
		Radius:   gui.RadiusPx(4),
		A11YRole: gui.AccessRoleStaticText,
		A11YCfg:  gui.A11YCfg{A11YLabel: "Status: " + label},
		Content: []gui.View{gui.Text(gui.TextCfg{
			Text: label, TextStyle: gui.TextStyle{Size: 12, Color: ink}, Sizing: gui.FitFit,
		})},
	})
}

// TicketIndicator mirrors the Tauri TicketSessionIndicator: it surfaces a
// missing session or OpenCode attention state without adding ticket status text.
func TicketIndicator(t ticketfiles.Ticket, opencodeStatus string) (string, string, gui.Color) {
	defaultColor := widgets.MutedIconColor()
	if t.Status == "in_progress" && !t.HasWorkSession {
		return "caution", "Ticket has no work session", gui.CurrentTheme().TextStyleWarning.Color
	}
	switch opencodeStatus {
	case "waiting_for_input":
		return "questionBubble", "OpenCode is waiting for your input", widgets.AppSidebarAwareColor(widgets.TorOSBlue, widgets.TorOSSidebarIconBlue)
	case "idle", "ready_for_review":
		return "pause", "OpenCode session is paused", widgets.AppSidebarAwareColor(widgets.TorOSOchre, widgets.TorOSSidebarIconAmber)
	case "failed", "reconnecting", "unknown":
		return "caution", "OpenCode session needs attention: " + strings.ReplaceAll(opencodeStatus, "_", " "), gui.CurrentTheme().TextStyleWarning.Color
	}
	return "", "", defaultColor
}

func TicketIndicatorView(t ticketfiles.Ticket, opencodeStatus string, size float32) gui.View {
	name, _, color := TicketIndicator(t, opencodeStatus)
	if name == "" {
		return nil
	}
	return widgets.AppIcon(name, size, color)
}

func TicketBlockedIndicator(t ticketfiles.Ticket, size float32) gui.View {
	if t.Status != "blocked" {
		return nil
	}
	return widgets.AppIcon("circleX", size, widgets.AppSidebarAwareColor(widgets.TorOSRed, widgets.TorOSSidebarIconRed))
}

func TicketRowActiveSession(t ticketfiles.Ticket, opencodeStatus string) bool {
	if !t.HasWorkSession {
		return false
	}
	switch opencodeStatus {
	case "starting", "running", "retrying", "waiting_for_input":
		return true
	}
	return false
}

func TicketArchivedDateLabel(t ticketfiles.Ticket) string {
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
	TicketListStatusColumnWidth = 90
	TicketListIndicatorWidth    = 14
)

func TicketListStatusCell(status string) gui.View {
	return gui.Row(gui.ContainerCfg{
		Width: TicketListStatusColumnWidth, Sizing: gui.FixedFit, Padding: gui.NoPadding,
		VAlign: gui.VAlignMiddle, Content: []gui.View{TicketStatusBadge(status)},
	})
}

func TicketListIndicatorCell(t ticketfiles.Ticket, opencodeStatus string) gui.View {
	var content []gui.View
	if indicator := TicketIndicatorView(t, opencodeStatus, 14); indicator != nil {
		content = append(content, indicator)
	}
	return gui.Row(gui.ContainerCfg{
		Width: TicketListIndicatorWidth, Sizing: gui.FixedFit, Padding: gui.NoPadding,
		VAlign: gui.VAlignMiddle, Content: content,
	})
}

func TicketRowActionsMenu(w *gui.Window, t ticketfiles.Ticket, disabled bool, items []gui.MenuItemCfg) gui.View {
	menuID := widgets.StableWidgetID("ticket-actions-menu", t.Name)
	menuButtonSize := widgets.AppActionButtonHeight(w)
	var rows []gui.View
	for _, item := range widgets.AppMenuSeparatedItems(items) {
		switch {
		case item.Separator:
			rows = append(rows, widgets.AppMenuSeparator())
		case item.ID == "__subtitle__":
			muted := gui.CurrentTheme().TextStyleBodySmall
			muted.Color = widgets.MutedIconColor()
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
			rows = append(rows, widgets.AppMenuButton(gui.ButtonCfg{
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
	return widgets.AppPopover(w, gui.PopoverCfg{
		ID: menuID, A11YCfg: gui.A11YCfg{A11YLabel: "Ticket actions for: " + t.Title},
		Padding: gui.NoPadding, Colors: widgets.AppMenuPopoverColors(),
		SizeBorder: gui.BorderThin, Radius: gui.RadiusPx(widgets.AppButtonCornerRadius),
		Trigger: func(toggle func(gui.EventCtx)) gui.View {
			return widgets.AppPopoverMenuTrigger(menuID, widgets.AppPopoverMenuTriggerConfig{
				ID:          "button",
				A11YLabel:   "Ticket actions for: " + t.Title,
				LeadingIcon: "menu",
				IconSize:    14,
				HideLabel:   true,
				HideChevron: true,
				Variant:     gui.ButtonGhost,
				Sizing:      gui.FixedFixed,
				Width:       menuButtonSize,
				Height:      menuButtonSize,
				Padding:     gui.NoPadding,
				HAlign:      gui.Some(gui.HAlignCenter),
				VAlign:      gui.Some(gui.VAlignMiddle),
				Disabled:    disabled,
			}, toggle)
		},
		Content: []gui.View{gui.Column(gui.ContainerCfg{
			Sizing: gui.FitFit, Padding: gui.NewPadding(4, 4, 4, 4),
			Spacing: gui.SpacingPx(1), SizeBorder: gui.NoBorder, Content: rows,
		})},
	})
}

type TicketMetadataPair struct {
	Key   string
	Value string
}

func TicketMetadataPairs(metadata []string) []TicketMetadataPair {
	var pairs []TicketMetadataPair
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
		pairs = append(pairs, TicketMetadataPair{Key: key, Value: value})
	}
	return pairs
}

func TicketMetadataView(metadata []string) gui.View {
	pairs := TicketMetadataPairs(metadata)
	if len(pairs) == 0 {
		return nil
	}
	small := gui.CurrentTheme().TextStyleBodySmall
	keyStyle := small.Bold()
	keyStyle.Color = widgets.MutedIconColor()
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

func TicketReaderHeader(t ticketfiles.Ticket) gui.View {
	titleStyle := gui.CurrentTheme().TextStyleTitleSmall
	var content []gui.View
	content = append(content, TicketStatusBadge(t.Status))
	if t.Label != "" {
		content = append(content, gui.Label(t.Label, gui.CurrentTheme().TextStyleBodySmall))
	}
	content = append(content, gui.Label("-", gui.TextStyle{Color: widgets.MutedIconColor()}))
	content = append(content, gui.Text(gui.TextCfg{ID: "ticket-reader-title", Text: t.Title, TextStyle: titleStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true}))
	return gui.Row(gui.ContainerCfg{
		ID: "ticket-reader-header", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Content: content,
	})
}

func TicketBodyMarkdown(t ticketfiles.Ticket) string {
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

const TicketReaderMaxWidth float32 = 900

// TicketReaderColumn keeps ticket prose and metadata at a comfortable reading
// measure on wide windows while filling narrower reader panes.
func TicketReaderColumn(items []gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		ID: "ticket-reader-content", Sizing: gui.FillFit, MaxWidth: TicketReaderMaxWidth,
		Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), Content: items,
	})
}

func TicketReaderItems(w *gui.Window, t ticketfiles.Ticket) []gui.View {
	items := []gui.View{
		TicketReaderHeader(t),
		gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(4, 0, 4, 0)}),
	}
	if body := TicketBodyMarkdown(t); body != "" {
		items = append(items, w.Markdown(gui.MarkdownCfg{
			ID: "ticket-body-markdown", Source: body, Style: gui.DefaultMarkdownStyle(),
			DisableExternalAPIs: true, Focusable: true,
		}))
	}
	if metadata := TicketMetadataView(t.Metadata); metadata != nil {
		items = append(items, gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(4, 0, 4, 0)}), metadata)
	}
	return items
}
