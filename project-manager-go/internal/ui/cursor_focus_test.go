package ui

import (
	"testing"

	portops "github.com/derekhawker/project-mgr/project-manager-go/internal/ports"
	"github.com/go-gui-org/go-gui/gui"
)

func appCommandTestWindow(t *testing.T, state *appState) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 1100, Height: 720,
		OnInit: func(w *gui.Window) {
			w.SetView(ticketView)
			if err := registerAppWindowCommands(w); err != nil {
				t.Fatalf("register app window commands: %v", err)
			}
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	return w
}

func TestPointerMoveInsideButtonKeepsHoverCursorWithoutPreFrameReset(t *testing.T) {
	state := navigationTestState(t)
	w := appCommandTestWindow(t, state)
	layout := w.TestRender(nil)
	ids := w.ResolveID("global-create-menu-toggle")
	if len(ids) == 0 {
		t.Fatalf("Create trigger missing: %v", w.EffectiveIDs())
	}
	trigger := modalTestLayout(t, layout, ids[0])
	cx := trigger.Shape.X + trigger.Shape.Width/2
	cy := trigger.Shape.Y + trigger.Shape.Height/2

	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx, MouseY: cy})
	w.TestRender(nil)
	if got := w.MouseCursorState(); got != gui.CursorPointingHand {
		t.Fatalf("pointer over button cursor = %v, want pointing hand", got)
	}
	// An interior move is an idle pointer move. It must not reset the
	// cursor to an arrow before the next frame restores the hand cursor.
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx + 2, MouseY: cy})
	if got := w.MouseCursorState(); got != gui.CursorPointingHand {
		t.Fatalf("pointer move inside button reset cursor to %v, want pointing hand", got)
	}
}

func TestPointerMoveInsideSelectableTextKeepsIBeamCursorWithoutPreFrameReset(t *testing.T) {
	state := navigationTestState(t)
	w := appCommandTestWindow(t, state)
	layout := w.TestRender(nil)
	ids := w.ResolveID("recent-tickets-heading")
	if len(ids) == 0 {
		t.Fatalf("Recent Tickets heading missing: %v", w.EffectiveIDs())
	}
	heading := modalTestLayout(t, layout, ids[0])
	if heading.Shape.TC == nil || !heading.Shape.Focusable {
		t.Fatal("Recent Tickets heading should remain focusable selectable text")
	}
	cx := heading.Shape.X + heading.Shape.Width/2
	cy := heading.Shape.Y + heading.Shape.Height/2

	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx, MouseY: cy})
	w.TestRender(nil)
	if got := w.MouseCursorState(); got != gui.CursorIBeam {
		t.Fatalf("pointer over selectable text cursor = %v, want I-beam", got)
	}
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx + 2, MouseY: cy})
	if got := w.MouseCursorState(); got != gui.CursorIBeam {
		t.Fatalf("pointer move inside selectable text reset cursor to %v, want I-beam", got)
	}
}

func TestAppModalEscapeFallbackCommandClosesCreateModal(t *testing.T) {
	state := navigationTestState(t)
	w := appCommandTestWindow(t, state)
	state.openCreateDialog(w, state.workspaces[0])
	w.TestRender(nil)
	if !state.create.open || !w.DialogIsVisible() {
		t.Fatal("Create ticket modal did not open")
	}
	w.EventFn(&gui.Event{Type: gui.EventKeyDown, KeyCode: gui.KeyEscape})
	w.TestRender(nil)
	if state.create.open || w.DialogIsVisible() {
		t.Fatal("Escape fallback command did not close the Create ticket modal")
	}
}

func layoutSubtreeHasFocusableText(root *gui.Layout, includeRoot bool) bool {
	if root == nil {
		return false
	}
	if (includeRoot || root.Parent != nil) && root.Shape != nil {
		if root.Shape.TC != nil && root.Shape.Focusable {
			return true
		}
	}
	for i := range root.Children {
		if layoutSubtreeHasFocusableText(&root.Children[i], true) {
			return true
		}
	}
	return false
}

func TestPortDetailsToggleContainsNoFocusableTextButStaticDetailsRemainSelectable(t *testing.T) {
	row := portops.PortListener{
		PID: 4321, Identity: "start:4321", Name: "node",
		Ports: []int{3000, 3001}, Command: "node server.js",
		Addresses: []string{"127.0.0.1:3000"}, Owner: "user",
		Cwd: "/app", StartTime: "today",
	}
	key := portRowKey(row)
	state := &appState{}
	state.ports = portsState{
		rows: []portops.PortListener{row}, selection: "3000", savedSelection: "3000",
		editorInit: true, insertAt: -1, editing: -1, expanded: map[string]bool{},
	}
	w := portsTestWindow(t, state)
	layout := w.TestRender(nil)
	toggle := portsTestLayoutByLeaf(t, w, layout, stableWidgetID("port-details-toggle", key))
	if layoutSubtreeHasFocusableText(toggle, false) {
		t.Fatal("clickable port detail toggle must not contain focusable selectable text")
	}

	if err := w.TestClick(portsTestResolve(t, w, stableWidgetID("port-details-toggle", key))); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	toggle = portsTestLayoutByLeaf(t, w, layout, stableWidgetID("port-details-toggle", key))
	if layoutSubtreeHasFocusableText(toggle, false) {
		t.Fatal("expanded port detail toggle must not contain focusable selectable text")
	}
	details := portsTestLayoutByLeaf(t, w, layout, stableWidgetID("port-details", key))
	if !layoutSubtreeHasFocusableText(details, true) {
		t.Fatal("static port detail text outside clickable controls should remain selectable")
	}
}

func TestPullRequestRowContainsNoFocusableTextWhileStaticTitleRemainsSelectable(t *testing.T) {
	state := &appState{}
	state.pullRequests = pullRequestsState{
		scope: "recent", filters: defaultPullRequestFilters(), authors: map[string]bool{},
		candidates: []pullRequestCandidate{{
			WorkspaceID: "alpha-id", WorkspaceName: "Alpha", RepositoryID: "r1",
			RepositoryNameWithOwner: "acme/repo", HasEligibleTickets: true,
		}},
		rows: []pullRequestRow{{
			Number: 12, Title: "Fix cursor flicker", State: "OPEN",
			BaseRefOid: "base", HeadRefOid: "head",
		}},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 500,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return pullRequestsPage(win, gui.State[appState](win))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	layout := w.TestRender(nil)
	rowID := stableWidgetID("pr-row", "12")
	row := portsTestLayoutByLeaf(t, w, layout, rowID)
	if layoutSubtreeHasFocusableText(row, false) {
		t.Fatal("clickable pull request row must not contain focusable selectable text")
	}

	state.pullRequests.rows[0].Title = "Review title"
	state.pullRequests.review.open = true
	state.pullRequests.review.pr = state.pullRequests.rows[0]
	layout = w.TestRender(nil)
	title := portsTestLayoutByLeaf(t, w, layout, "pr-review-title")
	if !layoutSubtreeHasFocusableText(title, true) {
		t.Fatal("static pull request review title should remain selectable")
	}
}
