package ui

import (
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func sidebarCollapseIconResource(node *gui.Layout) string {
	if node == nil {
		return ""
	}
	if node.Shape != nil && strings.Contains(node.Shape.Resource, "<svg") {
		return node.Shape.Resource
	}
	for i := range node.Children {
		if resource := sidebarCollapseIconResource(&node.Children[i]); resource != "" {
			return resource
		}
	}
	return ""
}

func sidebarCollapseAssertChevron(t *testing.T, node *gui.Layout, direction, label string) {
	t.Helper()
	resource := sidebarCollapseIconResource(node)
	if resource == "" {
		t.Fatalf("%s collapse control should render a chevron icon", label)
	}
	path := "M6 4l4 4-4 4" // chevronRight
	if direction == "left" {
		path = "M10 4l-4 4 4 4"
	}
	if !strings.Contains(resource, path) {
		t.Fatalf("%s collapse control chevron = %q, want %s path %q", label, resource, direction, path)
	}
}

func TestNavigationTitleStripIsFlatClickableDisclosure(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)

	railIDs := w.ResolveID("app-navigation-rail")
	toggleIDs := w.ResolveID("navigation-toggle")
	if len(railIDs) == 0 || len(toggleIDs) == 0 {
		t.Fatalf("navigation rail/toggle missing: %v", w.EffectiveIDs())
	}
	rail := modalTestLayout(t, layout, railIDs[0])
	toggle := modalTestLayout(t, layout, toggleIDs[0])
	topIDs := w.ResolveID("navigation-rail-top")
	if len(topIDs) == 0 {
		t.Fatalf("navigation title strip row missing: %v", w.EffectiveIDs())
	}
	topRow := modalTestLayout(t, layout, topIDs[0])
	if toggle.Shape.SizeBorder != 0 || toggle.Shape.ColorBorder.A != 0 {
		t.Fatalf("navigation title toggle should be flat with no perimeter border: %.1f/%+v",
			toggle.Shape.SizeBorder, toggle.Shape.ColorBorder)
	}
	if toggle.Shape.Width < topRow.Shape.Width-1 || toggle.Shape.X > rail.Shape.X+8 ||
		toggle.Shape.X+toggle.Shape.Width > rail.Shape.X+rail.Shape.Width+1 {
		t.Fatalf("navigation title toggle x=%.1f width=%.1f, want the full heading strip inside rail x=%.1f width=%.1f",
			toggle.Shape.X, toggle.Shape.Width, rail.Shape.X, rail.Shape.Width)
	}
	hasShadow := false
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gui.RenderShadow && cmd.Color.Eq(appButtonShadow.Color) &&
			cmd.X == toggle.Shape.X && cmd.Y == toggle.Shape.Y &&
			cmd.W == toggle.Shape.Width && cmd.H == toggle.Shape.Height {
			hasShadow = true
		}
	}
	if hasShadow {
		t.Fatal("navigation title toggle should not paint a raised outset shadow")
	}
	if layoutByExactText(toggle, "PM") == nil || layoutByExactText(toggle, "Project Manager") != nil {
		t.Fatal("collapsed navigation title strip should show PM only")
	}
	sidebarCollapseAssertChevron(t, toggle, "right", "collapsed navigation heading")

	// Clicking the trailing end of the heading strip, away from the chevron,
	// still expands the rail: the whole title strip is the disclosure control.
	x := toggle.Shape.X + toggle.Shape.Width - 4
	y := toggle.Shape.Y + toggle.Shape.Height/2
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: x, MouseY: y})
	w.EventFn(&gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
	w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
	w.TestRender(nil)
	if !state.navigationExpanded {
		t.Fatal("clicking the navigation heading strip did not expand the rail")
	}

	layout = w.TestRender(nil)
	toggle = modalTestLayout(t, layout, toggleIDs[0])
	if layoutByExactText(toggle, "Project Manager") == nil || layoutByExactText(toggle, "PM") != nil {
		t.Fatal("expanded navigation title strip should show Project Manager")
	}
	sidebarCollapseAssertChevron(t, toggle, "left", "expanded navigation heading")
}
