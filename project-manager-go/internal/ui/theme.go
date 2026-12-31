package ui

import "github.com/go-gui-org/go-gui/gui"

// TorOS-inspired theme tokens.
//
// The palette follows the TorOS reference (https://androidarts.com/Sony/Sony.htm):
// a white default window surface, pale-yellow sidebars and menus with a golden
// selection, light-grey window chrome and 2px element separators, and the
// distinctive light-blue scrollbar hardware. Blue stays a small hardware and
// icon accent, never a large UI surface. The external reference stays a design
// guide; the app ships only the swatches and geometry it uses.
const (
	torOSDividerWidth    float32 = 2
	torOSMenuBorderWidth float32 = 1
)

var (
	torOSPage                 = gui.White         // default white page/window background
	torOSSidebar              = gui.Hex(0xF5F0D0) // TorOS pale-yellow sidebar/file pane
	torOSPanel                = gui.Hex(0xF6F6F2) // near-white raised panel surface
	torOSInterior             = gui.Hex(0xDDDDDD) // light-grey inset tab/checkbox fill
	torOSHover                = gui.RGBA(21, 21, 15, 20)
	torOSActive               = gui.RGBA(21, 21, 15, 42)
	torOSRailHover            = gui.Hex(0xECECE8)
	torOSRailPressed          = gui.Hex(0xDCDCD8)
	torOSRailInk              = gui.Hex(0x15150F)
	torOSNavPanel             = gui.White         // pure-white main navigation rail body
	torOSSidebarSeam          = gui.Hex(0xBDBDBD) // darker-grey separation between stacked sidebar panes
	torOSDivider              = gui.Hex(0xDDDDDD) // 2px light-grey element separator
	torOSBorder               = torOSDivider
	torOSSeparator            = torOSDivider
	torOSText                 = gui.Hex(0x15150F)
	torOSMuted                = gui.Hex(0x2C2C26)
	torOSRowLine              = torOSDivider // 2px light-grey ticket-row separator
	torOSTreeLine             = gui.RGBA(21, 21, 15, 32)
	torOSPopoverInk           = gui.RGBA(21, 21, 15, 60)
	torOSModalCurtain         = gui.RGBA(21, 21, 15, 128) // dark scrim behind modal dialogs
	torOSAccent               = gui.Hex(0x454541)         // dark-ink accent for focus borders and accents
	torOSBlue                 = gui.Hex(0x5668AC)         // TorOS hardware blue (small highlights only)
	torOSRed                  = gui.Hex(0x8C3E34)
	torOSGreen                = gui.Hex(0x68A941)
	torOSOchre                = gui.Hex(0x905F25)
	torOSLavender             = gui.Hex(0x7C70DA)
	torOSCyan                 = gui.Hex(0x7ABFC7)
	torOSPurple               = gui.Hex(0x8D47B3)
	torOSMenuPanel            = torOSSidebar      // TorOS pale-yellow menu/sidebar surface
	torOSMenuHighlight        = gui.Hex(0xEBCB71) // TorOS golden selected/hover row
	torOSMenuPressed          = gui.Hex(0xD6AE49)
	torOSMenuInk              = gui.Hex(0x15150F)
	torOSMenuBorder           = torOSBlue         // 1px blue menu outline (left edge in the reference)
	torOSMenuSeparator        = gui.Hex(0xEBCB71) // 1px golden rule between menu items
	torOSControlWhite         = gui.White         // default raised button face
	torOSControlHover         = gui.Hex(0xF2F2ED)
	torOSControlBorder        = gui.Hex(0xC8C8C4) // 1px light perimeter border
	torOSControlPressedBorder = gui.Hex(0x8A8A84)
	torOSControlOutset        = gui.Hex(0x858580) // 2px darker right/bottom outset edge
	torOSControlWell          = torOSInterior     // grey hardware well for checkboxes/radios
	torOSControlWellHover     = gui.Hex(0xD2D2D2)
	torOSControlWellPressed   = gui.Hex(0xC4C4C4)
	torOSControlBlue          = torOSBlue         // 1px blue hardware control outline
	torOSControlMark          = gui.Hex(0x000000) // black check/radio mark
	torOSControlRecess        = gui.Hex(0x7F7F7A) // darker left/top recessed edge for hardware wells
	torOSPrimaryFace          = gui.Hex(0xA0CDF0) // light-blue primary face shared with the scrollbar button
	torOSPrimaryHover         = gui.Hex(0xB7DBF6) // primary hover face
	torOSPrimaryPressed       = gui.Hex(0x86B7E4) // primary pressed face
	torOSPrimaryEdge          = gui.Hex(0x7999DA) // 1px light-blue primary perimeter
	torOSPrimaryBorder        = gui.Hex(0x5668AC) // dark-blue primary outset edge/outline
	torOSDangerFace           = gui.Hex(0xEDC3BA) // muted red danger face that sits with the yellow/grey palette
	torOSDangerHover          = gui.Hex(0xF4D5CE) // danger hover face
	torOSDangerPressed        = gui.Hex(0xDFA69B) // danger pressed face
	torOSDangerEdge           = gui.Hex(0xCF9084) // 1px light-red danger perimeter
	torOSDangerBorder         = torOSRed          // dark red danger outset edge/outline
	torOSInputFill            = gui.White
	torOSInputHover           = gui.Hex(0xFAFAF6)
	torOSInputPressed         = gui.Hex(0xEFEFEA)
	torOSInputBorder          = gui.Hex(0x5668AC)
	torOSInputRecess          = gui.Hex(0x5A5A55) // darker left/top recessed input border
	torOSMarkdownSurface      = gui.Hex(0xEFECE4) // soft warm-grey Markdown reading surface
	torOSTitleBarFill         = gui.White         // TorOS window title-bar face
	torOSTitleBarBevel        = torOSDivider      // inner grey bevel frame
	torOSIconFolder           = gui.Hex(0xC18A1C) // colorful TorOS folder/tab icon accents
	torOSIconFile             = torOSBlue
	torOSIconGreen            = torOSGreen
	torOSIconAmber            = torOSOchre
	torOSRibLine              = gui.Hex(0xAAAAAA) // TorOS rail title-bar ribbed tick color
	torOSShadowPopover        = &gui.BoxShadow{Color: torOSPopoverInk, BlurRadius: 12}
	// torOSElevationShadow is the shared shadow border that separates and
	// elevates distinct features such as the navigation sidebar and ticket tabs.
	torOSElevationShadow = &gui.BoxShadow{Color: gui.RGBA(21, 21, 15, 64), OffsetX: 2, OffsetY: 2}
	// torOSMenuShadow is the hard 2px black right/bottom border on TorOS menu
	// panes; no blur keeps it a crisp hardware edge rather than a soft glow.
	torOSMenuShadow           = &gui.BoxShadow{Color: gui.RGBA(0, 0, 0, 255), OffsetX: 2, OffsetY: 2}
	torOSFocusRing            = &gui.BoxShadow{Color: torOSAccent, Spread: 2}
	torOSRailFocusRing        = &gui.BoxShadow{Color: torOSAccent, Spread: 2}
	torOSScrollbarSize        = float32(15)
	torOSScrollbarMinThumb    = float32(44)
	torOSScrollbarGap         = float32(0)
	torOSScrollbarArrowSize   = float32(20)
	torOSScrollbarArrowGlyph  = float32(10)
	torOSScrollGrooveWidth    = float32(4)
	torOSScrollTrack          = gui.Hex(0xFFFFFF) // TorOS white scrollbar gutter
	torOSScrollGroove         = gui.Hex(0xAAAAAA) // centered 4px track groove between arrow zones
	torOSScrollThumb          = gui.Hex(0xA0CDF0) // TorOS light-blue thumb face
	torOSScrollThumbBorder    = gui.Hex(0x5668AC) // dark blue thumb outline
	torOSScrollThumbLine      = gui.Hex(0x7999DA) // 1px thumb ridges and top/left outline
	torOSScrollThumbRidgeGap  = float32(2)        // gap between repeated 1px thumb ridges
	torOSScrollThumbMaxRidges = 256
	torOSScrollThumbShadow    = &gui.BoxShadow{Color: gui.RGBA(0, 0, 0, 220), OffsetX: 2, OffsetY: 2}
	torOSProgressTrack        = gui.Hex(0xDDDDDD) // TorOS grey hardware progress track
	torOSProgressFill         = gui.Hex(0xA0CDF0) // TorOS light-blue hardware progress fill
	torOSStatusDraftBorder    = gui.Hex(0x858580)
	torOSStatusDraftInk       = gui.Hex(0x454541)
	torOSStatusProgressBorder = gui.Hex(0x6E8FD0)
	torOSStatusProgressInk    = gui.Hex(0x273E72)
	torOSStatusBlockedBorder  = gui.Hex(0xB87266)
	torOSStatusBlockedInk     = gui.Hex(0x78352D)
	torOSStatusDoneBorder     = gui.Hex(0x6F9B57)
	torOSStatusDoneInk        = gui.Hex(0x365D26)
	torOSNavRailShadow        = &gui.BoxShadow{Color: gui.RGBA(0, 0, 0, 255), OffsetX: 3, OffsetY: 0}
)

// appTheme returns the application's TorOS-inspired theme: a white default
// background, pale-yellow sidebars and menus, light-grey 2px element borders,
// golden selection, and a 2px radius cap so controls keep their crisp hardware
// feel.
func appTheme() gui.Theme {
	return buildAppTheme(false, false)
}

// appNavigationTheme is the scoped theme for the far-left destination items
// and top toggle. Its active state is a flat, shadowless golden fill, so the
// outside FocusRing glow is the focus indicator; disabling go-gui's hard inset
// label-colored focus outline keeps selected nav items free of a white or
// light selection border. Inactive rail controls use dark ink and
// golden-tinted yellow hover/press tones.
var appNavigationTheme = buildAppTheme(true, false)

// appSelectedControlTheme scopes selected non-navigation buttons/tabs so go-gui
// does not paint its inset label-colored focus outline inside the control. The
// shared 2px dark outer border is the single selected-state outline.
var appSelectedControlTheme = buildAppTheme(false, false)

// appSelectedFillTheme scopes selected controls that use only the golden
// highlight fill without a selected-state border. Disabling both inset and
// outside focus rings keeps clicked ticket rows free of a dark focus perimeter
// around the fill.
var appSelectedFillTheme = buildAppThemeWithoutFocusRing(false, false, false)

// appNavigationActionTheme is the rail's scoped theme for the Create action.
// It keeps the yellow rail palette and golden focus ring but retains the
// default inset button focus outline, because the action's bottom shadow
// suppresses go-gui's outside focus glow.
var appNavigationActionTheme = buildAppTheme(true, false)

// appMenuTheme is the scoped theme for native go-gui menus (MenuButton,
// ContextMenu, and app Popovers). It keeps the TorOS pale-yellow menu
// surface, golden selected-row treatment, 1px golden item rules, and the hard
// 2px black right/bottom menu border while leaving ordinary buttons and panels
// alone.
var appMenuTheme = buildAppMenuTheme()

// appPopoverHostTheme is the scoped theme for the outer go-gui Popover host.
// appPopover paints its own animated menu pane inside that host, so the host
// must carry no elevation shadow of its own; otherwise the static shadow would
// sit behind the animated pane during the opening scale and fade.
var appPopoverHostTheme = buildAppPopoverHostTheme()

func buildAppMenuTheme() gui.Theme {
	return buildAppThemeWith(false, false, true)
}

func buildAppPopoverHostTheme() gui.Theme {
	return buildAppThemeWithShadow(false, false, true, true, nil)
}

func buildAppTheme(navigation, insetFocusRing bool) gui.Theme {
	return buildAppThemeWith(navigation, insetFocusRing, false)
}

func buildAppThemeWith(navigation, insetFocusRing, menuSurface bool) gui.Theme {
	return buildAppThemeWithShadow(navigation, insetFocusRing, menuSurface, false, nil)
}

func buildAppThemeWithShadow(navigation, insetFocusRing, menuSurface, overridePopoverShadow bool, popoverShadow *gui.BoxShadow) gui.Theme {
	return buildAppThemeWithOptions(navigation, insetFocusRing, menuSurface, overridePopoverShadow, popoverShadow, false)
}

func buildAppThemeWithoutFocusRing(navigation, insetFocusRing, menuSurface bool) gui.Theme {
	return buildAppThemeWithOptions(navigation, insetFocusRing, menuSurface, false, nil, true)
}

func buildAppThemeWithOptions(navigation, insetFocusRing, menuSurface, overridePopoverShadow bool, popoverShadow *gui.BoxShadow, disableFocusRing bool) gui.Theme {
	// Seed from the light preset so shared geometry, typography, elevation,
	// and border defaults stay consistent; every palette and chrome field
	// the app relies on is set explicitly below.
	cfg := gui.ThemeLight.Cfg
	cfg.Name = "TorOS"
	cfg.ColorBackground = torOSPage
	cfg.ColorPanel = torOSPanel
	cfg.ColorInterior = torOSInputFill
	cfg.ColorHover = torOSHover
	cfg.ColorFocus = torOSActive
	cfg.ColorActive = torOSActive
	cfg.ColorBorder = torOSBorder
	cfg.ColorBorderFocus = torOSAccent
	cfg.ColorSeparator = torOSSeparator
	cfg.SizeSeparator = torOSDividerWidth
	cfg.ColorAccent = torOSAccent
	cfg.ColorSelect = torOSMenuHighlight
	cfg.ColorTextOnAccent = gui.White
	cfg.ColorTextOnSelect = torOSMenuInk
	cfg.ColorSuccess = torOSGreen
	cfg.ColorWarning = torOSOchre
	cfg.ColorError = torOSRed
	cfg.TextStyleDef.Color = torOSText
	cfg.TitlebarDark = false
	cfg.Radius = 2
	cfg.RadiusSmall = 2
	cfg.RadiusMedium = 2
	cfg.RadiusLarge = 2
	cfg.SizeScrollbar = torOSScrollbarSize
	cfg.SizeScrollbarMin = torOSScrollbarMinThumb
	// Explicit zero keeps the bar flush at the surface edge instead of
	// inheriting go-gui's default inset.
	cfg.SizeScrollbarGap = gui.SomeF(torOSScrollbarGap)
	cfg.SizeScrollbarGapEnd = gui.SomeF(torOSScrollbarGap)
	cfg.ShadowPopover = torOSShadowPopover
	cfg.ShadowDialog = nil
	cfg.FocusRing = torOSFocusRing
	if menuSurface {
		// TorOS menus are pale-yellow panes framed by a crisp 1px rule and
		// separated by a hard 2px black right/bottom border. Native menu
		// separators share the pane border color, so the scoped menu theme
		// uses the golden item rule for both.
		cfg.ColorInterior = torOSMenuPanel
		cfg.ColorBorder = torOSMenuHighlight
		cfg.ColorHover = torOSMenuHighlight
		cfg.ColorFocus = torOSMenuHighlight
		cfg.SizeBorder = 1
		cfg.SizeSeparator = 1
		cfg.ShadowPopover = torOSMenuShadow
	}
	if overridePopoverShadow {
		cfg.ShadowPopover = popoverShadow
	}
	if navigation {
		cfg.ColorHover = torOSRailHover
		cfg.ColorFocus = torOSRailPressed
		cfg.ColorActive = torOSRailPressed
		cfg.TextStyleDef.Color = torOSRailInk
		cfg.FocusRing = torOSRailFocusRing
	}
	if disableFocusRing {
		cfg.FocusRing = nil
	}
	if !insetFocusRing {
		// Never paint go-gui's inset focus ring inside controls; keyboard
		// focus uses the single outside accent FocusRing and ColorBorderFocus.
		cfg.SizeFocusRing = gui.SomeF(0)
	}
	theme := gui.ThemeMaker(cfg).With(gui.ButtonPatch{SizeBorder: gui.NoBorder})
	theme.ScrollbarStyle.ColorBackground = torOSScrollTrack
	return theme
}
