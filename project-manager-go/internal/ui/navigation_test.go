package ui

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	if current := gui.State[appState](w); current != nil && !current.navigationExpanded {
		navigationTestClick(t, w, "navigation-toggle")
	}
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

func TestNavigationRailDefaultsToShortLabelsAndRemembersExpansion(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)

	railID := w.ResolveID("app-navigation-rail")
	if len(railID) == 0 {
		t.Fatalf("navigation rail missing: %v", w.EffectiveIDs())
	}
	layout := w.TestRender(nil)
	rail, ok := layout.FindByID(railID[0])
	if !ok || rail.Shape == nil {
		t.Fatal("navigation rail layout missing")
	}
	if rail.Shape.Width != navigationRailCollapsedWidth {
		t.Fatalf("collapsed rail width = %v, want %v", rail.Shape.Width, navigationRailCollapsedWidth)
	}
	if state.navigationExpanded {
		t.Fatal("navigation rail should default to collapsed short labels")
	}
	createIDs := w.ResolveID("global-create-menu-toggle")
	if len(createIDs) == 0 {
		t.Fatalf("collapsed create menu button missing: %v", w.EffectiveIDs())
	}
	create, ok := layout.FindByID(createIDs[0])
	if !ok || create.Shape == nil {
		t.Fatal("collapsed create menu layout missing")
	}
	if create.Shape.X+create.Shape.Width > rail.Shape.X+rail.Shape.Width+0.5 {
		t.Fatalf("collapsed create menu overflows the navigation rail: button right=%.1f rail right=%.1f",
			create.Shape.X+create.Shape.Width, rail.Shape.X+rail.Shape.Width)
	}
	wantShort := map[string]string{
		destinationTickets:       "Tix",
		destinationQuickRequests: "QRs",
		destinationWorkspaces:    "Wksp",
		destinationPullRequests:  "PRs",
		destinationPorts:         "Ports",
		destinationRepositories:  "Repo",
	}
	for _, destination := range appNavigationDestinations {
		if destination.GroupAction {
			// The collapsed Settings group shows only a divider; its heading
			// and gear action stay hidden until the rail expands.
			if len(w.ResolveID("nav-"+destination.ID)) != 0 {
				t.Fatalf("collapsed Settings gear must be hidden: %v", w.EffectiveIDs())
			}
			if portsTestHasText(layout, destination.Label) || portsTestHasText(layout, destination.Short) {
				t.Fatalf("collapsed Settings heading and gear must be hidden")
			}
			continue
		}
		ids := w.ResolveID("nav-" + destination.ID)
		if len(ids) == 0 {
			t.Fatalf("%s nav item missing: %v", destination.Label, w.EffectiveIDs())
		}
		item, ok := layout.FindByID(ids[0])
		if !ok || item == nil || item.Shape == nil {
			t.Fatalf("%s nav item layout missing", destination.Label)
		}
		if !portsTestHasText(item, wantShort[destination.ID]) {
			t.Fatalf("collapsed %s item missing short label %q", destination.Label, wantShort[destination.ID])
		}
		if destination.Short != destination.Label && portsTestHasText(item, destination.Label) {
			t.Fatalf("collapsed %s item should use short label, not full name", destination.Label)
		}
		if len(item.Children) != 1 || item.Children[0].Shape == nil || item.Children[0].Shape.TC == nil {
			t.Fatalf("collapsed %s item should contain only its short text label", destination.Label)
		}
		if item.Shape.X+item.Shape.Width > rail.Shape.X+rail.Shape.Width+0.5 {
			t.Fatalf("collapsed %s item overflows the rail: right=%.1f rail right=%.1f",
				destination.Label, item.Shape.X+item.Shape.Width, rail.Shape.X+rail.Shape.Width)
		}
	}
	if portsTestHasText(layout, "Set") {
		t.Fatal("collapsed rail should not have a separate Settings destination row")
	}
	if len(w.ResolveID("navigation-group-settings-divider")) == 0 {
		t.Fatalf("collapsed Settings group divider missing: %v", w.EffectiveIDs())
	}
	navigationTestClick(t, w, "global-create-menu-toggle")
	openLayout := w.TestRender(nil)
	if !portsTestHasText(openLayout, "Create Quick Request") || !portsTestHasText(openLayout, "Create Workspace") {
		t.Fatal("collapsed create menu did not open")
	}
	navigationTestClick(t, w, "global-create-menu-toggle")
	workspaceNavID := w.ResolveID("nav-workspaces")
	if len(workspaceNavID) == 0 {
		t.Fatalf("Workspaces nav item missing: %v", w.EffectiveIDs())
	}
	if len(w.ResolveID("navigation-toggle")) == 0 {
		t.Fatal("navigation expand toggle missing")
	}
	collapsedFixedIconX := map[string]float32{}
	for _, id := range []string{"navigation-toggle", "global-create-menu-toggle"} {
		collapsedFixedIconX[id] = navigationIconX(t, w, layout, id)
	}

	navigationTestClick(t, w, "navigation-toggle")
	if !state.navigationExpanded {
		t.Fatal("toggle did not expand navigation")
	}
	layout = w.TestRender(nil)
	rail, ok = layout.FindByID(railID[0])
	if !ok || rail.Shape == nil {
		t.Fatal("expanded navigation rail layout missing")
	}
	if rail.Shape.Width != navigationRailExpandedWidth {
		t.Fatalf("expanded rail width = %v, want %v", rail.Shape.Width, navigationRailExpandedWidth)
	}
	item, ok := layout.FindByID(workspaceNavID[0])
	if !ok || item == nil || !portsTestHasText(item, "Workspaces") || portsTestHasText(item, "Wksp") {
		t.Fatal("expanded navigation item should show its full label plus icon")
	}
	for id, want := range collapsedFixedIconX {
		if got := navigationIconX(t, w, layout, id); got != want {
			t.Fatalf("expanding the rail moved %s icon x from %.1f to %.1f", id, want, got)
		}
	}
	iconX := navigationIconX(t, w, layout, "navigation-toggle")
	for _, destination := range appNavigationDestinations {
		if destination.GroupAction {
			continue
		}
		if got := navigationIconX(t, w, layout, "nav-"+destination.ID); got != iconX {
			t.Fatalf("expanded %s icon x = %.1f, want shared rail icon column %.1f", destination.Label, got, iconX)
		}
	}
	navigationTestClick(t, w, "global-create-menu-toggle")
	if !portsTestHasText(w.TestRender(nil), "Create Workspace") {
		t.Fatal("expanded create menu did not open")
	}
}

func navigationIconX(t *testing.T, w *gui.Window, layout *gui.Layout, leaf string) float32 {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) == 0 {
		t.Fatalf("missing widget %q; ids: %v", leaf, w.EffectiveIDs())
	}
	node, ok := layout.FindByID(ids[0])
	if !ok || node == nil || node.Shape == nil {
		t.Fatalf("layout missing for %q", leaf)
	}
	if x, ok := navigationIconXOptional(node); ok {
		return x
	}
	t.Fatalf("icon missing for %q", leaf)
	return 0
}

func navigationIconXOptional(node *gui.Layout) (float32, bool) {
	var findIconX func(*gui.Layout) (float32, bool)
	findIconX = func(current *gui.Layout) (float32, bool) {
		if current == nil {
			return 0, false
		}
		if current.Shape != nil && strings.Contains(current.Shape.Resource, "<svg") {
			return current.Shape.X, true
		}
		for index := range current.Children {
			if x, ok := findIconX(&current.Children[index]); ok {
				return x, true
			}
		}
		return 0, false
	}
	return findIconX(node)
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

func TestNavigationRailHasNoTooltipsWhileWorkspacesToolbarShowsThem(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)

	for _, destination := range appNavigationDestinations {
		if destination.GroupAction {
			// The collapsed Settings group hides its heading and gear.
			continue
		}
		navigationTestHoverHasNoTooltip(t, w, "nav-"+destination.ID, destination.Label)
		if ids := w.ResolveID("nav-" + destination.ID + "-tooltip"); len(ids) != 0 {
			t.Fatalf("navigation destination %q should not register a tooltip", destination.ID)
		}
	}
	navigationTestHoverHasNoTooltip(t, w, "global-create-menu-toggle", "Create new work")
	if ids := w.ResolveID("global-create-menu-tooltip"); len(ids) != 0 {
		t.Fatal("Create trigger should not register a tooltip")
	}

	navigationTestClick(t, w, "navigation-toggle")
	navigationTestHoverHasNoTooltip(t, w, "nav-settings", "Settings")
	if ids := w.ResolveID("nav-settings-tooltip"); len(ids) != 0 {
		t.Fatal("Settings gear should not register a tooltip")
	}
	navigationTestClick(t, w, "nav-workspaces")
	navigationTestHoverShowsTooltip(t, w, "new-workspace", "Create a new Workspace")
	navigationTestHoverShowsTooltip(t, w, "refresh-workspaces", "Refresh Workspace counts and recent tickets")
}

func TestNavigationToggleHasNoTooltip(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)

	for _, expanded := range []bool{false, true} {
		if state.navigationExpanded != expanded {
			navigationTestClick(t, w, "navigation-toggle")
		}
		navigationTestHoverHasNoTooltip(t, w, "navigation-toggle", "Expand navigation menu", "Collapse navigation menu")
	}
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

func TestWorkspacesDestinationAndBreadcrumbNavigation(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)

	if len(w.ResolveID("ticket-tabs")) != 0 {
		t.Fatal("ticket sidebar tab bar should be removed")
	}
	layout := w.TestRender(nil)
	headingIDs := w.ResolveID("ticket-sidebar-heading")
	if len(headingIDs) == 0 {
		t.Fatalf("Tickets sidebar heading missing: %v", w.EffectiveIDs())
	}
	sidebarHeading, ok := layout.FindByID(headingIDs[0])
	if !ok || sidebarHeading == nil || sidebarHeading.Shape == nil {
		t.Fatal("ticket sidebar heading layout missing")
	}
	if sidebarHeading.Shape.A11YRole != gui.AccessRoleHeading {
		t.Fatalf("ticket sidebar heading role = %v, want heading", sidebarHeading.Shape.A11YRole)
	}
	if sidebarHeading.Shape.Width != 0 || sidebarHeading.Shape.Height != 0 || sidebarHeading.Shape.TC != nil {
		t.Fatalf("ticket sidebar heading should be screen-reader only: width=%g height=%g text=%+v",
			sidebarHeading.Shape.Width, sidebarHeading.Shape.Height, sidebarHeading.Shape.TC)
	}
	railID := w.ResolveID("quick-requests-rail")
	ticketsID := w.ResolveID("ticket-sidebar-tickets")
	if len(railID) == 0 || len(ticketsID) == 0 {
		t.Fatalf("ticket sidebar should stack Quick Requests above Tickets: rail=%v tickets=%v", railID, ticketsID)
	}
	rail, ok := layout.FindByID(railID[0])
	if !ok || rail.Shape == nil {
		t.Fatal("Quick Requests rail layout missing")
	}
	tickets, ok := layout.FindByID(ticketsID[0])
	if !ok || tickets.Shape == nil {
		t.Fatal("Tickets sidebar section layout missing")
	}
	if gap := tickets.Shape.Y - (rail.Shape.Y + rail.Shape.Height); gap < 4 {
		t.Fatalf("Tickets panel should have a gap after Quick Requests: railBottom=%.1f ticketsY=%.1f gap=%.1f",
			rail.Shape.Y+rail.Shape.Height, tickets.Shape.Y, gap)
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
	navigationTestClick(t, w, "nav-tickets")
	if state.showWorkspaces || state.selectedWorkspace != "alpha-id" || len(state.selected) != 1 || state.selected[0] != "ticket.md" {
		t.Fatalf("returning to Tickets lost workspace or selection: workspace=%q selected=%v", state.selectedWorkspace, state.selected)
	}
}

func TestQuickRequestsDestinationAndSidebarEntries(t *testing.T) {
	state := navigationTestState(t)
	state.quickRequests = quickRequestState{
		loaded: true,
		recent: []quickRequestRecord{{TaskID: "qr1", Name: "Fix build", CreatedAt: time.Now().UnixMilli()}},
		all:    []quickRequestRecord{{TaskID: "qr1", Name: "Fix build", CreatedAt: time.Now().UnixMilli()}},
	}
	w := navigationTestWindow(t, state)

	layout := w.TestRender(nil)
	quickHeadingIDs := w.ResolveID("quick-requests-heading")
	if len(quickHeadingIDs) == 0 {
		t.Fatalf("Quick Requests sidebar heading missing: %v", w.EffectiveIDs())
	}
	quickHeading, ok := layout.FindByID(quickHeadingIDs[0])
	if !ok || quickHeading == nil || quickHeading.Shape == nil {
		t.Fatal("Quick Requests sidebar heading layout missing")
	}
	if quickHeading.Shape.A11YRole != gui.AccessRoleHeading || quickHeading.Shape.Width != 0 || quickHeading.Shape.Height != 0 || quickHeading.Shape.TC != nil {
		t.Fatalf("Quick Requests sidebar heading should be screen-reader only: role=%v width=%g height=%g text=%+v",
			quickHeading.Shape.A11YRole, quickHeading.Shape.Width, quickHeading.Shape.Height, quickHeading.Shape.TC)
	}
	if len(w.ResolveID("quick-requests-history")) != 0 {
		t.Fatal("sidebar should not link to the Quick Requests page")
	}
	if len(w.ResolveID(stableWidgetID("quick-request-recent", "qr1"))) == 0 {
		t.Fatalf("sidebar Quick Request entry missing: %v", w.EffectiveIDs())
	}

	navigationTestClick(t, w, "nav-quickRequests")
	if !state.showQuickRequests || state.currentDestination() != destinationQuickRequests {
		t.Fatalf("Quick requests destination not selected: %+v", state)
	}
	if len(w.ResolveID("new-quick-request")) == 0 || len(w.ResolveID("quick-request-search")) == 0 {
		t.Fatalf("Quick Requests page missing controls: %v", w.EffectiveIDs())
	}

	// Opening a Quick Request from the ticket sidebar shows its terminal page;
	// the Quick Request breadcrumb returns to the full Quick Requests page.
	state.showQuickRequests = false
	w.TestRender(nil)
	navigationTestClick(t, w, stableWidgetID("quick-request-recent", "qr1"))
	if state.activeQuickRequestID != "qr1" || !state.showQuickRequests {
		t.Fatalf("quick request page not active: id=%q show=%v", state.activeQuickRequestID, state.showQuickRequests)
	}
	layout = w.TestRender(nil)
	sidebarIDs := w.ResolveID("ticket-sidebar")
	if len(sidebarIDs) == 0 {
		t.Fatalf("active Quick Request dropped the persistent ticket sidebar: %v", w.EffectiveIDs())
	}
	if sidebar, ok := layout.FindByID(sidebarIDs[0]); !ok || sidebar.Shape == nil || sidebar.Shape.Width != 280 {
		t.Fatalf("active Quick Request sidebar missing or resized: %+v", sidebar)
	}
	navigationTestClick(t, w, gui.ScopeID("page-heading", "crumb", "ancestor-0"))
	if state.activeQuickRequestID != "" || !state.showQuickRequests || len(w.ResolveID("new-quick-request")) == 0 {
		t.Fatalf("Quick Request breadcrumb did not return to the page: id=%q show=%v", state.activeQuickRequestID, state.showQuickRequests)
	}
}

func TestNavigationRailWidthAffectsNavigatorGeometry(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: &appState{}, Width: 1100, Height: 720,
		OnInit: func(w *gui.Window) { w.SetView(ticketView) },
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	collapsed := navigatorContentWidth(w)
	collapsedPage := navigatorPageContentWidth(w)
	state := gui.State[appState](w)
	state.navigationExpanded = true
	w.TestRender(nil)
	expanded := navigatorContentWidth(w)
	expandedPage := navigatorPageContentWidth(w)
	wantDelta := navigationRailExpandedWidth - navigationRailCollapsedWidth
	if collapsed-expanded != wantDelta || collapsedPage-expandedPage != wantDelta {
		t.Fatalf("navigator widths did not account for rail expansion: collapsed=%v/%v expanded=%v/%v",
			collapsed, collapsedPage, expanded, expandedPage)
	}
	if !strings.HasPrefix(state.currentDestination(), destinationTickets) {
		t.Fatalf("default destination = %q", state.currentDestination())
	}
}

func TestCreateMenuUsesSharedWidthAndFillsRailInBothStates(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	wantPopupWidth := createMenuWidth
	wantItemWidth := createMenuWidth - 2*createMenuPadding
	type measured struct {
		popupWidth float32
		itemWidth  float32
		itemX      float32
		popupX     float32
	}
	var measurements []measured

	for _, expanded := range []bool{false, true} {
		if state.navigationExpanded != expanded {
			navigationTestClick(t, w, "navigation-toggle")
		}
		layout := w.TestRender(nil)
		rail, railOK := layout.FindByID(w.ResolveID("app-navigation-rail")[0])
		navItem, navOK := layout.FindByID(w.ResolveID("nav-workspaces")[0])
		trigger, triggerOK := layout.FindByID(w.ResolveID("global-create-menu-toggle")[0])
		if !railOK || !navOK || !triggerOK || rail.Shape == nil || navItem.Shape == nil || trigger.Shape == nil {
			t.Fatalf("expanded=%v navigation layout missing", expanded)
		}
		if trigger.Shape.X < rail.Shape.X || trigger.Shape.X+trigger.Shape.Width > rail.Shape.X+rail.Shape.Width+0.5 {
			t.Fatalf("expanded=%v Create trigger overflows rail: trigger right=%.1f rail right=%.1f",
				expanded, trigger.Shape.X+trigger.Shape.Width, rail.Shape.X+rail.Shape.Width)
		}
		if trigger.Shape.Width != navItem.Shape.Width || trigger.Shape.X != navItem.Shape.X {
			t.Fatalf("expanded=%v Create trigger x=%.1f width=%.1f, want nav item x=%.1f width=%.1f",
				expanded, trigger.Shape.X, trigger.Shape.Width, navItem.Shape.X, navItem.Shape.Width)
		}
		wantTriggerWidth := collapsedCreateTriggerWidth
		if expanded {
			wantTriggerWidth = expandedCreateTriggerWidth
		}
		if trigger.Shape.Width != wantTriggerWidth {
			t.Fatalf("expanded=%v Create trigger width = %.1f, want %.1f",
				expanded, trigger.Shape.Width, wantTriggerWidth)
		}
		if !expanded && trigger.Shape.Height != appIconButtonDefaultSize {
			t.Fatalf("collapsed Create trigger height = %.1f, want compact %.1f",
				trigger.Shape.Height, appIconButtonDefaultSize)
		}
		iconX := navigationIconX(t, w, layout, "navigation-toggle")
		if got := navigationIconX(t, w, layout, "global-create-menu-toggle"); got != iconX {
			t.Fatalf("expanded=%v Create trigger icon x = %.1f, want shared rail icon column %.1f",
				expanded, got, iconX)
		}

		navigationTestClick(t, w, "global-create-menu-toggle")
		openLayout := w.TestRender(nil)
		popupIDs := w.ResolveID("popup")
		if len(popupIDs) == 0 {
			t.Fatal("Create menu popup missing")
		}
		popup, popupOK := openLayout.FindByID(popupIDs[0])
		item, itemOK := openLayout.FindByID(w.ResolveID("create-ticket")[0])
		if !popupOK || !itemOK || popup.Shape == nil || item.Shape == nil {
			t.Fatalf("expanded=%v Create menu layout missing", expanded)
		}
		if popup.Shape.Width != wantPopupWidth {
			t.Fatalf("expanded=%v Create popover width = %.1f, want %.1f", expanded, popup.Shape.Width, wantPopupWidth)
		}
		if item.Shape.Width != wantItemWidth {
			t.Fatalf("expanded=%v Create menu item width = %.1f, want %.1f", expanded, item.Shape.Width, wantItemWidth)
		}
		if item.Shape.X < popup.Shape.X+createMenuPadding-0.01 ||
			item.Shape.X+item.Shape.Width > popup.Shape.X+popup.Shape.Width-createMenuPadding+0.01 {
			t.Fatalf("expanded=%v Create menu item x=%.1f width=%.1f does not span popover inner width (popup x=%.1f width=%.1f)",
				expanded, item.Shape.X, item.Shape.Width, popup.Shape.X, popup.Shape.Width)
		}
		measurements = append(measurements, measured{
			popupWidth: popup.Shape.Width, itemWidth: item.Shape.Width,
			itemX: item.Shape.X - popup.Shape.X, popupX: popup.Shape.X,
		})
		navigationTestClick(t, w, "global-create-menu-toggle")
	}
	if len(measurements) != 2 || measurements[0].popupWidth != measurements[1].popupWidth ||
		measurements[0].itemWidth != measurements[1].itemWidth || measurements[0].itemX != measurements[1].itemX {
		t.Fatalf("collapsed and expanded Create menu geometry differed: %+v", measurements)
	}
}
