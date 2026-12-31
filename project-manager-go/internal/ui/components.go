package ui

import "github.com/go-gui-org/go-gui/gui"

// appListDivider is the shared full-width rule between adjacent list items.
// It spans the full width of its parent, touches both sides with no inset, and
// uses the active surface's subtle 2px separator token: torOSRowLine on light
// surfaces and the lighter sidebar row rule inside sidebars. Every list
// that renders stacked items should route its inter-item rules through this
// helper (or appJoinListDividers) rather than styling separate separators.
func appListDivider(id string) gui.View {
	return gui.Separator(gui.SeparatorCfg{
		ID: id, Color: appRowDividerColor(), Size: torOSDividerWidth, Inset: gui.NoPadding,
	})
}

// appJoinListDividers inserts a full-width shared divider between adjacent
// list items. It leaves single-item and empty lists untouched.
func appJoinListDividers(items []gui.View) []gui.View {
	if len(items) < 2 {
		return items
	}
	out := make([]gui.View, 0, 2*len(items)-1)
	for index, item := range items {
		if index > 0 {
			out = append(out, appListDivider(""))
		}
		out = append(out, item)
	}
	return out
}

// appListRowButtonConfig applies the shared flat-row geometry defaults.
func appListRowButtonConfig(cfg gui.ButtonCfg) gui.ButtonCfg {
	if !cfg.Sizing.IsSet() {
		cfg.Sizing = gui.FillFit
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gui.NoBorder
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(appButtonCornerRadius)
	}
	if !cfg.HAlign.IsSet() {
		cfg.HAlign = gui.Some(gui.HAlignStart)
	}
	return cfg
}

// appListRowButton is the shared flat selectable-row control used inside
// lists, sidebars, trees, and menus. It forces the flat treatment so row
// controls never accidentally borrow the raised action-button shell. Selected
// rows on light surfaces route through appSelectedButton for the shared 2px
// dark outer border and no inset focus outline; selected rows inside dark
// sidebars stay fill-only with no border.
func appListRowButton(cfg gui.ButtonCfg) gui.View {
	cfg = appListRowButtonConfig(cfg)
	if cfg.A11YState&gui.AccessStateSelected != 0 {
		if appIsSidebarTheme() {
			return appSelectedFillButton(cfg)
		}
		return appSelectedButton(cfg)
	}
	return appFlatButton(cfg)
}

// appListRowButtonHighlight is appListRowButton for selected rows that use the
// active surface's selection fill only, with no selection border or focus ring,
// on both light surfaces and sidebars.
func appListRowButtonHighlight(cfg gui.ButtonCfg) gui.View {
	cfg = appListRowButtonConfig(cfg)
	if cfg.A11YState&gui.AccessStateSelected != 0 {
		return appSelectedFillButton(cfg)
	}
	return appFlatButton(cfg)
}

// appModalCancelButton is the shared modal footer cancel action. Modal
// cancels use the raised ghost action shell (same perimeter/outset as default,
// transparent face) so they stay visually secondary to the confirming action.
func appModalCancelButton(cfg gui.ButtonCfg) gui.View {
	if !cfg.Padding.IsSet() {
		cfg.Padding = appActionPadding
	}
	cfg.Variant = gui.ButtonGhost
	return appGhostButton(cfg)
}

// appTooltip is the shared hover-tooltip wrapper. It scopes gui.WithTooltip to
// the TorOS yellow menu theme so every tooltip card uses the pale-yellow
// `torOSMenuPanel` background, dark ink, and menu shadow instead of the neutral
// input/panel surface. Call sites must route through this helper rather than
// calling gui.WithTooltip directly.
func appTooltip(_ *gui.Window, cfg gui.WithTooltipCfg) gui.View {
	return gui.Themed(appMenuTheme, func(win *gui.Window) gui.View {
		return gui.WithTooltip(win, cfg)
	})
}

// appModalCloseButton is the shared modal header close action: a compact
// inline white icon button matching the default action face.
func appModalCloseButton(cfg appIconButtonConfig) gui.View {
	cfg.Variant = gui.ButtonSecondary
	cfg.Icon = "close"
	if cfg.Size <= 0 {
		cfg.Size = 24
	}
	if cfg.IconSize <= 0 {
		cfg.IconSize = 14
	}
	return appIconButton(cfg)
}
