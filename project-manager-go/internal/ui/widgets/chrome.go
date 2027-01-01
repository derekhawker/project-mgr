package widgets

import "github.com/go-gui-org/go-gui/gui"

// AppAccent is one TorOS chromatic role used for destination identity
// (breadcrumb tab icons and navigation accents). Ink is chosen for contrast on
// Fill and follows the same accent across rest, hover, pressed, and focus
// states.
type AppAccent struct {
	Fill    gui.Color
	Hover   gui.Color
	Pressed gui.Color
	Ink     gui.Color
}

var (
	AppAccentBlue = AppAccent{
		Fill: TorOSBlue, Hover: gui.Hex(0x4A5B9E), Pressed: gui.Hex(0x42528A), Ink: gui.White,
	}
	AppAccentOchre = AppAccent{
		Fill: TorOSOchre, Hover: gui.Hex(0x9E6829), Pressed: gui.Hex(0x6F481B), Ink: gui.White,
	}
	AppAccentGreen = AppAccent{
		Fill: TorOSGreen, Hover: gui.Hex(0x7BC24E), Pressed: gui.Hex(0x4F8230), Ink: gui.RGBA(0, 0, 0, 255),
	}
	AppAccentLavender = AppAccent{
		Fill: TorOSLavender, Hover: gui.Hex(0x9388E8), Pressed: gui.Hex(0x766ACC), Ink: gui.RGBA(0, 0, 0, 255),
	}
	AppAccentCyan = AppAccent{
		Fill: TorOSCyan, Hover: gui.Hex(0x91D3DA), Pressed: gui.Hex(0x5B9AA2), Ink: gui.RGBA(0, 0, 0, 255),
	}
	AppAccentPurple = AppAccent{
		Fill: TorOSPurple, Hover: gui.Hex(0x9A52C2), Pressed: gui.Hex(0x6D348C), Ink: gui.White,
	}
)
