package ui

import (
	"github.com/go-gui-org/go-gui/gui"
)

const (
	appIconButtonDefaultSize     float32 = 28
	appIconButtonDefaultIconSize float32 = 14
	appButtonCornerRadius        float32 = 2
	// appButtonPressedInset shifts the label and icon one pixel toward the
	// bottom-right while a default button is held, giving the flat inline
	// control a pressed-in cue beyond its darker fill.
	appButtonPressedInset float32 = 1
	appActionIconSize     float32 = 13
	// appTitleBarBevelInset is the title-bar-filled margin between the outer
	// bevel button border and its nested inner bevel frame.
	appTitleBarBevelInset float32 = 5
)

// appActionPadding is the shared compact inset for action buttons.
var appActionPadding = gui.NewPadding(3, 8, 3, 8)

// appActionButtonHeight returns the natural height of a labeled raised action
// button in the active font/theme: one text line plus the shared compact
// padding and 1px border on both edges. Icon-only actions that must line up
// with labeled siblings use this instead of a hardcoded pixel height, because
// font metrics vary by platform and scale.
func appActionButtonHeight(win *gui.Window) float32 {
	style := gui.CurrentTheme().TextStyleDef
	// Match go-gui's fallback line height when no text measurer is attached.
	line := style.Size * 1.4
	if win != nil {
		if tm := win.TextMeasurer(); tm != nil {
			if fh := tm.FontHeight(style); fh > 0 {
				line = fh
			}
		}
	}
	return line + appActionPadding.Height() + 2
}

// appButtonShadow is the hard 2px darker right/bottom outset edge shared by
// default and ghost action buttons. Primary and danger use their own outset
// token. The shadow is shared: go-gui never mutates a BoxShadow pointer handed
// to a button.
var (
	appButtonShadow        = &gui.BoxShadow{Color: torOSControlOutset, OffsetX: 2, OffsetY: 2}
	appPrimaryButtonShadow = &gui.BoxShadow{Color: torOSPrimaryBorder, OffsetX: 2, OffsetY: 2}
	appDangerButtonShadow  = &gui.BoxShadow{Color: torOSDangerBorder, OffsetX: 2, OffsetY: 2}
	appNoShadow            = &gui.BoxShadow{}
)

// appButtonPalette is the per-state face and outline for an inline action
// button variant. Primary and danger use filled colored faces with dark ink
// labels (go-gui's ButtonSecondary label path) so the hardware light-blue and
// muted brick-red read clearly at rest and in every state.
type appButtonPalette struct {
	base, hover, click, focus, border, outset gui.Color
	shadow                                    *gui.BoxShadow
}

func appButtonPaletteFor(variant gui.ButtonVariant) appButtonPalette {
	switch variant {
	case gui.ButtonPrimary:
		return appButtonPalette{
			base: torOSPrimaryFace, hover: torOSPrimaryHover, click: torOSPrimaryPressed,
			focus: torOSPrimaryFace, border: torOSPrimaryEdge, outset: torOSPrimaryBorder,
			shadow: appPrimaryButtonShadow,
		}
	case gui.ButtonDanger:
		return appButtonPalette{
			base: torOSDangerFace, hover: torOSDangerHover, click: torOSDangerPressed,
			focus: torOSDangerFace, border: torOSDangerEdge, outset: torOSDangerBorder,
			shadow: appDangerButtonShadow,
		}
	case gui.ButtonGhost:
		return appButtonPalette{
			base: gui.ColorTransparent, hover: torOSHover, click: torOSActive,
			focus: gui.ColorTransparent, border: torOSControlBorder, outset: torOSControlOutset,
			shadow: appButtonShadow,
		}
	default:
		return appButtonPalette{
			base: torOSControlWhite, hover: torOSControlHover, click: torOSActive,
			focus: torOSControlWhite, border: torOSControlBorder, outset: torOSControlOutset,
			shadow: appButtonShadow,
		}
	}
}

// appIsMousePress reports whether a click callback came from a real left
// mouse press. Keyboard activation uses key events and assistive-technology
// press actions arrive as a zero-coordinate MouseDown, so neither takes the
// click-on-release path.
func appIsMousePress(e *gui.Event) bool {
	return e != nil && e.Type == gui.EventMouseDown && e.MouseButton == gui.MouseLeft &&
		(e.MouseX != 0 || e.MouseY != 0)
}

// appClickOnRelease gates a click handler on a real left-button press so its
// action runs when the matching release lands inside the pressed shape.
// Releasing away from the shape cancels the click. Keyboard and assistive
// technology activation still run immediately. onPress runs at mouse press
// time with the press context, letting popover triggers record the state
// before go-gui moves focus on the press.
func appClickOnRelease(onPress, onClick func(gui.EventCtx)) func(gui.EventCtx) {
	if onPress == nil && onClick == nil {
		return nil
	}
	return func(ctx gui.EventCtx) {
		if !appIsMousePress(ctx.Event) {
			if onClick != nil {
				onClick(ctx)
			}
			return
		}
		if onPress != nil {
			onPress(ctx)
		}
		ctx.Consume()
		win := ctx.Window
		if win == nil || ctx.Layout == nil || ctx.Layout.Shape == nil {
			if onClick != nil {
				onClick(ctx)
			}
			return
		}
		shape := ctx.Layout.Shape
		x, y, width, height := shape.X, shape.Y, shape.Width, shape.Height
		win.MouseLock(gui.MouseLockCfg{
			MouseUp: func(up gui.EventCtx) {
				win.MouseUnlock()
				if up.Event == nil || onClick == nil {
					return
				}
				if up.Event.MouseX < x || up.Event.MouseY < y ||
					up.Event.MouseX >= x+width || up.Event.MouseY >= y+height {
					return
				}
				onClick(gui.EventCtx{Layout: up.Layout, Event: up.Event, Window: up.Window})
			},
		})
	}
}

// appButtonCfg applies the TorOS hardware button shell:
//
//   - Default (secondary) is a raised white control with a 1px light perimeter
//     border and a hard 2px darker right/bottom outset edge. While pressed it
//     darkens and shifts its content one pixel toward the bottom-right.
//   - Primary uses the scrollbar button's light-blue face with a light-blue
//     perimeter and dark-blue outset edge. Danger uses a muted brick-red face
//     with a light-red perimeter and dark-red outset edge. Both keep the shared
//     geometry and pressed treatment.
//   - Ghost uses the same raised shell as default (perimeter + outset) but a
//     transparent parent-surface face. Flat rows, tabs, menus, and navigation
//     must use appFlatButton / appListRowButton instead of ButtonGhost.
func appButtonCfg(cfg gui.ButtonCfg) gui.ButtonCfg {
	return appButtonCfgWithPress(cfg, nil)
}

// appButtonCfgWithPress builds the raised TorOS button shell with an optional
// press-time hook used by popover triggers.
func appButtonCfgWithPress(cfg gui.ButtonCfg, onPress func(gui.EventCtx)) gui.ButtonCfg {
	cfg.OnClick = appClickOnRelease(onPress, cfg.OnClick)
	if cfg.Variant == gui.ButtonGhost {
		if !cfg.Radius.IsSet() {
			cfg.Radius = gui.RadiusPx(appButtonCornerRadius)
		}
		if !cfg.SizeBorder.IsSet() {
			cfg.SizeBorder = gui.BorderThin
		}
		if !cfg.Color.IsSet() && !cfg.Colors.Base.IsSet() {
			cfg.Colors.Base = gui.ColorTransparent
		}
		if !cfg.Colors.Hover.IsSet() {
			cfg.Colors.Hover = torOSHover
		}
		if !cfg.Colors.Click.IsSet() {
			cfg.Colors.Click = torOSActive
		}
		if !cfg.Colors.Focus.IsSet() {
			cfg.Colors.Focus = gui.ColorTransparent
		}
		if !cfg.Colors.Border.IsSet() {
			cfg.Colors.Border = torOSControlBorder
		}
		if !cfg.Colors.BorderFocus.IsSet() {
			cfg.Colors.BorderFocus = torOSAccent
		}
		if cfg.Shadow == nil {
			cfg.Shadow = appButtonShadow
		}
		cfg.AmendLayout = appSecondaryButtonAmendLayout(cfg.ID, cfg.Colors.Click, cfg.AmendLayout)
		return cfg
	}
	palette := appButtonPaletteFor(cfg.Variant)
	// Keep the internal go-gui variant secondary so the label path uses dark
	// ink; the primary/danger treatment is the explicit TorOS face below.
	cfg.Variant = gui.ButtonSecondary
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(appButtonCornerRadius)
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gui.BorderThin
	}
	if !cfg.Color.IsSet() && !cfg.Colors.Base.IsSet() {
		cfg.Colors.Base = palette.base
	}
	if !cfg.Colors.Hover.IsSet() {
		cfg.Colors.Hover = palette.hover
	}
	if !cfg.Colors.Click.IsSet() {
		cfg.Colors.Click = palette.click
	}
	if !cfg.Colors.Focus.IsSet() {
		cfg.Colors.Focus = palette.focus
	}
	if !cfg.Colors.Border.IsSet() {
		cfg.Colors.Border = palette.border
	}
	if !cfg.Colors.BorderFocus.IsSet() {
		cfg.Colors.BorderFocus = torOSAccent
	}
	if cfg.Shadow == nil {
		cfg.Shadow = palette.shadow
	}
	cfg.AmendLayout = appSecondaryButtonAmendLayout(cfg.ID, cfg.Colors.Click, cfg.AmendLayout)
	return cfg
}

// appFlatButtonCfg configures a genuinely flat control for lists, tabs, menus,
// and navigation rows. It deliberately bypasses the raised action-button shell:
// no outset shadow, transparent perimeter unless the caller asks for one, and
// fill-only hover/press feedback.
func appFlatButtonCfg(cfg gui.ButtonCfg) gui.ButtonCfg {
	return appFlatButtonCfgWithPress(cfg, nil)
}

// appFlatButtonCfgWithPress is appFlatButtonCfg with a press-time hook for
// popover triggers that need to know a press began before release.
func appFlatButtonCfgWithPress(cfg gui.ButtonCfg, onPress func(gui.EventCtx)) gui.ButtonCfg {
	cfg.OnClick = appClickOnRelease(onPress, cfg.OnClick)
	cfg.Variant = gui.ButtonGhost
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(appButtonCornerRadius)
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gui.NoBorder
	}
	if !cfg.Color.IsSet() && !cfg.Colors.Base.IsSet() {
		cfg.Colors.Base = gui.ColorTransparent
	}
	if !cfg.Colors.Hover.IsSet() {
		if appIsSidebarTheme() {
			cfg.Colors.Hover = torOSSidebarHover
		} else {
			cfg.Colors.Hover = torOSHover
		}
	}
	if !cfg.Colors.Click.IsSet() {
		if appIsSidebarTheme() {
			cfg.Colors.Click = torOSSidebarPressed
		} else {
			cfg.Colors.Click = torOSActive
		}
	}
	if !cfg.Colors.Focus.IsSet() {
		cfg.Colors.Focus = gui.ColorTransparent
	}
	if !cfg.Colors.Border.IsSet() {
		cfg.Colors.Border = gui.ColorTransparent
	}
	if !cfg.Colors.BorderFocus.IsSet() {
		cfg.Colors.BorderFocus = gui.ColorTransparent
	}
	// Force no shadow even if a caller copied a raised button config.
	cfg.Shadow = nil
	cfg.AmendLayout = appPressedFillAmendLayout(cfg.ID, cfg.Colors.Click, cfg.AmendLayout)
	return cfg
}

// appPressedFillAmendLayout applies a flat control's pressed fill while a
// click-on-release mouse lock suppresses go-gui's hover pass.
func appPressedFillAmendLayout(id string, pressedFill gui.Color, next func(gui.EventCtx)) func(gui.EventCtx) {
	return func(ctx gui.EventCtx) {
		if next != nil {
			next(ctx)
		}
		if ctx.Window == nil || ctx.Layout == nil || ctx.Layout.Shape == nil || id == "" || !pressedFill.IsSet() {
			return
		}
		if ctx.Window.IsPressed(ctx.EffID(id)) {
			ctx.Layout.Shape.Color = pressedFill
		}
	}
}

// appFlatButton renders a flat row, tab, menu, or navigation control.
func appFlatButton(cfg gui.ButtonCfg) gui.View {
	return gui.Button(appFlatButtonCfg(cfg))
}

// appFlatButtonWithPress is appFlatButton with a press-time hook for popover
// triggers.
func appFlatButtonWithPress(cfg gui.ButtonCfg, onPress func(gui.EventCtx)) gui.View {
	return gui.Button(appFlatButtonCfgWithPress(cfg, onPress))
}

// appSecondaryButtonAmendLayout adds the pressed-in geometry and border cue to
// a default button. Running after the caller's hook keeps the shift relative
// to the final centered content.
func appSecondaryButtonAmendLayout(id string, pressedFill gui.Color, next func(gui.EventCtx)) func(gui.EventCtx) {
	return func(ctx gui.EventCtx) {
		if next != nil {
			next(ctx)
		}
		if ctx.Window == nil || ctx.Layout == nil || ctx.Layout.Shape == nil || id == "" {
			return
		}
		if !ctx.Window.IsPressed(ctx.EffID(id)) {
			return
		}
		if pressedFill.IsSet() {
			ctx.Layout.Shape.Color = pressedFill
		}
		ctx.Layout.Shape.ColorBorder = torOSControlPressedBorder
		for i := range ctx.Layout.Children {
			child := ctx.Layout.Children[i].Shape
			if child == nil {
				continue
			}
			child.X += appButtonPressedInset
			child.Y += appButtonPressedInset
		}
	}
}

// appButton is the shared constructor for app action buttons. Use it for
// default, primary, danger, and raised ghost actions; flat row/tab/menu/nav
// controls use appFlatButton / appListRowButton.
func appButton(cfg gui.ButtonCfg) gui.View {
	built := appButtonCfg(cfg)
	if appIsSidebarTheme() {
		// Raised buttons keep their dark label ink even when constructed in a
		// sidebar scope. Build inside the control theme because
		// go-gui resolves the label style when the button is constructed.
		return gui.Themed(appControlTheme, func(*gui.Window) gui.View {
			return gui.Button(built)
		})
	}
	return gui.Button(built)
}

// appButtonWithPress is appButton with a press-time hook used by popover
// triggers.
func appButtonWithPress(cfg gui.ButtonCfg, onPress func(gui.EventCtx)) gui.View {
	built := appButtonCfgWithPress(cfg, onPress)
	if appIsSidebarTheme() {
		return gui.Themed(appControlTheme, func(*gui.Window) gui.View {
			return gui.Button(built)
		})
	}
	return gui.Button(built)
}

// appActionButton is the high-level inline action wrapper used by screens:
// it applies the shared TorOS raised action shell and the compact action inset
// unless the caller needs a deliberate larger footprint. It preserves the
// caller's variant; flat rows/tabs/menus must use appFlatButton,
// appListRowButton, or appMenuButton explicitly rather than passing
// ButtonGhost here.
func appActionButton(cfg gui.ButtonCfg) gui.View {
	if !cfg.Padding.IsSet() {
		cfg.Padding = appActionPadding
	}
	return appButton(cfg)
}

// appActionButtonWithPress is appActionButton with a press-time hook used by
// popover triggers.
func appActionButtonWithPress(cfg gui.ButtonCfg, onPress func(gui.EventCtx)) gui.View {
	if !cfg.Padding.IsSet() {
		cfg.Padding = appActionPadding
	}
	return appButtonWithPress(cfg, onPress)
}

// appApplySelectedFillDefaults supplies the active surface's selection face
// when a selected control has no explicit selected color: neutral grey on
// light surfaces and neutral-grey selection on sidebars. Menu rows do not use
// this helper; they keep their golden menu highlight.
func appApplySelectedFillDefaults(cfg *gui.ButtonCfg) {
	if cfg.Color.IsSet() || cfg.Colors.Base.IsSet() {
		return
	}
	if appIsSidebarTheme() {
		cfg.Colors.Base = torOSSidebarSelected
		if !cfg.Colors.Hover.IsSet() {
			cfg.Colors.Hover = torOSSidebarSelectedHover
		}
		if !cfg.Colors.Click.IsSet() {
			cfg.Colors.Click = torOSSidebarSelectedPress
		}
		if !cfg.Colors.Focus.IsSet() {
			cfg.Colors.Focus = torOSSidebarSelected
		}
		return
	}
	cfg.Colors.Base = torOSSelectionFill
	if !cfg.Colors.Hover.IsSet() {
		cfg.Colors.Hover = torOSSelectionHover
	}
	if !cfg.Colors.Click.IsSet() {
		cfg.Colors.Click = torOSSelectionPressed
	}
	if !cfg.Colors.Focus.IsSet() {
		cfg.Colors.Focus = torOSSelectionFill
	}
}

// appSelectedButton renders a selected clickable control with the single
// shared selected-state outline: a uniformly 2px outer border, no go-gui inset
// focus outline, and the active surface's selection fill. Light surfaces use
// dark ink with a neutral grey fill and dark edge; sidebars use dark ink
// with a lighter neutral-grey fill and a dark edge.
func appSelectedButton(cfg gui.ButtonCfg) gui.View {
	sidebar := appIsSidebarTheme()
	appApplySelectedFillDefaults(&cfg)
	cfg.SizeBorder = gui.BorderPx(torOSDividerWidth)
	cfg.Colors.Border = appSelectionBorderColor()
	cfg.Colors.BorderFocus = appSelectionBorderColor()
	selectedTheme := appSelectedControlTheme
	if sidebar {
		selectedTheme = appSidebarSelectedControlTheme
	}
	return gui.Themed(selectedTheme, func(*gui.Window) gui.View {
		return appFlatButton(cfg)
	})
}

// appSelectedFillButton renders a selected flat control with the active
// surface's selection fill only: no selection border and no focus ring, on
// light surfaces and sidebars alike. Sidebar rows still resolve dark
// ink through appSidebarSelectedFillTheme.
func appSelectedFillButton(cfg gui.ButtonCfg) gui.View {
	sidebar := appIsSidebarTheme()
	appApplySelectedFillDefaults(&cfg)
	cfg.SizeBorder = gui.NoBorder
	cfg.Colors.Border = gui.ColorTransparent
	cfg.Colors.BorderFocus = gui.ColorTransparent
	selectedTheme := appSelectedFillTheme
	if sidebar {
		selectedTheme = appSidebarSelectedFillTheme
	}
	return gui.Themed(selectedTheme, func(*gui.Window) gui.View {
		return appFlatButton(cfg)
	})
}

// appPrimaryButton is the high-level primary-action wrapper. It applies the
// shared light-blue primary face from the scrollbar button palette.
func appPrimaryButton(cfg gui.ButtonCfg) gui.View {
	cfg.Variant = gui.ButtonPrimary
	return appActionButton(cfg)
}

// appDangerButton is the high-level destructive-action wrapper. It applies
// the shared muted-red danger face and dark-red outline.
func appDangerButton(cfg gui.ButtonCfg) gui.View {
	cfg.Variant = gui.ButtonDanger
	return appActionButton(cfg)
}

// appGhostButton is the high-level raised ghost action wrapper: same 1px
// perimeter and 2px outset shell as default, with a transparent face.
func appGhostButton(cfg gui.ButtonCfg) gui.View {
	cfg.Variant = gui.ButtonGhost
	return appButton(cfg)
}

// appActionIconCfg builds a standard action icon paired with button text. The
// icon matches the dark label ink across every variant and keeps the compact
// action icon size consistent across call sites.
func appActionIconCfg(name string, _ gui.ButtonVariant) gui.IconCfg {
	// Action buttons keep dark ink on their light faces, even when built
	// inside the sidebar scope.
	return appIconCfg(name, appActionIconSize, torOSText)
}

// appPrimaryIconCfg and appDangerIconCfg are the common semantic icon roles.
func appPrimaryIconCfg(name string) gui.IconCfg {
	return appActionIconCfg(name, gui.ButtonPrimary)
}

func appDangerIconCfg(name string) gui.IconCfg {
	return appActionIconCfg(name, gui.ButtonDanger)
}

// appBevelButtonConfig configures the TorOS title-bar bevel square button:
// a torOSTitleBarFill face with a grey outer frame and a nested torOSTitleBarFill
// inner bevel around its icon, like the reference title-bar controls.
type appBevelButtonConfig struct {
	ID        string
	Icon      string
	A11YLabel string
	Size      float32
	IconSize  float32
	A11YState gui.AccessState
	Disabled  bool
	OnClick   func(gui.EventCtx)
}

// appBevelIconButton renders the square bevel control used in the window
// title-bar styled navigation header.
func appBevelIconButton(cfg appBevelButtonConfig) gui.View {
	size := cfg.Size
	if size <= 0 {
		size = appIconButtonDefaultSize
	}
	iconSize := cfg.IconSize
	if iconSize <= 0 {
		iconSize = appIconButtonDefaultIconSize
	}
	innerSize := size - 2*appTitleBarBevelInset
	if innerSize < iconSize+2 {
		innerSize = iconSize + 2
	}
	inner := gui.Row(gui.ContainerCfg{
		Sizing: gui.FixedFixed, Width: innerSize, Height: innerSize,
		Padding: gui.NoPadding, Color: torOSTitleBarFill,
		SizeBorder: gui.BorderThin, ColorBorder: torOSTitleBarBevel, Radius: gui.NoRadius,
		HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
		Content: []gui.View{appIcon(cfg.Icon, iconSize, torOSMenuInk)},
	})
	return appGhostButton(gui.ButtonCfg{
		ID:        cfg.ID,
		A11YCfg:   gui.A11YCfg{A11YLabel: cfg.A11YLabel},
		A11YState: cfg.A11YState,
		Content:   []gui.View{inner},
		Variant:   gui.ButtonGhost,
		Sizing:    gui.FixedFixed,
		Width:     size,
		Height:    size,
		Padding:   gui.NoPadding,
		HAlign:    gui.Some(gui.HAlignCenter),
		VAlign:    gui.Some(gui.VAlignMiddle),
		Disabled:  cfg.Disabled,
		Colors: gui.ColorSet{
			Base: torOSTitleBarFill, Hover: torOSControlHover, Click: torOSActive, Focus: torOSTitleBarFill,
			Border: torOSTitleBarBevel, BorderFocus: torOSTitleBarBevel,
		},
		SizeBorder: gui.BorderThin,
		Radius:     gui.NoRadius,
		OnClick:    cfg.OnClick,
	})
}

// appMenuButton renders a flat menu row with the TorOS golden hover, focus,
// and press treatment. Menu rows are flat full-width controls, never raised
// ghost action shells.
func appMenuButton(cfg gui.ButtonCfg) gui.View {
	return appFlatButton(appMenuButtonCfg(cfg))
}

func appMenuButtonCfg(cfg gui.ButtonCfg) gui.ButtonCfg {
	cfg.Variant = gui.ButtonGhost
	cfg.Shadow = nil
	// Menu-list icons are always black TorOS menu ink, independent of the
	// menu row's label or hover colors.
	if cfg.Icon.Glyph != "" || cfg.Icon.SvgData != "" {
		cfg.Icon.Color = appMenuIconColor()
	}
	if !cfg.Color.IsSet() && !cfg.Colors.Base.IsSet() {
		cfg.Colors.Base = gui.ColorTransparent
	}
	if !cfg.Colors.Hover.IsSet() {
		cfg.Colors.Hover = torOSMenuHighlight
	}
	if !cfg.Colors.Click.IsSet() {
		cfg.Colors.Click = torOSMenuPressed
	}
	if !cfg.Colors.Focus.IsSet() {
		cfg.Colors.Focus = torOSMenuHighlight
	}
	if !cfg.Colors.Border.IsSet() {
		cfg.Colors.Border = gui.ColorTransparent
	}
	if !cfg.Colors.BorderFocus.IsSet() {
		cfg.Colors.BorderFocus = gui.ColorTransparent
	}
	return cfg
}

type appIconButtonConfig struct {
	ID        string
	Icon      string
	A11YLabel string
	Variant   gui.ButtonVariant
	// Flat renders an in-row/tree/disclosure icon control without the raised
	// action-button shell (no perimeter or outset edge).
	Flat      bool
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
		if appIsSidebarTheme() && !cfg.Flat && cfg.Variant != gui.ButtonGhost {
			color = torOSText
			if cfg.Variant == gui.ButtonSecondary {
				color = color.WithOpacity(appButtonIconOpacity)
			}
		} else {
			color = appButtonIconColor(cfg.Variant)
		}
	}
	buttonCfg := gui.ButtonCfg{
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
	}
	if cfg.Flat {
		return appFlatButton(buttonCfg)
	}
	if cfg.Variant == gui.ButtonGhost {
		return appGhostButton(buttonCfg)
	}
	return appButton(buttonCfg)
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
		padding = appActionPadding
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
		button.Icon = appActionIconCfg(cfg.Icon, cfg.Variant)
	}
	return appButton(button)
}
