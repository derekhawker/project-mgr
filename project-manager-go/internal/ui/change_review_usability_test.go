package ui

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	changereview "github.com/derekhawker/project-mgr/project-manager-go/internal/changereview"
	"github.com/go-gui-org/go-gui/gui"
)

func reviewUsabilityDiff(path string, additions, deletions, contextLines int) string {
	var builder strings.Builder
	builder.WriteString("diff --git a/")
	builder.WriteString(path)
	builder.WriteString(" b/")
	builder.WriteString(path)
	builder.WriteString("\n--- a/")
	builder.WriteString(path)
	builder.WriteString("\n+++ b/")
	builder.WriteString(path)
	builder.WriteString("\n@@ -1,")
	builder.WriteString(fmt.Sprint(contextLines + deletions + 1))
	builder.WriteString(" +1,")
	builder.WriteString(fmt.Sprint(contextLines + additions + 1))
	builder.WriteString(" @@\n")
	for index := 0; index < contextLines; index++ {
		builder.WriteString(" context ")
		builder.WriteString(fmt.Sprint(index))
		builder.WriteString("\n")
	}
	for index := 0; index < deletions; index++ {
		builder.WriteString("-delete ")
		builder.WriteString(fmt.Sprint(index))
		builder.WriteString("\n")
	}
	for index := 0; index < additions; index++ {
		builder.WriteString("+add ")
		builder.WriteString(fmt.Sprint(index))
		builder.WriteString("\n")
	}
	return builder.String()
}

func reviewUsabilityState(files []changereview.ReviewFile) *appState {
	state := &appState{
		dataPath: "/tmp/review-usability.sqlite",
		work: workbenchState{
			WorkspaceID: "ws1", TicketName: "ticket.md", ActiveTab: "changeReview", generation: 1,
		},
	}
	state.changeReview = changeReviewState{
		visible: true, loaded: true, visit: 1,
		rulesReady: true, rules: &changereview.StoredRules{SchemaVersion: 4, WorkspaceID: "ws1"},
		expandedLayers: map[changereview.ReviewLayer]bool{}, collapsedFolders: map[string]bool{},
		collapsedLocal: map[string]bool{}, viewedBusy: map[string]bool{},
	}
	state.changeReview.repos = []changereview.ReviewRepository{{
		RepositoryID: "r1", Name: "Repo One", Files: files,
	}}
	state.applyChangeReviewRepositories(state.changeReview.repos)
	return state
}

func reviewUsabilityPanelWindow(t *testing.T, state *appState, width, height int) *gui.Window {
	t.Helper()
	return gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: width, Height: height,
		OnInit: func(w *gui.Window) {
			w.SetView(func(w *gui.Window) gui.View {
				s := gui.State[appState](w)
				return s.changeReviewPanel(w, s)
			})
			if err := registerAppWindowCommands(w); err != nil {
				t.Fatalf("register window commands: %v", err)
			}
		},
	})
}

func reviewUsabilityPlanCounts(state *appState, key string) map[reviewDiffItemKind]int {
	state.ensureChangeReviewDiffPlan()
	counts := map[reviewDiffItemKind]int{}
	for _, item := range state.changeReview.diffPlan.items {
		if item.fileKey == key {
			counts[item.kind]++
		}
	}
	return counts
}

func reviewUsabilityWait(t *testing.T, w *gui.Window, done func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !done() && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
		w.PumpFrame()
		w.TestRender(nil)
	}
	if !done() {
		t.Fatal("Change Review async action did not finish")
	}
}

func TestChangeReviewViewedHidesDiffBodyAndRestores(t *testing.T) {
	f := setupChangeReviewFixture(t)
	repos, err := changereview.LoadChangeReview(f.dbPath, f.appData, "ws1", f.ticket)
	if err != nil {
		t.Fatal(err)
	}
	state := &appState{
		dataPath: f.dbPath,
		work:     workbenchState{WorkspaceID: "ws1", TicketName: f.ticket, ActiveTab: "changeReview", generation: 1},
	}
	state.changeReview = changeReviewState{
		visible: true, loaded: true, visit: 1,
		rulesReady: true, rules: &changereview.StoredRules{SchemaVersion: 4, WorkspaceID: "ws1"},
		expandedLayers: map[changereview.ReviewLayer]bool{}, collapsedFolders: map[string]bool{},
		collapsedLocal: map[string]bool{}, viewedBusy: map[string]bool{},
	}
	state.changeReview.repos = repos
	state.applyChangeReviewRepositories(repos)
	w := reviewUsabilityPanelWindow(t, state, 1200, 760)
	w.TestRender(nil)
	key := reviewFileKey("r1", changereview.ReviewFile{Path: "docs/new.md", ChangeSource: "branch"})
	state.selectChangeReviewEntry(w, key)
	w.TestRender(nil)
	w.TestRender(nil)
	counts := reviewUsabilityPlanCounts(state, key)
	if counts[reviewDiffItemLine] == 0 {
		t.Fatalf("unviewed file has no diff lines: %v", counts)
	}

	busyKey := "r1\x00docs/new.md"
	state.toggleChangeReviewViewed(w, "r1", "docs/new.md", true)
	reviewUsabilityWait(t, w, func() bool { return !state.changeReview.viewedBusy[busyKey] })
	w.TestRender(nil)
	file := findChangeReviewTestFile(state.changeReview.repos, "r1", "branch", "docs/new.md")
	if file == nil || !file.Viewed {
		t.Fatalf("viewed state not applied: %+v", file)
	}
	counts = reviewUsabilityPlanCounts(state, key)
	if counts[reviewDiffItemLine] != 0 || counts[reviewDiffItemHunk] != 0 || counts[reviewDiffItemNotice] != 0 || counts[reviewDiffItemHeader] != 1 {
		t.Fatalf("viewed file still emits diff body: %v", counts)
	}

	state.toggleChangeReviewViewed(w, "r1", "docs/new.md", false)
	reviewUsabilityWait(t, w, func() bool { return !state.changeReview.viewedBusy[busyKey] })
	w.TestRender(nil)
	file = findChangeReviewTestFile(state.changeReview.repos, "r1", "branch", "docs/new.md")
	if file == nil || file.Viewed {
		t.Fatalf("viewed state not cleared: %+v", file)
	}
	counts = reviewUsabilityPlanCounts(state, key)
	if counts[reviewDiffItemLine] == 0 {
		t.Fatalf("unviewed file did not restore diff body: %v", counts)
	}
}

func TestChangeReviewLargeChangesHideByChangedLines(t *testing.T) {
	smallDiff := reviewUsabilityDiff("src/small.go", 400, 0, 200)
	boundaryDiff := reviewUsabilityDiff("src/boundary.go", 450, 50, 0)
	largeDiff := reviewUsabilityDiff("src/large.go", 501, 0, 0)
	files := []changereview.ReviewFile{
		{Path: "src/small.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &smallDiff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
		{Path: "src/boundary.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &boundaryDiff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
		{Path: "src/large.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &largeDiff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
	}
	state := reviewUsabilityState(files)
	state.ensureChangeReviewDiffPlan()
	largeKey := reviewFileKey("r1", files[2])
	boundaryKey := reviewFileKey("r1", files[1])
	smallKey := reviewFileKey("r1", files[0])
	if counts := reviewUsabilityPlanCounts(state, largeKey); counts[reviewDiffItemLine] != 0 || counts[reviewDiffItemNotice] != 1 {
		t.Fatalf("large change was not hidden: %v", counts)
	}
	if counts := reviewUsabilityPlanCounts(state, boundaryKey); counts[reviewDiffItemLine] == 0 || counts[reviewDiffItemNotice] != 0 {
		t.Fatalf("boundary change should stay visible: %v", counts)
	}
	if counts := reviewUsabilityPlanCounts(state, smallKey); counts[reviewDiffItemLine] == 0 || counts[reviewDiffItemNotice] != 0 {
		t.Fatalf("large file with small changed-line count should stay visible: %v", counts)
	}

	w := reviewUsabilityPanelWindow(t, state, 1200, 760)
	w.TestRender(nil)
	state.selectChangeReviewEntry(w, largeKey)
	w.TestRender(nil)
	w.TestRender(nil)
	showIDs := w.ResolveID(stableWidgetID("change-review-large-show", largeKey))
	if len(showIDs) != 1 || len(w.ResolveID(stableWidgetID("change-review-large-hidden", largeKey))) != 1 {
		t.Fatalf("large hidden notice/show button missing: show=%d hidden=%d", len(showIDs), len(w.ResolveID(stableWidgetID("change-review-large-hidden", largeKey))))
	}
	if err := w.TestClick(showIDs[0]); err != nil {
		t.Fatalf("click show diff: %v", err)
	}
	w.TestRender(nil)
	w.TestRender(nil)
	if !state.changeReview.largeRevealed[largeKey] {
		t.Fatal("large reveal was not recorded")
	}
	if counts := reviewUsabilityPlanCounts(state, largeKey); counts[reviewDiffItemLine] == 0 || counts[reviewDiffItemNotice] != 0 {
		t.Fatalf("revealed large change still hidden: %v", counts)
	}
	if len(w.ResolveID(stableWidgetID("change-review-large-hidden", largeKey))) != 0 {
		t.Fatal("large hidden notice still visible after reveal")
	}

	// Turning on full-file context also reveals a large change.
	state2 := reviewUsabilityState(files)
	state2.changeReview.fullContextOn = map[string]bool{largeKey: true}
	state2.changeReview.fullDiff = map[string]*changeReviewFullDiff{
		largeKey: {loaded: true, text: largeDiff},
	}
	state2.changeReview.invalidateDiffPlan()
	if counts := reviewUsabilityPlanCounts(state2, largeKey); counts[reviewDiffItemLine] == 0 || counts[reviewDiffItemNotice] != 0 {
		t.Fatalf("full-context large change still hidden: %v", counts)
	}
}

func TestChangeReviewLargeChangeFullFileReveals(t *testing.T) {
	f := setupChangeReviewFixture(t)
	var content strings.Builder
	for index := 0; index < 510; index++ {
		content.WriteString(fmt.Sprintf("line %d\n", index))
	}
	writeChangeReviewTestFile(t, f.worktree, "README.md", content.String())
	repos, err := changereview.LoadChangeReview(f.dbPath, f.appData, "ws1", f.ticket)
	if err != nil {
		t.Fatal(err)
	}
	state := &appState{
		dataPath: f.dbPath,
		work:     workbenchState{WorkspaceID: "ws1", TicketName: f.ticket, ActiveTab: "changeReview", generation: 1},
	}
	state.changeReview = changeReviewState{
		visible: true, loaded: true, visit: 1,
		rulesReady: true, rules: &changereview.StoredRules{SchemaVersion: 4, WorkspaceID: "ws1"},
		expandedLayers: map[changereview.ReviewLayer]bool{}, collapsedFolders: map[string]bool{},
		collapsedLocal: map[string]bool{}, viewedBusy: map[string]bool{},
	}
	state.changeReview.repos = repos
	state.applyChangeReviewRepositories(repos)
	w := reviewUsabilityPanelWindow(t, state, 1200, 760)
	w.TestRender(nil)
	key := reviewFileKey("r1", changereview.ReviewFile{Path: "README.md", ChangeSource: "workingTree"})
	if counts := reviewUsabilityPlanCounts(state, key); counts[reviewDiffItemLine] != 0 || counts[reviewDiffItemNotice] != 1 {
		t.Fatalf("large working-tree change was not hidden: %v", counts)
	}
	state.selectChangeReviewEntry(w, key)
	w.TestRender(nil)
	w.TestRender(nil)
	fullIDs := w.ResolveID(stableWidgetID("pinned-file-header-full", key))
	if len(fullIDs) == 0 {
		t.Fatal("full file button missing for large change")
	}
	if err := w.TestClick(fullIDs[0]); err != nil {
		t.Fatalf("click full file: %v", err)
	}
	fullKey := "r1\x00workingTree\x00README.md"
	reviewUsabilityWait(t, w, func() bool {
		entry := state.changeReview.fullDiff[fullKey]
		return entry != nil && entry.loaded
	})
	w.TestRender(nil)
	w.TestRender(nil)
	if !state.changeReview.largeRevealed[key] || !state.changeReview.fullContextOn[key] {
		t.Fatalf("full file did not reveal large change: revealed=%v full=%v", state.changeReview.largeRevealed[key], state.changeReview.fullContextOn[key])
	}
	if counts := reviewUsabilityPlanCounts(state, key); counts[reviewDiffItemLine] == 0 || counts[reviewDiffItemNotice] != 0 {
		t.Fatalf("large full-context change still hidden: %v", counts)
	}
	if len(w.ResolveID(stableWidgetID("change-review-large-hidden", key))) != 0 {
		t.Fatal("large hidden notice still visible after full-file reveal")
	}
}

func TestChangeReviewHeaderStaysSingleLineAndCompactWhenNarrow(t *testing.T) {
	diff := reviewUsabilityDiff("x.go", 10, 2, 0)
	file := changereview.ReviewFile{
		Path:   "some/very/long/directory/that/takes/up/a/lot/of/horizontal/space/in/the/header/committed-new-file.go",
		Status: "A", StatusDetail: "Committed new file", ChangeSource: "branch",
		Diff: &diff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode},
	}
	if display := reviewStatusDetailDisplay(file); display != "Committed new" || strings.ContainsAny(display, "\r\n") {
		t.Fatalf("compact status detail = %q", display)
	}
	repo := &changereview.ReviewRepository{RepositoryID: "r1", Name: "Repo One", Files: []changereview.ReviewFile{file}}
	state := &appState{}
	state.changeReview.repos = []changereview.ReviewRepository{*repo, {RepositoryID: "r2", Name: "Repo Two"}}
	key := reviewFileKey("r1", file)

	wide := gui.NewTestWindow(t, gui.WindowCfg{State: state, Width: 900, Height: 200, OnInit: func(w *gui.Window) {
		w.SetView(func(w *gui.Window) gui.View {
			return state.reviewFileHeaderView(w, state, repo, file, true, true, 10, 2, 618)
		})
	}})
	wideLayout := wide.TestRender(nil)
	header := findChangeReviewTestLayout(wideLayout, stableWidgetID("pinned-file-header", key))
	detail := findChangeReviewTestLayout(wideLayout, stableWidgetID("pinned-file-header-detail", key))
	path := findChangeReviewTestLayout(wideLayout, stableWidgetID("pinned-file-header-path", key))
	repoLayout := findChangeReviewTestLayout(wideLayout, stableWidgetID("pinned-file-header-repo", key))
	if header == nil || detail == nil || path == nil || repoLayout == nil {
		t.Fatalf("wide header layout missing: header=%v detail=%v path=%v repo=%v", header != nil, detail != nil, path != nil, repoLayout != nil)
	}
	if header.Shape.Height > 45 || detail.Shape.Height > 25 {
		t.Fatalf("wide header wrapped: header height=%.1f detail height=%.1f", header.Shape.Height, detail.Shape.Height)
	}
	if path.Shape.Width <= 0 {
		t.Fatalf("wide header path collapsed: width=%.1f", path.Shape.Width)
	}

	longPath := file.Path
	style := gui.CurrentTheme().TextStyleBody.Bold()
	pathDisplay := reviewHeaderPathDisplay(wide, longPath, style, 220)
	if !strings.HasPrefix(pathDisplay, "…") || !strings.HasSuffix(pathDisplay, filepath.Base(longPath)) {
		t.Fatalf("front-truncated path lost filename: %q", pathDisplay)
	}
	if width := wide.TextWidth(pathDisplay, style); width > 220 {
		t.Fatalf("front-truncated path exceeds budget: %.1f", width)
	}
	renamedDetail := "Committed rename from very/long/directory/old-name.go"
	detailDisplay := reviewHeaderEndTruncatedDisplay(wide, renamedDetail, gui.CurrentTheme().TextStyleBodySmall, 120)
	if !strings.HasSuffix(detailDisplay, "…") || wide.TextWidth(detailDisplay, gui.CurrentTheme().TextStyleBodySmall) > 120 {
		t.Fatalf("truncated detail did not fit: %q", detailDisplay)
	}

	narrow := gui.NewTestWindow(t, gui.WindowCfg{State: state, Width: 900, Height: 240, OnInit: func(w *gui.Window) {
		w.SetView(func(w *gui.Window) gui.View {
			return state.reviewFileHeaderView(w, state, repo, file, true, true, 10, 2, 280)
		})
	}})
	narrowLayout := narrow.TestRender(nil)
	narrowHeader := findChangeReviewTestLayout(narrowLayout, stableWidgetID("pinned-file-header", key))
	narrowPath := findChangeReviewTestLayout(narrowLayout, stableWidgetID("pinned-file-header-path", key))
	narrowDetail := findChangeReviewTestLayout(narrowLayout, stableWidgetID("pinned-file-header-detail", key))
	narrowRepo := findChangeReviewTestLayout(narrowLayout, stableWidgetID("pinned-file-header-repo", key))
	if narrowHeader == nil || narrowPath == nil || narrowDetail == nil || narrowRepo == nil {
		t.Fatalf("compact header metadata missing: header=%v path=%v detail=%v repo=%v",
			narrowHeader != nil, narrowPath != nil, narrowDetail != nil, narrowRepo != nil)
	}
	if narrowHeader.Shape.Height > 110 || narrowPath.Shape.Width < 100 {
		t.Fatalf("compact header not readable: height=%.1f path width=%.1f", narrowHeader.Shape.Height, narrowPath.Shape.Width)
	}
	if narrowDetail.Shape.Height > 25 || narrowRepo.Shape.Height > 25 {
		t.Fatalf("compact header metadata wrapped: detail height=%.1f repo height=%.1f", narrowDetail.Shape.Height, narrowRepo.Shape.Height)
	}
}

func TestChangeReviewNavigatorUsesCompactLeftInset(t *testing.T) {
	diff := reviewUsabilityDiff("src/a.go", 2, 0, 0)
	files := []changereview.ReviewFile{{
		Path: "src/a.go", Status: "M", StatusDetail: "Unstaged modification",
		ChangeSource: "workingTree", Diff: &diff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode},
	}}
	state := reviewUsabilityState(files)
	state.changeReview.selectedLayers = []changereview.ReviewLayer{changereview.LayerSourceCode}
	state.changeReview.lastSelectionKey = reviewLayerListKey(state.changeReview.selectedLayers)
	state.changeReview.expandedLayers = map[changereview.ReviewLayer]bool{changereview.LayerSourceCode: true}
	w := reviewUsabilityPanelWindow(t, state, 1000, 700)
	layout := w.TestRender(nil)
	navigator := findChangeReviewTestLayout(layout, "change-review-navigator")
	if navigator == nil || navigator.Shape == nil {
		t.Fatal("change review navigator layout missing")
	}
	localKey := stableWidgetID("change-review-local", "r1|"+string(changereview.LayerSourceCode))
	folderID := stableWidgetID("change-review-folder", localKey+"\x00src")
	folder := findChangeReviewTestLayout(layout, folderID)
	if folder == nil || folder.Shape == nil {
		t.Fatal("first root directory row missing from navigator layout")
	}
	firstLeafX := func(root *gui.Layout) (float32, bool) {
		var walk func(*gui.Layout) (float32, bool)
		walk = func(layout *gui.Layout) (float32, bool) {
			if layout == nil {
				return 0, false
			}
			if len(layout.Children) == 0 {
				if layout.Shape == nil {
					return 0, false
				}
				return layout.Shape.X, true
			}
			for index := range layout.Children {
				if x, ok := walk(&layout.Children[index]); ok {
					return x, true
				}
			}
			return 0, false
		}
		return walk(root)
	}
	folderContentX, ok := firstLeafX(folder)
	if !ok {
		t.Fatal("root directory content layout missing")
	}
	inset := folderContentX - navigator.Shape.X
	if inset > 8 {
		t.Fatalf("Change Review navigator root directory content starts %.1fpx inside the navigator, want <= 8px so horizontal space stays tight", inset)
	}
	if inset < 4 {
		t.Fatalf("Change Review navigator root directory content starts %.1fpx inside the navigator, want at least 4px", inset)
	}
	localHeading := findChangeReviewTestLayout(layout, stableWidgetID("change-review-local-heading", "r1|"+string(changereview.LayerSourceCode)+"|local"))
	layerSelect := findChangeReviewTestLayout(layout, stableWidgetID("change-review-layer-select", string(changereview.LayerSourceCode)))
	if localHeading == nil || layerSelect == nil {
		t.Fatal("navigator heading controls missing")
	}
	localContentX, ok := firstLeafX(localHeading)
	if !ok {
		t.Fatal("Local changes heading content layout missing")
	}
	layerContentX, ok := firstLeafX(layerSelect)
	if !ok {
		t.Fatal("layer heading content layout missing")
	}
	if diff := localContentX - folderContentX; diff < -1 || diff > 1 {
		t.Fatalf("Local changes heading content x=%.1f should align with root tree content x=%.1f", localContentX, folderContentX)
	}
	if diff := layerContentX - folderContentX; diff < -1 || diff > 1 {
		t.Fatalf("layer heading content x=%.1f should align with root tree content x=%.1f", layerContentX, folderContentX)
	}
}

func TestChangeReviewNavigatorIndentMatchesFolderLevel(t *testing.T) {
	diff := reviewUsabilityDiff("src/pkg/a.go", 2, 0, 0)
	files := []changereview.ReviewFile{{
		Path: "src/pkg/a.go", Status: "M", StatusDetail: "Unstaged modification",
		ChangeSource: "workingTree", Diff: &diff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode},
	}, {
		Path: "src/pkg/sub/b.go", Status: "M", StatusDetail: "Unstaged modification",
		ChangeSource: "workingTree", Diff: &diff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode},
	}}
	state := reviewUsabilityState(files)
	state.changeReview.selectedLayers = []changereview.ReviewLayer{changereview.LayerSourceCode}
	state.changeReview.lastSelectionKey = reviewLayerListKey(state.changeReview.selectedLayers)
	state.changeReview.expandedLayers = map[changereview.ReviewLayer]bool{changereview.LayerSourceCode: true}
	w := reviewUsabilityPanelWindow(t, state, 1200, 760)
	layout := w.TestRender(nil)
	groupKey := stableWidgetID("change-review-local", "r1|"+string(changereview.LayerSourceCode))
	folderKey := groupKey + "\x00src/pkg/sub"
	folderID := stableWidgetID("change-review-folder", folderKey)
	fileKey := reviewFileKey("r1", files[0])
	fileID := stableWidgetID("change-review-file", fileKey)
	folder := findChangeReviewTestLayout(layout, folderID)
	if folder == nil {
		t.Fatal("sibling folder row missing from navigator layout")
	}
	if folder.Shape.Padding.Top > 1 || folder.Shape.Padding.Bottom > 1 || folder.Shape.Padding.Left != 0 {
		t.Fatalf("folder row should use compact icon padding, got %+v", folder.Shape.Padding)
	}
	if len(w.ResolveID(stableWidgetID("change-review-file-stats", fileKey))) != 0 ||
		len(w.ResolveID(stableWidgetID("change-review-file-viewed", fileKey))) != 0 {
		t.Fatal("navigator row should omit line counts and viewed toggle")
	}
	for index, wantX := 0, float32(0); index < 2; index++ {
		guideID := stableWidgetID("change-review-indent-guide", "folder|"+folderKey+"|"+strconv.Itoa(index))
		guide := findChangeReviewTestLayout(layout, guideID)
		if guide == nil || guide.Shape == nil || len(guide.Children) != 1 || guide.Children[0].Shape == nil {
			t.Fatalf("nested folder indent guide %d missing: %+v", index, guide)
		}
		line := guide.Children[0].Shape
		if line.Width != 1 || !line.Color.Eq(c64GrayBridgeTreeLine) || c64GrayBridgeTreeLine.A >= 128 {
			t.Fatalf("indent guide %d should be a subtle 1px vertical line: width=%v height=%v color=%+v", index, line.Width, line.Height, line.Color)
		}
		if diff := line.Height - folder.Shape.Height; diff < -0.1 || diff > 0.1 {
			t.Fatalf("indent guide %d height = %.1f, want row height %.1f", index, line.Height, folder.Shape.Height)
		}
		if wantX > 0 && line.X <= wantX {
			t.Fatalf("indent guide %d x=%v should increase past %v", index, line.X, wantX)
		}
		wantX = line.X
	}
	// The file button sits inside a padded row; its absolute X must match the
	// sibling folder button's content start at the same tree level.
	var findFileButton func(*gui.Layout) *gui.Layout
	findFileButton = func(layout *gui.Layout) *gui.Layout {
		if layout == nil {
			return nil
		}
		if layout.Shape != nil && strings.Contains(layout.Shape.ID, fileID) {
			return layout
		}
		for index := range layout.Children {
			if found := findFileButton(&layout.Children[index]); found != nil {
				return found
			}
		}
		return nil
	}
	fileButton := findFileButton(layout)
	if fileButton == nil {
		t.Fatal("navigator file row missing")
	}
	fileGuide := findChangeReviewTestLayout(layout, stableWidgetID("change-review-indent-guide", "file|"+fileKey+"|0"))
	if fileGuide == nil || fileGuide.Shape == nil || len(fileGuide.Children) != 1 || fileGuide.Children[0].Shape == nil {
		t.Fatal("navigator file indent guide missing")
	}
	if diff := fileGuide.Children[0].Shape.Height - fileButton.Shape.Height; diff < -0.1 || diff > 0.1 {
		t.Fatalf("file indent guide height = %.1f, want row height %.1f", fileGuide.Children[0].Shape.Height, fileButton.Shape.Height)
	}
	folderContentX := folder.Shape.X + folder.Shape.Padding.Left
	if diffX := fileButton.Shape.X - folderContentX; diffX < -0.5 || diffX > 1.5 {
		t.Fatalf("navigator file row indent does not match sibling folder level: file X=%.1f folder content X=%.1f", fileButton.Shape.X, folderContentX)
	}
	if fileButton.Shape.Width <= 0 {
		t.Fatalf("navigator file button collapsed: width=%.1f", fileButton.Shape.Width)
	}
	fileName := findChangeReviewTestLayout(layout, stableWidgetID("change-review-file-name", fileKey))
	if fileName == nil || fileName.Shape.Width <= 0 || fileName.Shape.Height > 25 {
		t.Fatalf("navigator file name clipped or missing: %+v", fileName)
	}
	if fileButton.Shape.Width <= fileName.Shape.Width {
		t.Fatalf("navigator file button did not fill remaining width: button=%.1f name=%.1f", fileButton.Shape.Width, fileName.Shape.Width)
	}
}

func TestChangeReviewDiffListVirtualizesLargeDiffs(t *testing.T) {
	smallDiff := reviewUsabilityDiff("small.go", 4, 0, 0)
	hugeDiff := reviewUsabilityDiff("huge.go", 5000, 0, 0)
	files := []changereview.ReviewFile{
		{Path: "small.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &smallDiff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
		{Path: "huge.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &hugeDiff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
	}
	state := reviewUsabilityState(files)
	hugeKey := reviewFileKey("r1", files[1])
	state.changeReview.largeRevealed = map[string]bool{hugeKey: true}
	state.ensureChangeReviewDiffPlan()
	if len(state.changeReview.diffPlan.items) < 5000 {
		t.Fatalf("diff plan did not flatten huge diff: %d items", len(state.changeReview.diffPlan.items))
	}
	w := reviewUsabilityPanelWindow(t, state, 1000, 700)
	w.TestRender(nil)
	layout := w.TestRender(nil)
	if shapes := countReviewTestLayouts(layout); shapes > 2000 {
		t.Fatalf("virtualized diff built too many layout shapes for 5000-line diff: %d", shapes)
	}
	state.selectChangeReviewEntry(w, hugeKey)
	layout = w.TestRender(nil)
	layout = w.TestRender(nil)
	if len(w.ResolveID(stableWidgetID("change-review-file-section", hugeKey))) == 0 {
		t.Fatal("scrolling to large file did not build its header")
	}
	if shapes := countReviewTestLayouts(layout); shapes > 2500 {
		t.Fatalf("scrolling to large file built too many layout shapes: %d", shapes)
	}

	state.changeReviewMode = changeReviewModeSplit
	state.changeReview.invalidateDiffPlan()
	state.ensureChangeReviewDiffPlan()
	if counts := reviewUsabilityPlanCounts(state, hugeKey); counts[reviewDiffItemSplit] == 0 || counts[reviewDiffItemLine] != 0 {
		t.Fatalf("split mode did not rebuild the diff plan: %v", counts)
	}
	layout = w.TestRender(nil)
	layout = w.TestRender(nil)
	if shapes := countReviewTestLayouts(layout); shapes > 4000 {
		t.Fatalf("virtualized split diff built too many layout shapes: %d", shapes)
	}
}

func TestChangeReviewPinnedHeaderFollowsManualScroll(t *testing.T) {
	diffA := reviewUsabilityDiff("src/a.go", 60, 0, 0)
	diffB := reviewUsabilityDiff("src/b.go", 60, 0, 0)
	files := []changereview.ReviewFile{
		{Path: "src/a.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &diffA, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
		{Path: "src/b.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &diffB, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
	}
	state := reviewUsabilityState(files)
	keyA := reviewFileKey("r1", files[0])
	keyB := reviewFileKey("r1", files[1])
	w := reviewUsabilityPanelWindow(t, state, 1000, 700)
	w.TestRender(nil)
	w.TestRender(nil)
	listIDs := w.ResolveID("change-review-diff-scroll")
	if len(listIDs) == 0 {
		t.Fatal("diff scroll list missing")
	}
	listID := listIDs[0]
	if len(w.ResolveID(stableWidgetID("pinned-file-header", keyA))) == 0 ||
		len(w.ResolveID(stableWidgetID("pinned-file-header", keyB))) != 0 {
		t.Fatal("initial pinned header is not the first file")
	}
	reachedB := false
	for step := 0; step < 80; step++ {
		if err := w.TestScroll(listID, 0, -10); err != nil {
			t.Fatalf("wheel scroll down: %v", err)
		}
		w.TestRender(nil)
		w.TestRender(nil)
		if len(w.ResolveID(stableWidgetID("pinned-file-header", keyB))) > 0 {
			reachedB = true
			break
		}
	}
	if !reachedB {
		t.Fatal("pinned header never followed manual scroll to the next file")
	}
	if len(w.ResolveID(stableWidgetID("pinned-file-header", keyA))) != 0 {
		t.Fatal("first file pinned header remained visible after scrolling to the next file")
	}
	if state.changeReview.selected == keyB {
		t.Fatal("manual scrolling should not change navigator selection")
	}
	reachedA := false
	for step := 0; step < 80; step++ {
		if err := w.TestScroll(listID, 0, 10); err != nil {
			t.Fatalf("wheel scroll up: %v", err)
		}
		w.TestRender(nil)
		w.TestRender(nil)
		if len(w.ResolveID(stableWidgetID("pinned-file-header", keyA))) > 0 {
			reachedA = true
			break
		}
	}
	if !reachedA {
		t.Fatal("pinned header did not return to the first file when scrolling back up")
	}
	if len(w.ResolveID(stableWidgetID("pinned-file-header", keyB))) != 0 {
		t.Fatal("next file pinned header remained visible after scrolling back to the first file")
	}

	// Selecting a file in the navigator still pins it, and a later manual
	// scroll away follows the scroll position while keeping that selection.
	state.selectChangeReviewEntry(w, keyB)
	for frame := 0; frame < 4; frame++ {
		w.TestRender(nil)
	}
	if state.changeReview.selected != keyB || len(w.ResolveID(stableWidgetID("pinned-file-header", keyB))) == 0 {
		t.Fatal("navigator selection did not pin the chosen file")
	}
	reachedA = false
	for step := 0; step < 80; step++ {
		if err := w.TestScroll(listID, 0, 10); err != nil {
			t.Fatalf("wheel scroll up after selection: %v", err)
		}
		w.TestRender(nil)
		w.TestRender(nil)
		if len(w.ResolveID(stableWidgetID("pinned-file-header", keyA))) > 0 {
			reachedA = true
			break
		}
	}
	if !reachedA {
		t.Fatal("pinned header did not follow manual scroll away from the selected file")
	}
	if state.changeReview.selected != keyB {
		t.Fatal("manual scrolling after selection changed the navigator selection")
	}
}

func TestChangeReviewPinnedHeaderStaysPinnedOnShortLastFile(t *testing.T) {
	diffA := reviewUsabilityDiff("src/a.go", 60, 0, 0)
	diffB := reviewUsabilityDiff("src/b.go", 2, 0, 0)
	files := []changereview.ReviewFile{
		{Path: "src/a.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &diffA, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
		{Path: "src/b.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &diffB, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
	}
	state := reviewUsabilityState(files)
	keyA := reviewFileKey("r1", files[0])
	keyB := reviewFileKey("r1", files[1])
	w := reviewUsabilityPanelWindow(t, state, 1000, 700)
	w.TestRender(nil)
	w.TestRender(nil)
	listIDs := w.ResolveID("change-review-diff-scroll")
	if len(listIDs) == 0 {
		t.Fatal("diff scroll list missing")
	}
	listID := listIDs[0]
	// The short last file cannot align its header at the top of the viewport.
	// Its header must stay pinned while the virtualized list settles over
	// several frames, until the user scrolls.
	state.selectChangeReviewEntry(w, keyB)
	for frame := 0; frame < 8; frame++ {
		w.TestRender(nil)
		if len(w.ResolveID(stableWidgetID("pinned-file-header", keyB))) == 0 {
			t.Fatalf("short last file unpinned itself on settle frame %d", frame)
		}
	}
	if err := w.TestScroll(listID, 0, 10); err != nil {
		t.Fatalf("wheel scroll after selection: %v", err)
	}
	for frame := 0; frame < 4; frame++ {
		w.TestRender(nil)
	}
	if len(w.ResolveID(stableWidgetID("pinned-file-header", keyA))) == 0 {
		t.Fatal("pinned header did not follow a scroll after selection")
	}
	if len(w.ResolveID(stableWidgetID("pinned-file-header", keyB))) != 0 {
		t.Fatal("selected file stayed pinned after scrolling away")
	}
	if state.changeReview.selected != keyB {
		t.Fatal("manual scrolling changed the navigator selection")
	}

	// A scrollbar drag moves the list offset without a row wheel event; the
	// pinned header still follows the top file once the user scrolls away.
	state.selectChangeReviewEntry(w, keyB)
	for frame := 0; frame < 8; frame++ {
		w.TestRender(nil)
	}
	if len(w.ResolveID(stableWidgetID("pinned-file-header", keyB))) == 0 {
		t.Fatal("short last file was not re-pinned after navigation")
	}
	for step := 0; step < 4; step++ {
		w.ScrollVerticalBy(listID, 0.2)
		w.TestRender(nil)
	}
	if len(w.ResolveID(stableWidgetID("pinned-file-header", keyA))) == 0 {
		t.Fatal("pinned header did not follow gradual manual scrolling")
	}
	if len(w.ResolveID(stableWidgetID("pinned-file-header", keyB))) != 0 {
		t.Fatal("selected file stayed pinned after a scrollbar-style scroll")
	}
}

func TestChangeReviewPinnedHeaderFollowsScrollRightAfterSelection(t *testing.T) {
	diffA := reviewUsabilityDiff("src/a.go", 60, 0, 0)
	diffB := reviewUsabilityDiff("src/b.go", 60, 0, 0)
	files := []changereview.ReviewFile{
		{Path: "src/a.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &diffA, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
		{Path: "src/b.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &diffB, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
	}
	state := reviewUsabilityState(files)
	keyA := reviewFileKey("r1", files[0])
	keyB := reviewFileKey("r1", files[1])
	w := reviewUsabilityPanelWindow(t, state, 1000, 700)
	w.TestRender(nil)
	w.TestRender(nil)
	listIDs := w.ResolveID("change-review-diff-scroll")
	if len(listIDs) == 0 {
		t.Fatal("diff scroll list missing")
	}
	listID := listIDs[0]
	// Scroll before the selected file has rendered at the viewport top. The
	// manual scroll must win instead of being swallowed by navigation pinning.
	state.selectChangeReviewEntry(w, keyB)
	if err := w.TestScroll(listID, 0, 10); err != nil {
		t.Fatalf("wheel scroll right after selection: %v", err)
	}
	for frame := 0; frame < 4; frame++ {
		w.TestRender(nil)
	}
	if len(w.ResolveID(stableWidgetID("pinned-file-header", keyA))) == 0 {
		t.Fatal("pinned header did not follow an immediate scroll after selection")
	}
	if len(w.ResolveID(stableWidgetID("pinned-file-header", keyB))) != 0 {
		t.Fatal("selected file stayed pinned after an immediate scroll")
	}
	if state.changeReview.selected != keyB {
		t.Fatal("manual scrolling changed the navigator selection")
	}
}

func TestChangeReviewKeyboardScrollsDiffAndUpdatesPinnedHeader(t *testing.T) {
	diffA := reviewUsabilityDiff("src/a.go", 60, 0, 0)
	diffB := reviewUsabilityDiff("src/b.go", 60, 0, 0)
	files := []changereview.ReviewFile{
		{Path: "src/a.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &diffA, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
		{Path: "src/b.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &diffB, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
	}
	state := reviewUsabilityState(files)
	keyA := reviewFileKey("r1", files[0])
	keyB := reviewFileKey("r1", files[1])
	w := reviewUsabilityPanelWindow(t, state, 1000, 700)
	w.TestRender(nil)
	w.TestRender(nil)
	hostIDs := w.ResolveID("change-review-diff-list-host")
	listIDs := w.ResolveID("change-review-diff-scroll")
	if len(hostIDs) == 0 || len(listIDs) == 0 {
		t.Fatal("diff host or scroll list missing")
	}
	hostID, listID := hostIDs[0], listIDs[0]
	selectedBefore := state.changeReview.selected
	start := w.ScrollVerticalOffset(listID)
	if err := w.TestKey(hostID, gui.KeyDown, gui.ModNone); err != nil {
		t.Fatalf("focus diff host: %v", err)
	}
	w.TestRender(nil)
	afterDown := w.ScrollVerticalOffset(listID)
	if afterDown >= start {
		t.Fatalf("Down did not scroll down: before=%v after=%v", start, afterDown)
	}
	if err := w.TestKey(hostID, gui.KeyPageDown, gui.ModNone); err != nil {
		t.Fatalf("PageDown: %v", err)
	}
	w.TestRender(nil)
	afterPageDown := w.ScrollVerticalOffset(listID)
	if afterPageDown >= afterDown {
		t.Fatalf("PageDown did not scroll further: before=%v after=%v", afterDown, afterPageDown)
	}
	if err := w.TestKey(hostID, gui.KeyPageUp, gui.ModNone); err != nil {
		t.Fatalf("PageUp: %v", err)
	}
	w.TestRender(nil)
	if afterPageUp := w.ScrollVerticalOffset(listID); afterPageUp <= afterPageDown {
		t.Fatalf("PageUp did not scroll up: before=%v after=%v", afterPageDown, afterPageUp)
	}
	reachedB := false
	for step := 0; step < 20; step++ {
		if err := w.TestKey(hostID, gui.KeyPageDown, gui.ModNone); err != nil {
			t.Fatalf("keyboard scroll down: %v", err)
		}
		w.TestRender(nil)
		w.TestRender(nil)
		if len(w.ResolveID(stableWidgetID("pinned-file-header", keyB))) > 0 {
			reachedB = true
			break
		}
	}
	if !reachedB {
		t.Fatal("keyboard scrolling did not move the pinned header to the next file")
	}
	if state.changeReview.selected != selectedBefore {
		t.Fatal("keyboard scrolling changed the navigator selection")
	}
	if err := w.TestKey(hostID, gui.KeyHome, gui.ModNone); err != nil {
		t.Fatalf("Home: %v", err)
	}
	w.TestRender(nil)
	w.TestRender(nil)
	if offset := w.ScrollVerticalOffset(listID); offset != 0 {
		t.Fatalf("Home did not scroll to top: offset=%v", offset)
	}
	if len(w.ResolveID(stableWidgetID("pinned-file-header", keyA))) == 0 {
		t.Fatal("Home did not restore the first file's pinned header")
	}
}

func TestChangeReviewKeyboardScrollingWorksAfterClickingHeaderText(t *testing.T) {
	diffA := reviewUsabilityDiff("src/a.go", 60, 0, 0)
	files := []changereview.ReviewFile{{
		Path: "src/a.go", Status: "M", StatusDetail: "Unstaged modification",
		ChangeSource: "workingTree", Diff: &diffA, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode},
	}}
	state := reviewUsabilityState(files)
	keyA := reviewFileKey("r1", files[0])
	w := reviewUsabilityPanelWindow(t, state, 1000, 700)
	w.TestRender(nil)
	w.TestRender(nil)
	pathIDs := w.ResolveID(stableWidgetID("file-header-path", keyA))
	listIDs := w.ResolveID("change-review-diff-scroll")
	if len(pathIDs) == 0 || len(listIDs) == 0 {
		t.Fatal("header path text or diff list missing")
	}
	if err := w.TestClick(pathIDs[0]); err != nil {
		t.Fatalf("click header path: %v", err)
	}
	if focus := w.FocusID(); !strings.Contains(focus, "file-header-path") {
		t.Fatalf("header path text did not take focus: %q", focus)
	}
	before := w.ScrollVerticalOffset(listIDs[0])
	up := gui.Event{Type: gui.EventKeyDown, KeyCode: gui.KeyUp, Modifiers: gui.ModNone}
	w.EventFn(&up)
	if up.IsHandled {
		t.Fatal("Up at the top of the diff should not be claimed by the fallback command")
	}
	if after := w.ScrollVerticalOffset(listIDs[0]); after != before {
		t.Fatalf("Up at the top of the diff changed offset: before=%v after=%v", before, after)
	}
	down := gui.Event{Type: gui.EventKeyDown, KeyCode: gui.KeyDown, Modifiers: gui.ModNone}
	w.EventFn(&down)
	w.TestRender(nil)
	w.TestRender(nil)
	if after := w.ScrollVerticalOffset(listIDs[0]); after >= before {
		t.Fatalf("Down after clicking header text did not scroll: before=%v after=%v", before, after)
	}
}

func TestChangeReviewExpandsTabsInDiffText(t *testing.T) {
	diff := "diff --git a/src/tabs.go b/src/tabs.go\n--- a/src/tabs.go\n+++ b/src/tabs.go\n@@ -1,1 +1,1 @@\n-\told\tvalue\n+\tnew\tvalue\n"
	files := []changereview.ReviewFile{{
		Path: "src/tabs.go", Status: "M", StatusDetail: "Unstaged modification",
		ChangeSource: "workingTree", Diff: &diff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode},
	}}
	state := reviewUsabilityState(files)
	w := reviewUsabilityPanelWindow(t, state, 1000, 700)
	w.TestRender(nil)
	w.TestRender(nil)
	var texts []string
	collectReviewTestTexts(w.TestRender(nil), &texts)
	foundOld, foundNew := false, false
	for _, text := range texts {
		if strings.Contains(text, "\t") {
			t.Fatalf("diff text still contains a raw tab: %q", text)
		}
		if text == "    old value" {
			foundOld = true
		}
		if text == "    new value" {
			foundNew = true
		}
	}
	if !foundOld || !foundNew {
		t.Fatalf("expanded tab text missing: old=%v new=%v", foundOld, foundNew)
	}
}

func collectReviewTestTexts(layout *gui.Layout, texts *[]string) {
	if layout == nil {
		return
	}
	if layout.Shape != nil && layout.Shape.TC != nil {
		*texts = append(*texts, layout.Shape.TC.Text)
	}
	for index := range layout.Children {
		collectReviewTestTexts(&layout.Children[index], texts)
	}
}

func TestChangeReviewStaleHeightsSurviveEmptyDiffPane(t *testing.T) {
	state := reviewUsabilityState(nil)
	state.changeReview.visible = true
	state.changeReview.loaded = true
	state.changeReview.diffPlan.staleHeights = true
	w := reviewUsabilityPanelWindow(t, state, 1000, 700)
	w.TestRender(nil)
	if !state.changeReview.diffPlan.staleHeights {
		t.Fatal("empty diff pane cleared stale height invalidation before a list existed")
	}
	diff := reviewUsabilityDiff("src/one.go", 3, 0, 0)
	file := changereview.ReviewFile{
		Path: "src/one.go", Status: "M", StatusDetail: "Unstaged modification",
		ChangeSource: "workingTree", Diff: &diff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode},
	}
	state.changeReview.repos = []changereview.ReviewRepository{{RepositoryID: "r1", Name: "Repo One", Files: []changereview.ReviewFile{file}}}
	state.applyChangeReviewRepositories(state.changeReview.repos)
	w.TestRender(nil)
	w.TestRender(nil)
	if state.changeReview.diffPlan.staleHeights {
		t.Fatal("height invalidation was not applied after the diff list existed")
	}
	if len(w.ResolveID("change-review-diff-scroll")) == 0 {
		t.Fatal("diff list missing after populated review recovered")
	}
}

func countReviewTestLayouts(layout *gui.Layout) int {
	if layout == nil {
		return 0
	}
	count := 1
	for index := range layout.Children {
		count += countReviewTestLayouts(&layout.Children[index])
	}
	return count
}
