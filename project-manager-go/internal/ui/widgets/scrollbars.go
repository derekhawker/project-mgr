package widgets

import "github.com/go-gui-org/go-gui/gui"

// AppScrollbarPalette holds the per-surface scrollbar hardware colors.
type AppScrollbarPalette struct {
	Track       gui.Color
	Groove      gui.Color
	Thumb       gui.Color
	ThumbBorder gui.Color
	ThumbLine   gui.Color
}

var (
	AppScrollbarLightPalette = AppScrollbarPalette{
		Track: TorOSScrollTrack, Groove: TorOSScrollGroove, Thumb: TorOSScrollThumb,
		ThumbBorder: TorOSScrollThumbBorder, ThumbLine: TorOSScrollThumbLine,
	}
	AppScrollbarDarkPalette = AppScrollbarPalette{
		Track: TorOSScrollTrackDark, Groove: TorOSScrollGrooveDark, Thumb: TorOSScrollThumbDark,
		ThumbBorder: TorOSScrollThumbBorder, ThumbLine: TorOSScrollThumbLine,
	}
)

// AppScrollbarPaletteForSurface adapts the scrollbar hardware to the surface
// fill behind it: light surfaces keep the #DDDDDD track and light-blue thumb,
// while any dark surface uses the darker track/groove/thumb so the bar recedes
// into the pane instead of forming a bright stripe.
func AppScrollbarPaletteForSurface(background gui.Color) AppScrollbarPalette {
	if AppSurfaceIsDark(background) {
		return AppScrollbarDarkPalette
	}
	return AppScrollbarLightPalette
}

func AppScrollbarStyleForPalette(palette AppScrollbarPalette) *gui.ScrollbarCfg {
	return &gui.ScrollbarCfg{
		Size:            TorOSScrollbarSize,
		MinThumbSize:    TorOSScrollbarMinThumb,
		RadiusThumb:     0,
		GapEdge:         gui.SomeF(TorOSScrollbarGap),
		GapEnd:          gui.SomeF(TorOSScrollbarGap),
		ColorThumb:      palette.Thumb,
		ColorBackground: palette.Track,
		Thumb: func(state gui.ScrollbarState) gui.View {
			return AppScrollbarThumbWith(state, palette)
		},
		Track: func(state gui.ScrollbarState) gui.View {
			return AppScrollbarTrackWith(state, palette)
		},
	}
}

func AppScrollbarHiddenStyle(style *gui.ScrollbarCfg) *gui.ScrollbarCfg {
	cfg := *style
	cfg.Overflow = gui.ScrollbarHidden
	return &cfg
}

// AppScrollbarStyle is the shared TorOS-inspired scrollbar configuration:
// a full-length track with a centered 4px groove between the arrow end zones,
// flush against the scrollable surface edge, and a square ridged thumb. The
// hardware colors follow the active surface fill (see
// AppScrollbarPaletteForSurface): light surfaces get the #DDDDDD track with a
// light-blue thumb, dark surfaces the darker track/groove/thumb. The go-gui
// container copies the config per bar and stamps its orientation, so one
// pointer is safe for both axes.
var (
	AppScrollbarStyle     = AppScrollbarStyleForPalette(AppScrollbarLightPalette)
	AppScrollbarDarkStyle = AppScrollbarStyleForPalette(AppScrollbarDarkPalette)
	// AppScrollbarHidden suppresses the scrollbar for an axis the scrollable
	// container excludes. go-gui always appends both axis bars, and a custom
	// Track hook would otherwise paint a blank gutter on the unused axis.
	AppScrollbarHidden     = AppScrollbarHiddenStyle(AppScrollbarStyle)
	AppScrollbarDarkHidden = AppScrollbarHiddenStyle(AppScrollbarDarkStyle)
)

func AppScrollbarConfigForSurface(background gui.Color) (style, hidden *gui.ScrollbarCfg) {
	if AppSurfaceIsDark(background) {
		return AppScrollbarDarkStyle, AppScrollbarDarkHidden
	}
	return AppScrollbarStyle, AppScrollbarHidden
}

func AppScrollbarConfigForTheme() (style, hidden *gui.ScrollbarCfg) {
	return AppScrollbarConfigForSurface(gui.CurrentTheme().ColorBackground)
}

// AppScrollable wraps scroll content so its scrollbar sits flat against the
// scrollable surface: the outer container reserves only a right-hand overlay
// gutter (keeping top, bottom, and left flush for a full-height track), while
// the inner column carries the caller's content padding and spacing.
func AppScrollable(cfg gui.ContainerCfg, padding gui.Padding, spacing float32, content []gui.View) gui.View {
	style, hidden := AppScrollbarConfigForTheme()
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
		AppHideIdleScrollbar(ctx, mode)
	}
	// The scrollbar overlays the scrollable's trailing edge instead of
	// stealing a gutter from content: list dividers, row highlights, and menu
	// rules run full-width to the panel edge. Callers keep their own content
	// padding so text still clears the bar while it is Visible.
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

// AppHideIdleScrollbar hides the custom Track/Thumb look when the content
// fits the viewport. go-gui only hides the stock thumb (not a hook track), so
// without this a groove-only gutter would remain on short lists. The part-box
// wrappers are left untouched because go-gui uses their color as thumb state.
func AppHideIdleScrollbar(ctx gui.EventCtx, mode gui.ScrollMode) {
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
			AppHideScrollbarBar(&layout.Children[1])
		}
	case gui.ScrollHorizontalOnly:
		view := layout.Shape.Width - layout.Shape.Padding.Width()
		if inner.Shape.Width <= view+0.5 {
			AppHideScrollbarBar(&layout.Children[1])
		}
	}
}

func AppHideScrollbarBar(bar *gui.Layout) {
	if bar == nil || bar.Shape == nil {
		return
	}
	bar.Shape.Color = gui.ColorTransparent
	for i := range bar.Children {
		for j := range bar.Children[i].Children {
			AppHideScrollbarVisual(&bar.Children[i].Children[j])
		}
	}
}

func AppHideScrollbarVisual(node *gui.Layout) {
	if node == nil || node.Shape == nil {
		return
	}
	node.Shape.Color = gui.ColorTransparent
	node.Shape.ColorBorder = gui.ColorTransparent
	for i := range node.Children {
		AppHideScrollbarVisual(&node.Children[i])
	}
}

func AppScrollbarTrackWith(state gui.ScrollbarState, palette AppScrollbarPalette) gui.View {
	groove := palette.Groove
	if state.Vertical {
		return gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NoPadding,
			Color: palette.Track, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			Content: []gui.View{
				AppScrollbarArrow("up", groove, true),
				// The groove sits only between the arrow end zones; each end
				// zone keeps the track behind its arrow.
				gui.Row(gui.ContainerCfg{
					Sizing: gui.FillFill, Padding: gui.NoPadding,
					HAlign: gui.HAlignCenter, VAlign: gui.VAlignTop,
					Color: gui.ColorTransparent, SizeBorder: gui.NoBorder,
					Content: []gui.View{gui.Column(gui.ContainerCfg{
						Sizing: gui.FixedFill, Width: TorOSScrollGrooveWidth, Padding: gui.NoPadding,
						Color: groove, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
					})},
				}),
				AppScrollbarArrow("down", groove, true),
			},
		})
	}
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding,
		Color: palette.Track, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
		Content: []gui.View{
			AppScrollbarArrow("left", groove, false),
			gui.Column(gui.ContainerCfg{
				Sizing: gui.FillFill, Padding: gui.NoPadding,
				HAlign: gui.HAlignStart, VAlign: gui.VAlignMiddle,
				Color: gui.ColorTransparent, SizeBorder: gui.NoBorder,
				Content: []gui.View{gui.Row(gui.ContainerCfg{
					Sizing: gui.FillFixed, Height: TorOSScrollGrooveWidth, Padding: gui.NoPadding,
					Color: groove, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
				})},
			}),
			AppScrollbarArrow("right", groove, false),
		},
	})
}

// AppScrollbarArrow renders one end-cap arrow in the shared scrollbar track:
// a grey groove-colored shaft plus right-facing/vertical arrowhead in a
// doubled 20px end zone so both the arrow body and head stay Visible over the
// full-length groove.
func AppScrollbarArrow(direction string, color gui.Color, vertical bool) gui.View {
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
	icon := gui.Icon(gui.IconCfg{SvgData: svg, Size: TorOSScrollbarArrowGlyph, Color: color})
	cfg := gui.ContainerCfg{
		Sizing: gui.FillFixed, Height: TorOSScrollbarArrowSize,
		Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Color: gui.ColorTransparent,
		HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
		Content: []gui.View{icon},
	}
	if !vertical {
		cfg = gui.ContainerCfg{
			Sizing: gui.FixedFill, Width: TorOSScrollbarArrowSize,
			Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Color: gui.ColorTransparent,
			HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
			Content: []gui.View{icon},
		}
	}
	return gui.Column(cfg)
}

// AppScrollbarRidgeCount fits as many 1px ridges as the button face holds,
// using the shared ridge gap and a cap for extreme thumb lengths.
func AppScrollbarRidgeCount(length float32) int {
	if length <= 0 {
		return 0
	}
	pitch := 1 + TorOSScrollThumbRidgeGap
	count := int((length + TorOSScrollThumbRidgeGap) / pitch)
	if count < 1 {
		count = 1
	}
	if count > TorOSScrollThumbMaxRidges {
		count = TorOSScrollThumbMaxRidges
	}
	return count
}

const TorOSScrollThumbEndClearance float32 = 6

// AppInputScrollbarBar records one stock Input scrollbar bar and thumb in the
// overlay canvas's local coordinates. go-gui owns the bar's drag and hover
// handlers and its geometry; the overlay only repaints its look.
type AppInputScrollbarBar struct {
	Vertical bool
	Visible  bool
	BarX     float32
	BarY     float32
	BarW     float32
	BarH     float32
	ThumbX   float32
	ThumbY   float32
	ThumbW   float32
	ThumbH   float32
}

type AppInputScrollbarState struct {
	Horizontal AppInputScrollbarBar
	Vertical   AppInputScrollbarBar
}

// AppSyncInputScrollbarOverlay runs after the field's scrollbars have amended
// their own geometry. It copies the stock bar/thumb rectangles into the
// overlay's coordinate space and derives visibility from the stock thumb's
// travel rather than the stock thumb color, which hover can repaint.
func AppSyncInputScrollbarOverlay(ctx gui.EventCtx, state *AppInputScrollbarState) {
	if state == nil {
		return
	}
	*state = AppInputScrollbarState{}
	layout := ctx.Layout
	if layout == nil || len(layout.Children) < 2 {
		return
	}
	field, overlay := &layout.Children[0], &layout.Children[1]
	if field.Shape == nil || overlay.Shape == nil || len(field.Children) < 3 {
		return
	}
	var inner *gui.Shape
	if field.Children[0].Shape != nil {
		inner = field.Children[0].Shape
	}
	state.Horizontal = AppReadInputScrollbarBar(&field.Children[1], overlay.Shape, inner, false)
	state.Vertical = AppReadInputScrollbarBar(&field.Children[2], overlay.Shape, inner, true)
}

func AppReadInputScrollbarBar(bar *gui.Layout, overlay *gui.Shape, inner *gui.Shape, vertical bool) AppInputScrollbarBar {
	geometry := AppInputScrollbarBar{Vertical: vertical}
	if bar == nil || bar.Shape == nil || overlay == nil {
		return geometry
	}
	geometry.BarX = bar.Shape.X - overlay.X
	geometry.BarY = bar.Shape.Y - overlay.Y
	geometry.BarW = bar.Shape.Width
	geometry.BarH = bar.Shape.Height
	if len(bar.Children) == 0 || bar.Children[0].Shape == nil {
		return geometry
	}
	thumb := bar.Children[0].Shape
	geometry.ThumbX = thumb.X - overlay.X
	geometry.ThumbY = thumb.Y - overlay.Y
	geometry.ThumbW = thumb.Width
	geometry.ThumbH = thumb.Height
	if geometry.BarW <= 0 || geometry.BarH <= 0 ||
		geometry.ThumbW <= 0 || geometry.ThumbH <= 0 ||
		inner == nil || inner.Height <= 0.1 {
		return geometry
	}
	travel := geometry.BarW - geometry.ThumbW
	if vertical {
		travel = geometry.BarH - geometry.ThumbH
	}
	geometry.Visible = travel > 0.1
	return geometry
}

// AppDrawInputScrollbars paints the TorOS scrollbar hardware over the
// transparent stock Input track. It draws only bars that have travel, so short
// fields keep a clean empty gutter and no white bar covers the field.
func AppDrawInputScrollbars(dc *gui.DrawContext, state *AppInputScrollbarState) {
	if dc == nil || state == nil {
		return
	}
	palette := AppScrollbarLightPalette
	if state.Horizontal.Visible {
		AppDrawInputScrollbar(dc, state.Horizontal, palette)
	}
	if state.Vertical.Visible {
		AppDrawInputScrollbar(dc, state.Vertical, palette)
	}
}

func AppDrawInputScrollbar(dc *gui.DrawContext, bar AppInputScrollbarBar, palette AppScrollbarPalette) {
	if !bar.Visible || bar.BarW <= 0 || bar.BarH <= 0 {
		return
	}
	AppDrawInputScrollbarTrack(dc, bar, palette)
	AppDrawInputScrollbarThumb(dc, bar, palette)
}

func AppDrawInputScrollbarTrack(dc *gui.DrawContext, bar AppInputScrollbarBar, palette AppScrollbarPalette) {
	dc.FilledRect(bar.BarX, bar.BarY, bar.BarW, bar.BarH, palette.Track)
	arrow := TorOSScrollbarArrowSize
	if bar.Vertical {
		cx := bar.BarX + bar.BarW/2
		if bar.BarH > 2*arrow {
			gx := bar.BarX + (bar.BarW-TorOSScrollGrooveWidth)/2
			dc.FilledRect(gx, bar.BarY+arrow, TorOSScrollGrooveWidth, bar.BarH-2*arrow, palette.Groove)
		}
		AppDrawInputScrollbarArrow(dc, "up", cx, bar.BarY+arrow/2, palette.Groove)
		AppDrawInputScrollbarArrow(dc, "down", cx, bar.BarY+bar.BarH-arrow/2, palette.Groove)
		return
	}
	cy := bar.BarY + bar.BarH/2
	if bar.BarW > 2*arrow {
		gy := bar.BarY + (bar.BarH-TorOSScrollGrooveWidth)/2
		dc.FilledRect(bar.BarX+arrow, gy, bar.BarW-2*arrow, TorOSScrollGrooveWidth, palette.Groove)
	}
	AppDrawInputScrollbarArrow(dc, "left", bar.BarX+arrow/2, cy, palette.Groove)
	AppDrawInputScrollbarArrow(dc, "right", bar.BarX+bar.BarW-arrow/2, cy, palette.Groove)
}

// AppDrawInputScrollbarArrow mirrors the shared SVG arrow's 12-unit path scaled
// to the scrollbar glyph size.
func AppDrawInputScrollbarArrow(dc *gui.DrawContext, direction string, cx, cy float32, color gui.Color) {
	scale := TorOSScrollbarArrowGlyph / 12
	stroke := float32(3.8) * scale
	point := func(x, y float32) (float32, float32) {
		return cx + (x-6)*scale, cy + (y-6)*scale
	}
	line := func(x0, y0, x1, y1 float32) {
		ax, ay := point(x0, y0)
		bx, by := point(x1, y1)
		dc.Line(ax, ay, bx, by, color, stroke)
	}
	polyline := func(points ...float32) {
		transformed := make([]float32, 0, len(points))
		for i := 0; i+1 < len(points); i += 2 {
			x, y := point(points[i], points[i+1])
			transformed = append(transformed, x, y)
		}
		dc.Polyline(transformed, color, stroke)
	}
	switch direction {
	case "up":
		line(6, 10.5, 6, 1.5)
		polyline(2.5, 5, 6, 1.5, 9.5, 5)
	case "down":
		line(6, 1.5, 6, 10.5)
		polyline(2.5, 7, 6, 10.5, 9.5, 7)
	case "left":
		line(10.5, 6, 1.5, 6)
		polyline(5, 2.5, 1.5, 6, 5, 9.5)
	default:
		line(1.5, 6, 10.5, 6)
		polyline(7, 2.5, 10.5, 6, 7, 9.5)
	}
}

func AppDrawInputScrollbarThumb(dc *gui.DrawContext, bar AppInputScrollbarBar, palette AppScrollbarPalette) {
	tx, ty, tw, th := bar.ThumbX, bar.ThumbY, bar.ThumbW, bar.ThumbH
	var bx, by, bw, bh float32
	if bar.Vertical {
		bx, by = tx+1, ty+TorOSScrollbarArrowSize
		bw, bh = tw-2, th-(2*TorOSScrollbarArrowSize+1)
	} else {
		bx, by = tx+TorOSScrollbarArrowSize, ty+1
		bw, bh = tw-(2*TorOSScrollbarArrowSize+1), th-2
	}
	if bw <= 0 || bh <= 0 {
		return
	}
	if TorOSScrollThumbShadow != nil {
		dc.FilledRect(bx+TorOSScrollThumbShadow.OffsetX, by+TorOSScrollThumbShadow.OffsetY,
			bw, bh, TorOSScrollThumbShadow.Color)
	}
	// Two-tone outline followed by the thumb face, matching the shared button:
	// right/bottom shadow edge, top/left light edge, then the blue face with
	// repeated 1px ridges and plain clearance at both longitudinal ends.
	dc.FilledRect(bx, by, bw, bh, palette.ThumbBorder)
	innerW, innerH := bw-2, bh-2
	if innerW <= 0 || innerH <= 0 {
		return
	}
	dc.FilledRect(bx, by, innerW, innerH, palette.ThumbLine)
	gripW, gripH := innerW-1, innerH-1
	if gripW <= 0 || gripH <= 0 {
		return
	}
	gripX, gripY := bx+1, by+1
	dc.FilledRect(gripX, gripY, gripW, gripH, palette.Thumb)
	gap := TorOSScrollThumbRidgeGap
	clearance := TorOSScrollThumbEndClearance
	if bar.Vertical {
		gripsLength := th - (2*TorOSScrollbarArrowSize + 1 + 2 + 2*TorOSScrollThumbEndClearance)
		count := AppScrollbarRidgeCount(gripsLength)
		if count <= 0 || gripH <= 2*clearance {
			return
		}
		ridgeTotal := float32(count) + float32(count-1)*gap
		offset := float32(0)
		if room := gripH - 2*clearance - ridgeTotal; room > 0 {
			offset = room / 2
		}
		y := gripY + clearance + offset
		for range count {
			dc.FilledRect(gripX, y, gripW, 1, palette.ThumbLine)
			y += 1 + gap
		}
		return
	}
	gripsLength := tw - (2*TorOSScrollbarArrowSize + 1 + 2 + 2*TorOSScrollThumbEndClearance)
	count := AppScrollbarRidgeCount(gripsLength)
	if count <= 0 || gripW <= 2*clearance {
		return
	}
	ridgeTotal := float32(count) + float32(count-1)*gap
	offset := float32(0)
	if room := gripW - 2*clearance - ridgeTotal; room > 0 {
		offset = room / 2
	}
	x := gripX + clearance + offset
	for range count {
		dc.FilledRect(x, gripY, 1, gripH, palette.ThumbLine)
		x += 1 + gap
	}
}

func AppScrollbarThumbWith(state gui.ScrollbarState, palette AppScrollbarPalette) gui.View {
	fill := palette.Thumb
	// The Visible blue button is the thumb part minus the hidden arrow
	// reserves and the two-tone outline. Repeat the 1px ridges across that
	// face but leave 6px of plain blue at each longitudinal end so the ribs
	// never run into the blue button's ends or track arrows.
	gripLength := state.Height
	if !state.Vertical {
		gripLength = state.Width
	}
	gripLength -= 2*TorOSScrollbarArrowSize + 1 + 2 + 2*TorOSScrollThumbEndClearance
	if gripLength < 0 {
		gripLength = 0
	}
	ridgeCount := AppScrollbarRidgeCount(gripLength)
	var gripLayout gui.View
	if state.Vertical {
		grips := make([]gui.View, 0, ridgeCount)
		for range ridgeCount {
			grips = append(grips, gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFixed, Height: 1, Padding: gui.NoPadding,
				Color: palette.ThumbLine, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			}))
		}
		gripLayout = gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NewPadding(TorOSScrollThumbEndClearance, 0, TorOSScrollThumbEndClearance, 0), Color: fill,
			SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle, Spacing: gui.SpacingPx(TorOSScrollThumbRidgeGap),
			Content: grips,
		})
	} else {
		grips := make([]gui.View, 0, ridgeCount)
		for range ridgeCount {
			grips = append(grips, gui.Column(gui.ContainerCfg{
				Sizing: gui.FixedFill, Width: 1, Padding: gui.NoPadding,
				Color: palette.ThumbLine, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			}))
		}
		gripLayout = gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NewPadding(0, TorOSScrollThumbEndClearance, 0, TorOSScrollThumbEndClearance), Color: fill,
			SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle, Spacing: gui.SpacingPx(TorOSScrollThumbRidgeGap),
			Content: grips,
		})
	}
	// TorOS thumb outline is two-tone: a lighter blue top/left edge over a
	// darker blue right/bottom edge. The elevated button carries a hard
	// right/bottom shadow. The inVisible arrow reserve keeps the Visible
	// button clear of the track's end-cap arrows at both ends.
	button := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NewPadding(0, 2, 2, 0),
		Color: palette.ThumbBorder, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
		Shadow: TorOSScrollThumbShadow,
		Content: []gui.View{gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NewPadding(1, 0, 0, 1),
			Color: palette.ThumbLine, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			Content: []gui.View{gripLayout},
		})},
	})
	padding := gui.NewPadding(TorOSScrollbarArrowSize, 1, TorOSScrollbarArrowSize+1, 1)
	if !state.Vertical {
		padding = gui.NewPadding(1, TorOSScrollbarArrowSize+1, 1, TorOSScrollbarArrowSize)
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: padding,
		SizeBorder: gui.NoBorder, Color: gui.ColorTransparent,
		Content: []gui.View{button},
	})
}
