package ui

import (
	"fmt"
	"path/filepath"
	"testing"

	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
)

func TestDefaultModelMenuUsesLargePane(t *testing.T) {
	root := t.TempDir()
	featureWriteFile(t, filepath.Join(root, "alpha", "ticket.md"),
		"---\ntitle: Alpha ticket\nstatus: draft\n---\nBody\n")
	catalog := make([]opencode.ModelCatalogEntry, 0, 30)
	for i := range 30 {
		catalog = append(catalog, opencode.ModelCatalogEntry{
			ProviderID: "openrouter", ID: fmt.Sprintf("model-%02d", i),
			Name: fmt.Sprintf("A very long model name %02d", i),
		})
	}
	state := &appState{
		ticketRoot: root,
		workspaces: []workspace{{ID: "alpha-id", Name: "Alpha", Slug: "alpha"}},
		recent:     recentState{loaded: true},
		model:      modelState{loaded: true, current: "openrouter/model-00", catalog: catalog},
	}
	w := navigationTestWindow(t, state)
	navigationTestClick(t, w, "nav-workspaces")
	navigationTestClick(t, w, "workspace-alpha-id")
	navigationTestWaitWorkspace(t, w, state, "alpha-id")
	navigationTestClick(t, w, "default-model")

	layout := w.TestRender(nil)
	trigger, ok := layout.FindByID(portsTestResolve(t, w, "default-model"))
	if !ok || trigger.Shape == nil {
		t.Fatal("default model trigger missing from layout")
	}
	if trigger.Shape.Width != 240 {
		t.Fatalf("default model trigger width = %v, want 240", trigger.Shape.Width)
	}
	list, ok := layout.FindByID(portsTestResolve(t, w, "default-model-popover-list"))
	if !ok || list.Shape == nil {
		t.Fatal("default model menu list missing from layout")
	}
	if list.Shape.Width != defaultModelMenuWidth {
		t.Fatalf("default model menu width = %v, want %v", list.Shape.Width, defaultModelMenuWidth)
	}
	if list.Shape.Height > defaultModelMenuMaxHeight+0.1 {
		t.Fatalf("default model menu height = %v, cap %v", list.Shape.Height, defaultModelMenuMaxHeight)
	}
	if list.Shape.Height < 500 {
		t.Fatalf("default model menu height = %v, want a menu near the 550 cap", list.Shape.Height)
	}
}
