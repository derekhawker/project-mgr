package ui

import (
	"github.com/go-gui-org/go-gui/gui"
)

const (
	destinationTickets       = "tickets"
	destinationQuickRequests = "quickRequests"
	destinationWorkspaces    = "workspaces"
	destinationPullRequests  = "pullRequests"
	destinationPorts         = "ports"
	destinationRepositories  = "repositories"

	navigationRailCollapsedWidth float32 = 76
	navigationRailExpandedWidth  float32 = 196
)

type navigationDestination struct {
	ID     string
	Accent appAccent
	Short  string
	Label  string
	Icon   string
}

// appNavigationDestinations is the single source of truth for destination
// labels, shortcuts, icons, and C64 accents. Page headings and the active
// navigation item both derive their accent from the destination id, never
// from user-written titles.
var appNavigationDestinations = []navigationDestination{
	{ID: destinationTickets, Accent: appAccentBlue, Short: "Tix", Label: "Tickets", Icon: "ticket"},
	{ID: destinationQuickRequests, Accent: appAccentOchre, Short: "QRs", Label: "Quick requests", Icon: "list"},
	{ID: destinationWorkspaces, Accent: appAccentGreen, Short: "Wksp", Label: "Workspaces", Icon: "folder"},
	{ID: destinationPullRequests, Accent: appAccentLavender, Short: "PRs", Label: "Pull requests", Icon: "branch"},
	{ID: destinationPorts, Accent: appAccentCyan, Short: "Ports", Label: "Ports", Icon: "ports"},
	{ID: destinationRepositories, Accent: appAccentPurple, Short: "Repo", Label: "Repositories", Icon: "folderOpen"},
}

func findNavigationDestination(id string) (navigationDestination, bool) {
	for _, destination := range appNavigationDestinations {
		if destination.ID == id {
			return destination, true
		}
	}
	return navigationDestination{}, false
}

func appAccentForDestination(id string) appAccent {
	if destination, ok := findNavigationDestination(id); ok {
		return destination.Accent
	}
	return appAccentBlue
}

func (s *appState) currentDestination() string {
	switch {
	case s.showRepositories:
		return destinationRepositories
	case s.showPullRequests:
		return destinationPullRequests
	case s.showPorts:
		return destinationPorts
	case s.showWorkspaces:
		return destinationWorkspaces
	case s.showQuickRequests:
		return destinationQuickRequests
	default:
		return destinationTickets
	}
}

func (s *appState) selectDestination(id string, window *gui.Window) {
	if id == "" {
		id = destinationTickets
	}
	previous := s.currentDestination()
	if id != destinationPullRequests {
		s.closePullRequestToolTerminal()
	}
	s.showRepositories = id == destinationRepositories
	s.showPullRequests = id == destinationPullRequests
	s.showPorts = id == destinationPorts
	s.showWorkspaces = id == destinationWorkspaces
	s.showQuickRequests = id == destinationQuickRequests
	s.showTicketsDestination = id == destinationTickets
	s.quickRequests.deleteMode = false
	s.quickRequests.selectedDelete = nil
	s.leaveQuickRequestPage(window)
	s.leaveChangeReview(window)
	if id == destinationTickets {
		// Leaving a work or review view keeps the active work session and
		// terminal attached; the Tickets destination shows recent tickets.
		s.showWorkPage = false
		s.loadRecentTickets(window)
	}
	if id == destinationRepositories && !s.repositoryState.loaded && !s.repositoryState.loading {
		s.loadRepositories(window)
	}
	if id == destinationPullRequests && previous != destinationPullRequests {
		s.openPullRequests(window)
	}
	if id == destinationPorts && previous != destinationPorts {
		s.openPorts(window)
	}
	if id == destinationWorkspaces {
		s.loadWorkspaceCounts(window)
		s.loadRecentTickets(window)
	}
	if id == destinationQuickRequests {
		s.loadQuickRequests(window)
	}
	if id == destinationTickets {
		s.focusActiveWorkspaceTerminal(window)
	}
}

func (s *appState) navigationRailWidth() float32 {
	if s != nil && s.navigationExpanded {
		return navigationRailExpandedWidth
	}
	return navigationRailCollapsedWidth
}

func navigationRailWidthForWindow(window *gui.Window) float32 {
	if window == nil {
		return navigationRailCollapsedWidth
	}
	return gui.State[appState](window).navigationRailWidth()
}

func (s *appState) toggleNavigationExpanded(window *gui.Window) {
	s.navigationExpanded = !s.navigationExpanded
	s.navigationExpandedChanged = true
	s.enqueuePreferenceSave(preferenceSaveRequest{kind: "navExpanded", expanded: s.navigationExpanded})
	if window != nil {
		window.InvalidateLayout()
	}
}

func appNavigationRail(w *gui.Window, state *appState) gui.View {
	expanded := state.navigationExpanded
	toggleIcon, toggleLabel := "chevronRight", "Expand navigation menu"
	var toggleState gui.AccessState
	if expanded {
		toggleIcon, toggleLabel = "chevron", "Collapse navigation menu"
		toggleState = gui.AccessStateExpanded
	}
	// Keep the toggle on the same left inset in both states so its icon
	// stays on the rail's fixed icon column as the rail widens.
	topRow := gui.Row(gui.ContainerCfg{
		ID: "navigation-rail-top", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 4, 8),
		VAlign: gui.VAlignMiddle, Content: []gui.View{
			appIconButton(appIconButtonConfig{
				ID: "navigation-toggle", Icon: toggleIcon, A11YLabel: toggleLabel,
				Variant: gui.ButtonGhost, Size: 28, IconSize: 14, A11YState: toggleState,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).toggleNavigationExpanded(ctx.Window)
					ctx.Consume()
				},
			}),
		},
	})
	itemsColumn := gui.Themed(appNavigationTheme, func(w *gui.Window) gui.View {
		items := make([]gui.View, 0, len(appNavigationDestinations))
		for _, destination := range appNavigationDestinations {
			items = append(items, appNavigationItem(w, state, destination, expanded))
		}
		return gui.Column(gui.ContainerCfg{
			ID: "navigation-rail-items", Sizing: gui.FillFit,
			Padding: gui.NewPadding(0, 4, 0, 4), Spacing: gui.SpacingPx(2), Content: items,
		})
	})
	bottomRow := gui.Row(gui.ContainerCfg{
		ID: "navigation-rail-bottom", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 4, 6, 4),
		Spacing: gui.SpacingPx(4), VAlign: gui.VAlignMiddle,
		Content: []gui.View{state.createMenuView(w, state)},
	})
	content := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Content: []gui.View{
			topRow,
			itemsColumn,
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}),
			bottomRow,
		},
	})
	return gui.SidePanel(gui.SidePanelCfg{
		ID: "app-navigation-rail", Open: true, Width: state.navigationRailWidth(),
		Sizing: gui.FixedFill, Padding: gui.NoPadding, Color: c64GrayBridgeChrome,
		Side:    gui.PanelSideStart,
		A11YCfg: gui.A11YCfg{A11YLabel: "Application navigation"},
		Content: []gui.View{content},
	})
}

func appNavigationItem(w *gui.Window, state *appState, destination navigationDestination, expanded bool) gui.View {
	selected := state.currentDestination() == destination.ID
	accent := destination.Accent
	ink := c64GrayBridgeText
	cfg := gui.ButtonCfg{
		ID: "nav-" + destination.ID, A11YCfg: gui.A11YCfg{A11YLabel: destination.Label},
		Variant: gui.ButtonGhost, Sizing: gui.FillFit, Radius: gui.RadiusPx(2),
		SizeBorder: gui.BorderThin,
		HAlign:     gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).selectDestination(destination.ID, ctx.Window)
			ctx.Consume()
		},
	}
	labelText := destination.Short
	if expanded {
		labelText = destination.Label
	}
	if selected {
		// Keep the active item a flat ghost button: the destination accent
		// paint comes from Colors, and the absence of an elevation shadow
		// lets go-gui draw the outside focus glow on keyboard focus.
		cfg.A11YState = gui.AccessStateSelected
		cfg.Colors = gui.ColorSet{
			Base: accent.Fill, Hover: accent.Hover, Click: accent.Pressed, Focus: accent.Fill,
			Border: gui.ColorTransparent, BorderFocus: gui.ColorTransparent,
		}
		ink = accent.Ink
	}
	labelStyle := gui.CurrentTheme().TextStyleBody
	labelStyle.Color = ink
	if selected {
		labelStyle = labelStyle.Bold()
	}
	cfg.Content = []gui.View{gui.Text(gui.TextCfg{Text: labelText, TextStyle: labelStyle, Sizing: gui.FitFit})}
	if expanded {
		// The 10px start padding places the icon on the rail's fixed icon
		// column alongside the top toggle and bottom Create trigger.
		cfg.Icon = appIconCfg(destination.Icon, 16, ink)
		cfg.Padding = gui.NewPadding(4, 10, 4, 10)
	} else {
		cfg.Padding = gui.NewPadding(4, 8, 4, 8)
	}
	return appButton(cfg)
}

// wrappedWithTooltip gives a compact control a hover description without
// changing its accessible label or click target.
func wrappedWithTooltip(w *gui.Window, id, text string, content gui.View) gui.View {
	return gui.WithTooltip(w, gui.WithTooltipCfg{ID: id, Text: text, Content: []gui.View{content}})
}
