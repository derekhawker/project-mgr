package ui

import (
	"errors"
	"testing"

	changereview "github.com/derekhawker/project-mgr/project-manager-go/internal/changereview"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

func modalTestClickOutside(t *testing.T, w *gui.Window) {
	t.Helper()
	w.EventFn(&gui.Event{Type: gui.EventMouseDown, MouseButton: gui.MouseLeft, MouseX: 4, MouseY: 4})
	w.TestRender(nil)
	w.EventFn(&gui.Event{Type: gui.EventMouseUp, MouseButton: gui.MouseLeft, MouseX: 4, MouseY: 4})
	w.TestRender(nil)
}

func modalTestStepTextStyle(t *testing.T, w *gui.Window, layout *gui.Layout, stepID string) gui.TextStyle {
	t.Helper()
	ids := w.ResolveID(stepID)
	if len(ids) == 0 {
		t.Fatalf("breadcrumb step %q missing: %v", stepID, w.EffectiveIDs())
	}
	root := modalTestLayout(t, layout, ids[0])
	var found *gui.TextStyle
	var walk func(*gui.Layout)
	walk = func(node *gui.Layout) {
		if node == nil || found != nil {
			return
		}
		if node.Shape != nil && node.Shape.TC != nil && node.Shape.TC.TextStyle != nil {
			found = node.Shape.TC.TextStyle
			return
		}
		for i := range node.Children {
			walk(&node.Children[i])
		}
	}
	walk(root)
	if found == nil {
		t.Fatalf("breadcrumb step %q has no text", stepID)
	}
	return *found
}

func TestInputModalWrapperBlocksOutsideDismissal(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	openInputModal(w, appModalOptions{ID: "input-wrapper-modal", Size: appModalSizeSmall}, func(*gui.Window) appModalConfig {
		return appModalConfig{
			ID: "input-wrapper-modal", Title: "Input modal",
			Body:   []gui.View{appInput(gui.InputCfg{ID: "input-wrapper-probe", Text: "Keep me", Sizing: gui.FillFit})},
			Footer: []gui.View{appActionButton(gui.ButtonCfg{ID: "input-wrapper-cancel", Label: "Cancel"})},
		}
	})
	w.TestRender(nil)
	if !w.DialogIsVisible() || len(w.ResolveID("input-wrapper-modal")) == 0 {
		t.Fatal("input modal did not open")
	}
	modalTestClickOutside(t, w)
	if !w.DialogIsVisible() {
		t.Fatal("outside click dismissed the input modal")
	}
}

func TestInputWorkflowModalsIgnoreOutsideClicks(t *testing.T) {
	cases := []struct {
		name    string
		modalID string
		open    func(*appState, *gui.Window)
		isOpen  func(*appState) bool
	}{
		{
			name: "create ticket", modalID: "create-ticket-modal",
			open:   func(s *appState, w *gui.Window) { s.openCreateDialog(w, s.workspaces[0]) },
			isOpen: func(s *appState) bool { return s.create.open },
		},
		{
			name: "batch tickets", modalID: "batch-tickets-modal",
			open:   func(s *appState, w *gui.Window) { s.openBatchDialog(w, s.workspaces[0]) },
			isOpen: func(s *appState) bool { return s.batch.open },
		},
		{
			name: "quick request", modalID: "new-work-modal",
			open:   func(s *appState, w *gui.Window) { s.openNewWorkQuickRequest(w) },
			isOpen: func(s *appState) bool { return s.newWork.open },
		},
		{
			name: "new workspace", modalID: "new-work-modal",
			open:   func(s *appState, w *gui.Window) { s.openNewWorkWorkspace(w) },
			isOpen: func(s *appState) bool { return s.newWork.open },
		},
		{
			name: "workspace picker", modalID: "workspace-picker-modal",
			open:   func(s *appState, w *gui.Window) { s.openWorkspacePicker(w, "ticket") },
			isOpen: func(s *appState) bool { return s.picker.open },
		},
		{
			name: "ticket label", modalID: "ticket-label-modal",
			open: func(s *appState, w *gui.Window) {
				s.openTicketLabelEditor(w, s.workspaces[0], ticketfiles.Ticket{Name: "ticket.md", Label: "Alpha"})
			},
			isOpen: func(s *appState) bool { return s.labelEditor.open },
		},
		{
			name: "workspace rename", modalID: "workspace-rename-modal",
			open: func(s *appState, w *gui.Window) {
				s.selectedWorkspace = s.workspaces[0].ID
				s.openWorkspaceRename(w)
			},
			isOpen: func(s *appState) bool { return s.workspaceRename.open },
		},
		{
			name: "change review rule", modalID: "change-review-rule-modal",
			open: func(s *appState, w *gui.Window) {
				s.openChangeReviewRuleEditor(w, "r1", "docs/a.md", "file", changereview.LayerDocs)
			},
			isOpen: func(s *appState) bool {
				return s.changeReview.ruleEditor != nil && s.changeReview.ruleEditor.open
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := navigationTestState(t)
			w := navigationTestWindow(t, state)
			tc.open(state, w)
			w.TestRender(nil)
			if !tc.isOpen(state) || !w.DialogIsVisible() || len(w.ResolveID(tc.modalID)) == 0 {
				t.Fatalf("%s modal did not open (open=%v dialog=%v)", tc.name, tc.isOpen(state), w.DialogIsVisible())
			}
			modalTestClickOutside(t, w)
			if !tc.isOpen(state) || !w.DialogIsVisible() {
				t.Fatalf("outside click dismissed %s modal", tc.name)
			}
		})
	}
}

func TestModalBreadcrumbShowsCompletedActiveAndFutureStates(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	state.openCreateDialog(w, state.workspaces[0])
	layout := w.TestRender(nil)
	theme := gui.CurrentTheme()

	activeStep := modalTestLayout(t, layout, portsTestResolve(t, w, "create-ticket-steps-step-1"))
	if activeStep.Shape.SizeBorder <= 0 ||
		!activeStep.Shape.Color.Eq(torOSPrimaryHover) ||
		!activeStep.Shape.ColorBorder.Eq(torOSPrimaryEdge) {
		t.Fatalf("active step badge styles = color %+v border %+v width %.1f, want active badge",
			activeStep.Shape.Color, activeStep.Shape.ColorBorder, activeStep.Shape.SizeBorder)
	}
	if style := modalTestStepTextStyle(t, w, layout, "create-ticket-steps-step-1"); style.Typeface != theme.TextStyleBodySmall.Bold().Typeface {
		t.Fatalf("active step label should be bold, got typeface %v", style.Typeface)
	}
	if layoutHasResourceContaining(activeStep, appIconPaths["checkmark-o"]) {
		t.Fatal("active step must not show a completion check icon")
	}

	futureStep := modalTestLayout(t, layout, portsTestResolve(t, w, "create-ticket-steps-step-2"))
	if futureStep.Shape.SizeBorder > 0 {
		t.Fatalf("future step should not have an active badge border: %.1f", futureStep.Shape.SizeBorder)
	}
	if layoutHasResourceContaining(futureStep, appIconPaths["checkmark-o"]) {
		t.Fatal("future step must not show a completion check icon")
	}
	futureStyle := modalTestStepTextStyle(t, w, layout, "create-ticket-steps-step-2")
	if futureStyle.Typeface == theme.TextStyleBodySmall.Bold().Typeface {
		t.Fatal("future step label should stay plain/unbolded")
	}
	if !futureStyle.Color.Eq(mutedIconColor()) {
		t.Fatalf("future step color = %+v, want muted plain color %+v", futureStyle.Color, mutedIconColor())
	}

	state.create.steps = "review"
	state.create.error = errors.New("proposal failed")
	layout = w.TestRender(nil)
	completed := modalTestLayout(t, layout, portsTestResolve(t, w, "create-ticket-steps-step-1"))
	if !layoutHasResourceContaining(completed, appIconPaths["checkmark-o"]) {
		t.Fatal("completed step should show checkmark-o before its label")
	}
	if completed.Shape.A11YRole != gui.AccessRoleButton {
		t.Fatalf("completed step role = %v, want clickable button", completed.Shape.A11YRole)
	}
	if style := modalTestStepTextStyle(t, w, layout, "create-ticket-steps-step-1"); style.Typeface == theme.TextStyleBodySmall.Bold().Typeface {
		t.Fatal("completed step label should not stay bold")
	}
	reviewActive := modalTestLayout(t, layout, portsTestResolve(t, w, "create-ticket-steps-step-2"))
	if reviewActive.Shape.SizeBorder <= 0 || !reviewActive.Shape.Color.Eq(torOSPrimaryHover) {
		t.Fatalf("review step did not take active badge: %+v", reviewActive.Shape)
	}

	navigationTestClick(t, w, "create-ticket-steps-step-1")
	if state.create.steps != "idea" {
		t.Fatalf("clicking completed step left create step = %q, want idea", state.create.steps)
	}
	if state.create.error != nil {
		t.Fatalf("breadcrumb navigation should clear stale error: %v", state.create.error)
	}
	ideaID := portsTestResolve(t, w, "create-ticket-idea")
	if got := w.FocusID(); got != ideaID {
		t.Fatalf("create breadcrumb focus = %q, want idea %q", got, ideaID)
	}
}

func TestModalBreadcrumbNavigatesBackAcrossWorkflows(t *testing.T) {
	t.Run("quick request", func(t *testing.T) {
		state := navigationTestState(t)
		state.newWork = newWorkState{
			open: true, mode: "quick_request", step: "review", generation: 2,
			summary: "Draft", suggested: "Suggested", original: "Original", promptChoice: "suggested",
			error: errors.New("failed"),
		}
		w := modalTestOpen(t, state, "new-work-modal", appModalSizeLarge, newWorkModalConfig)
		navigationTestClick(t, w, "quick-request-steps-step-1")
		if state.newWork.step != "capture" {
			t.Fatalf("quick request breadcrumb left step = %q, want capture", state.newWork.step)
		}
		if state.newWork.error != nil {
			t.Fatalf("quick request breadcrumb should clear stale error: %v", state.newWork.error)
		}
		promptID := portsTestResolve(t, w, "new-work-prompt")
		if got := w.FocusID(); got != promptID {
			t.Fatalf("quick request breadcrumb focus = %q, want prompt %q", got, promptID)
		}
	})
	t.Run("batch tickets", func(t *testing.T) {
		state := navigationTestState(t)
		ws := state.workspaces[0]
		state.batch = batchTicketState{
			open: true, step: "review", workspaceID: ws.ID, workspace: ws, generation: 2,
			selected: "draft:0", drafts: []batchTicketDraft{{Title: "Draft", Body: "Body"}},
			error: errors.New("failed"),
		}
		w := modalTestOpen(t, state, "batch-tickets-modal", appModalSizeExtraLarge, batchTicketModalConfig)
		navigationTestClick(t, w, "batch-tickets-steps-step-1")
		if state.batch.step != "idea" || state.batch.error != nil {
			t.Fatalf("batch breadcrumb = step %q err %v, want idea with cleared error", state.batch.step, state.batch.error)
		}
		ideaID := portsTestResolve(t, w, "batch-ticket-idea")
		if got := w.FocusID(); got != ideaID {
			t.Fatalf("batch breadcrumb focus = %q, want idea %q", got, ideaID)
		}
	})
	t.Run("workspace delete", func(t *testing.T) {
		state := navigationTestState(t)
		ws := state.workspaces[0]
		state.workspaceDelete = workspaceDeleteState{
			open: true, workspace: ws, step: 2, ticketsLoaded: true,
			err: errors.New("failed"),
		}
		w := modalTestOpen(t, state, "workspace-delete-modal", appModalSizeLarge, workspaceDeleteModalConfig)
		navigationTestClick(t, w, "workspace-delete-steps-step-1")
		if state.workspaceDelete.step != 1 || state.workspaceDelete.err != nil {
			t.Fatalf("workspace delete breadcrumb = step %d err %v, want step 1 with cleared error",
				state.workspaceDelete.step, state.workspaceDelete.err)
		}
		archiveID := portsTestResolve(t, w, "workspace-delete-archive")
		if got := w.FocusID(); got != archiveID {
			t.Fatalf("workspace delete breadcrumb focus = %q, want archive action %q", got, archiveID)
		}
	})
}

func TestModalBreadcrumbDisablesBackNavigationWhileGuarded(t *testing.T) {
	assertStaticStep := func(t *testing.T, w *gui.Window, layout *gui.Layout, id string) {
		t.Helper()
		step := modalTestLayout(t, layout, portsTestResolve(t, w, id))
		if step.Shape.A11YRole == gui.AccessRoleButton {
			t.Fatalf("%s should not be exposed as a clickable button while navigation is blocked", id)
		}
		cx := step.Shape.X + step.Shape.Width/2
		cy := step.Shape.Y + step.Shape.Height/2
		w.EventFn(&gui.Event{Type: gui.EventMouseMove, MouseX: cx, MouseY: cy})
		w.TestRender(nil)
		if got := w.MouseCursorState(); got == gui.CursorPointingHand {
			t.Fatalf("%s showed a pointing-hand cursor while navigation is blocked", id)
		}
	}
	t.Run("create ticket saving", func(t *testing.T) {
		state := navigationTestState(t)
		w := navigationTestWindow(t, state)
		state.openCreateDialog(w, state.workspaces[0])
		state.create.steps = "review"
		state.create.saving = true
		layout := w.TestRender(nil)
		assertStaticStep(t, w, layout, "create-ticket-steps-step-1")
	})
	t.Run("batch tickets with saved tickets", func(t *testing.T) {
		state := navigationTestState(t)
		ws := state.workspaces[0]
		state.batch = batchTicketState{
			open: true, step: "review", workspaceID: ws.ID, workspace: ws, generation: 2,
			selected: "saved:0", saved: []batchSavedTicket{{Filename: "saved.md", Title: "Saved", Content: "# Saved"}},
		}
		w := modalTestOpen(t, state, "batch-tickets-modal", appModalSizeExtraLarge, batchTicketModalConfig)
		layout := w.TestRender(nil)
		assertStaticStep(t, w, layout, "batch-tickets-steps-step-1")
	})
	t.Run("quick request busy", func(t *testing.T) {
		state := navigationTestState(t)
		state.newWork = newWorkState{
			open: true, mode: "quick_request", step: "review", generation: 2, busy: true,
			summary: "Draft", suggested: "Suggested", original: "Original", promptChoice: "suggested",
		}
		w := modalTestOpen(t, state, "new-work-modal", appModalSizeLarge, newWorkModalConfig)
		layout := w.TestRender(nil)
		assertStaticStep(t, w, layout, "quick-request-steps-step-1")
	})
	t.Run("workspace delete busy", func(t *testing.T) {
		state := navigationTestState(t)
		ws := state.workspaces[0]
		state.workspaceDelete = workspaceDeleteState{
			open: true, workspace: ws, step: 2, ticketsLoaded: true, busy: true,
		}
		w := modalTestOpen(t, state, "workspace-delete-modal", appModalSizeLarge, workspaceDeleteModalConfig)
		layout := w.TestRender(nil)
		assertStaticStep(t, w, layout, "workspace-delete-steps-step-1")
	})
}

func TestModalFooterActionsOmitCheckmarkIcons(t *testing.T) {
	assertNoCheck := func(label string, node *gui.Layout) {
		t.Helper()
		if layoutHasResourceContaining(node, appIconPaths["check"]) {
			t.Fatalf("%s still shows a checkmark icon", label)
		}
	}

	t.Run("create ticket", func(t *testing.T) {
		state := navigationTestState(t)
		w := navigationTestWindow(t, state)
		state.openCreateDialog(w, state.workspaces[0])
		layout := w.TestRender(nil)
		generate := modalTestLayout(t, layout, portsTestResolve(t, w, "create-ticket-generate"))
		if !portsTestHasText(generate, "Generate proposal") {
			t.Fatal("Generate proposal label missing")
		}
		assertNoCheck("Generate proposal", generate)
		state.create.steps = "review"
		layout = w.TestRender(nil)
		assertNoCheck("Create ticket", modalTestLayout(t, layout, portsTestResolve(t, w, "create-ticket-confirm")))
	})

	t.Run("batch tickets", func(t *testing.T) {
		state := navigationTestState(t)
		ws := state.workspaces[0]
		state.batch = batchTicketState{
			open: true, step: "idea", workspaceID: ws.ID, workspace: ws, generation: 2,
			selected: "draft:0", idea: "Draft idea",
		}
		w := modalTestOpen(t, state, "batch-tickets-modal", appModalSizeExtraLarge, batchTicketModalConfig)
		layout := w.TestRender(nil)
		assertNoCheck("Generate proposals", modalTestLayout(t, layout, portsTestResolve(t, w, "batch-generate")))
		state.batch.step = "review"
		state.batch.drafts = []batchTicketDraft{{Title: "Draft", Body: "Body"}}
		layout = w.TestRender(nil)
		assertNoCheck("Create tickets", modalTestLayout(t, layout, portsTestResolve(t, w, "batch-create")))
	})

	t.Run("change review rule editor", func(t *testing.T) {
		state := navigationTestState(t)
		w := navigationTestWindow(t, state)
		state.openChangeReviewRuleEditor(w, "r1", "docs/a.md", "file", changereview.LayerDocs)
		layout := w.TestRender(nil)
		assertNoCheck("Save rule", modalTestLayout(t, layout, portsTestResolve(t, w, "change-review-rule-save")))
	})

	t.Run("change review rules modal", func(t *testing.T) {
		state := navigationTestState(t)
		state.changeReview.rulesCandidate = &changeReviewRulesCandidate{}
		w := navigationTestWindow(t, state)
		state.openChangeReviewRulesModal(w)
		layout := w.TestRender(nil)
		assertNoCheck("Replace Workspace rules", modalTestLayout(t, layout, portsTestResolve(t, w, "change-review-rules-replace")))
	})

	t.Run("ticket label", func(t *testing.T) {
		state := navigationTestState(t)
		ws := state.workspaces[0]
		state.labelEditor = labelEditorState{
			open: true, workspace: ws, filename: "ticket.md", current: "Alpha", pending: "Alpha",
		}
		w := modalTestOpen(t, state, "ticket-label-modal", appModalSizeMedium, ticketLabelModalConfig)
		layout := w.TestRender(nil)
		assertNoCheck("Apply label", modalTestLayout(t, layout, portsTestResolve(t, w, "ticket-label-apply")))
	})

	t.Run("workspace rename", func(t *testing.T) {
		state := navigationTestState(t)
		state.selectedWorkspace = state.workspaces[0].ID
		w := navigationTestWindow(t, state)
		state.openWorkspaceRename(w)
		layout := w.TestRender(nil)
		assertNoCheck("Save workspace name", modalTestLayout(t, layout, portsTestResolve(t, w, "workspace-rename-save")))
	})

	t.Run("workspace delete", func(t *testing.T) {
		state := navigationTestState(t)
		ws := state.workspaces[0]
		state.workspaceDelete = workspaceDeleteState{
			open: true, workspace: ws, step: 1, ticketsLoaded: true,
		}
		w := modalTestOpen(t, state, "workspace-delete-modal", appModalSizeLarge, workspaceDeleteModalConfig)
		layout := w.TestRender(nil)
		cont := modalTestLayout(t, layout, portsTestResolve(t, w, "workspace-delete-archive"))
		assertNoCheck("Continue", cont)
		if layoutHasResourceContaining(cont, "<svg") {
			t.Fatal("Continue should have no icon")
		}

		state.workspaceDelete.tickets = []workspaceRemovalTicket{{Filename: "ticket.md", Title: "Ticket", Status: "draft"}}
		layout = w.TestRender(nil)
		archive := modalTestLayout(t, layout, portsTestResolve(t, w, "workspace-delete-archive"))
		assertNoCheck("Archive tickets", archive)
		if !layoutHasResourceContaining(archive, appIconPaths["folder"]) {
			t.Fatal("Archive tickets should keep its folder icon")
		}
	})
}
