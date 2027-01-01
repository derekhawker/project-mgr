package widgets

import (
	"fmt"
	"hash/fnv"
	"sort"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	dropdownQueryNamespace  = "app-dropdown-query"
	dropdownActiveNamespace = "app-dropdown-active"
)

// Icon paths mirror app/packages/ui-lib/Icon.jsx so native controls carry the
// same glyphs as the Tauri application.
var AppIconPaths = map[string]string{
	"plus":           "M8 3v10M3 8h10",
	"chevron":        "M4 6l4 4 4-4",
	"chevronUp":      "M4 10l4-4 4 4",
	"chevronLeft":    "M10 4l-4 4 4 4",
	"chevronRight":   "M6 4l4 4-4 4",
	"copy":           "M5.5 5.5h8v8h-8zM3 10.5V2.5h7",
	"external":       "M9.5 2.5h4v4M13.5 2.5 7.5 8.5M12 9v4.5H2.5V4H7",
	"check":          "M3 8.5 6.5 12 13 4",
	"checkmark-o":    "M8 1.5a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13ZM5 8.2 7.2 10.4 11 6.2",
	"close":          "M4 4l8 8M12 4l-8 8",
	"branch":         "M4 3v10m8-10v3a2.5 2.5 0 0 1-2.5 2.5H6.5A2.5 2.5 0 0 0 4 11m8-4a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5ZM4 15a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5Z",
	"folder":         "M1.5 4.5h5l1.5 1.5h6.5v7h-13zM1.5 4.5v-2h4l1.5 2",
	"folderOpen":     "M1.5 5.5h13l-1.5 7H3l-1.5-7ZM1.5 5.5V3h4l1.5 1.5h4",
	"circleX":        "M8 1.5a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13ZM5.5 5.5l5 5m0-5-5 5",
	"caution":        "M8 1.5 15 14H1L8 1.5Zm0 4.2v4.1m0 2.1v.1",
	"pause":          "M8 1.5a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13ZM6 5.5v5m4-5v5",
	"terminal":       "M1.5 2.5h13v11h-13zM1.5 5.5h13M4 8l2 1.5L4 11m4-.1h2",
	"ticket":         "M2 3h12v3a2 2 0 0 0 0 4v3H2v-3a2 2 0 0 0 0-4V3Zm4 2v1m0 2v1m0 2v1",
	"refresh":        "M13 5.5A5.5 5.5 0 1 0 13.5 9M13 2.5v3h-3",
	"questionBubble": "M1.5 2.5h13v9H8l-3.5 3v-3h-3zM5.5 5.2a2 2 0 1 1 3.5 1.4C8 7.3 7.5 7.7 7.5 8.7m0 1.2v.1",
	"questionMark":   "M8 1.5a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13ZM6.1 6.1a1.9 1.9 0 1 1 3.1 1.4c-.7.5-1.2.9-1.2 1.8m0 1.1v.1",
	"fileText":       "M3 1.5h6l4 4v9H3zM9 1.5v4h4M5 8h6M5 10.5h6",
	"pin":            "M9.5 1.5 14.5 6.5M8 3l-2 4-3 1 4 4 1-3 4-2M3 13l3-3",
	"trash":          "M3 4h10M6 4V2.5h4V4m-6 0 .8 9.5h6.4L12 4",
	"pencil":         "M10.8 2.2l3 3L6 13l-3.5.5L3 10l7.8-7.8ZM9.5 3.5l3 3",
	"menu":           "M2.5 4.5h11M2.5 8h11M2.5 11.5h11",
	"play":           "M4.5 2.5 13 8 4.5 13.5Z",
	"list":           "M2.5 3.5h11m-11 4h6m-6 4h6m2 0h2.5m-2-2 2 2-2 2",
	"ports":          "M2 4h12v8H2zM5 4v3h6V4M5 10h.1M8 10h.1M11 10h.1",
	"settings":       "M8 5.3a2.7 2.7 0 1 0 0 5.4 2.7 2.7 0 0 0 0-5.4ZM6.8 1.6h2.4l.4 1.7c.5.2.9.4 1.3.8l1.6-.6 1.2 2.1-1.3 1v1.6l1.3 1-1.2 2.1-1.6-.6c-.4.3-.8.6-1.3.8l-.4 1.7H6.8l-.4-1.7c-.5-.2-.9-.4-1.3-.8l-1.6.6-1.2-2.1 1.3-1V6.9l-1.3-1 1.2-2.1 1.6.6c.4-.3.8-.6 1.3-.8l.4-1.7Z",
}

func AppIconSvg(name string) string {
	path := AppIconPaths[name]
	if path == "" {
		return ""
	}
	// A 16px viewBox matches the Tauri icon set. Stroke geometry stays crisp
	// at the compact sizes used in rows and buttons.
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="%s"/></svg>`, path)
}

func AppIconCfg(name string, size float32, color gui.Color) gui.IconCfg {
	cfg := gui.IconCfg{SvgData: AppIconSvg(name), Size: size}
	if color.IsSet() {
		cfg.Color = color
	}
	return cfg
}

func AppIcon(name string, size float32, color gui.Color) gui.View {
	return gui.Icon(AppIconCfg(name, size, color))
}

func MutedIconColor() gui.Color {
	return gui.CurrentTheme().TextStyleBodySmall.Color
}

// AppDecorativeIconColor gives file, folder, status, and tab icons the
// colorful TorOS hardware palette while structural chevrons stay muted. On
// the sidebar scope the accents switch to darker variants so icons keep
// clear contrast against the slate ground.
func AppDecorativeIconColor(name string) gui.Color {
	sidebar := AppIsSidebarTheme()
	switch name {
	case "folder", "folderOpen":
		return AppSidebarAwareColor(TorOSIconFolder, TorOSSidebarIconFolder)
	case "fileText":
		return AppSidebarAwareColor(TorOSIconFile, TorOSSidebarIconBlue)
	case "terminal":
		return AppSidebarAwareColor(TorOSIconGreen, TorOSSidebarIconGreen)
	case "ticket", "questionBubble", "questionMark", "refresh", "plus":
		return AppSidebarAwareColor(TorOSBlue, TorOSSidebarIconBlue)
	case "branch":
		return AppSidebarAwareColor(TorOSLavender, TorOSSidebarIconLavender)
	case "ports":
		return AppSidebarAwareColor(TorOSCyan, TorOSSidebarIconCyan)
	case "list", "caution":
		return AppSidebarAwareColor(TorOSIconAmber, TorOSSidebarIconAmber)
	case "trash", "circleX":
		return AppSidebarAwareColor(TorOSRed, TorOSSidebarIconRed)
	case "pencil":
		return AppSidebarAwareColor(TorOSPurple, TorOSSidebarIconPurple)
	case "pause":
		return AppSidebarAwareColor(TorOSOchre, TorOSSidebarIconAmber)
	case "check", "checkmark-o":
		return AppSidebarAwareColor(TorOSIconGreen, TorOSSidebarIconGreen)
	default:
		if sidebar {
			return TorOSSidebarInk
		}
		return MutedIconColor()
	}
}

// AppDecorativeIcon renders a non-button icon with its semantic TorOS accent.
func AppDecorativeIcon(name string, size float32) gui.View {
	return AppIcon(name, size, AppDecorativeIconColor(name))
}

// AppButtonIconOpacity keeps an icon-only default-variant button's glyph
// slightly quieter than its label color. Every other button icon uses full
// label ink.
const AppButtonIconOpacity float32 = 0.75

// AppButtonTextColor is the dark label ink shared by TorOS action buttons.
// Primary and danger faces also keep dark ink labels, so an icon paired with
// button text matches this color across every variant.
func AppButtonTextColor() gui.Color {
	theme := gui.CurrentTheme()
	color := theme.TextStyleDef.Color
	if !color.IsSet() {
		color = theme.TextStyleBodySmall.Color
	}
	if !color.IsSet() {
		color = TorOSText
	}
	return color
}

// AppButtonIconColor returns a set icon tint for an icon-only button variant.
// Icons are full label ink whenever the button is not the default variant
// (secondary); only a default icon-only control keeps the slightly quieter
// opacity. Callers whose button carries text use AppButtonTextColor so the
// icon matches the label.
func AppButtonIconColor(variant gui.ButtonVariant) gui.Color {
	color := AppButtonTextColor()
	if variant != gui.ButtonSecondary {
		return color
	}
	return color.WithOpacity(AppButtonIconOpacity)
}

// AppMenuIconColor is the black ink required for every icon inside a menu
// list, independent of the menu row's text or hover state.
func AppMenuIconColor() gui.Color {
	return TorOSMenuInk
}

// AppMenuIcon renders a black menu-list icon.
func AppMenuIcon(name string, size float32) gui.View {
	return AppIcon(name, size, AppMenuIconColor())
}

func StableWidgetID(prefix, key string) string {
	hasher := fnv.New64a()
	_, _ = hasher.Write([]byte(key))
	return fmt.Sprintf("%s-%x", prefix, hasher.Sum64())
}

func SortedSelectOptions(options []gui.SelectOption) []gui.SelectOption {
	sorted := append([]gui.SelectOption(nil), options...)
	sort.SliceStable(sorted, func(i, j int) bool {
		left := strings.ToLower(sorted[i].Label)
		right := strings.ToLower(sorted[j].Label)
		if left != right {
			return left < right
		}
		return sorted[i].Label < sorted[j].Label
	})
	return sorted
}

type OptionDropdownConfig struct {
	ID        string
	A11YLabel string
	Options   []gui.SelectOption
	Selected  string
	Disabled  bool
	Padding   gui.Padding
	MinWidth  float32
	PaneWidth float32
	MaxHeight float32
	OnSelect  func(string, gui.EventCtx)
}

// OptionDropdown uses a filterable menu when a list is long enough that
// scanning it becomes work, and a plain select otherwise. PaneWidth and
// MaxHeight size the menu pane independently from the trigger.
func OptionDropdown(cfg OptionDropdownConfig) gui.View {
	options := SortedSelectOptions(cfg.Options)
	var selectedValues []string
	if cfg.Selected != "" {
		selectedValues = []string{cfg.Selected}
	}
	return AppDropdown(AppDropdownConfig{
		ID: cfg.ID, A11YLabel: cfg.A11YLabel,
		Options: options, Selected: selectedValues,
		Filterable: len(options) > 7, Disabled: cfg.Disabled,
		MinWidth: cfg.MinWidth, PaneWidth: cfg.PaneWidth, MaxHeight: cfg.MaxHeight,
		Padding: cfg.Padding,
		OnPick: func(values []string, ctx gui.EventCtx) {
			if len(values) > 0 && cfg.OnSelect != nil {
				cfg.OnSelect(values[0], ctx)
			}
		},
	})
}

// AppDropdownSection is one non-clickable heading and its option rows within
// a grouped AppDropdown menu. ID must be unique within the dropdown so the
// heading keeps a stable widget ID; FilterText carries optional extra search
// terms (for example provider/company slugs) beyond Label.
type AppDropdownSection struct {
	ID         string
	Label      string
	FilterText string
	Options    []gui.SelectOption
}

// AppDropdownConfig is the single shared dropdown implementation used by
// AppSelect and AppCombobox. Every dropdown renders through the same scoped
// TorOS menu popover, the same shared AppScrollable list wrapper, full-width
// golden item dividers, highlighted selected rows, yellow open trigger state,
// and the same default button chrome as ordinary actions. The default
// ButtonSecondary variant keeps repository/workspace pickers visually matched
// to neighboring buttons. Keeping one primitive prevents the styling and
// scrollbar drift that per-widget go-gui selects allowed.
// Shared model-selector geometry and padding live with the dropdown control
// rather than in feature code.
const (
	AppModelSelectorTriggerWidth  float32 = 360
	AppModelSelectorMenuWidth     float32 = 600
	AppModelSelectorMenuMaxHeight float32 = 550
)

var AppModelSelectorPadding = gui.NewPadding(3, 6, 3, 6)

type AppDropdownConfig struct {
	ID          string
	Label       string
	A11YLabel   string
	Placeholder string
	// Options renders when Sections is empty. When Sections is non-empty,
	// Sections defines the complete option list and Options is ignored.
	Options    []gui.SelectOption
	Sections   []AppDropdownSection
	Selected   []string
	Variant    gui.ButtonVariant
	Multiple   bool
	Fill       bool
	Filterable bool
	Disabled   bool
	MinWidth   float32
	PaneWidth  float32
	MaxHeight  float32
	Padding    gui.Padding
	OnPick     func(values []string, ctx gui.EventCtx)
}

func AppDropdown(cfg AppDropdownConfig) gui.View {
	if cfg.ID == "" {
		cfg.ID = "dropdown"
	}
	if cfg.A11YLabel == "" {
		cfg.A11YLabel = cfg.Label
	}
	if cfg.Placeholder == "" {
		cfg.Placeholder = "Select…"
	}
	if len(cfg.Options) == 0 && cfg.Placeholder == "" {
		cfg.Placeholder = "Select…"
	}
	width := cfg.MinWidth
	if width <= 0 {
		if cfg.Fill {
			width = 360
		} else {
			width = 240
		}
	}
	if width < 120 {
		width = 120
	}
	if cfg.MaxHeight <= 0 {
		cfg.MaxHeight = 220
	}
	padding := cfg.Padding
	if !padding.IsSet() {
		padding = gui.NewPadding(4, 8, 4, 8)
	}
	paneWidth := cfg.PaneWidth
	if paneWidth <= 0 {
		paneWidth = width
	}
	popoverID := cfg.ID + "-popover"
	// Capture the label style from the enclosing surface before entering the
	// yellow menu theme: a dropdown field in a sidebar keeps dark label
	// ink while its popover remains a yellow menu.
	outerLabelStyle := gui.CurrentTheme().TextStyleBodySmall
	field := gui.Themed(AppMenuTheme, func(win *gui.Window) gui.View {
		if win == nil {
			return nil
		}
		open := AppPopoverIsOpen(win, popoverID)
		filterFocusID := ""
		listScrollID := ""
		if cfg.Filterable {
			popoverEffectiveID := win.EffID(popoverID)
			filterFocusID = gui.ScopeID(popoverEffectiveID, "popup", cfg.ID+"-filter")
			listScrollID = gui.ScopeID(popoverEffectiveID, "popup", popoverID+"-list")
		}
		fullSelectedLabel := AppDropdownSelectedLabel(appDropdownAllOptions(cfg), cfg.Selected, cfg.Placeholder)
		selectedLabel := fullSelectedLabel
		textStyle := gui.CurrentTheme().TextStyleBody
		if selectedLabel == cfg.Placeholder {
			textStyle = gui.CurrentTheme().TextStylePlaceholder
		} else {
			textStyle.Color = TorOSMenuInk
		}
		const (
			appDropdownTriggerSpacing float32 = 6
			appDropdownChevronSize    float32 = 12
		)
		labelMaxWidth := width - padding.Width() - 2*gui.CurrentTheme().SizeBorder -
			(2 * appDropdownTriggerSpacing) - appDropdownChevronSize
		selectedLabel = AppTruncateTextEnd(win, selectedLabel, textStyle, labelMaxWidth)
		labelTruncated := selectedLabel != fullSelectedLabel
		chevronColor := textStyle.Color
		if !chevronColor.IsSet() {
			chevronColor = AppButtonTextColor()
		}
		variant := cfg.Variant
		if variant == 0 {
			variant = gui.ButtonSecondary
		}
		fieldCfg := gui.ButtonCfg{
			ID: cfg.ID, A11YCfg: gui.A11YCfg{A11YLabel: cfg.A11YLabel},
			A11YState: AppDropdownA11YState(open),
			Sizing:    gui.FixedFit, Width: width, MinHeight: 28,
			Padding: padding, HAlign: gui.Some(gui.HAlignStart), VAlign: gui.Some(gui.VAlignMiddle),
			Variant: variant, Radius: gui.RadiusPx(AppButtonCornerRadius),
			SizeBorder: gui.BorderThin, Disabled: cfg.Disabled,
			Colors: AppDropdownButtonColors(open),
			Content: []gui.View{
				gui.Row(gui.ContainerCfg{
					Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(appDropdownTriggerSpacing),
					VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
					Content: []gui.View{
						gui.Text(gui.TextCfg{Text: selectedLabel, TextStyle: textStyle, Mode: gui.TextModeSingleLine, Sizing: gui.FillFit}),
						gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}),
						AppChevronIcon(win, cfg.ID+"-chevron", appDropdownChevronSize, chevronColor, false, open),
					},
				}),
			},
		}
		if open {
			fieldCfg.Shadow = AppNoShadow
		}
		var trigger gui.View
		trigger = AppPopover(win, gui.PopoverCfg{
			ID: popoverID, A11YCfg: gui.A11YCfg{A11YLabel: cfg.A11YLabel},
			OverlayCfg: gui.OverlayCfg{Placement: gui.PlacementBottomStart}, Padding: gui.NoPadding,
			Colors: AppMenuPopoverColors(), SizeBorder: gui.BorderThin,
			Radius: gui.RadiusPx(AppButtonCornerRadius),
			Trigger: func(toggle func(gui.EventCtx)) gui.View {
				// AppPopover's generic trigger toggle is the same state
				// transition; wire it through OnClick on the field button
				// and wait for release before opening or closing.
				onPress, onClick := AppPopoverTriggerHandlers(popoverID, toggle, func(ctx gui.EventCtx) {
					AppSetDropdownQuery(ctx.Window, cfg.ID, "")
					if cfg.Filterable {
						options := appDropdownVisibleOptions(cfg, "")
						setAppDropdownActive(ctx.Window, cfg.ID, appDropdownSelectedIndex(cfg.Selected, options))
						if listScrollID != "" {
							ctx.Window.ScrollVerticalTo(listScrollID, 0)
						}
					}
					if filterFocusID != "" {
						ctx.Window.QueueCommand(func(win *gui.Window) {
							win.SetFocus(filterFocusID)
						})
					}
				})
				fieldCfg.OnClick = onClick
				triggerView := AppButtonWithPress(fieldCfg, onPress)
				if labelTruncated {
					triggerView = AppTooltip(win, gui.WithTooltipCfg{
						ID: cfg.ID + "-tooltip", Text: fullSelectedLabel,
						Content: []gui.View{triggerView},
					})
				}
				return triggerView
			},
			Content: []gui.View{AppDropdownPane(win, cfg, popoverID, paneWidth)},
		})
		if cfg.Label == "" {
			return trigger
		}
		return gui.Column(gui.ContainerCfg{
			Sizing: gui.FitFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(2),
			SizeBorder: gui.NoBorder,
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: cfg.Label, TextStyle: outerLabelStyle, Sizing: gui.FitFit}),
				trigger,
			},
		})
	})
	return field
}

// AppTruncateTextEnd fits text within maxWidth by cutting at a rune boundary
// and appending an ellipsis. It measures against the window's text layout so
// dropdown labels stay within their trigger field on every platform.
func AppTruncateTextEnd(window *gui.Window, text string, style gui.TextStyle, maxWidth float32) string {
	if window == nil || maxWidth <= 0 || window.TextWidth(text, style) <= maxWidth {
		return text
	}
	const ellipsis = "…"
	if window.TextWidth(ellipsis, style) > maxWidth {
		return ellipsis
	}
	runes := []rune(text)
	best := ellipsis
	lo, hi := 0, len(runes)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		candidate := string(runes[:mid]) + ellipsis
		if window.TextWidth(candidate, style) <= maxWidth {
			best = candidate
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best
}

// AppDropdownButtonColors returns the shared default-button trigger palette
// while closed and the yellow menu-open state while the pane is open.
func AppDropdownButtonColors(open bool) gui.ColorSet {
	if open {
		return gui.ColorSet{
			Base: TorOSMenuHighlight, Hover: TorOSMenuHighlight, Click: TorOSMenuPressed,
			Focus: TorOSMenuHighlight, Border: TorOSMenuBorder, BorderFocus: TorOSMenuBorder,
		}
	}
	return gui.ColorSet{
		Base: TorOSControlWhite, Hover: TorOSControlHover, Click: TorOSActive,
		Focus: TorOSControlWhite, Border: TorOSControlBorder, BorderFocus: gui.ColorTransparent,
	}
}

func AppDropdownA11YState(open bool) gui.AccessState {
	if open {
		return gui.AccessStateExpanded
	}
	return 0
}

func appDropdownAllOptions(cfg AppDropdownConfig) []gui.SelectOption {
	if len(cfg.Sections) == 0 {
		return cfg.Options
	}
	total := 0
	for _, section := range cfg.Sections {
		total += len(section.Options)
	}
	options := make([]gui.SelectOption, 0, total)
	for _, section := range cfg.Sections {
		options = append(options, section.Options...)
	}
	return options
}

func AppDropdownSelectedLabel(options []gui.SelectOption, selected []string, placeholder string) string {
	if len(selected) == 0 || selected[0] == "" {
		return placeholder
	}
	for _, option := range options {
		if option.Value == selected[0] {
			return option.Label
		}
	}
	return selected[0]
}

type appDropdownFilter struct {
	active bool
	needle string
}

func appDropdownFilterFor(cfg AppDropdownConfig, query string) appDropdownFilter {
	if !cfg.Filterable {
		return appDropdownFilter{}
	}
	needle := strings.ToLower(strings.TrimSpace(query))
	return appDropdownFilter{active: needle != "", needle: needle}
}

func (f appDropdownFilter) matches(values ...string) bool {
	if !f.active {
		return true
	}
	for _, value := range values {
		if strings.Contains(strings.ToLower(value), f.needle) {
			return true
		}
	}
	return false
}

type appDropdownVisibleSection struct {
	section AppDropdownSection
	options []gui.SelectOption
}

func appDropdownVisibleSections(cfg AppDropdownConfig, query string) []appDropdownVisibleSection {
	if len(cfg.Sections) == 0 {
		return nil
	}
	filter := appDropdownFilterFor(cfg, query)
	visible := make([]appDropdownVisibleSection, 0, len(cfg.Sections))
	for _, section := range cfg.Sections {
		if len(section.Options) == 0 {
			continue
		}
		headingMatches := filter.matches(section.Label, section.FilterText, section.ID)
		matched := make([]gui.SelectOption, 0, len(section.Options))
		for _, option := range section.Options {
			if headingMatches || filter.matches(option.Label, option.Value) {
				matched = append(matched, option)
			}
		}
		if len(matched) == 0 {
			continue
		}
		visible = append(visible, appDropdownVisibleSection{section: section, options: matched})
	}
	return visible
}

func appDropdownFilterOptions(cfg AppDropdownConfig, query string) []gui.SelectOption {
	filter := appDropdownFilterFor(cfg, query)
	options := make([]gui.SelectOption, 0, len(cfg.Options))
	for _, option := range cfg.Options {
		if filter.matches(option.Label, option.Value) {
			options = append(options, option)
		}
	}
	return options
}

// appDropdownVisibleOptions returns the option rows in the exact order the
// filtered popover renders them, so keyboard navigation and Enter selection
// follow the visible list.
func appDropdownVisibleOptions(cfg AppDropdownConfig, query string) []gui.SelectOption {
	if len(cfg.Sections) > 0 {
		sections := appDropdownVisibleSections(cfg, query)
		total := 0
		for _, visible := range sections {
			total += len(visible.options)
		}
		options := make([]gui.SelectOption, 0, total)
		for _, visible := range sections {
			options = append(options, visible.options...)
		}
		return options
	}
	return appDropdownFilterOptions(cfg, query)
}

func appDropdownSelectedIndex(selected []string, options []gui.SelectOption) int {
	for _, value := range selected {
		for index, option := range options {
			if option.Value == value {
				return index
			}
		}
	}
	return 0
}

func clampAppDropdownActive(index, count int) int {
	if count <= 0 || index < 0 {
		return 0
	}
	if index >= count {
		return count - 1
	}
	return index
}

func appDropdownActive(window *gui.Window, id string) int {
	if window == nil {
		return 0
	}
	return gui.StateReadOr[string, int](window, dropdownActiveNamespace, id, 0)
}

func setAppDropdownActive(window *gui.Window, id string, index int) {
	if window == nil {
		return
	}
	gui.StateMap[string, int](window, dropdownActiveNamespace, 32).Set(id, index)
}

func appDropdownOptionRowID(dropdownID, value string) string {
	return StableWidgetID("dropdown-option", dropdownID+"\x00"+value)
}

func scrollAppDropdownOptionIntoView(window *gui.Window, dropdownID, value string) {
	if window == nil {
		return
	}
	rowID := appDropdownOptionRowID(dropdownID, value)
	if ids := window.ResolveID(rowID); len(ids) > 0 {
		window.ScrollToView(ids[0])
	}
}

func appDropdownListScrollID(window *gui.Window, popoverID string) string {
	if window == nil {
		return ""
	}
	if ids := window.ResolveID(popoverID + "-list"); len(ids) > 0 {
		return ids[0]
	}
	return ""
}

// AppDropdownPane builds the shared yellow dropdown menu: optional type-to-
// filter input with arrow-key highlight and Enter selection, full-width golden
// dividers between rows, golden highlight on the selected/active row, and the
// shared AppScrollable wrapper (including arrows) for long option lists.
func AppDropdownPane(win *gui.Window, cfg AppDropdownConfig, popoverID string, width float32) gui.View {
	pickOption := func(option gui.SelectOption, ctx gui.EventCtx) {
		ctx.Consume()
		if cfg.OnPick == nil {
			gui.PopoverDismiss(AppDropdownPopoverID(ctx.Window, popoverID), ctx.Window)
			return
		}
		if cfg.Multiple {
			next := append([]string(nil), cfg.Selected...)
			toggled := false
			for i, value := range next {
				if value == option.Value {
					next = append(next[:i], next[i+1:]...)
					toggled = true
					break
				}
			}
			if !toggled {
				next = append(next, option.Value)
			}
			cfg.OnPick(next, ctx)
			return
		}
		AppSetDropdownQuery(ctx.Window, cfg.ID, "")
		gui.PopoverDismiss(AppDropdownPopoverID(ctx.Window, popoverID), ctx.Window)
		cfg.OnPick([]string{option.Value}, ctx)
	}

	query := ""
	if cfg.Filterable {
		query = AppDropdownQuery(win, cfg.ID)
	}
	var visibleSections []appDropdownVisibleSection
	var visibleOptions []gui.SelectOption
	if len(cfg.Sections) > 0 {
		visibleSections = appDropdownVisibleSections(cfg, query)
		for _, visible := range visibleSections {
			visibleOptions = append(visibleOptions, visible.options...)
		}
	} else {
		visibleOptions = appDropdownFilterOptions(cfg, query)
	}
	activeIndex := -1
	if cfg.Filterable && len(visibleOptions) > 0 {
		activeIndex = clampAppDropdownActive(appDropdownActive(win, cfg.ID), len(visibleOptions))
	}
	activeDescription := ""
	if activeIndex >= 0 {
		activeDescription = fmt.Sprintf("Active option: %s, %d of %d",
			visibleOptions[activeIndex].Label, activeIndex+1, len(visibleOptions))
	}

	var content []gui.View
	if cfg.Filterable {
		content = append(content, gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NewPadding(4, 4, 4, 4),
			SizeBorder: gui.NoBorder,
			Content: []gui.View{AppInput(gui.InputCfg{
				ID: cfg.ID + "-filter",
				A11YCfg: gui.A11YCfg{
					A11YLabel:       "Filter options",
					A11YDescription: activeDescription,
				},
				Placeholder: "Type to filter…", Text: query, Sizing: gui.FillFit,
				OnTextChanged: func(value string, ctx gui.EventCtx) {
					AppSetDropdownQuery(ctx.Window, cfg.ID, value)
					setAppDropdownActive(ctx.Window, cfg.ID, 0)
					if listID := appDropdownListScrollID(ctx.Window, popoverID); listID != "" {
						ctx.Window.ScrollVerticalTo(listID, 0)
					}
					ctx.Window.InvalidateLayout()
				},
				OnKeyDown: func(ctx gui.EventCtx) {
					if ctx.Event == nil {
						return
					}
					if ctx.Event.KeyCode != gui.KeyUp && ctx.Event.KeyCode != gui.KeyDown {
						return
					}
					options := appDropdownVisibleOptions(cfg, AppDropdownQuery(ctx.Window, cfg.ID))
					if len(options) == 0 {
						ctx.Consume()
						return
					}
					current := clampAppDropdownActive(appDropdownActive(ctx.Window, cfg.ID), len(options))
					next := current
					switch ctx.Event.KeyCode {
					case gui.KeyDown:
						if current < len(options)-1 {
							next = current + 1
						}
					case gui.KeyUp:
						if current > 0 {
							next = current - 1
						}
					}
					if next != current {
						setAppDropdownActive(ctx.Window, cfg.ID, next)
						scrollAppDropdownOptionIntoView(ctx.Window, cfg.ID, options[next].Value)
						ctx.Window.InvalidateLayout()
					}
					ctx.Consume()
				},
				OnEnter: func(ctx gui.EventCtx) {
					options := appDropdownVisibleOptions(cfg, AppDropdownQuery(ctx.Window, cfg.ID))
					if len(options) > 0 {
						index := clampAppDropdownActive(appDropdownActive(ctx.Window, cfg.ID), len(options))
						pickOption(options[index], ctx)
					}
					ctx.Consume()
				},
			})},
		}), AppMenuSeparator())
	}
	selectedSet := map[string]bool{}
	for _, value := range cfg.Selected {
		selectedSet[value] = true
	}
	optionIndex := 0
	buildOptionRow := func(option gui.SelectOption) gui.View {
		selected := selectedSet[option.Value]
		active := optionIndex == activeIndex
		optionIndex++
		textStyle := gui.CurrentTheme().TextStyleBody
		textStyle.Color = TorOSMenuInk
		if selected {
			textStyle = textStyle.Bold()
		}
		rowColors := gui.ColorSet{
			Base: gui.ColorTransparent, Hover: TorOSMenuHighlight, Click: TorOSMenuPressed,
			Focus: TorOSMenuHighlight, Border: gui.ColorTransparent, BorderFocus: gui.ColorTransparent,
		}
		if selected {
			rowColors.Base = TorOSMenuHighlight
			rowColors.Hover = TorOSMenuPressed
		} else if active {
			rowColors.Base = TorOSMenuPressed
			rowColors.Hover = TorOSMenuPressed
		}
		var icon gui.View
		if option.Icon.Glyph != "" || option.Icon.SvgData != "" {
			option.Icon.Color = AppMenuIconColor()
			icon = gui.Icon(option.Icon)
		}
		rowContent := []gui.View{}
		if icon != nil {
			rowContent = append(rowContent, icon)
		}
		rowContent = append(rowContent, gui.Text(gui.TextCfg{
			Text: option.Label, TextStyle: textStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
		a11yState := AppDropdownOptionA11Y(selected)
		a11yDescription := ""
		if active {
			a11yState |= gui.AccessStateSelected
			a11yDescription = "Keyboard active option"
		}
		return AppMenuButton(gui.ButtonCfg{
			ID: appDropdownOptionRowID(cfg.ID, option.Value),
			A11YCfg: gui.A11YCfg{
				A11YLabel:       option.Label,
				A11YDescription: a11yDescription,
			},
			A11YState: a11yState,
			Variant:   gui.ButtonGhost, Sizing: gui.FillFit, HAlign: gui.Some(gui.HAlignStart),
			Padding: gui.NewPadding(4, 8, 4, 8), Colors: rowColors,
			Content: []gui.View{gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6),
				VAlign: gui.VAlignMiddle, Content: rowContent,
			})},
			OnClick: func(ctx gui.EventCtx) {
				pickOption(option, ctx)
			},
		})
	}
	var rows []gui.View
	if len(cfg.Sections) > 0 {
		for _, visible := range visibleSections {
			if len(rows) > 0 {
				rows = append(rows, AppMenuSeparator())
			}
			rows = append(rows, appDropdownSectionHeading(cfg.ID, visible.section))
			for index, option := range visible.options {
				if index > 0 {
					rows = append(rows, AppMenuSeparator())
				}
				rows = append(rows, buildOptionRow(option))
			}
		}
	} else {
		for _, option := range visibleOptions {
			rows = append(rows, buildOptionRow(option))
		}
	}
	if len(rows) == 0 {
		rows = append(rows, gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NewPadding(6, 8, 6, 8),
			Content: []gui.View{gui.Text(gui.TextCfg{
				Text: "No options match.", TextStyle: MutedStyle(), Sizing: gui.FillFit,
			})},
		}))
	}
	listRows := rows
	if len(cfg.Sections) == 0 {
		listRows = AppDropdownSeparatedRows(rows)
	}
	content = append(content, AppScrollable(gui.ContainerCfg{
		ID: popoverID + "-list", Sizing: gui.FillFit, MaxHeight: cfg.MaxHeight,
		ScrollMode: gui.ScrollVerticalOnly,
	}, gui.NoPadding, 0, listRows))
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FixedFit, Width: width, Padding: gui.NoPadding,
		SizeBorder: gui.NoBorder, Spacing: gui.SpacingPx(0), Content: content,
	})
}

func appDropdownSectionHeading(dropdownID string, section AppDropdownSection) gui.View {
	headingStyle := MutedStyle().Bold()
	return gui.Row(gui.ContainerCfg{
		ID:         StableWidgetID("dropdown-group", dropdownID+"\x00"+section.ID),
		Sizing:     gui.FillFit,
		Padding:    gui.NewPadding(5, 8, 3, 8),
		Color:      TorOSMenuPanel,
		SizeBorder: gui.NoBorder,
		A11YRole:   gui.AccessRoleHeading,
		A11YCfg:    gui.A11YCfg{A11YLabel: section.Label},
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				Text: section.Label, TextStyle: headingStyle,
				Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			}),
		},
	})
}

func AppDropdownPopoverID(window *gui.Window, id string) string {
	if window == nil {
		return id
	}
	if ids := window.ResolveID(id); len(ids) > 0 {
		return ids[0]
	}
	return id
}

func AppDropdownOptionA11Y(selected bool) gui.AccessState {
	if selected {
		return gui.AccessStateSelected
	}
	return 0
}

func AppDropdownSeparatedRows(rows []gui.View) []gui.View {
	if len(rows) < 2 {
		return rows
	}
	out := make([]gui.View, 0, 2*len(rows)-1)
	for index, row := range rows {
		if index > 0 {
			out = append(out, AppMenuSeparator())
		}
		out = append(out, row)
	}
	return out
}

func AppDropdownQuery(window *gui.Window, id string) string {
	if window == nil {
		return ""
	}
	return gui.StateReadOr[string, string](window, dropdownQueryNamespace, id, "")
}

func AppSetDropdownQuery(window *gui.Window, id, value string) {
	if window == nil {
		return
	}
	queries := gui.StateMap[string, string](window, dropdownQueryNamespace, 32)
	if value == "" {
		queries.Delete(id)
		return
	}
	queries.Set(id, value)
}

// AppSelect renders a single/multi select through the shared AppDropdown
// primitive.
func AppSelect(cfg gui.SelectCfg) gui.View {
	options := cfg.Options
	if len(cfg.Items) > 0 {
		options = make([]gui.SelectOption, 0, len(cfg.Items))
		for _, item := range cfg.Items {
			if strings.HasPrefix(item, "---") {
				continue
			}
			options = append(options, gui.NewSelectOption(item, item))
		}
	}
	fill := cfg.Sizing.Width == gui.SizingFill
	return AppDropdown(AppDropdownConfig{
		ID: cfg.ID, Label: cfg.Label, A11YLabel: cfg.A11YLabel,
		Placeholder: cfg.Placeholder, Options: options, Selected: cfg.Selected,
		Multiple: cfg.SelectMultiple, Fill: fill, Disabled: cfg.Disabled,
		MinWidth: cfg.MinWidth, Padding: cfg.Padding,
		OnPick: func(values []string, ctx gui.EventCtx) {
			if cfg.OnSelect != nil {
				cfg.OnSelect(values, gui.EventCtx{Event: ctx.Event, Window: ctx.Window})
			}
		},
	})
}

// AppCombobox renders a filterable choice field through the shared
// AppDropdown primitive.
func AppCombobox(cfg gui.ComboboxCfg) gui.View {
	options := cfg.Options
	if len(cfg.Items) > 0 {
		options = make([]gui.SelectOption, 0, len(cfg.Items))
		for _, item := range cfg.Items {
			options = append(options, gui.NewSelectOption(item, item))
		}
	}
	var selected []string
	if cfg.Value != "" {
		selected = []string{cfg.Value}
	}
	fill := cfg.Sizing.Width == gui.SizingFill
	return AppDropdown(AppDropdownConfig{
		ID: cfg.ID, Label: cfg.Label, A11YLabel: cfg.A11YLabel,
		Placeholder: cfg.Placeholder, Options: options, Selected: selected,
		Fill: fill, Filterable: true, Disabled: cfg.Disabled,
		MinWidth: cfg.MinWidth, MaxHeight: cfg.MaxDropdownHeight, Padding: cfg.Padding,
		OnPick: func(values []string, ctx gui.EventCtx) {
			if len(values) > 0 && cfg.OnSelect != nil {
				cfg.OnSelect(values[0], gui.EventCtx{Event: ctx.Event, Window: ctx.Window})
			}
		},
	})
}

// MutedStyle is the muted body-small text style used for secondary labels.
func MutedStyle() gui.TextStyle {
	style := gui.CurrentTheme().TextStyleBodySmall
	style.Color = MutedIconColor()
	return style
}
