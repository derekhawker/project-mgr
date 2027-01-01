package widgets

import (
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-term/term"
)

// TerminalLoadingSkeleton occupies the FillFill area of an embedded terminal
// while its session opens. Use one large skeleton block so it reads as a
// pending terminal surface rather than fake text lines; keeping the same
// terminal-colored footprint avoids layout drift when the live terminal mounts.
func TerminalLoadingSkeleton(label string) gui.View {
	bg := term.DefaultTheme.DefaultBG
	bar := gui.RGB(42, 43, 50)
	labelStyle := gui.TextStyle{Family: "monospace", Size: 13, Color: gui.RGB(150, 152, 160)}
	return gui.Column(gui.ContainerCfg{
		ID: "ticket-terminal-loading", Sizing: gui.FillFill, Color: bg, Clip: true,
		Padding: gui.NewPadding(8, 8, 8, 8), Spacing: gui.SpacingPx(8),
		A11YCfg: gui.A11YCfg{A11YLabel: label},
		Content: []gui.View{
			gui.Text(gui.TextCfg{ID: "ticket-terminal-loading-label", Text: label, TextStyle: labelStyle, Sizing: gui.FitFit}),
			gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFill, Color: bar, Radius: gui.RadiusPx(2),
				Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
			}),
		},
	})
}

// LoadingInline is a compact skeleton for small loading regions such as a
// header control or a modal field.
func LoadingInline(label string) gui.View {
	theme := gui.CurrentTheme()
	rows := []gui.View{gui.Label(label, theme.TextStyleBodySmall)}
	for i := 0; i < 2; i++ {
		rows = append(rows, gui.Row(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: 150, Height: 8,
			Color: theme.ColorBorder, Radius: gui.RadiusPx(2),
			SizeBorder: gui.NoBorder, Padding: gui.NoPadding,
		}))
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FitFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(4), Content: rows,
	})
}

// LoadingRows is a static, region-level skeleton. Individual bars are
// decorative; the single label describes the pending content.
func LoadingRows(label string, count int) gui.View {
	rows := []gui.View{gui.Label(label, gui.CurrentTheme().TextStyleBodySmall)}
	for i := 0; i < count; i++ {
		rows = append(rows, gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFixed, Height: 18, MaxWidth: 360,
			Color: gui.CurrentTheme().ColorBorder, Radius: gui.RadiusPx(2),
			SizeBorder: gui.NoBorder, Padding: gui.NoPadding,
		}))
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NewPadding(4, 8, 4, 8),
		Spacing: gui.SpacingPx(10), SizeBorder: gui.NoBorder, Content: rows,
	})
}
