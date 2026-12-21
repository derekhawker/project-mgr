package main

import (
	"flag"
	"os"
	"path/filepath"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
)

type appState struct {
	tickets                 []ticket
	options                 []gui.ListBoxOption
	selected                []string
	err                     error
	workspace               string
	workspaces              []workspace
	selectedWorkspace       string
	ticketRoot              string
	showWorkspaces          bool
	sidebarCollapsed        map[string]bool
	loading                 bool
	generation              uint64
	archived                bool
	activeSort              string
	archiveSort             string
	refreshing              bool
	listError               error
	dataPath                string
	showRepositories        bool
	repositoryState         repositoryPageState
	workspaceCounts         map[string]workspaceCount
	countGeneration         uint64
	pendingWorkName         string
	ticketActionPending     bool
	ticketActionError       error
	ticketActionNotice      string
	ticketSplitRatio        float32
	showWorkPage            bool
	work                    workbenchState
	model                   modelState
	recent                  recentState
	create                  createTicketState
	terminals               map[string]*opencodeTerminal
	toolTerminals           []*toolTerminal
	termSeq                 uint64
	toolSeq                 uint64
	repoInstallStarted      map[string]bool
	repoToolsCache          map[string]repoDiscoveryEntry
	navigatorWidth          int
	navigatorWidthChanged   bool
	navigatorSaveToken      uint64
	changeReviewMode        string
	changeReviewModeChanged bool
	displayPreferenceNotice string
	preferenceSaves         chan preferenceSaveRequest
	changeReview            changeReviewState
	docs                    docsState
	workTicket              workTicketState
	quickRequests           quickRequestState
	quickPage               quickRequestPageState
	activeQuickRequestID    string
	workspaceCheckout       string
	newWork                 newWorkState
	picker                  workspacePickerState
	batch                   batchTicketState
	labelEditor             labelEditorState
	workspaceRename         workspaceRenameState
	workspaceDelete         workspaceDeleteState
	worktreeWarning         worktreeWarningState
	ports                   portsState
	pullRequests            pullRequestsState
	pendingInputs           pendingInputsState
	showPullRequests        bool
	showPorts               bool
}

func main() {
	data := os.Getenv("XDG_DATA_HOME")
	if data == "" {
		home, _ := os.UserHomeDir()
		data = filepath.Join(home, ".local", "share")
	}
	appData := flag.String("app-data", filepath.Join(data, "dev.opencode.projectmgr"), "Project Manager application-data directory")
	flag.Parse()

	workspaces, err := readWorkspaces(filepath.Join(*appData, "management.sqlite3"))
	state := &appState{workspaces: workspaces, dataPath: filepath.Join(*appData, "management.sqlite3"), ticketRoot: filepath.Join(*appData, "workspace-tickets"), err: err}
	window := gui.NewWindow(gui.WindowCfg{
		Title: "Project Manager", Width: 1100, Height: 720, State: state,
		OnInit: func(window *gui.Window) {
			window.SetView(ticketView)
			current := gui.State[appState](window)
			current.terminals = map[string]*opencodeTerminal{}
			current.preferenceSaves = make(chan preferenceSaveRequest, 64)
			go current.runPreferenceSaveWorker(window)
			current.loadDisplayPreferences(window)
			current.loadWorkspaceCounts(window)
			current.loadRecentTickets(window)
			current.loadQuickRequests(window)
			current.loadDefaultModel(window)
			current.startPendingInputPolling(window)
		},
		OnEvent: func(e *gui.Event, window *gui.Window) {
			state := gui.State[appState](window)
			if e.Type == gui.EventKeyDown && e.KeyCode == gui.KeyEscape {
				state.handleAppEscape(window)
			}
			state.handleChangeReviewWindowEvent(e, window)
			state.handleTerminalWindowEvent(e)
		},
		OnCloseRequest: func(window *gui.Window) {
			current := gui.State[appState](window)
			current.stopPendingInputPolling()
			current.shutdownTerminals()
			window.Close()
		},
	})
	backend.Run(window)
}

func guiTicketOption(t ticket) gui.ListBoxOption {
	return gui.NewListBoxOption(t.Name, t.Status+"   "+t.Title, t.Name)
}

func ticketView(w *gui.Window) gui.View {
	state := gui.State[appState](w)
	page := gui.View(workspaceShell(w, state))
	if state.showRepositories {
		page = repositoryPage(w, &state.repositoryState)
	} else if state.showPullRequests {
		page = pullRequestsPage(w, state)
	} else if state.showPorts {
		page = portsPage(w, state)
	}
	selectedDestination := "tickets"
	if state.showRepositories {
		selectedDestination = "repositories"
	} else if state.showPullRequests {
		selectedDestination = "pullRequests"
	} else if state.showPorts {
		selectedDestination = "ports"
	}
	navigationTabs := gui.TabBar(gui.TabBarCfg{
		ID: "main-navigation", A11YCfg: gui.A11YCfg{A11YLabel: "Application destinations"}, Variant: gui.TabUnderline,
		Selected: selectedDestination,
		Padding:  gui.NoPadding, PaddingTab: gui.NewPadding(4, 8, 4, 8),
		Items: []gui.TabBarItem{
			{ID: "tickets", Label: "Tickets"},
			{ID: "pullRequests", Label: "Pull requests"},
			{ID: "ports", Label: "Ports"},
			{ID: "repositories", Label: "Repositories"},
		},
		OnSelect: func(id string, ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			previous := ""
			if s.showRepositories {
				previous = "repositories"
			} else if s.showPullRequests {
				previous = "pullRequests"
			} else if s.showPorts {
				previous = "ports"
			}
			s.showRepositories = id == "repositories"
			s.showPullRequests = id == "pullRequests"
			s.showPorts = id == "ports"
			s.quickRequests.historyOpen = false
			s.quickRequests.deleteMode = false
			s.quickRequests.selectedDelete = nil
			s.leaveQuickRequestPage(ctx.Window)
			if s.showRepositories || s.showPullRequests || s.showPorts {
				s.leaveChangeReview(ctx.Window)
			}
			if s.showRepositories && !s.repositoryState.loaded && !s.repositoryState.loading {
				s.loadRepositories(ctx.Window)
			}
			if s.showPullRequests && previous != "pullRequests" {
				s.openPullRequests(ctx.Window)
			}
			if s.showPorts && previous != "ports" {
				s.openPorts(ctx.Window)
			}
			ctx.Consume()
		},
	})
	navigation := gui.Row(gui.ContainerCfg{
		ID: "top-navigation", Sizing: gui.FillFit, Padding: gui.NewPadding(0, 6, 0, 0),
		Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle,
		Content: []gui.View{navigationTabs, gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}), state.createMenuView(w, state)},
	})
	items := []gui.View{}
	if state.displayPreferenceNotice != "" {
		items = append(items, appNoticeBanner(state.displayPreferenceNotice))
	}
	if banner := pendingInputsBannerView(w, state); banner != nil {
		items = append(items, banner)
	}
	items = append(items, navigation, page)
	return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: items})
}

func appNoticeBanner(message string) gui.View {
	theme := gui.CurrentTheme()
	return gui.Row(gui.ContainerCfg{
		ID: "app-notice", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 4, 8),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
		Color: theme.ColorPanel, ColorBorder: theme.ColorBorder, SizeBorder: gui.BorderPx(1),
		A11YCfg: gui.A11YCfg{A11YLabel: message},
		Content: []gui.View{
			gui.Text(gui.TextCfg{ID: "app-notice-text", Text: message, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			appIconButton(appIconButtonConfig{
				ID: "dismiss-app-notice", Icon: "close", A11YLabel: "Dismiss notice",
				Variant: gui.ButtonGhost, Size: 22, IconSize: 12,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).displayPreferenceNotice = ""
					ctx.Consume()
				},
			}),
		},
	})
}

func workspaceShell(w *gui.Window, state *appState) gui.View {
	selectedTab := "recent"
	if state.showWorkspaces {
		selectedTab = "workspaces"
	}
	navigation := gui.TabBar(gui.TabBarCfg{
		ID: "ticket-tabs", A11YCfg: gui.A11YCfg{A11YLabel: "Ticket Sidebar views"}, Variant: gui.TabUnderline, Overflow: gui.TabShrink, Selected: selectedTab,
		Padding: gui.NoPadding, PaddingTab: gui.NewPadding(4, 8, 4, 8),
		OnSelect: func(id string, ctx gui.EventCtx) { gui.State[appState](ctx.Window).showWorkspaces = id == "workspaces" },
		Items: []gui.TabBarItem{
			{ID: "recent", Label: "Recent"},
			{ID: "workspaces", Label: "Workspaces"},
		},
	})
	panel := recentTicketsPanel(w, state)
	if state.showWorkspaces {
		panel = workspaceSidebarPanel(w, state)
	}
	content := workspaceView(w, state)
	return gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: []gui.View{
		gui.Column(gui.ContainerCfg{ID: "ticket-sidebar", Width: 280, Sizing: gui.FixedFill, Padding: gui.NewPadding(4, 4, 4, 4), Spacing: gui.SpacingPx(0), Content: []gui.View{state.quickRequestsRail(), navigation, panel}}),
		content,
	}})
}

func workspaceView(w *gui.Window, state *appState) gui.View {
	if state.activeQuickRequestID != "" {
		return state.quickRequestPage(w)
	}
	if state.quickRequests.historyOpen {
		return state.quickRequestsHistoryPage(w)
	}
	if state.work.Active && state.showWorkPage {
		return ticketWorkPage(w, state)
	}
	title := "Project Manager"
	var ancestors []string
	if state.selectedWorkspace != "" {
		title = "Tickets"
		ancestors = []string{"Workspace", state.workspace}
	}
	return pageLayout(title, ancestors, workspaceContent(w, state))
}

func workspaceContent(w *gui.Window, state *appState) gui.View {
	if state.err != nil {
		return gui.Label("Unable to load Workspace tickets: "+state.err.Error(), gui.TextStyle{})
	}
	if state.selectedWorkspace == "" {
		return gui.Label("Select a Workspace.", gui.TextStyle{})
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
	scope := "active"
	if state.archived {
		scope = "archived"
	}
	toolbar := gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NewPadding(2, 4, 2, 4), Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Content: []gui.View{
		gui.SegmentedControl(gui.SegmentedControlCfg{
			ID:      "ticket-archive-scope",
			A11YCfg: gui.A11YCfg{A11YLabel: "Ticket scope"},
			Options: []gui.SegmentOption{
				gui.NewSegmentOption("Active", "active"),
				gui.NewSegmentOption("Archived", "archived"),
			},
			Value: scope, Disabled: state.loading || state.refreshing,
			OnSelect: func(value string, ctx gui.EventCtx) {
				s := gui.State[appState](ctx.Window)
				archived := value == "archived"
				if s.archived == archived {
					return
				}
				s.archived = archived
				s.selected, s.tickets, s.options = nil, nil, nil
				s.loading = true
				s.refreshTickets(ctx.Window)
			},
		}),
		gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}),
		appIconButton(appIconButtonConfig{ID: "refresh-tickets", Icon: "refresh", A11YLabel: "Refresh tickets", Disabled: state.loading || state.refreshing, Loading: state.refreshing && !state.loading, OnClick: func(ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			s.refreshTickets(ctx.Window)
			s.loadWorkspaceCounts(ctx.Window)
			s.loadRecentTickets(ctx.Window)
			ctx.Consume()
		}}),
		optionDropdown("ticket-sort", "Sort tickets", sortOptions, sortValue, false, gui.NewPadding(3, 6, 3, 6), 0, func(value string, ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			if s.archived {
				s.archiveSort = value
			} else {
				s.activeSort = value
			}
			s.rebuildTicketOptions()
		}),
	}})
	var headerItems []gui.View
	if create := workspaceTicketToolbar(state); create != nil {
		headerItems = append(headerItems, create)
	}
	headerItems = append(headerItems,
		gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}),
		defaultModelControls(w, state),
	)
	if state.workspaceCheckout != "" {
		headerItems = append(headerItems, repositoryToolsMenu(w, state, state.workspaceCheckout, state.workspace, state.selectedWorkspace, false, nil, state.loading))
	}
	topItems := []gui.View{gui.Wrap(gui.ContainerCfg{ID: "workspace-ticket-header", Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, Content: headerItems})}
	if state.model.err != nil {
		topItems = append(topItems, gui.Text(gui.TextCfg{
			ID: "default-model-error", Text: "Models unavailable: " + state.model.err.Error(),
			TextStyle: gui.CurrentTheme().TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		}))
	}
	if state.ticketActionError != nil {
		topItems = append(topItems, gui.Label("Ticket action failed: "+state.ticketActionError.Error(), gui.TextStyle{}))
	}
	if state.ticketActionNotice != "" {
		topItems = append(topItems, gui.Label(state.ticketActionNotice, gui.TextStyle{}))
	}
	top := gui.Column(gui.ContainerCfg{ID: "workspace-ticket-controls", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 4, 8), Spacing: gui.SpacingPx(4), Content: topItems})
	listContent := []gui.View{toolbar}
	if state.listError != nil {
		listContent = append(listContent, gui.Label("Unable to refresh tickets: "+state.listError.Error(), gui.TextStyle{}))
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
	readerPaneCfg := gui.ContainerCfg{
		ID: "ticket-reader", Sizing: gui.FillFill, Scrollable: true, Spacing: gui.SpacingPx(0),
		Padding: gui.NewPadding(4, 8, 4, 8), Content: []gui.View{ticketReaderColumn(reader)},
	}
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
			gui.Column(readerPaneCfg),
		}})
	} else {
		panes = gui.Splitter(gui.SplitterCfg{
			ID: "ticket-workspace-splitter", Sizing: gui.FillFill, Ratio: gui.SomeF(ratio),
			HandleSize: gui.SomeF(1), ColorHandle: gui.CurrentTheme().ColorBorder,
			First:  gui.SplitterPaneCfg{MinSize: 224, MaxSize: 800, Content: []gui.View{gui.Column(listPaneCfg)}},
			Second: gui.SplitterPaneCfg{MinSize: 280, Content: []gui.View{gui.Column(readerPaneCfg)}},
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
