package gui

// LayerShellLayer selects the stacking layer for a Wayland layer-shell
// surface. Values match zwlr_layer_shell_v1.layer, bottom-most first.
type LayerShellLayer uint32

const (
	LayerShellBackground LayerShellLayer = 0
	LayerShellBottom     LayerShellLayer = 1
	LayerShellTop        LayerShellLayer = 2
	LayerShellOverlay    LayerShellLayer = 3
)

// LayerShellConfig asks the native Wayland backend to create the window as
// a zwlr_layer_shell_v1 surface instead of an xdg_toplevel. It is intended
// for unattended and live-testing windows: the surface is anchored to all
// four output edges on the requested output, sets keyboard interactivity to
// none, is non-focusable, is skipped by taskbars, and gets an empty input
// region so it never receives real pointer or keyboard input.
//
// Output names a wl_output name (for example "eDP-1"); an empty Output lets
// the compositor choose. LayerShell is native-Wayland-only and requires the
// compositor to advertise zwlr_layer_shell_v1. When LayerShell is set,
// window creation never falls back to an activating X11 window: a missing
// layer-shell global, unavailable output, or non-Wayland session fails with
// an error.
type LayerShellConfig struct {
	// Output is the wl_output name to place the surface on. Empty lets the
	// compositor choose.
	Output string
	// Layer is the stacking layer. The zero value is LayerShellBackground.
	Layer LayerShellLayer
}
