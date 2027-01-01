//go:build linux && !js && !android && (amd64 || arm64)

package gl

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend/internal/wl"
)

// Layer-shell windows (gui.WindowCfg.LayerShell).
//
// A layer surface is used for unattended and live-testing windows: it fills
// the chosen output without taking compositor focus, does not appear in the
// taskbar or switcher, and receives no real pointer or keyboard input. It
// replaces the xdg_toplevel role; rendering, scaling, presenting, input
// event dispatch (the controller's synthetic events) and teardown all stay
// on the shared Wayland path.

// layerShellNamespace is the zwlr_layer_shell_v1 namespace used when the
// app manifest has no application id.
const layerShellNamespace = "go-gui"

// makeLayerSurface gives ww.surface the zwlr_layer_surface_v1 role: a
// surface anchored to all four edges of the requested output (or the
// compositor's choice when Output is empty) in the configured layer, with
// exclusive zone -1, keyboard interactivity none and an empty input region.
// Its first commit carries no buffer and asks for the initial configure.
func (ww *wlWindow) makeLayerSurface(cfg gui.WindowCfg) error {
	d := ww.d
	ls := cfg.LayerShell
	if !d.layerShell.Valid() {
		return errors.New("wayland: compositor offers no zwlr_layer_shell_v1 (required for LayerShell)")
	}
	if ls.Layer > gui.LayerShellOverlay {
		return fmt.Errorf("wayland: invalid layer-shell layer %d", uint32(ls.Layer))
	}
	var output wl.Output
	if ls.Output != "" {
		if len(d.outputs) > 0 && !d.outputNamesAvailable() {
			return errors.New("wayland: output names unavailable: compositor bound wl_output older than version 4")
		}
		// openWaylandDisplay binds the outputs during its first round trip,
		// so their name events may not have arrived yet. One more round
		// trip flushes the binds and delivers the names before lookup.
		if err := d.conn.Roundtrip(); err != nil {
			return fmt.Errorf("wayland: resolve layer output %q: %w", ls.Output, err)
		}
		o, names := d.outputByName(ls.Output)
		if o == nil {
			if len(names) == 0 {
				if len(d.outputs) > 0 {
					return fmt.Errorf("wayland: output %q unavailable: compositor sent no wl_output names (needs wl_output version 4)", ls.Output)
				}
				return fmt.Errorf("wayland: no Wayland outputs reported; cannot place layer surface on output %q", ls.Output)
			}
			return fmt.Errorf("wayland: no output named %q (available: %s)", ls.Output, strings.Join(names, ", "))
		}
		output = o.proxy
	}
	namespace := cfg.AppInfo.ID
	if namespace == "" {
		namespace = cfg.WMClass
	}
	if namespace == "" {
		namespace = layerShellNamespace
	}
	ww.layer = d.layerShell.GetLayerSurface(ww.surface, output, uint32(ls.Layer), namespace)
	ww.layer.SetSize(0, 0)
	ww.layer.SetAnchor(wl.ZwlrLayerSurfaceV1AnchorTop | wl.ZwlrLayerSurfaceV1AnchorBottom |
		wl.ZwlrLayerSurfaceV1AnchorLeft | wl.ZwlrLayerSurfaceV1AnchorRight)
	ww.layer.SetExclusiveZone(-1)
	ww.layer.SetKeyboardInteractivity(wl.ZwlrLayerSurfaceV1KeyboardInteractivityNone)
	// Empty input region: the surface ignores real pointer, touch and tablet
	// input. Synthetic events from the live controller still dispatch through
	// gui.EventFn, as for any unfocused window.
	region := d.compositor.CreateRegion()
	ww.surface.SetInputRegion(region)
	region.Destroy()
	ww.layer.SetHandlers(wl.ZwlrLayerSurfaceV1Handlers{
		Configure: ww.applyLayerConfigure,
		Closed:    func() { gui.DispatchCloseRequest(ww.b.plat.w) },
	})
	ww.surface.Commit()
	return nil
}

// applyLayerConfigure handles zwlr_layer_surface_v1.configure: acknowledge
// the serial and adopt the size the compositor assigned. A zero dimension
// leaves that axis at the current size, like xdg_toplevel.configure.
func (ww *wlWindow) applyLayerConfigure(serial uint32, width uint32, height uint32) {
	ww.layer.AckConfigure(serial)
	cw, ch := layerConfigureSize(width, height)
	w, h := configureSize(cw, ch, ww.logW, ww.logH)
	ww.applyPending(w, h)
}

// layerConfigureSize converts a configure's uint dimensions to the bounded
// int32 the window uses. A value over wlMaxWindowSize is clamped before the
// conversion so it cannot wrap negative.
func layerConfigureSize(width, height uint32) (int32, int32) {
	c := func(v uint32) int32 {
		if v > wlMaxWindowSize {
			return wlMaxWindowSize
		}
		return int32(v)
	}
	return c(width), c(height)
}
