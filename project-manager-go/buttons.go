package main

import "github.com/go-gui-org/go-gui/gui"

const (
	appIconButtonDefaultSize     float32 = 28
	appIconButtonDefaultIconSize float32 = 14
)

type appIconButtonConfig struct {
	ID        string
	Icon      string
	A11YLabel string
	Variant   gui.ButtonVariant
	Size      float32
	IconSize  float32
	IconColor gui.Color
	A11YState gui.AccessState
	Disabled  bool
	Loading   bool
	OnClick   func(gui.EventCtx)
}

// appIconButton renders a square icon-only button. Its fixed footprint keeps
// loading and hover states stable, and centering plus explicit sizing keeps
// the icon from clipping. A11YLabel is the only visible-action name assistive
// technology receives, so callers must supply one.
func appIconButton(cfg appIconButtonConfig) gui.View {
	size := cfg.Size
	if size <= 0 {
		size = appIconButtonDefaultSize
	}
	iconSize := cfg.IconSize
	if iconSize <= 0 {
		iconSize = appIconButtonDefaultIconSize
	}
	color := cfg.IconColor
	if !color.IsSet() {
		color = appButtonIconColor(cfg.Variant)
	}
	return gui.Button(gui.ButtonCfg{
		ID:        cfg.ID,
		A11YCfg:   gui.A11YCfg{A11YLabel: cfg.A11YLabel},
		A11YState: cfg.A11YState,
		Content:   []gui.View{appIcon(cfg.Icon, iconSize, color)},
		Variant:   cfg.Variant,
		Sizing:    gui.FixedFixed,
		Width:     size,
		Height:    size,
		Padding:   gui.NoPadding,
		HAlign:    gui.Some(gui.HAlignCenter),
		VAlign:    gui.Some(gui.VAlignMiddle),
		Disabled:  cfg.Disabled,
		Loading:   cfg.Loading,
		OnClick:   cfg.OnClick,
	})
}

type appLabeledIconButtonConfig struct {
	ID        string
	Label     string
	Icon      string
	A11YLabel string
	Variant   gui.ButtonVariant
	MinWidth  float32
	Padding   gui.Padding
	Disabled  bool
	Loading   bool
	OnClick   func(gui.EventCtx)
}

// appLabeledIconButton renders a compact text action with an optional leading
// icon. It sizes to its content (with an optional shared minimum width), so
// the icon and label are never clipped as they are with a fixed-width button.
func appLabeledIconButton(cfg appLabeledIconButtonConfig) gui.View {
	padding := cfg.Padding
	if !padding.IsSet() {
		padding = gui.NewPadding(2, 6, 2, 6)
	}
	button := gui.ButtonCfg{
		ID:       cfg.ID,
		Label:    cfg.Label,
		A11YCfg:  gui.A11YCfg{A11YLabel: cfg.A11YLabel},
		Variant:  cfg.Variant,
		Sizing:   gui.FitFit,
		MinWidth: cfg.MinWidth,
		Padding:  padding,
		Disabled: cfg.Disabled,
		Loading:  cfg.Loading,
		OnClick:  cfg.OnClick,
	}
	if cfg.Icon != "" {
		button.Icon = appIconCfg(cfg.Icon, 13, appButtonIconColor(cfg.Variant))
	}
	return gui.Button(button)
}
