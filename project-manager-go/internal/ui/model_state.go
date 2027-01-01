package ui

import (
	"fmt"
	"strings"

	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	"github.com/go-gui-org/go-gui/gui"
)

// Default model names are long, so the selector menu is about 2.5x its
// trigger width and the usual dropdown height while the trigger stays compact.
const (
	defaultModelMenuWidth     float32 = 600
	defaultModelMenuMaxHeight float32 = 550

	defaultModelSettingKey  = "default_model"
	proposalModelSettingKey = "proposal_model"
)

// newOpenCodeClient is replaced only by focused tests.
var newOpenCodeClient = opencode.NewOpenCodeClient

type modelState struct {
	catalog       []opencode.ModelCatalogEntry
	current       string
	loading       bool
	loaded        bool
	err           error
	generation    uint64
	saving        bool
	mutationError error

	proposalCurrent       string
	proposalSaving        bool
	proposalMutationError error
}

func (s *appState) loadModels(window *gui.Window) {
	s.model.generation++
	generation := s.model.generation
	s.model.loading = true
	s.model.err = nil
	s.model.mutationError = nil
	s.model.proposalMutationError = nil
	dbPath := s.dataPath
	go func() {
		defaultModel, defaultErr := managementdb.ConfiguredDefaultModel(dbPath)
		proposalModel, proposalErr := managementdb.ConfiguredProposalModel(dbPath)
		defaultKey := modelSettingKeyOrDefault(dbPath, "default_model", defaultModel.Key())
		proposalKey := modelSettingKeyOrDefault(dbPath, "proposal_model", proposalModel.Key())
		client, err := newOpenCodeClient()
		var catalog []opencode.ModelCatalogEntry
		if err == nil {
			catalog, err = client.Models()
			if err == nil && catalog == nil {
				catalog = []opencode.ModelCatalogEntry{}
			}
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
			readErr := defaultErr
			if readErr == nil {
				readErr = proposalErr
			}
			p.current = defaultKey
			p.proposalCurrent = proposalKey
			p.err = readErr
			if p.err == nil {
				p.err = err
			}
			if err == nil {
				p.catalog = catalog
			}
		})
	}()
}

func modelSettingKeyOrDefault(dbPath, settingKey, fallback string) string {
	if fallback != "" {
		return fallback
	}
	raw, found, err := managementdb.ReadSetting(dbPath, settingKey)
	if err != nil || !found {
		return ""
	}
	return strings.TrimSpace(raw)
}

func setModelSetting(client *opencode.OpenCodeClient, dbPath, settingKey, key string) error {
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
	return managementdb.WriteSetting(dbPath, settingKey, model.Key())
}

func setDefaultModel(client *opencode.OpenCodeClient, dbPath, key string) error {
	return setModelSetting(client, dbPath, defaultModelSettingKey, key)
}

func setProposalModel(client *opencode.OpenCodeClient, dbPath, key string) error {
	return setModelSetting(client, dbPath, proposalModelSettingKey, key)
}

func (s *appState) changeDefaultModel(window *gui.Window, key string) {
	if s.model.saving || key == "" || key == s.model.current {
		return
	}
	previous := s.model.current
	s.model.saving = true
	s.model.mutationError = nil
	s.model.current = key
	s.changeModelSetting(window, defaultModelSettingKey, key, previous)
}

func (s *appState) changeProposalModel(window *gui.Window, key string) {
	if s.model.proposalSaving || key == "" || key == s.model.proposalCurrent {
		return
	}
	previous := s.model.proposalCurrent
	s.model.proposalSaving = true
	s.model.proposalMutationError = nil
	s.model.proposalCurrent = key
	s.changeModelSetting(window, proposalModelSettingKey, key, previous)
}

func (s *appState) changeModelSetting(window *gui.Window, settingKey, key, previous string) {
	dbPath := s.dataPath
	go func() {
		err := func() error {
			client, clientErr := newOpenCodeClient()
			if clientErr != nil {
				return clientErr
			}
			if settingKey == proposalModelSettingKey {
				return setProposalModel(client, dbPath, key)
			}
			return setDefaultModel(client, dbPath, key)
		}()
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.model
			if settingKey == proposalModelSettingKey {
				p.proposalSaving = false
				if err != nil {
					p.proposalCurrent = previous
					p.proposalMutationError = err
					return
				}
				p.proposalCurrent = key
			} else {
				p.saving = false
				if err != nil {
					p.current = previous
					p.mutationError = err
					return
				}
				p.current = key
			}
			p.err = nil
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

type modelSettingControlConfig struct {
	ID          string
	Label       string
	A11YLabel   string
	Unavailable string
	Current     string
	Disabled    bool
	OnSelect    func(string, gui.EventCtx)
}

func modelSettingControlView(state *appState, cfg modelSettingControlConfig) gui.View {
	p := &state.model
	var options []gui.SelectOption
	if !defaultModelInCatalog(p.catalog, cfg.Current) && cfg.Current != "" {
		options = append(options, gui.NewSelectOption(cfg.Current+" (unavailable)", cfg.Current))
	}
	for _, entry := range p.catalog {
		options = append(options, gui.NewSelectOption(entry.Label(), entry.Reference().Key()))
	}
	options = sortedSelectOptions(options)
	content := []gui.View{gui.Row(gui.ContainerCfg{
		ID: cfg.ID + "-row", Sizing: gui.FitFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4),
		VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				ID: cfg.ID + "-label", Text: cfg.Label, TextStyle: gui.CurrentTheme().TextStyleBody,
				Sizing: gui.FitFit, Focusable: true, FocusSkip: true,
			}),
			optionDropdown(optionDropdownConfig{
				ID: cfg.ID, A11YLabel: cfg.A11YLabel,
				Options: options, Selected: cfg.Current, Disabled: cfg.Disabled || p.loading,
				Padding: gui.NewPadding(3, 6, 3, 6), MinWidth: 240,
				PaneWidth: defaultModelMenuWidth, MaxHeight: defaultModelMenuMaxHeight,
				OnSelect: cfg.OnSelect,
			}),
		},
	})}
	if cfg.Current != "" && !defaultModelInCatalog(p.catalog, cfg.Current) {
		content = append(content, gui.Text(gui.TextCfg{
			ID:        cfg.ID + "-unavailable",
			Text:      cfg.Unavailable + cfg.Current + " is unavailable in the enabled catalog.",
			TextStyle: gui.CurrentTheme().TextStyleBodySmall, Mode: gui.TextModeWrap,
			Sizing: gui.FillFit, Focusable: true, FocusSkip: true,
		}))
	}
	return gui.Column(gui.ContainerCfg{
		ID: cfg.ID + "-field", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(4), Content: content,
	})
}

func modelsSettingsMessages(state *appState) gui.View {
	p := &state.model
	status := ""
	if p.loading && p.loaded {
		status = "Refreshing models…"
	} else if p.saving || p.proposalSaving {
		status = "Saving…"
	}
	statusRowCfg := gui.ContainerCfg{
		ID: "models-status-row", Sizing: gui.FillFit, MinHeight: 18,
		Padding: gui.NoPadding, VAlign: gui.VAlignMiddle,
	}
	if status != "" {
		statusRowCfg.Content = []gui.View{gui.Text(gui.TextCfg{
			ID: "models-status", Text: status, TextStyle: gui.CurrentTheme().TextStyleBodySmall,
			Sizing: gui.FitFit, Focusable: true, FocusSkip: true,
		})}
	}
	errorStyle := gui.CurrentTheme().TextStyleError
	var errorViews []gui.View
	addError := func(id, text string) {
		errorViews = append(errorViews, gui.Text(gui.TextCfg{
			ID: id, Text: text, TextStyle: errorStyle, Mode: gui.TextModeWrap,
			Sizing: gui.FillFit, Focusable: true, FocusSkip: true,
		}))
	}
	if p.err != nil {
		addError("models-error", "Models unavailable: "+p.err.Error())
	}
	if p.mutationError != nil {
		addError("default-model-save-error", "Could not save default model: "+p.mutationError.Error())
	}
	if p.proposalMutationError != nil {
		addError("proposal-model-save-error", "Could not save proposal model: "+p.proposalMutationError.Error())
	}
	if p.err != nil {
		errorViews = append(errorViews, appActionButton(gui.ButtonCfg{
			ID: "retry-models", Label: "Retry", Padding: gui.NewPadding(3, 6, 3, 6),
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).loadModels(ctx.Window)
				ctx.Consume()
			},
		}))
	}
	if len(errorViews) == 0 {
		errorViews = []gui.View{gui.Text(gui.TextCfg{
			ID: "models-error-empty", Text: "", Sizing: gui.FillFit,
		})}
	}
	return gui.Column(gui.ContainerCfg{
		ID: "models-messages", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(4), Content: []gui.View{
			gui.Row(statusRowCfg),
			gui.Column(gui.ContainerCfg{
				ID: "models-error-region", Sizing: gui.FillFit, MinHeight: 18,
				Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), Content: errorViews,
			}),
		},
	})
}

func modelsSettingsBody(state *appState) gui.View {
	p := &state.model
	if p.loading && !p.loaded {
		return loadingRows("Loading models…", 4)
	}
	var items []gui.View
	if p.catalog != nil {
		items = append(items,
			modelSettingControlView(state, modelSettingControlConfig{
				ID: "default-model", Label: "Default model",
				A11YLabel:   "OpenCode default model for new sessions",
				Unavailable: "Configured default ", Current: p.current,
				Disabled: p.saving,
				OnSelect: func(value string, ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).changeDefaultModel(ctx.Window, value)
					ctx.Consume()
				},
			}),
			modelSettingControlView(state, modelSettingControlConfig{
				ID: "proposal-model-setting", Label: "Proposal model",
				A11YLabel:   "OpenCode proposal model for ticket and Quick Request proposals",
				Unavailable: "Configured proposal ", Current: p.proposalCurrent,
				Disabled: p.proposalSaving,
				OnSelect: func(value string, ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).changeProposalModel(ctx.Window, value)
					ctx.Consume()
				},
			}),
		)
	}
	items = append(items, modelsSettingsMessages(state))
	return pageContentInset(gui.Column(gui.ContainerCfg{
		ID: "settings-models", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(12), Content: items,
	}))
}
