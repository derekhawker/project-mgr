package ui

import (
	"strings"
	"testing"

	"github.com/go-gui-org/go-glyph"
	"github.com/go-gui-org/go-gui/gui"
)

// inputTestMeasurer is a fixed-advance text measurer with a populated
// glyph.Layout, matching go-gui's own test stub. A headless frame otherwise
// skips glyph layout, so multiline ink overflow (and its horizontal
// scrollbar) cannot appear without a measurer.
type inputTestMeasurer struct {
	charWidth  float32
	fontHeight float32
}

func (m *inputTestMeasurer) TextWidth(text string, _ gui.TextStyle) float32 {
	return float32(len([]rune(text))) * m.charWidth
}

func (m *inputTestMeasurer) TextHeight(_ string, _ gui.TextStyle) float32 {
	return m.fontHeight
}

func (m *inputTestMeasurer) FontAscent(s gui.TextStyle) float32 {
	return s.Size * 0.8
}

func (m *inputTestMeasurer) FontHeight(_ gui.TextStyle) float32 {
	return m.fontHeight
}

func (m *inputTestMeasurer) LayoutText(
	text string, _ gui.TextStyle, wrapWidth float32,
) (glyph.Layout, error) {
	l := glyph.Layout{
		Text:            text,
		CharRectByIndex: map[int]int{},
		LogAttrByIndex:  map[int]int{},
	}
	if text == "" {
		l.Height = m.fontHeight
		return l, nil
	}
	for byteIdx := range text {
		l.LogAttrByIndex[byteIdx] = len(l.LogAttrs)
		l.LogAttrs = append(l.LogAttrs, glyph.LogAttr{IsCursorPosition: true})
	}
	l.LogAttrByIndex[len(text)] = len(l.LogAttrs)
	l.LogAttrs = append(l.LogAttrs, glyph.LogAttr{IsCursorPosition: true})

	start := 0
	for row, rawLine := range strings.Split(text, "\n") {
		end := start + len(rawLine)
		y := float32(row) * m.fontHeight
		lineW := float32(len([]rune(rawLine))) * m.charWidth
		if wrapWidth > 0 && len(rawLine) > 0 {
			// Words break at spaces; an unbreakable run stays as one
			// overflowing line.
			lineW = 0
			for _, word := range strings.Fields(rawLine) {
				lineW = inputTestMaxFloat32(lineW, float32(len([]rune(word)))*m.charWidth)
			}
		}
		for byteIdx := range rawLine {
			abs := start + byteIdx
			l.CharRectByIndex[abs] = len(l.CharRects)
			l.CharRects = append(l.CharRects, glyph.CharRect{
				Index: abs,
				Rect: glyph.Rect{
					X: float32(byteIdx) * m.charWidth, Y: y,
					Width: m.charWidth, Height: m.fontHeight,
				},
			})
		}
		l.Lines = append(l.Lines, glyph.Line{
			StartIndex: start,
			Length:     len(rawLine),
			Rect: glyph.Rect{
				Y: y, Width: lineW, Height: m.fontHeight,
			},
		})
		l.Width = inputTestMaxFloat32(l.Width, lineW)
		l.Height = y + m.fontHeight
		start = end + 1
	}
	l.VisualWidth, l.VisualHeight = l.Width, l.Height
	return l, nil
}

func inputTestMaxFloat32(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func inputTestAbs(value float32) float32 {
	if value < 0 {
		return -value
	}
	return value
}

func TestInputFillsStayStaticAcrossHoverPressAndFocus(t *testing.T) {
	state := &appState{}
	var changed string
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 420, Height: 220,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFill, Padding: gui.NewPadding(20, 20, 20, 20),
					Content: []gui.View{appInput(gui.InputCfg{
						ID: "fill-probe", Text: "Draft ticket", Sizing: gui.FillFit,
						OnTextChanged: func(value string, _ gui.EventCtx) { changed = value },
					})},
				})
			})
		},
	})
	field := func() *gui.Shape {
		t.Helper()
		layout := w.TestRender(nil)
		ids := w.ResolveID("fill-probe")
		if len(ids) == 0 {
			t.Fatalf("fill-probe missing: %v", w.EffectiveIDs())
		}
		return modalTestLayout(t, layout, ids[0]).Shape
	}
	assertFill := func(label string) {
		t.Helper()
		if got := field().Color; !got.Eq(torOSInputFill) {
			t.Fatalf("%s fill = %+v, want static input fill %+v", label, got, torOSInputFill)
		}
	}
	assertFill("resting")
	shape := field()
	x, y := shape.X+shape.Width/2, shape.Y+shape.Height/2

	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: x, MouseY: y})
	assertFill("hover")
	w.EventFn(&gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
	assertFill("pressed")
	w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
	assertFill("focused")
	if ids := w.ResolveID("fill-probe"); len(ids) == 0 || w.FocusID() != ids[0] {
		t.Fatalf("input focus = %q, want %v", w.FocusID(), ids)
	}
	_ = changed
}

func TestInputScrollThemesUseTransparentStockTrack(t *testing.T) {
	for name, theme := range map[string]gui.Theme{
		"light": appInputScrollTheme, "sidebar": appSidebarInputScrollTheme,
	} {
		if got := theme.ScrollbarStyle.ColorBackground; got != gui.ColorTransparent {
			t.Fatalf("%s input scroll theme track = %+v, want transparent", name, got)
		}
	}
}

func TestMultilineInputReservesScrollbarPaddingAndOverlayGeometry(t *testing.T) {
	longWide := strings.Repeat("x", 1200) + "\n" + modalTestLines(60)
	longWrapped := strings.TrimSuffix(strings.Repeat("wrapped line content\n", 60), "\n")
	longLine := strings.Repeat("x", 1200)
	for _, tc := range []struct {
		name            string
		text            string
		wantVertical    bool
		wantHorizontal  bool
	}{
		{"both", longWide, true, true},
		{"verticalOnly", longWrapped, true, false},
		{"horizontalOnly", longLine, false, true},
		{"short", "Short text", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := &appState{}
			var overlay *appInputScrollbarState
			w := gui.NewTestWindow(t, gui.WindowCfg{
				State: state, Width: 640, Height: 520,
				OnInit: func(w *gui.Window) {
					var inputView gui.View
					inputView, overlay = appInputWithScrollState(autoGrowMultilineInput(gui.InputCfg{
						ID: "probe-body", Text: tc.text,
						Padding: gui.NewPadding(1, 30, 30, 4),
					}, 100, 220))
					w.SetView(func(*gui.Window) gui.View {
						return gui.Column(gui.ContainerCfg{
							Sizing: gui.FillFill, Padding: gui.NewPadding(12, 12, 12, 12),
							Content: []gui.View{inputView},
						})
					})
				},
			})
			w.SetTextMeasurer(&inputTestMeasurer{charWidth: 8, fontHeight: 16})
			layout := w.TestRender(nil)
			ids := w.ResolveID("probe-body")
			if len(ids) == 0 {
				t.Fatalf("probe-body missing: %v", w.EffectiveIDs())
			}
			field := modalTestLayout(t, layout, ids[0])
			padding := field.Shape.Padding
			if padding.Right != torOSScrollbarSize || padding.Bottom != torOSScrollbarSize {
				t.Fatalf("scrollable input padding = %+v, want trailing insets normalized to exactly %.0f",
					padding, torOSScrollbarSize)
			}
			if padding.Top != 1 || padding.Left != 4 {
				t.Fatalf("scrollable input preserved padding = %+v, want top 1 left 4", padding)
			}
			frame := field.Parent
			if frame == nil || len(frame.Children) != 2 {
				t.Fatalf("scrollable input frame should stack field and overlay")
			}
			overlayShape := frame.Children[1].Shape
			if overlayShape == nil || !strings.HasSuffix(overlayShape.ID, "-scrollbar-overlay") {
				t.Fatalf("scrollbar overlay missing: %+v", frame.Children[1].Shape)
			}
			if len(field.Children) < 3 {
				t.Fatalf("stock input field children = %d, want inner and two scrollbar bars", len(field.Children))
			}
			for index, axis := range []string{"horizontal", "vertical"} {
				bar := field.Children[index+1].Shape
				if bar == nil {
					t.Fatalf("%s stock bar missing", axis)
				}
				if !bar.Color.Eq(gui.ColorTransparent) {
					t.Fatalf("%s stock bar color = %+v, want transparent", axis, bar.Color)
				}
			}
			if overlay == nil {
				t.Fatal("scrollable input did not expose overlay state")
			}
			// The frame's AmendLayout closure must populate the overlay during
			// the live render path, not only via a manual sync call.
			if overlay.vertical.visible != tc.wantVertical {
				t.Fatalf("vertical scrollbar visible = %v, want %v (state=%+v)",
					overlay.vertical.visible, tc.wantVertical, overlay.vertical)
			}
			if overlay.horizontal.visible != tc.wantHorizontal {
				t.Fatalf("horizontal scrollbar visible = %v, want %v (state=%+v)",
					overlay.horizontal.visible, tc.wantHorizontal, overlay.horizontal)
			}
			if !tc.wantVertical && !tc.wantHorizontal {
				return
			}
			h, v := overlay.horizontal, overlay.vertical
			fieldLeft := field.Shape.X - overlayShape.X
			fieldTop := field.Shape.Y - overlayShape.Y
			innerLeft := fieldLeft + field.Shape.SizeBorder
			innerTop := fieldTop + field.Shape.SizeBorder
			innerRight := fieldLeft + field.Shape.Width - field.Shape.SizeBorder
			innerBottom := fieldTop + field.Shape.Height - field.Shape.SizeBorder
			contentRight := fieldLeft + field.Shape.Width - field.Shape.SizeBorder - field.Shape.Padding.Right
			if tc.wantVertical {
				if inputTestAbs((v.barX+v.barW)-innerRight) > 0.5 {
					t.Fatalf("vertical bar right = %.2f, want inner field right %.2f (preserve input border)",
						v.barX+v.barW, innerRight)
				}
				if inputTestAbs(v.barX-contentRight) > 0.5 {
					t.Fatalf("vertical bar left = %.2f, want field content right edge %.2f", v.barX, contentRight)
				}
				if inputTestAbs(v.barY-innerTop) > 0.5 {
					t.Fatalf("vertical bar top = %.2f, want inner field top %.2f", v.barY, innerTop)
				}
				wantBottom := innerBottom
				if tc.wantHorizontal {
					wantBottom -= h.barH
				}
				if inputTestAbs((v.barY+v.barH)-wantBottom) > 0.5 {
					t.Fatalf("vertical bar bottom = %.2f, want %.2f (full inner edge when horizontal bar hidden)",
						v.barY+v.barH, wantBottom)
				}
				if v.thumbW != v.barW || v.thumbH > v.barH {
					t.Fatalf("vertical thumb geometry = %+v in bar %+v", v, v)
				}
				if v.thumbY < v.barY-0.5 || v.thumbY+v.thumbH > v.barY+v.barH+0.5 {
					t.Fatalf("vertical thumb escapes bar: thumb=%+v bar=%+v", v, v)
				}
			}
			if tc.wantHorizontal {
				if inputTestAbs(h.barX-innerLeft) > 0.5 {
					t.Fatalf("horizontal bar left = %.2f, want inner field left %.2f", h.barX, innerLeft)
				}
				if inputTestAbs((h.barY+h.barH)-innerBottom) > 0.5 {
					t.Fatalf("horizontal bar bottom = %.2f, want inner field bottom %.2f (preserve input border)",
						h.barY+h.barH, innerBottom)
				}
				wantRight := innerRight
				if tc.wantVertical {
					wantRight -= v.barW
				}
				if inputTestAbs((h.barX+h.barW)-wantRight) > 0.5 {
					t.Fatalf("horizontal bar right = %.2f, want %.2f (full inner edge when vertical bar hidden)",
						h.barX+h.barW, wantRight)
				}
				if h.thumbH != h.barH || h.thumbW > h.barW {
					t.Fatalf("horizontal thumb geometry = %+v in bar %+v", h, h)
				}
				if h.thumbX < h.barX-0.5 || h.thumbX+h.thumbW > h.barX+h.barW+0.5 {
					t.Fatalf("horizontal thumb escapes bar: thumb=%+v bar=%+v", h, h)
				}
			}
			if tc.wantVertical && tc.wantHorizontal {
				if inputTestAbs((h.barX+h.barW)-v.barX) > 0.5 {
					t.Fatalf("horizontal bar right = %.2f, vertical bar left = %.2f; bars should meet at the corner",
						h.barX+h.barW, v.barX)
				}
				if inputTestAbs((v.barY+v.barH)-h.barY) > 0.5 {
					t.Fatalf("vertical bar bottom = %.2f, horizontal bar top = %.2f; bars should meet at the corner",
						v.barY+v.barH, h.barY)
				}
			}
			assertStockBarMatchesOverlay := func(axis string, barLayout *gui.Layout, bar appInputScrollbarBar) {
				t.Helper()
				if barLayout == nil || barLayout.Shape == nil {
					t.Fatalf("%s stock bar missing", axis)
				}
				got := barLayout.Shape
				if inputTestAbs(got.X-overlayShape.X-bar.barX) > 0.5 ||
					inputTestAbs(got.Y-overlayShape.Y-bar.barY) > 0.5 ||
					inputTestAbs(got.Width-bar.barW) > 0.5 ||
					inputTestAbs(got.Height-bar.barH) > 0.5 {
					t.Fatalf("%s stock hit region = (%.1f,%.1f %.1fx%.1f), want overlay bar (%.1f,%.1f %.1fx%.1f)",
						axis, got.X-overlayShape.X, got.Y-overlayShape.Y, got.Width, got.Height,
						bar.barX, bar.barY, bar.barW, bar.barH)
				}
				if len(barLayout.Children) == 0 || barLayout.Children[0].Shape == nil {
					t.Fatalf("%s stock thumb missing", axis)
				}
				thumb := barLayout.Children[0].Shape
				if inputTestAbs(thumb.X-overlayShape.X-bar.thumbX) > 0.5 ||
					inputTestAbs(thumb.Y-overlayShape.Y-bar.thumbY) > 0.5 ||
					inputTestAbs(thumb.Width-bar.thumbW) > 0.5 ||
					inputTestAbs(thumb.Height-bar.thumbH) > 0.5 {
					t.Fatalf("%s stock thumb = (%.1f,%.1f %.1fx%.1f), want overlay thumb (%.1f,%.1f %.1fx%.1f)",
						axis, thumb.X-overlayShape.X, thumb.Y-overlayShape.Y, thumb.Width, thumb.Height,
						bar.thumbX, bar.thumbY, bar.thumbW, bar.thumbH)
				}
			}
			if tc.wantHorizontal {
				assertStockBarMatchesOverlay("horizontal", &field.Children[1], h)
			}
			if tc.wantVertical {
				assertStockBarMatchesOverlay("vertical", &field.Children[2], v)
			}
			// A single visible axis extends to the inner edge opposite its
			// content padding; clicking that extended end must still hit the
			// stock scrollbar and scroll the field.
			if tc.wantVertical != tc.wantHorizontal {
				var x, y float32
				if tc.wantVertical {
					x = field.Shape.X + field.Shape.Width - field.Shape.SizeBorder - v.barW/2
					y = field.Shape.Y + field.Shape.Height - field.Shape.SizeBorder - 3
				} else {
					x = field.Shape.X + field.Shape.Width - field.Shape.SizeBorder - 3
					y = field.Shape.Y + field.Shape.Height - field.Shape.SizeBorder - h.barH/2
				}
				down := &gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y}
				w.EventFn(down)
				w.TestRender(nil)
				up := &gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y}
				w.EventFn(up)
				w.TestRender(nil)
				sx, sy, err := w.TestScrollOffset(ids[0])
				if err != nil {
					t.Fatalf("read scroll offset after bar click: %v", err)
				}
				if (tc.wantVertical && sy >= -0.5) || (tc.wantHorizontal && sx >= -0.5) {
					t.Fatalf("clicking extended %s bar end did not scroll: offset=(%.1f,%.1f)",
						map[bool]string{true: "vertical", false: "horizontal"}[tc.wantVertical], sx, sy)
				}
			}
		})
	}
}

func TestInputScrollbarOverlayUsesTorOSHardwarePalette(t *testing.T) {
	palette := appScrollbarLightPalette
	if palette.track == gui.White || palette.groove == gui.White || palette.thumb == gui.White || palette.thumbBorder == gui.White {
		t.Fatalf("input scrollbar palette = %+v, want TorOS hardware colors without white tracks", palette)
	}
	if !palette.track.Eq(torOSScrollTrack) || !palette.thumb.Eq(torOSScrollThumb) {
		t.Fatalf("input scrollbar palette = %+v, want shared light TorOS palette", palette)
	}
}
