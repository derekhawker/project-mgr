package ui

import (
	"path/filepath"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func layoutByExactText(layout *gui.Layout, text string) *gui.Layout {
	if layout == nil {
		return nil
	}
	if layout.Shape != nil && layout.Shape.TC != nil && layout.Shape.TC.Text == text {
		return layout
	}
	for index := range layout.Children {
		if found := layoutByExactText(&layout.Children[index], text); found != nil {
			return found
		}
	}
	return nil
}

func TestPageHeadingAccentFollowsDestinationNotTitleText(t *testing.T) {
	cases := []struct {
		name        string
		destination string
		title       string
		want        appAccent
	}{
		{"tickets", destinationTickets, "Quick requests triage", appAccentBlue},
		{"workspaces", destinationWorkspaces, "Fix pull request flow", appAccentGreen},
		{"quick requests", destinationQuickRequests, "Workspace report", appAccentOchre},
		{"pull requests", destinationPullRequests, "Ports of call", appAccentLavender},
		{"ports", destinationPorts, "Repositories and tickets", appAccentCyan},
		{"repositories", destinationRepositories, "Quick request ports", appAccentPurple},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := gui.NewTestWindow(t, gui.WindowCfg{
				Width: 480, Height: 220,
				OnInit: func(w *gui.Window) {
					w.SetView(func(*gui.Window) gui.View {
						return pageLayout(tc.destination, tc.title, nil, gui.Column(gui.ContainerCfg{Sizing: gui.FillFill}))
					})
				},
			})
			layout := w.TestRender(nil)
			heading := findChangeReviewTestLayout(layout, "page-heading")
			if heading == nil || heading.Parent == nil || len(heading.Parent.Children) < 2 {
				t.Fatalf("page heading tabs missing for %s: %+v", tc.name, heading)
			}
			if &heading.Parent.Children[0] != heading {
				t.Fatalf("%s page heading should start with the breadcrumb tabs, not a far-left marker", tc.name)
			}
			if padding := heading.Parent.Shape.Padding; padding.Top != 0 {
				t.Fatalf("%s heading masthead should have no top padding, got %+v", tc.name, padding)
			}
			if bg := heading.Parent.Shape.Color; bg.A != 0 {
				t.Fatalf("%s heading masthead should stay flat page grey without background band, got %+v",
					tc.name, bg)
			}
			if _, iconColor := pageBreadcrumbIcon(gui.BreadcrumbItemCfg{ID: "title", Label: tc.title}, tc.destination, true); !iconColor.Eq(tc.want.Fill) {
				t.Fatalf("%s selected breadcrumb icon color = %+v, want destination accent %+v", tc.name, iconColor, tc.want.Fill)
			}
			titleNode := layoutByExactText(layout, tc.title)
			if titleNode == nil || titleNode.Shape == nil || titleNode.Shape.TC == nil || titleNode.Shape.TC.TextStyle == nil {
				t.Fatalf("%s heading title text missing: %+v", tc.name, titleNode)
			}
			if !titleNode.Shape.TC.TextStyle.Color.Eq(torOSText) {
				t.Fatalf("%s heading title color = %+v, want standard dark text %+v",
					tc.name, titleNode.Shape.TC.TextStyle.Color, torOSText)
			}
			if titleNode.Shape.TC.TextStyle.Color.Eq(tc.want.Fill) {
				t.Fatalf("%s heading title color = %+v, must not reuse destination accent %+v",
					tc.name, titleNode.Shape.TC.TextStyle.Color, tc.want.Fill)
			}
		})
	}
}

func TestTicketsPageHeadingSpansAboveSidebarAndContent(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	sidebarIDs := w.ResolveID("ticket-sidebar")
	if len(sidebarIDs) == 0 {
		t.Fatalf("ticket sidebar missing: %v", w.EffectiveIDs())
	}
	sidebar, ok := layout.FindByID(sidebarIDs[0])
	if !ok || sidebar.Shape == nil {
		t.Fatal("ticket sidebar layout missing")
	}
	heading := findChangeReviewTestLayout(layout, "page-heading")
	if heading == nil || heading.Shape == nil || heading.Parent == nil || heading.Parent.Shape == nil {
		t.Fatal("Tickets page heading missing")
	}
	masthead := heading.Parent.Shape
	if heading.Shape.Y >= sidebar.Shape.Y || masthead.Y >= sidebar.Shape.Y {
		t.Fatalf("Tickets heading should sit above the sidebar: headingY=%.1f mastheadY=%.1f sidebarY=%.1f",
			heading.Shape.Y, masthead.Y, sidebar.Shape.Y)
	}
	if heading.Shape.X >= sidebar.Shape.X+sidebar.Shape.Width {
		t.Fatalf("Tickets heading should start over the sidebar region: headingX=%.1f sidebarRight=%.1f",
			heading.Shape.X, sidebar.Shape.X+sidebar.Shape.Width)
	}
	if masthead.Width <= sidebar.Shape.Width+100 || masthead.X+masthead.Width <= sidebar.Shape.X+sidebar.Shape.Width+100 {
		t.Fatalf("Tickets masthead should span across the sidebar and right-side content: x=%.1f width=%.1f sidebarRight=%.1f",
			masthead.X, masthead.Width, sidebar.Shape.X+sidebar.Shape.Width)
	}
}

func TestNavigationRailActiveItemUsesNeutralSelection(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	navigationTestClick(t, w, "nav-workspaces")
	layout := w.TestRender(nil)
	ids := w.ResolveID("nav-workspaces")
	if len(ids) == 0 {
		t.Fatalf("Workspaces nav item missing: %v", w.EffectiveIDs())
	}
	item, ok := layout.FindByID(ids[0])
	if !ok || item.Shape == nil {
		t.Fatal("Workspaces nav item layout missing")
	}
	if !item.Shape.Color.Eq(torOSSelectionFill) {
		t.Fatalf("active Workspaces nav fill = %+v, want neutral selection fill %+v", item.Shape.Color, torOSSelectionFill)
	}
	if item.Shape.SizeBorder != torOSDividerWidth || item.Shape.Radius != appButtonCornerRadius {
		t.Fatalf("active Workspaces nav chrome = edge %g radius %g, want uniformly %gpx selected border and radius %g",
			item.Shape.SizeBorder, item.Shape.Radius, torOSDividerWidth, appButtonCornerRadius)
	}
	if !item.Shape.ColorBorder.Eq(torOSAccent) {
		t.Fatalf("active Workspaces nav border = %+v, want dark selected-state border %+v", item.Shape.ColorBorder, torOSAccent)
	}
}

func TestApplicationRailUsesNeutralRailWithSidebarPanes(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	railIDs := w.ResolveID("app-navigation-rail")
	sidebarIDs := w.ResolveID("ticket-sidebar")
	if len(railIDs) == 0 || len(sidebarIDs) == 0 {
		t.Fatalf("rail/sidebar missing: rail=%v sidebar=%v", railIDs, sidebarIDs)
	}
	rail, ok := layout.FindByID(railIDs[0])
	if !ok || rail.Shape == nil {
		t.Fatal("rail layout missing")
	}
	sidebar, ok := layout.FindByID(sidebarIDs[0])
	if !ok || sidebar.Shape == nil {
		t.Fatal("ticket sidebar layout missing")
	}
	if !rail.Shape.Color.Eq(torOSNavPanel) {
		t.Fatalf("rail fill = %+v, want TorOS light-grey navigation rail %+v", rail.Shape.Color, torOSNavPanel)
	}
	if !sidebar.Shape.Color.Eq(torOSSidebarSeam) {
		t.Fatalf("ticket sidebar fill = %+v, want darker-grey sidebar seam %+v", sidebar.Shape.Color, torOSSidebarSeam)
	}
	if padding := sidebar.Shape.Padding; padding.Top != 0 || padding.Right != 0 ||
		padding.Bottom != 0 || padding.Left != 0 {
		t.Fatalf("ticket sidebar outer column should have no extra inset beyond its panels: padding=%+v", padding)
	}
	if sidebar.Shape.Width != 280 {
		t.Fatalf("ticket sidebar width = %v, want 280", sidebar.Shape.Width)
	}
	if !torOSSidebar.Eq(gui.Hex(0xC2C2BC)) {
		t.Fatalf("sidebar token = %+v, want darker warm grey #C2C2BC", torOSSidebar)
	}
	if rail.Shape.ColorBorder.A != 0 || sidebar.Shape.ColorBorder.A != 0 {
		t.Fatalf("rail/sidebar should separate by stacked grey fill, not dark border: rail=%+v sidebar=%+v",
			rail.Shape.ColorBorder, sidebar.Shape.ColorBorder)
	}
	for _, id := range []string{"quick-requests-rail", "ticket-sidebar-tickets"} {
		panelIDs := w.ResolveID(id)
		if len(panelIDs) == 0 {
			t.Fatalf("%s panel missing: %v", id, w.EffectiveIDs())
		}
		panel, ok := layout.FindByID(panelIDs[0])
		if !ok || panel.Shape == nil {
			t.Fatalf("%s panel layout missing", id)
		}
		if !panel.Shape.Color.Eq(torOSSidebar) {
			t.Fatalf("%s fill = %+v, want light-grey sidebar %+v", id, panel.Shape.Color, torOSSidebar)
		}
		if padding := panel.Shape.Padding; padding.Top != 0 || padding.Right != 0 ||
			padding.Bottom != 0 || padding.Left != 0 {
			t.Fatalf("%s should be a full-bleed pane wrapper with zero outer padding: padding=%+v", id, padding)
		}
		if panel.Shape.X != sidebar.Shape.X || panel.Shape.Width != sidebar.Shape.Width {
			t.Fatalf("%s should align flush with the sidebar column: panel x=%.1f w=%.1f column x=%.1f w=%.1f",
				id, panel.Shape.X, panel.Shape.Width, sidebar.Shape.X, sidebar.Shape.Width)
		}
		if panel.Shape.SizeBorder != torOSDividerWidth || !panel.Shape.ColorBorder.Eq(torOSSidebarSeam) {
			t.Fatalf("%s should carry the 2px dark seam border, not a light outline: width=%g border=%+v",
				id, panel.Shape.SizeBorder, panel.Shape.ColorBorder)
		}
	}
}

func TestWorkspacesPageUsesGreyFramedPane(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	navigationTestClick(t, w, "nav-workspaces")
	layout := w.TestRender(nil)
	ids := w.ResolveID("workspaces-page")
	if len(ids) == 0 {
		t.Fatalf("workspaces page missing: %v", w.EffectiveIDs())
	}
	page, ok := layout.FindByID(ids[0])
	if !ok || page.Shape == nil {
		t.Fatal("workspaces page layout missing")
	}
	if !page.Shape.Color.Eq(torOSPage) {
		t.Fatalf("workspaces page fill = %+v, want light-grey page %+v", page.Shape.Color, torOSPage)
	}
	if page.Shape.SizeBorder != torOSDividerWidth || !page.Shape.ColorBorder.Eq(torOSDivider) {
		t.Fatalf("workspaces page should carry the shared 2px light-grey border: width=%g border=%+v",
			page.Shape.SizeBorder, page.Shape.ColorBorder)
	}
}

func TestLongWorkspaceNamesWrapWithoutHorizontalOverflow(t *testing.T) {
	longName := "A very long Workspace name that needs to wrap across multiple lines without pushing the row past the window edge"
	for _, width := range []int{820, 1240} {
		root := t.TempDir()
		featureWriteFile(t, filepath.Join(root, "alpha", "ticket.md"),
			"---\ntitle: Alpha ticket\nstatus: draft\n---\nBody\n")
		ws := workspace{ID: "long-id", Name: longName, Slug: "alpha"}
		state := &appState{
			ticketRoot: root,
			workspaces: []workspace{ws},
			recent: recentState{loaded: true, entries: []recentTicketEntry{{
				Workspace: ws,
				Ticket:    ticket{Name: "ticket.md", Title: "Alpha ticket", Status: "draft"},
			}}},
		}
		w := gui.NewTestWindow(t, gui.WindowCfg{
			State: state, Width: width, Height: 820,
			OnInit: func(w *gui.Window) { w.SetView(ticketView) },
		})
		w.SetSvgParser(featureSVGParser{})
		check := func(page string, requireWrap bool) {
			t.Helper()
			layout := w.TestRender(nil)
			ids := w.ResolveID("workspace-long-id")
			if len(ids) == 0 {
				t.Fatalf("width %d %s: workspace button missing: %v", width, page, w.EffectiveIDs())
			}
			button, ok := layout.FindByID(ids[0])
			if !ok || button == nil || button.Shape == nil {
				t.Fatalf("width %d %s: workspace button layout missing", width, page)
			}
			text := layoutByExactText(layout, longName)
			if text == nil || text.Shape == nil {
				t.Fatalf("width %d %s: workspace name text missing", width, page)
			}
			buttonShape, textShape := button.Shape, text.Shape
			if buttonShape.X < 0 || buttonShape.X+buttonShape.Width > float32(width)+0.01 {
				t.Fatalf("width %d %s: workspace button overflows horizontally: x=%.1f width=%.1f",
					width, page, buttonShape.X, buttonShape.Width)
			}
			if textShape.X < buttonShape.X || textShape.X+textShape.Width > buttonShape.X+buttonShape.Width+0.01 {
				t.Fatalf("width %d %s: workspace name overflows its button: text x=%.1f width=%.1f button x=%.1f width=%.1f",
					width, page, textShape.X, textShape.Width, buttonShape.X, buttonShape.Width)
			}
			if requireWrap && textShape.Height <= 20 {
				t.Fatalf("width %d %s: long workspace name did not wrap: height=%.1f", width, page, textShape.Height)
			}
		}

		state.showWorkspaces = true
		check("workspaces page", width == 820)
	}
}

func TestFocusedSelectedNavigationItemStaysFlatWithFocusGlow(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	ids := w.ResolveID("nav-tickets")
	if len(ids) == 0 {
		t.Fatalf("Tickets nav item missing: %v", w.EffectiveIDs())
	}
	if err := w.TestFocus(ids[0]); err != nil {
		t.Fatalf("focus Tickets nav item: %v", err)
	}
	layout := w.TestRender(nil)
	item, ok := layout.FindByID(ids[0])
	if !ok || item.Shape == nil {
		t.Fatal("Tickets nav item layout missing")
	}
	if !item.Shape.Color.Eq(torOSSelectionFill) {
		t.Fatalf("focused selected nav fill = %+v, want flat neutral selection %+v",
			item.Shape.Color, torOSSelectionFill)
	}
	hasGlow := false
	for _, cmd := range w.Renderers() {
		if testBoundsOverlap(cmd.X, cmd.Y, cmd.W, cmd.H, item.Shape.X, item.Shape.Y, item.Shape.Width, item.Shape.Height) {
			switch {
			case cmd.Kind == gui.RenderStrokeRect && cmd.Color.Eq(gui.White) && cmd.Thickness > 0:
				t.Fatalf("focused selected nav item painted a white inset focus border: %+v", cmd)
			case cmd.Kind == gui.RenderShadow && cmd.Color.Eq(appButtonShadow.Color):
				t.Fatalf("selected nav item painted an action elevation shadow: %+v", cmd)
			case cmd.Kind == gui.RenderShadow && cmd.Color.Eq(torOSAccent):
				hasGlow = true
			}
		}
	}
	if !hasGlow {
		t.Fatal("focused selected nav item should keep the outside focus glow")
	}
}
