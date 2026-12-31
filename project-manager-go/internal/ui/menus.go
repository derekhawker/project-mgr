package ui

import "github.com/go-gui-org/go-gui/gui"

// appMenuPopoverColors returns the TorOS pale-yellow menu pane fill with the
// 1px blue hardware outline used by app Popover menus.
func appMenuPopoverColors() gui.ColorSet {
	return gui.ColorSet{Base: torOSMenuPanel, Border: torOSMenuBorder}
}

// appMenuSeparator is the 1px golden rule between adjacent TorOS menu items.
func appMenuSeparator() gui.View {
	return gui.Separator(gui.SeparatorCfg{
		Color: torOSMenuSeparator, Size: 1, Inset: gui.NoPadding,
	})
}

// appMenuSeparatedItems inserts the 1px golden TorOS item rule between
// adjacent native menu entries while preserving any separators the caller
// already placed.
func appMenuSeparatedItems(items []gui.MenuItemCfg) []gui.MenuItemCfg {
	if len(items) < 2 {
		return items
	}
	out := make([]gui.MenuItemCfg, 0, 2*len(items)-1)
	for index, item := range items {
		if index > 0 && !items[index-1].Separator && !item.Separator {
			out = append(out, gui.MenuSeparator())
		}
		out = append(out, item)
	}
	return out
}

// appPopover wraps a go-gui Popover so the floating pane gets the TorOS yellow
// surface, 1px blue outline, hard 2px black right/bottom border, and golden
// keyboard focus/selection palette while the trigger keeps its own control
// treatment. The go-gui Popover remains the focus/placement/A11Y host, but its
// panel is transparent and borderless; appPopover paints an inner pane that
// fades and scales in on open.
func appPopover(w *gui.Window, cfg gui.PopoverCfg) gui.View {
	if !cfg.Colors.Base.IsSet() && !cfg.Color.IsSet() {
		cfg.Colors.Base = torOSMenuPanel
	}
	if !cfg.Colors.Border.IsSet() {
		cfg.Colors.Border = torOSMenuBorder
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gui.BorderThin
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(appButtonCornerRadius)
	}
	if !cfg.Padding.IsSet() {
		cfg.Padding = gui.PaddingSmall
	}
	panelFill := cfg.Colors.Base
	if cfg.Color.IsSet() {
		panelFill = cfg.Color
	}
	panelBorder := cfg.Colors.Border
	panelPadding := cfg.Padding
	panelSizeBorder := cfg.SizeBorder
	panelRadius := cfg.Radius
	content := cfg.Content
	popoverID := cfg.ID
	return gui.Themed(appPopoverHostTheme, func(win *gui.Window) gui.View {
		if win == nil {
			return nil
		}
		popoverKey := appMotionKey(win, popoverID)
		motion := appMotionFor(win, appPopoverMotionNamespace, popoverKey)
		open := popoverID != "" && appPopoverIsOpen(win, popoverID)
		animID := appMotionAnimID("app-popover-", popoverKey)
		if open && !motion.open {
			motion.open = true
			motion.initialized = true
			motion.value = 0
			appStartMotionTween(win, animID, motion, 0, 1, appPopoverOpenDuration)
		} else if !open && motion.open {
			motion.open = false
			motion.value = 0
			win.AnimationRemove(animID)
		}
		hostCfg := cfg
		hostCfg.Color = gui.Color{}
		hostCfg.Colors = gui.ColorSet{Base: gui.ColorTransparent, Border: gui.ColorTransparent}
		hostCfg.SizeBorder = gui.NoBorder
		hostCfg.Radius = gui.NoRadius
		hostCfg.Padding = gui.NoPadding
		hostCfg.Content = []gui.View{gui.Column(gui.ContainerCfg{
			Sizing: gui.FitFit, Padding: panelPadding,
			Color: panelFill, ColorBorder: panelBorder,
			SizeBorder: panelSizeBorder, Radius: panelRadius,
			Shadow:      torOSMenuShadow,
			Transform:   gui.Scale(appMotionScale(motion.value, appPopoverOpenScale)),
			TransformFn: func() gui.Transform { return gui.Scale(appMotionScale(motion.value, appPopoverOpenScale)) },
			AmendLayout: func(ctx gui.EventCtx) { appApplySubtreeOpacity(ctx.Layout, motion.value) },
			Content:     content,
		})}
		return gui.Popover(win, hostCfg)
	})
}

// appPopoverMenuTriggerConfig describes the shared menu-button trigger used
// by Tools, global Create, and Workspace Create popovers. Every trigger uses
// the same inline button face, label, optional leading icon, and trailing
// chevron; only placement direction, width/icon, and open behavior vary.
type appPopoverMenuTriggerConfig struct {
	ID               string
	Label            string
	A11YLabel        string
	LeadingIcon      string
	LeadingIconColor gui.Color
	ChevronUp        bool
	HideLabel        bool
	HideChevron      bool
	IconSize         float32
	ExpandChevron    bool
	Disabled         bool
	Sizing           gui.Sizing
	Variant          gui.ButtonVariant
	Width            float32
	Height           float32
	Padding          gui.Padding
	HAlign           gui.Opt[gui.HorizontalAlign]
	VAlign           gui.Opt[gui.VerticalAlign]
	ClosedColors     gui.ColorSet
	OnOpen           func(gui.EventCtx)
}

func appPopoverMenuTriggerColors(open bool, variant gui.ButtonVariant, closed gui.ColorSet) gui.ColorSet {
	if open {
		return appDropdownButtonColors(true)
	}
	palette := appButtonPaletteFor(variant)
	colors := gui.ColorSet{
		Base: palette.base, Hover: palette.hover, Click: palette.click,
		Focus: palette.focus, Border: palette.border, BorderFocus: torOSAccent,
	}
	if closed.Base.IsSet() {
		colors.Base = closed.Base
	}
	if closed.Hover.IsSet() {
		colors.Hover = closed.Hover
	}
	if closed.Click.IsSet() {
		colors.Click = closed.Click
	}
	if closed.Focus.IsSet() {
		colors.Focus = closed.Focus
	}
	if closed.Border.IsSet() {
		colors.Border = closed.Border
	}
	if closed.BorderFocus.IsSet() {
		colors.BorderFocus = closed.BorderFocus
	}
	return colors
}

// appPopoverIsOpen reports whether the popover identified by a leaf ID is
// open, resolving the scoped effective ID used by the rendered tree. Trigger
// views can be built before their ID scope is active, so the bare EffID lookup
// can miss an open popover.
func appPopoverIsOpen(win *gui.Window, leaf string) bool {
	if win == nil || leaf == "" {
		return false
	}
	if id := win.EffID(leaf); id != "" && gui.PopoverIsOpen(id, win) {
		return true
	}
	for _, id := range win.ResolveID(leaf) {
		if gui.PopoverIsOpen(id, win) {
			return true
		}
	}
	return false
}

// appPopoverTriggerHandlers returns paired press and release handlers for an
// app popover trigger. The press hook records whether the popover was open
// before go-gui moved focus on the press; the click hook runs on release and
// only then opens or closes the popover. Keyboard and assistive activation
// skip the press hook and act immediately.
func appPopoverTriggerHandlers(popoverID string, toggle func(gui.EventCtx), onOpen func(gui.EventCtx)) (func(gui.EventCtx), func(gui.EventCtx)) {
	activatedByPress := false
	wasOpen := false
	onPress := func(ctx gui.EventCtx) {
		activatedByPress = true
		wasOpen = appPopoverIsOpen(ctx.Window, popoverID)
	}
	onClick := func(ctx gui.EventCtx) {
		// Only a real mouse release carries the press state recorded by
		// onPress. Keyboard and assistive activation skip it, even if an
		// earlier mouse press was cancelled by releasing outside.
		if activatedByPress && ctx.Event != nil && ctx.Event.Type == gui.EventMouseUp {
			activatedByPress = false
			opened := wasOpen
			wasOpen = false
			if opened {
				// A trigger press moves focus out of the panel, so the
				// popover may already have closed during the press frame.
				if appPopoverIsOpen(ctx.Window, popoverID) {
					toggle(ctx)
				}
				ctx.Consume()
				return
			}
			if onOpen != nil {
				onOpen(ctx)
			}
			toggle(ctx)
			ctx.Consume()
			return
		}
		activatedByPress = false
		wasOpen = false
		if appPopoverIsOpen(ctx.Window, popoverID) {
			toggle(ctx)
			ctx.Consume()
			return
		}
		if onOpen != nil {
			onOpen(ctx)
		}
		toggle(ctx)
		ctx.Consume()
	}
	return onPress, onClick
}

// appPopoverMenuTrigger builds the shared chevron menu trigger. The chevron
// points down for menus opening below the button and up for menus opening
// above it, matching the Tools popover and the main-nav Create action.
func appPopoverMenuTrigger(popoverID string, cfg appPopoverMenuTriggerConfig, toggle func(gui.EventCtx)) gui.View {
	return gui.ViewFunc(func(win *gui.Window) gui.View {
		open := appPopoverIsOpen(win, popoverID)
		onPress, onClick := appPopoverTriggerHandlers(popoverID, toggle, cfg.OnOpen)
		if cfg.Disabled {
			onPress, onClick = nil, nil
		}
		variant := cfg.Variant
		if variant == 0 {
			variant = gui.ButtonSecondary
		}
		hasLabel := cfg.Label != "" && !cfg.HideLabel
		chevronColor := appButtonIconColor(variant)
		if open || hasLabel {
			chevronColor = appButtonTextColor()
		}
		content := make([]gui.View, 0, 4)
		if cfg.LeadingIcon != "" {
			color := cfg.LeadingIconColor
			if hasLabel {
				color = appButtonTextColor()
			} else if !color.IsSet() {
				color = appButtonIconColor(variant)
			}
			iconSize := cfg.IconSize
			if iconSize <= 0 {
				iconSize = appActionIconSize
			}
			content = append(content, appIcon(cfg.LeadingIcon, iconSize, color))
		}
		if hasLabel {
			content = append(content, gui.Text(gui.TextCfg{Text: cfg.Label, Sizing: gui.FitFit}))
		}
		if cfg.ExpandChevron {
			content = append(content, gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}))
		}
		if !cfg.HideChevron {
			content = append(content, appChevronIcon(win, popoverID+"-chevron", 12, chevronColor, cfg.ChevronUp, open))
		}
		buttonCfg := gui.ButtonCfg{
			ID: cfg.ID, A11YCfg: gui.A11YCfg{A11YLabel: cfg.A11YLabel},
			A11YState: appDropdownA11YState(open), Disabled: cfg.Disabled,
			Variant: variant, Sizing: cfg.Sizing, Width: cfg.Width, Height: cfg.Height,
			Padding: cfg.Padding, HAlign: cfg.HAlign, VAlign: cfg.VAlign,
			Colors: appPopoverMenuTriggerColors(open, variant, cfg.ClosedColors),
			Content: []gui.View{gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4),
				HAlign: cfg.HAlign.Get(gui.HAlignCenter), VAlign: cfg.VAlign.Get(gui.VAlignMiddle),
				SizeBorder: gui.NoBorder, Content: content,
			})},
			OnClick: onClick,
		}
		if open {
			buttonCfg.Shadow = appNoShadow
		} else if variant == gui.ButtonPrimary {
			buttonCfg.Shadow = appPrimaryButtonShadow
		}
		return appActionButtonWithPress(buttonCfg, onPress)
	})
}

// appPopoverActionRow renders one clickable menu row inside an appPopover and
// closes that popover before running the item action. Use it for popover
// menus that only carry plain actions; menus with headings or icons keep their
// existing custom rows.
func appPopoverActionRow(popoverID string, item gui.MenuItemCfg) gui.View {
	row := item
	return appMenuButton(gui.ButtonCfg{
		ID: row.ID, Label: row.Text, A11YCfg: gui.A11YCfg{A11YLabel: row.Text},
		Sizing: gui.FillFit, HAlign: gui.Some(gui.HAlignStart),
		Padding: gui.NewPadding(4, 8, 4, 8),
		OnClick: func(ctx gui.EventCtx) {
			for _, id := range ctx.Window.ResolveID(popoverID) {
				gui.PopoverDismiss(id, ctx.Window)
			}
			if row.Action != nil {
				row.Action(&row, ctx)
			}
			ctx.Consume()
		},
	})
}

// appContextMenu wraps a go-gui ContextMenu in the scoped yellow menu theme so
// its pane uses the TorOS menu fill, golden item rules, and hard right/bottom
// border. Native menu separators share the menu border color, so context
// menus use the golden rule color for both.
func appContextMenu(_ *gui.Window, cfg gui.ContextMenuCfg) gui.View {
	if !cfg.Colors.Base.IsSet() && !cfg.Color.IsSet() {
		cfg.Colors.Base = torOSMenuPanel
	}
	cfg.Colors.Border = torOSMenuSeparator
	if !cfg.ColorSelect.IsSet() {
		cfg.ColorSelect = torOSMenuHighlight
	}
	if !cfg.ColorTextOnSelect.IsSet() {
		cfg.ColorTextOnSelect = torOSMenuInk
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gui.BorderThin
	}
	return gui.Themed(appMenuTheme, func(win *gui.Window) gui.View {
		return gui.ContextMenu(win, cfg)
	})
}
