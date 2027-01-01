package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	portops "github.com/derekhawker/project-mgr/project-manager-go/internal/ports"
	"github.com/go-gui-org/go-gui/gui"
)

func sidebarReorgAssertGeometry(t *testing.T, w *gui.Window, layout *gui.Layout, label string) *gui.Layout {
	t.Helper()
	sidebar := navigationTestNode(t, layout, w, "ticket-sidebar")
	if sidebar.Shape.Width != secondSidebarWidth {
		t.Fatalf("%s sidebar width = %.1f, want %.1f", label, sidebar.Shape.Width, secondSidebarWidth)
	}
	if sidebar.Shape.X < 0 || sidebar.Shape.X > 1.5 {
		t.Fatalf("%s sidebar x = %.1f, want left edge of the window", label, sidebar.Shape.X)
	}
	sidebarRight := sidebar.Shape.X + sidebar.Shape.Width
	heading := navigationTestNode(t, layout, w, "page-heading")
	if heading.Shape.X < sidebarRight-0.5 {
		t.Fatalf("%s page heading x=%.1f overlaps persistent sidebar right=%.1f",
			label, heading.Shape.X, sidebarRight)
	}
	for _, removed := range []string{"app-navigation-rail", "ticket-sidebar-gutter", "ticket-work-sidebar-toggle"} {
		if ids := w.ResolveID(removed); len(ids) != 0 {
			t.Fatalf("%s rendered removed navigation control %q: %v", label, removed, ids)
		}
	}
	return sidebar
}

func sidebarReorgAssertContentRight(t *testing.T, w *gui.Window, layout *gui.Layout, sidebar *gui.Layout, id string) *gui.Layout {
	t.Helper()
	node := navigationTestNode(t, layout, w, id)
	sidebarRight := sidebar.Shape.X + sidebar.Shape.Width
	if node.Shape.X < sidebarRight-0.5 {
		t.Fatalf("%s x=%.1f overlaps persistent sidebar right=%.1f", id, node.Shape.X, sidebarRight)
	}
	return node
}

func TestPersistentSidebarOnWorkspaceTicketWorkStandaloneAndPullRequestReviewPages(t *testing.T) {
	t.Run("workspace ticket browser", func(t *testing.T) {
		state := navigationTestState(t)
		state.quickRequests.loaded = true
		state.selectedWorkspace = "alpha-id"
		state.workspace = "Alpha"
		w := navigationTestWindow(t, state)
		layout := w.TestRender(nil)

		sidebar := sidebarReorgAssertGeometry(t, w, layout, "workspace ticket browser")
		if len(w.ResolveID("ticket-sidebar-controls")) != 0 {
			t.Fatal("workspace ticket browser should not show the Active Sessions work strip")
		}
		if len(w.ResolveID("workspace-ticket-controls")) == 0 || len(w.ResolveID("ticket-list-pane")) == 0 {
			t.Fatalf("workspace ticket browser body missing: %v", w.EffectiveIDs())
		}
		sidebarReorgAssertContentRight(t, w, layout, sidebar, "workspace-ticket-controls")
		sidebarReorgAssertContentRight(t, w, layout, sidebar, "ticket-list-pane")
		heading := navigationTestNode(t, layout, w, "page-heading")
		for _, text := range []string{"Workspaces", "Alpha", "Tickets"} {
			if !portsTestHasText(heading, text) {
				t.Fatalf("workspace ticket browser heading missing %q", text)
			}
		}
	})

	t.Run("ticket work page", func(t *testing.T) {
		state := ticketSidebarTestState(t)
		ticketSidebarActiveWorkState(state, "alpha-id", "Alpha", "ticket.md", "Alpha ticket")
		state.work.ActiveTab = "ticket"
		state.workTicket.loaded = true
		state.workTicket.content = "---\ntitle: Alpha ticket\nstatus: draft\n---\nBody\n"
		state.workTicket.path = "/tmp/ticket.md"
		w := navigationTestWindow(t, state)
		layout := w.TestRender(nil)

		sidebar := sidebarReorgAssertGeometry(t, w, layout, "ticket work page")
		if len(w.ResolveID("ticket-sidebar-controls")) != 0 || len(w.ResolveID("ticket-sidebar-title")) != 0 {
			t.Fatal("ticket work page should not show the removed Active Sessions strip")
		}
		activeKey := "alpha-id\x00ticket.md"
		activeRow := navigationTestNode(t, layout, w, stableWidgetID("recent-ticket", activeKey))
		if activeRow.Shape.A11YState&gui.AccessStateSelected == 0 {
			t.Fatal("active ticket row should be marked selected on the ticket work page")
		}
		if !activeRow.Shape.Color.Eq(torOSNavPanel) {
			t.Fatalf("active ticket row fill = %+v, want main-nav surface %+v", activeRow.Shape.Color, torOSNavPanel)
		}
		inactiveRow := navigationTestNode(t, layout, w, stableWidgetID("recent-ticket", "alpha-id\x00second.md"))
		if inactiveRow.Shape.A11YState&gui.AccessStateSelected != 0 || inactiveRow.Shape.Color.Eq(torOSNavPanel) {
			t.Fatalf("inactive ticket row should not be highlighted: state=%v fill=%+v",
				inactiveRow.Shape.A11YState, inactiveRow.Shape.Color)
		}
		sidebarReorgAssertContentRight(t, w, layout, sidebar, "ticket-work-toolbar")
		sidebarReorgAssertContentRight(t, w, layout, sidebar, "work-ticket-content")
		toolbar := navigationTestNode(t, layout, w, "ticket-work-toolbar")
		if !toolbar.Shape.Color.Eq(torOSSidebar) {
			t.Fatalf("ticket workbench tab strip fill = %+v, want sidebar grey %+v",
				toolbar.Shape.Color, torOSSidebar)
		}
	})

	t.Run("standalone work session", func(t *testing.T) {
		state := &appState{
			recent:       recentState{loaded: true},
			showWorkPage: true,
			work: workbenchState{
				Active: true, Standalone: true, TicketTitle: "OpenCode session",
				ActiveTab: "terminal", SessionID: "ses_standalone",
			},
		}
		w := navigationTestWindow(t, state)
		layout := w.TestRender(nil)

		sidebar := sidebarReorgAssertGeometry(t, w, layout, "standalone work session")
		if len(w.ResolveID("ticket-sidebar-controls")) != 0 {
			t.Fatal("standalone session should keep the full sidebar without the ticket work strip")
		}
		sidebarReorgAssertContentRight(t, w, layout, sidebar, "page-heading")
	})

	t.Run("pull request review", func(t *testing.T) {
		state := navigationTestState(t)
		state.quickRequests.loaded = true
		state.showWorkspaces = true
		state.showPullRequests = true
		row := pullRequestRow{
			Number: 42, Title: "Fix cursor flicker", State: "OPEN",
			BaseRefOid: "base", HeadRefOid: "head",
		}
		state.pullRequests = pullRequestsState{
			initialized: true, scope: "recent",
			filters: defaultPullRequestFilters(), authors: map[string]bool{},
			candidates: []pullRequestCandidate{{
				WorkspaceID: "alpha-id", WorkspaceName: "Alpha", RepositoryID: "r1",
				RepositoryNameWithOwner: "acme/repo", HasEligibleTickets: true,
			}},
			selectedKey: "alpha-id\x00r1",
			rows:        []pullRequestRow{row},
			review: pullRequestReviewState{
				open: true, pr: row, workspaceID: "alpha-id", repositoryID: "r1", generation: 1,
			},
		}
		w := navigationTestWindow(t, state)
		layout := w.TestRender(nil)

		sidebar := sidebarReorgAssertGeometry(t, w, layout, "pull request review")
		if len(w.ResolveID("workspaces-tabs")) == 0 || len(w.ResolveID("pr-review-page")) == 0 {
			t.Fatalf("pull request review content missing beside sidebar: %v", w.EffectiveIDs())
		}
		for _, id := range []string{"pr-review-back", "pr-review-title"} {
			sidebarReorgAssertContentRight(t, w, layout, sidebar, id)
		}
		sidebarReorgAssertContentRight(t, w, layout, sidebar, "pr-review-page")
		if state.currentNavigationDestination() != destinationWorkspaces {
			t.Fatalf("PR review navigation destination = %q, want Workspaces",
				state.currentNavigationDestination())
		}
	})
}

func TestSidebarQuickRequestsBadgeInDefaultTicketsMode(t *testing.T) {
	now := time.Now().UnixMilli()
	const hour = int64(60 * 60 * 1000)
	dismissed := quickRequestRecord{TaskID: "dismissed", Name: "Dismissed", CreatedAt: now - hour}
	dismissed.DismissedAt.Valid = true
	dismissed.DismissedAt.Int64 = now - hour/2
	pinnedStale := quickRequestRecord{
		TaskID: "pinned-stale", Name: "Pinned Stale",
		CreatedAt: now - 25*hour, StoredPinned: true,
	}
	records := []quickRequestRecord{
		{TaskID: "fresh", Name: "Fresh", CreatedAt: now - hour},
		{TaskID: "pinned-fresh", Name: "Pinned Fresh", CreatedAt: now - 2*hour, StoredPinned: true},
		pinnedStale,
		{TaskID: "promoted", Name: "Promoted", CreatedAt: now - hour, Promoted: true},
		dismissed,
	}
	state := navigationTestState(t)
	state.quickRequests = quickRequestState{loaded: true, all: records}
	// Leave sidebarMode at its zero value: the default Tickets mode.
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)

	if state.sidebarModeValue() != sidebarModeTickets {
		t.Fatalf("default sidebar mode = %q, want tickets", state.sidebarModeValue())
	}
	if navigationTestNode(t, layout, w, "sidebar-mode-tickets").Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Tickets segment should be selected in default mode")
	}
	badge := navigationTestNode(t, layout, w, "sidebar-qr-badge")
	if !portsTestHasText(badge, "2") {
		t.Fatalf("QR badge in default Tickets mode should count fresh and stored-pinned recent QRs (2): %+v", badge)
	}
	if len(w.ResolveID("ticket-sidebar-tickets")) == 0 || len(w.ResolveID("quick-requests-rail")) != 0 {
		t.Fatalf("default Tickets mode should render only the Tickets list: %v", w.EffectiveIDs())
	}

	// The stale stored-pinned record stays eligible in the QRs list even
	// though it no longer contributes to the 24-hour badge count.
	navigationTestClick(t, w, "sidebar-mode-qrs")
	layout = w.TestRender(nil)
	badge = navigationTestNode(t, layout, w, "sidebar-qr-badge")
	if !portsTestHasText(badge, "2") {
		t.Fatalf("QR badge should remain 2 in QRs mode: %+v", badge)
	}
	for _, taskID := range []string{"fresh", "pinned-fresh", "pinned-stale"} {
		if len(w.ResolveID(stableWidgetID("quick-request-recent", taskID))) == 0 {
			t.Fatalf("eligible Quick Request %q missing from QRs list", taskID)
		}
	}
	for _, taskID := range []string{"promoted", "dismissed"} {
		if ids := w.ResolveID(stableWidgetID("quick-request-recent", taskID)); len(ids) != 0 {
			t.Fatalf("ineligible Quick Request %q rendered in QRs list: %v", taskID, ids)
		}
	}

	// Omitting the badge at zero also holds when only stale-pinned, promoted,
	// or dismissed records are loaded.
	state.quickRequests.all = []quickRequestRecord{
		pinnedStale,
		{TaskID: "promoted-only", Name: "Promoted", CreatedAt: now - hour, Promoted: true},
		dismissed,
	}
	w.TestRender(nil)
	if ids := w.ResolveID("sidebar-qr-badge"); len(ids) != 0 {
		t.Fatalf("QR badge should be omitted with no visible recent QRs: %v", ids)
	}
	// Switching back to Tickets keeps the badge omitted as well.
	navigationTestClick(t, w, "sidebar-mode-tickets")
	if ids := w.ResolveID("sidebar-qr-badge"); len(ids) != 0 {
		t.Fatalf("QR badge should stay omitted in Tickets mode at zero count: %v", ids)
	}
}

func TestSidebarQuickRequestsBoundaryHelpers(t *testing.T) {
	const now = int64(1_700_000_000_000)
	const hour = int64(60 * 60 * 1000)
	const day = 24 * hour
	dismissed := quickRequestRecord{TaskID: "dismissed", CreatedAt: now - hour}
	dismissed.DismissedAt.Valid = true
	dismissed.DismissedAt.Int64 = now - hour/2

	for _, tc := range []struct {
		name      string
		createdAt int64
		want      string
	}{
		{"just under 48h", now - (2*day - 1), "Last 48 hours"},
		{"at 48h", now - 2*day, "Last 48 hours"},
		{"just over 48h", now - (2*day + 1), "Last 7 days"},
		{"just under 7d", now - (7*day - 1), "Last 7 days"},
		{"at 7d", now - 7*day, "Last 7 days"},
		{"just over 7d", now - (7*day + 1), "Older"},
	} {
		if got := quickRequestGroupLabel(tc.createdAt, now); got != tc.want {
			t.Fatalf("%s: quickRequestGroupLabel = %q, want %q", tc.name, got, tc.want)
		}
	}

	for _, tc := range []struct {
		name   string
		record quickRequestRecord
		want   bool
	}{
		{"just inside 7d", quickRequestRecord{TaskID: "a", CreatedAt: now - (7*day - 1)}, true},
		{"at 7d", quickRequestRecord{TaskID: "b", CreatedAt: now - 7*day}, true},
		{"just outside 7d", quickRequestRecord{TaskID: "c", CreatedAt: now - (7*day + 1)}, false},
		{"old pinned", quickRequestRecord{TaskID: "d", CreatedAt: now - 9*day, StoredPinned: true}, true},
		{"dismissed pinned", quickRequestRecord{TaskID: "e", CreatedAt: now - day, StoredPinned: true, DismissedAt: dismissed.DismissedAt}, false},
		{"promoted pinned", quickRequestRecord{TaskID: "f", CreatedAt: now - day, StoredPinned: true, Promoted: true}, false},
		{"just inside 24h", quickRequestRecord{TaskID: "g", CreatedAt: now - (day - 1)}, true},
	} {
		if got := quickRequestSidebarEligible(tc.record, now); got != tc.want {
			t.Fatalf("%s: quickRequestSidebarEligible = %v, want %v", tc.name, got, tc.want)
		}
	}

	badgeRecords := []quickRequestRecord{
		{TaskID: "at-24h", CreatedAt: now - day},
		{TaskID: "just-over-24h", CreatedAt: now - (day + 1)},
		{TaskID: "fresh-pinned", CreatedAt: now - hour, StoredPinned: true},
		{TaskID: "stale-pinned", CreatedAt: now - 25*hour, StoredPinned: true},
		{TaskID: "promoted", CreatedAt: now - hour, Promoted: true},
		dismissed,
	}
	if got := quickRequestSidebarBadgeCount(badgeRecords, now); got != 2 {
		t.Fatalf("badge count boundary = %d, want 2 (at-24h and fresh-pinned)", got)
	}
}

func sidebarReorgDividerNodes(node *gui.Layout, out *[]*gui.Layout) {
	if node == nil {
		return
	}
	if node.Shape != nil && node.Shape.ID == "" && node.Shape.Height == torOSDividerWidth &&
		node.Shape.Width > 100 && node.Shape.Color.Eq(torOSSidebarRowLine) {
		*out = append(*out, node)
	}
	for i := range node.Children {
		sidebarReorgDividerNodes(&node.Children[i], out)
	}
}

func TestSidebarQuickRequestGroupsRenderDividersAndEdges(t *testing.T) {
	now := time.Now().UnixMilli()
	const hour = int64(60 * 60 * 1000)
	const day = 24 * hour
	records := []quickRequestRecord{
		{TaskID: "recent1", Name: "Recent 1", CreatedAt: now - hour},
		{TaskID: "recent2", Name: "Recent 2", CreatedAt: now - 2*hour},
		{TaskID: "just-under-48h", Name: "Just under 48h", CreatedAt: now - (2*day - 2*hour)},
		{TaskID: "just-over-48h", Name: "Just over 48h", CreatedAt: now - (2*day + 2*hour)},
		{TaskID: "just-under-7d", Name: "Just under 7d", CreatedAt: now - (7*day - 2*hour)},
		{TaskID: "just-over-7d", Name: "Just over 7d", CreatedAt: now - (7*day + 2*hour)},
		{TaskID: "pinned-old", Name: "Pinned Old", CreatedAt: now - 10*day, StoredPinned: true},
		{TaskID: "pinned-older", Name: "Pinned Older", CreatedAt: now - 11*day, StoredPinned: true},
	}
	state := navigationTestState(t)
	state.quickRequests = quickRequestState{loaded: true, all: records}
	state.sidebarMode = sidebarModeQrs
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)

	wantOrder := []string{
		"recent1", "recent2", "just-under-48h",
		"just-over-48h", "just-under-7d",
		"pinned-old", "pinned-older",
	}
	rowNodes := make(map[string]*gui.Layout, len(wantOrder))
	lastY := float32(-1)
	for _, taskID := range wantOrder {
		node := navigationTestNode(t, layout, w, stableWidgetID("quick-request-recent", taskID))
		rowNodes[taskID] = node
		if node.Shape.Y <= lastY {
			t.Fatalf("Quick Request row %q y=%.1f should follow previous row %.1f",
				taskID, node.Shape.Y, lastY)
		}
		lastY = node.Shape.Y
	}
	if ids := w.ResolveID(stableWidgetID("quick-request-recent", "just-over-7d")); len(ids) != 0 {
		t.Fatalf("non-pinned Quick Request older than 7d should stay hidden: %v", ids)
	}

	labels := []string{"Last 48 hours", "Last 7 days", "Older"}
	headings := make([]*gui.Layout, len(labels))
	for index, label := range labels {
		heading := navigationTestNode(t, layout, w, "quick-request-group-"+string(rune('0'+index)))
		if layoutByExactText(heading, label) == nil {
			t.Fatalf("sidebar Quick Request group %d missing heading %q", index, label)
		}
		headings[index] = heading
	}
	// Pinned entries older than 7 days stay under Older in created order.
	if rowNodes["pinned-old"].Shape.Y <= headings[2].Shape.Y ||
		rowNodes["pinned-older"].Shape.Y <= rowNodes["pinned-old"].Shape.Y {
		t.Fatal("old pinned Quick Requests should sit under the Older heading in order")
	}

	// Row dividers use stable IDs and sit between adjacent rows within a group.
	dividerBefore := map[string]string{
		"recent2":        "recent1",
		"just-under-48h": "recent2",
		"just-under-7d":  "just-over-48h",
		"pinned-older":   "pinned-old",
	}
	for taskID, previousID := range dividerBefore {
		divider := navigationTestNode(t, layout, w, stableWidgetID("quick-request-divider", taskID))
		if divider.Shape.Height != torOSDividerWidth {
			t.Fatalf("row divider %q height = %.1f, want %.1f",
				taskID, divider.Shape.Height, torOSDividerWidth)
		}
		if divider.Shape.Padding.Left != 0 || divider.Shape.Padding.Right != 0 {
			t.Fatalf("row divider %q should be full-width flush: padding=%+v", taskID, divider.Shape.Padding)
		}
		if !divider.Shape.Color.Eq(torOSSidebarRowLine) {
			t.Fatalf("row divider %q color = %+v, want sidebar row line %+v",
				taskID, divider.Shape.Color, torOSSidebarRowLine)
		}
		previous := rowNodes[previousID]
		current := rowNodes[taskID]
		if divider.Shape.Y < previous.Shape.Y+previous.Shape.Height-0.5 ||
			divider.Shape.Y > current.Shape.Y+0.5 {
			t.Fatalf("row divider %q y=%.1f should sit between %q bottom=%.1f and %q y=%.1f",
				taskID, divider.Shape.Y, previousID, previous.Shape.Y+previous.Shape.Height,
				taskID, current.Shape.Y)
		}
	}
	for _, firstOfGroup := range []string{"recent1", "just-over-48h", "pinned-old"} {
		if ids := w.ResolveID(stableWidgetID("quick-request-divider", firstOfGroup)); len(ids) != 0 {
			t.Fatalf("first row %q of a group should not have a leading row divider: %v", firstOfGroup, ids)
		}
	}

	// Group boundary separators render between groups (two for three groups).
	list := navigationTestNode(t, layout, w, "quick-requests-recent-list")
	var groupDividers []*gui.Layout
	sidebarReorgDividerNodes(list, &groupDividers)
	if len(groupDividers) != 2 {
		t.Fatalf("Quick Request group boundary separators = %d, want 2", len(groupDividers))
	}
	firstBoundary := groupDividers[0]
	secondBoundary := groupDividers[1]
	if firstBoundary.Shape.Y < rowNodes["just-under-48h"].Shape.Y+rowNodes["just-under-48h"].Shape.Height-0.5 ||
		firstBoundary.Shape.Y > headings[1].Shape.Y+0.5 {
		t.Fatalf("first group separator y=%.1f should sit between group 0 rows and group 1 heading y=%.1f",
			firstBoundary.Shape.Y, headings[1].Shape.Y)
	}
	if secondBoundary.Shape.Y < rowNodes["just-under-7d"].Shape.Y+rowNodes["just-under-7d"].Shape.Height-0.5 ||
		secondBoundary.Shape.Y > headings[2].Shape.Y+0.5 {
		t.Fatalf("second group separator y=%.1f should sit between group 1 rows and group 2 heading y=%.1f",
			secondBoundary.Shape.Y, headings[2].Shape.Y)
	}
	for index, divider := range groupDividers {
		if divider.Shape.Width <= 100 || divider.Shape.Padding.Left != 0 || divider.Shape.Padding.Right != 0 {
			t.Fatalf("group separator %d should span full list width flush: width=%.1f padding=%+v",
				index, divider.Shape.Width, divider.Shape.Padding)
		}
	}

	// The All Quick Requests default button sits directly below the Create
	// trigger in the top pane, above the scrolling QR list.
	allButton := navigationTestNode(t, layout, w, "sidebar-all-quick-requests")
	top := navigationTestNode(t, layout, w, "ticket-sidebar-top")
	create := navigationTestNode(t, layout, w, "global-create-menu-toggle")
	rail := navigationTestNode(t, layout, w, "quick-requests-rail")
	if allButton.Shape.Y < create.Shape.Y+create.Shape.Height-0.5 {
		t.Fatalf("All Quick Requests button y=%.1f should sit below the Create trigger bottom=%.1f",
			allButton.Shape.Y, create.Shape.Y+create.Shape.Height)
	}
	if allButton.Shape.Y+allButton.Shape.Height > top.Shape.Y+top.Shape.Height+0.5 {
		t.Fatalf("All Quick Requests button overflows the top pane: button bottom=%.1f pane bottom=%.1f",
			allButton.Shape.Y+allButton.Shape.Height, top.Shape.Y+top.Shape.Height)
	}
	if allButton.Shape.Y+allButton.Shape.Height > rail.Shape.Y+0.5 {
		t.Fatalf("All Quick Requests button bottom=%.1f should sit above the QR rail top=%.1f",
			allButton.Shape.Y+allButton.Shape.Height, rail.Shape.Y)
	}
	if !allButton.Shape.Color.Eq(torOSControlWhite) {
		t.Fatalf("All Quick Requests button should use the default button face, got %+v", allButton.Shape.Color)
	}
	if len(w.ResolveID("sidebar-all-tickets")) != 0 {
		t.Fatal("removed All Tickets button rendered in QRs mode")
	}
	if list.Shape.Y < rail.Shape.Y-0.5 {
		t.Fatalf("QR list y=%.1f should start inside the rail top=%.1f", list.Shape.Y, rail.Shape.Y)
	}
}

func TestSidebarModeSwitchFromOtherDestinationsKeepsDestination(t *testing.T) {
	state := navigationTestState(t)
	state.dataPath = featureDB(t)
	state.quickRequests = quickRequestState{
		loaded: true,
		all:    []quickRequestRecord{{TaskID: "qr1", Name: "Fix build", CreatedAt: time.Now().UnixMilli()}},
	}
	state.model = modelState{loaded: true, current: "openai/gpt-6-luna", catalog: settingsTestCatalog()}
	state.repositoryState.loaded = true
	w := navigationTestWindow(t, state)

	checkMiddle := func(t *testing.T, label string, wantQRs bool) {
		t.Helper()
		layout := w.TestRender(nil)
		qrPane := len(w.ResolveID("quick-requests-rail")) != 0
		ticketPane := len(w.ResolveID("ticket-sidebar-tickets")) != 0
		if wantQRs && (!qrPane || ticketPane) {
			t.Fatalf("%s: QRs mode should show only the QR pane (qr=%v tickets=%v)", label, qrPane, ticketPane)
		}
		if !wantQRs && (qrPane || !ticketPane) {
			t.Fatalf("%s: Tickets mode should show only the Tickets pane (qr=%v tickets=%v)", label, qrPane, ticketPane)
		}
		wantMode := sidebarModeTickets
		if wantQRs {
			wantMode = sidebarModeQrs
		}
		if state.sidebarModeValue() != wantMode {
			t.Fatalf("%s: sidebar mode = %q, want %q", label, state.sidebarModeValue(), wantMode)
		}
		if wantQRs && navigationTestNode(t, layout, w, "sidebar-mode-qrs").Shape.A11YState&gui.AccessStateSelected == 0 {
			t.Fatalf("%s: QRs segment should be selected", label)
		}
		if !wantQRs && navigationTestNode(t, layout, w, "sidebar-mode-tickets").Shape.A11YState&gui.AccessStateSelected == 0 {
			t.Fatalf("%s: Tickets segment should be selected", label)
		}
	}

	// From Workspaces, switching the middle list leaves the destination and page
	// geometry unchanged.
	navigationTestClick(t, w, "nav-workspaces")
	beforeLayout := w.TestRender(nil)
	beforePage := navigationTestNode(t, beforeLayout, w, "workspaces-page")
	beforeTop := navigationTestNode(t, beforeLayout, w, "ticket-sidebar-top")
	beforeDest := navigationTestNode(t, beforeLayout, w, "ticket-sidebar-destinations")
	beforePageShape := *beforePage.Shape
	beforeTopY, beforeTopH := beforeTop.Shape.Y, beforeTop.Shape.Height
	beforeDestY, beforeDestH := beforeDest.Shape.Y, beforeDest.Shape.Height

	navigationTestClick(t, w, "sidebar-mode-qrs")
	if !state.showWorkspaces || state.showSettings || state.showPullRequests ||
		state.currentDestination() != destinationWorkspaces {
		t.Fatalf("QRs mode changed Workspaces destination: workspaces=%v settings=%v prs=%v destination=%q",
			state.showWorkspaces, state.showSettings, state.showPullRequests, state.currentDestination())
	}
	checkMiddle(t, "workspaces QRs", true)
	layout := w.TestRender(nil)
	if len(w.ResolveID("workspaces-tabs")) == 0 || len(w.ResolveID("workspaces-toolbar")) == 0 {
		t.Fatalf("Workspaces page chrome disappeared after mode switch: %v", w.EffectiveIDs())
	}
	page := navigationTestNode(t, layout, w, "workspaces-page")
	if page.Shape.X != beforePageShape.X || page.Shape.Y != beforePageShape.Y ||
		page.Shape.Width != beforePageShape.Width || page.Shape.Height != beforePageShape.Height {
		t.Fatalf("Workspaces page geometry changed after mode switch: before=%+v after=%+v",
			beforePageShape, *page.Shape)
	}
	top := navigationTestNode(t, layout, w, "ticket-sidebar-top")
	dest := navigationTestNode(t, layout, w, "ticket-sidebar-destinations")
	if top.Shape.Y != beforeTopY {
		t.Fatalf("sidebar top pane should stay anchored at y=%.1f, got %.1f", beforeTopY, top.Shape.Y)
	}
	if top.Shape.Height <= beforeTopH {
		t.Fatalf("QRs top pane height=%.1f should include the All Quick Requests button and exceed Tickets %.1f",
			top.Shape.Height, beforeTopH)
	}
	if dest.Shape.Y != beforeDestY || dest.Shape.Height != beforeDestH {
		t.Fatalf("destinations pane geometry changed after switching the middle list: before=(%.1f,%.1f) after=(%.1f,%.1f)",
			beforeDestY, beforeDestH, dest.Shape.Y, dest.Shape.Height)
	}
	rail := navigationTestNode(t, layout, w, "quick-requests-rail")
	if rail.Shape.Y < top.Shape.Y+top.Shape.Height-0.5 {
		t.Fatalf("QR list y=%.1f should start below the top pane bottom=%.1f",
			rail.Shape.Y, top.Shape.Y+top.Shape.Height)
	}
	if rail.Shape.Y+rail.Shape.Height < dest.Shape.Y-6.5 {
		t.Fatalf("QR list bottom=%.1f should fill remaining height up to destinations y=%.1f",
			rail.Shape.Y+rail.Shape.Height, dest.Shape.Y)
	}

	navigationTestClick(t, w, "sidebar-mode-tickets")
	if !state.showWorkspaces || state.currentDestination() != destinationWorkspaces {
		t.Fatalf("Tickets mode changed Workspaces destination: destination=%q", state.currentDestination())
	}
	checkMiddle(t, "workspaces tickets", false)
	layout = w.TestRender(nil)
	top = navigationTestNode(t, layout, w, "ticket-sidebar-top")
	if top.Shape.Y != beforeTopY || top.Shape.Height != beforeTopH {
		t.Fatalf("Tickets mode top pane height should return to baseline: before=%.1f after=%.1f",
			beforeTopH, top.Shape.Height)
	}
	dest = navigationTestNode(t, layout, w, "ticket-sidebar-destinations")
	if dest.Shape.Y != beforeDestY || dest.Shape.Height != beforeDestH {
		t.Fatalf("destinations pane should stay anchored after switching back: before=(%.1f,%.1f) after=(%.1f,%.1f)",
			beforeDestY, beforeDestH, dest.Shape.Y, dest.Shape.Height)
	}
	if len(w.ResolveID("workspaces-page")) == 0 {
		t.Fatal("Workspaces page disappeared after switching back to Tickets list")
	}

	// From Settings, switching the middle list leaves Settings active too.
	navigationTestClick(t, w, "nav-settings")
	if !state.showSettings || state.currentDestination() != destinationSettings {
		t.Fatalf("Settings destination not active: show=%v destination=%q",
			state.showSettings, state.currentDestination())
	}
	navigationTestClick(t, w, "sidebar-mode-qrs")
	if !state.showSettings || state.settingsSection != settingsSectionModels ||
		state.currentDestination() != destinationSettings {
		t.Fatalf("QRs mode changed Settings destination: show=%v section=%q destination=%q",
			state.showSettings, state.settingsSection, state.currentDestination())
	}
	checkMiddle(t, "settings QRs", true)
	layout = w.TestRender(nil)
	if len(w.ResolveID("settings-sidebar")) == 0 || len(w.ResolveID("settings-body")) == 0 {
		t.Fatalf("Settings page disappeared after mode switch: %v", w.EffectiveIDs())
	}
	navigationTestClick(t, w, "sidebar-mode-tickets")
	if !state.showSettings || state.currentSettingsSection() != settingsSectionModels ||
		state.currentDestination() != destinationSettings {
		t.Fatalf("Tickets mode changed Settings destination: show=%v section=%q destination=%q",
			state.showSettings, state.currentSettingsSection(), state.currentDestination())
	}
	checkMiddle(t, "settings tickets", false)
	if len(w.ResolveID("settings-sidebar")) == 0 || len(w.ResolveID("settings-body")) == 0 {
		t.Fatalf("Settings page disappeared after switching back to Tickets list: %v", w.EffectiveIDs())
	}
}

func sidebarReorgWaitPullRequestsLoaded(t *testing.T, w *gui.Window, state *appState) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		if state.pullRequests.initialized && !state.pullRequests.candidatesLoading {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	t.Fatalf("pull requests did not finish initializing: %+v", state.pullRequests)
}

func TestPullRequestTabInitializesOnceWhenUninitialized(t *testing.T) {
	state := navigationTestState(t)
	state.dataPath = featureDB(t)
	state.quickRequests.loaded = true
	w := navigationTestWindow(t, state)

	navigationTestClick(t, w, "nav-workspaces")
	if state.pullRequests.generation != 0 || state.pullRequests.initialized {
		t.Fatalf("Workspaces landing should not open pull requests: %+v", state.pullRequests)
	}
	navigationTestClick(t, w, "workspaces-tab-pull-requests")
	if state.pullRequests.generation != 1 {
		t.Fatalf("first PR tab visit generation = %d, want 1", state.pullRequests.generation)
	}
	sidebarReorgWaitPullRequestsLoaded(t, w, state)
	if state.pullRequests.generation != 1 || !state.pullRequests.initialized || state.pullRequests.err != nil {
		t.Fatalf("initial PR open state wrong: gen=%d initialized=%v err=%v",
			state.pullRequests.generation, state.pullRequests.initialized, state.pullRequests.err)
	}

	// Switching away and back, or calling maybeOpenPullRequests again, must not
	// rebuild the browser once initialized.
	navigationTestClick(t, w, "workspaces-tab-workspaces")
	navigationTestClick(t, w, "workspaces-tab-pull-requests")
	if state.pullRequests.generation != 1 || !state.pullRequests.initialized {
		t.Fatalf("PR tab switch reopened pull requests: gen=%d initialized=%v",
			state.pullRequests.generation, state.pullRequests.initialized)
	}
	state.maybeOpenPullRequests(w)
	if state.pullRequests.generation != 1 {
		t.Fatalf("maybeOpenPullRequests reopened initialized state: gen=%d", state.pullRequests.generation)
	}

	for _, tc := range []struct {
		name string
		p    pullRequestsState
		want uint64
	}{
		{"initialized", pullRequestsState{initialized: true}, 0},
		{"candidates loading", pullRequestsState{candidatesLoading: true}, 0},
		{"nonzero generation", pullRequestsState{generation: 7}, 7},
	} {
		state.pullRequests = tc.p
		state.maybeOpenPullRequests(w)
		if state.pullRequests.generation != tc.want {
			t.Fatalf("maybeOpenPullRequests %s: generation = %d, want %d",
				tc.name, state.pullRequests.generation, tc.want)
		}
	}
}

func TestPullRequestTabRetainsCandidateFiltersAndWorkspacesReturnsFromReview(t *testing.T) {
	state := navigationTestState(t)
	state.dataPath = featureDB(t)
	state.quickRequests.loaded = true
	state.showWorkspaces = true
	state.showTicketsDestination = false
	filters := pullRequestFilters{State: "closed", Author: "octocat", Draft: "all", Sort: "newest"}
	row := pullRequestRow{
		Number: 12, Title: "Fix cursor flicker", State: "CLOSED",
		BaseRefOid: "base", HeadRefOid: "head",
	}
	state.pullRequests = pullRequestsState{
		initialized: true,
		scope:       "all",
		filters:     filters,
		authors:     map[string]bool{"octocat": true},
		candidates: []pullRequestCandidate{
			{
				WorkspaceID: "alpha-id", WorkspaceName: "Alpha", RepositoryID: "r1",
				RepositoryNameWithOwner: "acme/repo", HasEligibleTickets: true,
			},
			{
				WorkspaceID: "beta-id", WorkspaceName: "Beta", RepositoryID: "r2",
				RepositoryNameWithOwner: "acme/other", HasEligibleTickets: true,
			},
		},
		selectedKey: "alpha-id\x00r1",
		rows:        []pullRequestRow{row},
	}
	w := navigationTestWindow(t, state)
	navigationTestClick(t, w, "workspaces-tab-pull-requests")
	if !state.showWorkspaces || !state.showPullRequests {
		t.Fatalf("PR tab should stay under Workspaces: workspaces=%v pullRequests=%v",
			state.showWorkspaces, state.showPullRequests)
	}
	layout := w.TestRender(nil)
	for _, id := range []string{"nav-workspaces", "nav-ports", "nav-repositories", "nav-settings"} {
		selected := navigationTestNode(t, layout, w, id).Shape.A11YState&gui.AccessStateSelected != 0
		if selected != (id == "nav-workspaces") {
			t.Fatalf("PR tab bottom destination %q selected=%v; only Workspaces should be highlighted", id, selected)
		}
	}
	candidate := navigationTestNode(t, layout, w, stableWidgetID("pr-candidate", "alpha-id\x00r1"))
	if candidate.Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("selected PR candidate should remain highlighted on the PR tab")
	}
	if state.pullRequests.filters != filters || state.pullRequests.selectedKey != "alpha-id\x00r1" {
		t.Fatalf("PR candidate/filters not retained: filters=%+v key=%q",
			state.pullRequests.filters, state.pullRequests.selectedKey)
	}

	// Workspaces <-> Pull requests tab switches preserve the browser state.
	navigationTestClick(t, w, "workspaces-tab-workspaces")
	if !state.showWorkspaces || state.showPullRequests {
		t.Fatalf("Workspaces tab should hide PR browser: workspaces=%v pullRequests=%v",
			state.showWorkspaces, state.showPullRequests)
	}
	if state.pullRequests.filters != filters || state.pullRequests.selectedKey != "alpha-id\x00r1" ||
		len(state.pullRequests.rows) != 1 {
		t.Fatalf("switching to Workspaces tab reset PR browser state: filters=%+v key=%q rows=%d",
			state.pullRequests.filters, state.pullRequests.selectedKey, len(state.pullRequests.rows))
	}
	navigationTestClick(t, w, "workspaces-tab-pull-requests")
	if state.pullRequests.filters != filters || state.pullRequests.selectedKey != "alpha-id\x00r1" {
		t.Fatalf("switching back to PR tab reset state: filters=%+v key=%q",
			state.pullRequests.filters, state.pullRequests.selectedKey)
	}
	layout = w.TestRender(nil)
	candidate = navigationTestNode(t, layout, w, stableWidgetID("pr-candidate", "alpha-id\x00r1"))
	if candidate.Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("selected PR candidate should remain highlighted after tab round trip")
	}

	// Opening a review and clicking sidebar Workspaces returns to the
	// Workspaces tab while preserving PR browser state.
	state.pullRequests.review = pullRequestReviewState{
		open: true, pr: row, workspaceID: "alpha-id", repositoryID: "r1", generation: 1,
	}
	layout = w.TestRender(nil)
	if len(w.ResolveID("pr-review-back")) == 0 || len(w.ResolveID("pr-review-title")) == 0 {
		t.Fatalf("PR review page missing before sidebar navigation: %v", w.EffectiveIDs())
	}
	navigationTestClick(t, w, "nav-workspaces")
	if !state.showWorkspaces || state.showPullRequests || !state.pullRequests.review.open {
		t.Fatalf("sidebar Workspaces from PR review wrong state: workspaces=%v pullRequests=%v reviewOpen=%v",
			state.showWorkspaces, state.showPullRequests, state.pullRequests.review.open)
	}
	layout = w.TestRender(nil)
	if navigationTestNode(t, layout, w, "workspaces-tab-workspaces").Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Workspaces tab should be selected after sidebar Workspaces from PR review")
	}
	if len(w.ResolveID("workspaces-page")) == 0 || len(w.ResolveID("pr-review-heading")) != 0 {
		t.Fatalf("sidebar Workspaces should show the Workspaces tab body: %v", w.EffectiveIDs())
	}
	if state.pullRequests.filters != filters || state.pullRequests.selectedKey != "alpha-id\x00r1" {
		t.Fatalf("sidebar Workspaces reset PR state: filters=%+v key=%q",
			state.pullRequests.filters, state.pullRequests.selectedKey)
	}
}

func TestPullRequestToolTerminalClosesWhenSwitchingToWorkspacesTabOrSidebar(t *testing.T) {
	newState := func(toolID string) *appState {
		state := navigationTestState(t)
		state.dataPath = featureDB(t)
		state.quickRequests.loaded = true
		state.showWorkspaces = true
		state.showPullRequests = true
		state.showTicketsDestination = false
		row := pullRequestRow{
			Number: 12, Title: "Fix cursor flicker", State: "OPEN",
			BaseRefOid: "base", HeadRefOid: "head",
		}
		state.pullRequests = pullRequestsState{
			initialized: true, scope: "recent",
			filters: defaultPullRequestFilters(), authors: map[string]bool{},
			candidates: []pullRequestCandidate{{
				WorkspaceID: "alpha-id", WorkspaceName: "Alpha", RepositoryID: "r1",
				RepositoryNameWithOwner: "acme/repo", HasEligibleTickets: true,
			}},
			selectedKey: "alpha-id\x00r1",
			rows:        []pullRequestRow{row},
			review: pullRequestReviewState{
				open: true, pr: row, workspaceID: "alpha-id", repositoryID: "r1", generation: 1,
				tools: pullRequestToolsState{terminalID: toolID, busy: true},
			},
		}
		state.toolTerminals = []*toolTerminal{{ID: toolID, PullRequest: true}}
		return state
	}

	t.Run("workspaces tab", func(t *testing.T) {
		state := newState("pr-tool-tab")
		w := navigationTestWindow(t, state)
		if len(w.ResolveID("pr-tool-back")) == 0 {
			t.Fatalf("PR temporary tool page missing: %v", w.EffectiveIDs())
		}
		navigationTestClick(t, w, "workspaces-tab-workspaces")
		if state.showPullRequests {
			t.Fatal("switching to Workspaces tab left Pull Requests active")
		}
		if state.pullRequests.review.tools.terminalID != "" || state.pullRequests.review.tools.busy {
			t.Fatalf("switching to Workspaces tab kept PR tool state: %+v", state.pullRequests.review.tools)
		}
		if len(state.toolTerminals) != 0 {
			t.Fatalf("switching to Workspaces tab kept PR tool terminal entry: %d", len(state.toolTerminals))
		}
		layout := w.TestRender(nil)
		if len(w.ResolveID("workspaces-page")) == 0 || len(w.ResolveID("pr-tool-back")) != 0 {
			t.Fatalf("Workspaces tab did not replace the PR tool page: %v", w.EffectiveIDs())
		}
		_ = layout
	})

	t.Run("sidebar workspaces", func(t *testing.T) {
		state := newState("pr-tool-sidebar")
		w := navigationTestWindow(t, state)
		if len(w.ResolveID("pr-tool-back")) == 0 {
			t.Fatalf("PR temporary tool page missing: %v", w.EffectiveIDs())
		}
		navigationTestClick(t, w, "nav-workspaces")
		if state.showPullRequests || !state.showWorkspaces {
			t.Fatalf("sidebar Workspaces did not switch to Workspaces tab: workspaces=%v pullRequests=%v",
				state.showWorkspaces, state.showPullRequests)
		}
		if state.pullRequests.review.tools.terminalID != "" || state.pullRequests.review.tools.busy {
			t.Fatalf("sidebar Workspaces kept PR tool state: %+v", state.pullRequests.review.tools)
		}
		if len(state.toolTerminals) != 0 {
			t.Fatalf("sidebar Workspaces kept PR tool terminal entry: %d", len(state.toolTerminals))
		}
		layout := w.TestRender(nil)
		if navigationTestNode(t, layout, w, "workspaces-tab-workspaces").Shape.A11YState&gui.AccessStateSelected == 0 {
			t.Fatal("Workspaces tab should be selected after sidebar Workspaces from PR tool page")
		}
		if len(w.ResolveID("pr-tool-back")) != 0 || len(w.ResolveID("pr-review-heading")) != 0 {
			t.Fatalf("sidebar Workspaces left PR tool/review chrome visible: %v", w.EffectiveIDs())
		}
	})
}

func TestSidebarBottomDestinationIconsAndRoutes(t *testing.T) {
	originalList := listPortListenersForRefresh
	originalLoad := loadSavedPortSelectionForOpen
	listPortListenersForRefresh = func() ([]portops.PortListener, error) { return nil, nil }
	loadSavedPortSelectionForOpen = func(string) (string, error) { return defaultPortsSelection, nil }
	t.Cleanup(func() {
		listPortListenersForRefresh = originalList
		loadSavedPortSelectionForOpen = originalLoad
	})

	state := navigationTestState(t)
	state.dataPath = featureDB(t)
	state.quickRequests.loaded = true
	state.repositoryState.loaded = true
	state.model = modelState{loaded: true, current: "openai/gpt-6-luna", catalog: settingsTestCatalog()}
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	cases := []struct {
		id, label, icon string
	}{
		{"nav-workspaces", "Workspaces", "folder"},
		{"nav-ports", "Ports", "ports"},
		{"nav-repositories", "Repos", "folderOpen"},
		{"nav-settings", "", "settings"},
	}
	for _, tc := range cases {
		node := navigationTestNode(t, layout, w, tc.id)
		if tc.label != "" && layoutByExactText(node, tc.label) == nil {
			t.Fatalf("%s should show label %q", tc.id, tc.label)
		}
		resource := navigationTestLayoutIconResource(node)
		if !strings.Contains(resource, appIconPaths[tc.icon]) {
			t.Fatalf("%s should show the %q icon, got icon resource %q", tc.id, tc.icon, resource)
		}
	}
	settingsNode := navigationTestNode(t, layout, w, "nav-settings")
	if layoutByExactText(settingsNode, "Settings") != nil {
		t.Fatal("Settings destination should show only the gear icon, not visible text")
	}
	settingsResource := navigationTestLayoutIconResource(settingsNode)
	if !strings.Contains(settingsResource, "M8 5.3a2.7 2.7") {
		t.Fatalf("Settings button should show the gear glyph, got %q", settingsResource)
	}

	navigationTestClick(t, w, "nav-workspaces")
	if state.currentDestination() != destinationWorkspaces || state.currentNavigationDestination() != destinationWorkspaces {
		t.Fatalf("Workspaces button did not route: destination=%q nav=%q",
			state.currentDestination(), state.currentNavigationDestination())
	}
	navigationTestClick(t, w, "nav-ports")
	settingsTestWait(t, w, func(current *appState) bool {
		return current.currentSettingsSection() == settingsSectionPorts && !current.ports.busy
	}, "Ports button did not open Settings Ports")
	if state.currentNavigationDestination() != destinationPorts {
		t.Fatalf("Ports button navigation destination = %q", state.currentNavigationDestination())
	}
	navigationTestClick(t, w, "nav-repositories")
	if state.currentSettingsSection() != settingsSectionRepositories ||
		state.currentNavigationDestination() != destinationRepositories {
		t.Fatalf("Repositories button route wrong: section=%q nav=%q",
			state.currentSettingsSection(), state.currentNavigationDestination())
	}
	navigationTestClick(t, w, "nav-settings")
	if state.currentSettingsSection() != settingsSectionModels ||
		state.currentNavigationDestination() != destinationSettings {
		t.Fatalf("Settings gear route wrong: section=%q nav=%q",
			state.currentSettingsSection(), state.currentNavigationDestination())
	}
}

func TestMainPageBodiesRemainUnderPersistentSidebarShell(t *testing.T) {
	t.Run("ticket work tabs and bodies", func(t *testing.T) {
		state := ticketSidebarTestState(t)
		ticketSidebarActiveWorkState(state, "alpha-id", "Alpha", "ticket.md", "Alpha ticket")
		state.work.ActiveTab = "ticket"
		state.work.SessionID = "ses_alpha"
		state.work.ActiveSessionID = "ses_alpha"
		state.work.OpenSessions = []workSessionTab{{SessionID: "ses_alpha", Directory: "/tmp", Label: "OpenCode"}}
		state.workTicket = workTicketState{
			loaded: true, content: "---\ntitle: Alpha ticket\nstatus: draft\n---\nBody\n",
			path: "/tmp/ticket.md",
		}
		state.docs = docsState{
			loaded:       true,
			files:        []docFile{{Path: "README.md", RepoName: "repo", Extension: ".md"}},
			selectedPath: "README.md", contentPath: "README.md", content: "# Readme", repositoryRoot: "/tmp",
		}
		state.terminals = map[string]*opencodeTerminal{
			"ses_alpha": {SessionID: "ses_alpha", Directory: "/tmp", Err: errors.New("offline")},
		}
		state.changeReview = changeReviewState{loaded: true}
		w := navigationTestWindow(t, state)
		layout := w.TestRender(nil)

		for _, id := range []string{
			"work-session-tab-list", "ticket-work-toolbar",
			"work-tab-ticket", stableWidgetID("work-tab-opencode", "ses_alpha"),
			"work-tab-change-review", "work-tab-docs",
			"new-ticket-session", "refresh-workbench", "work-ticket-content",
		} {
			if len(w.ResolveID(id)) == 0 {
				t.Fatalf("ticket work page missing %q: %v", id, w.EffectiveIDs())
			}
		}
		sidebar := sidebarReorgAssertGeometry(t, w, layout, "ticket work page body")
		sidebarReorgAssertContentRight(t, w, layout, sidebar, "work-session-tab-list")

		state.setTicketWorkActiveTab("docs")
		layout = w.TestRender(nil)
		for _, id := range []string{
			"work-tab-docs", "docs-tree", "docs-content", stableWidgetID("doc-file", "README.md"),
		} {
			if len(w.ResolveID(id)) == 0 {
				t.Fatalf("Docs tab missing %q: %v", id, w.EffectiveIDs())
			}
		}
		sidebarReorgAssertGeometry(t, w, layout, "docs tab")

		state.setTicketWorkActiveTab("changeReview")
		layout = w.TestRender(nil)
		for _, id := range []string{"work-tab-change-review", "change-review-page"} {
			if len(w.ResolveID(id)) == 0 {
				t.Fatalf("Change Review tab missing %q: %v", id, w.EffectiveIDs())
			}
		}
		sidebarReorgAssertGeometry(t, w, layout, "change review tab")

		state.setTicketWorkActiveTab("terminal")
		layout = w.TestRender(nil)
		for _, id := range []string{
			stableWidgetID("work-tab-opencode", "ses_alpha"),
			"work-opencode-terminal", "restart-work-terminal",
		} {
			if len(w.ResolveID(id)) == 0 {
				t.Fatalf("OpenCode tab missing %q: %v", id, w.EffectiveIDs())
			}
		}
		sidebarReorgAssertGeometry(t, w, layout, "terminal tab")
	})

	t.Run("recent tickets page controls", func(t *testing.T) {
		state := navigationTestState(t)
		state.recent = recentState{
			loaded: true,
			entries: []recentTicketEntry{{
				Workspace: state.workspaces[0],
				Ticket:    ticket{Name: "ticket.md", Title: "Alpha ticket", Status: "draft"},
				Modified:  time.Now(),
			}},
		}
		w := navigationTestWindow(t, state)
		layout := w.TestRender(nil)
		for _, id := range []string{
			"recent-tickets-page", "recent-tickets-toolbar", "recent-tickets-heading",
			"refresh-recent-tickets", "recent-tickets-browse-workspaces", "recent-tickets-page-list",
			stableWidgetID("recent-ticket-page-row", "alpha-id\x00ticket.md"),
		} {
			if len(w.ResolveID(id)) == 0 {
				t.Fatalf("Recent Tickets page missing %q: %v", id, w.EffectiveIDs())
			}
		}
		if !portsTestHasText(layout, "Recently worked-on tickets") {
			t.Fatal("Recent Tickets page heading text missing")
		}
		sidebarReorgAssertGeometry(t, w, layout, "recent tickets page")
	})

	t.Run("full quick requests page controls", func(t *testing.T) {
		state := navigationTestState(t)
		record := quickRequestRecord{
			TaskID: "qr1", Name: "Fix build", CreatedAt: time.Now().UnixMilli(),
		}
		state.quickRequests = quickRequestState{
			loaded: true, all: []quickRequestRecord{record},
			recent: []quickRequestRecord{record},
		}
		state.showQuickRequests = true
		state.sidebarMode = sidebarModeQrs
		w := navigationTestWindow(t, state)
		layout := w.TestRender(nil)
		for _, id := range []string{
			"quick-request-controls", "new-quick-request", "quick-request-search",
			"quick-requests-fill", stableWidgetID("quick-row", "qr1"),
			stableWidgetID("quick-open", "qr1"), stableWidgetID("quick-delete", "qr1"),
			stableWidgetID("quick-pin", "qr1"), stableWidgetID("quick-title", "qr1"),
		} {
			if len(w.ResolveID(id)) == 0 {
				t.Fatalf("full Quick Requests page missing %q: %v", id, w.EffectiveIDs())
			}
		}
		sidebarReorgAssertGeometry(t, w, layout, "quick requests page")
	})

	t.Run("workspaces landing toolbar and tabs", func(t *testing.T) {
		state := navigationTestState(t)
		state.showWorkspaces = true
		state.showTicketsDestination = false
		w := navigationTestWindow(t, state)
		layout := w.TestRender(nil)
		for _, id := range []string{
			"workspaces-tabs", "workspaces-tab-workspaces", "workspaces-tab-pull-requests",
			"workspaces-toolbar", "new-workspace", "refresh-workspaces", "workspaces-page",
		} {
			if len(w.ResolveID(id)) == 0 {
				t.Fatalf("Workspaces landing missing %q: %v", id, w.EffectiveIDs())
			}
		}
		selected := navigationTestNode(t, layout, w, "workspaces-tab-workspaces")
		if selected.Shape.A11YState&gui.AccessStateSelected == 0 {
			t.Fatal("Workspaces tab should be selected on the landing page")
		}
		strip := navigationTestNode(t, layout, w, "workspaces-tab-control")
		if !strip.Shape.Color.Eq(torOSSidebar) || !strip.Shape.ColorBorder.Eq(torOSSidebarRowLine) {
			t.Fatalf("Workspaces tab strip should use the sidebar grey surface: fill=%+v border=%+v",
				strip.Shape.Color, strip.Shape.ColorBorder)
		}
		if selected.Parent == nil || selected.Parent.Shape == nil ||
			!selected.Parent.Shape.Color.Eq(gui.White) || !selected.Parent.Shape.ColorBorder.Eq(torOSControlBorder) {
			t.Fatalf("selected Workspaces tab should use the shared workbench tab face: parent=%+v",
				selected.Parent)
		}
		inactive := navigationTestNode(t, layout, w, "workspaces-tab-pull-requests")
		if inactive.Parent == nil || inactive.Parent.Shape == nil ||
			inactive.Parent.Shape.Color.A != 0 || inactive.Parent.Shape.ColorBorder.A != 0 {
			t.Fatalf("inactive Pull requests tab should stay transparent like ticket workbench tabs: parent=%+v",
				inactive.Parent)
		}
		sidebarReorgAssertGeometry(t, w, layout, "workspaces landing")
	})
}

func TestQuickRequestTerminalOpenedFromFullPageResetsSidebarMode(t *testing.T) {
	state := navigationTestState(t)
	record := quickRequestRecord{
		TaskID: "qr1", Name: "Fix build", CreatedAt: time.Now().UnixMilli(),
	}
	state.quickRequests = quickRequestState{
		loaded: true,
		all:    []quickRequestRecord{record},
		recent: []quickRequestRecord{record},
	}
	state.showQuickRequests = true
	// Simulate the user having switched the sidebar list to Tickets while on
	// the full Quick Requests page.
	state.sidebarMode = sidebarModeTickets
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	if len(w.ResolveID("quick-request-search")) == 0 || len(w.ResolveID("ticket-sidebar-tickets")) == 0 ||
		len(w.ResolveID("quick-requests-rail")) != 0 {
		t.Fatalf("full Quick Requests page should start in Tickets sidebar mode: %v", w.EffectiveIDs())
	}

	navigationTestClick(t, w, stableWidgetID("quick-open", "qr1"))
	if state.activeQuickRequestID != "qr1" || !state.showQuickRequests ||
		state.currentDestination() != destinationQuickRequests {
		t.Fatalf("full page Open did not open Quick Request terminal: active=%q show=%v destination=%q",
			state.activeQuickRequestID, state.showQuickRequests, state.currentDestination())
	}
	if state.sidebarModeValue() != sidebarModeQrs {
		t.Fatalf("Quick Request terminal should switch sidebar to QRs mode, got %q", state.sidebarModeValue())
	}
	layout = w.TestRender(nil)
	if len(w.ResolveID("quick-requests-rail")) == 0 || len(w.ResolveID("ticket-sidebar-tickets")) != 0 {
		t.Fatalf("Quick Request terminal should show only the QR list: %v", w.EffectiveIDs())
	}
	activeRow := navigationTestNode(t, layout, w, stableWidgetID("quick-request-recent", "qr1"))
	if activeRow.Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("active Quick Request sidebar row should be highlighted")
	}
	if navigationTestNode(t, layout, w, "sidebar-all-quick-requests").Shape.A11YState&gui.AccessStateSelected != 0 {
		t.Fatal("All Quick Requests button should not be selected while the Quick Request terminal is active")
	}
	if len(w.ResolveID(gui.ScopeID("page-heading", "crumb", "ancestor-0"))) == 0 ||
		len(w.ResolveID(gui.ScopeID("page-heading", "crumb", "title"))) == 0 {
		t.Fatalf("Quick Request terminal breadcrumb missing: %v", w.EffectiveIDs())
	}
	sidebarReorgAssertGeometry(t, w, layout, "quick request terminal")
}

func TestPullRequestRefreshButtonCompactsAtNarrowWidthInsideSidebarShell(t *testing.T) {
	const refreshIconPath = "M13 5.5A5.5"
	newState := func() *appState {
		state := navigationTestState(t)
		state.quickRequests.loaded = true
		state.showWorkspaces = true
		state.showPullRequests = true
		state.pullRequests = pullRequestsState{
			initialized: true, scope: "recent",
			filters: defaultPullRequestFilters(), authors: map[string]bool{},
			candidates: []pullRequestCandidate{{
				WorkspaceID: "alpha-id", WorkspaceName: "Alpha", RepositoryID: "r1",
				RepositoryNameWithOwner: "acme/repo", HasEligibleTickets: true,
			}},
			selectedKey: "alpha-id\x00r1",
			rows: []pullRequestRow{{
				Number: 12, Title: "Refresh layout", State: "OPEN",
				BaseRefOid: "base", HeadRefOid: "head",
			}},
		}
		return state
	}

	var labeledWidth float32
	for _, tc := range []struct {
		name    string
		width   int
		compact bool
	}{
		{name: "normal width", width: 1100},
		{name: "narrow width", width: 760, compact: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := newState()
			w := secondSidebarTestWindow(t, state, tc.width)
			layout := w.TestRender(nil)

			sidebar := navigationTestNode(t, layout, w, "ticket-sidebar")
			if sidebar.Shape.Width != secondSidebarWidth {
				t.Fatalf("width %d sidebar width=%.1f, want %.1f", tc.width, sidebar.Shape.Width, secondSidebarWidth)
			}
			if len(w.ResolveID("pr-workspace-pane")) == 0 || len(w.ResolveID("pr-list-pane")) == 0 {
				t.Fatalf("width %d PR browser missing beside sidebar: %v", tc.width, w.EffectiveIDs())
			}
			prList := navigationTestNode(t, layout, w, "pr-list-pane")
			prRight := prList.Shape.X + prList.Shape.Width
			if prRight > float32(tc.width)+0.5 {
				t.Fatalf("width %d PR list right=%.1f exceeds window", tc.width, prRight)
			}
			if prRight < float32(tc.width)-4.5 {
				t.Fatalf("width %d PR list right=%.1f, want near window width", tc.width, prRight)
			}

			refresh := navigationTestNode(t, layout, w, "pr-refresh")
			if refresh.Shape.A11YRole != gui.AccessRoleButton {
				t.Fatalf("width %d refresh role=%v, want button", tc.width, refresh.Shape.A11YRole)
			}
			sidebarRight := sidebar.Shape.X + sidebar.Shape.Width
			if refresh.Shape.X < sidebarRight-0.5 || refresh.Shape.X < prList.Shape.X-0.5 {
				t.Fatalf("width %d refresh x=%.1f overlaps sidebar/pr-list bounds: sidebar right=%.1f pr-list x=%.1f",
					tc.width, refresh.Shape.X, sidebarRight, prList.Shape.X)
			}
			refreshRight := refresh.Shape.X + refresh.Shape.Width
			if refreshRight > prRight+0.5 || refreshRight > float32(tc.width)+0.5 {
				t.Fatalf("width %d refresh right=%.1f exceeds PR list right=%.1f/window",
					tc.width, refreshRight, prRight)
			}
			if refresh.Shape.Y < 0 || refresh.Shape.Y+refresh.Shape.Height > 720.5 {
				t.Fatalf("width %d refresh y=%.1f height=%.1f outside window",
					tc.width, refresh.Shape.Y, refresh.Shape.Height)
			}

			// go-gui does not expose Shape accessibility labels through
			// TestWindow, so the compact control is verified by its button
			// role, icon resource, and absence of the visible text label.
			hasLabel := portsTestHasText(refresh, "Refresh pull requests")
			if tc.compact {
				if hasLabel {
					t.Fatal("narrow refresh control should not render the visible text label")
				}
				if !layoutHasResourceContaining(refresh, refreshIconPath) {
					t.Fatal("narrow refresh control should render the refresh icon")
				}
				if refresh.Shape.Width > 30 || refresh.Shape.Height > 30 {
					t.Fatalf("narrow refresh control size=%.1fx%.1f, want compact icon-only control",
						refresh.Shape.Width, refresh.Shape.Height)
				}
				if labeledWidth > 0 && refresh.Shape.Width >= labeledWidth/2 {
					t.Fatalf("narrow refresh width=%.1f should stay well below labeled width=%.1f",
						refresh.Shape.Width, labeledWidth)
				}
				return
			}
			if !hasLabel {
				t.Fatal("normal-width refresh control should render the labeled action")
			}
			if refresh.Shape.Width <= 30 {
				t.Fatalf("normal-width refresh width=%.1f should be wider than the compact icon control",
					refresh.Shape.Width)
			}
			labeledWidth = refresh.Shape.Width
		})
	}
}

func TestTicketNavigationResetsSidebarModeToTickets(t *testing.T) {
	state := navigationTestState(t)
	state.quickRequests.loaded = true
	w := navigationTestWindow(t, state)

	state.sidebarMode = sidebarModeQrs
	state.selectDestination(destinationTickets, w)
	if state.sidebarModeValue() != sidebarModeTickets {
		t.Fatalf("Tickets destination should reset sidebar mode to Tickets, got %q", state.sidebarModeValue())
	}

	state.sidebarMode = sidebarModeQrs
	state.loadWorkspace(w, state.workspaces[0])
	if state.sidebarModeValue() != sidebarModeTickets {
		t.Fatalf("opening a Workspace ticket browser should reset sidebar mode to Tickets, got %q", state.sidebarModeValue())
	}
	navigationTestWaitWorkspace(t, w, state, "alpha-id")
}
