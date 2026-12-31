package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

func testTicketRowWindow(t *testing.T, state *appState) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return ticketListRowsView(win, gui.State[appState](win))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	return w
}

func resolveTicketRowMenuButton(t *testing.T, w *gui.Window, menuID string) string {
	t.Helper()
	suffix := ":" + menuID + ":button"
	for _, id := range w.EffectiveIDs() {
		if strings.HasSuffix(id, suffix) {
			return id
		}
	}
	t.Fatalf("ticket row menu button missing for %q; effective IDs: %v", menuID, w.EffectiveIDs())
	return ""
}

func TestTicketRowActionsKeepWorkVisibleAndMoveOthersIntoMenu(t *testing.T) {
	root := t.TempDir()
	ticketRoot := filepath.Join(root, "tickets")
	if err := os.MkdirAll(filepath.Join(ticketRoot, "alpha"), 0700); err != nil {
		t.Fatal(err)
	}
	draft := ticketfiles.Ticket{Name: "draft.md", Title: "Draft ticket", Status: "draft"}
	state := &appState{
		dataPath: featureDB(t), ticketRoot: ticketRoot,
		selectedWorkspace: "ws1",
		workspaces:        []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		tickets:           []ticketfiles.Ticket{draft},
	}
	w := testTicketRowWindow(t, state)
	layout := w.TestRender(nil)

	workID := stableWidgetID("ticket-work", draft.Name)
	workLayout := portsTestLayoutByLeaf(t, w, layout, workID)
	if !portsTestHasText(workLayout, "Work") || !strings.Contains(workLayout.Shape.ID, workID) {
		t.Fatalf("Work action should stay directly visible on the row: %+v", workLayout.Shape)
	}
	for _, leaf := range []string{stableWidgetID("ticket-label", draft.Name), stableWidgetID("ticket-cancel", draft.Name)} {
		if ids := w.ResolveID(leaf); len(ids) != 0 {
			t.Fatalf("%s should live in the row menu, not inline: %v", leaf, ids)
		}
	}

	menuID := stableWidgetID("ticket-actions-menu", draft.Name)
	menuButton := resolveTicketRowMenuButton(t, w, menuID)
	menuLayout, ok := layout.FindByID(menuButton)
	if !ok || menuLayout.Shape == nil {
		t.Fatalf("ticket row menu button layout missing for %s", menuButton)
	}
	if !layoutHasResourceContaining(menuLayout, "M2.5 4.5h11") {
		t.Fatal("ticket row menu button missing hamburger icon")
	}
	assertIconTint(t, menuLayout, appButtonTextColor(), "ticket row actions menu")

	if err := w.TestClick(menuButton); err != nil {
		t.Fatalf("open ticket row menu: %v", err)
	}
	layout = w.TestRender(nil)
	if !portsTestHasText(layout, "Change label…") || !portsTestHasText(layout, "Cancel ticket") {
		t.Fatalf("ticket row menu missing Change label/Cancel ticket; effective IDs: %v", w.EffectiveIDs())
	}

	labelItem := portsTestResolve(t, w, stableWidgetID("ticket-label", draft.Name))
	if err := w.TestClick(labelItem); err != nil {
		t.Fatalf("choose Change label: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		if !state.labelEditor.loading {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if !state.labelEditor.open || state.labelEditor.loading || state.labelEditor.err != nil ||
		state.labelEditor.filename != draft.Name || state.labelEditor.workspace.ID != "ws1" {
		t.Fatalf("Change label menu item did not open label editor: %+v", state.labelEditor)
	}
}

func TestTicketRowMenuResumeAndActiveSessionCancellationState(t *testing.T) {
	running := ticketfiles.Ticket{
		Name: "running.md", Title: "Running ticket", Status: "in_progress",
		HasWorkSession: true, WorkSessionID: "ses_running", OpencodeStatus: "ready_for_review",
	}
	state := &appState{
		selectedWorkspace: "ws1",
		workspaces:        []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		tickets:           []ticketfiles.Ticket{running},
		ticketStatus:      ticketStatusState{statuses: map[string]string{"ses_running": "waiting_for_input"}},
	}
	w := testTicketRowWindow(t, state)
	layout := w.TestRender(nil)
	workLayout := portsTestLayoutByLeaf(t, w, layout, stableWidgetID("ticket-work", running.Name))
	if !portsTestHasText(workLayout, "Resume") {
		t.Fatal("session-backed ticket should keep Resume directly visible")
	}
	menuID := stableWidgetID("ticket-actions-menu", running.Name)
	if err := w.TestClick(resolveTicketRowMenuButton(t, w, menuID)); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	if !portsTestHasText(layout, "Change label…") || !portsTestHasText(layout, "Cancel ticket unavailable while the session is active.") {
		t.Fatalf("active-session menu missing label action or cancellation explanation; ids: %v", w.EffectiveIDs())
	}
	if ids := w.ResolveID(stableWidgetID("ticket-cancel", running.Name)); len(ids) != 0 {
		t.Fatalf("active-session ticket should not offer Cancel ticket: %v", ids)
	}
}

func TestCompletedTicketRowResumeAvailabilityAcrossScopes(t *testing.T) {
	archivedAt := time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC)
	cases := []struct {
		name       string
		ticket     ticketfiles.Ticket
		archived   bool
		wantResume bool
	}{
		{
			name: "active done with session",
			ticket: ticketfiles.Ticket{
				Name: "done.md", Title: "Done ticket", Status: "done",
				HasWorkSession: true, WorkSessionID: "ses_done",
			},
			wantResume: true,
		},
		{
			name:   "active done without session",
			ticket: ticketfiles.Ticket{Name: "done.md", Title: "Done ticket", Status: "done"},
		},
		{
			name: "active cancelled with session",
			ticket: ticketfiles.Ticket{
				Name: "cancelled.md", Title: "Cancelled ticket", Status: "cancelled",
				HasWorkSession: true, WorkSessionID: "ses_cancelled",
			},
			wantResume: true,
		},
		{
			name:   "active cancelled without session",
			ticket: ticketfiles.Ticket{Name: "cancelled.md", Title: "Cancelled ticket", Status: "cancelled"},
		},
		{
			name: "archived done with session",
			ticket: ticketfiles.Ticket{
				Name: "done.md", Title: "Done ticket", Status: "done",
				HasWorkSession: true, WorkSessionID: "ses_done", ArchivedAt: archivedAt,
			},
			archived:   true,
			wantResume: true,
		},
		{
			name: "archived done without session",
			ticket: ticketfiles.Ticket{
				Name: "done.md", Title: "Done ticket", Status: "done", ArchivedAt: archivedAt,
			},
			archived: true,
		},
		{
			name: "archived cancelled with session",
			ticket: ticketfiles.Ticket{
				Name: "cancelled.md", Title: "Cancelled ticket", Status: "cancelled",
				HasWorkSession: true, WorkSessionID: "ses_cancelled", ArchivedAt: archivedAt,
			},
			archived:   true,
			wantResume: true,
		},
		{
			name: "archived cancelled without session",
			ticket: ticketfiles.Ticket{
				Name: "cancelled.md", Title: "Cancelled ticket", Status: "cancelled", ArchivedAt: archivedAt,
			},
			archived: true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := &appState{
				selectedWorkspace: "ws1", archived: tc.archived,
				workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
				tickets:    []ticketfiles.Ticket{tc.ticket},
			}
			w := testTicketRowWindow(t, state)
			layout := w.TestRender(nil)
			workID := stableWidgetID("ticket-work", tc.ticket.Name)
			if !tc.wantResume {
				if ids := w.ResolveID(workID); len(ids) != 0 {
					t.Fatalf("ticket row should not expose Work/Resume: %v", ids)
				}
				return
			}
			workLayout := portsTestLayoutByLeaf(t, w, layout, workID)
			if !portsTestHasText(workLayout, "Resume") || workLayout.Shape == nil || workLayout.Shape.Disabled {
				t.Fatalf("completed ticket row should expose enabled Resume: %+v", workLayout.Shape)
			}
			if tc.archived && !portsTestHasText(layout, "Jan 2, 2026") {
				t.Fatal("archived done row should keep its archive date visible")
			}
		})
	}
}

func TestArchivedTicketRowMenuOffersRestoreAndKeepsDate(t *testing.T) {
	cancelled := ticketfiles.Ticket{
		Name: "cancelled.md", Title: "Cancelled ticket", Status: "cancelled",
		ArchivedAt: time.Date(2026, time.January, 2, 12, 0, 0, 0, time.UTC),
	}
	state := &appState{
		selectedWorkspace: "ws1", archived: true,
		workspaces: []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		tickets:    []ticketfiles.Ticket{cancelled},
	}
	w := testTicketRowWindow(t, state)
	layout := w.TestRender(nil)
	if ids := w.ResolveID(stableWidgetID("ticket-work", cancelled.Name)); len(ids) != 0 {
		t.Fatalf("archived ticket row should not show Work/Resume: %v", ids)
	}
	if !portsTestHasText(layout, "Jan 2, 2026") {
		t.Fatal("archived row should keep its archive date visible")
	}
	menuID := stableWidgetID("ticket-actions-menu", cancelled.Name)
	if err := w.TestClick(resolveTicketRowMenuButton(t, w, menuID)); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	if !portsTestHasText(layout, "Change label…") || !portsTestHasText(layout, "Restore ticket") {
		t.Fatalf("archived cancelled ticket menu missing actions; ids: %v", w.EffectiveIDs())
	}
	if ids := w.ResolveID(stableWidgetID("ticket-restore", cancelled.Name)); len(ids) != 1 {
		t.Fatalf("Restore ticket menu item missing: %v", ids)
	}
}

func TestTicketRowMenuButtonMatchesActionHeightAndCentersIcon(t *testing.T) {
	root := t.TempDir()
	ticketRoot := filepath.Join(root, "tickets")
	if err := os.MkdirAll(filepath.Join(ticketRoot, "alpha"), 0700); err != nil {
		t.Fatal(err)
	}
	draft := ticketfiles.Ticket{Name: "draft.md", Title: "Draft ticket", Status: "draft"}
	state := &appState{
		dataPath: featureDB(t), ticketRoot: ticketRoot,
		selectedWorkspace: "ws1",
		workspaces:        []workspace{{ID: "ws1", Name: "Alpha", Slug: "alpha"}},
		tickets:           []ticketfiles.Ticket{draft},
	}
	w := testTicketRowWindow(t, state)
	layout := w.TestRender(nil)
	workLayout := portsTestLayoutByLeaf(t, w, layout, stableWidgetID("ticket-work", draft.Name))
	menuID := stableWidgetID("ticket-actions-menu", draft.Name)
	menuButton := resolveTicketRowMenuButton(t, w, menuID)
	menuLayout, ok := layout.FindByID(menuButton)
	if !ok || menuLayout.Shape == nil {
		t.Fatalf("ticket row menu button layout missing for %s", menuButton)
	}
	if diff := menuLayout.Shape.Height - workLayout.Shape.Height; diff < -0.01 || diff > 0.01 {
		t.Fatalf("menu button height = %.2f, want Work button height %.2f",
			menuLayout.Shape.Height, workLayout.Shape.Height)
	}
	if diff := menuLayout.Shape.Width - menuLayout.Shape.Height; diff < -0.01 || diff > 0.01 {
		t.Fatalf("menu button should stay square: width=%.2f height=%.2f",
			menuLayout.Shape.Width, menuLayout.Shape.Height)
	}
	if len(menuLayout.Children) == 0 || menuLayout.Children[0].Shape == nil ||
		len(menuLayout.Children[0].Children) == 0 || menuLayout.Children[0].Children[0].Shape == nil {
		t.Fatal("menu button icon layout missing")
	}
	icon := menuLayout.Children[0].Children[0].Shape
	button := menuLayout.Shape
	iconCenterX := icon.X + icon.Width/2
	iconCenterY := icon.Y + icon.Height/2
	buttonCenterX := button.X + button.Width/2
	buttonCenterY := button.Y + button.Height/2
	if diff := iconCenterX - buttonCenterX; diff < -0.01 || diff > 0.01 {
		t.Fatalf("menu icon center x = %.2f, button center x = %.2f", iconCenterX, buttonCenterX)
	}
	if diff := iconCenterY - buttonCenterY; diff < -0.01 || diff > 0.01 {
		t.Fatalf("menu icon center y = %.2f, button center y = %.2f", iconCenterY, buttonCenterY)
	}
}
