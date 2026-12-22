package ui

import (
	"github.com/go-gui-org/go-gui/gui"
)

// workspacesPage is the top-level Workspaces destination. Rows select a
// Workspace and open its ticket browser; disclosure arrows reveal each
// Workspace's session-backed tickets without leaving the page.
func workspacesPage(w *gui.Window, state *appState) gui.View {
	header := gui.Row(gui.ContainerCfg{
		ID: "workspaces-toolbar", Sizing: gui.FillFit,
		Padding: gui.NewPadding(2, 4, 2, 4), Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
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
		},
	})
	content := gui.Column(gui.ContainerCfg{
		ID: "workspaces-page", Sizing: gui.FillFill, Padding: gui.NewPadding(8, 8, 8, 8),
		Spacing: gui.SpacingPx(6), Color: c64GrayBridgePanel, Radius: gui.RadiusPx(2),
		Content: []gui.View{
			header,
			gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(0, 4, 0, 4)}),
			workspaceSidebarPanel(w, state),
		},
	})
	return pageLayout(destinationWorkspaces, "Workspaces", nil, content)
}
