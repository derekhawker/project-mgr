package ui

import "github.com/go-gui-org/go-gui/gui"

// Shared second-sidebar geometry. Workspaces, Pull Requests, and Tickets use
// the same outer 8px page frame, 280px sidebar pane, 8px internal panel
// padding, and 8px gap between the sidebar and content pane.
const (
	secondSidebarWidth   float32 = 280
	secondSidebarPadding float32 = 8
	secondSidebarGap     float32 = 8
	secondSidebarInset   float32 = 8

	// secondSidebarColumnWidth is the horizontal space consumed by the
	// padded sidebar pane and the gap before content on flush pages.
	secondSidebarColumnWidth = secondSidebarInset + secondSidebarWidth + secondSidebarGap
	// ticketWorkSidebarColumnWidth includes the collapsed 24px ticket-work
	// gutter in the same shared frame/gap geometry.
	ticketWorkSidebarColumnWidth = secondSidebarInset + ticketWorkSidebarGutterWidth + secondSidebarGap
)

type secondSidebarPaneConfig struct {
	ID         string
	FixedWidth bool
	// FitHeight lets a stacked panel size to its content instead of filling
	// the remaining sidebar column height.
	FitHeight bool
	Fill      gui.Color
	Padding   float32
	Spacing   float32
	Content   []gui.View
}

// secondSidebarPane is the shared panel surface for a second sidebar or a
// single-pane destination list. It has panel fill/radius, no visible border,
// and caller-supplied padding and spacing (use secondSidebarPadding for the
// standard 8px inset).
func secondSidebarPane(cfg secondSidebarPaneConfig) gui.View {
	padding := cfg.Padding
	spacing := cfg.Spacing
	fill := cfg.Fill
	if !fill.IsSet() {
		fill = c64GrayBridgePanel
	}
	paddingCfg := gui.NoPadding
	if padding > 0 {
		paddingCfg = gui.NewPadding(padding, padding, padding, padding)
	}
	container := gui.ContainerCfg{
		ID: cfg.ID, Sizing: gui.FillFill,
		Padding: paddingCfg,
		Spacing: gui.SpacingPx(spacing), Color: fill, Radius: gui.RadiusPx(2),
		SizeBorder: gui.NoBorder, Content: cfg.Content,
	}
	if cfg.FixedWidth {
		container.Width = secondSidebarWidth
		if cfg.FitHeight {
			container.Sizing = gui.FixedFit
		} else {
			container.Sizing = gui.FixedFill
		}
	} else if cfg.FitHeight {
		container.Sizing = gui.FillFit
	}
	return gui.Column(container)
}

// secondSidebarLayout places a fixed-width sidebar beside its content pane
// with the shared 8px gap. The ID may be empty for shell containers that wrap
// terminals, because go-term focus IDs are unscoped.
func secondSidebarLayout(id string, sidebar, content gui.View) gui.View {
	items := make([]gui.View, 0, 2)
	if sidebar != nil {
		items = append(items, sidebar)
	}
	if content != nil {
		items = append(items, content)
	}
	return gui.Row(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFill, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(secondSidebarGap), SizeBorder: gui.NoBorder,
		Content: items,
	})
}

// secondSidebarFlushSidebar gives a sidebar on a flush terminal page the same
// outer left/bottom inset as the shared pageBodyInset frame while leaving the
// content flush to the right and bottom window edges.
func secondSidebarFlushSidebar(sidebar gui.View) gui.View {
	if sidebar == nil {
		return nil
	}
	return gui.Column(gui.ContainerCfg{
		Sizing:     gui.FitFill,
		Padding:    gui.NewPadding(0, 0, secondSidebarInset, secondSidebarInset),
		SizeBorder: gui.NoBorder,
		Content:    []gui.View{sidebar},
	})
}

// secondSidebarSinglePane wraps a single-pane destination in the same shared
// pane treatment, filling the available body width.
func secondSidebarSinglePane(id string, content ...gui.View) gui.View {
	return secondSidebarPane(secondSidebarPaneConfig{
		ID: id, Fill: c64GrayBridgePanel, Padding: secondSidebarPadding,
		Spacing: 6, Content: content,
	})
}
