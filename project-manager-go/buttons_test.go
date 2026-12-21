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

func TestAppButtonCfgAdds3DChromeToActionVariantsOnly(t *testing.T) {
	for _, variant := range []gui.ButtonVariant{gui.ButtonSecondary, gui.ButtonPrimary, gui.ButtonDanger} {
		got := appButtonCfg(gui.ButtonCfg{ID: "action", Label: "Action", Variant: variant})
		if !got.SizeBorder.IsSet() || got.SizeBorder.Or(0) != appButtonEdgeWidth {
			t.Fatalf("variant %v border = %v, want %.0f px", variant, got.SizeBorder, appButtonEdgeWidth)
		}
		if !got.Radius.IsSet() || got.Radius.Or(0) != appButtonCornerRadius {
			t.Fatalf("variant %v radius = %v, want %.0f px", variant, got.Radius, appButtonCornerRadius)
		}
		if got.Shadow == nil || got.Shadow != appButtonShadow || got.Shadow.OffsetY != 3 {
			t.Fatalf("variant %v shadow = %+v, want shared 3px offset shadow", variant, got.Shadow)
		}
		if !got.Colors.Border.IsSet() || got.Colors.Border.A != 0 {
			t.Fatalf("variant %v border color = %+v, want transparent", variant, got.Colors.Border)
		}
		if !got.Colors.BorderFocus.IsSet() || got.Colors.BorderFocus.A != 0 {
			t.Fatalf("variant %v focus border = %+v, want transparent", variant, got.Colors.BorderFocus)
		}
	}
	ghostCfg := gui.ButtonCfg{ID: "row", Label: "Row", Variant: gui.ButtonGhost}
	got := appButtonCfg(ghostCfg)
	if !got.SizeBorder.IsSet() || got.SizeBorder.Or(0) == appButtonEdgeWidth {
		t.Fatalf("ghost button border = %v, want flat hairline geometry", got.SizeBorder)
	}
	if got.Radius.IsSet() || got.Shadow != nil || got.Colors.IsSet() {
		t.Fatalf("ghost button gained action chrome: %+v", got)
	}
}

func TestAppButtonRenderAppliesActionChrome(t *testing.T) {
	cases := []struct {
		name    string
		variant gui.ButtonVariant
	}{
		{"secondary", gui.ButtonSecondary},
		{"primary", gui.ButtonPrimary},
		{"danger", gui.ButtonDanger},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := gui.NewTestWindow(t, gui.WindowCfg{
				Width: 320, Height: 200,
				OnInit: func(w *gui.Window) {
					w.SetView(func(*gui.Window) gui.View {
						return appButton(gui.ButtonCfg{
							ID: "action", Label: "Action", Variant: tc.variant,
							OnClick: func(gui.EventCtx) {},
						})
					})
				},
			})
			layout := w.TestRender(nil)
			ids := w.ResolveID("action")
			if len(ids) == 0 {
				t.Fatalf("action button missing: %v", w.EffectiveIDs())
			}
			button, ok := layout.FindByID(ids[0])
			if !ok || button.Shape == nil {
				t.Fatalf("action button layout missing for %s", ids[0])
			}
			shape := button.Shape
			if shape.SizeBorder != appButtonEdgeWidth {
				t.Fatalf("edge width = %g, want %g", shape.SizeBorder, appButtonEdgeWidth)
			}
			if shape.Radius != appButtonCornerRadius {
				t.Fatalf("radius = %g, want %g", shape.Radius, appButtonCornerRadius)
			}
			if shape.ColorBorder.A != 0 {
				t.Fatalf("border color = %+v, want transparent shadow-driven chrome", shape.ColorBorder)
			}
		})
	}
}

func TestGhostButtonRenderStaysFlat(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		Width: 320, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return appButton(gui.ButtonCfg{
					ID: "ghost-row", Label: "Row", Variant: gui.ButtonGhost,
					OnClick: func(gui.EventCtx) {},
				})
			})
		},
	})
	layout := w.TestRender(nil)
	ids := w.ResolveID("ghost-row")
	if len(ids) == 0 {
		t.Fatalf("ghost row missing: %v", w.EffectiveIDs())
	}
	button, ok := layout.FindByID(ids[0])
	if !ok || button.Shape == nil {
		t.Fatalf("ghost row layout missing for %s", ids[0])
	}
	shape := button.Shape
	if shape.SizeBorder == appButtonEdgeWidth {
		t.Fatalf("ghost row border width = %g, should not gain the action edge", shape.SizeBorder)
	}
	if shape.ColorBorder.A != 0 {
		t.Fatalf("ghost row border color = %+v, want transparent", shape.ColorBorder)
	}
	if !shape.Color.IsSet() && shape.Color != gui.ColorTransparent {
		t.Fatalf("ghost row fill = %+v, want transparent or unset", shape.Color)
	}
}

func TestActionButtonStateFills(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		Width: 320, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFill, Padding: gui.NewPadding(40, 40, 40, 40),
					Content: []gui.View{appButton(gui.ButtonCfg{
						ID: "action", Label: "Action", FocusDisabled: true,
						OnClick: func(gui.EventCtx) {},
					})},
				})
			})
		},
	})
	find := func() *gui.Shape {
		t.Helper()
		layout := w.TestRender(nil)
		ids := w.ResolveID("action")
		if len(ids) == 0 {
			t.Fatalf("action button missing: %v", w.EffectiveIDs())
		}
		button, ok := layout.FindByID(ids[0])
		if !ok || button.Shape == nil {
			t.Fatalf("action button layout missing for %s", ids[0])
		}
		return button.Shape
	}
	shape := find()
	assertThemeColor(t, "rest fill", shape.Color, c64GrayBridgeInterior)
	x := shape.X + shape.Width/2
	y := shape.Y + shape.Height/2

	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: x, MouseY: y})
	shape = find()
	assertThemeColor(t, "hover fill", shape.Color, c64GrayBridgeHover)

	w.EventFn(&gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
	shape = find()
	assertThemeColor(t, "pressed fill", shape.Color, c64GrayBridgeActive)

	w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
	shape = find()
	assertThemeColor(t, "released fill", shape.Color, c64GrayBridgeHover)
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

func TestFocusedShadowedActionButtonShowsInsetFocusOutline(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		Width: 320, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return appButton(gui.ButtonCfg{
					ID: "action", Label: "Save", Variant: gui.ButtonPrimary,
					OnClick: func(gui.EventCtx) {},
				})
			})
		},
	})
	w.TestRender(nil)
	if err := w.TestFocus("action"); err != nil {
		t.Fatalf("focus action: %v", err)
	}
	layout := w.TestRender(nil)
	ids := w.ResolveID("action")
	if len(ids) == 0 {
		t.Fatalf("action button missing: %v", w.EffectiveIDs())
	}
	button, ok := layout.FindByID(ids[0])
	if !ok || button.Shape == nil {
		t.Fatal("action button layout missing")
	}
	hasShadow := false
	hasOutline := false
	for _, cmd := range w.Renderers() {
		switch {
		case cmd.Kind == gui.RenderShadow && cmd.Color.Eq(appButtonShadow.Color):
			if testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, button.Shape.X, button.Shape.Y, button.Shape.Width, button.Shape.Height) {
				hasShadow = true
			}
		case cmd.Kind == gui.RenderStrokeRect && cmd.Color.Eq(gui.White) && cmd.Thickness > 0:
			if testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, button.Shape.X, button.Shape.Y, button.Shape.Width, button.Shape.Height) {
				hasOutline = true
			}
		}
	}
	if !hasShadow {
		t.Fatal("primary action button should keep its offset elevation shadow")
	}
	if !hasOutline {
		t.Fatal("focused shadowed action button should render a visible inset focus outline")
	}
}

func testBoundsOverlap(ax, ay, aw, ah, bx, by, bw, bh float32) bool {
	return ax < bx+bw && ax+aw > bx && ay < by+bh && ay+ah > by
}
