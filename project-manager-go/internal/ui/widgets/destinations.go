package widgets

const (
	DestinationTickets       = "tickets"
	DestinationQuickRequests = "quickRequests"
	DestinationWorkspaces    = "workspaces"
	DestinationPullRequests  = "pullRequests"
	DestinationPorts         = "ports"
	DestinationRepositories  = "repositories"
	DestinationSettings      = "settings"
)

type NavigationDestination struct {
	ID          string
	Accent      AppAccent
	Short       string
	Label       string
	Icon        string
	Group       string
	GroupAction bool
}

// AppNavigationDestinations is the single source of truth for destination
// labels, shortcuts, icons, and accents. Page breadcrumb icons derive their
// accent from the destination id, never from user-written titles; the active
// navigation item uses the neutral light-surface selection fill. GroupAction
// destinations are not separate rail rows: they render as the group header's
// action icon, so the unified Settings sections keep the same Models, Ports,
// Repositories order as the Settings sidebar.
var AppNavigationDestinations = []NavigationDestination{
	{ID: DestinationTickets, Accent: AppAccentBlue, Short: "Tix", Label: "Tickets", Icon: "ticket"},
	{ID: DestinationQuickRequests, Accent: AppAccentOchre, Short: "QRs", Label: "Quick requests", Icon: "list"},
	{ID: DestinationWorkspaces, Accent: AppAccentGreen, Short: "Wksp", Label: "Workspaces", Icon: "folder"},
	{ID: DestinationPullRequests, Accent: AppAccentLavender, Short: "PRs", Label: "Pull requests", Icon: "branch"},
	{ID: DestinationSettings, Accent: AppAccentOchre, Short: "Set", Label: "Settings", Icon: "settings", Group: "Settings", GroupAction: true},
	{ID: DestinationPorts, Accent: AppAccentCyan, Short: "Ports", Label: "Ports", Icon: "ports", Group: "Settings"},
	{ID: DestinationRepositories, Accent: AppAccentPurple, Short: "Repo", Label: "Repositories", Icon: "folderOpen", Group: "Settings"},
}

func FindNavigationDestination(id string) (NavigationDestination, bool) {
	for _, destination := range AppNavigationDestinations {
		if destination.ID == id {
			return destination, true
		}
	}
	return NavigationDestination{}, false
}

func AppAccentForDestination(id string) AppAccent {
	if destination, ok := FindNavigationDestination(id); ok {
		return destination.Accent
	}
	return AppAccentBlue
}
