package ui

import (
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

func ticketStatusTestHandlers() map[string]func(http.ResponseWriter) {
	empty := featureJSONResponse(`{"data":[]}`)
	noConversation := featureJSONResponse(`{"data":[]}`)
	handlers := map[string]func(http.ResponseWriter){
		"GET /api/session/active": featureJSONResponse(`{"data":{"ses_active":{"type":"busy"}}}`),
	}
	for _, id := range []string{"ses_active", "ses_failed", "ses_ready", "ses_waiting"} {
		handlers["GET /api/session/"+id+"/message"] = noConversation
		handlers["GET /api/session/"+id] = featureJSONResponse(`{"data":{"outcome":"idle"}}`)
		handlers["GET /api/session/"+id+"/permission"] = empty
		handlers["GET /api/session/"+id+"/form"] = empty
		handlers["GET /api/experimental/session/"+id+"/log"] = featureJSONResponse("")
	}
	handlers["GET /api/session/ses_failed"] = featureJSONResponse(`{"data":{"outcome":"interrupted"}}`)
	handlers["GET /api/session/ses_ready/message"] = featureJSONResponse(`{"data":[{"info":{"role":"assistant"}}]}`)
	handlers["GET /api/session/ses_ready"] = featureJSONResponse(`{"data":{"outcome":"succeeded"}}`)
	handlers["GET /api/session/ses_waiting/form"] = featureJSONResponse(`{"data":[{"id":"form-1"}]}`)
	handlers["GET /api/session/ses_missing/message"] = featureStatusResponse(http.StatusNotFound)
	return handlers
}

func TestCollectTicketSessionStatusesUsesLiveOpenCodeEvidence(t *testing.T) {
	ticketRoot := filepath.Join(t.TempDir(), "workspace-tickets")
	writeTicket := func(rel, content string) {
		t.Helper()
		featureWriteFile(t, filepath.Join(ticketRoot, rel), content)
	}
	writeTicket("alpha/active.md", "---\ntitle: Active\nstatus: in_progress\nwork_session_id: ses_active\nopencode-status: ready_for_review\n---\nBody\n")
	writeTicket("alpha/active-copy.md", "---\ntitle: Active copy\nstatus: in_progress\nwork_session_id: ses_active\n---\nBody\n")
	writeTicket("alpha/waiting.md", "---\ntitle: Waiting\nstatus: in_progress\nwork_session_id: ses_waiting\nopencode-status: ready_for_review\n---\nBody\n")
	writeTicket("alpha/ready.md", "---\ntitle: Ready\nstatus: draft\nwork_session_id: ses_ready\n---\nBody\n")
	writeTicket("alpha/failed.md", "---\ntitle: Failed\nstatus: in_progress\nwork_session_id: ses_failed\n---\nBody\n")
	writeTicket("alpha/missing.md", "---\ntitle: Missing\nstatus: in_progress\nwork_session_id: ses_missing\n---\nBody\n")
	writeTicket("alpha/done.md", "---\ntitle: Done\nstatus: done\nwork_session_id: ses_done\n---\nBody\n")
	writeTicket("alpha/archived/old.md", "---\ntitle: Archived\nstatus: cancelled\nwork_session_id: ses_archived\n---\nBody\n")

	ids := collectTicketSessionIDs(ticketRoot)
	wantIDs := []string{"ses_active", "ses_failed", "ses_missing", "ses_ready", "ses_waiting"}
	if !reflect.DeepEqual(ids, wantIDs) {
		t.Fatalf("session IDs = %v, want %v", ids, wantIDs)
	}

	client, closeServer := featurePendingInputsServer(t, ticketStatusTestHandlers())
	defer closeServer()
	statuses := collectTicketSessionStatuses(ticketRoot, client)
	want := map[string]string{
		"ses_active":  "running",
		"ses_failed":  "failed",
		"ses_missing": "unknown",
		"ses_ready":   "ready_for_review",
		"ses_waiting": "waiting_for_input",
	}
	if !reflect.DeepEqual(statuses, want) {
		t.Fatalf("statuses = %v, want %v", statuses, want)
	}
	if statuses["ses_active"] == "ready_for_review" {
		t.Fatal("stale ticket frontmatter overrode live running status")
	}
}

func TestCollectTicketSessionStatusesLeavesTicketMarkdownUnchanged(t *testing.T) {
	ticketRoot := filepath.Join(t.TempDir(), "workspace-tickets")
	ticketPath := filepath.Join(ticketRoot, "alpha", "active.md")
	original := "---\ntitle: Active\nstatus: in_progress\nwork_session_id: ses_active\nopencode-status: ready_for_review\n---\nBody\n"
	featureWriteFile(t, ticketPath, original)
	before, err := os.ReadFile(ticketPath)
	if err != nil {
		t.Fatal(err)
	}

	client, closeServer := featurePendingInputsServer(t, ticketStatusTestHandlers())
	defer closeServer()
	statuses := collectTicketSessionStatuses(ticketRoot, client)
	if statuses["ses_active"] != "running" {
		t.Fatalf("ses_active status = %q, want running despite stale frontmatter", statuses["ses_active"])
	}

	after, err := os.ReadFile(ticketPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatalf("collectTicketSessionStatuses rewrote ticket Markdown:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestCollectTicketSessionStatusesMarksUnavailableAndPerSessionErrors(t *testing.T) {
	ids := []string{"ses_a", "ses_b"}
	if got := collectTicketSessionStatusesForIDs(ids, nil); !reflect.DeepEqual(got, map[string]string{
		"ses_a": "reconnecting", "ses_b": "reconnecting",
	}) {
		t.Fatalf("nil client statuses = %v", got)
	}

	activeDown, closeActiveDown := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/session/active": featureStatusResponse(http.StatusBadGateway),
	})
	defer closeActiveDown()
	if got := collectTicketSessionStatusesForIDs(ids, activeDown); !reflect.DeepEqual(got, map[string]string{
		"ses_a": "reconnecting", "ses_b": "reconnecting",
	}) {
		t.Fatalf("active snapshot failure statuses = %v", got)
	}

	handlers := ticketStatusTestHandlers()
	handlers["GET /api/session/ses_b/message"] = featureStatusResponse(http.StatusInternalServerError)
	client, closeServer := featurePendingInputsServer(t, handlers)
	defer closeServer()
	if got := collectTicketSessionStatusesForIDs([]string{"ses_active", "ses_b"}, client); !reflect.DeepEqual(got, map[string]string{
		"ses_active": "running", "ses_b": "reconnecting",
	}) {
		t.Fatalf("per-session failure statuses = %v", got)
	}
}

func TestTicketIndicatorUsesLiveStatusOverStaleFrontmatter(t *testing.T) {
	running := ticketfiles.Ticket{
		Name: "running.md", Title: "Running ticket", Status: "in_progress",
		HasWorkSession: true, WorkSessionID: "ses_running", OpencodeStatus: "ready_for_review",
	}
	paused := ticketfiles.Ticket{
		Name: "paused.md", Title: "Paused ticket", Status: "in_progress",
		HasWorkSession: true, WorkSessionID: "ses_paused", OpencodeStatus: "running",
	}
	waiting := ticketfiles.Ticket{
		Name: "waiting.md", Title: "Waiting ticket", Status: "in_progress",
		HasWorkSession: true, WorkSessionID: "ses_waiting", OpencodeStatus: "ready_for_review",
	}
	failed := ticketfiles.Ticket{
		Name: "failed.md", Title: "Failed ticket", Status: "in_progress",
		HasWorkSession: true, WorkSessionID: "ses_failed", OpencodeStatus: "ready_for_review",
	}
	state := &appState{ticketStatus: ticketStatusState{statuses: map[string]string{
		"ses_running": "running",
		"ses_paused":  "idle",
		"ses_waiting": "waiting_for_input",
		"ses_failed":  "failed",
	}}}
	if name, _, _ := ticketIndicator(running, ticketSessionStatus(state, running)); name != "" {
		t.Fatalf("live running indicator = %q, want none (stale frontmatter said ready_for_review)", name)
	}
	if name, label, _ := ticketIndicator(paused, ticketSessionStatus(state, paused)); name != "pause" || label != "OpenCode session is paused" {
		t.Fatalf("live idle indicator = %q/%q, want pause", name, label)
	}
	if name, _, _ := ticketIndicator(waiting, ticketSessionStatus(state, waiting)); name != "questionBubble" {
		t.Fatalf("live waiting indicator = %q, want questionBubble", name)
	}
	if name, label, _ := ticketIndicator(failed, ticketSessionStatus(state, failed)); name != "caution" || label != "OpenCode session needs attention: failed" {
		t.Fatalf("live failed indicator = %q/%q, want caution", name, label)
	}
	unpolled := ticketfiles.Ticket{
		Name: "unpolled.md", Title: "Unpolled ticket", Status: "in_progress",
		HasWorkSession: true, WorkSessionID: "ses_unknown", OpencodeStatus: "ready_for_review",
	}
	if name, _, _ := ticketIndicator(unpolled, ticketSessionStatus(state, unpolled)); name != "" {
		t.Fatalf("unpolled ticket showed stale frontmatter indicator %q", name)
	}
}

func TestSidebarTicketRowsRenderLiveOpenCodeIndicators(t *testing.T) {
	ws := workspace{ID: "ws1", Name: "Alpha", Slug: "alpha"}
	running := ticketfiles.Ticket{
		Name: "running.md", Title: "Running ticket", Status: "in_progress",
		HasWorkSession: true, WorkSessionID: "ses_running", OpencodeStatus: "ready_for_review",
	}
	paused := ticketfiles.Ticket{
		Name: "paused.md", Title: "Paused ticket", Status: "in_progress",
		HasWorkSession: true, WorkSessionID: "ses_paused", OpencodeStatus: "running",
	}
	state := &appState{
		workspaces: []workspace{ws},
		recent: recentState{loaded: true, entries: []recentTicketEntry{
			{Workspace: ws, Ticket: running, Label: "Alpha"},
			{Workspace: ws, Ticket: paused, Label: "Alpha"},
		}},
		ticketStatus: ticketStatusState{statuses: map[string]string{
			"ses_running": "running",
			"ses_paused":  "idle",
		}},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 280, Height: 400,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return recentTicketsPanel(win, gui.State[appState](win))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	layout := w.TestRender(nil)
	runningIDs := w.ResolveID(stableWidgetID("recent-ticket", "ws1\x00running.md"))
	pausedIDs := w.ResolveID(stableWidgetID("recent-ticket", "ws1\x00paused.md"))
	if len(runningIDs) == 0 || len(pausedIDs) == 0 {
		t.Fatalf("sidebar rows missing: running=%v paused=%v", runningIDs, pausedIDs)
	}
	runningLayout, ok := layout.FindByID(runningIDs[0])
	if !ok || runningLayout.Shape == nil {
		t.Fatal("running sidebar row layout missing")
	}
	pausedLayout, ok := layout.FindByID(pausedIDs[0])
	if !ok || pausedLayout.Shape == nil {
		t.Fatal("paused sidebar row layout missing")
	}
	pausePath := appIconPaths["pause"]
	if layoutHasResourceContaining(runningLayout, pausePath) {
		t.Fatal("running sidebar row rendered stale pause indicator")
	}
	if !layoutHasResourceContaining(pausedLayout, pausePath) {
		t.Fatal("idle sidebar row missing pause indicator")
	}
}

func TestApplyTicketStatusPollResultUpdatesLiveAndIgnoresStalePoller(t *testing.T) {
	stop := make(chan struct{})
	state := &appState{ticketStatus: ticketStatusState{stop: stop}}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 200, Height: 100,
		OnInit: func(w *gui.Window) {
			w.SetView(func(w *gui.Window) gui.View {
				current := gui.State[appState](w)
				return gui.Label(current.ticketStatus.signature, gui.TextStyle{})
			})
		},
	})
	w.TestRender(nil)

	applyTicketStatusPollResult(w, stop, map[string]ticketSessionStatusSnapshot{"ses_a": {Status: "running", Evidence: "evidence-1"}})
	waitFor := func(want string) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			w.PumpFrame()
			w.TestRender(nil)
			if gui.State[appState](w).ticketStatus.signature == want {
				return
			}
			time.Sleep(2 * time.Millisecond)
		}
		t.Fatalf("status signature = %q, want %q", gui.State[appState](w).ticketStatus.signature, want)
	}
	waitFor("ses_a=running\n")
	updated := gui.State[appState](w)
	if updated.ticketStatus.statuses["ses_a"] != "running" {
		t.Fatalf("statuses = %v", updated.ticketStatus.statuses)
	}

	oldStop := make(chan struct{})
	applyTicketStatusPollResult(w, oldStop, map[string]ticketSessionStatusSnapshot{"ses_a": {Status: "failed", Evidence: "evidence-2"}})
	for i := 0; i < 5; i++ {
		w.PumpFrame()
		w.TestRender(nil)
	}
	updated = gui.State[appState](w)
	if updated.ticketStatus.signature != "ses_a=running\n" || updated.ticketStatus.statuses["ses_a"] != "running" {
		t.Fatalf("stale poll mutated state: %+v", updated.ticketStatus)
	}

	applyTicketStatusPollResult(w, stop, map[string]ticketSessionStatusSnapshot{"ses_a": {Status: "idle", Evidence: "evidence-3"}})
	waitFor("ses_a=idle\n")
}

func TestClearTicketSessionWarningSuppressesOldEvidenceUntilNewActivity(t *testing.T) {
	stop := make(chan struct{})
	statuses := map[string]string{"ses_a": "failed", "ses_b": "failed"}
	state := &appState{ticketStatus: ticketStatusState{
		statuses:  statuses,
		evidence:  map[string]string{"ses_a": "outcome=failed;updated=1", "ses_b": "outcome=failed;updated=1"},
		signature: ticketStatusSignature(statuses),
		stop:      stop,
	}}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 200, Height: 100,
		OnInit: func(w *gui.Window) {
			w.SetView(func(w *gui.Window) gui.View {
				return gui.Label(gui.State[appState](w).ticketStatus.signature, gui.TextStyle{})
			})
		},
	})
	w.TestRender(nil)
	waitFor := func(want string) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			w.PumpFrame()
			w.TestRender(nil)
			if gui.State[appState](w).ticketStatus.signature == want {
				return
			}
			time.Sleep(2 * time.Millisecond)
		}
		t.Fatalf("status signature = %q, want %q", gui.State[appState](w).ticketStatus.signature, want)
	}
	waitFor("ses_a=failed\nses_b=failed\n")

	clearTicketSessionWarning(w, "ses_a")
	waitFor("ses_a=starting\nses_b=failed\n")
	if name, _, _ := ticketIndicator(ticketfiles.Ticket{HasWorkSession: true}, gui.State[appState](w).ticketStatus.statuses["ses_a"]); name != "" {
		t.Fatalf("restarted warning indicator = %q, want none", name)
	}

	// The next poll still reports the old failure evidence; it must not
	// restore the warning after the explicit restart.
	applyTicketStatusPollResult(w, stop, map[string]ticketSessionStatusSnapshot{
		"ses_a": {Status: "failed", Evidence: "outcome=failed;updated=1"},
		"ses_b": {Status: "failed", Evidence: "outcome=failed;updated=1"},
	})
	for i := 0; i < 4; i++ {
		w.PumpFrame()
		w.TestRender(nil)
	}
	if got := gui.State[appState](w).ticketStatus.statuses["ses_a"]; got != "starting" {
		t.Fatalf("old failed evidence restored warning status %q", got)
	}
	if got := gui.State[appState](w).ticketStatus.statuses["ses_b"]; got != "failed" {
		t.Fatalf("unrelated warning cleared to %q", got)
	}

	// New session evidence is applied normally, including a new failure.
	applyTicketStatusPollResult(w, stop, map[string]ticketSessionStatusSnapshot{
		"ses_a": {Status: "failed", Evidence: "outcome=failed;updated=2"},
		"ses_b": {Status: "failed", Evidence: "outcome=failed;updated=1"},
	})
	waitFor("ses_a=failed\nses_b=failed\n")
}

func TestClearTicketSessionWarningClearsReconnectingWarning(t *testing.T) {
	stop := make(chan struct{})
	state := &appState{
		ticketStatus: ticketStatusState{
			statuses: map[string]string{"ses_a": "reconnecting"},
			evidence: map[string]string{"ses_a": "outcome=failed;updated=1"},
			stop:     stop,
		},
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 200, Height: 100,
		OnInit: func(w *gui.Window) {
			w.SetView(func(w *gui.Window) gui.View {
				return gui.Label(gui.State[appState](w).ticketStatus.signature, gui.TextStyle{})
			})
		},
	})
	w.TestRender(nil)
	applyTicketStatusPollResult(w, stop, map[string]ticketSessionStatusSnapshot{
		"ses_a": {Status: "reconnecting"},
	})
	for i := 0; i < 4; i++ {
		w.PumpFrame()
		w.TestRender(nil)
	}
	if got := gui.State[appState](w).ticketStatus.evidence["ses_a"]; got != "outcome=failed;updated=1" {
		t.Fatalf("transient outage dropped last evidence: %q", got)
	}
	clearTicketSessionWarning(w, "ses_a")
	if got := gui.State[appState](w).ticketStatus.statuses["ses_a"]; got != "starting" {
		t.Fatalf("restarted warning status = %q, want starting", got)
	}
	applyTicketStatusPollResult(w, stop, map[string]ticketSessionStatusSnapshot{
		"ses_a": {Status: "reconnecting"},
	})
	for i := 0; i < 4; i++ {
		w.PumpFrame()
		w.TestRender(nil)
	}
	if got := gui.State[appState](w).ticketStatus.statuses["ses_a"]; got != "starting" {
		t.Fatalf("stale reconnecting status restored %q", got)
	}
	// Recovery reports the same old failure evidence; the restart must keep
	// that warning suppressed rather than treating the recovery as new.
	applyTicketStatusPollResult(w, stop, map[string]ticketSessionStatusSnapshot{
		"ses_a": {Status: "failed", Evidence: "outcome=failed;updated=1"},
	})
	for i := 0; i < 4; i++ {
		w.PumpFrame()
		w.TestRender(nil)
	}
	if got := gui.State[appState](w).ticketStatus.statuses["ses_a"]; got != "starting" {
		t.Fatalf("recovered stale failure restored %q", got)
	}
}
