package ui

import "github.com/go-gui-org/go-gui/gui"

// appAccent is one TorOS chromatic role used for destination identity
// (breadcrumb tab icons and navigation accents). Ink is chosen for contrast on
// Fill and follows the same accent across rest, hover, pressed, and focus
// states.
type appAccent struct {
	Fill    gui.Color
	Hover   gui.Color
	Pressed gui.Color
	Ink     gui.Color
}

var (
	appAccentBlue = appAccent{
		Fill: torOSBlue, Hover: gui.Hex(0x4A5B9E), Pressed: gui.Hex(0x42528A), Ink: gui.White,
	}
	appAccentOchre = appAccent{
		Fill: torOSOchre, Hover: gui.Hex(0x9E6829), Pressed: gui.Hex(0x6F481B), Ink: gui.White,
	}
	appAccentGreen = appAccent{
		Fill: torOSGreen, Hover: gui.Hex(0x7BC24E), Pressed: gui.Hex(0x4F8230), Ink: gui.RGBA(0, 0, 0, 255),
	}
	appAccentLavender = appAccent{
		Fill: torOSLavender, Hover: gui.Hex(0x9388E8), Pressed: gui.Hex(0x766ACC), Ink: gui.RGBA(0, 0, 0, 255),
	}
	appAccentCyan = appAccent{
		Fill: torOSCyan, Hover: gui.Hex(0x91D3DA), Pressed: gui.Hex(0x5B9AA2), Ink: gui.RGBA(0, 0, 0, 255),
	}
	appAccentPurple = appAccent{
		Fill: torOSPurple, Hover: gui.Hex(0x9A52C2), Pressed: gui.Hex(0x6D348C), Ink: gui.White,
	}
)
