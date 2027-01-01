package ui

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	"github.com/go-gui-org/go-gui/gui"
)

func featurePendingInputsServer(t *testing.T, responses map[string]func(http.ResponseWriter)) (*opencode.OpenCodeClient, func()) {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, ok := responses[r.Method+" "+r.URL.Path]
		if !ok {
			http.Error(w, "unexpected request "+r.Method+" "+r.URL.Path, http.StatusInternalServerError)
			return
		}
		handler(w)
	}))
	client := &opencode.OpenCodeClient{BaseURL: server.URL, Client: server.Client()}
	return client, server.Close
}

func featureJSONResponse(body string) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, body)
	}
}

func featureStatusResponse(code int) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		http.Error(w, "error", code)
	}
}

func TestReadTrackedSessionsOrdersRowsAndPreservesOwnerFields(t *testing.T) {
	dbPath := featureDB(t)
	featureExec(t, dbPath, `INSERT INTO sessions(open_code_session_id, owner_workspace_id, owner_task_id, directory, last_known_status, created_at, updated_at)
		VALUES ('ses_second', 'ws1', NULL, '/first', 'running', 2, 1),
		       ('ses_first', NULL, 'task1', '/repo', 'missing', 1, 1),
		       ('ses_third', 'ws2', 'task2', '', '', 3, 1)`)
	sessions, err := readTrackedSessions(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 3 {
		t.Fatalf("sessions: %+v", sessions)
	}
	if sessions[0].SessionID != "ses_first" || sessions[0].OwnerWorkspaceID != "" ||
		sessions[0].OwnerTaskID != "task1" || sessions[0].Directory != "/repo" ||
		sessions[0].LastKnownStatus != "missing" {
		t.Fatalf("first session: %+v", sessions[0])
	}
	if sessions[1].SessionID != "ses_second" || sessions[1].OwnerWorkspaceID != "ws1" ||
		sessions[1].OwnerTaskID != "" || sessions[1].LastKnownStatus != "running" {
		t.Fatalf("second session: %+v", sessions[1])
	}
	if sessions[2].SessionID != "ses_third" || sessions[2].Directory != "" || sessions[2].LastKnownStatus != "" {
		t.Fatalf("third session: %+v", sessions[2])
	}
}

func TestPendingInputRequestIDUsesKnownFieldsWithFallback(t *testing.T) {
	cases := []struct {
		value any
		want  string
	}{
		{map[string]any{"id": "perm_1"}, "perm_1"},
		{map[string]any{"requestID": "req_2"}, "req_2"},
		{map[string]any{"id": "  ", "requestID": "req_3"}, "req_3"},
		{map[string]any{"id": 7}, "request"},
		{map[string]any{}, "request"},
		{"string", "request"},
		{nil, "request"},
	}
	for _, item := range cases {
		if got := pendingInputRequestID(item.value); got != item.want {
			t.Fatalf("pendingInputRequestID(%#v) = %q want %q", item.value, got, item.want)
		}
	}
}

func TestPendingInputsForSessionCollectsPermissionsAndForms(t *testing.T) {
	client, closeServer := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/session/ses_test/permission": featureJSONResponse(`{"data":[{"id":"permission-1"},{"requestID":"permission-2"},{"other":true}]}`),
		"GET /api/session/ses_test/form":       featureJSONResponse(`{"data":[{"id":"form-1"}]}`),
	})
	defer closeServer()
	requests, err := pendingInputsForSession(client, "ses_test")
	if err != nil {
		t.Fatal(err)
	}
	want := []pendingInputRequest{
		{Kind: "permission", ID: "permission-1"},
		{Kind: "permission", ID: "permission-2"},
		{Kind: "permission", ID: "request"},
		{Kind: "form", ID: "form-1"},
	}
	if len(requests) != len(want) {
		t.Fatalf("requests: %+v", requests)
	}
	for i := range want {
		if requests[i] != want[i] {
			t.Fatalf("request %d = %+v want %+v", i, requests[i], want[i])
		}
	}

	emptyClient, closeEmpty := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/session/ses_empty/permission": featureJSONResponse(`{"data":[]}`),
		"GET /api/session/ses_empty/form":       featureJSONResponse(`{"data":[]}`),
	})
	defer closeEmpty()
	if requests, err := pendingInputsForSession(emptyClient, "ses_empty"); err != nil || len(requests) != 0 {
		t.Fatalf("empty session: %+v, %v", requests, err)
	}

	notFound, closeNotFound := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/session/ses_retired/permission": featureStatusResponse(http.StatusNotFound),
	})
	defer closeNotFound()
	if requests, err := pendingInputsForSession(notFound, "ses_retired"); err != nil || len(requests) != 0 {
		t.Fatalf("404 permission should retire silently: %+v, %v", requests, err)
	}

	formNotFound, closeFormNotFound := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/session/ses_form/permission": featureJSONResponse(`{"data":[{"id":"permission-1"}]}`),
		"GET /api/session/ses_form/form":       featureStatusResponse(http.StatusNotFound),
	})
	defer closeFormNotFound()
	if requests, err := pendingInputsForSession(formNotFound, "ses_form"); err != nil || len(requests) != 0 {
		t.Fatalf("404 form should retire whole session silently: %+v, %v", requests, err)
	}

	broken, closeBroken := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/session/ses_broken/permission": featureStatusResponse(http.StatusInternalServerError),
	})
	defer closeBroken()
	if _, err := pendingInputsForSession(broken, "ses_broken"); err == nil ||
		err.Error() != "OpenCode API returned HTTP 500 Internal Server Error" {
		t.Fatalf("500 error: %v", err)
	}

	invalidShape, closeInvalid := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/session/ses_invalid/permission": featureJSONResponse(`{"data":{"not":"list"}}`),
	})
	defer closeInvalid()
	if _, err := pendingInputsForSession(invalidShape, "ses_invalid"); err == nil ||
		err.Error() != "invalid OpenCode response: expected list" {
		t.Fatalf("invalid list error: %v", err)
	}
}

func TestCollectPendingInputsMapsQuickRequestsWorkTicketsAndOrphans(t *testing.T) {
	root := t.TempDir()
	dbPath := featureDB(t)
	home := filepath.Join(root, "home")
	featureExec(t, dbPath, `INSERT INTO workspaces(id, name, slug, home_path, kind, status, created_at)
		VALUES ('ws-alpha', 'Alpha', 'alpha', ?, 'regular', 'active', 1),
		       ('ws-quick', 'Quick Requests', 'quick-requests', ?, 'quick_requests', 'active', 1)`, home, home)
	featureExec(t, dbPath, `INSERT INTO tasks(id, workspace_id, name, slug, home_path, created_at, quick_request_created_at)
		VALUES ('quick-task', 'ws-quick', 'Quick Request 4', 'quick-4', ?, 1, 1)`, home)
	featureExec(t, dbPath, `INSERT INTO quick_request_prompts(task_id, original_prompt, starting_prompt, created_at, updated_at)
		VALUES ('quick-task', 'Fix   the login redirect loop and add a regression test', 'Fix the login', 1, 1)`)
	featureExec(t, dbPath, `INSERT INTO sessions(open_code_session_id, owner_workspace_id, owner_task_id, directory, last_known_status, created_at, updated_at)
		VALUES ('ses_quick', 'ws-quick', 'quick-task', ?, 'running', 1, 1)`, home)
	ticketRoot := filepath.Join(root, "workspace-tickets")
	featureWriteFile(t, filepath.Join(ticketRoot, "alpha", "ticket.md"),
		"---\ntitle: Ticket Title\nstatus: in_progress\nwork_session_id: ses_ticket\n---\nBody\n")
	featureWriteFile(t, filepath.Join(ticketRoot, "alpha", "archived", "old.md"),
		"---\ntitle: Archived Ticket\nstatus: cancelled\nwork_session_id: ses_archived\n---\nBody\n")
	featureWriteFile(t, filepath.Join(ticketRoot, "alpha", "untitled.md"),
		"---\nstatus: draft\nwork_session_id: ses_untitled\n---\nBody\n")

	client, closeServer := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/session/ses_quick/permission":    featureJSONResponse(`{"data":[{"id":"quick-perm"}]}`),
		"GET /api/session/ses_quick/form":          featureJSONResponse(`{"data":[]}`),
		"GET /api/session/ses_ticket/permission":   featureJSONResponse(`{"data":[]}`),
		"GET /api/session/ses_ticket/form":         featureJSONResponse(`{"data":[{"requestID":"ticket-form"}]}`),
		"GET /api/session/ses_archived/permission": featureJSONResponse(`{"data":[{"id":"archived-perm"}]}`),
		"GET /api/session/ses_archived/form":       featureJSONResponse(`{"data":[]}`),
		"GET /api/session/ses_untitled/permission": featureJSONResponse(`{"data":[{"id":"untitled-perm"}]}`),
		"GET /api/session/ses_untitled/form":       featureJSONResponse(`{"data":[]}`),
		"GET /api/session/ses_orphan/form":         featureJSONResponse(`{"data":[{"id":"orphan-perm"}]}`),
		"GET /api/session/ses_orphan/permission":   featureJSONResponse(`{"data":[]}`),
		"GET /api/session/ses_retired/permission":  featureStatusResponse(http.StatusNotFound),
	})
	defer closeServer()

	sessions := []trackedOpenCodeSession{
		{SessionID: "ses_missing", LastKnownStatus: "missing"},
		{SessionID: "ses_retired", LastKnownStatus: "running"},
		{SessionID: "ses_orphan", Directory: "/repo/orphan", LastKnownStatus: "running"},
		{SessionID: "ses_ticket", OwnerWorkspaceID: "ws-alpha", LastKnownStatus: "running"},
		{SessionID: "ses_quick", OwnerTaskID: "quick-task", LastKnownStatus: "running"},
		{SessionID: "ses_archived", OwnerWorkspaceID: "ws-alpha", LastKnownStatus: "running"},
		{SessionID: "ses_untitled", OwnerWorkspaceID: "ws-alpha", LastKnownStatus: "running"},
	}
	rows, err := collectPendingInputs(dbPath, ticketRoot, client, sessions)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 {
		t.Fatalf("rows: %+v", rows)
	}
	labels := make([]string, len(rows))
	for i, row := range rows {
		labels[i] = row.Label
	}
	// Rows sort by label: "Archived...", "Fix...", "Ticket...", "untitled...", "ses_orphan".
	bySession := map[string]pendingInputSession{}
	for _, row := range rows {
		bySession[row.SessionID] = row
	}
	if _, exists := bySession["ses_missing"]; exists {
		t.Fatal("missing session was inspected")
	}
	if _, exists := bySession["ses_retired"]; exists {
		t.Fatal("404 session was reported")
	}
	quick := bySession["ses_quick"]
	if quick.Quick == nil || quick.Quick.TaskID != "quick-task" || quick.Label != "Fix the login redirect loop and add a regression test · Quick Request" ||
		quick.WorkspaceID != "" || quick.Filename != "" {
		t.Fatalf("quick row: %+v quick=%+v", quick, quick.Quick)
	}
	if len(quick.Requests) != 1 || quick.Requests[0] != (pendingInputRequest{Kind: "permission", ID: "quick-perm"}) {
		t.Fatalf("quick requests: %+v", quick.Requests)
	}
	ticketRow := bySession["ses_ticket"]
	if ticketRow.Quick != nil || ticketRow.WorkspaceID != "ws-alpha" || ticketRow.Filename != "ticket.md" ||
		ticketRow.Workspace.Name != "Alpha" || ticketRow.Label != "Ticket Title · Alpha" {
		t.Fatalf("ticket row: %+v", ticketRow)
	}
	if len(ticketRow.Requests) != 1 || ticketRow.Requests[0] != (pendingInputRequest{Kind: "form", ID: "ticket-form"}) {
		t.Fatalf("ticket requests: %+v", ticketRow.Requests)
	}
	archivedRow := bySession["ses_archived"]
	if archivedRow.WorkspaceID != "ws-alpha" || archivedRow.Filename != "old.md" || archivedRow.Label != "Archived Ticket · Alpha" {
		t.Fatalf("archived row: %+v", archivedRow)
	}
	untitled := bySession["ses_untitled"]
	if untitled.Filename != "untitled.md" || untitled.Label != "untitled · Alpha" {
		t.Fatalf("untitled row: %+v", untitled)
	}
	orphan := bySession["ses_orphan"]
	if orphan.Label != "ses_orphan" || orphan.Quick != nil || orphan.WorkspaceID != "" ||
		orphan.Filename != "" || orphan.Directory != "/repo/orphan" {
		t.Fatalf("orphan row: %+v", orphan)
	}
	for i := 0; i < len(labels)-1; i++ {
		if labels[i] > labels[i+1] {
			t.Fatalf("rows not sorted by label: %v", labels)
		}
	}
}

func TestCollectPendingInputsFailsWholePassOnApiError(t *testing.T) {
	dbPath := featureDB(t)
	client, closeServer := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/session/ses_ok/permission":   featureJSONResponse(`{"data":[{"id":"p"}]}`),
		"GET /api/session/ses_ok/form":         featureJSONResponse(`{"data":[]}`),
		"GET /api/session/ses_fail/permission": featureStatusResponse(http.StatusBadGateway),
	})
	defer closeServer()
	sessions := []trackedOpenCodeSession{
		{SessionID: "ses_ok", LastKnownStatus: "running"},
		{SessionID: "ses_fail", LastKnownStatus: "running"},
	}
	rows, err := collectPendingInputs(dbPath, filepath.Join(t.TempDir(), "tickets"), client, sessions)
	if err == nil || !strings.Contains(err.Error(), "HTTP 502 Bad Gateway") || len(rows) != 0 {
		t.Fatalf("collect failure: rows=%+v err=%v", rows, err)
	}
}

func TestPendingInputsHelpersAndFailureRetainsBannerRows(t *testing.T) {
	rows := []pendingInputSession{
		{
			SessionID: "ses_ticket", Label: "Ticket Title · Alpha", WorkspaceID: "ws1", Filename: "ticket.md",
			Requests: []pendingInputRequest{{Kind: "permission", ID: "perm_1"}, {Kind: "form", ID: "form_2"}},
		},
	}
	if got := pendingInputRequestsText(rows[0]); got != "permission perm_1, form form_2" {
		t.Fatalf("requests text: %q", got)
	}
	if got := pendingInputRequestsText(pendingInputSession{}); got != "" {
		t.Fatalf("empty requests text: %q", got)
	}
	if pendingInputsSignature(nil) != "" {
		t.Fatal("empty signature")
	}
	signature := pendingInputsSignature(rows)
	if !strings.Contains(signature, "ses_ticket|Ticket Title · Alpha|permission:perm_1|form:form_2|Ticket Title|Alpha\n") {
		t.Fatalf("signature: %q", signature)
	}
	changed := rows
	changed[0].Requests = []pendingInputRequest{{Kind: "permission", ID: "perm_1"}}
	if pendingInputsSignature(changed) == signature {
		t.Fatal("signature ignored changing requests")
	}

	state := &appState{
		pendingInputs: pendingInputsState{
			rows:      rows,
			signature: signature,
			stop:      make(chan struct{}),
			polling:   true,
		},
		work: workbenchState{SessionID: "ses_ticket"},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 420, Height: 320,
		OnInit: func(w *gui.Window) {
			w.SetView(func(w *gui.Window) gui.View {
				current := gui.State[appState](w)
				banner := pendingInputsBannerView(w, current)
				work := workPagePendingInputsView(current)
				var views []gui.View
				if banner != nil {
					views = append(views, banner)
				}
				if work != nil {
					views = append(views, work)
				}
				return gui.Column(gui.ContainerCfg{Content: views})
			})
		},
	})
	w.TestRender(nil)
	for _, id := range []string{
		"pending-inputs-banner", "pending-inputs-heading",
		stableWidgetID("pending-input-session", "ses_ticket"),
		"work-pending-inputs",
	} {
		if ids := w.ResolveID(id); len(ids) == 0 {
			t.Fatalf("missing pending UI id %s", id)
		}
	}
	if len(w.ResolveID("pending-inputs-unavailable")) != 0 {
		t.Fatal("unavailable notice rendered before failure")
	}

	applyPendingInputPollResult(w, state.pendingInputs.stop, nil, errors.New("OpenCode API returned HTTP 500 Internal Server Error"))
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if current.pendingInputs.message != "" {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	state = gui.State[appState](w)
	if state.pendingInputs.message != "OpenCode API returned HTTP 500 Internal Server Error" {
		t.Fatalf("failure message: %q", state.pendingInputs.message)
	}
	if len(state.pendingInputs.rows) != 1 || state.pendingInputs.rows[0].SessionID != "ses_ticket" {
		t.Fatalf("failure cleared rows: %+v", state.pendingInputs.rows)
	}
	w.TestRender(nil)
	if len(w.ResolveID("pending-inputs-unavailable")) == 0 {
		t.Fatal("unavailable notice not rendered on failure")
	}
	if len(w.ResolveID("pending-inputs-banner")) == 0 || len(w.ResolveID("pending-inputs-heading")) == 0 {
		t.Fatal("banner rows disappeared on failure")
	}
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, "Can't check which sessions need input") ||
		!portsTestHasText(layout, "1 session needs your input") {
		t.Fatalf("failure and waiting headings missing: %v", w.EffectiveIDs())
	}

	// The work page shows details only for the active work session.
	state.work.SessionID = "ses_other"
	w.TestRender(nil)
	if len(w.ResolveID("work-pending-inputs")) != 0 {
		t.Fatal("work pending details shown for an unrelated session")
	}
	state.work.SessionID = "ses_ticket"
	w.TestRender(nil)
	if len(w.ResolveID("work-pending-inputs")) == 0 {
		t.Fatal("work pending details missing for active session")
	}

	// A later successful pass clears the unavailable notice and replaces rows.
	applyPendingInputPollResult(w, state.pendingInputs.stop, nil, nil)
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if current.pendingInputs.message == "" {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	state = gui.State[appState](w)
	if state.pendingInputs.message != "" || len(state.pendingInputs.rows) != 0 {
		t.Fatalf("successful pass did not clear failure: %+v", state.pendingInputs)
	}
	w.TestRender(nil)
	if len(w.ResolveID("pending-inputs-banner")) != 0 || len(w.ResolveID("pending-inputs-unavailable")) != 0 {
		t.Fatal("banner remained after successful empty pass")
	}

	// A stale poll result from a stopped poller is ignored.
	oldStop := make(chan struct{})
	state.pendingInputs.stop = make(chan struct{})
	applyPendingInputPollResult(w, oldStop, rows, errors.New("stale"))
	for i := 0; i < 5; i++ {
		w.PumpFrame()
		w.TestRender(nil)
	}
	if state.pendingInputs.message != "" || len(state.pendingInputs.rows) != 0 {
		t.Fatalf("stale poll result mutated state: %+v", state.pendingInputs)
	}
}

func TestPendingInputOrphanClickOpensStandaloneTerminalWorkbench(t *testing.T) {
	// Keep terminal launch resolution deterministic and offline in tests.
	binDir := t.TempDir()
	homeDir := t.TempDir()
	t.Setenv("PATH", binDir)
	t.Setenv("HOME", homeDir)
	t.Setenv("OPENCODE_BIN", "")
	orphanDir := t.TempDir()

	orphan := pendingInputSession{
		SessionID: "ses_orphan", Label: "ses_orphan", Directory: orphanDir,
		Requests: []pendingInputRequest{{Kind: "permission", ID: "perm_1"}},
	}
	state := &appState{
		pendingInputs: pendingInputsState{rows: []pendingInputSession{orphan}},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				current := gui.State[appState](win)
				if current.work.Active && current.showWorkPage {
					return ticketWorkPage(win, current)
				}
				return gui.Column(gui.ContainerCfg{Content: []gui.View{pendingInputsBannerView(win, current)}})
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	bannerLeaf := stableWidgetID("pending-input-session", "ses_orphan")
	ids := w.ResolveID(bannerLeaf)
	if len(ids) == 0 {
		t.Fatal("pending input button missing")
	}
	if err := w.TestClick(ids[0]); err != nil {
		t.Fatal(err)
	}
	current := gui.State[appState](w)
	work := current.work
	if !work.Active || !work.Standalone || !current.showWorkPage {
		t.Fatalf("standalone workbench not active: %+v showWorkPage=%v", work, current.showWorkPage)
	}
	if current.showRepositories || current.showPullRequests || current.showPorts || current.activeQuickRequestID != "" {
		t.Fatalf("other destinations remained active: repos=%v prs=%v ports=%v quick=%q",
			current.showRepositories, current.showPullRequests, current.showPorts, current.activeQuickRequestID)
	}
	if work.SessionID != "ses_orphan" || work.ActiveSessionID != "ses_orphan" ||
		work.Directory != orphanDir || work.ActiveTab != "terminal" || work.TicketName != "" ||
		work.WorkspaceID != "" || work.ProjectDirectory != "" {
		t.Fatalf("standalone work state: %+v", work)
	}
	if len(work.OpenSessions) != 1 || work.OpenSessions[0].SessionID != "ses_orphan" ||
		work.OpenSessions[0].Directory != orphanDir {
		t.Fatalf("standalone tabs: %+v", work.OpenSessions)
	}
	entry := current.terminals["ses_orphan"]
	if entry == nil || entry.Directory != orphanDir {
		t.Fatalf("standalone terminal launch entry: %+v", entry)
	}

	// The launch resolves off-thread and fails cleanly without an OpenCode
	// binary; the standalone surface must stay on the terminal error state.
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current = gui.State[appState](w)
		entry = current.terminals["ses_orphan"]
		if entry != nil && !entry.Loading && entry.Err != nil {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if entry == nil || entry.Loading || entry.Err == nil {
		t.Fatalf("standalone terminal error not reported: %+v", entry)
	}
	w.TestRender(nil)
	for _, leaf := range []string{
		stableWidgetID("work-tab-opencode", "ses_orphan"),
		stableWidgetID("close-tab", stableWidgetID("work-tab-opencode", "ses_orphan")),
		"work-pending-inputs",
		"work-opencode-terminal",
		"restart-work-terminal",
	} {
		if len(w.ResolveID(leaf)) == 0 {
			t.Fatalf("standalone workbench missing %q", leaf)
		}
	}
	for _, leaf := range []string{
		"work-tab-ticket", "work-tab-change-review", "work-tab-docs",
		"new-ticket-session", "refresh-workbench", "retry-workbench",
	} {
		if len(w.ResolveID(leaf)) != 0 {
			t.Fatalf("standalone workbench unexpectedly rendered %q", leaf)
		}
	}

	// Closing the only standalone tab closes the standalone workbench.
	closeLeaf := stableWidgetID("close-tab", stableWidgetID("work-tab-opencode", "ses_orphan"))
	closeIDs := w.ResolveID(closeLeaf)
	if err := w.TestClick(closeIDs[0]); err != nil {
		t.Fatal(err)
	}
	current = gui.State[appState](w)
	if current.work.Active || current.showWorkPage {
		t.Fatalf("closing standalone tab left workbench active: %+v", current.work)
	}
}

func TestPendingInputSessionButtonsOpenTicketWorkbenchAndQuickRequestPage(t *testing.T) {
	// Keep terminal launch resolution deterministic and offline in tests.
	binDir := t.TempDir()
	homeDir := t.TempDir()
	t.Setenv("PATH", binDir)
	t.Setenv("HOME", homeDir)
	t.Setenv("OPENCODE_BIN", "")

	t.Run("ticket-owned row opens ticket workbench", func(t *testing.T) {
		previous := openWorkSessionForUI
		t.Cleanup(func() { openWorkSessionForUI = previous })
		ticketRoot := t.TempDir()
		featureWriteFile(t, filepath.Join(ticketRoot, "alpha", "ticket.md"),
			"---\ntitle: Ticket Title\nstatus: draft\nwork_session_id: ses_ticket\n---\nBody\n")
		openWorkSessionForUI = func(_ string, _ string, w workspace, filename string, _ workSessionOptions) (workResult, error) {
			return workResult{
				WorkspaceID: w.ID, WorkspaceName: w.Name, TicketName: filename, TicketTitle: "Ticket Title",
			}, nil
		}
		ws := workspace{ID: "ws-alpha", Name: "Alpha", Slug: "alpha"}
		row := pendingInputSession{
			SessionID: "ses_ticket", Title: "Ticket Title", Context: "Alpha", Label: "Ticket Title · Alpha",
			WorkspaceID: ws.ID, Filename: "ticket.md", Workspace: ws,
			Requests: []pendingInputRequest{{Kind: "permission", ID: "perm_1"}},
		}
		state := &appState{
			ticketRoot:    ticketRoot,
			workspaces:    []workspace{ws},
			terminals:     map[string]*opencodeTerminal{},
			pendingInputs: pendingInputsState{rows: []pendingInputSession{row}},
		}
		w := gui.NewTestWindow(t, gui.WindowCfg{
			State: state, Width: 900, Height: 600,
			OnInit: func(w *gui.Window) {
				w.SetView(func(win *gui.Window) gui.View {
					current := gui.State[appState](win)
					if current.work.Active && current.showWorkPage {
						return ticketWorkPage(win, current)
					}
					return gui.Column(gui.ContainerCfg{Content: []gui.View{pendingInputsBannerView(win, current)}})
				})
			},
		})
		w.SetSvgParser(featureSVGParser{})
		w.TestRender(nil)
		ids := w.ResolveID(stableWidgetID("pending-input-session", "ses_ticket"))
		if len(ids) == 0 {
			t.Fatalf("ticket pending input button missing: %v", w.EffectiveIDs())
		}
		if err := w.TestClick(ids[0]); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			w.PumpFrame()
			w.TestRender(nil)
			current := gui.State[appState](w)
			if current.work.Active && current.work.TicketName == "ticket.md" && !current.work.Loading {
				break
			}
			time.Sleep(2 * time.Millisecond)
		}
		current := gui.State[appState](w)
		if !current.showWorkPage || !current.work.Active || current.work.Standalone ||
			current.work.WorkspaceID != ws.ID || current.work.TicketName != "ticket.md" ||
			current.work.TicketTitle != "Ticket Title" || current.work.Error != nil {
			t.Fatalf("ticket workbench not open from pending input row: show=%v work=%+v", current.showWorkPage, current.work)
		}
		if current.selectedWorkspace != ws.ID || current.activeQuickRequestID != "" || current.showQuickRequests ||
			current.showRepositories || current.showPullRequests || current.showPorts {
			t.Fatalf("ticket click left extra destinations active: selected=%q quick=%q showQuick=%v repos=%v prs=%v ports=%v",
				current.selectedWorkspace, current.activeQuickRequestID, current.showQuickRequests,
				current.showRepositories, current.showPullRequests, current.showPorts)
		}
	})

	t.Run("Quick Request row opens Quick Request page", func(t *testing.T) {
		record := quickRequestRecord{
			TaskID: "quick-task", Name: "Fix login redirect", OriginalPrompt: "Fix the login redirect loop",
			SessionID: "ses_quick", Directory: t.TempDir(),
		}
		row := pendingInputSession{
			SessionID: "ses_quick", Title: quickRequestTitle(record), Context: "Quick Request",
			Label: quickRequestTitle(record) + " · Quick Request", Quick: &record,
			Requests: []pendingInputRequest{{Kind: "form", ID: "form_1"}},
		}
		state := &appState{
			terminals:     map[string]*opencodeTerminal{},
			pendingInputs: pendingInputsState{rows: []pendingInputSession{row}},
		}
		w := gui.NewTestWindow(t, gui.WindowCfg{
			State: state, Width: 900, Height: 600,
			OnInit: func(w *gui.Window) {
				w.SetView(func(win *gui.Window) gui.View {
					current := gui.State[appState](win)
					return gui.Column(gui.ContainerCfg{Content: []gui.View{pendingInputsBannerView(win, current)}})
				})
			},
		})
		w.SetSvgParser(featureSVGParser{})
		w.TestRender(nil)
		ids := w.ResolveID(stableWidgetID("pending-input-session", "ses_quick"))
		if len(ids) == 0 {
			t.Fatalf("Quick Request pending input button missing: %v", w.EffectiveIDs())
		}
		if err := w.TestClick(ids[0]); err != nil {
			t.Fatal(err)
		}
		current := gui.State[appState](w)
		if current.activeQuickRequestID != record.TaskID || !current.showQuickRequests ||
			current.currentDestination() != destinationQuickRequests {
			t.Fatalf("Quick Request page not open: active=%q show=%v destination=%q",
				current.activeQuickRequestID, current.showQuickRequests, current.currentDestination())
		}
		if current.quickPage.TaskID != record.TaskID || current.quickPage.Name != quickRequestTitle(record) ||
			current.quickPage.SessionID != record.SessionID || current.quickPage.Directory != record.Directory ||
			current.quickPage.generation == 0 {
			t.Fatalf("Quick Request page state: %+v", current.quickPage)
		}
		if current.showRepositories || current.showPullRequests || current.showPorts || current.showWorkspaces ||
			current.showWorkPage || current.showTicketsDestination {
			t.Fatalf("Quick Request click left extra destinations active: repos=%v prs=%v ports=%v workspaces=%v work=%v tickets=%v",
				current.showRepositories, current.showPullRequests, current.showPorts, current.showWorkspaces,
				current.showWorkPage, current.showTicketsDestination)
		}
		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			w.PumpFrame()
			w.TestRender(nil)
			current = gui.State[appState](w)
			entry := current.terminals[record.SessionID]
			if entry != nil && !entry.Loading && entry.Err != nil && !current.quickPage.Loading {
				break
			}
			time.Sleep(2 * time.Millisecond)
		}
		entry := current.terminals[record.SessionID]
		if entry == nil || entry.Loading || entry.Err == nil {
			t.Fatalf("offline Quick Request terminal launch did not fail cleanly: %+v", entry)
		}
		if current.quickPage.Loading || current.quickPage.Error == nil ||
			!strings.Contains(current.quickPage.Error.Error(), "Could not attach Quick Request terminal") {
			t.Fatalf("Quick Request page did not surface terminal launch failure: %+v", current.quickPage)
		}
	})
}
