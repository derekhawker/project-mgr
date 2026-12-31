package ui

import "github.com/go-gui-org/go-gui/gui"

// appInput applies the TorOS input treatment: a white field with a thin
// blue-grey outline, crisp 2px corners, and a darker recessed left/top
// border. Callers keep their own IDs, labels, sizing, validation, and
// handlers.
func appInput(cfg gui.InputCfg) gui.View {
	label := cfg.Label
	cfg.Label = ""
	if cfg.A11YLabel == "" && label != "" {
		cfg.A11YLabel = label
	}
	origSizing := cfg.Sizing
	widthFill := origSizing.IsSet() && origSizing.Width == gui.SizingFill
	heightFill := origSizing.IsSet() && origSizing.Height == gui.SizingFill
	if !cfg.Radius.IsSet() {
		cfg.Radius = gui.RadiusPx(appButtonCornerRadius)
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gui.BorderThin
	}
	if !cfg.Color.IsSet() && !cfg.Colors.Base.IsSet() {
		cfg.Colors.Base = torOSInputFill
	}
	if !cfg.Colors.Hover.IsSet() {
		cfg.Colors.Hover = torOSInputHover
	}
	if !cfg.Colors.Click.IsSet() {
		cfg.Colors.Click = torOSInputPressed
	}
	if !cfg.Colors.Focus.IsSet() {
		cfg.Colors.Focus = torOSInputFill
	}
	if !cfg.Colors.Border.IsSet() {
		cfg.Colors.Border = torOSInputBorder
	}
	if !cfg.Colors.BorderFocus.IsSet() {
		cfg.Colors.BorderFocus = torOSAccent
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
	field := gui.Input(cfg)
	frameSizing := gui.FitFit
	if widthFill {
		frameSizing = gui.FillFit
	}
	if heightFill && label == "" {
		frameSizing = gui.FillFill
	}
	frame := gui.Column(gui.ContainerCfg{
		Sizing: frameSizing, Padding: gui.NewPadding(1, 0, 0, 1), Spacing: gui.SpacingPx(0),
		Color: torOSInputRecess, Radius: gui.RadiusPx(appButtonCornerRadius),
		SizeBorder: gui.NoBorder, Content: []gui.View{field},
	})
	if label == "" {
		return frame
	}
	labelStyle := gui.CurrentTheme().TextStyleLabel
	if cfg.TextStyle.Color.IsSet() {
		labelStyle.Color = cfg.TextStyle.Color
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
	})
}
