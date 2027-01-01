package ui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	portops "github.com/derekhawker/project-mgr/project-manager-go/internal/ports"
	"github.com/go-gui-org/go-gui/gui"
)

func navigationTestState(t *testing.T) *appState {
	t.Helper()
	root := t.TempDir()
	featureWriteFile(t, filepath.Join(root, "alpha", "ticket.md"),
		"---\ntitle: Alpha ticket\nstatus: draft\n---\nBody\n")
	featureWriteFile(t, filepath.Join(root, "beta", "ticket.md"),
		"---\ntitle: Beta ticket\nstatus: draft\n---\nBody\n")
	return &appState{
		ticketRoot: root,
		workspaces: []workspace{
			{ID: "alpha-id", Name: "Alpha", Slug: "alpha"},
			{ID: "beta-id", Name: "Beta", Slug: "beta"},
		},
		recent: recentState{loaded: true},
	}
}

func navigationTestWindow(t *testing.T, state *appState) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 1100, Height: 720,
		OnInit: func(w *gui.Window) { w.SetView(ticketView) },
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	return w
}

func navigationTestClick(t *testing.T, w *gui.Window, leaf string) {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) == 0 {
		t.Fatalf("missing widget %q; ids: %v", leaf, w.EffectiveIDs())
	}
	if err := w.TestClick(ids[0]); err != nil {
		t.Fatalf("click %s: %v", leaf, err)
	}
	w.TestRender(nil)
}

func navigationTestOpenSettingsModels(t *testing.T, w *gui.Window) {
	t.Helper()
	navigationTestClick(t, w, "nav-settings")
}

func navigationTestWaitWorkspace(t *testing.T, w *gui.Window, state *appState, id string) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for state.loading && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		w.PumpFrame()
		w.TestRender(nil)
	}
	if state.loading || state.selectedWorkspace != id {
		t.Fatalf("workspace %s not loaded: loading=%v selected=%q", id, state.loading, state.selectedWorkspace)
	}
	w.TestRender(nil)
}

func navigationTestNode(t *testing.T, layout *gui.Layout, w *gui.Window, id string) *gui.Layout {
	t.Helper()
	ids := w.ResolveID(id)
	if len(ids) == 0 {
		t.Fatalf("missing %q: %v", id, w.EffectiveIDs())
	}
	node, ok := layout.FindByID(ids[0])
	if !ok || node == nil || node.Shape == nil {
		t.Fatalf("%s layout missing", id)
	}
	return node
}

func navigationTestHoverShowsTooltip(t *testing.T, w *gui.Window, leaf, want string) {
	t.Helper()
	layout := w.TestRender(nil)
	ids := w.ResolveID(leaf)
	if len(ids) == 0 {
		t.Fatalf("missing widget %q; ids: %v", leaf, w.EffectiveIDs())
	}
	node, ok := layout.FindByID(ids[0])
	if !ok || node == nil || node.Shape == nil {
		t.Fatalf("layout missing for %q", leaf)
	}
	cx := node.Shape.X + node.Shape.Width/2
	cy := node.Shape.Y + node.Shape.Height/2
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx, MouseY: cy})
	w.TestRender(nil)
	for i := 0; i < 12; i++ {
		w.TestStep(100 * time.Millisecond)
		w.TestRender(nil)
	}
	if !portsTestHasText(w.TestRender(nil), want) {
		t.Fatalf("hovering %q did not show tooltip %q", leaf, want)
	}
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: 1, MouseY: 1})
	w.TestRender(nil)
	for i := 0; i < 12; i++ {
		w.TestStep(100 * time.Millisecond)
		w.TestRender(nil)
	}
}

func navigationTestTextCount(layout *gui.Layout, text string) int {
	if layout == nil {
		return 0
	}
	count := 0
	if layout.Shape != nil && layout.Shape.TC != nil && strings.Contains(layout.Shape.TC.Text, text) {
		count++
	}
	for i := range layout.Children {
		count += navigationTestTextCount(&layout.Children[i], text)
	}
	return count
}

func navigationTestHoverHasNoTooltip(t *testing.T, w *gui.Window, leaf string, forbidden ...string) {
	t.Helper()
	layout := w.TestRender(nil)
	ids := w.ResolveID(leaf)
	if len(ids) == 0 {
		t.Fatalf("missing widget %q; ids: %v", leaf, w.EffectiveIDs())
	}
	node, ok := layout.FindByID(ids[0])
	if !ok || node == nil || node.Shape == nil {
		t.Fatalf("layout missing for %q", leaf)
	}
	before := make(map[string]int, len(forbidden))
	for _, text := range forbidden {
		before[text] = navigationTestTextCount(layout, text)
	}
	cx := node.Shape.X + node.Shape.Width/2
	cy := node.Shape.Y + node.Shape.Height/2
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx, MouseY: cy})
	w.TestRender(nil)
	for i := 0; i < 12; i++ {
		w.TestStep(100 * time.Millisecond)
		w.TestRender(nil)
	}
	layout = w.TestRender(nil)
	for _, text := range forbidden {
		if got := navigationTestTextCount(layout, text); got > before[text] {
			t.Fatalf("hovering %q should not show tooltip %q (text count %d -> %d)", leaf, text, before[text], got)
		}
	}
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: 1, MouseY: 1})
	w.TestRender(nil)
	for i := 0; i < 12; i++ {
		w.TestStep(100 * time.Millisecond)
		w.TestRender(nil)
	}
}

func navigationTestLayoutIconResource(node *gui.Layout) string {
	if node == nil {
		return ""
	}
	var resources []string
	if node.Shape != nil && strings.Contains(node.Shape.Resource, "<svg") {
		resources = append(resources, node.Shape.Resource)
	}
	for i := range node.Children {
		if resource := navigationTestLayoutIconResource(&node.Children[i]); resource != "" {
			resources = append(resources, resource)
		}
	}
	return strings.Join(resources, "\n")
}

func TestPersistentSidebarShellReplacesNavigationRail(t *testing.T) {
	state := navigationTestState(t)
	state.quickRequests.loaded = true
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)

	for _, id := range []string{
		"app-navigation-rail", "navigation-toggle",
		"ticket-sidebar-gutter", "ticket-work-sidebar-toggle",
	} {
		if ids := w.ResolveID(id); len(ids) != 0 {
			t.Fatalf("removed navigation control %q still rendered: %v", id, ids)
		}
	}
	sidebar := navigationTestNode(t, layout, w, "ticket-sidebar")
	if sidebar.Shape.Width != secondSidebarWidth {
		t.Fatalf("sidebar width = %.1f, want %.1f", sidebar.Shape.Width, secondSidebarWidth)
	}
	if sidebar.Shape.X < 0 || sidebar.Shape.X > 1.5 {
		t.Fatalf("sidebar x = %.1f, want the left edge of the window", sidebar.Shape.X)
	}
	heading := navigationTestNode(t, layout, w, "page-heading")
	if heading.Shape.X < sidebar.Shape.X+sidebar.Shape.Width-0.5 {
		t.Fatalf("page heading x=%.1f should sit right of sidebar right=%.1f",
			heading.Shape.X, sidebar.Shape.X+sidebar.Shape.Width)
	}
	tickets := navigationTestNode(t, layout, w, "recent-tickets-page")
	if tickets.Shape.X < sidebar.Shape.X+sidebar.Shape.Width-0.5 {
		t.Fatalf("page content x=%.1f should sit right of sidebar right=%.1f",
			tickets.Shape.X, sidebar.Shape.X+sidebar.Shape.Width)
	}

	top := navigationTestNode(t, layout, w, "ticket-sidebar-top")
	create := navigationTestNode(t, layout, w, "global-create-menu-toggle")
	if create.Shape.X < top.Shape.X || create.Shape.X+create.Shape.Width > top.Shape.X+top.Shape.Width+0.5 {
		t.Fatalf("Create trigger overflows sidebar top pane: trigger x=%.1f right=%.1f pane x=%.1f right=%.1f",
			create.Shape.X, create.Shape.X+create.Shape.Width, top.Shape.X, top.Shape.X+top.Shape.Width)
	}
	wantInner := top.Shape.Width - 2*torOSDividerWidth - 2*secondSidebarPadding
	if create.Shape.Width < wantInner-1 || create.Shape.Width > wantInner+1 {
		t.Fatalf("Create trigger width = %.1f, want full-width %.1f", create.Shape.Width, wantInner)
	}
	if layoutByExactText(create, "Create…") == nil {
		t.Fatalf("Create trigger should show the Create… label")
	}
	if chevron := navigationTestLayoutIconResource(create); !strings.Contains(chevron, "M4 6l4 4 4-4") {
		t.Fatalf("Create trigger should show a downward chevron, got icon resource %q", chevron)
	}

	mode := navigationTestNode(t, layout, w, "sidebar-mode-control")
	if create.Shape.Y < mode.Shape.Y+mode.Shape.Height-0.5 {
		t.Fatalf("Create trigger y=%.1f should sit below the Tickets/QRs switcher bottom=%.1f",
			create.Shape.Y, mode.Shape.Y+mode.Shape.Height)
	}
	if create.Shape.Y-(mode.Shape.Y+mode.Shape.Height) < 12 {
		t.Fatalf("Create trigger should have breathing room below the switcher: gap=%.1f",
			create.Shape.Y-(mode.Shape.Y+mode.Shape.Height))
	}
	divider := navigationTestNode(t, layout, w, "ticket-sidebar-top-divider")
	if divider.Shape.Y < mode.Shape.Y+mode.Shape.Height-0.5 ||
		divider.Shape.Y+divider.Shape.Height > create.Shape.Y+0.5 {
		t.Fatalf("sidebar top divider y=%.1f h=%.1f should separate switcher bottom=%.1f and Create y=%.1f",
			divider.Shape.Y, divider.Shape.Height, mode.Shape.Y+mode.Shape.Height, create.Shape.Y)
	}
	if !divider.Shape.Color.Eq(torOSSidebarRowLine) || divider.Shape.Height != torOSDividerWidth {
		t.Fatalf("sidebar top divider = color=%+v height=%.1f, want sidebar row line %.1fpx",
			divider.Shape.Color, divider.Shape.Height, torOSDividerWidth)
	}
	if len(w.ResolveID("sidebar-all-quick-requests")) != 0 {
		t.Fatal("All Quick Requests button belongs in QRs mode, not default Tickets mode")
	}
	if len(w.ResolveID("sidebar-all-tickets")) != 0 {
		t.Fatal("removed All Tickets destination button still rendered in Tickets mode")
	}
	if mode.Shape.Width < wantInner-1 || mode.Shape.Width > wantInner+1 {
		t.Fatalf("mode control width = %.1f, want sidebar inner width %.1f", mode.Shape.Width, wantInner)
	}
	if mode.Shape.Height != appSegmentedControlHeight {
		t.Fatalf("mode control height = %.1f, want shared %.1f", mode.Shape.Height, appSegmentedControlHeight)
	}
	ticketSeg := navigationTestNode(t, layout, w, "sidebar-mode-tickets")
	qrsSeg := navigationTestNode(t, layout, w, "sidebar-mode-qrs")
	if ticketSeg.Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Tickets mode should be selected by default")
	}
	if qrsSeg.Shape.A11YState&gui.AccessStateSelected != 0 {
		t.Fatal("QRs mode should not be selected by default")
	}
	if !ticketSeg.Shape.Color.Eq(torOSControlWhite) || !ticketSeg.Shape.ColorBorder.Eq(torOSControlBorder) ||
		ticketSeg.Shape.SizeBorder != 1 {
		t.Fatalf("selected Tickets segment should use the shared white default face with light border: fill=%+v border=%.1f/%+v",
			ticketSeg.Shape.Color, ticketSeg.Shape.SizeBorder, ticketSeg.Shape.ColorBorder)
	}
	if qrsSeg.Shape.Color.A != 0 || qrsSeg.Shape.ColorBorder.A != 0 {
		t.Fatalf("inactive QRs segment should stay flat/transparent: fill=%+v border=%+v", qrsSeg.Shape.Color, qrsSeg.Shape.ColorBorder)
	}
	if !mode.Shape.Color.Eq(torOSPage) || !mode.Shape.ColorBorder.Eq(torOSControlBorder) ||
		mode.Shape.SizeBorder != 1 || mode.Shape.Radius != appButtonCornerRadius {
		t.Fatalf("sidebar segmented control track = fill=%+v border=%.1f/%+v radius=%.1f, want torOSPage with shared 1px border and 2px radius",
			mode.Shape.Color, mode.Shape.SizeBorder, mode.Shape.ColorBorder, mode.Shape.Radius)
	}
	if len(w.ResolveID("sidebar-qr-badge")) != 0 {
		t.Fatal("QR badge should be omitted when the count is zero")
	}
	if len(w.ResolveID("ticket-sidebar-tickets")) == 0 {
		t.Fatalf("Tickets list pane missing: %v", w.EffectiveIDs())
	}
	if len(w.ResolveID("quick-requests-rail")) != 0 {
		t.Fatal("QR list pane should not stack beside the default Tickets list")
	}

	destinations := navigationTestNode(t, layout, w, "ticket-sidebar-destinations")
	workspaces := navigationTestNode(t, layout, w, "nav-workspaces")
	compact := []struct {
		id, label string
	}{
		{"nav-ports", "Ports"},
		{"nav-repositories", "Repos"},
		{"nav-settings", ""},
	}
	var lastRight float32
	for index, tc := range compact {
		node := navigationTestNode(t, layout, w, tc.id)
		if node.Shape.Y < workspaces.Shape.Y+workspaces.Shape.Height-0.5 {
			t.Fatalf("sidebar destination %q y=%.1f should sit below the Workspaces row bottom=%.1f",
				tc.id, node.Shape.Y, workspaces.Shape.Y+workspaces.Shape.Height)
		}
		if index > 0 && node.Shape.Y != compactY(t, layout, w, compact[0].id) {
			t.Fatalf("sidebar compact destination %q y=%.1f should share the bottom row y=%.1f",
				tc.id, node.Shape.Y, compactY(t, layout, w, compact[0].id))
		}
		if index > 0 && node.Shape.X < lastRight-0.5 {
			t.Fatalf("sidebar destination %q x=%.1f should follow previous destination right=%.1f",
				tc.id, node.Shape.X, lastRight)
		}
		lastRight = node.Shape.X + node.Shape.Width
		if tc.label != "" {
			if layoutByExactText(node, tc.label) == nil {
				t.Fatalf("sidebar destination %q should show its visible compact label %q", tc.id, tc.label)
			}
		} else {
			if layoutByExactText(node, "Settings") != nil {
				t.Fatal("Settings destination should show only the gear icon with no visible label")
			}
			gear := layoutByResourceContaining(node, "M8 5.3a2.7")
			if gear == nil {
				t.Fatal("Settings destination should show the gear glyph")
			}
			if !gear.Shape.Color.Eq(torOSSidebarInk) {
				t.Fatalf("Settings gear icon color = %+v, want black ink %+v", gear.Shape.Color, torOSSidebarInk)
			}
			if node.Shape.Width != sidebarDestinationCompactHeight {
				t.Fatalf("Settings icon-only width = %.1f, want square %.1f matching the icon",
					node.Shape.Width, sidebarDestinationCompactHeight)
			}
			center := node.Shape.X + node.Shape.Width/2
			gearCenter := gear.Shape.X + gear.Shape.Width/2
			if diff := center - gearCenter; diff < -1 || diff > 1 {
				t.Fatalf("Settings gear center x=%.1f should center in compact slot x=%.1f", gearCenter, center)
			}
		}
		if node.Shape.X < destinations.Shape.X || node.Shape.X+node.Shape.Width > destinations.Shape.X+destinations.Shape.Width+0.5 {
			t.Fatalf("sidebar destination %q overflows destination pane", tc.id)
		}
		if node.Shape.Height != sidebarDestinationCompactHeight {
			t.Fatalf("compact sidebar destination %q height = %.1f, want %.1f",
				tc.id, node.Shape.Height, sidebarDestinationCompactHeight)
		}
	}
	if layoutByExactText(workspaces, "Workspaces") == nil {
		t.Fatal("Workspaces destination should show its visible label")
	}
	if workspaces.Shape.X < destinations.Shape.X || workspaces.Shape.X+workspaces.Shape.Width > destinations.Shape.X+destinations.Shape.Width+0.5 {
		t.Fatal("Workspaces destination overflows destination pane")
	}
	for _, removed := range []string{"nav-pullRequests", "nav-tickets", "nav-quickRequests"} {
		if ids := w.ResolveID(removed); len(ids) != 0 {
			t.Fatalf("removed sidebar destination %q still rendered: %v", removed, ids)
		}
	}
}

func TestSidebarBottomDestinationsIndicateActiveDestination(t *testing.T) {
	originalList := listPortListenersForRefresh
	originalLoad := loadSavedPortSelectionForOpen
	listPortListenersForRefresh = func() ([]portops.PortListener, error) { return nil, nil }
	loadSavedPortSelectionForOpen = func(string) (string, error) { return defaultPortsSelection, nil }
	t.Cleanup(func() {
		listPortListenersForRefresh = originalList
		loadSavedPortSelectionForOpen = originalLoad
	})

	state := navigationTestState(t)
	state.quickRequests.loaded = true
	state.repositoryState.loaded = true
	state.dataPath = featureDB(t)
	state.model = modelState{loaded: true, current: "openai/gpt-6-luna", catalog: settingsTestCatalog()}
	w := navigationTestWindow(t, state)

	selectedOnly := func(t *testing.T, want string) *gui.Layout {
		t.Helper()
		layout := w.TestRender(nil)
		for _, id := range []string{"nav-workspaces", "nav-ports", "nav-repositories", "nav-settings"} {
			node := navigationTestNode(t, layout, w, id)
			selected := node.Shape.A11YState&gui.AccessStateSelected != 0
			if id == want && !selected {
				t.Fatalf("%s should be marked selected", id)
			}
			if id != want && selected {
				t.Fatalf("%s should not be selected while %s is active", id, want)
			}
		}
		return layout
	}

	navigationTestClick(t, w, "nav-workspaces")
	layout := selectedOnly(t, "nav-workspaces")
	if !state.showWorkspaces || state.currentDestination() != destinationWorkspaces {
		t.Fatalf("Workspaces destination not selected: %+v", state)
	}
	heading := navigationTestNode(t, layout, w, "page-heading")
	if !portsTestHasText(heading, "Workspaces") {
		t.Fatal("Workspaces page heading missing")
	}
	if navigationTestNode(t, layout, w, "workspaces-tab-workspaces").Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Workspaces tab should be selected by default")
	}

	state.pullRequests.initialized = true
	navigationTestClick(t, w, "workspaces-tab-pull-requests")
	if !state.showWorkspaces || !state.showPullRequests || state.currentDestination() != destinationWorkspaces {
		t.Fatalf("Pull requests tab state wrong: workspaces=%v pullRequests=%v destination=%q",
			state.showWorkspaces, state.showPullRequests, state.currentDestination())
	}
	selectedOnly(t, "nav-workspaces")
	if len(w.ResolveID("nav-pullRequests")) != 0 {
		t.Fatal("Pull requests should not have a sidebar destination")
	}
	if len(w.ResolveID("pr-browser")) == 0 {
		t.Fatalf("Pull requests tab content missing: %v", w.EffectiveIDs())
	}

	// Selecting the sidebar Workspaces button returns to the Workspaces tab.
	navigationTestClick(t, w, "nav-workspaces")
	if !state.showWorkspaces || state.showPullRequests {
		t.Fatalf("sidebar Workspaces should clear the Pull requests tab: workspaces=%v pullRequests=%v",
			state.showWorkspaces, state.showPullRequests)
	}
	layout = w.TestRender(nil)
	if navigationTestNode(t, layout, w, "workspaces-tab-workspaces").Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Workspaces tab should be selected after clicking sidebar Workspaces")
	}

	navigationTestClick(t, w, "nav-ports")
	settingsTestWait(t, w, func(current *appState) bool {
		return current.currentSettingsSection() == settingsSectionPorts && !current.ports.busy
	}, "Ports shortcut did not open unified Settings Ports")
	if !state.showSettings || state.currentDestination() != destinationSettings {
		t.Fatalf("Ports shortcut left unified Settings: show=%v destination=%q", state.showSettings, state.currentDestination())
	}
	selectedOnly(t, "nav-ports")

	navigationTestClick(t, w, "nav-repositories")
	if state.currentSettingsSection() != settingsSectionRepositories {
		t.Fatalf("Repositories shortcut section = %q", state.currentSettingsSection())
	}
	selectedOnly(t, "nav-repositories")

	navigationTestClick(t, w, "nav-settings")
	if state.currentSettingsSection() != settingsSectionModels {
		t.Fatalf("Settings gear section = %q, want models", state.currentSettingsSection())
	}
	selectedOnly(t, "nav-settings")

	navigationTestClick(t, w, "nav-workspaces")
	if state.showSettings || state.settingsSection != "" || !state.showWorkspaces || state.showPullRequests {
		t.Fatalf("leaving Settings for Workspaces left stale state: %+v", state)
	}
	selectedOnly(t, "nav-workspaces")
}

func TestSidebarModeSwitchesBetweenTicketsAndQuickRequests(t *testing.T) {
	state := navigationTestState(t)
	state.quickRequests = quickRequestState{
		loaded: true,
		all:    []quickRequestRecord{{TaskID: "qr1", Name: "Fix build", CreatedAt: time.Now().UnixMilli()}},
	}
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar-tickets")) == 0 || len(w.ResolveID("quick-requests-rail")) != 0 {
		t.Fatalf("default middle pane should show only Tickets: %v", w.EffectiveIDs())
	}
	ticketsHeading := navigationTestNode(t, layout, w, "ticket-sidebar-heading")
	if ticketsHeading.Shape.A11YRole != gui.AccessRoleHeading || ticketsHeading.Shape.Width != 0 || ticketsHeading.Shape.Height != 0 {
		t.Fatalf("ticket sidebar heading should be screen-reader-only heading: %+v", ticketsHeading.Shape)
	}

	navigationTestClick(t, w, "sidebar-mode-qrs")
	if state.sidebarModeValue() != sidebarModeQrs {
		t.Fatalf("sidebar mode = %q, want qrs", state.sidebarModeValue())
	}
	layout = w.TestRender(nil)
	if len(w.ResolveID("quick-requests-rail")) == 0 || len(w.ResolveID("ticket-sidebar-tickets")) != 0 {
		t.Fatalf("QR mode should show only the Quick Requests pane: %v", w.EffectiveIDs())
	}
	qrHeading := navigationTestNode(t, layout, w, "quick-requests-heading")
	if qrHeading.Shape.A11YRole != gui.AccessRoleHeading || qrHeading.Shape.Width != 0 || qrHeading.Shape.Height != 0 {
		t.Fatalf("Quick Requests sidebar heading should be screen-reader-only heading: %+v", qrHeading.Shape)
	}
	if navigationTestNode(t, layout, w, "sidebar-mode-qrs").Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("QRs mode should be selected")
	}

	navigationTestClick(t, w, "sidebar-mode-tickets")
	if state.sidebarModeValue() != sidebarModeTickets {
		t.Fatalf("sidebar mode = %q, want tickets", state.sidebarModeValue())
	}
	layout = w.TestRender(nil)
	if len(w.ResolveID("ticket-sidebar-tickets")) == 0 || len(w.ResolveID("quick-requests-rail")) != 0 {
		t.Fatalf("Tickets mode should show only the Tickets pane: %v", w.EffectiveIDs())
	}
	if navigationTestNode(t, layout, w, "sidebar-mode-tickets").Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Tickets mode should be selected after switching back")
	}

	// Ticket work and Quick Request navigation set the matching sidebar mode.
	state.sidebarMode = sidebarModeQrs
	state.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket",
		ActiveTab: "ticket", SessionID: "ses_alpha", generation: 1,
	}
	state.workTicket.loaded = true
	state.selectedWorkspace = "alpha-id"
	state.showWorkPage = true
	state.startWork(w, state.workspaces[0], "ticket.md", workSessionOptions{})
	if state.sidebarModeValue() != sidebarModeTickets {
		t.Fatalf("ticket work should switch the sidebar to Tickets mode, got %q", state.sidebarModeValue())
	}
	state.sidebarMode = sidebarModeTickets
	record := quickRequestRecord{
		TaskID: "qr2", WorkspaceID: "qr-workspace", Name: "Send weekly report",
		SessionID: "ses_qr", Directory: "/tmp/qr",
	}
	state.quickRequests.all = append(state.quickRequests.all, record)
	state.openQuickRequestPage(w, record)
	if state.sidebarModeValue() != sidebarModeQrs {
		t.Fatalf("Quick Request page should switch the sidebar to QRs mode, got %q", state.sidebarModeValue())
	}
}

func TestSidebarQuickRequestsEligibilityBadgeGroupingAndAllButton(t *testing.T) {
	now := time.Now().UnixMilli()
	const hour = int64(60 * 60 * 1000)
	const day = 24 * hour
	dismissed := quickRequestRecord{TaskID: "dismissed", Name: "Dismissed", CreatedAt: now - hour}
	dismissed.DismissedAt.Valid = true
	dismissed.DismissedAt.Int64 = now - hour/2
	records := []quickRequestRecord{
		{TaskID: "recent-a", Name: "Recent A", CreatedAt: now - hour},
		{TaskID: "recent-c", Name: "Recent C", CreatedAt: now - hour},
		{TaskID: "recent-b", Name: "Recent B", CreatedAt: now - 2*hour, StoredPinned: true},
		{TaskID: "mid", Name: "Mid", CreatedAt: now - 30*hour},
		{TaskID: "week", Name: "Week", CreatedAt: now - 3*day},
		{TaskID: "pinned-old", Name: "Pinned Old", CreatedAt: now - 8*day, StoredPinned: true},
		{TaskID: "pinned-old-dismissed", Name: "Pinned Old Dismissed", CreatedAt: now - 10*day, StoredPinned: true, DismissedAt: dismissed.DismissedAt},
		{TaskID: "too-old", Name: "Too Old", CreatedAt: now - 9*day},
		dismissed,
		{TaskID: "promoted", Name: "Promoted", CreatedAt: now - hour, Promoted: true},
	}
	state := navigationTestState(t)
	state.quickRequests = quickRequestState{loaded: true, all: records}
	state.sidebarMode = sidebarModeQrs
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)

	badge := navigationTestNode(t, layout, w, "sidebar-qr-badge")
	if !portsTestHasText(badge, "3") {
		t.Fatalf("QR badge should count the three visible QRs from the last 24 hours: %+v", badge)
	}

	// Same CreatedAt ties break by TaskID descending, so recent-c precedes recent-a.
	// Dismissed records stay hidden even if a stale pinned flag is present.
	wantOrder := []string{
		"recent-c", "recent-a", "recent-b", "mid", "week", "pinned-old",
	}
	lastY := float32(-1)
	for _, taskID := range wantOrder {
		node := navigationTestNode(t, layout, w, stableWidgetID("quick-request-recent", taskID))
		if node.Shape.Y <= lastY {
			t.Fatalf("Quick Request sidebar row %q y=%.1f should follow previous row %.1f", taskID, node.Shape.Y, lastY)
		}
		lastY = node.Shape.Y
	}
	for _, taskID := range []string{"too-old", "dismissed", "pinned-old-dismissed", "promoted"} {
		if ids := w.ResolveID(stableWidgetID("quick-request-recent", taskID)); len(ids) != 0 {
			t.Fatalf("ineligible Quick Request %q should be hidden from the sidebar", taskID)
		}
	}

	for groupIndex, label := range []string{"Last 48 hours", "Last 7 days", "Older"} {
		heading := navigationTestNode(t, layout, w, "quick-request-group-"+string(rune('0'+groupIndex)))
		if layoutByExactText(heading, label) == nil {
			t.Fatalf("sidebar Quick Requests group %d should show heading %q", groupIndex, label)
		}
	}

	// The All Quick Requests default-style button sits directly below the
	// Create trigger in the sidebar top pane and opens the full page.
	allButton := navigationTestNode(t, layout, w, "sidebar-all-quick-requests")
	top := navigationTestNode(t, layout, w, "ticket-sidebar-top")
	create := navigationTestNode(t, layout, w, "global-create-menu-toggle")
	rail := navigationTestNode(t, layout, w, "quick-requests-rail")
	if allButton.Shape.Y < create.Shape.Y+create.Shape.Height-0.5 {
		t.Fatalf("All Quick Requests button y=%.1f should sit below the Create trigger bottom=%.1f",
			allButton.Shape.Y, create.Shape.Y+create.Shape.Height)
	}
	if allButton.Shape.Y+allButton.Shape.Height > top.Shape.Y+top.Shape.Height+0.5 {
		t.Fatalf("All Quick Requests button should sit inside the top pane: button bottom=%.1f pane bottom=%.1f",
			allButton.Shape.Y+allButton.Shape.Height, top.Shape.Y+top.Shape.Height)
	}
	if allButton.Shape.Y+allButton.Shape.Height > rail.Shape.Y+0.5 {
		t.Fatalf("All Quick Requests button bottom=%.1f should sit above the QR list pane top=%.1f",
			allButton.Shape.Y+allButton.Shape.Height, rail.Shape.Y)
	}
	if !allButton.Shape.Color.Eq(torOSControlWhite) {
		t.Fatalf("All Quick Requests button should use the default button face, got %+v", allButton.Shape.Color)
	}
	navigationTestClick(t, w, "sidebar-all-quick-requests")
	if state.currentDestination() != destinationQuickRequests || !state.showQuickRequests || state.activeQuickRequestID != "" {
		t.Fatalf("All Quick Requests did not open the full page: destination=%q active=%q",
			state.currentDestination(), state.activeQuickRequestID)
	}
	if state.sidebarModeValue() != sidebarModeQrs {
		t.Fatalf("All Quick Requests should keep QRs mode, got %q", state.sidebarModeValue())
	}
	if len(w.ResolveID("quick-request-search")) == 0 || len(w.ResolveID("new-quick-request")) == 0 {
		t.Fatalf("full Quick Requests page missing controls: %v", w.EffectiveIDs())
	}
	layout = w.TestRender(nil)
	if navigationTestNode(t, layout, w, "sidebar-all-quick-requests").Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("All Quick Requests button should be selected on the full Quick Requests page")
	}

	// Opening a row keeps QRs mode and highlights the active row.
	navigationTestClick(t, w, stableWidgetID("quick-request-recent", "recent-a"))
	if state.activeQuickRequestID != "recent-a" || !state.showQuickRequests {
		t.Fatalf("Quick Request row did not open its terminal page: active=%q show=%v",
			state.activeQuickRequestID, state.showQuickRequests)
	}
	if state.sidebarModeValue() != sidebarModeQrs {
		t.Fatalf("active Quick Request terminal should keep QRs mode, got %q", state.sidebarModeValue())
	}
	layout = w.TestRender(nil)
	activeRow := navigationTestNode(t, layout, w, stableWidgetID("quick-request-recent", "recent-a"))
	if activeRow.Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("active Quick Request sidebar row should be marked selected")
	}
	if navigationTestNode(t, layout, w, "sidebar-all-quick-requests").Shape.A11YState&gui.AccessStateSelected != 0 {
		t.Fatal("All Quick Requests button should not be selected while a Quick Request is active")
	}
	sidebar := navigationTestNode(t, layout, w, "ticket-sidebar")
	if sidebar.Shape.Width != secondSidebarWidth {
		t.Fatalf("active Quick Request sidebar width = %.1f, want %.1f", sidebar.Shape.Width, secondSidebarWidth)
	}
	navigationTestClick(t, w, gui.ScopeID("page-heading", "crumb", "ancestor-0"))
	if state.activeQuickRequestID != "" || !state.showQuickRequests || len(w.ResolveID("quick-request-search")) == 0 {
		t.Fatalf("Quick Request breadcrumb did not return to the full page: active=%q show=%v",
			state.activeQuickRequestID, state.showQuickRequests)
	}
	if state.sidebarModeValue() != sidebarModeQrs {
		t.Fatalf("Quick Request breadcrumb should keep QRs mode, got %q", state.sidebarModeValue())
	}

	// Badge is omitted at zero and recomputed from loaded records.
	state.quickRequests.all = []quickRequestRecord{{TaskID: "only-old", Name: "Only Old", CreatedAt: now - 9*day}}
	w.TestRender(nil)
	if len(w.ResolveID("sidebar-qr-badge")) != 0 {
		t.Fatal("QR badge should be omitted when no visible QR was created in the last 24 hours")
	}
}

func TestSidebarNeverRendersAllTicketsButton(t *testing.T) {
	state := navigationTestState(t)
	state.quickRequests.loaded = true
	w := navigationTestWindow(t, state)
	check := func(label string) {
		t.Helper()
		if ids := w.ResolveID("sidebar-all-tickets"); len(ids) != 0 {
			t.Fatalf("%s: removed All Tickets button still rendered: %v", label, ids)
		}
	}
	check("Tickets mode")
	navigationTestClick(t, w, "sidebar-mode-qrs")
	if len(w.ResolveID("sidebar-all-quick-requests")) == 0 {
		t.Fatal("QRs mode should still show All Quick Requests")
	}
	check("QRs mode")
	navigationTestClick(t, w, "sidebar-mode-tickets")
	check("back in Tickets mode")
}

func TestSidebarQrsAllQuickRequestsSitsBelowCreate(t *testing.T) {
	state := navigationTestState(t)
	state.quickRequests.loaded = true
	state.selectedWorkspace = "alpha-id"
	state.showWorkPage = true
	state.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket",
		ActiveTab: "ticket", SessionID: "ses_alpha", generation: 1,
	}
	state.workTicket.loaded = true
	state.sidebarMode = sidebarModeQrs
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	create := navigationTestNode(t, layout, w, "global-create-menu-toggle")
	allButton := navigationTestNode(t, layout, w, "sidebar-all-quick-requests")
	top := navigationTestNode(t, layout, w, "ticket-sidebar-top")
	if allButton.Shape.Y < create.Shape.Y+create.Shape.Height-0.5 {
		t.Fatalf("All Quick Requests button y=%.1f should sit below Create trigger bottom=%.1f",
			allButton.Shape.Y, create.Shape.Y+create.Shape.Height)
	}
	if allButton.Shape.Y+allButton.Shape.Height > top.Shape.Y+top.Shape.Height+0.5 {
		t.Fatalf("All Quick Requests button bottom=%.1f overflows the top pane bottom=%.1f",
			allButton.Shape.Y+allButton.Shape.Height, top.Shape.Y+top.Shape.Height)
	}
	if len(w.ResolveID("ticket-sidebar-controls")) != 0 || len(w.ResolveID("ticket-sidebar-title")) != 0 {
		t.Fatal("ticket work page should not show the removed Active Sessions strip")
	}
	if len(w.ResolveID("sidebar-all-tickets")) != 0 {
		t.Fatal("All Tickets button should not render on a QRs work page")
	}
}

func TestCreateMenuOpensBelowFullWidthTrigger(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	trigger := navigationTestNode(t, layout, w, "global-create-menu-toggle")
	top := navigationTestNode(t, layout, w, "ticket-sidebar-top")
	want := top.Shape.Width - 2*torOSDividerWidth - 2*secondSidebarPadding
	if trigger.Shape.Width < want-1 || trigger.Shape.Width > want+1 {
		t.Fatalf("Create trigger width = %.1f, want sidebar inner width %.1f", trigger.Shape.Width, want)
	}
	if layoutByExactText(trigger, "Create…") == nil {
		t.Fatal("Create trigger should be labeled Create…")
	}
	if chevron := navigationTestLayoutIconResource(trigger); !strings.Contains(chevron, "M4 6l4 4 4-4") {
		t.Fatalf("Create trigger should show a downward chevron, got %q", chevron)
	}

	navigationTestClick(t, w, "global-create-menu-toggle")
	openLayout := w.TestRender(nil)
	for _, entry := range []string{"Create Quick Request", "Create Ticket", "Create Multiple Tickets", "Create Workspace"} {
		if !portsTestHasText(openLayout, entry) {
			t.Fatalf("Create menu missing entry %q", entry)
		}
	}
	popupIDs := w.ResolveID("popup")
	if len(popupIDs) == 0 {
		t.Fatal("Create menu popup missing")
	}
	popup, ok := openLayout.FindByID(popupIDs[0])
	if !ok || popup.Shape == nil {
		t.Fatal("Create menu popup layout missing")
	}
	if popup.Shape.Y < trigger.Shape.Y+trigger.Shape.Height-0.5 {
		t.Fatalf("Create popup should open below the trigger: popup y=%.1f trigger bottom=%.1f",
			popup.Shape.Y, trigger.Shape.Y+trigger.Shape.Height)
	}
	if popup.Shape.Width != createMenuWidth {
		t.Fatalf("Create popover width = %.1f, want %.1f", popup.Shape.Width, createMenuWidth)
	}
	item, ok := openLayout.FindByID(w.ResolveID("create-ticket")[0])
	if !ok || item.Shape == nil {
		t.Fatal("Create menu item layout missing")
	}
	if want := createMenuWidth - 2*createMenuPadding; item.Shape.Width != want {
		t.Fatalf("Create menu item width = %.1f, want %.1f", item.Shape.Width, want)
	}
	if item.Shape.X < popup.Shape.X+createMenuPadding-0.01 ||
		item.Shape.X+item.Shape.Width > popup.Shape.X+popup.Shape.Width-createMenuPadding+0.01 {
		t.Fatalf("Create menu item x=%.1f width=%.1f does not span popover inner width (popup x=%.1f width=%.1f)",
			item.Shape.X, item.Shape.Width, popup.Shape.X, popup.Shape.Width)
	}
	navigationTestClick(t, w, "global-create-menu-toggle")
}

func TestWorkspacesDestinationAndBreadcrumbNavigation(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	if len(w.ResolveID("ticket-tabs")) != 0 {
		t.Fatal("ticket sidebar tab bar should be removed")
	}

	navigationTestClick(t, w, "nav-workspaces")
	if !state.showWorkspaces || state.currentDestination() != destinationWorkspaces {
		t.Fatalf("Workspaces destination not selected: %+v", state)
	}
	if len(w.ResolveID("workspace-alpha-id")) == 0 || len(w.ResolveID("new-workspace")) == 0 {
		t.Fatalf("Workspaces page missing controls: %v", w.EffectiveIDs())
	}
	heading := findChangeReviewTestLayout(w.TestRender(nil), "page-heading")
	if heading == nil || !portsTestHasText(heading, "Workspaces") {
		t.Fatal("Workspaces page heading missing")
	}

	navigationTestClick(t, w, "workspace-alpha-id")
	navigationTestWaitWorkspace(t, w, state, "alpha-id")
	if state.showWorkspaces {
		t.Fatal("selecting a Workspace should open its Tickets view")
	}
	heading = findChangeReviewTestLayout(w.TestRender(nil), "page-heading")
	for _, text := range []string{"Workspaces", "Alpha", "Tickets"} {
		if heading == nil || !portsTestHasText(heading, text) {
			t.Fatalf("ticket view heading missing %q", text)
		}
	}

	navigationTestClick(t, w, stableWidgetID("ticket-select", "ticket.md"))
	if len(state.selected) != 1 || state.selected[0] != "ticket.md" {
		t.Fatalf("ticket selection missing: %v", state.selected)
	}
	navigationTestClick(t, w, gui.ScopeID("page-heading", "crumb", "ancestor-0"))
	if !state.showWorkspaces {
		t.Fatal("clicking Workspaces breadcrumb did not navigate to the Workspaces view")
	}
	_ = layout
}

func TestPullRequestsTabLivesUnderWorkspacesAndRetainsState(t *testing.T) {
	state := navigationTestState(t)
	state.quickRequests.loaded = true
	state.showWorkspaces = true
	state.pullRequests = pullRequestsState{
		initialized: true,
		scope:       "recent",
		filters:     defaultPullRequestFilters(),
		authors:     map[string]bool{},
		candidates: []pullRequestCandidate{{
			WorkspaceID: "alpha-id", WorkspaceName: "Alpha", RepositoryID: "r1",
			RepositoryNameWithOwner: "acme/repo", HasEligibleTickets: true,
		}},
		selectedKey: "alpha-id\x00r1",
		rows: []pullRequestRow{{
			Number: 12, Title: "Fix cursor flicker", State: "OPEN",
			BaseRefOid: "base", HeadRefOid: "head",
		}},
	}
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	if navigationTestNode(t, layout, w, "workspaces-tab-workspaces").Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Workspaces tab should be selected by default")
	}

	navigationTestClick(t, w, "workspaces-tab-pull-requests")
	if !state.showWorkspaces || !state.showPullRequests {
		t.Fatalf("PR tab should set Workspaces + Pull requests state: workspaces=%v pullRequests=%v",
			state.showWorkspaces, state.showPullRequests)
	}
	layout = w.TestRender(nil)
	if navigationTestNode(t, layout, w, "workspaces-tab-pull-requests").Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Pull requests tab should be selected")
	}
	if len(w.ResolveID("pr-browser")) == 0 || len(w.ResolveID(stableWidgetID("pr-row", "12"))) == 0 {
		t.Fatalf("PR browser content missing: %v", w.EffectiveIDs())
	}
	heading := navigationTestNode(t, layout, w, "page-heading")
	if !portsTestHasText(heading, "Workspaces") || !portsTestHasText(heading, "Pull requests") {
		t.Fatalf("PR browser heading should be Workspaces / Pull requests: %v", w.EffectiveIDs())
	}
	if len(w.ResolveID(gui.ScopeID("page-heading", "crumb", "ancestor-0"))) == 0 {
		t.Fatal("PR browser should have a clickable Workspaces ancestor crumb")
	}

	// Opening a review keeps review state across tab switches.
	state.pullRequests.review = pullRequestReviewState{
		open: true, pr: state.pullRequests.rows[0],
		workspaceID: "alpha-id", repositoryID: "r1", generation: 1,
	}
	w.TestRender(nil)
	layout = w.TestRender(nil)
	heading = navigationTestNode(t, layout, w, "page-heading")
	for _, crumb := range []string{"ancestor-0", "ancestor-1", "title"} {
		if len(w.ResolveID(gui.ScopeID("page-heading", "crumb", crumb))) == 0 {
			t.Fatalf("PR review heading missing crumb %q: %v", crumb, w.EffectiveIDs())
		}
	}
	if !portsTestHasText(heading, "Pull request review") {
		t.Fatal("PR review heading missing title")
	}
	for _, id := range []string{"pr-review-back", "pr-review-title"} {
		if len(w.ResolveID(id)) == 0 {
			t.Fatalf("PR review missing %q: %v", id, w.EffectiveIDs())
		}
	}
	navigationTestClick(t, w, "workspaces-tab-workspaces")
	if state.showPullRequests || !state.pullRequests.review.open {
		t.Fatalf("switching to Workspaces tab should hide but preserve PR review state: showPR=%v reviewOpen=%v",
			state.showPullRequests, state.pullRequests.review.open)
	}
	navigationTestClick(t, w, "workspaces-tab-pull-requests")
	if !state.showPullRequests || !state.pullRequests.review.open {
		t.Fatalf("switching back to PR tab should retain PR review state: showPR=%v reviewOpen=%v",
			state.showPullRequests, state.pullRequests.review.open)
	}

	// Back returns to the PR list inside the Workspaces tab.
	navigationTestClick(t, w, "pr-review-back")
	if state.pullRequests.review.open || !state.showWorkspaces || !state.showPullRequests {
		t.Fatalf("Back from PR review did not return to PR list in Workspaces tab: open=%v workspaces=%v pullRequests=%v",
			state.pullRequests.review.open, state.showWorkspaces, state.showPullRequests)
	}
	layout = w.TestRender(nil)
	if len(w.ResolveID("pr-browser")) == 0 {
		t.Fatalf("PR browser missing after Back: %v", w.EffectiveIDs())
	}
	if navigationTestNode(t, layout, w, "workspaces-tab-pull-requests").Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("PR tab should remain selected after Back")
	}

	// Clicking the Workspaces breadcrumb ancestor returns to the Workspaces tab.
	navigationTestClick(t, w, gui.ScopeID("page-heading", "crumb", "ancestor-0"))
	if !state.showWorkspaces || state.showPullRequests {
		t.Fatalf("PR breadcrumb Workspaces did not switch tabs: workspaces=%v pullRequests=%v",
			state.showWorkspaces, state.showPullRequests)
	}
	layout = w.TestRender(nil)
	if navigationTestNode(t, layout, w, "workspaces-tab-workspaces").Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Workspaces tab should be selected after breadcrumb navigation")
	}
}

func TestNavigatorGeometrySubtractsPersistentSidebarNotRail(t *testing.T) {
	state := navigationTestState(t)
	state.quickRequests.loaded = true
	w := navigationTestWindow(t, state)
	if got, want := navigatorContentWidth(w), float32(1100)-secondSidebarColumnWidth; got != want {
		t.Fatalf("navigator content width = %.1f, want %.1f", got, want)
	}
	if got, want := navigatorPageContentWidth(w), float32(1100)-secondSidebarColumnWidth-workspaceContentPadding; got != want {
		t.Fatalf("navigator page content width = %.1f, want %.1f", got, want)
	}
	state.navigationExpanded = true
	w.TestRender(nil)
	if got, want := navigatorContentWidth(w), float32(1100)-secondSidebarColumnWidth; got != want {
		t.Fatalf("navigationExpanded preference changed navigator content width to %.1f, want %.1f", got, want)
	}
	if got, want := navigatorPageContentWidth(w), float32(1100)-secondSidebarColumnWidth-workspaceContentPadding; got != want {
		t.Fatalf("navigationExpanded preference changed navigator page content width to %.1f, want %.1f", got, want)
	}
	if state.currentDestination() != destinationTickets {
		t.Fatalf("default destination = %q", state.currentDestination())
	}
}

func TestSidebarControlsHaveNoTooltipsWhileWorkspacesToolbarShowsThem(t *testing.T) {
	state := navigationTestState(t)
	state.quickRequests.loaded = true
	w := navigationTestWindow(t, state)

	for _, id := range []string{"nav-workspaces", "nav-ports", "nav-repositories", "nav-settings"} {
		navigationTestHoverHasNoTooltip(t, w, id, "Workspaces", "Ports", "Repositories", "Settings")
		if ids := w.ResolveID(id + "-tooltip"); len(ids) != 0 {
			t.Fatalf("sidebar destination %q should not register a tooltip", id)
		}
	}
	navigationTestHoverHasNoTooltip(t, w, "global-create-menu-toggle", "Create new work")
	if ids := w.ResolveID("global-create-menu-tooltip"); len(ids) != 0 {
		t.Fatal("Create trigger should not register a tooltip")
	}
	navigationTestClick(t, w, "nav-workspaces")
	navigationTestHoverShowsTooltip(t, w, "new-workspace", "Create a new Workspace")
	navigationTestHoverShowsTooltip(t, w, "refresh-workspaces", "Refresh Workspace counts and recent tickets")
}

func TestNavigationExpandedPreferencePersists(t *testing.T) {
	dbPath := featureDB(t)
	width, mode, expanded, err := loadPresentationPreferences(dbPath)
	if err != nil || expanded || width != defaultNavigatorWidth || mode != changeReviewModeUnified {
		t.Fatalf("defaults: width=%d mode=%q expanded=%v err=%v", width, mode, expanded, err)
	}
	if err := saveNavigationExpandedPreference(dbPath, true); err != nil {
		t.Fatal(err)
	}
	width, mode, expanded, err = loadPresentationPreferences(dbPath)
	if err != nil || !expanded || width != defaultNavigatorWidth || mode != changeReviewModeUnified {
		t.Fatalf("saved navigation: width=%d mode=%q expanded=%v err=%v", width, mode, expanded, err)
	}
	if _, _, _, err := parsePresentationPreferences(`{"navigation":{"expanded":"yes"}}`); err == nil {
		t.Fatal("expected invalid navigation.expanded to be rejected")
	}
}

func compactY(t *testing.T, layout *gui.Layout, w *gui.Window, id string) float32 {
	t.Helper()
	return navigationTestNode(t, layout, w, id).Shape.Y
}
