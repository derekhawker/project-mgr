package ui

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
)

type appState struct {
	tickets                   []ticket
	options                   []gui.ListBoxOption
	selected                  []string
	err                       error
	workspace                 string
	workspaces                []workspace
	selectedWorkspace         string
	ticketRoot                string
	showWorkspaces            bool
	showTicketsDestination    bool
	sidebarCollapsed          map[string]bool
	loading                   bool
	generation                uint64
	archived                  bool
	activeSort                string
	archiveSort               string
	refreshing                bool
	listError                 error
	dataPath                  string
	showQuickRequests         bool
	sidebarMode               string
	repositoryState           repositoryPageState
	workspaceCounts           map[string]workspaceCount
	countGeneration           uint64
	pendingWorkName           string
	ticketActionPending       bool
	ticketActionError         error
	ticketActionNotice        string
	ticketSplitRatio          float32
	showWorkPage              bool
	work                      workbenchState
	model                     modelState
	recent                    recentState
	create                    createTicketState
	terminals                 map[string]*opencodeTerminal
	toolTerminals             []*toolTerminal
	workspaceTerminal         workspaceTerminalState
	termSeq                   uint64
	toolSeq                   uint64
	repoInstallStarted        map[string]bool
	repoToolsCache            map[string]repoDiscoveryEntry
	prTools                   prToolsState
	navigatorWidth            int
	navigatorWidthChanged     bool
	navigationExpanded        bool
	navigationExpandedChanged bool
	navigatorSaveToken        uint64
	changeReviewMode          string
	changeReviewModeChanged   bool
	displayPreferenceNotice   string
	displayPreferenceDetail   string
	ticketArchiveNotice       string
	preferenceSaves           chan preferenceSaveRequest
	changeReview              changeReviewState
	docs                      docsState
	workTicket                workTicketState
	quickRequests             quickRequestState
	quickPage                 quickRequestPageState
	activeQuickRequestID      string
	workspaceCheckout         string
	newWork                   newWorkState
	picker                    workspacePickerState
	batch                     batchTicketState
	labelEditor               labelEditorState
	workspaceRename           workspaceRenameState
	workspaceDelete           workspaceDeleteState
	ports                     portsState
	pullRequests              pullRequestsState
	pendingInputs             pendingInputsState
	ticketStatus              ticketStatusState
	showPullRequests          bool
	showSettings              bool
	settingsSection           string
	ticketWatch               ticketWatchState
	ticketArchive             ticketAutoArchiveState
	workspaceLoading          bool
	pendingTicketRefresh      bool
}

// MainOptions lets alternate entry points configure the window and attach
// lifecycle hooks around the normal application run loop. Zero options keep
// Main's behavior unchanged.
type MainOptions struct {
	ConfigureWindow func(*gui.WindowCfg)
	OnWindowInit    func(*gui.Window)
	OnWindowClose   func()
}

func defaultAppDataDir() string {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, _ := os.UserHomeDir()
		data = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(data, "dev.opencode.projectmgr")
}

var appDataFlag = flag.String("app-data", defaultAppDataDir(), "Project Manager application-data directory")

func Main() {
	if err := MainWithOptions(MainOptions{}); err != nil {
		fmt.Fprintf(os.Stderr, "Project Manager: %v\n", err)
		os.Exit(1)
	}
}

// MainWithOptions runs the normal application lifecycle with optional
// window configuration and hooks. It returns window-creation or event-loop
// errors so alternate launchers can report them and exit cleanly.
func MainWithOptions(options MainOptions) error {
	if !flag.Parsed() {
		flag.Parse()
	}
	appData := *appDataFlag

	gui.SetTheme(appTheme())
	workspaces, err := readWorkspaces(filepath.Join(appData, "management.sqlite3"))
	state := &appState{workspaces: workspaces, dataPath: filepath.Join(appData, "management.sqlite3"), ticketRoot: filepath.Join(appData, "workspace-tickets"), err: err}
	cfg := gui.WindowCfg{
		Title: "Project Manager", Width: 1100, Height: 720, State: state,
		OnInit: func(window *gui.Window) {
			window.SetView(ticketView)
			if err := registerAppWindowCommands(window); err != nil {
				fmt.Fprintf(os.Stderr, "Application window commands could not be registered: %v\n", err)
			}
			current := gui.State[appState](window)
			current.terminals = map[string]*opencodeTerminal{}
			current.preferenceSaves = make(chan preferenceSaveRequest, 64)
			go current.runPreferenceSaveWorker(window)
			current.loadDisplayPreferences(window)
			if err := current.startTicketWatcher(window); err != nil {
				fmt.Fprintf(os.Stderr, "Workspace ticket watcher could not start: %v\n", err)
			}
			current.startTicketAutoArchive(window)
			current.loadWorkspaceCounts(window)
			current.loadRecentTickets(window)
			current.loadQuickRequests(window)
			current.loadModels(window)
			current.startPendingInputPolling(window)
			current.startTicketStatusPolling(window)
			if options.OnWindowInit != nil {
				options.OnWindowInit(window)
			}
		},
		OnCloseRequest: func(window *gui.Window) {
			current := gui.State[appState](window)
			current.stopTicketWatcher()
			current.stopTicketAutoArchive()
			current.stopPendingInputPolling()
			current.stopTicketStatusPolling()
			current.shutdownTerminals()
			if options.OnWindowClose != nil {
				options.OnWindowClose()
			}
			window.Close()
		},
	}
	if options.ConfigureWindow != nil {
		options.ConfigureWindow(&cfg)
	}
	window := gui.NewWindow(cfg)
	return backend.RunE(window)
}

func guiTicketOption(t ticket) gui.ListBoxOption {
	return gui.NewListBoxOption(t.Name, t.Status+"   "+t.Title, t.Name)
}

func ticketView(w *gui.Window) gui.View {
	state := gui.State[appState](w)
	var page gui.View
	switch state.currentDestination() {
	case destinationWorkspaces:
		page = workspacesPage(w, state)
	case destinationSettings:
		page = settingsPage(w, state)
	case destinationQuickRequests:
		if state.activeQuickRequestID == "" {
			page = state.quickRequestsHistoryPage(w)
		} else {
			page = workspaceShell(w, state)
		}
	default:
		page = workspaceShell(w, state)
	}
	var banners []gui.View
	if state.displayPreferenceNotice != "" {
		banners = append(banners, appNoticeBanner(state.displayPreferenceNotice, state.displayPreferenceDetail))
	}
	if state.ticketArchiveNotice != "" {
		banners = append(banners, appTicketArchiveNoticeBanner(state.ticketArchiveNotice))
	}
	if banner := pendingInputsBannerView(w, state); banner != nil {
		banners = append(banners, banner)
	}
	// No IDs on the shell containers: terminal views must not inherit
	// ID-bearing ancestors or go-term's unscoped focus IDs break.
	contentItems := make([]gui.View, 0, len(banners)+1)
	contentItems = append(contentItems, banners...)
	contentItems = append(contentItems, page)
	content := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Content: contentItems,
	})
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Content: []gui.View{workspaceSidebar(w, state), content},
	})
}

func appNoticeBanner(message, detail string) gui.View {
	return appAlertBanner(appAlertBannerConfig{
		ID: "app-notice", Severity: appAlertError,
		Title: message, TitleID: "app-notice-text", Detail: detail,
		DismissID: "dismiss-app-notice", DismissLabel: "Dismiss alert",
		OnDismiss: func(ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			s.displayPreferenceNotice = ""
			s.displayPreferenceDetail = ""
			ctx.Window.InvalidateLayout()
		},
	})
}

func appTicketArchiveNoticeBanner(message string) gui.View {
	var rows []gui.View
	for index, line := range strings.Split(strings.TrimSpace(message), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		rows = append(rows, appAlertTextLine(fmt.Sprintf("ticket-archive-notice-line-%d", index), line))
	}
	return appAlertBanner(appAlertBannerConfig{
		ID: "ticket-archive-notice", Severity: appAlertError,
		Title: "Couldn't archive finished tickets", TitleID: "ticket-archive-notice-text",
		Rows:      rows,
		DismissID: "dismiss-ticket-archive-notice", DismissLabel: "Dismiss alert",
		OnDismiss: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).ticketArchiveNotice = ""
			ctx.Window.InvalidateLayout()
		},
	})
}

func ticketWorkChromeActive(state *appState) bool {
	return state != nil && state.activeQuickRequestID == "" &&
		state.work.Active && state.showWorkPage && !state.work.Standalone &&
		state.work.TicketName != ""
}

// setTicketWorkActiveTab switches workbench tabs. The persistent ticket sidebar
// stays the same 280px width on every tab, including Change Review.
func (s *appState) setTicketWorkActiveTab(tab string) {
	s.work.ActiveTab = tab
}

func workspaceSidebar(w *gui.Window, state *appState) gui.View {
	return gui.Themed(appSidebarTheme, func(win *gui.Window) gui.View {
		if w != nil {
			win = w
		}
		modeBlock := gui.Column(gui.ContainerCfg{
			Sizing:  gui.FillFit,
			Padding: gui.NewPadding(secondSidebarPadding, secondSidebarPadding, secondSidebarPadding, secondSidebarPadding),
			Spacing: gui.SpacingPx(6), SizeBorder: gui.NoBorder,
			Content: []gui.View{sidebarModeControl(state)},
		})
		createItems := []gui.View{state.createMenuView(win, state)}
		if state.sidebarModeValue() == sidebarModeQrs {
			createItems = append(createItems, state.quickRequestsAllButton())
		}
		createBlock := gui.Column(gui.ContainerCfg{
			Sizing:  gui.FillFit,
			Padding: gui.NewPadding(secondSidebarPadding, secondSidebarPadding, secondSidebarPadding, secondSidebarPadding),
			Spacing: gui.SpacingPx(6), SizeBorder: gui.NoBorder,
			Content: createItems,
		})
		topItems := []gui.View{
			modeBlock,
			appListDivider("ticket-sidebar-top-divider"),
			createBlock,
		}
		top := secondSidebarPane(secondSidebarPaneConfig{
			ID: "ticket-sidebar-top", FixedWidth: true, Fill: torOSPage, FitHeight: true,
			Padding: 0, Spacing: 0, Content: topItems,
		})
		var middle gui.View
		if state.sidebarModeValue() == sidebarModeQrs {
			middle = state.quickRequestsRail()
		} else {
			middle = secondSidebarPane(secondSidebarPaneConfig{
				ID: "ticket-sidebar-tickets", FixedWidth: true,
				Padding: 0, Spacing: 0,
				Content: []gui.View{
					sidebarSectionHeading("ticket-sidebar-heading", "Tickets"),
					recentTicketsPanel(win, state),
				},
			})
		}
		// The outer ticket sidebar is a darker seam column: its warm-grey
		// panels sit flush with the shared 280px pane edges, and the exposed
		// seam separates the stacked top, list, and destination panes.
		return secondSidebarPane(secondSidebarPaneConfig{
			ID: "ticket-sidebar", FixedWidth: true, Fill: torOSSidebarSeam,
			Padding: 0, Spacing: 6, Unframed: true,
			Content: []gui.View{top, middle, sidebarDestinationsPane(state)},
		})
	})
}

func workspaceShell(w *gui.Window, state *appState) gui.View {
	spec, content, flush := workspacePageParts(w, state)
	return spec.Layout(content, flush)
}

// workspacePageParts returns the destination masthead and body for pages that
// live inside the workspace shell. The persistent ticket sidebar sits beside
// the completed page in the right content column.
func workspacePageParts(w *gui.Window, state *appState) (pageHeadingSpec, gui.View, bool) {
	if state.activeQuickRequestID != "" {
		return state.quickRequestPageParts(w)
	}
	if state.work.Active && state.showWorkPage {
		return ticketWorkPageParts(w, state)
	}
	if state.showTicketsDestination || state.selectedWorkspace == "" {
		return simplePageHeading(destinationTickets, "Tickets", nil), recentTicketsDestinationPage(w, state), false
	}
	if state.workspaceTerminalShown() {
		return state.workspaceTerminalPageParts(w)
	}
	spec := workspaceTicketsHeadingSpec(destinationTickets, "Tickets", state.workspace, func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).selectDestination(destinationWorkspaces, ctx.Window)
		ctx.Consume()
	})
	return spec, workspaceContent(w, state), false
}

func workspaceContent(w *gui.Window, state *appState) gui.View {
	if state.err != nil {
		return pageContentInset(gui.Label("Unable to load Workspace tickets: "+state.err.Error(), gui.TextStyle{}))
	}
	var selected *ticket
	for index := range state.tickets {
		t := &state.tickets[index]
		if len(state.selected) > 0 && t.Name == state.selected[0] {
			selected = t
			break
		}
	}
	list := ticketListRowsView(w, state)
	if state.loading {
		list = loadingRows("Loading tickets…", 6)
	}
	sortValue := state.sortMode()
	sortOptions := []gui.SelectOption{gui.NewSelectOption("Status", "status"), gui.NewSelectOption("Recently modified", "modified"), gui.NewSelectOption("Title", "title")}
	if state.archived {
		sortOptions = []gui.SelectOption{gui.NewSelectOption("Archive time", "archived"), gui.NewSelectOption("Status", "status"), gui.NewSelectOption("Title", "title")}
	}
	scopeDisabled := state.loading || state.refreshing
	selectScope := func(archived bool) func(gui.EventCtx) {
		return func(ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			if s.archived == archived {
				ctx.Consume()
				return
			}
			s.archived = archived
			s.selected, s.tickets, s.options = nil, nil, nil
			s.loading = true
			s.refreshTickets(ctx.Window)
			ctx.Consume()
		}
	}
	toolbar := gui.Row(gui.ContainerCfg{ID: "workspace-ticket-toolbar", Sizing: gui.FillFit, Padding: gui.NewPadding(2, 8, 2, 8), Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Content: []gui.View{
		appSegmentedControl(appSegmentedControlConfig{
			ID: "ticket-archive-scope", A11YLabel: "Ticket scope", Disabled: scopeDisabled,
			Options: []appSegmentOption{
				{ID: "ticket-archive-active", Label: "Active", Value: "active", Selected: !state.archived},
				{ID: "ticket-archive-archived", Label: "Archived", Value: "archived", Selected: state.archived},
			},
			OnSelect: func(value string, ctx gui.EventCtx) {
				selectScope(value == "archived")(ctx)
			},
		}),
		gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}),
		appIconButton(appIconButtonConfig{ID: "refresh-tickets", Icon: "refresh", A11YLabel: "Refresh tickets", Disabled: state.loading || state.refreshing, Loading: state.refreshing && !state.loading, OnClick: func(ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			s.refreshTickets(ctx.Window)
			s.loadWorkspaceCounts(ctx.Window)
			s.loadRecentTickets(ctx.Window)
			ctx.Consume()
		}}),
		optionDropdown(optionDropdownConfig{
			ID: "ticket-sort", A11YLabel: "Sort tickets", Options: sortOptions, Selected: sortValue,
			Padding: gui.NewPadding(3, 6, 3, 6), MinWidth: 120,
			OnSelect: func(value string, ctx gui.EventCtx) {
				s := gui.State[appState](ctx.Window)
				if s.archived {
					s.archiveSort = value
				} else {
					s.activeSort = value
				}
				s.rebuildTicketOptions()
			},
		}),
	}})
	var headerItems []gui.View
	if create := workspaceTicketToolbar(w, state); create != nil {
		headerItems = append(headerItems, create)
	}
	headerItems = append(headerItems,
		gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}),
	)
	if state.workspaceCheckout != "" {
		headerItems = append(headerItems, repositoryToolsMenu(w, state, state.workspaceCheckout, state.workspace, state.selectedWorkspace, func(win *gui.Window) {
			gui.State[appState](win).openWorkspaceTerminal(win)
		}, false, state.loading))
	}
	topItems := []gui.View{gui.Wrap(gui.ContainerCfg{ID: "workspace-ticket-header", Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, Content: headerItems})}
	if state.ticketActionError != nil {
		topItems = append(topItems, gui.Label("Ticket action failed: "+state.ticketActionError.Error(), gui.TextStyle{}))
	}
	if state.ticketActionNotice != "" {
		topItems = append(topItems, gui.Label(state.ticketActionNotice, gui.TextStyle{}))
	}
	top := gui.Column(gui.ContainerCfg{ID: "workspace-ticket-controls", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 4, 8), Spacing: gui.SpacingPx(4), Content: topItems})
	listContent := []gui.View{toolbar}
	if state.listError != nil {
		listContent = append(listContent, pageMessageInsetWide(gui.Label("Unable to refresh tickets: "+state.listError.Error(), gui.TextStyle{})))
	}
	if state.loading {
		list = pageMessageInsetWide(loadingRows("Loading tickets…", 6))
	}
	listContent = append(listContent, list)
	reader := []gui.View{gui.Label("Select a ticket to read it.", gui.TextStyle{})}
	if selected != nil {
		reader = ticketReaderItems(w, *selected)
	}
	ratio := state.ticketSplitRatio
	if ratio <= 0 {
		ratio = 0.56
	}
	listPaneCfg := gui.ContainerCfg{ID: "ticket-list-pane", Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: listContent}
	readerPane := appScrollable(gui.ContainerCfg{
		ID: "ticket-reader", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly,
		Color: torOSMarkdownSurface,
	}, gui.NewPadding(4, 8, 4, 8), 0, []gui.View{ticketReaderColumn(reader)})
	// Narrow windows stack the list above the reader rather than squeezing
	// row actions and metadata into unreadable columns (matching the
	// reference app's stacked narrow layout).
	var panes gui.View
	if width, _ := w.WindowSize(); width > 0 && width < 1000 {
		listPaneCfg.Sizing = gui.FillFixed
		listPaneCfg.Height = 224
		panes = gui.Column(gui.ContainerCfg{ID: "ticket-narrow-columns", Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: []gui.View{
			gui.Column(listPaneCfg),
			gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(0, 4, 0, 4)}),
			readerPane,
		}})
	} else {
		panes = gui.Splitter(gui.SplitterCfg{
			ID: "ticket-workspace-splitter", Sizing: gui.FillFill, Ratio: gui.SomeF(ratio),
			HandleSize: gui.SomeF(torOSDividerWidth), ColorHandle: torOSDivider,
			First:  gui.SplitterPaneCfg{MinSize: 224, MaxSize: 800, Content: []gui.View{gui.Column(listPaneCfg)}},
			Second: gui.SplitterPaneCfg{MinSize: 280, Content: []gui.View{readerPane}},
			OnChange: func(ratio float32, _ gui.SplitterCollapsed, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).ticketSplitRatio = ratio
			},
			A11YCfg: gui.A11YCfg{A11YLabel: "Resize ticket list and reader"}, Focusable: true,
		})
	}
	return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: []gui.View{
		top,
		panes,
	}})
}
