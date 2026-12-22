package ui

import (
	"github.com/go-gui-org/go-gui/gui"
)

const (
	appIconButtonDefaultSize     float32 = 28
	appIconButtonDefaultIconSize float32 = 14
	// appButtonEdgeWidth reserves the go-gui button edge so action controls
	// keep their compact geometry without painting a dark outline.
	appButtonEdgeWidth    float32 = 2
	appButtonCornerRadius float32 = 2
)

// appButtonShadow gives non-ghost action buttons a crisp box-shadow depth
// beneath the face instead of a dark border outline. The shadow is shared:
// go-gui never mutates a BoxShadow pointer handed to a button.
var appButtonShadow = &gui.BoxShadow{
	Color:   c64GrayBridgeShadowInk,
	OffsetY: 3,
}

// appButtonCfg applies the app's 3D-style action button treatment. Ghost
// buttons are navigation rows, tabs, menus, and other flat surfaces; they
// keep their existing geometry and never gain a border, radius override, or
// shadow.
func appButtonCfg(cfg gui.ButtonCfg) gui.ButtonCfg {
	if cfg.Variant == gui.ButtonGhost {
		// Keep the theme's hairline transparent ghost border so flat rows
		// retain their existing text and icon alignment; ghost controls
		// never gain the action edge, radius override, or shadow.
		if !cfg.SizeBorder.IsSet() {
			cfg.SizeBorder = gui.BorderThin
		}
		return cfg
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gui.BorderPx(appButtonEdgeWidth)
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(appButtonCornerRadius)
	}
	if !cfg.Colors.Border.IsSet() {
		// The reserved edge stays transparent; depth comes from the offset
		// shadow rather than a dark outline.
		cfg.Colors.Border = gui.ColorTransparent
	}
	if !cfg.Colors.BorderFocus.IsSet() {
		cfg.Colors.BorderFocus = gui.ColorTransparent
	}
	if cfg.Shadow == nil {
		cfg.Shadow = appButtonShadow
	}
	return cfg
}

// appButton is the shared constructor for app action buttons. Use it for
// secondary, primary, and danger actions; keep flat row/tab controls as ghost
// buttons or plain gui.Button calls.
func appButton(cfg gui.ButtonCfg) gui.View {
	return gui.Button(appButtonCfg(cfg))
}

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
	return appButton(gui.ButtonCfg{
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
	return appButton(button)
}
