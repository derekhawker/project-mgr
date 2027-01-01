package ui

import (
	"strings"
	"testing"

	changereview "github.com/derekhawker/project-mgr/project-manager-go/internal/changereview"
	"github.com/go-gui-org/go-gui/gui"
)

func modalEnterTestFieldID(t *testing.T, w *gui.Window, leaf string) string {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) == 0 {
		t.Fatalf("modal field %q missing: %v", leaf, w.EffectiveIDs())
	}
	return ids[0]
}

func TestMultilineInputSubmitsOnEnterAndInsertsNewlineOnShiftEnter(t *testing.T) {
	var submitted int
	var lastValue string
	w := gui.NewTestWindow(t, gui.WindowCfg{
		Width: 420, Height: 220,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFill, Padding: gui.NewPadding(20, 20, 20, 20),
					Content: []gui.View{appInput(modalEnterSubmit(gui.InputCfg{
						ID: "modal-enter-probe", Mode: gui.InputMultiline, Text: "first line",
						Sizing: gui.FillFit, MinHeight: 80,
						OnTextChanged: func(value string, _ gui.EventCtx) { lastValue = value },
					}, func(*gui.Window) { submitted++ }))},
				})
			})
		},
	})
	w.TestRender(nil)
	fieldID := modalEnterTestFieldID(t, w, "modal-enter-probe")

	if err := w.TestKey(fieldID, gui.KeyEnter, gui.ModNone); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	if submitted != 1 {
		t.Fatalf("Enter submit calls = %d, want 1", submitted)
	}
	if lastValue != "" {
		t.Fatalf("Enter changed input text to %q, want no inserted newline", lastValue)
	}

	if err := w.TestKey(fieldID, gui.KeyEnter, gui.ModShift); err != nil {
		t.Fatalf("Shift+Enter: %v", err)
	}
	if submitted != 1 {
		t.Fatalf("Shift+Enter submitted the form: submit calls = %d, want 1", submitted)
	}
	if strings.ReplaceAll(lastValue, "\n", "") != "first line" || !strings.Contains(lastValue, "\n") {
		t.Fatalf("Shift+Enter input text = %q, want newline insertion", lastValue)
	}
	if err := w.TestKey(fieldID, gui.KeyEnter, gui.ModCtrl); err != nil {
		t.Fatalf("Ctrl+Enter: %v", err)
	}
	if submitted != 1 {
		t.Fatalf("modified Enter submitted the form: submit calls = %d, want 1", submitted)
	}
	if strings.ReplaceAll(lastValue, "\n", "") != "first line" || !strings.Contains(lastValue, "\n") {
		t.Fatalf("Ctrl+Enter input text = %q, want newline editing without submit", lastValue)
	}
}

func TestWorkflowModalsSubmitOnEnterAndInsertNewlineOnShiftEnter(t *testing.T) {
	ws := workspace{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}
	cases := []struct {
		name       string
		field      string
		open       func(t *testing.T) (*appState, *gui.Window)
		errorOf    func(*appState) error
		clearError func(*appState)
		valueOf    func(*appState) string
		wantError  string
	}{
		{
			name:  "create ticket idea",
			field: "create-ticket-idea",
			open: func(t *testing.T) (*appState, *gui.Window) {
				state := navigationTestState(t)
				state.create = createTicketState{
					open: true, steps: "idea", workspaceID: ws.ID, workspace: ws, generation: 1,
				}
				return state, modalTestOpen(t, state, "create-ticket-modal", appModalSizeExtraLarge, createTicketModalConfig)
			},
			errorOf:    func(s *appState) error { return s.create.error },
			clearError: func(s *appState) { s.create.error = nil },
			valueOf:    func(s *appState) string { return s.create.idea },
		},
		{
			name:  "batch ticket idea",
			field: "batch-ticket-idea",
			open: func(t *testing.T) (*appState, *gui.Window) {
				state := navigationTestState(t)
				state.batch = batchTicketState{
					open: true, step: "idea", workspaceID: ws.ID, workspace: ws,
					generation: 1, selected: "draft:0",
				}
				return state, modalTestOpen(t, state, "batch-tickets-modal", appModalSizeExtraLarge, batchTicketModalConfig)
			},
			errorOf:    func(s *appState) error { return s.batch.error },
			clearError: func(s *appState) { s.batch.error = nil },
			valueOf:    func(s *appState) string { return s.batch.idea },
		},
		{
			name:  "create ticket body review",
			field: "create-ticket-body",
			open: func(t *testing.T) (*appState, *gui.Window) {
				state := navigationTestState(t)
				state.create = createTicketState{
					open: true, steps: "review", workspaceID: ws.ID, workspace: ws, generation: 1,
				}
				return state, modalTestOpen(t, state, "create-ticket-modal", appModalSizeExtraLarge, createTicketModalConfig)
			},
			errorOf:    func(s *appState) error { return s.create.error },
			clearError: func(s *appState) { s.create.error = nil },
			valueOf:    func(s *appState) string { return s.create.body },
		},
		{
			name:  "batch ticket body review",
			field: "batch-ticket-body",
			open: func(t *testing.T) (*appState, *gui.Window) {
				state := navigationTestState(t)
				state.batch = batchTicketState{
					open: true, step: "review", workspaceID: ws.ID, workspace: ws,
					generation: 1, selected: "draft:0", drafts: []batchTicketDraft{{}},
				}
				return state, modalTestOpen(t, state, "batch-tickets-modal", appModalSizeExtraLarge, batchTicketModalConfig)
			},
			errorOf:    func(s *appState) error { return s.batch.error },
			clearError: func(s *appState) { s.batch.error = nil },
			valueOf:    func(s *appState) string { return s.batch.drafts[0].Body },
		},
		{
			name:  "quick request prompt",
			field: "new-work-prompt",
			open: func(t *testing.T) (*appState, *gui.Window) {
				state := navigationTestState(t)
				state.newWork = newWorkState{
					open: true, mode: "quick_request", step: "capture", generation: 1,
				}
				return state, modalTestOpen(t, state, "new-work-modal", appModalSizeLarge, newWorkModalConfig)
			},
			errorOf:    func(s *appState) error { return s.newWork.error },
			clearError: func(s *appState) { s.newWork.error = nil },
			valueOf:    func(s *appState) string { return s.newWork.prompt },
		},
		{
			name:  "quick request suggested prompt review",
			field: "quick-request-prompt-suggested",
			open: func(t *testing.T) (*appState, *gui.Window) {
				state := navigationTestState(t)
				state.newWork = newWorkState{
					open: true, mode: "quick_request", step: "review", promptChoice: "suggested", generation: 1,
				}
				return state, modalTestOpen(t, state, "new-work-modal", appModalSizeLarge, newWorkModalConfig)
			},
			errorOf:    func(s *appState) error { return s.newWork.error },
			clearError: func(s *appState) { s.newWork.error = nil },
			valueOf:    func(s *appState) string { return s.newWork.suggested },
		},
		{
			name:  "workspace description",
			field: "workspace-create-description",
			open: func(t *testing.T) (*appState, *gui.Window) {
				state := navigationTestState(t)
				state.newWork = newWorkState{
					open: true, mode: "workspace", step: "workspace",
					repoChoice: emptyWorkspaceChoice, generation: 1,
				}
				return state, modalTestOpen(t, state, "new-work-modal", appModalSizeLarge, newWorkModalConfig)
			},
			errorOf:    func(s *appState) error { return s.newWork.workspaceError },
			clearError: func(s *appState) { s.newWork.workspaceError = nil },
			valueOf:    func(s *appState) string { return s.newWork.workspaceDescription },
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state, w := tc.open(t)
			fieldID := modalEnterTestFieldID(t, w, tc.field)

			if err := w.TestKey(fieldID, gui.KeyEnter, gui.ModNone); err != nil {
				t.Fatalf("Enter: %v", err)
			}
			w.TestRender(nil)
			if err := tc.errorOf(state); err == nil {
				t.Fatalf("Enter did not run the modal submit action; error = %v", err)
			}
			if got := tc.valueOf(state); got != "" {
				t.Fatalf("Enter inserted text %q instead of submitting", got)
			}

			tc.clearError(state)
			w.TestRender(nil)
			if err := w.TestKey(fieldID, gui.KeyEnter, gui.ModShift); err != nil {
				t.Fatalf("Shift+Enter: %v", err)
			}
			w.TestRender(nil)
			if got := tc.valueOf(state); got != "\n" {
				t.Fatalf("Shift+Enter text = %q, want newline", got)
			}
			if err := tc.errorOf(state); err != nil {
				t.Fatalf("Shift+Enter submitted the form: error = %v", err)
			}
		})
	}
}

func TestSingleLineModalFieldsSubmitOnEnter(t *testing.T) {
	state := navigationTestState(t)
	ws := state.workspaces[0]
	state.create = createTicketState{
		open: true, steps: "review", workspaceID: ws.ID, workspace: ws,
		body: "Short body", generation: 1,
	}
	w := modalTestOpen(t, state, "create-ticket-modal", appModalSizeExtraLarge, createTicketModalConfig)
	fieldID := modalEnterTestFieldID(t, w, "create-ticket-title")
	if err := w.TestKey(fieldID, gui.KeyEnter, gui.ModNone); err != nil {
		t.Fatalf("Enter: %v", err)
	}
	w.TestRender(nil)
	if state.create.error == nil {
		t.Fatal("Enter in the single-line title did not run confirmCreateTicket")
	}
	if !strings.Contains(state.create.error.Error(), "title") && !strings.Contains(state.create.error.Error(), "Title") {
		t.Fatalf("unexpected title submit error: %v", state.create.error)
	}
	if state.create.title != "" {
		t.Fatalf("single-line Enter changed title to %q", state.create.title)
	}
}

func TestAdditionalWorkflowModalsSubmitOnEnter(t *testing.T) {
	ws := workspace{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}

	t.Run("workspace rename", func(t *testing.T) {
		state := navigationTestState(t)
		state.workspaceRename = workspaceRenameState{
			open: true, workspace: ws, name: "", generation: 1,
		}
		w := modalTestOpen(t, state, "workspace-rename-modal", appModalSizeSmall, workspaceRenameModalConfig)
		fieldID := modalEnterTestFieldID(t, w, "workspace-rename-name")
		if err := w.TestKey(fieldID, gui.KeyEnter, gui.ModNone); err != nil {
			t.Fatalf("Enter: %v", err)
		}
		w.TestRender(nil)
		if state.workspaceRename.err == nil {
			t.Fatal("Enter in workspace rename did not run submitWorkspaceRename")
		}
		if state.workspaceRename.busy {
			t.Fatal("invalid workspace rename should not start the rename task")
		}
	})

	t.Run("ticket label", func(t *testing.T) {
		state := navigationTestState(t)
		state.labelEditor = labelEditorState{
			open: true, workspace: ws, filename: "ticket.md",
			current: "Alpha", pending: "bad\nlabel", generation: 1,
		}
		w := modalTestOpen(t, state, "ticket-label-modal", appModalSizeSmall, ticketLabelModalConfig)
		fieldID := modalEnterTestFieldID(t, w, "ticket-label-search")
		if err := w.TestKey(fieldID, gui.KeyEnter, gui.ModNone); err != nil {
			t.Fatalf("Enter: %v", err)
		}
		w.TestRender(nil)
		if state.labelEditor.err == nil {
			t.Fatal("Enter in ticket label did not run applyTicketLabel")
		}
		if state.labelEditor.busy {
			t.Fatal("invalid ticket label should not start the label update task")
		}
	})

	t.Run("change review rule", func(t *testing.T) {
		state := navigationTestState(t)
		state.changeReview.ruleEditor = &changeReviewRuleEditor{
			open: true, pattern: "[", category: changereview.LayerDocs,
		}
		w := modalTestOpen(t, state, "change-review-rule-modal", appModalSizeLarge, changeReviewRuleModalConfig)
		fieldID := modalEnterTestFieldID(t, w, "change-review-rule-pattern")
		if err := w.TestKey(fieldID, gui.KeyEnter, gui.ModNone); err != nil {
			t.Fatalf("Enter: %v", err)
		}
		w.TestRender(nil)
		if state.changeReview.ruleEditor.errorText == "" {
			t.Fatal("Enter in Change Review rule did not run saveChangeReviewPathRule")
		}
	})
}

func TestWorkflowModalsRenderProgressInHeaderStrip(t *testing.T) {
	ws := workspace{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}

	t.Run("batch tickets", func(t *testing.T) {
		state := navigationTestState(t)
		state.batch = batchTicketState{
			open: true, step: "idea", workspaceID: ws.ID, workspace: ws,
			generation: 2, selected: "draft:0", generating: true,
			activity: initialProposalActivity("Preparing tickets"),
		}
		w := modalTestOpen(t, state, "batch-tickets-modal", appModalSizeExtraLarge, batchTicketModalConfig)
		modalTestAssertProgressStrip(t, w, "batch-tickets-modal", "batch-proposal-progress",
			"Preparing ticket proposals", "Preparing proposal", "In progress")
	})

	t.Run("quick request", func(t *testing.T) {
		state := navigationTestState(t)
		state.newWork = newWorkState{
			open: true, mode: "quick_request", step: "capture", generation: 4, busy: true,
		}
		w := modalTestOpen(t, state, "new-work-modal", appModalSizeLarge, newWorkModalConfig)
		modalTestAssertProgressStrip(t, w, "new-work-modal", "quick-request-progress",
			"Preparing Quick Request", "Understanding the original prompt", "In progress")
	})
}
