package main

import (
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-term/term"
)

// terminalLoadingSkeleton occupies the exact FillFill area of an embedded
// terminal while its session opens. The terminal-backed surface uses its
// known 24×80 cell geometry (13px monospace, ~0.6em cell width) so the
// loading state and the live terminal have the same footprint and no layout
// drift occurs when the session becomes ready.
func terminalLoadingSkeleton(label string) gui.View {
	const (
		rows    = 24
		cellW   = float32(7)
		cellH   = float32(17)
		maxCols = 80
	)
	bg := term.DefaultTheme.DefaultBG
	bar := gui.RGB(42, 43, 50)
	// A deterministic terminal-like run of line lengths in cells.
	pattern := []int{24, 58, 0, 38, 70, 62, 0, 46, 12, 0, 54, 66, 30, 0, 72, 48, 0, 60, 26, 64, 0, 40, 56, 18}
	var lines []gui.View
	for row := 0; row < rows; row++ {
		cols := pattern[row%len(pattern)]
		content := []gui.View{}
		if cols > 0 {
			width := float32(cols) * cellW
			if cols > maxCols {
				width = float32(maxCols) * cellW
			}
			content = append(content, gui.Row(gui.ContainerCfg{
				Sizing: gui.FixedFixed, Width: width, Height: cellH - 7,
				Color: bar, Radius: gui.RadiusPx(2), Padding: gui.NoPadding,
				SizeBorder: gui.NoBorder,
			}))
		}
		lines = append(lines, gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFixed, Height: cellH, Padding: gui.NoPadding,
			VAlign: gui.VAlignMiddle, Content: content,
		}))
	}
	labelStyle := gui.TextStyle{Family: "monospace", Size: 13, Color: gui.RGB(150, 152, 160)}
	return gui.Column(gui.ContainerCfg{
		ID: "ticket-terminal-loading", Sizing: gui.FillFill, Color: bg, Clip: true,
		Padding: gui.NewPadding(8, 8, 8, 8), Spacing: gui.SpacingPx(0),
		A11YCfg: gui.A11YCfg{A11YLabel: label},
		Content: []gui.View{
			gui.Text(gui.TextCfg{ID: "ticket-terminal-loading-label", Text: label, TextStyle: labelStyle, Sizing: gui.FitFit}),
			gui.Column(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.NoSpacing, Content: lines}),
		},
	})
}

// loadingInline is a compact skeleton for small loading regions such as a
// header control or a modal field.
func loadingInline(label string) gui.View {
	theme := gui.CurrentTheme()
	rows := []gui.View{gui.Label(label, theme.TextStyleBodySmall)}
	for i := 0; i < 2; i++ {
		rows = append(rows, gui.Row(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: 150, Height: 8,
			Color: theme.ColorBorder, Radius: gui.RadiusPx(3),
			SizeBorder: gui.NoBorder, Padding: gui.NoPadding,
		}))
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FitFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(4), Content: rows,
	})
}

// loadingRows is a static, region-level skeleton. Individual bars are
// decorative; the single label describes the pending content.
func loadingRows(label string, count int) gui.View {
	rows := []gui.View{gui.Label(label, gui.CurrentTheme().TextStyleBodySmall)}
	for i := 0; i < count; i++ {
		rows = append(rows, gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFixed, Height: 18, MaxWidth: 360,
			Color: gui.CurrentTheme().ColorBorder, Radius: gui.RadiusPx(3),
			SizeBorder: gui.NoBorder, Padding: gui.NoPadding,
		}))
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NewPadding(4, 8, 4, 8),
		Spacing: gui.SpacingPx(10), SizeBorder: gui.NoBorder, Content: rows,
	})
}
