package main

import (
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func layoutFirstSVGShape(layout *gui.Layout) *gui.Shape {
	if layout == nil {
		return nil
	}
	if layout.Shape != nil && strings.Contains(layout.Shape.Resource, "<svg") {
		return layout.Shape
	}
	for index := range layout.Children {
		if shape := layoutFirstSVGShape(&layout.Children[index]); shape != nil {
			return shape
		}
	}
	return nil
}

func assertIconTint(t *testing.T, layout *gui.Layout, labelColor gui.Color, name string) {
	t.Helper()
	icon := layoutFirstSVGShape(layout)
	if icon == nil {
		t.Fatalf("%s: icon SVG missing", name)
	}
	want := labelColor.WithOpacity(appButtonIconOpacity)
	if !icon.Color.IsSet() {
		t.Fatalf("%s: icon tint unset; create menu SVG would render with its magenta currentColor sentinel", name)
	}
	if icon.Color.R != want.R || icon.Color.G != want.G || icon.Color.B != want.B || icon.Color.A != want.A {
		t.Fatalf("%s: icon tint = %+v, want %+v (label %+v at %.2f opacity)",
			name, icon.Color, want, labelColor, appButtonIconOpacity)
	}
	if icon.Color.A >= labelColor.A {
		t.Fatalf("%s: icon alpha %d should be lighter than label alpha %d", name, icon.Color.A, labelColor.A)
	}
}

func TestIconButtonsTintIconsFromVariantAtLowerOpacity(t *testing.T) {
	theme := gui.CurrentTheme()
	cases := []struct {
		name      string
		variant   gui.ButtonVariant
		labelTint gui.Color
	}{
		{"secondary", gui.ButtonSecondary, theme.TextStyleDef.Color},
		{"ghost", gui.ButtonGhost, theme.TextStyleDef.Color},
		{"primary", gui.ButtonPrimary, theme.ColorTextOnAccent},
		{"danger", gui.ButtonDanger, theme.ColorTextOnAccent},
	}
	for _, tc := range cases {
		t.Run(tc.name+"/icon-only", func(t *testing.T) {
			w := gui.NewTestWindow(t, gui.WindowCfg{
				Width: 400, Height: 200,
				OnInit: func(w *gui.Window) {
					w.SetView(func(*gui.Window) gui.View {
						return appIconButton(appIconButtonConfig{
							ID: "icon-only", Icon: "plus", A11YLabel: "Test action", Variant: tc.variant,
						})
					})
				},
			})
			w.SetSvgParser(featureSVGParser{})
			assertIconTint(t, w.TestRender(nil), tc.labelTint, tc.name)
		})
		t.Run(tc.name+"/labeled", func(t *testing.T) {
			w := gui.NewTestWindow(t, gui.WindowCfg{
				Width: 400, Height: 200,
				OnInit: func(w *gui.Window) {
					w.SetView(func(*gui.Window) gui.View {
						return appLabeledIconButton(appLabeledIconButtonConfig{
							ID: "labeled", Label: "Test action", Icon: "trash", Variant: tc.variant,
						})
					})
				},
			})
			w.SetSvgParser(featureSVGParser{})
			assertIconTint(t, w.TestRender(nil), tc.labelTint, tc.name)
		})
	}
}
