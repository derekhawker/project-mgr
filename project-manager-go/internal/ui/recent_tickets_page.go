package ui

import (
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

// recentTicketsDestinationPage is the top-level Tickets destination: a
// cross-Workspace list of recently worked-on tickets in modification-time
// order, with refresh, loading, empty, and error states.
func recentTicketsDestinationPage(w *gui.Window, state *appState) gui.View {
	recent := &state.recent
	theme := gui.CurrentTheme()
	small := theme.TextStyleBodySmall
	muted := small
	muted.Color = mutedIconColor()

	toolbar := gui.Row(gui.ContainerCfg{
		ID: "recent-tickets-toolbar", Sizing: gui.FillFixed, Height: 32, MinHeight: 32,
		Padding: gui.NewPadding(0, 12, 0, 12), Spacing: gui.SpacingPx(8),
		VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				ID: "recent-tickets-heading", Text: "Recently worked-on tickets",
				TextStyle: theme.TextStyleBody.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				Focusable: true, FocusSkip: true,
			}),
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}),
			wrappedWithTooltip(w, "refresh-recent-tickets-tooltip", "Refresh recent tickets", appIconButton(appIconButtonConfig{
				ID: "refresh-recent-tickets", Icon: "refresh", A11YLabel: "Refresh recent tickets",
				Variant: gui.ButtonGhost, Loading: recent.loading && recent.loaded,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).loadRecentTickets(ctx.Window)
					ctx.Consume()
				},
			})),
			wrappedWithTooltip(w, "recent-tickets-browse-workspaces-tooltip", "Browse Workspaces", appActionButton(gui.ButtonCfg{
				ID: "recent-tickets-browse-workspaces", Label: "Browse Workspaces",
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).selectDestination(destinationWorkspaces, ctx.Window)
					ctx.Consume()
				},
			})),
		},
	})

	var rows []gui.View
	if recent.loading && len(recent.entries) > 0 {
		rows = append(rows, pageMessageInsetWide(gui.Text(gui.TextCfg{
			ID: "recent-tickets-refreshing", Text: "Refreshing recent tickets…",
			TextStyle: muted, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		})))
	}
	if state.err != nil {
		rows = append(rows, pageMessageInsetWide(gui.Text(gui.TextCfg{
			ID: "recent-tickets-workspace-error", Text: "Unable to load Workspace tickets: " + state.err.Error(),
			TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		})))
	}
	if recent.err != nil {
		rows = append(rows, pageMessageInsetWide(gui.Text(gui.TextCfg{
			ID: "recent-tickets-error", Text: "Unable to load recent tickets: " + recent.err.Error(),
			TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		})))
	}
	if recent.loading && len(recent.entries) == 0 {
		rows = append(rows, pageMessageInsetWide(loadingRows("Loading recent tickets…", 6)))
	} else if len(recent.entries) == 0 && recent.err == nil && state.err == nil && !recent.loading {
		rows = append(rows, pageMessageInsetWide(gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8),
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					ID: "recent-tickets-empty", Text: "No recently worked-on tickets across your Workspaces.",
					TextStyle: muted, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
					Focusable: true, FocusSkip: true,
				}),
				appPrimaryButton(gui.ButtonCfg{
					ID: "recent-tickets-create-ticket", Label: "Create ticket",
					Icon: appPrimaryIconCfg("plus"),
					OnClick: func(ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).openWorkspacePicker(ctx.Window, "ticket")
						ctx.Consume()
					},
				}),
			},
		})))
	} else {
		destinationRows := make([]gui.View, 0, len(recent.entries))
		for _, entry := range recent.entries {
			destinationRows = append(destinationRows, recentTicketDestinationRow(state, entry))
		}
		rows = append(rows, appJoinListDividers(destinationRows)...)
	}

	list := appScrollable(gui.ContainerCfg{
		ID: "recent-tickets-page-list", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly,
	}, gui.NewPadding(secondSidebarPadding, 0, secondSidebarPadding, 0), 2, rows)
	panel := secondSidebarSinglePane("recent-tickets-page", list)
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(secondSidebarGap),
		SizeBorder: gui.NoBorder, Content: []gui.View{toolbar, panel},
	})
}

func recentTicketModifiedLabel(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("Jan 2, 15:04")
}

func recentTicketDestinationRow(state *appState, entry recentTicketEntry) gui.View {
	e := entry
	opencodeStatus := ticketSessionStatus(state, e.Ticket)
	theme := gui.CurrentTheme()
	small := theme.TextStyleBodySmall
	muted := small
	muted.Color = mutedIconColor()
	key := e.Workspace.ID + "\x00" + e.Ticket.Name
	action := "Open"
	if e.Ticket.HasWorkSession {
		action = "Resume"
	}
	titleRowContent := make([]gui.View, 0, 3)
	if blocked := ticketBlockedIndicator(e.Ticket, 13); blocked != nil {
		titleRowContent = append(titleRowContent, blocked)
	}
	if indicator := ticketIndicatorView(e.Ticket, opencodeStatus, 13); indicator != nil {
		titleRowContent = append(titleRowContent, indicator)
	}
	titleRowContent = append(titleRowContent,
		gui.Text(gui.TextCfg{Text: e.Ticket.Title, TextStyle: theme.TextStyleBody.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
	)
	metaContent := []gui.View{
		gui.Text(gui.TextCfg{Text: e.Workspace.Name, TextStyle: muted, Mode: gui.TextModeWrap, Sizing: gui.FitFit}),
		ticketStatusBadge(e.Ticket.Status),
	}
	if modified := recentTicketModifiedLabel(e.Modified); modified != "" {
		metaContent = append(metaContent, gui.Text(gui.TextCfg{Text: modified, TextStyle: muted, Mode: gui.TextModeWrap, Sizing: gui.FitFit}))
	}
	content := gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			gui.Column(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(2),
				Content: []gui.View{
					gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), VAlign: gui.VAlignMiddle, Content: titleRowContent}),
					gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Content: metaContent}),
				},
			}),
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}),
			gui.Label(action, small),
		},
	})
	return appListRowButton(gui.ButtonCfg{
		ID: stableWidgetID("recent-ticket-page-row", key),
		A11YCfg: gui.A11YCfg{
			A11YLabel: action + " ticket: " + e.Ticket.Title + " in " + e.Workspace.Name,
		},
		Content: []gui.View{content},
		Variant: gui.ButtonGhost, Sizing: gui.FillFit, Padding: gui.NewPadding(8, 12, 8, 12),
		SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).openTicketForWork(ctx.Window, e.Workspace, e.Ticket.Name)
			ctx.Consume()
		},
	})
}
