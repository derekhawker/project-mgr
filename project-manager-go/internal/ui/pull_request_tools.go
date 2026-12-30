package ui

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	pullRequestToolsMenuID          = "pr-tools-menu"
	pullRequestToolsMenuButtonID    = "pr-tools-menu-button"
	pullRequestToolsMenuListID      = "pr-tools-menu-list"
	pullRequestToolsMenuA11YLabel   = "Pull request tools"
	pullRequestToolsEmptyMessage    = "No pull request commands detected"
	pullRequestToolsLoadingMessage  = "Loading pull request commands…"
	pullRequestToolsUnloadedMessage = "Open Tools to discover pull request commands."
)

type pullRequestToolsCacheEntry struct {
	loading        bool
	loaded         bool
	group          pullRequestToolGroup
	installNeed    bool
	installManager string
	err            error
	repository     string
	commonDir      string
	discoveryToken uint64
	hintToken      uint64
}

type pullRequestToolsState struct {
	busy       bool
	busyLabel  string
	error      error
	terminalID string
}

type prToolsState struct {
	cache             map[string]pullRequestToolsCacheEntry
	runner            ghRunner
	reviewSequence    uint64
	toolSequence      uint64
	discoverySequence uint64
	hintSequence      uint64
}

func pullRequestToolsCacheKey(workspaceID, repositoryID string, number uint64, head string) string {
	return workspaceID + "\x00" + repositoryID + "\x00" + strconv.FormatUint(number, 10) + "\x00" + strings.ToLower(head)
}

func (s *appState) reviewToolsCacheEntry() (string, pullRequestToolsCacheEntry, bool) {
	r := &s.pullRequests.review
	key := pullRequestToolsCacheKey(r.workspaceID, r.repositoryID, r.pr.Number, r.pr.HeadRefOid)
	if s.prTools.cache == nil {
		return key, pullRequestToolsCacheEntry{}, false
	}
	entry, known := s.prTools.cache[key]
	return key, entry, known
}

// openPullRequestToolsMenu starts lazy Git-object discovery for the displayed
// pull request head. It never provisions a checkout or starts a command.
func (s *appState) openPullRequestToolsMenu(window *gui.Window) {
	if !s.showPullRequests || !s.pullRequests.review.open {
		return
	}
	r := &s.pullRequests.review
	key := pullRequestToolsCacheKey(r.workspaceID, r.repositoryID, r.pr.Number, r.pr.HeadRefOid)
	if s.prTools.cache == nil {
		s.prTools.cache = map[string]pullRequestToolsCacheEntry{}
	}
	entry, known := s.prTools.cache[key]
	if known && entry.err != nil {
		delete(s.prTools.cache, key)
		known = false
	}
	if known {
		if entry.loaded && entry.err == nil && entry.group.RootPackage {
			// Refresh the install hint off the UI thread. Opening the menu must
			// not block on checkout filesystem inspection; stale checks are
			// discarded by the cache entry's hint token.
			s.prTools.hintSequence++
			token := s.prTools.hintSequence
			entry.hintToken = token
			s.prTools.cache[key] = entry
			repositoryID := r.repositoryID
			number := r.pr.Number
			head := strings.ToLower(r.pr.HeadRefOid)
			repository := entry.repository
			commonDir := entry.commonDir
			fallbackManager := entry.group.RootManager
			dbPath := s.dataPath
			go func() {
				manager, needed, stateErr := pullRequestInstallState(filepath.Dir(dbPath), repositoryID, repository, number, head, commonDir, fallbackManager)
				window.QueueCommand(func(win *gui.Window) {
					current := gui.State[appState](win)
					existing, known := current.prTools.cache[key]
					if !known || !existing.loaded || existing.err != nil || existing.hintToken != token {
						return
					}
					if stateErr != nil {
						existing.err = stateErr
						existing.installNeed = false
						existing.installManager = ""
						current.prTools.cache[key] = existing
						win.InvalidateLayout()
						return
					}
					if existing.installNeed != needed || existing.installManager != manager {
						existing.installNeed = needed
						existing.installManager = manager
						current.prTools.cache[key] = existing
						win.InvalidateLayout()
					}
				})
			}()
		}
		return
	}
	s.prTools.discoverySequence++
	token := s.prTools.discoverySequence
	s.prTools.cache[key] = pullRequestToolsCacheEntry{loading: true, discoveryToken: token}
	workspaceID, repositoryID := r.workspaceID, r.repositoryID
	number := r.pr.Number
	head := strings.ToLower(r.pr.HeadRefOid)
	dbPath := s.dataPath
	window.InvalidateLayout()
	go func() {
		root, name, err := pullRequestBinding(dbPath, workspaceID, repositoryID)
		var group pullRequestToolGroup
		var installNeed bool
		var installManager string
		var commonDir string
		if err == nil {
			err = ensurePullRequestCommit(root, number, head, fmt.Sprintf("refs/pull/%d/head", number))
		}
		if err == nil {
			group, err = discoverPullRequestTools(root, head)
		}
		if err == nil && group.RootPackage {
			commonDir, _ = pullRequestGitCommonDir(root)
			installManager, installNeed, err = pullRequestInstallState(filepath.Dir(dbPath), repositoryID, name, number, head, commonDir, group.RootManager)
		}
		window.QueueCommand(func(win *gui.Window) {
			current := gui.State[appState](win)
			existing, known := current.prTools.cache[key]
			if !known || !existing.loading || existing.discoveryToken != token {
				return
			}
			current.prTools.cache[key] = pullRequestToolsCacheEntry{
				loaded: true, group: group, installNeed: installNeed, installManager: installManager, err: err,
				repository: name, commonDir: commonDir,
			}
			win.InvalidateLayout()
		})
	}()
}

func pullRequestToolsMenu(state *appState, disabled bool) gui.View {
	entries := []repoToolsMenuEntry{}
	_, cache, known := state.reviewToolsCacheEntry()
	switch {
	case !known:
		entries = append(entries, repoToolsMenuEntry{ID: "pr-tools-unloaded", Text: pullRequestToolsUnloadedMessage, Kind: repoToolsSubtitle})
	case cache.loading || !cache.loaded:
		entries = append(entries, repoToolsMenuEntry{ID: "pr-tools-loading", Text: pullRequestToolsLoadingMessage, Kind: repoToolsSubtitle})
	case cache.err != nil:
		entries = append(entries, repoToolsMenuEntry{ID: "pr-tools-error", Text: cache.err.Error(), Kind: repoToolsSubtitle})
	default:
		group := cache.group
		start := func(kind, directory, name, actionLabel string) func(gui.EventCtx) {
			return func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).startPullRequestTool(ctx.Window, kind, directory, name, actionLabel)
			}
		}
		if cache.installNeed {
			manager := cache.installManager
			if manager == "" {
				manager = cache.group.RootManager
			}
			if manager == "" {
				manager = "npm"
			}
			installLabel := manager + " install"
			entries = append(entries, repoToolsMenuEntry{
				ID: "pr-tools-npm-install", Text: "Run " + installLabel,
				OnActivate: start("npm_install", "", "", installLabel),
			})
		}
		if len(group.Package) > 0 {
			entries = append(entries, repoToolsMenuEntry{
				ID: "pr-tools-package-heading", Text: "package.json scripts",
				Kind: repoToolsGroupHeading,
			})
			for _, item := range group.Package {
				item := item
				entries = append(entries, repoToolsMenuEntry{
					ID:         stableWidgetID("pr-tools-npm", item.Directory+"\x00"+item.Name),
					Text:       pullRequestToolEntryLabel(item),
					Source:     repoToolsSourcePackageJSON,
					OnActivate: start("npm_script", item.Directory, item.Name, "npm run "+item.Name),
				})
			}
		}
		if len(group.Make) > 0 {
			entries = append(entries, repoToolsMenuEntry{
				ID: "pr-tools-make-heading", Text: "Makefile targets",
				Kind: repoToolsGroupHeading,
			})
			for _, item := range group.Make {
				item := item
				entries = append(entries, repoToolsMenuEntry{
					ID:         stableWidgetID("pr-tools-make", item.Directory+"\x00"+item.Name),
					Text:       pullRequestToolEntryLabel(item),
					Source:     repoToolsSourceMakefile,
					OnActivate: start("make_target", item.Directory, item.Name, "make "+item.Name),
				})
			}
		}
		if !cache.installNeed && len(group.Package) == 0 && len(group.Make) == 0 {
			entries = append(entries, repoToolsMenuEntry{ID: "pr-tools-empty", Text: pullRequestToolsEmptyMessage, Kind: repoToolsSubtitle})
		}
	}
	return repoToolsPopoverWithOptions(entries, repoToolsPopoverOptions{
		ID: pullRequestToolsMenuID, TriggerID: pullRequestToolsMenuButtonID,
		ListID: pullRequestToolsMenuListID, A11YLabel: pullRequestToolsMenuA11YLabel,
		Disabled: disabled,
		OnOpen: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).openPullRequestToolsMenu(ctx.Window)
		},
	})
}

// startPullRequestTool provisions the managed checkout and resolves the argv
// launch off the GUI thread, then creates the go-term terminal on the GUI thread.
func (s *appState) pullRequestToolRequestCurrent(generation, token uint64) bool {
	if !s.showPullRequests {
		return false
	}
	r := &s.pullRequests.review
	return r.open && r.generation == generation && s.prTools.toolSequence == token && r.tools.busy
}

func (s *appState) startPullRequestTool(window *gui.Window, kind, directory, name, actionLabel string) {
	p := &s.pullRequests
	r := &p.review
	if !s.showPullRequests || !r.open || r.loading || r.refreshing || r.tools.busy || r.tools.terminalID != "" {
		return
	}
	s.prTools.toolSequence++
	token := s.prTools.toolSequence
	r.tools.busy = true
	r.tools.busyLabel = "Preparing pull request checkout and starting " + actionLabel + "…"
	r.tools.error = nil
	generation := r.generation
	workspaceID, repositoryID := r.workspaceID, r.repositoryID
	number := r.pr.Number
	expectedHead := strings.ToLower(r.pr.HeadRefOid)
	dbPath := s.dataPath
	appData := filepath.Dir(dbPath)
	runner := s.prTools.runner
	if runner == nil {
		runner = runGHBounded
	}
	window.InvalidateLayout()
	go func() {
		var spec toolTermSpec
		var err error
		root, repositoryName, bindErr := pullRequestBinding(dbPath, workspaceID, repositoryID)
		if bindErr != nil {
			err = bindErr
		} else {
			var checkout string
			checkout, err = ensurePullRequestToolCheckout(appData, root, repositoryID, repositoryName, number, expectedHead, runner)
			if err == nil {
				spec, err = pullRequestToolLaunchSpec(checkout, kind, directory, name)
			}
			if err == nil {
				err = verifyPullRequestToolDefinitionClean(checkout, kind, spec.Directory)
			}
			if err == nil && repositoryName != "" {
				spec.Label = repositoryName + " · " + spec.Label
			}
		}
		window.QueueCommand(func(win *gui.Window) {
			defer win.InvalidateLayout()
			current := gui.State[appState](win)
			if !current.pullRequestToolRequestCurrent(generation, token) {
				return
			}
			cr := &current.pullRequests.review
			if err != nil {
				cr.tools.busy = false
				cr.tools.busyLabel = ""
				cr.tools.error = err
				return
			}
			previousFocus := win.FocusID()
			entry, launchErr := current.launchToolTerminal(win, spec)
			if launchErr != nil {
				cr.tools.busy = false
				cr.tools.busyLabel = ""
				cr.tools.error = fmt.Errorf("Could not start %s: %v", actionLabel, launchErr)
				return
			}
			entry.PullRequest = true
			cr.tools.busy = false
			cr.tools.busyLabel = ""
			cr.tools.error = nil
			cr.tools.terminalID = entry.ID
			if entry.Term != nil {
				if win.DialogIsVisible() {
					if win.FocusID() == entry.Term.FocusID() {
						win.SetFocus(previousFocus)
					}
				} else {
					focusTerminal(win, entry.Term)
				}
			}
		})
	}()
}

func (s *appState) pullRequestToolTerminal() *toolTerminal {
	id := s.pullRequests.review.tools.terminalID
	if id == "" {
		return nil
	}
	for _, item := range s.toolTerminals {
		if item.ID == id {
			return item
		}
	}
	return nil
}

// closePullRequestToolTerminal stops and forgets the temporary PR tool
// terminal and cancels any pending provisioning or launch completion.
func (s *appState) closePullRequestToolTerminal() {
	s.prTools.toolSequence++
	r := &s.pullRequests.review
	r.tools.busy = false
	r.tools.busyLabel = ""
	r.tools.error = nil
	id := r.tools.terminalID
	r.tools.terminalID = ""
	if id != "" {
		s.closeToolTerminal(id)
	}
}

func pullRequestToolPage(w *gui.Window, state *appState) gui.View {
	entry := state.pullRequestToolTerminal()
	label := "Pull request tool"
	if entry != nil && entry.Spec.Label != "" {
		label = entry.Spec.Label
	}
	back := appButton(gui.ButtonCfg{
		ID: "pr-tool-back", Label: "Back to review",
		A11YCfg: gui.A11YCfg{A11YLabel: "Close terminal and return to pull request review"},
		Padding: gui.NewPadding(3, 8, 3, 8),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).closePullRequestToolTerminal()
			ctx.Window.InvalidateLayout()
			ctx.Consume()
		},
	})
	toolbar := gui.Row(gui.ContainerCfg{
		ID: "pr-tool-toolbar", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 4, 8),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			back,
			gui.Text(gui.TextCfg{ID: "pr-tool-label", Text: label, TextStyle: gui.CurrentTheme().TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true}),
		},
	})
	items := []gui.View{toolbar, gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(4, 0, 4, 0)})}
	if entry != nil && entry.Spec.Checkout != "" {
		items = append(items, gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 2, 8),
			Content: []gui.View{gui.Text(gui.TextCfg{
				ID: "pr-tool-worktree", Text: "Worktree: " + entry.Spec.Checkout,
				TextStyle: gui.CurrentTheme().TextStyleBodySmall, Mode: gui.TextModeWrap,
				Sizing: gui.FillFit, Focusable: true, FocusSkip: true,
			})},
		}))
		if entry.Spec.Directory != "" && filepath.Clean(entry.Spec.Directory) != filepath.Clean(entry.Spec.Checkout) {
			items = append(items, gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NewPadding(0, 8, 2, 8),
				Content: []gui.View{gui.Text(gui.TextCfg{
					ID: "pr-tool-directory", Text: "Directory: " + entry.Spec.Directory,
					TextStyle: gui.CurrentTheme().TextStyleBodySmall, Mode: gui.TextModeWrap,
					Sizing: gui.FillFit, Focusable: true, FocusSkip: true,
				})},
			}))
		}
	}
	if entry == nil || entry.Term == nil {
		items = append(items, gui.Row(gui.ContainerCfg{
			ID: "pr-tool-unavailable", Sizing: gui.FillFit, Padding: gui.NewPadding(12, 12, 12, 12),
			Content: []gui.View{gui.Text(gui.TextCfg{
				ID: "pr-tool-unavailable-text", Text: "The pull request tool terminal is unavailable.",
				TextStyle: gui.CurrentTheme().TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				Focusable: true, FocusSkip: true,
			})},
		}))
	} else {
		syncTerminalFocus(w, entry.Term)
		items = append(items, entry.Term.View(w))
	}
	// No explicit ID on any terminal ancestor: go-term focus IDs are unscoped.
	content := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Content: items,
	})
	return simplePageHeading(destinationPullRequests, "Pull request review", []string{"Pull requests"}).layout(content, true)
}

func pullRequestToolBusyText(r *pullRequestReviewState) string {
	if r.tools.busyLabel != "" {
		return r.tools.busyLabel
	}
	return "Preparing pull request checkout and starting the selected tool…"
}
