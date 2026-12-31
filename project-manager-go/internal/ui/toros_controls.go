package ui

import (
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	torOSControlSize           float32 = 14
	torOSControlRecessWidth    float32 = 1
	torOSRadioCircleRatio      float32 = 0.85
	torOSRadioInnerRadiusInset float32 = 2
	torOSCheckboxXSvg                  = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="square"><path d="M2.5 2.5 L7.5 7.5 M7.5 2.5 L2.5 7.5"/></svg>`
)

// appCheckbox renders the TorOS hardware checkbox: a recessed light-grey
// square well with a darker left/top edge, a 1px blue outline, and a crisp
// 2px black X when selected. Callers keep their own IDs, labels, and handlers.
func appCheckbox(cfg gui.CheckboxCfg) gui.View {
	size := torOSControlSize
	if cfg.Size.IsSet() && cfg.Size.Get(size) > 0 {
		size = cfg.Size.Get(size)
	}
	baseFill := torOSControlWell
	if cfg.ColorSelect.IsSet() {
		baseFill = cfg.ColorSelect
	} else if cfg.Colors.Base.IsSet() {
		baseFill = cfg.Colors.Base
	}
	hoverFill := torOSControlWellHover
	if cfg.Colors.Hover.IsSet() {
		hoverFill = cfg.Colors.Hover
	}
	pressedFill := torOSControlWellPressed
	if cfg.Colors.Click.IsSet() {
		pressedFill = cfg.Colors.Click
	}
	border := torOSControlBlue
	if cfg.Colors.Border.IsSet() {
		border = cfg.Colors.Border
	}
	focusBorder := torOSControlBlue
	if cfg.Colors.BorderFocus.IsSet() {
		focusBorder = cfg.Colors.BorderFocus
	}
	var markContent []gui.View
	if cfg.Selected {
		markContent = []gui.View{gui.Icon(gui.IconCfg{SvgData: torOSCheckboxXSvg, Size: 10, Color: torOSControlMark})}
	}
	well := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Color: baseFill,
		SizeBorder: gui.BorderThin, ColorBorder: border, Radius: gui.NoRadius,
		HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle, Content: markContent,
	})
	box := gui.Column(gui.ContainerCfg{
		Sizing: gui.FixedFixed, Width: size, Height: size,
		Padding: gui.NewPadding(torOSControlRecessWidth, 0, 0, torOSControlRecessWidth),
		Color:   torOSControlRecess, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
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
	return gui.Row(gui.ContainerCfg{
		ID: id, Focusable: !cfg.FocusDisabled, Disabled: cfg.Disabled, Invisible: cfg.Invisible,
		SizeBorder: gui.NoBorder, Padding: gui.NoPadding, VAlign: gui.VAlignMiddle,
		A11YRole: gui.AccessRoleCheckbox, A11YState: a11yState,
		A11YCfg:      gui.A11YCfg{A11YLabel: a11yLabel, A11YDescription: cfg.A11YDescription},
		ClickOnSpace: true, ClickOnEnter: true, OnClick: appClickOnRelease(nil, cfg.OnClick), MinWidth: cfg.MinWidth,
		OnHover: func(ctx gui.EventCtx) {
			if cfg.Disabled || cfg.OnClick == nil {
				return
			}
			if ctx.Window != nil {
				ctx.Window.SetMouseCursorPointingHand()
			}
			paint(ctx, true)
		},
		AmendLayout: func(ctx gui.EventCtx) {
			if cfg.Disabled || cfg.OnClick == nil {
				return
			}
			paint(ctx, false)
		},
		Content: content,
	})
}

// appRadio renders the TorOS hardware radio: a recessed circular well with
// only a circular 1px blue outline and a circular darker left/top inset edge
// (no square backing), and a black selection circle that fills 85% of the
// well minus the shared 2px radius inset when selected.
func appRadio(cfg gui.RadioCfg) gui.View {
	size := torOSControlSize
	if cfg.Size.IsSet() && cfg.Size.Get(size) > 0 {
		size = cfg.Size.Get(size)
	}
	baseFill := torOSControlWell
	if cfg.ColorUnselect.IsSet() {
		baseFill = cfg.ColorUnselect
	} else if cfg.ColorSelect.IsSet() {
		baseFill = cfg.ColorSelect
	}
	border := torOSControlBlue
	if cfg.Colors.Border.IsSet() {
		border = cfg.Colors.Border
	}
	focusBorder := torOSAccent
	if cfg.Colors.BorderFocus.IsSet() {
		focusBorder = cfg.Colors.BorderFocus
	}
	hoverBorder := torOSControlBlue
	if cfg.Colors.Hover.IsSet() {
		hoverBorder = cfg.Colors.Hover
	}
	pressedBorder := torOSControlBlue
	if cfg.Colors.Click.IsSet() {
		pressedBorder = cfg.Colors.Click
	}
	var dotContent []gui.View
	if cfg.Selected {
		dotSize := size*torOSRadioCircleRatio - 2*torOSRadioInnerRadiusInset
		if dotSize < 2 {
			dotSize = 2
		}
		dotContent = []gui.View{gui.Circle(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: dotSize, Height: dotSize,
			Padding: gui.NoPadding, Color: torOSControlMark, SizeBorder: gui.NoBorder,
		})}
	}
	innerSize := size - torOSControlRecessWidth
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
		Padding: gui.NewPadding(torOSControlRecessWidth, 0, 0, torOSControlRecessWidth),
		Color:   torOSControlRecess, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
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
		circleShape.Color = baseFill
		circleShape.ColorBorder = color
	}
	return gui.Row(gui.ContainerCfg{
		ID: id, Focusable: !cfg.FocusDisabled, Disabled: cfg.Disabled, Invisible: cfg.Invisible,
		SizeBorder: gui.NoBorder, Padding: gui.NoPadding, VAlign: gui.VAlignMiddle,
		A11YRole: gui.AccessRoleRadioButton, A11YState: a11yState,
		A11YCfg:      gui.A11YCfg{A11YLabel: a11yLabel, A11YDescription: cfg.A11YDescription},
		ClickOnSpace: true, ClickOnEnter: true, OnClick: appClickOnRelease(nil, cfg.OnClick),
		OnHover: func(ctx gui.EventCtx) {
			if cfg.Disabled || cfg.OnClick == nil {
				return
			}
			if ctx.Window != nil {
				ctx.Window.SetMouseCursorPointingHand()
			}
			paint(ctx, true)
		},
		AmendLayout: func(ctx gui.EventCtx) {
			if cfg.Disabled || cfg.OnClick == nil {
				return
			}
			paint(ctx, false)
		},
		Content: content,
	})
}

const (
	appSwitchWidth          float32 = 34
	appSwitchHeight         float32 = 20
	appSwitchThumbInset     float32 = 2
	appSwitchTransitionDur          = 180 * time.Millisecond
	appSwitchStateNamespace         = "app-switch-state"
)

type appSwitchState struct {
	displayed float32
	target    float32
}

// appSwitchTrackColor interpolates the switch pill between its grey off face
// and black on face.
func appSwitchTrackColor(v float32) gui.Color {
	if v <= 0 {
		return torOSControlWell
	}
	if v >= 1 {
		return torOSControlMark
	}
	lerp := func(a, b uint8) uint8 {
		if b >= a {
			return uint8(float32(a) + float32(b-a)*v + 0.5)
		}
		return uint8(float32(a) - float32(a-b)*v + 0.5)
	}
	return gui.RGBA(
		lerp(torOSControlWell.R, torOSControlMark.R),
		lerp(torOSControlWell.G, torOSControlMark.G),
		lerp(torOSControlWell.B, torOSControlMark.B),
		lerp(torOSControlWell.A, torOSControlMark.A),
	)
}

// appSwitch renders the TorOS hardware switch: a recessed pill with a 1px
// blue inset outline, a grey off track, a black on track, and one white thumb
// in both states. The track color transitions when the state changes. Focus
// never adds an outline around the control.
func appSwitch(cfg gui.SwitchCfg) gui.View {
	if cfg.ID == "" && !cfg.FocusDisabled {
		return gui.Switch(cfg)
	}
	return gui.ViewFunc(func(win *gui.Window) gui.View {
		width := appSwitchWidth
		if cfg.Width.IsSet() && cfg.Width.Get(width) > 0 {
			width = cfg.Width.Get(width)
		}
		height := appSwitchHeight
		if cfg.Height.IsSet() && cfg.Height.Get(height) > 0 {
			height = cfg.Height.Get(height)
		}
		target := float32(0)
		if cfg.Selected {
			target = 1
		}
		var state *appSwitchState
		if win != nil {
			states := gui.StateMap[string, *appSwitchState](win, appSwitchStateNamespace, 64)
			key := win.EffID(cfg.ID)
			if existing, ok := states.Get(key); ok && existing != nil {
				state = existing
			} else {
				state = &appSwitchState{displayed: target, target: target}
				states.Set(key, state)
			}
			if state.target != target {
				state.target = target
				if key != "" {
					tween := gui.NewTweenAnimation("app-switch-color:"+key, state.displayed, target,
						func(value float32, _ *gui.Window) {
							state.displayed = value
						})
					tween.Duration = appSwitchTransitionDur
					win.AnimationAdd(tween)
				} else {
					state.displayed = target
				}
			}
		} else {
			state = &appSwitchState{displayed: target, target: target}
		}

		radius := gui.RadiusPx(height / 2)
		thumbSize := height - torOSControlRecessWidth - 2 - 2*appSwitchThumbInset
		if thumbSize < 2 {
			thumbSize = 2
		}
		hAlign := gui.HAlignStart
		if cfg.Selected {
			hAlign = gui.HAlignEnd
		}
		pill := gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NewPadding(appSwitchThumbInset, appSwitchThumbInset, appSwitchThumbInset, appSwitchThumbInset),
			Color: appSwitchTrackColor(state.displayed), ColorBorder: torOSControlBlue,
			SizeBorder: gui.BorderThin, Radius: radius,
			HAlign: hAlign, VAlign: gui.VAlignMiddle,
			Content: []gui.View{gui.Circle(gui.ContainerCfg{
				Sizing: gui.FixedFixed, Width: thumbSize, Height: thumbSize,
				Padding: gui.NoPadding, Color: torOSPage, SizeBorder: gui.NoBorder,
			})},
		})
		backing := gui.Row(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: width, Height: height,
			Padding: gui.NewPadding(torOSControlRecessWidth, 0, 0, torOSControlRecessWidth),
			Color:   torOSControlRecess, SizeBorder: gui.NoBorder, Radius: radius,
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
		return gui.Row(gui.ContainerCfg{
			ID: cfg.ID, Focusable: !cfg.FocusDisabled, Disabled: cfg.Disabled, Invisible: cfg.Invisible,
			Sizing: gui.FitFit, Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
			VAlign: gui.VAlignMiddle, A11YRole: gui.AccessRoleSwitchToggle, A11YState: a11yState,
			A11YCfg:      gui.A11YCfg{A11YLabel: a11yLabel, A11YDescription: cfg.A11YDescription},
			ClickOnSpace: true, ClickOnEnter: true, OnClick: appClickOnRelease(nil, cfg.OnClick),
			OnHover: func(ctx gui.EventCtx) {
				if cfg.Disabled || cfg.OnClick == nil || ctx.Window == nil {
					return
				}
				ctx.Window.SetMouseCursorPointingHand()
			},
			AmendLayout: func(ctx gui.EventCtx) {
				if ctx.Layout == nil || ctx.Layout.Shape == nil || len(ctx.Layout.Children) == 0 ||
					ctx.Layout.Children[0].Shape == nil || len(ctx.Layout.Children[0].Children) == 0 ||
					ctx.Layout.Children[0].Children[0].Shape == nil {
					return
				}
				pillShape := ctx.Layout.Children[0].Children[0].Shape
				pillShape.Color = appSwitchTrackColor(state.displayed)
			},
			Content: content,
		})
	})
}

// appProgressBar applies the TorOS hardware bar treatment: a chunky grey
// track and squared light-blue hardware fill with the shared 2px maximum
// radius.
func appProgressBar(cfg gui.ProgressBarCfg) gui.View {
	if !cfg.Color.IsSet() {
		cfg.Color = torOSProgressTrack
	}
	if !cfg.ColorBar.IsSet() {
		cfg.ColorBar = torOSProgressFill
	}
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(1)
	}
	if cfg.Height == 0 {
		cfg.Height = 8
	}
	return gui.ProgressBar(cfg)
}

// appSegmentOption is one half of the shared two-state TorOS hardware
// segmented control.
type appSegmentOption struct {
	ID       string
	Label    string
	Value    string
	Selected bool
}

type appSegmentedControlConfig struct {
	ID        string
	A11YLabel string
	Width     float32
	Options   []appSegmentOption
	Disabled  bool
	OnSelect  func(value string, ctx gui.EventCtx)
}

// appSegmentedControl renders the TorOS recessed hardware selector: a
// #DDDDDD track with a dark top/left recess, white bottom/right highlight,
// 2px inner inset, and a raised light-blue selected segment with a white
// top/left highlight and dark-blue bottom/right bevel. Labels stay stationary
// and reserve their width in both states.
func appSegmentedControl(cfg appSegmentedControlConfig) gui.View {
	width := cfg.Width
	if width <= 0 {
		width = 164
	}
	if width < 156 {
		width = 156
	}
	if width > 176 {
		width = 176
	}
	const height float32 = 28
	const inset float32 = 2
	segmentWidth := (width - 2*inset) / 2
	segmentHeight := height - 2*inset

	segments := make([]gui.View, 0, len(cfg.Options))
	for _, option := range cfg.Options {
		option := option
		labelStyle := gui.CurrentTheme().TextStyleBody
		labelStyle.Color = torOSMenuInk
		labelStyle.Size = 12
		if option.Selected {
			labelStyle = labelStyle.Bold()
		}
		label := gui.Text(gui.TextCfg{
			Text: option.Label, TextStyle: labelStyle, Sizing: gui.FitFit,
		})
		var face gui.View
		if option.Selected {
			face = gui.Column(gui.ContainerCfg{
				Sizing: gui.FillFill, Padding: gui.NewPadding(0, 2, 2, 0),
				Color: torOSPrimaryBorder, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
				Content: []gui.View{gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFill, Padding: gui.NewPadding(1, 0, 0, 1),
					Color: gui.White, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
					Content: []gui.View{gui.Row(gui.ContainerCfg{
						Sizing: gui.FillFill, Padding: gui.NoPadding, Color: torOSPrimaryFace,
						SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
						HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
						Content: []gui.View{label},
					})},
				})},
			})
		} else {
			face = gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFill, Padding: gui.NoPadding, Color: gui.ColorTransparent,
				SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
				HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
				Content: []gui.View{label},
			})
		}
		a11yState := gui.AccessStateNone
		if option.Selected {
			a11yState = gui.AccessStateSelected
		}
		colors := gui.ColorSet{
			Base: gui.ColorTransparent, Hover: torOSRailHover, Click: torOSActive, Focus: gui.ColorTransparent,
			Border: gui.ColorTransparent, BorderFocus: gui.ColorTransparent,
		}
		if option.Selected {
			colors.Hover = gui.ColorTransparent
			colors.Click = gui.ColorTransparent
			colors.Focus = gui.ColorTransparent
		}
		segment := gui.Button(gui.ButtonCfg{
			ID: option.ID, A11YCfg: gui.A11YCfg{A11YLabel: option.Label},
			A11YRole: gui.AccessRoleRadioButton, A11YState: a11yState,
			Variant: gui.ButtonGhost, FocusDisabled: true, Disabled: cfg.Disabled,
			Sizing: gui.FixedFixed, Width: segmentWidth, Height: segmentHeight,
			Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			Colors: colors, Content: []gui.View{face},
			OnClick: appClickOnRelease(nil, func(ctx gui.EventCtx) {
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
			}),
		})
		segments = append(segments, segment)
	}

	track := gui.Row(gui.ContainerCfg{
		ID: cfg.ID, Sizing: gui.FixedFixed, Width: width, Height: height,
		Padding: gui.NoPadding, Spacing: gui.NoSpacing, VAlign: gui.VAlignMiddle,
		Color: gui.White, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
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
				ctx.Layout.Shape.ColorBorder = torOSAccent
				ctx.Layout.Shape.SizeBorder = 1
			}
		},
		Content: []gui.View{gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NewPadding(0, 1, 1, 0),
			Color: gui.White, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			Content: []gui.View{gui.Column(gui.ContainerCfg{
				Sizing: gui.FillFill, Padding: gui.NewPadding(1, 0, 0, 1),
				Color: torOSControlRecess, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
				Content: []gui.View{gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFill, Padding: gui.NewPadding(1, 1, 1, 1),
					Color: torOSControlWell, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
					Content: []gui.View{gui.Row(gui.ContainerCfg{
						Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.NoSpacing,
						SizeBorder: gui.NoBorder, Content: segments,
					})},
				})},
			})},
		})},
	})
	return track
}
