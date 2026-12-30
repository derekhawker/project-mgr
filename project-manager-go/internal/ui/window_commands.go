package ui

import (
	"github.com/go-gui-org/go-gui/gui"
)

// registerAppWindowCommands installs the unhandled-key fallbacks that the app
// needs without a WindowCfg.OnEvent handler. go-gui disables idle pointer moves
// whenever OnEvent is set, so every pointer move over a button or selectable
// text resets the cursor to an arrow before the next frame restores the hover
// cursor; non-global fallback commands keep Escape and Change Review keyboard
// scrolling working while leaving idle pointer moves enabled. The Escape
// shortcut intentionally matches unmodified Escape; modified Escape chords are
// reserved for widget and global shortcuts.
func registerAppWindowCommands(window *gui.Window) error {
	if window == nil {
		return nil
	}
	commands := []gui.Command{
		{
			ID:       "app-modal-escape",
			Shortcut: gui.Shortcut{Key: gui.KeyEscape},
			CanExecute: func(window *gui.Window) bool {
				return gui.State[appState](window).appEscapeTargetActive()
			},
			Execute: func(_ *gui.Event, window *gui.Window) {
				gui.State[appState](window).handleAppEscape(window)
			},
		},
	}
	scrollKeys := []struct {
		id  string
		key gui.KeyCode
	}{
		{"up", gui.KeyUp},
		{"down", gui.KeyDown},
		{"page-up", gui.KeyPageUp},
		{"page-down", gui.KeyPageDown},
		{"home", gui.KeyHome},
		{"end", gui.KeyEnd},
	}
	for _, entry := range scrollKeys {
		commands = append(commands, gui.Command{
			ID:       "change-review-scroll-" + entry.id,
			Shortcut: gui.Shortcut{Key: entry.key},
			CanExecute: func(window *gui.Window) bool {
				return gui.State[appState](window).changeReviewScrollCommandAvailable(entry.key, window)
			},
			Execute: func(e *gui.Event, window *gui.Window) {
				gui.State[appState](window).scrollChangeReviewDiffByKey(e, window)
			},
		})
	}
	return window.RegisterCommands(commands...)
}
