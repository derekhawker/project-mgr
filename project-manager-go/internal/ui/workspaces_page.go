package ui

import (
	"github.com/go-gui-org/go-gui/gui"
)

// workspacesPage is the top-level Workspaces destination. Rows select a
// Workspace and open its ticket browser; disclosure arrows reveal each
// Workspace's session-backed tickets without leaving the page.
func workspacesPage(w *gui.Window, state *appState) gui.View {
	header := pageActionBar("workspaces-toolbar",
		wrappedWithTooltip(w, "new-workspace-tooltip", "Create a new Workspace", appLabeledIconButton(appLabeledIconButtonConfig{
			ID: "new-workspace", Label: "New workspace", Icon: "plus",
			A11YLabel: "Create a new Workspace", Variant: gui.ButtonPrimary,
			Padding: gui.NewPadding(3, 8, 3, 8),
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
	return pageLayout(destinationWorkspaces, "Workspaces", nil, gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(secondSidebarGap),
		SizeBorder: gui.NoBorder, Content: []gui.View{header, panel},
	}))
}
