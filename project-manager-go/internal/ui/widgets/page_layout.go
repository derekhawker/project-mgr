package widgets

import (
	"fmt"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	PageContentPadding              float32 = 8
	PageHeadingFrameHorizontalInset float32 = 8
	PageHeadingFrameTopInset        float32 = 8
	PageMastheadHorizontalInset     float32 = 4
	PageMastheadSpacing             float32 = 7
	PageBreadcrumbPadY              float32 = 3
	PageBreadcrumbPadX              float32 = 4
	PageBreadcrumbGap               float32 = 2
	PageBreadcrumbIconSize          float32 = 12
	PageBreadcrumbIconGap           float32 = 4
	PageBreadcrumbSeparatorWidth    float32 = 4
	PageBreadcrumbSeparatorHeight   float32 = 12
)

// PageHeadingSpec describes a destination page's breadcrumb masthead. The
// destination id picks the breadcrumb icon accent; title text stays standard
// dark text.
type PageHeadingSpec struct {
	DestinationID string
	Items         []gui.BreadcrumbItemCfg
	Selected      string
	Focusable     bool
	OnSelect      func(string, gui.EventCtx)
}

func NewPageItems(title string, ancestors []string) []gui.BreadcrumbItemCfg {
	items := make([]gui.BreadcrumbItemCfg, 0, len(ancestors)+1)
	for i, label := range ancestors {
		items = append(items, gui.BreadcrumbItemCfg{ID: fmt.Sprintf("ancestor-%d", i), Label: label, Disabled: true})
	}
	items = append(items, gui.BreadcrumbItemCfg{ID: "title", Label: title})
	return items
}

func SimplePageHeading(destinationID, title string, ancestors []string) PageHeadingSpec {
	return PageHeadingSpec{
		DestinationID: destinationID,
		Items:         NewPageItems(title, ancestors),
		Selected:      "title",
		Focusable:     false,
	}
}

// WorkspaceTicketsHeadingSpec keeps the Workspaces crumb clickable so the
// Workspaces destination can be reopened from a Workspace's ticket browser.
func WorkspaceTicketsHeadingSpec(destinationID, title, workspaceName string, onWorkspaces func(gui.EventCtx)) PageHeadingSpec {
	return PageHeadingSpec{
		DestinationID: destinationID,
		Items: []gui.BreadcrumbItemCfg{
			{ID: "ancestor-0", Label: "Workspaces"},
			{ID: "ancestor-1", Label: workspaceName, Disabled: true},
			{ID: "title", Label: title},
		},
		Selected:  "title",
		Focusable: true,
		OnSelect: func(id string, ctx gui.EventCtx) {
			if id == "ancestor-0" && onWorkspaces != nil {
				onWorkspaces(ctx)
			}
		},
	}
}

// WorkPageHeadingSpec shows the full ticket-work page heading while keeping the
// Workspaces, Workspace name, and Tickets crumbs clickable so the user can
// navigate back to the destination or ticket browser without closing the
// ticket's work session.
func WorkPageHeadingSpec(destinationID, title, workspaceName string, onWorkspaces, onTickets func(gui.EventCtx)) PageHeadingSpec {
	return PageHeadingSpec{
		DestinationID: destinationID,
		Items: []gui.BreadcrumbItemCfg{
			{ID: "ancestor-0", Label: "Workspaces"},
			{ID: "ancestor-1", Label: workspaceName},
			{ID: "ancestor-2", Label: "Tickets"},
			{ID: "title", Label: title},
		},
		Selected:  "title",
		Focusable: true,
		OnSelect: func(id string, ctx gui.EventCtx) {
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

// PageLayout keeps the page heading outside its loading/error/content body.
// Every page supplies its destination id and title; the destination controls
// the heading accent color, while ancestors describe its breadcrumb context.
func PageLayout(destinationID, title string, ancestors []string, content gui.View) gui.View {
	return SimplePageHeading(destinationID, title, ancestors).Layout(content, false)
}

func (spec PageHeadingSpec) Masthead() gui.View {
	theme := gui.CurrentTheme()
	small := theme.TextStyleBodySmall
	small.Color = TorOSMuted
	small.LetterSpacing = 0.1
	selectedStyle := theme.TextStyleBody.Bold()
	selectedStyle.Size = 13
	selectedStyle.Color = TorOSText
	heading := spec.breadcrumbTrail(small, selectedStyle)
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(0, PageMastheadHorizontalInset, 0, PageMastheadHorizontalInset),
		Spacing: gui.SpacingPx(PageMastheadSpacing), VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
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
func (spec PageHeadingSpec) breadcrumbTrail(ancestorStyle, selectedStyle gui.TextStyle) gui.View {
	selectedIndex := PageBreadcrumbSelectedIndex(spec.Items, spec.Selected)
	content := make([]gui.View, 0, len(spec.Items)*2)
	for index, item := range spec.Items {
		if index > 0 {
			content = append(content, PageBreadcrumbSeparator())
		}
		isSelected := index == selectedIndex
		disabled := item.Disabled
		style := ancestorStyle
		if isSelected {
			style = selectedStyle
		}
		icon, iconColor := PageBreadcrumbIcon(item, spec.DestinationID, isSelected)
		var onClick func(gui.EventCtx)
		var hover gui.HoverStyle
		if !disabled && spec.OnSelect != nil {
			itemID := item.ID
			onClick = func(ctx gui.EventCtx) {
				spec.OnSelect(itemID, ctx)
				ctx.Consume()
			}
			hover = gui.HoverStyle{Color: TorOSHover, Cursor: gui.CursorPointingHand}
		}
		a11yRole := gui.AccessRoleNone
		if !disabled {
			a11yRole = gui.AccessRoleButton
		}
		content = append(content, gui.Row(gui.ContainerCfg{
			ID:     gui.ScopeID("page-heading", "crumb", item.ID),
			Sizing: gui.FitFit, Padding: gui.NewPadding(PageBreadcrumbPadY, PageBreadcrumbPadX, PageBreadcrumbPadY, PageBreadcrumbPadX),
			Spacing: gui.SpacingPx(PageBreadcrumbIconGap), VAlign: gui.VAlignMiddle,
			Color: gui.ColorTransparent, ColorBorder: gui.ColorTransparent,
			SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			A11YRole: a11yRole, A11YCfg: gui.A11YCfg{A11YLabel: item.Label},
			OnClick: AppClickOnRelease(nil, onClick), Hover: hover,
			Content: []gui.View{
				gui.Column(gui.ContainerCfg{
					Sizing: gui.FixedFixed, Width: PageBreadcrumbIconSize, Height: PageBreadcrumbIconSize,
					Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Color: gui.ColorTransparent,
					HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
					Content: []gui.View{AppIcon(icon, PageBreadcrumbIconSize, iconColor)},
				}),
				gui.Text(gui.TextCfg{Text: item.Label, TextStyle: style, Sizing: gui.FitFit, Mode: gui.TextModeSingleLine}),
			},
		}))
	}
	return gui.Row(gui.ContainerCfg{
		ID: "page-heading", Sizing: gui.FitFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(PageBreadcrumbGap), VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
		Focusable: spec.Focusable, A11YRole: gui.AccessRoleToolbar,
		A11YCfg: gui.A11YCfg{A11YLabel: "Page location"},
		Content: content,
	})
}

func PageBreadcrumbSeparator() gui.View {
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FixedFixed, Width: PageBreadcrumbSeparatorWidth, Height: 16,
		Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
		HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
		Content: []gui.View{gui.Column(gui.ContainerCfg{
			Sizing: gui.FixedFixed, Width: 1, Height: PageBreadcrumbSeparatorHeight,
			Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Radius: gui.NoRadius,
			Color: TorOSDivider, Transform: gui.Skew(-18, 0),
		})},
	})
}

func PageBreadcrumbSelectedIndex(items []gui.BreadcrumbItemCfg, selected string) int {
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

func PageBreadcrumbIcon(item gui.BreadcrumbItemCfg, destinationID string, selected bool) (string, gui.Color) {
	if selected {
		if destination, ok := FindNavigationDestination(destinationID); ok {
			return destination.Icon, destination.Accent.Fill
		}
		return "fileText", TorOSIconFile
	}
	switch strings.ToLower(strings.TrimSpace(item.Label)) {
	case "workspaces":
		return "folder", TorOSIconFolder
	case "tickets":
		return "ticket", TorOSBlue
	case "quick requests":
		return "list", TorOSIconAmber
	case "pull requests":
		return "branch", TorOSLavender
	case "ports":
		return "ports", TorOSCyan
	case "repositories":
		return "folderOpen", TorOSPurple
	case "settings":
		return "settings", TorOSOchre
	}
	if strings.HasPrefix(item.ID, "ancestor-") {
		return "folder", TorOSIconFolder
	}
	return "fileText", TorOSIconFile
}

// PageHeadingFrame is the shared outer heading inset used by every destination
// page, whether standalone or inside the workspace shell. Keeping the top and
// side inset here prevents shell headings from drifting away from other pages.
func PageHeadingFrame(masthead gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(
			PageHeadingFrameTopInset, PageHeadingFrameHorizontalInset, 0, PageHeadingFrameHorizontalInset),
		Content: []gui.View{masthead},
	})
}

// PageBodyInset is the shared body wrapper for non-flush pages. The TorOS
// shell keeps page bodies flush to the window's right and bottom edges;
// panes separate themselves with their framed borders and elevation shadows
// rather than outer page padding.
func PageBodyInset(content gui.View) gui.View {
	padding := gui.NewPadding(0, SecondSidebarInset, SecondSidebarInset, SecondSidebarInset)
	if SecondSidebarInset == 0 {
		padding = gui.NoPadding
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: padding,
		SizeBorder: gui.NoBorder, Content: []gui.View{content},
	})
}

// PageActionBar is the shared top action row for destination pages. It keeps a
// 32px minimum height, centers controls vertically, and applies the shared 8px
// horizontal inset so primary actions line up across pages.
func PageActionBar(id string, content ...gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{
		ID: id, Sizing: gui.FillFixed, Height: 32, MinHeight: 32,
		Padding: gui.NewPadding(0, PageContentPadding, 0, PageContentPadding),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
		Content: content,
	})
}

// PageContentInset wraps non-list page content (forms, messages, toolbars
// inside panels, and text blocks) in the shared 8px content inset. Lists,
// terminals, highlights and dividers stay full-width and are never wrapped.
func PageContentInset(content gui.View) gui.View {
	if content == nil {
		return nil
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(PageContentPadding, PageContentPadding, PageContentPadding, PageContentPadding),
		SizeBorder: gui.NoBorder, Content: []gui.View{content},
	})
}

// PageMessageInset pads a text/empty/error message inside a full-width list.
func PageMessageInset(content gui.View) gui.View {
	return PageMessageInsetWith(content, PageContentPadding)
}

// PageMessageInsetWide aligns text/empty/error messages with a 12px row inset.
func PageMessageInsetWide(content gui.View) gui.View {
	return PageMessageInsetWith(content, 12)
}

func PageMessageInsetWith(content gui.View, horizontal float32) gui.View {
	if content == nil {
		return nil
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(PageContentPadding, horizontal, PageContentPadding, horizontal),
		SizeBorder: gui.NoBorder, Content: []gui.View{content},
	})
}

// PageFrame stacks a heading frame above the page body. No explicit container
// IDs: terminal views must not inherit ID-bearing ancestors or go-term's
// unscoped focus IDs break.
func PageFrame(masthead, body gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Clip: true, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(0),
		Content: []gui.View{PageHeadingFrame(masthead), body},
	})
}

func (spec PageHeadingSpec) Layout(content gui.View, flush bool) gui.View {
	if flush {
		return PageFrame(spec.Masthead(), content)
	}
	return PageFrame(spec.Masthead(), PageBodyInset(content))
}

// WorkspaceShellPageLayout places the page heading across the full workspace
// width, above both the ticket sidebar and the destination content. Flush
// pages keep the heading inset while the content reaches the right and bottom
// window edges below it.
func WorkspaceShellPageLayout(spec PageHeadingSpec, sidebar, content gui.View, flush bool) gui.View {
	body := content
	if sidebar != nil {
		if flush {
			// Keep terminal content flush to the right and bottom window
			// edges while the sidebar keeps the shared outer inset/gap.
			body = SecondSidebarLayout("", SecondSidebarFlushSidebar(sidebar), content)
		} else {
			body = SecondSidebarLayout("", sidebar, content)
		}
	}
	if !flush {
		body = PageBodyInset(body)
	}
	return PageFrame(spec.Masthead(), body)
}
