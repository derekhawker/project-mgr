package livecontrol

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

type modifiersParam []string

func (m *modifiersParam) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) == 0 || string(data) == "null" {
		*m = nil
		return nil
	}
	switch data[0] {
	case '[':
		var list []string
		if err := json.Unmarshal(data, &list); err != nil {
			return err
		}
		*m = list
		return nil
	case '"':
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		if strings.TrimSpace(value) == "" {
			*m = nil
			return nil
		}
		for _, part := range strings.Split(value, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				*m = append(*m, part)
			}
		}
		return nil
	default:
		return errors.New("modifiers must be a string or array of strings")
	}
}

func parseModifiers(list []string) (gui.Modifier, error) {
	var mods gui.Modifier
	for _, raw := range list {
		name := strings.ToLower(strings.TrimSpace(raw))
		if name == "" {
			continue
		}
		switch name {
		case "shift":
			mods |= gui.ModShift
		case "ctrl", "control":
			mods |= gui.ModCtrl
		case "alt":
			mods |= gui.ModAlt
		case "super", "meta":
			mods |= gui.ModSuper
		default:
			return 0, fmt.Errorf("unknown modifier %q", boundedText(raw))
		}
	}
	return mods, nil
}

func parseKey(name string) (gui.KeyCode, error) {
	trimmed := strings.TrimSpace(name)
	lower := strings.ToLower(trimmed)
	if lower == "" {
		if name == " " {
			return gui.KeySpace, nil
		}
		return gui.KeyInvalid, errors.New("key is required")
	}
	switch lower {
	case "enter", "return":
		return gui.KeyEnter, nil
	case "escape", "esc":
		return gui.KeyEscape, nil
	case "tab":
		return gui.KeyTab, nil
	case "backspace":
		return gui.KeyBackspace, nil
	case "delete", "del":
		return gui.KeyDelete, nil
	case "insert", "ins":
		return gui.KeyInsert, nil
	case "home":
		return gui.KeyHome, nil
	case "end":
		return gui.KeyEnd, nil
	case "pageup", "page-up", "pgup":
		return gui.KeyPageUp, nil
	case "pagedown", "page-down", "pgdn":
		return gui.KeyPageDown, nil
	case "up", "arrowup", "arrow-up":
		return gui.KeyUp, nil
	case "down", "arrowdown", "arrow-down":
		return gui.KeyDown, nil
	case "left", "arrowleft", "arrow-left":
		return gui.KeyLeft, nil
	case "right", "arrowright", "arrow-right":
		return gui.KeyRight, nil
	case "space", "spacebar":
		return gui.KeySpace, nil
	case "f1":
		return gui.KeyF1, nil
	case "f2":
		return gui.KeyF2, nil
	case "f3":
		return gui.KeyF3, nil
	case "f4":
		return gui.KeyF4, nil
	case "f5":
		return gui.KeyF5, nil
	case "f6":
		return gui.KeyF6, nil
	case "f7":
		return gui.KeyF7, nil
	case "f8":
		return gui.KeyF8, nil
	case "f9":
		return gui.KeyF9, nil
	case "f10":
		return gui.KeyF10, nil
	case "f11":
		return gui.KeyF11, nil
	case "f12":
		return gui.KeyF12, nil
	}
	runes := []rune(name)
	if len(runes) == 1 {
		r := runes[0]
		if r > 127 {
			return gui.KeyInvalid, fmt.Errorf("unsupported key character %q", boundedText(name))
		}
		if r >= 'a' && r <= 'z' {
			r -= 'a' - 'A'
		}
		return gui.KeyCode(r), nil
	}
	return gui.KeyInvalid, fmt.Errorf("unknown key name %q", boundedText(name))
}
