package ui

import (
	"path/filepath"
	"testing"
	"time"

	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
)

func TestArchivedScopeHeaderMenusOpen(t *testing.T) {
	root := t.TempDir()
	featureWriteFile(t, filepath.Join(root, "alpha", "ticket.md"),
		"---\ntitle: Alpha ticket\nstatus: draft\n---\nBody\n")
	featureWriteFile(t, filepath.Join(root, "alpha", "archived", "old.md"),
		"---\ntitle: Archived ticket\nstatus: cancelled\narchived_at: \"2026-01-02T03:04:05.000Z\"\n---\nBody\n")
	for _, tc := range []struct {
		id   string
		text string
	}{
		{"default-model", "Claude Sonnet"},
		{"ticket-sort", "Title"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			state := &appState{
				ticketRoot: root,
				workspaces: []workspace{{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}},
				recent:     recentState{loaded: true},
				model: modelState{
					loaded: true, current: "openai/gpt-5",
					catalog: []opencode.ModelCatalogEntry{
						{ProviderID: "openai", ID: "gpt-5", Name: "GPT-5"},
						{ProviderID: "anthropic", ID: "claude-sonnet", Name: "Claude Sonnet"},
						{ProviderID: "google", ID: "gemini-pro", Name: "Gemini Pro"},
						{ProviderID: "openrouter", ID: "deepseek", Name: "DeepSeek"},
						{ProviderID: "openrouter", ID: "qwen", Name: "Qwen"},
						{ProviderID: "openrouter", ID: "llama", Name: "Llama"},
						{ProviderID: "openrouter", ID: "mistral", Name: "Mistral"},
						{ProviderID: "openrouter", ID: "grok", Name: "Grok"},
						{ProviderID: "openrouter", ID: "phi", Name: "Phi"},
					},
				},
			}
			w := navigationTestWindow(t, state)
			navigationTestClick(t, w, "nav-workspaces")
			navigationTestClick(t, w, "workspace-alpha-id")
			navigationTestWaitWorkspace(t, w, state, "alpha-id")
			navigationTestClick(t, w, "ticket-archive-archived")
			deadline := time.Now().Add(time.Second)
			for (state.loading || state.refreshing) && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
				w.PumpFrame()
				w.TestRender(nil)
			}
			if !state.archived || state.loading || state.refreshing {
				t.Fatalf("archived scope not ready: archived=%v loading=%v refreshing=%v", state.archived, state.loading, state.refreshing)
			}
			if ids := w.ResolveID(tc.id + "-popover-list"); len(ids) != 0 {
				t.Fatalf("%s menu list present before opening: %v", tc.id, ids)
			}
			navigationTestClick(t, w, tc.id)
			layout := w.TestRender(nil)
			listID := portsTestResolve(t, w, tc.id+"-popover-list")
			list, ok := layout.FindByID(listID)
			if !ok || list == nil {
				t.Fatalf("%s menu list did not open; ids: %v", tc.id, w.EffectiveIDs())
			}
			if !portsTestHasText(list, tc.text) {
				t.Fatalf("%s menu list did not show option %q", tc.id, tc.text)
			}
		})
	}
}
