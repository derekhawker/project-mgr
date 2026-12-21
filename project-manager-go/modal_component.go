package main

import "github.com/go-gui-org/go-gui/gui"

// appModalConfig describes one application modal. The shared frame owns the
// compact header, scrollable body and fixed footer so callers cannot lose the
// footer when content grows or an error appears.
type appModalConfig struct {
	ID            string
	Title         string
	Body          []gui.View
	Footer        []gui.View
	CloseDisabled bool
	OnClose       func(gui.EventCtx)
}

type appModalOptions struct {
	ID       string
	Width    float32
	Height   float32
	OnCancel func(*gui.Window)
}

func appModalView(cfg appModalConfig) gui.View {
	id := cfg.ID
	if id == "" {
		id = "app-modal"
	}
	header := gui.Row(gui.ContainerCfg{
		ID: id + "-header", Sizing: gui.FillFit, Padding: gui.NewPadding(8, 10, 8, 10),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{ID: id + "-title", Text: cfg.Title, TextStyle: gui.CurrentTheme().TextStyleTitleSmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			appIconButton(appIconButtonConfig{
				ID: id + "-close", Icon: "close", A11YLabel: "Close dialog",
				Variant: gui.ButtonGhost, Size: 24, IconSize: 14, Disabled: cfg.CloseDisabled,
				OnClick: func(ctx gui.EventCtx) {
					if cfg.OnClose != nil {
						cfg.OnClose(ctx)
					}
					ctx.Consume()
				},
			}),
		},
	})
	body := gui.Column(gui.ContainerCfg{
		ID: id + "-body", Sizing: gui.FillFill, Scrollable: true, ScrollMode: gui.ScrollVerticalOnly,
		Padding: gui.NewPadding(4, 10, 8, 10), Spacing: gui.SpacingPx(8),
		Content: cfg.Body,
	})
	content := []gui.View{header, gui.Separator(gui.SeparatorCfg{Inset: gui.NoPadding}), body}
	if len(cfg.Footer) > 0 {
		footer := gui.Row(gui.ContainerCfg{
			ID: id + "-footer", Sizing: gui.FillFit, Padding: gui.NewPadding(8, 10, 8, 10),
			Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, Content: cfg.Footer,
		})
		content = append(content, gui.Separator(gui.SeparatorCfg{Inset: gui.NoPadding}), footer)
	}
	return gui.Column(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: content,
	})
}

// openAppModal shows a DialogCustom with no built-in chrome or padding; the
// reusable appModalView supplies the header, scrolling body and footer.
// Escape is disabled on the built-in dialog and handled centrally by
// handleAppEscape so modal close guards cannot be bypassed.
func openAppModal(window *gui.Window, options appModalOptions, build func(*gui.Window) appModalConfig) {
	window.Dialog(gui.DialogCfg{
		ID: options.ID, DialogType: gui.DialogCustom, Title: "", Padding: gui.NoPadding,
		Width: options.Width, Height: options.Height, EscapeDisabled: true,
		OnCancelNo: options.OnCancel,
		CustomView: func(window *gui.Window) gui.View {
			return appModalView(build(window))
		},
	})
}

// handleAppEscape routes Escape to the active application modal through its
// guarded close path. Widget-level handlers (such as the Workspace picker
// filter) consume Escape first; this fallback covers the rest of the modal.
func (s *appState) handleAppEscape(window *gui.Window) {
	switch {
	case s.picker.open:
		s.closeWorkspacePicker(window)
	case s.create.open:
		s.closeCreateDialog(window)
	case s.labelEditor.open:
		s.closeTicketLabelEditor(window)
	case s.workspaceRename.open:
		s.closeWorkspaceRename(window)
	case s.workspaceDelete.open:
		s.closeWorkspaceDelete(window)
	case s.worktreeWarning.open:
		s.closeWorktreeWarning(window)
	case s.batch.open:
		s.closeBatchDialog(window)
	case s.newWork.open:
		s.closeNewWorkDialog(window)
	case s.changeReview.ruleEditor != nil && s.changeReview.ruleEditor.open:
		s.closeChangeReviewRuleEditor(window)
	case s.changeReview.rulesModalOpen:
		s.closeChangeReviewRulesModal(window)
	case len(s.quickRequests.confirmDelete) > 0:
		s.quickRequests.confirmDelete = nil
		window.DialogDismiss()
	}
}
