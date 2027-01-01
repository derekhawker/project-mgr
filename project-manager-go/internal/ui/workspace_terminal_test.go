package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

func writeTerminalTestScript(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fake-shell")
	featureWriteFile(t, path, body)
	if err := os.Chmod(path, 0755); err != nil {
		t.Fatal(err)
	}
	return path
}

func sleepingShellScript(logPath string) string {
	return "#!/bin/sh\n{ printf '%s\\n' \"$PWD\"; } > " + fmt.Sprintf("%q", logPath+".tmp") +
		"\nmv " + fmt.Sprintf("%q", logPath+".tmp") + " " + fmt.Sprintf("%q", logPath) +
		"\nexec /bin/sleep 30\n"
}

func workspaceTerminalCheckout(t *testing.T) string {
	t.Helper()
	checkout := t.TempDir()
	initFeatureGitRepo(t, checkout)
	return checkout
}

func workspaceTerminalTestState(t *testing.T, checkout string) *appState {
	t.Helper()
	state := navigationTestState(t)
	state.selectedWorkspace = "alpha-id"
	state.workspace = "Alpha"
	state.workspaceCheckout = checkout
	state.loading = false
	state.workspaceLoading = false
	state.err = nil
	return state
}

func waitTerminalTestUI(t *testing.T, w *gui.Window, done func() bool, message string) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatal(message)
		}
		time.Sleep(15 * time.Millisecond)
		w.PumpFrame()
		w.TestRender(nil)
	}
}

func openTerminalToolsMenu(t *testing.T, w *gui.Window) *gui.Layout {
	t.Helper()
	ids := w.ResolveID("repo-tools-menu-button")
	if len(ids) == 0 {
		t.Fatalf("Tools trigger missing: %v", w.EffectiveIDs())
	}
	if err := w.TestClick(ids[0]); err != nil {
		t.Fatal(err)
	}
	return w.TestRender(nil)
}

func TestWorkspaceToolsMenuOffersOpenInTerminalInBrowserAndWorkbench(t *testing.T) {
	checkout := t.TempDir()
	state := workspaceTerminalTestState(t, checkout)
	w := navigationTestWindow(t, state)

	layout := openTerminalToolsMenu(t, w)
	if !portsTestHasText(layout, "Open in terminal") {
		t.Fatalf("browser Tools menu missing Open in terminal: %+v", layout)
	}
	if portsTestHasText(layout, "Open terminal") {
		t.Fatal("browser Tools menu kept the old Open terminal label")
	}
	if len(w.ResolveID("tools-shell")) == 0 {
		t.Fatal("browser Tools menu missing tools-shell entry")
	}
	if state.repoToolsCache != nil || len(state.repoInstallStarted) != 0 {
		t.Fatalf("browser Tools menu ran repository command discovery: cache=%v install=%v",
			state.repoToolsCache, state.repoInstallStarted)
	}

	workState := workspaceTerminalTestState(t, checkout)
	workState.showWorkPage = true
	workState.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket",
		SessionID: "ses_alpha", Directory: checkout, ProjectDirectory: checkout,
		ActiveTab: "ticket", ActiveSessionID: "ses_alpha", generation: 1,
		OpenSessions: []workSessionTab{{SessionID: "ses_alpha", Directory: checkout, Label: "OpenCode"}},
	}
	workState.workTicket.loaded = true
	workState.repoToolsCache = map[string]repoDiscoveryEntry{
		"alpha-id\x00" + checkout: {
			loaded: true,
			group:  repoToolGroup{RepositoryID: "alpha-id", Name: "Alpha", Path: checkout},
		},
	}
	workWindow := navigationTestWindow(t, workState)
	workLayout := openTerminalToolsMenu(t, workWindow)
	if !portsTestHasText(workLayout, "Open in terminal") {
		t.Fatalf("workbench Tools menu missing Open in terminal: %+v", workLayout)
	}
	if portsTestHasText(workLayout, "Open terminal") {
		t.Fatal("workbench Tools menu kept the old Open terminal label")
	}
}

func TestWorkspaceOpenInTerminalOpensIndependentPageTabsAndPreservesWorkbench(t *testing.T) {
	checkout := workspaceTerminalCheckout(t)
	// A package.json proves the browser menu does not run command discovery or
	// auto-install while opening the in-app terminal.
	featureWriteFile(t, filepath.Join(checkout, "package.json"), `{"scripts":{"build":"echo build"}}`)
	scriptDir := t.TempDir()
	logPath := filepath.Join(scriptDir, "shell.log")
	shell := writeTerminalTestScript(t, sleepingShellScript(logPath))
	t.Setenv("SHELL", shell)

	state := workspaceTerminalTestState(t, checkout)
	workTool := &toolTerminal{
		ID: "tool-work", Spec: toolTermSpec{Label: "npm run build"}, Token: 7,
		TicketWorkspaceID: "alpha-id", TicketName: "ticket.md",
	}
	state.toolTerminals = []*toolTerminal{workTool}
	state.terminals = map[string]*opencodeTerminal{
		"ses_alpha": {SessionID: "ses_alpha", Directory: checkout},
	}
	openCode := state.terminals["ses_alpha"]
	state.showWorkPage = false
	state.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket",
		SessionID: "ses_alpha", Directory: checkout, ProjectDirectory: checkout,
		ActiveTab: "terminal", ActiveToolID: "tool-work",
		ActiveSessionID: "ses_alpha", generation: 4,
		OpenSessions: []workSessionTab{{SessionID: "ses_alpha", Directory: checkout, Label: "OpenCode"}},
	}
	state.repoToolsCache = map[string]repoDiscoveryEntry{
		"alpha-id\x00" + checkout: {
			loaded: true,
			group:  repoToolGroup{RepositoryID: "alpha-id", Name: "Alpha", Path: checkout},
		},
	}
	savedWork := state.work
	w := navigationTestWindow(t, state)
	t.Cleanup(func() {
		state.closeWorkToolTerminals()
		state.closeWorkspaceToolTerminals()
	})

	if state.workspaceTerminalShown() {
		t.Fatal("workspace terminal page should start hidden")
	}
	layout := openTerminalToolsMenu(t, w)
	shellIDs := w.ResolveID("tools-shell")
	if len(shellIDs) == 0 {
		t.Fatal("browser Tools menu missing tools-shell")
	}
	if err := w.TestClick(shellIDs[0]); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	waitTerminalTestUI(t, w, func() bool {
		_, err := os.Stat(logPath)
		return err == nil
	}, "workspace shell did not launch in the checkout")

	if !state.workspaceTerminal.Visible || state.workspaceTerminal.WorkspaceID != "alpha-id" ||
		state.workspaceTerminal.ActiveToolID == "" {
		t.Fatalf("workspace terminal state = %+v", state.workspaceTerminal)
	}
	tabs := state.workspaceToolTerminals("alpha-id")
	if len(tabs) != 1 || tabs[0].Spec.Directory != checkout || tabs[0].Spec.Label != "Terminal" || tabs[0].Term == nil {
		t.Fatalf("workspace terminal tabs = %+v", tabs)
	}
	if !tabs[0].Term.Alive() {
		t.Fatal("workspace terminal process is not alive")
	}
	canonicalCheckout, err := filepath.EvalSymlinks(checkout)
	if err != nil {
		canonicalCheckout = checkout
	}
	if got := strings.TrimSpace(featureReadFile(t, logPath)); got != canonicalCheckout {
		t.Fatalf("workspace shell PWD = %q, want %q", got, canonicalCheckout)
	}
	if state.showWorkPage {
		t.Fatal("opening the workspace terminal hijacked the work page")
	}
	if state.work.ActiveToolID != "tool-work" || state.work.SessionID != "ses_alpha" ||
		state.work.ActiveTab != "terminal" || state.work.generation != savedWork.generation ||
		len(state.work.OpenSessions) != 1 || state.work.OpenSessions[0] != savedWork.OpenSessions[0] {
		t.Fatalf("workspace terminal modified the ticket workbench: %+v", state.work)
	}
	if state.terminals["ses_alpha"] != openCode {
		t.Fatal("workspace terminal replaced the OpenCode terminal entry")
	}
	if len(state.toolTerminals) != 2 || state.toolTerminals[0] != workTool {
		t.Fatalf("workspace terminal disturbed workbench tool terminals: %+v", state.toolTerminals)
	}

	layout = w.TestRender(nil)
	if len(w.ResolveID("workspace-terminal-toolbar")) == 0 || len(w.ResolveID("workspace-terminal-tab-list")) == 0 {
		t.Fatal("workspace terminal page toolbar/tabs missing")
	}
	if len(w.ResolveID("ticket-sidebar")) == 0 {
		t.Fatalf("workspace terminal page should keep the full ticket sidebar: %v", w.EffectiveIDs())
	}
	if len(w.ResolveID("ticket-work-toolbar")) != 0 {
		t.Fatal("workspace terminal page rendered the ticket workbench")
	}
	if !portsTestHasText(layout, "Tickets") || !portsTestHasText(layout, "Terminal") {
		t.Fatalf("workspace terminal heading missing crumbs: %+v", layout)
	}
	for _, crumb := range []string{
		gui.ScopeID("page-heading", "crumb", "ancestor-0"),
		gui.ScopeID("page-heading", "crumb", "ancestor-1"),
		gui.ScopeID("page-heading", "crumb", "ancestor-2"),
	} {
		if len(w.ResolveID(crumb)) == 0 {
			t.Fatalf("workspace terminal heading missing crumb %s: %v", crumb, w.EffectiveIDs())
		}
	}

	// The page keeps Tools available and adds another disambiguated tab.
	layout = openTerminalToolsMenu(t, w)
	if !portsTestHasText(layout, "Open in terminal") {
		t.Fatal("workspace terminal page Tools menu missing Open in terminal")
	}
	shellIDs = w.ResolveID("tools-shell")
	if len(shellIDs) == 0 {
		t.Fatal("workspace terminal page Tools menu missing tools-shell")
	}
	if err := w.TestClick(shellIDs[0]); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	waitTerminalTestUI(t, w, func() bool {
		return len(state.workspaceToolTerminals("alpha-id")) == 2
	}, "second workspace terminal tab did not open")
	tabs = state.workspaceToolTerminals("alpha-id")
	secondID := tabs[1].ID
	if state.workspaceTerminal.ActiveToolID != secondID {
		t.Fatalf("new workspace tab not selected: active=%q second=%q", state.workspaceTerminal.ActiveToolID, secondID)
	}
	layout = w.TestRender(nil)
	if !portsTestHasText(layout, "Terminal") || !portsTestHasText(layout, "Terminal 2") {
		t.Fatalf("duplicate workspace tab labels were not disambiguated: %+v", layout)
	}

	// Opening the ticket workbench hides the workspace terminal page without
	// closing its shells or adding them to the workbench tabs.
	if !state.work.Active || state.work.WorkspaceID != "alpha-id" || state.work.TicketName != "ticket.md" {
		// Keep the same-ticket reuse path synchronous; the test state above is
		// already the matching active ticket.
		t.Fatalf("unexpected workbench setup: %+v", state.work)
	}
	state.startWork(w, state.workspaces[0], "ticket.md", workSessionOptions{})
	w.TestRender(nil)
	if state.workspaceTerminal.Visible {
		t.Fatal("opening the ticket workbench did not hide the workspace terminal page")
	}
	if len(state.workspaceToolTerminals("alpha-id")) != 2 {
		t.Fatal("opening the ticket workbench closed workspace terminals")
	}
	if len(w.ResolveID("workspace-terminal-toolbar")) != 0 {
		t.Fatal("workspace terminal page stayed rendered over the workbench")
	}
	if len(w.ResolveID(stableWidgetID("work-tab-tool", tabs[0].ID))) != 0 ||
		len(w.ResolveID(stableWidgetID("work-tab-tool", tabs[1].ID))) != 0 {
		t.Fatalf("workspace terminals leaked into the workbench tab strip: %v", w.EffectiveIDs())
	}
	if len(w.ResolveID(stableWidgetID("work-tab-tool", "tool-work"))) == 0 {
		t.Fatal("workbench tool tab missing after hiding workspace terminal page")
	}
	if !tabs[0].Term.Alive() || !tabs[1].Term.Alive() {
		t.Fatal("workspace terminals stopped when the workbench opened")
	}

	// The workbench Tickets crumb returns to the ticket browser, keeping the
	// hidden workspace terminal page hidden.
	navigationTestClick(t, w, gui.ScopeID("page-heading", "crumb", "ancestor-2"))
	w.TestRender(nil)
	if state.showWorkPage {
		t.Fatal("Tickets breadcrumb did not return to the ticket browser")
	}
	if len(w.ResolveID("workspace-terminal-toolbar")) != 0 {
		t.Fatal("hidden workspace terminal page reappeared over the ticket browser")
	}
	if len(w.ResolveID("workspace-ticket-controls")) == 0 {
		t.Fatal("ticket browser not rendered after leaving workbench")
	}
	if !tabs[0].Term.Alive() || !tabs[1].Term.Alive() {
		t.Fatal("workspace terminals stopped when returning to the browser")
	}
}

func TestWorkspaceOpenInTerminalValidatesCheckoutInline(t *testing.T) {
	state := workspaceTerminalTestState(t, filepath.Join(t.TempDir(), "missing-checkout"))
	w := navigationTestWindow(t, state)

	layout := openTerminalToolsMenu(t, w)
	shellIDs := w.ResolveID("tools-shell")
	if len(shellIDs) == 0 {
		t.Fatal("browser Tools menu missing tools-shell")
	}
	if err := w.TestClick(shellIDs[0]); err != nil {
		t.Fatal(err)
	}
	layout = w.TestRender(nil)
	if state.ticketActionError == nil || state.workspaceTerminal.Visible || len(state.toolTerminals) != 0 {
		t.Fatalf("invalid checkout did not fail closed: error=%v terminal=%+v tools=%d",
			state.ticketActionError, state.workspaceTerminal, len(state.toolTerminals))
	}
	if !portsTestHasText(layout, "Ticket action failed:") {
		t.Fatalf("browser did not surface the terminal launch error inline: %+v", layout)
	}
}

func TestWorkspaceTerminalTabsCloseExitAndReturnToBrowser(t *testing.T) {
	checkout := workspaceTerminalCheckout(t)
	scriptDir := t.TempDir()
	logPath := filepath.Join(scriptDir, "shell.log")
	shell := writeTerminalTestScript(t, sleepingShellScript(logPath))
	t.Setenv("SHELL", shell)

	state := workspaceTerminalTestState(t, checkout)
	w := navigationTestWindow(t, state)
	t.Cleanup(func() { state.closeWorkspaceToolTerminals() })

	// Launch two tabs directly; UI menu coverage is above.
	state.openWorkspaceTerminal(w)
	w.TestRender(nil)
	state.openWorkspaceTerminal(w)
	w.TestRender(nil)
	tabs := state.workspaceToolTerminals("alpha-id")
	if len(tabs) != 2 {
		t.Fatalf("workspace tabs = %d, want 2", len(tabs))
	}
	first, second := tabs[0], tabs[1]
	if state.workspaceTerminal.ActiveToolID != second.ID {
		t.Fatalf("active tab = %q, want second %q", state.workspaceTerminal.ActiveToolID, second.ID)
	}

	// Closing the active tab selects its neighbor instead of leaving a blank page.
	closeLeaf := stableWidgetID("close-tab", stableWidgetID("workspace-terminal-tab", second.ID))
	navigationTestClick(t, w, closeLeaf)
	if len(state.workspaceToolTerminals("alpha-id")) != 1 ||
		state.workspaceTerminal.ActiveToolID != first.ID || !state.workspaceTerminal.Visible {
		t.Fatalf("after closing active tab: state=%+v tabs=%v", state.workspaceTerminal, state.workspaceToolTerminals("alpha-id"))
	}
	waitTerminalTestUI(t, w, func() bool { return !second.Term.Alive() }, "closed workspace tab process kept running")
	if len(w.ResolveID("workspace-terminal-toolbar")) == 0 {
		t.Fatal("remaining workspace tab page disappeared after closing neighbor tab")
	}

	// Closing the last tab stops its process and returns to the ticket browser.
	closeLeaf = stableWidgetID("close-tab", stableWidgetID("workspace-terminal-tab", first.ID))
	navigationTestClick(t, w, closeLeaf)
	if len(state.toolTerminals) != 0 || state.workspaceTerminal.Visible || state.workspaceTerminal.WorkspaceID != "" {
		t.Fatalf("last tab close did not clear workspace terminal state: %+v tools=%d", state.workspaceTerminal, len(state.toolTerminals))
	}
	waitTerminalTestUI(t, w, func() bool { return !first.Term.Alive() }, "closed last workspace tab process kept running")
	layout := w.TestRender(nil)
	if len(w.ResolveID("workspace-terminal-toolbar")) != 0 || len(w.ResolveID("workspace-ticket-controls")) == 0 {
		t.Fatalf("closing last tab did not return to the ticket browser: %v", w.EffectiveIDs())
	}
	if portsTestHasText(layout, "Terminal exited.") || len(w.ResolveID("restart-tool-terminal")) != 0 {
		t.Fatalf("closed workspace terminal left exited/restart UI: %+v", layout)
	}

	// A shell that exits on its own auto-closes its tab while another workspace
	// tab remains, then the last exit returns to the browser with no Restart UI.
	state.openWorkspaceTerminal(w)
	w.TestRender(nil)
	remaining := state.workspaceToolTerminals("alpha-id")
	if len(remaining) != 1 {
		t.Fatalf("setup tab = %d, want 1", len(remaining))
	}
	keep := remaining[0]
	exitShell := writeTerminalTestScript(t, "#!/bin/sh\n/bin/sleep 0.4\nexit 0\n")
	t.Setenv("SHELL", exitShell)
	state.openWorkspaceTerminal(w)
	w.TestRender(nil)
	exiting := state.workspaceToolTerminals("alpha-id")
	if len(exiting) != 2 {
		t.Fatalf("setup tabs = %d, want 2", len(exiting))
	}
	waitTerminalTestUI(t, w, func() bool {
		return len(state.workspaceToolTerminals("alpha-id")) == 1
	}, "exited workspace tab was not auto-closed")
	if state.workspaceTerminal.ActiveToolID != keep.ID || !state.workspaceTerminal.Visible {
		t.Fatalf("exit did not select remaining workspace tab: state=%+v", state.workspaceTerminal)
	}
	w.TestRender(nil)
	if len(w.ResolveID("workspace-terminal-toolbar")) == 0 {
		t.Fatal("workspace terminal page disappeared while a tab still runs")
	}
	state.closeWorkspaceToolTerminals()
	waitTerminalTestUI(t, w, func() bool { return !keep.Term.Alive() }, "workspace terminal cleanup did not stop its shell")

	// Exit the last shell naturally: tab closes and browser returns.
	state.resetWorkspaceTerminalState()
	lastShell := writeTerminalTestScript(t, "#!/bin/sh\n/bin/sleep 0.4\nexit 0\n")
	t.Setenv("SHELL", lastShell)
	state.openWorkspaceTerminal(w)
	w.TestRender(nil)
	if len(state.workspaceToolTerminals("alpha-id")) != 1 {
		t.Fatalf("last exit setup tabs = %d, want 1", len(state.workspaceToolTerminals("alpha-id")))
	}
	waitTerminalTestUI(t, w, func() bool {
		return len(state.toolTerminals) == 0 && !state.workspaceTerminal.Visible && state.workspaceTerminal.WorkspaceID == ""
	}, "exited last workspace terminal did not return to browser")
	layout = w.TestRender(nil)
	if len(w.ResolveID("workspace-terminal-toolbar")) != 0 || len(w.ResolveID("workspace-ticket-controls")) == 0 {
		t.Fatalf("last tab exit did not return to ticket browser: %v", w.EffectiveIDs())
	}
	if len(w.ResolveID("restart-tool-terminal")) != 0 || portsTestHasText(layout, "Terminal exited.") {
		t.Fatalf("exited workspace terminal left Restart UI: %+v", layout)
	}
}

func TestWorkspaceTerminalCtrlDClosesLastTabAndReturnsToBrowser(t *testing.T) {
	checkout := workspaceTerminalCheckout(t)
	scriptDir := t.TempDir()
	logPath := filepath.Join(scriptDir, "shell-input.log")
	shell := writeTerminalTestScript(t, "#!/bin/sh\n/bin/cat >/dev/null\nprintf 'eof\\n' > "+fmt.Sprintf("%q", logPath)+"\nexit 0\n")
	t.Setenv("SHELL", shell)
	state := workspaceTerminalTestState(t, checkout)
	w := navigationTestWindow(t, state)
	t.Cleanup(func() { state.closeWorkspaceToolTerminals() })

	layout := openTerminalToolsMenu(t, w)
	if !portsTestHasText(layout, "Open in terminal") {
		t.Fatalf("browser Tools menu missing Open in terminal: %+v", layout)
	}
	shellIDs := w.ResolveID("tools-shell")
	if len(shellIDs) == 0 {
		t.Fatalf("browser Tools menu missing tools-shell: %v", w.EffectiveIDs())
	}
	if err := w.TestClick(shellIDs[0]); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	waitTerminalTestUI(t, w, func() bool {
		return len(state.workspaceToolTerminals("alpha-id")) == 1
	}, "workspace Open in terminal did not create a tab")
	tool := state.workspaceToolTerminals("alpha-id")[0]
	w.TestRender(nil)
	if w.FocusID() != tool.Term.FocusID() {
		t.Fatalf("workspace terminal lost focus to %q, want %q", w.FocusID(), tool.Term.FocusID())
	}
	if err := w.TestKey(w.FocusID(), gui.KeyD, gui.ModCtrl); err != nil {
		t.Fatal(err)
	}
	waitTerminalTestUI(t, w, func() bool {
		_, err := os.Stat(logPath)
		return err == nil && len(state.toolTerminals) == 0
	}, "Ctrl+D in workspace terminal did not close the tab")
	if state.workspaceTerminal.Visible || state.workspaceTerminal.WorkspaceID != "" {
		t.Fatalf("workspace terminal state remained after Ctrl+D: %+v", state.workspaceTerminal)
	}
	layout = w.TestRender(nil)
	if len(w.ResolveID("workspace-terminal-toolbar")) != 0 || len(w.ResolveID("workspace-ticket-controls")) == 0 {
		t.Fatal("Ctrl+D in last workspace tab did not return to the ticket browser")
	}
	if len(w.ResolveID("restart-tool-terminal")) != 0 || len(w.ResolveID("restart-work-terminal")) != 0 ||
		portsTestHasText(layout, "Terminal exited.") {
		t.Fatal("workspace terminal exit rendered exited/Restart UI")
	}
}

func TestWorkspaceOpenInTerminalPreservesPageAcrossRailAndReopensHidden(t *testing.T) {
	checkout := workspaceTerminalCheckout(t)
	scriptDir := t.TempDir()
	logPath := filepath.Join(scriptDir, "shell.log")
	shell := writeTerminalTestScript(t, sleepingShellScript(logPath))
	t.Setenv("SHELL", shell)
	state := workspaceTerminalTestState(t, checkout)
	w := navigationTestWindow(t, state)
	t.Cleanup(func() { state.closeWorkspaceToolTerminals() })

	state.openWorkspaceTerminal(w)
	w.TestRender(nil)
	if len(state.workspaceToolTerminals("alpha-id")) != 1 {
		t.Fatal("first workspace terminal missing")
	}
	// Sidebar navigation hides the page but preserves its running shells.
	navigationTestClick(t, w, "nav-workspaces")
	layout := w.TestRender(nil)
	if len(w.ResolveID("workspace-terminal-toolbar")) != 0 || !portsTestHasText(layout, "Workspaces") {
		t.Fatal("Workspaces destination did not render while workspace shell was preserved")
	}
	if !state.workspaceTerminal.Visible || len(state.workspaceToolTerminals("alpha-id")) != 1 {
		t.Fatalf("sidebar navigation cleared workspace terminal state: %+v", state.workspaceTerminal)
	}
	state.selectDestination(destinationTickets, w)
	layout = w.TestRender(nil)
	if len(w.ResolveID("recent-tickets-page")) == 0 || state.workspaceTerminalShown() {
		t.Fatalf("Tickets destination did not show Recent Tickets while keeping the workspace shell: %v", w.EffectiveIDs())
	}
	if !state.workspaceTerminal.Visible || len(state.workspaceToolTerminals("alpha-id")) != 1 {
		t.Fatalf("Tickets destination cleared workspace terminal state: %+v", state.workspaceTerminal)
	}
	if state.workspaceToolTerminals("alpha-id")[0].Term == nil || !state.workspaceToolTerminals("alpha-id")[0].Term.Alive() {
		t.Fatal("sidebar navigation stopped the workspace shell")
	}
	if len(w.ResolveID("workspace-ticket-controls")) != 0 {
		t.Fatal("workspace terminal page should replace the ticket browser, not render both")
	}

	// Selecting the Workspace returns to its ticket browser; Tools reopens the
	// hidden terminal page and adds a tab without stopping the first shell.
	state.loadWorkspace(w, state.workspaces[0])
	waitTerminalTestUI(t, w, func() bool {
		return !state.loading && !state.workspaceLoading
	}, "selecting Workspace after rail navigation did not finish")
	// The fixture has no SQLite repository binding; restore the checkout that
	// the real load resolves before rendering the browser Tools menu.
	state.workspaceCheckout = checkout
	if state.workspaceTerminal.Visible || len(state.workspaceToolTerminals("alpha-id")) != 1 {
		t.Fatalf("selecting Workspace should hide without stopping: %+v", state.workspaceTerminal)
	}
	if state.workspaceToolTerminals("alpha-id")[0].Term == nil || !state.workspaceToolTerminals("alpha-id")[0].Term.Alive() {
		t.Fatal("selecting Workspace stopped the workspace shell")
	}
	layout = w.TestRender(nil)
	if len(w.ResolveID("workspace-terminal-toolbar")) != 0 || len(w.ResolveID("workspace-ticket-controls")) == 0 {
		t.Fatal("selecting Workspace did not return to the ticket browser")
	}
	layout = openTerminalToolsMenu(t, w)
	shellIDs := w.ResolveID("tools-shell")
	if len(shellIDs) == 0 {
		t.Fatal("tools-shell missing after returning to browser")
	}
	if err := w.TestClick(shellIDs[0]); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	waitTerminalTestUI(t, w, func() bool { return len(state.workspaceToolTerminals("alpha-id")) == 2 }, "reopened workspace terminal did not add a tab")
	if !state.workspaceTerminal.Visible || len(w.ResolveID("workspace-terminal-toolbar")) == 0 {
		t.Fatal("Tools → Open in terminal did not reopen the workspace terminal page")
	}
	_ = layout

	// Tickets crumb hides the page without stopping shells; Tools reopens it
	// and adds a tab.
	navigationTestClick(t, w, gui.ScopeID("page-heading", "crumb", "ancestor-2"))
	if state.workspaceTerminal.Visible || len(state.workspaceToolTerminals("alpha-id")) != 2 {
		t.Fatalf("Tickets crumb should hide without stopping: %+v", state.workspaceTerminal)
	}
	if state.workspaceToolTerminals("alpha-id")[0].Term == nil || !state.workspaceToolTerminals("alpha-id")[0].Term.Alive() {
		t.Fatal("Tickets crumb stopped the workspace shell")
	}
	layout = w.TestRender(nil)
	if len(w.ResolveID("workspace-terminal-toolbar")) != 0 || len(w.ResolveID("workspace-ticket-controls")) == 0 {
		t.Fatal("Tickets crumb did not return to the ticket browser")
	}
	layout = openTerminalToolsMenu(t, w)
	shellIDs = w.ResolveID("tools-shell")
	if len(shellIDs) == 0 {
		t.Fatal("tools-shell missing after returning to browser via crumb")
	}
	if err := w.TestClick(shellIDs[0]); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	waitTerminalTestUI(t, w, func() bool { return len(state.workspaceToolTerminals("alpha-id")) == 3 }, "reopened workspace terminal after crumb did not add a tab")
	if !state.workspaceTerminal.Visible || len(w.ResolveID("workspace-terminal-toolbar")) == 0 {
		t.Fatal("Tools → Open in terminal did not reopen the workspace terminal page after crumb")
	}
}

func TestWorkspaceSwitchAndDeleteCloseWorkspaceTerminals(t *testing.T) {
	checkout := workspaceTerminalCheckout(t)
	scriptDir := t.TempDir()
	logPath := filepath.Join(scriptDir, "shell.log")
	shell := writeTerminalTestScript(t, sleepingShellScript(logPath))
	t.Setenv("SHELL", shell)
	state := workspaceTerminalTestState(t, checkout)
	w := navigationTestWindow(t, state)
	t.Cleanup(func() { state.closeWorkspaceToolTerminals(); state.closeWorkToolTerminals() })

	state.openWorkspaceTerminal(w)
	w.TestRender(nil)
	tabs := state.workspaceToolTerminals("alpha-id")
	if len(tabs) != 1 {
		t.Fatal("workspace terminal tab missing")
	}
	term := tabs[0].Term
	// Select another Workspace through the load path.
	state.loadWorkspace(w, state.workspaces[1])
	waitTerminalTestUI(t, w, func() bool { return !state.loading }, "workspace switch did not finish")
	if len(state.toolTerminals) != 0 || state.workspaceTerminal.WorkspaceID != "" || state.workspaceTerminal.Visible {
		t.Fatalf("switching Workspace leaked workspace terminals: %+v tools=%d", state.workspaceTerminal, len(state.toolTerminals))
	}
	waitTerminalTestUI(t, w, func() bool { return !term.Alive() }, "workspace switch kept old shell running")

	// Deleting the selected Workspace also closes its workspace terminals.
	deleteState := workspaceTerminalTestState(t, checkout)
	dbPath := featureDB(t)
	featureExec(t, dbPath, `INSERT INTO workspaces(id, name, slug, home_path, kind, status, created_at)
		VALUES ('alpha-id', 'Alpha', 'alpha', ?, 'regular', 'active', 1)`, t.TempDir())
	deleteState.dataPath = dbPath
	deleteWindow := navigationTestWindow(t, deleteState)
	t.Cleanup(func() { deleteState.closeWorkspaceToolTerminals() })
	deleteState.openWorkspaceTerminal(deleteWindow)
	deleteWindow.TestRender(nil)
	deleteTabs := deleteState.workspaceToolTerminals("alpha-id")
	if len(deleteTabs) != 1 {
		t.Fatalf("delete setup workspace tabs = %d, want 1", len(deleteTabs))
	}
	deleteTerm := deleteTabs[0].Term
	deleteState.workspaceDelete = workspaceDeleteState{
		open: true, step: 2, workspace: deleteState.workspaces[0],
	}
	deleteState.confirmWorkspaceDeletion(deleteWindow)
	waitTerminalTestUI(t, deleteWindow, func() bool {
		return len(deleteState.toolTerminals) == 0 && !deleteState.workspaceTerminal.Visible &&
			deleteState.workspaceTerminal.WorkspaceID == "" && deleteState.selectedWorkspace == ""
	}, "deleting Workspace did not close its workspace terminals")
	waitTerminalTestUI(t, deleteWindow, func() bool { return !deleteTerm.Alive() }, "workspace delete kept old shell running")
}

func TestWorkspaceTerminalErrorDoesNotLeakIntoBrowser(t *testing.T) {
	checkout := workspaceTerminalCheckout(t)
	scriptDir := t.TempDir()
	logPath := filepath.Join(scriptDir, "shell.log")
	shell := writeTerminalTestScript(t, sleepingShellScript(logPath))
	t.Setenv("SHELL", shell)
	state := workspaceTerminalTestState(t, checkout)
	w := navigationTestWindow(t, state)
	t.Cleanup(func() { state.closeWorkspaceToolTerminals() })

	state.openWorkspaceTerminal(w)
	w.TestRender(nil)
	state.setWorkspaceTerminalError(fmt.Errorf("Could not start Terminal: boom"))
	if state.workspaceTerminal.Error == nil || state.ticketActionError != nil {
		t.Fatalf("page error leaked into browser state: page=%v browser=%v",
			state.workspaceTerminal.Error, state.ticketActionError)
	}
	layout := w.TestRender(nil)
	if len(w.ResolveID("workspace-terminal-error-text")) == 0 || !portsTestHasText(layout, "Could not start Terminal: boom") {
		t.Fatalf("workspace terminal page did not show its inline error: %v", w.EffectiveIDs())
	}

	navigationTestClick(t, w, gui.ScopeID("page-heading", "crumb", "ancestor-2"))
	w.TestRender(nil)
	if state.workspaceTerminal.Error != nil || state.ticketActionError != nil || state.workspaceTerminal.Visible {
		t.Fatalf("leaving terminal page kept stale errors: page=%v browser=%v visible=%v",
			state.workspaceTerminal.Error, state.ticketActionError, state.workspaceTerminal.Visible)
	}
	layout = w.TestRender(nil)
	if portsTestHasText(layout, "Ticket action failed: Could not start Terminal: boom") {
		t.Fatal("browser showed the stale workspace terminal error after leaving its page")
	}
}

func TestWorkspaceBackgroundTerminalExitDoesNotStealFocus(t *testing.T) {
	checkout := workspaceTerminalCheckout(t)
	scriptDir := t.TempDir()
	logPath := filepath.Join(scriptDir, "shell.log")
	sleepShell := writeTerminalTestScript(t, sleepingShellScript(logPath))
	t.Setenv("SHELL", sleepShell)
	state := workspaceTerminalTestState(t, checkout)
	w := navigationTestWindow(t, state)
	t.Cleanup(func() { state.closeWorkspaceToolTerminals() })

	state.openWorkspaceTerminal(w)
	w.TestRender(nil)
	first := state.workspaceToolTerminals("alpha-id")[0]
	// Start a second shell in the background; it exits while the first tab is
	// active and a tab control owns keyboard focus.
	exitShell := writeTerminalTestScript(t, "#!/bin/sh\n/bin/sleep 0.4\nexit 0\n")
	t.Setenv("SHELL", exitShell)
	state.openWorkspaceTerminal(w)
	w.TestRender(nil)
	state.workspaceTerminal.ActiveToolID = first.ID
	firstTabID := stableWidgetID("workspace-terminal-tab", first.ID)
	firstTabIDs := w.ResolveID(firstTabID)
	if len(firstTabIDs) == 0 {
		t.Fatalf("first tab control %q missing", firstTabID)
	}
	w.SetFocus(firstTabIDs[0])
	if w.FocusID() != firstTabIDs[0] {
		t.Fatalf("setup focus = %q, want %q", w.FocusID(), firstTabIDs[0])
	}
	waitTerminalTestUI(t, w, func() bool {
		return len(state.workspaceToolTerminals("alpha-id")) == 1
	}, "background workspace terminal did not auto-close")
	if w.FocusID() != firstTabIDs[0] {
		t.Fatalf("background exit moved focus to %q, want tab control %q", w.FocusID(), firstTabIDs[0])
	}
}

func TestToolTerminalExitAutoClosesTabWithoutRestart(t *testing.T) {
	scriptDir := t.TempDir()
	logPath := filepath.Join(scriptDir, "tool.log")
	script := writeTerminalTestScript(t, "#!/bin/sh\nprintf 'ran\\n' > "+fmt.Sprintf("%q", logPath)+"\n/bin/sleep 0.4\nexit 0\n")
	state := navigationTestState(t)
	state.selectedWorkspace = "alpha-id"
	state.workspace = "Alpha"
	state.showWorkPage = true
	state.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket",
		ActiveTab: "terminal", generation: 1,
	}
	w := navigationTestWindow(t, state)
	t.Cleanup(func() { state.closeWorkToolTerminals() })

	state.startTool(w, toolTermSpec{
		Label: "npm run test", Executable: script, Args: nil, Directory: t.TempDir(),
	})
	if len(state.toolTerminals) != 1 || state.work.ActiveToolID == "" {
		t.Fatalf("workbench tool terminal did not start: tools=%d active=%q", len(state.toolTerminals), state.work.ActiveToolID)
	}
	entry := state.toolTerminals[0]
	entry.InstallKey = "install-key"
	if state.repoInstallStarted == nil {
		state.repoInstallStarted = map[string]bool{}
	}
	state.repoInstallStarted["install-key"] = true
	toolID := entry.ID
	w.TestRender(nil)
	if len(w.ResolveID(stableWidgetID("work-tab-tool", toolID))) == 0 {
		t.Fatal("workbench tool tab missing before exit")
	}
	if len(w.ResolveID("restart-tool-terminal")) != 0 {
		t.Fatal("workbench tool tab rendered Restart UI")
	}

	waitTerminalTestUI(t, w, func() bool {
		_, err := os.Stat(logPath)
		return err == nil && len(state.toolTerminals) == 0
	}, "exited workbench tool terminal did not auto-close")
	if state.work.ActiveToolID != "" || state.work.ToolError != nil {
		t.Fatalf("exited tool left workbench state: active=%q err=%v", state.work.ActiveToolID, state.work.ToolError)
	}
	if state.repoInstallStarted["install-key"] {
		t.Fatal("exited tool did not clean up its install key")
	}
	layout := w.TestRender(nil)
	if len(w.ResolveID(stableWidgetID("work-tab-tool", toolID))) != 0 {
		t.Fatal("exited workbench tool tab remained in the tab strip")
	}
	if len(w.ResolveID("restart-tool-terminal")) != 0 || portsTestHasText(layout, "Terminal exited.") {
		t.Fatalf("exited workbench tool left Restart UI: %+v", layout)
	}
}

func TestWorkbenchToolTerminalCtrlDClosesTabWithoutOpenCodeRestart(t *testing.T) {
	checkout := workspaceTerminalCheckout(t)
	scriptDir := t.TempDir()
	logPath := filepath.Join(scriptDir, "shell-input.log")
	shell := writeTerminalTestScript(t, "#!/bin/sh\n/bin/cat >/dev/null\nprintf 'eof\\n' > "+fmt.Sprintf("%q", logPath)+"\nexit 0\n")
	t.Setenv("SHELL", shell)

	state := navigationTestState(t)
	state.selectedWorkspace = "alpha-id"
	state.workspace = "Alpha"
	state.showWorkPage = true
	state.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket",
		Directory: checkout, ProjectDirectory: checkout,
		ActiveTab: "ticket", generation: 1,
	}
	state.repoToolsCache = map[string]repoDiscoveryEntry{
		"alpha-id\x00" + checkout: {
			loaded: true,
			group:  repoToolGroup{RepositoryID: "alpha-id", Name: "Alpha", Path: checkout},
		},
	}
	w := navigationTestWindow(t, state)
	t.Cleanup(func() { state.closeWorkToolTerminals() })

	layout := openTerminalToolsMenu(t, w)
	if !portsTestHasText(layout, "Open in terminal") {
		t.Fatalf("workbench Tools menu missing Open in terminal: %+v", layout)
	}
	shellIDs := w.ResolveID("tools-shell")
	if len(shellIDs) == 0 {
		t.Fatalf("workbench Tools menu missing tools-shell: %v", w.EffectiveIDs())
	}
	if err := w.TestClick(shellIDs[0]); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	waitTerminalTestUI(t, w, func() bool {
		return len(state.toolTerminals) == 1 && state.work.ActiveToolID != ""
	}, "workbench Open in terminal did not create a tool tab")
	tool := state.toolTerminals[0]
	if state.work.ActiveTab != "terminal" || state.work.ActiveToolID != tool.ID {
		t.Fatalf("workbench did not select the new tool terminal: activeTab=%q activeTool=%q tool=%q",
			state.work.ActiveTab, state.work.ActiveToolID, tool.ID)
	}
	w.TestRender(nil)
	if w.FocusID() != tool.Term.FocusID() {
		t.Fatalf("new workbench tool terminal lost focus to %q, want %q", w.FocusID(), tool.Term.FocusID())
	}
	if err := w.TestKey(w.FocusID(), gui.KeyD, gui.ModCtrl); err != nil {
		t.Fatal(err)
	}
	waitTerminalTestUI(t, w, func() bool {
		_, err := os.Stat(logPath)
		return err == nil && len(state.toolTerminals) == 0
	}, "Ctrl+D in ticket tool terminal did not exit and close the tab")
	if state.work.ActiveToolID != "" {
		t.Fatalf("closed tool tab left workbench active tool %q", state.work.ActiveToolID)
	}
	w.TestRender(nil)
	if len(w.ResolveID(stableWidgetID("work-tab-tool", tool.ID))) != 0 {
		t.Fatal("exited tool terminal tab remained in the workbench tab strip")
	}
	if len(w.ResolveID("restart-tool-terminal")) != 0 || len(w.ResolveID("restart-work-terminal")) != 0 ||
		portsTestHasText(w.TestRender(nil), "Terminal exited.") {
		t.Fatal("exited ticket tool terminal rendered exited/Restart UI")
	}
}

func TestPullRequestTemporaryTerminalExitClosesToReview(t *testing.T) {
	f := setupPullRequestToolsFixture(t)
	state := pullRequestToolsReviewState(f.dbPath, f.head)

	bin := t.TempDir()
	logPath := filepath.Join(bin, "npm-ran.log")
	npmPath := filepath.Join(bin, "npm")
	featureWriteFile(t, npmPath, "#!/bin/sh\nprintf 'ran\\n' > "+fmt.Sprintf("%q", logPath)+"\nexit 0\n")
	if err := os.Chmod(npmPath, 0755); err != nil {
		t.Fatal(err)
	}
	shellPath := filepath.Join(bin, "fake-shell")
	featureWriteFile(t, shellPath, "#!/bin/sh\nexit 0\n")
	if err := os.Chmod(shellPath, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SHELL", shellPath)

	w := pullRequestReviewTestWindow(t, state)
	t.Cleanup(func() {
		state.closePullRequestToolTerminal()
		state.closeWorkToolTerminals()
	})
	w.TestRender(nil)
	trigger := w.ResolveID(pullRequestToolsMenuButtonID)
	if len(trigger) == 0 {
		t.Fatal("pull request tools menu trigger missing")
	}
	if err := w.TestClick(trigger[0]); err != nil {
		t.Fatal(err)
	}
	waitPullRequestToolsUI(t, w, func() bool {
		_, entry, known := state.reviewToolsCacheEntry()
		return known && entry.loaded && !entry.loading
	}, "pull request tool discovery did not finish")
	buildID := stableWidgetID("pr-tools-npm", "\x00build")
	buildIDs := w.ResolveID(buildID)
	if len(buildIDs) == 0 {
		t.Fatalf("build menu item %q missing", buildID)
	}
	if err := w.TestClick(buildIDs[0]); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(15 * time.Second)
	for {
		w.PumpFrame()
		w.TestRender(nil)
		_, statErr := os.Stat(logPath)
		r := &state.pullRequests.review
		if statErr == nil && r.tools.terminalID == "" && !r.tools.busy && len(state.toolTerminals) == 0 {
			break
		}
		if r.tools.error != nil {
			t.Fatalf("pull request tool launch failed: %v", r.tools.error)
		}
		if time.Now().After(deadline) {
			t.Fatalf("exited PR tool terminal did not close: terminalID=%q busy=%v tools=%d log=%v",
				r.tools.terminalID, r.tools.busy, len(state.toolTerminals), statErr)
		}
		time.Sleep(15 * time.Millisecond)
	}
	layout := w.TestRender(nil)
	if len(w.ResolveID("pr-review-heading")) == 0 {
		t.Fatal("PR tool exit did not return to the pull request review page")
	}
	if len(w.ResolveID("pr-tool-back")) != 0 || len(w.ResolveID("pr-tool-exited")) != 0 || portsTestHasText(layout, "Terminal exited.") {
		t.Fatalf("PR tool exit left temporary terminal UI: %+v", layout)
	}
	if state.pullRequests.review.tools.terminalID != "" {
		t.Fatalf("PR tool terminal state remained after exit: %q", state.pullRequests.review.tools.terminalID)
	}
}

func TestOpenCodeTerminalRestartUIPersists(t *testing.T) {
	state := navigationTestState(t)
	state.selectedWorkspace = "alpha-id"
	state.workspace = "Alpha"
	state.showWorkPage = true
	dir := t.TempDir()
	state.work = workbenchState{
		Active: true, WorkspaceID: "alpha-id", WorkspaceName: "Alpha",
		TicketName: "ticket.md", TicketTitle: "Alpha ticket",
		SessionID: "ses_alpha", Directory: dir, ProjectDirectory: "",
		ActiveTab: "terminal", ActiveSessionID: "ses_alpha", generation: 1,
		OpenSessions: []workSessionTab{{SessionID: "ses_alpha", Directory: dir, Label: "OpenCode"}},
	}
	state.terminals = map[string]*opencodeTerminal{
		"ses_alpha": {SessionID: "ses_alpha", Directory: dir, Loading: false, Err: fmt.Errorf("terminal failed")},
	}
	w := navigationTestWindow(t, state)
	w.TestRender(nil)
	if len(w.ResolveID(stableWidgetID("work-tab-opencode", "ses_alpha"))) == 0 {
		t.Fatal("OpenCode terminal tab missing")
	}
	if len(w.ResolveID("restart-work-terminal")) == 0 {
		t.Fatalf("OpenCode Restart UI disappeared: %v", w.EffectiveIDs())
	}
	if _, ok := state.terminals["ses_alpha"]; !ok {
		t.Fatal("OpenCode terminal entry was auto-removed")
	}
}
