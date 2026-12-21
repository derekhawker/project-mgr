package main

import (
	"fmt"

	"github.com/go-gui-org/go-gui/gui"
)

// pageLayout keeps the page heading outside its loading/error/content body.
// Every page supplies its title; ancestors describe its breadcrumb context.
func pageLayout(title string, ancestors []string, content gui.View) gui.View {
	items := make([]gui.BreadcrumbItemCfg, 0, len(ancestors)+1)
	for i, label := range ancestors {
		items = append(items, gui.BreadcrumbItemCfg{ID: fmt.Sprintf("ancestor-%d", i), Label: label, Disabled: true})
	}
	items = append(items, gui.BreadcrumbItemCfg{ID: "title", Label: title})
	return pageLayoutView(items, "title", true, false, nil, content)
}

// workPageLayout shows the full ticket-work page heading while keeping the
// Workspace name crumb clickable so the ticket browser can be reopened without
// closing the ticket's work session.
func workPageLayout(title, workspaceName string, onWorkspace func(gui.EventCtx), content gui.View) gui.View {
	items := []gui.BreadcrumbItemCfg{
		{ID: "ancestor-0", Label: "Workspace", Disabled: true},
		{ID: "ancestor-1", Label: workspaceName},
		{ID: "ancestor-2", Label: "Tickets", Disabled: true},
		{ID: "title", Label: title},
	}
	return pageLayoutView(items, "title", false, true, func(id string, ctx gui.EventCtx) {
		if id == "ancestor-1" && onWorkspace != nil {
			onWorkspace(ctx)
		}
	}, content)
}

func pageLayoutView(items []gui.BreadcrumbItemCfg, selected string, disabled, focusable bool, onSelect func(string, gui.EventCtx), content gui.View) gui.View {
	heading := gui.Breadcrumb(gui.BreadcrumbCfg{
		ID: "page-heading", Separator: "/", Padding: gui.NoPadding,
		PaddingTrail: gui.NoPadding, PaddingCrumb: gui.NewPadding(2, 4, 2, 4),
		A11YCfg: gui.A11YCfg{A11YLabel: "Page location"}, Selected: selected,
		Disabled: disabled, Focusable: focusable, OnSelect: onSelect, Items: items,
	})
	// No explicit container ID: go-term's focus IDs are unscoped, so an
	// ID-bearing ancestor here would prefix them and break terminal focus.
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Clip: true,
		Padding: gui.NewPadding(8, 8, 8, 8), Spacing: gui.SpacingPx(0),
		Content: []gui.View{heading, content},
	})
}
