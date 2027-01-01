package ui

import (
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	navigationRailCollapsedWidth float32 = 76
	navigationRailExpandedWidth  float32 = 196
)

func (s *appState) currentDestination() string {
	switch {
	case s.showSettings:
		return destinationSettings
	case s.showPullRequests:
		return destinationPullRequests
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
	if section, ok := settingsSectionForDestination(id); ok {
		s.selectSettingsSection(window, section)
		return
	}
	previous := s.currentDestination()
	if id != destinationPullRequests {
		s.closePullRequestToolTerminal()
	}
	s.showPullRequests = id == destinationPullRequests
	s.showSettings = false
	s.settingsSection = ""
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
	if id == destinationPullRequests && previous != destinationPullRequests {
		s.openPullRequests(window)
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

// currentNavigationDestination reports which rail control represents the
// current page. Unified Settings sections keep their original destination ids
// for the Ports and Repositories shortcuts; Models is represented by the gear
// action on the Settings group heading rather than a separate rail row.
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
	return s.currentDestination()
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
		toggleIcon, toggleLabel = "chevronLeft", "Collapse navigation menu"
		toggleState = gui.AccessStateExpanded
	}
	// The rail header is a seamless title strip that is itself a flat
	// disclosure control: clicking anywhere on the heading expands or
	// collapses the rail, with a chevron indicating the direction. The heading
	// stays on the rail's fixed icon column in both states.
	titleText := "PM"
	if expanded {
		titleText = "Project Manager"
	}
	titleStyle := gui.CurrentTheme().TextStyleBody.Bold()
	titleStyle.Size = 12
	titleStyle.Color = torOSMenuInk
	titleContent := []gui.View{
		appIcon(toggleIcon, 14, torOSRailInk),
		gui.Text(gui.TextCfg{ID: "navigation-title", Text: titleText, TextStyle: titleStyle, Sizing: gui.FitFit}),
	}
	if expanded {
		titleContent = append(titleContent, torOSWindowTitleBarRibbing())
	}
	topRow := gui.Themed(appNavigationTheme, func(*gui.Window) gui.View {
		return gui.Column(gui.ContainerCfg{
			ID: "navigation-title-bar", Sizing: gui.FillFit, Padding: gui.NoPadding,
			Color: torOSTitleBarFill, SizeBorder: gui.NoBorder, ColorBorder: gui.ColorTransparent,
			Radius: gui.NoRadius,
			Content: []gui.View{gui.Row(gui.ContainerCfg{
				ID: "navigation-rail-top", Sizing: gui.FillFit, Padding: gui.NoPadding,
				SizeBorder: gui.NoBorder, ColorBorder: gui.ColorTransparent,
				Color: torOSTitleBarFill, Radius: gui.NoRadius,
				Content: []gui.View{appFlatButton(gui.ButtonCfg{
					ID: "navigation-toggle", A11YCfg: gui.A11YCfg{A11YLabel: toggleLabel},
					A11YState: toggleState, Sizing: gui.FillFit,
					HAlign: gui.Some(gui.HAlignStart), VAlign: gui.Some(gui.VAlignMiddle),
					// Keep the heading chevron on the shared rail icon column
					// alongside destination and Create icons in both states.
					Padding: gui.NewPadding(4, 9, 4, 16),
					Colors: gui.ColorSet{
						Base: gui.ColorTransparent, Hover: torOSRailHover, Click: torOSRailPressed,
						Focus: gui.ColorTransparent, Border: gui.ColorTransparent, BorderFocus: gui.ColorTransparent,
					},
					Radius: gui.NoRadius,
					Content: []gui.View{gui.Row(gui.ContainerCfg{
						Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4),
						VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder, Color: gui.ColorTransparent,
						Content: titleContent,
					})},
					OnClick: func(ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).toggleNavigationExpanded(ctx.Window)
						ctx.Consume()
					},
				})},
			})},
		})
	})
	itemsColumn := gui.Themed(appNavigationTheme, func(w *gui.Window) gui.View {
		items := make([]gui.View, 0, len(appNavigationDestinations)+1)
		currentGroup := ""
		for _, destination := range appNavigationDestinations {
			if destination.Group != "" && destination.Group != currentGroup {
				action, hasAction := navigationGroupAction(destination.Group)
				items = append(items, appNavigationGroupHeading(w, state, destination.Group, expanded, action, hasAction))
				currentGroup = destination.Group
			}
			if destination.GroupAction {
				continue
			}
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
	// The rail body uses the light-grey main-navigation treatment while the
	// title bar keeps the TorOS window chrome and selected items use the
	// neutral light-surface selection fill. A single 3px opaque black shadow
	// on the right edge separates the rail from every page surface.
	return gui.SidePanel(gui.SidePanelCfg{
		ID: "app-navigation-rail", Open: true, Width: state.navigationRailWidth(),
		Sizing: gui.FixedFill, Padding: gui.NoPadding, Color: torOSNavPanel,
		Shadow:  torOSNavRailShadow,
		Side:    gui.PanelSideStart,
		A11YCfg: gui.A11YCfg{A11YLabel: "Application navigation"},
		Content: []gui.View{content},
	})
}

func navigationGroupAction(group string) (navigationDestination, bool) {
	for _, destination := range appNavigationDestinations {
		if destination.Group == group && destination.GroupAction {
			return destination, true
		}
	}
	return navigationDestination{}, false
}

func appNavigationGroupHeading(w *gui.Window, state *appState, group string, expanded bool, action navigationDestination, hasAction bool) gui.View {
	id := "navigation-group-" + strings.ToLower(strings.TrimSpace(group))
	if !expanded {
		return gui.Row(gui.ContainerCfg{
			ID: id + "-divider", Sizing: gui.FillFit, Padding: gui.NewPadding(6, 4, 6, 4),
			VAlign: gui.VAlignMiddle,
			Content: []gui.View{gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFixed, Height: 2, Color: torOSDivider,
				Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
			})},
		})
	}
	var actionView gui.View
	if hasAction {
		var a11yState gui.AccessState
		if state.currentNavigationDestination() == action.ID {
			a11yState = gui.AccessStateSelected
		}
		actionView = appIconButton(appIconButtonConfig{
			ID: "nav-" + action.ID, Icon: action.Icon, A11YLabel: action.Label,
			A11YState: a11yState, Variant: gui.ButtonGhost,
			Size: 26, IconSize: 18, IconColor: torOSRailInk,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).selectDestination(action.ID, ctx.Window)
				ctx.Consume()
			},
		})
	}
	style := gui.CurrentTheme().TextStyleBodySmall.Bold()
	style.Size = 11
	style.Color = torOSMuted
	style.LetterSpacing = 0.3
	label := gui.Text(gui.TextCfg{
		ID: id + "-label", Text: group, TextStyle: style,
		Sizing: gui.FitFit, Focusable: true, FocusSkip: true,
	})
	content := []gui.View{label}
	if actionView != nil {
		content = []gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFill, Padding: gui.NoPadding, VAlign: gui.VAlignMiddle,
				Content: []gui.View{label},
			}),
			actionView,
		}
	}
	return gui.Row(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFit, Padding: gui.NewPadding(2, 8, 2, 10),
		Spacing: gui.SpacingPx(4), VAlign: gui.VAlignMiddle,
		A11YRole: gui.AccessRoleHeading, A11YCfg: gui.A11YCfg{A11YLabel: group},
		Content: content,
	})
}

func appNavigationItem(w *gui.Window, state *appState, destination navigationDestination, expanded bool) gui.View {
	selected := state.currentNavigationDestination() == destination.ID
	ink := torOSRailInk
	cfg := gui.ButtonCfg{
		ID: "nav-" + destination.ID, A11YCfg: gui.A11YCfg{A11YLabel: destination.Label},
		Variant: gui.ButtonGhost, Sizing: gui.FillFit, Radius: gui.RadiusPx(2),
		SizeBorder: gui.BorderThin,
		HAlign:     gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).selectDestination(destination.ID, ctx.Window)
			ctx.Consume()
		},
		Colors: gui.ColorSet{
			Base: gui.ColorTransparent, Hover: torOSRailHover, Click: torOSRailPressed, Focus: gui.ColorTransparent,
			Border: gui.ColorTransparent, BorderFocus: gui.ColorTransparent,
		},
	}
	labelText := destination.Short
	if expanded {
		labelText = destination.Label
	}
	if selected {
		// Keep the active item a flat ghost button with the neutral
		// light-surface selection fill and the uniform 2px neutral
		// selected-state outer border; the absence of an elevation shadow lets
		// go-gui draw the outside focus glow on keyboard focus without an
		// inset border.
		cfg.A11YState = gui.AccessStateSelected
		cfg.SizeBorder = gui.BorderPx(torOSDividerWidth)
		cfg.Colors = gui.ColorSet{
			Base: torOSSelectionFill, Hover: torOSSelectionHover, Click: torOSSelectionPressed, Focus: torOSSelectionFill,
			Border: torOSSelectionBorder, BorderFocus: torOSSelectionBorder,
		}
		ink = torOSText
	}
	labelStyle := gui.CurrentTheme().TextStyleBody
	labelStyle.Color = ink
	if selected {
		labelStyle = labelStyle.Bold()
	}
	cfg.Content = []gui.View{gui.Text(gui.TextCfg{Text: labelText, TextStyle: labelStyle, Sizing: gui.FitFit})}
	// Compensate for the selected item's 2px border versus the resting 1px
	// border so selected and resting items keep content on the same column.
	padX := float32(10)
	if !expanded {
		padX = 8
	}
	if selected {
		padX--
	}
	if expanded {
		// The 10px start padding places the icon on the rail's fixed icon
		// column alongside the top toggle and bottom Create trigger. The
		// destination accent colors the icon while the label stays dark ink.
		iconColor := destination.Accent.Fill
		if selected {
			iconColor = destination.Accent.Pressed
		}
		cfg.Icon = appIconCfg(destination.Icon, 16, iconColor)
	}
	cfg.Padding = gui.NewPadding(4, padX, 4, padX)
	return appFlatButton(cfg)
}

// torOSWindowTitleBarRibbing draws the vertical grey tick field that fills
// the remaining space of the TorOS window title bar. The parent clips the
// fixed tick run to the available width.
func torOSWindowTitleBarRibbing() gui.View {
	// Keep the tick field narrow enough that the expanded title row fits the
	// rail's inner width; FillFixed then stretches it across the remaining
	// space on wider rails.
	const ribCount = 14
	ribs := make([]gui.View, 0, ribCount)
	for range ribCount {
		ribs = append(ribs, gui.Row(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: 1, Height: 10, Padding: gui.NoPadding,
			SizeBorder: gui.NoBorder, Color: torOSRibLine,
		}))
	}
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFixed, Height: 12, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(2), VAlign: gui.VAlignMiddle, Clip: true,
		SizeBorder: gui.NoBorder, Content: ribs,
	})
}

// wrappedWithTooltip gives a compact control a hover description without
// changing its accessible label or click target.
func wrappedWithTooltip(w *gui.Window, id, text string, content gui.View) gui.View {
	return appTooltip(w, gui.WithTooltipCfg{ID: id, Text: text, Content: []gui.View{content}})
}
