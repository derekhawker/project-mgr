package ui

import (
	"fmt"

	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	"github.com/go-gui-org/go-gui/gui"
)

// Default model names are long, so the selector menu is about 2.5x its
// trigger width and the usual dropdown height while the trigger stays compact.
const (
	defaultModelMenuWidth     float32 = 600
	defaultModelMenuMaxHeight float32 = 550
)

type modelState struct {
	catalog       []opencode.ModelCatalogEntry
	current       string
	loading       bool
	loaded        bool
	err           error
	generation    uint64
	saving        bool
	pendingKey    string
	mutationError error
}

func (s *appState) loadDefaultModel(window *gui.Window) {
	s.model.generation++
	generation := s.model.generation
	s.model.loading = true
	s.model.err = nil
	s.model.mutationError = nil
	dbPath := s.dataPath
	go func() {
		configured, readErr := managementdb.ConfiguredDefaultModel(dbPath)
		current := ""
		if readErr == nil {
			current = configured.Key()
		}
		client, err := opencode.NewOpenCodeClient()
		var catalog []opencode.ModelCatalogEntry
		if err == nil {
			catalog, err = client.Models()
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			currentState := gui.State[appState](window)
			if currentState.model.generation != generation {
				return
			}
			p := &currentState.model
			p.loading = false
			p.loaded = true
			if readErr != nil {
				p.err = readErr
			} else {
				p.err = err
				p.current = current
				if err == nil {
					p.catalog = catalog
				}
			}
		})
	}()
}

func setDefaultModel(client *opencode.OpenCodeClient, dbPath, key string) error {
	model, err := opencode.ModelReferenceFromKey(key)
	if err != nil {
		return err
	}
	catalog, err := client.Models()
	if err != nil {
		return fmt.Errorf("Could not load enabled OpenCode models: %v", err)
	}
	if err := opencode.ValidateModel(catalog, model); err != nil {
		return err
	}
	return managementdb.WriteSetting(dbPath, "default_model", model.Key())
}

func (s *appState) changeDefaultModel(window *gui.Window, key string) {
	if s.model.saving || key == "" {
		return
	}
	s.model.saving = true
	s.model.pendingKey = key
	s.model.mutationError = nil
	dbPath := s.dataPath
	go func() {
		client, err := opencode.NewOpenCodeClient()
		if err == nil {
			err = setDefaultModel(client, dbPath, key)
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.model
			p.saving = false
			p.pendingKey = ""
			if err != nil {
				p.mutationError = err
				return
			}
			p.current = key
			// Refresh the catalog so availability stays current.
			current.loadDefaultModel(window)
		})
	}()
}

func defaultModelInCatalog(catalog []opencode.ModelCatalogEntry, key string) bool {
	for _, entry := range catalog {
		if entry.Reference().Key() == key {
			return true
		}
	}
	return false
}

func defaultModelControls(w *gui.Window, state *appState) gui.View {
	p := &state.model
	if p.loading && !p.loaded {
		return loadingInline("Loading default model…")
	}
	items := []gui.View{gui.Label("Default model", gui.TextStyle{})}
	if p.err != nil {
		items = append(items, gui.Label("Models unavailable", gui.TextStyle{}))
		items = append(items, appActionButton(gui.ButtonCfg{ID: "retry-models", Label: "Retry", Padding: gui.NewPadding(3, 6, 3, 6), OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).loadDefaultModel(ctx.Window)
			ctx.Consume()
		}}))
	} else {
		if p.current != "" && !defaultModelInCatalog(p.catalog, p.current) {
			items = append(items, gui.Label("Configured default "+p.current+" is unavailable in the enabled catalog.", gui.TextStyle{}))
		}
		var options []gui.SelectOption
		if !defaultModelInCatalog(p.catalog, p.current) && p.current != "" {
			options = append(options, gui.NewSelectOption(p.current+" (unavailable)", p.current))
		}
		for _, entry := range p.catalog {
			options = append(options, gui.NewSelectOption(entry.Label(), entry.Reference().Key()))
		}
		options = sortedSelectOptions(options)
		items = append(items, optionDropdown(optionDropdownConfig{
			ID: "default-model", A11YLabel: "OpenCode default model for new sessions",
			Options: options, Selected: p.current, Disabled: p.saving || p.loading,
			Padding: gui.NewPadding(3, 6, 3, 6), MinWidth: 240,
			PaneWidth: defaultModelMenuWidth, MaxHeight: defaultModelMenuMaxHeight,
			OnSelect: func(value string, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).changeDefaultModel(ctx.Window, value)
				ctx.Consume()
			},
		}))
	}
	if p.saving {
		items = append(items, gui.Label("Saving…", gui.TextStyle{}))
	}
	if p.mutationError != nil {
		items = append(items, gui.Label("Could not save default model: "+p.mutationError.Error(), gui.TextStyle{}))
	}
	return gui.Row(gui.ContainerCfg{Sizing: gui.FitFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), VAlign: gui.VAlignMiddle, Content: items})
}
