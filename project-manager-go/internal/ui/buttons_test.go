package ui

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
	if !icon.Color.IsSet() {
		t.Fatalf("%s: icon tint unset; create menu SVG would render with its magenta currentColor sentinel", name)
	}
	if !icon.Color.Eq(labelColor) {
		t.Fatalf("%s: icon tint = %+v, want %+v", name, icon.Color, labelColor)
	}
}

func TestAppButtonCfgUsesTorOSButtonLanguage(t *testing.T) {
	variantFaces := []struct {
		variant                           gui.ButtonVariant
		base, hover, click, focus, border gui.Color
	}{
		{gui.ButtonPrimary, torOSPrimaryFace, torOSPrimaryHover, torOSPrimaryPressed, torOSPrimaryFace, torOSPrimaryEdge},
		{gui.ButtonDanger, torOSDangerFace, torOSDangerHover, torOSDangerPressed, torOSDangerFace, torOSDangerEdge},
	}
	for _, tc := range variantFaces {
		got := appButtonCfg(gui.ButtonCfg{ID: "action", Label: "Action", Variant: tc.variant})
		if got.Variant != gui.ButtonSecondary {
			t.Fatalf("variant %v internal label variant = %v, want secondary dark-ink label", tc.variant, got.Variant)
		}
		if !got.SizeBorder.IsSet() || got.SizeBorder.Or(0) != 1 {
			t.Fatalf("variant %v border = %v, want 1px hairline", tc.variant, got.SizeBorder)
		}
		if !got.Radius.IsSet() || got.Radius.Or(0) != appButtonCornerRadius {
			t.Fatalf("variant %v radius = %v, want %.0f px", tc.variant, got.Radius, appButtonCornerRadius)
		}
		wantShadow := appPrimaryButtonShadow
		if tc.variant == gui.ButtonDanger {
			wantShadow = appDangerButtonShadow
		}
		if got.Shadow == nil || got.Shadow != wantShadow || got.Shadow.OffsetX != 2 || got.Shadow.OffsetY != 2 {
			t.Fatalf("variant %v shadow = %+v, want shared 2px right/bottom outset edge", tc.variant, got.Shadow)
		}
		assertThemeColor(t, "variant rest fill", got.Colors.Base, tc.base)
		assertThemeColor(t, "variant hover fill", got.Colors.Hover, tc.hover)
		assertThemeColor(t, "variant pressed fill", got.Colors.Click, tc.click)
		assertThemeColor(t, "variant focus fill", got.Colors.Focus, tc.focus)
		assertThemeColor(t, "variant border", got.Colors.Border, tc.border)
		assertThemeColor(t, "variant focus border", got.Colors.BorderFocus, torOSAccent)
	}

	secondary := appButtonCfg(gui.ButtonCfg{ID: "default-action", Label: "Action"})
	if !secondary.SizeBorder.IsSet() || secondary.SizeBorder.Or(0) != 1 {
		t.Fatalf("default button border = %v, want 1px hairline", secondary.SizeBorder)
	}
	if !secondary.Radius.IsSet() || secondary.Radius.Or(0) != appButtonCornerRadius {
		t.Fatalf("default button radius = %v, want %.0f px", secondary.Radius, appButtonCornerRadius)
	}
	if secondary.Shadow == nil || secondary.Shadow != appButtonShadow || secondary.Shadow.OffsetX != 2 || secondary.Shadow.OffsetY != 2 {
		t.Fatalf("default button shadow = %+v, want shared 2px right/bottom outset edge", secondary.Shadow)
	}
	assertThemeColor(t, "default rest fill", secondary.Colors.Base, torOSControlWhite)
	assertThemeColor(t, "default hover fill", secondary.Colors.Hover, torOSControlHover)
	assertThemeColor(t, "default pressed fill", secondary.Colors.Click, torOSActive)
	assertThemeColor(t, "default border", secondary.Colors.Border, torOSControlBorder)
	assertThemeColor(t, "default focus border", secondary.Colors.BorderFocus, torOSAccent)

	ghostCfg := gui.ButtonCfg{ID: "row", Label: "Row", Variant: gui.ButtonGhost}
	got := appButtonCfg(ghostCfg)
	if !got.SizeBorder.IsSet() || got.SizeBorder.Or(0) != 1 {
		t.Fatalf("ghost button border = %v, want 1px perimeter", got.SizeBorder)
	}
	if !got.Radius.IsSet() || got.Radius.Or(0) != appButtonCornerRadius {
		t.Fatalf("ghost button radius = %v, want %.0f px", got.Radius, appButtonCornerRadius)
	}
	if got.Shadow == nil || got.Shadow != appButtonShadow {
		t.Fatalf("ghost button shadow = %+v, want shared 2px right/bottom outset edge", got.Shadow)
	}
	assertThemeColor(t, "ghost rest fill", got.Colors.Base, gui.ColorTransparent)
	assertThemeColor(t, "ghost border", got.Colors.Border, torOSControlBorder)
}

func TestAppButtonRenderAppliesTorOSChrome(t *testing.T) {
	cases := []struct {
		name       string
		variant    gui.ButtonVariant
		wantEdge   float32
		wantBorder gui.Color
		wantFace   gui.Color
	}{
		{"default", gui.ButtonSecondary, 1, torOSControlBorder, torOSControlWhite},
		{"primary", gui.ButtonPrimary, 1, torOSPrimaryEdge, torOSPrimaryFace},
		{"danger", gui.ButtonDanger, 1, torOSDangerEdge, torOSDangerFace},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := gui.NewTestWindow(t, gui.WindowCfg{
				Width: 320, Height: 200,
				OnInit: func(w *gui.Window) {
					w.SetView(func(*gui.Window) gui.View {
						return gui.Column(gui.ContainerCfg{
							Sizing: gui.FillFill, Padding: gui.NewPadding(40, 40, 40, 40),
							Content: []gui.View{appActionButton(gui.ButtonCfg{
								ID: "action", Label: "Action", Variant: tc.variant,
								OnClick: func(gui.EventCtx) {},
							})},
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
			if shape.SizeBorder != tc.wantEdge {
				t.Fatalf("edge width = %g, want %g", shape.SizeBorder, tc.wantEdge)
			}
			if shape.Radius != appButtonCornerRadius {
				t.Fatalf("radius = %g, want %g", shape.Radius, appButtonCornerRadius)
			}
			if !shape.ColorBorder.Eq(tc.wantBorder) {
				t.Fatalf("border color = %+v, want %+v", shape.ColorBorder, tc.wantBorder)
			}
			if !shape.Color.Eq(tc.wantFace) {
				t.Fatalf("face color = %+v, want %+v", shape.Color, tc.wantFace)
			}
			hasShadow := false
			for _, cmd := range w.Renderers() {
				if cmd.Kind == gui.RenderShadow &&
					(cmd.Color.Eq(appButtonShadow.Color) || cmd.Color.Eq(appPrimaryButtonShadow.Color) || cmd.Color.Eq(appDangerButtonShadow.Color)) &&
					testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, shape.X, shape.Y, shape.Width, shape.Height) {
					hasShadow = true
				}
			}
			if !hasShadow {
				t.Fatalf("variant %v should render the shared bottom shadow", tc.variant)
			}
		})
	}
}

func TestGhostButtonRenderUsesRaisedShell(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		Width: 320, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFill, Padding: gui.NewPadding(40, 40, 40, 40),
					Content: []gui.View{appGhostButton(gui.ButtonCfg{
						ID: "ghost-row", Label: "Row", Variant: gui.ButtonGhost,
						OnClick: func(gui.EventCtx) {},
					})},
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
	if shape.SizeBorder != 1 {
		t.Fatalf("ghost row border width = %g, want 1px perimeter", shape.SizeBorder)
	}
	if !shape.ColorBorder.Eq(torOSControlBorder) {
		t.Fatalf("ghost row border color = %+v, want %+v", shape.ColorBorder, torOSControlBorder)
	}
	if shape.Color.A != 0 {
		t.Fatalf("ghost row fill = %+v, want transparent", shape.Color)
	}
	hasShadow := false
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gui.RenderShadow && cmd.Color.Eq(appButtonShadow.Color) &&
			testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, shape.X, shape.Y, shape.Width, shape.Height) {
			hasShadow = true
		}
	}
	if !hasShadow {
		t.Fatal("ghost action button should render the shared raised outset edge")
	}
}

func TestActionButtonStateFills(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		Width: 320, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFill, Padding: gui.NewPadding(40, 40, 40, 40),
					Content: []gui.View{appActionButton(gui.ButtonCfg{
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
	assertThemeColor(t, "rest fill", shape.Color, torOSControlWhite)
	x := shape.X + shape.Width/2
	y := shape.Y + shape.Height/2

	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: x, MouseY: y})
	shape = find()
	assertThemeColor(t, "hover fill", shape.Color, torOSControlHover)

	w.EventFn(&gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
	shape = find()
	assertThemeColor(t, "pressed fill", shape.Color, torOSActive)
	assertThemeColor(t, "pressed border", shape.ColorBorder, torOSControlPressedBorder)

	w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
	shape = find()
	assertThemeColor(t, "released fill", shape.Color, torOSControlHover)
	assertThemeColor(t, "released border", shape.ColorBorder, torOSControlBorder)
}

func TestIconButtonsUseLabelInkExceptDefaultIconOnly(t *testing.T) {
	labelInk := appButtonTextColor()
	cases := []struct {
		name     string
		variant  gui.ButtonVariant
		iconOnly gui.Color
	}{
		{"secondary", gui.ButtonSecondary, labelInk.WithOpacity(appButtonIconOpacity)},
		{"ghost", gui.ButtonGhost, labelInk},
		{"primary", gui.ButtonPrimary, labelInk},
		{"danger", gui.ButtonDanger, labelInk},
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
			assertIconTint(t, w.TestRender(nil), tc.iconOnly, tc.name)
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
			assertIconTint(t, w.TestRender(nil), labelInk, tc.name)
		})
	}
}

func TestFocusedShadowedActionButtonUsesAccentBorder(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		Width: 320, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return appActionButton(gui.ButtonCfg{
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
	hasInsetOutline := false
	for _, cmd := range w.Renderers() {
		switch {
		case cmd.Kind == gui.RenderShadow && cmd.Color.Eq(appPrimaryButtonShadow.Color):
			if testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, button.Shape.X, button.Shape.Y, button.Shape.Width, button.Shape.Height) {
				hasShadow = true
			}
		case cmd.Kind == gui.RenderStrokeRect && cmd.Color.Eq(gui.CurrentTheme().TextStyleDef.Color) && cmd.Thickness > 0:
			if testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, button.Shape.X, button.Shape.Y, button.Shape.Width, button.Shape.Height) {
				hasInsetOutline = true
			}
		}
	}
	if !hasShadow {
		t.Fatal("primary action button should keep its offset elevation shadow")
	}
	if !button.Shape.ColorBorder.Eq(torOSAccent) {
		t.Fatalf("focused primary action border = %+v, want accent border %+v", button.Shape.ColorBorder, torOSAccent)
	}
	if hasInsetOutline {
		t.Fatal("focused action button should not render an inset focus outline")
	}
}

func testBoundsOverlap(ax, ay, aw, ah, bx, by, bw, bh float32) bool {
	return ax < bx+bw && ax+aw > bx && ay < by+bh && ay+ah > by
}
