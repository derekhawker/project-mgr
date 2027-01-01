package ui

import "github.com/go-gui-org/go-gui/gui"

func (s *appState) currentSettingsSection() string {
	return settingsNormalizeSection(s.settingsSection)
}

func (s *appState) selectSettingsSection(window *gui.Window, section string) {
	section = settingsNormalizeSection(section)
	previous := s.currentSettingsSection()
	s.showSettings = true
	s.showPullRequests = false
	s.showWorkspaces = false
	s.showQuickRequests = false
	s.showTicketsDestination = false
	s.quickRequests.deleteMode = false
	s.quickRequests.selectedDelete = nil
	s.settingsSection = section
	s.closePullRequestToolTerminal()
	s.leaveQuickRequestPage(window)
	s.leaveChangeReview(window)
	if section == settingsSectionPorts && (previous != section || !s.ports.loaded) {
		s.openPorts(window)
	}
	if section == settingsSectionRepositories && !s.repositoryState.loaded && !s.repositoryState.loading {
		s.loadRepositories(window)
	}
	if section == settingsSectionModels && !s.model.loaded && !s.model.loading {
		s.loadModels(window)
	}
	if window != nil {
		window.InvalidateLayout()
	}
}

func settingsHeadingSpec(section string) pageHeadingSpec {
	return settingsHeading(section, func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).selectSettingsSection(ctx.Window, settingsSectionModels)
		ctx.Consume()
	})
}

func settingsPage(w *gui.Window, state *appState) gui.View {
	section := state.currentSettingsSection()
	spec := settingsHeadingSpec(section)
	body := modelsSettingsBody(state)
	switch section {
	case settingsSectionPorts:
		body = portsPageContent(w, state)
	case settingsSectionRepositories:
		body = repositoryPageContent(w, &state.repositoryState)
	}
	content := secondSidebarLayout(
		"settings-body",
		settingsSidebar(section, func(next string, ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).selectSettingsSection(ctx.Window, next)
			ctx.Consume()
		}),
		secondSidebarSinglePane("settings-content", body),
	)
	return spec.Layout(content, false)
}
