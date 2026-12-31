package ui

import "github.com/go-gui-org/go-gui/gui"

// Shared second-sidebar geometry. Workspaces, Pull Requests, and Tickets use
// the same flush page frame (no outer margin), 280px sidebar pane, 8px
// internal panel padding, and flush edge between the sidebar and content pane.
// Distinct panes separate with their own 2px border and elevation shadow
// rather than loose outer whitespace.
const (
	secondSidebarWidth   float32 = 280
	secondSidebarPadding float32 = 8
	secondSidebarGap     float32 = 0
	secondSidebarInset   float32 = 0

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
	// Unframed omits the 2px border and shadow border for pure
	// layout/background wrappers such as the outer ticket-sidebar column.
	Unframed bool
	Content  []gui.View
}

// secondSidebarPane is the shared panel surface for a second sidebar or a
// single-pane destination list. Sidebars use the warm-grey TorOS file-pane
// fill; framed panes carry the shared 2px border and shadow border, with
// caller-supplied padding and spacing (use secondSidebarPadding for the
// standard 8px inset). Sidebar/file panes frame themselves with the sidebar seam
// so they never get a light outline; other light panes keep torOSDivider.
func secondSidebarPane(cfg secondSidebarPaneConfig) gui.View {
	padding := cfg.Padding
	spacing := cfg.Spacing
	fill := cfg.Fill
	if !fill.IsSet() {
		fill = torOSSidebar
	}
	paddingCfg := gui.NoPadding
	if padding > 0 {
		paddingCfg = gui.NewPadding(padding, padding, padding, padding)
	}
	sizeBorder := gui.NoBorder
	colorBorder := gui.ColorTransparent
	var shadow *gui.BoxShadow
	if !cfg.Unframed {
		sizeBorder = gui.BorderPx(torOSDividerWidth)
		colorBorder = torOSDivider
		if fill.Eq(torOSSidebar) || fill.Eq(torOSSidebarSeam) {
			colorBorder = torOSSidebarSeam
		}
		shadow = torOSElevationShadow
	}
	container := gui.ContainerCfg{
		ID: cfg.ID, Sizing: gui.FillFill,
		Padding: paddingCfg,
		Spacing: gui.SpacingPx(spacing), Color: fill, Radius: gui.RadiusPx(2),
		SizeBorder: sizeBorder, ColorBorder: colorBorder, Shadow: shadow,
		Content: cfg.Content,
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
// with the shared flush edge. The ID may be empty for shell containers that
// wrap terminals, because go-term focus IDs are unscoped.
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

// secondSidebarFlushSidebar keeps a sidebar on a flush terminal page aligned
// with the shared pageBodyInset frame while leaving the content flush to the
// right and bottom window edges.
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
	// Single-pane destinations are full-bleed scrollable panels: their
	// scrollbar sits flush at the panel edge while the scroll content carries
	// the shared secondSidebarPadding inset.
	return secondSidebarPane(secondSidebarPaneConfig{
		ID: id, Fill: torOSPage, Padding: 0,
		Spacing: 0, Content: content,
	})
}
