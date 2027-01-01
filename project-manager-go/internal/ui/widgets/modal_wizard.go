package widgets

import (
	"fmt"

	"github.com/go-gui-org/go-gui/gui"
)

// WizardStepBreadcrumb renders modal workflow progress as a breadcrumb trail.
// Previous steps are clickable back-navigation targets with the completion
// checkmark-o icon, future steps stay plain and unbolded, and the active step
// sits in a light-blue badge. onSelect receives the 1-based step number; it is
// only wired for previous steps. Slanted separators match the page breadcrumb.
func WizardStepBreadcrumb(id string, active int, onSelect func(int, gui.EventCtx), labels ...string) gui.View {
	theme := gui.CurrentTheme()
	content := make([]gui.View, 0, len(labels)*2)
	for index, label := range labels {
		step := index + 1
		stepID := fmt.Sprintf("%s-step-%d", id, step)
		if index > 0 {
			content = append(content, PageBreadcrumbSeparator())
		}
		switch {
		case step < active:
			labelStyle := theme.TextStyleBodySmall
			icon := AppIcon("checkmark-o", PageBreadcrumbIconSize, AppDecorativeIconColor("checkmark-o"))
			stepCfg := gui.ContainerCfg{
				ID: stepID, Sizing: gui.FitFit, Padding: gui.NewPadding(PageBreadcrumbPadY, PageBreadcrumbPadX, PageBreadcrumbPadY, PageBreadcrumbPadX),
				Spacing: gui.SpacingPx(PageBreadcrumbIconGap), VAlign: gui.VAlignMiddle,
				Color: gui.ColorTransparent, SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(AppButtonCornerRadius),
				A11YCfg: gui.A11YCfg{A11YLabel: fmt.Sprintf("Step %d: %s, completed", step, label)},
				Content: []gui.View{
					icon,
					gui.Text(gui.TextCfg{Text: label, TextStyle: labelStyle, Sizing: gui.FitFit, Mode: gui.TextModeSingleLine}),
				},
			}
			if onSelect != nil {
				stepCfg.A11YRole = gui.AccessRoleButton
				stepCfg.Hover = gui.HoverStyle{Color: TorOSHover, Cursor: gui.CursorPointingHand}
				stepCfg.OnClick = AppClickOnRelease(nil, func(ctx gui.EventCtx) {
					onSelect(step, ctx)
					ctx.Consume()
				})
			} else {
				stepCfg.A11YRole = gui.AccessRoleStaticText
			}
			content = append(content, gui.Row(stepCfg))
		case step == active:
			labelStyle := theme.TextStyleBodySmall.Bold()
			content = append(content, gui.Row(gui.ContainerCfg{
				ID: stepID, Sizing: gui.FitFit, Padding: gui.NewPadding(1, 8, 1, 8),
				Spacing: gui.SpacingPx(PageBreadcrumbIconGap), VAlign: gui.VAlignMiddle,
				Color: TorOSPrimaryHover, ColorBorder: TorOSPrimaryEdge, SizeBorder: gui.BorderThin,
				Radius:   gui.RadiusPx(AppButtonCornerRadius),
				A11YRole: gui.AccessRoleStaticText,
				A11YCfg:  gui.A11YCfg{A11YLabel: fmt.Sprintf("Step %d: %s, current step", step, label)},
				Content: []gui.View{gui.Text(gui.TextCfg{
					Text: label, TextStyle: labelStyle, Sizing: gui.FitFit, Mode: gui.TextModeSingleLine,
				})},
			}))
		default:
			labelStyle := theme.TextStyleBodySmall
			labelStyle.Color = MutedIconColor()
			content = append(content, gui.Row(gui.ContainerCfg{
				ID: stepID, Sizing: gui.FitFit, Padding: gui.NewPadding(PageBreadcrumbPadY, PageBreadcrumbPadX, PageBreadcrumbPadY, PageBreadcrumbPadX),
				VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
				A11YCfg: gui.A11YCfg{A11YLabel: fmt.Sprintf("Step %d: %s", step, label)},
				Content: []gui.View{gui.Text(gui.TextCfg{
					Text: label, TextStyle: labelStyle, Sizing: gui.FitFit, Mode: gui.TextModeSingleLine,
				})},
			}))
		}
	}
	return gui.Row(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(PageBreadcrumbGap),
		HAlign: gui.HAlignStart, VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
		A11YRole: gui.AccessRoleToolbar, A11YCfg: gui.A11YCfg{A11YLabel: "Workflow steps"},
		Content: content,
	})
}

type WizardProgressRow struct {
	Label  string
	Status string // started, completed, failed, waiting
}

func ProgressStatusText(status string) string {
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

// ProgressStatusColor returns the strong C64 fill used for the progress dot.
func ProgressStatusColor(status string) gui.Color {
	theme := gui.CurrentTheme()
	switch status {
	case "completed":
		return theme.ColorSuccess
	case "failed":
		return theme.ColorError
	case "waiting":
		return MutedIconColor()
	default:
		return theme.ColorWarning
	}
}

// ProgressStatusTextColor returns a readable status role for the text beside
// the fill dot; raw status fills are tuned for shapes, not small text on grey.
func ProgressStatusTextColor(status string) gui.Color {
	theme := gui.CurrentTheme()
	switch status {
	case "completed":
		return theme.TextStyleSuccess.Color
	case "failed":
		return theme.TextStyleError.Color
	case "waiting":
		return MutedIconColor()
	default:
		return theme.TextStyleWarning.Color
	}
}

// WizardProgressPanel shows a distinct compact progress surface directly
// beneath the modal heading. Each row uses a short summary label instead of
// raw tool names so loading never displaces later inputs.
func WizardProgressPanel(id, title string, rows []WizardProgressRow) gui.View {
	theme := gui.CurrentTheme()
	titleStyle := theme.TextStyleBodySmall.Bold()
	rowStyle := theme.TextStyleBodySmall
	baseStatusStyle := theme.TextStyleBodySmall
	if len(rows) == 0 {
		rows = []WizardProgressRow{{Label: title, Status: "started"}}
	}
	var content []gui.View
	content = append(content, gui.Text(gui.TextCfg{ID: id + "-title", Text: title, TextStyle: titleStyle, Sizing: gui.FillFit}))
	for index, row := range rows {
		if index > 0 {
			content = append(content, AppListDivider(""))
		}
		dotColor := ProgressStatusColor(row.Status)
		statusStyle := baseStatusStyle
		statusStyle.Color = ProgressStatusTextColor(row.Status)
		dot := gui.Column(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: 7, Height: 7, Radius: gui.RadiusPx(2),
			Color: dotColor, Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
		})
		content = append(content, gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
			Content: []gui.View{
				dot,
				gui.Text(gui.TextCfg{ID: id + "-summary-" + string(rune('0'+index)), Text: row.Label, TextStyle: rowStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				gui.Text(gui.TextCfg{Text: ProgressStatusText(row.Status), TextStyle: statusStyle, Sizing: gui.FitFit}),
			},
		}))
	}
	return gui.Column(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFit, Padding: gui.NewPadding(6, 10, 6, 10), Spacing: gui.SpacingPx(4),
		Color:  theme.ColorInterior,
		Radius: gui.RadiusPx(2), A11YCfg: gui.A11YCfg{A11YLabel: title}, Content: content,
	})
}

// ModalFooterLayout places quiet dismissal actions on the left and wizard
// navigation on the right, with a flexible spacer between them. Callers pass
// Back only when it belongs before the primary action.
func ModalFooterLayout(left []gui.View, right []gui.View) []gui.View {
	content := make([]gui.View, 0, len(left)+len(right)+1)
	content = append(content, left...)
	content = append(content, gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}))
	content = append(content, right...)
	return content
}
