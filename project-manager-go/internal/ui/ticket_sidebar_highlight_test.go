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

const activeTicketRowEpsilon float32 = 0.05

func activeTicketRowApprox(a, b float32) bool {
	d := a - b
	return d >= -activeTicketRowEpsilon && d <= activeTicketRowEpsilon
}

func mustLayoutNode(t *testing.T, w *gui.Window, layout *gui.Layout, id string) *gui.Layout {
	t.Helper()
	ids := w.ResolveID(id)
	if len(ids) == 0 {
		t.Fatalf("layout node %q missing: %v", id, w.EffectiveIDs())
	}
	node, found := layout.FindByID(ids[0])
	if !found || node == nil || node.Shape == nil {
		t.Fatalf("layout node %q missing from layout", id)
	}
	return node
}

// activeTicketRowBorderShapes returns the 1px top/bottom rule shapes and the
// in-row border layer of the active ticket row's Stack frame.
func activeTicketRowBorderShapes(t *testing.T, button *gui.Layout) (top, bottom *gui.Shape, layer *gui.Layout) {
	t.Helper()
	if button == nil || button.Shape == nil || button.Parent == nil || button.Parent.Parent == nil {
		t.Fatal("active ticket row button missing its border frame")
	}
	menu := button.Parent
	stack := menu.Parent
	if menu.Shape == nil || stack.Shape == nil || len(stack.Children) != 2 {
		t.Fatalf("active ticket row frame children = %d, want menu + border layer", len(stack.Children))
	}
	layer = &stack.Children[1]
	if layer.Shape == nil || len(layer.Children) != 3 {
		t.Fatalf("active ticket row border layer children = %d, want top rule, spacer, bottom rule", len(layer.Children))
	}
	top = layer.Children[0].Shape
	bottom = layer.Children[2].Shape
	if top == nil || bottom == nil {
		t.Fatal("active ticket row border rules missing")
	}
	return top, bottom, layer
}

// activeTicketRowRulePaints returns the indices of opaque black 1px rule paint
// commands that overlap row.
func activeTicketRowRulePaints(w *gui.Window, row *gui.Shape) []int {
	var indices []int
	for i, cmd := range w.Renderers() {
		if cmd.Kind != gui.RenderRect || !cmd.Color.Eq(torOSNavRowBorder) {
			continue
		}
		if cmd.W < 1 || cmd.H < 1 {
			continue
		}
		if !testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, row.X, row.Y, row.Width, row.Height) {
			continue
		}
		indices = append(indices, i)
	}
	return indices
}

func TestSidebarActiveTicketRowUsesRaisedNavSurfaceAndTopBottomBorders(t *testing.T) {
	state := ticketSidebarTestState(t)
	ticketSidebarActiveWorkState(state, "alpha-id", "Alpha", "ticket.md", "Alpha ticket")
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)

	activeKey := "alpha-id\x00ticket.md"
	wrapper := mustLayoutNode(t, w, layout, stableWidgetID("ticket-row-label-menu", activeKey))
	button := mustLayoutNode(t, w, layout, stableWidgetID("recent-ticket", activeKey))
	buttonIDs := w.ResolveID(stableWidgetID("recent-ticket", activeKey))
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
	if shape.SizeBorder != 0 || shape.ColorBorder.A != 0 {
		t.Fatalf("active ticket row button border = %.1f/%+v, want no own border",
			shape.SizeBorder, shape.ColorBorder)
	}

	top, bottom, layer := activeTicketRowBorderShapes(t, button)
	if !activeTicketRowApprox(layer.Shape.X, shape.X) || !activeTicketRowApprox(layer.Shape.Y, shape.Y) ||
		!activeTicketRowApprox(layer.Shape.Width, shape.Width) || !activeTicketRowApprox(layer.Shape.Height, shape.Height) {
		t.Fatalf("active-row border layer = (%.1f,%.1f,%.1f,%.1f), want row (%.1f,%.1f,%.1f,%.1f)",
			layer.Shape.X, layer.Shape.Y, layer.Shape.Width, layer.Shape.Height,
			shape.X, shape.Y, shape.Width, shape.Height)
	}
	if layer.Shape.Color.A != 0 || layer.Shape.SizeBorder != 0 {
		t.Fatalf("active-row border layer should be unfilled and borderless: fill=%+v border=%.1f",
			layer.Shape.Color, layer.Shape.SizeBorder)
	}
	for _, rule := range []struct {
		name  string
		shape *gui.Shape
		y     float32
	}{
		{"top", top, shape.Y},
		{"bottom", bottom, shape.Y + shape.Height - 1},
	} {
		if rule.shape.Height != 1 || !rule.shape.Color.Eq(torOSNavRowBorder) || rule.shape.SizeBorder != 0 {
			t.Fatalf("%s active-row rule = height %.1f fill %+v border %.1f, want 1px opaque black rule",
				rule.name, rule.shape.Height, rule.shape.Color, rule.shape.SizeBorder)
		}
		if !activeTicketRowApprox(rule.shape.X, shape.X) || !activeTicketRowApprox(rule.shape.Width, shape.Width) || !activeTicketRowApprox(rule.shape.Y, rule.y) {
			t.Fatalf("%s active-row rule = (%.1f,%.1f,%.1f,%.1f), want (%.1f,%.1f,%.1f,1)",
				rule.name, rule.shape.X, rule.shape.Y, rule.shape.Width, rule.shape.Height,
				shape.X, rule.y, shape.Width)
		}
	}
	// The rejected shell overlays must not exist anywhere in the tree.
	for _, id := range []string{"ticket-sidebar-active-tab-connector", "ticket-sidebar-active-tab", "ticket-sidebar-active-tab-scrollbar-cover"} {
		if ids := w.ResolveID(id); len(ids) != 0 {
			t.Fatalf("rejected shell decoration %q should be gone: %v", id, ids)
		}
	}
	if paints := activeTicketRowRulePaints(w, shape); len(paints) != 2 {
		t.Fatalf("active ticket row should paint exactly two 1px black rules (top and bottom), got %d commands: %v", len(paints), paints)
	}
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gui.RenderShadow && cmd.Color.Eq(appButtonShadow.Color) &&
			testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, shape.X, shape.Y, shape.Width, shape.Height) {
			t.Fatal("active ticket row should not render the shared 2px button outset shadow")
		}
		if cmd.Kind == gui.RenderShadow && cmd.Color.Eq(torOSNavRailShadow.Color) &&
			cmd.OffsetX == torOSNavRailShadow.OffsetX && cmd.OffsetY == torOSNavRailShadow.OffsetY &&
			testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, shape.X, shape.Y, shape.Width, shape.Height) {
			t.Fatal("active ticket row should not paint a dark nav-rail border over the row")
		}
	}

	findActiveButton := func() *gui.Layout {
		t.Helper()
		return mustLayoutNode(t, w, w.TestRender(nil), stableWidgetID("recent-ticket", activeKey))
	}
	x := shape.X + shape.Width/2
	y := shape.Y + shape.Height/2
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: x, MouseY: y})
	shape = findActiveButton().Shape
	if !shape.Color.Eq(torOSNavPanel) {
		t.Fatalf("active ticket row hover fill = %+v, want unchanged main-nav surface %+v", shape.Color, torOSNavPanel)
	}
	w.EventFn(&gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
	shape = findActiveButton().Shape
	if !shape.Color.Eq(torOSNavPanel) {
		t.Fatalf("active ticket row pressed fill = %+v, want unchanged main-nav surface %+v", shape.Color, torOSNavPanel)
	}
	// Release outside the row cancels the press without navigating.
	w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: 1, MouseY: 1})
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: 1, MouseY: 1})
	w.TestRender(nil)

	// Keyboard focus must not add a fill shift or focus border/perimeter.
	if err := w.TestFocus(buttonIDs[0]); err != nil {
		t.Fatalf("focus active ticket row: %v", err)
	}
	shape = findActiveButton().Shape
	if !shape.Color.Eq(torOSNavPanel) || shape.SizeBorder != 0 || shape.ColorBorder.A != 0 {
		t.Fatalf("active ticket row focus = fill %+v border %.1f/%+v, want unchanged fill %+v with no border",
			shape.Color, shape.SizeBorder, shape.ColorBorder, torOSNavPanel)
	}
	w.SetFocus("")
	layout = w.TestRender(nil)

	// An inactive row keeps the flat sidebar treatment: no nav-surface fill
	// and no active-row rules.
	inactive := mustLayoutNode(t, w, layout, stableWidgetID("recent-ticket", "alpha-id\x00second.md"))
	if inactive.Shape.Color.Eq(torOSNavPanel) {
		t.Fatal("inactive ticket row should not use the active nav-surface fill")
	}
	if paints := activeTicketRowRulePaints(w, inactive.Shape); len(paints) != 0 {
		t.Fatalf("inactive ticket row should not paint active-row rules, got commands %v", paints)
	}
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gui.RenderShadow && cmd.Color.Eq(appButtonShadow.Color) &&
			testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, inactive.Shape.X, inactive.Shape.Y, inactive.Shape.Width, inactive.Shape.Height) {
			t.Fatal("inactive ticket row should not paint the active outset shadow")
		}
	}

	// Leaving the work page and Quick Request overrides remove the active row
	// fill and its top/bottom rules so ordinary ticket-browser sidebars have
	// no active-row artifacts.
	assertRowNotActive := func(t *testing.T, label string) {
		t.Helper()
		layout := w.TestRender(nil)
		row := mustLayoutNode(t, w, layout, stableWidgetID("recent-ticket", activeKey))
		if row.Shape.Color.Eq(torOSNavPanel) {
			t.Fatalf("%s: ticket row should not keep the active nav-surface fill", label)
		}
		if paints := activeTicketRowRulePaints(w, row.Shape); len(paints) != 0 {
			t.Fatalf("%s: ticket row should not paint active-row rules, got commands %v", label, paints)
		}
	}
	state.showWorkPage = false
	assertRowNotActive(t, "left work page")

	// A Quick Request page overrides the ticket work page display even though
	// the previous ticket work state remains active; the highlight must not leak.
	state.showWorkPage = true
	state.activeQuickRequestID = "qr-1"
	assertRowNotActive(t, "Quick Request page")
}

func TestActiveTicketRowBordersClipAndScrollWithRow(t *testing.T) {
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
	listIDs := w.ResolveID("recent-tickets")
	if len(listIDs) == 0 {
		t.Fatalf("recent-tickets missing: %v", w.EffectiveIDs())
	}
	if overflow, ok := w.ScrollOverflowY(listIDs[0]); !ok || overflow < 200 {
		t.Fatalf("test list should overflow by at least 200px, got overflow=%.1f ok=%v", overflow, ok)
	}

	shapes := func(t *testing.T) (list, row *gui.Layout, top, bottom *gui.Shape) {
		t.Helper()
		layout := w.TestRender(nil)
		list = mustLayoutNode(t, w, layout, "recent-tickets")
		row = mustLayoutNode(t, w, layout, stableWidgetID("recent-ticket", "alpha-id\x00ticket.md"))
		top, bottom, _ = activeTicketRowBorderShapes(t, row)
		return list, row, top, bottom
	}
	checkAtRow := func(t *testing.T, row *gui.Layout, top, bottom *gui.Shape) {
		t.Helper()
		if !activeTicketRowApprox(top.Y, row.Shape.Y) || !activeTicketRowApprox(bottom.Y, row.Shape.Y+row.Shape.Height-1) {
			t.Fatalf("active-row rules should stay on the row's own edges: row y=%.1f..%.1f top=%.1f bottom=%.1f",
				row.Shape.Y, row.Shape.Y+row.Shape.Height, top.Y, bottom.Y)
		}
		if !activeTicketRowApprox(top.X, row.Shape.X) || !activeTicketRowApprox(top.Width, row.Shape.Width) ||
			!activeTicketRowApprox(bottom.X, row.Shape.X) || !activeTicketRowApprox(bottom.Width, row.Shape.Width) {
			t.Fatalf("active-row rules should span the row width %.1f..%.1f: top=%.1f..%.1f bottom=%.1f..%.1f",
				row.Shape.X, row.Shape.X+row.Shape.Width, top.X, top.X+top.Width, bottom.X, bottom.X+bottom.Width)
		}
	}

	list, row, top, bottom := shapes(t)
	checkAtRow(t, row, top, bottom)

	// Scroll down so the first active row is partially clipped by the list
	// viewport at the top. The rules stay attached to the row and move with it.
	w.ScrollVerticalTo(listIDs[0], -50)
	list, row, top, bottom = shapes(t)
	if top.Y >= list.Shape.Y {
		t.Fatalf("expected active-row top rule clipped above list viewport: ruleY=%.1f listTop=%.1f", top.Y, list.Shape.Y)
	}
	if bottom.Y <= list.Shape.Y || bottom.Y >= list.Shape.Y+list.Shape.Height {
		t.Fatalf("expected active-row bottom rule inside list viewport: ruleY=%.1f list=%.1f..%.1f",
			bottom.Y, list.Shape.Y, list.Shape.Y+list.Shape.Height)
	}
	checkAtRow(t, row, top, bottom)

	// Scrolling the row fully above the viewport leaves both rules outside the
	// visible list band; the scroll container clips the row and its rules.
	w.ScrollVerticalTo(listIDs[0], -200)
	list, row, top, bottom = shapes(t)
	if row.Shape.Y+row.Shape.Height > list.Shape.Y {
		t.Fatalf("expected active row fully above list viewport: row y=%.1f..%.1f list top=%.1f",
			row.Shape.Y, row.Shape.Y+row.Shape.Height, list.Shape.Y)
	}
	for _, rule := range []*gui.Shape{top, bottom} {
		if testBoundsOverlap(rule.X, rule.Y, rule.Width, rule.Height,
			list.Shape.X, list.Shape.Y, list.Shape.Width, list.Shape.Height) {
			t.Fatalf("scrolled-out active-row rule should be outside visible list band: rule y=%.1f..%.1f list=%.1f..%.1f",
				rule.Y, rule.Y+rule.Height, list.Shape.Y, list.Shape.Y+list.Shape.Height)
		}
	}
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gui.RenderRect && cmd.Color.Eq(torOSNavRowBorder) &&
			testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H,
				list.Shape.X, list.Shape.Y, list.Shape.Width, list.Shape.Height) {
			t.Fatalf("scrolled-out active-row rule should not paint in visible list band: %+v", cmd)
		}
	}

	// Returning to the top restores the full row rules.
	w.ScrollVerticalTo(listIDs[0], 0)
	list, row, top, bottom = shapes(t)
	checkAtRow(t, row, top, bottom)
}

func TestActiveTicketRowBordersStayClearOfScrollbar(t *testing.T) {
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
	layout := w.TestRender(nil)

	list := mustLayoutNode(t, w, layout, "recent-tickets")
	pane := mustLayoutNode(t, w, layout, "ticket-sidebar-tickets")
	button := mustLayoutNode(t, w, layout, stableWidgetID("recent-ticket", "alpha-id\x00ticket.md"))
	top, bottom, _ := activeTicketRowBorderShapes(t, button)
	if len(list.Children) < 2 || list.Children[1].Shape == nil {
		t.Fatal("ticket list scrollbar bar missing with overflowing rows")
	}
	bar := list.Children[1].Shape
	if bar.Width != torOSScrollbarSize {
		t.Fatalf("ticket list scrollbar width = %.1f, want %.1f", bar.Width, torOSScrollbarSize)
	}
	row := button.Shape
	// The scrollbar sits flush against both the list's trailing edge and the
	// pane's inner right edge (before the pane's 2px border).
	if !activeTicketRowApprox(bar.X+bar.Width, list.Shape.X+list.Shape.Width) {
		t.Fatalf("ticket list scrollbar right=%.1f is not flush with list right=%.1f",
			bar.X+bar.Width, list.Shape.X+list.Shape.Width)
	}
	if !activeTicketRowApprox(bar.X+bar.Width, pane.Shape.X+pane.Shape.Width-pane.Shape.SizeBorder) {
		t.Fatalf("ticket list scrollbar right=%.1f is not flush with pane inner right=%.1f",
			bar.X+bar.Width, pane.Shape.X+pane.Shape.Width-pane.Shape.SizeBorder)
	}
	// The active row and its top/bottom rules end at the list/scrollbar edge;
	// nothing extends past the scrollbar into the pane border or workbench.
	for _, shape := range []*gui.Shape{row, top, bottom} {
		if shape.X+shape.Width > bar.X+bar.Width+activeTicketRowEpsilon {
			t.Fatalf("active-row rect ends at %.1f, past scrollbar right %.1f", shape.X+shape.Width, bar.X+bar.Width)
		}
	}
	if !activeTicketRowApprox(top.Width, row.Width) || !activeTicketRowApprox(bottom.Width, row.Width) {
		t.Fatalf("active-row rules should span the row width %.1f: top=%.1f bottom=%.1f",
			row.Width, top.Width, bottom.Width)
	}
	// Scrollbar hardware paints after the row fill and its rules, so the
	// scrollbar stays fully visible over the row's trailing edge.
	rulePaints := activeTicketRowRulePaints(w, row)
	if len(rulePaints) != 2 {
		t.Fatalf("active ticket row should paint exactly two 1px black rules, got %d commands: %v", len(rulePaints), rulePaints)
	}
	maxRuleIndex := max(rulePaints[0], rulePaints[1])
	scrollbarPaint := -1
	for i, cmd := range w.Renderers() {
		if i <= maxRuleIndex {
			continue
		}
		if cmd.X+cmd.W <= bar.X+0.05 || cmd.X >= bar.X+bar.Width-0.05 {
			continue
		}
		if cmd.Y >= row.Y+row.Height || cmd.Y+cmd.H <= row.Y {
			continue
		}
		isHardware := cmd.Kind == gui.RenderRect && (cmd.Color.Eq(torOSScrollGroove) ||
			cmd.Color.Eq(torOSScrollThumb) || cmd.Color.Eq(torOSScrollThumbBorder) || cmd.Color.Eq(torOSScrollThumbLine))
		isThumbShadow := cmd.Kind == gui.RenderShadow && cmd.Color.Eq(torOSScrollThumbShadow.Color)
		if isHardware || isThumbShadow {
			scrollbarPaint = i
			break
		}
	}
	if scrollbarPaint < 0 {
		t.Fatal("scrollbar hardware must paint after the active-row rules in the active row band")
	}
	for _, id := range []string{"ticket-sidebar-active-tab-connector", "ticket-sidebar-active-tab", "ticket-sidebar-active-tab-scrollbar-cover"} {
		if ids := w.ResolveID(id); len(ids) != 0 {
			t.Fatalf("rejected shell decoration %q should be gone: %v", id, ids)
		}
	}
}

func TestNavigationRailBorderStaysFullyVisibleAcrossPages(t *testing.T) {
	state := ticketSidebarTestState(t)
	ticketSidebarActiveWorkState(state, "alpha-id", "Alpha", "ticket.md", "Alpha ticket")
	w := navigationTestWindow(t, state)

	checkRail := func(t *testing.T, label string, layout *gui.Layout) {
		t.Helper()
		rail := mustLayoutNode(t, w, layout, "app-navigation-rail")
		railRight := rail.Shape.X + rail.Shape.Width
		shadowWidth := torOSNavRailShadow.OffsetX
		hasShadow := false
		for _, cmd := range w.Renderers() {
			if cmd.Kind == gui.RenderShadow && cmd.Color.Eq(torOSNavRailShadow.Color) &&
				cmd.OffsetX == torOSNavRailShadow.OffsetX && cmd.OffsetY == torOSNavRailShadow.OffsetY &&
				cmd.X == rail.Shape.X && cmd.Y == rail.Shape.Y &&
				cmd.W == rail.Shape.Width && cmd.H == rail.Shape.Height {
				hasShadow = true
			}
		}
		if !hasShadow {
			t.Fatalf("%s: navigation rail 3px black right shadow missing", label)
		}
		for _, id := range []string{"ticket-sidebar", "ticket-sidebar-controls", "ticket-sidebar-tickets", "quick-requests-rail", "app-notice"} {
			if ids := w.ResolveID(id); len(ids) != 0 {
				node, found := layout.FindByID(ids[0])
				if found && node.Shape != nil && node.Shape.X < railRight+shadowWidth-activeTicketRowEpsilon {
					t.Fatalf("%s: %s x=%.1f overlaps the rail border band ending at %.1f",
						label, id, node.Shape.X, railRight+shadowWidth)
				}
			}
		}
		shadowLeft := railRight
		shadowRight := railRight + shadowWidth
		for i, cmd := range w.Renderers() {
			switch cmd.Kind {
			case gui.RenderRect, gui.RenderStrokeRect, gui.RenderGradient, gui.RenderGradientBorder:
			default:
				continue
			}
			if cmd.Color.A < 200 {
				continue
			}
			if cmd.X+cmd.W <= shadowLeft+0.01 || cmd.X >= shadowRight-0.01 {
				continue
			}
			t.Fatalf("%s: render command %d (%+v) paints over the navigation rail shadow band %.1f..%.1f",
				label, i, cmd, shadowLeft, shadowRight)
		}
	}

	for _, tc := range []struct {
		label string
		apply func()
	}{
		{"ticket work page", func() {}},
		{"tickets destination", func() {
			state.showWorkPage = false
			state.showTicketsDestination = true
		}},
		{"workspaces destination", func() {
			state.showTicketsDestination = false
			state.showWorkspaces = true
		}},
		{"pull requests destination", func() {
			state.showWorkspaces = false
			state.showPullRequests = true
		}},
		{"ports settings section", func() {
			state.showPullRequests = false
			state.showSettings = true
			state.settingsSection = settingsSectionPorts
		}},
		{"repositories settings section", func() {
			state.showSettings = true
			state.settingsSection = settingsSectionRepositories
		}},
		{"quick requests destination", func() {
			state.showSettings = false
			state.settingsSection = ""
			state.showQuickRequests = true
		}},
	} {
		t.Run(tc.label, func(t *testing.T) {
			tc.apply()
			checkRail(t, tc.label, w.TestRender(nil))
		})
	}
	t.Run("ticket work page with notice banner", func(t *testing.T) {
		state.showQuickRequests = false
		state.showWorkPage = true
		state.activeQuickRequestID = ""
		state.displayPreferenceNotice = "Couldn't load display preferences"
		layout := w.TestRender(nil)
		banner := mustLayoutNode(t, w, layout, "app-notice")
		rail := mustLayoutNode(t, w, layout, "app-navigation-rail")
		railRight := rail.Shape.X + rail.Shape.Width
		if banner.Shape.X < railRight+torOSNavRailShadow.OffsetX-activeTicketRowEpsilon {
			t.Fatalf("notice banner x=%.1f overlaps rail border band ending at %.1f",
				banner.Shape.X, railRight+torOSNavRailShadow.OffsetX)
		}
		checkRail(t, "ticket work page with notice banner", layout)
	})
}

func TestCollapsedTicketSidebarGutterUsesFlatToggle(t *testing.T) {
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
	if !gutter.Shape.Color.Eq(torOSSidebar) {
		t.Fatalf("collapsed gutter fill = %+v, want warm-grey sidebar %+v", gutter.Shape.Color, torOSSidebar)
	}
	if toggle.Shape.SizeBorder != 0 || toggle.Shape.ColorBorder.A != 0 {
		t.Fatalf("collapsed toggle should be flat with no perimeter border: %.1f/%+v",
			toggle.Shape.SizeBorder, toggle.Shape.ColorBorder)
	}
	if toggle.Shape.Width != 24 || toggle.Shape.Height != 24 {
		t.Fatalf("collapsed toggle size = %.1fx%.1f, want centered 24x24", toggle.Shape.Width, toggle.Shape.Height)
	}
	const eps float32 = 0.05
	gutterRight := gutter.Shape.X + gutter.Shape.Width
	if toggle.Shape.X < gutter.Shape.X-eps || toggle.Shape.X+toggle.Shape.Width > gutterRight+eps {
		t.Fatalf("collapsed toggle x=%.1f width=%.1f does not fit gutter x=%.1f width=%.1f",
			toggle.Shape.X, toggle.Shape.Width, gutter.Shape.X, gutter.Shape.Width)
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
	if hasShadow {
		t.Fatal("collapsed toggle should not paint a raised outset shadow")
	}
	sidebarCollapseAssertChevron(t, toggle, "right", "collapsed ticket sidebar gutter")
	// The collapsed gutter has no active row, so no active-row rules render.
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gui.RenderRect && cmd.Color.Eq(torOSNavRowBorder) {
			t.Fatalf("collapsed gutter should not paint active-row border rules: %+v", cmd)
		}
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
	if !controls.Shape.Color.Eq(torOSSidebar) {
		t.Fatalf("Active Sessions strip fill = %+v, want warm-grey sidebar %+v", controls.Shape.Color, torOSSidebar)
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
	if toggle.Shape.SizeBorder != 0 || toggle.Shape.ColorBorder.A != 0 {
		t.Fatalf("collapse toggle should be flat with no perimeter border: border=%.1f color=%+v",
			toggle.Shape.SizeBorder, toggle.Shape.ColorBorder)
	}
	if toggle.Shape.Width != 24 || toggle.Shape.Height != 24 {
		t.Fatalf("collapse toggle size = %.1fx%.1f, want 24x24", toggle.Shape.Width, toggle.Shape.Height)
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
	if hasToggleShadow {
		t.Fatal("collapse toggle should not paint a raised outset shadow")
	}
	sidebarCollapseAssertChevron(t, toggle, "left", "expanded ticket sidebar")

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
