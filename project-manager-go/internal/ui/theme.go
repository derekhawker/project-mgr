package ui

import "github.com/go-gui-org/go-gui/gui"

// C64 gray-bridge theme tokens.
//
// Values are vendored from the neutral ladder and exact C64 swatches in
// /home/derekhawker/programs/js-ui-lib/experiments/c64-todo/palette-50-variant-17-c64-gray-bridges.md.
// The external palette stays a design reference; the app ships only the
// subset it uses so building does not depend on an outside repository.
var (
	c64GrayBridgePage          = gui.Hex(0xABABAB)        // band 08, exact C64 neutral
	c64GrayBridgePanel         = gui.Hex(0xBFBFBF)        // band 09
	c64GrayBridgeInterior      = gui.Hex(0xD4D4D4)        // band 10
	c64GrayBridgeHover         = gui.Hex(0xEAEAEA)        // band 11
	c64GrayBridgeActive        = gui.Hex(0x959595)        // band 07
	c64GrayBridgeChrome        = gui.Hex(0x959595)        // darker rail chrome layer
	c64GrayBridgeBorder        = gui.Hex(0x545454)        // band 04, exact C64 neutral
	c64GrayBridgeSeparator     = gui.Hex(0x6A6A6A)        // band 05
	c64GrayBridgeText          = gui.Hex(0x151515)        // band 01
	c64GrayBridgeMuted         = gui.Hex(0x2A2A2A)        // band 02, readable secondary text on every grey layer
	c64GrayBridgeRowLine       = gui.RGBA(21, 21, 21, 48) // low-opacity partial ticket-row separator
	c64GrayBridgeTreeLine      = gui.RGBA(21, 21, 21, 32) // very subtle 1px review-tree indent guide
	c64GrayBridgeShadowInk     = gui.RGBA(21, 21, 21, 145)
	c64GrayBridgePopoverInk    = gui.RGBA(21, 21, 21, 60)
	c64GrayBridgeDialogInk     = gui.RGBA(21, 21, 21, 90)
	c64GrayBridgeBlue          = gui.Hex(0x3E31A2) // C64 blue, band 03
	c64GrayBridgeRed           = gui.Hex(0x8C3E34) // C64 red, band 04
	c64GrayBridgeGreen         = gui.Hex(0x68A941) // C64 green, band 07
	c64GrayBridgeOchre         = gui.Hex(0x905F25) // C64 ochre, band 05
	c64GrayBridgeLavender      = gui.Hex(0x7C70DA) // C64 lavender
	c64GrayBridgeCyan          = gui.Hex(0x7ABFC7) // C64 cyan
	c64GrayBridgePurple        = gui.Hex(0x8D47B3) // C64 purple
	c64GrayBridgeFocusTint     = c64GrayBridgeBlue.WithOpacity(0.35)
	c64GrayBridgeShadowPopover = &gui.BoxShadow{Color: c64GrayBridgePopoverInk, BlurRadius: 12}
	c64GrayBridgeShadowDialog  = &gui.BoxShadow{Color: c64GrayBridgeDialogInk, BlurRadius: 32}
	c64GrayBridgeFocusRing     = &gui.BoxShadow{Color: c64GrayBridgeFocusTint, BlurRadius: 2}
)

// appTheme returns the application's C64 gray-bridge theme. The neutral
// surfaces stack the Variant 17 grey ladder (dark rail chrome, page, panel,
// raised interior); the strong chromatic roles use exact C64 swatches from the
// same palette. Every radius is capped at 2px so controls stay crisp.
func appTheme() gui.Theme {
	return buildAppTheme(false)
}

// appNavigationTheme is the scoped theme for the far-left destination items.
// Their active state is a flat, shadowless accent fill, so the outside
// FocusRing glow is the focus indicator; disabling go-gui's hard inset
// label-colored focus outline keeps selected nav items free of a white or
// light selection border. Action buttons outside the rail keep the default
// inset outline because their elevation shadow suppresses the outside glow.
var appNavigationTheme = buildAppTheme(true)

func buildAppTheme(flatButtonFocus bool) gui.Theme {
	// Seed from the light preset so shared geometry, typography, elevation,
	// and border defaults match the light gray-bridge base; every palette
	// and chrome field the app relies on is set explicitly below.
	cfg := gui.ThemeLight.Cfg
	cfg.Name = "C64 Gray Bridge"
	cfg.ColorBackground = c64GrayBridgePage
	cfg.ColorPanel = c64GrayBridgePanel
	cfg.ColorInterior = c64GrayBridgeInterior
	cfg.ColorHover = c64GrayBridgeHover
	cfg.ColorFocus = c64GrayBridgeActive
	cfg.ColorActive = c64GrayBridgeActive
	cfg.ColorBorder = c64GrayBridgeBorder
	cfg.ColorBorderFocus = c64GrayBridgeBlue
	cfg.ColorSeparator = c64GrayBridgeSeparator
	cfg.ColorAccent = c64GrayBridgeBlue
	cfg.ColorSelect = c64GrayBridgeBlue
	cfg.ColorTextOnAccent = gui.White
	cfg.ColorTextOnSelect = gui.White
	cfg.ColorSuccess = c64GrayBridgeGreen
	cfg.ColorWarning = c64GrayBridgeOchre
	cfg.ColorError = c64GrayBridgeRed
	cfg.TextStyleDef.Color = c64GrayBridgeText
	cfg.TitlebarDark = false
	cfg.Radius = 2
	cfg.RadiusSmall = 2
	cfg.RadiusMedium = 2
	cfg.RadiusLarge = 2
	cfg.ShadowPopover = c64GrayBridgeShadowPopover
	cfg.ShadowDialog = c64GrayBridgeShadowDialog
	cfg.FocusRing = c64GrayBridgeFocusRing
	if flatButtonFocus {
		// Flat navigation items keep only the outside focus glow; shadowed
		// action buttons outside the rail rely on the default inset outline.
		cfg.SizeFocusRing = gui.SomeF(0)
	}
	// Raw buttons (navigation rows, list rows, MenuButton triggers) stay
	// borderless; raised action chrome comes from appButton or the
	// MenuButton frame so widgets built inside go-gui keep their built-in
	// keyboard and menu behavior without a default border.
	return gui.ThemeMaker(cfg).With(gui.ButtonPatch{SizeBorder: gui.NoBorder})
}
