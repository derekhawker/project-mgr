package widgets

import "github.com/go-gui-org/go-gui/gui"

// AppInput applies the TorOS input treatment: a white field with a thin
// blue-grey outline, crisp 2px corners, and a darker recessed left/top
// border. Callers keep their own IDs, labels, sizing, validation, and
// handlers.
func AppInput(cfg gui.InputCfg) gui.View {
	view, _ := AppInputWithScrollState(cfg)
	return view
}

// AppInputWithScrollState builds the shared input and returns the scrollbar
// overlay state wired into its frame. Tests use the returned state to verify
// the live AmendLayout/render path populates the overlay.
func AppInputWithScrollState(cfg gui.InputCfg) (gui.View, *AppInputScrollbarState) {
	label := cfg.Label
	explicitLabelColor := cfg.TextStyle.Color
	cfg.Label = ""
	if cfg.A11YLabel == "" && label != "" {
		cfg.A11YLabel = label
	}
	origSizing := cfg.Sizing
	widthFill := origSizing.IsSet() && origSizing.Width == gui.SizingFill
	heightFill := origSizing.IsSet() && origSizing.Height == gui.SizingFill
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(AppButtonCornerRadius)
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gui.BorderThin
	}
	if !cfg.Color.IsSet() && !cfg.Colors.Base.IsSet() {
		cfg.Colors.Base = TorOSInputFill
	}
	if !cfg.Colors.Hover.IsSet() {
		cfg.Colors.Hover = TorOSInputFill
	}
	if !cfg.Colors.Click.IsSet() {
		cfg.Colors.Click = TorOSInputFill
	}
	if !cfg.Colors.Focus.IsSet() {
		cfg.Colors.Focus = TorOSInputFill
	}
	if !cfg.Colors.Border.IsSet() {
		cfg.Colors.Border = TorOSInputBorder
	}
	if !cfg.Colors.BorderFocus.IsSet() {
		cfg.Colors.BorderFocus = TorOSAccent
	}
	// Inputs stay white inside sidebars, so their text and placeholder
	// must stay dark ink explicitly instead of inheriting the sidebar's light
	// text roles. Outside that scope, keep the normal theme roles untouched.
	if AppIsSidebarTheme() {
		explicitTextColor := cfg.TextStyle.Color
		explicitPlaceholderColor := cfg.PlaceholderStyle.Color
		textStyle := cfg.TextStyle
		if textStyle == (gui.TextStyle{}) {
			textStyle = gui.CurrentTheme().TextStyleBody
		}
		if !explicitTextColor.IsSet() {
			textStyle.Color = TorOSText
		}
		cfg.TextStyle = textStyle
		placeholderStyle := cfg.PlaceholderStyle
		if placeholderStyle == (gui.TextStyle{}) {
			placeholderStyle = textStyle
		}
		if !explicitPlaceholderColor.IsSet() {
			placeholderStyle.Color = TorOSInputPlaceholder
		}
		cfg.PlaceholderStyle = placeholderStyle
	}
	if widthFill || heightFill {
		if heightFill {
			cfg.Sizing = gui.FillFill
		} else {
			cfg.Sizing = gui.FillFit
		}
	} else {
		cfg.Sizing = gui.FitFit
	}
	var field gui.View
	var scrollOverlay *AppInputScrollbarState
	if cfg.Scrollable {
		scrollTheme := AppInputScrollTheme
		if AppIsSidebarTheme() {
			scrollTheme = AppSidebarInputScrollTheme
		}
		// The stock Input scrollbar overlays the field text, so reserve its
		// trailing thickness inside the field padding. The bars meet at the
		// corner because the horizontal bar stops at the right padding and the
		// vertical bar stops at the bottom padding, so both trailing insets are
		// normalized to exactly the bar thickness; larger trailing space belongs
		// outside the field.
		padding := cfg.Padding
		if !padding.IsSet() {
			padding = gui.NewPadding(5, TorOSScrollbarSize, TorOSScrollbarSize, 10)
		}
		padding.Right = TorOSScrollbarSize
		padding.Bottom = TorOSScrollbarSize
		cfg.Padding = padding
		inputCfg := cfg
		field = gui.Themed(scrollTheme, func(*gui.Window) gui.View {
			return gui.Input(inputCfg)
		})
		scrollOverlay = &AppInputScrollbarState{}
	} else {
		field = gui.Input(cfg)
	}
	frameSizing := gui.FitFit
	if widthFill {
		frameSizing = gui.FillFit
	}
	if heightFill && label == "" {
		frameSizing = gui.FillFill
	}
	frameCfg := gui.ContainerCfg{
		Sizing: frameSizing, Padding: gui.NewPadding(1, 0, 0, 1), Spacing: gui.SpacingPx(0),
		Color: TorOSInputRecess, Radius: gui.RadiusPx(AppButtonCornerRadius),
		SizeBorder: gui.NoBorder, Content: []gui.View{field},
	}
	var frame gui.View
	if cfg.Scrollable {
		overlayID := ""
		if cfg.ID != "" {
			overlayID = cfg.ID + "-scrollbar-overlay"
		}
		overlay := gui.DrawCanvas(gui.DrawCanvasCfg{
			ID: overlayID, Sizing: gui.FillFill, Padding: gui.NoPadding,
			AlwaysRedraw: true, Clip: true,
			OnDraw: func(dc *gui.DrawContext) {
				AppDrawInputScrollbars(dc, scrollOverlay)
			},
		})
		frameCfg.Content = []gui.View{field, overlay}
		frameCfg.AmendLayout = func(ctx gui.EventCtx) {
			AppSyncInputScrollbarOverlay(ctx, scrollOverlay)
		}
		frame = gui.Stack(frameCfg)
	} else {
		frame = gui.Column(frameCfg)
	}
	if label == "" {
		return frame, scrollOverlay
	}
	labelStyle := gui.CurrentTheme().TextStyleLabel
	if explicitLabelColor.IsSet() {
		labelStyle.Color = explicitLabelColor
	}
	outerSizing := gui.FitFit
	if widthFill {
		outerSizing = gui.FillFit
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: outerSizing, Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
		HAlign: gui.HAlignStart, Spacing: gui.SpacingSmall,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: label, TextStyle: labelStyle}),
			frame,
		},
	}), scrollOverlay
}
