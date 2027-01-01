package widgets

import "github.com/go-gui-org/go-gui/gui"

// AppListDivider is the shared full-width rule between adjacent list items.
// It spans the full width of its parent, touches both sides with no inset, and
// uses the active surface's subtle 2px separator token: TorOSRowLine on light
// surfaces and the lighter sidebar row rule inside sidebars. Every list
// that renders stacked items should route its inter-item rules through this
// helper (or AppJoinListDividers) rather than styling separate separators.
func AppListDivider(id string) gui.View {
	return gui.Separator(gui.SeparatorCfg{
		ID: id, Color: AppRowDividerColor(), Size: TorOSDividerWidth, Inset: gui.NoPadding,
	})
}

// AppJoinListDividers inserts a full-width shared divider between adjacent
// list items. It leaves single-item and empty lists untouched.
func AppJoinListDividers(items []gui.View) []gui.View {
	if len(items) < 2 {
		return items
	}
	out := make([]gui.View, 0, 2*len(items)-1)
	for index, item := range items {
		if index > 0 {
			out = append(out, AppListDivider(""))
		}
		out = append(out, item)
	}
	return out
}

// AppListRowButtonConfig applies the shared flat-row geometry defaults.
func AppListRowButtonConfig(cfg gui.ButtonCfg) gui.ButtonCfg {
	if !cfg.Sizing.IsSet() {
		cfg.Sizing = gui.FillFit
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gui.NoBorder
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(AppButtonCornerRadius)
	}
	if !cfg.HAlign.IsSet() {
		cfg.HAlign = gui.Some(gui.HAlignStart)
	}
	return cfg
}

// AppListRowButton is the shared flat selectable-row control used inside
// lists, sidebars, trees, and menus. It forces the flat treatment so row
// controls never accidentally borrow the raised action-button shell. Selected
// rows on light surfaces route through AppSelectedButton for the shared 2px
// dark outer border and no inset focus outline; selected rows inside dark
// sidebars stay fill-only with no border.
func AppListRowButton(cfg gui.ButtonCfg) gui.View {
	cfg = AppListRowButtonConfig(cfg)
	if cfg.A11YState&gui.AccessStateSelected != 0 {
		if AppIsSidebarTheme() {
			return AppSelectedFillButton(cfg)
		}
		return AppSelectedButton(cfg)
	}
	return AppFlatButton(cfg)
}

// AppListRowButtonHighlight is AppListRowButton for selected rows that use the
// active surface's selection fill only, with no selection border or focus ring,
// on both light surfaces and sidebars.
func AppListRowButtonHighlight(cfg gui.ButtonCfg) gui.View {
	cfg = AppListRowButtonConfig(cfg)
	if cfg.A11YState&gui.AccessStateSelected != 0 {
		return AppSelectedFillButton(cfg)
	}
	return AppFlatButton(cfg)
}

// AppModalCancelButton is the shared modal footer cancel action. Modal
// cancels use the raised ghost action shell (same perimeter/outset as default,
// transparent face) so they stay visually secondary to the confirming action.
func AppModalCancelButton(cfg gui.ButtonCfg) gui.View {
	if !cfg.Padding.IsSet() {
		cfg.Padding = AppActionPadding
	}
	cfg.Variant = gui.ButtonGhost
	return AppGhostButton(cfg)
}

// AppTooltip is the shared hover-tooltip wrapper. It scopes gui.WithTooltip to
// the TorOS yellow menu theme so every tooltip card uses the pale-yellow
// `TorOSMenuPanel` background, dark ink, and menu shadow instead of the neutral
// input/panel surface. Call sites must route through this helper rather than
// calling gui.WithTooltip directly.
func AppTooltip(_ *gui.Window, cfg gui.WithTooltipCfg) gui.View {
	return gui.Themed(AppMenuTheme, func(win *gui.Window) gui.View {
		return gui.WithTooltip(win, cfg)
	})
}

// AppModalCloseButton is the shared modal header close action: a compact
// inline white icon button matching the default action face.
func AppModalCloseButton(cfg AppIconButtonConfig) gui.View {
	cfg.Variant = gui.ButtonSecondary
	cfg.Icon = "close"
	if cfg.Size <= 0 {
		cfg.Size = 24
	}
	if cfg.IconSize <= 0 {
		cfg.IconSize = 14
	}
	return AppIconButton(cfg)
}
