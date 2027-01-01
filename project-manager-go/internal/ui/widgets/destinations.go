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
	ID           string
	Accent       AppAccent
	Label        string
	CompactLabel string
	Icon         string
}

// AppNavigationDestinations is the single source of truth for destination
// labels, compact labels, icons, and accents. Page breadcrumb icons derive
// their accent from the destination id, never from user-written titles; the
// active navigation item uses the neutral light-surface selection fill.
var AppNavigationDestinations = []NavigationDestination{
	{ID: DestinationTickets, Accent: AppAccentBlue, Label: "Tickets", CompactLabel: "Tickets", Icon: "ticket"},
	{ID: DestinationQuickRequests, Accent: AppAccentOchre, Label: "Quick requests", CompactLabel: "QRs", Icon: "list"},
	{ID: DestinationWorkspaces, Accent: AppAccentGreen, Label: "Workspaces", CompactLabel: "Workspaces", Icon: "folder"},
	{ID: DestinationPullRequests, Accent: AppAccentLavender, Label: "Pull requests", CompactLabel: "PRs", Icon: "branch"},
	{ID: DestinationSettings, Accent: AppAccentOchre, Label: "Settings", Icon: "settings"},
	{ID: DestinationPorts, Accent: AppAccentCyan, Label: "Ports", CompactLabel: "Ports", Icon: "ports"},
	{ID: DestinationRepositories, Accent: AppAccentPurple, Label: "Repositories", CompactLabel: "Repos", Icon: "folderOpen"},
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
