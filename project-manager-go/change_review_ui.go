package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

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
	proposal    discoveryResult
	visit       uint64
}

type changeReviewState struct {
	visible  bool
	visit    uint64
	loading  bool
	loaded   bool
	summary  string
	err      error
	repos    []reviewRepository
	selected string // repoID\x00source\x00path

	selectedLayers        []reviewLayer
	expandedLayers        map[reviewLayer]bool
	lastSelectionKey      string
	initialSourceExpanded bool
	collapsedFolders      map[string]bool
	collapsedLocal        map[string]bool
	search                string

	rulesReady             bool
	rules                  *storedRules
	rulesError             string
	rulesBusy              bool
	rulesActionError       string
	discoveryWarning       string
	autoDiscoveryWorkspace string
	discoveryGen           uint64
	rulesCandidate         *changeReviewRulesCandidate

	overrideBusy  bool
	overrideError string

	viewedBusy  map[string]bool
	viewedError string

	fullDiff  map[string]*changeReviewFullDiff
	reloadGen uint64
}

func reviewLayerLabel(layer reviewLayer) string {
	switch layer {
	case layerLockfiles:
		return "Lockfiles"
	case layerGenerated:
		return "Generated"
	case layerAgentAssets:
		return "Agent assets"
	case layerDataFixtures:
		return "Data / fixtures"
	case layerTests:
		return "Tests"
	case layerDocs:
		return "Docs"
	case layerConfigCi:
		return "Config / CI"
	case layerDependencies:
		return "Dependencies"
	case layerSourceCode:
		return "Source code"
	case layerOtherChanges:
		return "Other changes"
	}
	return string(layer)
}

var reviewDisplayLayers = func() []reviewLayer {
	layers := append([]reviewLayer(nil), allReviewLayers...)
	sort.SliceStable(layers, func(i, j int) bool {
		return reviewLayerLabel(layers[i]) < reviewLayerLabel(layers[j])
	})
	return layers
}()

// reviewMenuLayers mirrors app/src/views/workspace/change-review/reviewLayers.ts.
var reviewMenuLayers = []reviewLayer{
	layerLockfiles, layerGenerated, layerDataFixtures, layerTests, layerAgentAssets,
	layerDocs, layerConfigCi, layerDependencies, layerSourceCode, layerOtherChanges,
}

func reviewFileSource(file reviewFile) string {
	if file.ChangeSource != "" {
		return file.ChangeSource
	}
	return "workingTree"
}

func reviewFileKey(repoID string, file reviewFile) string {
	return repoID + "\x00" + reviewFileSource(file) + "\x00" + file.Path
}

func reviewFilePrimaryLayer(file reviewFile) reviewLayer {
	if len(file.Layers) > 0 {
		return file.Layers[0]
	}
	return layerOtherChanges
}

func reviewLayerCounts(repos []reviewRepository) map[reviewLayer]int {
	counts := make(map[reviewLayer]int, len(allReviewLayers))
	for _, category := range allReviewLayers {
		counts[category] = 0
	}
	for _, repo := range repos {
		for _, file := range repo.Files {
			counts[reviewFilePrimaryLayer(file)]++
		}
	}
	return counts
}

func changeReviewDefaultLayers(counts map[reviewLayer]int) []reviewLayer {
	if counts[layerSourceCode] > 0 {
		return []reviewLayer{layerSourceCode}
	}
	for _, layer := range reviewDisplayLayers {
		if counts[layer] > 0 {
			return []reviewLayer{layer}
		}
	}
	return nil
}

func changeReviewEffectiveLayers(requested []reviewLayer, counts map[reviewLayer]int) []reviewLayer {
	seen := map[reviewLayer]bool{}
	var result []reviewLayer
	for _, layer := range requested {
		if !validReviewLayer(layer) || counts[layer] <= 0 || seen[layer] {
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

func reviewLayerListKey(layers []reviewLayer) string {
	parts := make([]string, len(layers))
	for index, layer := range layers {
		parts[index] = string(layer)
	}
	return strings.Join(parts, ":")
}

func reviewLayerSelected(layers []reviewLayer, layer reviewLayer) bool {
	for _, item := range layers {
		if item == layer {
			return true
		}
	}
	return false
}

func reviewKeyExists(repos []reviewRepository, key string) bool {
	for _, repo := range repos {
		for _, file := range repo.Files {
			if reviewFileKey(repo.RepositoryID, file) == key {
				return true
			}
		}
	}
	return false
}

func (cr *changeReviewState) currentSelection() (int, int, bool) {
	if len(cr.repos) == 0 || len(cr.selectedLayers) == 0 {
		return 0, 0, false
	}
	selectedSet := map[reviewLayer]bool{}
	for _, layer := range cr.selectedLayers {
		selectedSet[layer] = true
	}
	firstRepo, firstFile := -1, -1
	for repoIndex := range cr.repos {
		repo := &cr.repos[repoIndex]
		for fileIndex := range repo.Files {
			file := &repo.Files[fileIndex]
			if !selectedSet[reviewFilePrimaryLayer(*file)] {
				continue
			}
			if firstRepo < 0 {
				firstRepo, firstFile = repoIndex, fileIndex
			}
			if cr.selected != "" && cr.selected == reviewFileKey(repo.RepositoryID, *file) {
				return repoIndex, fileIndex, true
			}
		}
	}
	if firstRepo >= 0 {
		return firstRepo, firstFile, true
	}
	return 0, 0, false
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
	selectedSet := map[reviewLayer]bool{}
	for _, layer := range cr.selectedLayers {
		selectedSet[layer] = true
	}
	count := 0
	for _, repo := range cr.repos {
		for _, file := range repo.Files {
			if selectedSet[reviewFilePrimaryLayer(file)] {
				count++
			}
		}
	}
	return count
}

// ---- Lifecycle -------------------------------------------------------------

func (s *appState) resetChangeReviewState() {
	cr := &s.changeReview
	s.changeReview = changeReviewState{
		visit:            cr.visit + 1,
		discoveryGen:     cr.discoveryGen + 1,
		reloadGen:        cr.reloadGen + 1,
		selectedLayers:   nil,
		expandedLayers:   map[reviewLayer]bool{},
		collapsedFolders: map[string]bool{},
		collapsedLocal:   map[string]bool{},
		viewedBusy:       map[string]bool{},
		fullDiff:         map[string]*changeReviewFullDiff{},
	}
}

func (s *appState) leaveChangeReview(window *gui.Window) {
	hadCandidate := s.changeReview.rulesCandidate != nil
	if s.work.ActiveTab == "changeReview" {
		s.work.ActiveTab = "terminal"
	}
	s.resetChangeReviewState()
	if hadCandidate && window != nil && window.DialogIsVisible() {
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
		repos, loadErr := loadChangeReview(dbPath, appData, workspaceID, ticketFilename)
		if loadErr != nil {
			message := "Could not load changes: " + loadErr.Error()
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
				c.err = errors.New(message)
				c.summary = message
			})
			return
		}
		saved, rulesErr := loadRules(appData, workspaceID)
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
			c.err = nil
			c.rulesReady = true
			c.rules = saved
			if rulesErr != nil {
				c.rulesError = "Could not load rules: " + rulesErr.Error()
			} else {
				c.rulesError = ""
			}
			current.applyChangeReviewRepositories(repos)
			current.ensureChangeReviewFullDiff(w)
			current.maybeAutoDiscoverChangeReview(w)
		})
	}()
}

func (s *appState) applyChangeReviewRepositories(repos []reviewRepository) {
	cr := &s.changeReview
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
	cr.summary = fmt.Sprintf("%d %s · %d %s changed", len(repos), repoWord, total, fileWord)
	cr.fullDiff = map[string]*changeReviewFullDiff{}
	if cr.selected != "" && !reviewKeyExists(repos, cr.selected) {
		cr.selected = ""
	}
	cr.viewedError = ""
	s.syncChangeReviewLayers()
}

func (s *appState) syncChangeReviewLayers() {
	cr := &s.changeReview
	counts := reviewLayerCounts(cr.repos)
	effective := changeReviewEffectiveLayers(cr.selectedLayers, counts)
	key := reviewLayerListKey(effective)
	includeSource := !cr.initialSourceExpanded && counts[layerSourceCode] > 0
	if key != cr.lastSelectionKey || includeSource {
		cr.lastSelectionKey = key
		if includeSource {
			cr.initialSourceExpanded = true
		}
		expanded := map[reviewLayer]bool{}
		for _, layer := range effective {
			expanded[layer] = true
		}
		if includeSource {
			expanded[layerSourceCode] = true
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
	cr.discoveryGen++
	generation := cr.discoveryGen
	visit := cr.visit
	workGen := s.work.generation
	cr.rulesBusy = true
	cr.rulesActionError = ""
	cr.discoveryWarning = ""
	dbPath := s.dataPath
	ticketRoot := s.ticketRoot
	appData := filepath.Dir(dbPath)
	go func() {
		result, err := discoverChangeReviewRules(dbPath, ticketRoot, appData, workspaceID)
		window.QueueCommand(func(w *gui.Window) {
			defer w.InvalidateLayout()
			current := gui.State[appState](w)
			c := &current.changeReview
			if current.work.generation != workGen || c.visit != visit ||
				c.discoveryGen != generation || !c.visible {
				return
			}
			if err != nil {
				c.rulesBusy = false
				c.rulesActionError = "Could not discover rules: " + err.Error()
				return
			}
			c.rulesBusy = false
			c.discoveryWarning = ""
			if result.Warning != nil {
				c.discoveryWarning = *result.Warning
			}
			c.rulesCandidate = &changeReviewRulesCandidate{
				workspaceID: workspaceID, proposal: result, visit: visit,
			}
			current.openChangeReviewRulesModal(w)
		})
	}()
}

func (s *appState) openChangeReviewRulesModal(window *gui.Window) {
	openAppModal(window, appModalOptions{
		ID: "change-review-rules-modal", Width: 680, Height: 560,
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
	cr.rulesCandidate = nil
	if window != nil && window.DialogIsVisible() {
		window.DialogDismiss()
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
		err := acceptChangeReviewRules(dbPath, appData, workspaceID, proposal.SchemaVersion, proposal.WorkspaceRules)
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
		repos, reloadErr := loadChangeReview(dbPath, appData, workspaceID, ticketFilename)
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
				if w.DialogIsVisible() {
					w.DialogDismiss()
				}
			}
			if current.work.WorkspaceID == workspaceID {
				c.rules = &storedRules{
					SchemaVersion:  proposal.SchemaVersion,
					WorkspaceID:    workspaceID,
					WorkspaceRules: append([]workspaceRule(nil), proposal.WorkspaceRules...),
				}
				c.rulesError = ""
			}
			if reloadErr != nil {
				c.rulesError = "Rules were saved, but the current review could not be refreshed: " + reloadErr.Error()
				return
			}
			current.applyChangeReviewRepositories(repos)
			current.ensureChangeReviewFullDiff(w)
		})
	}()
}

func (s *appState) applyChangeReviewOverride(window *gui.Window, repoID, path, scope string, category *reviewLayer) {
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
		_, err := overrideSetForWorkspace(dbPath, appData, workspaceID, repoID, path, scope, category)
		var repos []reviewRepository
		if err == nil {
			repos, err = loadChangeReview(dbPath, appData, workspaceID, ticketFilename)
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
			current.applyChangeReviewRepositories(repos)
			current.ensureChangeReviewFullDiff(w)
		})
	}()
}

func (s *appState) toggleChangeReviewViewed(window *gui.Window, repoID, path string, next bool) {
	cr := &s.changeReview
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
	if !next {
		s.ensureChangeReviewFullDiff(window)
	}
	visit := cr.visit
	workGen := s.work.generation
	dbPath := s.dataPath
	appData := filepath.Dir(dbPath)
	go func() {
		result, err := setTicketFileViewed(dbPath, appData, workspaceID, ticketFilename, repoID, path, next)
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
				if !previous {
					current.ensureChangeReviewFullDiff(w)
				}
				return
			}
			viewedSet := map[string]bool{}
			for _, item := range result.ViewedFiles {
				viewedSet[item] = true
			}
			for fi := range c.repos[index].Files {
				c.repos[index].Files[fi].Viewed = viewedSet[c.repos[index].Files[fi].Path]
			}
			c.viewedError = ""
			current.ensureChangeReviewFullDiff(w)
		})
	}()
}

func (s *appState) ensureChangeReviewFullDiff(window *gui.Window) {
	cr := &s.changeReview
	if !cr.visible || cr.loading || !cr.loaded || s.work.ActiveTab != "changeReview" {
		return
	}
	repoIndex, fileIndex, ok := cr.currentSelection()
	if !ok {
		return
	}
	repo := &cr.repos[repoIndex]
	file := &repo.Files[fileIndex]
	if file.Viewed || file.Diff == nil || file.DiffError != nil || file.Status == "untracked" {
		return
	}
	key := repo.RepositoryID + "\x00" + file.Path
	if _, exists := cr.fullDiff[key]; exists {
		return
	}
	if cr.fullDiff == nil {
		cr.fullDiff = map[string]*changeReviewFullDiff{}
	}
	entry := &changeReviewFullDiff{loading: true}
	cr.fullDiff[key] = entry
	visit := cr.visit
	workGen := s.work.generation
	workspaceID, ticketFilename := s.work.WorkspaceID, s.work.TicketName
	repoID, path := repo.RepositoryID, file.Path
	dbPath := s.dataPath
	appData := filepath.Dir(dbPath)
	go func() {
		text, err := fullDiffForTicket(dbPath, appData, workspaceID, ticketFilename, repoID, path)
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
		})
	}()
}

func (s *appState) selectChangeReviewFile(window *gui.Window, repoID string, file reviewFile) {
	cr := &s.changeReview
	cr.selected = reviewFileKey(repoID, file)
	cr.viewedError = ""
	s.ensureChangeReviewFullDiff(window)
}

func (s *appState) selectChangeReviewLayer(window *gui.Window, layer reviewLayer, shift bool) {
	cr := &s.changeReview
	counts := reviewLayerCounts(cr.repos)
	if counts[layer] <= 0 {
		return
	}
	current := cr.selectedLayers
	var next []reviewLayer
	if !shift {
		next = []reviewLayer{layer}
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
	includeSource := !cr.initialSourceExpanded && counts[layerSourceCode] > 0
	if includeSource {
		cr.initialSourceExpanded = true
	}
	expanded := map[reviewLayer]bool{}
	for _, item := range next {
		expanded[item] = true
	}
	if includeSource {
		expanded[layerSourceCode] = true
	}
	cr.expandedLayers = expanded
	s.ensureChangeReviewFullDiff(window)
}

func (s *appState) toggleChangeReviewLayerExpanded(layer reviewLayer) {
	cr := &s.changeReview
	if cr.expandedLayers == nil {
		cr.expandedLayers = map[reviewLayer]bool{}
	}
	cr.expandedLayers[layer] = !cr.expandedLayers[layer]
}

// ---- Rendering: panel and header ------------------------------------------

func (s *appState) changeReviewPanel(window *gui.Window, state *appState) gui.View {
	cr := &state.changeReview
	header := state.changeReviewHeader(window, state)
	if cr.loading && !cr.loaded {
		return gui.Column(gui.ContainerCfg{
			ID: "change-review-page", Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
			Content: []gui.View{header, gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding})},
		})
	}
	navigator := state.changeReviewNavigator(window, state)
	diffPane := state.changeReviewDiffPane(window, state)
	ratio := state.navigatorSplitterRatio(window)
	splitter := gui.Splitter(gui.SplitterCfg{
		ID: "change-review-splitter", Sizing: gui.FillFill, Ratio: gui.SomeF(ratio),
		HandleSize: gui.SomeF(navigatorHandleWidth), ColorHandle: gui.CurrentTheme().ColorBorder,
		First:  gui.SplitterPaneCfg{MinSize: minNavigatorWidth, MaxSize: maxNavigatorWidth, Content: []gui.View{navigator}},
		Second: gui.SplitterPaneCfg{MinSize: 280, Content: []gui.View{diffPane}},
		OnChange: func(ratio float32, _ gui.SplitterCollapsed, ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).updateNavigatorWidthFromRatio(ctx.Window, ratio)
		},
		A11YCfg: gui.A11YCfg{A11YLabel: "Resize file navigator"}, Focusable: true,
	})
	return gui.Column(gui.ContainerCfg{
		ID: "change-review-page", Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Content: []gui.View{header, gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(0, 4, 0, 4)}), splitter},
	})
}

func (s *appState) changeReviewHeader(window *gui.Window, state *appState) gui.View {
	cr := &state.changeReview
	theme := gui.CurrentTheme()
	var items []gui.View
	if repoIndex := cr.selectedRepositoryIndex(); repoIndex >= 0 {
		repo := &cr.repos[repoIndex]
		compare := "Compare with: unavailable"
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
		items = append(items, gui.Column(gui.ContainerCfg{
			ID: "change-review-current-repository", Sizing: gui.FitFit, MaxWidth: 520,
			Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
			A11YCfg: gui.A11YCfg{A11YLabel: fmt.Sprintf("%s, %s, %d files", repo.Name, repo.Path, len(repo.Files))},
			Content: []gui.View{
				gui.Text(gui.TextCfg{ID: "change-review-repository-name", Text: fmt.Sprintf("%s (%d)", repo.Name, len(repo.Files)), TextStyle: theme.TextStyleBody.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				gui.Text(gui.TextCfg{ID: "change-review-comparison", Text: compare, TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			},
		}))
	}
	if len(cr.repos) == 0 && cr.err == nil && cr.summary != "" {
		items = append(items, gui.Text(gui.TextCfg{
			ID: "change-review-summary", Text: cr.summary, TextStyle: theme.TextStyleBodySmall,
			Mode: gui.TextModeWrap, Sizing: gui.FitFit,
		}))
	}
	items = append(items, gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}))
	var actions []gui.View
	if cr.overrideError != "" {
		actions = append(actions, gui.Text(gui.TextCfg{
			ID: "change-review-override-error", Text: cr.overrideError,
			TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FitFit,
		}))
	}
	if cr.rulesReady {
		actions = append(actions, state.changeReviewRulesControl(window, state))
	}
	mode := state.effectiveChangeReviewMode()
	actions = append(actions, gui.Switch(gui.SwitchCfg{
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
	return gui.Popover(window, gui.PopoverCfg{
		ID: "change-review-rules-popover",
		Trigger: func(toggle func(gui.EventCtx)) gui.View {
			var content []gui.View
			content = append(content, gui.Text(gui.TextCfg{Text: "Rules", Sizing: gui.FitFit}))
			if cr.rulesActionError != "" || cr.rulesError != "" {
				content = append(content, appIcon("circleX", 12, gui.CurrentTheme().TextStyleError.Color))
			} else if cr.discoveryWarning != "" {
				content = append(content, appIcon("caution", 12, gui.CurrentTheme().ColorWarning))
			}
			content = append(content, appIcon("chevron", 12, mutedIconColor()))
			return gui.Button(gui.ButtonCfg{
				ID:      "change-review-rules-button",
				A11YCfg: gui.A11YCfg{A11YLabel: "Rules"},
				Content: content, Variant: gui.ButtonGhost,
				Padding: gui.NewPadding(3, 8, 3, 8),
				OnClick: func(ctx gui.EventCtx) {
					toggle(ctx)
					ctx.Consume()
				},
			})
		},
		Content: []gui.View{state.changeReviewRulesPopoverContent(window, state)},
	})
}

func (s *appState) changeReviewRulesPopoverContent(window *gui.Window, state *appState) gui.View {
	cr := &state.changeReview
	theme := gui.CurrentTheme()
	var content []gui.View
	statusContent := []gui.View{}
	if cr.rulesBusy {
		statusContent = append(statusContent, gui.Text(gui.TextCfg{
			ID: "change-review-rules-busy", Text: "Discovering new file rules...",
			TextStyle: theme.TextStyleBodySmall, Sizing: gui.FitFit,
		}))
	}
	content = append(content, gui.Row(gui.ContainerCfg{
		ID: "change-review-rules-status", Sizing: gui.FillFixed, Height: 18,
		Padding: gui.NoPadding, VAlign: gui.VAlignMiddle, Content: statusContent,
	}))
	if cr.rulesError != "" {
		content = append(content, gui.Text(gui.TextCfg{
			ID:        "change-review-rules-load-error",
			Text:      "Saved rules could not be loaded; no saved-rules configuration is shown.",
			TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	} else {
		mono := theme.Mono(theme.TextStyleCodeSmall)
		mono.Size = 11
		yamlScroll := gui.Column(gui.ContainerCfg{
			ID: "change-review-rules-yaml-scroll", Sizing: gui.FillFill, Scrollable: true,
			ScrollMode: gui.ScrollVerticalOnly, Padding: gui.NewPadding(4, 6, 4, 6),
			Spacing: gui.SpacingPx(0), Color: theme.ColorBackground, Radius: gui.RadiusPx(3),
			Content: []gui.View{gui.Text(gui.TextCfg{
				ID: "change-review-rules-yaml", Text: changeReviewRulesYAML(cr.rules),
				TextStyle: mono, Mode: gui.TextModeWrapKeepSpaces, Sizing: gui.FillFit,
				Focusable: true, FocusSkip: true, A11YCfg: gui.A11YCfg{A11YLabel: "Effective Change Review rules"},
			})},
		})
		content = append(content, yamlScroll)
	}
	if cr.rulesError != "" || cr.rulesActionError != "" {
		var errors []gui.View
		if cr.rulesError != "" {
			errors = append(errors, gui.Text(gui.TextCfg{
				ID: "change-review-rules-error", Text: cr.rulesError,
				TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			}))
		}
		if cr.rulesActionError != "" {
			errors = append(errors, gui.Text(gui.TextCfg{
				ID: "change-review-rules-action-error", Text: cr.rulesActionError,
				TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			}))
		}
		content = append(content, gui.Column(gui.ContainerCfg{
			ID: "change-review-rules-errors", Sizing: gui.FillFit, Padding: gui.NewPadding(2, 4, 2, 4),
			Spacing: gui.SpacingPx(2), Content: errors,
		}))
	}
	if cr.discoveryWarning != "" {
		content = append(content, gui.Text(gui.TextCfg{
			ID: "change-review-rules-warning", Text: cr.discoveryWarning,
			TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	content = append(content, gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NoPadding, VAlign: gui.VAlignMiddle,
		Content: []gui.View{gui.Button(gui.ButtonCfg{
			ID: "change-review-rediscover-rules", Label: "Rediscover rules",
			Disabled: cr.rulesBusy, Padding: gui.NewPadding(3, 8, 3, 8),
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).discoverChangeReviewRules(ctx.Window)
				ctx.Consume()
			},
		})},
	}))
	return gui.Column(gui.ContainerCfg{
		ID: "change-review-rules-panel", Sizing: gui.FixedFixed, Width: 460, Height: 380,
		Padding: gui.NewPadding(8, 10, 8, 10), Spacing: gui.SpacingPx(6), Content: content,
	})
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
	body := []gui.View{gui.Text(gui.TextCfg{
		ID:        "change-review-rules-modal-intro",
		Text:      "Inventory preview using the proposed rules. Confirm to replace this Workspace’s saved rules.",
		TextStyle: theme.TextStyleBody, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
	})}
	if cr.discoveryWarning != "" {
		body = append(body, gui.Text(gui.TextCfg{
			ID: "change-review-rules-modal-warning", Text: cr.discoveryWarning,
			TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	if cr.rulesActionError != "" {
		body = append(body, gui.Text(gui.TextCfg{
			ID: "change-review-rules-modal-error", Text: cr.rulesActionError,
			TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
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
		Padding: gui.NewPadding(6, 8, 6, 8), Color: theme.ColorBackground, Radius: gui.RadiusPx(3),
		Content: []gui.View{gui.Text(gui.TextCfg{
			ID: "change-review-rules-proposed-yaml", Text: changeReviewCandidateYAML(candidate.proposal),
			TextStyle: mono, Mode: gui.TextModeWrapKeepSpaces, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true, A11YCfg: gui.A11YCfg{A11YLabel: "Proposed Workspace rules"},
		})},
	}))
	cfg.Body = body
	cancel := gui.Button(gui.ButtonCfg{
		ID: "change-review-rules-cancel", Label: "Cancel", Disabled: cr.rulesBusy,
		Padding: gui.NewPadding(3, 10, 3, 10),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).closeChangeReviewRulesModal(ctx.Window)
			ctx.Consume()
		},
	})
	replace := gui.Button(gui.ButtonCfg{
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

func reviewJSONQuote(value any) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return "\"\""
	}
	return strings.TrimSuffix(buffer.String(), "\n")
}

func workspaceRuleYAML(rule workspaceRule) string {
	examples := make([]string, 0, len(rule.Examples))
	for _, example := range rule.Examples {
		examples = append(examples, reviewJSONQuote(example))
	}
	return fmt.Sprintf("  - categoryId: %s\n    when: %s\n    rationale: %s\n    examples: [%s]",
		rule.CategoryID, reviewJSONQuote(rule.When), reviewJSONQuote(rule.Rationale), strings.Join(examples, ", "))
}

func changeReviewRulesYAML(saved *storedRules) string {
	schemaVersion := 2
	fallbackCategory := "otherChanges"
	var categories []categoryDefinition
	var baseline []baselineRule
	var rules []workspaceRule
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
				category.ID, reviewJSONQuote(category.Label), reviewJSONQuote(category.Description)))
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
				rule.CategoryID, reviewJSONQuote(rule.Matcher), reviewJSONQuote(rule.Description)))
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

func changeReviewCandidateYAML(proposal discoveryResult) string {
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

func (s *appState) changeReviewNavigator(window *gui.Window, state *appState) gui.View {
	cr := &state.changeReview
	theme := gui.CurrentTheme()
	search := gui.Input(gui.InputCfg{
		ID: "change-review-search", Placeholder: "Search changed files",
		A11YCfg: gui.A11YCfg{A11YLabel: "Search changed files"},
		Text:    cr.search, Sizing: gui.FillFit,
		OnTextChanged: func(value string, ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).changeReview.search = value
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
	if cr.allRepositoriesEmpty() {
		message := "No changed files against the selected comparison branch or in the working tree."
		if cr.anyComparisonError() {
			message = "No working-tree changes to list. Comparison diff is unavailable."
		}
		body = append(body, gui.Text(gui.TextCfg{
			ID: "change-review-empty", Text: message, TextStyle: theme.TextStyleBodySmall,
			Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	body = append(body, state.changeReviewLayersView(window, state))
	if cr.hasFiles() && cr.visibleFileCount() == 0 {
		body = append(body, gui.Text(gui.TextCfg{
			ID: "change-review-no-layer-match", Text: "No changes match the selected layers.",
			TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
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
	}
	list := gui.Column(gui.ContainerCfg{
		ID: "change-review-navigator-scroll", Sizing: gui.FillFill, Scrollable: true,
		ScrollMode: gui.ScrollVerticalOnly, Padding: gui.NewPadding(2, 4, 4, 4),
		Spacing: gui.SpacingPx(3), Content: body,
	})
	return gui.Column(gui.ContainerCfg{
		ID: "change-review-navigator", Sizing: gui.FillFill,
		Padding: gui.NewPadding(4, 4, 4, 4), Spacing: gui.SpacingPx(4),
		Content: []gui.View{search, list},
	})
}

func (s *appState) changeReviewLayersView(window *gui.Window, state *appState) gui.View {
	cr := &state.changeReview
	theme := gui.CurrentTheme()
	counts := reviewLayerCounts(cr.repos)
	var groups []gui.View
	for _, layer := range reviewDisplayLayers {
		count := counts[layer]
		selected := reviewLayerSelected(cr.selectedLayers, layer)
		expanded := cr.expandedLayers[layer]
		labelStyle := theme.TextStyleBodySmall
		if selected {
			labelStyle = labelStyle.Bold()
		}
		selectButton := gui.Button(gui.ButtonCfg{
			ID:      stableWidgetID("change-review-layer-select", string(layer)),
			A11YCfg: gui.A11YCfg{A11YLabel: fmt.Sprintf("Select %s layer (%d files)", reviewLayerLabel(layer), count)},
			A11YState: func() gui.AccessState {
				if selected {
					return gui.AccessStateSelected
				}
				return 0
			}(),
			Disabled: count == 0,
			Content: []gui.View{gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4),
				VAlign: gui.VAlignMiddle,
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: reviewLayerLabel(layer), TextStyle: labelStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
					gui.Text(gui.TextCfg{Text: strconv.Itoa(count), TextStyle: theme.TextStyleBodySmall, Sizing: gui.FitFit}),
				},
			})},
			Variant: gui.ButtonGhost, Sizing: gui.FillFit, Padding: gui.NewPadding(2, 6, 2, 6),
			SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
			OnClick: func(ctx gui.EventCtx) {
				current := gui.State[appState](ctx.Window)
				current.selectChangeReviewLayer(ctx.Window, layer, ctx.Event.Modifiers&gui.ModShift != 0)
				ctx.Consume()
			},
		})
		if selected {
			selectButton = gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Color: theme.ColorHover,
				Radius: gui.RadiusPx(2), Content: []gui.View{selectButton},
			})
		}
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
		disclosure := appIconButton(appIconButtonConfig{
			ID:   stableWidgetID("change-review-layer-disclose", string(layer)),
			Icon: disclosureIcon, A11YLabel: disclosureLabel, A11YState: disclosureState,
			Variant: gui.ButtonGhost, Size: 22, IconSize: 12, Disabled: count == 0,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).toggleChangeReviewLayerExpanded(layer)
				ctx.Consume()
			},
		})
		heading := gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(2),
			VAlign: gui.VAlignMiddle, Content: []gui.View{selectButton, disclosure},
		})
		content := []gui.View{heading}
		if expanded && count > 0 {
			content = append(content, state.changeReviewLayerFilesView(window, state, layer))
		}
		groups = append(groups, gui.Column(gui.ContainerCfg{
			ID: stableWidgetID("change-review-layer-group", string(layer)), Sizing: gui.FillFit,
			Padding: gui.NoPadding, Spacing: gui.SpacingPx(1), Content: content,
		}))
	}
	return gui.Column(gui.ContainerCfg{
		ID: "change-review-layers", Sizing: gui.FillFit, Padding: gui.NewPadding(0, 0, 0, 0),
		Spacing: gui.SpacingPx(2), A11YCfg: gui.A11YCfg{A11YLabel: "Review layers"}, Content: groups,
	})
}

type reviewTreeNode struct {
	Name     string
	Path     string
	RepoID   string
	File     *reviewFile
	Children []*reviewTreeNode
}

func buildReviewTree(repoID string, files []reviewFile) []*reviewTreeNode {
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

func (s *appState) changeReviewLayerFilesView(window *gui.Window, state *appState, layer reviewLayer) gui.View {
	cr := &state.changeReview
	theme := gui.CurrentTheme()
	var items []gui.View
	multipleRepos := len(cr.repos) > 1
	query := strings.ToLower(strings.TrimSpace(cr.search))
	for repoIndex := range cr.repos {
		repo := &cr.repos[repoIndex]
		var layerFiles []reviewFile
		for _, file := range repo.Files {
			if reviewFilePrimaryLayer(file) == layer {
				layerFiles = append(layerFiles, file)
			}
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
		var branchFiles, localFiles []reviewFile
		for _, file := range layerFiles {
			if file.ChangeSource == "branch" {
				branchFiles = append(branchFiles, file)
			} else {
				localFiles = append(localFiles, file)
			}
		}
		renderGroup := func(groupFiles []reviewFile, groupKey string) []gui.View {
			var rows []gui.View
			var matching []reviewFile
			for _, file := range groupFiles {
				if query == "" || strings.Contains(strings.ToLower(file.Path), query) {
					matching = append(matching, file)
				}
			}
			if len(matching) == 0 {
				rows = append(rows, gui.Text(gui.TextCfg{
					ID: groupKey + "-no-match", Text: "No matching files.",
					TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				}))
				return rows
			}
			nodes := buildReviewTree(repo.RepositoryID, matching)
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
						}
						btn := gui.Button(gui.ButtonCfg{
							ID:      stableWidgetID("change-review-file", key),
							A11YCfg: gui.A11YCfg{A11YLabel: "Select file " + file.Path},
							A11YState: func() gui.AccessState {
								if selected {
									return gui.AccessStateSelected
								}
								return 0
							}(),
							Content: []gui.View{
								appIcon("fileText", 12, mutedIconColor()),
								gui.Text(gui.TextCfg{Text: node.Name, TextStyle: fileLabelStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
							},
							Variant: gui.ButtonGhost, Sizing: gui.FillFit,
							Padding:    gui.NewPadding(2, 6, 2, 4+float32(level)*14),
							SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
							OnClick: func(ctx gui.EventCtx) {
								gui.State[appState](ctx.Window).selectChangeReviewFile(ctx.Window, repo.RepositoryID, file)
								ctx.Consume()
							},
						})
						var row gui.View = btn
						if selected {
							row = gui.Row(gui.ContainerCfg{
								Sizing: gui.FillFit, Padding: gui.NoPadding, Color: theme.ColorHover,
								Radius: gui.RadiusPx(2), Content: []gui.View{btn},
							})
						}
						row = state.withReviewContextMenu(window, state, row, repo.RepositoryID, file.Path, "file", groupKey+"|"+key)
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
					content := []gui.View{
						appIcon(icon, 12, mutedIconColor()),
						appIcon(folderIcon, 12, mutedIconColor()),
						gui.Text(gui.TextCfg{Text: node.Name, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
					}
					if !expanded {
						content = append(content, gui.Text(gui.TextCfg{
							Text:      strconv.Itoa(reviewTreeLeafCount(node)),
							TextStyle: theme.TextStyleBodySmall, Sizing: gui.FitFit,
						}))
					}
					stateFlags := gui.AccessStateNone
					if expanded {
						stateFlags = gui.AccessStateExpanded
					}
					folderButton := gui.Button(gui.ButtonCfg{
						ID:        stableWidgetID("change-review-folder", folderKey),
						A11YCfg:   gui.A11YCfg{A11YLabel: "Folder " + node.Path},
						A11YState: stateFlags,
						Content:   content,
						Variant:   gui.ButtonGhost, Sizing: gui.FillFit,
						Padding:    gui.NewPadding(2, 6, 2, 4+float32(level)*14),
						SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
						OnClick: func(ctx gui.EventCtx) {
							p := &gui.State[appState](ctx.Window).changeReview
							if p.collapsedFolders == nil {
								p.collapsedFolders = map[string]bool{}
							}
							p.collapsedFolders[folderKey] = !p.collapsedFolders[folderKey]
							ctx.Consume()
						},
					})
					folderRow := state.withReviewContextMenu(window, state, folderButton, repo.RepositoryID, node.Path, "directory", groupKey+"|"+folderKey)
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
			heading := gui.Button(gui.ButtonCfg{
				ID:        stableWidgetID("change-review-local-heading", collapsedKey),
				A11YCfg:   gui.A11YCfg{A11YLabel: fmt.Sprintf("Local changes (%d)", len(localFiles))},
				A11YState: stateFlags,
				Content: []gui.View{
					appIcon(icon, 12, mutedIconColor()),
					gui.Text(gui.TextCfg{Text: fmt.Sprintf("Local changes (%d)", len(localFiles)), Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				},
				Variant: gui.ButtonGhost, Sizing: gui.FillFit,
				Padding: gui.NewPadding(2, 6, 2, 4), SizeBorder: gui.NoBorder,
				Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
				OnClick: func(ctx gui.EventCtx) {
					p := &gui.State[appState](ctx.Window).changeReview
					if p.collapsedLocal == nil {
						p.collapsedLocal = map[string]bool{}
					}
					p.collapsedLocal[collapsedKey] = !p.collapsedLocal[collapsedKey]
					ctx.Consume()
				},
			})
			items = append(items, heading)
			if !collapsed {
				items = append(items, renderGroup(localFiles, localKey)...)
			}
		}
	}
	return gui.Column(gui.ContainerCfg{
		ID: stableWidgetID("change-review-layer-files", string(layer)), Sizing: gui.FillFit,
		Padding: gui.NewPadding(0, 4, 0, 4), Spacing: gui.SpacingPx(1), Content: items,
	})
}

// ---- Rendering: context menu overrides -------------------------------------

func reviewMatchingOverride(repo *reviewRepository, path string) *pathCategoryOverride {
	if repo == nil {
		return nil
	}
	var best *pathCategoryOverride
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

func reviewDirectOverride(repo *reviewRepository, path, scope string) bool {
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

func (s *appState) withReviewContextMenu(window *gui.Window, state *appState, child gui.View, repoID, path, scope, instanceKey string) gui.View {
	cr := &state.changeReview
	var repo *reviewRepository
	for index := range cr.repos {
		if cr.repos[index].RepositoryID == repoID {
			repo = &cr.repos[index]
			break
		}
	}
	key := instanceKey + "|" + repoID + "|" + scope + "|" + path
	var items []gui.MenuItemCfg
	heading := "File category"
	if scope == "directory" {
		heading = "Folder category"
	}
	items = append(items, gui.MenuSubtitle(heading))
	if effective := reviewMatchingOverride(repo, path); effective != nil {
		text := "Inherited override: " + reviewLayerLabel(effective.CategoryID)
		if effective.Scope == "directory" {
			text += " · " + effective.Path
		}
		items = append(items, gui.MenuSubtitle(text))
	}
	for _, layer := range reviewMenuLayers {
		category := layer
		items = append(items, gui.MenuItemCfg{
			ID:   stableWidgetID("change-review-ctx-category", key+"|"+string(layer)),
			Text: "Mark as " + reviewLayerLabel(layer),
			Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).applyChangeReviewOverride(ctx.Window, repoID, path, scope, &category)
			},
		})
	}
	if reviewDirectOverride(repo, path, scope) {
		clearText := "Clear file override"
		if scope == "directory" {
			clearText = "Clear folder override"
		}
		items = append(items, gui.MenuItemCfg{
			ID:   stableWidgetID("change-review-ctx-clear", key),
			Text: clearText,
			Action: func(_ *gui.MenuItemCfg, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).applyChangeReviewOverride(ctx.Window, repoID, path, scope, nil)
			},
		})
	}
	items = append(items, gui.MenuItemCfg{
		ID:   stableWidgetID("change-review-ctx-cancel", key),
		Text: "Cancel",
	})
	return gui.ContextMenu(window, gui.ContextMenuCfg{
		ID: stableWidgetID("change-review-ctx", key), Sizing: gui.FillFit, Padding: gui.NoPadding,
		Items: items, Content: []gui.View{child},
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
			hunks = append(hunks, parsedHunk{header: line})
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
				kind: diffAddition, text: content, newNum: newLine, hasNew: true,
			})
			newLine++
			newRemaining--
		case '-':
			if oldRemaining <= 0 {
				continue
			}
			hunks[current].lines = append(hunks[current].lines, parsedDiffLine{
				kind: diffDeletion, text: content, oldNum: oldLine, hasOld: true,
			})
			oldLine++
			oldRemaining--
		case ' ':
			if oldRemaining <= 0 || newRemaining <= 0 {
				continue
			}
			hunks[current].lines = append(hunks[current].lines, parsedDiffLine{
				kind: diffContext, text: content, oldNum: oldLine, newNum: newLine, hasOld: true, hasNew: true,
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
		return gui.RGB(255, 255, 255)
	}
}

func diffHunkBackground() gui.Color      { return gui.RGB(221, 244, 255) }
func diffEmptyCellBackground() gui.Color { return gui.RGB(247, 248, 249) }

func diffGutterCell(text string, width float32) gui.View {
	return gui.Row(gui.ContainerCfg{
		Width: width, Sizing: gui.FixedFit, Padding: gui.NewPadding(0, 4, 0, 4),
		HAlign: gui.HAlignRight, Content: []gui.View{gui.Text(gui.TextCfg{
			Text: text, TextStyle: diffGutterStyle(), Sizing: gui.FitFit,
		})},
	})
}

func renderUnifiedDiff(hunks []parsedHunk) gui.View {
	var rows []gui.View
	for _, hunk := range hunks {
		rows = append(rows, gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NewPadding(1, 8, 1, 8),
			Color: diffHunkBackground(), Content: []gui.View{gui.Text(gui.TextCfg{
				Text: hunk.header, TextStyle: diffHunkStyle(), Mode: gui.TextModeWrapKeepSpaces, Sizing: gui.FillFit,
			})},
		}))
		for _, line := range hunk.lines {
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
			rows = append(rows, gui.Row(gui.ContainerCfg{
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
			}))
		}
	}
	return gui.Column(gui.ContainerCfg{ID: "change-review-diff-unified", Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.NoSpacing, Content: rows})
}

// changeReviewDiffPaneWidth mirrors the splitter's allocation for the second
// pane so split diff cells can use deterministic equal widths instead of
// content-sized Fill widths.
func (s *appState) changeReviewDiffPaneWidth(window *gui.Window) float32 {
	content := navigatorContentWidth(window)
	available := navigatorAvailableWidth(window)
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

func renderSplitDiff(hunks []parsedHunk, width float32) gui.View {
	half := width / 2
	if half < 1 {
		half = 1
	}
	var rows []gui.View
	for _, hunk := range hunks {
		rows = append(rows, gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NewPadding(1, 8, 1, 8),
			Color: diffHunkBackground(), Content: []gui.View{gui.Text(gui.TextCfg{
				Text: hunk.header, TextStyle: diffHunkStyle(), Mode: gui.TextModeWrapKeepSpaces, Sizing: gui.FillFit,
			})},
		}))
		for _, row := range splitRowsForHunk(hunk) {
			rows = append(rows, gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.NoSpacing, VAlign: gui.VAlignTop,
				Content: []gui.View{renderSplitCell(row.left, half), renderSplitCell(row.right, half)},
			}))
		}
	}
	return gui.Column(gui.ContainerCfg{ID: "change-review-diff-split", Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.NoSpacing, Content: rows})
}

func (s *appState) changeReviewDiffPane(window *gui.Window, state *appState) gui.View {
	cr := &state.changeReview
	theme := gui.CurrentTheme()
	repoIndex, fileIndex, ok := cr.currentSelection()
	if !ok {
		return gui.Column(gui.ContainerCfg{
			ID: "change-review-diff-pane", Sizing: gui.FillFill, Color: gui.RGB(255, 255, 255),
			Padding: gui.NewPadding(8, 12, 8, 12),
			Content: []gui.View{gui.Text(gui.TextCfg{
				Text: "Select a changed file", TextStyle: theme.TextStyleBodySmall,
				Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			})},
		})
	}
	repo := &cr.repos[repoIndex]
	file := &repo.Files[fileIndex]
	repoID, path := repo.RepositoryID, file.Path
	busyKey := repoID + "\x00" + path
	viewedBusy := cr.viewedBusy[busyKey]
	badgeLabel := "Local"
	if file.ChangeSource == "branch" {
		badgeLabel = "Branch"
	}
	header := gui.Row(gui.ContainerCfg{
		ID: "change-review-file-header", Sizing: gui.FillFit, Padding: gui.NewPadding(6, 10, 6, 10),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				ID: "change-review-file-path", Text: file.Path, TextStyle: theme.TextStyleBody.Bold(),
				Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true,
			}),
			gui.Checkbox(gui.CheckboxCfg{
				ID: "change-review-viewed-checkbox", Label: "Viewed",
				A11YCfg:  gui.A11YCfg{A11YLabel: "Viewed " + path},
				Selected: file.Viewed, Disabled: viewedBusy,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).toggleChangeReviewViewed(ctx.Window, repoID, path, !file.Viewed)
					ctx.Consume()
				},
			}),
			gui.Badge(gui.BadgeCfg{
				Label: badgeLabel, TextStyle: gui.TextStyle{Size: 10}, Padding: gui.NewPadding(1, 5, 1, 5),
			}),
		},
	})
	if file.Viewed {
		return gui.Column(gui.ContainerCfg{
			ID: "change-review-diff-pane", Sizing: gui.FillFill, Padding: gui.NoPadding,
			Spacing: gui.SpacingPx(0), Color: gui.RGB(255, 255, 255),
			Content: []gui.View{header, gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding, Color: gui.RGB(255, 255, 255)})},
		})
	}
	var scrollContent []gui.View
	if cr.viewedError != "" {
		scrollContent = append(scrollContent, gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NewPadding(6, 10, 2, 10),
			Content: []gui.View{gui.Text(gui.TextCfg{
				Text: cr.viewedError, TextStyle: theme.TextStyleError,
				Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			})},
		}))
	}
	if file.Diff == nil || file.DiffError != nil {
		message := "No text diff is available."
		if file.DiffError != nil && *file.DiffError != "" {
			message = *file.DiffError
		}
		scrollContent = append(scrollContent, gui.Column(gui.ContainerCfg{
			ID: "change-review-diff-unavailable", Sizing: gui.FillFit,
			Padding: gui.NewPadding(10, 12, 10, 12), Spacing: gui.SpacingPx(4),
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: "Diff unavailable", TextStyle: theme.TextStyleBody.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				gui.Text(gui.TextCfg{Text: message, TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			},
		}))
	} else {
		diffText := *file.Diff
		if file.Status != "untracked" {
			key := repoID + "\x00" + path
			if entry := cr.fullDiff[key]; entry != nil {
				if entry.loading {
					scrollContent = append(scrollContent, gui.Column(gui.ContainerCfg{
						Sizing: gui.FillFit, Padding: gui.NewPadding(6, 10, 2, 10),
						Content: []gui.View{gui.Text(gui.TextCfg{
							Text: "Loading full file context…", TextStyle: theme.TextStyleBodySmall,
							Mode: gui.TextModeWrap, Sizing: gui.FillFit,
						})},
					}))
				} else if entry.loaded && entry.err != nil {
					scrollContent = append(scrollContent, gui.Column(gui.ContainerCfg{
						Sizing: gui.FillFit, Padding: gui.NewPadding(6, 10, 2, 10),
						Content: []gui.View{gui.Text(gui.TextCfg{
							Text:      fmt.Sprintf("Full file context unavailable: %s. Showing changed sections.", entry.err.Error()),
							TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
						})},
					}))
				} else if entry.loaded && entry.err == nil && entry.text != "" {
					diffText = entry.text
				}
			}
		}
		hunks := parseReviewDiff(diffText)
		if len(hunks) == 0 {
			scrollContent = append(scrollContent, gui.Column(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NewPadding(10, 12, 10, 12),
				Content: []gui.View{gui.Text(gui.TextCfg{
					Text: "No textual differences for this file.", TextStyle: theme.TextStyleBodySmall,
					Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				})},
			}))
		} else if state.effectiveChangeReviewMode() == changeReviewModeSplit {
			scrollContent = append(scrollContent, renderSplitDiff(hunks, state.changeReviewDiffPaneWidth(window)))
		} else {
			scrollContent = append(scrollContent, renderUnifiedDiff(hunks))
		}
	}
	scroll := gui.Column(gui.ContainerCfg{
		ID: "change-review-diff-scroll", Sizing: gui.FillFill, Scrollable: true,
		ScrollMode: gui.ScrollVerticalOnly, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Color: gui.RGB(255, 255, 255), Content: scrollContent,
	})
	return gui.Column(gui.ContainerCfg{
		ID: "change-review-diff-pane", Sizing: gui.FillFill, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(0), Color: gui.RGB(255, 255, 255),
		Content: []gui.View{header, gui.Separator(gui.SeparatorCfg{Inset: gui.NoPadding}), scroll},
	})
}
