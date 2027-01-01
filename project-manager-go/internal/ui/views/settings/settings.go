package settings

import (
	widgets "github.com/derekhawker/project-mgr/project-manager-go/internal/ui/widgets"
	"github.com/go-gui-org/go-gui/gui"
)

const (
	SectionModels       = "models"
	SectionPorts        = "ports"
	SectionRepositories = "repositories"
)

type Section struct {
	ID    string
	Label string
}

var sections = []Section{
	{ID: SectionModels, Label: "Models"},
	{ID: SectionPorts, Label: "Ports"},
	{ID: SectionRepositories, Label: "Repositories"},
}

// Sections returns the Settings sub-navigation sections in display order.
func Sections() []Section {
	return append([]Section(nil), sections...)
}

// NormalizeSection keeps unknown or empty section ids on Models.
func NormalizeSection(section string) string {
	switch section {
	case SectionPorts, SectionRepositories:
		return section
	default:
		return SectionModels
	}
}

func SectionTitle(section string) string {
	switch NormalizeSection(section) {
	case SectionPorts:
		return "Ports"
	case SectionRepositories:
		return "Repositories"
	default:
		return "Models"
	}
}

// SectionForDestination maps the Settings destination and its rail shortcuts
// to unified Settings sections.
func SectionForDestination(destinationID string) (string, bool) {
	switch destinationID {
	case widgets.DestinationSettings:
		return SectionModels, true
	case widgets.DestinationPorts:
		return SectionPorts, true
	case widgets.DestinationRepositories:
		return SectionRepositories, true
	default:
		return "", false
	}
}

// HeadingSpec builds the Settings / <section> breadcrumb heading.
func HeadingSpec(section string, onSettings func(gui.EventCtx)) widgets.PageHeadingSpec {
	section = NormalizeSection(section)
	return widgets.PageHeadingSpec{
		DestinationID: widgets.DestinationSettings,
		Items: []gui.BreadcrumbItemCfg{
			{ID: "ancestor-0", Label: "Settings"},
			{ID: "title", Label: SectionTitle(section)},
		},
		Selected:  "title",
		Focusable: true,
		OnSelect: func(id string, ctx gui.EventCtx) {
			if id == "ancestor-0" && onSettings != nil {
				onSettings(ctx)
			}
		},
	}
}

// Sidebar renders the unified Settings sub-navigation pane. Rail shortcuts for
// Ports and Repositories open this same page with their section selected.
func Sidebar(section string, onSelect func(section string, ctx gui.EventCtx)) gui.View {
	section = NormalizeSection(section)
	return gui.Themed(widgets.AppSidebarTheme, func(*gui.Window) gui.View {
		rows := make([]gui.View, 0, len(sections))
		for _, item := range sections {
			item := item
			selected := section == item.ID
			style := gui.CurrentTheme().TextStyleBody
			if selected {
				style = style.Bold()
				style.Color = widgets.TorOSText
			}
			accessState := gui.AccessState(0)
			if selected {
				accessState = gui.AccessStateSelected
			}
			rows = append(rows, widgets.AppListRowButton(gui.ButtonCfg{
				ID:      "settings-nav-" + item.ID,
				A11YCfg: gui.A11YCfg{A11YLabel: item.Label}, A11YState: accessState,
				Content: []gui.View{gui.Text(gui.TextCfg{
					Text: item.Label, TextStyle: style, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				})},
				Variant: gui.ButtonGhost, Sizing: gui.FillFit,
				Padding: gui.NewPadding(4, 8, 4, 8),
				Radius:  gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
				OnClick: func(ctx gui.EventCtx) {
					if onSelect != nil {
						onSelect(item.ID, ctx)
					}
				},
			}))
		}
		// Mirror the ticket sidebar: an unframed darker seam column holding
		// the main-nav heading strip above a stacked, framed warm-grey pane.
		return widgets.SecondSidebarPane(widgets.SecondSidebarPaneConfig{
			ID: "settings-sidebar", FixedWidth: true, Fill: widgets.TorOSSidebarSeam,
			Padding: 0, Spacing: 6, Unframed: true,
			Content: []gui.View{
				sidebarHeading(),
				widgets.SecondSidebarPane(widgets.SecondSidebarPaneConfig{
					ID: "settings-nav-pane", FixedWidth: true,
					Padding: 0, Spacing: 0,
					Content: []gui.View{
						widgets.AppScrollable(gui.ContainerCfg{
							ID: "settings-nav-list", Sizing: gui.FillFill, ScrollMode: gui.ScrollVerticalOnly,
						}, gui.NewPadding(widgets.SecondSidebarPadding, 0, widgets.SecondSidebarPadding, 0), 0,
							widgets.AppJoinListDividers(rows)),
					},
				}),
			},
		})
	})
}

// sidebarHeading uses the same visible strip treatment as the ticket sidebar's
// Active Sessions heading: main-nav surface fill and padding, bold 12px
// sidebar-ink title, and an accessible heading role.
func sidebarHeading() gui.View {
	style := gui.CurrentTheme().TextStyleBodySmall.Bold()
	style.Size = 12
	style.Color = widgets.TorOSSidebarInk
	return gui.Row(gui.ContainerCfg{
		ID: "settings-sidebar-heading", Sizing: gui.FillFit,
		Padding: gui.NewPadding(widgets.SecondSidebarPadding, widgets.SecondSidebarPadding, 0, widgets.SecondSidebarPadding),
		VAlign:  gui.VAlignMiddle, SizeBorder: gui.NoBorder, Color: widgets.TorOSNavPanel,
		A11YRole: gui.AccessRoleHeading, A11YCfg: gui.A11YCfg{A11YLabel: "Settings"},
		Content: []gui.View{gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFill, Padding: gui.NewPadding(0, 4, 0, 0),
			SizeBorder: gui.NoBorder, Color: widgets.TorOSNavPanel, VAlign: gui.VAlignMiddle,
			Content: []gui.View{gui.Text(gui.TextCfg{
				ID: "settings-sidebar-title", Text: "Settings", TextStyle: style,
				Sizing: gui.FillFit, Focusable: true, FocusSkip: true,
			})},
		})},
	})
}
