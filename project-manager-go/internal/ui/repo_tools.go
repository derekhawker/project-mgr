package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	app "github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	"github.com/go-gui-org/go-gui/gui"
)

type repoToolEntry struct {
	Name      string
	Directory string
}

type repoToolGroup struct {
	RepositoryID string
	Name         string
	Path         string
	Package      []repoToolEntry
	Make         []repoToolEntry
	InstallNeed  bool
}

var repoDirSkip = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "bower_components": true,
	"third_party": true, "pods": true, "carthage": true, "venv": true,
	"virtualenv": true, "site-packages": true, "target": true, "dist": true,
	"build": true, "release": true,
}

func parsePackageScripts(data []byte) []string {
	var parsed struct {
		Scripts map[string]json.RawMessage `json:"scripts"`
	}
	if json.Unmarshal(data, &parsed) != nil {
		return nil
	}
	names := make([]string, 0, len(parsed.Scripts))
	for name := range parsed.Scripts {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func parseMakeTargets(contents string) []string {
	seen := map[string]bool{}
	var targets []string
	for _, rawLine := range strings.Split(contents, "\n") {
		line := strings.TrimSuffix(rawLine, "\r")
		if line == "" || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "#") {
			continue
		}
		index := strings.IndexByte(line, ':')
		if index < 0 {
			continue
		}
		// Skip make variable assignments such as `NAME := value`.
		if index+1 < len(line) && line[index+1] == '=' {
			continue
		}
		for _, raw := range strings.Fields(line[:index]) {
			if raw == "" || strings.HasPrefix(raw, ".") || strings.Contains(raw, "%") {
				continue
			}
			valid := true
			for _, r := range raw {
				if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("_@./-", r)) {
					valid = false
					break
				}
			}
			if valid && !seen[raw] {
				seen[raw] = true
				targets = append(targets, raw)
			}
		}
	}
	sort.Strings(targets)
	return targets
}

func packageScriptsAt(path string) []string {
	data, err := os.ReadFile(filepath.Join(path, "package.json"))
	if err != nil {
		return nil
	}
	return parsePackageScripts(data)
}

func makeTargetsAt(path string) []string {
	for _, name := range []string{"GNUmakefile", "makefile", "Makefile"} {
		data, err := os.ReadFile(filepath.Join(path, name))
		if err == nil {
			return parseMakeTargets(string(data))
		}
	}
	return nil
}

func discoverProjectDirs(root string) []struct{ Rel, Path string } {
	var found []struct{ Rel, Path string }
	var visit func(directory string, depth int)
	visit = func(directory string, depth int) {
		if depth > 12 {
			return
		}
		rel, _ := filepath.Rel(root, directory)
		if rel == "." {
			rel = ""
		}
		found = append(found, struct{ Rel, Path string }{filepath.ToSlash(rel), directory})
		entries, err := os.ReadDir(directory)
		if err != nil {
			return
		}
		for _, entry := range entries {
			if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
				continue
			}
			name := entry.Name()
			if strings.HasPrefix(name, ".") || repoDirSkip[name] || repoDirSkip[strings.ToLower(name)] {
				continue
			}
			visit(filepath.Join(directory, name), depth+1)
		}
	}
	visit(root, 0)
	return found
}

func discoverRepoTools(repositoryID, name, root string) (repoToolGroup, error) {
	canonical, err := managementdb.ValidateRepoRoot(root)
	if err != nil {
		return repoToolGroup{}, fmt.Errorf("Repository %s is unavailable: %v", name, err)
	}
	group := repoToolGroup{
		RepositoryID: repositoryID, Name: name, Path: canonical,
		InstallNeed: fileExists(filepath.Join(canonical, "package.json")) && !app.IsDir(filepath.Join(canonical, "node_modules")),
	}
	for _, dir := range discoverProjectDirs(canonical) {
		for _, script := range packageScriptsAt(dir.Path) {
			group.Package = append(group.Package, repoToolEntry{Name: script, Directory: dir.Rel})
		}
		for _, target := range makeTargetsAt(dir.Path) {
			group.Make = append(group.Make, repoToolEntry{Name: target, Directory: dir.Rel})
		}
	}
	sort.Slice(group.Package, func(i, j int) bool {
		if group.Package[i].Directory != group.Package[j].Directory {
			return group.Package[i].Directory < group.Package[j].Directory
		}
		return group.Package[i].Name < group.Package[j].Name
	})
	sort.Slice(group.Make, func(i, j int) bool {
		if group.Make[i].Directory != group.Make[j].Directory {
			return group.Make[i].Directory < group.Make[j].Directory
		}
		return group.Make[i].Name < group.Make[j].Name
	})
	return group, nil
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func resolveRepoToolTarget(root, sourceDirectory string) (string, string, error) {
	canonical, err := managementdb.ValidateRepoRoot(root)
	if err != nil {
		return "", "", err
	}
	target := canonical
	if sourceDirectory != "" {
		if filepath.IsAbs(sourceDirectory) {
			return "", "", errors.New("Invalid repository tool source directory.")
		}
		for _, part := range strings.Split(filepath.ToSlash(sourceDirectory), "/") {
			if part == ".." || part == "." || part == "" {
				return "", "", errors.New("Invalid repository tool source directory.")
			}
		}
		resolved, err := filepath.EvalSymlinks(filepath.Join(canonical, filepath.FromSlash(sourceDirectory)))
		if err != nil || !app.PathWithin(resolved, canonical) || !app.IsDir(resolved) {
			return "", "", errors.New("Tool source directory must be inside the repository.")
		}
		target = resolved
	}
	return canonical, target, nil
}

func repoLaunchSpec(root, sourceDirectory, kind, name string) (toolTermSpec, error) {
	_, target, err := resolveRepoToolTarget(root, sourceDirectory)
	if err != nil {
		return toolTermSpec{}, err
	}
	var program string
	var args []string
	var label string
	switch kind {
	case "npm_install":
		if !fileExists(filepath.Join(target, "package.json")) || app.IsDir(filepath.Join(target, "node_modules")) {
			return toolTermSpec{}, errors.New("The selected repository tool is no longer available.")
		}
		program, args, label = "npm", []string{"install"}, "npm install"
	case "npm_script":
		available := false
		for _, script := range packageScriptsAt(target) {
			if script == name {
				available = true
				break
			}
		}
		if !available {
			return toolTermSpec{}, errors.New("The selected repository tool is no longer available.")
		}
		program, args, label = "npm", []string{"run", "--", name}, "npm run "+name
	case "make_target":
		available := false
		for _, t := range makeTargetsAt(target) {
			if t == name {
				available = true
				break
			}
		}
		if !available {
			return toolTermSpec{}, errors.New("The selected repository tool is no longer available.")
		}
		program, args, label = "make", []string{"--", name}, "make "+name
	case "shell":
		program, label = defaultShell(), "Terminal"
	default:
		return toolTermSpec{}, errors.New("Unknown repository tool.")
	}
	executable, err := resolveExecutable(program)
	if err != nil {
		return toolTermSpec{}, err
	}
	return toolTermSpec{Label: label, Executable: executable, Args: args, Directory: target}, nil
}

func (s *appState) startTool(window *gui.Window, spec toolTermSpec) {
	s.work.ToolError = nil
	entry, err := s.launchToolTerminal(window, spec)
	if err != nil {
		s.work.ToolError = fmt.Errorf("Could not start %s: %v", spec.Label, err)
		if !s.work.Active || !s.showWorkPage {
			s.ticketActionError = s.work.ToolError
		}
		window.InvalidateLayout()
		return
	}
	if s.work.Active && s.showWorkPage {
		s.leaveChangeReview(window)
		s.setTicketWorkActiveTab("terminal")
		s.work.ActiveToolID = entry.ID
	} else {
		// Browser-level tools still open an owner work terminal tab; switching
		// to an active work page exposes it without stopping sessions.
		s.showWorkPage = true
		s.work.Active = true
		s.setTicketWorkActiveTab("terminal")
		s.work.ActiveToolID = entry.ID
	}
	s.focusActiveWorkTerminal(window)
	window.InvalidateLayout()
}

func (s *appState) runHandoff(window *gui.Window, action, directory string) {
	if info, err := os.Stat(directory); err != nil || !info.IsDir() {
		s.ticketActionError = errors.New("Workspace checkout is unavailable.")
		if s.work.Active && s.showWorkPage {
			s.work.ActionError = s.ticketActionError
		}
		window.InvalidateLayout()
		return
	}
	executable, args, err := externalLaunch(action, directory)
	if err != nil {
		s.ticketActionError = err
		if s.work.Active && s.showWorkPage {
			s.work.ActionError = err
		}
		window.InvalidateLayout()
		return
	}
	errorSink := &s.ticketActionError
	if s.work.Active && s.showWorkPage {
		errorSink = &s.work.ActionError
	}
	*errorSink = nil
	go func() {
		err := spawnExternal(executable, args)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			if err != nil {
				current := gui.State[appState](window)
				if current.work.Active && current.showWorkPage {
					current.work.ActionError = err
				} else {
					current.ticketActionError = err
				}
			}
		})
	}()
}

type repoDiscoveryEntry struct {
	loading bool
	loaded  bool
	group   repoToolGroup
	err     error
}

func repoToolsMenuOpen(window *gui.Window) bool {
	for _, id := range window.ResolveID("repo-tools-menu") {
		if gui.PopoverIsOpen(id, window) {
			return true
		}
	}
	return false
}

func closeRepoToolsMenuByID(ctx gui.EventCtx, menuID string) {
	for _, id := range ctx.Window.ResolveID(menuID) {
		gui.PopoverDismiss(id, ctx.Window)
	}
}

type repoToolsEntryKind int

const (
	repoToolsAction repoToolsEntryKind = iota
	repoToolsSubtitle
	repoToolsSectionHeading
	repoToolsGroupHeading
)

type repoToolsGroupSource int

const (
	repoToolsSourceNone repoToolsGroupSource = iota
	repoToolsSourcePackageJSON
	repoToolsSourceMakefile
)

type repoToolsMenuEntry struct {
	ID   string
	Text string
	Kind repoToolsEntryKind
	// Source tags discovered script rows so package.json scripts and Makefile
	// targets stay visually distinct and indented under matching headings.
	Source     repoToolsGroupSource
	Separator  bool
	Disabled   bool
	OnActivate func(gui.EventCtx)
}

type repoToolsPopoverOptions struct {
	ID        string
	TriggerID string
	ListID    string
	A11YLabel string
	Disabled  bool
	OnOpen    func(gui.EventCtx)
}

// repoToolsPopover renders the Tools menu as a wider (~1.5× the default
// menu pane width) popover with a stable 300px list. The trigger uses the
// shared raised action-button treatment while menu entries stay flat rows; the
// panel keeps Popover's Escape/outside-focus dismissal and keyboard focus
// handling.
func repoToolsPopover(entries []repoToolsMenuEntry, disabled bool) gui.View {
	return repoToolsPopoverWithOptions(entries, repoToolsPopoverOptions{
		ID: "repo-tools-menu", TriggerID: "repo-tools-menu-button",
		ListID: "repo-tools-menu-list", A11YLabel: "Repository tools", Disabled: disabled,
	})
}

func repoToolsPopoverWithOpen(entries []repoToolsMenuEntry, disabled bool, onOpen func(gui.EventCtx)) gui.View {
	return repoToolsPopoverWithOptions(entries, repoToolsPopoverOptions{
		ID: "repo-tools-menu", TriggerID: "repo-tools-menu-button",
		ListID: "repo-tools-menu-list", A11YLabel: "Repository tools", Disabled: disabled,
		OnOpen: onOpen,
	})
}

func repoToolsPopoverWithOptions(entries []repoToolsMenuEntry, opts repoToolsPopoverOptions) gui.View {
	if opts.ID == "" {
		opts.ID = "repo-tools-menu"
	}
	if opts.TriggerID == "" {
		opts.TriggerID = "repo-tools-menu-button"
	}
	if opts.ListID == "" {
		opts.ListID = "repo-tools-menu-list"
	}
	if opts.A11YLabel == "" {
		opts.A11YLabel = "Repository tools"
	}
	theme := gui.CurrentTheme()
	muted := theme.TextStyleBodySmall
	muted.Color = torOSMuted
	sectionStyle := theme.TextStyleBodySmall.Bold()
	sectionStyle.Size = 11
	sectionStyle.Color = torOSMuted
	sectionStyle.LetterSpacing = 0.3
	groupStyle := theme.TextStyleBodySmall.Bold()
	groupStyle.Color = torOSText
	const (
		repoToolsPlayIconSize   float32 = 11
		repoToolsPlayIconGap    float32 = 6
		repoToolsScriptRowInset float32 = 12
	)
	playIcon := func() gui.View {
		return appMenuIcon("play", repoToolsPlayIconSize)
	}
	scriptInset := func() gui.View {
		return gui.Row(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: repoToolsScriptRowInset, Height: 1, Padding: gui.NoPadding,
			SizeBorder: gui.NoBorder, Color: gui.ColorTransparent,
		})
	}
	var rows []gui.View
	for index, entry := range entries {
		entry := entry
		switch {
		case entry.Separator:
			rows = append(rows, appMenuSeparator())
		case entry.Kind == repoToolsSectionHeading:
			rowCfg := gui.ContainerCfg{
				ID: entry.ID, Sizing: gui.FillFit, Padding: gui.NewPadding(6, 8, 3, 8),
				Color: torOSMenuPanel, SizeBorder: gui.NoBorder,
				A11YRole: gui.AccessRoleHeading, A11YCfg: gui.A11YCfg{A11YLabel: entry.Text},
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: entry.Text, TextStyle: sectionStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				},
			}
			rows = append(rows, gui.Row(rowCfg))
		case entry.Kind == repoToolsGroupHeading:
			// Group headings are not clickable and blend into the yellow
			// menu pane; clickable rows carry the black menu-ink play icon
			// and script rows carry a leading inset beneath their heading.
			rows = append(rows, gui.Row(gui.ContainerCfg{
				ID: entry.ID, Sizing: gui.FillFit, Padding: gui.NewPadding(5, 8, 5, 8),
				VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
				Color: torOSMenuPanel, Radius: gui.RadiusPx(2),
				A11YRole: gui.AccessRoleHeading, A11YCfg: gui.A11YCfg{A11YLabel: entry.Text},
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: entry.Text, TextStyle: groupStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				},
			}))
		case entry.Kind == repoToolsSubtitle:
			rowCfg := gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 2, 8), Content: []gui.View{
					gui.Text(gui.TextCfg{Text: entry.Text, TextStyle: muted, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				},
			}
			if entry.ID != "" {
				rowCfg.ID = entry.ID
			}
			rows = append(rows, gui.Row(rowCfg))
		default:
			button := gui.ButtonCfg{
				ID: entry.ID, A11YCfg: gui.A11YCfg{A11YLabel: entry.Text},
				Variant: gui.ButtonGhost, Sizing: gui.FillFit,
				Padding:    gui.NewPadding(4, secondSidebarPadding, 4, secondSidebarPadding),
				HAlign:     gui.Some(gui.HAlignStart),
				SizeBorder: gui.NoBorder, Disabled: entry.Disabled,
				OnClick: func(ctx gui.EventCtx) {
					closeRepoToolsMenuByID(ctx, opts.ID)
					if entry.OnActivate != nil {
						entry.OnActivate(ctx)
					}
					ctx.Consume()
				},
			}
			// Every clickable tool row carries a black right-facing play icon;
			// script rows add a leading inset beneath their non-clickable group
			// heading so package.json scripts and Makefile targets stay grouped.
			rowContent := make([]gui.View, 0, 3)
			if entry.Source != repoToolsSourceNone {
				rowContent = append(rowContent, scriptInset())
			}
			rowContent = append(rowContent,
				playIcon(),
				gui.Text(gui.TextCfg{Text: entry.Text, TextStyle: theme.TextStyleBody, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			)
			button.Content = []gui.View{gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(repoToolsPlayIconGap),
				VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder, Content: rowContent,
			})}
			rows = append(rows, appMenuButton(button))
			if index+1 < len(entries) && !entries[index+1].Separator && entries[index+1].Kind == repoToolsAction {
				rows = append(rows, appMenuSeparator())
			}
		}
	}
	if len(rows) == 0 {
		rows = append(rows, gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 4, 8), Content: []gui.View{
				gui.Text(gui.TextCfg{Text: "No tools available.", TextStyle: muted, Sizing: gui.FillFit}),
			},
		}))
	}
	panel := gui.Column(gui.ContainerCfg{
		ID: opts.ListID, Width: 300, Sizing: gui.FixedFit,
		Padding: gui.NewPadding(4, 4, 4, 4), Spacing: gui.SpacingPx(1), Content: rows,
	})
	disabled := opts.Disabled
	return appPopover(nil, gui.PopoverCfg{
		ID:         opts.ID,
		Padding:    gui.NoPadding,
		Colors:     appMenuPopoverColors(),
		SizeBorder: gui.BorderThin,
		Radius:     gui.RadiusPx(2),
		Trigger: func(toggle func(gui.EventCtx)) gui.View {
			return appPopoverMenuTrigger(opts.ID, appPopoverMenuTriggerConfig{
				ID: opts.TriggerID, Label: "Tools", A11YLabel: opts.A11YLabel,
				Disabled: disabled, OnOpen: opts.OnOpen,
			}, toggle)
		},
		Content: []gui.View{panel},
	})
}

func (s *appState) startRepoInstall(window *gui.Window, directory, repoName, repoID string) {
	canonical, err := managementdb.ValidateRepoRoot(directory)
	if err != nil {
		s.work.ToolError = err
		s.ticketActionError = err
		window.InvalidateLayout()
		return
	}
	key := repoID + ":" + canonical
	if s.repoInstallStarted == nil {
		s.repoInstallStarted = map[string]bool{}
	}
	if s.repoInstallStarted[key] {
		return
	}
	s.repoInstallStarted[key] = true
	spec, err := repoLaunchSpec(directory, "", "npm_install", "")
	if err != nil {
		delete(s.repoInstallStarted, key)
		s.work.ToolError = err
		s.ticketActionError = err
		window.InvalidateLayout()
		return
	}
	if repoName != "" {
		spec.Label = repoName + " · " + spec.Label
	}
	before := len(s.toolTerminals)
	s.startTool(window, spec)
	if len(s.toolTerminals) == before {
		delete(s.repoInstallStarted, key)
		return
	}
	for _, item := range s.toolTerminals[before:] {
		item.InstallKey = key
	}
}

func repositoryToolsMenu(window *gui.Window, state *appState, directory, repoName, repoID string, onShell func(*gui.Window), discoverCommands bool, disabled bool) gui.View {
	entries := []repoToolsMenuEntry{
		{ID: "tools-open-in", Text: "Open in…", Kind: repoToolsSectionHeading},
	}
	if onShell != nil {
		entries = append(entries, repoToolsMenuEntry{
			ID: "tools-shell", Text: "Open in terminal",
			OnActivate: func(ctx gui.EventCtx) {
				onShell(ctx.Window)
			},
		})
	}
	entries = append(entries,
		repoToolsMenuEntry{ID: "tools-external-terminal", Text: "Open in external terminal", OnActivate: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).runHandoff(ctx.Window, "external_terminal", directory)
		}},
		repoToolsMenuEntry{ID: "tools-idea", Text: "Open in IntelliJ", OnActivate: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).runHandoff(ctx.Window, "idea", directory)
		}},
		repoToolsMenuEntry{ID: "tools-folder", Text: "Show in folder", OnActivate: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).runHandoff(ctx.Window, "folder", directory)
		}},
	)
	// Only the ticket-workbench Tools menu discovers repository commands; the
	// Workspace browser and terminal-page menus offer the in-app terminal plus
	// OS handoffs. Opening the workbench menu also reloads the ticket so a
	// freshly recorded worktree replaces a stale discovery target.
	if !discoverCommands {
		return repoToolsPopover(entries, disabled)
	}
	onOpen := func(ctx gui.EventCtx) {
		state.reloadActiveWorkTicket(ctx.Window)
	}
	cacheKey := repoID + "\x00" + directory
	if state.repoToolsCache == nil {
		state.repoToolsCache = map[string]repoDiscoveryEntry{}
	}
	cache, known := state.repoToolsCache[cacheKey]
	if !known {
		state.repoToolsCache[cacheKey] = repoDiscoveryEntry{loading: true}
		go func() {
			group, err := discoverRepoTools(repoID, repoName, directory)
			window.QueueCommand(func(win *gui.Window) {
				cur := gui.State[appState](win)
				if cur.repoToolsCache == nil {
					cur.repoToolsCache = map[string]repoDiscoveryEntry{}
				}
				cur.repoToolsCache[cacheKey] = repoDiscoveryEntry{loaded: true, group: group, err: err}
				win.InvalidateLayout()
			})
		}()
		entries = append(entries, repoToolsMenuEntry{Separator: true}, repoToolsMenuEntry{Text: "Loading repository commands…", Kind: repoToolsSubtitle})
	} else if cache.loading || !cache.loaded {
		entries = append(entries, repoToolsMenuEntry{Separator: true}, repoToolsMenuEntry{Text: "Loading repository commands…", Kind: repoToolsSubtitle})
	} else if cache.err != nil {
		entries = append(entries, repoToolsMenuEntry{Text: cache.err.Error(), Kind: repoToolsSubtitle})
	} else {
		group := cache.group
		installKey := repoID + ":" + group.Path
		installStarted := state.repoInstallStarted != nil && state.repoInstallStarted[installKey]
		entries = append(entries, repoToolsMenuEntry{Separator: true})
		if group.InstallNeed {
			if installStarted {
				entries = append(entries, repoToolsMenuEntry{Text: "Dependencies missing · npm install is running.", Kind: repoToolsSubtitle})
			} else {
				entries = append(entries, repoToolsMenuEntry{
					ID: "tools-npm-install", Text: "Run npm install",
					OnActivate: func(ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).startRepoInstall(ctx.Window, directory, group.Name, repoID)
					},
				})
			}
		}
		if len(group.Package) > 0 {
			entries = append(entries, repoToolsMenuEntry{ID: "tools-package-heading", Text: "package.json scripts", Kind: repoToolsGroupHeading})
			for _, entry := range group.Package {
				entry := entry
				entries = append(entries, repoToolsMenuEntry{
					ID: stableWidgetID("tools-npm", entry.Directory+"\x00"+entry.Name), Text: entry.Name,
					Source: repoToolsSourcePackageJSON,
					OnActivate: func(ctx gui.EventCtx) {
						s := gui.State[appState](ctx.Window)
						spec, err := repoLaunchSpec(directory, entry.Directory, "npm_script", entry.Name)
						if err != nil {
							s.work.ToolError = err
							s.ticketActionError = err
							return
						}
						if group.Name != "" {
							spec.Label = group.Name + " · " + spec.Label
						}
						s.startTool(ctx.Window, spec)
					},
				})
			}
		}
		if len(group.Make) > 0 {
			entries = append(entries, repoToolsMenuEntry{ID: "tools-make-heading", Text: "Makefile targets", Kind: repoToolsGroupHeading})
			for _, entry := range group.Make {
				entry := entry
				entries = append(entries, repoToolsMenuEntry{
					ID: stableWidgetID("tools-make", entry.Directory+"\x00"+entry.Name), Text: entry.Name,
					Source: repoToolsSourceMakefile,
					OnActivate: func(ctx gui.EventCtx) {
						s := gui.State[appState](ctx.Window)
						spec, err := repoLaunchSpec(directory, entry.Directory, "make_target", entry.Name)
						if err != nil {
							s.work.ToolError = err
							s.ticketActionError = err
							return
						}
						if group.Name != "" {
							spec.Label = group.Name + " · " + spec.Label
						}
						s.startTool(ctx.Window, spec)
					},
				})
			}
		}
		if len(group.Package) == 0 && len(group.Make) == 0 && !group.InstallNeed {
			entries = append(entries, repoToolsMenuEntry{Text: "No repository commands detected", Kind: repoToolsSubtitle})
		}
		if group.InstallNeed && !installStarted && repoToolsMenuOpen(window) {
			// Opening Tools starts dependency installation for repositories
			// missing node_modules, once per repository checkout.
			canonical := group.Path
			window.QueueCommand(func(win *gui.Window) {
				cur := gui.State[appState](win)
				cur.startRepoInstall(win, canonical, group.Name, repoID)
			})
		}
	}
	return repoToolsPopoverWithOpen(entries, disabled, onOpen)
}
