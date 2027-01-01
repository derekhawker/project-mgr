package livecontrol

import (
	"encoding/json"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/livecontrol/protocol"
	"github.com/go-gui-org/go-gui/gui"
)

// maxWalkDepth mirrors go-gui's maxEventDepth cap on layout/ID walks.
const maxWalkDepth = 256

func (s *Server) actionSnapshot(raw json.RawMessage) (any, *protocol.APIError) {
	var params struct{}
	if apiErr := decodeParams(raw, &params); apiErr != nil {
		return nil, apiErr
	}
	return s.callUI(func(window *gui.Window) (any, *protocol.APIError) {
		return snapshotWindow(window), nil
	})
}

func snapshotWindow(window *gui.Window) protocol.SnapshotResult {
	root := window.TestRender(nil)
	width, height := window.WindowSize()
	result := protocol.SnapshotResult{
		Width:      width,
		Height:     height,
		Visible:    window.IsVisible(),
		Occluded:   window.IsOccluded(),
		Maximized:  window.IsMaximized(),
		Fullscreen: window.IsFullscreen(),
		Focused:    window.FocusID(),
		Nodes:      []protocol.Node{},
	}
	if x, y, ok := window.Position(); ok {
		result.Position = &protocol.Position{X: x, Y: y}
	}
	var walk func(*gui.Layout, int)
	walk = func(layout *gui.Layout, depth int) {
		if layout == nil || depth > maxWalkDepth {
			return
		}
		if shape := layout.Shape; shape != nil {
			effectiveID := shape.EffectiveID()
			role := roleName(shape.A11YRole)
			text := ""
			if shape.TC != nil {
				text = shape.TC.Text
			}
			if effectiveID != "" || text != "" || role != "none" {
				node := protocol.Node{
					ID:        effectiveID,
					Role:      role,
					Text:      text,
					X:         shape.X,
					Y:         shape.Y,
					Width:     shape.Width,
					Height:    shape.Height,
					Disabled:  shape.Disabled,
					Focusable: shape.Focusable,
					Focused:   effectiveID != "" && window.IsFocus(effectiveID),
					Selected:  shape.A11YState.Has(gui.AccessStateSelected),
					Checked:   shape.A11YState.Has(gui.AccessStateChecked),
					Expanded:  shape.A11YState.Has(gui.AccessStateExpanded),
				}
				if effectiveID != "" {
					leaf := trimLeaf(effectiveID)
					if leaf != effectiveID {
						node.Leaf = leaf
					}
				}
				result.Nodes = append(result.Nodes, node)
			}
		}
		for i := range layout.Children {
			walk(&layout.Children[i], depth+1)
		}
	}
	walk(root, 0)
	return result
}

func roleName(role gui.AccessRole) string {
	switch role {
	case gui.AccessRoleNone:
		return "none"
	case gui.AccessRoleButton:
		return "button"
	case gui.AccessRoleCheckbox:
		return "checkbox"
	case gui.AccessRoleColorWell:
		return "color_well"
	case gui.AccessRoleCombobox:
		return "combobox"
	case gui.AccessRoleDateField:
		return "date_field"
	case gui.AccessRoleDialog:
		return "dialog"
	case gui.AccessRoleDisclosure:
		return "disclosure"
	case gui.AccessRoleGrid:
		return "grid"
	case gui.AccessRoleGridCell:
		return "grid_cell"
	case gui.AccessRoleGroup:
		return "group"
	case gui.AccessRoleHeading:
		return "heading"
	case gui.AccessRoleImage:
		return "image"
	case gui.AccessRoleLink:
		return "link"
	case gui.AccessRoleList:
		return "list"
	case gui.AccessRoleListItem:
		return "list_item"
	case gui.AccessRoleMenu:
		return "menu"
	case gui.AccessRoleMenuBar:
		return "menu_bar"
	case gui.AccessRoleMenuItem:
		return "menu_item"
	case gui.AccessRoleProgressBar:
		return "progress_bar"
	case gui.AccessRoleRadioButton:
		return "radio_button"
	case gui.AccessRoleRadioGroup:
		return "radio_group"
	case gui.AccessRoleScrollArea:
		return "scroll_area"
	case gui.AccessRoleScrollBar:
		return "scroll_bar"
	case gui.AccessRoleSlider:
		return "slider"
	case gui.AccessRoleSplitter:
		return "splitter"
	case gui.AccessRoleStaticText:
		return "static_text"
	case gui.AccessRoleSwitchToggle:
		return "switch_toggle"
	case gui.AccessRoleTab:
		return "tab"
	case gui.AccessRoleTabItem:
		return "tab_item"
	case gui.AccessRoleTextField:
		return "text_field"
	case gui.AccessRoleTextArea:
		return "text_area"
	case gui.AccessRoleToolbar:
		return "toolbar"
	case gui.AccessRoleTree:
		return "tree"
	case gui.AccessRoleTreeItem:
		return "tree_item"
	case gui.AccessRoleToggleButton:
		return "toggle_button"
	default:
		return "unknown"
	}
}
