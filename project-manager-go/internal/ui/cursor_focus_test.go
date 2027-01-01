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

func TestPointerMoveInsideModalInputKeepsIBeamCursorWithoutPreFrameReset(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	state.openCreateDialog(w, state.workspaces[0])
	layout := w.TestRender(nil)
	field := modalTestLayout(t, layout, portsTestResolve(t, w, "create-ticket-idea"))
	cx := field.Shape.X + field.Shape.Width/2
	cy := field.Shape.Y + field.Shape.Height/2

	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx, MouseY: cy})
	w.TestRender(nil)
	if got := w.MouseCursorState(); got != gui.CursorIBeam {
		t.Fatalf("pointer over modal input cursor = %v, want I-beam", got)
	}
	// Interior moves must stay idle; stock Input's hover callback depends
	// only on hover/focus/press state, so it must not reset the cursor to
	// an arrow before the next frame restores it.
	w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx + 2, MouseY: cy})
	if got := w.MouseCursorState(); got != gui.CursorIBeam {
		t.Fatalf("pointer move inside modal input reset cursor to %v, want I-beam", got)
	}
	w.TestRender(nil)
	if got := w.MouseCursorState(); got != gui.CursorIBeam {
		t.Fatalf("cursor after interior modal input move = %v, want I-beam", got)
	}
}

func TestPointerMoveInsideHardwareControlsKeepsHoverCursorWithoutPreFrameReset(t *testing.T) {
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: &appState{}, Width: 360, Height: 200,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFill, Padding: gui.NewPadding(12, 12, 12, 12),
					Spacing: gui.SpacingPx(8),
					Content: []gui.View{
						appSwitch(gui.SwitchCfg{ID: "cursor-switch", Label: "Switch", OnClick: func(gui.EventCtx) {}}),
						appCheckbox(gui.CheckboxCfg{ID: "cursor-checkbox", Label: "Checkbox", OnClick: func(gui.EventCtx) {}}),
						appRadio(gui.RadioCfg{ID: "cursor-radio", Label: "Radio", OnClick: func(gui.EventCtx) {}}),
					},
				})
			})
		},
	})
	for _, id := range []string{"cursor-switch", "cursor-checkbox", "cursor-radio"} {
		t.Run(id, func(t *testing.T) {
			layout := w.TestRender(nil)
			root := sidebarTestNode(t, w, layout, id)
			if len(root.Children) == 0 || root.Children[0].Shape == nil ||
				len(root.Children[0].Children) == 0 || root.Children[0].Children[0].Shape == nil {
				t.Fatalf("%s well missing", id)
			}
			well := root.Children[0].Children[0].Shape
			cx, cy := well.X+well.Width/2, well.Y+well.Height/2
			w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx, MouseY: cy})
			w.TestRender(nil)
			if got := w.MouseCursorState(); got != gui.CursorPointingHand {
				t.Fatalf("%s hover cursor = %v, want pointing hand", id, got)
			}
			// Interior moves must be idle: the hover state stays static and
			// the cursor is not reset to an arrow before the next frame.
			w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx + 1, MouseY: cy})
			if got := w.MouseCursorState(); got != gui.CursorPointingHand {
				t.Fatalf("%s interior move reset cursor to %v, want pointing hand", id, got)
			}
			w.TestRender(nil)
			if got := w.MouseCursorState(); got != gui.CursorPointingHand {
				t.Fatalf("%s cursor after interior move = %v, want pointing hand", id, got)
			}
		})
	}
}

func TestPointerMoveInsideBreadcrumbsKeepsHoverCursorWithoutPreFrameReset(t *testing.T) {
	t.Run("page breadcrumb", func(t *testing.T) {
		state := navigationTestState(t)
		state.selectedWorkspace = "alpha-id"
		state.workspace = "Alpha"
		w := navigationTestWindow(t, state)
		layout := w.TestRender(nil)
		crumbID := gui.ScopeID("page-heading", "crumb", "ancestor-0")
		ids := w.ResolveID(crumbID)
		if len(ids) == 0 {
			t.Fatalf("page breadcrumb missing: %v", w.EffectiveIDs())
		}
		crumb := modalTestLayout(t, layout, ids[0])
		cx, cy := crumb.Shape.X+crumb.Shape.Width/2, crumb.Shape.Y+crumb.Shape.Height/2
		w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx, MouseY: cy})
		w.TestRender(nil)
		if got := w.MouseCursorState(); got != gui.CursorPointingHand {
			t.Fatalf("page breadcrumb hover cursor = %v, want pointing hand", got)
		}
		w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx + 2, MouseY: cy})
		if got := w.MouseCursorState(); got != gui.CursorPointingHand {
			t.Fatalf("page breadcrumb interior move reset cursor to %v, want pointing hand", got)
		}
	})

	t.Run("modal breadcrumb", func(t *testing.T) {
		state := navigationTestState(t)
		w := navigationTestWindow(t, state)
		state.openCreateDialog(w, state.workspaces[0])
		state.create.steps = "review"
		layout := w.TestRender(nil)
		step := modalTestLayout(t, layout, portsTestResolve(t, w, "create-ticket-steps-step-1"))
		cx, cy := step.Shape.X+step.Shape.Width/2, step.Shape.Y+step.Shape.Height/2
		w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx, MouseY: cy})
		w.TestRender(nil)
		if got := w.MouseCursorState(); got != gui.CursorPointingHand {
			t.Fatalf("modal breadcrumb hover cursor = %v, want pointing hand", got)
		}
		w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx + 2, MouseY: cy})
		if got := w.MouseCursorState(); got != gui.CursorPointingHand {
			t.Fatalf("modal breadcrumb interior move reset cursor to %v, want pointing hand", got)
		}
	})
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
	state := &appState{showWorkspaces: true, showPullRequests: true, quickRequests: quickRequestState{loaded: true}}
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
			w.SetView(ticketView)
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
