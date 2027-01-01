package widgets

import "github.com/go-gui-org/go-gui/gui"

// AppAlertSeverity selects the semantic surface and leading icon for a shared
// app-wide alert strip. Attention alerts use the warm ochre warning fill;
// error alerts use the soft brick-red danger fill. Both keep dark ink so text
// contrast stays above 4.5:1.
type AppAlertSeverity int

const (
	AppAlertAttention AppAlertSeverity = iota
	AppAlertError
)

// AppAlertBannerConfig describes one full-width alert strip rendered at the
// top of the content column. Title is bold; Detail is an optional wrapped
// line; Rows hold optional structured content (for example waiting-session
// rows or per-failure detail lines). When DismissID is set a ghost close X
// matching the modal header close appears in the top-right corner.
type AppAlertBannerConfig struct {
	ID           string
	Severity     AppAlertSeverity
	Title        string
	TitleID      string
	Detail       string
	DetailID     string
	Rows         []gui.View
	DismissID    string
	DismissLabel string
	OnDismiss    func(gui.EventCtx)
	A11YLabel    string
}

func AppAlertBanner(cfg AppAlertBannerConfig) gui.View {
	theme := gui.CurrentTheme()
	fill, border, iconName := TorOSAlertWarningFill, TorOSAlertWarningBorder, "caution"
	if cfg.Severity == AppAlertError {
		fill, border, iconName = TorOSAlertErrorFill, TorOSAlertErrorBorder, "circleX"
	}

	titleStyle := theme.TextStyleBodySmall.Bold()
	titleStyle.Color = TorOSText
	detailStyle := theme.TextStyleBodySmall
	detailStyle.Color = TorOSText

	titleID := cfg.TitleID
	if titleID == "" {
		titleID = cfg.ID + "-title"
	}
	detailID := cfg.DetailID
	if detailID == "" {
		detailID = cfg.ID + "-detail"
	}

	var textItems []gui.View
	if cfg.Title != "" {
		textItems = append(textItems, gui.Text(gui.TextCfg{
			ID: titleID, Text: cfg.Title, TextStyle: titleStyle,
			Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		}))
	}
	if cfg.Detail != "" {
		textItems = append(textItems, gui.Text(gui.TextCfg{
			ID: detailID, Text: cfg.Detail, TextStyle: detailStyle,
			Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		}))
	}
	headerItems := []gui.View{
		AppIcon(iconName, 16, border),
		gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Spacing: gui.SpacingPx(2), Content: textItems,
		}),
	}
	if cfg.DismissID != "" {
		headerItems = append(headerItems, AppAlertCloseButton(cfg.DismissID, cfg.DismissLabel, cfg.OnDismiss))
	}
	items := []gui.View{
		gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Spacing: gui.SpacingPx(10), VAlign: gui.VAlignTop,
			Content: headerItems,
		}),
	}
	if len(cfg.Rows) > 0 {
		items = append(items, gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NewPadding(0, 0, 0, 26), SizeBorder: gui.NoBorder, Spacing: gui.SpacingPx(6),
			Content: cfg.Rows,
		}))
	}

	label := cfg.A11YLabel
	if label == "" {
		label = cfg.Title
		if cfg.Detail != "" {
			if label != "" {
				label += ": " + cfg.Detail
			} else {
				label = cfg.Detail
			}
		}
	}
	return gui.Column(gui.ContainerCfg{
		ID: cfg.ID, Sizing: gui.FillFit,
		Padding: gui.NewPadding(8, 12, 8, 12),
		Spacing: gui.SpacingPx(6),
		Color:   fill, SizeBorder: gui.BorderPx(TorOSDividerWidth), ColorBorder: border,
		A11YRole: gui.AccessRoleGroup, A11YCfg: gui.A11YCfg{A11YLabel: label},
		Content: items,
	})
}

// AppAlertCloseButton is the shared top-alert dismiss control: a 24px ghost
// icon button carrying the 14px close glyph, matching the modal header close
// footprint.
func AppAlertCloseButton(id, label string, onDismiss func(gui.EventCtx)) gui.View {
	if label == "" {
		label = "Dismiss alert"
	}
	return AppIconButton(AppIconButtonConfig{
		ID: id, Icon: "close", A11YLabel: label,
		Variant: gui.ButtonGhost, Size: 24, IconSize: 14,
		IconColor: TorOSText,
		OnClick: func(ctx gui.EventCtx) {
			if onDismiss != nil {
				onDismiss(ctx)
			}
			ctx.Consume()
		},
	})
}

// AppAlertTextLine renders one wrapped, selectable detail line inside an
// alert strip.
func AppAlertTextLine(id, text string) gui.View {
	style := gui.CurrentTheme().TextStyleBodySmall
	style.Color = TorOSText
	return gui.Text(gui.TextCfg{
		ID: id, Text: text, TextStyle: style,
		Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		Focusable: true, FocusSkip: true,
	})
}
