package ui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func repoToolsTestNode(t *testing.T, w *gui.Window, layout *gui.Layout, id string) *gui.Layout {
	t.Helper()
	ids := w.ResolveID(id)
	if len(ids) == 0 {
		t.Fatalf("tools menu item %s missing", id)
	}
	node, ok := layout.FindByID(ids[0])
	if !ok || node == nil || node.Shape == nil {
		t.Fatalf("tools menu item %s layout missing", id)
	}
	return node
}

func repoToolsTestSourceMarkers(layout *gui.Layout) []gui.Color {
	var colors []gui.Color
	var walk func(*gui.Layout)
	walk = func(node *gui.Layout) {
		if node == nil {
			return
		}
		if node.Shape != nil && node.Shape.Width == 3 && node.Shape.Height == 12 && node.Shape.Color.A != 0 {
			colors = append(colors, node.Shape.Color)
		}
		for index := range node.Children {
			walk(&node.Children[index])
		}
	}
	walk(layout)
	return colors
}

func repoToolsTestOpen(t *testing.T, view func(*gui.Window) gui.View, trigger string) (*gui.Window, *gui.Layout) {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		Width: 600, Height: 600,
		OnInit: func(w *gui.Window) { w.SetView(view) },
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	triggerIDs := w.ResolveID(trigger)
	if len(triggerIDs) == 0 {
		t.Fatalf("tools trigger %s missing", trigger)
	}
	if err := w.TestClick(triggerIDs[0]); err != nil {
		t.Fatal(err)
	}
	return w, w.TestRender(nil)
}

func repoToolsTestSurfaceColor(node *gui.Layout) gui.Color {
	for current := node; current != nil; current = current.Parent {
		if current.Shape == nil || current.Shape.Color.A == 0 {
			continue
		}
		if node.Shape != nil && current != node && current.Shape.Width > node.Shape.Width {
			return current.Shape.Color
		}
	}
	return gui.Color{}
}

func repoToolsTestAssertGrouped(t *testing.T, w *gui.Window, layout *gui.Layout, packageHeadingID, packageRowID, makeHeadingID, makeRowID string) {
	t.Helper()
	packageHeading := repoToolsTestNode(t, w, layout, packageHeadingID)
	makeHeading := repoToolsTestNode(t, w, layout, makeHeadingID)
	for _, heading := range []*gui.Layout{packageHeading, makeHeading} {
		if heading.Shape.A11YRole != gui.AccessRoleHeading {
			t.Fatalf("group heading role = %v, want heading", heading.Shape.A11YRole)
		}
		surface := repoToolsTestSurfaceColor(heading)
		if surface.A == 0 {
			t.Fatal("group heading popover surface color missing")
		}
		if heading.Shape.Color.Eq(surface) {
			t.Fatalf("group heading band = %+v must contrast with popover surface %+v", heading.Shape.Color, surface)
		}
		if !heading.Shape.Color.Eq(c64GrayBridgePanel) {
			t.Fatalf("group heading fill = %+v, want distinct panel-grey band %+v", heading.Shape.Color, c64GrayBridgePanel)
		}
		if markers := repoToolsTestSourceMarkers(heading); len(markers) != 0 {
			t.Fatalf("non-clickable group heading should not carry clickable-style markers: %v", markers)
		}
	}
	for _, tc := range []struct {
		id    string
		color gui.Color
	}{
		{packageRowID, c64GrayBridgeBlue},
		{makeRowID, c64GrayBridgeOchre},
	} {
		row := repoToolsTestNode(t, w, layout, tc.id)
		rowMarkers := repoToolsTestSourceMarkers(row)
		if len(rowMarkers) != 1 || !rowMarkers[0].Eq(tc.color) {
			t.Fatalf("%s row markers = %v, want source marker %+v", tc.id, rowMarkers, tc.color)
		}
		if row.Shape.A11YRole != gui.AccessRoleButton {
			t.Fatalf("%s row role = %v, want button", tc.id, row.Shape.A11YRole)
		}
		if row.Shape.Padding.Left != secondSidebarPadding || row.Shape.Padding.Right != secondSidebarPadding {
			t.Fatalf("%s row padding = %+v, want compact menu row padding", tc.id, row.Shape.Padding)
		}
	}
}

func TestRepoToolsPopoverIndentsAndColorCodesScriptGroups(t *testing.T) {
	entries := []repoToolsMenuEntry{
		{ID: "open-in-heading", Text: "Open in…", Kind: repoToolsSectionHeading},
		{ID: "tools-shell", Text: "Open in terminal"},
		{ID: "package-heading", Text: "package.json scripts", Kind: repoToolsGroupHeading},
		{ID: "npm-build", Text: "build", Source: repoToolsSourcePackageJSON},
		{ID: "make-heading", Text: "Makefile targets", Kind: repoToolsGroupHeading},
		{ID: "make-lint", Text: "lint", Source: repoToolsSourceMakefile},
	}
	w, layout := repoToolsTestOpen(t, func(*gui.Window) gui.View {
		return repoToolsPopover(entries, false)
	}, "repo-tools-menu-button")
	repoToolsTestAssertGrouped(t, w, layout, "package-heading", "npm-build", "make-heading", "make-lint")

	// Script labels indent past their non-clickable group headings and ordinary
	// menu actions, making the heading/child relationship clear.
	openHeadingText := layoutByExactText(layout, "Open in…")
	actionText := layoutByExactText(layout, "Open in terminal")
	packageHeadingText := layoutByExactText(layout, "package.json scripts")
	packageScriptText := layoutByExactText(layout, "build")
	makeHeadingText := layoutByExactText(layout, "Makefile targets")
	makeScriptText := layoutByExactText(layout, "lint")
	for name, node := range map[string]*gui.Layout{
		"Open in heading":        openHeadingText,
		"action":                 actionText,
		"package.json heading":   packageHeadingText,
		"package.json script":    packageScriptText,
		"Makefile heading":       makeHeadingText,
		"Makefile script target": makeScriptText,
	} {
		if node == nil || node.Shape == nil {
			t.Fatalf("%s text missing", name)
		}
	}
	if actionText.Shape.X >= packageScriptText.Shape.X {
		t.Fatalf("script x=%.1f should be indented past action x=%.1f",
			packageScriptText.Shape.X, actionText.Shape.X)
	}
	if packageHeadingText.Shape.X >= packageScriptText.Shape.X {
		t.Fatalf("package.json script x=%.1f should be indented under heading x=%.1f",
			packageScriptText.Shape.X, packageHeadingText.Shape.X)
	}
	if makeHeadingText.Shape.X >= makeScriptText.Shape.X {
		t.Fatalf("Makefile target x=%.1f should be indented under heading x=%.1f",
			makeScriptText.Shape.X, makeHeadingText.Shape.X)
	}
	if makeScriptText.Shape.X != packageScriptText.Shape.X {
		t.Fatalf("package.json and Makefile script indents differ: %.1f vs %.1f",
			packageScriptText.Shape.X, makeScriptText.Shape.X)
	}
	shell := repoToolsTestNode(t, w, layout, "tools-shell")
	if markers := repoToolsTestSourceMarkers(shell); len(markers) != 0 {
		t.Fatalf("ordinary tool action should not carry a script source marker: %v", markers)
	}
	openHeading := repoToolsTestNode(t, w, layout, "open-in-heading")
	if openHeading.Shape.A11YRole != gui.AccessRoleHeading {
		t.Fatalf("section heading role = %v, want heading", openHeading.Shape.A11YRole)
	}
}

func TestRepositoryToolsMenuRendersDistinctScriptGroups(t *testing.T) {
	directory := t.TempDir()
	state := &appState{
		repoToolsCache: map[string]repoDiscoveryEntry{
			"repo-id\x00" + directory: {
				loaded: true,
				group: repoToolGroup{
					Name: "Alpha Workspace", Path: directory,
					Package: []repoToolEntry{{Name: "build"}},
					Make:    []repoToolEntry{{Name: "lint"}},
				},
			},
		},
	}
	w, layout := repoToolsTestOpen(t, func(w *gui.Window) gui.View {
		return repositoryToolsMenu(w, state, directory, "Alpha Workspace", "repo-id", func(*gui.Window) {}, true, false)
	}, "repo-tools-menu-button")
	repoToolsTestAssertGrouped(t, w, layout,
		"tools-package-heading", stableWidgetID("tools-npm", "\x00build"),
		"tools-make-heading", stableWidgetID("tools-make", "\x00lint"))
	if !portsTestHasText(layout, "Open in…") || !portsTestHasText(layout, "Open in terminal") {
		t.Fatal("repository Tools menu missing handoff section or action")
	}
	if portsTestHasText(layout, "Alpha Workspace") {
		t.Fatal("repository Tools menu should not repeat the Workspace name as a heading")
	}
}

func TestPullRequestToolsMenuRendersDistinctScriptGroups(t *testing.T) {
	head := strings.Repeat("a", 40)
	state := pullRequestToolsReviewState(filepath.Join(t.TempDir(), "management.sqlite"), head)
	key, _, _ := state.reviewToolsCacheEntry()
	state.prTools.cache = map[string]pullRequestToolsCacheEntry{
		key: {loaded: true, group: pullRequestToolGroup{
			Package: []repoToolEntry{{Name: "build"}},
			Make:    []repoToolEntry{{Name: "lint", Directory: "tools"}},
		}},
	}
	w := pullRequestReviewTestWindow(t, state)
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	trigger := w.ResolveID(pullRequestToolsMenuButtonID)
	if len(trigger) == 0 {
		t.Fatal("pull request tools menu trigger missing")
	}
	if err := w.TestClick(trigger[0]); err != nil {
		t.Fatal(err)
	}
	layout := w.TestRender(nil)
	repoToolsTestAssertGrouped(t, w, layout,
		"pr-tools-package-heading", stableWidgetID("pr-tools-npm", "\x00build"),
		"pr-tools-make-heading", stableWidgetID("pr-tools-make", "tools\x00lint"))
	if !portsTestHasText(layout, "build · repository root") || !portsTestHasText(layout, "lint · tools/") {
		t.Fatal("pull request Tools menu missing discovered script labels")
	}
}
