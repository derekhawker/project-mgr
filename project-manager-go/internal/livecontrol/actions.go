package livecontrol

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/livecontrol/protocol"
	"github.com/go-gui-org/go-gui/gui"
)

type pingResult struct {
	Version int `json:"version"`
}

type focusResult struct {
	Focused string `json:"focused"`
}

type emptyResult struct{}

type idParams struct {
	ID string `json:"id"`
}

type typeParams struct {
	ID   string `json:"id,omitempty"`
	Text string `json:"text"`
}

type keyParams struct {
	Key       string         `json:"key"`
	Modifiers modifiersParam `json:"modifiers,omitempty"`
	ID        string         `json:"id,omitempty"`
}

type tabParams struct {
	Backward bool `json:"backward"`
}

type scrollParams struct {
	ID string  `json:"id"`
	DX float64 `json:"dx"`
	DY float64 `json:"dy"`
}

func (s *Server) actionClick(raw json.RawMessage) (any, *protocol.APIError) {
	var params idParams
	if apiErr := decodeParams(raw, &params); apiErr != nil {
		return nil, apiErr
	}
	if params.ID == "" {
		return nil, invalidParams("id is required")
	}
	return s.callUI(func(window *gui.Window) (any, *protocol.APIError) {
		target, apiErr := resolveTarget(window, params.ID)
		if apiErr != nil {
			return nil, apiErr
		}
		ensureInputFocus(window)
		if err := window.TestClick(target); err != nil {
			return nil, mapActionError(err)
		}
		return focusResult{Focused: window.FocusID()}, nil
	})
}

func (s *Server) actionFocus(raw json.RawMessage) (any, *protocol.APIError) {
	var params idParams
	if apiErr := decodeParams(raw, &params); apiErr != nil {
		return nil, apiErr
	}
	if params.ID == "" {
		return nil, invalidParams("id is required")
	}
	return s.callUI(func(window *gui.Window) (any, *protocol.APIError) {
		target, apiErr := resolveTarget(window, params.ID)
		if apiErr != nil {
			return nil, apiErr
		}
		ensureInputFocus(window)
		if err := window.TestFocus(target); err != nil {
			return nil, mapActionError(err)
		}
		return focusResult{Focused: window.FocusID()}, nil
	})
}

func (s *Server) actionType(raw json.RawMessage) (any, *protocol.APIError) {
	var params typeParams
	if apiErr := decodeParams(raw, &params); apiErr != nil {
		return nil, apiErr
	}
	return s.callUI(func(window *gui.Window) (any, *protocol.APIError) {
		target := params.ID
		if target == "" {
			target = window.FocusID()
			if target == "" {
				return nil, &protocol.APIError{Code: "no_focus", Message: "no widget is focused; provide id"}
			}
		} else {
			resolved, apiErr := resolveTarget(window, target)
			if apiErr != nil {
				return nil, apiErr
			}
			target = resolved
		}
		ensureInputFocus(window)
		if err := window.TestType(target, params.Text); err != nil {
			return nil, mapActionError(err)
		}
		return focusResult{Focused: window.FocusID()}, nil
	})
}

func (s *Server) actionKey(raw json.RawMessage) (any, *protocol.APIError) {
	var params keyParams
	if apiErr := decodeParams(raw, &params); apiErr != nil {
		return nil, apiErr
	}
	key, err := parseKey(params.Key)
	if err != nil {
		return nil, invalidParams(err.Error())
	}
	mods, err := parseModifiers(params.Modifiers)
	if err != nil {
		return nil, invalidParams(err.Error())
	}
	return s.callUI(func(window *gui.Window) (any, *protocol.APIError) {
		if params.ID != "" {
			target, apiErr := resolveTarget(window, params.ID)
			if apiErr != nil {
				return nil, apiErr
			}
			ensureInputFocus(window)
			if err := window.TestKey(target, key, mods); err != nil {
				return nil, mapActionError(err)
			}
			return focusResult{Focused: window.FocusID()}, nil
		}
		ensureInputFocus(window)
		if focused := window.FocusID(); focused != "" {
			if err := window.TestKey(focused, key, mods); err != nil {
				return nil, mapActionError(err)
			}
			return focusResult{Focused: window.FocusID()}, nil
		}
		down := gui.Event{Type: gui.EventKeyDown, KeyCode: key, Modifiers: mods}
		window.EventFn(&down)
		window.TestSettle()
		up := gui.Event{Type: gui.EventKeyUp, KeyCode: key, Modifiers: mods}
		window.EventFn(&up)
		window.TestSettle()
		return focusResult{Focused: window.FocusID()}, nil
	})
}

func (s *Server) actionTab(raw json.RawMessage) (any, *protocol.APIError) {
	var params tabParams
	if apiErr := decodeParams(raw, &params); apiErr != nil {
		return nil, apiErr
	}
	direction := gui.TabForward
	if params.Backward {
		direction = gui.TabBackward
	}
	return s.callUI(func(window *gui.Window) (any, *protocol.APIError) {
		ensureInputFocus(window)
		focused, err := window.TestTab(direction)
		if err != nil {
			return nil, mapActionError(err)
		}
		return focusResult{Focused: focused}, nil
	})
}

func (s *Server) actionScroll(raw json.RawMessage) (any, *protocol.APIError) {
	var params scrollParams
	if apiErr := decodeParams(raw, &params); apiErr != nil {
		return nil, apiErr
	}
	if params.ID == "" {
		return nil, invalidParams("id is required")
	}
	dx, dy := float32(params.DX), float32(params.DY)
	if math.IsNaN(float64(dx)) || math.IsInf(float64(dx), 0) || math.IsNaN(float64(dy)) || math.IsInf(float64(dy), 0) {
		return nil, invalidParams("dx and dy must be finite numbers")
	}
	return s.callUI(func(window *gui.Window) (any, *protocol.APIError) {
		target, apiErr := resolveTarget(window, params.ID)
		if apiErr != nil {
			return nil, apiErr
		}
		ensureInputFocus(window)
		if err := window.TestScroll(target, dx, dy); err != nil {
			return nil, mapActionError(err)
		}
		return emptyResult{}, nil
	})
}

// ensureInputFocus exercises the documented controller focus exception:
// dispatch a normal focused event through the input path before interaction
// so actions are processed even when the compositor focused another window.
func ensureInputFocus(window *gui.Window) {
	event := gui.Event{Type: gui.EventFocused}
	window.EventFn(&event)
}

func resolveTarget(window *gui.Window, raw string) (string, *protocol.APIError) {
	for _, id := range window.EffectiveIDs() {
		if id == raw {
			return raw, nil
		}
	}
	matches := window.ResolveID(raw)
	seen := make(map[string]struct{}, len(matches))
	unique := make([]string, 0, len(matches))
	for _, id := range matches {
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	switch len(unique) {
	case 0:
		return "", &protocol.APIError{
			Code:    "no_such_id",
			Message: boundedText(fmt.Sprintf("no widget with id %q", raw)),
		}
	case 1:
		return unique[0], nil
	default:
		sort.Strings(unique)
		return "", &protocol.APIError{
			Code:       "ambiguous_id",
			Message:    boundedText(fmt.Sprintf("id %q matches multiple widgets", raw)),
			Candidates: unique,
		}
	}
}

func trimLeaf(id string) string {
	if index := strings.LastIndex(id, gui.IDSep); index >= 0 {
		return id[index+len(gui.IDSep):]
	}
	return id
}
