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
	for _, tc := range []struct {
		name       string
		text       string
		wantTravel bool
	}{
		{"overflowing", longWide, true},
		{"short", "Short text", false},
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
			if frame.Children[1].Shape == nil || !strings.HasSuffix(frame.Children[1].Shape.ID, "-scrollbar-overlay") {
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
			if overlay.vertical.visible != tc.wantTravel {
				t.Fatalf("vertical scrollbar visible = %v, want %v (state=%+v)",
					overlay.vertical.visible, tc.wantTravel, overlay.vertical)
			}
			if !tc.wantTravel {
				if overlay.horizontal.visible {
					t.Fatalf("short input should not show horizontal scrollbar: %+v", overlay.horizontal)
				}
				return
			}
			if !overlay.horizontal.visible {
				t.Fatalf("unbreakable long line should show horizontal scrollbar: %+v", overlay.horizontal)
			}
			h, v := overlay.horizontal, overlay.vertical
			if inputTestAbs((h.barX+h.barW)-v.barX) > 0.5 {
				t.Fatalf("horizontal bar right = %.2f, vertical bar left = %.2f; bars should meet at the corner",
					h.barX+h.barW, v.barX)
			}
			if inputTestAbs((v.barY+v.barH)-h.barY) > 0.5 {
				t.Fatalf("vertical bar bottom = %.2f, horizontal bar top = %.2f; bars should meet at the corner",
					v.barY+v.barH, h.barY)
			}
			contentRight := field.Shape.X + field.Shape.Width - field.Shape.Padding.Right - frame.Children[1].Shape.X
			if inputTestAbs(v.barX-contentRight) > 0.5 {
				t.Fatalf("vertical bar left = %.2f, want field content right edge %.2f (bar overlays only reserved padding)",
					v.barX, contentRight)
			}
			if v.thumbW != v.barW || v.thumbH >= v.barH {
				t.Fatalf("vertical thumb geometry = %+v in bar %+v", v, v)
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
