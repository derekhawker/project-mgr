package widgets

import (
	"github.com/go-gui-org/go-gui/gui"
)

const (
	AppIconButtonDefaultSize     float32 = 28
	AppIconButtonDefaultIconSize float32 = 14
	AppButtonCornerRadius        float32 = 2
	// AppButtonPressedInset shifts the label and icon one pixel toward the
	// bottom-right while a default button is held, giving the flat inline
	// control a pressed-in cue beyond its darker fill.
	AppButtonPressedInset float32 = 1
	AppActionIconSize     float32 = 13
	// AppTitleBarBevelInset is the title-bar-filled margin between the outer
	// bevel button border and its nested inner bevel frame.
	AppTitleBarBevelInset float32 = 5
)

// AppActionPadding is the shared compact inset for action buttons.
var AppActionPadding = gui.NewPadding(3, 8, 3, 8)

// AppActionButtonHeight returns the natural height of a labeled raised action
// button in the active font/theme: one text line plus the shared compact
// padding and 1px border on both edges. Icon-only actions that must line up
// with labeled siblings use this instead of a hardcoded pixel height, because
// font metrics vary by platform and scale.
func AppActionButtonHeight(win *gui.Window) float32 {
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
	return line + AppActionPadding.Height() + 2
}

// AppButtonShadow is the hard 2px darker right/bottom outset edge shared by
// default and ghost action buttons. Primary and danger use their own outset
// token. The shadow is shared: go-gui never mutates a BoxShadow pointer handed
// to a button.
var (
	AppButtonShadow        = &gui.BoxShadow{Color: TorOSControlOutset, OffsetX: 2, OffsetY: 2}
	AppPrimaryButtonShadow = &gui.BoxShadow{Color: TorOSPrimaryBorder, OffsetX: 2, OffsetY: 2}
	AppDangerButtonShadow  = &gui.BoxShadow{Color: TorOSDangerBorder, OffsetX: 2, OffsetY: 2}
	AppNoShadow            = &gui.BoxShadow{}
)

// AppButtonPalette is the per-state face and outline for an inline action
// button variant. Primary and danger use filled colored faces with dark ink
// labels (go-gui's ButtonSecondary label path) so the hardware light-blue and
// muted brick-red read clearly at rest and in every state.
type AppButtonPalette struct {
	base, hover, click, focus, border, outset gui.Color
	shadow                                    *gui.BoxShadow
}

func AppButtonPaletteFor(variant gui.ButtonVariant) AppButtonPalette {
	switch variant {
	case gui.ButtonPrimary:
		return AppButtonPalette{
			base: TorOSPrimaryFace, hover: TorOSPrimaryHover, click: TorOSPrimaryPressed,
			focus: TorOSPrimaryFace, border: TorOSPrimaryEdge, outset: TorOSPrimaryBorder,
			shadow: AppPrimaryButtonShadow,
		}
	case gui.ButtonDanger:
		return AppButtonPalette{
			base: TorOSDangerFace, hover: TorOSDangerHover, click: TorOSDangerPressed,
			focus: TorOSDangerFace, border: TorOSDangerEdge, outset: TorOSDangerBorder,
			shadow: AppDangerButtonShadow,
		}
	case gui.ButtonGhost:
		return AppButtonPalette{
			base: gui.ColorTransparent, hover: TorOSHover, click: TorOSActive,
			focus: gui.ColorTransparent, border: TorOSControlBorder, outset: TorOSControlOutset,
			shadow: AppButtonShadow,
		}
	default:
		return AppButtonPalette{
			base: TorOSControlWhite, hover: TorOSControlHover, click: TorOSActive,
			focus: TorOSControlWhite, border: TorOSControlBorder, outset: TorOSControlOutset,
			shadow: AppButtonShadow,
		}
	}
}

// AppIsMousePress reports whether a click callback came from a real left
// mouse press. Keyboard activation uses key events and assistive-technology
// press actions arrive as a zero-coordinate MouseDown, so neither takes the
// click-on-release path.
func AppIsMousePress(e *gui.Event) bool {
	return e != nil && e.Type == gui.EventMouseDown && e.MouseButton == gui.MouseLeft &&
		(e.MouseX != 0 || e.MouseY != 0)
}

// AppClickOnRelease gates a click handler on a real left-button press so its
// action runs when the matching release lands inside the pressed shape.
// Releasing away from the shape cancels the click. Keyboard and assistive
// technology activation still run immediately. onPress runs at mouse press
// time with the press context, letting popover triggers record the state
// before go-gui moves focus on the press.
func AppClickOnRelease(onPress, onClick func(gui.EventCtx)) func(gui.EventCtx) {
	if onPress == nil && onClick == nil {
		return nil
	}
	return func(ctx gui.EventCtx) {
		if !AppIsMousePress(ctx.Event) {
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

// AppButtonCfg applies the TorOS hardware button shell:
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
//     must use AppFlatButton / AppListRowButton instead of ButtonGhost.
func AppButtonCfg(cfg gui.ButtonCfg) gui.ButtonCfg {
	return AppButtonCfgWithPress(cfg, nil)
}

// AppButtonCfgWithPress builds the raised TorOS button shell with an optional
// press-time hook used by popover triggers.
func AppButtonCfgWithPress(cfg gui.ButtonCfg, onPress func(gui.EventCtx)) gui.ButtonCfg {
	cfg.OnClick = AppClickOnRelease(onPress, cfg.OnClick)
	if cfg.Variant == gui.ButtonGhost {
		if !cfg.Radius.IsSet() {
			cfg.Radius = gui.RadiusPx(AppButtonCornerRadius)
		}
		if !cfg.SizeBorder.IsSet() {
			cfg.SizeBorder = gui.BorderThin
		}
		if !cfg.Color.IsSet() && !cfg.Colors.Base.IsSet() {
			cfg.Colors.Base = gui.ColorTransparent
		}
		if !cfg.Colors.Hover.IsSet() {
			cfg.Colors.Hover = TorOSHover
		}
		if !cfg.Colors.Click.IsSet() {
			cfg.Colors.Click = TorOSActive
		}
		if !cfg.Colors.Focus.IsSet() {
			cfg.Colors.Focus = gui.ColorTransparent
		}
		if !cfg.Colors.Border.IsSet() {
			cfg.Colors.Border = TorOSControlBorder
		}
		if !cfg.Colors.BorderFocus.IsSet() {
			cfg.Colors.BorderFocus = TorOSAccent
		}
		if cfg.Shadow == nil {
			cfg.Shadow = AppButtonShadow
		}
		cfg.AmendLayout = AppSecondaryButtonAmendLayout(cfg.ID, cfg.Colors.Click, cfg.AmendLayout)
		return cfg
	}
	palette := AppButtonPaletteFor(cfg.Variant)
	// Keep the internal go-gui variant secondary so the label path uses dark
	// ink; the primary/danger treatment is the explicit TorOS face below.
	cfg.Variant = gui.ButtonSecondary
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(AppButtonCornerRadius)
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
		cfg.Colors.BorderFocus = TorOSAccent
	}
	if cfg.Shadow == nil {
		cfg.Shadow = palette.shadow
	}
	cfg.AmendLayout = AppSecondaryButtonAmendLayout(cfg.ID, cfg.Colors.Click, cfg.AmendLayout)
	return cfg
}

// AppFlatButtonCfg configures a genuinely flat control for lists, tabs, menus,
// and navigation rows. It deliberately bypasses the raised action-button shell:
// no outset shadow, transparent perimeter unless the caller asks for one, and
// fill-only hover/press feedback.
func AppFlatButtonCfg(cfg gui.ButtonCfg) gui.ButtonCfg {
	return AppFlatButtonCfgWithPress(cfg, nil)
}

// AppFlatButtonCfgWithPress is AppFlatButtonCfg with a press-time hook for
// popover triggers that need to know a press began before release.
func AppFlatButtonCfgWithPress(cfg gui.ButtonCfg, onPress func(gui.EventCtx)) gui.ButtonCfg {
	cfg.OnClick = AppClickOnRelease(onPress, cfg.OnClick)
	cfg.Variant = gui.ButtonGhost
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(AppButtonCornerRadius)
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gui.NoBorder
	}
	if !cfg.Color.IsSet() && !cfg.Colors.Base.IsSet() {
		cfg.Colors.Base = gui.ColorTransparent
	}
	if !cfg.Colors.Hover.IsSet() {
		if AppIsSidebarTheme() {
			cfg.Colors.Hover = TorOSSidebarHover
		} else {
			cfg.Colors.Hover = TorOSHover
		}
	}
	if !cfg.Colors.Click.IsSet() {
		if AppIsSidebarTheme() {
			cfg.Colors.Click = TorOSSidebarPressed
		} else {
			cfg.Colors.Click = TorOSActive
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
	cfg.AmendLayout = AppPressedFillAmendLayout(cfg.ID, cfg.Colors.Click, cfg.AmendLayout)
	return cfg
}

// AppPressedFillAmendLayout applies a flat control's pressed fill while a
// click-on-release mouse lock suppresses go-gui's hover pass.
func AppPressedFillAmendLayout(id string, pressedFill gui.Color, next func(gui.EventCtx)) func(gui.EventCtx) {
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

// AppFlatButton renders a flat row, tab, menu, or navigation control.
func AppFlatButton(cfg gui.ButtonCfg) gui.View {
	return gui.Button(AppFlatButtonCfg(cfg))
}

// AppFlatButtonWithPress is AppFlatButton with a press-time hook for popover
// triggers.
func AppFlatButtonWithPress(cfg gui.ButtonCfg, onPress func(gui.EventCtx)) gui.View {
	return gui.Button(AppFlatButtonCfgWithPress(cfg, onPress))
}

// AppSecondaryButtonAmendLayout adds the pressed-in geometry and border cue to
// a default button. Running after the caller's hook keeps the shift relative
// to the final centered content.
func AppSecondaryButtonAmendLayout(id string, pressedFill gui.Color, next func(gui.EventCtx)) func(gui.EventCtx) {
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
		ctx.Layout.Shape.ColorBorder = TorOSControlPressedBorder
		for i := range ctx.Layout.Children {
			child := ctx.Layout.Children[i].Shape
			if child == nil {
				continue
			}
			child.X += AppButtonPressedInset
			child.Y += AppButtonPressedInset
		}
	}
}

// AppButton is the shared constructor for app action buttons. Use it for
// default, primary, danger, and raised ghost actions; flat row/tab/menu/nav
// controls use AppFlatButton / AppListRowButton.
func AppButton(cfg gui.ButtonCfg) gui.View {
	built := AppButtonCfg(cfg)
	if AppIsSidebarTheme() {
		// Raised buttons keep their dark label ink even when constructed in a
		// sidebar scope. Build inside the control theme because
		// go-gui resolves the label style when the button is constructed.
		return gui.Themed(AppControlTheme, func(*gui.Window) gui.View {
			return gui.Button(built)
		})
	}
	return gui.Button(built)
}

// AppButtonWithPress is AppButton with a press-time hook used by popover
// triggers.
func AppButtonWithPress(cfg gui.ButtonCfg, onPress func(gui.EventCtx)) gui.View {
	built := AppButtonCfgWithPress(cfg, onPress)
	if AppIsSidebarTheme() {
		return gui.Themed(AppControlTheme, func(*gui.Window) gui.View {
			return gui.Button(built)
		})
	}
	return gui.Button(built)
}

// AppActionButton is the high-level inline action wrapper used by screens:
// it applies the shared TorOS raised action shell and the compact action inset
// unless the caller needs a deliberate larger footprint. It preserves the
// caller's variant; flat rows/tabs/menus must use AppFlatButton,
// AppListRowButton, or AppMenuButton explicitly rather than passing
// ButtonGhost here.
func AppActionButton(cfg gui.ButtonCfg) gui.View {
	if !cfg.Padding.IsSet() {
		cfg.Padding = AppActionPadding
	}
	return AppButton(cfg)
}

// AppActionButtonWithPress is AppActionButton with a press-time hook used by
// popover triggers.
func AppActionButtonWithPress(cfg gui.ButtonCfg, onPress func(gui.EventCtx)) gui.View {
	if !cfg.Padding.IsSet() {
		cfg.Padding = AppActionPadding
	}
	return AppButtonWithPress(cfg, onPress)
}

// AppApplySelectedFillDefaults supplies the active surface's selection face
// when a selected control has no explicit selected color: neutral grey on
// light surfaces and neutral-grey selection on sidebars. Menu rows do not use
// this helper; they keep their golden menu highlight.
func AppApplySelectedFillDefaults(cfg *gui.ButtonCfg) {
	if cfg.Color.IsSet() || cfg.Colors.Base.IsSet() {
		return
	}
	if AppIsSidebarTheme() {
		cfg.Colors.Base = TorOSSidebarSelected
		if !cfg.Colors.Hover.IsSet() {
			cfg.Colors.Hover = TorOSSidebarSelectedHover
		}
		if !cfg.Colors.Click.IsSet() {
			cfg.Colors.Click = TorOSSidebarSelectedPress
		}
		if !cfg.Colors.Focus.IsSet() {
			cfg.Colors.Focus = TorOSSidebarSelected
		}
		return
	}
	cfg.Colors.Base = TorOSSelectionFill
	if !cfg.Colors.Hover.IsSet() {
		cfg.Colors.Hover = TorOSSelectionHover
	}
	if !cfg.Colors.Click.IsSet() {
		cfg.Colors.Click = TorOSSelectionPressed
	}
	if !cfg.Colors.Focus.IsSet() {
		cfg.Colors.Focus = TorOSSelectionFill
	}
}

// AppSelectedButton renders a selected clickable control with the single
// shared selected-state outline: a uniformly 2px outer border, no go-gui inset
// focus outline, and the active surface's selection fill. Light surfaces use
// dark ink with a neutral grey fill and dark edge; sidebars use dark ink
// with a lighter neutral-grey fill and a dark edge.
func AppSelectedButton(cfg gui.ButtonCfg) gui.View {
	sidebar := AppIsSidebarTheme()
	AppApplySelectedFillDefaults(&cfg)
	cfg.SizeBorder = gui.BorderPx(TorOSDividerWidth)
	cfg.Colors.Border = AppSelectionBorderColor()
	cfg.Colors.BorderFocus = AppSelectionBorderColor()
	selectedTheme := AppSelectedControlTheme
	if sidebar {
		selectedTheme = AppSidebarSelectedControlTheme
	}
	return gui.Themed(selectedTheme, func(*gui.Window) gui.View {
		return AppFlatButton(cfg)
	})
}

// AppSelectedFillButton renders a selected flat control with the active
// surface's selection fill only: no selection border and no focus ring, on
// light surfaces and sidebars alike. Sidebar rows still resolve dark
// ink through AppSidebarSelectedFillTheme.
func AppSelectedFillButton(cfg gui.ButtonCfg) gui.View {
	sidebar := AppIsSidebarTheme()
	AppApplySelectedFillDefaults(&cfg)
	cfg.SizeBorder = gui.NoBorder
	cfg.Colors.Border = gui.ColorTransparent
	cfg.Colors.BorderFocus = gui.ColorTransparent
	selectedTheme := AppSelectedFillTheme
	if sidebar {
		selectedTheme = AppSidebarSelectedFillTheme
	}
	return gui.Themed(selectedTheme, func(*gui.Window) gui.View {
		return AppFlatButton(cfg)
	})
}

// AppPrimaryButton is the high-level primary-action wrapper. It applies the
// shared light-blue primary face from the scrollbar button palette.
func AppPrimaryButton(cfg gui.ButtonCfg) gui.View {
	cfg.Variant = gui.ButtonPrimary
	return AppActionButton(cfg)
}

// AppDangerButton is the high-level destructive-action wrapper. It applies
// the shared muted-red danger face and dark-red outline.
func AppDangerButton(cfg gui.ButtonCfg) gui.View {
	cfg.Variant = gui.ButtonDanger
	return AppActionButton(cfg)
}

// AppGhostButton is the high-level raised ghost action wrapper: same 1px
// perimeter and 2px outset shell as default, with a transparent face.
func AppGhostButton(cfg gui.ButtonCfg) gui.View {
	cfg.Variant = gui.ButtonGhost
	return AppButton(cfg)
}

// AppActionIconCfg builds a standard action icon paired with button text. The
// icon matches the dark label ink across every variant and keeps the compact
// action icon size consistent across call sites.
func AppActionIconCfg(name string, _ gui.ButtonVariant) gui.IconCfg {
	// Action buttons keep dark ink on their light faces, even when built
	// inside the sidebar scope.
	return AppIconCfg(name, AppActionIconSize, TorOSText)
}

// AppPrimaryIconCfg and AppDangerIconCfg are the common semantic icon roles.
func AppPrimaryIconCfg(name string) gui.IconCfg {
	return AppActionIconCfg(name, gui.ButtonPrimary)
}

func AppDangerIconCfg(name string) gui.IconCfg {
	return AppActionIconCfg(name, gui.ButtonDanger)
}

// AppBevelButtonConfig configures the TorOS title-bar bevel square button:
// a TorOSTitleBarFill face with a grey outer frame and a nested TorOSTitleBarFill
// inner bevel around its icon, like the reference title-bar controls.
type AppBevelButtonConfig struct {
	ID        string
	Icon      string
	A11YLabel string
	Size      float32
	IconSize  float32
	A11YState gui.AccessState
	Disabled  bool
	OnClick   func(gui.EventCtx)
}

// AppBevelIconButton renders the square bevel control used in the window
// title-bar styled navigation header.
func AppBevelIconButton(cfg AppBevelButtonConfig) gui.View {
	size := cfg.Size
	if size <= 0 {
		size = AppIconButtonDefaultSize
	}
	iconSize := cfg.IconSize
	if iconSize <= 0 {
		iconSize = AppIconButtonDefaultIconSize
	}
	innerSize := size - 2*AppTitleBarBevelInset
	if innerSize < iconSize+2 {
		innerSize = iconSize + 2
	}
	inner := gui.Row(gui.ContainerCfg{
		Sizing: gui.FixedFixed, Width: innerSize, Height: innerSize,
		Padding: gui.NoPadding, Color: TorOSTitleBarFill,
		SizeBorder: gui.BorderThin, ColorBorder: TorOSTitleBarBevel, Radius: gui.NoRadius,
		HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
		Content: []gui.View{AppIcon(cfg.Icon, iconSize, TorOSMenuInk)},
	})
	return AppGhostButton(gui.ButtonCfg{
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
			Base: TorOSTitleBarFill, Hover: TorOSControlHover, Click: TorOSActive, Focus: TorOSTitleBarFill,
			Border: TorOSTitleBarBevel, BorderFocus: TorOSTitleBarBevel,
		},
		SizeBorder: gui.BorderThin,
		Radius:     gui.NoRadius,
		OnClick:    cfg.OnClick,
	})
}

// AppMenuButton renders a flat menu row with the TorOS golden hover, focus,
// and press treatment. Menu rows are flat full-width controls, never raised
// ghost action shells.
func AppMenuButton(cfg gui.ButtonCfg) gui.View {
	return AppFlatButton(AppMenuButtonCfg(cfg))
}

func AppMenuButtonCfg(cfg gui.ButtonCfg) gui.ButtonCfg {
	cfg.Variant = gui.ButtonGhost
	cfg.Shadow = nil
	// Menu-list icons are always black TorOS menu ink, independent of the
	// menu row's label or hover colors.
	if cfg.Icon.Glyph != "" || cfg.Icon.SvgData != "" {
		cfg.Icon.Color = AppMenuIconColor()
	}
	if !cfg.Color.IsSet() && !cfg.Colors.Base.IsSet() {
		cfg.Colors.Base = gui.ColorTransparent
	}
	if !cfg.Colors.Hover.IsSet() {
		cfg.Colors.Hover = TorOSMenuHighlight
	}
	if !cfg.Colors.Click.IsSet() {
		cfg.Colors.Click = TorOSMenuPressed
	}
	if !cfg.Colors.Focus.IsSet() {
		cfg.Colors.Focus = TorOSMenuHighlight
	}
	if !cfg.Colors.Border.IsSet() {
		cfg.Colors.Border = gui.ColorTransparent
	}
	if !cfg.Colors.BorderFocus.IsSet() {
		cfg.Colors.BorderFocus = gui.ColorTransparent
	}
	return cfg
}

type AppIconButtonConfig struct {
	ID        string
	Icon      string
	A11YLabel string
	Variant   gui.ButtonVariant
	// Flat bypasses the raised action-button shell for a manual user-requested
	// look-and-feel override. Never set Flat unless the user explicitly asks to
	// override the default shell, and document that override at the call site.
	Flat      bool
	Size      float32
	IconSize  float32
	IconColor gui.Color
	A11YState gui.AccessState
	Disabled  bool
	Loading   bool
	OnClick   func(gui.EventCtx)
}

// AppIconButton renders a square icon-only button. Its fixed footprint keeps
// loading and hover states stable, and centering plus explicit sizing keeps
// the icon from clipping. A11YLabel is the only visible-action name assistive
// technology receives, so callers must supply one.
func AppIconButton(cfg AppIconButtonConfig) gui.View {
	size := cfg.Size
	if size <= 0 {
		size = AppIconButtonDefaultSize
	}
	iconSize := cfg.IconSize
	if iconSize <= 0 {
		iconSize = AppIconButtonDefaultIconSize
	}
	color := cfg.IconColor
	if !color.IsSet() {
		if AppIsSidebarTheme() && !cfg.Flat && cfg.Variant != gui.ButtonGhost {
			color = TorOSText
			if cfg.Variant == gui.ButtonSecondary {
				color = color.WithOpacity(AppButtonIconOpacity)
			}
		} else {
			color = AppButtonIconColor(cfg.Variant)
		}
	}
	buttonCfg := gui.ButtonCfg{
		ID:        cfg.ID,
		A11YCfg:   gui.A11YCfg{A11YLabel: cfg.A11YLabel},
		A11YState: cfg.A11YState,
		Content:   []gui.View{AppIcon(cfg.Icon, iconSize, color)},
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
		return AppFlatButton(buttonCfg)
	}
	if cfg.Variant == gui.ButtonGhost {
		return AppGhostButton(buttonCfg)
	}
	return AppButton(buttonCfg)
}

type AppLabeledIconButtonConfig struct {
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

// AppLabeledIconButton renders a compact text action with an optional leading
// icon. It sizes to its content (with an optional shared minimum width), so
// the icon and label are never clipped as they are with a fixed-width button.
func AppLabeledIconButton(cfg AppLabeledIconButtonConfig) gui.View {
	padding := cfg.Padding
	if !padding.IsSet() {
		padding = AppActionPadding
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
		button.Icon = AppActionIconCfg(cfg.Icon, cfg.Variant)
	}
	return AppButton(button)
}
