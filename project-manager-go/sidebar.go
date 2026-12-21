package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

func ticketModifiedMillis(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

func sidebarLabelKey(label string) string {
	return strings.ToLower(strings.Join(strings.Fields(label), " "))
}

func sidebarDisplayLabel(w workspace, t ticket) string {
	if label := strings.Join(strings.Fields(t.Label), " "); label != "" {
		return label
	}
	return strings.Join(strings.Fields(w.Name), " ")
}

func sidebarTextLess(a, b string) bool {
	al, bl := strings.ToLower(a), strings.ToLower(b)
	if al != bl {
		return al < bl
	}
	return a < b
}

type sidebarWorkspaceTicket struct {
	Entry         recentTicketEntry
	ShowWorkspace bool
}

type sidebarSharedGroup struct {
	Label   string
	Entries []recentTicketEntry
}

type sidebarWorkspaceGroup struct {
	Workspace workspace
	Entries   []sidebarWorkspaceTicket
}

// buildWorkspaceSidebarGroups mirrors the Workspaces tab: sessions across
// Workspaces can share a project label, which becomes a top-level group with
// each ticket naming its owning Workspace. Labels that match a Workspace name
// belong to that Workspace instead, and other tickets stay under their owner.
func buildWorkspaceSidebarGroups(entries []recentTicketEntry, workspaces []workspace) ([]sidebarSharedGroup, []sidebarWorkspaceGroup) {
	workspaceByLabel := make(map[string]workspace, len(workspaces))
	workspaceIndex := make(map[string]int, len(workspaces))
	groups := make([]sidebarWorkspaceGroup, len(workspaces))
	for index, w := range workspaces {
		groups[index].Workspace = w
		workspaceIndex[w.ID] = index
		if key := sidebarLabelKey(w.Name); key != "" {
			if _, exists := workspaceByLabel[key]; !exists {
				workspaceByLabel[key] = w
			}
		}
	}

	owners := map[string]map[string]bool{}
	for _, entry := range entries {
		key := sidebarLabelKey(entry.Ticket.Label)
		if key == "" {
			continue
		}
		if owners[key] == nil {
			owners[key] = map[string]bool{}
		}
		owners[key][entry.Workspace.ID] = true
	}
	shared := map[string]bool{}
	for key, workspaceIDs := range owners {
		if len(workspaceIDs) > 1 {
			shared[key] = true
		}
	}

	sharedIndex := map[string]int{}
	var sharedGroups []sidebarSharedGroup
	for _, entry := range entries {
		rawKey := sidebarLabelKey(entry.Ticket.Label)
		if rawKey != "" {
			if target, ok := workspaceByLabel[rawKey]; ok {
				if index, exists := workspaceIndex[target.ID]; exists {
					groups[index].Entries = append(groups[index].Entries, sidebarWorkspaceTicket{
						Entry: entry, ShowWorkspace: entry.Workspace.ID != target.ID,
					})
				}
				continue
			}
			if shared[rawKey] {
				if index, exists := sharedIndex[rawKey]; exists {
					sharedGroups[index].Entries = append(sharedGroups[index].Entries, entry)
				} else {
					sharedIndex[rawKey] = len(sharedGroups)
					sharedGroups = append(sharedGroups, sidebarSharedGroup{
						Label: strings.TrimSpace(entry.Ticket.Label), Entries: []recentTicketEntry{entry},
					})
				}
				continue
			}
		}
		if index, ok := workspaceIndex[entry.Workspace.ID]; ok {
			groups[index].Entries = append(groups[index].Entries, sidebarWorkspaceTicket{Entry: entry})
		}
	}

	sort.Slice(sharedGroups, func(i, j int) bool {
		return sidebarTextLess(sharedGroups[i].Label, sharedGroups[j].Label)
	})
	for index := range sharedGroups {
		sort.SliceStable(sharedGroups[index].Entries, func(i, j int) bool {
			a, b := sharedGroups[index].Entries[i], sharedGroups[index].Entries[j]
			if sidebarTextLess(a.Ticket.Title, b.Ticket.Title) {
				return true
			}
			if sidebarTextLess(b.Ticket.Title, a.Ticket.Title) {
				return false
			}
			return a.Ticket.Name < b.Ticket.Name
		})
	}
	for index := range groups {
		sort.SliceStable(groups[index].Entries, func(i, j int) bool {
			a, b := groups[index].Entries[i], groups[index].Entries[j]
			am, bm := ticketModifiedMillis(a.Entry.Modified), ticketModifiedMillis(b.Entry.Modified)
			if am != bm {
				return am > bm
			}
			return a.Entry.Ticket.Name < b.Entry.Ticket.Name
		})
	}
	return sharedGroups, groups
}

func sidebarGroupHeading(id, label string, workspaceHeading bool) gui.View {
	style := gui.CurrentTheme().TextStyleBodySmall
	style.Color = mutedIconColor()
	if workspaceHeading {
		style = gui.CurrentTheme().TextStyleBody.Bold()
	}
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 2, 8),
		Content: []gui.View{gui.Text(gui.TextCfg{ID: id, Text: label, TextStyle: style, Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true})},
	})
}

func sidebarSectionHeading(id, label string) gui.View {
	style := gui.CurrentTheme().TextStyleBodySmall.Bold()
	return gui.Row(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFit, Padding: gui.NewPadding(2, 6, 2, 4),
		Content: []gui.View{gui.Text(gui.TextCfg{
			ID: id + "-text", Text: label, TextStyle: style, Mode: gui.TextModeWrap,
			Sizing: gui.FillFit, Focusable: true, FocusSkip: true,
		})},
	})
}

func sidebarTicketRow(w *gui.Window, entry recentTicketEntry, showWorkspace, grouped bool, idPrefix string) gui.View {
	e := entry
	var content []gui.View
	content = append(content, gui.Label("›", gui.TextStyle{Color: mutedIconColor()}))
	if blocked := ticketBlockedIndicator(e.Ticket, 13); blocked != nil {
		content = append(content, blocked)
	}
	a11yLabel := e.Ticket.Title
	if _, label, _ := ticketIndicator(e.Ticket); label != "" {
		a11yLabel += ", " + label
	}
	a11yLabel += ", " + e.Workspace.Name
	if indicator := ticketIndicatorView(e.Ticket, 13); indicator != nil {
		content = append(content, indicator)
	}
	if showWorkspace {
		content = append(content, gui.Badge(gui.BadgeCfg{
			Label: e.Workspace.Name, TextStyle: gui.TextStyle{Size: 10},
			Padding: gui.NewPadding(0, 4, 0, 4),
			A11YCfg: gui.A11YCfg{A11YLabel: "Workspace " + e.Workspace.Name},
		}))
		content = append(content, gui.Label("·", gui.TextStyle{Color: mutedIconColor()}))
	}
	content = append(content, gui.Text(gui.TextCfg{Text: e.Ticket.Title, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	paddingLeft := float32(8)
	if grouped {
		paddingLeft = 22
	}
	button := gui.Button(gui.ButtonCfg{
		ID:      stableWidgetID(idPrefix, e.Workspace.ID+"\x00"+e.Ticket.Name),
		A11YCfg: gui.A11YCfg{A11YLabel: a11yLabel},
		Content: []gui.View{gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4),
			VAlign: gui.VAlignMiddle, Content: content,
		})},
		Variant: gui.ButtonGhost, Sizing: gui.FillFit, Padding: gui.NewPadding(3, 8, 3, paddingLeft),
		SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			s.showRepositories = false
			s.showPullRequests = false
			s.showPorts = false
			s.showWorkspaces = false
			s.showQuickRequests = false
			s.openTicketForWork(ctx.Window, e.Workspace, e.Ticket.Name)
			ctx.Consume()
		},
	})
	menuID := stableWidgetID("ticket-row-label-menu", e.Workspace.ID+"\x00"+e.Ticket.Name)
	return gui.ContextMenu(w, gui.ContextMenuCfg{
		ID: menuID, Sizing: gui.FillFit, Padding: gui.NoPadding,
		Items: []gui.MenuItemCfg{{
			ID:   stableWidgetID("ticket-row-change-label", e.Workspace.ID+"\x00"+e.Ticket.Name),
			Text: "Change label…",
			Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).openTicketLabelEditor(ctx.Window, e.Workspace, e.Ticket)
			},
		}},
		Content: []gui.View{button},
	})
}

func recentTicketsPanel(w *gui.Window, state *appState) gui.View {
	recent := &state.recent
	var rows []gui.View
	if recent.err != nil {
		rows = append(rows, gui.Label("Unable to load recent tickets: "+recent.err.Error(), gui.TextStyle{}))
	}
	if recent.loading && !recent.loaded {
		rows = append(rows, loadingRows("Loading recent tickets…", 4))
	} else if len(recent.entries) == 0 && recent.err == nil {
		rows = append(rows, gui.Label("No recent ticket sessions.", gui.TextStyle{}))
	} else {
		for index, group := range groupRecentTickets(recent.entries) {
			rows = append(rows, sidebarGroupHeading(fmt.Sprintf("recent-group-%d", index), group.Label, false))
			for _, entry := range group.Entries {
				rows = append(rows, sidebarTicketRow(w, entry, false, false, "recent-ticket"))
			}
		}
	}
	return gui.Column(gui.ContainerCfg{
		ID: "recent-tickets", Sizing: gui.FillFill, Scrollable: true, ScrollMode: gui.ScrollVerticalOnly,
		Padding: gui.NewPadding(2, 2, 2, 2), Spacing: gui.SpacingPx(2), Content: rows,
	})
}

func workspaceSidebarRow(window *gui.Window, state *appState, w workspace, entries []sidebarWorkspaceTicket) gui.View {
	textStyle := gui.CurrentTheme().TextStyleBodySmall
	if state.selectedWorkspace == w.ID {
		textStyle.Color = gui.RGBA(25, 25, 25, 255)
	}
	countText := "…"
	countLabel := "ticket count loading"
	if count, ok := state.workspaceCounts[w.ID]; ok {
		if count.err != nil {
			countText, countLabel = "—", "ticket count unavailable"
		} else {
			countText, countLabel = fmt.Sprint(count.count), fmt.Sprintf("%d outstanding tickets", count.count)
		}
	}
	row := gui.ButtonCfg{
		ID: "workspace-" + w.ID, A11YCfg: gui.A11YCfg{A11YLabel: w.Name + ", " + countLabel},
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: w.Name, TextStyle: textStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			gui.Badge(gui.BadgeCfg{Label: countText, TextStyle: gui.TextStyle{Size: 11}, Padding: gui.NewPadding(1, 5, 1, 5), A11YCfg: gui.A11YCfg{A11YLabel: countLabel}}),
		},
		Variant: gui.ButtonGhost, Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 4, 8),
		SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			s.pendingWorkName = ""
			s.loadWorkspace(ctx.Window, w)
		},
	}
	if state.selectedWorkspace == w.ID {
		selected := gui.RGBA(255, 255, 255, 255)
		row.Colors = gui.ColorSet{Base: selected, Hover: selected, Click: selected, Focus: selected}
		row.A11YState = gui.AccessStateSelected
	}
	content := []gui.View{gui.Button(row)}
	if len(entries) > 0 {
		expanded := !state.sidebarCollapsed[w.ID]
		icon := "chevronRight"
		a11yAction := "Expand "
		a11yState := gui.AccessState(0)
		if expanded {
			icon = "chevron"
			a11yAction = "Collapse "
			a11yState = gui.AccessStateExpanded
		}
		content = append(content, appIconButton(appIconButtonConfig{
			ID: stableWidgetID("workspace-disclosure", w.ID), Icon: icon,
			A11YLabel: a11yAction + w.Name + " tickets", Variant: gui.ButtonGhost,
			Size: 24, IconSize: 14, A11YState: a11yState,
			OnClick: func(ctx gui.EventCtx) {
				s := gui.State[appState](ctx.Window)
				if s.sidebarCollapsed == nil {
					s.sidebarCollapsed = map[string]bool{}
				}
				s.sidebarCollapsed[w.ID] = !s.sidebarCollapsed[w.ID]
				ctx.Consume()
			},
		}))
	}
	return gui.Row(gui.ContainerCfg{
		ID: "workspace-row-" + w.ID, Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(2), VAlign: gui.VAlignMiddle, Content: content,
	})
}

func workspaceSidebarPanel(w *gui.Window, state *appState) gui.View {
	var rows []gui.View
	if state.recent.err != nil {
		rows = append(rows, gui.Label("Unable to load Workspace tickets: "+state.recent.err.Error(), gui.TextStyle{}))
	}
	if state.recent.loading && !state.recent.loaded {
		rows = append(rows, loadingRows("Loading Workspace tickets…", 4))
	} else {
		sharedGroups, workspaceGroups := buildWorkspaceSidebarGroups(state.recent.entries, state.workspaces)
		if len(state.workspaces) == 0 && state.err == nil {
			rows = append(rows, gui.Label("No workspaces yet.", gui.TextStyle{}))
		}
		for index, group := range sharedGroups {
			rows = append(rows, sidebarGroupHeading(fmt.Sprintf("workspace-group-%d", index), group.Label, true))
			for _, entry := range group.Entries {
				rows = append(rows, sidebarTicketRow(w, entry, true, true, "workspace-sidebar-ticket"))
			}
		}
		for _, group := range workspaceGroups {
			rows = append(rows, workspaceSidebarRow(w, state, group.Workspace, group.Entries))
			if state.sidebarCollapsed[group.Workspace.ID] {
				continue
			}
			for _, item := range group.Entries {
				rows = append(rows, sidebarTicketRow(w, item.Entry, item.ShowWorkspace, true, "workspace-sidebar-ticket"))
			}
		}
	}
	return gui.Column(gui.ContainerCfg{
		ID: "workspace-list", Scrollable: true, ScrollMode: gui.ScrollVerticalOnly,
		Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: rows,
	})
}
