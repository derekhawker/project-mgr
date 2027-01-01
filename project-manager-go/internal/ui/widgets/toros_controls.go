package widgets

import (
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	TorOSControlSize           float32 = 14
	TorOSControlRecessWidth    float32 = 1
	TorOSRadioCircleRatio      float32 = 0.85
	TorOSRadioInnerRadiusInset float32 = 2
	TorOSCheckboxXSvg                  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square"><path d="M2.5 2.5 L7.5 7.5 M7.5 2.5 L2.5 7.5"/></svg>`
)

// AppCheckbox renders the TorOS hardware checkbox: a recessed light-grey
// square well with a darker left/top edge, a 1px blue outline, and a crisp
// 2px black X when selected. Callers keep their own IDs, labels, and handlers.
func AppCheckbox(cfg gui.CheckboxCfg) gui.View {
	size := TorOSControlSize
	if cfg.Size.IsSet() && cfg.Size.Get(size) > 0 {
		size = cfg.Size.Get(size)
	}
	baseFill := TorOSControlWell
	if cfg.ColorSelect.IsSet() {
		baseFill = cfg.ColorSelect
	} else if cfg.Colors.Base.IsSet() {
		baseFill = cfg.Colors.Base
	}
	hoverFill := TorOSControlWellHover
	if cfg.Colors.Hover.IsSet() {
		hoverFill = cfg.Colors.Hover
	}
	pressedFill := TorOSControlWellPressed
	if cfg.Colors.Click.IsSet() {
		pressedFill = cfg.Colors.Click
	}
	border := TorOSControlBlue
	if cfg.Colors.Border.IsSet() {
		border = cfg.Colors.Border
	}
	focusBorder := TorOSControlBlue
	if cfg.Colors.BorderFocus.IsSet() {
		focusBorder = cfg.Colors.BorderFocus
	}
	var markContent []gui.View
	if cfg.Selected {
		markContent = []gui.View{gui.Icon(gui.IconCfg{SvgData: TorOSCheckboxXSvg, Size: 10, Color: TorOSControlMark})}
	}
	well := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Color: baseFill,
		SizeBorder: gui.BorderThin, ColorBorder: border, Radius: gui.NoRadius,
		HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle, Content: markContent,
	})
	box := gui.Column(gui.ContainerCfg{
		Sizing: gui.FixedFixed, Width: size, Height: size,
		Padding: gui.NewPadding(TorOSControlRecessWidth, 0, 0, TorOSControlRecessWidth),
		Color:   TorOSControlRecess, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
		Content: []gui.View{well},
	})
	content := []gui.View{box}
	if cfg.Label != "" {
		labelStyle := cfg.TextStyleLabel
		if labelStyle == (gui.TextStyle{}) {
			labelStyle = gui.CurrentTheme().TextStyleBody
		}
		content = append(content, gui.Row(gui.ContainerCfg{
			Sizing: gui.FitFit, Padding: gui.NewPadding(0, 0, 0, 6), SizeBorder: gui.NoBorder,
			Content: []gui.View{gui.Text(gui.TextCfg{Text: cfg.Label, TextStyle: labelStyle})},
		}))
	}
	a11yState := gui.AccessStateNone
	if cfg.Selected {
		a11yState = gui.AccessStateChecked
	}
	a11yLabel := cfg.A11YLabel
	if a11yLabel == "" {
		a11yLabel = cfg.Label
	}
	id := cfg.ID
	paint := func(ctx gui.EventCtx, hovered bool) {
		if len(ctx.Layout.Children) == 0 || ctx.Layout.Children[0].Shape == nil ||
			len(ctx.Layout.Children[0].Children) == 0 || ctx.Layout.Children[0].Children[0].Shape == nil {
			return
		}
		wellShape := ctx.Layout.Children[0].Children[0].Shape
		pressed := false
		focused := false
		if ctx.Window != nil {
			key := ctx.EffID(id)
			pressed = ctx.Window.IsPressed(key)
			focused = ctx.Window.IsFocus(key)
		}
		fill := baseFill
		if pressed {
			fill = pressedFill
		} else if hovered {
			fill = hoverFill
		}
		wellShape.Color = fill
		if focused {
			wellShape.ColorBorder = focusBorder
		} else {
			wellShape.ColorBorder = border
		}
	}
	// Hover is a static style so interior pointer moves stay idle and keep the
	// hand cursor without a pre-frame arrow reset. The hovered fill is painted
	// from the recorded hover target in AmendLayout.
	hover := gui.HoverStyle{}
	if !cfg.Disabled && cfg.OnClick != nil {
		hover.Cursor = gui.CursorPointingHand
	}
	return gui.Row(gui.ContainerCfg{
		ID: id, Focusable: !cfg.FocusDisabled, Disabled: cfg.Disabled, Invisible: cfg.Invisible,
		SizeBorder: gui.NoBorder, Padding: gui.NoPadding, VAlign: gui.VAlignMiddle,
		A11YRole: gui.AccessRoleCheckbox, A11YState: a11yState,
		A11YCfg:      gui.A11YCfg{A11YLabel: a11yLabel, A11YDescription: cfg.A11YDescription},
		ClickOnSpace: true, ClickOnEnter: true, OnClick: AppClickOnRelease(nil, cfg.OnClick), MinWidth: cfg.MinWidth,
		Hover: hover,
		AmendLayout: func(ctx gui.EventCtx) {
			if cfg.Disabled || cfg.OnClick == nil {
				return
			}
			hovered := ctx.Window != nil && ctx.Window.IsHovered(ctx.EffID(id))
			paint(ctx, hovered)
		},
		Content: content,
	})
}

// AppRadio renders the TorOS hardware radio: a recessed circular well with
// only a circular 1px blue outline and a circular darker left/top inset edge
// (no square backing), and a black selection circle that fills 85% of the
// well minus the shared 2px radius inset when selected.
func AppRadio(cfg gui.RadioCfg) gui.View {
	size := TorOSControlSize
	if cfg.Size.IsSet() && cfg.Size.Get(size) > 0 {
		size = cfg.Size.Get(size)
	}
	baseFill := TorOSControlWell
	if cfg.ColorUnselect.IsSet() {
		baseFill = cfg.ColorUnselect
	} else if cfg.ColorSelect.IsSet() {
		baseFill = cfg.ColorSelect
	}
	hoverFill := TorOSControlWellHover
	pressedFill := TorOSControlWellPressed
	border := TorOSControlBlue
	if cfg.Colors.Border.IsSet() {
		border = cfg.Colors.Border
	}
	focusBorder := TorOSAccent
	if cfg.Colors.BorderFocus.IsSet() {
		focusBorder = cfg.Colors.BorderFocus
	}
	hoverBorder := TorOSControlBlue
	if cfg.Colors.Hover.IsSet() {
		hoverBorder = cfg.Colors.Hover
	}
	pressedBorder := TorOSControlBlue
	if cfg.Colors.Click.IsSet() {
		pressedBorder = cfg.Colors.Click
	}
	var dotContent []gui.View
	if cfg.Selected {
		dotSize := size*TorOSRadioCircleRatio - 2*TorOSRadioInnerRadiusInset
		if dotSize < 2 {
			dotSize = 2
		}
		dotContent = []gui.View{gui.Circle(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: dotSize, Height: dotSize,
			Padding: gui.NoPadding, Color: TorOSControlMark, SizeBorder: gui.NoBorder,
		})}
	}
	innerSize := size - TorOSControlRecessWidth
	circle := gui.Circle(gui.ContainerCfg{
		Sizing: gui.FixedFixed, Width: innerSize, Height: innerSize,
		Padding: gui.NoPadding, Color: baseFill, SizeBorder: gui.BorderThin,
		ColorBorder: border, HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
		Content: dotContent,
	})
	// The recess backing is a circle, not a square column, so the radio
	// keeps only its circular inset border: the darker recess shows on the
	// left/top edge while the blue outline wraps the circular well.
	box := gui.Circle(gui.ContainerCfg{
		Sizing: gui.FixedFixed, Width: size, Height: size,
		Padding: gui.NewPadding(TorOSControlRecessWidth, 0, 0, TorOSControlRecessWidth),
		Color:   TorOSControlRecess, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
		Content: []gui.View{circle},
	})
	content := []gui.View{box}
	if cfg.Label != "" {
		labelStyle := cfg.TextStyleLabel
		if labelStyle == (gui.TextStyle{}) {
			labelStyle = gui.CurrentTheme().TextStyleBody
		}
		content = append(content, gui.Row(gui.ContainerCfg{
			Sizing: gui.FitFit, Padding: gui.NewPadding(0, 0, 0, 6), SizeBorder: gui.NoBorder,
			Content: []gui.View{gui.Text(gui.TextCfg{Text: cfg.Label, TextStyle: labelStyle})},
		}))
	}
	a11yState := gui.AccessStateNone
	if cfg.Selected {
		a11yState = gui.AccessStateSelected
	}
	a11yLabel := cfg.A11YLabel
	if a11yLabel == "" {
		a11yLabel = cfg.Label
	}
	id := cfg.ID
	paint := func(ctx gui.EventCtx, hovered bool) {
		if len(ctx.Layout.Children) == 0 || ctx.Layout.Children[0].Shape == nil ||
			len(ctx.Layout.Children[0].Children) == 0 || ctx.Layout.Children[0].Children[0].Shape == nil {
			return
		}
		circleShape := ctx.Layout.Children[0].Children[0].Shape
		pressed := false
		focused := false
		if ctx.Window != nil {
			key := ctx.EffID(id)
			pressed = ctx.Window.IsPressed(key)
			focused = ctx.Window.IsFocus(key)
		}
		color := border
		if pressed {
			color = pressedBorder
		} else if hovered {
			color = hoverBorder
		}
		if focused {
			color = focusBorder
		}
		fill := baseFill
		if pressed {
			fill = pressedFill
		} else if hovered {
			fill = hoverFill
		}
		circleShape.Color = fill
		circleShape.ColorBorder = color
	}
	// Static hover cursor plus hover fill from the recorded hover target keeps
	// interior moves idle (see AppCheckbox).
	hover := gui.HoverStyle{}
	if !cfg.Disabled && cfg.OnClick != nil {
		hover.Cursor = gui.CursorPointingHand
	}
	return gui.Row(gui.ContainerCfg{
		ID: id, Focusable: !cfg.FocusDisabled, Disabled: cfg.Disabled, Invisible: cfg.Invisible,
		SizeBorder: gui.NoBorder, Padding: gui.NoPadding, VAlign: gui.VAlignMiddle,
		A11YRole: gui.AccessRoleRadioButton, A11YState: a11yState,
		A11YCfg:      gui.A11YCfg{A11YLabel: a11yLabel, A11YDescription: cfg.A11YDescription},
		ClickOnSpace: true, ClickOnEnter: true, OnClick: AppClickOnRelease(nil, cfg.OnClick),
		Hover: hover,
		AmendLayout: func(ctx gui.EventCtx) {
			if cfg.Disabled || cfg.OnClick == nil {
				return
			}
			hovered := ctx.Window != nil && ctx.Window.IsHovered(ctx.EffID(id))
			paint(ctx, hovered)
		},
		Content: content,
	})
}

const (
	AppSwitchWidth          float32 = 34
	AppSwitchHeight         float32 = 20
	AppSwitchThumbInset     float32 = 2
	AppSwitchTransitionDur          = 180 * time.Millisecond
	AppSwitchStateNamespace         = "app-switch-state"
)

type AppSwitchState struct {
	displayed float32
	target    float32
}

// AppSwitchTrackColor interpolates the switch pill between its grey off face
// and black on face.
func AppSwitchTrackColor(v float32) gui.Color {
	if v <= 0 {
		return TorOSControlWell
	}
	if v >= 1 {
		return TorOSControlMark
	}
	lerp := func(a, b uint8) uint8 {
		if b >= a {
			return uint8(float32(a) + float32(b-a)*v + 0.5)
		}
		return uint8(float32(a) - float32(a-b)*v + 0.5)
	}
	return gui.RGBA(
		lerp(TorOSControlWell.R, TorOSControlMark.R),
		lerp(TorOSControlWell.G, TorOSControlMark.G),
		lerp(TorOSControlWell.B, TorOSControlMark.B),
		lerp(TorOSControlWell.A, TorOSControlMark.A),
	)
}

// AppSwitchTrackColorState applies hover/press feedback to the off track while
// leaving the black on track unchanged.
func AppSwitchTrackColorState(v float32, pressed, hovered bool) gui.Color {
	if v <= 0 {
		if pressed {
			return TorOSControlWellPressed
		}
		if hovered {
			return TorOSControlWellHover
		}
	}
	return AppSwitchTrackColor(v)
}

// AppSwitch renders the TorOS hardware switch: a recessed pill with a 1px
// blue inset outline, a darkened grey off track (hover/press darkened further),
// a black on track, and one light thumb in both states. The track color
// transitions when the state changes. Focus never adds an outline around the
// control.
func AppSwitch(cfg gui.SwitchCfg) gui.View {
	if cfg.ID == "" && !cfg.FocusDisabled {
		return gui.Switch(cfg)
	}
	return gui.ViewFunc(func(win *gui.Window) gui.View {
		width := AppSwitchWidth
		if cfg.Width.IsSet() && cfg.Width.Get(width) > 0 {
			width = cfg.Width.Get(width)
		}
		height := AppSwitchHeight
		if cfg.Height.IsSet() && cfg.Height.Get(height) > 0 {
			height = cfg.Height.Get(height)
		}
		target := float32(0)
		if cfg.Selected {
			target = 1
		}
		var state *AppSwitchState
		if win != nil {
			states := gui.StateMap[string, *AppSwitchState](win, AppSwitchStateNamespace, 64)
			key := win.EffID(cfg.ID)
			if existing, ok := states.Get(key); ok && existing != nil {
				state = existing
			} else {
				state = &AppSwitchState{displayed: target, target: target}
				states.Set(key, state)
			}
			if state.target != target {
				state.target = target
				if key != "" {
					tween := gui.NewTweenAnimation("app-switch-color:"+key, state.displayed, target,
						func(value float32, _ *gui.Window) {
							state.displayed = value
						})
					tween.Duration = AppSwitchTransitionDur
					win.AnimationAdd(tween)
				} else {
					state.displayed = target
				}
			}
		} else {
			state = &AppSwitchState{displayed: target, target: target}
		}

		radius := gui.RadiusPx(height / 2)
		thumbSize := height - TorOSControlRecessWidth - 2 - 2*AppSwitchThumbInset
		if thumbSize < 2 {
			thumbSize = 2
		}
		hAlign := gui.HAlignStart
		if cfg.Selected {
			hAlign = gui.HAlignEnd
		}
		pill := gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NewPadding(AppSwitchThumbInset, AppSwitchThumbInset, AppSwitchThumbInset, AppSwitchThumbInset),
			Color: AppSwitchTrackColor(state.displayed), ColorBorder: TorOSControlBlue,
			SizeBorder: gui.BorderThin, Radius: radius,
			HAlign: hAlign, VAlign: gui.VAlignMiddle,
			Content: []gui.View{gui.Circle(gui.ContainerCfg{
				Sizing: gui.FixedFixed, Width: thumbSize, Height: thumbSize,
				Padding: gui.NoPadding, Color: TorOSControlHover, SizeBorder: gui.NoBorder,
			})},
		})
		backing := gui.Row(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: width, Height: height,
			Padding: gui.NewPadding(TorOSControlRecessWidth, 0, 0, TorOSControlRecessWidth),
			Color:   TorOSControlRecess, SizeBorder: gui.NoBorder, Radius: radius,
			Content: []gui.View{pill},
		})
		content := []gui.View{backing}
		if cfg.Label != "" {
			labelStyle := cfg.TextStyleLabel
			if labelStyle == (gui.TextStyle{}) {
				labelStyle = gui.CurrentTheme().TextStyleBody
			}
			content = append(content, gui.Row(gui.ContainerCfg{
				Sizing: gui.FitFit, Padding: gui.NewPadding(0, 0, 0, 6), SizeBorder: gui.NoBorder,
				Content: []gui.View{gui.Text(gui.TextCfg{Text: cfg.Label, TextStyle: labelStyle})},
			}))
		}
		a11yState := gui.AccessStateNone
		if cfg.Selected {
			a11yState = gui.AccessStateChecked
		}
		a11yLabel := cfg.A11YLabel
		if a11yLabel == "" {
			a11yLabel = cfg.Label
		}
		paint := func(ctx gui.EventCtx, hovered bool) {
			if ctx.Layout == nil || ctx.Layout.Shape == nil || len(ctx.Layout.Children) == 0 ||
				ctx.Layout.Children[0].Shape == nil || len(ctx.Layout.Children[0].Children) == 0 ||
				ctx.Layout.Children[0].Children[0].Shape == nil {
				return
			}
			pressed := false
			if ctx.Window != nil {
				pressed = ctx.Window.IsPressed(ctx.EffID(cfg.ID))
			}
			pillShape := ctx.Layout.Children[0].Children[0].Shape
			pillShape.Color = AppSwitchTrackColorState(state.displayed, pressed, hovered)
		}
		// Static hover cursor plus hover fill from the recorded hover target
		// keeps interior moves idle (see AppCheckbox).
		hover := gui.HoverStyle{}
		if !cfg.Disabled && cfg.OnClick != nil {
			hover.Cursor = gui.CursorPointingHand
		}
		return gui.Row(gui.ContainerCfg{
			ID: cfg.ID, Focusable: !cfg.FocusDisabled, Disabled: cfg.Disabled, Invisible: cfg.Invisible,
			Sizing: gui.FitFit, Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
			VAlign: gui.VAlignMiddle, A11YRole: gui.AccessRoleSwitchToggle, A11YState: a11yState,
			A11YCfg:      gui.A11YCfg{A11YLabel: a11yLabel, A11YDescription: cfg.A11YDescription},
			ClickOnSpace: true, ClickOnEnter: true, OnClick: AppClickOnRelease(nil, cfg.OnClick),
			Hover: hover,
			AmendLayout: func(ctx gui.EventCtx) {
				if cfg.Disabled || cfg.OnClick == nil {
					return
				}
				hovered := ctx.Window != nil && ctx.Window.IsHovered(ctx.EffID(cfg.ID))
				paint(ctx, hovered)
			},
			Content: content,
		})
	})
}

// AppProgressBar applies the TorOS hardware bar treatment: a chunky grey
// track and squared light-blue hardware fill with the shared 2px maximum
// radius.
func AppProgressBar(cfg gui.ProgressBarCfg) gui.View {
	if !cfg.Color.IsSet() {
		cfg.Color = TorOSProgressTrack
	}
	if !cfg.ColorBar.IsSet() {
		cfg.ColorBar = TorOSProgressFill
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(1)
	}
	if cfg.Height == 0 {
		cfg.Height = 8
	}
	return gui.ProgressBar(cfg)
}

// AppSegmentedControlHeight is the shared height of the two-state segmented
// control track. Page heading bars use the same height so their edges align
// with the sidebar switcher.
const AppSegmentedControlHeight float32 = 28

// AppSegmentOption is one half of the shared two-state TorOS hardware
// segmented control.
type AppSegmentOption struct {
	ID             string
	Label          string
	Value          string
	Selected       bool
	BadgeID        string
	BadgeLabel     string
	BadgeA11YLabel string
}

type AppSegmentedControlConfig struct {
	ID        string
	A11YLabel string
	Width     float32
	// Fill stretches the track and its segments across the available width
	// instead of using the fixed 156-176px control width.
	Fill bool
	// Background sets the track fill. Zero uses TorOSPage so sidebar callers
	// can pass the lighter grey explicitly while other callers keep the
	// default.
	Background gui.Color
	Options    []AppSegmentOption
	Disabled   bool
	OnSelect   func(value string, ctx gui.EventCtx)
}

// AppSegmentedControl renders a quiet neutral toggle track. The selected
// segment uses the shared white default button style; inactive segments stay
// flat and pick up the standard light-control hover/press fill. Callers may
// override the track background while keeping the shared border and segment
// styling.
func AppSegmentedControl(cfg AppSegmentedControlConfig) gui.View {
	width := cfg.Width
	if !cfg.Fill {
		if width <= 0 {
			width = 164
		}
		if width < 156 {
			width = 156
		}
		if width > 176 {
			width = 176
		}
	}
	sidebar := AppIsSidebarTheme()
	height := AppSegmentedControlHeight
	const inset float32 = 2
	segmentWidth := (width - 2*inset) / 2
	segmentHeight := height - 2*inset

	segments := make([]gui.View, 0, len(cfg.Options))
	for _, option := range cfg.Options {
		option := option
		labelStyle := gui.CurrentTheme().TextStyleBody
		labelStyle.Color = TorOSMenuInk
		if sidebar {
			labelStyle.Color = TorOSSidebarInk
		}
		labelStyle.Size = 12
		if option.Selected {
			labelStyle = labelStyle.Bold()
		}
		label := gui.Text(gui.TextCfg{
			Text: option.Label, TextStyle: labelStyle, Sizing: gui.FitFit,
		})
		labelContent := []gui.View{label}
		if option.BadgeID != "" && option.BadgeLabel != "" {
			badge := gui.BadgeCfg{
				Label: option.BadgeLabel, TextStyle: gui.TextStyle{Size: 10},
				Padding: gui.NewPadding(0, 4, 0, 4),
				A11YCfg: gui.A11YCfg{A11YLabel: option.BadgeA11YLabel},
			}
			if sidebar {
				badge.TextStyle.Color = TorOSSidebarInk
				badge.Color = gui.ColorTransparent
				badge.Padding = gui.NewPadding(0, 2, 0, 2)
			}
			labelContent = append(labelContent, gui.Row(gui.ContainerCfg{
				ID: option.BadgeID, Sizing: gui.FitFit, Padding: gui.NoPadding,
				VAlign:  gui.VAlignMiddle,
				Content: []gui.View{gui.Badge(badge)},
			}))
		}
		a11yState := gui.AccessStateNone
		if option.Selected {
			a11yState = gui.AccessStateSelected
		}
		onClick := func(ctx gui.EventCtx) {
			if cfg.Disabled || cfg.OnSelect == nil {
				ctx.Consume()
				return
			}
			if option.Selected {
				ctx.Consume()
				return
			}
			cfg.OnSelect(option.Value, ctx)
			ctx.Consume()
		}
		buttonCfg := gui.ButtonCfg{
			ID: option.ID, A11YCfg: gui.A11YCfg{A11YLabel: option.Label},
			A11YRole: gui.AccessRoleRadioButton, A11YState: a11yState,
			FocusDisabled: true, Disabled: cfg.Disabled,
			Height:  segmentHeight,
			Padding: gui.NoPadding, Radius: gui.RadiusPx(AppButtonCornerRadius),
			HAlign: gui.Some(gui.HAlignCenter), VAlign: gui.Some(gui.VAlignMiddle),
			Content: []gui.View{gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFill, Padding: gui.NoPadding,
				Spacing: gui.SpacingPx(4),
				HAlign:  gui.HAlignCenter, VAlign: gui.VAlignMiddle,
				Content: labelContent,
			})},
			OnClick: onClick,
		}
		if cfg.Fill {
			buttonCfg.Sizing = gui.FillFixed
		} else {
			buttonCfg.Sizing = gui.FixedFixed
			buttonCfg.Width = segmentWidth
		}
		var segment gui.View
		if option.Selected {
			buttonCfg.Variant = gui.ButtonSecondary
			buttonCfg.Shadow = AppNoShadow
			segment = AppButton(buttonCfg)
		} else {
			buttonCfg.Colors = gui.ColorSet{
				Base: gui.ColorTransparent, Hover: TorOSControlHover, Click: TorOSActive,
				Focus: gui.ColorTransparent, Border: gui.ColorTransparent,
				BorderFocus: gui.ColorTransparent,
			}
			segment = AppFlatButton(buttonCfg)
		}
		segments = append(segments, segment)
	}

	trackColor := cfg.Background
	if !trackColor.IsSet() {
		trackColor = TorOSPage
	}
	trackCfg := gui.ContainerCfg{
		ID: cfg.ID, Height: height,
		Padding: gui.NewPadding(inset, inset, inset, inset), Spacing: gui.NoSpacing,
		VAlign: gui.VAlignMiddle, Color: trackColor,
		SizeBorder: gui.BorderThin, ColorBorder: TorOSControlBorder,
		Radius:    gui.RadiusPx(AppButtonCornerRadius),
		Focusable: !cfg.Disabled, Disabled: cfg.Disabled,
		A11YRole: gui.AccessRoleRadioGroup, A11YCfg: gui.A11YCfg{A11YLabel: cfg.A11YLabel},
		OnKeyDown: func(ctx gui.EventCtx) {
			if cfg.Disabled || cfg.OnSelect == nil || ctx.Event == nil || len(cfg.Options) == 0 {
				return
			}
			index := -1
			for i, option := range cfg.Options {
				if option.Selected {
					index = i
					break
				}
			}
			next := index
			switch ctx.Event.KeyCode {
			case gui.KeyLeft, gui.KeyUp:
				if next < 0 {
					next = 0
				} else {
					next = (next - 1 + len(cfg.Options)) % len(cfg.Options)
				}
			case gui.KeyRight, gui.KeyDown:
				if next < 0 {
					next = 0
				} else {
					next = (next + 1) % len(cfg.Options)
				}
			case gui.KeyHome:
				next = 0
			case gui.KeyEnd:
				next = len(cfg.Options) - 1
			default:
				return
			}
			if next >= 0 && next < len(cfg.Options) && next != index {
				cfg.OnSelect(cfg.Options[next].Value, ctx)
			}
			ctx.Consume()
		},
		AmendLayout: func(ctx gui.EventCtx) {
			if cfg.Disabled || ctx.Window == nil || ctx.Layout == nil || ctx.Layout.Shape == nil {
				return
			}
			if ctx.Window.IsFocus(ctx.EffID(cfg.ID)) {
				ctx.Layout.Shape.ColorBorder = TorOSAccent
			}
		},
		Content: segments,
	}
	if cfg.Fill {
		trackCfg.Sizing = gui.FillFixed
	} else {
		trackCfg.Sizing = gui.FixedFixed
		trackCfg.Width = width
	}
	return gui.Row(trackCfg)
}
