package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	"github.com/go-gui-org/go-gui/gui"
)

type proposalTestServer struct {
	mu           sync.Mutex
	sessions     []map[string]any
	proposalText string
	sourceText   string
}

func newProposalTestServer(t *testing.T, proposalText, sourceText string) (*proposalTestServer, *opencode.OpenCodeClient) {
	t.Helper()
	p := &proposalTestServer{proposalText: proposalText, sourceText: sourceText}
	encodedCatalog, err := json.Marshal(map[string]any{"data": settingsTestCatalog()})
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON := func(value any) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(value)
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/session":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				http.Error(w, "invalid session body", http.StatusBadRequest)
				return
			}
			p.mu.Lock()
			p.sessions = append(p.sessions, body)
			p.mu.Unlock()
			writeJSON(map[string]any{"data": map[string]any{"id": "ses_prop"}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/model":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write(encodedCatalog)
		case r.Method == http.MethodPost && r.URL.Path == "/api/session/ses_prop/prompt":
			writeJSON(map[string]any{"data": map[string]any{"id": "msg_1"}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/session/ses_prop/permission":
			writeJSON(map[string]any{"data": []any{}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/session/ses_prop/form":
			writeJSON(map[string]any{"data": []any{}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/session/ses_prop/message":
			writeJSON(map[string]any{"data": []any{
				map[string]any{
					"type": "assistant", "finish": "stop",
					"content": []any{map[string]any{"type": "text", "text": p.proposalText}},
				},
			}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/session/ses_source":
			writeJSON(map[string]any{"data": map[string]any{}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/session/ses_source/message":
			writeJSON(map[string]any{
				"data":   []any{map[string]any{"type": "user", "text": p.sourceText}},
				"cursor": map[string]any{},
			})
		default:
			http.Error(w, "unexpected request "+r.Method+" "+r.URL.Path, http.StatusInternalServerError)
		}
	}))
	t.Cleanup(server.Close)
	return p, &opencode.OpenCodeClient{BaseURL: server.URL, Client: server.Client()}
}

func (p *proposalTestServer) capturedSessions() []map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()
	result := make([]map[string]any, len(p.sessions))
	copy(result, p.sessions)
	return result
}

func useProposalTestClient(t *testing.T, client *opencode.OpenCodeClient) {
	t.Helper()
	original := newOpenCodeClient
	newOpenCodeClient = func() (*opencode.OpenCodeClient, error) { return client, nil }
	t.Cleanup(func() { newOpenCodeClient = original })
}

func proposalTestConfigDB(t *testing.T) string {
	t.Helper()
	dbPath := featureDB(t)
	if err := managementdb.WriteSetting(dbPath, "default_model", "openai/gpt-6-luna"); err != nil {
		t.Fatal(err)
	}
	if err := managementdb.WriteSetting(dbPath, "proposal_model", "opencode/deepseek-v4.1-flash-free"); err != nil {
		t.Fatal(err)
	}
	return dbPath
}

func proposalTestWorkspace(t *testing.T, dbPath string) string {
	t.Helper()
	repo := t.TempDir()
	cmd := exec.Command("git", "-C", repo, "init", "-q")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, output)
	}
	featureExec(t, dbPath, `INSERT INTO workspaces(id, name, slug, kind, status, home_path, created_at)
		VALUES ('ws1', 'Alpha', 'alpha', 'regular', 'active', ?, 1)`, repo)
	featureExec(t, dbPath, `INSERT INTO repository_catalog(id, name, repository_path, repository_identity, created_at, updated_at)
		VALUES ('r1', 'Repo One', ?, 'id1', 1, 1)`, repo)
	featureExec(t, dbPath, `INSERT INTO workspace_repositories(workspace_id, repository_id, checkout_path, verification_status, created_at)
		VALUES ('ws1', 'r1', ?, 'verified', 1)`, repo)
	canonical, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	return canonical
}

func assertProposalSessionModel(t *testing.T, session map[string]any) {
	t.Helper()
	model, ok := session["model"].(map[string]any)
	if !ok {
		t.Fatalf("session model missing: %#v", session)
	}
	if model["providerID"] != "opencode" || model["id"] != "deepseek-v4.1-flash-free" {
		t.Fatalf("proposal session model = %#v, want configured proposal model opencode/deepseek-v4.1-flash-free", model)
	}
}

func assertProposalReadScope(t *testing.T, session map[string]any, root string) {
	t.Helper()
	location, _ := session["location"].(map[string]any)
	directory, _ := location["directory"].(string)
	if filepath.Clean(directory) != filepath.Clean(root) {
		t.Fatalf("proposal session directory = %q, want %q", directory, root)
	}
	rules, ok := session["permissions"].([]any)
	if !ok {
		t.Fatalf("session permissions missing: %#v", session)
	}
	sawDeny, sawRoot, sawScope := false, false, false
	for _, raw := range rules {
		rule, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("invalid permission rule: %#v", raw)
		}
		action, _ := rule["action"].(string)
		resource, _ := rule["resource"].(string)
		effect, _ := rule["effect"].(string)
		if action == "*" && resource == "*" && effect == "deny" {
			sawDeny = true
			continue
		}
		if effect != "allow" {
			continue
		}
		if action != "read" {
			t.Fatalf("proposal permissions allow non-read action %q %q", action, resource)
		}
		switch resource {
		case filepath.Clean(root):
			sawRoot = true
		case filepath.Join(filepath.Clean(root), "*"):
			sawScope = true
		default:
			t.Fatalf("proposal read permission %q escapes root %q", resource, root)
		}
	}
	if !sawDeny || !sawRoot || !sawScope {
		t.Fatalf("proposal permissions = %#v, want deny-all plus reads under %q", rules, root)
	}
}

func proposalTestWait(t *testing.T, w *gui.Window, condition func(*appState) bool, message string) *appState {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if condition(current) {
			return current
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s", message)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func TestQuickRequestProposalUsesProposalModelReadScopeAndPreservesSessionModel(t *testing.T) {
	dbPath := proposalTestConfigDB(t)
	server, client := newProposalTestServer(t, `{"summary":"Fix build","suggestedPrompt":"Fix the build.","directory":null}`, "")
	useProposalTestClient(t, client)
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	current := gui.State[appState](w)
	current.dataPath = dbPath
	current.model = modelState{
		loaded: true, current: "openai/gpt-6-luna",
		proposalCurrent: "opencode/deepseek-v4.1-flash-free",
		catalog:         settingsTestCatalog(),
	}
	current.newWork = newWorkState{
		open: true, mode: "quick_request", step: "capture",
		prompt: "Fix the build", modelKey: "openai/gpt-6-luna", generation: 1,
	}
	current.requestQuickRequestProposal(w)
	current = proposalTestWait(t, w, func(current *appState) bool {
		return current.newWork.step == "review" || current.newWork.error != nil
	}, "Quick Request proposal did not finish")
	if current.newWork.error != nil {
		t.Fatalf("Quick Request proposal error: %v", current.newWork.error)
	}
	sessions := server.capturedSessions()
	if len(sessions) != 1 {
		t.Fatalf("proposal sessions = %d, want 1", len(sessions))
	}
	assertProposalSessionModel(t, sessions[0])
	location, _ := sessions[0]["location"].(map[string]any)
	root, _ := location["directory"].(string)
	assertProposalReadScope(t, sessions[0], root)
	if current.newWork.modelKey != "openai/gpt-6-luna" {
		t.Fatalf("proposal generation overwrote review session model with %q", current.newWork.modelKey)
	}
}

func TestQuickRequestReviewUsesSessionModelLabel(t *testing.T) {
	state := navigationTestState(t)
	state.model = modelState{
		loaded: true, current: "openai/gpt-6-luna",
		catalog: settingsTestCatalog(),
	}
	state.newWork = newWorkState{
		open: true, mode: "quick_request", step: "review", summary: "Fix build",
		suggested: "Fix the build.", directory: "/tmp", promptChoice: "suggested",
		modelKey: "openai/gpt-6-luna", generation: 1,
	}
	w := modalTestOpen(t, state, "new-work-modal", appModalSizeLarge, newWorkModalConfig)
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, "Session model") {
		t.Fatal("Quick Request review selector should be labeled Session model")
	}
	if portsTestHasText(layout, "Model") {
		// Ensure there is no leftover generic Model label in a separate text run.
		var findModelLabel func(*gui.Layout) bool
		findModelLabel = func(node *gui.Layout) bool {
			if node == nil {
				return false
			}
			if node.Shape != nil && node.Shape.TC != nil && node.Shape.TC.Text == "Model" {
				return true
			}
			for index := range node.Children {
				if findModelLabel(&node.Children[index]) {
					return true
				}
			}
			return false
		}
		if findModelLabel(layout) {
			t.Fatal("Quick Request review should not show the old Model label")
		}
	}
}

func TestCreateTicketProposalUsesProposalModel(t *testing.T) {
	dbPath := proposalTestConfigDB(t)
	repo := proposalTestWorkspace(t, dbPath)
	server, client := newProposalTestServer(t, `{"status":"success","tickets":[{"title":"Fix build","body":"Fix the failing build."}]}`, "")
	useProposalTestClient(t, client)
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	current := gui.State[appState](w)
	current.dataPath = dbPath
	current.create = createTicketState{
		open: true, steps: "idea", workspaceID: "ws1",
		workspace: workspace{ID: "ws1", Name: "Alpha", Slug: "alpha"},
		idea:      "Fix the build", generation: 1,
	}
	current.requestTicketProposal(w)
	current = proposalTestWait(t, w, func(current *appState) bool {
		return current.create.steps == "review" || current.create.error != nil
	}, "Create ticket proposal did not finish")
	if current.create.error != nil {
		t.Fatalf("Create ticket proposal error: %v", current.create.error)
	}
	sessions := server.capturedSessions()
	if len(sessions) != 1 {
		t.Fatalf("proposal sessions = %d, want 1", len(sessions))
	}
	assertProposalSessionModel(t, sessions[0])
	location, _ := sessions[0]["location"].(map[string]any)
	if directory, _ := location["directory"].(string); filepath.Clean(directory) != repo {
		t.Fatalf("Create ticket proposal directory = %q, want %q", directory, repo)
	}
}

func TestCreateTicketFromSessionProposalUsesProposalModelAndReadScope(t *testing.T) {
	dbPath := proposalTestConfigDB(t)
	repo := proposalTestWorkspace(t, dbPath)
	featureExec(t, dbPath, `INSERT INTO sessions(open_code_session_id, owner_workspace_id, directory, last_known_status, created_at, updated_at)
		VALUES ('ses_source', 'ws1', ?, 'idle', 1, 1)`, repo)
	server, client := newProposalTestServer(t, `{"workspaceId":"ws1","proposal":{"title":"Fix build","body":"Fix the failing build."}}`, "Let's fix the build.")
	useProposalTestClient(t, client)
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	current := gui.State[appState](w)
	current.dataPath = dbPath
	current.create = createTicketState{
		open: true, steps: "idea", sourceSessionID: "ses_source",
		idea: "Fix the build", generation: 1,
	}
	current.requestTicketProposal(w)
	current = proposalTestWait(t, w, func(current *appState) bool {
		return current.create.steps == "review" || current.create.error != nil
	}, "Create from session proposal did not finish")
	if current.create.error != nil {
		t.Fatalf("Create from session proposal error: %v", current.create.error)
	}
	sessions := server.capturedSessions()
	if len(sessions) != 1 {
		t.Fatalf("proposal sessions = %d, want 1", len(sessions))
	}
	assertProposalSessionModel(t, sessions[0])
	assertProposalReadScope(t, sessions[0], repo)
}

func TestBatchTicketProposalUsesProposalModel(t *testing.T) {
	dbPath := proposalTestConfigDB(t)
	proposalTestWorkspace(t, dbPath)
	server, client := newProposalTestServer(t, `{"status":"success","tickets":[{"title":"Fix build","body":"Fix the failing build."}]}`, "")
	useProposalTestClient(t, client)
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	current := gui.State[appState](w)
	current.dataPath = dbPath
	current.batch = batchTicketState{
		open: true, idea: "Fix the build", workspaceID: "ws1",
		workspace: workspace{ID: "ws1", Name: "Alpha", Slug: "alpha"}, generation: 1,
	}
	current.batchRequestProposal(w)
	current = proposalTestWait(t, w, func(current *appState) bool {
		return current.batch.step == "review" || current.batch.error != nil
	}, "Batch ticket proposal did not finish")
	if current.batch.error != nil {
		t.Fatalf("Batch ticket proposal error: %v", current.batch.error)
	}
	sessions := server.capturedSessions()
	if len(sessions) != 1 {
		t.Fatalf("proposal sessions = %d, want 1", len(sessions))
	}
	assertProposalSessionModel(t, sessions[0])
}
