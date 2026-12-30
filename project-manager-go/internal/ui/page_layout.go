package ui

import (
	"fmt"

	"github.com/go-gui-org/go-gui/gui"
)

// pageHeadingSpec describes a destination page's breadcrumb masthead. The
// destination id picks the accent marker color; title text stays standard dark text.
type pageHeadingSpec struct {
	destinationID string
	items         []gui.BreadcrumbItemCfg
	selected      string
	focusable     bool
	onSelect      func(string, gui.EventCtx)
}

func newPageItems(title string, ancestors []string) []gui.BreadcrumbItemCfg {
	items := make([]gui.BreadcrumbItemCfg, 0, len(ancestors)+1)
	for i, label := range ancestors {
		items = append(items, gui.BreadcrumbItemCfg{ID: fmt.Sprintf("ancestor-%d", i), Label: label, Disabled: true})
	}
	items = append(items, gui.BreadcrumbItemCfg{ID: "title", Label: title})
	return items
}

func simplePageHeading(destinationID, title string, ancestors []string) pageHeadingSpec {
	return pageHeadingSpec{
		destinationID: destinationID,
		items:         newPageItems(title, ancestors),
		selected:      "title",
		focusable:     false,
	}
}

// workspaceTicketsHeadingSpec keeps the Workspaces crumb clickable so the
// Workspaces destination can be reopened from a Workspace's ticket browser.
func workspaceTicketsHeadingSpec(destinationID, title, workspaceName string, onWorkspaces func(gui.EventCtx)) pageHeadingSpec {
	return pageHeadingSpec{
		destinationID: destinationID,
		items: []gui.BreadcrumbItemCfg{
			{ID: "ancestor-0", Label: "Workspaces"},
			{ID: "ancestor-1", Label: workspaceName, Disabled: true},
			{ID: "title", Label: title},
		},
		selected:  "title",
		focusable: true,
		onSelect: func(id string, ctx gui.EventCtx) {
			if id == "ancestor-0" && onWorkspaces != nil {
				onWorkspaces(ctx)
			}
		},
	}
}

// workPageHeadingSpec shows the full ticket-work page heading while keeping the
// Workspaces, Workspace name, and Tickets crumbs clickable so the user can
// navigate back to the destination or ticket browser without closing the
// ticket's work session.
func workPageHeadingSpec(destinationID, title, workspaceName string, onWorkspaces, onTickets func(gui.EventCtx)) pageHeadingSpec {
	return pageHeadingSpec{
		destinationID: destinationID,
		items: []gui.BreadcrumbItemCfg{
			{ID: "ancestor-0", Label: "Workspaces"},
			{ID: "ancestor-1", Label: workspaceName},
			{ID: "ancestor-2", Label: "Tickets"},
			{ID: "title", Label: title},
		},
		selected:  "title",
		focusable: true,
		onSelect: func(id string, ctx gui.EventCtx) {
			switch id {
			case "ancestor-0":
				if onWorkspaces != nil {
					onWorkspaces(ctx)
				}
			case "ancestor-1", "ancestor-2":
				if onTickets != nil {
					onTickets(ctx)
				}
			}
		},
	}
}

// pageLayout keeps the page heading outside its loading/error/content body.
// Every page supplies its destination id and title; the destination controls
// the heading accent color, while ancestors describe its breadcrumb context.
func pageLayout(destinationID, title string, ancestors []string, content gui.View) gui.View {
	return simplePageHeading(destinationID, title, ancestors).layout(content, false)
}

func (spec pageHeadingSpec) masthead() gui.View {
	accent := appAccentForDestination(spec.destinationID)
	small := gui.CurrentTheme().TextStyleBodySmall
	small.Color = c64GrayBridgeMuted
	small.LetterSpacing = 0.1
	selectedStyle := gui.CurrentTheme().TextStyleBody.Bold()
	selectedStyle.Size = 13
	selectedStyle.Color = c64GrayBridgeText
	heading := gui.Breadcrumb(gui.BreadcrumbCfg{
		ID: "page-heading", Separator: "/", Padding: gui.NoPadding,
		PaddingTrail: gui.NoPadding, PaddingCrumb: gui.NewPadding(1, 3, 1, 3),
		// Disabled ancestors keep the same small muted ancestor typography as
		// enabled ancestor crumbs instead of falling back to the theme's
		// different-sized disabled style.
		TextStyle: small, TextStyleDisabled: small, TextStyleSelected: selectedStyle,
		A11YCfg: gui.A11YCfg{A11YLabel: "Page location"}, Selected: spec.selected,
		Focusable: spec.focusable, OnSelect: spec.onSelect, Items: spec.items,
	})
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(0, 4, 0, 4),
		Spacing: gui.SpacingPx(7), VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{
				Sizing: gui.FixedFixed, Width: 3, Height: 16, Padding: gui.NoPadding,
				Color: accent.Fill, Radius: gui.RadiusPx(2),
			}),
			heading,
		},
	})
}

// pageHeadingFrame is the shared outer heading inset used by every destination
// page, whether standalone or inside the workspace shell. Keeping the top and
// side inset here prevents shell headings from drifting away from other pages.
func pageHeadingFrame(masthead gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(8, 8, 0, 8),
		Content: []gui.View{masthead},
	})
}

// pageBodyInset is the shared padded body wrapper for non-flush pages.
func pageBodyInset(content gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NewPadding(0, secondSidebarInset, secondSidebarInset, secondSidebarInset),
		SizeBorder: gui.NoBorder, Content: []gui.View{content},
	})
}

// pageActionBar is the shared top action row for destination pages. It sits
// directly in the page body frame with no extra outer padding so primary page
// actions line up at the same top-left origin across pages.
func pageActionBar(id string, content ...gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFixed, Height: 32, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
		Content: content,
	})
}

// pageFrame stacks a heading frame above the page body. No explicit container
// IDs: terminal views must not inherit ID-bearing ancestors or go-term's
// unscoped focus IDs break.
func pageFrame(masthead, body gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Clip: true, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(0),
		Content: []gui.View{pageHeadingFrame(masthead), body},
	})
}

func (spec pageHeadingSpec) layout(content gui.View, flush bool) gui.View {
	if flush {
		return pageFrame(spec.masthead(), content)
	}
	return pageFrame(spec.masthead(), pageBodyInset(content))
}

// workspaceShellPageLayout places the page heading across the full workspace
// width, above both the ticket sidebar and the destination content. Flush
// pages keep the heading inset while the content reaches the right and bottom
// window edges below it.
func workspaceShellPageLayout(spec pageHeadingSpec, sidebar, content gui.View, flush bool) gui.View {
	body := content
	if sidebar != nil {
		if flush {
			// Keep terminal content flush to the right and bottom window
			// edges while the sidebar keeps the shared outer inset/gap.
			body = secondSidebarLayout("", secondSidebarFlushSidebar(sidebar), content)
		} else {
			body = secondSidebarLayout("", sidebar, content)
		}
	}
	if !flush {
		body = pageBodyInset(body)
	}
	return pageFrame(spec.masthead(), body)
}
