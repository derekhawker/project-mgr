package ui

import (
	"github.com/go-gui-org/go-gui/gui"
)

// appModalConfig describes one application modal. The shared frame owns the
// compact header, optional pinned top and bottom regions, scrollable body, and
// fixed footer so callers cannot lose pinned controls or the footer when
// content grows or an error appears.
type appModalConfig struct {
	ID    string
	Title string
	// PinnedTop and PinnedBottom sit outside the scrollable body so workflow
	// status, steps, errors, and persistent choices remain visible while the
	// form scrolls. Header and footer stay fixed as well.
	PinnedTop     []gui.View
	Body          []gui.View
	PinnedBottom  []gui.View
	Footer        []gui.View
	CloseDisabled bool
	OnClose       func(gui.EventCtx)
}

// appModalSize is the shared width scale for application dialogs. Height
// defaults to auto (content-sized, capped to the window viewport); callers
// override Height only when a specific workflow needs a fixed dialog height.
type appModalSize struct {
	width float32
}

var (
	appModalSizeSmall      = appModalSize{width: 480}
	appModalSizeMedium     = appModalSize{width: 600}
	appModalSizeLarge      = appModalSize{width: 760}
	appModalSizeExtraLarge = appModalSize{width: 880}
)

// appModalViewportInset keeps auto-height dialogs off the window edges before
// their scrollable body takes over.
const appModalViewportInset float32 = 24

type appModalOptions struct {
	ID   string
	Size appModalSize
	// Height pins the dialog height when positive (clamped by the viewport
	// cap on shorter windows); 0 uses content-driven auto height.
	Height   float32
	OnCancel func(*gui.Window)
}

func (options appModalOptions) dimensions() (width, height float32) {
	width = options.Size.width
	if width <= 0 {
		width = appModalSizeMedium.width
	}
	return width, options.Height
}

func appModalMaxHeight(window *gui.Window) float32 {
	if window == nil {
		return 0
	}
	_, height := window.WindowSize()
	if height <= 0 {
		return 0
	}
	maxHeight := float32(height) - 2*appModalViewportInset
	if maxHeight > 0 {
		return maxHeight
	}
	// Keep a positive cap on extremely short windows; zero would mean
	// unbounded to the dialog layout.
	maxHeight = float32(height) - 2
	if maxHeight <= 0 {
		maxHeight = 1
	}
	return maxHeight
}

// autoGrowMultilineInput applies the shared multiline field policy: the field
// fills its container width, starts compact, grows with wrapped content, and
// caps at maxHeight so its own scrollbar handles longer text without pushing
// pinned modal regions or surrounding controls.
func autoGrowMultilineInput(cfg gui.InputCfg, minHeight, maxHeight float32) gui.InputCfg {
	cfg.Mode = gui.InputMultiline
	cfg.Scrollable = true
	cfg.Sizing = gui.FillFit
	cfg.Height = 0
	cfg.MinHeight = minHeight
	cfg.MaxHeight = maxHeight
	return cfg
}

func appModalView(cfg appModalConfig) gui.View {
	return appModalViewWithHeight(cfg, 0, 0)
}

// appModalViewWithHeight applies the dialog's height constraints to the modal
// root. A positive fixedHeight pins the dialog height (clamped by maxHeight
// when the window is shorter); otherwise the root sizes to its content up to
// maxHeight, leaving the scrollable body to absorb overflow.
func appModalViewWithHeight(cfg appModalConfig, fixedHeight, maxHeight float32) gui.View {
	return appModalViewWithMotion(cfg, fixedHeight, maxHeight, nil)
}

// appModalViewWithMotion builds the shared modal frame with an optional open
// animation. Direct callers and layout tests pass nil for an immediately
// settled frame; openAppModal passes the tweened state for fade + scale in.
func appModalViewWithMotion(cfg appModalConfig, fixedHeight, maxHeight float32, motion *appMotionState) gui.View {
	id := cfg.ID
	if id == "" {
		id = "app-modal"
	}
	header := gui.Row(gui.ContainerCfg{
		ID: id + "-header", Sizing: gui.FillFit, Padding: gui.NewPadding(8, 12, 8, 12),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, Color: torOSPanel,
		Content: []gui.View{
			gui.Text(gui.TextCfg{ID: id + "-title", Text: cfg.Title, TextStyle: gui.CurrentTheme().TextStyleTitleSmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			appModalCloseButton(appIconButtonConfig{
				ID: id + "-close", Icon: "close", A11YLabel: "Close dialog",
				Size: 24, IconSize: 14, Disabled: cfg.CloseDisabled,
				OnClick: func(ctx gui.EventCtx) {
					if cfg.OnClose != nil {
						cfg.OnClose(ctx)
					}
					ctx.Consume()
				},
			}),
		},
	})
	body := appScrollable(gui.ContainerCfg{
		ID: id + "-body", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly, Color: torOSPage,
	}, gui.NewPadding(12, 12, 12, 12), 8, cfg.Body)
	content := []gui.View{header, gui.Separator(gui.SeparatorCfg{Inset: gui.NoPadding})}
	if len(cfg.PinnedTop) > 0 {
		content = append(content, gui.Column(gui.ContainerCfg{
			ID: id + "-pinned-top", Sizing: gui.FillFit, Padding: gui.NewPadding(6, 12, 2, 12),
			Spacing: gui.SpacingPx(8), SizeBorder: gui.NoBorder, Color: torOSPage, Content: cfg.PinnedTop,
		}))
	}
	content = append(content, body)
	if len(cfg.PinnedBottom) > 0 {
		content = append(content, gui.Column(gui.ContainerCfg{
			ID: id + "-pinned-bottom", Sizing: gui.FillFit, Padding: gui.NewPadding(6, 12, 6, 12),
			Spacing: gui.SpacingPx(8), SizeBorder: gui.NoBorder, Color: torOSPage, Content: cfg.PinnedBottom,
		}))
	}
	if len(cfg.Footer) > 0 {
		footer := gui.Row(gui.ContainerCfg{
			ID: id + "-footer", Sizing: gui.FillFit, Padding: gui.NewPadding(8, 12, 8, 12),
			Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, Color: torOSPanel, Content: cfg.Footer,
		})
		content = append(content, gui.Separator(gui.SeparatorCfg{Inset: gui.NoPadding}), footer)
	}
	root := gui.ContainerCfg{
		ID: id, Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Color: torOSPage, ColorBorder: torOSBorder,
		SizeBorder: gui.BorderPx(torOSMenuBorderWidth),
		Radius:     gui.RadiusPx(appButtonCornerRadius),
		Content:    content,
	}
	if motion != nil {
		motion.initialized = true
		root.Transform = gui.Scale(appMotionScale(motion.value, appModalOpenScale))
		root.TransformFn = func() gui.Transform {
			return gui.Scale(appMotionScale(motion.value, appModalOpenScale))
		}
		root.AmendLayout = func(ctx gui.EventCtx) {
			appApplySubtreeOpacity(ctx.Layout, motion.value)
		}
	}
	if maxHeight > 0 {
		root.MaxHeight = maxHeight
	}
	if fixedHeight > 0 {
		if maxHeight > 0 && fixedHeight > maxHeight {
			fixedHeight = maxHeight
		}
		root.Sizing = gui.FillFixed
		root.Height = fixedHeight
	}
	return gui.Column(root)
}

// openInputModal is the required entry point for workflow modals containing
// editable inputs. It delegates to openAppModal and centralizes the
// no-outside-dismiss policy: clicking the dialog curtain must never discard
// typed text or an in-progress proposal. The pinned go-gui DialogCustom blocks
// outside presses instead of dismissing; if a future go-gui version adds
// curtain dismissal, this wrapper is where input modals must opt out.
func openInputModal(window *gui.Window, options appModalOptions, build func(*gui.Window) appModalConfig) {
	openAppModal(window, options, build)
}

// applyModalFocusTarget consumes a queued focus target after the next layout
// and focuses its resolved shape, scrolling the named modal body to the top
// when restoring a step's primary input. It is shared by workflow modals that
// navigate back to an earlier step through a breadcrumb or Back action.
func applyModalFocusTarget(window *gui.Window, target *string, scrollBodyID string) {
	if window == nil || target == nil || *target == "" {
		return
	}
	id := *target
	*target = ""
	window.QueueCommand(func(win *gui.Window) {
		ids := win.ResolveID(id)
		if len(ids) == 0 {
			return
		}
		win.SetFocus(ids[0])
		if scrollBodyID != "" {
			if bodies := win.ResolveID(scrollBodyID); len(bodies) > 0 {
				win.ScrollVerticalTo(bodies[0], 0)
			}
		}
	})
}

// openAppModal shows a DialogCustom with no built-in chrome or padding; the
// reusable appModalView supplies the header, scrolling body and footer.
// Escape is disabled on the built-in dialog and handled centrally by
// handleAppEscape so modal close guards cannot be bypassed.
func openAppModal(window *gui.Window, options appModalOptions, build func(*gui.Window) appModalConfig) {
	width, height := options.dimensions()
	modalKey := options.ID
	if modalKey == "" {
		modalKey = "app-modal"
	}
	motion := appMotionFor(window, appModalMotionNamespace, modalKey)
	motion.initialized = true
	motion.open = true
	motion.value = 0
	appStartMotionTween(window, appMotionAnimID("app-modal-", modalKey),
		motion, 0, 1, appModalOpenDuration)
	// Height stays auto on DialogCfg so the modal root can apply the current
	// viewport cap every frame, including after the window is resized. The
	// outer dialog is transparent and borderless; appModalViewWithMotion
	// paints the animated TorOS frame inside it.
	window.Dialog(gui.DialogCfg{
		ID: options.ID, DialogType: gui.DialogCustom, Title: "", Padding: gui.NoPadding,
		Color: gui.ColorTransparent, ColorBorder: gui.ColorTransparent,
		SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
		Width: width, EscapeDisabled: true, CurtainColor: torOSModalCurtain,
		OnCancelNo: options.OnCancel,
		CustomView: func(window *gui.Window) gui.View {
			return appModalViewWithMotion(build(window), height, appModalMaxHeight(window), motion)
		},
	})
}

type appEscapeTarget uint8

const (
	appEscapeNone appEscapeTarget = iota
	appEscapePicker
	appEscapeCreate
	appEscapeLabelEditor
	appEscapeWorkspaceRename
	appEscapeWorkspaceDelete
	appEscapeBatch
	appEscapeNewWork
	appEscapeRuleEditor
	appEscapeRulesModal
	appEscapeQuickRequestDelete
)

// activeEscapeTarget is the single classifier for Escape fallback availability
// and close dispatch, so the command guard and close switch cannot drift.
func (s *appState) activeEscapeTarget() appEscapeTarget {
	switch {
	case s.picker.open:
		return appEscapePicker
	case s.create.open:
		return appEscapeCreate
	case s.labelEditor.open:
		return appEscapeLabelEditor
	case s.workspaceRename.open:
		return appEscapeWorkspaceRename
	case s.workspaceDelete.open:
		return appEscapeWorkspaceDelete
	case s.batch.open:
		return appEscapeBatch
	case s.newWork.open:
		return appEscapeNewWork
	case s.changeReview.ruleEditor != nil && s.changeReview.ruleEditor.open:
		return appEscapeRuleEditor
	case s.changeReview.rulesModalOpen:
		return appEscapeRulesModal
	case len(s.quickRequests.confirmDelete) > 0:
		return appEscapeQuickRequestDelete
	}
	return appEscapeNone
}

func (s *appState) appEscapeTargetActive() bool {
	return s.activeEscapeTarget() != appEscapeNone
}

// handleAppEscape routes Escape to the active application modal through its
// guarded close path. Widget-level handlers (such as the Workspace picker
// filter) consume Escape first; this fallback covers the rest of the modal.
func (s *appState) handleAppEscape(window *gui.Window) {
	switch s.activeEscapeTarget() {
	case appEscapePicker:
		s.closeWorkspacePicker(window)
	case appEscapeCreate:
		s.closeCreateDialog(window)
	case appEscapeLabelEditor:
		s.closeTicketLabelEditor(window)
	case appEscapeWorkspaceRename:
		s.closeWorkspaceRename(window)
	case appEscapeWorkspaceDelete:
		s.closeWorkspaceDelete(window)
	case appEscapeBatch:
		s.closeBatchDialog(window)
	case appEscapeNewWork:
		s.closeNewWorkDialog(window)
	case appEscapeRuleEditor:
		s.closeChangeReviewRuleEditor(window)
	case appEscapeRulesModal:
		s.closeChangeReviewRulesModal(window)
	case appEscapeQuickRequestDelete:
		s.quickRequests.confirmDelete = nil
		window.DialogDismiss()
	}
}
