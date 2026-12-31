package ui

import (
	"math"
	"os"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestMain(m *testing.M) {
	gui.SetTheme(appTheme())
	os.Exit(m.Run())
}

func assertThemeColor(t *testing.T, name string, got, want gui.Color) {
	t.Helper()
	if !got.Eq(want) {
		t.Fatalf("%s = %+v, want %+v", name, got, want)
	}
}

func TestAppThemeUsesTorOSPalette(t *testing.T) {
	theme := appTheme()
	surfaces := []struct {
		name string
		got  gui.Color
		want gui.Color
	}{
		{"background", theme.ColorBackground, gui.Hex(0xDDDDDD)},
		{"panel", theme.ColorPanel, gui.Hex(0xDDDDDD)},
		{"interior", theme.ColorInterior, gui.Hex(0xDDDDDD)},
		{"hover", theme.ColorHover, gui.RGBA(21, 21, 15, 20)},
		{"focus", theme.ColorFocus, gui.RGBA(21, 21, 15, 42)},
		{"active", theme.ColorActive, gui.RGBA(21, 21, 15, 42)},
		{"border", theme.ColorBorder, gui.Hex(0xB4B4AE)},
		{"separator", theme.ColorSeparator, gui.Hex(0xB4B4AE)},
		{"text", theme.TextStyleDef.Color, gui.Hex(0x15150F)},
		{"accent", theme.ColorAccent, gui.Hex(0x454541)},
		{"select", theme.ColorSelect, gui.Hex(0xCCCCC6)},
		{"border focus", theme.ColorBorderFocus, gui.Hex(0x454541)},
		{"text on accent", theme.ColorTextOnAccent, gui.White},
		{"text on select", theme.ColorTextOnSelect, gui.Hex(0x15150F)},
		{"success fill", theme.ColorSuccess, gui.Hex(0x68A941)},
		{"warning fill", theme.ColorWarning, gui.Hex(0x905F25)},
		{"error fill", theme.ColorError, gui.Hex(0x8C3E34)},
		{"modal curtain", torOSModalCurtain, gui.RGBA(21, 21, 15, 192)},
	}
	for _, tc := range surfaces {
		assertThemeColor(t, tc.name, tc.got, tc.want)
	}
	if theme.TitlebarDark {
		t.Fatal("TorOS theme should use a light title bar")
	}
	if theme.Cfg.FocusRing == nil {
		t.Fatal("theme should keep the outside focus glow")
	}
	if !theme.Cfg.SizeFocusRing.IsSet() || theme.Cfg.SizeFocusRing.Get(1) != 0 {
		t.Fatalf("global theme inset focus ring = %v (set=%v), want explicit 0 so controls use only the accent focus border",
			theme.Cfg.SizeFocusRing.Get(-1), theme.Cfg.SizeFocusRing.IsSet())
	}
	navTheme := appNavigationTheme
	if !navTheme.Cfg.SizeFocusRing.IsSet() || navTheme.Cfg.SizeFocusRing.Get(1) != 0 {
		t.Fatalf("navigation theme inset focus ring = %v (set=%v), want explicit 0 so selected nav items stay borderless",
			navTheme.Cfg.SizeFocusRing.Get(-1), navTheme.Cfg.SizeFocusRing.IsSet())
	}
	if navTheme.Cfg.FocusRing == nil {
		t.Fatal("navigation theme should keep the outside focus glow")
	}
	if theme.Cfg.Radius != 2 || theme.Cfg.RadiusSmall != 2 || theme.Cfg.RadiusMedium != 2 || theme.Cfg.RadiusLarge != 2 {
		t.Fatalf("theme radii = %g/%g/%g/%g, want all 2",
			theme.Cfg.Radius, theme.Cfg.RadiusSmall, theme.Cfg.RadiusMedium, theme.Cfg.RadiusLarge)
	}
}

func themeLinearChannel(channel uint8) float64 {
	value := float64(channel) / 255
	if value <= 0.04045 {
		return value / 12.92
	}
	return math.Pow((value+0.055)/1.055, 2.4)
}

func themeRelativeLuminance(color gui.Color) float64 {
	return 0.2126*themeLinearChannel(color.R) +
		0.7152*themeLinearChannel(color.G) +
		0.0722*themeLinearChannel(color.B)
}

func themeBlendOver(foreground, background gui.Color) gui.Color {
	if foreground.A == 255 {
		return foreground
	}
	alpha := float32(foreground.A) / 255
	mix := func(front, back uint8) uint8 {
		return uint8(float32(front)*alpha + float32(back)*(1-alpha) + 0.5)
	}
	return gui.RGB(mix(foreground.R, background.R), mix(foreground.G, background.G), mix(foreground.B, background.B))
}

func themeContrastRatio(foreground, background gui.Color) float64 {
	blended := themeBlendOver(foreground, background)
	left := themeRelativeLuminance(blended)
	right := themeRelativeLuminance(background)
	if left < right {
		left, right = right, left
	}
	return (left + 0.05) / (right + 0.05)
}

func TestAppThemeTextRolesMeetContrastFloors(t *testing.T) {
	theme := appTheme()
	roles := []struct {
		name string
		got  gui.Color
		min  float64
	}{
		{"body", theme.TextStyleBody.Color, 4.5},
		{"body small", theme.TextStyleBodySmall.Color, 4.5},
		{"secondary", theme.TextStyleSecondary.Color, 4.5},
		{"error text", theme.TextStyleError.Color, 4.5},
		{"success text", theme.TextStyleSuccess.Color, 4.5},
		{"warning text", theme.TextStyleWarning.Color, 4.5},
		{"link", theme.TextStyleLink.Color, 4.5},
		{"placeholder", theme.TextStylePlaceholder.Color, 3.0},
	}
	surfaces := []struct {
		name  string
		color gui.Color
	}{
		{"page", theme.ColorBackground},
		{"panel", theme.ColorPanel},
		{"interior", theme.ColorInterior},
	}
	for _, role := range roles {
		roleSurfaces := surfaces
		if role.name == "placeholder" {
			roleSurfaces = []struct {
				name  string
				color gui.Color
			}{{"interior", theme.ColorInterior}}
		}
		for _, surface := range roleSurfaces {
			if ratio := themeContrastRatio(role.got, surface.color); ratio < role.min {
				t.Errorf("%s on %s contrast = %.2f (%+v on %+v), want >= %.1f",
					role.name, surface.name, ratio, role.got, surface.color, role.min)
			}
		}
	}

	w := gui.NewTestWindow(t, gui.WindowCfg{Width: 320, Height: 200})
	w.SetTheme(theme)
	w.SetView(func(*gui.Window) gui.View {
		return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill})
	})
	w.TestRender(nil)
	if findings := w.TestFindings(gui.DebugLowContrast); len(findings) != 0 {
		t.Fatalf("theme reported low-contrast roles: %v", findings)
	}
}

func TestAccentInksMeetContrastFloors(t *testing.T) {
	accents := []struct {
		name   string
		accent appAccent
	}{
		{"blue", appAccentBlue}, {"ochre", appAccentOchre}, {"green", appAccentGreen},
		{"lavender", appAccentLavender}, {"cyan", appAccentCyan}, {"purple", appAccentPurple},
	}
	for _, tc := range accents {
		for _, state := range []struct {
			name string
			fill gui.Color
		}{
			{"fill", tc.accent.Fill}, {"hover", tc.accent.Hover}, {"pressed", tc.accent.Pressed},
		} {
			if ratio := themeContrastRatio(tc.accent.Ink, state.fill); ratio < 4.5 {
				t.Errorf("%s %s ink contrast = %.2f, want >= 4.5", tc.name, state.name, ratio)
			}
		}
	}
}

func TestWizardProgressStatusUsesReadableTextRoleAndFillDot(t *testing.T) {
	theme := gui.CurrentTheme()
	cases := []struct {
		status   string
		dot      gui.Color
		textRole gui.Color
	}{
		{"completed", theme.ColorSuccess, theme.TextStyleSuccess.Color},
		{"failed", theme.ColorError, theme.TextStyleError.Color},
		{"waiting", mutedIconColor(), mutedIconColor()},
		{"started", theme.ColorWarning, theme.TextStyleWarning.Color},
	}
	for _, tc := range cases {
		assertThemeColor(t, tc.status+" dot", progressStatusColor(tc.status), tc.dot)
		assertThemeColor(t, tc.status+" text", progressStatusTextColor(tc.status), tc.textRole)
	}
	if progressStatusColor("completed").Eq(progressStatusTextColor("completed")) {
		t.Fatal("completed status text should use the readable text role, not the raw green fill")
	}
}

func TestScrollbarsAdaptToThemeSurface(t *testing.T) {
	style, hidden := appScrollbarConfigForTheme()
	if style != appScrollbarStyle || hidden != appScrollbarHidden {
		t.Fatal("light theme should select the light scrollbar palette")
	}
	// Any dark background selects dark scrollbar hardware; light sidebars adapt
	// to the light palette instead of naming a special case.
	style, hidden = appScrollbarConfigForSurface(gui.Hex(0x333333))
	if style != appScrollbarDarkStyle || hidden != appScrollbarDarkHidden {
		t.Fatal("dark surface should select the dark scrollbar palette")
	}
	style, hidden = appScrollbarConfigForSurface(torOSPage)
	if style != appScrollbarStyle || hidden != appScrollbarHidden {
		t.Fatal("light surface should select the light scrollbar palette")
	}
	gui.SetTheme(appSidebarTheme)
	defer gui.SetTheme(appTheme())
	style, hidden = appScrollbarConfigForTheme()
	if style != appScrollbarStyle || hidden != appScrollbarHidden {
		t.Fatal("light sidebar theme should select the light scrollbar palette")
	}
}
