package ui

import (
	"fmt"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	pageContentPadding              float32 = 8
	pageHeadingFrameHorizontalInset float32 = 8
	pageHeadingFrameTopInset        float32 = 8
	pageMastheadHorizontalInset     float32 = 4
	pageMastheadSpacing             float32 = 7
	pageBreadcrumbPadY              float32 = 3
	pageBreadcrumbPadX              float32 = 4
	pageBreadcrumbGap               float32 = 2
	pageBreadcrumbIconSize          float32 = 12
	pageBreadcrumbIconGap           float32 = 4
	pageBreadcrumbSeparatorWidth    float32 = 4
	pageBreadcrumbSeparatorHeight   float32 = 12
)

// pageHeadingSpec describes a destination page's breadcrumb masthead. The
// destination id picks the breadcrumb icon accent; title text stays standard
// dark text.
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
	theme := gui.CurrentTheme()
	small := theme.TextStyleBodySmall
	small.Color = torOSMuted
	small.LetterSpacing = 0.1
	selectedStyle := theme.TextStyleBody.Bold()
	selectedStyle.Size = 13
	selectedStyle.Color = torOSText
	heading := spec.breadcrumbTrail(small, selectedStyle)
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(0, pageMastheadHorizontalInset, 0, pageMastheadHorizontalInset),
		Spacing: gui.SpacingPx(pageMastheadSpacing), VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
		Content: []gui.View{
			heading,
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}),
		},
	})
}

// breadcrumbTrail renders the page trail as inline page content with small
// colored icons and subtle thin separators rather than raised tabs. The root
// keeps the page-heading ID and each crumb keeps its scoped
// page-heading:crumb:<id> ID for navigation.
func (spec pageHeadingSpec) breadcrumbTrail(ancestorStyle, selectedStyle gui.TextStyle) gui.View {
	selectedIndex := pageBreadcrumbSelectedIndex(spec.items, spec.selected)
	content := make([]gui.View, 0, len(spec.items)*2)
	for index, item := range spec.items {
		if index > 0 {
			content = append(content, pageBreadcrumbSeparator())
		}
		isSelected := index == selectedIndex
		disabled := item.Disabled
		style := ancestorStyle
		if isSelected {
			style = selectedStyle
		}
		icon, iconColor := pageBreadcrumbIcon(item, spec.destinationID, isSelected)
		var onClick func(gui.EventCtx)
		var onHover func(gui.EventCtx)
		if !disabled && spec.onSelect != nil {
			itemID := item.ID
			onClick = func(ctx gui.EventCtx) {
				spec.onSelect(itemID, ctx)
				ctx.Consume()
			}
			onHover = func(ctx gui.EventCtx) {
				if ctx.Window != nil {
					ctx.Window.SetMouseCursorPointingHand()
				}
				if ctx.Layout != nil && ctx.Layout.Shape != nil {
					ctx.Layout.Shape.Color = torOSHover
				}
			}
		}
		a11yRole := gui.AccessRoleNone
		if !disabled {
			a11yRole = gui.AccessRoleButton
		}
		content = append(content, gui.Row(gui.ContainerCfg{
			ID:     gui.ScopeID("page-heading", "crumb", item.ID),
			Sizing: gui.FitFit, Padding: gui.NewPadding(pageBreadcrumbPadY, pageBreadcrumbPadX, pageBreadcrumbPadY, pageBreadcrumbPadX),
			Spacing: gui.SpacingPx(pageBreadcrumbIconGap), VAlign: gui.VAlignMiddle,
			Color: gui.ColorTransparent, ColorBorder: gui.ColorTransparent,
			SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			A11YRole: a11yRole, A11YCfg: gui.A11YCfg{A11YLabel: item.Label},
			OnClick: appClickOnRelease(nil, onClick), OnHover: onHover,
			Content: []gui.View{
				gui.Column(gui.ContainerCfg{
					Sizing: gui.FixedFixed, Width: pageBreadcrumbIconSize, Height: pageBreadcrumbIconSize,
					Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Color: gui.ColorTransparent,
					HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
					Content: []gui.View{appIcon(icon, pageBreadcrumbIconSize, iconColor)},
				}),
				gui.Text(gui.TextCfg{Text: item.Label, TextStyle: style, Sizing: gui.FitFit, Mode: gui.TextModeSingleLine}),
			},
		}))
	}
	return gui.Row(gui.ContainerCfg{
		ID: "page-heading", Sizing: gui.FitFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(pageBreadcrumbGap), VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
		Focusable: spec.focusable, A11YRole: gui.AccessRoleToolbar,
		A11YCfg: gui.A11YCfg{A11YLabel: "Page location"},
		Content: content,
	})
}

func pageBreadcrumbSeparator() gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FixedFixed, Width: pageBreadcrumbSeparatorWidth, Height: 16,
		Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
		HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
		Content: []gui.View{gui.Column(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: 1, Height: pageBreadcrumbSeparatorHeight,
			Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			Color: torOSDivider, Transform: gui.Skew(-18, 0),
		})},
	})
}

func pageBreadcrumbSelectedIndex(items []gui.BreadcrumbItemCfg, selected string) int {
	for i, item := range items {
		if item.ID == selected && !item.Disabled {
			return i
		}
	}
	for i := len(items) - 1; i >= 0; i-- {
		if !items[i].Disabled {
			return i
		}
	}
	return len(items) - 1
}

func pageBreadcrumbIcon(item gui.BreadcrumbItemCfg, destinationID string, selected bool) (string, gui.Color) {
	if selected {
		if destination, ok := findNavigationDestination(destinationID); ok {
			return destination.Icon, destination.Accent.Fill
		}
		return "fileText", torOSIconFile
	}
	switch strings.ToLower(strings.TrimSpace(item.Label)) {
	case "workspaces":
		return "folder", torOSIconFolder
	case "tickets":
		return "ticket", torOSBlue
	case "quick requests":
		return "list", torOSIconAmber
	case "pull requests":
		return "branch", torOSLavender
	case "ports":
		return "ports", torOSCyan
	case "repositories":
		return "folderOpen", torOSPurple
	}
	if strings.HasPrefix(item.ID, "ancestor-") {
		return "folder", torOSIconFolder
	}
	return "fileText", torOSIconFile
}

// pageHeadingFrame is the shared outer heading inset used by every destination
// page, whether standalone or inside the workspace shell. Keeping the top and
// side inset here prevents shell headings from drifting away from other pages.
func pageHeadingFrame(masthead gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(
			pageHeadingFrameTopInset, pageHeadingFrameHorizontalInset, 0, pageHeadingFrameHorizontalInset),
		Content: []gui.View{masthead},
	})
}

// pageBodyInset is the shared body wrapper for non-flush pages. The TorOS
// shell keeps page bodies flush to the window's right and bottom edges;
// panes separate themselves with their framed borders and elevation shadows
// rather than outer page padding.
func pageBodyInset(content gui.View) gui.View {
	padding := gui.NewPadding(0, secondSidebarInset, secondSidebarInset, secondSidebarInset)
	if secondSidebarInset == 0 {
		padding = gui.NoPadding
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: padding,
		SizeBorder: gui.NoBorder, Content: []gui.View{content},
	})
}

// pageActionBar is the shared top action row for destination pages. It keeps a
// 32px minimum height, centers controls vertically, and applies the shared 8px
// horizontal inset so primary actions line up across pages.
func pageActionBar(id string, content ...gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFixed, Height: 32, MinHeight: 32,
		Padding: gui.NewPadding(0, pageContentPadding, 0, pageContentPadding),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
		Content: content,
	})
}

// pageContentInset wraps non-list page content (forms, messages, toolbars
// inside panels, and text blocks) in the shared 8px content inset. Lists,
// terminals, highlights and dividers stay full-width and are never wrapped.
func pageContentInset(content gui.View) gui.View {
	if content == nil {
		return nil
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(pageContentPadding, pageContentPadding, pageContentPadding, pageContentPadding),
		SizeBorder: gui.NoBorder, Content: []gui.View{content},
	})
}

// pageMessageInset pads a text/empty/error message inside a full-width list.
func pageMessageInset(content gui.View) gui.View {
	return pageMessageInsetWith(content, pageContentPadding)
}

// pageMessageInsetWide aligns text/empty/error messages with a 12px row inset.
func pageMessageInsetWide(content gui.View) gui.View {
	return pageMessageInsetWith(content, 12)
}

func pageMessageInsetWith(content gui.View, horizontal float32) gui.View {
	if content == nil {
		return nil
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(pageContentPadding, horizontal, pageContentPadding, horizontal),
		SizeBorder: gui.NoBorder, Content: []gui.View{content},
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
