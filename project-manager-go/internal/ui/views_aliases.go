package ui

import (
	views "github.com/derekhawker/project-mgr/project-manager-go/internal/ui/views"
	settingsview "github.com/derekhawker/project-mgr/project-manager-go/internal/ui/views/settings"
)

const settingsSectionModels = settingsview.SectionModels
const settingsSectionPorts = settingsview.SectionPorts
const settingsSectionRepositories = settingsview.SectionRepositories

var settingsNormalizeSection = settingsview.NormalizeSection
var settingsSectionTitle = settingsview.SectionTitle
var settingsSectionForDestination = settingsview.SectionForDestination
var settingsHeading = settingsview.HeadingSpec
var settingsSidebar = settingsview.Sidebar

type ticketMetadataPair = views.TicketMetadataPair

var ticketStatusLabel = views.TicketStatusLabel
var ticketStatusBadge = views.TicketStatusBadge
var ticketIndicator = views.TicketIndicator
var ticketIndicatorView = views.TicketIndicatorView
var ticketBlockedIndicator = views.TicketBlockedIndicator
var ticketRowActiveSession = views.TicketRowActiveSession
var ticketArchivedDateLabel = views.TicketArchivedDateLabel
var ticketListStatusCell = views.TicketListStatusCell
var ticketListIndicatorCell = views.TicketListIndicatorCell
var ticketRowActionsMenu = views.TicketRowActionsMenu
var ticketMetadataPairs = views.TicketMetadataPairs
var ticketMetadataView = views.TicketMetadataView
var ticketReaderHeader = views.TicketReaderHeader
var ticketBodyMarkdown = views.TicketBodyMarkdown
var ticketReaderColumn = views.TicketReaderColumn
var ticketReaderItems = views.TicketReaderItems

const ticketListStatusColumnWidth = views.TicketListStatusColumnWidth
const ticketListIndicatorWidth = views.TicketListIndicatorWidth
const ticketReaderMaxWidth = views.TicketReaderMaxWidth
