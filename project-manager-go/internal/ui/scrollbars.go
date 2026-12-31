package ui

import "github.com/go-gui-org/go-gui/gui"

// appScrollbarPalette holds the per-surface scrollbar hardware colors.
type appScrollbarPalette struct {
	track       gui.Color
	groove      gui.Color
	thumb       gui.Color
	thumbBorder gui.Color
	thumbLine   gui.Color
}

var (
	appScrollbarLightPalette = appScrollbarPalette{
		track: torOSScrollTrack, groove: torOSScrollGroove, thumb: torOSScrollThumb,
		thumbBorder: torOSScrollThumbBorder, thumbLine: torOSScrollThumbLine,
	}
	appScrollbarDarkPalette = appScrollbarPalette{
		track: torOSScrollTrackDark, groove: torOSScrollGrooveDark, thumb: torOSScrollThumbDark,
		thumbBorder: torOSScrollThumbBorder, thumbLine: torOSScrollThumbLine,
	}
)

// appScrollbarPaletteForSurface adapts the scrollbar hardware to the surface
// fill behind it: light surfaces keep the #DDDDDD track and light-blue thumb,
// while any dark surface uses the darker track/groove/thumb so the bar recedes
// into the pane instead of forming a bright stripe.
func appScrollbarPaletteForSurface(background gui.Color) appScrollbarPalette {
	if appSurfaceIsDark(background) {
		return appScrollbarDarkPalette
	}
	return appScrollbarLightPalette
}

func appScrollbarStyleForPalette(palette appScrollbarPalette) *gui.ScrollbarCfg {
	return &gui.ScrollbarCfg{
		Size:            torOSScrollbarSize,
		MinThumbSize:    torOSScrollbarMinThumb,
		RadiusThumb:     0,
		GapEdge:         gui.SomeF(torOSScrollbarGap),
		GapEnd:          gui.SomeF(torOSScrollbarGap),
		ColorThumb:      palette.thumb,
		ColorBackground: palette.track,
		Thumb: func(state gui.ScrollbarState) gui.View {
			return appScrollbarThumbWith(state, palette)
		},
		Track: func(state gui.ScrollbarState) gui.View {
			return appScrollbarTrackWith(state, palette)
		},
	}
}

func appScrollbarHiddenStyle(style *gui.ScrollbarCfg) *gui.ScrollbarCfg {
	cfg := *style
	cfg.Overflow = gui.ScrollbarHidden
	return &cfg
}

// appScrollbarStyle is the shared TorOS-inspired scrollbar configuration:
// a full-length track with a centered 4px groove between the arrow end zones,
// flush against the scrollable surface edge, and a square ridged thumb. The
// hardware colors follow the active surface fill (see
// appScrollbarPaletteForSurface): light surfaces get the #DDDDDD track with a
// light-blue thumb, dark surfaces the darker track/groove/thumb. The go-gui
// container copies the config per bar and stamps its orientation, so one
// pointer is safe for both axes.
var (
	appScrollbarStyle     = appScrollbarStyleForPalette(appScrollbarLightPalette)
	appScrollbarDarkStyle = appScrollbarStyleForPalette(appScrollbarDarkPalette)
	// appScrollbarHidden suppresses the scrollbar for an axis the scrollable
	// container excludes. go-gui always appends both axis bars, and a custom
	// Track hook would otherwise paint a blank gutter on the unused axis.
	appScrollbarHidden     = appScrollbarHiddenStyle(appScrollbarStyle)
	appScrollbarDarkHidden = appScrollbarHiddenStyle(appScrollbarDarkStyle)
)

func appScrollbarConfigForSurface(background gui.Color) (style, hidden *gui.ScrollbarCfg) {
	if appSurfaceIsDark(background) {
		return appScrollbarDarkStyle, appScrollbarDarkHidden
	}
	return appScrollbarStyle, appScrollbarHidden
}

func appScrollbarConfigForTheme() (style, hidden *gui.ScrollbarCfg) {
	return appScrollbarConfigForSurface(gui.CurrentTheme().ColorBackground)
}

// appScrollable wraps scroll content so its scrollbar sits flat against the
// scrollable surface: the outer container reserves only a right-hand overlay
// gutter (keeping top, bottom, and left flush for a full-height track), while
// the inner column carries the caller's content padding and spacing.
func appScrollable(cfg gui.ContainerCfg, padding gui.Padding, spacing float32, content []gui.View) gui.View {
	style, hidden := appScrollbarConfigForTheme()
	if cfg.ScrollbarCfgX == nil {
		if cfg.ScrollMode == gui.ScrollVerticalOnly {
			cfg.ScrollbarCfgX = hidden
		} else {
			cfg.ScrollbarCfgX = style
		}
	}
	if cfg.ScrollbarCfgY == nil {
		if cfg.ScrollMode == gui.ScrollHorizontalOnly {
			cfg.ScrollbarCfgY = hidden
		} else {
			cfg.ScrollbarCfgY = style
		}
	}
	if !cfg.SizeBorder.IsSet() {
		cfg.SizeBorder = gui.NoBorder
	}
	prevAmend := cfg.AmendLayout
	mode := cfg.ScrollMode
	cfg.AmendLayout = func(ctx gui.EventCtx) {
		if prevAmend != nil {
			prevAmend(ctx)
		}
		appHideIdleScrollbar(ctx, mode)
	}
	// The scrollbar overlays the scrollable's trailing edge instead of
	// stealing a gutter from content: list dividers, row highlights, and menu
	// rules run full-width to the panel edge. Callers keep their own content
	// padding so text still clears the bar while it is visible.
	inner := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: padding, Spacing: gui.SpacingPx(spacing),
		SizeBorder: gui.NoBorder, Content: content,
	})
	cfg.Scrollable = true
	cfg.Padding = gui.NoPadding
	cfg.Spacing = gui.SpacingPx(0)
	cfg.Content = []gui.View{inner}
	return gui.Column(cfg)
}

// appHideIdleScrollbar hides the custom Track/Thumb look when the content
// fits the viewport. go-gui only hides the stock thumb (not a hook track), so
// without this a groove-only gutter would remain on short lists. The part-box
// wrappers are left untouched because go-gui uses their color as thumb state.
func appHideIdleScrollbar(ctx gui.EventCtx, mode gui.ScrollMode) {
	layout := ctx.Layout
	if layout == nil || layout.Shape == nil || len(layout.Children) < 2 {
		return
	}
	inner := &layout.Children[0]
	if inner.Shape == nil {
		return
	}
	switch mode {
	case gui.ScrollVerticalOnly:
		view := layout.Shape.Height - layout.Shape.Padding.Height()
		if inner.Shape.Height <= view+0.5 {
			appHideScrollbarBar(&layout.Children[1])
		}
	case gui.ScrollHorizontalOnly:
		view := layout.Shape.Width - layout.Shape.Padding.Width()
		if inner.Shape.Width <= view+0.5 {
			appHideScrollbarBar(&layout.Children[1])
		}
	}
}

func appHideScrollbarBar(bar *gui.Layout) {
	if bar == nil || bar.Shape == nil {
		return
	}
	bar.Shape.Color = gui.ColorTransparent
	for i := range bar.Children {
		for j := range bar.Children[i].Children {
			appHideScrollbarVisual(&bar.Children[i].Children[j])
		}
	}
}

func appHideScrollbarVisual(node *gui.Layout) {
	if node == nil || node.Shape == nil {
		return
	}
	node.Shape.Color = gui.ColorTransparent
	node.Shape.ColorBorder = gui.ColorTransparent
	for i := range node.Children {
		appHideScrollbarVisual(&node.Children[i])
	}
}

func appScrollbarTrackWith(state gui.ScrollbarState, palette appScrollbarPalette) gui.View {
	groove := palette.groove
	if state.Vertical {
		return gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NoPadding,
			Color: palette.track, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			Content: []gui.View{
				appScrollbarArrow("up", groove, true),
				// The groove sits only between the arrow end zones; each end
				// zone keeps the track behind its arrow.
				gui.Row(gui.ContainerCfg{
					Sizing: gui.FillFill, Padding: gui.NoPadding,
					HAlign: gui.HAlignCenter, VAlign: gui.VAlignTop,
					Color: gui.ColorTransparent, SizeBorder: gui.NoBorder,
					Content: []gui.View{gui.Column(gui.ContainerCfg{
						Sizing: gui.FixedFill, Width: torOSScrollGrooveWidth, Padding: gui.NoPadding,
						Color: groove, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
					})},
				}),
				appScrollbarArrow("down", groove, true),
			},
		})
	}
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding,
		Color: palette.track, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
		Content: []gui.View{
			appScrollbarArrow("left", groove, false),
			gui.Column(gui.ContainerCfg{
				Sizing: gui.FillFill, Padding: gui.NoPadding,
				HAlign: gui.HAlignStart, VAlign: gui.VAlignMiddle,
				Color: gui.ColorTransparent, SizeBorder: gui.NoBorder,
				Content: []gui.View{gui.Row(gui.ContainerCfg{
					Sizing: gui.FillFixed, Height: torOSScrollGrooveWidth, Padding: gui.NoPadding,
					Color: groove, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
				})},
			}),
			appScrollbarArrow("right", groove, false),
		},
	})
}

// appScrollbarArrow renders one end-cap arrow in the shared scrollbar track:
// a grey groove-colored shaft plus right-facing/vertical arrowhead in a
// doubled 20px end zone so both the arrow body and head stay visible over the
// full-length groove.
func appScrollbarArrow(direction string, color gui.Color, vertical bool) gui.View {
	var path string
	switch direction {
	case "up":
		path = "M6 10.5V1.5M2.5 5 6 1.5 9.5 5"
	case "down":
		path = "M6 1.5v9M2.5 7 6 10.5 9.5 7"
	case "left":
		path = "M10.5 6h-9M5 2.5 1.5 6 5 9.5"
	default:
		path = "M1.5 6h9M7 2.5 10.5 6 7 9.5"
	}
	svg := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12" fill="none" stroke="currentColor" stroke-width="3.8" stroke-linecap="square" stroke-linejoin="miter"><path d="` + path + `"/></svg>`
	icon := gui.Icon(gui.IconCfg{SvgData: svg, Size: torOSScrollbarArrowGlyph, Color: color})
	cfg := gui.ContainerCfg{
		Sizing: gui.FillFixed, Height: torOSScrollbarArrowSize,
		Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Color: gui.ColorTransparent,
		HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
		Content: []gui.View{icon},
	}
	if !vertical {
		cfg = gui.ContainerCfg{
			Sizing: gui.FixedFill, Width: torOSScrollbarArrowSize,
			Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Color: gui.ColorTransparent,
			HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
			Content: []gui.View{icon},
		}
	}
	return gui.Column(cfg)
}

// appScrollbarRidgeCount fits as many 1px ridges as the button face holds,
// using the shared ridge gap and a cap for extreme thumb lengths.
func appScrollbarRidgeCount(length float32) int {
	if length <= 0 {
		return 0
	}
	pitch := 1 + torOSScrollThumbRidgeGap
	count := int((length + torOSScrollThumbRidgeGap) / pitch)
	if count < 1 {
		count = 1
	}
	if count > torOSScrollThumbMaxRidges {
		count = torOSScrollThumbMaxRidges
	}
	return count
}

const torOSScrollThumbEndClearance float32 = 6

func appScrollbarThumbWith(state gui.ScrollbarState, palette appScrollbarPalette) gui.View {
	fill := palette.thumb
	// The visible blue button is the thumb part minus the hidden arrow
	// reserves and the two-tone outline. Repeat the 1px ridges across that
	// face but leave 6px of plain blue at each longitudinal end so the ribs
	// never run into the blue button's ends or track arrows.
	gripLength := state.Height
	if !state.Vertical {
		gripLength = state.Width
	}
	gripLength -= 2*torOSScrollbarArrowSize + 1 + 2 + 2*torOSScrollThumbEndClearance
	if gripLength < 0 {
		gripLength = 0
	}
	ridgeCount := appScrollbarRidgeCount(gripLength)
	var gripLayout gui.View
	if state.Vertical {
		grips := make([]gui.View, 0, ridgeCount)
		for range ridgeCount {
			grips = append(grips, gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFixed, Height: 1, Padding: gui.NoPadding,
				Color: palette.thumbLine, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			}))
		}
		gripLayout = gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NewPadding(torOSScrollThumbEndClearance, 0, torOSScrollThumbEndClearance, 0), Color: fill,
			SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle, Spacing: gui.SpacingPx(torOSScrollThumbRidgeGap),
			Content: grips,
		})
	} else {
		grips := make([]gui.View, 0, ridgeCount)
		for range ridgeCount {
			grips = append(grips, gui.Column(gui.ContainerCfg{
				Sizing: gui.FixedFill, Width: 1, Padding: gui.NoPadding,
				Color: palette.thumbLine, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			}))
		}
		gripLayout = gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NewPadding(0, torOSScrollThumbEndClearance, 0, torOSScrollThumbEndClearance), Color: fill,
			SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle, Spacing: gui.SpacingPx(torOSScrollThumbRidgeGap),
			Content: grips,
		})
	}
	// TorOS thumb outline is two-tone: a lighter blue top/left edge over a
	// darker blue right/bottom edge. The elevated button carries a hard
	// right/bottom shadow. The invisible arrow reserve keeps the visible
	// button clear of the track's end-cap arrows at both ends.
	button := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NewPadding(0, 2, 2, 0),
		Color: palette.thumbBorder, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
		Shadow: torOSScrollThumbShadow,
		Content: []gui.View{gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NewPadding(1, 0, 0, 1),
			Color: palette.thumbLine, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			Content: []gui.View{gripLayout},
		})},
	})
	padding := gui.NewPadding(torOSScrollbarArrowSize, 1, torOSScrollbarArrowSize+1, 1)
	if !state.Vertical {
		padding = gui.NewPadding(1, torOSScrollbarArrowSize+1, 1, torOSScrollbarArrowSize)
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: padding,
		SizeBorder: gui.NoBorder, Color: gui.ColorTransparent,
		Content: []gui.View{button},
	})
}
