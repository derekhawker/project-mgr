package ui

import (
	"github.com/go-gui-org/go-gui/gui"
)

const (
	workspacesTabWorkspaces   = "workspaces"
	workspacesTabPullRequests = "pullRequests"
)

func workspacesTabsBar(w *gui.Window, state *appState) gui.View {
	active := workspacesTabWorkspaces
	if state.showPullRequests {
		active = workspacesTabPullRequests
	}
	selectTab := func(tab string) func(gui.EventCtx) {
		return func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).selectWorkspacesTab(ctx.Window, tab)
			ctx.Consume()
		}
	}
	return pageActionBar("workspaces-tabs",
		workbenchStrip("workspaces-tab-control", []gui.View{
			workbenchTab(w, "workspaces-tab-workspaces", "Workspaces", active == workspacesTabWorkspaces, false, selectTab(workspacesTabWorkspaces), nil),
			workbenchTab(w, "workspaces-tab-pull-requests", "Pull requests", active == workspacesTabPullRequests, false, selectTab(workspacesTabPullRequests), nil),
		}),
	)
}

// workspacesPage is the top-level Workspaces destination. Its tabs switch
// between the Workspace list and the Pull Requests browser/review; rows select
// a Workspace and open its ticket browser.
func workspacesPage(w *gui.Window, state *appState) gui.View {
	var spec pageHeadingSpec
	var body gui.View
	flush := false
	if state.showPullRequests {
		spec, body, flush = pullRequestsPageParts(w, state)
	} else {
		spec = simplePageHeading(destinationWorkspaces, "Workspaces", nil)
		body = workspacesLandingBody(w, state)
	}
	content := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		SizeBorder: gui.NoBorder,
		Content:    []gui.View{workspacesTabsBar(w, state), body},
	})
	return spec.Layout(content, flush)
}

func workspacesLandingBody(w *gui.Window, state *appState) gui.View {
	header := pageActionBar("workspaces-toolbar",
		wrappedWithTooltip(w, "new-workspace-tooltip", "Create a new Workspace", appLabeledIconButton(appLabeledIconButtonConfig{
			ID: "new-workspace", Label: "New workspace", Icon: "plus",
			A11YLabel: "Create a new Workspace", Variant: gui.ButtonPrimary,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).openNewWorkWorkspace(ctx.Window)
				ctx.Consume()
			},
		})),
		gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}),
		wrappedWithTooltip(w, "refresh-workspaces-tooltip", "Refresh Workspace counts and recent tickets", appIconButton(appIconButtonConfig{
			ID: "refresh-workspaces", Icon: "refresh", A11YLabel: "Refresh Workspace counts and recent tickets",
			Variant: gui.ButtonGhost, Loading: state.recent.loading,
			OnClick: func(ctx gui.EventCtx) {
				current := gui.State[appState](ctx.Window)
				current.loadWorkspaceCounts(ctx.Window)
				current.loadRecentTickets(ctx.Window)
				ctx.Consume()
			},
		})),
	)
	panel := secondSidebarSinglePane("workspaces-page", workspaceSidebarPanel(w, state))
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(secondSidebarGap),
		SizeBorder: gui.NoBorder, Content: []gui.View{header, panel},
	})
}
