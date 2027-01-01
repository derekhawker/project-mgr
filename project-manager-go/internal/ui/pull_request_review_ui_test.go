package ui

import (
	"math"
	"strings"
	"testing"

	changereview "github.com/derekhawker/project-mgr/project-manager-go/internal/changereview"
	"github.com/go-gui-org/go-gui/gui"
)

func pullRequestReviewTestState(files []changereview.ReviewFile) *appState {
	repo := changereview.ReviewRepository{
		RepositoryID: "r1", Name: "acme/repo",
		ComparisonTarget: changereview.StrPointer("base-ref"),
		MergeBase:        changereview.StrPointer("1234567890abcdef1234567890abcdef12345678"),
		Files:            files,
	}
	state := &appState{
		dataPath: "", showWorkspaces: true, showPullRequests: true,
		quickRequests: quickRequestState{loaded: true},
		pullRequests: pullRequestsState{
			review: pullRequestReviewState{
				open: true, generation: 7,
				pr: pullRequestRow{
					Number: 42, Title: "Shared review panel", BaseRefName: "main",
					BaseRefOid: "1234567890abcdef1234567890abcdef12345678",
					HeadRefOid: "abcdef1234567890abcdef1234567890abcdef12",
				},
			},
		},
	}
	state.applyPullRequestReviewRepo(&state.pullRequests.review, repo, false)
	return state
}

func pullRequestReviewTestWindow(t *testing.T, state *appState) *gui.Window {
	t.Helper()
	return gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 1100, Height: 720,
		OnInit: func(w *gui.Window) {
			w.SetView(ticketView)
		},
	})
}

func TestPullRequestReviewUsesSharedReadOnlyChangeReviewPanel(t *testing.T) {
	diffA := reviewUsabilityDiff("src/a.go", 3, 1, 1)
	diffB := reviewUsabilityDiff("docs/b.md", 1, 2, 1)
	files := []changereview.ReviewFile{
		{Path: "src/a.go", Status: "M", StatusDetail: "Changed", ChangeSource: "branch", Diff: &diffA, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
		{Path: "docs/b.md", Status: "M", StatusDetail: "Changed", ChangeSource: "branch", Diff: &diffB, Layers: []changereview.ReviewLayer{changereview.LayerDocs}},
	}
	state := pullRequestReviewTestState(files)
	w := pullRequestReviewTestWindow(t, state)
	w.TestRender(nil)
	w.TestRender(nil)

	for _, id := range []string{
		"pr-review-back", "pr-review-title", "pr-review-refresh",
		"change-review-page", "change-review-summary", "change-review-comparison",
		"change-review-navigator", "change-review-search", "change-review-unviewed-only",
		"change-review-split-diff", "change-review-diff-scroll", "change-review-diff-pane",
		stableWidgetID("change-review-layer-select", string(changereview.LayerSourceCode)),
		stableWidgetID("change-review-file", "r1\x00branch\x00src/a.go"),
	} {
		if ids := w.ResolveID(id); len(ids) == 0 {
			t.Fatalf("shared pull request review missing %s", id)
		}
	}
	for _, hidden := range []string{
		"change-review-refresh", "change-review-rules-button",
		stableWidgetID("change-review-file-stats", "r1\x00branch\x00src/a.go"),
		stableWidgetID("change-review-file-viewed", "r1\x00branch\x00src/a.go"),
	} {
		if ids := w.ResolveID(hidden); len(ids) != 0 {
			t.Fatalf("read-only pull request review rendered hidden control %s", hidden)
		}
	}

	layout := w.TestRender(nil)
	if summary := findChangeReviewTestLayout(layout, "change-review-summary"); summary == nil || summary.Shape.TC == nil ||
		!strings.Contains(summary.Shape.TC.Text, "+4 −3") {
		t.Fatalf("pull request summary should include repository line totals, got %+v", summary)
	}
	if comparison := findChangeReviewTestLayout(layout, "change-review-comparison"); comparison == nil || comparison.Shape.TC == nil ||
		!strings.Contains(comparison.Shape.TC.Text, "Compare with: main (12345678)") ||
		!strings.Contains(comparison.Shape.TC.Text, "merge base 12345678") {
		t.Fatalf("pull request comparison label missing, got %+v", comparison)
	}
	keyA := reviewFileKey("r1", files[0])
	if stats := findChangeReviewTestLayout(layout, stableWidgetID("change-review-file-stats", keyA)); stats != nil {
		t.Fatalf("navigator row should omit file line counts, got %+v", stats)
	}

	// Local Viewed toggles in the shared panel without attempting persistence.
	state.toggleChangeReviewViewed(w, "r1", "src/a.go", true)
	w.TestRender(nil)
	if file := findChangeReviewTestFile(state.pullRequests.review.panel.repos, "r1", "branch", "src/a.go"); file == nil || !file.Viewed {
		t.Fatalf("local Viewed did not apply: %+v", file)
	}
	if state.pullRequests.review.panel.viewedError != "" {
		t.Fatalf("local Viewed reported persistence error: %q", state.pullRequests.review.panel.viewedError)
	}
	if state.pullRequests.review.panel.pinnedFileKey != keyA && state.pullRequests.review.panel.selected != keyA {
		t.Fatalf("shared review selection not initialized: selected=%q pinned=%q", state.pullRequests.review.panel.selected, state.pullRequests.review.panel.pinnedFileKey)
	}
}

func TestPullRequestReviewPanelUsesTopLevelPageNavigatorGeometry(t *testing.T) {
	state := pullRequestReviewTestState(nil)
	w := pullRequestReviewTestWindow(t, state)
	state.navigatorWidth = defaultNavigatorWidth
	prPanel := &state.pullRequests.review.panel
	prRatio := state.reviewPanelSplitterRatio(w, prPanel)
	regularRatio := state.navigatorSplitterRatio(w)
	if math.Abs(float64(prRatio-float32(defaultNavigatorWidth)/navigatorAvailableWidthForPanel(w, prPanel))) > 0.001 {
		t.Fatalf("pull request splitter ratio %v did not use page width %v", prRatio, navigatorAvailableWidthForPanel(w, prPanel))
	}
	// Pull Request review shares the persistent ticket sidebar with workspace
	// pages, so both use the same content width and splitter ratio.
	if prRatio != regularRatio {
		t.Fatalf("pull request review ratio %v should match workspace ratio %v beside the shared sidebar", prRatio, regularRatio)
	}
	available := navigatorAvailableWidthForPanel(w, prPanel)
	wantPane := available - float32(defaultNavigatorWidth)
	if got := state.reviewPanelDiffPaneWidth(w, prPanel); math.Abs(float64(got-wantPane)) > 0.1 {
		t.Fatalf("pull request diff pane width = %v, want %v", got, wantPane)
	}
}

func TestChangeReviewSummaryAndFileHeaderShowLineCounts(t *testing.T) {
	diffA := reviewUsabilityDiff("src/a.go", 5, 2, 1)
	diffB := reviewUsabilityDiff("src/b.go", 1, 0, 1)
	files := []changereview.ReviewFile{
		{Path: "src/a.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &diffA, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
		{Path: "src/b.go", Status: "M", StatusDetail: "Unstaged modification", ChangeSource: "workingTree", Diff: &diffB, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode}},
	}
	state := reviewUsabilityState(files)
	w := reviewUsabilityPanelWindow(t, state, 1100, 720)
	layout := w.TestRender(nil)
	layout = w.TestRender(nil)
	if summary := findChangeReviewTestLayout(layout, "change-review-summary"); summary == nil || summary.Shape.TC == nil ||
		!strings.Contains(summary.Shape.TC.Text, "+6 −2") {
		t.Fatalf("change review summary should include line totals, got %+v", summary)
	}
	for _, want := range []struct {
		file changereview.ReviewFile
		text string
	}{
		{files[0], "+5 −2"},
		{files[1], "+1 −0"},
	} {
		key := reviewFileKey("r1", want.file)
		if stats := findChangeReviewTestLayout(layout, stableWidgetID("change-review-file-stats", key)); stats != nil {
			t.Fatalf("navigator row for %s should omit line counts, got %+v", want.file.Path, stats)
		}
		header := findChangeReviewTestLayout(layout, stableWidgetID("file-header-stats", key))
		if header == nil || header.Shape.TC == nil || header.Shape.TC.Text != want.text {
			t.Fatalf("diff header line counts for %s = %+v, want %q", want.file.Path, header, want.text)
		}
	}
}

func TestReviewNavigatorProvidesWideSplitterHandle(t *testing.T) {
	if navigatorHandleWidth < 6 {
		t.Fatalf("navigator handle width = %v, want a grabbable target of at least 6px", navigatorHandleWidth)
	}
	diff := reviewUsabilityDiff("src/a.go", 2, 1, 0)
	state := reviewUsabilityState([]changereview.ReviewFile{{
		Path: "src/a.go", Status: "M", StatusDetail: "Unstaged modification",
		ChangeSource: "workingTree", Diff: &diff,
		Layers: []changereview.ReviewLayer{changereview.LayerSourceCode},
	}})
	w := reviewUsabilityPanelWindow(t, state, 1100, 720)
	layout := w.TestRender(nil)
	handleID := gui.ScopeID("change-review-page", "change-review-splitter", "handle")
	handle := findChangeReviewTestLayout(layout, handleID)
	if handle == nil || handle.Shape == nil {
		t.Fatalf("review splitter handle layout missing for %s", handleID)
	}
	if handle.Shape.Width != navigatorHandleWidth {
		t.Fatalf("review splitter handle width = %.1f, want %.1f", handle.Shape.Width, navigatorHandleWidth)
	}
	if !handle.Shape.Color.Eq(torOSDivider) {
		t.Fatalf("review splitter handle color = %+v, want visible divider grey", handle.Shape.Color)
	}
	if got := navigatorContentWidth(w) - navigatorAvailableWidth(w); got != navigatorHandleWidth {
		t.Fatalf("navigator available width should subtract %.1fpx handle, subtracted %.1f", navigatorHandleWidth, got)
	}
}

func TestFullDiffForPullRequestExpandsMergeBaseToHeadContext(t *testing.T) {
	dir := t.TempDir()
	initReviewTestRepo(t, dir)
	writeChangeReviewTestFile(t, dir, "notes.txt", "one\ntwo\nthree\n")
	reviewTestGit(t, dir, "add", "-A")
	reviewTestGit(t, dir, "commit", "-m", "base")
	baseBytes, err := runGitPR(dir, 0, 1024, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	base := strings.TrimSpace(string(baseBytes))
	reviewTestGit(t, dir, "checkout", "-b", "feature")
	writeChangeReviewTestFile(t, dir, "notes.txt", "one\nTWO\nthree\nfour\n")
	reviewTestGit(t, dir, "add", "-A")
	reviewTestGit(t, dir, "commit", "-m", "feature change")
	headBytes, err := runGitPR(dir, 0, 1024, "rev-parse", "HEAD")
	if err != nil {
		t.Fatal(err)
	}
	head := strings.TrimSpace(string(headBytes))

	text, err := fullDiffForPullRequest(dir, base, head, "notes.txt")
	if err != nil {
		t.Fatalf("full pull request diff: %v", err)
	}
	for _, want := range []string{" one", "-two", "+TWO", " three", "+four"} {
		if !strings.Contains(text, want) {
			t.Fatalf("full pull request diff missing %q:\n%s", want, text)
		}
	}
	if _, err := fullDiffForPullRequest(dir, base, head, "../escape.txt"); err == nil {
		t.Fatal("expected invalid repository-relative path to be rejected")
	}
}

func TestWorkspaceReviewActionsIgnoreHiddenPullRequestReview(t *testing.T) {
	wsDiff := reviewUsabilityDiff("src/ws.go", 2, 1, 0)
	wsFile := changereview.ReviewFile{
		Path: "src/ws.go", Status: "M", StatusDetail: "Unstaged modification",
		ChangeSource: "workingTree", Diff: &wsDiff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode},
	}
	state := reviewUsabilityState([]changereview.ReviewFile{wsFile})
	prDiff := reviewUsabilityDiff("src/pr.go", 2, 0, 1)
	prFile := changereview.ReviewFile{
		Path: "src/pr.go", Status: "M", StatusDetail: "Changed",
		ChangeSource: "branch", Diff: &prDiff, Layers: []changereview.ReviewLayer{changereview.LayerSourceCode},
	}
	repo := changereview.ReviewRepository{RepositoryID: "r1", Name: "acme/repo", Files: []changereview.ReviewFile{prFile}}
	state.pullRequests.review = pullRequestReviewState{open: true, generation: 7}
	state.applyPullRequestReviewRepo(&state.pullRequests.review, repo, false)

	wsKey := reviewFileKey("r1", wsFile)
	prKey := reviewFileKey("r1", prFile)
	state.showPullRequests = false
	state.selectChangeReviewEntry(nil, wsKey)
	if state.changeReview.selected != wsKey {
		t.Fatalf("workspace review selection = %q, want %q", state.changeReview.selected, wsKey)
	}
	if state.pullRequests.review.panel.selected == wsKey {
		t.Fatal("hidden pull request review received a workspace selection action")
	}

	state.showPullRequests = true
	state.selectChangeReviewEntry(nil, prKey)
	if state.pullRequests.review.panel.selected != prKey {
		t.Fatalf("visible pull request review selection = %q, want %q", state.pullRequests.review.panel.selected, prKey)
	}
}
