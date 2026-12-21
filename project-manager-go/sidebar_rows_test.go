package main

import (
	"math"
	"testing"

	"github.com/go-gui-org/go-gui/gui"
)

func TestTicketSidebarRowsUsePartialBottomSeparators(t *testing.T) {
	wsA := workspace{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}
	wsB := workspace{ID: "beta-id", Name: "Beta", Slug: "beta"}
	state := &appState{
		workspaces: []workspace{wsA, wsB},
		recent: recentState{loaded: true, entries: []recentTicketEntry{
			{Workspace: wsA, Ticket: ticket{Name: "one.md", Title: "First ticket", Label: "Project A", Status: "draft"}},
			{Workspace: wsA, Ticket: ticket{Name: "two.md", Title: "Second ticket", Label: "Project A", Status: "draft"}},
			{Workspace: wsB, Ticket: ticket{Name: "three.md", Title: "Third ticket", Label: "Project B", Status: "draft"}},
		}},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 1100, Height: 720,
		OnInit: func(w *gui.Window) { w.SetView(ticketView) },
	})
	w.SetSvgParser(featureSVGParser{})
	layout := w.TestRender(nil)

	sidebarIDs := w.ResolveID("ticket-sidebar")
	if len(sidebarIDs) == 0 {
		t.Fatalf("ticket sidebar missing: %v", w.EffectiveIDs())
	}
	sidebar, ok := layout.FindByID(sidebarIDs[0])
	if !ok || sidebar == nil || sidebar.Shape == nil {
		t.Fatal("ticket sidebar layout missing")
	}
	if portsTestHasText(sidebar, "›") {
		t.Fatal("ticket rows should not use chevron arrows")
	}
	for _, label := range []string{"Tickets", "Quick Requests"} {
		if layoutByExactText(sidebar, label) != nil {
			t.Fatalf("sidebar section heading %q should be visually hidden", label)
		}
	}

	headingIDs := w.ResolveID("recent-group-0")
	buttonIDs := w.ResolveID(stableWidgetID("recent-ticket", "alpha-id\x00one.md"))
	if len(headingIDs) == 0 || len(buttonIDs) == 0 {
		t.Fatalf("first recent group missing: heading=%v button=%v", headingIDs, buttonIDs)
	}
	heading, ok := layout.FindByID(headingIDs[0])
	if !ok || heading == nil || heading.Shape == nil {
		t.Fatal("recent group heading missing from layout")
	}
	firstButton, ok := layout.FindByID(buttonIDs[0])
	if !ok || firstButton == nil || firstButton.Shape == nil {
		t.Fatal("first recent ticket row missing from layout")
	}
	if gap := firstButton.Shape.Y - (heading.Shape.Y + heading.Shape.Height); gap < 4 {
		t.Fatalf("group label should be separated from ticket text: gap=%.1f", gap)
	}
	if got := firstButton.Shape.Padding.Left; got != sidebarTicketRowLeftPadding || got <= firstButton.Shape.Padding.Right {
		t.Fatalf("sidebar ticket left padding = %.1f (right %.1f), want %d > %d for extra internal indent",
			got, firstButton.Shape.Padding.Right, sidebarTicketRowLeftPadding, sidebarTicketRowRightPad)
	}

	for _, key := range []string{"alpha-id\x00one.md", "alpha-id\x00two.md", "beta-id\x00three.md"} {
		if ids := w.ResolveID(stableWidgetID("recent-ticket-tree", key)); len(ids) != 0 {
			t.Fatalf("tree connector should be removed for %q", key)
		}
	}

	dividerIDs := w.ResolveID(stableWidgetID("recent-ticket-divider", "alpha-id\x00one.md"))
	if len(dividerIDs) == 0 {
		t.Fatalf("non-final ticket row divider missing: %v", w.EffectiveIDs())
	}
	divider, ok := layout.FindByID(dividerIDs[0])
	if !ok || divider == nil || divider.Shape == nil {
		t.Fatal("non-final ticket row divider layout missing")
	}
	if divider.Shape.Height != sidebarRowDividerHeight {
		t.Fatalf("row divider height = %.1f, want %d", divider.Shape.Height, sidebarRowDividerHeight)
	}
	if divider.Shape.Padding.Left != sidebarRowDividerInset || divider.Shape.Padding.Right != sidebarRowDividerInset {
		t.Fatalf("row divider insets = %.1f/%.1f, want %d/%d",
			divider.Shape.Padding.Left, divider.Shape.Padding.Right, sidebarRowDividerInset, sidebarRowDividerInset)
	}
	if len(divider.Children) != 1 || divider.Children[0].Shape == nil {
		t.Fatalf("row divider line missing: %+v", divider.Children)
	}
	line := divider.Children[0].Shape
	if !line.Color.Eq(c64GrayBridgeRowLine) {
		t.Fatalf("row divider color = %+v, want low-opacity %+v", line.Color, c64GrayBridgeRowLine)
	}
	if c64GrayBridgeRowLine.A == 0 || c64GrayBridgeRowLine.A >= 255 {
		t.Fatalf("row divider alpha = %d, want partial opacity", c64GrayBridgeRowLine.A)
	}
	if line.Height != sidebarRowDividerHeight {
		t.Fatalf("row divider line height = %.1f, want %d", line.Height, sidebarRowDividerHeight)
	}
	if want := divider.Shape.Width - 2*sidebarRowDividerInset; math.Abs(float64(line.Width-want)) > 0.1 {
		t.Fatalf("row divider line width = %.1f, want partial width %.1f (outer %.1f)",
			line.Width, want, divider.Shape.Width)
	}
	if divider.Shape.Y < firstButton.Shape.Y+firstButton.Shape.Height-0.01 {
		t.Fatalf("row divider should sit below its ticket row: buttonBottom=%.1f dividerY=%.1f",
			firstButton.Shape.Y+firstButton.Shape.Height, divider.Shape.Y)
	}

	for _, key := range []string{"alpha-id\x00two.md", "beta-id\x00three.md"} {
		if ids := w.ResolveID(stableWidgetID("recent-ticket-divider", key)); len(ids) != 0 {
			t.Fatalf("final group ticket %q should not trail a divider", key)
		}
	}
}

func TestWorkspaceSidebarTicketGroupsUsePartialBottomSeparators(t *testing.T) {
	wsA := workspace{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}
	wsB := workspace{ID: "beta-id", Name: "Beta", Slug: "beta"}
	state := &appState{
		workspaces: []workspace{wsA, wsB},
		recent: recentState{loaded: true, entries: []recentTicketEntry{
			{Workspace: wsA, Ticket: ticket{Name: "shared-a.md", Title: "Shared A", Label: "Shared", Status: "draft"}},
			{Workspace: wsB, Ticket: ticket{Name: "shared-b.md", Title: "Shared B", Label: "Shared", Status: "draft"}},
			{Workspace: wsA, Ticket: ticket{Name: "owned.md", Title: "Owned ticket", Status: "draft"}},
		}},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 320, Height: 500,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return workspaceSidebarPanel(win, gui.State[appState](win))
			})
		},
	})
	layout := w.TestRender(nil)
	sharedDividerIDs := w.ResolveID(stableWidgetID("workspace-sidebar-ticket-divider", "alpha-id\x00shared-a.md"))
	sharedLastDividerIDs := w.ResolveID(stableWidgetID("workspace-sidebar-ticket-divider", "beta-id\x00shared-b.md"))
	if len(sharedDividerIDs) == 0 {
		t.Fatalf("workspace sidebar divider missing: %v", w.EffectiveIDs())
	}
	if len(sharedLastDividerIDs) != 0 {
		t.Fatal("workspace sidebar final shared ticket should not trail a divider")
	}
	divider, ok := layout.FindByID(sharedDividerIDs[0])
	if !ok || divider == nil || divider.Shape == nil || len(divider.Children) != 1 || divider.Children[0].Shape == nil {
		t.Fatal("workspace sidebar divider layout missing")
	}
	if !divider.Children[0].Shape.Color.Eq(c64GrayBridgeRowLine) {
		t.Fatalf("workspace sidebar divider color = %+v, want %+v", divider.Children[0].Shape.Color, c64GrayBridgeRowLine)
	}
	for _, key := range []string{"beta-id\x00shared-b.md", "alpha-id\x00owned.md"} {
		if ids := w.ResolveID(stableWidgetID("workspace-sidebar-ticket-tree", key)); len(ids) != 0 {
			t.Fatalf("workspace sidebar tree connector should be removed for %q", key)
		}
	}
}
