package ui

import (
	"github.com/go-gui-org/go-gui/gui"
)

const (
	sidebarModeTickets = "tickets"
	sidebarModeQrs     = "qrs"
)

func (s *appState) sidebarModeValue() string {
	if s.sidebarMode == sidebarModeQrs {
		return sidebarModeQrs
	}
	return sidebarModeTickets
}

func (s *appState) currentDestination() string {
	switch {
	case s.showSettings:
		return destinationSettings
	case s.showQuickRequests:
		return destinationQuickRequests
	case s.showWorkspaces || s.showPullRequests:
		return destinationWorkspaces
	default:
		return destinationTickets
	}
}

func (s *appState) clearDestinationView(window *gui.Window) {
	s.showSettings = false
	s.settingsSection = ""
	s.showWorkspaces = false
	s.showPullRequests = false
	s.showQuickRequests = false
	s.showTicketsDestination = false
	s.quickRequests.deleteMode = false
	s.quickRequests.selectedDelete = nil
	s.leaveQuickRequestPage(window)
	s.leaveChangeReview(window)
}

func (s *appState) selectDestination(id string, window *gui.Window) {
	if id == "" {
		id = destinationTickets
	}
	if section, ok := settingsSectionForDestination(id); ok {
		s.selectSettingsSection(window, section)
		return
	}
	if id != destinationPullRequests {
		s.closePullRequestToolTerminal()
	}
	s.clearDestinationView(window)
	switch id {
	case destinationWorkspaces:
		s.showWorkspaces = true
		s.loadWorkspaceCounts(window)
		s.loadRecentTickets(window)
	case destinationPullRequests:
		s.showWorkspaces = true
		s.showPullRequests = true
		s.maybeOpenPullRequests(window)
	case destinationQuickRequests:
		s.showQuickRequests = true
		s.sidebarMode = sidebarModeQrs
		s.loadQuickRequests(window)
	case destinationTickets:
		s.showTicketsDestination = true
		s.sidebarMode = sidebarModeTickets
		// Leaving a work or review view keeps the active work session and
		// terminal attached; the Tickets destination shows recent tickets.
		s.showWorkPage = false
		s.loadRecentTickets(window)
		s.focusActiveWorkspaceTerminal(window)
	default:
		s.showTicketsDestination = id == destinationTickets
	}
	if window != nil {
		window.InvalidateLayout()
	}
}

func (s *appState) maybeOpenPullRequests(window *gui.Window) {
	p := &s.pullRequests
	if p.initialized || p.candidatesLoading || p.generation != 0 {
		return
	}
	s.openPullRequests(window)
}

// selectWorkspacesTab switches between the Workspaces and Pull Requests tabs
// of the Workspaces destination. Pull Request state is retained across tab
// switches; the initial PR tab visit opens the browser.
func (s *appState) selectWorkspacesTab(window *gui.Window, tab string) {
	if tab != workspacesTabPullRequests {
		tab = workspacesTabWorkspaces
	}
	s.clearDestinationView(window)
	s.showWorkspaces = true
	if tab == workspacesTabPullRequests {
		s.showPullRequests = true
		s.maybeOpenPullRequests(window)
	} else {
		s.closePullRequestToolTerminal()
		s.loadWorkspaceCounts(window)
		s.loadRecentTickets(window)
	}
	if window != nil {
		window.InvalidateLayout()
	}
}

// currentNavigationDestination reports which sidebar destination control
// represents the current page. Unified Settings sections keep their original
// destination ids for the Ports and Repositories shortcuts; Pull Requests is a
// tab under Workspaces, so both its browser and review highlight Workspaces.
func (s *appState) currentNavigationDestination() string {
	if s.showSettings {
		switch s.currentSettingsSection() {
		case settingsSectionPorts:
			return destinationPorts
		case settingsSectionRepositories:
			return destinationRepositories
		default:
			return destinationSettings
		}
	}
	if s.showWorkspaces || s.showPullRequests {
		return destinationWorkspaces
	}
	return s.currentDestination()
}

const (
	sidebarDestinationCompactHeight float32 = 26
	sidebarDestinationCompactGap    float32 = 4
)

func sidebarDestinationsPane(state *appState) gui.View {
	items := make([]gui.View, 0, 2)
	if destination, ok := findNavigationDestination(destinationWorkspaces); ok {
		items = append(items, sidebarDestinationButton(state, destination, false))
	}
	var compact []gui.View
	for _, id := range []string{destinationPorts, destinationRepositories, destinationSettings} {
		destination, ok := findNavigationDestination(id)
		if !ok {
			continue
		}
		compact = append(compact, sidebarDestinationButton(state, destination, true))
	}
	if len(compact) > 0 {
		items = append(items, gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding,
			Spacing: gui.SpacingPx(sidebarDestinationCompactGap), SizeBorder: gui.NoBorder,
			Content: compact,
		}))
	}
	return secondSidebarPane(secondSidebarPaneConfig{
		ID: "ticket-sidebar-destinations", FixedWidth: true, Fill: torOSPage, FitHeight: true,
		Padding: 0, Spacing: 0,
		Content: []gui.View{gui.Column(gui.ContainerCfg{
			Sizing:  gui.FillFit,
			Padding: gui.NewPadding(secondSidebarPadding, secondSidebarPadding, secondSidebarPadding, secondSidebarPadding),
			Spacing: gui.SpacingPx(sidebarDestinationCompactGap), SizeBorder: gui.NoBorder,
			Content: items,
		})},
	})
}

func sidebarDestinationButton(state *appState, destination navigationDestination, compact bool) gui.View {
	selected := state.currentNavigationDestination() == destination.ID
	ink := torOSSidebarInk
	label := destination.Label
	if compact {
		label = destination.CompactLabel
	}
	cfg := gui.ButtonCfg{
		ID: "nav-" + destination.ID, A11YCfg: gui.A11YCfg{A11YLabel: destination.Label},
		Sizing: gui.FillFit, Height: sidebarDestinationCompactHeight, Radius: gui.RadiusPx(2),
		SizeBorder: gui.BorderThin,
		HAlign:     gui.Some(gui.HAlignStart),
		VAlign:     gui.Some(gui.VAlignMiddle),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).selectDestination(destination.ID, ctx.Window)
			ctx.Consume()
		},
	}
	if compact {
		cfg.Sizing = gui.FixedFixed
		if label == "" {
			// The Settings destination is icon-only, so it sizes to a
			// square matching the compact row height instead of taking an
			// equal share of the labeled Ports/Repos columns.
			cfg.Width = sidebarDestinationCompactHeight
			cfg.HAlign = gui.Some(gui.HAlignCenter)
		} else {
			// The labeled Ports/Repos buttons share the row width left over
			// after the icon-only Settings square and gaps.
			width := (sidebarCreateTriggerWidth - sidebarDestinationCompactHeight - 2*sidebarDestinationCompactGap) / 2
			cfg.Width = width
		}
	}
	if selected {
		cfg.A11YState = gui.AccessStateSelected
		cfg.SizeBorder = gui.BorderPx(torOSDividerWidth)
		// Keep the default button palette and mark selection with the shared
		// uniformly 2px dark outer border plus bold ink.
		cfg.Colors.Border = torOSSelectionBorder
		cfg.Colors.BorderFocus = torOSSelectionBorder
		ink = torOSText
	}
	if label != "" {
		labelStyle := gui.CurrentTheme().TextStyleBodySmall
		labelStyle.Color = ink
		if selected {
			labelStyle = labelStyle.Bold()
		}
		cfg.Content = []gui.View{gui.Text(gui.TextCfg{Text: label, TextStyle: labelStyle, Sizing: gui.FitFit})}
	}
	padX := float32(8)
	iconSize := float32(14)
	if compact {
		padX = 4
		iconSize = 13
	}
	if selected {
		padX--
	}
	iconColor := destination.Accent.Fill
	if destination.ID == destinationSettings {
		iconColor = torOSSidebarInk
	}
	if selected {
		iconColor = destination.Accent.Pressed
		if destination.ID == destinationSettings {
			iconColor = torOSSidebarInk
		}
	}
	cfg.Icon = appIconCfg(destination.Icon, iconSize, iconColor)
	cfg.Padding = gui.NewPadding(2, padX, 2, padX)
	return appButton(cfg)
}

// wrappedWithTooltip gives a compact control a hover description without
// changing its accessible label or click target.
func wrappedWithTooltip(w *gui.Window, id, text string, content gui.View) gui.View {
	return appTooltip(w, gui.WithTooltipCfg{ID: id, Text: text, Content: []gui.View{content}})
}
