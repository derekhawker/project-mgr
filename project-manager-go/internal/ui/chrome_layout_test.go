package ui

import (
	"path/filepath"
	"strings"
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

func layoutByResourceContaining(layout *gui.Layout, text string) *gui.Layout {
	if layout == nil {
		return nil
	}
	if layout.Shape != nil && strings.Contains(layout.Shape.Resource, text) {
		return layout
	}
	for index := range layout.Children {
		if found := layoutByResourceContaining(&layout.Children[index], text); found != nil {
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
			bar := heading.Parent.Shape
			if !bar.Color.Eq(torOSPage) {
				t.Fatalf("%s heading bar fill = %+v, want light-grey torOSPage %+v",
					tc.name, bar.Color, torOSPage)
			}
			if bar.SizeBorder != 0 || bar.ColorBorder.A != 0 {
				t.Fatalf("%s heading bar should be borderless: border=%.1f %+v",
					tc.name, bar.SizeBorder, bar.ColorBorder)
			}
			if bar.Radius != appButtonCornerRadius {
				t.Fatalf("%s heading bar radius = %.1f, want flat %gpx", tc.name, bar.Radius, appButtonCornerRadius)
			}
			if bar.Height != appSegmentedControlHeight {
				t.Fatalf("%s heading bar height = %.1f, want switcher height %.1f",
					tc.name, bar.Height, appSegmentedControlHeight)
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

func TestTicketsPageHeadingSitsRightOfPersistentSidebar(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	sidebar := secondSidebarTestNode(t, layout, w, "ticket-sidebar")
	heading := findChangeReviewTestLayout(layout, "page-heading")
	if heading == nil || heading.Shape == nil || heading.Parent == nil || heading.Parent.Shape == nil {
		t.Fatal("Tickets page heading missing")
	}
	masthead := heading.Parent.Shape
	sidebarRight := sidebar.Shape.X + sidebar.Shape.Width
	if heading.Shape.X < sidebarRight-0.5 || masthead.X < sidebarRight-0.5 {
		t.Fatalf("Tickets heading should sit right of the sidebar: headingX=%.1f mastheadX=%.1f sidebarRight=%.1f",
			heading.Shape.X, masthead.X, sidebarRight)
	}
	if masthead.Width <= 0 || masthead.X+masthead.Width > 1100.5 {
		t.Fatalf("Tickets masthead should fit inside the right content column: x=%.1f width=%.1f",
			masthead.X, masthead.Width)
	}
}

func TestSidebarBottomDestinationUsesDefaultButtonVariantAndSelection(t *testing.T) {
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
	if !item.Shape.Color.Eq(torOSControlWhite) {
		t.Fatalf("active Workspaces nav fill = %+v, want default white button face %+v", item.Shape.Color, torOSControlWhite)
	}
	if item.Shape.SizeBorder != torOSDividerWidth || item.Shape.Radius != appButtonCornerRadius {
		t.Fatalf("active Workspaces nav chrome = edge %g radius %g, want uniformly %gpx selected border and radius %g",
			item.Shape.SizeBorder, item.Shape.Radius, torOSDividerWidth, appButtonCornerRadius)
	}
	if !item.Shape.ColorBorder.Eq(torOSAccent) {
		t.Fatalf("active Workspaces nav border = %+v, want dark selected-state border %+v", item.Shape.ColorBorder, torOSAccent)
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
			text := layoutByExactText(button, longName)
			if text == nil || text.Shape == nil {
				t.Fatalf("width %d %s: workspace name text missing from workspace button", width, page)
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

func TestSidebarBottomDestinationsUseDefaultVariantAndSettingsIsIconOnly(t *testing.T) {
	t.Run("unselected", func(t *testing.T) {
		state := navigationTestState(t)
		state.quickRequests.loaded = true
		state.repositoryState.loaded = true
		state.model = modelState{loaded: true, catalog: settingsTestCatalog()}
		w := navigationTestWindow(t, state)
		layout := w.TestRender(nil)
		for _, id := range []string{"nav-workspaces", "nav-ports", "nav-repositories", "nav-settings"} {
			node := navigationTestNode(t, layout, w, id)
			if !node.Shape.Color.Eq(torOSControlWhite) {
				t.Fatalf("%s resting fill = %+v, want default white button face %+v", id, node.Shape.Color, torOSControlWhite)
			}
			if node.Shape.A11YState&gui.AccessStateSelected != 0 {
				t.Fatalf("%s should not be selected on the default Tickets destination", id)
			}
		}
		settings := navigationTestNode(t, layout, w, "nav-settings")
		if settings.Shape.A11YRole != gui.AccessRoleButton {
			t.Fatalf("Settings destination role = %v, want button", settings.Shape.A11YRole)
		}
		if layoutByExactText(settings, "Settings") != nil {
			t.Fatal("Settings destination should show no visible text label")
		}
		gear := layoutByResourceContaining(settings, "M8 5.3a2.7")
		if gear == nil {
			t.Fatal("Settings destination should show the gear glyph")
		}
		if !gear.Shape.Color.Eq(torOSSidebarInk) {
			t.Fatalf("Settings gear icon color = %+v, want black ink %+v", gear.Shape.Color, torOSSidebarInk)
		}
		if settings.Shape.Width != sidebarDestinationCompactHeight || settings.Shape.Width != settings.Shape.Height {
			t.Fatalf("Settings icon-only destination size = %.1fx%.1f, want square %.1f matching the gear control",
				settings.Shape.Width, settings.Shape.Height, sidebarDestinationCompactHeight)
		}
		ports := navigationTestNode(t, layout, w, "nav-ports")
		repositories := navigationTestNode(t, layout, w, "nav-repositories")
		if settings.Shape.Width >= ports.Shape.Width || settings.Shape.Width >= repositories.Shape.Width {
			t.Fatalf("Settings icon-only width %.1f should be smaller than labeled Ports/Repos widths %.1f/%.1f",
				settings.Shape.Width, ports.Shape.Width, repositories.Shape.Width)
		}
		buttonCenterX := settings.Shape.X + settings.Shape.Width/2
		gearCenterX := gear.Shape.X + gear.Shape.Width/2
		if diff := buttonCenterX - gearCenterX; diff < -1 || diff > 1 {
			t.Fatalf("Settings gear center x=%.1f should center in the compact slot x=%.1f (diff=%.1f)",
				gearCenterX, buttonCenterX, diff)
		}
		if dest, ok := findNavigationDestination(destinationSettings); !ok || dest.Label != "Settings" {
			t.Fatalf("Settings destination accessible label = %q (found=%v), want Settings", dest.Label, ok)
		}

		// The default button variant keeps its white raised face and standard
		// hover/press palette on both rows.
		rest := ports.Shape.Color
		x, y := ports.Shape.X+ports.Shape.Width/2, ports.Shape.Y+ports.Shape.Height/2
		w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: x, MouseY: y})
		hover := navigationTestNode(t, w.TestRender(nil), w, "nav-ports").Shape.Color
		if hover.Eq(rest) || !hover.Eq(torOSControlHover) {
			t.Fatalf("nav-ports hover fill = %+v, want default-button hover %+v over %+v", hover, torOSControlHover, rest)
		}
		w.EventFn(&gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
		pressed := navigationTestNode(t, w.TestRender(nil), w, "nav-ports").Shape.Color
		if pressed.Eq(hover) || pressed.Eq(rest) || !pressed.Eq(torOSActive) {
			t.Fatalf("nav-ports pressed fill = %+v, want default-button press %+v", pressed, torOSActive)
		}
		// Release outside the button cancels activation.
		w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: 1, MouseY: 1})
		w.TestRender(nil)
	})

	t.Run("selected", func(t *testing.T) {
		state := navigationTestState(t)
		state.showTicketsDestination = false
		state.showWorkspaces = true
		state.quickRequests.loaded = true
		state.repositoryState.loaded = true
		state.model = modelState{loaded: true, catalog: settingsTestCatalog()}
		w := navigationTestWindow(t, state)
		layout := w.TestRender(nil)
		selected := navigationTestNode(t, layout, w, "nav-workspaces")
		if !selected.Shape.Color.Eq(torOSControlWhite) {
			t.Fatalf("selected Workspaces fill = %+v, want default white button face %+v", selected.Shape.Color, torOSControlWhite)
		}
		if selected.Shape.SizeBorder != torOSDividerWidth || !selected.Shape.ColorBorder.Eq(torOSSelectionBorder) {
			t.Fatalf("selected Workspaces border = %g/%+v, want %gpx dark selection border %+v",
				selected.Shape.SizeBorder, selected.Shape.ColorBorder, torOSDividerWidth, torOSSelectionBorder)
		}
		x, y := selected.Shape.X+selected.Shape.Width/2, selected.Shape.Y+selected.Shape.Height/2
		w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: x, MouseY: y})
		hover := navigationTestNode(t, w.TestRender(nil), w, "nav-workspaces").Shape.Color
		if hover.Eq(torOSControlWhite) || !hover.Eq(torOSControlHover) {
			t.Fatalf("selected Workspaces hover fill = %+v, want default-button hover %+v", hover, torOSControlHover)
		}
		w.EventFn(&gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: x, MouseY: y})
		pressed := navigationTestNode(t, w.TestRender(nil), w, "nav-workspaces").Shape.Color
		if pressed.Eq(hover) || pressed.Eq(torOSControlWhite) || !pressed.Eq(torOSActive) {
			t.Fatalf("selected Workspaces pressed fill = %+v, want default-button press %+v", pressed, torOSActive)
		}
		w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: 1, MouseY: 1})
		w.TestRender(nil)
	})
}

func TestPageHeadingBarAlignsWithSidebarSwitcherAcrossPages(t *testing.T) {
	cases := []struct {
		name  string
		apply func(*appState)
	}{
		{"tickets", func(*appState) {}},
		{"workspaces", func(s *appState) {
			s.showTicketsDestination = false
			s.showWorkspaces = true
		}},
		{"workspace ticket browser", func(s *appState) {
			s.selectedWorkspace = "alpha-id"
			s.workspace = "Alpha"
		}},
		{"ticket work page", func(s *appState) {
			s.selectedWorkspace = "alpha-id"
			s.workspace = "Alpha"
			s.showWorkPage = true
			s.work = workbenchState{
				Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
				TicketName: "ticket.md", TicketTitle: "Alpha ticket",
				ActiveTab: "ticket", SessionID: "ses_alpha", generation: 1,
			}
			s.workTicket.loaded = true
		}},
		{"pull requests tab", func(s *appState) {
			s.showTicketsDestination = false
			s.showWorkspaces = true
			s.showPullRequests = true
			s.pullRequests = pullRequestsState{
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
		}},
		{"pull request review", func(s *appState) {
			s.showTicketsDestination = false
			s.showWorkspaces = true
			s.showPullRequests = true
			s.pullRequests = pullRequestsState{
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
				review: pullRequestReviewState{
					open: true,
					pr: pullRequestRow{
						Number: 12, Title: "Fix cursor flicker", State: "OPEN",
						BaseRefOid: "base", HeadRefOid: "head",
					},
					workspaceID: "alpha-id", repositoryID: "r1", generation: 1,
				},
			}
		}},
		{"settings models", func(s *appState) {
			s.showTicketsDestination = false
			s.showSettings = true
			s.settingsSection = settingsSectionModels
		}},
		{"settings ports", func(s *appState) {
			s.showTicketsDestination = false
			s.showSettings = true
			s.settingsSection = settingsSectionPorts
		}},
		{"settings repositories", func(s *appState) {
			s.showTicketsDestination = false
			s.showSettings = true
			s.settingsSection = settingsSectionRepositories
		}},
		{"quick requests", func(s *appState) {
			s.showTicketsDestination = false
			s.showQuickRequests = true
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := navigationTestState(t)
			state.quickRequests.loaded = true
			state.repositoryState.loaded = true
			state.model = modelState{loaded: true, catalog: settingsTestCatalog()}
			tc.apply(state)
			w := navigationTestWindow(t, state)
			layout := w.TestRender(nil)
			sidebar := navigationTestNode(t, layout, w, "ticket-sidebar")
			mode := navigationTestNode(t, layout, w, "sidebar-mode-control")
			heading := navigationTestNode(t, layout, w, "page-heading")
			if heading.Parent == nil || heading.Parent.Shape == nil {
				t.Fatalf("%s heading masthead missing", tc.name)
			}
			bar := heading.Parent
			if bar.Shape.ID != "" || bar.Parent == nil || bar.Parent.Shape == nil || bar.Parent.Shape.ID != "" {
				t.Fatalf("%s heading bar shell containers must stay ID-less for terminal safety", tc.name)
			}
			if !bar.Shape.Color.Eq(torOSPage) {
				t.Fatalf("%s heading bar fill = %+v, want torOSPage %+v", tc.name, bar.Shape.Color, torOSPage)
			}
			if bar.Shape.SizeBorder != 0 || bar.Shape.ColorBorder.A != 0 {
				t.Fatalf("%s heading bar should have no border: %g/%+v",
					tc.name, bar.Shape.SizeBorder, bar.Shape.ColorBorder)
			}
			if bar.Shape.Radius != appButtonCornerRadius {
				t.Fatalf("%s heading bar radius = %.1f, want %g", tc.name, bar.Shape.Radius, appButtonCornerRadius)
			}
			if bar.Shape.Height != appSegmentedControlHeight || mode.Shape.Height != appSegmentedControlHeight {
				t.Fatalf("%s heading/switcher heights = %.1f/%.1f, want shared %.1f",
					tc.name, bar.Shape.Height, mode.Shape.Height, appSegmentedControlHeight)
			}
			if bar.Shape.Y != mode.Shape.Y || bar.Shape.Y+bar.Shape.Height != mode.Shape.Y+mode.Shape.Height {
				t.Fatalf("%s heading bar y=%.1f bottom=%.1f should align with sidebar switcher y=%.1f bottom=%.1f",
					tc.name, bar.Shape.Y, bar.Shape.Y+bar.Shape.Height,
					mode.Shape.Y, mode.Shape.Y+mode.Shape.Height)
			}
			if sidebar.Shape.X != 1 || sidebar.Shape.Width != secondSidebarWidth {
				t.Fatalf("%s sidebar geometry x=%.1f w=%.1f changed", tc.name, sidebar.Shape.X, sidebar.Shape.Width)
			}
			if bar.Shape.X != 291 || bar.Shape.Y != 11 || bar.Shape.Width != 798 || bar.Shape.Height != 28 {
				t.Fatalf("%s heading bar geometry = (%.1f,%.1f,%.1f,%.1f), want (291,11,798,28)",
					tc.name, bar.Shape.X, bar.Shape.Y, bar.Shape.Width, bar.Shape.Height)
			}
			if heading.Shape.X < 295 || heading.Shape.X > 297 {
				t.Fatalf("%s heading content x=%.1f, want around 296", tc.name, heading.Shape.X)
			}
			barCenter := bar.Shape.Y + bar.Shape.Height/2
			headingCenter := heading.Shape.Y + heading.Shape.Height/2
			if diff := barCenter - headingCenter; diff < -0.6 || diff > 0.6 {
				t.Fatalf("%s heading content not vertically centered: bar center=%.1f heading center=%.1f",
					tc.name, barCenter, headingCenter)
			}
		})
	}
}

func TestWorkspacesPageHeadingTitleRemainsWorkspaces(t *testing.T) {
	state := navigationTestState(t)
	state.quickRequests.loaded = true
	state.showTicketsDestination = false
	state.showWorkspaces = true
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	heading := navigationTestNode(t, layout, w, "page-heading")
	if layoutByExactText(heading, "Workspaces") == nil {
		t.Fatalf("Workspaces page heading title should remain Workspaces: %v", w.EffectiveIDs())
	}
	if len(w.ResolveID(gui.ScopeID("page-heading", "crumb", "title"))) == 0 {
		t.Fatal("Workspaces page heading should have a selected title crumb")
	}
	if len(w.ResolveID(gui.ScopeID("page-heading", "crumb", "ancestor-0"))) != 0 {
		t.Fatal("Workspaces page heading should remain a single-level destination breadcrumb")
	}
}
