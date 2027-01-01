package ui

import "github.com/go-gui-org/go-gui/gui"

// modalEnterSubmit wires a workflow input to submit its modal on Enter.
// Single-line inputs already invoke OnEnter on Enter; multiline inputs opt
// into SubmitOnEnter so unmodified Enter submits while Shift+Enter still
// inserts a newline. The submit action owns its own busy/validation guards.
func modalEnterSubmit(cfg gui.InputCfg, submit func(*gui.Window)) gui.InputCfg {
	if submit == nil {
		return cfg
	}
	cfg.OnEnter = func(ctx gui.EventCtx) {
		if ctx.Window == nil {
			return
		}
		submit(ctx.Window)
		ctx.Window.InvalidateLayout()
		ctx.Consume()
	}
	if cfg.Mode == gui.InputMultiline {
		cfg.SubmitOnEnter = true
	}
	return cfg
}
