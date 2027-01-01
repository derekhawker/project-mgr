package ui

import (
	"strings"

	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	"github.com/go-gui-org/go-gui/gui"
)

type modelSelectorConfig struct {
	ID        string
	Label     string
	A11YLabel string
	Current   string
	Disabled  bool
	OnSelect  func(string, gui.EventCtx)
}

func modelSelectorView(state *appState, cfg modelSelectorConfig) gui.View {
	return appDropdown(appDropdownConfig{
		ID: cfg.ID, Label: cfg.Label, A11YLabel: cfg.A11YLabel,
		Sections:   modelSelectorSections(&state.model, cfg.Current),
		Selected:   selectedModelValues(cfg.Current),
		Filterable: true, Disabled: cfg.Disabled,
		MinWidth: appModelSelectorTriggerWidth, PaneWidth: appModelSelectorMenuWidth,
		MaxHeight: appModelSelectorMenuMaxHeight, Padding: appModelSelectorPadding,
		OnPick: func(values []string, ctx gui.EventCtx) {
			if len(values) > 0 && cfg.OnSelect != nil {
				cfg.OnSelect(values[0], ctx)
			}
		},
	})
}

func selectedModelValues(value string) []string {
	if value == "" {
		return nil
	}
	return []string{value}
}

func modelSelectorSections(model *modelState, current string) []appDropdownSection {
	var sections []appDropdownSection
	if current != "" && !defaultModelInCatalog(model.catalog, current) {
		sections = append(sections, appDropdownSection{
			ID: "unavailable", Label: "Unavailable", FilterText: "unavailable",
			Options: []gui.SelectOption{gui.NewSelectOption(current+" (unavailable)", current)},
		})
	}
	for _, group := range opencode.GroupModelCatalog(model.catalog) {
		options := make([]gui.SelectOption, 0, len(group.Models))
		for _, entry := range group.Models {
			options = append(options, gui.NewSelectOption(entry.Label(), entry.Reference().Key()))
		}
		sections = append(sections, appDropdownSection{
			ID: group.Key, Label: group.Label,
			FilterText: strings.Join([]string{group.Key, group.Provider, group.Company}, " "),
			Options:    options,
		})
	}
	return sections
}
