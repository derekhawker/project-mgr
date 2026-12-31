package ui

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestHardwareControlsShowPointerFeedback(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: &appState{}, Width: 360, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFill, Padding: gui.NewPadding(12, 12, 12, 12),
					Spacing: gui.SpacingPx(8),
					Content: []gui.View{
						appSwitch(gui.SwitchCfg{ID: "feedback-switch", Label: "Switch", OnClick: func(gui.EventCtx) {}}),
						appCheckbox(gui.CheckboxCfg{ID: "feedback-checkbox", Label: "Checkbox", OnClick: func(gui.EventCtx) {}}),
						appRadio(gui.RadioCfg{ID: "feedback-radio", Label: "Radio", OnClick: func(gui.EventCtx) {}}),
					},
				})
			})
		},
	})
	wellShape := func(id string) *gui.Shape {
		t.Helper()
		layout := w.TestRender(nil)
		root := sidebarTestNode(t, w, layout, id)
		if len(root.Children) == 0 || root.Children[0].Shape == nil ||
			len(root.Children[0].Children) == 0 || root.Children[0].Children[0].Shape == nil {
			t.Fatalf("%s control well missing", id)
		}
		return root.Children[0].Children[0].Shape
	}
	for _, id := range []string{"feedback-switch", "feedback-checkbox", "feedback-radio"} {
		rest := wellShape(id).Color
		well := wellShape(id)
		x := well.X + well.Width/2
		y := well.Y + well.Height/2

		w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: x, MouseY: y})
		hover := wellShape(id).Color
		if hover.Eq(rest) {
			t.Fatalf("%s did not show hover feedback over %+v", id, rest)
		}

		w.EventFn(&gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
		pressed := wellShape(id).Color
		if pressed.Eq(hover) || pressed.Eq(rest) {
			t.Fatalf("%s did not show pressed feedback over hover %+v", id, hover)
		}

		w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
		if got := wellShape(id).Color; !got.Eq(hover) {
			t.Fatalf("%s release fill = %+v, want hover %+v", id, got, hover)
		}
	}
}
