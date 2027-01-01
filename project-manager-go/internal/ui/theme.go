package ui

import "github.com/go-gui-org/go-gui/gui"

// TorOS-inspired theme tokens.
//
// The palette follows the TorOS reference (https://androidarts.com/Sony/Sony.htm):
// a light-grey default window surface, warm-grey sidebars and file panes,
// pale-yellow menus with a golden menu selection, neutral light-surface and
// neutral sidebar selections, white inputs and default buttons,
// light-grey window chrome and 2px element separators, and the distinctive
// light-blue scrollbar hardware. Blue stays a small hardware and icon accent,
// never a large UI surface. The external reference stays a design guide; the
// app ships only the swatches and geometry it uses.
const (
	torOSDividerWidth    float32 = 2
	torOSMenuBorderWidth float32 = 1
)

var (
	torOSPage                 = gui.Hex(0xDDDDDD) // default light-grey page/window background
	torOSSidebar              = gui.Hex(0xC2C2BC) // slightly darker warm-grey sidebar/file pane
	torOSPanel                = gui.Hex(0xDDDDDD) // raised panel surface
	torOSInterior             = gui.Hex(0xDDDDDD) // light-grey inset tab/checkbox fill
	torOSHover                = gui.RGBA(21, 21, 15, 20)
	torOSActive               = gui.RGBA(21, 21, 15, 42)
	torOSRailHover            = gui.Hex(0xECECE8)
	torOSRailPressed          = gui.Hex(0xDCDCD8)
	torOSRailInk              = gui.Hex(0x15150F)
	torOSNavPanel             = gui.Hex(0xDDDDDD) // main navigation rail body
	torOSSidebarSeam          = gui.Hex(0xA8A8A1) // darker separation between stacked sidebar panes
	torOSSelectionFill        = gui.Hex(0xCCCCC6) // neutral selected-row fill on light surfaces
	torOSSelectionHover       = gui.Hex(0xD6D6D0) // neutral selected-row hover on light surfaces
	torOSSelectionPressed     = gui.Hex(0xBDBDB7) // neutral selected-row press on light surfaces
	torOSSelectionBorder      = torOSAccent       // neutral selected-state edge on light surfaces
	torOSSidebarInk           = gui.Hex(0x15150F) // primary dark ink on sidebars
	torOSSidebarMutedInk      = gui.Hex(0x383832) // muted dark ink on sidebars
	torOSSidebarHover         = gui.RGBA(21, 21, 15, 20)
	torOSSidebarPressed       = gui.RGBA(21, 21, 15, 42)
	torOSSidebarSelected      = gui.Hex(0xD2D2CC) // lighter neutral selected fill on sidebars
	torOSSidebarSelectedHover = gui.Hex(0xDCDCD6)
	torOSSidebarSelectedPress = gui.Hex(0xC6C6C0)
	torOSSidebarEdge          = gui.Hex(0x454541) // dark focus edge on sidebars
	torOSSidebarRowLine       = gui.Hex(0x9C9C95) // darker 2px rule between sidebar rows
	torOSSidebarTreeLine      = gui.RGBA(21, 21, 15, 40)
	torOSSidebarIconFolder    = gui.Hex(0x8A5F12)
	torOSSidebarIconBlue      = gui.Hex(0x3F559C)
	torOSSidebarIconGreen     = gui.Hex(0x3E6E22)
	torOSSidebarIconAmber     = gui.Hex(0x7A4C12)
	torOSSidebarIconLavender  = gui.Hex(0x5548A8)
	torOSSidebarIconCyan      = gui.Hex(0x2E6F77)
	torOSSidebarIconRed       = gui.Hex(0x8C3E34)
	torOSSidebarIconPurple    = gui.Hex(0x6B2F8A)
	torOSDivider              = gui.Hex(0xB4B4AE) // 2px visible warm-grey element separator on #DDDDDD surfaces
	torOSBorder               = torOSDivider
	torOSSeparator            = torOSDivider
	torOSText                 = gui.Hex(0x15150F)
	torOSMuted                = gui.Hex(0x2C2C26)
	torOSRowLine              = torOSDivider // 2px light-grey ticket-row separator
	torOSTreeLine             = gui.RGBA(21, 21, 15, 32)
	torOSPopoverInk           = gui.RGBA(21, 21, 15, 60)
	torOSInputPlaceholder     = gui.RGBA(21, 21, 15, 130)
	torOSModalCurtain         = gui.RGBA(21, 21, 15, 192) // 75% dark scrim behind modal dialogs (50% darker than 128)
	torOSAccent               = gui.Hex(0x454541)         // dark-ink accent for focus borders and accents
	torOSBlue                 = gui.Hex(0x5668AC)         // TorOS hardware blue (small highlights only)
	torOSRed                  = gui.Hex(0x8C3E34)
	torOSGreen                = gui.Hex(0x68A941)
	torOSOchre                = gui.Hex(0x905F25)
	torOSLavender             = gui.Hex(0x7C70DA)
	torOSCyan                 = gui.Hex(0x7ABFC7)
	torOSPurple               = gui.Hex(0x8D47B3)
	torOSMenuPanel            = gui.Hex(0xF5F0D0) // TorOS pale-yellow menu surface (menus only)
	torOSMenuHighlight        = gui.Hex(0xEBCB71) // TorOS golden menu hover/selected row
	torOSMenuPressed          = gui.Hex(0xD6AE49)
	torOSMenuInk              = gui.Hex(0x15150F)
	torOSMenuBorder           = torOSBlue         // 1px blue menu outline (left edge in the reference)
	torOSMenuSeparator        = gui.Hex(0xEBCB71) // 1px golden rule between menu items
	torOSControlWhite         = gui.White         // default raised button face
	torOSControlHover         = gui.Hex(0xF2F2ED)
	torOSControlBorder        = gui.Hex(0xC8C8C4) // 1px light perimeter border
	torOSControlPressedBorder = gui.Hex(0x8A8A84) // darker perimeter while a raised button is held
	torOSControlOutset        = gui.Hex(0x858580) // 2px darker right/bottom outset edge
	torOSControlWell          = torOSSidebar      // darkened sidebar grey well for switches/checkboxes/radios
	torOSControlWellHover     = gui.Hex(0xB4B4AE)
	torOSControlWellPressed   = gui.Hex(0xA6A6A0)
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
	torOSAlertWarningFill     = gui.Hex(0xEAD3A2) // warm ochre attention alert strip (not menu yellow)
	torOSAlertWarningBorder   = torOSOchre        // ochre attention alert outline
	torOSAlertErrorFill       = torOSDangerFace   // soft brick-red failure alert strip
	torOSAlertErrorBorder     = torOSRed          // brick-red failure alert outline
	torOSInputFill            = gui.White
	torOSInputBorder          = gui.Hex(0x5668AC)
	torOSInputRecess          = gui.Hex(0x5A5A55) // darker left/top recessed input border
	torOSMarkdownSurface      = gui.Hex(0xEFECE4) // soft warm-grey Markdown reading surface
	torOSTitleBarFill         = gui.Hex(0xDDDDDD) // TorOS window title-bar face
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
	torOSSidebarFocusRing     = &gui.BoxShadow{Color: torOSSidebarEdge, Spread: 2}
	torOSScrollbarSize        = float32(15)
	torOSScrollbarMinThumb    = float32(44)
	torOSScrollbarGap         = float32(0)
	torOSScrollbarArrowSize   = float32(20)
	torOSScrollbarArrowGlyph  = float32(10)
	torOSScrollGrooveWidth    = float32(4)
	torOSScrollTrack          = gui.Hex(0xDDDDDD) // TorOS light-grey scrollbar gutter
	torOSScrollGroove         = gui.Hex(0xAAAAAA) // centered 4px track groove between arrow zones
	torOSScrollThumb          = gui.Hex(0xA0CDF0) // TorOS light-blue thumb face
	torOSScrollThumbBorder    = gui.Hex(0x5668AC) // dark blue thumb outline
	torOSScrollThumbLine      = gui.Hex(0x7999DA) // 1px thumb ridges and top/left outline
	torOSScrollTrackDark      = gui.Hex(0x4A4A46) // dark-surface scrollbar gutter
	torOSScrollGrooveDark     = gui.Hex(0x9A998F) // dark-surface scrollbar groove and arrows
	torOSScrollThumbDark      = gui.Hex(0x88AECB) // softened blue thumb on dark surfaces
	torOSScrollThumbRidgeGap  = float32(2)        // gap between repeated 1px thumb ridges
	torOSScrollThumbMaxRidges = 256
	torOSScrollThumbShadow    = &gui.BoxShadow{Color: gui.RGBA(0, 0, 0, 220), OffsetX: 2, OffsetY: 2}
	torOSProgressTrack        = torOSDivider      // TorOS grey hardware progress track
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

// appTheme returns the application's TorOS-inspired theme: a light-grey
// default background, warm-grey sidebar/file panes, pale-yellow menus, light-grey
// 2px element borders, neutral selection, and a 2px radius cap so controls
// keep their crisp hardware feel.
func appTheme() gui.Theme {
	return buildAppTheme(false, false)
}

// appNavigationTheme is the scoped theme for the far-left destination items
// and top toggle. Its active state is a flat, shadowless neutral-grey fill, so
// the outside FocusRing glow is the focus indicator; disabling go-gui's hard
// inset label-colored focus outline keeps selected nav items free of a white
// or light selection border. Inactive rail controls use dark ink and
// rail-tinted hover/press tones.
var appNavigationTheme = buildAppTheme(true, false)

// appSelectedControlTheme scopes selected non-navigation buttons/tabs so go-gui
// does not paint its inset label-colored focus outline inside the control. The
// shared 2px dark outer border is the single selected-state outline.
var appSelectedControlTheme = buildAppTheme(false, false)

// appControlTheme keeps raised action buttons on dark ink even when they are
// constructed inside the sidebar scope.
var appControlTheme = buildAppTheme(false, false)

// appSelectedFillTheme scopes selected controls that use only the neutral
// selection fill without a selected-state border. Disabling both inset and
// outside focus rings keeps clicked ticket rows free of a dark focus perimeter
// around the fill.
var appSelectedFillTheme = buildAppThemeWithoutFocusRing(false, false, false)

// appSidebarTheme is the scoped theme for sidebar and file panes. It sets
// the warm-grey surface, dark ink roles, subtle dark hover/press overlays, and
// lighter neutral-grey selection. Widgets must be constructed inside
// gui.Themed(appSidebarTheme, ...) because factories resolve theme defaults at
// construction time.
var appSidebarTheme = buildAppSidebarTheme(false)

// appSidebarSelectedControlTheme and appSidebarSelectedFillTheme keep selected
// sidebar controls on the warm-grey palette with dark ink. The fill theme disables
// the outside focus ring so selected sidebar rows stay fill-only with no
// selection border or focus perimeter.
var appSidebarSelectedControlTheme = buildAppSidebarTheme(false)
var appSidebarSelectedFillTheme = buildAppSidebarTheme(true)

// Multiline inputs use go-gui's stock scrollbar, which has no per-field
// ScrollbarCfg and reads the active theme's ScrollbarStyle instead. The stock
// bar still owns drag/hover and geometry, but paints its track and thumb
// directly over the text. Scoping input fields to a transparent-track theme
// suppresses that stock paint so the app's non-interactive draw overlay can
// paint TorOS scrollbar hardware without covering the white field.
var appInputScrollTheme = buildInputScrollTheme(appTheme())
var appSidebarInputScrollTheme = buildInputScrollTheme(appSidebarTheme)

func buildInputScrollTheme(base gui.Theme) gui.Theme {
	cfg := base.Cfg
	cfg.ColorActive = torOSScrollThumb
	theme := gui.ThemeMaker(cfg)
	theme.ScrollbarStyle.ColorBackground = gui.ColorTransparent
	return theme
}

// appNavigationActionTheme is the rail's scoped theme for the Create action.
// It keeps the light rail palette and dark focus ring but retains the default
// inset button focus outline, because the action's bottom shadow suppresses
// go-gui's outside focus glow.
var appNavigationActionTheme = buildAppTheme(true, false)

// appMenuTheme is the scoped theme for native go-gui menus (MenuButton,
// ContextMenu, and app Popovers). It keeps the TorOS pale-yellow menu surface
// with dark ink, golden selected-row treatment, 1px golden item rules, and the
// hard 2px black right/bottom menu border while leaving ordinary buttons and
// panels alone.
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

func buildAppSidebarTheme(disableFocusRing bool) gui.Theme {
	return buildAppThemeMode(false, false, false, false, nil, disableFocusRing, true)
}

func buildAppThemeWithOptions(navigation, insetFocusRing, menuSurface, overridePopoverShadow bool, popoverShadow *gui.BoxShadow, disableFocusRing bool) gui.Theme {
	return buildAppThemeMode(navigation, insetFocusRing, menuSurface, overridePopoverShadow, popoverShadow, disableFocusRing, false)
}

func buildAppThemeMode(navigation, insetFocusRing, menuSurface, overridePopoverShadow bool, popoverShadow *gui.BoxShadow, disableFocusRing, sidebar bool) gui.Theme {
	// Seed from the light preset so shared geometry, typography, elevation,
	// and border defaults stay consistent; every palette and chrome field
	// the app relies on is set explicitly below.
	cfg := gui.ThemeLight.Cfg
	cfg.Name = "TorOS"
	cfg.ColorBackground = torOSPage
	cfg.ColorPanel = torOSPanel
	cfg.ColorInterior = torOSInterior
	cfg.ColorHover = torOSHover
	cfg.ColorFocus = torOSActive
	cfg.ColorActive = torOSActive
	cfg.ColorBorder = torOSBorder
	cfg.ColorBorderFocus = torOSAccent
	cfg.ColorSeparator = torOSSeparator
	cfg.SizeSeparator = torOSDividerWidth
	cfg.ColorAccent = torOSAccent
	cfg.ColorSelect = torOSSelectionFill
	cfg.ColorTextOnAccent = gui.White
	cfg.ColorTextOnSelect = torOSText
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
		// uses the golden item rule for both. Menus keep dark ink and the
		// golden selection even though non-menu surfaces use neutral grey.
		cfg.ColorInterior = torOSMenuPanel
		cfg.ColorBorder = torOSMenuHighlight
		cfg.ColorHover = torOSMenuHighlight
		cfg.ColorFocus = torOSMenuHighlight
		cfg.ColorActive = torOSMenuPressed
		cfg.ColorSelect = torOSMenuHighlight
		cfg.ColorTextOnSelect = torOSMenuInk
		cfg.TextStyleDef.Color = torOSMenuInk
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
	if sidebar {
		// Sidebar theme: warm-grey ground, dark ink roles, subtle dark
		// overlays for flat-row hover/press, lighter neutral-grey selection, and
		// a dark focus/selection edge. Semantic fills are darkened so text
		// roles, icons, and badges remain readable on the grey ground.
		cfg.Name = "TorOS Sidebar"
		cfg.ColorBackground = torOSSidebar
		cfg.ColorPanel = torOSSidebar
		cfg.ColorInterior = torOSSidebar
		cfg.ColorHover = torOSSidebarHover
		cfg.ColorFocus = torOSSidebarPressed
		cfg.ColorActive = torOSSidebarSelected
		cfg.ColorBorder = torOSSidebarRowLine
		cfg.ColorBorderFocus = torOSSidebarEdge
		cfg.ColorSeparator = torOSSidebarRowLine
		cfg.ColorAccent = torOSSidebarEdge
		cfg.ColorSelect = torOSSidebarSelected
		cfg.ColorTextOnAccent = gui.White
		cfg.ColorTextOnSelect = torOSSidebarInk
		cfg.ColorSuccess = torOSSidebarIconGreen
		cfg.ColorWarning = torOSSidebarIconAmber
		cfg.ColorError = torOSSidebarIconRed
		cfg.ColorTextSecondary = torOSSidebarMutedInk
		cfg.ColorTextLabel = torOSSidebarMutedInk
		cfg.ColorTextPlaceholder = torOSSidebarMutedInk
		cfg.ColorTextDisabled = gui.RGBA(21, 21, 15, 150)
		cfg.TextStyleDef.Color = torOSSidebarInk
		cfg.FocusRing = torOSSidebarFocusRing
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
	theme.ScrollbarStyle.ColorBackground = appScrollbarPaletteForSurface(cfg.ColorBackground).track
	return theme
}

// appIsSidebarTheme reports whether views are being constructed under the
// sidebar scope. Widget factories resolve theme defaults at construction
// time, so sidebar-aware helpers must consult this while building sidebar
// children rather than at render time.
func appIsSidebarTheme() bool {
	return gui.CurrentTheme().ColorBackground.Eq(torOSSidebar)
}

// appSurfaceIsDark reports whether a surface fill is dark enough to pair with
// dark-surface hardware such as the dark scrollbar palette. Keying off the
// fill itself lets any light or dark theme adapt without a named-theme override.
func appSurfaceIsDark(color gui.Color) bool {
	return (299*uint32(color.R)+587*uint32(color.G)+114*uint32(color.B))/1000 < 128
}

// appMutedTextColor returns the readable muted ink for the active surface.
func appMutedTextColor() gui.Color {
	if appIsSidebarTheme() {
		return torOSSidebarMutedInk
	}
	return torOSMuted
}

// appSecondaryTextColor returns the active theme's secondary text role.
func appSecondaryTextColor() gui.Color {
	color := gui.CurrentTheme().TextStyleSecondary.Color
	if color.IsSet() {
		return color
	}
	return appMutedTextColor()
}

// appSidebarAwareColor picks the sidebar contrast variant while the
// sidebar theme is active and keeps the light-surface color otherwise.
func appSidebarAwareColor(light, sidebar gui.Color) gui.Color {
	if appIsSidebarTheme() {
		return sidebar
	}
	return light
}

func appSelectionFillColor() gui.Color {
	if appIsSidebarTheme() {
		return torOSSidebarSelected
	}
	return torOSSelectionFill
}

func appSelectionBorderColor() gui.Color {
	if appIsSidebarTheme() {
		return torOSSidebarEdge
	}
	return torOSSelectionBorder
}

func appRowDividerColor() gui.Color {
	if appIsSidebarTheme() {
		return torOSSidebarRowLine
	}
	return torOSRowLine
}

func appTreeGuideColor() gui.Color {
	if appIsSidebarTheme() {
		return torOSSidebarTreeLine
	}
	return torOSTreeLine
}
