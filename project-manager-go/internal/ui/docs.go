package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	app "github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	"github.com/go-gui-org/go-gui/gui"
)

type docFile struct {
	Path      string
	RepoName  string
	Extension string
}

type docsState struct {
	generation     uint64
	loading        bool
	loaded         bool
	err            error
	files          []docFile
	selectedPath   string
	content        string
	contentPath    string
	contentLoading bool
	contentErr     error
	contentGen     uint64
	workGeneration uint64
	collapsed      map[string]bool
	repositoryRoot string
	workspaceID    string
}

func (s *appState) resetWorkDocs() {
	// Preserve monotonic generations so a late callback from the previous
	// ticket can never match the reset state of the next one.
	s.docs = docsState{
		generation: s.docs.generation + 1,
		contentGen: s.docs.contentGen + 1,
		collapsed:  map[string]bool{},
	}
}

var docsSkipDirs = map[string]bool{
	"node_modules": true, "vendor": true, "bower_components": true, "third_party": true,
	"pods": true, "carthage": true, "venv": true, "virtualenv": true, "site-packages": true,
}

func discoverDocumentPaths(root string) ([]string, error) {
	canonical, err := managementdb.ValidateRepoRoot(root)
	if err != nil {
		return nil, err
	}
	var files []string
	var visit func(directory string, depth int) error
	visit = func(directory string, depth int) error {
		if depth > 16 {
			return nil
		}
		entries, err := os.ReadDir(directory)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			name := entry.Name()
			if entry.Type()&os.ModeSymlink != 0 {
				continue
			}
			path := filepath.Join(directory, name)
			if entry.IsDir() {
				if strings.HasPrefix(name, ".") || docsSkipDirs[strings.ToLower(name)] {
					continue
				}
				if err := visit(path, depth+1); err != nil {
					return err
				}
				continue
			}
			extension := strings.ToLower(filepath.Ext(name))
			if extension != ".md" && extension != ".txt" {
				continue
			}
			relative, err := filepath.Rel(canonical, path)
			if err != nil {
				continue
			}
			files = append(files, filepath.ToSlash(relative))
		}
		return nil
	}
	if err := visit(canonical, 0); err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func (s *appState) loadWorkDocs(window *gui.Window, generation uint64, repository string, w workspace) {
	s.docs.generation++
	docsGen := s.docs.generation
	s.docs.workGeneration = generation
	s.docs.loading = true
	s.docs.loaded = false
	s.docs.err = nil
	s.docs.files = nil
	s.docs.selectedPath = ""
	s.docs.content = ""
	s.docs.contentErr = nil
	s.docs.workspaceID = w.ID
	s.docs.repositoryRoot = repository
	go func() {
		var files []docFile
		var walkErr error
		repoFiles, err := discoverDocumentPaths(repository)
		if err != nil {
			walkErr = err
		} else {
			for _, path := range repoFiles {
				files = append(files, docFile{Path: path, RepoName: filepath.Base(repository), Extension: strings.ToLower(filepath.Ext(path))})
			}
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.work.generation != generation || current.docs.workGeneration != generation || current.docs.generation != docsGen {
				return
			}
			current.docs.loading = false
			current.docs.loaded = true
			current.docs.err = walkErr
			current.docs.files = files
			if len(files) > 0 {
				first := files[0]
				current.selectWorkDoc(window, docsGen, first)
			}
		})
	}()
}

func (s *appState) selectWorkDoc(window *gui.Window, docsGen uint64, file docFile) {
	s.docs.contentGen++
	contentGen := s.docs.contentGen
	s.docs.selectedPath = file.Path
	s.docs.contentLoading = true
	s.docs.contentErr = nil
	s.docs.contentPath = file.Path
	root := s.docs.repositoryRoot
	workGen := s.docs.workGeneration
	relative := file.Path
	go func() {
		text, err := readRepositoryDocument(root, relative)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.work.generation != workGen || current.docs.workGeneration != workGen ||
				current.docs.generation != docsGen || current.docs.contentGen != contentGen ||
				current.docs.contentPath != relative {
				return
			}
			current.docs.contentLoading = false
			current.docs.contentErr = err
			if err == nil {
				current.docs.content = text
			}
		})
	}()
}

func readRepositoryDocument(root, relative string) (string, error) {
	canonical, err := managementdb.ValidateRepoRoot(root)
	if err != nil {
		return "", err
	}
	if relative == "" || filepath.IsAbs(relative) || strings.ContainsRune(relative, '\\') {
		return "", errors.New("Document path must be relative to its Workspace or repository.")
	}
	for _, part := range strings.Split(relative, "/") {
		if part == "" || part == "." || part == ".." {
			return "", errors.New("Document path must be relative to its Workspace or repository.")
		}
	}
	requested, err := filepath.EvalSymlinks(filepath.Join(canonical, filepath.FromSlash(relative)))
	if err != nil {
		return "", fmt.Errorf("Could not read %s: %v", relative, err)
	}
	if !app.PathWithin(requested, canonical) {
		return "", errors.New("Document path escapes its Workspace or repository.")
	}
	data, err := os.ReadFile(requested)
	if err != nil {
		return "", fmt.Errorf("Could not read %s: %v", requested, err)
	}
	if !utf8.Valid(data) {
		return "", fmt.Errorf("Document %s is not valid UTF-8.", relative)
	}
	return string(data), nil
}

type docTreeNode struct {
	Name     string
	Path     string
	File     *docFile
	Children []*docTreeNode
}

func buildDocTree(files []docFile) []*docTreeNode {
	var roots []*docTreeNode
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
				*nodes = append(*nodes, &docTreeNode{Name: part, Path: file.Path, File: &files[index]})
				break
			}
			var found *docTreeNode
			for _, node := range *nodes {
				if node.File == nil && node.Path == prefix {
					found = node
					break
				}
			}
			if found == nil {
				found = &docTreeNode{Name: part, Path: prefix}
				*nodes = append(*nodes, found)
			}
			nodes = &found.Children
		}
	}
	var sortNodes func([]*docTreeNode)
	sortNodes = func(nodes []*docTreeNode) {
		sort.SliceStable(nodes, func(i, j int) bool {
			if (nodes[i].File == nil) != (nodes[j].File == nil) {
				return nodes[i].File != nil
			}
			return sidebarTextLess(nodes[i].Name, nodes[j].Name)
		})
		for _, node := range nodes {
			sortNodes(node.Children)
		}
	}
	sortNodes(roots)
	return roots
}

func (s *appState) docsPanel(window *gui.Window, state *appState) gui.View {
	d := &state.docs
	if d.loading && !d.loaded {
		return loadingRows("Loading documents…", 6)
	}
	if d.err != nil && len(d.files) == 0 {
		items := []gui.View{
			gui.Label("Could not load documents: "+d.err.Error(), gui.TextStyle{}),
			appActionButton(gui.ButtonCfg{ID: "retry-docs", Label: "Retry", OnClick: func(ctx gui.EventCtx) {
				s := gui.State[appState](ctx.Window)
				ws, ok := findWorkspace(s.workspaces, s.work.WorkspaceID)
				if !ok {
					return
				}
				s.loadWorkDocs(ctx.Window, s.work.generation, s.work.ProjectDirectory, ws)
				ctx.Consume()
			}}),
		}
		return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NewPadding(8, 12, 8, 12), Spacing: gui.SpacingPx(8), Content: items})
	}
	if len(d.files) == 0 {
		return pageContentInset(gui.Label("No Markdown or text documents are available.", gui.TextStyle{}))
	}
	contentItems := []gui.View{}
	if d.contentPath != "" {
		contentItems = append(contentItems, gui.Text(gui.TextCfg{
			ID: "docs-content-path", Text: d.contentPath, TextStyle: gui.CurrentTheme().TextStyleTitleSmall,
			Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true,
		}))
	}
	if d.contentLoading {
		contentItems = append(contentItems, loadingInline("Loading document…"))
	} else if d.contentErr != nil {
		contentItems = append(contentItems, gui.Label("Could not load document: "+d.contentErr.Error(), gui.CurrentTheme().TextStyleError))
	} else if strings.HasSuffix(strings.ToLower(d.contentPath), ".txt") {
		contentItems = append(contentItems, gui.Text(gui.TextCfg{
			ID: "docs-content-text", Text: d.content, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		}))
	} else {
		contentItems = append(contentItems, window.Markdown(gui.MarkdownCfg{
			ID: "docs-content-markdown", Source: d.content, Style: gui.DefaultMarkdownStyle(),
			DisableExternalAPIs: true, Focusable: true,
		}))
	}
	content := appScrollable(gui.ContainerCfg{
		ID: "docs-content", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly,
		Color: torOSMarkdownSurface,
	}, gui.NewPadding(6, 12, 6, 12), 8, contentItems)
	ratio := state.navigatorSplitterRatio(window)
	// The document tree is a warm-grey TorOS sidebar pane framed by the shared 2px
	// border and shadow border. Build its rows inside the sidebar theme scope
	// so widget factories resolve dark ink and sidebar selection defaults.
	navigatorPane := gui.Themed(appSidebarTheme, func(*gui.Window) gui.View {
		var treeRows []gui.View
		var addNodes func(nodes []*docTreeNode, level int)
		addNodes = func(nodes []*docTreeNode, level int) {
			for _, node := range nodes {
				if node.File != nil {
					selected := d.selectedPath == node.File.Path
					label := node.Name
					btn := appListRowButton(gui.ButtonCfg{
						ID:      stableWidgetID("doc-file", node.File.Path),
						A11YCfg: gui.A11YCfg{A11YLabel: "Open document " + node.File.Path},
						Content: []gui.View{
							appDecorativeIcon("fileText", 13),
							gui.Text(gui.TextCfg{Text: label, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
						},
						Variant: gui.ButtonGhost, Sizing: gui.FillFit,
						Padding:    gui.NewPadding(2, 6, 2, 6+float32(level)*14),
						SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
						A11YState: func() gui.AccessState {
							if selected {
								return gui.AccessStateSelected
							}
							return 0
						}(),
						OnClick: func(ctx gui.EventCtx) {
							s := gui.State[appState](ctx.Window)
							file := *node.File
							s.selectWorkDoc(ctx.Window, s.docs.generation, file)
							ctx.Consume()
						},
					})
					treeRows = append(treeRows, btn)
					continue
				}
				expanded := !d.collapsed[node.Path]
				icon := "chevronRight"
				if expanded {
					icon = "chevron"
				}
				treeRows = append(treeRows, appListRowButton(gui.ButtonCfg{
					ID:      stableWidgetID("doc-dir", node.Path),
					A11YCfg: gui.A11YCfg{A11YLabel: "Folder " + node.Name},
					Content: []gui.View{
						appIcon(icon, 13, appButtonIconColor(gui.ButtonGhost)),
						appDecorativeIcon("folder", 13),
						gui.Text(gui.TextCfg{Text: node.Name, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
					},
					Variant: gui.ButtonGhost, Sizing: gui.FillFit,
					Padding:    gui.NewPadding(2, 6, 2, 4+float32(level)*14),
					SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
					OnClick: func(ctx gui.EventCtx) {
						p := &gui.State[appState](ctx.Window).docs
						if p.collapsed == nil {
							p.collapsed = map[string]bool{}
						}
						p.collapsed[node.Path] = !p.collapsed[node.Path]
						ctx.Consume()
					},
				}))
				if expanded {
					addNodes(node.Children, level+1)
				}
			}
		}
		addNodes(buildDocTree(d.files), 0)
		tree := appScrollable(gui.ContainerCfg{
			ID: "docs-tree", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly,
		}, gui.NewPadding(4, 4, 4, 4), 0, appJoinListDividers(treeRows))
		return secondSidebarPane(secondSidebarPaneConfig{
			ID: "docs-navigator-pane", Fill: torOSSidebar, Padding: 0, Spacing: 0,
			Content: []gui.View{tree},
		})
	})
	return gui.Splitter(gui.SplitterCfg{
		ID: "docs-navigator-splitter", Sizing: gui.FillFill, Ratio: gui.SomeF(ratio),
		HandleSize: gui.SomeF(navigatorHandleWidth), ColorHandle: torOSDivider,
		First:  gui.SplitterPaneCfg{MinSize: minNavigatorWidth, MaxSize: maxNavigatorWidth, Content: []gui.View{navigatorPane}},
		Second: gui.SplitterPaneCfg{MinSize: 280, Content: []gui.View{content}},
		OnChange: func(ratio float32, _ gui.SplitterCollapsed, ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).updateNavigatorWidthFromRatio(ctx.Window, ratio)
		},
		A11YCfg: gui.A11YCfg{A11YLabel: "Resize file navigator"}, Focusable: true,
	})
}
