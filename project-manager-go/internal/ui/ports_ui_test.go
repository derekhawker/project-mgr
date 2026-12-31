package ui

import (
	"strings"
	"testing"

	portops "github.com/derekhawker/project-mgr/project-manager-go/internal/ports"
	"github.com/go-gui-org/go-gui/gui"
)

func portsTestAbs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func portsTestLayoutByLeaf(t *testing.T, w *gui.Window, layout *gui.Layout, leaf string) *gui.Layout {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) == 0 {
		t.Fatalf("could not resolve %q; effective IDs: %v", leaf, w.EffectiveIDs())
	}
	found, ok := layout.FindByID(ids[0])
	if !ok || found == nil {
		t.Fatalf("layout missing for %q (%s)", leaf, ids[0])
	}
	return found
}

func TestPortsToolbarAndEditorPlaceActionsConsistently(t *testing.T) {
	state := &appState{}
	state.ports = portsState{
		selection: "3000-3010,4200", savedSelection: "3000-3010,4200",
		editorInit: true, insertAt: -1, editing: -1, expanded: map[string]bool{},
		updated: "12:30",
	}
	w := portsTestWindow(t, state)
	layout := w.TestRender(nil)

	refresh := portsTestLayoutByLeaf(t, w, layout, "ports-refresh")
	allPorts := portsTestLayoutByLeaf(t, w, layout, "ports-all-listening")
	reset := portsTestLayoutByLeaf(t, w, layout, "ports-reset-defaults")
	updated := portsTestLayoutByLeaf(t, w, layout, "ports-updated")
	if refresh.Shape == nil || allPorts.Shape == nil || reset.Shape == nil || updated.Shape == nil {
		t.Fatal("ports toolbar layout missing controls")
	}
	if !(refresh.Shape.X < allPorts.Shape.X && allPorts.Shape.X < reset.Shape.X) {
		t.Fatalf("toolbar order should be refresh, filter, reset: refresh=%.1f all=%.1f reset=%.1f",
			refresh.Shape.X, allPorts.Shape.X, reset.Shape.X)
	}
	if !portsTestHasText(refresh, "Refresh") || !layoutHasResourceContaining(refresh, "M13 5.5A5.5") {
		t.Fatal("refresh should be a labeled icon button")
	}
	if !portsTestHasText(allPorts, "All listening ports") {
		t.Fatal("all listening ports checkbox should own its label")
	}
	content := portsTestLayoutByLeaf(t, w, layout, "ports-page-content")
	contentRight := content.Shape.X + content.Shape.Width
	resetHelp := portsTestLayoutByLeaf(t, w, layout, "ports-reset-help")
	if resetRight := resetHelp.Shape.X + resetHelp.Shape.Width; portsTestAbs32(contentRight-resetRight) > 28 {
		t.Fatalf("reset group should sit at the trailing edge: contentRight=%.1f resetRight=%.1f", contentRight, resetRight)
	}
	if updated.Shape.Y <= refresh.Shape.Y || portsTestAbs32(updated.Shape.X-refresh.Shape.X) > 4 {
		t.Fatalf("updated status should sit directly below Refresh: refresh=(%.1f,%.1f) updated=(%.1f,%.1f)",
			refresh.Shape.X, refresh.Shape.Y, updated.Shape.X, updated.Shape.Y)
	}

	// Editor heading and mode toggle share one header row instead of leaving
	// the toggle as a stray action below the field.
	header := portsTestLayoutByLeaf(t, w, layout, "ports-editor-header")
	toggle := portsTestLayoutByLeaf(t, w, layout, "ports-mode-toggle")
	editor := portsTestLayoutByLeaf(t, w, layout, "ports-editor")
	if toggle.Shape == nil || header.Shape == nil || editor.Shape == nil {
		t.Fatal("editor header layout missing")
	}
	headerRight := header.Shape.X + header.Shape.Width
	if toggleRight := toggle.Shape.X + toggle.Shape.Width; portsTestAbs32(headerRight-toggleRight) > 4 {
		t.Fatalf("mode toggle should align to the editor header trailing edge: headerRight=%.1f toggleRight=%.1f", headerRight, toggleRight)
	}
	if toggle.Shape.Y >= portsTestLayoutByLeaf(t, w, layout, "ports-editor").Shape.Y+editor.Shape.Height-1 {
		t.Fatal("mode toggle unexpectedly below the editor body")
	}
	selection := portsTestLayoutByLeaf(t, w, layout, "ports-selection")
	if selection.Shape.Padding.Top != 0 {
		t.Fatalf("ports selection section should not add wasteful top padding: %+v", selection.Shape.Padding)
	}
}

func TestPortRowPlacesStopActionTrailingAndExpandsFromChevronSummary(t *testing.T) {
	row := portops.PortListener{
		PID: 1234, Identity: "start:1234", Name: "node",
		Ports: []int{3000, 3001}, Command: "node server.js",
		Addresses: []string{"127.0.0.1:3000"}, Owner: "user",
		Cwd: "/app", StartTime: "today",
	}
	key := portRowKey(row)
	state := &appState{}
	state.ports = portsState{
		rows: []portops.PortListener{row}, selection: "3000", savedSelection: "3000",
		editorInit: true, insertAt: -1, editing: -1, expanded: map[string]bool{},
	}
	w := portsTestWindow(t, state)
	layout := w.TestRender(nil)

	rowLayout := portsTestLayoutByLeaf(t, w, layout, stableWidgetID("port-row", key))
	stop := portsTestLayoutByLeaf(t, w, layout, stableWidgetID("port-stop", key))
	toggle := portsTestLayoutByLeaf(t, w, layout, stableWidgetID("port-details-toggle", key))
	if rowLayout.Shape == nil || stop.Shape == nil || toggle.Shape == nil {
		t.Fatal("port row layout missing controls")
	}
	if stop.Shape.X <= toggle.Shape.X {
		t.Fatalf("stop action should follow the summary toggle: toggle.x=%.1f stop.x=%.1f", toggle.Shape.X, stop.Shape.X)
	}
	rowRight := rowLayout.Shape.X + rowLayout.Shape.Width
	if stopRight := stop.Shape.X + stop.Shape.Width; rowRight-stopRight > 16 {
		t.Fatalf("stop action should align to the row trailing edge: rowRight=%.1f stopRight=%.1f", rowRight, stopRight)
	}
	if !stop.Shape.Color.Eq(torOSDangerFace) || !stop.Shape.ColorBorder.Eq(torOSDangerEdge) {
		t.Fatalf("stop button should use the red danger face and border: fill=%+v border=%+v", stop.Shape.Color, stop.Shape.ColorBorder)
	}
	if !layoutHasResourceContaining(stop, "M4 4l8 8") {
		t.Fatal("stop button missing close icon")
	}
	if !layoutHasResourceContaining(toggle, "M6 4l4 4-4 4") {
		t.Fatal("collapsed details toggle missing chevron affordance")
	}
	if !portsTestHasText(toggle, "3000, 3001") || !portsTestHasText(toggle, "node server.js") ||
		!portsTestHasText(toggle, "node · PID 1234") {
		t.Fatal("collapsed row missing ports, command, or process identity")
	}

	if err := w.TestClick(portsTestResolve(t, w, stableWidgetID("port-details-toggle", key))); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	if !state.ports.expanded[key] {
		t.Fatal("details toggle did not expand the row")
	}
	if !layoutHasResourceContaining(portsTestLayoutByLeaf(t, w, layout, stableWidgetID("port-details-toggle", key)), "M4 6l4 4 4-4") {
		t.Fatal("expanded details toggle should switch chevron direction")
	}
	details := portsTestLayoutByLeaf(t, w, layout, stableWidgetID("port-details", key))
	if details.Shape == nil || details.Shape.Padding.Left <= 0 {
		t.Fatal("expanded details panel missing or lacks summary alignment inset")
	}
	if !portsTestHasText(details, "Working directory") || !portsTestHasText(details, "/app") {
		t.Fatal("expanded details missing working directory")
	}
	if portsTestHasText(layout, "node · PID 1234") {
		t.Fatal("expanded row should replace the summary identity line with labeled details")
	}
	stop = portsTestLayoutByLeaf(t, w, layout, stableWidgetID("port-stop", key))
	rowLayout = portsTestLayoutByLeaf(t, w, layout, stableWidgetID("port-row", key))
	if stopRight := stop.Shape.X + stop.Shape.Width; rowLayout.Shape.X+rowLayout.Shape.Width-stopRight > 16 {
		t.Fatal("expanded row moved the trailing stop action")
	}
}

func TestPortsResetTooltipFormatsDefaultListForWrapping(t *testing.T) {
	help := "Default ports: " + formatPortSelectionForDisplay(defaultPortsSelection) + "."
	if !strings.Contains(help, "3000 — 3010, 4200, 4321, 5000 — 5010") {
		t.Fatalf("default ports help should separate values for wrapping: %q", help)
	}
	if strings.Contains(help, ",4200") || strings.Contains(help, "3000-3010") {
		t.Fatalf("default ports help kept an unbroken token run: %q", help)
	}
	if strings.Count(help, " — ") != 5 {
		t.Fatalf("default ports help should display each range with a spaced em dash: %q", help)
	}
}
