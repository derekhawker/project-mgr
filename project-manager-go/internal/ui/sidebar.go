package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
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

func sidebarDisplayLabel(w workspace, t ticketfiles.Ticket) string {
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

func sidebarGroupHeading(id, label string) gui.View {
	style := gui.CurrentTheme().TextStyleBodySmall.Bold()
	style.Size = 11
	style.Color = appMutedTextColor()
	style.LetterSpacing = 0.3
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(6, 8, 5, 8), SizeBorder: gui.NoBorder,
		Color: torOSSidebarRowLine,
		Content: []gui.View{gui.Text(gui.TextCfg{
			ID: id, Text: label, TextStyle: style, Mode: gui.TextModeWrap,
			Sizing: gui.FillFit, Focusable: true, FocusSkip: true,
		})},
	})
}

// sidebarSectionHeading is a screen-reader-only heading for a sidebar panel.
// The panels rely on stacked grey fills and spacing instead of visible section
// titles, while assistive tech still hears the destination name.
func sidebarSectionHeading(id, label string) gui.View {
	return gui.Column(gui.ContainerCfg{
		ID: id, Sizing: gui.FixedFixed, Width: 0, Height: 0,
		Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Color: gui.ColorTransparent,
		A11YRole: gui.AccessRoleHeading, A11YCfg: gui.A11YCfg{A11YLabel: label},
	})
}

func sidebarGroupBlock(content ...gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(0, 0, 8, 0),
		Spacing: gui.SpacingPx(0), SizeBorder: gui.NoBorder, Content: content,
	})
}

const (
	sidebarRowDividerHeight     = torOSDividerWidth
	sidebarRowDividerInset      = 0
	sidebarTicketRowLeftPadding = 16
	sidebarTicketRowRightPad    = 8
)

// sidebarRowDivider is the full-width bottom rule between adjacent tickets in
// a group. It routes through the shared list divider so every list uses the
// same subtle TorOS separator geometry: flush to both sides, no padding.
func sidebarRowDivider(id string) gui.View {
	return appListDivider(id)
}

func sidebarTicketRow(w *gui.Window, state *appState, entry recentTicketEntry, showWorkspace, last bool, idPrefix string) gui.View {
	e := entry
	opencodeStatus := ticketSessionStatus(state, e.Ticket)
	var content []gui.View
	if blocked := ticketBlockedIndicator(e.Ticket, 13); blocked != nil {
		content = append(content, blocked)
	}
	a11yLabel := e.Ticket.Title
	if _, label, _ := ticketIndicator(e.Ticket, opencodeStatus); label != "" {
		a11yLabel += ", " + label
	}
	a11yLabel += ", " + e.Workspace.Name
	if indicator := ticketIndicatorView(e.Ticket, opencodeStatus, 13); indicator != nil {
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
	ticketKey := e.Workspace.ID + "\x00" + e.Ticket.Name
	cfg := gui.ButtonCfg{
		ID:      stableWidgetID(idPrefix, ticketKey),
		A11YCfg: gui.A11YCfg{A11YLabel: a11yLabel},
		Content: []gui.View{gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4),
			VAlign: gui.VAlignMiddle, Content: content,
		})},
		Variant: gui.ButtonGhost, Sizing: gui.FillFit,
		Padding:    gui.NewPadding(3, sidebarTicketRowRightPad, 3, sidebarTicketRowLeftPadding),
		SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			s.closePullRequestToolTerminal()
			s.showRepositories = false
			s.showPullRequests = false
			s.showPorts = false
			s.showWorkspaces = false
			s.showQuickRequests = false
			s.openTicketForWork(ctx.Window, e.Workspace, e.Ticket.Name)
			ctx.Consume()
		},
	}
	active := ticketWorkChromeActive(state) &&
		state.work.WorkspaceID == e.Workspace.ID && state.work.TicketName == e.Ticket.Name
	if active {
		cfg.A11YState = gui.AccessStateSelected
	}
	button := appListRowButtonHighlight(cfg)
	if active {
		button = sidebarActiveTicketRowButton(cfg)
	}
	menuID := stableWidgetID("ticket-row-label-menu", e.Workspace.ID+"\x00"+e.Ticket.Name)
	menu := appBorderlessContextMenu(w, gui.ContextMenuCfg{
		ID: menuID, Sizing: gui.FillFit, Padding: gui.NoPadding,
		Colors: appMenuPopoverColors(), ColorSelect: torOSMenuHighlight, ColorTextOnSelect: torOSMenuInk,
		Items: []gui.MenuItemCfg{{
			ID:   stableWidgetID("ticket-row-change-label", e.Workspace.ID+"\x00"+e.Ticket.Name),
			Text: "Change label…",
			Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).openTicketLabelEditor(ctx.Window, e.Workspace, e.Ticket)
			},
		}},
		Content: []gui.View{button},
	})
	row := []gui.View{menu}
	if !last {
		row = append(row, sidebarRowDivider(stableWidgetID(idPrefix+"-divider", ticketKey)))
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		SizeBorder: gui.NoBorder, Color: gui.ColorTransparent, Content: row,
	})
}

// sidebarActiveTicketRowButton renders the current ticket row on the main
// navigation surface without any hover, press, or focus fill change. The row's
// raised treatment—the seamless connection to the rail on the left and the dark
// outset border on the right—is painted by the shell-level decorations built by
// activeTicketRowTabDecoration so the fill can cross the rail shadow and the
// sidebar pane border. The button itself stays borderless and shadowless so
// its content never shifts.
func sidebarActiveTicketRowButton(cfg gui.ButtonCfg) gui.View {
	cfg.SizeBorder = gui.NoBorder
	cfg.Colors.Base = torOSNavPanel
	cfg.Colors.Hover = torOSNavPanel
	cfg.Colors.Click = torOSNavPanel
	cfg.Colors.Focus = torOSNavPanel
	cfg.Colors.Border = gui.ColorTransparent
	cfg.Colors.BorderFocus = gui.ColorTransparent
	built := appFlatButtonCfg(cfg)
	built.Shadow = nil
	return gui.Themed(appSidebarSelectedFillTheme, func(*gui.Window) gui.View {
		return gui.Button(built)
	})
}

const (
	activeTicketRowTabConnectorID = "ticket-sidebar-active-tab-connector"
	activeTicketRowTabID          = "ticket-sidebar-active-tab"
)

type activeTicketRowTabRegion uint8

const (
	activeTicketRowConnector activeTicketRowTabRegion = iota
	activeTicketRowMain
)

// activeTicketRowTabDecoration is an out-of-flow (zero-height) fill painted
// behind the ticket sidebar rows and positioned after layout from the live
// active-row, list viewport, sidebar pane, and rail bounds. Two pieces join at
// the sidebar pane's left edge: the connector covers the rail's dark right
// border beside the active row, and the main piece fills from the pane edge to
// the active row's right edge where its nav-rail shadow draws the dark outset
// border directly before the workbench content.
func activeTicketRowTabDecoration(id string, state *appState, region activeTicketRowTabRegion, fill gui.Color, shadow *gui.BoxShadow) gui.View {
	return gui.Column(gui.ContainerCfg{
		ID: id, Sizing: gui.FixedFixed, Width: 0, Height: 0,
		Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
		Color: fill, Shadow: shadow,
		AmendLayout: func(ctx gui.EventCtx) {
			positionActiveTicketRowTab(ctx, state, region, fill)
		},
	})
}

func positionActiveTicketRowTab(ctx gui.EventCtx, state *appState, region activeTicketRowTabRegion, fill gui.Color) {
	if ctx.Layout == nil || ctx.Layout.Shape == nil {
		return
	}
	shape := ctx.Layout.Shape
	shape.X, shape.Y, shape.Width, shape.Height = 0, 0, 0, 0
	shape.Color = gui.ColorTransparent
	if !ticketWorkChromeActive(state) || ticketWorkSidebarCollapsed(state) {
		return
	}
	root := layoutRoot(ctx.Layout)
	row := findLayoutLeaf(root, stableWidgetID("recent-ticket", state.work.WorkspaceID+"\x00"+state.work.TicketName))
	list := findLayoutLeaf(root, "recent-tickets")
	pane := findLayoutLeaf(root, "ticket-sidebar-tickets")
	rail := findLayoutLeaf(root, "app-navigation-rail")
	if row == nil || row.Shape == nil || list == nil || list.Shape == nil ||
		pane == nil || pane.Shape == nil || rail == nil || rail.Shape == nil {
		return
	}
	rowShape, listShape, paneShape, railShape := row.Shape, list.Shape, pane.Shape, rail.Shape
	top := max(rowShape.Y, listShape.Y)
	bottom := min(rowShape.Y+rowShape.Height, listShape.Y+listShape.Height)
	if bottom <= top {
		return
	}
	var left, right float32
	switch region {
	case activeTicketRowConnector:
		left = railShape.X + railShape.Width
		right = paneShape.X
	default:
		left = paneShape.X
		right = rowShape.X + rowShape.Width
	}
	if right <= left {
		return
	}
	shape.X = left
	shape.Y = top
	shape.Width = right - left
	shape.Height = bottom - top
	shape.Color = fill
}

func layoutRoot(layout *gui.Layout) *gui.Layout {
	for layout != nil && layout.Parent != nil {
		layout = layout.Parent
	}
	return layout
}

func findLayoutLeaf(layout *gui.Layout, id string) *gui.Layout {
	if layout == nil || layout.Shape == nil {
		return nil
	}
	if layout.Shape.ID == id {
		return layout
	}
	for i := range layout.Children {
		if found := findLayoutLeaf(&layout.Children[i], id); found != nil {
			return found
		}
	}
	return nil
}

func recentTicketsPanel(w *gui.Window, state *appState) gui.View {
	recent := &state.recent
	var rows []gui.View
	if recent.err != nil {
		rows = append(rows, pageMessageInset(gui.Label("Unable to load recent tickets: "+recent.err.Error(), gui.TextStyle{})))
	}
	if recent.loading && !recent.loaded {
		rows = append(rows, pageMessageInset(loadingRows("Loading recent tickets…", 4)))
	} else if len(recent.entries) == 0 && recent.err == nil {
		rows = append(rows, pageMessageInset(gui.Label("No recent ticket sessions.", gui.TextStyle{})))
	} else {
		var groupBlocks []gui.View
		for index, group := range groupRecentTickets(recent.entries) {
			content := []gui.View{sidebarGroupHeading(fmt.Sprintf("recent-group-%d", index), group.Label)}
			for i, entry := range group.Entries {
				content = append(content, sidebarTicketRow(w, state, entry, false, i == len(group.Entries)-1, "recent-ticket"))
			}
			groupBlocks = append(groupBlocks, sidebarGroupBlock(content...))
		}
		rows = append(rows, appJoinListDividers(groupBlocks)...)
	}
	return appScrollable(gui.ContainerCfg{
		ID: "recent-tickets", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly,
	}, gui.NewPadding(secondSidebarPadding, 0, secondSidebarPadding, 0), 0, rows)
}

func workspaceSidebarRow(window *gui.Window, state *appState, w workspace, entries []sidebarWorkspaceTicket) gui.View {
	textStyle := gui.CurrentTheme().TextStyleBodySmall
	if state.selectedWorkspace == w.ID {
		textStyle.Color = torOSText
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
	var rowButton gui.View
	if state.selectedWorkspace == w.ID {
		row.A11YState = gui.AccessStateSelected
		rowButton = appSelectedButton(row)
	} else {
		rowButton = appFlatButton(row)
	}
	content := []gui.View{rowButton}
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
			A11YLabel: a11yAction + w.Name + " tickets", Variant: gui.ButtonGhost, Flat: true,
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
		rows = append(rows, pageMessageInset(gui.Label("Unable to load Workspace tickets: "+state.recent.err.Error(), gui.TextStyle{})))
	}
	if state.recent.loading && !state.recent.loaded {
		rows = append(rows, pageMessageInset(loadingRows("Loading Workspace tickets…", 4)))
	} else {
		sharedGroups, workspaceGroups := buildWorkspaceSidebarGroups(state.recent.entries, state.workspaces)
		if len(state.workspaces) == 0 && state.err == nil {
			rows = append(rows, pageMessageInset(gui.Label("No workspaces yet.", gui.TextStyle{})))
		}
		var groupBlocks []gui.View
		for index, group := range sharedGroups {
			content := []gui.View{sidebarGroupHeading(fmt.Sprintf("workspace-group-%d", index), group.Label)}
			for i, entry := range group.Entries {
				content = append(content, sidebarTicketRow(w, state, entry, true, i == len(group.Entries)-1, "workspace-sidebar-ticket"))
			}
			groupBlocks = append(groupBlocks, sidebarGroupBlock(content...))
		}
		for _, group := range workspaceGroups {
			content := []gui.View{workspaceSidebarRow(w, state, group.Workspace, group.Entries)}
			if !state.sidebarCollapsed[group.Workspace.ID] && len(group.Entries) > 0 {
				treeRows := make([]gui.View, 0, len(group.Entries))
				for i, item := range group.Entries {
					treeRows = append(treeRows, sidebarTicketRow(w, state, item.Entry, item.ShowWorkspace, i == len(group.Entries)-1, "workspace-sidebar-ticket"))
				}
				content = append(content, gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFit, Padding: gui.NewPadding(2, 0, 0, 0),
					Spacing: gui.SpacingPx(0), Content: treeRows,
				}))
			}
			groupBlocks = append(groupBlocks, sidebarGroupBlock(content...))
		}
		rows = append(rows, appJoinListDividers(groupBlocks)...)
	}
	return appScrollable(gui.ContainerCfg{
		ID: "workspace-list", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly,
	}, gui.NewPadding(secondSidebarPadding, 0, secondSidebarPadding, 0), 0, rows)
}
