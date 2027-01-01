package opencode

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
)

func opencodeJSONResponse(body string) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, body)
	}
}

func opencodeStatusResponse(code int) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		http.Error(w, "error", code)
	}
}

func opencodeTestClient(t *testing.T, responses map[string]func(http.ResponseWriter)) *OpenCodeClient {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, ok := responses[r.Method+" "+r.URL.Path]
		if !ok {
			http.Error(w, "unexpected request "+r.Method+" "+r.URL.Path, http.StatusInternalServerError)
			return
		}
		handler(w)
	}))
	t.Cleanup(server.Close)
	return &OpenCodeClient{BaseURL: server.URL, Client: server.Client()}
}

func TestSessionStatusEvidenceChangesWithNewSessionActivity(t *testing.T) {
	first := map[string]any{"outcome": "failed", "time": map[string]any{"updated": float64(100)}}
	second := map[string]any{"outcome": "failed", "time": map[string]any{"updated": float64(200)}}
	started := []any{map[string]any{
		"type":    "session.execution.started",
		"durable": map[string]any{"aggregateID": "ses_a", "seq": float64(2)},
	}}
	failed := []any{map[string]any{
		"type":    "session.execution.failed",
		"durable": map[string]any{"aggregateID": "ses_a", "seq": float64(1)},
	}}
	if SessionStatusEvidence(first, false, "failed", failed) != SessionStatusEvidence(first, false, "failed", failed) {
		t.Fatal("evidence should be stable for unchanged session snapshots")
	}
	base := SessionStatusEvidence(first, false, "failed", failed)
	if base == SessionStatusEvidence(second, false, "failed", failed) {
		t.Fatal("evidence did not change for a newer session update")
	}
	if base == SessionStatusEvidence(first, false, "failed", started) {
		t.Fatal("evidence did not change for a new durable execution event")
	}
	if base == SessionStatusEvidence(first, true, "failed", failed) {
		t.Fatal("evidence did not change when the session became active")
	}
}

func TestSessionStatusRefreshesActiveSnapshotForFailedOutcomeWithEmptyLog(t *testing.T) {
	for _, outcome := range []string{"failed", "interrupted"} {
		t.Run(outcome, func(t *testing.T) {
			var activeCalls atomic.Int32
			client := opencodeTestClient(t, map[string]func(http.ResponseWriter){
				"GET /api/session/active": func(w http.ResponseWriter) {
					activeCalls.Add(1)
					opencodeJSONResponse(`{"data":{"ses_active":{"type":"busy"}}}`)(w)
				},
				"GET /api/session/ses_active":                  opencodeJSONResponse(`{"data":{"outcome":"` + outcome + `"}}`),
				"GET /api/session/ses_active/message":          opencodeJSONResponse(`{"data":[]}`),
				"GET /api/session/ses_active/permission":       opencodeJSONResponse(`{"data":[]}`),
				"GET /api/session/ses_active/form":             opencodeJSONResponse(`{"data":[]}`),
				"GET /api/experimental/session/ses_active/log": opencodeJSONResponse(""),
			})
			snapshot, err := client.SessionStatus("ses_active", true)
			if err != nil {
				t.Fatalf("SessionStatus error: %v", err)
			}
			if snapshot.Status != "running" || !snapshot.Active {
				t.Fatalf("snapshot = %+v, want running active session", snapshot)
			}
			if activeCalls.Load() != 1 {
				t.Fatalf("active refresh calls = %d, want 1", activeCalls.Load())
			}
		})
	}

	t.Run("refreshed snapshot inactive", func(t *testing.T) {
		client := opencodeTestClient(t, map[string]func(http.ResponseWriter){
			"GET /api/session/active":                      opencodeJSONResponse(`{"data":{}}`),
			"GET /api/session/ses_active":                  opencodeJSONResponse(`{"data":{"outcome":"interrupted"}}`),
			"GET /api/session/ses_active/message":          opencodeJSONResponse(`{"data":[]}`),
			"GET /api/session/ses_active/permission":       opencodeJSONResponse(`{"data":[]}`),
			"GET /api/session/ses_active/form":             opencodeJSONResponse(`{"data":[]}`),
			"GET /api/experimental/session/ses_active/log": opencodeJSONResponse(""),
		})
		snapshot, err := client.SessionStatus("ses_active", true)
		if err != nil {
			t.Fatalf("SessionStatus error: %v", err)
		}
		if snapshot.Status != "failed" || snapshot.Active {
			t.Fatalf("snapshot = %+v, want failed inactive session", snapshot)
		}
	})
}

func TestCheckTicketSessionIdleFailsClosedUnlessSettledAndInactive(t *testing.T) {
	const settledHistory = `{"data":[{"info":{"role":"assistant"}}]}`
	cases := []struct {
		name        string
		active      [2]string // "" returns HTTP 502
		outcome     string
		history     string
		permissions string
		forms       string
		wantErr     string
	}{
		{
			name:    "settled and inactive",
			active:  [2]string{`{"data":{}}`, `{"data":{}}`},
			outcome: "succeeded",
			history: settledHistory,
		},
		{
			name:    "active session",
			active:  [2]string{`{"data":{"ses_test":{"type":"busy"}}}`, `{"data":{"ses_test":{"type":"busy"}}}`},
			history: settledHistory,
			wantErr: "active or its state is uncertain",
		},
		{
			name:        "pending permission",
			active:      [2]string{`{"data":{}}`, `{"data":{}}`},
			outcome:     "succeeded",
			history:     settledHistory,
			permissions: `{"data":[{"id":"perm-1"}]}`,
			wantErr:     "active or its state is uncertain",
		},
		{
			name:    "pending form",
			active:  [2]string{`{"data":{}}`, `{"data":{}}`},
			outcome: "succeeded",
			history: settledHistory,
			forms:   `{"data":[{"id":"form-1"}]}`,
			wantErr: "active or its state is uncertain",
		},
		{
			name:    "becomes active after check",
			active:  [2]string{`{"data":{}}`, `{"data":{"ses_test":{"type":"busy"}}}`},
			outcome: "succeeded",
			history: settledHistory,
			wantErr: "active or its state is uncertain",
		},
		{
			name:    "unavailable active snapshot",
			active:  [2]string{"", ""},
			outcome: "succeeded",
			history: settledHistory,
			wantErr: "Cannot verify that the ticket session is idle",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			history := tc.history
			if history == "" {
				history = `{"data":[]}`
			}
			permissions := tc.permissions
			if permissions == "" {
				permissions = `{"data":[]}`
			}
			forms := tc.forms
			if forms == "" {
				forms = `{"data":[]}`
			}
			session := `{"data":{}}`
			if tc.outcome != "" {
				session = `{"data":{"outcome":"` + tc.outcome + `"}}`
			}
			var activeCalls atomic.Int32
			client := opencodeTestClient(t, map[string]func(http.ResponseWriter){
				"GET /api/session/active": func(w http.ResponseWriter) {
					call := int(activeCalls.Add(1)) - 1
					if call > 1 {
						call = 1
					}
					if tc.active[call] == "" {
						opencodeStatusResponse(http.StatusBadGateway)(w)
						return
					}
					opencodeJSONResponse(tc.active[call])(w)
				},
				"GET /api/session/ses_test":                  opencodeJSONResponse(session),
				"GET /api/session/ses_test/message":          opencodeJSONResponse(history),
				"GET /api/session/ses_test/permission":       opencodeJSONResponse(permissions),
				"GET /api/session/ses_test/form":             opencodeJSONResponse(forms),
				"GET /api/experimental/session/ses_test/log": opencodeJSONResponse(""),
			})
			err := client.CheckTicketSessionIdle("ses_test")
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("CheckTicketSessionIdle error = %v, want nil", err)
				}
				if activeCalls.Load() != 2 {
					t.Fatalf("active snapshot calls = %d, want 2", activeCalls.Load())
				}
				return
			}
			if err == nil {
				t.Fatalf("CheckTicketSessionIdle error = nil, want %q", tc.wantErr)
			}
			if !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("CheckTicketSessionIdle error = %q, want containing %q", err, tc.wantErr)
			}
		})
	}
}

func TestProposalReadPermissionsScope(t *testing.T) {
	root := "/tmp/proposal-session"
	want := []PermissionRule{
		{Action: "*", Resource: "*", Effect: "deny"},
		{Action: "read", Resource: root, Effect: "allow"},
		{Action: "read", Resource: root + "/*", Effect: "allow"},
	}
	if got := ProposalReadPermissions(root + "/"); !reflect.DeepEqual(got, want) {
		t.Fatalf("ProposalReadPermissions = %#v, want %#v", got, want)
	}
	if got := DenyAllPermissions(); !reflect.DeepEqual(got, []PermissionRule{{Action: "*", Resource: "*", Effect: "deny"}}) {
		t.Fatalf("DenyAllPermissions = %#v", got)
	}
}

func TestProposalReadPermissionsRejectBroadOrInvalidRoots(t *testing.T) {
	denyOnly := []PermissionRule{{Action: "*", Resource: "*", Effect: "deny"}}
	for _, root := range []string{"", "relative/path", "/", "/tmp/scope/*", "/tmp/scope?", "/tmp/scope[0]"} {
		if got := ProposalReadPermissions(root); !reflect.DeepEqual(got, denyOnly) {
			t.Fatalf("ProposalReadPermissions(%q) = %#v, want deny-only", root, got)
		}
	}
}

func TestTicketResearchPermissionsKeepExistingAllowances(t *testing.T) {
	want := []PermissionRule{
		{Action: "*", Resource: "*", Effect: "deny"},
		{Action: "webfetch", Resource: "*", Effect: "allow"},
		{Action: "websearch", Resource: "*", Effect: "allow"},
		{Action: "skill", Resource: "ticket-management", Effect: "allow"},
		{Action: "external_directory", Resource: "*", Effect: "allow"},
		{Action: "read", Resource: "*ticket-management/references/capture.md", Effect: "allow"},
		{Action: "read", Resource: "*ticket-management/references/ticket-format.md", Effect: "allow"},
		{Action: "execute", Resource: "*", Effect: "deny"},
	}
	if got := TicketResearchPermissions(); !reflect.DeepEqual(got, want) {
		t.Fatalf("TicketResearchPermissions = %#v, want %#v", got, want)
	}
}
