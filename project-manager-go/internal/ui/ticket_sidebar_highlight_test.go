package ui

import (
	"fmt"
	"path/filepath"
	"testing"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

func ticketSidebarTestState(t *testing.T) *appState {
	t.Helper()
	root := t.TempDir()
	featureWriteFile(t, filepath.Join(root, "alpha", "ticket.md"),
		"---\ntitle: Alpha ticket\nstatus: draft\n---\nBody\n")
	featureWriteFile(t, filepath.Join(root, "alpha", "second.md"),
		"---\ntitle: Second ticket\nstatus: draft\n---\nBody\n")
	featureWriteFile(t, filepath.Join(root, "beta", "ticket.md"),
		"---\ntitle: Beta ticket\nstatus: draft\n---\nBody\n")
	state := &appState{
		ticketRoot: root,
		workspaces: []workspace{
			{ID: "alpha-id", Name: "Alpha", Slug: "alpha"},
			{ID: "beta-id", Name: "Beta", Slug: "beta"},
		},
	}
	state.recent = recentState{loaded: true, entries: []recentTicketEntry{
		{Workspace: state.workspaces[0], Ticket: ticketfiles.Ticket{Name: "ticket.md", Title: "Alpha ticket", Label: "Alpha", Status: "draft"}},
		{Workspace: state.workspaces[0], Ticket: ticketfiles.Ticket{Name: "second.md", Title: "Second ticket", Label: "Alpha", Status: "draft"}},
		{Workspace: state.workspaces[1], Ticket: ticketfiles.Ticket{Name: "ticket.md", Title: "Beta ticket", Label: "Beta", Status: "draft"}},
	}}
	return state
}

func ticketSidebarActiveWorkState(state *appState, workspaceID, workspaceName, filename, title string) {
	state.selectedWorkspace = workspaceID
	state.workspace = workspaceName
	state.showWorkPage = true
	state.work = workbenchState{
		Active: true, WorkspaceID: workspaceID, WorkspaceName: workspaceName,
		TicketName: filename, TicketTitle: title, ActiveTab: "terminal", generation: 1,
	}
}

func stubTicketSidebarWorkSession(t *testing.T, titles map[string]string) {
	t.Helper()
	previous := openWorkSessionForUI
	openWorkSessionForUI = func(_ string, _ string, w workspace, filename string, _ workSessionOptions) (workResult, error) {
		title := titles[w.ID+"\x00"+filename]
		if title == "" {
			title = filename
		}
		return workResult{
			WorkspaceID: w.ID, WorkspaceName: w.Name,
			TicketName: filename, TicketTitle: title,
		}, nil
	}
	t.Cleanup(func() { openWorkSessionForUI = previous })
}

func TestSidebarActiveTicketRowUsesRaisedNavSurfaceAndFullRowFill(t *testing.T) {
	state := ticketSidebarTestState(t)
	ticketSidebarActiveWorkState(state, "alpha-id", "Alpha", "ticket.md", "Alpha ticket")
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)

	activeKey := "alpha-id\x00ticket.md"
	wrapperID := stableWidgetID("ticket-row-label-menu", activeKey)
	wrapperIDs := w.ResolveID(wrapperID)
	if len(wrapperIDs) == 0 {
		t.Fatalf("active ticket row wrapper missing: %v", w.EffectiveIDs())
	}
	wrapper, ok := layout.FindByID(wrapperIDs[0])
	if !ok || wrapper.Shape == nil || len(wrapper.Children) == 0 || wrapper.Children[0].Shape == nil {
		t.Fatal("active ticket row wrapper layout missing")
	}
	buttonID := stableWidgetID("recent-ticket", activeKey)
	buttonIDs := w.ResolveID(buttonID)
	if len(buttonIDs) == 0 {
		t.Fatalf("active ticket row missing: %v", w.EffectiveIDs())
	}
	button, ok := layout.FindByID(buttonIDs[0])
	if !ok || button.Shape == nil {
		t.Fatal("active ticket row layout missing")
	}
	shape := button.Shape
	if wrapper.Shape.SizeBorder != 0 {
		t.Fatalf("ticket row wrapper border = %g, want 0 so selection fills the row", wrapper.Shape.SizeBorder)
	}
	if shape.X != wrapper.Shape.X || shape.Y != wrapper.Shape.Y || shape.Width != wrapper.Shape.Width {
		t.Fatalf("active ticket row should fill wrapper edge to edge: wrapper=(%.1f,%.1f,%.1f) button=(%.1f,%.1f,%.1f)",
			wrapper.Shape.X, wrapper.Shape.Y, wrapper.Shape.Width, shape.X, shape.Y, shape.Width)
	}
	if !shape.Color.Eq(torOSNavPanel) {
		t.Fatalf("active ticket row fill = %+v, want main-nav surface %+v", shape.Color, torOSNavPanel)
	}
	if shape.SizeBorder != 0 {
		t.Fatalf("active ticket row border = %g, want 0 without geometry shift", shape.SizeBorder)
	}
	layoutNode := func(id string) *gui.Layout {
		t.Helper()
		ids := w.ResolveID(id)
		if len(ids) == 0 {
			t.Fatalf("layout node %q missing: %v", id, w.EffectiveIDs())
		}
		node, found := layout.FindByID(ids[0])
		if !found || node.Shape == nil {
			t.Fatalf("layout node %q missing from layout", id)
		}
		return node
	}
	rail := layoutNode("app-navigation-rail")
	pane := layoutNode("ticket-sidebar-tickets")
	toolbar := layoutNode("ticket-work-toolbar")
	connector := layoutNode(activeTicketRowTabConnectorID)
	mainTab := layoutNode(activeTicketRowTabID)
	rowRight := shape.X + shape.Width
	railRight := rail.Shape.X + rail.Shape.Width
	const eps float32 = 0.05
	approx := func(a, b float32) bool {
		d := a - b
		return d >= -eps && d <= eps
	}

	// The connector fills across the rail's dark right border at the active
	// row, joining the active row fill seamlessly to the main navigation body.
	if !approx(connector.Shape.X, railRight) || !approx(connector.Shape.X+connector.Shape.Width, pane.Shape.X) ||
		!approx(connector.Shape.Y, shape.Y) || !approx(connector.Shape.Height, shape.Height) {
		t.Fatalf("active-row connector = (%.1f,%.1f,%.1f,%.1f), want railEdge %.1f to pane %.1f at active row (%.1f,%.1f,%.1f,%.1f)",
			connector.Shape.X, connector.Shape.Y, connector.Shape.Width, connector.Shape.Height, railRight, pane.Shape.X,
			shape.X, shape.Y, shape.Width, shape.Height)
	}
	if !connector.Shape.Color.Eq(torOSNavPanel) {
		t.Fatalf("active-row connector fill = %+v, want main-nav surface %+v", connector.Shape.Color, torOSNavPanel)
	}

	// The main tab piece fills from the sidebar pane's left edge (covering its
	// border) to the row's right edge, where the rail shadow becomes the dark
	// outset border directly against the workbench content.
	if !approx(mainTab.Shape.X, pane.Shape.X) || !approx(mainTab.Shape.X+mainTab.Shape.Width, rowRight) ||
		!approx(mainTab.Shape.Y, shape.Y) || !approx(mainTab.Shape.Height, shape.Height) {
		t.Fatalf("active-row tab = (%.1f,%.1f,%.1f,%.1f), want pane %.1f to row right %.1f at active row",
			mainTab.Shape.X, mainTab.Shape.Y, mainTab.Shape.Width, mainTab.Shape.Height, pane.Shape.X, rowRight)
	}
	if !mainTab.Shape.Color.Eq(torOSNavPanel) {
		t.Fatalf("active-row tab fill = %+v, want main-nav surface %+v", mainTab.Shape.Color, torOSNavPanel)
	}
	if !approx(mainTab.Shape.X+mainTab.Shape.Width+torOSNavRailShadow.OffsetX, toolbar.Shape.X) {
		t.Fatalf("active-row dark outset border ends at %.1f, want workbench start %.1f with no gutter border",
			mainTab.Shape.X+mainTab.Shape.Width+torOSNavRailShadow.OffsetX, toolbar.Shape.X)
	}
	hasRowShadow := false
	hasNavShadow := false
	for _, cmd := range w.Renderers() {
		if cmd.Kind != gui.RenderShadow {
			continue
		}
		if cmd.Color.Eq(appButtonShadow.Color) && cmd.OffsetX == appButtonShadow.OffsetX && cmd.OffsetY == appButtonShadow.OffsetY &&
			testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, shape.X, shape.Y, shape.Width, shape.Height) {
			hasRowShadow = true
		}
		if cmd.Color.Eq(torOSNavRailShadow.Color) && cmd.OffsetX == torOSNavRailShadow.OffsetX &&
			cmd.OffsetY == torOSNavRailShadow.OffsetY &&
			cmd.X == mainTab.Shape.X && cmd.Y == mainTab.Shape.Y &&
			cmd.W == mainTab.Shape.Width && cmd.H == mainTab.Shape.Height {
			hasNavShadow = true
		}
	}
	if hasRowShadow {
		t.Fatal("active ticket row should not render the shared 2px button outset shadow")
	}
	if !hasNavShadow {
		t.Fatal("active ticket row tab should render the dark nav-rail outset shadow on its right edge")
	}

	x := shape.X + shape.Width/2
	y := shape.Y + shape.Height/2
	findActiveShape := func() *gui.Shape {
		t.Helper()
		layout := w.TestRender(nil)
		ids := w.ResolveID(buttonID)
		node, found := layout.FindByID(ids[0])
		if !found || node.Shape == nil {
			t.Fatal("active ticket row missing during state check")
		}
		return node.Shape
	}
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: x, MouseY: y})
	shape = findActiveShape()
	if !shape.Color.Eq(torOSNavPanel) {
		t.Fatalf("active ticket row hover fill = %+v, want unchanged main-nav surface %+v", shape.Color, torOSNavPanel)
	}
	w.EventFn(&gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
	shape = findActiveShape()
	if !shape.Color.Eq(torOSNavPanel) {
		t.Fatalf("active ticket row pressed fill = %+v, want unchanged main-nav surface %+v", shape.Color, torOSNavPanel)
	}
	// Release outside the row cancels the press without navigating.
	w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: 1, MouseY: 1})
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: 1, MouseY: 1})
	w.TestRender(nil)

	// Keyboard focus must not add a fill or focus border that changes the
	// active row's single-color treatment.
	if err := w.TestFocus(buttonIDs[0]); err != nil {
		t.Fatalf("focus active ticket row: %v", err)
	}
	shape = findActiveShape()
	if !shape.Color.Eq(torOSNavPanel) || shape.SizeBorder != 0 || shape.ColorBorder.A != 0 {
		t.Fatalf("active ticket row focus = fill %+v border %.1f/%+v, want unchanged fill %+v with no border",
			shape.Color, shape.SizeBorder, shape.ColorBorder, torOSNavPanel)
	}
	w.SetFocus("")
	w.TestRender(nil)

	// An inactive row keeps the flat sidebar treatment: no nav-surface fill
	// and no raised outset shadow.
	inactiveKey := "alpha-id\x00second.md"
	inactiveIDs := w.ResolveID(stableWidgetID("recent-ticket", inactiveKey))
	if len(inactiveIDs) == 0 {
		t.Fatalf("inactive ticket row missing: %v", w.EffectiveIDs())
	}
	layout = w.TestRender(nil)
	inactive, ok := layout.FindByID(inactiveIDs[0])
	if !ok || inactive.Shape == nil {
		t.Fatal("inactive ticket row layout missing")
	}
	if inactive.Shape.Color.Eq(torOSNavPanel) {
		t.Fatal("inactive ticket row should not use the active nav-surface fill")
	}
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gui.RenderShadow && cmd.Color.Eq(appButtonShadow.Color) &&
			testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, inactive.Shape.X, inactive.Shape.Y, inactive.Shape.Width, inactive.Shape.Height) {
			t.Fatal("inactive ticket row should not paint the active outset shadow")
		}
	}

	// Leaving the work page hides both raised-tab decorations so ordinary
	// ticket-browser and destination sidebars have no tab artifacts.
	assertDecorationsHidden := func(t *testing.T, label string) {
		t.Helper()
		layout := w.TestRender(nil)
		for _, id := range []string{activeTicketRowTabConnectorID, activeTicketRowTabID} {
			ids := w.ResolveID(id)
			if len(ids) == 0 {
				continue
			}
			node, found := layout.FindByID(ids[0])
			if !found || node.Shape == nil {
				t.Fatalf("%s: decoration %q missing from layout", label, id)
			}
			if node.Shape.Width != 0 || node.Shape.Height != 0 || node.Shape.Color.A != 0 {
				t.Fatalf("%s: decoration %q should hide, got rect %.1fx%.1f fill=%+v",
					label, id, node.Shape.Width, node.Shape.Height, node.Shape.Color)
			}
		}
	}
	state.showWorkPage = false
	assertDecorationsHidden(t, "left work page")

	// A Quick Request page overrides the ticket work page display even though
	// the previous ticket work state remains active; neither the row fill nor
	// raised-tab decorations may leak onto it.
	state.showWorkPage = true
	state.activeQuickRequestID = "qr-1"
	layout = w.TestRender(nil)
	activeIDs := w.ResolveID(buttonID)
	activeNode, found := layout.FindByID(activeIDs[0])
	if !found || activeNode.Shape == nil {
		t.Fatal("ticket row missing on Quick Request page")
	}
	if activeNode.Shape.Color.Eq(torOSNavPanel) {
		t.Fatal("Quick Request page should not keep the active ticket row fill")
	}
	layout = w.TestRender(nil)
	for _, id := range []string{activeTicketRowTabConnectorID, activeTicketRowTabID} {
		ids := w.ResolveID(id)
		if len(ids) == 0 {
			continue
		}
		node, found := layout.FindByID(ids[0])
		if !found || node.Shape == nil {
			t.Fatalf("Quick Request page decoration %q missing from layout", id)
		}
		if node.Shape.Width != 0 || node.Shape.Height != 0 || node.Shape.Color.A != 0 {
			t.Fatalf("Quick Request page decoration %q leaked: rect %.1fx%.1f fill=%+v",
				id, node.Shape.Width, node.Shape.Height, node.Shape.Color)
		}
	}
}

func TestActiveTicketRowTabClipsToRecentTicketsViewport(t *testing.T) {
	state := ticketSidebarTestState(t)
	for i := 0; i < 30; i++ {
		state.recent.entries = append(state.recent.entries, recentTicketEntry{
			Workspace: state.workspaces[0],
			Ticket: ticketfiles.Ticket{
				Name: fmt.Sprintf("extra-%d.md", i), Title: fmt.Sprintf("Extra ticket %d", i),
				Label: "Alpha", Status: "draft",
			},
		})
	}
	ticketSidebarActiveWorkState(state, "alpha-id", "Alpha", "ticket.md", "Alpha ticket")
	w := navigationTestWindow(t, state)

	decorationShapes := func(t *testing.T) (*gui.Layout, *gui.Layout, *gui.Layout, *gui.Layout, *gui.Layout) {
		t.Helper()
		layout := w.TestRender(nil)
		find := func(id string) *gui.Layout {
			ids := w.ResolveID(id)
			if len(ids) == 0 {
				t.Fatalf("layout node %q missing: %v", id, w.EffectiveIDs())
			}
			node, found := layout.FindByID(ids[0])
			if !found || node.Shape == nil {
				t.Fatalf("layout node %q missing from layout", id)
			}
			return node
		}
		return layout,
			find(stableWidgetID("recent-ticket", "alpha-id\x00ticket.md")),
			find("recent-tickets"),
			find(activeTicketRowTabConnectorID),
			find(activeTicketRowTabID)
	}

	decorationShapes(t)
	listIDs := w.ResolveID("recent-tickets")
	if len(listIDs) == 0 {
		t.Fatalf("recent-tickets missing: %v", w.EffectiveIDs())
	}
	if overflow, ok := w.ScrollOverflowY(listIDs[0]); !ok || overflow < 200 {
		t.Fatalf("test list should overflow by at least 200px, got overflow=%.1f ok=%v", overflow, ok)
	}
	const eps float32 = 0.05
	approx := func(a, b float32) bool {
		d := a - b
		return d >= -eps && d <= eps
	}
	// Scroll down so the first active row is partially clipped by the list
	// viewport at the top.
	w.ScrollVerticalTo(listIDs[0], -50)
	_, row, list, connector, mainTab := decorationShapes(t)
	wantTop := max(row.Shape.Y, list.Shape.Y)
	wantBottom := min(row.Shape.Y+row.Shape.Height, list.Shape.Y+list.Shape.Height)
	if wantBottom <= wantTop || wantTop <= row.Shape.Y {
		t.Fatalf("expected partially clipped active row, got row y=%.1f..%.1f list y=%.1f..%.1f",
			row.Shape.Y, row.Shape.Y+row.Shape.Height, list.Shape.Y, list.Shape.Y+list.Shape.Height)
	}
	for _, node := range []*gui.Layout{connector, mainTab} {
		if !approx(node.Shape.Y, wantTop) || !approx(node.Shape.Y+node.Shape.Height, wantBottom) {
			t.Fatalf("decoration %q y=%.1f..%.1f, want clipped row band %.1f..%.1f",
				node.Shape.ID, node.Shape.Y, node.Shape.Y+node.Shape.Height, wantTop, wantBottom)
		}
	}

	// Scrolling the row fully above the viewport hides both decorations.
	w.ScrollVerticalTo(listIDs[0], -200)
	_, row, list, connector, mainTab = decorationShapes(t)
	if row.Shape.Y+row.Shape.Height > list.Shape.Y {
		t.Fatalf("expected active row fully above list viewport: row y=%.1f..%.1f list top=%.1f",
			row.Shape.Y, row.Shape.Y+row.Shape.Height, list.Shape.Y)
	}
	for _, node := range []*gui.Layout{connector, mainTab} {
		if node.Shape.Width != 0 || node.Shape.Height != 0 || node.Shape.Color.A != 0 {
			t.Fatalf("scrolled-out decoration %q should hide, got rect %.1fx%.1f fill=%+v",
				node.Shape.ID, node.Shape.Width, node.Shape.Height, node.Shape.Color)
		}
	}

	// Returning to the top restores the full row decoration.
	w.ScrollVerticalTo(listIDs[0], 0)
	_, row, _, connector, mainTab = decorationShapes(t)
	for _, node := range []*gui.Layout{connector, mainTab} {
		if !approx(node.Shape.Y, row.Shape.Y) || !approx(node.Shape.Height, row.Shape.Height) || node.Shape.Color.A == 0 {
			t.Fatalf("restored decoration %q = (%.1f,%.1f,%.1f,%.1f) fill=%+v, want active row band %.1f..%.1f",
				node.Shape.ID, node.Shape.X, node.Shape.Y, node.Shape.Width, node.Shape.Height, node.Shape.Color,
				row.Shape.Y, row.Shape.Y+row.Shape.Height)
		}
	}
}

func TestCollapsedTicketSidebarGutterKeepsGhostToggleOutsetVisible(t *testing.T) {
	state := ticketSidebarTestState(t)
	ticketSidebarActiveWorkState(state, "alpha-id", "Alpha", "ticket.md", "Alpha ticket")
	state.work.ActiveTab = "changeReview"
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)

	if !ticketWorkSidebarCollapsed(state) {
		t.Fatal("Change Review should collapse the ticket sidebar")
	}
	gutterIDs := w.ResolveID("ticket-sidebar-gutter")
	toggleIDs := w.ResolveID("ticket-work-sidebar-toggle")
	if len(gutterIDs) == 0 || len(toggleIDs) == 0 {
		t.Fatalf("collapsed gutter/toggle missing: %v", w.EffectiveIDs())
	}
	gutter, ok := layout.FindByID(gutterIDs[0])
	if !ok || gutter.Shape == nil {
		t.Fatal("collapsed gutter layout missing")
	}
	toggle, ok := layout.FindByID(toggleIDs[0])
	if !ok || toggle.Shape == nil {
		t.Fatal("collapsed gutter toggle layout missing")
	}
	if toggle.Shape.SizeBorder != 1 || !toggle.Shape.ColorBorder.Eq(torOSControlBorder) {
		t.Fatalf("collapsed toggle should keep the raised ghost border: %.1f/%+v",
			toggle.Shape.SizeBorder, toggle.Shape.ColorBorder)
	}
	const eps float32 = 0.05
	shadowRight := toggle.Shape.X + toggle.Shape.Width + appButtonShadow.OffsetX
	gutterRight := gutter.Shape.X + gutter.Shape.Width
	if shadowRight > gutterRight+eps {
		t.Fatalf("collapsed toggle outset right=%.1f exceeds gutter right=%.1f; shadow would be hidden by workbench",
			shadowRight, gutterRight)
	}
	hasShadow := false
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gui.RenderShadow && cmd.Color.Eq(appButtonShadow.Color) &&
			cmd.OffsetX == appButtonShadow.OffsetX && cmd.OffsetY == appButtonShadow.OffsetY &&
			cmd.X == toggle.Shape.X && cmd.Y == toggle.Shape.Y &&
			cmd.W == toggle.Shape.Width && cmd.H == toggle.Shape.Height {
			hasShadow = true
		}
	}
	if !hasShadow {
		t.Fatal("collapsed toggle should paint its raised ghost outset shadow")
	}
	// The collapsed gutter has no active row, so the shell connector must hide.
	connectorIDs := w.ResolveID(activeTicketRowTabConnectorID)
	if len(connectorIDs) == 0 {
		t.Fatalf("active-row connector missing in collapsed state: %v", w.EffectiveIDs())
	}
	connector, ok := layout.FindByID(connectorIDs[0])
	if !ok || connector.Shape == nil {
		t.Fatal("active-row connector layout missing in collapsed state")
	}
	if connector.Shape.Width != 0 || connector.Shape.Height != 0 || connector.Shape.Color.A != 0 {
		t.Fatalf("collapsed gutter connector should hide, got rect %.1fx%.1f fill=%+v",
			connector.Shape.Width, connector.Shape.Height, connector.Shape.Color)
	}
}

func TestTicketWorkSidebarControlsShowActiveSessionsTitle(t *testing.T) {
	state := ticketSidebarTestState(t)
	ticketSidebarActiveWorkState(state, "alpha-id", "Alpha", "ticket.md", "Alpha ticket")
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)

	controlsIDs := w.ResolveID("ticket-sidebar-controls")
	if len(controlsIDs) == 0 {
		t.Fatalf("ticket sidebar controls strip missing: %v", w.EffectiveIDs())
	}
	controls, ok := layout.FindByID(controlsIDs[0])
	if !ok || controls.Shape == nil {
		t.Fatal("ticket sidebar controls strip missing from layout")
	}
	titleNode := layoutByExactText(controls, "Active Sessions")
	if titleNode == nil || titleNode.Shape == nil || titleNode.Shape.TC == nil || titleNode.Shape.TC.TextStyle == nil {
		t.Fatal("ticket sidebar controls should show the visible Active Sessions title")
	}
	if !titleNode.Shape.TC.TextStyle.Color.Eq(torOSSidebarInk) {
		t.Fatalf("Active Sessions title color = %+v, want sidebar ink %+v",
			titleNode.Shape.TC.TextStyle.Color, torOSSidebarInk)
	}
	if !controls.Shape.Color.Eq(torOSNavPanel) {
		t.Fatalf("Active Sessions strip fill = %+v, want main-nav surface %+v", controls.Shape.Color, torOSNavPanel)
	}
	if len(w.ResolveID("ticket-sidebar-title")) == 0 {
		t.Fatal("Active Sessions title should carry the stable ticket-sidebar-title ID")
	}
	toggleIDs := w.ResolveID("ticket-work-sidebar-toggle")
	if len(toggleIDs) == 0 {
		t.Fatalf("ticket sidebar toggle missing: %v", w.EffectiveIDs())
	}
	toggle, ok := layout.FindByID(toggleIDs[0])
	if !ok || toggle.Shape == nil {
		t.Fatal("ticket sidebar toggle missing from layout")
	}
	if titleNode.Shape.X >= toggle.Shape.X {
		t.Fatalf("Active Sessions title X=%.1f should sit left of the collapse toggle X=%.1f",
			titleNode.Shape.X, toggle.Shape.X)
	}
	if toggle.Shape.SizeBorder != 1 || !toggle.Shape.ColorBorder.Eq(torOSControlBorder) {
		t.Fatalf("collapse toggle should use the raised ghost border: border=%.1f color=%+v, want 1/%+v",
			toggle.Shape.SizeBorder, toggle.Shape.ColorBorder, torOSControlBorder)
	}
	hasToggleShadow := false
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gui.RenderShadow && cmd.Color.Eq(appButtonShadow.Color) &&
			cmd.OffsetX == appButtonShadow.OffsetX && cmd.OffsetY == appButtonShadow.OffsetY &&
			cmd.X == toggle.Shape.X && cmd.Y == toggle.Shape.Y &&
			cmd.W == toggle.Shape.Width && cmd.H == toggle.Shape.Height {
			hasToggleShadow = true
		}
	}
	if !hasToggleShadow {
		t.Fatal("collapse toggle should paint the raised ghost outset shadow")
	}

	// Group labels use the sidebar divider fill so they recede into the pane.
	groupIDs := w.ResolveID("recent-group-0")
	if len(groupIDs) == 0 {
		t.Fatalf("recent ticket group heading missing: %v", w.EffectiveIDs())
	}
	groupText, found := layout.FindByID(groupIDs[0])
	if !found || groupText.Shape == nil || groupText.Parent == nil || groupText.Parent.Shape == nil {
		t.Fatal("recent ticket group heading layout missing")
	}
	if !groupText.Parent.Shape.Color.Eq(torOSSidebarRowLine) {
		t.Fatalf("group heading background = %+v, want divider fill %+v",
			groupText.Parent.Shape.Color, torOSSidebarRowLine)
	}
}

func TestTicketSidebarNavigationAvoidsWorkspaceLoadingInterstitial(t *testing.T) {
	state := ticketSidebarTestState(t)
	state.tickets = []ticket{
		{Name: "ticket.md", Title: "Alpha ticket", Status: "draft"},
		{Name: "second.md", Title: "Second ticket", Status: "draft"},
	}
	ticketSidebarActiveWorkState(state, "alpha-id", "Alpha", "ticket.md", "Alpha ticket")
	state.work.SessionID = "ses_alpha"
	stubTicketSidebarWorkSession(t, map[string]string{
		"alpha-id\x00ticket.md": "Alpha ticket",
		"alpha-id\x00second.md": "Second ticket",
		"beta-id\x00ticket.md":  "Beta ticket",
	})
	w := navigationTestWindow(t, state)

	assertStableWorkChrome := func(t *testing.T, label string) *gui.Layout {
		t.Helper()
		layout := w.TestRender(nil)
		if len(w.ResolveID("ticket-sidebar-controls")) == 0 ||
			len(w.ResolveID("ticket-sidebar-title")) == 0 ||
			len(w.ResolveID("ticket-work-sidebar-toggle")) == 0 {
			t.Fatalf("%s: ticket sidebar controls/title disappeared during navigation: %v", label, w.EffectiveIDs())
		}
		if layoutByExactText(layout, "Loading tickets…") != nil {
			t.Fatalf("%s: Workspace tickets loading skeleton flashed over the sidebar/work page", label)
		}
		if !state.showWorkPage {
			t.Fatalf("%s: ticket work page was hidden during navigation", label)
		}
		return layout
	}
	assertRowFill := func(t *testing.T, layout *gui.Layout, workspaceID, filename string, wantActive bool) {
		t.Helper()
		ids := w.ResolveID(stableWidgetID("recent-ticket", workspaceID+"\x00"+filename))
		if len(ids) == 0 {
			t.Fatalf("sidebar row for %s/%s missing", workspaceID, filename)
		}
		node, ok := layout.FindByID(ids[0])
		if !ok || node.Shape == nil {
			t.Fatalf("sidebar row for %s/%s missing from layout", workspaceID, filename)
		}
		if gotActive := node.Shape.Color.Eq(torOSNavPanel); gotActive != wantActive {
			t.Fatalf("sidebar row %s/%s active highlight = %v, want %v (fill=%+v)",
				workspaceID, filename, gotActive, wantActive, node.Shape.Color)
		}
	}

	assertStableWorkChrome(t, "initial")
	assertRowFill(t, w.TestRender(nil), "alpha-id", "ticket.md", true)

	// Same-Workspace ticket click: highlight moves immediately without showing
	// the Workspace browser loading state or clearing the loaded ticket list.
	secondIDs := w.ResolveID(stableWidgetID("recent-ticket", "alpha-id\x00second.md"))
	if len(secondIDs) == 0 {
		t.Fatalf("second ticket row missing: %v", w.EffectiveIDs())
	}
	if err := w.TestClick(secondIDs[0]); err != nil {
		t.Fatal(err)
	}
	layout := assertStableWorkChrome(t, "same-workspace ticket click")
	if state.work.WorkspaceID != "alpha-id" || state.work.TicketName != "second.md" {
		t.Fatalf("same-workspace click opened work %+v, want alpha-id/second.md", state.work)
	}
	if len(state.tickets) != 2 {
		t.Fatalf("same-workspace navigation reloaded/cleared tickets: %+v", state.tickets)
	}
	assertRowFill(t, layout, "alpha-id", "second.md", true)
	assertRowFill(t, layout, "alpha-id", "ticket.md", false)
	waitTerminalTestUI(t, w, func() bool { return !state.work.Loading }, "second ticket did not finish opening")

	// Cross-Workspace ticket click: work opens immediately with the sidebar's
	// known title while the owning Workspace's ticket list loads quietly.
	betaIDs := w.ResolveID(stableWidgetID("recent-ticket", "beta-id\x00ticket.md"))
	if len(betaIDs) == 0 {
		t.Fatalf("beta ticket row missing: %v", w.EffectiveIDs())
	}
	if err := w.TestClick(betaIDs[0]); err != nil {
		t.Fatal(err)
	}
	layout = assertStableWorkChrome(t, "cross-workspace ticket click")
	if state.work.WorkspaceID != "beta-id" || state.work.TicketName != "ticket.md" {
		t.Fatalf("cross-workspace click opened work %+v, want beta-id/ticket.md", state.work)
	}
	if state.work.TicketTitle != "Beta ticket" {
		t.Fatalf("cross-workspace work title = %q, want sidebar title hint", state.work.TicketTitle)
	}
	assertRowFill(t, layout, "beta-id", "ticket.md", true)
	assertRowFill(t, layout, "alpha-id", "second.md", false)
	waitTerminalTestUI(t, w, func() bool {
		return !state.work.Loading && !state.workspaceLoading && !state.loading
	}, "cross-workspace ticket/workspace load did not finish")
	layout = assertStableWorkChrome(t, "after background Workspace load")
	if len(state.tickets) != 1 || state.tickets[0].Title != "Beta ticket" {
		t.Fatalf("background Workspace ticket load = %+v, want Beta ticket list", state.tickets)
	}
	assertRowFill(t, layout, "beta-id", "ticket.md", true)
}
