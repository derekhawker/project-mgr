package ui

import (
	"errors"
	"strings"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func repositoryPageTestWindow(t *testing.T, state *appState) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 1000, Height: 700,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return pageLayout(destinationSettings, "Repositories", []string{"Settings"}, repositoryPageContent(win, &gui.State[appState](win).repositoryState))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	return w
}

func repositoryTestLayoutByLeaf(t *testing.T, w *gui.Window, layout *gui.Layout, leaf string) *gui.Layout {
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

func repositoryTestResolve(t *testing.T, w *gui.Window, leaf string) string {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) == 0 {
		t.Fatalf("could not resolve %q; effective IDs: %v", leaf, w.EffectiveIDs())
	}
	return ids[0]
}

func TestRepositoryPageToolbarPlacesPrimaryActionAndUtilitiesConsistently(t *testing.T) {
	state := &appState{repositoryState: repositoryPageState{
		directories: []repositoryDirectory{{Path: "/repos", Repositories: []repository{
			{ID: "r1", Name: "Alpha", Path: "/repos/alpha", Enabled: true},
		}}},
		libraryPath: "/library", librarySavedPath: "/library",
	}}
	w := repositoryPageTestWindow(t, state)
	layout := w.TestRender(nil)

	add := repositoryTestLayoutByLeaf(t, w, layout, "add-repository-directories")
	search := repositoryTestLayoutByLeaf(t, w, layout, "repository-search")
	refresh := repositoryTestLayoutByLeaf(t, w, layout, "refresh-repositories")
	if add.Shape == nil || search.Shape == nil || refresh.Shape == nil {
		t.Fatal("toolbar controls missing shapes")
	}
	if !(add.Shape.X < search.Shape.X && search.Shape.X < refresh.Shape.X) {
		t.Fatalf("toolbar order should be primary, search, refresh: add=%.1f search=%.1f refresh=%.1f",
			add.Shape.X, search.Shape.X, refresh.Shape.X)
	}
	if add.Shape.Y > search.Shape.Y+8 || search.Shape.Y > refresh.Shape.Y+8 ||
		search.Shape.Y > add.Shape.Y+8 || refresh.Shape.Y > add.Shape.Y+8 {
		t.Fatalf("toolbar controls should share a row: add.y=%.1f search.y=%.1f refresh.y=%.1f",
			add.Shape.Y, search.Shape.Y, refresh.Shape.Y)
	}
	if !portsTestHasText(add, "Add directories") || !layoutHasResourceContaining(add, "M1.5 5.5h13l-1.5 7H3l-1.5-7Z") {
		t.Fatalf("add directories button should carry folder icon and label")
	}
	if !portsTestHasText(refresh, "Refresh") || !layoutHasResourceContaining(refresh, "M13 5.5A5.5") {
		t.Fatalf("refresh button should carry refresh icon and label")
	}
	if !add.Shape.Color.Eq(torOSPrimaryFace) || !add.Shape.ColorBorder.Eq(torOSPrimaryEdge) {
		t.Fatalf("add directories should use the shared blue primary face: fill=%+v border=%+v", add.Shape.Color, add.Shape.ColorBorder)
	}
	// The refresh action should sit at the trailing edge of the toolbar.
	if right := refresh.Shape.X + refresh.Shape.Width; right < 940 {
		t.Fatalf("refresh button not trailing: right edge=%.1f", right)
	}
	// The library form keeps its chooser beside the path field.
	pathField := repositoryTestLayoutByLeaf(t, w, layout, "repository-library-path")
	choose := repositoryTestLayoutByLeaf(t, w, layout, "choose-repository-library")
	if choose.Shape.X <= pathField.Shape.X+pathField.Shape.Width-1 {
		t.Fatalf("choose folder should follow the path field: field right=%.1f choose.x=%.1f",
			pathField.Shape.X+pathField.Shape.Width, choose.Shape.X)
	}
}

func TestRepositoryPageShowsErrorsSeparatelyFromLibraryErrors(t *testing.T) {
	state := &appState{repositoryState: repositoryPageState{
		hasSnapshot: true, err: errors.New("catalog offline"),
		scanNotice: "Scan complete.", libraryError: errors.New("permission denied"),
		libraryPath: "/library", librarySavedPath: "/library",
	}}
	w := repositoryPageTestWindow(t, state)
	layout := w.TestRender(nil)
	banner := repositoryTestLayoutByLeaf(t, w, layout, "repository-page-messages")
	if !portsTestHasText(banner, "Unable to load repositories: catalog offline") {
		t.Fatal("page error banner is missing the load failure")
	}
	if portsTestHasText(banner, "permission denied") {
		t.Fatal("library error should stay inline with the library form, not in the page banner")
	}
	libraryError := repositoryTestLayoutByLeaf(t, w, layout, "repository-library-error")
	if !portsTestHasText(libraryError, "Save repository library location: permission denied") {
		t.Fatal("library form is missing its inline error")
	}
	status := repositoryTestLayoutByLeaf(t, w, layout, "repository-status-line")
	if !portsTestHasText(status, "Scan complete.") {
		t.Fatal("neutral status message missing")
	}
}

func TestRepositoryPageRowsAlignTrailingActionsAndPreserveMultiDelete(t *testing.T) {
	state := &appState{repositoryState: repositoryPageState{
		directories: []repositoryDirectory{{Path: "/repos", Repositories: []repository{
			{ID: "r1", Name: "Alpha", Path: "/repos/alpha", Enabled: true},
			{ID: "r2", Name: "Beta", Path: "/repos/beta", Enabled: false},
		}}},
	}}
	w := repositoryPageTestWindow(t, state)
	layout := w.TestRender(nil)

	name := repositoryTestLayoutByLeaf(t, w, layout, stableWidgetID("repository-name", "r1"))
	path := repositoryTestLayoutByLeaf(t, w, layout, stableWidgetID("repository-path", "r1"))
	if !portsTestHasText(name, "Alpha") || name.Shape.TC.Text != "Alpha" {
		t.Fatalf("repository name should be its own text: %+v", name.Shape)
	}
	if name.Shape.TC.TextStyle.Typeface != gui.CurrentTheme().TextStyleBody.Bold().Typeface {
		t.Fatal("repository name should be bold")
	}
	if !portsTestHasText(path, "/repos/alpha") {
		t.Fatal("repository path should remain visible")
	}
	row := repositoryTestLayoutByLeaf(t, w, layout, stableWidgetID("repository-row", "r1"))
	deleteButton := repositoryTestLayoutByLeaf(t, w, layout, stableWidgetID("repository-delete", "r1"))
	if row.Shape == nil || deleteButton.Shape == nil {
		t.Fatal("row or delete button missing shape")
	}
	rowRight := row.Shape.X + row.Shape.Width
	if deleteRight := deleteButton.Shape.X + deleteButton.Shape.Width; deleteRight < rowRight-16 {
		t.Fatalf("delete action should align to row trailing edge: rowRight=%.1f deleteRight=%.1f", rowRight, deleteRight)
	}
	if deleteButton.Shape.X <= name.Shape.X+name.Shape.Width {
		t.Fatal("delete action should follow the repository label")
	}
	if !deleteButton.Shape.Color.Eq(torOSDangerFace) || !deleteButton.Shape.ColorBorder.Eq(torOSDangerEdge) {
		t.Fatalf("row delete icon should use the danger face: fill=%+v border=%+v", deleteButton.Shape.Color, deleteButton.Shape.ColorBorder)
	}

	// Entering delete mode preselects the source repository and preserves
	// multi-select behavior.
	if err := w.TestClick(repositoryTestResolve(t, w, stableWidgetID("repository-delete", "r1"))); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	if !state.repositoryState.deleteMode || !state.repositoryState.selectedDelete["r1"] {
		t.Fatalf("delete mode did not start with r1 selected: %+v", state.repositoryState)
	}
	actions := repositoryTestLayoutByLeaf(t, w, layout, "repository-delete-actions")
	if actions.Shape.Padding.Left == 0 || actions.Shape.Padding.Right == 0 {
		t.Fatal("delete action bar should have consistent inset")
	}
	bar := repositoryTestLayoutByLeaf(t, w, layout, "repository-delete-selected")
	if !bar.Shape.Color.Eq(torOSDangerFace) {
		t.Fatalf("delete selected button should use the danger face: %+v", bar.Shape.Color)
	}
	if !portsTestHasText(bar, "Delete selected (1)") || !layoutHasResourceContaining(bar, "M3 4h10") {
		t.Fatal("delete selected button should show count and trash icon")
	}
	if err := w.TestClick(repositoryTestResolve(t, w, stableWidgetID("repository-select-delete", "r2"))); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	if !state.repositoryState.selectedDelete["r2"] {
		t.Fatal("second repository was not added to delete selection")
	}
	bar = repositoryTestLayoutByLeaf(t, w, layout, "repository-delete-selected")
	if !portsTestHasText(bar, "Delete selected (2)") {
		t.Fatal("delete selected count did not update for multi-select")
	}
	if err := w.TestClick(repositoryTestResolve(t, w, "repository-delete-selected")); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	if !state.repositoryState.deleteConfirm {
		t.Fatal("delete selected did not enter confirmation")
	}
	confirm := repositoryTestLayoutByLeaf(t, w, layout, "repository-delete-confirm")
	if !portsTestHasText(confirm, "Delete 2 selected repositories") {
		t.Fatal("confirmation does not state selected count")
	}
	confirmButton := repositoryTestLayoutByLeaf(t, w, layout, "repository-delete-confirm-button")
	if !confirmButton.Shape.Color.Eq(torOSDangerFace) || !layoutHasResourceContaining(confirmButton, "M3 4h10") {
		t.Fatal("confirm delete should use the danger face and trash icon")
	}
	if err := w.TestClick(repositoryTestResolve(t, w, "repository-delete-confirm-cancel")); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	if state.repositoryState.deleteConfirm || len(state.repositoryState.selectedDelete) != 2 {
		t.Fatalf("cancelling confirmation changed selection or left confirmation open: %+v", state.repositoryState)
	}
	if err := w.TestClick(repositoryTestResolve(t, w, "repository-delete-cancel")); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	if state.repositoryState.deleteMode || state.repositoryState.selectedDelete != nil {
		t.Fatalf("cancel delete mode left state behind: %+v", state.repositoryState)
	}
	if strings.Contains(portsTestLayoutText(w, layout, repositoryTestLayoutByLeaf(t, w, layout, "repository-list").Shape.ID), "Delete selected") {
		t.Fatal("delete controls remained after cancelling")
	}
}

func TestRepositoryNoticesReserveStableStatusLine(t *testing.T) {
	state := &appState{repositoryState: repositoryPageState{
		directories: []repositoryDirectory{{Path: "/repos", Repositories: []repository{
			{ID: "r1", Name: "Alpha", Path: "/repos/alpha", Enabled: true},
		}}},
	}}
	w := repositoryPageTestWindow(t, state)
	layout := w.TestRender(nil)
	notices := repositoryTestLayoutByLeaf(t, w, layout, "repository-page-notices")
	if notices.Shape == nil || notices.Shape.Height < 18 {
		t.Fatalf("repository notices should reserve a status line: %+v", notices.Shape)
	}
	listBefore := repositoryTestLayoutByLeaf(t, w, layout, "repository-list")
	state.repositoryState.scanNotice = "Scan complete."
	layout = w.TestRender(nil)
	notices = repositoryTestLayoutByLeaf(t, w, layout, "repository-page-notices")
	if notices.Shape == nil || notices.Shape.Height < 18 {
		t.Fatalf("repository notices lost reserved height with status: %+v", notices.Shape)
	}
	listAfter := repositoryTestLayoutByLeaf(t, w, layout, "repository-list")
	if listAfter.Shape.Y != listBefore.Shape.Y {
		t.Fatalf("status notice shifted repository list: before=%.1f after=%.1f", listBefore.Shape.Y, listAfter.Shape.Y)
	}
	if !portsTestHasText(layout, "Scan complete.") {
		t.Fatal("neutral repository status not rendered")
	}
}
