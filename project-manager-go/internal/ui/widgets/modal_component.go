package widgets

import (
	"github.com/go-gui-org/go-gui/gui"
)

// AppModalConfig describes one application modal. The shared frame owns the
// compact header, optional pinned top and bottom regions, scrollable body, and
// fixed footer so callers cannot lose pinned controls or the footer when
// content grows or an error appears.
type AppModalConfig struct {
	ID    string
	Title string
	// ProgressStrip renders as a full-width strip directly below the modal
	// header, outside the scrollable body, so all workflow progress stays
	// visible and separated from the header. PinnedTop and PinnedBottom sit
	// outside the scrollable body so workflow status, steps, errors, and
	// persistent choices remain visible while the form scrolls. Header and
	// footer stay fixed as well.
	ProgressStrip []gui.View
	PinnedTop     []gui.View
	Body          []gui.View
	PinnedBottom  []gui.View
	Footer        []gui.View
	CloseDisabled bool
	OnClose       func(gui.EventCtx)
}

// AppModalSize is the shared width scale for application dialogs. Height
// defaults to auto (content-sized, capped to the window viewport); callers
// override Height only when a specific workflow needs a fixed dialog height.
type AppModalSize struct {
	Width float32
}

var (
	AppModalSizeSmall      = AppModalSize{Width: 480}
	AppModalSizeMedium     = AppModalSize{Width: 600}
	AppModalSizeLarge      = AppModalSize{Width: 760}
	AppModalSizeExtraLarge = AppModalSize{Width: 880}
)

// AppModalViewportInset keeps auto-height dialogs off the window edges before
// their scrollable body takes over.
const AppModalViewportInset float32 = 24

type AppModalOptions struct {
	ID   string
	Size AppModalSize
	// Height pins the dialog height when positive (clamped by the viewport
	// cap on shorter windows); 0 uses content-driven auto height.
	Height   float32
	OnCancel func(*gui.Window)
}

func (options AppModalOptions) Dimensions() (width, height float32) {
	width = options.Size.Width
	if width <= 0 {
		width = AppModalSizeMedium.Width
	}
	return width, options.Height
}

func AppModalMaxHeight(window *gui.Window) float32 {
	if window == nil {
		return 0
	}
	_, height := window.WindowSize()
	if height <= 0 {
		return 0
	}
	maxHeight := float32(height) - 2*AppModalViewportInset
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

// AutoGrowMultilineInput applies the shared multiline field policy: the field
// fills its container width, starts compact, grows with wrapped content, and
// caps at maxHeight so its own scrollbar handles longer text without pushing
// pinned modal regions or surrounding controls.
func AutoGrowMultilineInput(cfg gui.InputCfg, minHeight, maxHeight float32) gui.InputCfg {
	cfg.Mode = gui.InputMultiline
	cfg.Scrollable = true
	cfg.Sizing = gui.FillFit
	cfg.Height = 0
	cfg.MinHeight = minHeight
	cfg.MaxHeight = maxHeight
	return cfg
}

func AppModalView(cfg AppModalConfig) gui.View {
	return AppModalViewWithHeight(cfg, 0, 0)
}

// AppModalViewWithHeight applies the dialog's height constraints to the modal
// root. A positive fixedHeight pins the dialog height (clamped by maxHeight
// when the window is shorter); otherwise the root sizes to its content up to
// maxHeight, leaving the scrollable body to absorb overflow.
func AppModalViewWithHeight(cfg AppModalConfig, fixedHeight, maxHeight float32) gui.View {
	return AppModalViewWithMotion(cfg, fixedHeight, maxHeight, nil)
}

// AppModalViewWithMotion builds the shared modal frame with an optional open
// animation. Direct callers and layout tests pass nil for an immediately
// settled frame; OpenAppModal passes the tweened state for fade + scale in.
func AppModalViewWithMotion(cfg AppModalConfig, fixedHeight, maxHeight float32, motion *AppMotionState) gui.View {
	id := cfg.ID
	if id == "" {
		id = "app-modal"
	}
	header := gui.Row(gui.ContainerCfg{
		ID: id + "-header", Sizing: gui.FillFit, Padding: gui.NewPadding(8, 12, 8, 12),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, Color: TorOSPanel,
		Content: []gui.View{
			gui.Text(gui.TextCfg{ID: id + "-title", Text: cfg.Title, TextStyle: gui.CurrentTheme().TextStyleTitleSmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			AppModalCloseButton(AppIconButtonConfig{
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
	body := AppScrollable(gui.ContainerCfg{
		ID: id + "-body", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly, Color: TorOSPage,
	}, gui.NewPadding(12, 12, 12, 12), 8, cfg.Body)
	content := []gui.View{header}
	if len(cfg.ProgressStrip) > 0 {
		content = append(content, cfg.ProgressStrip...)
	} else {
		content = append(content, gui.Separator(gui.SeparatorCfg{Inset: gui.NoPadding}))
	}
	if len(cfg.PinnedTop) > 0 {
		content = append(content, gui.Column(gui.ContainerCfg{
			ID: id + "-pinned-top", Sizing: gui.FillFit, Padding: gui.NewPadding(6, 12, 2, 12),
			Spacing: gui.SpacingPx(8), SizeBorder: gui.NoBorder, Color: TorOSPage, Content: cfg.PinnedTop,
		}))
	}
	content = append(content, body)
	if len(cfg.PinnedBottom) > 0 {
		content = append(content, gui.Column(gui.ContainerCfg{
			ID: id + "-pinned-bottom", Sizing: gui.FillFit, Padding: gui.NewPadding(6, 12, 6, 12),
			Spacing: gui.SpacingPx(8), SizeBorder: gui.NoBorder, Color: TorOSPage, Content: cfg.PinnedBottom,
		}))
	}
	if len(cfg.Footer) > 0 {
		footer := gui.Row(gui.ContainerCfg{
			ID: id + "-footer", Sizing: gui.FillFit, Padding: gui.NewPadding(8, 12, 8, 12),
			Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, Color: TorOSPanel, Content: cfg.Footer,
		})
		content = append(content, gui.Separator(gui.SeparatorCfg{Inset: gui.NoPadding}), footer)
	}
	root := gui.ContainerCfg{
		ID: id, Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Color: TorOSPage, ColorBorder: TorOSBorder,
		SizeBorder: gui.BorderPx(TorOSMenuBorderWidth),
		Radius:     gui.RadiusPx(AppButtonCornerRadius),
		Content:    content,
	}
	if motion != nil {
		motion.initialized = true
		root.Transform = gui.Scale(AppMotionScale(motion.value, AppModalOpenScale))
		root.TransformFn = func() gui.Transform {
			return gui.Scale(AppMotionScale(motion.value, AppModalOpenScale))
		}
		root.AmendLayout = func(ctx gui.EventCtx) {
			AppApplySubtreeOpacity(ctx.Layout, motion.value)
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

// OpenInputModal is the required entry point for workflow modals containing
// editable inputs. It delegates to OpenAppModal and centralizes the
// no-outside-dismiss policy: clicking the dialog curtain must never discard
// typed text or an in-progress proposal. The pinned go-gui DialogCustom blocks
// outside presses instead of dismissing; if a future go-gui version adds
// curtain dismissal, this wrapper is where input modals must opt out.
func OpenInputModal(window *gui.Window, options AppModalOptions, build func(*gui.Window) AppModalConfig) {
	OpenAppModal(window, options, build)
}

// ApplyModalFocusTarget consumes a queued focus target after the next layout
// and focuses its resolved shape, scrolling the named modal body to the top
// when restoring a step's primary input. It is shared by workflow modals that
// navigate back to an earlier step through a breadcrumb or Back action.
func ApplyModalFocusTarget(window *gui.Window, target *string, scrollBodyID string) {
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

// OpenAppModal shows a DialogCustom with no built-in chrome or padding; the
// reusable AppModalView supplies the header, scrolling body and footer.
// Escape is disabled on the built-in dialog and handled centrally by
// handleAppEscape so modal close guards cannot be bypassed.
func OpenAppModal(window *gui.Window, options AppModalOptions, build func(*gui.Window) AppModalConfig) {
	width, height := options.Dimensions()
	modalKey := options.ID
	if modalKey == "" {
		modalKey = "app-modal"
	}
	motion := AppMotionFor(window, AppModalMotionNamespace, modalKey)
	motion.initialized = true
	motion.open = true
	motion.value = 0
	AppStartMotionTween(window, AppMotionAnimID("app-modal-", modalKey),
		motion, 0, 1, AppModalOpenDuration)
	// Height stays auto on DialogCfg so the modal root can apply the current
	// viewport cap every frame, including after the window is resized. The
	// outer dialog is transparent and borderless; AppModalViewWithMotion
	// paints the animated TorOS frame inside it.
	window.Dialog(gui.DialogCfg{
		ID: options.ID, DialogType: gui.DialogCustom, Title: "", Padding: gui.NoPadding,
		Color: gui.ColorTransparent, ColorBorder: gui.ColorTransparent,
		SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
		Width: width, EscapeDisabled: true, CurtainColor: TorOSModalCurtain,
		OnCancelNo: options.OnCancel,
		CustomView: func(window *gui.Window) gui.View {
			return AppModalViewWithMotion(build(window), height, AppModalMaxHeight(window), motion)
		},
	})
}
