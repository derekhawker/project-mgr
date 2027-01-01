package ui

import (
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func portsTestHasText(layout *gui.Layout, text string) bool {
	if layout == nil {
		return false
	}
	if layout.Shape != nil && layout.Shape.TC != nil {
		if layout.Shape.TC.Text == text || strings.Contains(layout.Shape.TC.Text, text) {
			return true
		}
	}
	for i := range layout.Children {
		if portsTestHasText(&layout.Children[i], text) {
			return true
		}
	}
	return false
}

func portsTestLayoutText(w *gui.Window, layout *gui.Layout, effectiveID string) string {
	found, ok := layout.FindByID(effectiveID)
	if !ok || found == nil {
		return ""
	}
	var collect func(*gui.Layout) string
	collect = func(node *gui.Layout) string {
		if node == nil {
			return ""
		}
		if node.Shape != nil && node.Shape.TC != nil && node.Shape.TC.Text != "" {
			return node.Shape.TC.Text
		}
		for i := range node.Children {
			if got := collect(&node.Children[i]); got != "" {
				return got
			}
		}
		return ""
	}
	return collect(found)
}

func portsTestWindow(t *testing.T, state *appState) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 700,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return pageLayout(destinationSettings, "Ports", []string{"Settings"}, portsPageContent(win, gui.State[appState](win)))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	return w
}

func portsTestResolve(t *testing.T, w *gui.Window, leaf string) string {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) == 0 {
		t.Fatalf("could not resolve %q; effective IDs: %v", leaf, w.EffectiveIDs())
	}
	return ids[0]
}
