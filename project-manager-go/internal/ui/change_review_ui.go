package ui

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	app "github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	changereview "github.com/derekhawker/project-mgr/project-manager-go/internal/changereview"
	"github.com/go-gui-org/go-gui/gui"
)

// ---- State -----------------------------------------------------------------

type changeReviewFullDiff struct {
	loading bool
	loaded  bool
	text    string
	err     error
}

type changeReviewRulesCandidate struct {
	workspaceID string
	proposal    changereview.DiscoveryResult
	visit       uint64
}

type changeReviewRuleUndo struct {
	Action   string // "remove", "restore", "restore-override"
	Rule     changereview.PathPatternRule
	Index    int
	Override changereview.PathCategoryOverride
}

type changeReviewRuleEditor struct {
	open       bool
	editingID  string
	repoID     string
	repoName   string
	targetPath string
	scope      string
	category   changereview.ReviewLayer
	pattern    string
	rationale  string
	errorText  string
}

// changeReviewLargeChangeLines is the default cut-off for hiding a large
// diff. Changed lines (additions + deletions) drive it rather than total file
// length, so a large source file with a small edit stays readable.
const changeReviewLargeChangeLines = 500

type reviewDiffCacheEntry struct {
	text      string
	hunks     []parsedHunk
	additions int
	deletions int
	splitRows [][]splitDiffRow
	splitDone bool
}

type reviewDiffNoticeKind uint8

const (
	reviewDiffNoticeUnavailable reviewDiffNoticeKind = iota
	reviewDiffNoticeFullLoading
	reviewDiffNoticeFullError
	reviewDiffNoticeNoDiff
	reviewDiffNoticeLargeHidden
)

type reviewDiffItemKind uint8

const (
	reviewDiffItemHeader reviewDiffItemKind = iota
	reviewDiffItemHunk
	reviewDiffItemLine
	reviewDiffItemSplit
	reviewDiffItemNotice
	reviewDiffItemSectionEnd
)

type reviewDiffListItem struct {
	key       string
	fileKey   string
	kind      reviewDiffItemKind
	notice    reviewDiffNoticeKind
	repoIndex int
	fileIndex int
	hunkIndex int
	lineIndex int
	entry     *reviewDiffCacheEntry
	hasStats  bool
	statsAdd  int
	statsDel  int
}

type reviewDiffRowBounds struct {
	fileKey string
	top     float32
	height  float32
}

type reviewDiffPlan struct {
	valid        bool
	staleHeights bool
	items        []reviewDiffListItem
	fileIndex    map[string]int
}

type changeReviewState struct {
	visible  bool
	visit    uint64
	loading  bool
	loaded   bool
	readOnly bool
	summary  string
	err      error
	repos    []changereview.ReviewRepository
	selected string // repoID\x00source\x00path

	// comparisonLabel overrides the repository comparison line in the panel
	// header. Pull request review uses its base ref name instead of a raw
	// commit ID. fullDiffRoot/Base/Head configure read-only Pull Request full
	// file context; ticket Change Review leaves them empty.
	comparisonLabel string
	fullDiffRoot    string
	fullDiffBase    string
	fullDiffHead    string
	prGeneration    uint64

	// pinnedFileKey is the file currently at the top of the continuous diff
	// viewport. It follows manual scrolling independently of the navigator
	// selection. navTargetKey holds a file selected for programmatic
	// navigation until its header reaches the viewport top or the user
	// scrolls elsewhere. diffFrameRows holds only the rows laid out this
	// frame, appended by their AmendLayout hooks and reset after tracking.
	diffFrameRows        []reviewDiffRowBounds
	pinnedFileKey        string
	navTargetKey         string
	navObservedTopKey    string
	navObservedOffset    float32
	hasNavObservedOffset bool

	selectedLayers   []changereview.ReviewLayer
	expandedLayers   map[changereview.ReviewLayer]bool
	lastSelectionKey string
	collapsedFolders map[string]bool
	collapsedLocal   map[string]bool
	search           string
	showUnviewedOnly bool
	largeRevealed    map[string]bool
	diffCache        map[string]*reviewDiffCacheEntry
	diffPlan         reviewDiffPlan

	rulesReady             bool
	rules                  *changereview.StoredRules
	rulesError             string
	rulesBusy              bool
	rulesActionError       string
	rulesShowRaw           bool
	rulesModalOpen         bool
	discoveryWarning       string
	discoveryCanceling     bool
	discoveryCancel        context.CancelFunc
	discoveredNotice       string
	autoDiscoveryWorkspace string
	discoveryGen           uint64
	rulesCandidate         *changeReviewRulesCandidate

	pathRules      []changereview.PathPatternRule
	pathRulesError string
	ruleBusy       bool
	ruleError      string
	ruleEditor     *changeReviewRuleEditor
	ruleUndo       *changeReviewRuleUndo
	ruleNotice     string

	overrideBusy  bool
	overrideError string

	viewedBusy  map[string]bool
	viewedError string

	fullContextOn map[string]bool
	fullDiff      map[string]*changeReviewFullDiff

	refreshing   bool
	refreshError string
	actionNotice string
	actionError  string

	reloadGen uint64
}

func reviewLayerLabel(layer changereview.ReviewLayer) string {
	switch layer {
	case changereview.LayerLockfiles:
		return "Lockfiles"
	case changereview.LayerGenerated:
		return "Generated"
	case changereview.LayerAgentAssets:
		return "Agent assets"
	case changereview.LayerDataFixtures:
		return "Data / fixtures"
	case changereview.LayerTests:
		return "Tests"
	case changereview.LayerDocs:
		return "Docs"
	case changereview.LayerConfigCi:
		return "Config / CI"
	case changereview.LayerDependencies:
		return "Dependencies"
	case changereview.LayerSourceCode:
		return "Source code"
	case changereview.LayerOtherChanges:
		return "Other changes"
	}
	return string(layer)
}

var reviewDisplayLayers = func() []changereview.ReviewLayer {
	layers := append([]changereview.ReviewLayer(nil), changereview.AllReviewLayers...)
	sort.SliceStable(layers, func(i, j int) bool {
		return reviewLayerLabel(layers[i]) < reviewLayerLabel(layers[j])
	})
	return layers
}()

// reviewMenuLayers mirrors app/src/views/workspace/change-review/reviewLayers.ts.
var reviewMenuLayers = []changereview.ReviewLayer{
	changereview.LayerLockfiles, changereview.LayerGenerated, changereview.LayerDataFixtures, changereview.LayerTests, changereview.LayerAgentAssets,
	changereview.LayerDocs, changereview.LayerConfigCi, changereview.LayerDependencies, changereview.LayerSourceCode, changereview.LayerOtherChanges,
}

func reviewFileSource(file changereview.ReviewFile) string {
	if file.ChangeSource != "" {
		return file.ChangeSource
	}
	return "workingTree"
}

func reviewFileKey(repoID string, file changereview.ReviewFile) string {
	return repoID + "\x00" + reviewFileSource(file) + "\x00" + file.Path
}

func reviewFilePrimaryLayer(file changereview.ReviewFile) changereview.ReviewLayer {
	if len(file.Layers) > 0 {
		return file.Layers[0]
	}
	return changereview.LayerOtherChanges
}

func reviewLayerCounts(repos []changereview.ReviewRepository) map[changereview.ReviewLayer]int {
	counts := make(map[changereview.ReviewLayer]int, len(changereview.AllReviewLayers))
	for _, category := range changereview.AllReviewLayers {
		counts[category] = 0
	}
	for _, repo := range repos {
		for _, file := range repo.Files {
			counts[reviewFilePrimaryLayer(file)]++
		}
	}
	return counts
}

func changeReviewDefaultLayers(counts map[changereview.ReviewLayer]int) []changereview.ReviewLayer {
	var layers []changereview.ReviewLayer
	for _, layer := range reviewDisplayLayers {
		if counts[layer] > 0 {
			layers = append(layers, layer)
		}
	}
	return layers
}

func changeReviewEffectiveLayers(requested []changereview.ReviewLayer, counts map[changereview.ReviewLayer]int) []changereview.ReviewLayer {
	seen := map[changereview.ReviewLayer]bool{}
	var result []changereview.ReviewLayer
	for _, layer := range requested {
		if !changereview.ValidReviewLayer(layer) || counts[layer] <= 0 || seen[layer] {
			continue
		}
		seen[layer] = true
		result = append(result, layer)
	}
	if len(result) > 0 {
		return result
	}
	return changeReviewDefaultLayers(counts)
}

func changeReviewAllLayersSelected(selected map[changereview.ReviewLayer]bool, layerCounts map[changereview.ReviewLayer]int) bool {
	populated := 0
	for _, layer := range reviewDisplayLayers {
		if layerCounts[layer] > 0 {
			populated++
			if !selected[layer] {
				return false
			}
		}
	}
	return populated > 0
}

func reviewLayerListKey(layers []changereview.ReviewLayer) string {
	parts := make([]string, len(layers))
	for index, layer := range layers {
		parts[index] = string(layer)
	}
	return strings.Join(parts, ":")
}

func reviewLayerSelected(layers []changereview.ReviewLayer, layer changereview.ReviewLayer) bool {
	for _, item := range layers {
		if item == layer {
			return true
		}
	}
	return false
}

func reviewKeyExists(repos []changereview.ReviewRepository, key string) bool {
	for _, repo := range repos {
		for _, file := range repo.Files {
			if reviewFileKey(repo.RepositoryID, file) == key {
				return true
			}
		}
	}
	return false
}

type reviewVisibleEntry struct {
	RepoIndex int
	FileIndex int
	RepoID    string
	File      changereview.ReviewFile
	Key       string
}

func (cr *changeReviewState) searchQuery() string {
	return strings.ToLower(strings.TrimSpace(cr.search))
}

func (cr *changeReviewState) fileMatchesSearch(file changereview.ReviewFile, query string) bool {
	return query == "" || strings.Contains(strings.ToLower(file.Path), query)
}

func (cr *changeReviewState) fileVisible(file changereview.ReviewFile, selectedSet map[changereview.ReviewLayer]bool, query string) bool {
	if query != "" {
		if !cr.fileMatchesSearch(file, query) {
			return false
		}
	} else if !selectedSet[reviewFilePrimaryLayer(file)] {
		return false
	}
	if cr.showUnviewedOnly && file.Viewed {
		return false
	}
	return true
}

func (cr *changeReviewState) visibleEntries() []reviewVisibleEntry {
	if len(cr.repos) == 0 {
		return nil
	}
	query := cr.searchQuery()
	selectedSet := map[changereview.ReviewLayer]bool{}
	for _, layer := range cr.selectedLayers {
		selectedSet[layer] = true
	}
	var entries []reviewVisibleEntry
	for _, layer := range reviewDisplayLayers {
		if query == "" && !selectedSet[layer] {
			continue
		}
		for repoIndex := range cr.repos {
			repo := &cr.repos[repoIndex]
			for fileIndex := range repo.Files {
				file := &repo.Files[fileIndex]
				if reviewFilePrimaryLayer(*file) != layer {
					continue
				}
				if !cr.fileVisible(*file, selectedSet, query) {
					continue
				}
				entries = append(entries, reviewVisibleEntry{
					RepoIndex: repoIndex, FileIndex: fileIndex, RepoID: repo.RepositoryID,
					File: *file, Key: reviewFileKey(repo.RepositoryID, *file),
				})
			}
		}
	}
	return entries
}

func (cr *changeReviewState) currentSelection() (int, int, bool) {
	entries := cr.visibleEntries()
	if len(entries) == 0 {
		return 0, 0, false
	}
	for _, entry := range entries {
		if cr.selected != "" && cr.selected == entry.Key {
			return entry.RepoIndex, entry.FileIndex, true
		}
	}
	return entries[0].RepoIndex, entries[0].FileIndex, true
}

func (cr *changeReviewState) resetNavigationObservation() {
	cr.navObservedTopKey = ""
	cr.navObservedOffset = 0
	cr.hasNavObservedOffset = false
}

func (cr *changeReviewState) clearNavigationPin() {
	cr.navTargetKey = ""
	cr.resetNavigationObservation()
}

// navigationOffsetMovement classifies a list offset relative to the last
// observed navigation offset. "Away" means the offset moved contrary to the
// direction needed to reach navTargetKey (a manual scroll); "toward" means it
// moved closer and should become the new baseline. Small movement within the
// tolerance leaves the baseline fixed so gradual manual scrolling accumulates.
func (cr *changeReviewState) navigationOffsetMovement(observedTopKey string, offset float32) (away, toward bool) {
	if !cr.hasNavObservedOffset || cr.navTargetKey == "" {
		return false, false
	}
	targetIndex, okTarget := cr.diffPlan.fileIndex[cr.navTargetKey]
	observedIndex, okObserved := cr.diffPlan.fileIndex[observedTopKey]
	if !okTarget || !okObserved {
		return false, false
	}
	const tolerance = float32(0.5)
	if targetIndex > observedIndex {
		if offset > cr.navObservedOffset+tolerance {
			return true, false
		}
		return false, offset < cr.navObservedOffset-tolerance
	}
	if targetIndex < observedIndex {
		if offset < cr.navObservedOffset-tolerance {
			return true, false
		}
		return false, offset > cr.navObservedOffset+tolerance
	}
	return false, false
}

func (cr *changeReviewState) setSelectedFileKey(key string) {
	cr.selected = key
	cr.pinnedFileKey = key
	cr.navTargetKey = key
	cr.resetNavigationObservation()
}

func (cr *changeReviewState) pinnedSelection() (int, int, bool) {
	entries := cr.visibleEntries()
	if len(entries) == 0 {
		return 0, 0, false
	}
	for _, wanted := range []string{cr.pinnedFileKey, cr.selected} {
		if wanted == "" {
			continue
		}
		for _, entry := range entries {
			if entry.Key == wanted {
				return entry.RepoIndex, entry.FileIndex, true
			}
		}
	}
	return entries[0].RepoIndex, entries[0].FileIndex, true
}

func (cr *changeReviewState) selectedRepositoryIndex() int {
	if repoIndex, _, ok := cr.currentSelection(); ok {
		return repoIndex
	}
	if len(cr.repos) == 1 {
		return 0
	}
	return -1
}

func (cr *changeReviewState) hasFiles() bool {
	for _, repo := range cr.repos {
		if len(repo.Files) > 0 {
			return true
		}
	}
	return false
}

func (cr *changeReviewState) allRepositoriesEmpty() bool {
	if len(cr.repos) == 0 {
		return false
	}
	for _, repo := range cr.repos {
		if len(repo.Files) > 0 {
			return false
		}
	}
	return true
}

func (cr *changeReviewState) anyComparisonError() bool {
	for _, repo := range cr.repos {
		if repo.ComparisonError != nil && *repo.ComparisonError != "" {
			return true
		}
	}
	return false
}

func (cr *changeReviewState) visibleFileCount() int {
	return len(cr.visibleEntries())
}

func reviewViewedProgress(repos []changereview.ReviewRepository) (viewed, total int) {
	for _, repo := range repos {
		for _, file := range repo.Files {
			total++
			if file.Viewed {
				viewed++
			}
		}
	}
	return viewed, total
}

// ---- Lifecycle -------------------------------------------------------------

func (s *appState) resetChangeReviewState() {
	cr := &s.changeReview
	if cr.discoveryCancel != nil {
		cr.discoveryCancel()
	}
	s.changeReview = changeReviewState{
		visit:            cr.visit + 1,
		discoveryGen:     cr.discoveryGen + 1,
		reloadGen:        cr.reloadGen + 1,
		expandedLayers:   map[changereview.ReviewLayer]bool{},
		collapsedFolders: map[string]bool{},
		collapsedLocal:   map[string]bool{},
		viewedBusy:       map[string]bool{},
		fullContextOn:    map[string]bool{},
		fullDiff:         map[string]*changeReviewFullDiff{},
		largeRevealed:    map[string]bool{},
		diffCache:        map[string]*reviewDiffCacheEntry{},
	}
}

func (cr *changeReviewState) invalidateDiffPlan() {
	cr.diffPlan.valid = false
	cr.diffPlan.staleHeights = true
}

// activeReviewPanel returns the review panel that currently receives actions.
// Standalone Pull Request review embeds the same panel state as Change Review
// and is only active while the Pull Requests destination is shown; leaving that
// destination must never route workspace Change Review actions to the hidden PR
// panel.
func (s *appState) activeReviewPanel() *changeReviewState {
	if s.showPullRequests && s.pullRequests.review.open {
		return &s.pullRequests.review.panel
	}
	return &s.changeReview
}

func (s *appState) invalidateChangeReviewDiffPlan(window *gui.Window) {
	s.changeReview.invalidateDiffPlan()
	if window != nil {
		window.InvalidateLayout()
	}
}

func (s *appState) leaveChangeReview(window *gui.Window) {
	hadDialog := s.changeReview.rulesModalOpen || (s.changeReview.ruleEditor != nil && s.changeReview.ruleEditor.open)
	if s.work.ActiveTab == "changeReview" {
		s.setTicketWorkActiveTab("terminal")
	}
	s.resetChangeReviewState()
	if hadDialog && window != nil && window.DialogIsVisible() {
		window.DialogDismiss()
	}
}

func (s *appState) startChangeReviewVisit(window *gui.Window) {
	if s.work.ActiveTab != "changeReview" || s.work.WorkspaceID == "" || s.work.TicketName == "" {
		return
	}
	s.resetChangeReviewState()
	cr := &s.changeReview
	cr.visible = true
	cr.loading = true
	cr.summary = "Loading changes…"
	visit := cr.visit
	workGen := s.work.generation
	workspaceID := s.work.WorkspaceID
	ticketFilename := s.work.TicketName
	dbPath := s.dataPath
	appData := filepath.Dir(dbPath)
	go func() {
		snapshot, loadErr := changereview.LoadChangeReviewWithSnapshot(dbPath, appData, workspaceID, ticketFilename)
		window.QueueCommand(func(w *gui.Window) {
			defer w.InvalidateLayout()
			current := gui.State[appState](w)
			if current.work.generation != workGen || current.changeReview.visit != visit ||
				!current.changeReview.visible || current.work.WorkspaceID != workspaceID ||
				current.work.TicketName != ticketFilename {
				return
			}
			c := &current.changeReview
			c.loading = false
			c.loaded = true
			if loadErr != nil {
				message := "Could not load changes: " + loadErr.Error()
				c.err = errors.New(message)
				c.summary = message
				return
			}
			c.err = nil
			current.applyChangeReviewSnapshot(snapshot)
			current.maybeAutoDiscoverChangeReview(w)
		})
	}()
}

func (s *appState) applyChangeReviewSnapshot(snapshot changereview.ChangeReviewSnapshot) {
	cr := &s.changeReview
	cr.rulesReady = true
	cr.rules = snapshot.Rules
	if snapshot.RulesErr != nil {
		cr.rulesError = "Could not load rules: " + snapshot.RulesErr.Error()
	} else {
		cr.rulesError = ""
	}
	cr.pathRules = snapshot.PathRules
	if snapshot.PathRulesErr != nil {
		cr.pathRulesError = "Could not load path rules: " + snapshot.PathRulesErr.Error()
	} else {
		cr.pathRulesError = ""
	}
	s.applyChangeReviewRepositories(snapshot.Repos)
}

func (s *appState) refreshChangeReviewBlocked() bool {
	cr := &s.changeReview
	return cr.refreshing || cr.loading || !cr.visible || cr.rulesBusy || cr.ruleBusy || cr.overrideBusy
}

func (s *appState) refreshChangeReview(window *gui.Window) {
	cr := &s.changeReview
	if s.refreshChangeReviewBlocked() {
		return
	}
	workspaceID, ticketFilename := s.work.WorkspaceID, s.work.TicketName
	if workspaceID == "" || ticketFilename == "" {
		return
	}
	cr.refreshing = true
	cr.refreshError = ""
	cr.actionError = ""
	cr.reloadGen++
	reloadGen := cr.reloadGen
	visit := cr.visit
	workGen := s.work.generation
	dbPath := s.dataPath
	appData := filepath.Dir(dbPath)
	go func() {
		snapshot, loadErr := changereview.LoadChangeReviewWithSnapshot(dbPath, appData, workspaceID, ticketFilename)
		window.QueueCommand(func(w *gui.Window) {
			defer w.InvalidateLayout()
			current := gui.State[appState](w)
			c := &current.changeReview
			if current.work.generation != workGen || c.visit != visit || !c.visible ||
				current.work.WorkspaceID != workspaceID || current.work.TicketName != ticketFilename {
				return
			}
			if c.reloadGen != reloadGen {
				c.refreshing = false
				return
			}
			c.refreshing = false
			if loadErr != nil {
				c.refreshError = "Could not refresh changes: " + loadErr.Error()
				return
			}
			c.refreshError = ""
			current.applyChangeReviewSnapshot(snapshot)
			current.changeReview.actionNotice = "Review refreshed."
		})
	}()
}

func (s *appState) applyChangeReviewRepositories(repos []changereview.ReviewRepository) {
	s.applyReviewRepositoriesToPanel(&s.changeReview, repos)
}

// applyReviewRepositoriesToPanel installs loaded repositories in either the
// main Change Review panel or the read-only Pull Request panel, refreshing the
// summary, line totals, caches, selection and layer defaults.
func (s *appState) applyReviewRepositoriesToPanel(cr *changeReviewState, repos []changereview.ReviewRepository) {
	cr.repos = repos
	cr.err = nil
	total := 0
	for _, repo := range repos {
		total += len(repo.Files)
	}
	repoWord := "repositories"
	if len(repos) == 1 {
		repoWord = "repository"
	}
	fileWord := "files"
	if total == 1 {
		fileWord = "file"
	}
	cr.fullDiff = map[string]*changeReviewFullDiff{}
	cr.fullContextOn = map[string]bool{}
	if cr.largeRevealed == nil {
		cr.largeRevealed = map[string]bool{}
	}
	cr.diffCache = map[string]*reviewDiffCacheEntry{}
	cr.diffPlan = reviewDiffPlan{staleHeights: true}
	summary := fmt.Sprintf("%d %s · %d %s changed", len(repos), repoWord, total, fileWord)
	if hasStats, additions, deletions := reviewPanelLineTotals(cr); hasStats {
		summary += " · " + reviewLineCountsText(additions, deletions)
	}
	cr.summary = summary
	if cr.selected != "" && !reviewKeyExists(repos, cr.selected) {
		cr.setSelectedFileKey("")
	}
	cr.pinnedFileKey = cr.selected
	cr.clearNavigationPin()
	cr.viewedError = ""
	cr.refreshError = ""
	cr.syncLayers()
}

func (cr *changeReviewState) syncLayers() {
	counts := reviewLayerCounts(cr.repos)
	effective := changeReviewEffectiveLayers(cr.selectedLayers, counts)
	key := reviewLayerListKey(effective)
	if key != cr.lastSelectionKey {
		cr.lastSelectionKey = key
		expanded := map[changereview.ReviewLayer]bool{}
		for _, layer := range effective {
			expanded[layer] = true
		}
		cr.expandedLayers = expanded
	}
	cr.selectedLayers = effective
}

func (s *appState) maybeAutoDiscoverChangeReview(window *gui.Window) {
	cr := &s.changeReview
	workspaceID := s.work.WorkspaceID
	if !cr.visible || !cr.rulesReady || cr.rulesError != "" || cr.rules != nil {
		return
	}
	if workspaceID == "" || cr.autoDiscoveryWorkspace == workspaceID {
		return
	}
	cr.autoDiscoveryWorkspace = workspaceID
	s.discoverChangeReviewRules(window)
}

func (s *appState) discoverChangeReviewRules(window *gui.Window) {
	cr := &s.changeReview
	if cr.rulesBusy {
		return
	}
	workspaceID := s.work.WorkspaceID
	if workspaceID == "" {
		cr.rulesActionError = "Could not discover rules: Select a Workspace first."
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	cr.discoveryGen++
	generation := cr.discoveryGen
	visit := cr.visit
	workGen := s.work.generation
	cr.rulesBusy = true
	cr.discoveryCanceling = false
	cr.discoveredNotice = ""
	cr.rulesActionError = ""
	cr.discoveryWarning = ""
	cr.discoveryCancel = cancel
	dbPath := s.dataPath
	ticketRoot := s.ticketRoot
	appData := filepath.Dir(dbPath)
	go func() {
		result, err := changereview.DiscoverChangeReviewRules(ctx, dbPath, ticketRoot, appData, workspaceID)
		window.QueueCommand(func(w *gui.Window) {
			defer w.InvalidateLayout()
			current := gui.State[appState](w)
			c := &current.changeReview
			if current.work.generation != workGen || c.visit != visit ||
				c.discoveryGen != generation || !c.visible {
				return
			}
			c.rulesBusy = false
			c.discoveryCanceling = false
			c.discoveryCancel = nil
			if err != nil {
				if errors.Is(err, context.Canceled) || ctx.Err() != nil {
					c.discoveredNotice = "Rule discovery canceled. Saved rules were not changed."
					return
				}
				c.rulesActionError = "Could not discover rules: " + err.Error()
				return
			}
			c.discoveryWarning = ""
			if result.Warning != nil {
				c.discoveryWarning = *result.Warning
			}
			c.rulesCandidate = &changeReviewRulesCandidate{
				workspaceID: workspaceID, proposal: result, visit: visit,
			}
			c.discoveredNotice = "Proposed rules are ready to review."
		})
	}()
}

func (s *appState) cancelChangeReviewDiscovery(window *gui.Window) {
	cr := &s.changeReview
	if !cr.rulesBusy || cr.discoveryCancel == nil || cr.discoveryCanceling {
		return
	}
	cr.discoveryCanceling = true
	cr.discoveryCancel()
	if window != nil {
		window.InvalidateLayout()
	}
}

func (s *appState) openChangeReviewRulesModal(window *gui.Window) {
	cr := &s.changeReview
	if cr.rulesCandidate == nil || cr.rulesBusy {
		return
	}
	cr.rulesModalOpen = true
	openAppModal(window, appModalOptions{
		ID: "change-review-rules-modal", Size: appModalSizeLarge,
		OnCancel: func(win *gui.Window) {
			gui.State[appState](win).closeChangeReviewRulesModal(win)
		},
	}, changeReviewRulesModalConfig)
}

func (s *appState) closeChangeReviewRulesModal(window *gui.Window) {
	cr := &s.changeReview
	if cr.rulesBusy {
		return
	}
	cr.rulesModalOpen = false
	cr.rulesCandidate = nil
	cr.discoveredNotice = ""
	if window != nil && window.DialogIsVisible() {
		window.DialogDismiss()
		window.InvalidateLayout()
	}
}

func (s *appState) discardChangeReviewRulesCandidate(window *gui.Window) {
	cr := &s.changeReview
	if cr.rulesBusy {
		return
	}
	cr.rulesCandidate = nil
	cr.rulesModalOpen = false
	cr.discoveredNotice = ""
	cr.discoveryWarning = ""
	if window != nil {
		window.InvalidateLayout()
	}
}

func (s *appState) acceptChangeReviewRules(window *gui.Window) {
	cr := &s.changeReview
	candidate := cr.rulesCandidate
	if candidate == nil || cr.rulesBusy {
		return
	}
	workspaceID := s.work.WorkspaceID
	if candidate.workspaceID != workspaceID || candidate.visit != cr.visit {
		cr.rulesCandidate = nil
		cr.rulesActionError = "Workspace changed; discover rules again before accepting."
		if window != nil && window.DialogIsVisible() {
			window.DialogDismiss()
		}
		window.InvalidateLayout()
		return
	}
	cr.rulesBusy = true
	cr.rulesActionError = ""
	visit := cr.visit
	workGen := s.work.generation
	ticketFilename := s.work.TicketName
	dbPath := s.dataPath
	appData := filepath.Dir(dbPath)
	cr.reloadGen++
	reloadGen := cr.reloadGen
	proposal := candidate.proposal
	go func() {
		err := changereview.AcceptChangeReviewRules(dbPath, appData, workspaceID, proposal.SchemaVersion, proposal.WorkspaceRules)
		if err != nil {
			window.QueueCommand(func(w *gui.Window) {
				defer w.InvalidateLayout()
				current := gui.State[appState](w)
				c := &current.changeReview
				if current.work.generation != workGen || c.visit != visit || c.reloadGen != reloadGen {
					return
				}
				if c.rulesCandidate == candidate {
					c.rulesBusy = false
					c.rulesActionError = "Could not save rules: " + err.Error()
				}
			})
			return
		}
		repos, reloadErr := changereview.LoadChangeReview(dbPath, appData, workspaceID, ticketFilename)
		window.QueueCommand(func(w *gui.Window) {
			defer w.InvalidateLayout()
			current := gui.State[appState](w)
			c := &current.changeReview
			if current.work.generation != workGen || c.visit != visit || c.reloadGen != reloadGen {
				return
			}
			c.rulesBusy = false
			if c.rulesCandidate == candidate {
				c.rulesCandidate = nil
				c.rulesModalOpen = false
				c.discoveredNotice = ""
				if w.DialogIsVisible() {
					w.DialogDismiss()
				}
			}
			if current.work.WorkspaceID == workspaceID {
				c.rules = &changereview.StoredRules{
					SchemaVersion:  proposal.SchemaVersion,
					WorkspaceID:    workspaceID,
					WorkspaceRules: append([]changereview.WorkspaceRule(nil), proposal.WorkspaceRules...),
				}
				c.rulesError = ""
			}
			if reloadErr != nil {
				c.rulesError = "Rules were saved, but the current review could not be refreshed: " + reloadErr.Error()
				return
			}
			current.applyChangeReviewRepositories(repos)
		})
	}()
}

func (s *appState) applyChangeReviewOverrideRecorded(window *gui.Window, repoID, path, scope string, category *changereview.ReviewLayer, undo *changeReviewRuleUndo) {
	cr := &s.changeReview
	if cr.overrideBusy {
		return
	}
	workspaceID, ticketFilename := s.work.WorkspaceID, s.work.TicketName
	if workspaceID == "" || ticketFilename == "" {
		cr.overrideError = "Could not update category override: Select a ticket before changing category overrides."
		return
	}
	cr.overrideBusy = true
	cr.overrideError = ""
	visit := cr.visit
	workGen := s.work.generation
	dbPath := s.dataPath
	appData := filepath.Dir(dbPath)
	cr.reloadGen++
	reloadGen := cr.reloadGen
	go func() {
		_, err := changereview.OverrideSetForWorkspace(dbPath, appData, workspaceID, repoID, path, scope, category)
		var repos []changereview.ReviewRepository
		if err == nil {
			repos, err = changereview.LoadChangeReview(dbPath, appData, workspaceID, ticketFilename)
		}
		window.QueueCommand(func(w *gui.Window) {
			defer w.InvalidateLayout()
			current := gui.State[appState](w)
			c := &current.changeReview
			if current.work.generation != workGen || c.visit != visit || c.reloadGen != reloadGen {
				return
			}
			c.overrideBusy = false
			if err != nil {
				c.overrideError = "Could not update category override: " + err.Error()
				return
			}
			if current.work.WorkspaceID != workspaceID || current.work.TicketName != ticketFilename {
				return
			}
			c.overrideError = ""
			if undo != nil {
				c.ruleUndo = undo
				c.ruleNotice = "Path override removed."
				if category != nil {
					c.ruleNotice = "Path override restored."
				}
				c.actionError = ""
			}
			current.applyChangeReviewRepositories(repos)
		})
	}()
}

func (s *appState) toggleChangeReviewViewed(window *gui.Window, repoID, path string, next bool) {
	cr := s.activeReviewPanel()
	if cr.readOnly {
		found := false
		for repoIndex := range cr.repos {
			if cr.repos[repoIndex].RepositoryID != repoID {
				continue
			}
			for fileIndex := range cr.repos[repoIndex].Files {
				if cr.repos[repoIndex].Files[fileIndex].Path == path {
					cr.repos[repoIndex].Files[fileIndex].Viewed = next
					found = true
				}
			}
		}
		if !found {
			return
		}
		cr.viewedError = ""
		cr.invalidateDiffPlan()
		if window != nil {
			window.InvalidateLayout()
		}
		return
	}
	if cr.viewedBusy == nil {
		cr.viewedBusy = map[string]bool{}
	}
	busyKey := repoID + "\x00" + path
	if cr.viewedBusy[busyKey] {
		return
	}
	workspaceID, ticketFilename := s.work.WorkspaceID, s.work.TicketName
	if workspaceID == "" || ticketFilename == "" {
		cr.viewedError = "Could not save viewed state: Select a ticket before reviewing files."
		return
	}
	repoIndex := -1
	previous := false
	for index := range cr.repos {
		if cr.repos[index].RepositoryID != repoID {
			continue
		}
		repoIndex = index
		for _, file := range cr.repos[index].Files {
			if file.Path == path {
				previous = file.Viewed
				break
			}
		}
		break
	}
	if repoIndex < 0 {
		return
	}
	cr.viewedBusy[busyKey] = true
	cr.viewedError = ""
	for index := range cr.repos[repoIndex].Files {
		if cr.repos[repoIndex].Files[index].Path == path {
			cr.repos[repoIndex].Files[index].Viewed = next
		}
	}
	s.invalidateChangeReviewDiffPlan(window)
	visit := cr.visit
	workGen := s.work.generation
	dbPath := s.dataPath
	appData := filepath.Dir(dbPath)
	go func() {
		result, err := changereview.SetTicketFileViewed(dbPath, appData, workspaceID, ticketFilename, repoID, path, next)
		window.QueueCommand(func(w *gui.Window) {
			defer w.InvalidateLayout()
			current := gui.State[appState](w)
			c := &current.changeReview
			if current.work.generation != workGen || c.visit != visit {
				return
			}
			delete(c.viewedBusy, busyKey)
			index := -1
			for i := range c.repos {
				if c.repos[i].RepositoryID == repoID {
					index = i
					break
				}
			}
			if index < 0 {
				return
			}
			if err != nil {
				for fi := range c.repos[index].Files {
					if c.repos[index].Files[fi].Path == path {
						c.repos[index].Files[fi].Viewed = previous
					}
				}
				c.viewedError = "Could not save viewed state: " + err.Error()
				current.invalidateChangeReviewDiffPlan(w)
				return
			}
			viewedSet := map[string]bool{}
			for _, item := range result.ViewedFiles {
				viewedSet[item] = true
			}
			viewedChanged := false
			for fi := range c.repos[index].Files {
				nextViewed := viewedSet[c.repos[index].Files[fi].Path]
				if c.repos[index].Files[fi].Viewed != nextViewed {
					viewedChanged = true
				}
				c.repos[index].Files[fi].Viewed = nextViewed
			}
			c.viewedError = ""
			if viewedChanged {
				current.invalidateChangeReviewDiffPlan(w)
			}
		})
	}()
}

func findReviewFile(cr *changeReviewState, repoID, path string) (*changereview.ReviewRepository, *changereview.ReviewFile, bool) {
	for repoIndex := range cr.repos {
		repo := &cr.repos[repoIndex]
		if repo.RepositoryID != repoID {
			continue
		}
		for fileIndex := range repo.Files {
			if repo.Files[fileIndex].Path == path {
				return repo, &repo.Files[fileIndex], true
			}
		}
		return repo, nil, false
	}
	return nil, nil, false
}

func findReviewFileBySource(cr *changeReviewState, repoID, path, source string) (*changereview.ReviewRepository, *changereview.ReviewFile, bool) {
	for repoIndex := range cr.repos {
		repo := &cr.repos[repoIndex]
		if repo.RepositoryID != repoID {
			continue
		}
		for fileIndex := range repo.Files {
			file := &repo.Files[fileIndex]
			if file.Path == path && reviewFileSource(*file) == source {
				return repo, file, true
			}
		}
		return repo, nil, false
	}
	return nil, nil, false
}

func (s *appState) loadChangeReviewFullDiff(window *gui.Window, repoID, path, source string) {
	cr := s.activeReviewPanel()
	if cr.readOnly {
		if !cr.visible || cr.loading || !cr.loaded || !s.pullRequests.review.open ||
			cr.prGeneration != s.pullRequests.review.generation {
			return
		}
	} else if !cr.visible || cr.loading || !cr.loaded || s.work.ActiveTab != "changeReview" {
		return
	}
	repo, file, ok := findReviewFileBySource(cr, repoID, path, source)
	if !ok || !reviewFileCanShowFullContext(*file) {
		return
	}
	key := reviewFileKey(repo.RepositoryID, *file)
	if _, exists := cr.fullDiff[key]; exists {
		return
	}
	if cr.fullDiff == nil {
		cr.fullDiff = map[string]*changeReviewFullDiff{}
	}
	entry := &changeReviewFullDiff{loading: true}
	cr.fullDiff[key] = entry
	visit := cr.visit
	oldPath := file.OldPath
	if cr.readOnly {
		generation := cr.prGeneration
		root, base, head := cr.fullDiffRoot, cr.fullDiffBase, cr.fullDiffHead
		prPath := path
		go func() {
			text, err := fullDiffForPullRequest(root, base, head, prPath)
			window.QueueCommand(func(w *gui.Window) {
				defer w.InvalidateLayout()
				current := gui.State[appState](w)
				r := &current.pullRequests.review
				if !r.open || r.generation != generation {
					return
				}
				c := &r.panel
				if c.visit != visit || c.fullDiff[key] != entry {
					return
				}
				entry.loading = false
				entry.loaded = true
				entry.text = text
				entry.err = err
				c.invalidateDiffPlan()
			})
		}()
		return
	}
	workGen := s.work.generation
	workspaceID, ticketFilename := s.work.WorkspaceID, s.work.TicketName
	dbPath := s.dataPath
	appData := filepath.Dir(dbPath)
	go func() {
		text, err := changereview.FullDiffForTicket(dbPath, appData, workspaceID, ticketFilename, repoID, path, oldPath, source)
		window.QueueCommand(func(w *gui.Window) {
			defer w.InvalidateLayout()
			current := gui.State[appState](w)
			c := &current.changeReview
			if current.work.generation != workGen || c.visit != visit {
				return
			}
			if c.fullDiff[key] != entry {
				return
			}
			entry.loading = false
			entry.loaded = true
			entry.text = text
			entry.err = err
			current.invalidateChangeReviewDiffPlan(w)
		})
	}()
}

func (s *appState) toggleChangeReviewFullContext(window *gui.Window, repoID, path, source string) {
	cr := s.activeReviewPanel()
	key := repoID + "\x00" + source + "\x00" + path
	if cr.fullContextOn == nil {
		cr.fullContextOn = map[string]bool{}
	}
	if cr.fullContextOn[key] {
		delete(cr.fullContextOn, key)
		cr.invalidateDiffPlan()
		if window != nil {
			window.InvalidateLayout()
		}
		return
	}
	cr.fullContextOn[key] = true
	if cr.largeRevealed == nil {
		cr.largeRevealed = map[string]bool{}
	}
	cr.largeRevealed[key] = true
	cr.invalidateDiffPlan()
	if window != nil {
		window.InvalidateLayout()
	}
	s.loadChangeReviewFullDiff(window, repoID, path, source)
}

func (s *appState) revealChangeReviewLargeFile(window *gui.Window, key string) {
	cr := s.activeReviewPanel()
	if cr.largeRevealed == nil {
		cr.largeRevealed = map[string]bool{}
	}
	cr.largeRevealed[key] = true
	cr.invalidateDiffPlan()
	if window != nil {
		window.InvalidateLayout()
	}
}

func (s *appState) scrollChangeReviewToFile(window *gui.Window, key string) {
	if window == nil || key == "" {
		return
	}
	cr := s.activeReviewPanel()
	s.ensureReviewDiffPlan(cr)
	index, ok := cr.diffPlan.fileIndex[key]
	if !ok {
		return
	}
	ids := window.ResolveID("change-review-diff-scroll")
	if len(ids) == 0 {
		return
	}
	window.ScrollToIndex(ids[0], index)
	window.InvalidateLayout()
}

func (s *appState) selectChangeReviewFile(window *gui.Window, repoID string, file changereview.ReviewFile) {
	cr := s.activeReviewPanel()
	key := reviewFileKey(repoID, file)
	cr.setSelectedFileKey(key)
	cr.viewedError = ""
	cr.actionError = ""
	s.scrollChangeReviewToFile(window, key)
}

func (s *appState) selectChangeReviewEntry(window *gui.Window, key string) {
	cr := s.activeReviewPanel()
	cr.setSelectedFileKey(key)
	cr.viewedError = ""
	cr.actionError = ""
	s.scrollChangeReviewToFile(window, key)
}

func (s *appState) stepChangeReviewFile(window *gui.Window, delta int, unviewedOnly bool) {
	cr := s.activeReviewPanel()
	entries := cr.visibleEntries()
	if len(entries) == 0 {
		return
	}
	if delta >= 0 {
		delta = 1
	} else {
		delta = -1
	}
	current := -1
	for index, entry := range entries {
		if entry.Key == cr.selected {
			current = index
			break
		}
	}
	start := 0
	if current >= 0 {
		start = current + delta
	} else if delta < 0 {
		start = len(entries) - 1
	}
	for offset := 0; offset < len(entries); offset++ {
		index := ((start+delta*offset)%len(entries) + len(entries)) % len(entries)
		if unviewedOnly && entries[index].File.Viewed {
			continue
		}
		s.selectChangeReviewEntry(window, entries[index].Key)
		return
	}
	if unviewedOnly {
		cr.actionNotice = "All visible files are viewed."
	}
}

func (s *appState) selectChangeReviewLayer(window *gui.Window, layer changereview.ReviewLayer, shift bool) {
	cr := s.activeReviewPanel()
	counts := reviewLayerCounts(cr.repos)
	if counts[layer] <= 0 {
		return
	}
	current := cr.selectedLayers
	var next []changereview.ReviewLayer
	if !shift {
		next = []changereview.ReviewLayer{layer}
	} else if reviewLayerSelected(current, layer) {
		if len(current) > 1 {
			for _, item := range current {
				if item != layer {
					next = append(next, item)
				}
			}
		} else {
			next = append(next, current...)
		}
	} else {
		next = append(next, current...)
		next = append(next, layer)
	}
	key := reviewLayerListKey(next)
	if key == reviewLayerListKey(current) {
		return
	}
	cr.selectedLayers = next
	cr.lastSelectionKey = key
	expanded := map[changereview.ReviewLayer]bool{}
	for _, item := range next {
		expanded[item] = true
	}
	cr.expandedLayers = expanded
	cr.invalidateDiffPlan()
}

func (s *appState) selectChangeReviewAllLayers(window *gui.Window) {
	cr := s.activeReviewPanel()
	counts := reviewLayerCounts(cr.repos)
	next := changeReviewDefaultLayers(counts)
	if len(next) == 0 {
		return
	}
	key := reviewLayerListKey(next)
	cr.selectedLayers = next
	cr.lastSelectionKey = key
	expanded := map[changereview.ReviewLayer]bool{}
	for _, item := range next {
		expanded[item] = true
	}
	cr.expandedLayers = expanded
	cr.invalidateDiffPlan()
}

func (s *appState) toggleChangeReviewLayerExpanded(layer changereview.ReviewLayer) {
	cr := s.activeReviewPanel()
	if cr.expandedLayers == nil {
		cr.expandedLayers = map[changereview.ReviewLayer]bool{}
	}
	cr.expandedLayers[layer] = !cr.expandedLayers[layer]
}

// ---- Custom rule editor actions -------------------------------------------

func reviewRuleID() string {
	return fmt.Sprintf("rule-%d", time.Now().UnixNano())
}

func reviewRulePatternForTarget(path, scope string) string {
	var builder strings.Builder
	for _, character := range path {
		switch character {
		case '*', '?', '[', ']', '{', '}', '\\':
			builder.WriteByte('\\')
		}
		builder.WriteRune(character)
	}
	if scope == "directory" {
		builder.WriteString("/**")
	}
	return builder.String()
}

func reviewRepositoryLabel(cr *changeReviewState, repoID string) string {
	if repoID == "" {
		return "All repositories"
	}
	for _, repo := range cr.repos {
		if repo.RepositoryID == repoID {
			return repo.Name
		}
	}
	return repoID
}

func (s *appState) openChangeReviewRuleEditor(window *gui.Window, repoID, path, scope string, category changereview.ReviewLayer) {
	cr := &s.changeReview
	if cr.ruleBusy {
		return
	}
	cr.ruleError = ""
	cr.actionError = ""
	editor := &changeReviewRuleEditor{
		open: true, repoID: repoID, repoName: reviewRepositoryLabel(cr, repoID),
		targetPath: path, scope: scope, category: category,
		pattern:   reviewRulePatternForTarget(path, scope),
		rationale: "",
	}
	cr.ruleEditor = editor
	openInputModal(window, appModalOptions{
		ID: "change-review-rule-modal", Size: appModalSizeLarge,
		OnCancel: func(win *gui.Window) {
			gui.State[appState](win).closeChangeReviewRuleEditor(win)
		},
	}, changeReviewRuleModalConfig)
}

func (s *appState) editChangeReviewPathRule(window *gui.Window, ruleID string) {
	cr := &s.changeReview
	if cr.ruleBusy {
		return
	}
	for _, rule := range cr.pathRules {
		if rule.ID != ruleID {
			continue
		}
		cr.ruleError = ""
		cr.actionError = ""
		editor := &changeReviewRuleEditor{
			open: true, editingID: rule.ID, repoID: rule.RepositoryID,
			repoName: reviewRepositoryLabel(cr, rule.RepositoryID),
			category: rule.CategoryID, pattern: rule.Pattern, rationale: rule.Rationale,
		}
		cr.ruleEditor = editor
		openInputModal(window, appModalOptions{
			ID: "change-review-rule-modal", Size: appModalSizeLarge,
			OnCancel: func(win *gui.Window) {
				gui.State[appState](win).closeChangeReviewRuleEditor(win)
			},
		}, changeReviewRuleModalConfig)
		return
	}
}

func (s *appState) closeChangeReviewRuleEditor(window *gui.Window) {
	cr := &s.changeReview
	if cr.ruleBusy {
		return
	}
	cr.ruleEditor = nil
	cr.ruleError = ""
	if window != nil && window.DialogIsVisible() {
		window.DialogDismiss()
		window.InvalidateLayout()
	}
}

func (s *appState) applyChangeReviewPathRules(window *gui.Window, rules []changereview.PathPatternRule, notice string, undo *changeReviewRuleUndo, revealRepoID, revealPath string) {
	cr := &s.changeReview
	workspaceID, ticketFilename := s.work.WorkspaceID, s.work.TicketName
	if workspaceID == "" || ticketFilename == "" {
		cr.ruleError = "Could not save path rule: Select a ticket first."
		return
	}
	cr.ruleBusy = true
	cr.ruleError = ""
	visit := cr.visit
	workGen := s.work.generation
	dbPath := s.dataPath
	appData := filepath.Dir(dbPath)
	cr.reloadGen++
	reloadGen := cr.reloadGen
	go func() {
		saveErr := changereview.SaveWorkspacePathRules(dbPath, appData, workspaceID, rules)
		var repos []changereview.ReviewRepository
		var reloadErr error
		if saveErr == nil {
			repos, reloadErr = changereview.LoadChangeReview(dbPath, appData, workspaceID, ticketFilename)
		}
		window.QueueCommand(func(w *gui.Window) {
			defer w.InvalidateLayout()
			current := gui.State[appState](w)
			c := &current.changeReview
			if current.work.generation != workGen || c.visit != visit || c.reloadGen != reloadGen {
				return
			}
			c.ruleBusy = false
			if saveErr != nil {
				if c.ruleEditor != nil && c.ruleEditor.open {
					c.ruleEditor.errorText = "Could not save rule: " + saveErr.Error()
				} else {
					c.ruleError = "Could not save rule: " + saveErr.Error()
				}
				return
			}
			if current.work.WorkspaceID != workspaceID || current.work.TicketName != ticketFilename {
				return
			}
			c.pathRules = append([]changereview.PathPatternRule(nil), rules...)
			c.pathRulesError = ""
			c.ruleEditor = nil
			c.ruleUndo = undo
			c.ruleNotice = notice
			c.ruleError = ""
			c.actionError = ""
			if w.DialogIsVisible() {
				w.DialogDismiss()
			}
			if reloadErr != nil {
				c.ruleError = "Rule was saved, but the current review could not be refreshed: " + reloadErr.Error()
				return
			}
			current.applyChangeReviewRepositories(repos)
			if revealRepoID != "" && revealPath != "" {
				if repo, file, ok := findReviewFile(c, revealRepoID, revealPath); ok {
					c.setSelectedFileKey(reviewFileKey(repo.RepositoryID, *file))
					layer := reviewFilePrimaryLayer(*file)
					if !reviewLayerSelected(c.selectedLayers, layer) {
						c.selectedLayers = append(c.selectedLayers, layer)
						c.lastSelectionKey = reviewLayerListKey(c.selectedLayers)
						if c.expandedLayers == nil {
							c.expandedLayers = map[changereview.ReviewLayer]bool{}
						}
						c.expandedLayers[layer] = true
					}
					if c.showUnviewedOnly && file.Viewed {
						c.showUnviewedOnly = false
					}
				}
			}
		})
	}()
}

func (s *appState) saveChangeReviewPathRule(window *gui.Window) {
	cr := &s.changeReview
	editor := cr.ruleEditor
	if editor == nil || cr.ruleBusy {
		return
	}
	pattern := strings.TrimSpace(editor.pattern)
	if _, err := changereview.CompilePathPattern(pattern); err != nil {
		editor.errorText = err.Error()
		if window != nil {
			window.InvalidateLayout()
		}
		return
	}
	if len(editor.rationale) > changereview.MaxPathRuleRationale {
		editor.errorText = fmt.Sprintf("Reason is longer than %d bytes.", changereview.MaxPathRuleRationale)
		if window != nil {
			window.InvalidateLayout()
		}
		return
	}
	rule := changereview.PathPatternRule{
		ID: editor.editingID, RepositoryID: editor.repoID, Pattern: pattern,
		CategoryID: editor.category, Rationale: strings.TrimSpace(editor.rationale),
	}
	rules := append([]changereview.PathPatternRule(nil), cr.pathRules...)
	var undo *changeReviewRuleUndo
	notice := ""
	if editor.editingID == "" {
		rule.ID = reviewRuleID()
		rules = append([]changereview.PathPatternRule{rule}, rules...)
		undo = &changeReviewRuleUndo{Action: "remove", Rule: rule}
		notice = fmt.Sprintf("Rule added: %s → %s", rule.Pattern, reviewLayerLabel(rule.CategoryID))
	} else {
		index := -1
		for i := range rules {
			if rules[i].ID == editor.editingID {
				index = i
				break
			}
		}
		if index < 0 {
			editor.errorText = "This rule was removed or changed. Close the editor and reopen it."
			if window != nil {
				window.InvalidateLayout()
			}
			return
		}
		previous := rules[index]
		rules[index] = rule
		undo = &changeReviewRuleUndo{Action: "restore", Rule: previous, Index: index}
		notice = fmt.Sprintf("Rule updated: %s → %s", rule.Pattern, reviewLayerLabel(rule.CategoryID))
	}
	revealRepoID, revealPath := editor.repoID, ""
	if revealRepoID == "" && editor.targetPath != "" {
		// Prefer revealing the original target in its own repository.
		for _, repo := range cr.repos {
			if _, _, ok := findReviewFile(cr, repo.RepositoryID, editor.targetPath); ok {
				revealRepoID = repo.RepositoryID
				break
			}
		}
	}
	if editor.targetPath != "" {
		revealPath = editor.targetPath
	}
	if revealRepoID != "" && revealPath != "" {
		if _, _, ok := findReviewFile(cr, revealRepoID, revealPath); !ok {
			revealPath = ""
		}
	}
	s.applyChangeReviewPathRules(window, rules, notice, undo, revealRepoID, revealPath)
}

func (s *appState) removeChangeReviewPathRule(window *gui.Window, ruleID string) {
	cr := &s.changeReview
	if cr.ruleBusy {
		return
	}
	index := -1
	var removed changereview.PathPatternRule
	for i, rule := range cr.pathRules {
		if rule.ID == ruleID {
			index = i
			removed = rule
			break
		}
	}
	if index < 0 {
		return
	}
	rules := make([]changereview.PathPatternRule, 0, len(cr.pathRules)-1)
	rules = append(rules, cr.pathRules[:index]...)
	rules = append(rules, cr.pathRules[index+1:]...)
	undo := &changeReviewRuleUndo{Action: "restore", Rule: removed, Index: index}
	notice := fmt.Sprintf("Rule removed: %s → %s", removed.Pattern, reviewLayerLabel(removed.CategoryID))
	s.applyChangeReviewPathRules(window, rules, notice, undo, "", "")
}

func (s *appState) removeChangeReviewOverride(window *gui.Window, repoID, path, scope string) {
	cr := &s.changeReview
	if cr.overrideBusy {
		return
	}
	var entry *changereview.PathCategoryOverride
	for _, repo := range cr.repos {
		if repo.RepositoryID != repoID {
			continue
		}
		for i := range repo.PathOverrides {
			candidate := repo.PathOverrides[i]
			if candidate.RepositoryID == repoID && candidate.Path == path && candidate.Scope == scope {
				copy := candidate
				entry = &copy
				break
			}
		}
	}
	if entry == nil {
		return
	}
	undo := &changeReviewRuleUndo{Action: "restore-override", Override: *entry}
	s.applyChangeReviewOverrideRecorded(window, repoID, path, scope, nil, undo)
}

func (s *appState) undoChangeReviewRuleAction(window *gui.Window) {
	cr := &s.changeReview
	undo := cr.ruleUndo
	if undo == nil || cr.ruleBusy || cr.overrideBusy {
		return
	}
	switch undo.Action {
	case "restore-override":
		cr.ruleUndo = nil
		cr.ruleNotice = "Path override restored."
		override := undo.Override
		s.applyChangeReviewOverrideRecorded(window, override.RepositoryID, override.Path, override.Scope, &override.CategoryID, nil)
	case "remove":
		rules := make([]changereview.PathPatternRule, 0, len(cr.pathRules))
		for _, rule := range cr.pathRules {
			if rule.ID != undo.Rule.ID {
				rules = append(rules, rule)
			}
		}
		cr.ruleUndo = nil
		s.applyChangeReviewPathRules(window, rules, "Undid rule change.", nil, "", "")
	case "restore":
		rules := append([]changereview.PathPatternRule(nil), cr.pathRules...)
		filtered := rules[:0]
		for _, rule := range rules {
			if rule.ID != undo.Rule.ID {
				filtered = append(filtered, rule)
			}
		}
		rules = filtered
		index := undo.Index
		if index < 0 {
			index = 0
		}
		if index > len(rules) {
			index = len(rules)
		}
		rules = append(rules, changereview.PathPatternRule{})
		copy(rules[index+1:], rules[index:])
		rules[index] = undo.Rule
		cr.ruleUndo = nil
		s.applyChangeReviewPathRules(window, rules, "Undid rule change.", nil, "", "")
	}
}

// ---- Copy and open path actions -------------------------------------------

func (s *appState) copyChangeReviewPath(window *gui.Window, path string) {
	if window == nil {
		return
	}
	window.SetClipboard(path)
	cr := s.activeReviewPanel()
	cr.actionNotice = "Copied path: " + path
	cr.actionError = ""
}

func (s *appState) openChangeReviewPath(window *gui.Window, repoID, path string) {
	cr := s.activeReviewPanel()
	var root string
	for _, repo := range cr.repos {
		if repo.RepositoryID == repoID {
			root = repo.Path
			break
		}
	}
	if root == "" {
		cr.actionError = "Could not open path: repository is unavailable."
		return
	}
	components, ok := changereview.ReviewPathComponents(path)
	if !ok {
		cr.actionError = "Could not open path: invalid repository-relative path."
		return
	}
	target := filepath.Join(root, filepath.Join(components...))
	if !app.PathWithin(target, root) {
		cr.actionError = "Could not open path: target is outside the repository."
		return
	}
	parent := filepath.Dir(target)
	if info, err := os.Stat(parent); err != nil || !info.IsDir() {
		cr.actionError = "Could not open path: the containing folder is unavailable."
		return
	}
	target = parent
	executable, args, err := externalLaunch("folder", target)
	if err != nil {
		cr.actionError = "Could not open path: " + err.Error()
		return
	}
	cr.actionNotice = "Opening containing folder for " + path + "…"
	cr.actionError = ""
	readOnly := cr.readOnly
	generation := s.pullRequests.review.generation
	go func() {
		launchErr := spawnExternal(executable, args)
		window.QueueCommand(func(w *gui.Window) {
			defer w.InvalidateLayout()
			current := gui.State[appState](w)
			var c *changeReviewState
			if readOnly {
				if !current.pullRequests.review.open || current.pullRequests.review.generation != generation {
					return
				}
				c = &current.pullRequests.review.panel
			} else {
				c = &current.changeReview
			}
			if launchErr != nil {
				c.actionError = "Could not open path: " + launchErr.Error()
			}
		})
	}()
}

func (s *appState) dismissChangeReviewNotice(window *gui.Window) {
	cr := s.activeReviewPanel()
	cr.actionNotice = ""
	cr.actionError = ""
	cr.ruleNotice = ""
	cr.ruleUndo = nil
	cr.ruleError = ""
	cr.refreshError = ""
	cr.overrideError = ""
	cr.viewedError = ""
	if window != nil {
		window.InvalidateLayout()
	}
}

// ---- Rendering: panel and header ------------------------------------------

func (s *appState) changeReviewPanel(window *gui.Window, state *appState) gui.View {
	return state.reviewPanelView(window, &state.changeReview)
}

// reviewPanelView renders the shared Change Review panel for either the
// workspace review or a read-only Pull Request review. Read-only panels hide
// workspace refresh/rules/context menus while keeping search, layers, local
// Viewed state, split diff, full context and keyboard scrolling.
func (s *appState) reviewPanelView(window *gui.Window, cr *changeReviewState) gui.View {
	header := s.reviewPanelHeader(window, cr)
	if cr.loading && !cr.loaded {
		return gui.Column(gui.ContainerCfg{
			ID: "change-review-page", Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
			SizeBorder: gui.NoBorder,
			Content:    []gui.View{header, gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding, SizeBorder: gui.NoBorder})},
		})
	}
	// The file navigator is a warm-grey TorOS sidebar pane framed by the shared 2px
	// border and shadow border. Build it inside the sidebar theme scope so
	// widget factories resolve dark ink and sidebar selection defaults.
	navigatorPane := gui.Themed(appSidebarTheme, func(win *gui.Window) gui.View {
		navigator := s.reviewPanelNavigator(win, cr)
		return secondSidebarPane(secondSidebarPaneConfig{
			ID: "change-review-navigator-pane", Fill: torOSSidebar, Padding: 0, Spacing: 0,
			Content: []gui.View{navigator},
		})
	})
	diffPane := s.reviewPanelDiffPane(window, cr)
	ratio := s.reviewPanelSplitterRatio(window, cr)
	splitter := gui.Splitter(gui.SplitterCfg{
		ID: "change-review-splitter", Sizing: gui.FillFill, Ratio: gui.SomeF(ratio),
		HandleSize: gui.SomeF(navigatorHandleWidth), ColorHandle: torOSDivider,
		First:  gui.SplitterPaneCfg{MinSize: minNavigatorWidth, MaxSize: maxNavigatorWidth, Content: []gui.View{navigatorPane}},
		Second: gui.SplitterPaneCfg{MinSize: 280, Content: []gui.View{diffPane}},
		OnChange: func(ratio float32, _ gui.SplitterCollapsed, ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).updateReviewNavigatorWidthFromRatio(ctx.Window, cr, ratio)
		},
		A11YCfg: gui.A11YCfg{A11YLabel: "Resize file navigator"}, Focusable: true,
	})
	headerItems := []gui.View{header, gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(0, 4, 0, 4)})}
	if notice := s.reviewPanelNoticeView(window, cr); notice != nil {
		overlay := gui.Column(gui.ContainerCfg{
			ID: "change-review-notice-overlay", Sizing: gui.FitFit,
			Padding: gui.NewPadding(8, 12, 0, 12), Content: []gui.View{notice},
		})
		headerItems = append(headerItems, gui.Stack(gui.ContainerCfg{
			ID: "change-review-content", Sizing: gui.FillFill, Padding: gui.NoPadding,
			HAlign: gui.HAlignEnd, VAlign: gui.VAlignTop,
			Content: []gui.View{splitter, overlay},
		}))
	} else {
		headerItems = append(headerItems, splitter)
	}
	return gui.Column(gui.ContainerCfg{
		ID: "change-review-page", Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		SizeBorder: gui.NoBorder, Content: headerItems,
	})
}

func (s *appState) reviewPanelNoticeView(window *gui.Window, cr *changeReviewState) gui.View {
	theme := gui.CurrentTheme()
	type noticeRow struct {
		id    string
		text  string
		isErr bool
	}
	var rows []noticeRow
	if cr.refreshError != "" {
		rows = append(rows, noticeRow{"change-review-refresh-error", cr.refreshError, true})
	}
	if cr.ruleError != "" && (cr.ruleEditor == nil || !cr.ruleEditor.open) {
		rows = append(rows, noticeRow{"change-review-rule-error", cr.ruleError, true})
	}
	if cr.overrideError != "" {
		rows = append(rows, noticeRow{"change-review-override-error", cr.overrideError, true})
	}
	if cr.viewedError != "" {
		rows = append(rows, noticeRow{"change-review-viewed-error", cr.viewedError, true})
	}
	if cr.actionError != "" {
		rows = append(rows, noticeRow{"change-review-action-error", cr.actionError, true})
	}
	if cr.ruleNotice != "" {
		rows = append(rows, noticeRow{"change-review-rule-notice", cr.ruleNotice, false})
	}
	if cr.actionNotice != "" {
		rows = append(rows, noticeRow{"change-review-action-notice", cr.actionNotice, false})
	}
	if len(rows) == 0 {
		return nil
	}
	var content []gui.View
	for _, row := range rows {
		style := theme.TextStyleBodySmall
		if row.isErr {
			style = theme.TextStyleError
		}
		content = append(content, gui.Text(gui.TextCfg{
			ID: row.id, Text: row.text, TextStyle: style, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	if cr.ruleUndo != nil && !cr.ruleBusy && !cr.overrideBusy {
		content = append(content, appLabeledIconButton(appLabeledIconButtonConfig{
			ID: "change-review-rule-undo", Label: "Undo", A11YLabel: "Undo last rule change",
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).undoChangeReviewRuleAction(ctx.Window)
				ctx.Consume()
			},
		}))
	}
	content = append(content, appIconButton(appIconButtonConfig{
		ID: "change-review-notice-dismiss", Icon: "close", A11YLabel: "Dismiss Change Review notice",
		Variant: gui.ButtonGhost, Size: 22, IconSize: 12,
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).dismissChangeReviewNotice(ctx.Window)
			ctx.Consume()
		},
	}))
	return gui.Row(gui.ContainerCfg{
		ID: "change-review-notice", Sizing: gui.FillFit, MaxWidth: 720,
		Padding: gui.NewPadding(4, 8, 4, 8),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, Color: theme.ColorPanel,
		Radius: gui.RadiusPx(2), SizeBorder: gui.BorderPx(torOSDividerWidth),
		ColorBorder: torOSDivider, Content: content,
	})
}

func (s *appState) reviewPanelHeader(window *gui.Window, cr *changeReviewState) gui.View {
	theme := gui.CurrentTheme()
	var items []gui.View
	if cr.summary != "" {
		items = append(items, gui.Column(gui.ContainerCfg{
			ID: "change-review-current-repository", Sizing: gui.FitFit, MaxWidth: 520,
			Padding: gui.NoPadding, Spacing: gui.SpacingPx(1),
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					ID: "change-review-summary", Text: cr.summary, TextStyle: theme.TextStyleBody.Bold(),
					Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				}),
				func() gui.View {
					if repoIndex := cr.selectedRepositoryIndex(); repoIndex >= 0 {
						repo := &cr.repos[repoIndex]
						compare := cr.comparisonLabel
						if compare == "" {
							compare = "Compare with: unavailable"
							if repo.ComparisonTarget != nil && *repo.ComparisonTarget != "" {
								compare = "Compare with: " + *repo.ComparisonTarget
							}
							if repo.MergeBase != nil && *repo.MergeBase != "" {
								base := *repo.MergeBase
								if len(base) > 8 {
									base = base[:8]
								}
								compare += " · merge base " + base
							}
						}
						label := repo.Name + " · " + compare
						return gui.Text(gui.TextCfg{
							ID: "change-review-comparison", Text: label, TextStyle: theme.TextStyleBodySmall,
							Mode: gui.TextModeWrap, Sizing: gui.FillFit,
							A11YCfg: gui.A11YCfg{A11YLabel: fmt.Sprintf("%s, %s", repo.Name, compare)},
						})
					}
					return gui.Row(gui.ContainerCfg{Sizing: gui.FitFit, Padding: gui.NoPadding})
				}(),
			},
		}))
	}
	items = append(items, gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}))
	var actions []gui.View
	if !cr.readOnly {
		actions = append(actions, appIconButton(appIconButtonConfig{
			ID: "change-review-refresh", Icon: "refresh", A11YLabel: "Refresh review",
			Variant: gui.ButtonGhost, Size: 26, IconSize: 13,
			Disabled: cr.loading || cr.refreshing || cr.rulesBusy || cr.ruleBusy || cr.overrideBusy, Loading: cr.refreshing,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).refreshChangeReview(ctx.Window)
				ctx.Consume()
			},
		}))
		if cr.rulesReady {
			actions = append(actions, s.changeReviewRulesControl(window, s))
		}
	}
	mode := s.effectiveChangeReviewMode()
	actions = append(actions, appSwitch(gui.SwitchCfg{
		ID: "change-review-split-diff", Label: "Split diff",
		A11YCfg:  gui.A11YCfg{A11YLabel: "Split diff"},
		Selected: mode == changeReviewModeSplit,
		OnClick: func(ctx gui.EventCtx) {
			current := gui.State[appState](ctx.Window)
			next := changeReviewModeSplit
			if current.effectiveChangeReviewMode() == changeReviewModeSplit {
				next = changeReviewModeUnified
			}
			current.selectChangeReviewMode(next)
			ctx.Consume()
		},
	}))
	items = append(items, gui.Row(gui.ContainerCfg{
		Sizing: gui.FitFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8),
		VAlign: gui.VAlignMiddle, Content: actions,
	}))
	return gui.Row(gui.ContainerCfg{
		ID: "change-review-heading", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 4, 8),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, Content: items,
	})
}

func (s *appState) changeReviewRulesControl(window *gui.Window, state *appState) gui.View {
	cr := &state.changeReview
	return appPopover(window, gui.PopoverCfg{
		ID:     "change-review-rules-popover",
		Colors: appMenuPopoverColors(),
		Trigger: func(toggle func(gui.EventCtx)) gui.View {
			return gui.ViewFunc(func(win *gui.Window) gui.View {
				open := appPopoverIsOpen(win, "change-review-rules-popover")
				iconColor := appButtonTextColor()
				var content []gui.View
				content = append(content, gui.Text(gui.TextCfg{Text: "Rules", Sizing: gui.FitFit}))
				if cr.rulesActionError != "" || cr.rulesError != "" || cr.pathRulesError != "" || cr.ruleError != "" {
					content = append(content, appIcon("circleX", 12, iconColor))
				} else if cr.rulesCandidate != nil {
					content = append(content, gui.Badge(gui.BadgeCfg{Label: "New", Variant: gui.BadgeInfo, Padding: gui.NewPadding(1, 4, 1, 4)}))
				} else if cr.discoveryWarning != "" {
					content = append(content, appIcon("caution", 12, iconColor))
				}
				content = append(content, appChevronIcon(win, "change-review-rules-popover-chevron",
					12, iconColor, false, open))
				onPress, onClick := appPopoverTriggerHandlers("change-review-rules-popover", toggle, nil)
				return appActionButtonWithPress(gui.ButtonCfg{
					ID:      "change-review-rules-button",
					A11YCfg: gui.A11YCfg{A11YLabel: "Rules"},
					Content: content,
					OnClick: onClick,
				}, onPress)
			})
		},
		Content: []gui.View{state.changeReviewRulesPopoverContent(window, state)},
	})
}

func matcherExpressionDescription(expression changereview.MatcherExpression) string {
	switch expression.Op {
	case "exact_basename":
		return fmt.Sprintf("filename is `%s`", expression.Value)
	case "basename_glob":
		return fmt.Sprintf("filename matches `%s`", expression.Pattern)
	case "extension":
		return fmt.Sprintf("extension is `.%s`", expression.Value)
	case "path_segment":
		return fmt.Sprintf("a folder is named `%s`", expression.Value)
	case "repo_glob":
		return fmt.Sprintf("path matches `%s`", expression.Pattern)
	case "github_generated":
		return "Git marks it linguistically generated"
	case "all_of", "any_of":
		parts := make([]string, 0, len(expression.Conditions))
		for _, child := range expression.Conditions {
			parts = append(parts, matcherExpressionDescription(child))
		}
		joiner := " and "
		if expression.Op == "any_of" {
			joiner = " or "
		}
		return strings.Join(parts, joiner)
	case "not":
		if expression.Condition == nil {
			return "matches no path"
		}
		return "not (" + matcherExpressionDescription(*expression.Condition) + ")"
	}
	return expression.Op
}

func workspaceRuleDescription(rule changereview.WorkspaceRule) string {
	description := fmt.Sprintf("Show as %s when %s", reviewLayerLabel(rule.CategoryID), matcherExpressionDescription(rule.When))
	if strings.TrimSpace(rule.Rationale) != "" {
		description += " — " + rule.Rationale
	}
	return description
}

func changeReviewEffectiveYAML(saved *changereview.StoredRules, pathRules []changereview.PathPatternRule, repos []changereview.ReviewRepository) string {
	parts := []string{changeReviewRulesYAML(saved)}
	if len(pathRules) > 0 {
		parts = append(parts, changereview.ChangeReviewPathRulesYAML(pathRules))
	}
	var overrideLines []string
	for _, repo := range repos {
		for _, override := range repo.PathOverrides {
			overrideLines = append(overrideLines, fmt.Sprintf("  - repositoryId: %s\n    path: %s\n    scope: %s\n    categoryId: %s",
				changereview.ReviewJSONQuote(override.RepositoryID), changereview.ReviewJSONQuote(override.Path), override.Scope, override.CategoryID))
		}
	}
	if len(overrideLines) > 0 {
		parts = append(parts, "pathOverrides:\n"+strings.Join(overrideLines, "\n"))
	}
	return strings.Join(parts, "\n\n")
}

func (s *appState) changeReviewRulesPopoverContent(window *gui.Window, state *appState) gui.View {
	cr := &state.changeReview
	theme := gui.CurrentTheme()
	small := theme.TextStyleBodySmall
	mono := theme.Mono(theme.TextStyleCodeSmall)
	mono.Size = 11
	statusText := ""
	if cr.rulesBusy {
		switch {
		case cr.discoveryCancel == nil:
			statusText = "Updating rules…"
		case cr.discoveryCanceling:
			statusText = "Canceling discovery…"
		default:
			statusText = "Discovering new file rules…"
		}
	} else if cr.discoveredNotice != "" && cr.rulesCandidate == nil {
		statusText = cr.discoveredNotice
	}
	var statusContent []gui.View
	if statusText != "" {
		statusID := "change-review-rules-busy"
		if !cr.rulesBusy {
			statusID = "change-review-rules-notice"
		}
		statusContent = append(statusContent, gui.Text(gui.TextCfg{
			ID: statusID, Text: statusText, TextStyle: small,
			Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	top := []gui.View{gui.Row(gui.ContainerCfg{
		ID: "change-review-rules-status", Sizing: gui.FillFixed, Height: 22,
		Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle,
		Content: statusContent,
	})}
	var scroll []gui.View
	if cr.rulesCandidate != nil {
		notice := cr.discoveredNotice
		if notice == "" {
			notice = "Proposed rules are ready to review."
		}
		scroll = append(scroll, gui.Row(gui.ContainerCfg{
			ID: "change-review-rules-candidate", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 6, 4, 6),
			Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Color: theme.ColorPanel, Radius: gui.RadiusPx(2),
			SizeBorder: gui.BorderPx(torOSDividerWidth), ColorBorder: torOSDivider,
			Content: []gui.View{
				gui.Text(gui.TextCfg{ID: "change-review-rules-candidate-text", Text: notice, TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				appActionButton(gui.ButtonCfg{
					ID: "change-review-review-proposal", Label: "Review…", Disabled: cr.rulesBusy,
					Padding: gui.NewPadding(2, 6, 2, 6),
					OnClick: func(ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).openChangeReviewRulesModal(ctx.Window)
						ctx.Consume()
					},
				}),
				appIconButton(appIconButtonConfig{
					ID: "change-review-discard-proposal", Icon: "close", A11YLabel: "Discard proposed rules",
					Variant: gui.ButtonDanger, Size: 22, IconSize: 12, Disabled: cr.rulesBusy,
					OnClick: func(ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).discardChangeReviewRulesCandidate(ctx.Window)
						ctx.Consume()
					},
				}),
			},
		}))
	}
	if cr.ruleNotice != "" {
		row := []gui.View{gui.Text(gui.TextCfg{
			ID: "change-review-rules-rule-notice", Text: cr.ruleNotice,
			TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		})}
		if cr.ruleUndo != nil && !cr.ruleBusy && !cr.overrideBusy {
			row = append(row, appActionButton(gui.ButtonCfg{
				ID: "change-review-rules-rule-undo", Label: "Undo", Disabled: cr.ruleBusy,
				Padding: gui.NewPadding(2, 6, 2, 6),
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).undoChangeReviewRuleAction(ctx.Window)
					ctx.Consume()
				},
			}))
		}
		scroll = append(scroll, gui.Row(gui.ContainerCfg{
			ID: "change-review-rules-rule-notice-row", Sizing: gui.FillFit,
			Padding: gui.NewPadding(4, 6, 4, 6), Spacing: gui.SpacingPx(6),
			VAlign: gui.VAlignMiddle, Color: theme.ColorPanel, Radius: gui.RadiusPx(2),
			SizeBorder: gui.BorderPx(torOSDividerWidth), ColorBorder: torOSDivider,
			Content: row,
		}))
	}
	var errorLines []string
	for _, message := range []string{cr.rulesError, cr.pathRulesError, cr.rulesActionError, cr.ruleError, cr.overrideError} {
		if message != "" {
			errorLines = append(errorLines, message)
		}
	}
	if len(errorLines) > 0 {
		var views []gui.View
		for index, message := range errorLines {
			views = append(views, gui.Text(gui.TextCfg{
				ID: fmt.Sprintf("change-review-rules-error-%d", index), Text: message,
				TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			}))
		}
		scroll = append(scroll, appScrollable(gui.ContainerCfg{
			ID: "change-review-rules-errors", Sizing: gui.FitFit, MaxHeight: 84,
			ScrollMode: gui.ScrollVerticalOnly,
		}, gui.NewPadding(2, 4, 2, 4), 2, views))
	}
	if cr.discoveryWarning != "" {
		scroll = append(scroll, gui.Text(gui.TextCfg{
			ID: "change-review-rules-warning", Text: cr.discoveryWarning,
			TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	scroll = append(scroll, gui.Text(gui.TextCfg{
		ID: "change-review-custom-rules-heading", Text: "Custom path rules",
		TextStyle: theme.TextStyleBodySmall.Bold(), Sizing: gui.FillFit,
	}))
	if len(cr.pathRules) == 0 {
		scroll = append(scroll, gui.Text(gui.TextCfg{
			ID:        "change-review-custom-rules-empty",
			Text:      "No custom rules. Right-click a file or folder and choose a category to add one.",
			TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	var pathRuleRows []gui.View
	for _, rule := range cr.pathRules {
		rule := rule
		summary := fmt.Sprintf("%s · %s", reviewLayerLabel(rule.CategoryID), rule.Pattern)
		scopeLabel := reviewRepositoryLabel(cr, rule.RepositoryID)
		details := scopeLabel
		if strings.TrimSpace(rule.Rationale) != "" {
			details += " · " + rule.Rationale
		}
		pathRuleRows = append(pathRuleRows, gui.Column(gui.ContainerCfg{
			ID: stableWidgetID("change-review-path-rule", rule.ID), Sizing: gui.FillFit,
			Padding: gui.NewPadding(4, 6, 4, 6), Spacing: gui.SpacingPx(2),
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					ID: stableWidgetID("change-review-path-rule-summary", rule.ID), Text: summary,
					TextStyle: theme.TextStyleBodySmall.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit,
					Focusable: true, FocusSkip: true,
				}),
				gui.Text(gui.TextCfg{
					ID: stableWidgetID("change-review-path-rule-details", rule.ID), Text: details,
					TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
					Focusable: true, FocusSkip: true,
				}),
				gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), Content: []gui.View{
					appActionButton(gui.ButtonCfg{
						ID: stableWidgetID("change-review-path-rule-edit", rule.ID), Label: "Edit", Disabled: cr.ruleBusy,
						Padding: gui.NewPadding(2, 6, 2, 6),
						OnClick: func(ctx gui.EventCtx) {
							gui.State[appState](ctx.Window).editChangeReviewPathRule(ctx.Window, rule.ID)
							ctx.Consume()
						},
					}),
					appDangerButton(gui.ButtonCfg{
						ID: stableWidgetID("change-review-path-rule-remove", rule.ID), Label: "Remove", Disabled: cr.ruleBusy,
						Padding: gui.NewPadding(2, 6, 2, 6),
						OnClick: func(ctx gui.EventCtx) {
							gui.State[appState](ctx.Window).removeChangeReviewPathRule(ctx.Window, rule.ID)
							ctx.Consume()
						},
					}),
				}}),
			},
		}))
	}
	scroll = append(scroll, appJoinListDividers(pathRuleRows)...)
	hasOverrides := false
	for _, repo := range cr.repos {
		if len(repo.PathOverrides) > 0 {
			hasOverrides = true
			break
		}
	}
	if hasOverrides {
		scroll = append(scroll, gui.Text(gui.TextCfg{
			ID: "change-review-overrides-heading", Text: "Saved path overrides",
			TextStyle: theme.TextStyleBodySmall.Bold(), Sizing: gui.FillFit,
		}))
		var overrideRows []gui.View
		for repoIndex := range cr.repos {
			repo := &cr.repos[repoIndex]
			for overrideIndex := range repo.PathOverrides {
				override := repo.PathOverrides[overrideIndex]
				text := fmt.Sprintf("%s · %s (%s) → %s", repo.Name, override.Path, override.Scope, reviewLayerLabel(override.CategoryID))
				overrideRows = append(overrideRows, gui.Row(gui.ContainerCfg{
					ID:     stableWidgetID("change-review-override-row", override.RepositoryID+"|"+override.Scope+"|"+override.Path),
					Sizing: gui.FillFit, Padding: gui.NewPadding(2, 6, 2, 6), Spacing: gui.SpacingPx(4),
					VAlign: gui.VAlignMiddle,
					Content: []gui.View{
						gui.Text(gui.TextCfg{Text: text, TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
						appDangerButton(gui.ButtonCfg{
							ID:    stableWidgetID("change-review-override-remove", override.RepositoryID+"|"+override.Scope+"|"+override.Path),
							Label: "Remove", Disabled: cr.overrideBusy || cr.ruleBusy, Padding: gui.NewPadding(2, 6, 2, 6),
							OnClick: func(ctx gui.EventCtx) {
								gui.State[appState](ctx.Window).removeChangeReviewOverride(ctx.Window, override.RepositoryID, override.Path, override.Scope)
								ctx.Consume()
							},
						}),
					},
				}))
			}
		}
		scroll = append(scroll, appJoinListDividers(overrideRows)...)
	}
	scroll = append(scroll, gui.Text(gui.TextCfg{
		ID: "change-review-workspace-rules-heading", Text: "Workspace rules",
		TextStyle: theme.TextStyleBodySmall.Bold(), Sizing: gui.FillFit,
	}))
	if cr.rulesError != "" {
		scroll = append(scroll, gui.Text(gui.TextCfg{
			ID: "change-review-rules-load-error", Text: "Saved Workspace rules could not be loaded.",
			TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	} else if cr.rules == nil || len(cr.rules.WorkspaceRules) == 0 {
		scroll = append(scroll, gui.Text(gui.TextCfg{
			ID: "change-review-workspace-rules-empty", Text: "No discovered Workspace rules yet. Baseline categories still classify files.",
			TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	} else {
		var workspaceRuleRows []gui.View
		for index, rule := range cr.rules.WorkspaceRules {
			description := workspaceRuleDescription(rule)
			examples := ""
			if len(rule.Examples) > 0 {
				examples = "Examples: " + strings.Join(rule.Examples, ", ")
			}
			workspaceRuleRows = append(workspaceRuleRows, gui.Column(gui.ContainerCfg{
				ID: fmt.Sprintf("change-review-workspace-rule-%d", index), Sizing: gui.FillFit,
				Padding: gui.NewPadding(2, 4, 2, 4), Spacing: gui.SpacingPx(1),
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: description, TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
					func() gui.View {
						if examples == "" {
							return gui.Row(gui.ContainerCfg{Sizing: gui.FitFit, Padding: gui.NoPadding})
						}
						return gui.Text(gui.TextCfg{Text: examples, TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit})
					}(),
				},
			}))
		}
		scroll = append(scroll, appJoinListDividers(workspaceRuleRows)...)
	}
	rawLabel := "Show effective rules (YAML)"
	if cr.rulesShowRaw {
		rawLabel = "Hide effective rules (YAML)"
	}
	scroll = append(scroll, gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NoPadding, VAlign: gui.VAlignMiddle,
		Content: []gui.View{appActionButton(gui.ButtonCfg{
			ID: "change-review-rules-toggle-raw", Label: rawLabel,
			Padding: gui.NewPadding(2, 6, 2, 6),
			OnClick: func(ctx gui.EventCtx) {
				cr := &gui.State[appState](ctx.Window).changeReview
				cr.rulesShowRaw = !cr.rulesShowRaw
				ctx.Consume()
			},
		})},
	}))
	if cr.rulesShowRaw {
		scroll = append(scroll, appScrollable(gui.ContainerCfg{
			ID: "change-review-rules-yaml-scroll", Sizing: gui.FillFit, ScrollMode: gui.ScrollVerticalOnly,
			Color: theme.ColorBackground, Radius: gui.RadiusPx(2),
		}, gui.NewPadding(4, 6, 4, 6), 0, []gui.View{gui.Text(gui.TextCfg{
			ID: "change-review-rules-yaml", Text: changeReviewEffectiveYAML(cr.rules, cr.pathRules, cr.repos),
			TextStyle: mono, Mode: gui.TextModeWrapKeepSpaces, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true, A11YCfg: gui.A11YCfg{A11YLabel: "Effective Change Review rules"},
		})}))
	}
	scrollView := appScrollable(gui.ContainerCfg{
		ID: "change-review-rules-scroll", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly,
	}, gui.NewPadding(2, 2, 2, 2), 4, scroll)
	cancelDisabled := !cr.rulesBusy || cr.discoveryCancel == nil || cr.discoveryCanceling
	footer := []gui.View{
		appActionButton(gui.ButtonCfg{
			ID: "change-review-rediscover-rules", Label: "Rediscover rules", Disabled: cr.rulesBusy,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).discoverChangeReviewRules(ctx.Window)
				ctx.Consume()
			},
		}),
		appActionButton(gui.ButtonCfg{
			ID: "change-review-cancel-discovery", Label: "Cancel discovery", Disabled: cancelDisabled,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).cancelChangeReviewDiscovery(ctx.Window)
				ctx.Consume()
			},
		}),
	}
	content := append(top, scrollView)
	content = append(content, gui.Row(gui.ContainerCfg{
		ID: "change-review-rules-footer", Sizing: gui.FillFixed, Height: 30,
		Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle,
		Content: footer,
	}))
	return gui.Column(gui.ContainerCfg{
		ID: "change-review-rules-panel", Sizing: gui.FixedFixed, Width: 500, Height: 460,
		Padding: gui.NewPadding(8, 10, 8, 10), Spacing: gui.SpacingPx(6), Content: content,
	})
}

func changeReviewRuleModalConfig(window *gui.Window) appModalConfig {
	s := gui.State[appState](window)
	cr := &s.changeReview
	cfg := appModalConfig{ID: "change-review-rule-modal", Title: "Add Change Review rule", CloseDisabled: cr.ruleBusy}
	cfg.OnClose = func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).closeChangeReviewRuleEditor(ctx.Window)
	}
	editor := cr.ruleEditor
	if editor == nil || !editor.open {
		return cfg
	}
	theme := gui.CurrentTheme()
	small := theme.TextStyleBodySmall
	mono := theme.Mono(theme.TextStyleCodeSmall)
	mono.Size = 11
	editing := editor.editingID != ""
	if editing {
		cfg.Title = "Edit Change Review rule"
	}
	var ruleStatus []gui.View
	if editor.errorText != "" {
		ruleStatus = append(ruleStatus, gui.Text(gui.TextCfg{
			ID: "change-review-rule-error", Text: editor.errorText,
			TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	body := []gui.View{
		gui.Text(gui.TextCfg{
			ID:        "change-review-rule-intro",
			Text:      "Choose how matching changed files appear. Rules are checked from top to bottom before baseline classification, so you can mark files or folders as any category.",
			TextStyle: theme.TextStyleBody, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}),
		gui.Column(gui.ContainerCfg{
			ID: "change-review-rule-status", Sizing: gui.FillFit, MinHeight: 18,
			Padding: gui.NoPadding, Content: ruleStatus,
		}),
	}
	var categoryOptions []gui.SelectOption
	for _, layer := range reviewDisplayLayers {
		categoryOptions = append(categoryOptions, gui.NewSelectOption(reviewLayerLabel(layer), string(layer)))
	}
	repoOptions := []gui.SelectOption{gui.NewSelectOption("All repositories", "__all__")}
	seenRepo := map[string]bool{}
	for _, repo := range cr.repos {
		if seenRepo[repo.RepositoryID] {
			continue
		}
		seenRepo[repo.RepositoryID] = true
		repoOptions = append(repoOptions, gui.NewSelectOption(repo.Name, repo.RepositoryID))
	}
	if editor.repoID != "" && !seenRepo[editor.repoID] {
		repoOptions = append(repoOptions, gui.NewSelectOption(editor.repoName, editor.repoID))
	}
	selectedRepo := editor.repoID
	if selectedRepo == "" {
		selectedRepo = "__all__"
	}
	form := gui.Column(gui.ContainerCfg{
		ID: "change-review-rule-form", Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8),
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				ID: "change-review-rule-row-top", Sizing: gui.FillFit, Padding: gui.NoPadding,
				Spacing: gui.SpacingPx(10), VAlign: gui.VAlignBottom,
				Content: []gui.View{
					appSelect(gui.SelectCfg{
						ID: "change-review-rule-category", Label: "Show as",
						A11YCfg: gui.A11YCfg{A11YLabel: "Show matching files as category"},
						Options: categoryOptions, Selected: []string{string(editor.category)}, MinWidth: 190,
						Disabled: cr.ruleBusy,
						OnSelect: func(values []string, ctx gui.EventCtx) {
							if len(values) == 0 {
								return
							}
							ed := gui.State[appState](ctx.Window).changeReview.ruleEditor
							if ed == nil {
								return
							}
							if layer, err := changereview.ParseReviewLayer(values[0]); err == nil {
								ed.category = layer
								ed.errorText = ""
							}
						},
					}),
					appSelect(gui.SelectCfg{
						ID: "change-review-rule-repo", Label: "Applies to",
						A11YCfg: gui.A11YCfg{A11YLabel: "Repository this rule applies to"},
						Options: repoOptions, Selected: []string{selectedRepo}, MinWidth: 220,
						Disabled: cr.ruleBusy,
						OnSelect: func(values []string, ctx gui.EventCtx) {
							if len(values) == 0 {
								return
							}
							ed := gui.State[appState](ctx.Window).changeReview.ruleEditor
							if ed == nil {
								return
							}
							if values[0] == "__all__" {
								ed.repoID = ""
								ed.repoName = "All repositories"
							} else {
								ed.repoID = values[0]
								ed.repoName = reviewRepositoryLabel(&gui.State[appState](ctx.Window).changeReview, values[0])
							}
							ed.errorText = ""
						},
					}),
				},
			}),
			appInput(modalEnterSubmit(gui.InputCfg{
				ID: "change-review-rule-pattern", Label: "Path pattern",
				A11YCfg:     gui.A11YCfg{A11YLabel: "Path pattern for matching changed files"},
				Placeholder: "e.g. docs/** or **/*.test.ts",
				Text:        editor.pattern, Sizing: gui.FillFit, Disabled: cr.ruleBusy,
				OnTextChanged: func(value string, ctx gui.EventCtx) {
					ed := gui.State[appState](ctx.Window).changeReview.ruleEditor
					if ed == nil {
						return
					}
					ed.pattern = value
					ed.errorText = ""
				},
			}, func(win *gui.Window) { gui.State[appState](win).saveChangeReviewPathRule(win) })),
			appInput(modalEnterSubmit(gui.InputCfg{
				ID: "change-review-rule-rationale", Label: "Why (optional)",
				A11YCfg:     gui.A11YCfg{A11YLabel: "Optional rule rationale"},
				Placeholder: "Short explanation shown with the rule",
				Text:        editor.rationale, Sizing: gui.FillFit, Disabled: cr.ruleBusy,
				OnTextChanged: func(value string, ctx gui.EventCtx) {
					ed := gui.State[appState](ctx.Window).changeReview.ruleEditor
					if ed == nil {
						return
					}
					ed.rationale = value
				},
			}, func(win *gui.Window) { gui.State[appState](win).saveChangeReviewPathRule(win) })),
		},
	})
	body = append(body, form)
	helpLines := []string{
		"`*` matches anything inside one folder — `src/*.go`",
		"`**` matches across folders — `docs/**`, `**/*.test.ts`",
		"`?` matches one character — `file?.json`",
		"`{a,b}` matches either option — `**/*.{ts,tsx}`",
		"`[abc]` matches one character from the set — `v[0-9].json`",
	}
	var helpViews []gui.View
	helpViews = append(helpViews, gui.Text(gui.TextCfg{
		ID: "change-review-rule-wildcards-title", Text: "Wildcard examples",
		TextStyle: small.Bold(), Sizing: gui.FillFit, Focusable: true, FocusSkip: true,
	}))
	for index, line := range helpLines {
		helpViews = append(helpViews, gui.Text(gui.TextCfg{
			ID: fmt.Sprintf("change-review-rule-wildcard-%d", index), Text: line,
			TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		}))
	}
	helpViews = append(helpViews, gui.Text(gui.TextCfg{
		ID:        "change-review-rule-wildcards-note",
		Text:      "Patterns match the full repository-relative path with `/` separators. Do not start with `/`.",
		TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		Focusable: true, FocusSkip: true,
	}))
	body = append(body, gui.Column(gui.ContainerCfg{
		ID: "change-review-rule-wildcards", Sizing: gui.FillFit, Padding: gui.NewPadding(6, 8, 6, 8),
		Spacing: gui.SpacingPx(2), Color: theme.ColorPanel, Radius: gui.RadiusPx(2),
		SizeBorder: gui.BorderPx(torOSDividerWidth), ColorBorder: torOSDivider,
		Content: helpViews,
	}))

	pattern := strings.TrimSpace(editor.pattern)
	patternRegex, patternErr := changereview.CompilePathPattern(pattern)
	scopeLabel := "All repositories"
	if editor.repoID != "" {
		scopeLabel = editor.repoName
	}
	readable := fmt.Sprintf("Show files in %s matching `%s` as %s.", scopeLabel, pattern, reviewLayerLabel(editor.category))
	if !editing {
		readable += " New rules are checked before existing rules."
	}
	preview := []gui.View{gui.Text(gui.TextCfg{
		ID: "change-review-rule-preview-title", Text: "How this rule appears",
		TextStyle: theme.TextStyleBody.Bold(), Sizing: gui.FillFit,
		Focusable: true, FocusSkip: true,
	})}
	if patternErr != nil {
		preview = append(preview, gui.Text(gui.TextCfg{
			ID: "change-review-rule-pattern-error", Text: patternErr.Error(),
			TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	} else {
		preview = append(preview, gui.Text(gui.TextCfg{
			ID: "change-review-rule-preview-summary", Text: readable,
			TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true, A11YCfg: gui.A11YCfg{A11YLabel: "How the new rule appears"},
		}))
		if editor.targetPath != "" {
			probe := editor.targetPath
			if editor.scope == "directory" {
				probe = strings.TrimSuffix(editor.targetPath, "/") + "/__review_file__"
			}
			if !patternRegex.MatchString(probe) {
				preview = append(preview, gui.Text(gui.TextCfg{
					ID:        "change-review-rule-target-warning",
					Text:      fmt.Sprintf("This pattern does not match the %s you opened the editor from (`%s`).", editor.scope, editor.targetPath),
					TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				}))
			}
		}
		var matchLines []gui.View
		seen := map[string]bool{}
		totalMatches := 0
		for _, repo := range cr.repos {
			if editor.repoID != "" && repo.RepositoryID != editor.repoID {
				continue
			}
			for _, file := range repo.Files {
				if !patternRegex.MatchString(file.Path) {
					continue
				}
				key := repo.RepositoryID + "\x00" + file.Path
				if seen[key] {
					continue
				}
				seen[key] = true
				totalMatches++
				if len(matchLines) >= 10 {
					continue
				}
				current := reviewLayerLabel(reviewFilePrimaryLayer(file))
				target := reviewLayerLabel(editor.category)
				line := fmt.Sprintf("%s — already %s", file.Path, target)
				if current != target {
					line = fmt.Sprintf("%s — %s → %s", file.Path, current, target)
				}
				matchLines = append(matchLines, gui.Text(gui.TextCfg{
					ID: stableWidgetID("change-review-rule-match", line), Text: "• " + line,
					TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
					Focusable: true, FocusSkip: true,
				}))
			}
		}
		if totalMatches == 0 {
			preview = append(preview, gui.Text(gui.TextCfg{
				ID: "change-review-rule-matches-empty", Text: "No changed files currently match this pattern. The rule will apply in future reviews.",
				TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				Focusable: true, FocusSkip: true,
			}))
		} else {
			header := fmt.Sprintf("Matches %d changed file(s) in the current review:", totalMatches)
			if totalMatches > len(matchLines) {
				header = fmt.Sprintf("Matches %d changed files (showing %d):", totalMatches, len(matchLines))
			}
			preview = append(preview, gui.Text(gui.TextCfg{
				ID: "change-review-rule-matches-title", Text: header,
				TextStyle: small, Sizing: gui.FillFit, Focusable: true, FocusSkip: true,
			}))
			preview = append(preview, gui.Column(gui.ContainerCfg{
				ID: "change-review-rule-matches", Sizing: gui.FillFit, Padding: gui.NewPadding(0, 4, 0, 4),
				Spacing: gui.SpacingPx(1), Content: matchLines,
			}))
		}
		rule := changereview.PathPatternRule{
			ID: editor.editingID, RepositoryID: editor.repoID, Pattern: pattern,
			CategoryID: editor.category, Rationale: strings.TrimSpace(editor.rationale),
		}
		if rule.ID == "" {
			rule.ID = "new-rule"
		}
		preview = append(preview, gui.Text(gui.TextCfg{
			ID: "change-review-rule-yaml", Text: changereview.ChangeReviewPathRulesYAML([]changereview.PathPatternRule{rule}),
			TextStyle: mono, Mode: gui.TextModeWrapKeepSpaces, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true, A11YCfg: gui.A11YCfg{A11YLabel: "New rule preview"},
		}))
	}
	body = append(body, gui.Column(gui.ContainerCfg{
		ID: "change-review-rule-preview", Sizing: gui.FillFit, Padding: gui.NewPadding(6, 8, 6, 8),
		Spacing: gui.SpacingPx(4), Color: theme.ColorBackground, Radius: gui.RadiusPx(2),
		SizeBorder: gui.BorderPx(torOSDividerWidth), ColorBorder: torOSDivider,
		Content: preview,
	}))
	cfg.Body = body
	cancel := appModalCancelButton(gui.ButtonCfg{
		ID: "change-review-rule-cancel", Label: "Cancel", Disabled: cr.ruleBusy,
		Padding: gui.NewPadding(3, 10, 3, 10),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).closeChangeReviewRuleEditor(ctx.Window)
			ctx.Consume()
		},
	})
	saveLabel := "Add rule"
	if editing {
		saveLabel = "Save rule"
	}
	save := appActionButton(gui.ButtonCfg{
		ID: "change-review-rule-save", Label: saveLabel,
		Variant: gui.ButtonPrimary, Disabled: cr.ruleBusy, Loading: cr.ruleBusy,
		Padding: gui.NewPadding(3, 10, 3, 10),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).saveChangeReviewPathRule(ctx.Window)
			ctx.Consume()
		},
	})
	cfg.Footer = modalFooterLayout([]gui.View{cancel}, []gui.View{save})
	return cfg
}

func changeReviewRulesModalConfig(window *gui.Window) appModalConfig {
	s := gui.State[appState](window)
	cr := &s.changeReview
	cfg := appModalConfig{
		ID: "change-review-rules-modal", Title: "Review proposed Change Review rules",
		CloseDisabled: cr.rulesBusy,
	}
	cfg.OnClose = func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).closeChangeReviewRulesModal(ctx.Window)
	}
	candidate := cr.rulesCandidate
	if candidate == nil {
		return cfg
	}
	theme := gui.CurrentTheme()
	var modalStatus []gui.View
	if cr.discoveryWarning != "" {
		modalStatus = append(modalStatus, gui.Text(gui.TextCfg{
			ID: "change-review-rules-modal-warning", Text: cr.discoveryWarning,
			TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	if cr.rulesActionError != "" {
		modalStatus = append(modalStatus, gui.Text(gui.TextCfg{
			ID: "change-review-rules-modal-error", Text: cr.rulesActionError,
			TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	body := []gui.View{
		gui.Text(gui.TextCfg{
			ID:        "change-review-rules-modal-intro",
			Text:      "Inventory preview using the proposed rules. Confirm to replace this Workspace’s saved rules.",
			TextStyle: theme.TextStyleBody, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}),
		gui.Column(gui.ContainerCfg{
			ID: "change-review-rules-modal-status", Sizing: gui.FillFit, MinHeight: 18,
			Padding: gui.NoPadding, Content: modalStatus,
		}),
	}
	var previewRows []gui.View
	for index, preview := range candidate.proposal.Preview {
		text := fmt.Sprintf("%s (%d)", reviewLayerLabel(preview.CategoryID), preview.Count)
		if len(preview.Examples) > 0 {
			text += ": " + strings.Join(preview.Examples, ", ")
		}
		previewRows = append(previewRows, gui.Text(gui.TextCfg{
			ID: fmt.Sprintf("change-review-rules-preview-%d", index), Text: text,
			TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	if len(previewRows) > 0 {
		body = append(body, gui.Column(gui.ContainerCfg{
			ID: "change-review-rules-preview", Sizing: gui.FillFit,
			Padding: gui.NewPadding(2, 4, 2, 4), Spacing: gui.SpacingPx(2),
			A11YCfg: gui.A11YCfg{A11YLabel: "Proposed category preview"}, Content: previewRows,
		}))
	}
	mono := theme.Mono(theme.TextStyleCodeSmall)
	mono.Size = 11
	body = append(body, gui.Column(gui.ContainerCfg{
		ID: "change-review-rules-proposed-yaml-box", Sizing: gui.FillFit,
		Padding: gui.NewPadding(6, 8, 6, 8), Color: theme.ColorBackground, Radius: gui.RadiusPx(2),
		Content: []gui.View{gui.Text(gui.TextCfg{
			ID: "change-review-rules-proposed-yaml", Text: changeReviewCandidateYAML(candidate.proposal),
			TextStyle: mono, Mode: gui.TextModeWrapKeepSpaces, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true, A11YCfg: gui.A11YCfg{A11YLabel: "Proposed Workspace rules"},
		})},
	}))
	cfg.Body = body
	cancel := appModalCancelButton(gui.ButtonCfg{
		ID: "change-review-rules-cancel", Label: "Cancel", Disabled: cr.rulesBusy,
		Padding: gui.NewPadding(3, 10, 3, 10),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).closeChangeReviewRulesModal(ctx.Window)
			ctx.Consume()
		},
	})
	replace := appActionButton(gui.ButtonCfg{
		ID: "change-review-rules-replace", Label: "Replace Workspace rules",
		Variant: gui.ButtonPrimary, Disabled: cr.rulesBusy, Padding: gui.NewPadding(3, 10, 3, 10),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).acceptChangeReviewRules(ctx.Window)
			ctx.Consume()
		},
	})
	cfg.Footer = modalFooterLayout([]gui.View{cancel}, []gui.View{replace})
	return cfg
}

// ---- Rules YAML ------------------------------------------------------------

func workspaceRuleYAML(rule changereview.WorkspaceRule) string {
	examples := make([]string, 0, len(rule.Examples))
	for _, example := range rule.Examples {
		examples = append(examples, changereview.ReviewJSONQuote(example))
	}
	return fmt.Sprintf("  - categoryId: %s\n    when: %s\n    rationale: %s\n    examples: [%s]",
		rule.CategoryID, changereview.ReviewJSONQuote(rule.When), changereview.ReviewJSONQuote(rule.Rationale), strings.Join(examples, ", "))
}

func changeReviewRulesYAML(saved *changereview.StoredRules) string {
	schemaVersion := 2
	fallbackCategory := "otherChanges"
	var categories []changereview.CategoryDefinition
	var baseline []changereview.BaselineRule
	var rules []changereview.WorkspaceRule
	if saved != nil {
		schemaVersion = saved.SchemaVersion
		if saved.FallbackCategory != "" {
			fallbackCategory = string(saved.FallbackCategory)
		}
		categories = saved.Categories
		baseline = saved.BaselineRules
		rules = saved.WorkspaceRules
	}
	lines := []string{
		fmt.Sprintf("schemaVersion: %d", schemaVersion),
		"fallbackCategory: " + fallbackCategory,
		"categories:",
	}
	if len(categories) > 0 {
		for _, category := range categories {
			lines = append(lines, fmt.Sprintf("  - id: %s\n    label: %s\n    description: %s",
				category.ID, changereview.ReviewJSONQuote(category.Label), changereview.ReviewJSONQuote(category.Description)))
		}
	} else {
		lines = append(lines,
			`  - { id: lockfiles, label: "Lockfiles", description: "Dependency lockfiles and resolved versions." }`,
			`  - { id: generated, label: "Generated", description: "Generated or mechanically produced files." }`,
			`  - { id: agentAssets, label: "Agent assets", description: "AI agent instructions, skills, agent definitions, and integrations." }`,
			`  - { id: dataFixtures, label: "Data / fixtures", description: "Data files and non-executable test fixtures." }`,
			`  - { id: tests, label: "Tests", description: "Test code and test-support files." }`,
			`  - { id: docs, label: "Docs", description: "Documentation and help text." }`,
			`  - { id: configCi, label: "Config / CI", description: "Build, editor, automation, and CI configuration." }`,
			`  - { id: dependencies, label: "Dependencies", description: "Dependency manifests and package metadata." }`,
			`  - { id: sourceCode, label: "Source code", description: "Application and library implementation." }`,
			`  - { id: otherChanges, label: "Other changes", description: "Fallback for paths without a more specific match." }`,
		)
	}
	lines = append(lines, "baselineRules:")
	if len(baseline) > 0 {
		for _, rule := range baseline {
			lines = append(lines, fmt.Sprintf("  - categoryId: %s\n    matcher: %s\n    description: %s",
				rule.CategoryID, changereview.ReviewJSONQuote(rule.Matcher), changereview.ReviewJSONQuote(rule.Description)))
		}
	} else {
		lines = append(lines,
			`  - { categoryId: lockfiles, matcher: "recognized lockfile basenames", description: "Dependency lockfiles and resolved versions." }`,
			`  - { categoryId: generated, matcher: "generated path/filename or linguist-generated at HEAD", description: "Generated or mechanically produced files." }`,
			`  - { categoryId: agentAssets, matcher: "recognized agent instructions and plugin paths", description: "AI agent assets." }`,
			`  - { categoryId: dataFixtures, matcher: "explicit data path segments; generic *.json after specific rules", description: "Data files and non-executable test fixtures." }`,
			`  - { categoryId: tests, matcher: "test path/name conventions", description: "Test code and test-support files." }`,
			`  - { categoryId: docs, matcher: "docs path segments or documentation extensions", description: "Documentation and help text." }`,
			`  - { categoryId: configCi, matcher: "known CI/config paths and basenames", description: "Build, editor, automation, and CI configuration." }`,
			`  - { categoryId: dependencies, matcher: "recognized dependency manifest basenames", description: "Dependency manifests and package metadata." }`,
			`  - { categoryId: sourceCode, matcher: "recognized source extensions after higher-priority rules", description: "Application and library implementation." }`,
		)
	}
	lines = append(lines, "workspaceRules:")
	if len(rules) > 0 {
		for _, rule := range rules {
			lines = append(lines, workspaceRuleYAML(rule))
		}
	} else {
		lines = append(lines, "  []")
	}
	return strings.Join(lines, "\n")
}

func changeReviewCandidateYAML(proposal changereview.DiscoveryResult) string {
	rules := proposal.WorkspaceRules
	if len(rules) == 0 {
		return "workspaceRules: []"
	}
	lines := []string{"workspaceRules:"}
	for _, rule := range rules {
		lines = append(lines, workspaceRuleYAML(rule))
	}
	return strings.Join(lines, "\n")
}

// ---- Rendering: navigator --------------------------------------------------

func (s *appState) reviewPanelNavigator(window *gui.Window, cr *changeReviewState) gui.View {
	theme := gui.CurrentTheme()
	search := appInput(gui.InputCfg{
		ID: "change-review-search", Placeholder: "Search changed files (all layers)",
		A11YCfg: gui.A11YCfg{A11YLabel: "Search changed files across all layers"},
		Text:    cr.search, Sizing: gui.FillFit,
		OnTextChanged: func(value string, ctx gui.EventCtx) {
			cr.search = value
			cr.invalidateDiffPlan()
			if ctx.Window != nil {
				ctx.Window.InvalidateLayout()
			}
		},
	})
	unviewed := appCheckbox(gui.CheckboxCfg{
		ID: "change-review-unviewed-only", Label: "Unviewed only",
		A11YCfg:  gui.A11YCfg{A11YLabel: "Show unviewed files only"},
		Selected: cr.showUnviewedOnly,
		OnClick: func(ctx gui.EventCtx) {
			cr.showUnviewedOnly = !cr.showUnviewedOnly
			cr.invalidateDiffPlan()
			if ctx.Window != nil {
				ctx.Window.InvalidateLayout()
			}
			ctx.Consume()
		},
	})
	var body []gui.View
	for index := range cr.repos {
		repo := &cr.repos[index]
		if repo.ComparisonError != nil && *repo.ComparisonError != "" {
			body = append(body, gui.Text(gui.TextCfg{
				ID:        fmt.Sprintf("change-review-repo-error-%d", index),
				Text:      fmt.Sprintf("%s: %s", repo.Name, *repo.ComparisonError),
				TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			}))
		}
	}
	if len(cr.repos) == 0 {
		message := "This workspace has no repositories to review."
		if cr.err != nil {
			message = cr.err.Error()
		}
		body = append(body, gui.Text(gui.TextCfg{
			ID: "change-review-no-repositories", Text: message,
			TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	} else {
		if cr.allRepositoriesEmpty() {
			message := "No changed files against the selected comparison branch or in the working tree."
			if cr.readOnly {
				message = "No changed files in this pull request."
			} else if cr.anyComparisonError() {
				message = "No working-tree changes to list. Comparison diff is unavailable."
			}
			body = append(body, gui.Text(gui.TextCfg{
				ID: "change-review-empty", Text: message, TextStyle: theme.TextStyleBodySmall,
				Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			}))
		}
		body = append(body, s.reviewPanelLayersView(window, cr))
		if cr.hasFiles() && cr.visibleFileCount() == 0 && cr.searchQuery() == "" {
			message := "No changes match the selected layers."
			if cr.showUnviewedOnly {
				message = "No unviewed files in the selected layers."
			}
			body = append(body, gui.Text(gui.TextCfg{
				ID: "change-review-no-layer-match", Text: message,
				TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			}))
		}
	}
	list := appScrollable(gui.ContainerCfg{
		ID: "change-review-navigator-scroll", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly,
	}, gui.NewPadding(2, 0, reviewNavigatorInset, 0), 3, body)
	return gui.Column(gui.ContainerCfg{
		ID: "change-review-navigator", Sizing: gui.FillFill,
		Padding:    gui.NewPadding(reviewNavigatorInset, 0, 0, reviewNavigatorInset),
		SizeBorder: gui.NoBorder, Spacing: gui.SpacingPx(4),
		Content: []gui.View{
			gui.Column(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NewPadding(0, reviewNavigatorInset, 0, 0),
				Spacing: gui.SpacingPx(4), SizeBorder: gui.NoBorder,
				Content: []gui.View{search, unviewed},
			}),
			list,
		},
	})
}

func changeReviewLayerVisibleFileCount(cr *changeReviewState, layer changereview.ReviewLayer, query string) int {
	count := 0
	for _, repo := range cr.repos {
		for _, file := range repo.Files {
			if reviewFilePrimaryLayer(file) != layer {
				continue
			}
			if query != "" && !cr.fileMatchesSearch(file, query) {
				continue
			}
			if cr.showUnviewedOnly && file.Viewed {
				continue
			}
			count++
		}
	}
	return count
}

func changeReviewLayerHeadingButton(window *gui.Window, layer changereview.ReviewLayer, count int, selected bool, isAll bool) gui.View {
	theme := gui.CurrentTheme()
	label := reviewLayerLabel(layer)
	a11yLabel := fmt.Sprintf("Select %s layer (%d files)", label, count)
	if isAll {
		label = "All changes"
		a11yLabel = fmt.Sprintf("Show all changed files (%d)", count)
	}
	labelStyle := theme.TextStyleBodySmall
	if selected {
		labelStyle = labelStyle.Bold()
	}
	var id string
	if isAll {
		id = "change-review-all-layers"
	} else {
		id = stableWidgetID("change-review-layer-select", string(layer))
	}
	button := appListRowButton(gui.ButtonCfg{
		ID:      id,
		A11YCfg: gui.A11YCfg{A11YLabel: a11yLabel},
		A11YState: func() gui.AccessState {
			if selected {
				return gui.AccessStateSelected
			}
			return 0
		}(),
		Disabled: count == 0,
		Content: []gui.View{gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4),
			VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: label, TextStyle: labelStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				gui.Text(gui.TextCfg{Text: strconv.Itoa(count), TextStyle: theme.TextStyleBodySmall, Sizing: gui.FitFit}),
			},
		})},
		Variant: gui.ButtonGhost, Sizing: gui.FillFit, Padding: gui.NewPadding(2, 4, 2, 4),
		SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			current := gui.State[appState](ctx.Window)
			if isAll {
				current.selectChangeReviewAllLayers(ctx.Window)
			} else {
				current.selectChangeReviewLayer(ctx.Window, layer, ctx.Event.Modifiers&gui.ModShift != 0)
			}
			ctx.Consume()
		},
	})
	return button
}

func (s *appState) reviewPanelLayerGroupView(window *gui.Window, cr *changeReviewState, layer changereview.ReviewLayer, count int, selected, expanded, showDisclosure bool, query string) gui.View {
	headingParts := []gui.View{changeReviewLayerHeadingButton(window, layer, count, selected, false)}
	if showDisclosure {
		disclosureIcon := "chevronRight"
		if expanded {
			disclosureIcon = "chevron"
		}
		disclosureState := gui.AccessStateNone
		if expanded {
			disclosureState = gui.AccessStateExpanded
		}
		disclosureLabel := "Expand " + reviewLayerLabel(layer) + " files"
		if expanded {
			disclosureLabel = "Collapse " + reviewLayerLabel(layer) + " files"
		}
		headingParts = append(headingParts, appIconButton(appIconButtonConfig{
			ID:   stableWidgetID("change-review-layer-disclose", string(layer)),
			Icon: disclosureIcon, A11YLabel: disclosureLabel, A11YState: disclosureState,
			Variant: gui.ButtonGhost,
			// Manual user-requested look-and-feel override; never set Flat unless explicitly asked.
			Flat: true, Size: 22, IconSize: 12, Disabled: count == 0,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).toggleChangeReviewLayerExpanded(layer)
				ctx.Consume()
			},
		}))
	}
	heading := gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(2),
		VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder, Content: headingParts,
	})
	content := []gui.View{heading}
	if expanded && count > 0 {
		content = append(content, s.reviewPanelLayerFilesView(window, cr, layer))
	}
	return gui.Column(gui.ContainerCfg{
		ID: stableWidgetID("change-review-layer-group", string(layer)), Sizing: gui.FillFit,
		Padding: gui.NoPadding, Spacing: gui.SpacingPx(1), SizeBorder: gui.NoBorder, Content: content,
	})
}

func (s *appState) reviewPanelLayersView(window *gui.Window, cr *changeReviewState) gui.View {
	theme := gui.CurrentTheme()
	counts := reviewLayerCounts(cr.repos)
	query := cr.searchQuery()
	var groups []gui.View
	if query != "" {
		matchingLayers := 0
		totalMatches := 0
		for _, layer := range reviewDisplayLayers {
			visible := changeReviewLayerVisibleFileCount(cr, layer, query)
			if visible == 0 {
				continue
			}
			matchingLayers++
			totalMatches += visible
			groups = append(groups, s.reviewPanelLayerGroupView(window, cr, layer, visible,
				reviewLayerSelected(cr.selectedLayers, layer), true, false, query))
		}
		if matchingLayers == 0 {
			return gui.Column(gui.ContainerCfg{
				ID: "change-review-layers", Sizing: gui.FillFit, SizeBorder: gui.NoBorder,
				Content: []gui.View{gui.Text(gui.TextCfg{
					ID:        "change-review-search-empty",
					Text:      fmt.Sprintf("No changed files match “%s” in any layer.", strings.TrimSpace(cr.search)),
					TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				})},
			})
		}
		groups = append([]gui.View{gui.Text(gui.TextCfg{
			ID:        "change-review-search-scope",
			Text:      fmt.Sprintf("Searching all layers · %d matching file(s)", totalMatches),
			TextStyle: theme.TextStyleBodySmall, Sizing: gui.FillFit,
		})}, groups...)
		return gui.Column(gui.ContainerCfg{
			ID: "change-review-layers", Sizing: gui.FillFit, Padding: gui.NoPadding,
			SizeBorder: gui.NoBorder, Spacing: gui.SpacingPx(2),
			A11YCfg: gui.A11YCfg{A11YLabel: "Review search results"}, Content: groups,
		})
	}
	total := 0
	selectedSet := map[changereview.ReviewLayer]bool{}
	for _, layer := range cr.selectedLayers {
		selectedSet[layer] = true
	}
	for _, layer := range reviewDisplayLayers {
		total += counts[layer]
	}
	allSelected := changeReviewAllLayersSelected(selectedSet, counts)
	groups = append(groups, changeReviewLayerHeadingButton(window, "", total, allSelected, true))
	for _, layer := range reviewDisplayLayers {
		count := counts[layer]
		selected := reviewLayerSelected(cr.selectedLayers, layer)
		expanded := cr.expandedLayers[layer]
		visible := changeReviewLayerVisibleFileCount(cr, layer, "")
		showFiles := expanded && visible > 0
		groups = append(groups, s.reviewPanelLayerGroupView(window, cr, layer, count, selected, showFiles, true, ""))
	}
	return gui.Column(gui.ContainerCfg{
		ID: "change-review-layers", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(2), SizeBorder: gui.NoBorder,
		A11YCfg: gui.A11YCfg{A11YLabel: "Review layers"}, Content: groups,
	})
}

type reviewTreeNode struct {
	Name     string
	Path     string
	RepoID   string
	File     *changereview.ReviewFile
	Children []*reviewTreeNode
}

func buildReviewTree(repoID string, files []changereview.ReviewFile) []*reviewTreeNode {
	var roots []*reviewTreeNode
	for index := range files {
		file := files[index]
		parts := strings.Split(file.Path, "/")
		nodes := &roots
		prefix := ""
		for i, part := range parts {
			if prefix == "" {
				prefix = part
			} else {
				prefix += "/" + part
			}
			if i == len(parts)-1 {
				fileCopy := file
				*nodes = append(*nodes, &reviewTreeNode{Name: part, Path: file.Path, RepoID: repoID, File: &fileCopy})
				break
			}
			var found *reviewTreeNode
			for _, node := range *nodes {
				if node.File == nil && node.RepoID == repoID && node.Path == prefix {
					found = node
					break
				}
			}
			if found == nil {
				found = &reviewTreeNode{Name: part, Path: prefix, RepoID: repoID}
				*nodes = append(*nodes, found)
			}
			nodes = &found.Children
		}
	}
	return roots
}

func reviewTreeLeafCount(node *reviewTreeNode) int {
	if node.File != nil {
		return 1
	}
	total := 0
	for _, child := range node.Children {
		total += reviewTreeLeafCount(child)
	}
	return total
}

const (
	reviewTreeIndent       float32 = 14
	reviewNavigatorInset   float32 = 4
	reviewTreeRowLeftInset float32 = 2
)

// reviewTreeGuides draws one subtle 1px vertical line per ancestor level so
// deeply nested review files remain readable in the narrow navigator.
func reviewTreeGuides(key string, level int) gui.View {
	if level <= 0 {
		return nil
	}
	guides := make([]gui.View, 0, level)
	for index := 0; index < level; index++ {
		guides = append(guides, gui.Row(gui.ContainerCfg{
			ID:         stableWidgetID("change-review-indent-guide", fmt.Sprintf("%s|%d", key, index)),
			Sizing:     gui.FixedFill,
			Width:      reviewTreeIndent,
			Padding:    gui.NewPadding(0, 6, 0, 7),
			SizeBorder: gui.NoBorder,
			Content: []gui.View{gui.Row(gui.ContainerCfg{
				Sizing: gui.FixedFill, Width: 1, Color: appTreeGuideColor(), SizeBorder: gui.NoBorder,
			})},
		}))
	}
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FixedFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		SizeBorder: gui.NoBorder, Content: guides,
	})
}

func reviewTreeRow(key string, level int, button gui.View, color gui.Color, radius float32) gui.View {
	rowContent := []gui.View{}
	if guides := reviewTreeGuides(key, level); guides != nil {
		rowContent = append(rowContent, guides)
	}
	rowContent = append(rowContent, button)
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(0, 2, 0, reviewTreeRowLeftInset), Spacing: gui.SpacingPx(2),
		VAlign: gui.VAlignMiddle, Color: color, Radius: gui.RadiusPx(radius),
		SizeBorder: gui.NoBorder, Content: rowContent,
	})
}

func reviewStatusShort(status string) string {
	switch status {
	case "untracked":
		return "U"
	case "conflicted":
		return "!"
	case "changed", "":
		return "M"
	case "M", "A", "D", "R", "C", "T":
		return status
	}
	if len(status) > 0 {
		return strings.ToUpper(status[:1])
	}
	return "M"
}

func reviewStatusBadge(status string) gui.View {
	cfg := gui.BadgeCfg{
		Label:     reviewStatusShort(status),
		TextStyle: gui.TextStyle{Size: 10},
		Padding:   gui.NewPadding(1, 4, 1, 4),
	}
	switch status {
	case "A":
		cfg.Variant = gui.BadgeSuccess
	case "D", "conflicted":
		cfg.Variant = gui.BadgeError
	case "untracked", "R", "C":
		cfg.Variant = gui.BadgeInfo
	}
	return gui.Badge(cfg)
}

func reviewStatusDetailLabel(file changereview.ReviewFile) string {
	if strings.TrimSpace(file.StatusDetail) != "" {
		return file.StatusDetail
	}
	if file.ChangeSource == "branch" {
		return "Committed branch change"
	}
	if file.Status == "untracked" {
		return "Untracked file"
	}
	if file.Status == "conflicted" {
		return "Merge conflict"
	}
	return "Working tree change"
}

func reviewMatchingPathRule(cr *changeReviewState, repoID, path string) *changereview.PathPatternRule {
	for index := range cr.pathRules {
		rule := &cr.pathRules[index]
		if rule.RepositoryID != "" && rule.RepositoryID != repoID {
			continue
		}
		if changereview.PathPatternMatches(rule.Pattern, path) {
			return rule
		}
	}
	return nil
}

func reviewFileRuleHint(cr *changeReviewState, repo *changereview.ReviewRepository, path string) string {
	if reviewMatchingPathRule(cr, repo.RepositoryID, path) != nil {
		return "rule"
	}
	if reviewMatchingOverride(repo, path) != nil {
		return "override"
	}
	return ""
}

func reviewFolderRuleHint(cr *changeReviewState, repo *changereview.ReviewRepository, path string) string {
	probe := strings.TrimSuffix(path, "/") + "/__review_probe__"
	if reviewMatchingPathRule(cr, repo.RepositoryID, probe) != nil {
		return "rule"
	}
	if reviewMatchingOverride(repo, probe) != nil {
		return "override"
	}
	return ""
}

func (s *appState) reviewPanelLayerFilesView(window *gui.Window, cr *changeReviewState, layer changereview.ReviewLayer) gui.View {
	theme := gui.CurrentTheme()
	query := cr.searchQuery()
	var items []gui.View
	multipleRepos := len(cr.repos) > 1
	for repoIndex := range cr.repos {
		repo := &cr.repos[repoIndex]
		var layerFiles []changereview.ReviewFile
		for _, file := range repo.Files {
			if reviewFilePrimaryLayer(file) != layer {
				continue
			}
			if query != "" && !cr.fileMatchesSearch(file, query) {
				continue
			}
			if cr.showUnviewedOnly && file.Viewed {
				continue
			}
			layerFiles = append(layerFiles, file)
		}
		if len(layerFiles) == 0 {
			continue
		}
		if multipleRepos {
			items = append(items, gui.Text(gui.TextCfg{
				ID:   stableWidgetID("change-review-repo-heading", repo.RepositoryID+"|"+string(layer)),
				Text: repo.Name, TextStyle: theme.TextStyleBodySmall.Bold(),
				Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			}))
		}
		var branchFiles, localFiles []changereview.ReviewFile
		for _, file := range layerFiles {
			if file.ChangeSource == "branch" {
				branchFiles = append(branchFiles, file)
			} else {
				localFiles = append(localFiles, file)
			}
		}
		renderGroup := func(groupFiles []changereview.ReviewFile, groupKey string) []gui.View {
			if len(groupFiles) == 0 {
				return nil
			}
			var rows []gui.View
			nodes := buildReviewTree(repo.RepositoryID, groupFiles)
			var renderNodes func([]*reviewTreeNode, int)
			renderNodes = func(nodes []*reviewTreeNode, level int) {
				for _, node := range nodes {
					if node.File != nil {
						file := *node.File
						key := reviewFileKey(repo.RepositoryID, file)
						selected := cr.selected == key
						fileLabelStyle := theme.TextStyleBodySmall
						if selected {
							fileLabelStyle = fileLabelStyle.Bold()
						} else if file.Viewed {
							fileLabelStyle.Color = mutedIconColor()
						}
						content := []gui.View{
							reviewStatusBadge(file.Status),
							gui.Text(gui.TextCfg{
								ID: stableWidgetID("change-review-file-name", key), Text: node.Name,
								TextStyle: fileLabelStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
							}),
						}
						if hint := reviewFileRuleHint(cr, repo, file.Path); hint != "" {
							content = append(content, gui.Text(gui.TextCfg{
								Text: hint, TextStyle: theme.TextStyleBodySmall, Sizing: gui.FitFit,
							}))
						}
						btn := appListRowButton(gui.ButtonCfg{
							ID:      stableWidgetID("change-review-file", key),
							A11YCfg: gui.A11YCfg{A11YLabel: "Select file " + file.Path},
							A11YState: func() gui.AccessState {
								if selected {
									return gui.AccessStateSelected
								}
								return 0
							}(),
							Content: []gui.View{gui.Row(gui.ContainerCfg{
								Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(3), VAlign: gui.VAlignMiddle,
								SizeBorder: gui.NoBorder, Content: content,
							})},
							Variant: gui.ButtonGhost, Sizing: gui.FillFit,
							Padding:    gui.NewPadding(2, 4, 2, 0),
							SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
							OnClick: func(ctx gui.EventCtx) {
								gui.State[appState](ctx.Window).selectChangeReviewFile(ctx.Window, repo.RepositoryID, file)
								ctx.Consume()
							},
						})
						var row gui.View = reviewTreeRow("file|"+key, level, btn, gui.Color{}, 2)
						row = s.withReviewContextMenu(window, cr, row, repo.RepositoryID, file.Path, "file", groupKey+"|"+key)
						rows = append(rows, row)
						continue
					}
					folderKey := groupKey + "\x00" + node.Path
					expanded := !cr.collapsedFolders[folderKey]
					icon := "chevronRight"
					folderIcon := "folder"
					if expanded {
						icon = "chevron"
						folderIcon = "folderOpen"
					}
					folderItems := []gui.View{
						appIcon(icon, 11, appButtonIconColor(gui.ButtonGhost)),
						appDecorativeIcon(folderIcon, 11),
						gui.Text(gui.TextCfg{Text: node.Name, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
					}
					if !expanded {
						folderItems = append(folderItems, gui.Text(gui.TextCfg{
							Text:      strconv.Itoa(reviewTreeLeafCount(node)),
							TextStyle: theme.TextStyleBodySmall, Sizing: gui.FitFit,
						}))
					}
					if hint := reviewFolderRuleHint(cr, repo, node.Path); hint != "" {
						folderItems = append(folderItems, gui.Text(gui.TextCfg{
							Text: hint, TextStyle: theme.TextStyleBodySmall, Sizing: gui.FitFit,
						}))
					}
					stateFlags := gui.AccessStateNone
					if expanded {
						stateFlags = gui.AccessStateExpanded
					}
					folderButton := appListRowButton(gui.ButtonCfg{
						ID:        stableWidgetID("change-review-folder", folderKey),
						A11YCfg:   gui.A11YCfg{A11YLabel: "Folder " + node.Path},
						A11YState: stateFlags,
						Content: []gui.View{gui.Row(gui.ContainerCfg{
							Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(3), VAlign: gui.VAlignMiddle,
							SizeBorder: gui.NoBorder, Content: folderItems,
						})},
						Variant: gui.ButtonGhost, Sizing: gui.FillFit,
						Padding:    gui.NewPadding(1, 4, 1, 0),
						SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
						OnClick: func(ctx gui.EventCtx) {
							if cr.collapsedFolders == nil {
								cr.collapsedFolders = map[string]bool{}
							}
							cr.collapsedFolders[folderKey] = !cr.collapsedFolders[folderKey]
							ctx.Consume()
						},
					})
					folderRowView := reviewTreeRow("folder|"+folderKey, level, folderButton, gui.Color{}, 0)
					folderRow := s.withReviewContextMenu(window, cr, folderRowView, repo.RepositoryID, node.Path, "directory", groupKey+"|"+folderKey)
					rows = append(rows, folderRow)
					if expanded {
						renderNodes(node.Children, level+1)
					}
				}
			}
			renderNodes(nodes, 0)
			return rows
		}
		if len(branchFiles) > 0 {
			items = append(items, renderGroup(branchFiles, stableWidgetID("change-review-branch", repo.RepositoryID+"|"+string(layer)))...)
		}
		if len(localFiles) > 0 {
			localKey := stableWidgetID("change-review-local", repo.RepositoryID+"|"+string(layer))
			collapsedKey := repo.RepositoryID + "|" + string(layer) + "|local"
			collapsed := cr.collapsedLocal[collapsedKey]
			icon := "chevron"
			if collapsed {
				icon = "chevronRight"
			}
			stateFlags := gui.AccessStateExpanded
			if collapsed {
				stateFlags = gui.AccessStateNone
			}
			heading := appListRowButton(gui.ButtonCfg{
				ID:        stableWidgetID("change-review-local-heading", collapsedKey),
				A11YCfg:   gui.A11YCfg{A11YLabel: fmt.Sprintf("Local changes (%d)", len(localFiles))},
				A11YState: stateFlags,
				Content: []gui.View{
					appIcon(icon, 12, appButtonIconColor(gui.ButtonGhost)),
					gui.Text(gui.TextCfg{Text: fmt.Sprintf("Local changes (%d)", len(localFiles)), Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				},
				Variant: gui.ButtonGhost, Sizing: gui.FitFit,
				Padding: gui.NewPadding(2, 4, 2, 4), SizeBorder: gui.NoBorder,
				Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
				OnClick: func(ctx gui.EventCtx) {
					if cr.collapsedLocal == nil {
						cr.collapsedLocal = map[string]bool{}
					}
					cr.collapsedLocal[collapsedKey] = !cr.collapsedLocal[collapsedKey]
					ctx.Consume()
				},
			})
			items = append(items, heading)
			if !collapsed {
				items = append(items, renderGroup(localFiles, localKey)...)
			}
		}
	}
	if len(items) == 0 {
		return gui.Row(gui.ContainerCfg{Sizing: gui.FitFit, Padding: gui.NoPadding})
	}
	return gui.Column(gui.ContainerCfg{
		ID: stableWidgetID("change-review-layer-files", string(layer)), Sizing: gui.FillFit,
		Padding: gui.NoPadding, Spacing: gui.SpacingPx(1), SizeBorder: gui.NoBorder, Content: items,
	})
}

// ---- Rendering: context menu overrides -------------------------------------

func reviewMatchingOverride(repo *changereview.ReviewRepository, path string) *changereview.PathCategoryOverride {
	if repo == nil {
		return nil
	}
	var best *changereview.PathCategoryOverride
	for index := range repo.PathOverrides {
		entry := &repo.PathOverrides[index]
		if entry.Scope == "file" && entry.Path == path {
			return entry
		}
	}
	for index := range repo.PathOverrides {
		entry := &repo.PathOverrides[index]
		if entry.Scope == "directory" && strings.HasPrefix(path, entry.Path+"/") {
			if best == nil || len(entry.Path) > len(best.Path) {
				best = entry
			}
		}
	}
	return best
}

func reviewDirectOverride(repo *changereview.ReviewRepository, path, scope string) bool {
	if repo == nil {
		return false
	}
	for _, entry := range repo.PathOverrides {
		if entry.Scope == scope && entry.Path == path {
			return true
		}
	}
	return false
}

func (s *appState) withReviewContextMenu(window *gui.Window, cr *changeReviewState, child gui.View, repoID, path, scope, instanceKey string) gui.View {
	if cr == nil || cr.readOnly {
		return child
	}
	var repo *changereview.ReviewRepository
	for index := range cr.repos {
		if cr.repos[index].RepositoryID == repoID {
			repo = &cr.repos[index]
			break
		}
	}
	key := instanceKey + "|" + repoID + "|" + scope + "|" + path
	var items []gui.MenuItemCfg
	heading := "Mark file as (adds a rule)"
	if scope == "directory" {
		heading = "Mark folder as (adds a rule)"
	}
	items = append(items, gui.MenuSubtitle(heading))
	if scope == "file" && repo != nil {
		for _, file := range repo.Files {
			if file.Path == path {
				items = append(items, gui.MenuSubtitle("Current category: "+reviewLayerLabel(reviewFilePrimaryLayer(file))))
				break
			}
		}
	}
	rulePath := path
	if scope == "directory" {
		rulePath = strings.TrimSuffix(path, "/") + "/__review_probe__"
	}
	if rule := reviewMatchingPathRule(cr, repoID, rulePath); rule != nil {
		text := fmt.Sprintf("Matches rule: %s → %s", rule.Pattern, reviewLayerLabel(rule.CategoryID))
		items = append(items, gui.MenuSubtitle(text))
	}
	if effective := reviewMatchingOverride(repo, path); effective != nil {
		text := "Saved override: " + reviewLayerLabel(effective.CategoryID)
		if effective.Scope == "directory" {
			text += " · " + effective.Path
		}
		items = append(items, gui.MenuSubtitle(text))
	}
	for _, layer := range reviewMenuLayers {
		category := layer
		items = append(items, gui.MenuItemCfg{
			ID:   stableWidgetID("change-review-ctx-category", key+"|"+string(layer)),
			Text: "Mark as " + reviewLayerLabel(layer) + "…",
			Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).openChangeReviewRuleEditor(ctx.Window, repoID, path, scope, category)
			},
		})
	}
	if reviewDirectOverride(repo, path, scope) {
		clearText := "Remove saved file override"
		if scope == "directory" {
			clearText = "Remove saved folder override"
		}
		items = append(items, gui.MenuItemCfg{
			ID:   stableWidgetID("change-review-ctx-clear", key),
			Text: clearText,
			Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).removeChangeReviewOverride(ctx.Window, repoID, path, scope)
			},
		})
	}
	items = append(items, gui.MenuItemCfg{
		ID:   stableWidgetID("change-review-ctx-cancel", key),
		Text: "Cancel",
	})
	return appContextMenu(window, gui.ContextMenuCfg{
		ID: stableWidgetID("change-review-ctx", key), Sizing: gui.FillFit, Padding: gui.NoPadding,
		Colors: appMenuPopoverColors(), ColorSelect: torOSMenuHighlight, ColorTextOnSelect: torOSMenuInk,
		Items: appMenuSeparatedItems(items), Content: []gui.View{child},
	})
}

// ---- Rendering: diff pane --------------------------------------------------

var diffHunkHeaderPattern = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)

type diffLineKind int

const (
	diffContext diffLineKind = iota
	diffAddition
	diffDeletion
)

type parsedDiffLine struct {
	kind   diffLineKind
	text   string
	oldNum int
	newNum int
	hasOld bool
	hasNew bool
}

type parsedHunk struct {
	header string
	lines  []parsedDiffLine
}

const diffTabWidth = 4

// expandDiffTabs turns tab characters into spaces at fixed tab stops. The
// go-gui text shaper draws a raw tab as a missing-glyph box, so diff rows
// expand tabs before display while still measuring them as monospace text.
func expandDiffTabs(text string) string {
	if !strings.Contains(text, "\t") {
		return text
	}
	var builder strings.Builder
	builder.Grow(len(text) + diffTabWidth)
	column := 0
	for _, r := range text {
		if r == '\t' {
			spaces := diffTabWidth - column%diffTabWidth
			for index := 0; index < spaces; index++ {
				builder.WriteByte(' ')
			}
			column += spaces
			continue
		}
		builder.WriteRune(r)
		column++
	}
	return builder.String()
}

func parseReviewDiff(text string) []parsedHunk {
	rawLines := strings.Split(text, "\n")
	if len(rawLines) > 0 && rawLines[len(rawLines)-1] == "" {
		rawLines = rawLines[:len(rawLines)-1]
	}
	var hunks []parsedHunk
	current := -1
	oldRemaining, newRemaining := 0, 0
	oldLine, newLine := 0, 0
	for _, raw := range rawLines {
		line := strings.TrimSuffix(raw, "\r")
		if match := diffHunkHeaderPattern.FindStringSubmatch(line); match != nil {
			oldStart, _ := strconv.Atoi(match[1])
			oldCount := 1
			if match[2] != "" {
				oldCount, _ = strconv.Atoi(match[2])
			}
			newStart, _ := strconv.Atoi(match[3])
			newCount := 1
			if match[4] != "" {
				newCount, _ = strconv.Atoi(match[4])
			}
			hunks = append(hunks, parsedHunk{header: expandDiffTabs(line)})
			current = len(hunks) - 1
			oldRemaining, newRemaining = oldCount, newCount
			oldLine, newLine = oldStart, newStart
			continue
		}
		if current < 0 || (oldRemaining <= 0 && newRemaining <= 0) {
			continue
		}
		if strings.HasPrefix(line, `\`) {
			continue
		}
		if line == "" {
			// Treat an empty line inside a hunk as an empty context line.
			line = " "
		}
		prefix := line[0]
		content := line[1:]
		switch prefix {
		case '+':
			if newRemaining <= 0 {
				continue
			}
			hunks[current].lines = append(hunks[current].lines, parsedDiffLine{
				kind: diffAddition, text: expandDiffTabs(content), newNum: newLine, hasNew: true,
			})
			newLine++
			newRemaining--
		case '-':
			if oldRemaining <= 0 {
				continue
			}
			hunks[current].lines = append(hunks[current].lines, parsedDiffLine{
				kind: diffDeletion, text: expandDiffTabs(content), oldNum: oldLine, hasOld: true,
			})
			oldLine++
			oldRemaining--
		case ' ':
			if oldRemaining <= 0 || newRemaining <= 0 {
				continue
			}
			hunks[current].lines = append(hunks[current].lines, parsedDiffLine{
				kind: diffContext, text: expandDiffTabs(content), oldNum: oldLine, newNum: newLine, hasOld: true, hasNew: true,
			})
			oldLine++
			newLine++
			oldRemaining--
			newRemaining--
		}
	}
	return hunks
}

type splitDiffCell struct {
	has  bool
	kind diffLineKind
	num  int
	text string
}

type splitDiffRow struct {
	left  splitDiffCell
	right splitDiffCell
}

func splitRowsForHunk(hunk parsedHunk) []splitDiffRow {
	var rows []splitDiffRow
	var deletions, additions []parsedDiffLine
	flush := func() {
		count := len(deletions)
		if len(additions) > count {
			count = len(additions)
		}
		for index := 0; index < count; index++ {
			var row splitDiffRow
			if index < len(deletions) {
				line := deletions[index]
				row.left = splitDiffCell{has: true, kind: line.kind, num: line.oldNum, text: line.text}
			}
			if index < len(additions) {
				line := additions[index]
				row.right = splitDiffCell{has: true, kind: line.kind, num: line.newNum, text: line.text}
			}
			rows = append(rows, row)
		}
		deletions = nil
		additions = nil
	}
	for _, line := range hunk.lines {
		switch line.kind {
		case diffDeletion:
			deletions = append(deletions, line)
		case diffAddition:
			additions = append(additions, line)
		default:
			flush()
			rows = append(rows, splitDiffRow{
				left:  splitDiffCell{has: true, kind: diffContext, num: line.oldNum, text: line.text},
				right: splitDiffCell{has: true, kind: diffContext, num: line.newNum, text: line.text},
			})
		}
	}
	flush()
	return rows
}

func diffTextStyle() gui.TextStyle {
	theme := gui.CurrentTheme()
	style := theme.Mono(theme.TextStyleCodeSmall)
	style.Size = 12
	style.Color = gui.RGB(31, 35, 40)
	return style
}

func diffGutterStyle() gui.TextStyle {
	style := diffTextStyle()
	style.Size = 11
	style.Color = gui.RGB(110, 119, 129)
	style.Align = gui.TextAlignRight
	return style
}

func diffHunkStyle() gui.TextStyle {
	style := diffTextStyle()
	style.Size = 11
	style.Color = gui.RGB(35, 75, 110)
	return style
}

func diffLineBackground(kind diffLineKind) gui.Color {
	switch kind {
	case diffAddition:
		return gui.RGB(230, 255, 236)
	case diffDeletion:
		return gui.RGB(255, 235, 233)
	default:
		return torOSPage
	}
}

func diffHunkBackground() gui.Color      { return gui.RGB(221, 244, 255) }
func diffEmptyCellBackground() gui.Color { return torOSPage }

func diffGutterCell(text string, width float32) gui.View {
	return gui.Row(gui.ContainerCfg{
		Width: width, Sizing: gui.FixedFit, Padding: gui.NewPadding(0, 4, 0, 4),
		HAlign: gui.HAlignRight, Content: []gui.View{gui.Text(gui.TextCfg{
			Text: text, TextStyle: diffGutterStyle(), Sizing: gui.FitFit,
		})},
	})
}

func renderReviewHunkRow(headerText string) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(1, 8, 1, 8),
		Color: diffHunkBackground(), Content: []gui.View{gui.Text(gui.TextCfg{
			Text: headerText, TextStyle: diffHunkStyle(), Mode: gui.TextModeWrapKeepSpaces, Sizing: gui.FillFit,
		})},
	})
}

func renderUnifiedLineRow(line parsedDiffLine) gui.View {
	oldText, newText, sign := "", "", " "
	if line.hasOld {
		oldText = strconv.Itoa(line.oldNum)
	}
	if line.hasNew {
		newText = strconv.Itoa(line.newNum)
	}
	switch line.kind {
	case diffAddition:
		sign = "+"
	case diffDeletion:
		sign = "-"
	}
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.NoSpacing,
		Color: diffLineBackground(line.kind),
		Content: []gui.View{
			diffGutterCell(oldText, 44),
			diffGutterCell(newText, 44),
			gui.Row(gui.ContainerCfg{
				Width: 14, Sizing: gui.FixedFit, Padding: gui.NoPadding,
				Content: []gui.View{gui.Text(gui.TextCfg{Text: sign, TextStyle: diffTextStyle(), Sizing: gui.FitFit})},
			}),
			gui.Text(gui.TextCfg{Text: line.text, TextStyle: diffTextStyle(), Mode: gui.TextModeWrapKeepSpaces, Sizing: gui.FillFit}),
		},
	})
}

func parseReviewDiffEntry(text string) *reviewDiffCacheEntry {
	entry := &reviewDiffCacheEntry{text: text, hunks: parseReviewDiff(text)}
	for _, hunk := range entry.hunks {
		for _, line := range hunk.lines {
			switch line.kind {
			case diffAddition:
				entry.additions++
			case diffDeletion:
				entry.deletions++
			}
		}
	}
	return entry
}

func (entry *reviewDiffCacheEntry) ensureSplitRows() {
	if entry.splitDone {
		return
	}
	entry.splitRows = make([][]splitDiffRow, len(entry.hunks))
	for index, hunk := range entry.hunks {
		entry.splitRows[index] = splitRowsForHunk(hunk)
	}
	entry.splitDone = true
}

func reviewFileCanShowFullContext(file changereview.ReviewFile) bool {
	return file.Diff != nil && file.DiffError == nil && file.Status != "untracked" && file.Status != "conflicted"
}

// reviewStatusDetailDisplay keeps the plain-language detail concise enough to
// sit on one header line; the full status detail remains on reviewFile.
func reviewStatusDetailDisplay(file changereview.ReviewFile) string {
	text := reviewStatusDetailLabel(file)
	for _, rewrite := range []struct{ prefix, replacement string }{
		{"Committed new file", "Committed new"},
		{"Committed modification", "Committed edit"},
		{"Committed deletion", "Committed deleted"},
		{"Committed rename", "Committed renamed"},
		{"Committed copy", "Committed copied"},
		{"Staged and unstaged changes", "Staged + unstaged"},
		{"Staged new file", "Staged new"},
		{"Staged modification", "Staged edit"},
		{"Staged deletion", "Staged deleted"},
		{"Staged rename", "Staged renamed"},
		{"Staged copy", "Staged copied"},
		{"Unstaged new file", "Unstaged new"},
		{"Unstaged modification", "Unstaged edit"},
		{"Unstaged deletion", "Unstaged deleted"},
		{"Unstaged rename", "Unstaged renamed"},
		{"Unstaged copy", "Unstaged copied"},
	} {
		if strings.HasPrefix(text, rewrite.prefix) {
			return rewrite.replacement + strings.TrimPrefix(text, rewrite.prefix)
		}
	}
	return text
}

func reviewHeaderPathDisplay(window *gui.Window, path string, style gui.TextStyle, maxWidth float32) string {
	if window == nil || maxWidth <= 0 || window.TextWidth(path, style) <= maxWidth {
		return path
	}
	const ellipsis = "…"
	if window.TextWidth(ellipsis, style) > maxWidth {
		return ellipsis
	}
	runes := []rune(path)
	best := ellipsis
	lo, hi := 1, len(runes)
	for lo <= hi {
		mid := (lo + hi) / 2
		candidate := ellipsis + string(runes[len(runes)-mid:])
		if window.TextWidth(candidate, style) <= maxWidth {
			best = candidate
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best
}

func reviewHeaderEndTruncatedDisplay(window *gui.Window, text string, style gui.TextStyle, maxWidth float32) string {
	if window == nil || maxWidth <= 0 || window.TextWidth(text, style) <= maxWidth {
		return text
	}
	const ellipsis = "…"
	if window.TextWidth(ellipsis, style) > maxWidth {
		return ellipsis
	}
	runes := []rune(text)
	best := ellipsis
	lo, hi := 0, len(runes)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		candidate := string(runes[:mid]) + ellipsis
		if window.TextWidth(candidate, style) <= maxWidth {
			best = candidate
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return best
}

func (s *appState) reviewFileHeaderView(window *gui.Window, state *appState, repo *changereview.ReviewRepository, file changereview.ReviewFile, pinned bool, hasStats bool, statsAdd, statsDel int, availableWidth float32) gui.View {
	return s.reviewFileHeaderViewForPanel(window, &state.changeReview, repo, file, pinned, hasStats, statsAdd, statsDel, availableWidth)
}

func (s *appState) reviewFileHeaderViewForPanel(window *gui.Window, cr *changeReviewState, repo *changereview.ReviewRepository, file changereview.ReviewFile, pinned bool, hasStats bool, statsAdd, statsDel int, availableWidth float32) gui.View {
	theme := gui.CurrentTheme()
	small := theme.TextStyleBodySmall
	pathStyle := theme.TextStyleBody.Bold()
	repoID, path := repo.RepositoryID, file.Path
	key := reviewFileKey(repoID, file)
	busyKey := repoID + "\x00" + path
	fullKey := key
	prefix := "file-header"
	if pinned {
		prefix = "pinned-file-header"
	}
	headerID := stableWidgetID(prefix, key)
	detailText := reviewStatusDetailDisplay(file)
	statsText := reviewLineCountsText(statsAdd, statsDel)
	canFull := reviewFileCanShowFullContext(file)
	fullLabel := "Full file"
	if cr.fullContextOn[fullKey] {
		fullLabel = "Changes only"
	}
	const headerPadding = float32(8)
	const headerSpacing = float32(5)
	const badgeWidth = float32(18)
	makePathView := func(budget float32) gui.View {
		pathDisplay := path
		if availableWidth > 0 {
			if budget < 8 {
				budget = 8
			}
			pathDisplay = reviewHeaderPathDisplay(window, path, pathStyle, budget)
		}
		return gui.Row(gui.ContainerCfg{
			ID:     stableWidgetID(prefix+"-path-clip", key),
			Sizing: gui.FillFit, Clip: true, Padding: gui.NoPadding, Spacing: gui.NoSpacing,
			VAlign: gui.VAlignMiddle,
			Content: []gui.View{gui.Text(gui.TextCfg{
				ID: stableWidgetID(prefix+"-path", key), Text: pathDisplay, TextStyle: pathStyle,
				Mode: gui.TextModeSingleLine, Sizing: gui.FitFit, Clip: true,
				Focusable: true, FocusSkip: true,
			})},
		})
	}
	detailView := func(text string) gui.View {
		return gui.Text(gui.TextCfg{
			ID: stableWidgetID(prefix+"-detail", key), Text: text,
			TextStyle: small, Mode: gui.TextModeSingleLine, Sizing: gui.FitFit, Clip: true,
			Focusable: true, FocusSkip: true,
		})
	}
	statsView := func() gui.View {
		return gui.Text(gui.TextCfg{
			ID: stableWidgetID(prefix+"-stats", key), Text: statsText,
			TextStyle: small, Mode: gui.TextModeSingleLine, Sizing: gui.FitFit, Focusable: true, FocusSkip: true,
		})
	}
	repoView := func(text string) gui.View {
		return gui.Text(gui.TextCfg{
			ID: stableWidgetID(prefix+"-repo", key), Text: text, TextStyle: small,
			Mode: gui.TextModeSingleLine, Sizing: gui.FitFit, Clip: true,
			Focusable: true, FocusSkip: true,
		})
	}
	actionViews := func() []gui.View {
		views := []gui.View{appCheckbox(gui.CheckboxCfg{
			ID: stableWidgetID(prefix+"-viewed", key), Label: "Viewed",
			A11YCfg:  gui.A11YCfg{A11YLabel: "Viewed " + path},
			Selected: file.Viewed, Disabled: cr.viewedBusy[busyKey],
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).toggleChangeReviewViewed(ctx.Window, repoID, path, !file.Viewed)
				ctx.Consume()
			},
		})}
		if canFull {
			views = append(views, appActionButton(gui.ButtonCfg{
				ID: stableWidgetID(prefix+"-full", key), Label: fullLabel,
				Padding: gui.NewPadding(2, 6, 2, 6),
				A11YCfg: gui.A11YCfg{A11YLabel: fullLabel + " for " + path},
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).toggleChangeReviewFullContext(ctx.Window, repoID, path, reviewFileSource(file))
					ctx.Consume()
				},
			}))
		}
		return append(views,
			appIconButton(appIconButtonConfig{
				ID: stableWidgetID(prefix+"-copy", key), Icon: "copy", A11YLabel: "Copy path " + path,
				Variant: gui.ButtonGhost, Size: 22, IconSize: 12,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).copyChangeReviewPath(ctx.Window, path)
					ctx.Consume()
				},
			}),
			appIconButton(appIconButtonConfig{
				ID: stableWidgetID(prefix+"-open", key), Icon: "external", A11YLabel: "Open path " + path,
				Variant: gui.ButtonGhost, Size: 22, IconSize: 12,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).openChangeReviewPath(ctx.Window, repoID, path)
					ctx.Consume()
				},
			}),
		)
	}

	// A narrow diff pane cannot fit the path and all controls on one line.
	// Keep the path and metadata readable there and move the actions onto a
	// following row when they do not fit; each text item stays single-line and
	// truncates instead of wrapping.
	compactThreshold := float32(440)
	if len(cr.repos) > 1 {
		compactThreshold = 500
	}
	if availableWidth > 0 && availableWidth < compactThreshold {
		textWidth := func(text string, style gui.TextStyle) float32 {
			if window == nil {
				return float32(len([]rune(text))) * 7
			}
			return window.TextWidth(text, style)
		}
		innerWidth := availableWidth - headerPadding*2
		if innerWidth < 1 {
			innerWidth = 1
		}
		statsWidth := float32(0)
		if hasStats {
			statsWidth = textWidth(statsText, small)
		}
		topGaps := headerSpacing
		if hasStats {
			topGaps += headerSpacing
		}
		pathBudget := innerWidth - badgeWidth - statsWidth - topGaps
		topContent := []gui.View{reviewStatusBadge(file.Status), makePathView(pathBudget)}
		if hasStats {
			topContent = append(topContent, statsView())
		}
		topRow := gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(headerSpacing),
			VAlign: gui.VAlignMiddle, Content: topContent,
		})

		const actionSpacing = float32(4)
		actionCount := 3
		if canFull {
			actionCount++
		}
		actionsWidth := textWidth("Viewed", small) + 44 + 22 + 22 + float32(actionCount-1)*actionSpacing
		if canFull {
			actionsWidth += textWidth(fullLabel, small) + 30
		}
		multipleRepos := len(cr.repos) > 1
		repoWidth := float32(0)
		metaGap := float32(0)
		if multipleRepos {
			repoWidth = textWidth(repo.Name, small)
			metaGap = actionSpacing
		}
		detailWidth := textWidth(detailText, small)
		actions := actionViews()
		metadataRow := []gui.View{detailView(detailText)}
		if multipleRepos {
			metadataRow = append(metadataRow, repoView(repo.Name))
		}
		rows := []gui.View{topRow}
		combinedWidth := detailWidth + metaGap + repoWidth + actionSpacing + actionsWidth
		if combinedWidth <= innerWidth {
			metadataRow = append(metadataRow, actions...)
			rows = append(rows, gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(actionSpacing),
				VAlign: gui.VAlignMiddle, Content: metadataRow,
			}))
		} else {
			repoDisplay := repo.Name
			if multipleRepos {
				repoBudget := repoWidth
				if repoBudget > innerWidth*0.4 {
					repoBudget = innerWidth * 0.4
				}
				if repoBudget < 24 {
					repoBudget = 24
				}
				repoDisplay = reviewHeaderEndTruncatedDisplay(window, repo.Name, small, repoBudget)
				repoWidth = textWidth(repoDisplay, small)
			}
			detailBudget := innerWidth
			if multipleRepos {
				detailBudget = innerWidth - repoWidth - actionSpacing
				if detailBudget < 1 {
					detailBudget = 1
				}
			}
			metadataRow = []gui.View{detailView(reviewHeaderEndTruncatedDisplay(window, detailText, small, detailBudget))}
			if multipleRepos {
				metadataRow = append(metadataRow, repoView(repoDisplay))
			}
			rows = append(rows, gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(actionSpacing),
				VAlign: gui.VAlignMiddle, Content: metadataRow,
			}))
			rows = append(rows, gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(actionSpacing),
				VAlign: gui.VAlignMiddle, Content: actions,
			}))
		}
		return gui.Column(gui.ContainerCfg{
			ID: headerID, Sizing: gui.FillFit, Padding: gui.NewPadding(4, headerPadding, 4, headerPadding),
			Spacing: gui.SpacingPx(4), Color: theme.ColorPanel, Content: rows,
		})
	}

	fixedWidth := headerPadding*2 + 8 + badgeWidth + 22 + 22
	detailWidth := float32(100)
	if window != nil {
		detailWidth = window.TextWidth(detailText, small)
		fixedWidth += detailWidth
		if hasStats {
			fixedWidth += window.TextWidth(statsText, small)
		}
		if len(cr.repos) > 1 {
			fixedWidth += window.TextWidth(repo.Name, small)
		}
		fixedWidth += window.TextWidth("Viewed", small) + 36
		if canFull {
			fixedWidth += window.TextWidth(fullLabel, small) + 28
		}
	} else {
		fixedWidth += 320
	}
	itemCount := 6
	if hasStats {
		itemCount++
	}
	if len(cr.repos) > 1 {
		itemCount++
	}
	if canFull {
		itemCount++
	}
	fixedWidth += float32(itemCount-1) * headerSpacing
	showDetail := true
	if availableWidth > 0 && availableWidth-fixedWidth < 72 {
		showDetail = false
		fixedWidth -= detailWidth + headerSpacing
	}
	content := []gui.View{reviewStatusBadge(file.Status), makePathView(availableWidth - fixedWidth)}
	if showDetail {
		content = append(content, detailView(detailText))
	}
	if hasStats {
		content = append(content, statsView())
	}
	if len(cr.repos) > 1 {
		content = append(content, repoView(repo.Name))
	}
	content = append(content, actionViews()...)
	return gui.Row(gui.ContainerCfg{
		ID: headerID, Sizing: gui.FillFit, Padding: gui.NewPadding(5, headerPadding, 5, headerPadding),
		Spacing: gui.SpacingPx(headerSpacing), VAlign: gui.VAlignMiddle, Color: theme.ColorPanel,
		Content: content,
	})
}

func (s *appState) reviewPanelDiffPaneWidth(window *gui.Window, cr *changeReviewState) float32 {
	content := navigatorContentWidthForPanel(window, cr)
	available := navigatorAvailableWidthForPanel(window, cr)
	first := float32(s.effectiveNavigatorWidth())
	if first > content*0.6 {
		first = content * 0.6
	}
	if first < minNavigatorWidth {
		first = minNavigatorWidth
	}
	if first > maxNavigatorWidth {
		first = maxNavigatorWidth
	}
	if available-first < 280 {
		first = available - 280
	}
	if first < minNavigatorWidth {
		first = minNavigatorWidth
	}
	if first > maxNavigatorWidth {
		first = maxNavigatorWidth
	}
	second := available - first
	if second < 0 {
		second = 0
	}
	return second
}

func renderSplitCell(cell splitDiffCell, width float32) gui.View {
	bg := diffEmptyCellBackground()
	text := " "
	gutter := ""
	if cell.has {
		bg = diffLineBackground(cell.kind)
		text = cell.text
		gutter = strconv.Itoa(cell.num)
	}
	return gui.Row(gui.ContainerCfg{
		Width: width, Sizing: gui.FixedFill, Padding: gui.NoPadding, Spacing: gui.NoSpacing,
		Color: bg, VAlign: gui.VAlignTop,
		Content: []gui.View{
			diffGutterCell(gutter, 40),
			gui.Text(gui.TextCfg{Text: text, TextStyle: diffTextStyle(), Mode: gui.TextModeWrapKeepSpaces, Sizing: gui.FillFit}),
		},
	})
}

func renderSplitRow(row splitDiffRow, half float32) gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.NoSpacing, VAlign: gui.VAlignTop,
		Content: []gui.View{renderSplitCell(row.left, half), renderSplitCell(row.right, half)},
	})
}

func reviewLineCountsText(additions, deletions int) string {
	return fmt.Sprintf("+%d −%d", additions, deletions)
}

func reviewDiffEntryFor(cr *changeReviewState, variant, key, text string) *reviewDiffCacheEntry {
	cacheKey := variant + "\x00" + key
	if cr.diffCache == nil {
		cr.diffCache = map[string]*reviewDiffCacheEntry{}
	}
	if entry := cr.diffCache[cacheKey]; entry != nil && entry.text == text {
		return entry
	}
	entry := parseReviewDiffEntry(text)
	cr.diffCache[cacheKey] = entry
	return entry
}

func reviewFileLineCounts(cr *changeReviewState, repoID string, file changereview.ReviewFile) (bool, int, int) {
	if cr == nil || file.Diff == nil || file.DiffError != nil {
		return false, 0, 0
	}
	entry := reviewDiffEntryFor(cr, "compact", reviewFileKey(repoID, file), *file.Diff)
	return true, entry.additions, entry.deletions
}

func reviewPanelLineTotals(cr *changeReviewState) (hasStats bool, additions, deletions int) {
	for repoIndex := range cr.repos {
		repo := &cr.repos[repoIndex]
		for _, file := range repo.Files {
			if ok, add, del := reviewFileLineCounts(cr, repo.RepositoryID, file); ok {
				hasStats = true
				additions += add
				deletions += del
			}
		}
	}
	return hasStats, additions, deletions
}

func (s *appState) ensureChangeReviewDiffPlan() {
	s.ensureReviewDiffPlan(s.activeReviewPanel())
}

func (s *appState) ensureReviewDiffPlan(cr *changeReviewState) {
	plan := &cr.diffPlan
	if plan.valid {
		return
	}
	plan.valid = true
	plan.items = plan.items[:0]
	if plan.fileIndex == nil {
		plan.fileIndex = map[string]int{}
	} else {
		clear(plan.fileIndex)
	}
	if cr.diffCache == nil {
		cr.diffCache = map[string]*reviewDiffCacheEntry{}
	}
	if cr.largeRevealed == nil {
		cr.largeRevealed = map[string]bool{}
	}
	entries := cr.visibleEntries()
	mode := s.effectiveChangeReviewMode()
	appendItem := func(item reviewDiffListItem) {
		plan.items = append(plan.items, item)
	}
	for _, visible := range entries {
		file := cr.repos[visible.RepoIndex].Files[visible.FileIndex]
		key := visible.Key
		plan.fileIndex[key] = len(plan.items)
		var compact *reviewDiffCacheEntry
		hasStats := file.Diff != nil && file.DiffError == nil
		statsAdd, statsDel := 0, 0
		if hasStats {
			compact = reviewDiffEntryFor(cr, "compact", key, *file.Diff)
			statsAdd, statsDel = compact.additions, compact.deletions
		}
		appendItem(reviewDiffListItem{
			key: "header\x00" + key, fileKey: key, kind: reviewDiffItemHeader,
			repoIndex: visible.RepoIndex, fileIndex: visible.FileIndex,
			hasStats: hasStats, statsAdd: statsAdd, statsDel: statsDel,
		})
		appendSectionEnd := func() {
			appendItem(reviewDiffListItem{key: "end\x00" + key, fileKey: key, kind: reviewDiffItemSectionEnd})
		}
		if file.Viewed {
			appendSectionEnd()
			continue
		}
		if file.Diff == nil || file.DiffError != nil {
			appendItem(reviewDiffListItem{
				key: "notice\x00unavailable\x00" + key, fileKey: key, kind: reviewDiffItemNotice,
				notice: reviewDiffNoticeUnavailable, repoIndex: visible.RepoIndex, fileIndex: visible.FileIndex,
			})
			appendSectionEnd()
			continue
		}
		changedLines := statsAdd + statsDel
		fullOn := cr.fullContextOn[key]
		if changedLines > changeReviewLargeChangeLines && !cr.largeRevealed[key] && !fullOn {
			appendItem(reviewDiffListItem{
				key: "notice\x00large\x00" + key, fileKey: key, kind: reviewDiffItemNotice,
				notice: reviewDiffNoticeLargeHidden, repoIndex: visible.RepoIndex, fileIndex: visible.FileIndex,
				hasStats: true, statsAdd: statsAdd, statsDel: statsDel,
			})
			appendSectionEnd()
			continue
		}
		bodyEntry := compact
		variant := "compact"
		if fullOn {
			if fullEntry := cr.fullDiff[key]; fullEntry != nil {
				if fullEntry.loading {
					appendItem(reviewDiffListItem{
						key: "notice\x00loading\x00" + key, fileKey: key, kind: reviewDiffItemNotice,
						notice: reviewDiffNoticeFullLoading, repoIndex: visible.RepoIndex, fileIndex: visible.FileIndex,
					})
				} else if fullEntry.loaded && fullEntry.err != nil {
					appendItem(reviewDiffListItem{
						key: "notice\x00full-error\x00" + key, fileKey: key, kind: reviewDiffItemNotice,
						notice: reviewDiffNoticeFullError, repoIndex: visible.RepoIndex, fileIndex: visible.FileIndex,
					})
				} else if fullEntry.loaded && fullEntry.err == nil && fullEntry.text != "" {
					bodyEntry = reviewDiffEntryFor(cr, "full", key, fullEntry.text)
					variant = "full"
				}
			}
		}
		if bodyEntry == nil || len(bodyEntry.hunks) == 0 {
			appendItem(reviewDiffListItem{
				key: "notice\x00no-diff\x00" + key, fileKey: key, kind: reviewDiffItemNotice,
				notice: reviewDiffNoticeNoDiff, repoIndex: visible.RepoIndex, fileIndex: visible.FileIndex,
			})
			appendSectionEnd()
			continue
		}
		if mode == changeReviewModeSplit {
			bodyEntry.ensureSplitRows()
		}
		for hunkIndex, hunk := range bodyEntry.hunks {
			hunkKey := "hunk\x00" + variant + "\x00" + key + "\x00" + strconv.Itoa(hunkIndex)
			appendItem(reviewDiffListItem{
				key: hunkKey, fileKey: key, kind: reviewDiffItemHunk,
				entry: bodyEntry, hunkIndex: hunkIndex,
			})
			if mode == changeReviewModeSplit {
				for rowIndex := range bodyEntry.splitRows[hunkIndex] {
					appendItem(reviewDiffListItem{
						key:     "split\x00" + variant + "\x00" + key + "\x00" + strconv.Itoa(hunkIndex) + "\x00" + strconv.Itoa(rowIndex),
						fileKey: key, kind: reviewDiffItemSplit, entry: bodyEntry, hunkIndex: hunkIndex, lineIndex: rowIndex,
					})
				}
			} else {
				for lineIndex := range hunk.lines {
					appendItem(reviewDiffListItem{
						key:     "line\x00" + variant + "\x00" + key + "\x00" + strconv.Itoa(hunkIndex) + "\x00" + strconv.Itoa(lineIndex),
						fileKey: key, kind: reviewDiffItemLine, entry: bodyEntry, hunkIndex: hunkIndex, lineIndex: lineIndex,
					})
				}
			}
		}
		appendSectionEnd()
	}
}

func (s *appState) reviewDiffNoticeViewFor(cr *changeReviewState, item *reviewDiffListItem) gui.View {
	theme := gui.CurrentTheme()
	switch item.notice {
	case reviewDiffNoticeUnavailable:
		file := cr.repos[item.repoIndex].Files[item.fileIndex]
		message := "No text diff is available."
		if file.DiffError != nil && *file.DiffError != "" {
			message = *file.DiffError
		}
		return gui.Column(gui.ContainerCfg{
			ID: stableWidgetID("change-review-diff-unavailable", item.fileKey), Sizing: gui.FillFit,
			Padding: gui.NewPadding(10, 12, 10, 12), Spacing: gui.SpacingPx(4),
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: "Diff unavailable", TextStyle: theme.TextStyleBody.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				gui.Text(gui.TextCfg{Text: message, TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			},
		})
	case reviewDiffNoticeFullLoading:
		return gui.Column(gui.ContainerCfg{
			ID: stableWidgetID("change-review-full-loading", item.fileKey), Sizing: gui.FillFit, Padding: gui.NewPadding(4, 10, 4, 10),
			Content: []gui.View{gui.Text(gui.TextCfg{
				Text: "Loading full file context…", TextStyle: theme.TextStyleBodySmall,
				Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			})},
		})
	case reviewDiffNoticeFullError:
		message := "Full file context unavailable. Showing changed sections."
		if entry := cr.fullDiff[item.fileKey]; entry != nil && entry.err != nil {
			message = fmt.Sprintf("Full file context unavailable: %s. Showing changed sections.", entry.err.Error())
		}
		return gui.Column(gui.ContainerCfg{
			ID: stableWidgetID("change-review-full-error", item.fileKey), Sizing: gui.FillFit, Padding: gui.NewPadding(4, 10, 4, 10),
			Content: []gui.View{gui.Text(gui.TextCfg{
				Text: message, TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			})},
		})
	case reviewDiffNoticeNoDiff:
		return gui.Column(gui.ContainerCfg{
			ID: stableWidgetID("change-review-no-text-diff", item.fileKey), Sizing: gui.FillFit,
			Padding: gui.NewPadding(10, 12, 10, 12),
			Content: []gui.View{gui.Text(gui.TextCfg{
				Text: "No textual differences for this file.", TextStyle: theme.TextStyleBodySmall,
				Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			})},
		})
	case reviewDiffNoticeLargeHidden:
		filePath := ""
		if item.repoIndex >= 0 && item.repoIndex < len(cr.repos) &&
			item.fileIndex >= 0 && item.fileIndex < len(cr.repos[item.repoIndex].Files) {
			filePath = cr.repos[item.repoIndex].Files[item.fileIndex].Path
		}
		return gui.Column(gui.ContainerCfg{
			ID: stableWidgetID("change-review-large-hidden", item.fileKey), Sizing: gui.FillFit,
			Padding: gui.NewPadding(8, 12, 8, 12), Spacing: gui.SpacingPx(4),
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					ID: stableWidgetID("change-review-large-hidden-title", item.fileKey), Text: "Large change hidden",
					TextStyle: theme.TextStyleBody.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit,
					Focusable: true, FocusSkip: true,
				}),
				gui.Row(gui.ContainerCfg{
					Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
					Content: []gui.View{
						gui.Text(gui.TextCfg{
							ID:        stableWidgetID("change-review-large-hidden-meta", item.fileKey),
							Text:      fmt.Sprintf("%s changed lines (default limit %d).", reviewLineCountsText(item.statsAdd, item.statsDel), changeReviewLargeChangeLines),
							TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
							Focusable: true, FocusSkip: true,
						}),
						appActionButton(gui.ButtonCfg{
							ID: stableWidgetID("change-review-large-show", item.fileKey), Label: "Show diff",
							Padding: gui.NewPadding(2, 6, 2, 6),
							A11YCfg: gui.A11YCfg{A11YLabel: "Show large diff for " + filePath},
							OnClick: func(ctx gui.EventCtx) {
								gui.State[appState](ctx.Window).revealChangeReviewLargeFile(ctx.Window, item.fileKey)
								ctx.Consume()
							},
						}),
					},
				}),
			},
		})
	}
	return gui.Row(gui.ContainerCfg{Sizing: gui.FitFit, Padding: gui.NoPadding})
}

// scrollChangeReviewDiffByKey applies a keyboard scroll key to the continuous
// diff. It reports whether the key was handled. Available to the focused diff
// host and, through the window fallback scroll commands, to focusable text
// labels inside the diff pane whose own key handling leaves these keys
// unhandled.
func changeReviewDiffScrollList(window *gui.Window) (string, bool) {
	if window == nil {
		return "", false
	}
	ids := window.ResolveID("change-review-diff-scroll")
	if len(ids) == 0 {
		return "", false
	}
	return ids[0], true
}

func changeReviewScrollDelta(key gui.KeyCode) (float32, bool) {
	theme := gui.CurrentTheme()
	line := theme.ScrollDeltaLine * theme.ScrollMultiplier
	page := theme.ScrollDeltaPage * theme.ScrollMultiplier
	switch key {
	case gui.KeyUp:
		return line, true
	case gui.KeyDown:
		return -line, true
	case gui.KeyPageUp:
		return page, true
	case gui.KeyPageDown:
		return -page, true
	}
	return 0, false
}

func (s *appState) scrollChangeReviewDiffByKey(e *gui.Event, window *gui.Window) bool {
	if e == nil || window == nil || e.Modifiers != gui.ModNone {
		return false
	}
	listID, ok := changeReviewDiffScrollList(window)
	if !ok {
		return false
	}
	if delta, isDelta := changeReviewScrollDelta(e.KeyCode); isDelta {
		before := window.ScrollVerticalOffset(listID)
		window.ScrollVerticalBy(listID, delta)
		if window.ScrollVerticalOffset(listID) == before {
			return false
		}
	} else {
		switch e.KeyCode {
		case gui.KeyHome:
			window.ScrollVerticalTo(listID, 0)
		case gui.KeyEnd:
			window.ScrollToEnd(listID)
		default:
			return false
		}
	}
	s.activeReviewPanel().clearNavigationPin()
	window.InvalidateLayout()
	return true
}

// changeReviewScrollCommandAvailable mirrors the scroll helper's handled
// result without mutating scroll state, so the fallback command's guard does
// not claim boundary keys that scroll nothing.
func (s *appState) changeReviewScrollCommandAvailable(key gui.KeyCode, window *gui.Window) bool {
	if !s.changeReviewScrollKeysActive(window) {
		return false
	}
	listID, ok := changeReviewDiffScrollList(window)
	if !ok {
		return false
	}
	if key == gui.KeyHome || key == gui.KeyEnd {
		return true
	}
	delta, ok := changeReviewScrollDelta(key)
	if !ok {
		return false
	}
	overflow, ok := window.ScrollOverflowY(listID)
	if !ok {
		return false
	}
	offset := window.ScrollVerticalOffset(listID)
	next := offset + delta
	if next < -overflow {
		next = -overflow
	}
	if next > 0 {
		next = 0
	}
	return next != offset
}

// changeReviewScrollKeysActive reports whether scroll keys pressed while focus
// sits on selectable text or a control inside the Change Review diff pane
// should scroll the diff instead of being left unhandled.
func (s *appState) changeReviewScrollKeysActive(window *gui.Window) bool {
	return window != nil && s.activeReviewPanel().visible &&
		strings.Contains(window.FocusID(), "change-review-diff-pane:")
}

func (s *appState) reviewPanelDiffPane(window *gui.Window, cr *changeReviewState) gui.View {
	theme := gui.CurrentTheme()
	entries := cr.visibleEntries()
	if len(entries) == 0 {
		message := "Select a changed file"
		if cr.searchQuery() != "" {
			message = fmt.Sprintf("No changed files match “%s” in any layer.", strings.TrimSpace(cr.search))
		} else if cr.hasFiles() && cr.showUnviewedOnly {
			message = "No unviewed files in the selected layers."
		} else if cr.hasFiles() {
			message = "No changes match the selected layers."
		}
		return gui.Column(gui.ContainerCfg{
			ID: "change-review-diff-pane", Sizing: gui.FillFill, Color: torOSPage,
			Padding: gui.NewPadding(8, 12, 8, 12),
			Content: []gui.View{gui.Text(gui.TextCfg{
				Text: message, TextStyle: theme.TextStyleBodySmall,
				Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			})},
		})
	}
	viewed, total := reviewViewedProgress(cr.repos)
	percent := float32(0)
	if total > 0 {
		percent = float32(viewed) / float32(total)
	}
	visibleText := fmt.Sprintf("%d of %d viewed", viewed, total)
	if len(entries) != total {
		visibleText += fmt.Sprintf(" · %d visible", len(entries))
	}
	navBar := gui.Row(gui.ContainerCfg{
		ID: "change-review-diff-toolbar", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 10, 4, 10),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			appProgressBar(gui.ProgressBarCfg{
				ID: "change-review-progress-bar", Percent: percent, Width: 90, Height: 6,
				Text: "Viewed progress", A11YCfg: gui.A11YCfg{A11YLabel: visibleText},
			}),
			gui.Text(gui.TextCfg{ID: "change-review-progress-text", Text: visibleText, TextStyle: theme.TextStyleBodySmall, Sizing: gui.FitFit}),
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}),
			appLabeledIconButton(appLabeledIconButtonConfig{
				ID: "change-review-prev-file", Label: "Previous", A11YLabel: "Previous changed file",
				Disabled: len(entries) < 2,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).stepChangeReviewFile(ctx.Window, -1, false)
					ctx.Consume()
				},
			}),
			appLabeledIconButton(appLabeledIconButtonConfig{
				ID: "change-review-next-file", Label: "Next", A11YLabel: "Next changed file",
				Disabled: len(entries) < 2,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).stepChangeReviewFile(ctx.Window, 1, false)
					ctx.Consume()
				},
			}),
			appLabeledIconButton(appLabeledIconButtonConfig{
				ID: "change-review-next-unviewed", Label: "Next unviewed", A11YLabel: "Go to next unviewed file",
				Disabled: viewed >= total,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).stepChangeReviewFile(ctx.Window, 1, true)
					ctx.Consume()
				},
			}),
		},
	})
	paneWidth := s.reviewPanelDiffPaneWidth(window, cr)
	var pinnedHeader gui.View = gui.Row(gui.ContainerCfg{Sizing: gui.FitFit, Padding: gui.NoPadding})
	if repoIndex, fileIndex, ok := cr.pinnedSelection(); ok {
		repo := &cr.repos[repoIndex]
		file := repo.Files[fileIndex]
		hasStats := file.Diff != nil && file.DiffError == nil
		statsAdd, statsDel := 0, 0
		if hasStats {
			entry := reviewDiffEntryFor(cr, "compact", reviewFileKey(repo.RepositoryID, file), *file.Diff)
			statsAdd, statsDel = entry.additions, entry.deletions
		}
		pinnedHeader = s.reviewFileHeaderViewForPanel(window, cr, repo, file, true, hasStats, statsAdd, statsDel, paneWidth)
	}
	s.ensureReviewDiffPlan(cr)
	items := cr.diffPlan.items
	cr.diffFrameRows = cr.diffFrameRows[:0]
	if cr.diffPlan.staleHeights {
		if ids := window.ResolveID("change-review-diff-scroll"); len(ids) > 0 {
			window.InvalidateListHeights(ids[0])
			cr.diffPlan.staleHeights = false
		}
	}
	// A wheel or trackpad scroll over a diff row is explicit user intent: drop
	// any programmatic navigation pin so the header follows that scroll. The
	// event stays unconsumed so the enclosing VirtualList still scrolls it.
	// go-gui steps its wheel latch aside over a shape with OnMouseScroll, so a
	// stream rewalks the tree; the diff has no enclosing scroll container today,
	// which keeps that cost small enough to accept for the immediate pin clear.
	clearNavigationPin := func(ctx gui.EventCtx) {
		cr.clearNavigationPin()
	}
	itemView := func(index int, width float32) gui.View {
		content := gui.View(gui.Row(gui.ContainerCfg{Sizing: gui.FitFit, Padding: gui.NoPadding}))
		if index >= 0 && index < len(items) {
			item := &items[index]
			switch item.kind {
			case reviewDiffItemHeader:
				repo := &cr.repos[item.repoIndex]
				file := cr.repos[item.repoIndex].Files[item.fileIndex]
				headerWidth := width
				if headerWidth <= 0 {
					headerWidth = paneWidth
				}
				header := s.reviewFileHeaderViewForPanel(window, cr, repo, file, false, item.hasStats, item.statsAdd, item.statsDel, headerWidth)
				content = gui.Column(gui.ContainerCfg{
					ID: stableWidgetID("change-review-file-section", item.fileKey), Sizing: gui.FillFit,
					Padding: gui.NoPadding, Spacing: gui.NoSpacing,
					Content: []gui.View{header, gui.Separator(gui.SeparatorCfg{Inset: gui.NoPadding})},
				})
			case reviewDiffItemHunk:
				if item.entry != nil && item.hunkIndex >= 0 && item.hunkIndex < len(item.entry.hunks) {
					content = renderReviewHunkRow(item.entry.hunks[item.hunkIndex].header)
				}
			case reviewDiffItemLine:
				if item.entry != nil && item.hunkIndex >= 0 && item.hunkIndex < len(item.entry.hunks) {
					lines := item.entry.hunks[item.hunkIndex].lines
					if item.lineIndex >= 0 && item.lineIndex < len(lines) {
						content = renderUnifiedLineRow(lines[item.lineIndex])
					}
				}
			case reviewDiffItemSplit:
				if item.entry != nil && item.hunkIndex >= 0 && item.hunkIndex < len(item.entry.splitRows) {
					rows := item.entry.splitRows[item.hunkIndex]
					if item.lineIndex >= 0 && item.lineIndex < len(rows) {
						splitWidth := width
						if splitWidth <= 0 {
							splitWidth = paneWidth
						}
						half := splitWidth / 2
						if half < 1 {
							half = 1
						}
						content = renderSplitRow(rows[item.lineIndex], half)
					}
				}
			case reviewDiffItemNotice:
				content = s.reviewDiffNoticeViewFor(cr, item)
			case reviewDiffItemSectionEnd:
				content = gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(0, 8, 0, 8)})
			}
		}
		rowFileKey := ""
		if index >= 0 && index < len(items) {
			rowFileKey = items[index].fileKey
		}
		recordBounds := func(ctx gui.EventCtx) {
			if ctx.Window == nil || ctx.Layout == nil || ctx.Layout.Shape == nil {
				return
			}
			cr.diffFrameRows = append(cr.diffFrameRows, reviewDiffRowBounds{
				fileKey: rowFileKey,
				top:     ctx.Layout.Shape.Y,
				height:  ctx.Layout.Shape.Height,
			})
		}
		return gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.NoSpacing,
			OnMouseScroll: clearNavigationPin, AmendLayout: recordBounds, Content: []gui.View{content},
		})
	}
	list := gui.VirtualList(gui.VirtualListCfg{
		ID: "change-review-diff-scroll", Sizing: gui.FillFill,
		ItemCount: len(items),
		ItemKey: func(index int) string {
			if index < 0 || index >= len(items) {
				return ""
			}
			return items[index].key
		},
		ItemView:      itemView,
		Padding:       gui.NoPadding,
		SizeBorder:    gui.NoBorder,
		Radius:        gui.NoRadius,
		Color:         torOSPage,
		FocusDisabled: true,
		A11YCfg:       gui.A11YCfg{A11YLabel: "All changed-file diffs"},
	})
	trackPinnedHeader := func(ctx gui.EventCtx) {
		if ctx.Window == nil || ctx.Layout == nil || ctx.Layout.Shape == nil {
			return
		}
		c := cr
		rows := c.diffFrameRows
		c.diffFrameRows = c.diffFrameRows[:0]
		if len(rows) == 0 {
			return
		}
		const pinnedProbeInset = float32(4)
		probe := ctx.Layout.Shape.Y + pinnedProbeInset
		topKey := ""
		firstBelow := ""
		for index := range rows {
			bound := &rows[index]
			if bound.height <= 0 {
				continue
			}
			if bound.top <= probe && bound.top+bound.height > probe {
				topKey = bound.fileKey
				break
			}
			if firstBelow == "" && bound.top > probe {
				firstBelow = bound.fileKey
			}
		}
		if topKey == "" {
			topKey = firstBelow
		}
		if topKey == "" {
			return
		}
		if c.navTargetKey != "" {
			if topKey == c.navTargetKey {
				c.clearNavigationPin()
			} else {
				listID := ""
				if ids := ctx.Window.ResolveID("change-review-diff-scroll"); len(ids) > 0 {
					listID = ids[0]
				}
				offset := float32(0)
				if listID != "" {
					offset = ctx.Window.ScrollVerticalOffset(listID)
				}
				away, toward := c.navigationOffsetMovement(topKey, offset)
				if c.navObservedTopKey == "" {
					c.navObservedTopKey = topKey
					c.navObservedOffset = offset
					c.hasNavObservedOffset = true
					return
				}
				if topKey == c.navObservedTopKey && !away {
					if toward {
						c.navObservedOffset = offset
					}
					return
				}
				c.clearNavigationPin()
			}
		}
		if topKey != c.pinnedFileKey {
			c.pinnedFileKey = topKey
			ctx.Window.InvalidateLayout()
		}
	}
	// Keyboard scrolling works while the diff pane holds focus. The host owns
	// focus and keys because the virtualized list itself opts out of focus and
	// would navigate row indices instead of scrolling the viewport. Focusable
	// text inside the pane forwards unhandled keys through the window fallback
	// scroll commands registered by registerAppWindowCommands.
	keyboardScroll := func(ctx gui.EventCtx) {
		if ctx.Window == nil || ctx.Event == nil {
			return
		}
		if gui.State[appState](ctx.Window).scrollChangeReviewDiffByKey(ctx.Event, ctx.Window) {
			ctx.Consume()
		}
	}
	listHost := gui.Column(gui.ContainerCfg{
		ID: "change-review-diff-list-host", Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.NoSpacing,
		Focusable: true, A11YCfg: gui.A11YCfg{A11YLabel: "Changed-file diff"},
		OnKeyDown: keyboardScroll, AmendLayout: trackPinnedHeader, Content: []gui.View{list},
	})
	return gui.Column(gui.ContainerCfg{
		ID: "change-review-diff-pane", Sizing: gui.FillFill, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(0), Color: torOSPage,
		Content: []gui.View{navBar, gui.Separator(gui.SeparatorCfg{Inset: gui.NoPadding}), pinnedHeader, gui.Separator(gui.SeparatorCfg{Inset: gui.NoPadding}), listHost},
	})
}
