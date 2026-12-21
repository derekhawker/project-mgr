package main

import "github.com/go-gui-org/go-gui/gui"

// appAccent is one C64 chromatic role used for destination identity. Ink is
// chosen for contrast on Fill and follows the same accent across rest, hover,
// pressed, and focus states.
type appAccent struct {
	Fill    gui.Color
	Hover   gui.Color
	Pressed gui.Color
	Ink     gui.Color
}

var (
	appAccentBlue = appAccent{
		Fill: c64GrayBridgeBlue, Hover: gui.Hex(0x4E40BF), Pressed: gui.Hex(0x2D247A), Ink: gui.White,
	}
	appAccentOchre = appAccent{
		Fill: c64GrayBridgeOchre, Hover: gui.Hex(0x9E6829), Pressed: gui.Hex(0x6F481B), Ink: gui.White,
	}
	appAccentGreen = appAccent{
		Fill: c64GrayBridgeGreen, Hover: gui.Hex(0x7BC24E), Pressed: gui.Hex(0x4F8230), Ink: gui.RGBA(0, 0, 0, 255),
	}
	appAccentLavender = appAccent{
		Fill: c64GrayBridgeLavender, Hover: gui.Hex(0x9388E8), Pressed: gui.Hex(0x766ACC), Ink: gui.RGBA(0, 0, 0, 255),
	}
	appAccentCyan = appAccent{
		Fill: c64GrayBridgeCyan, Hover: gui.Hex(0x91D3DA), Pressed: gui.Hex(0x5B9AA2), Ink: gui.RGBA(0, 0, 0, 255),
	}
	appAccentPurple = appAccent{
		Fill: c64GrayBridgePurple, Hover: gui.Hex(0x9A52C2), Pressed: gui.Hex(0x6D348C), Ink: gui.White,
	}
)
