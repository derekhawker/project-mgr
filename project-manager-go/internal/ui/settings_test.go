package ui

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	portops "github.com/derekhawker/project-mgr/project-manager-go/internal/ports"
	"github.com/go-gui-org/go-gui/gui"
)

func settingsTestWait(t *testing.T, w *gui.Window, condition func(*appState) bool, message string) *appState {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if condition(current) {
			return current
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: saving=%v loading=%v portsBusy=%v repoLoading=%v settings=%v section=%q",
				message, current.model.saving, current.model.loading, current.ports.busy,
				current.repositoryState.loading, current.showSettings, current.settingsSection)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func settingsTestCatalog() []opencode.ModelCatalogEntry {
	return []opencode.ModelCatalogEntry{
		{ProviderID: "openai", ID: "gpt-6-luna", Name: "GPT-6 Luna", Enabled: true, Status: "active"},
		{ProviderID: "openai", ID: "gpt-5", Name: "GPT-5", Enabled: true, Status: "active"},
		{ProviderID: "opencode", ID: "deepseek-v4.1-flash-free", Name: "DeepSeek Free", Enabled: true, Status: "active"},
		{ProviderID: "opencode", ID: "qwen-free", Name: "Qwen Free", Enabled: true, Status: "active"},
	}
}

func TestSettingsDestinationUnifiesPortsRepositoriesAndRailShortcuts(t *testing.T) {
	originalList := listPortListenersForRefresh
	originalLoad := loadSavedPortSelectionForOpen
	listPortListenersForRefresh = func() ([]portops.PortListener, error) { return nil, nil }
	loadSavedPortSelectionForOpen = func(string) (string, error) { return defaultPortsSelection, nil }
	t.Cleanup(func() {
		listPortListenersForRefresh = originalList
		loadSavedPortSelectionForOpen = originalLoad
	})

	state := navigationTestState(t)
	state.dataPath = featureDB(t)
	state.model = modelState{
		loaded: true, current: "openai/gpt-6-luna",
		proposalCurrent: "opencode/deepseek-v4.1-flash-free",
		catalog:         settingsTestCatalog(),
	}
	w := navigationTestWindow(t, state)

	navigationTestOpenSettingsModels(t, w)
	current := gui.State[appState](w)
	if !current.showSettings || current.currentDestination() != destinationSettings ||
		current.currentSettingsSection() != settingsSectionModels {
		t.Fatalf("Settings destination not selected: show=%v destination=%q section=%q",
			current.showSettings, current.currentDestination(), current.currentSettingsSection())
	}
	layout := w.TestRender(nil)
	heading := findChangeReviewTestLayout(layout, "page-heading")
	if heading == nil || !portsTestHasText(heading, "Settings") || !portsTestHasText(heading, "Models") {
		t.Fatal("Settings / Models heading missing")
	}
	if len(w.ResolveID(gui.ScopeID("page-heading", "crumb", "ancestor-0"))) == 0 {
		t.Fatal("Settings subpage should keep a nested Settings breadcrumb")
	}
	sidebar := secondSidebarTestNode(t, layout, w, "settings-sidebar")
	if sidebar.Shape.Width != secondSidebarWidth {
		t.Fatalf("Settings sidebar width = %.1f, want %.1f", sidebar.Shape.Width, secondSidebarWidth)
	}
	if !sidebar.Shape.Color.Eq(torOSSidebarSeam) {
		t.Fatalf("Settings sidebar outer column fill = %+v, want ticket-sidebar seam %+v", sidebar.Shape.Color, torOSSidebarSeam)
	}
	if sidebar.Shape.ColorBorder.A != 0 || sidebar.Shape.Radius > 2.01 {
		t.Fatalf("Settings sidebar outer column should be an unframed seam column: border=%+v radius=%.1f",
			sidebar.Shape.ColorBorder, sidebar.Shape.Radius)
	}
	navPane := secondSidebarTestNode(t, layout, w, "settings-nav-pane")
	if !navPane.Shape.Color.Eq(torOSSidebar) {
		t.Fatalf("Settings nav pane fill = %+v, want framed warm-grey sidebar %+v", navPane.Shape.Color, torOSSidebar)
	}
	if navPane.Shape.X != sidebar.Shape.X || navPane.Shape.Width != sidebar.Shape.Width {
		t.Fatalf("Settings nav pane should align flush with sidebar column: pane x=%.1f w=%.1f column x=%.1f w=%.1f",
			navPane.Shape.X, navPane.Shape.Width, sidebar.Shape.X, sidebar.Shape.Width)
	}
	if navPane.Shape.SizeBorder != torOSDividerWidth || !navPane.Shape.ColorBorder.Eq(torOSSidebarSeam) {
		t.Fatalf("Settings nav pane should carry the 2px dark seam border: width=%g border=%+v",
			navPane.Shape.SizeBorder, navPane.Shape.ColorBorder)
	}
	sidebarHeading := secondSidebarTestNode(t, layout, w, "settings-sidebar-heading")
	if sidebarHeading.Shape.A11YRole != gui.AccessRoleHeading {
		t.Fatalf("Settings sidebar heading role = %v, want heading", sidebarHeading.Shape.A11YRole)
	}
	if !sidebarHeading.Shape.Color.Eq(torOSSidebar) {
		t.Fatalf("Settings sidebar heading strip fill = %+v, want %+v", sidebarHeading.Shape.Color, torOSSidebar)
	}
	if sidebarHeading.Shape.Padding.Top != secondSidebarPadding ||
		sidebarHeading.Shape.Padding.Right != secondSidebarPadding ||
		sidebarHeading.Shape.Padding.Bottom != 0 ||
		sidebarHeading.Shape.Padding.Left != secondSidebarPadding {
		t.Fatalf("Settings sidebar heading strip padding = %+v, want ticket-sidebar controls strip 8/8/0/8",
			sidebarHeading.Shape.Padding)
	}
	sidebarTitle := layoutByExactText(sidebarHeading, "Settings")
	if sidebarTitle == nil || sidebarTitle.Shape == nil || sidebarTitle.Shape.TC == nil || sidebarTitle.Shape.TC.TextStyle == nil {
		t.Fatal("Settings sidebar heading should show a visible Settings title")
	}
	titleStyle := sidebarTitle.Shape.TC.TextStyle
	if !titleStyle.Color.Eq(torOSSidebarInk) || titleStyle.Size != 12 ||
		titleStyle.Typeface != gui.CurrentTheme().TextStyleBodySmall.Bold().Typeface {
		t.Fatalf("Settings sidebar title style = %+v, want bold 12px sidebar ink %+v",
			titleStyle, torOSSidebarInk)
	}
	if len(w.ResolveID("settings-sidebar-title")) == 0 {
		t.Fatal("Settings sidebar title should carry the stable settings-sidebar-title ID")
	}
	modelsRow := secondSidebarTestNode(t, layout, w, "settings-nav-models")
	if modelsRow.Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Models settings row should be marked selected")
	}
	for _, leaf := range []string{"default-model", "proposal-model-setting"} {
		if len(w.ResolveID(leaf)) == 0 {
			t.Fatalf("Models settings missing %q: %v", leaf, w.EffectiveIDs())
		}
	}

	navigationTestClick(t, w, "settings-nav-ports")
	current = settingsTestWait(t, w, func(current *appState) bool {
		return current.currentSettingsSection() == settingsSectionPorts && !current.ports.busy
	}, "Settings Ports did not load")
	if !current.showSettings || current.currentDestination() != destinationSettings {
		t.Fatal("Settings Ports should stay inside Settings")
	}
	layout = w.TestRender(nil)
	heading = findChangeReviewTestLayout(layout, "page-heading")
	if heading == nil || !portsTestHasText(heading, "Settings") || !portsTestHasText(heading, "Ports") {
		t.Fatal("Settings / Ports heading missing")
	}
	if len(w.ResolveID("ports-toolbar")) == 0 {
		t.Fatal("Settings Ports did not render the Ports body")
	}
	portsRow := secondSidebarTestNode(t, layout, w, "settings-nav-ports")
	if portsRow.Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Ports settings row should be marked selected")
	}

	navigationTestClick(t, w, "settings-nav-repositories")
	current = settingsTestWait(t, w, func(current *appState) bool {
		return current.currentSettingsSection() == settingsSectionRepositories &&
			current.repositoryState.loaded && !current.repositoryState.loading
	}, "Settings Repositories did not load")
	if !current.showSettings || current.currentDestination() != destinationSettings {
		t.Fatal("Settings Repositories should stay inside Settings")
	}
	layout = w.TestRender(nil)
	heading = findChangeReviewTestLayout(layout, "page-heading")
	if heading == nil || !portsTestHasText(heading, "Settings") || !portsTestHasText(heading, "Repositories") {
		t.Fatal("Settings / Repositories heading missing")
	}
	if len(w.ResolveID("repository-toolbar")) == 0 {
		t.Fatal("Settings Repositories did not render the Repositories body")
	}

	navigationTestClick(t, w, "nav-ports")
	current = settingsTestWait(t, w, func(current *appState) bool {
		return current.currentSettingsSection() == settingsSectionPorts && !current.ports.busy
	}, "Ports rail shortcut did not load unified Settings Ports")
	if !current.showSettings || current.currentDestination() != destinationSettings {
		t.Fatalf("Ports rail shortcut left unified Settings state: show=%v section=%q destination=%q",
			current.showSettings, current.currentDestination(), current.currentSettingsSection())
	}
	layout = w.TestRender(nil)
	if len(w.ResolveID("settings-sidebar")) == 0 {
		t.Fatal("Ports rail shortcut should render the unified Settings sidebar")
	}
	heading = findChangeReviewTestLayout(layout, "page-heading")
	if heading == nil || !portsTestHasText(heading, "Settings") || !portsTestHasText(heading, "Ports") {
		t.Fatal("Ports rail shortcut should show the Settings / Ports heading")
	}
	portsRow = secondSidebarTestNode(t, layout, w, "settings-nav-ports")
	if portsRow.Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Ports settings row should be selected from the rail shortcut")
	}
	if len(w.ResolveID("ports-toolbar")) == 0 {
		t.Fatal("Ports rail shortcut did not render the Ports body")
	}

	navigationTestClick(t, w, "nav-repositories")
	current = settingsTestWait(t, w, func(current *appState) bool {
		return current.currentSettingsSection() == settingsSectionRepositories &&
			current.repositoryState.loaded && !current.repositoryState.loading
	}, "Repositories rail shortcut did not load unified Settings Repositories")
	if !current.showSettings || current.currentDestination() != destinationSettings {
		t.Fatalf("Repositories rail shortcut left unified Settings state: show=%v section=%q destination=%q",
			current.showSettings, current.currentSettingsSection(), current.currentDestination())
	}
	layout = w.TestRender(nil)
	if len(w.ResolveID("settings-sidebar")) == 0 {
		t.Fatal("Repositories rail shortcut should render the unified Settings sidebar")
	}
	heading = findChangeReviewTestLayout(layout, "page-heading")
	if heading == nil || !portsTestHasText(heading, "Settings") || !portsTestHasText(heading, "Repositories") {
		t.Fatal("Repositories rail shortcut should show the Settings / Repositories heading")
	}
	repositoriesRow := secondSidebarTestNode(t, layout, w, "settings-nav-repositories")
	if repositoriesRow.Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Repositories settings row should be selected from the rail shortcut")
	}
	if len(w.ResolveID("repository-toolbar")) == 0 {
		t.Fatal("Repositories rail shortcut did not render the Repositories body")
	}

	navigationTestOpenSettingsModels(t, w)
	navigationTestClick(t, w, "nav-workspaces")
	current = gui.State[appState](w)
	if current.showSettings || current.settingsSection != "" {
		t.Fatalf("leaving Settings did not reset state: show=%v section=%q",
			current.showSettings, current.settingsSection)
	}
}

func TestSidebarDestinationsUseWorkspacesPortsRepositoriesSettingsOrder(t *testing.T) {
	originalList := listPortListenersForRefresh
	originalLoad := loadSavedPortSelectionForOpen
	listPortListenersForRefresh = func() ([]portops.PortListener, error) { return nil, nil }
	loadSavedPortSelectionForOpen = func(string) (string, error) { return defaultPortsSelection, nil }
	t.Cleanup(func() {
		listPortListenersForRefresh = originalList
		loadSavedPortSelectionForOpen = originalLoad
	})

	state := navigationTestState(t)
	state.model = modelState{
		loaded: true, current: "openai/gpt-6-luna",
		proposalCurrent: "opencode/deepseek-v4.1-flash-free",
		catalog:         settingsTestCatalog(),
	}
	state.repositoryState.loaded = true
	w := navigationTestWindow(t, state)
	layout := w.TestRender(nil)
	for _, removed := range []string{"navigation-group-settings", "nav-pullRequests", "app-navigation-rail", "navigation-toggle"} {
		if ids := w.ResolveID(removed); len(ids) != 0 {
			t.Fatalf("removed navigation control %q still rendered: %v", removed, ids)
		}
	}
	workspaces := secondSidebarTestNode(t, layout, w, "nav-workspaces")
	ports := secondSidebarTestNode(t, layout, w, "nav-ports")
	repositories := secondSidebarTestNode(t, layout, w, "nav-repositories")
	settings := secondSidebarTestNode(t, layout, w, "nav-settings")
	if !(workspaces.Shape.Y < ports.Shape.Y && ports.Shape.Y == repositories.Shape.Y &&
		repositories.Shape.Y == settings.Shape.Y && ports.Shape.X < repositories.Shape.X &&
		repositories.Shape.X < settings.Shape.X) {
		t.Fatalf("sidebar destination layout should place Workspaces above a compact Ports, Repositories, Settings row: workspaces=(%.1f,%.1f) ports=(%.1f,%.1f) repositories=(%.1f,%.1f) settings=(%.1f,%.1f)",
			workspaces.Shape.X, workspaces.Shape.Y, ports.Shape.X, ports.Shape.Y,
			repositories.Shape.X, repositories.Shape.Y, settings.Shape.X, settings.Shape.Y)
	}
	if settings.Shape.A11YRole != gui.AccessRoleButton {
		t.Fatalf("Settings gear role = %v, want button", settings.Shape.A11YRole)
	}
	if layoutByExactText(settings, "Settings") != nil {
		t.Fatal("Settings bottom destination should show only the gear icon with no visible text")
	}
	if !layoutHasResourceContaining(settings, appIconPaths["settings"]) {
		t.Fatal("Settings bottom destination should keep the gear glyph")
	}
	if dest, ok := findNavigationDestination(destinationSettings); !ok || dest.Label != "Settings" || dest.CompactLabel != "" {
		t.Fatalf("Settings destination metadata = %+v (found=%v), want label Settings with no compact text label",
			dest, ok)
	}

	navigationTestOpenSettingsModels(t, w)
	if current := gui.State[appState](w); !current.showSettings ||
		current.currentSettingsSection() != settingsSectionModels {
		t.Fatalf("gear did not open Settings Models: show=%v section=%q",
			current.showSettings, current.currentSettingsSection())
	}
	navigationTestClick(t, w, "nav-ports")
	current := settingsTestWait(t, w, func(current *appState) bool {
		return current.currentSettingsSection() == settingsSectionPorts && !current.ports.busy
	}, "Ports shortcut did not open Settings Ports")
	if current.showSettings == false || current.currentNavigationDestination() != destinationPorts {
		t.Fatalf("Ports shortcut should select the Ports destination: show=%v nav=%q",
			current.showSettings, current.currentNavigationDestination())
	}
	layout = w.TestRender(nil)
	gear := secondSidebarTestNode(t, layout, w, "nav-settings")
	if gear.Shape.A11YState&gui.AccessStateSelected != 0 {
		t.Fatal("Settings gear should not stay selected when the Ports shortcut is active")
	}
	ports = secondSidebarTestNode(t, layout, w, "nav-ports")
	if ports.Shape.A11YState&gui.AccessStateSelected == 0 {
		t.Fatal("Ports sidebar shortcut should be selected when Settings Ports is active")
	}
}

func TestSettingsModelsShowsErrorDetailAndKeepsPriorContent(t *testing.T) {
	state := navigationTestState(t)
	state.model = modelState{
		loaded: true, err: errors.New("catalog unavailable"),
		current: "openai/gpt-6-luna", proposalCurrent: "opencode/deepseek-v4.1-flash-free",
		catalog: settingsTestCatalog(),
	}
	w := navigationTestWindow(t, state)
	navigationTestOpenSettingsModels(t, w)
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, "Models unavailable: catalog unavailable") {
		t.Fatal("Models settings should render the underlying error detail")
	}
	if len(w.ResolveID("models-error")) == 0 || len(w.ResolveID("retry-models")) == 0 {
		t.Fatalf("Models error recovery controls missing: %v", w.EffectiveIDs())
	}
	if !portsTestHasText(layout, "Default model") || !portsTestHasText(layout, "Proposal model") {
		t.Fatal("Models refresh failure should preserve prior model controls")
	}
	if len(w.ResolveID("default-model")) == 0 || len(w.ResolveID("proposal-model-setting")) == 0 {
		t.Fatalf("Models selectors missing after refresh failure: %v", w.EffectiveIDs())
	}
}

func TestSettingsModelsInitialCatalogFailureHidesControls(t *testing.T) {
	originalClient := newOpenCodeClient
	newOpenCodeClient = func() (*opencode.OpenCodeClient, error) {
		return nil, errors.New("catalog unavailable")
	}
	t.Cleanup(func() { newOpenCodeClient = originalClient })

	state := navigationTestState(t)
	state.dataPath = featureDB(t)
	w := navigationTestWindow(t, state)
	navigationTestOpenSettingsModels(t, w)
	settingsTestWait(t, w, func(current *appState) bool {
		return current.model.loaded && !current.model.loading
	}, "models did not fail")
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, "Models unavailable: catalog unavailable") {
		t.Fatal("initial catalog failure should render the error detail")
	}
	if len(w.ResolveID("retry-models")) == 0 {
		t.Fatal("initial catalog failure should offer Retry")
	}
	if len(w.ResolveID("default-model")) != 0 || len(w.ResolveID("proposal-model-setting")) != 0 {
		t.Fatalf("initial catalog failure should not render model selectors: %v", w.EffectiveIDs())
	}
	if portsTestHasText(layout, "is unavailable in the enabled catalog") {
		t.Fatal("initial catalog failure must not claim configured models are unavailable")
	}
}

func TestSettingsModelsInvalidConfiguredValueAllowsRecovery(t *testing.T) {
	dbPath := featureDB(t)
	if err := managementdb.WriteSetting(dbPath, "default_model", "invalid"); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(map[string]any{"data": settingsTestCatalog()})
	if err != nil {
		t.Fatal(err)
	}
	client, closeServer := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/model": featureJSONResponse(string(encoded)),
	})
	defer closeServer()
	originalClient := newOpenCodeClient
	newOpenCodeClient = func() (*opencode.OpenCodeClient, error) { return client, nil }
	t.Cleanup(func() { newOpenCodeClient = originalClient })

	state := navigationTestState(t)
	state.dataPath = dbPath
	w := navigationTestWindow(t, state)
	navigationTestOpenSettingsModels(t, w)
	settingsTestWait(t, w, func(current *appState) bool {
		return current.model.loaded && !current.model.loading
	}, "models did not load with invalid configured value")
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, "Invalid configured OpenCode model `invalid`.") {
		t.Fatal("invalid configured model error detail missing")
	}
	if len(w.ResolveID("default-model")) == 0 || len(w.ResolveID("proposal-model-setting")) == 0 {
		t.Fatalf("invalid configured value should keep selectors for recovery: %v", w.EffectiveIDs())
	}
	navigationTestClick(t, w, "default-model")
	navigationTestClick(t, w, stableWidgetID("dropdown-option", "default-model\x00openai/gpt-5"))
	settingsTestWait(t, w, func(current *appState) bool {
		return current.model.current == "openai/gpt-5" && current.model.err == nil &&
			!current.model.saving &&
			featureQueryString(t, dbPath, `SELECT value FROM settings WHERE key = 'default_model'`) == "openai/gpt-5"
	}, "invalid default model was not recoverable")
}

func TestSettingsModelsSaveFailureRollsBackSelection(t *testing.T) {
	originalClient := newOpenCodeClient
	newOpenCodeClient = func() (*opencode.OpenCodeClient, error) {
		return nil, errors.New("opencode unavailable")
	}
	t.Cleanup(func() { newOpenCodeClient = originalClient })

	state := navigationTestState(t)
	state.dataPath = featureDB(t)
	state.model = modelState{
		loaded: true, current: "openai/gpt-6-luna",
		proposalCurrent: "opencode/deepseek-v4.1-flash-free",
		catalog:         settingsTestCatalog(),
	}
	w := navigationTestWindow(t, state)
	navigationTestOpenSettingsModels(t, w)
	navigationTestClick(t, w, "default-model")
	navigationTestClick(t, w, stableWidgetID("dropdown-option", "default-model\x00openai/gpt-5"))
	settingsTestWait(t, w, func(current *appState) bool {
		return current.model.current == "openai/gpt-6-luna" &&
			current.model.mutationError != nil && !current.model.saving
	}, "failed model save did not roll back")
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, "Could not save default model:") {
		t.Fatal("failed model save should render inline error")
	}
}

func TestSettingsModelsControlsRenderAndPersistBothModels(t *testing.T) {
	dbPath := featureDB(t)
	if err := managementdb.WriteSetting(dbPath, "default_model", "openai/gpt-6-luna"); err != nil {
		t.Fatal(err)
	}
	if err := managementdb.WriteSetting(dbPath, "proposal_model", "opencode/deepseek-v4.1-flash-free"); err != nil {
		t.Fatal(err)
	}
	catalog := settingsTestCatalog()
	encoded, err := json.Marshal(map[string]any{"data": catalog})
	if err != nil {
		t.Fatal(err)
	}
	client, closeServer := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/model": featureJSONResponse(string(encoded)),
	})
	defer closeServer()
	originalClient := newOpenCodeClient
	newOpenCodeClient = func() (*opencode.OpenCodeClient, error) { return client, nil }
	t.Cleanup(func() { newOpenCodeClient = originalClient })

	state := navigationTestState(t)
	state.dataPath = dbPath
	state.model = modelState{
		loaded: true, current: "openai/gpt-6-luna",
		proposalCurrent: "opencode/deepseek-v4.1-flash-free",
		catalog:         catalog,
	}
	w := navigationTestWindow(t, state)
	navigationTestOpenSettingsModels(t, w)
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, "Default model") || !portsTestHasText(layout, "Proposal model") {
		t.Fatal("Models settings should label both selectors")
	}

	navigationTestClick(t, w, "default-model")
	navigationTestClick(t, w, stableWidgetID("dropdown-option", "default-model\x00openai/gpt-5"))
	settingsTestWait(t, w, func(current *appState) bool {
		return current.model.current == "openai/gpt-5" && !current.model.saving && !current.model.loading &&
			featureQueryString(t, dbPath, `SELECT value FROM settings WHERE key = 'default_model'`) == "openai/gpt-5"
	}, "default model did not persist")

	navigationTestClick(t, w, "proposal-model-setting")
	navigationTestClick(t, w, stableWidgetID("dropdown-option", "proposal-model-setting\x00opencode/qwen-free"))
	settingsTestWait(t, w, func(current *appState) bool {
		return current.model.proposalCurrent == "opencode/qwen-free" &&
			!current.model.proposalSaving && !current.model.loading &&
			featureQueryString(t, dbPath, `SELECT value FROM settings WHERE key = 'proposal_model'`) == "opencode/qwen-free"
	}, "proposal model did not persist")
	if got := featureQueryString(t, dbPath, `SELECT value FROM settings WHERE key = 'default_model'`); got != "openai/gpt-5" {
		t.Fatalf("saving proposal model changed default_model to %q", got)
	}
	if got := featureQueryString(t, dbPath, `SELECT value FROM settings WHERE key = 'proposal_model'`); got != "opencode/qwen-free" {
		t.Fatalf("proposal_model = %q", got)
	}
}

func TestSetProposalModelValidatesEnabledCatalog(t *testing.T) {
	dbPath := featureDB(t)
	catalog := settingsTestCatalog()
	encoded, err := json.Marshal(map[string]any{"data": catalog})
	if err != nil {
		t.Fatal(err)
	}
	client, closeServer := featurePendingInputsServer(t, map[string]func(http.ResponseWriter){
		"GET /api/model": featureJSONResponse(string(encoded)),
	})
	defer closeServer()
	err = setProposalModel(client, dbPath, "missing/model")
	if err == nil || !strings.Contains(err.Error(), "not available") {
		t.Fatalf("setProposalModel unavailable error = %v", err)
	}
	if _, found, readErr := managementdb.ReadSetting(dbPath, "proposal_model"); readErr != nil || found {
		t.Fatalf("unavailable proposal model should not persist: found=%v err=%v", found, readErr)
	}
	if err := setProposalModel(client, dbPath, "opencode/qwen-free"); err != nil {
		t.Fatalf("setProposalModel available model: %v", err)
	}
	value, found, err := managementdb.ReadSetting(dbPath, "proposal_model")
	if err != nil || !found || value != "opencode/qwen-free" {
		t.Fatalf("persisted proposal model = %q found=%v err=%v", value, found, err)
	}
}
