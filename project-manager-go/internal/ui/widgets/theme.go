package widgets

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
	TorOSDividerWidth    float32 = 2
	TorOSMenuBorderWidth float32 = 1
)

var (
	TorOSPage                 = gui.Hex(0xDDDDDD) // default light-grey page/window background
	TorOSSidebar              = gui.Hex(0xC2C2BC) // slightly darker warm-grey sidebar/file pane
	TorOSPanel                = gui.Hex(0xDDDDDD) // raised panel surface
	TorOSInterior             = gui.Hex(0xDDDDDD) // light-grey inset tab/checkbox fill
	TorOSHover                = gui.RGBA(21, 21, 15, 20)
	TorOSActive               = gui.RGBA(21, 21, 15, 42)
	TorOSRailHover            = gui.Hex(0xECECE8)
	TorOSRailPressed          = gui.Hex(0xDCDCD8)
	TorOSRailInk              = gui.Hex(0x15150F)
	TorOSNavPanel             = gui.Hex(0xDDDDDD) // main navigation rail body
	TorOSSidebarSeam          = gui.Hex(0xA8A8A1) // darker separation between stacked sidebar panes
	TorOSSelectionFill        = gui.Hex(0xCCCCC6) // neutral selected-row fill on light surfaces
	TorOSSelectionHover       = gui.Hex(0xD6D6D0) // neutral selected-row hover on light surfaces
	TorOSSelectionPressed     = gui.Hex(0xBDBDB7) // neutral selected-row press on light surfaces
	TorOSSelectionBorder      = TorOSAccent       // neutral selected-state edge on light surfaces
	TorOSSidebarInk           = gui.Hex(0x15150F) // primary dark ink on sidebars
	TorOSSidebarMutedInk      = gui.Hex(0x383832) // muted dark ink on sidebars
	TorOSSidebarHover         = gui.RGBA(21, 21, 15, 20)
	TorOSSidebarPressed       = gui.RGBA(21, 21, 15, 42)
	TorOSSidebarSelected      = gui.Hex(0xD2D2CC) // lighter neutral selected fill on sidebars
	TorOSSidebarSelectedHover = gui.Hex(0xDCDCD6)
	TorOSSidebarSelectedPress = gui.Hex(0xC6C6C0)
	TorOSSidebarEdge          = gui.Hex(0x454541) // dark focus edge on sidebars
	TorOSSidebarRowLine       = gui.Hex(0x9C9C95) // darker 2px rule between sidebar rows
	TorOSSidebarTreeLine      = gui.RGBA(21, 21, 15, 40)
	TorOSSidebarIconFolder    = gui.Hex(0x8A5F12)
	TorOSSidebarIconBlue      = gui.Hex(0x3F559C)
	TorOSSidebarIconGreen     = gui.Hex(0x3E6E22)
	TorOSSidebarIconAmber     = gui.Hex(0x7A4C12)
	TorOSSidebarIconLavender  = gui.Hex(0x5548A8)
	TorOSSidebarIconCyan      = gui.Hex(0x2E6F77)
	TorOSSidebarIconRed       = gui.Hex(0x8C3E34)
	TorOSSidebarIconPurple    = gui.Hex(0x6B2F8A)
	TorOSDivider              = gui.Hex(0xB4B4AE) // 2px visible warm-grey element separator on #DDDDDD surfaces
	TorOSBorder               = TorOSDivider
	TorOSSeparator            = TorOSDivider
	TorOSText                 = gui.Hex(0x15150F)
	TorOSMuted                = gui.Hex(0x2C2C26)
	TorOSRowLine              = TorOSDivider // 2px light-grey ticket-row separator
	TorOSTreeLine             = gui.RGBA(21, 21, 15, 32)
	TorOSPopoverInk           = gui.RGBA(21, 21, 15, 60)
	TorOSInputPlaceholder     = gui.RGBA(21, 21, 15, 130)
	TorOSModalCurtain         = gui.RGBA(21, 21, 15, 192) // 75% dark scrim behind modal dialogs (50% darker than 128)
	TorOSProgressStripFill    = gui.Hex(0x454541)         // full-width modal progress strip below the header
	TorOSProgressStripInk     = gui.Hex(0xAAAAAA)         // progress strip text
	TorOSProgressStripBorder  = gui.Hex(0x000000)         // black top/bottom rules on the progress strip
	TorOSAccent               = gui.Hex(0x454541)         // dark-ink accent for focus borders and accents
	TorOSBlue                 = gui.Hex(0x5668AC)         // TorOS hardware blue (small highlights only)
	TorOSRed                  = gui.Hex(0x8C3E34)
	TorOSGreen                = gui.Hex(0x68A941)
	TorOSOchre                = gui.Hex(0x905F25)
	TorOSLavender             = gui.Hex(0x7C70DA)
	TorOSCyan                 = gui.Hex(0x7ABFC7)
	TorOSPurple               = gui.Hex(0x8D47B3)
	TorOSMenuPanel            = gui.Hex(0xF5F0D0) // TorOS pale-yellow menu surface (menus only)
	TorOSMenuHighlight        = gui.Hex(0xEBCB71) // TorOS golden menu hover/selected row
	TorOSMenuPressed          = gui.Hex(0xD6AE49)
	TorOSMenuInk              = gui.Hex(0x15150F)
	TorOSMenuBorder           = TorOSBlue         // 1px blue menu outline (left edge in the reference)
	TorOSMenuSeparator        = gui.Hex(0xEBCB71) // 1px golden rule between menu items
	TorOSControlWhite         = gui.White         // default raised button face
	TorOSControlHover         = gui.Hex(0xF2F2ED)
	TorOSControlBorder        = gui.Hex(0xC8C8C4) // 1px light perimeter border
	TorOSControlPressedBorder = gui.Hex(0x8A8A84) // darker perimeter while a raised button is held
	TorOSControlOutset        = gui.Hex(0x858580) // 2px darker right/bottom outset edge
	TorOSControlWell          = TorOSSidebar      // darkened sidebar grey well for switches/checkboxes/radios
	TorOSControlWellHover     = gui.Hex(0xB4B4AE)
	TorOSControlWellPressed   = gui.Hex(0xA6A6A0)
	TorOSControlBlue          = TorOSBlue         // 1px blue hardware control outline
	TorOSControlMark          = gui.Hex(0x000000) // black check/radio mark
	TorOSControlRecess        = gui.Hex(0x7F7F7A) // darker left/top recessed edge for hardware wells
	TorOSPrimaryFace          = gui.Hex(0xA0CDF0) // light-blue primary face shared with the scrollbar button
	TorOSPrimaryHover         = gui.Hex(0xB7DBF6) // primary hover face
	TorOSPrimaryPressed       = gui.Hex(0x86B7E4) // primary pressed face
	TorOSPrimaryEdge          = gui.Hex(0x7999DA) // 1px light-blue primary perimeter
	TorOSPrimaryBorder        = gui.Hex(0x5668AC) // dark-blue primary outset edge/outline
	TorOSDangerFace           = gui.Hex(0xEDC3BA) // muted red danger face that sits with the yellow/grey palette
	TorOSDangerHover          = gui.Hex(0xF4D5CE) // danger hover face
	TorOSDangerPressed        = gui.Hex(0xDFA69B) // danger pressed face
	TorOSDangerEdge           = gui.Hex(0xCF9084) // 1px light-red danger perimeter
	TorOSDangerBorder         = TorOSRed          // dark red danger outset edge/outline
	TorOSAlertWarningFill     = gui.Hex(0xEAD3A2) // warm ochre attention alert strip (not menu yellow)
	TorOSAlertWarningBorder   = TorOSOchre        // ochre attention alert outline
	TorOSAlertErrorFill       = TorOSDangerFace   // soft brick-red failure alert strip
	TorOSAlertErrorBorder     = TorOSRed          // brick-red failure alert outline
	TorOSInputFill            = gui.White
	TorOSInputBorder          = gui.Hex(0x5668AC)
	TorOSInputRecess          = gui.Hex(0x5A5A55) // darker left/top recessed input border
	TorOSMarkdownSurface      = gui.Hex(0xEFECE4) // soft warm-grey Markdown reading surface
	TorOSTitleBarFill         = gui.Hex(0xDDDDDD) // TorOS window title-bar face
	TorOSIconFolder           = gui.Hex(0xC18A1C) // colorful TorOS folder/tab icon accents
	TorOSIconFile             = TorOSBlue
	TorOSIconGreen            = TorOSGreen
	TorOSIconAmber            = TorOSOchre
	TorOSRibLine              = gui.Hex(0xAAAAAA) // TorOS rail title-bar ribbed tick color
	TorOSShadowPopover        = &gui.BoxShadow{Color: TorOSPopoverInk, BlurRadius: 12}
	// TorOSElevationShadow is the shared shadow border that separates and
	// elevates distinct features such as the navigation sidebar and ticket tabs.
	TorOSElevationShadow = &gui.BoxShadow{Color: gui.RGBA(21, 21, 15, 64), OffsetX: 2, OffsetY: 2}
	// TorOSMenuShadow is the hard 2px black right/bottom border on TorOS menu
	// panes; no blur keeps it a crisp hardware edge rather than a soft glow.
	TorOSMenuShadow           = &gui.BoxShadow{Color: gui.RGBA(0, 0, 0, 255), OffsetX: 2, OffsetY: 2}
	TorOSFocusRing            = &gui.BoxShadow{Color: TorOSAccent, Spread: 2}
	TorOSRailFocusRing        = &gui.BoxShadow{Color: TorOSAccent, Spread: 2}
	TorOSSidebarFocusRing     = &gui.BoxShadow{Color: TorOSSidebarEdge, Spread: 2}
	TorOSScrollbarSize        = float32(15)
	TorOSScrollbarMinThumb    = float32(44)
	TorOSScrollbarGap         = float32(0)
	TorOSScrollbarArrowSize   = float32(20)
	TorOSScrollbarArrowGlyph  = float32(10)
	TorOSScrollGrooveWidth    = float32(4)
	TorOSScrollTrack          = gui.Hex(0xDDDDDD) // TorOS light-grey scrollbar gutter
	TorOSScrollGroove         = gui.Hex(0xAAAAAA) // centered 4px track groove between arrow zones
	TorOSScrollThumb          = gui.Hex(0xA0CDF0) // TorOS light-blue thumb face
	TorOSScrollThumbBorder    = gui.Hex(0x5668AC) // dark blue thumb outline
	TorOSScrollThumbLine      = gui.Hex(0x7999DA) // 1px thumb ridges and top/left outline
	TorOSScrollTrackDark      = gui.Hex(0x4A4A46) // dark-surface scrollbar gutter
	TorOSScrollGrooveDark     = gui.Hex(0x9A998F) // dark-surface scrollbar groove and arrows
	TorOSScrollThumbDark      = gui.Hex(0x88AECB) // softened blue thumb on dark surfaces
	TorOSScrollThumbRidgeGap  = float32(2)        // gap between repeated 1px thumb ridges
	TorOSScrollThumbMaxRidges = 256
	TorOSScrollThumbShadow    = &gui.BoxShadow{Color: gui.RGBA(0, 0, 0, 220), OffsetX: 2, OffsetY: 2}
	TorOSProgressTrack        = TorOSDivider      // TorOS grey hardware progress track
	TorOSProgressFill         = gui.Hex(0xA0CDF0) // TorOS light-blue hardware progress fill
	TorOSStatusDraftBorder    = gui.Hex(0x858580)
	TorOSStatusDraftInk       = gui.Hex(0x454541)
	TorOSStatusProgressBorder = gui.Hex(0x6E8FD0)
	TorOSStatusProgressInk    = gui.Hex(0x273E72)
	TorOSStatusBlockedBorder  = gui.Hex(0xB87266)
	TorOSStatusBlockedInk     = gui.Hex(0x78352D)
	TorOSStatusDoneBorder     = gui.Hex(0x6F9B57)
	TorOSStatusDoneInk        = gui.Hex(0x365D26)
	TorOSNavRailShadow        = &gui.BoxShadow{Color: gui.RGBA(0, 0, 0, 255), OffsetX: 3, OffsetY: 0}
	// TorOSNavRowBorder is the 1px opaque black top/bottom rule that marks the
	// active ticket row without covering the list scrollbar.
	TorOSNavRowBorder = gui.RGBA(0, 0, 0, 255)
)

// AppTheme returns the application's TorOS-inspired theme: a light-grey
// default background, warm-grey sidebar/file panes, pale-yellow menus, light-grey
// 2px element borders, neutral selection, and a 2px radius cap so controls
// keep their crisp hardware feel.
func AppTheme() gui.Theme {
	return BuildAppTheme(false, false)
}

// AppNavigationTheme is the scoped theme for the far-left destination items
// and top toggle. Its active state is a flat, shadowless neutral-grey fill, so
// the outside FocusRing glow is the focus indicator; disabling go-gui's hard
// inset label-colored focus outline keeps selected nav items free of a white
// or light selection border. Inactive rail controls use dark ink and
// rail-tinted hover/press tones.
var AppNavigationTheme = BuildAppTheme(true, false)

// AppSelectedControlTheme scopes selected non-navigation buttons/tabs so go-gui
// does not paint its inset label-colored focus outline inside the control. The
// shared 2px dark outer border is the single selected-state outline.
var AppSelectedControlTheme = BuildAppTheme(false, false)

// AppControlTheme keeps raised action buttons on dark ink even when they are
// constructed inside the sidebar scope.
var AppControlTheme = BuildAppTheme(false, false)

// AppSelectedFillTheme scopes selected controls that use only the neutral
// selection fill without a selected-state border. Disabling both inset and
// outside focus rings keeps clicked ticket rows free of a dark focus perimeter
// around the fill.
var AppSelectedFillTheme = BuildAppThemeWithoutFocusRing(false, false, false)

// AppSidebarTheme is the scoped theme for sidebar and file panes. It sets
// the warm-grey surface, dark ink roles, subtle dark hover/press overlays, and
// lighter neutral-grey selection. Widgets must be constructed inside
// gui.Themed(AppSidebarTheme, ...) because factories resolve theme defaults at
// construction time.
var AppSidebarTheme = BuildAppSidebarTheme(false)

// AppSidebarSelectedControlTheme and AppSidebarSelectedFillTheme keep selected
// sidebar controls on the warm-grey palette with dark ink. The fill theme disables
// the outside focus ring so selected sidebar rows stay fill-only with no
// selection border or focus perimeter.
var AppSidebarSelectedControlTheme = BuildAppSidebarTheme(false)
var AppSidebarSelectedFillTheme = BuildAppSidebarTheme(true)

// Multiline inputs use go-gui's stock scrollbar, which has no per-field
// ScrollbarCfg and reads the active theme's ScrollbarStyle instead. The stock
// bar still owns drag/hover and geometry, but paints its track and thumb
// directly over the text. Scoping input fields to a transparent-track theme
// suppresses that stock paint so the app's non-interactive draw overlay can
// paint TorOS scrollbar hardware without covering the white field.
var AppInputScrollTheme = BuildInputScrollTheme(AppTheme())
var AppSidebarInputScrollTheme = BuildInputScrollTheme(AppSidebarTheme)

func BuildInputScrollTheme(base gui.Theme) gui.Theme {
	cfg := base.Cfg
	cfg.ColorActive = TorOSScrollThumb
	theme := gui.ThemeMaker(cfg)
	theme.ScrollbarStyle.ColorBackground = gui.ColorTransparent
	return theme
}

// AppNavigationActionTheme is the rail's scoped theme for the Create action.
// It keeps the light rail palette and dark focus ring but retains the default
// inset button focus outline, because the action's bottom shadow suppresses
// go-gui's outside focus glow.
var AppNavigationActionTheme = BuildAppTheme(true, false)

// AppMenuTheme is the scoped theme for native go-gui menus (MenuButton,
// ContextMenu, and app Popovers). It keeps the TorOS pale-yellow menu surface
// with dark ink, golden selected-row treatment, 1px golden item rules, and the
// hard 2px black right/bottom menu border while leaving ordinary buttons and
// panels alone.
var AppMenuTheme = BuildAppMenuTheme()

// AppBorderlessContextMenuTheme is AppMenuTheme for ContextMenu's embedded
// content wrapper without the menu theme's default 1px container border. It is
// used by AppBorderlessContextMenu for flush embedded rows: the wrapper would
// otherwise inset a row by 1px and leave a surface-coloured ring around its
// hover and selection fills. The popup menu still takes its explicit
// ContextMenuCfg border/outline.
var AppBorderlessContextMenuTheme = BuildAppBorderlessContextMenuTheme()

// AppPopoverHostTheme is the scoped theme for the outer go-gui Popover host.
// AppPopover paints its own animated menu pane inside that host, so the host
// must carry no elevation shadow of its own; otherwise the static shadow would
// sit behind the animated pane during the opening scale and fade.
var AppPopoverHostTheme = BuildAppPopoverHostTheme()

func BuildAppMenuTheme() gui.Theme {
	return BuildAppThemeWith(false, false, true)
}

func BuildAppBorderlessContextMenuTheme() gui.Theme {
	// ThemeMaker derives container styles from Cfg at build time, so use the
	// borderless rebuild rather than mutating Theme.Cfg after the fact.
	return BuildAppMenuTheme().WithBorders(false)
}

func BuildAppPopoverHostTheme() gui.Theme {
	return BuildAppThemeWithShadow(false, false, true, true, nil)
}

func BuildAppTheme(navigation, insetFocusRing bool) gui.Theme {
	return BuildAppThemeWith(navigation, insetFocusRing, false)
}

func BuildAppThemeWith(navigation, insetFocusRing, menuSurface bool) gui.Theme {
	return BuildAppThemeWithShadow(navigation, insetFocusRing, menuSurface, false, nil)
}

func BuildAppThemeWithShadow(navigation, insetFocusRing, menuSurface, overridePopoverShadow bool, popoverShadow *gui.BoxShadow) gui.Theme {
	return BuildAppThemeWithOptions(navigation, insetFocusRing, menuSurface, overridePopoverShadow, popoverShadow, false)
}

func BuildAppThemeWithoutFocusRing(navigation, insetFocusRing, menuSurface bool) gui.Theme {
	return BuildAppThemeWithOptions(navigation, insetFocusRing, menuSurface, false, nil, true)
}

func BuildAppSidebarTheme(disableFocusRing bool) gui.Theme {
	return BuildAppThemeMode(false, false, false, false, nil, disableFocusRing, true)
}

func BuildAppThemeWithOptions(navigation, insetFocusRing, menuSurface, overridePopoverShadow bool, popoverShadow *gui.BoxShadow, disableFocusRing bool) gui.Theme {
	return BuildAppThemeMode(navigation, insetFocusRing, menuSurface, overridePopoverShadow, popoverShadow, disableFocusRing, false)
}

func BuildAppThemeMode(navigation, insetFocusRing, menuSurface, overridePopoverShadow bool, popoverShadow *gui.BoxShadow, disableFocusRing, sidebar bool) gui.Theme {
	// Seed from the light preset so shared geometry, typography, elevation,
	// and border defaults stay consistent; every palette and chrome field
	// the app relies on is set explicitly below.
	cfg := gui.ThemeLight.Cfg
	cfg.Name = "TorOS"
	cfg.ColorBackground = TorOSPage
	cfg.ColorPanel = TorOSPanel
	cfg.ColorInterior = TorOSInterior
	cfg.ColorHover = TorOSHover
	cfg.ColorFocus = TorOSActive
	cfg.ColorActive = TorOSActive
	cfg.ColorBorder = TorOSBorder
	cfg.ColorBorderFocus = TorOSAccent
	cfg.ColorSeparator = TorOSSeparator
	cfg.SizeSeparator = TorOSDividerWidth
	cfg.ColorAccent = TorOSAccent
	cfg.ColorSelect = TorOSSelectionFill
	cfg.ColorTextOnAccent = gui.White
	cfg.ColorTextOnSelect = TorOSText
	cfg.ColorSuccess = TorOSGreen
	cfg.ColorWarning = TorOSOchre
	cfg.ColorError = TorOSRed
	cfg.TextStyleDef.Color = TorOSText
	cfg.TitlebarDark = false
	cfg.Radius = 2
	cfg.RadiusSmall = 2
	cfg.RadiusMedium = 2
	cfg.RadiusLarge = 2
	cfg.SizeScrollbar = TorOSScrollbarSize
	cfg.SizeScrollbarMin = TorOSScrollbarMinThumb
	// Explicit zero keeps the bar flush at the surface edge instead of
	// inheriting go-gui's default inset.
	cfg.SizeScrollbarGap = gui.SomeF(TorOSScrollbarGap)
	cfg.SizeScrollbarGapEnd = gui.SomeF(TorOSScrollbarGap)
	cfg.ShadowPopover = TorOSShadowPopover
	cfg.ShadowDialog = nil
	cfg.FocusRing = TorOSFocusRing
	if menuSurface {
		// TorOS menus are pale-yellow panes framed by a crisp 1px rule and
		// separated by a hard 2px black right/bottom border. Native menu
		// separators share the pane border color, so the scoped menu theme
		// uses the golden item rule for both. Menus keep dark ink and the
		// golden selection even though non-menu surfaces use neutral grey.
		cfg.ColorInterior = TorOSMenuPanel
		cfg.ColorBorder = TorOSMenuHighlight
		cfg.ColorHover = TorOSMenuHighlight
		cfg.ColorFocus = TorOSMenuHighlight
		cfg.ColorActive = TorOSMenuPressed
		cfg.ColorSelect = TorOSMenuHighlight
		cfg.ColorTextOnSelect = TorOSMenuInk
		cfg.TextStyleDef.Color = TorOSMenuInk
		cfg.SizeBorder = 1
		cfg.SizeSeparator = 1
		cfg.ShadowPopover = TorOSMenuShadow
	}
	if overridePopoverShadow {
		cfg.ShadowPopover = popoverShadow
	}
	if navigation {
		cfg.ColorHover = TorOSRailHover
		cfg.ColorFocus = TorOSRailPressed
		cfg.ColorActive = TorOSRailPressed
		cfg.TextStyleDef.Color = TorOSRailInk
		cfg.FocusRing = TorOSRailFocusRing
	}
	if sidebar {
		// Sidebar theme: warm-grey ground, dark ink roles, subtle dark
		// overlays for flat-row hover/press, lighter neutral-grey selection, and
		// a dark focus/selection edge. Semantic fills are darkened so text
		// roles, icons, and badges remain readable on the grey ground.
		cfg.Name = "TorOS Sidebar"
		cfg.ColorBackground = TorOSSidebar
		cfg.ColorPanel = TorOSSidebar
		cfg.ColorInterior = TorOSSidebar
		cfg.ColorHover = TorOSSidebarHover
		cfg.ColorFocus = TorOSSidebarPressed
		cfg.ColorActive = TorOSSidebarSelected
		cfg.ColorBorder = TorOSSidebarRowLine
		cfg.ColorBorderFocus = TorOSSidebarEdge
		cfg.ColorSeparator = TorOSSidebarRowLine
		cfg.ColorAccent = TorOSSidebarEdge
		cfg.ColorSelect = TorOSSidebarSelected
		cfg.ColorTextOnAccent = gui.White
		cfg.ColorTextOnSelect = TorOSSidebarInk
		cfg.ColorSuccess = TorOSSidebarIconGreen
		cfg.ColorWarning = TorOSSidebarIconAmber
		cfg.ColorError = TorOSSidebarIconRed
		cfg.ColorTextSecondary = TorOSSidebarMutedInk
		cfg.ColorTextLabel = TorOSSidebarMutedInk
		cfg.ColorTextPlaceholder = TorOSSidebarMutedInk
		cfg.ColorTextDisabled = gui.RGBA(21, 21, 15, 150)
		cfg.TextStyleDef.Color = TorOSSidebarInk
		cfg.FocusRing = TorOSSidebarFocusRing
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
	theme.ScrollbarStyle.ColorBackground = AppScrollbarPaletteForSurface(cfg.ColorBackground).Track
	return theme
}

// AppIsSidebarTheme reports whether views are being constructed under the
// sidebar scope. Widget factories resolve theme defaults at construction
// time, so sidebar-aware helpers must consult this while building sidebar
// children rather than at render time.
func AppIsSidebarTheme() bool {
	return gui.CurrentTheme().ColorBackground.Eq(TorOSSidebar)
}

// AppSurfaceIsDark reports whether a surface fill is dark enough to pair with
// dark-surface hardware such as the dark scrollbar palette. Keying off the
// fill itself lets any light or dark theme adapt without a named-theme override.
func AppSurfaceIsDark(color gui.Color) bool {
	return (299*uint32(color.R)+587*uint32(color.G)+114*uint32(color.B))/1000 < 128
}

// AppMutedTextColor returns the readable muted ink for the active surface.
func AppMutedTextColor() gui.Color {
	if AppIsSidebarTheme() {
		return TorOSSidebarMutedInk
	}
	return TorOSMuted
}

// AppSecondaryTextColor returns the active theme's secondary text role.
func AppSecondaryTextColor() gui.Color {
	color := gui.CurrentTheme().TextStyleSecondary.Color
	if color.IsSet() {
		return color
	}
	return AppMutedTextColor()
}

// AppSidebarAwareColor picks the sidebar contrast variant while the
// sidebar theme is active and keeps the light-surface color otherwise.
func AppSidebarAwareColor(light, sidebar gui.Color) gui.Color {
	if AppIsSidebarTheme() {
		return sidebar
	}
	return light
}

func AppSelectionFillColor() gui.Color {
	if AppIsSidebarTheme() {
		return TorOSSidebarSelected
	}
	return TorOSSelectionFill
}

func AppSelectionBorderColor() gui.Color {
	if AppIsSidebarTheme() {
		return TorOSSidebarEdge
	}
	return TorOSSelectionBorder
}

func AppRowDividerColor() gui.Color {
	if AppIsSidebarTheme() {
		return TorOSSidebarRowLine
	}
	return TorOSRowLine
}

func AppTreeGuideColor() gui.Color {
	if AppIsSidebarTheme() {
		return TorOSSidebarTreeLine
	}
	return TorOSTreeLine
}
