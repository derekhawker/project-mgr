package main

import "github.com/go-gui-org/go-gui/gui"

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
	ID    string
	Short string
	Label string
	Icon  string
}

var appNavigationDestinations = []navigationDestination{
	{ID: destinationTickets, Short: "Tix", Label: "Tickets", Icon: "ticket"},
	{ID: destinationQuickRequests, Short: "QRs", Label: "Quick requests", Icon: "list"},
	{ID: destinationWorkspaces, Short: "Wksp", Label: "Workspaces", Icon: "folder"},
	{ID: destinationPullRequests, Short: "PRs", Label: "Pull requests", Icon: "branch"},
	{ID: destinationPorts, Short: "Ports", Label: "Ports", Icon: "ports"},
	{ID: destinationRepositories, Short: "Repo", Label: "Repositories", Icon: "folderOpen"},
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
	s.showRepositories = id == destinationRepositories
	s.showPullRequests = id == destinationPullRequests
	s.showPorts = id == destinationPorts
	s.showWorkspaces = id == destinationWorkspaces
	s.showQuickRequests = id == destinationQuickRequests
	s.quickRequests.deleteMode = false
	s.quickRequests.selectedDelete = nil
	s.leaveQuickRequestPage(window)
	if id != destinationTickets {
		s.leaveChangeReview(window)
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
	theme := gui.CurrentTheme()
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
	var items []gui.View
	for _, destination := range appNavigationDestinations {
		items = append(items, appNavigationItem(w, state, destination, expanded))
	}
	itemsColumn := gui.Column(gui.ContainerCfg{
		ID: "navigation-rail-items", Sizing: gui.FillFit,
		Padding: gui.NewPadding(0, 4, 0, 4), Spacing: gui.SpacingPx(2), Content: items,
	})
	bottomRow := gui.Row(gui.ContainerCfg{
		ID: "navigation-rail-bottom", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 6, 8),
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
		Sizing: gui.FixedFill, Padding: gui.NoPadding, Color: theme.ColorPanel,
		Side:    gui.PanelSideStart,
		A11YCfg: gui.A11YCfg{A11YLabel: "Application navigation"},
		Content: []gui.View{content},
	})
}

func appNavigationItem(w *gui.Window, state *appState, destination navigationDestination, expanded bool) gui.View {
	selected := state.currentDestination() == destination.ID
	variant := gui.ButtonGhost
	if selected {
		variant = gui.ButtonPrimary
	}
	cfg := gui.ButtonCfg{
		ID: "nav-" + destination.ID, A11YCfg: gui.A11YCfg{A11YLabel: destination.Label},
		Variant: variant, Sizing: gui.FillFit, Radius: gui.RadiusPx(4),
		HAlign: gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).selectDestination(destination.ID, ctx.Window)
			ctx.Consume()
		},
	}
	if expanded {
		// The 10px start padding places the icon on the rail's fixed icon
		// column alongside the top toggle and bottom Create trigger.
		cfg.Icon = appIconCfg(destination.Icon, 16, appButtonIconColor(variant))
		cfg.Label = destination.Label
		cfg.Padding = gui.NewPadding(4, 10, 4, 10)
	} else {
		cfg.Label = destination.Short
		cfg.Padding = gui.NewPadding(4, 8, 4, 8)
	}
	if selected {
		cfg.A11YState = gui.AccessStateSelected
	}
	item := gui.Button(cfg)
	if !expanded {
		return wrappedWithTooltip(w, "nav-"+destination.ID+"-tooltip", destination.Label, item)
	}
	return item
}

// wrappedWithTooltip gives a compact control a hover description without
// changing its accessible label or click target.
func wrappedWithTooltip(w *gui.Window, id, text string, content gui.View) gui.View {
	return gui.WithTooltip(w, gui.WithTooltipCfg{ID: id, Text: text, Content: []gui.View{content}})
}
