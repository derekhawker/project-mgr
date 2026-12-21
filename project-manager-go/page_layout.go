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

// pageLayoutFlush is the padded pageLayout variant for full-bleed terminal
// pages: the page heading keeps its inset, while the terminal surface reaches
// the right and bottom edges of the window with no page gap.
func pageLayoutFlush(title string, ancestors []string, content gui.View) gui.View {
	items := make([]gui.BreadcrumbItemCfg, 0, len(ancestors)+1)
	for i, label := range ancestors {
		items = append(items, gui.BreadcrumbItemCfg{ID: fmt.Sprintf("ancestor-%d", i), Label: label, Disabled: true})
	}
	items = append(items, gui.BreadcrumbItemCfg{ID: "title", Label: title})
	return pageLayoutViewFlush(items, "title", true, false, nil, content)
}

// workspaceTicketsPageLayout keeps the Workspaces crumb clickable so the
// Workspaces destination can be reopened from a Workspace's ticket browser.
func workspaceTicketsPageLayout(title, workspaceName string, onWorkspaces func(gui.EventCtx), content gui.View) gui.View {
	items := []gui.BreadcrumbItemCfg{
		{ID: "ancestor-0", Label: "Workspaces"},
		{ID: "ancestor-1", Label: workspaceName, Disabled: true},
		{ID: "title", Label: title},
	}
	return pageLayoutView(items, "title", false, true, func(id string, ctx gui.EventCtx) {
		if id == "ancestor-0" && onWorkspaces != nil {
			onWorkspaces(ctx)
		}
	}, content)
}

// workPageLayout shows the full ticket-work page heading while keeping the
// Workspaces and Workspace name crumbs clickable so either destination can be
// reopened without closing the ticket's work session.
func workPageLayout(title, workspaceName string, onWorkspaces, onWorkspace func(gui.EventCtx), content gui.View) gui.View {
	items := []gui.BreadcrumbItemCfg{
		{ID: "ancestor-0", Label: "Workspaces"},
		{ID: "ancestor-1", Label: workspaceName},
		{ID: "ancestor-2", Label: "Tickets", Disabled: true},
		{ID: "title", Label: title},
	}
	return pageLayoutViewFlush(items, "title", false, true, func(id string, ctx gui.EventCtx) {
		switch id {
		case "ancestor-0":
			if onWorkspaces != nil {
				onWorkspaces(ctx)
			}
		case "ancestor-1":
			if onWorkspace != nil {
				onWorkspace(ctx)
			}
		}
	}, content)
}

func pageLayoutView(items []gui.BreadcrumbItemCfg, selected string, disabled, focusable bool, onSelect func(string, gui.EventCtx), content gui.View) gui.View {
	return pageLayoutViewWithFlush(items, selected, disabled, focusable, onSelect, content, false)
}

func pageLayoutViewFlush(items []gui.BreadcrumbItemCfg, selected string, disabled, focusable bool, onSelect func(string, gui.EventCtx), content gui.View) gui.View {
	return pageLayoutViewWithFlush(items, selected, disabled, focusable, onSelect, content, true)
}

func pageLayoutViewWithFlush(items []gui.BreadcrumbItemCfg, selected string, disabled, focusable bool, onSelect func(string, gui.EventCtx), content gui.View, flush bool) gui.View {
	heading := gui.Breadcrumb(gui.BreadcrumbCfg{
		ID: "page-heading", Separator: "/", Padding: gui.NoPadding,
		PaddingTrail: gui.NoPadding, PaddingCrumb: gui.NewPadding(2, 4, 2, 4),
		A11YCfg: gui.A11YCfg{A11YLabel: "Page location"}, Selected: selected,
		Disabled: disabled, Focusable: focusable, OnSelect: onSelect, Items: items,
	})
	if flush {
		headingWrapper := gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NewPadding(8, 8, 0, 8),
			Content: []gui.View{heading},
		})
		// No explicit container ID: go-term's focus IDs are unscoped, so an
		// ID-bearing ancestor here would prefix them and break terminal focus.
		return gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFill, Clip: true, Padding: gui.NoPadding,
			Spacing: gui.SpacingPx(0), Content: []gui.View{headingWrapper, content},
		})
	}
	// No explicit container ID: go-term's focus IDs are unscoped, so an
	// ID-bearing ancestor here would prefix them and break terminal focus.
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Clip: true,
		Padding: gui.NewPadding(8, 8, 8, 8), Spacing: gui.SpacingPx(0),
		Content: []gui.View{heading, content},
	})
}
