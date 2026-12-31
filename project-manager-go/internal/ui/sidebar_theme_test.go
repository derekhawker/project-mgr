package ui

import (
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func sidebarTestNode(t *testing.T, w *gui.Window, layout *gui.Layout, id string) *gui.Layout {
	t.Helper()
	ids := w.ResolveID(id)
	if len(ids) == 0 {
		t.Fatalf("%s missing: %v", id, w.EffectiveIDs())
	}
	node, ok := layout.FindByID(ids[0])
	if !ok || node == nil || node.Shape == nil {
		t.Fatalf("%s layout missing", id)
	}
	return node
}

func sidebarTestTextColor(t *testing.T, layout *gui.Layout, text string) gui.Color {
	t.Helper()
	node := layoutByExactText(layout, text)
	if node == nil || node.Shape == nil || node.Shape.TC == nil || node.Shape.TC.TextStyle == nil {
		t.Fatalf("text %q with style missing", text)
	}
	return node.Shape.TC.TextStyle.Color
}

func TestSidebarInputsStayWhiteWithDarkInk(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		Width: 360, Height: 240,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return gui.Themed(appSidebarTheme, func(*gui.Window) gui.View {
					return gui.Column(gui.ContainerCfg{
						Sizing: gui.FillFill, Padding: gui.NewPadding(8, 8, 8, 8), Spacing: gui.SpacingPx(8),
						Content: []gui.View{
							appInput(gui.InputCfg{
								ID: "sidebar-input", Label: "Search Workspaces", Placeholder: "Type to search…",
								Text: "hello", Sizing: gui.FillFit,
							}),
							appInput(gui.InputCfg{
								ID: "sidebar-empty", Label: "Filter", Placeholder: "Placeholder text",
								Sizing: gui.FillFit,
							}),
						},
					})
				})
			})
		},
	})
	layout := w.TestRender(nil)
	for _, id := range []string{"sidebar-input", "sidebar-empty"} {
		input := sidebarTestNode(t, w, layout, id)
		if !input.Shape.Color.Eq(gui.White) {
			t.Fatalf("%s fill = %+v, want white input fill", id, input.Shape.Color)
		}
	}
	if ratio := themeContrastRatio(sidebarTestTextColor(t, layout, "hello"), gui.White); ratio < 4.5 {
		t.Errorf("sidebar input text contrast = %.2f, want >= 4.5", ratio)
	}
	if ratio := themeContrastRatio(sidebarTestTextColor(t, layout, "Placeholder text"), gui.White); ratio < 3.0 {
		t.Errorf("sidebar input placeholder contrast = %.2f, want >= 3.0", ratio)
	}
	if ratio := themeContrastRatio(sidebarTestTextColor(t, layout, "Search Workspaces"), torOSSidebar); ratio < 4.5 {
		t.Errorf("sidebar input label contrast = %.2f, want >= 4.5", ratio)
	}
}
