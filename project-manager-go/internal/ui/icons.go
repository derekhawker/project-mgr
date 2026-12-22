package ui

import (
	"fmt"
	"hash/fnv"
	"sort"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

// Icon paths mirror app/packages/ui-lib/Icon.jsx so native controls carry the
// same glyphs as the Tauri application.
var appIconPaths = map[string]string{
	"plus":           "M8 3v10M3 8h10",
	"chevron":        "M4 6l4 4 4-4",
	"chevronLeft":    "M10 4l-4 4 4 4",
	"chevronRight":   "M6 4l4 4-4 4",
	"copy":           "M5.5 5.5h8v8h-8zM3 10.5V2.5h7",
	"external":       "M9.5 2.5h4v4M13.5 2.5 7.5 8.5M12 9v4.5H2.5V4H7",
	"check":          "M3 8.5 6.5 12 13 4",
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
	"list":           "M2.5 3.5h11m-11 4h6m-6 4h6m2 0h2.5m-2-2 2 2-2 2",
	"ports":          "M2 4h12v8H2zM5 4v3h6V4M5 10h.1M8 10h.1M11 10h.1",
}

func appIconSvg(name string) string {
	path := appIconPaths[name]
	if path == "" {
		return ""
	}
	// A 16px viewBox matches the Tauri icon set. Stroke geometry stays crisp
	// at the compact sizes used in rows and buttons.
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="%s"/></svg>`, path)
}

func appIconCfg(name string, size float32, color gui.Color) gui.IconCfg {
	cfg := gui.IconCfg{SvgData: appIconSvg(name), Size: size}
	if color.IsSet() {
		cfg.Color = color
	}
	return cfg
}

func appIcon(name string, size float32, color gui.Color) gui.View {
	return gui.Icon(appIconCfg(name, size, color))
}

func mutedIconColor() gui.Color {
	return gui.CurrentTheme().TextStyleBodySmall.Color
}

// appButtonIconOpacity makes an icon slightly quieter than its button label
// while keeping the label's hue across variants.
const appButtonIconOpacity float32 = 0.75

// appButtonIconColor returns a set icon tint for a button variant. go-gui SVG
// icons keep their own colors unless IconCfg.Color is set; app SVGs use
// currentColor, which otherwise renders as the parser's magenta sentinel.
func appButtonIconColor(variant gui.ButtonVariant) gui.Color {
	theme := gui.CurrentTheme()
	color := theme.TextStyleDef.Color
	switch variant {
	case gui.ButtonPrimary, gui.ButtonDanger:
		color = theme.ColorTextOnAccent
	}
	if !color.IsSet() {
		color = theme.TextStyleBodySmall.Color
	}
	return color.WithOpacity(appButtonIconOpacity)
}

func stableWidgetID(prefix, key string) string {
	hasher := fnv.New64a()
	_, _ = hasher.Write([]byte(key))
	return fmt.Sprintf("%s-%x", prefix, hasher.Sum64())
}

func sortedSelectOptions(options []gui.SelectOption) []gui.SelectOption {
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

// optionDropdown uses a filterable combobox when a list is long enough that
// scanning it becomes work, and a plain select otherwise.
func optionDropdown(id string, a11yLabel string, options []gui.SelectOption, selected string, disabled bool, padding gui.Padding, minWidth float32, onSelect func(string, gui.EventCtx)) gui.View {
	options = sortedSelectOptions(options)
	if len(options) > 7 {
		return gui.Combobox(gui.ComboboxCfg{
			ID: id, A11YCfg: gui.A11YCfg{A11YLabel: a11yLabel},
			Value: selected, Options: options, Padding: padding, MinWidth: minWidth,
			Disabled: disabled, OnSelect: onSelect,
		})
	}
	var selectedValues []string
	if selected != "" {
		selectedValues = []string{selected}
	}
	return gui.Select(gui.SelectCfg{
		ID: id, A11YCfg: gui.A11YCfg{A11YLabel: a11yLabel},
		Options: options, Selected: selectedValues, Padding: padding, MinWidth: minWidth,
		Disabled: disabled, OnSelect: func(values []string, ctx gui.EventCtx) {
			if len(values) > 0 {
				onSelect(values[0], ctx)
			}
		},
	})
}
