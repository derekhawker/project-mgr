package ui

import (
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

// wizardStepIndicator renders the shared numbered stepper used by modal
// wizards. Active numbers fill with a soft primary blue inside a 36px
// (2.25rem) circle with a 3px border matching its fill; inactive steps keep
// the neutral grey fill with the same 3px light-blue border so they stay
// visible against the modal surface. A 1px connector links the steps and
// labels sit beneath them.
func wizardStepIndicator(id string, active int, labels ...string) gui.View {
	theme := gui.CurrentTheme()
	var parts []gui.View
	for index, label := range labels {
		number := index + 1
		isActive := number == active
		numberStyle := theme.TextStyleBodySmall.Bold()
		circleColor := theme.ColorInterior
		// Both states use the active fill as their border color: active steps
		// have a border matching their own fill, and inactive steps get a
		// clearly visible light-blue perimeter against the grey modal surface.
		borderColor := torOSPrimaryHover
		labelStyle := theme.TextStyleBodySmall
		if isActive {
			numberStyle.Color = theme.TextStyleBodySmall.Color
			circleColor = torOSPrimaryHover
			labelStyle = labelStyle.Bold()
		} else {
			numberStyle.Color = theme.TextStyleBodySmall.Color
			labelStyle.Color = mutedIconColor()
		}
		circle := gui.Circle(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: 36, Height: 36,
			Color: circleColor, ColorBorder: borderColor, SizeBorder: gui.BorderPx(3),
			Padding: gui.NoPadding, HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
			A11YCfg: gui.A11YCfg{A11YLabel: "Step " + string(rune('0'+number)) + ": " + label},
			Content: []gui.View{gui.Text(gui.TextCfg{Text: string(rune('0' + number)), TextStyle: numberStyle, Sizing: gui.FitFit})},
		})
		step := gui.Column(gui.ContainerCfg{
			Sizing: gui.FixedFit, Width: 96, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4),
			HAlign: gui.HAlignCenter, VAlign: gui.VAlignTop,
			Content: []gui.View{circle, gui.Text(gui.TextCfg{Text: label, TextStyle: labelStyle, Sizing: gui.FitFit})},
		})
		parts = append(parts, step)
		if index < len(labels)-1 {
			line := gui.Row(gui.ContainerCfg{Sizing: gui.FillFixed, Height: 1, Color: theme.ColorBorder, Padding: gui.NoPadding, SizeBorder: gui.NoBorder})
			parts = append(parts, gui.Row(gui.ContainerCfg{
				Sizing: gui.FixedFixed, Width: 32, Height: 36, Padding: gui.NoPadding,
				VAlign: gui.VAlignMiddle, Content: []gui.View{line},
			}))
		}
	}
	return gui.Row(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		HAlign: gui.HAlignCenter, VAlign: gui.VAlignTop, Content: parts,
	})
}

type wizardProgressRow struct {
	Label  string
	Status string // started, completed, failed, waiting
}

func progressStatusText(status string) string {
	switch status {
	case "completed":
		return "Done"
	case "failed":
		return "Failed"
	case "waiting":
		return "Waiting"
	default:
		return "In progress"
	}
}

// progressStatusColor returns the strong C64 fill used for the progress dot.
func progressStatusColor(status string) gui.Color {
	theme := gui.CurrentTheme()
	switch status {
	case "completed":
		return theme.ColorSuccess
	case "failed":
		return theme.ColorError
	case "waiting":
		return mutedIconColor()
	default:
		return theme.ColorWarning
	}
}

// progressStatusTextColor returns a readable status role for the text beside
// the fill dot; raw status fills are tuned for shapes, not small text on grey.
func progressStatusTextColor(status string) gui.Color {
	theme := gui.CurrentTheme()
	switch status {
	case "completed":
		return theme.TextStyleSuccess.Color
	case "failed":
		return theme.TextStyleError.Color
	case "waiting":
		return mutedIconColor()
	default:
		return theme.TextStyleWarning.Color
	}
}

// wizardProgressPanel shows a distinct compact progress surface directly
// beneath the modal heading. Each row uses a short summary label instead of
// raw tool names so loading never displaces later inputs.
func wizardProgressPanel(id, title string, rows []wizardProgressRow) gui.View {
	theme := gui.CurrentTheme()
	titleStyle := theme.TextStyleBodySmall.Bold()
	rowStyle := theme.TextStyleBodySmall
	baseStatusStyle := theme.TextStyleBodySmall
	if len(rows) == 0 {
		rows = []wizardProgressRow{{Label: title, Status: "started"}}
	}
	var content []gui.View
	content = append(content, gui.Text(gui.TextCfg{ID: id + "-title", Text: title, TextStyle: titleStyle, Sizing: gui.FillFit}))
	for index, row := range rows {
		if index > 0 {
			content = append(content, appListDivider(""))
		}
		dotColor := progressStatusColor(row.Status)
		statusStyle := baseStatusStyle
		statusStyle.Color = progressStatusTextColor(row.Status)
		dot := gui.Column(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: 7, Height: 7, Radius: gui.RadiusPx(2),
			Color: dotColor, Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
		})
		content = append(content, gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
			Content: []gui.View{
				dot,
				gui.Text(gui.TextCfg{ID: id + "-summary-" + string(rune('0'+index)), Text: row.Label, TextStyle: rowStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				gui.Text(gui.TextCfg{Text: progressStatusText(row.Status), TextStyle: statusStyle, Sizing: gui.FitFit}),
			},
		}))
	}
	return gui.Column(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFit, Padding: gui.NewPadding(6, 10, 6, 10), Spacing: gui.SpacingPx(4),
		Color:  theme.ColorInterior,
		Radius: gui.RadiusPx(2), A11YCfg: gui.A11YCfg{A11YLabel: title}, Content: content,
	})
}

// proposalToolSummary turns raw OpenCode tool activity into short, human
// progress summaries for the modal progress panel.
func proposalToolSummary(tool string) string {
	normalized := strings.ToLower(strings.TrimSpace(tool))
	switch normalized {
	case "preparing ticket", "preparing tickets", "preparing":
		return "Preparing proposal"
	case "skill", "read":
		return "Reviewing project guidance"
	case "websearch", "webfetch":
		return "Checking references"
	case "write", "edit", "bash", "shell":
		return "Researching workspace context"
	case "":
		return "Preparing proposal"
	default:
		summary := strings.ReplaceAll(strings.ReplaceAll(normalized, "_", " "), "-", " ")
		if len(summary) > 40 {
			summary = summary[:37] + "…"
		}
		return strings.ToUpper(summary[:1]) + summary[1:]
	}
}

func proposalProgressRows(items []proposalActivityItem) []wizardProgressRow {
	var rows []wizardProgressRow
	for _, item := range items {
		rows = append(rows, wizardProgressRow{Label: proposalToolSummary(item.Tool), Status: item.Status})
	}
	if len(rows) == 0 {
		rows = []wizardProgressRow{{Label: "Preparing proposal", Status: "started"}}
	}
	return rows
}

// modalFooterLayout places quiet dismissal actions on the left and wizard
// navigation on the right, with a flexible spacer between them. Callers pass
// Back only when it belongs before the primary action.
func modalFooterLayout(left []gui.View, right []gui.View) []gui.View {
	content := make([]gui.View, 0, len(left)+len(right)+1)
	content = append(content, left...)
	content = append(content, gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}))
	content = append(content, right...)
	return content
}
