package ui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-term/term"
)

type opencodeTerminal struct {
	SessionID string
	Directory string
	Term      *term.Term
	Token     uint64
	Loading   bool
	Exited    bool
	Err       error
}

type toolTerminal struct {
	ID          string
	Spec        toolTermSpec
	InstallKey  string
	PullRequest bool
	// WorkspaceID marks a terminal owned by the Workspace ticket browser's
	// terminal page. Empty means ticket-workbench or PR ownership (PR also sets
	// PullRequest).
	WorkspaceID string
	// TicketWorkspaceID and TicketName mark a tool terminal owned by a ticket
	// workbench. The terminal stays alive while the user navigates to other
	// tickets or pages and reappears only in its owning ticket's workbench.
	TicketWorkspaceID string
	TicketName        string
	Term              *term.Term
	// Token guards late exit callbacks from a replaced terminal.
	Token uint64
	Err   error
}

// workspaceTerminalState owns the Workspace ticket browser's in-app terminal
// page, independent of the ticket workbench. Tabs live in appState.toolTerminals
// tagged with WorkspaceID so workbench and PR tool surfaces never see them.
type workspaceTerminalState struct {
	Visible       bool
	WorkspaceID   string
	WorkspaceName string
	ActiveToolID  string
	Error         error
}

// openCodeTerminalLaunch resolves the shared OpenCode service and builds the
// exact TUI launch contract. Credentials stay in the process environment and
// are never returned through UI state or error text.
func openCodeTerminalLaunch(sessionID, directory string) (executable string, args []string, env []string, err error) {
	if !ticketfiles.ValidTicketSessionID(sessionID) {
		return "", nil, nil, errors.New("invalid OpenCode session ID")
	}
	if !filepath.IsAbs(directory) {
		return "", nil, nil, errors.New("OpenCode terminal directory must be absolute")
	}
	executable, err = opencode.ResolveOpenCode()
	if err != nil {
		return "", nil, nil, err
	}
	if err := opencode.ValidateOpenCodeCLI(executable); err != nil {
		return "", nil, nil, err
	}
	stateDir, err := opencode.OpencodeStateDir(executable)
	if err != nil {
		return "", nil, nil, err
	}
	registration, err := opencode.DiscoverOrStartService(executable, stateDir)
	if err != nil {
		return "", nil, nil, err
	}
	baseURL, err := opencode.ValidateLocalServiceURL(registration.URL)
	if err != nil {
		return "", nil, nil, err
	}
	args = []string{"--server", baseURL, "--session", sessionID, directory}
	env = []string{"TERM=xterm-256color", "COLORTERM=truecolor"}
	if registration.Password != "" {
		env = append(env, "OPENCODE_SERVER_PASSWORD="+registration.Password)
	}
	return executable, args, env, nil
}

func terminalTextStyle() gui.TextStyle {
	return gui.TextStyle{Family: "monospace", Size: 13}
}

// syncTerminalFocus keeps go-term's focused flag aligned with the window's real
// focus. go-term re-asserts focus on every layout rebuild while focused, which
// otherwise steals focus from menus and other controls layered above a terminal.
//
// go-term's focus IDs are unscoped, so terminal views must not sit under an
// ID-bearing container; otherwise the framework prefixes the ID and focus
// routing/fixup falls back to the first focusable control in the window.
func syncTerminalFocus(window *gui.Window, terminal *term.Term) {
	if terminal == nil {
		return
	}
	terminal.SetFocused(window.FocusID() == terminal.FocusID())
}

// focusTerminal deliberately gives keyboard focus to an embedded terminal.
// Unlike syncTerminalFocus, which follows focus away when the user selects
// another control, this is used when starting or selecting a terminal.
func focusTerminal(window *gui.Window, terminal *term.Term) {
	if window == nil || terminal == nil {
		return
	}
	terminal.SetFocused(true)
	window.SetFocus(terminal.FocusID())
	window.InvalidateLayout()
}

func (s *appState) activeWorkSessionID() string {
	sessionID := s.work.ActiveSessionID
	if sessionID == "" {
		sessionID = s.work.SessionID
	}
	return sessionID
}

// workPageVisible reports whether the ticket work page is the rendered
// destination, rather than being overridden by Repositories or Quick Requests.
func (s *appState) workPageVisible() bool {
	return s.work.Active && s.showWorkPage && !s.showRepositories && !s.showPullRequests && !s.showPorts &&
		!s.showWorkspaces && !s.showQuickRequests && s.activeQuickRequestID == ""
}

// workTerminalSurfaceVisible reports whether the work page is actually showing
// its terminal surface.
func (s *appState) workTerminalSurfaceVisible() bool {
	return s.workPageVisible() && s.work.ActiveTab == "terminal" && !s.work.Loading
}

// terminalVisible reports whether the session's terminal is on the active
// surface and can receive focus.
func (s *appState) terminalVisible(sessionID string) bool {
	if sessionID == "" {
		return false
	}
	if !s.showRepositories && !s.showPullRequests && !s.showPorts && !s.showWorkspaces && s.activeQuickRequestID != "" && s.quickPage.SessionID == sessionID {
		return true
	}
	return s.workTerminalSurfaceVisible() && s.work.ActiveToolID == "" && s.activeWorkSessionID() == sessionID
}

// focusActiveWorkTerminal moves focus to whichever terminal the work page is
// currently showing. It is a no-op on non-terminal tabs, hidden pages, and
// while a dialog is open so modal focus is never displaced.
func (s *appState) focusActiveWorkTerminal(window *gui.Window) {
	if window == nil || window.DialogIsVisible() || !s.workTerminalSurfaceVisible() {
		return
	}
	if s.work.ActiveToolID != "" {
		if item := s.activeWorkToolTerminal(); item != nil {
			focusTerminal(window, item.Term)
		}
		return
	}
	if entry := s.terminals[s.activeWorkSessionID()]; entry != nil {
		focusTerminal(window, entry.Term)
	}
}

func terminalClickFocus(window *gui.Window, terminal **term.Term) func() {
	return func() {
		if *terminal == nil {
			return
		}
		focusTerminal(window, *terminal)
	}
}

// launchOpenCodeTerminalAsync resolves the shared OpenCode service and CLI
// launch contract off the GUI thread, then creates the terminal on the GUI
// thread. It replaces any existing attached terminal for the exact session.
// done runs on the GUI thread once attachment completes or fails.
func (s *appState) launchOpenCodeTerminalAsync(window *gui.Window, sessionID, directory string, done func(*gui.Window, error)) {
	if existing := s.terminals[sessionID]; existing != nil {
		if existing.Term != nil {
			_ = existing.Term.Close()
		}
		delete(s.terminals, sessionID)
	}
	s.termSeq++
	token := s.termSeq
	if s.terminals == nil {
		s.terminals = map[string]*opencodeTerminal{}
	}
	s.terminals[sessionID] = &opencodeTerminal{SessionID: sessionID, Directory: directory, Token: token, Loading: true}
	go func() {
		executable, args, env, err := openCodeTerminalLaunch(sessionID, directory)
		window.QueueCommand(func(win *gui.Window) {
			current := gui.State[appState](win)
			defer win.InvalidateLayout()
			attached := current.terminals[sessionID]
			if attached == nil || attached.Token != token {
				return
			}
			attached.Loading = false
			if err != nil {
				attached.Err = err
				if done != nil {
					done(win, err)
				}
				return
			}
			previousFocus := win.FocusID()
			created, termErr := current.newOpenCodeTerminal(win, sessionID, directory, executable, args, env, token)
			if termErr != nil {
				attached.Err = termErr
				if done != nil {
					done(win, termErr)
				}
				return
			}
			attached.Term = created
			attached.Err = nil
			if done != nil {
				done(win, nil)
			}
			// term.New focuses its own container. Keep that only when the
			// terminal is actually visible; otherwise restore the prior
			// control (for example a modal still waiting on startup).
			if !win.DialogIsVisible() && current.terminalVisible(sessionID) {
				focusTerminal(win, created)
			} else if win.FocusID() == created.FocusID() {
				win.SetFocus(previousFocus)
			}
		})
	}()
}

// newOpenCodeTerminal must run on the GUI thread; it creates the go-term
// widget bound to the already-resolved launch contract. Multiple terminals
// share one window and the app keeps WindowCfg.OnEvent empty so go-gui idle
// pointer moves stay enabled, so each term uses NoWindowHandler and relies on
// its widget handlers rather than a shared window event handler.
func (s *appState) newOpenCodeTerminal(window *gui.Window, sessionID, directory, executable string, args, env []string, token uint64) (*term.Term, error) {
	var terminal *term.Term
	created, err := term.New(window, term.Cfg{
		Command:         executable,
		Args:            args,
		Dir:             directory,
		Env:             env,
		TextStyle:       terminalTextStyle(),
		NoWindowHandler: true,
		DisableGraphics: true,
		OnTitle:         func(string) {},
		OnNotify:        func(string, string) {},
		OnClickFocus:    terminalClickFocus(window, &terminal),
		OnExit: func() {
			window.QueueCommand(func(window *gui.Window) {
				current := gui.State[appState](window)
				attached := current.terminals[sessionID]
				if attached == nil || attached.Token != token {
					return
				}
				attached.Exited = true
				window.InvalidateLayout()
			})
		},
	})
	if err != nil {
		return nil, err
	}
	terminal = created
	return terminal, nil
}

func (s *appState) closeOpenCodeTerminal(sessionID string) {
	if sessionID == "" || s.terminals == nil {
		return
	}
	entry := s.terminals[sessionID]
	if entry == nil {
		return
	}
	delete(s.terminals, sessionID)
	if entry.Term != nil {
		_ = entry.Term.Close()
	}
}

// restartOpenCodeTerminalAsync checks the current state immediately and
// relaunches an exited or failed terminal asynchronously.
func (s *appState) restartOpenCodeTerminalAsync(window *gui.Window, sessionID, directory string, done func(*gui.Window, error)) error {
	if sessionID == "" {
		return errors.New("No OpenCode session is attached.")
	}
	if entry := s.terminals[sessionID]; entry != nil {
		if entry.Loading || (!entry.Exited && entry.Err == nil) {
			return errors.New("The OpenCode terminal is still running.")
		}
	}
	clearTicketSessionWarning(window, sessionID)
	s.closeOpenCodeTerminal(sessionID)
	s.launchOpenCodeTerminalAsync(window, sessionID, directory, done)
	return nil
}

const pullRequestToolInteractiveScript = `install_dir=$1
install_prog=$2
prog=$3
shell=$4
shift 4
# Catch SIGINT so Ctrl-C stops the command instead of killing the wrapper.
trap ':' INT
if [ -n "$install_dir" ]; then
	(cd -- "$install_dir" && "$install_prog" install) || { trap - INT; exec "$shell" -i; }
fi
"$prog" "$@"
trap - INT
exec "$shell" -i`

func resolveInteractiveShell() (string, error) {
	path, err := resolveExecutable(defaultShell())
	if err != nil {
		return "", fmt.Errorf("interactive shell is unavailable: %v", err)
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", errors.New("interactive shell is unavailable")
	}
	return absolute, nil
}

func resolveToolWrapperShell() (string, error) {
	if info, err := os.Stat("/bin/sh"); err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0111 != 0 {
		return "/bin/sh", nil
	}
	path, err := resolveExecutable("sh")
	if err != nil {
		return "", errors.New("a POSIX shell is unavailable for the interactive tool terminal")
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", errors.New("a POSIX shell is unavailable for the interactive tool terminal")
	}
	return absolute, nil
}

// toolTerminalProcessLaunch maps a tool spec to its PTY command. Interactive
// tool terminals run through a constant POSIX shell wrapper that receives every
// path and argument positionally, so values are never interpolated into shell
// source.
func toolTerminalProcessLaunch(spec toolTermSpec) (string, []string, error) {
	if spec.Directory == "" || !filepath.IsAbs(spec.Directory) {
		return "", nil, errors.New("tool directory is unavailable")
	}
	if spec.Executable == "" {
		return "", nil, errors.New("tool executable is unavailable")
	}
	if !spec.Interactive {
		return spec.Executable, spec.Args, nil
	}
	wrapper, err := resolveToolWrapperShell()
	if err != nil {
		return "", nil, err
	}
	shell, err := resolveInteractiveShell()
	if err != nil {
		return "", nil, err
	}
	executable, err := filepath.Abs(spec.Executable)
	if err != nil {
		return "", nil, errors.New("tool executable is unavailable")
	}
	installDir := ""
	installExecutable := ""
	if spec.Install != nil {
		if spec.Install.Executable == "" {
			return "", nil, errors.New("tool install executable is unavailable")
		}
		if spec.Install.Directory == "" || !filepath.IsAbs(spec.Install.Directory) {
			return "", nil, errors.New("tool install directory is unavailable")
		}
		installExecutable, err = filepath.Abs(spec.Install.Executable)
		if err != nil {
			return "", nil, errors.New("tool install executable is unavailable")
		}
		installDir = spec.Install.Directory
	}
	args := []string{
		"-c", pullRequestToolInteractiveScript,
		"project-manager-pr-tool",
		installDir, installExecutable, executable, shell,
	}
	args = append(args, spec.Args...)
	return wrapper, args, nil
}

func closeTerminalProcess(terminal *term.Term) {
	if terminal == nil {
		return
	}
	// go-term starts each PTY child as a session leader; kill the process group
	// even if the leader already exited so running tool children cannot outlive
	// the terminal.
	if pid := terminal.PID(); pid > 0 {
		_ = syscall.Kill(-pid, syscall.SIGKILL)
	}
	_ = terminal.Close()
}

func (s *appState) launchToolTerminal(window *gui.Window, spec toolTermSpec) (*toolTerminal, error) {
	command, args, err := toolTerminalProcessLaunch(spec)
	if err != nil {
		return nil, err
	}
	s.toolSeq++
	seq := s.toolSeq
	s.termSeq++
	token := s.termSeq
	id := fmt.Sprintf("tool-%d", seq)
	entry := &toolTerminal{ID: id, Spec: spec, Token: token}
	var terminal *term.Term
	created, err := term.New(window, term.Cfg{
		Command:         command,
		Args:            args,
		Dir:             spec.Directory,
		Env:             []string{"TERM=xterm-256color", "COLORTERM=truecolor"},
		TextStyle:       terminalTextStyle(),
		NoWindowHandler: true,
		DisableGraphics: true,
		OnTitle:         func(string) {},
		OnNotify:        func(string, string) {},
		OnClickFocus:    terminalClickFocus(window, &terminal),
		OnExit: func() {
			window.QueueCommand(func(window *gui.Window) {
				current := gui.State[appState](window)
				for _, item := range current.toolTerminals {
					if item.ID == id && item.Token == token {
						workspaceOwned := item.WorkspaceID != ""
						pullRequest := item.PullRequest
						focused := item.Term != nil && window.FocusID() == item.Term.FocusID()
						workspaceActive := workspaceOwned && current.workspaceTerminal.ActiveToolID == id && current.workspaceTerminalShown()
						workActive := !workspaceOwned && !pullRequest && current.work.ActiveToolID == id && current.workTerminalSurfaceVisible()
						current.closeToolTerminal(id)
						// A natural background exit must not pull focus away from
						// an open menu or other control; only replace focus when
						// the exiting visible terminal already owned it.
						if focused && workspaceActive {
							current.focusActiveWorkspaceTerminal(window)
						} else if focused && workActive {
							current.focusActiveWorkTerminal(window)
						}
						window.InvalidateLayout()
						return
					}
				}
			})
		},
	})
	if err != nil {
		return nil, err
	}
	terminal = created
	entry.Term = terminal
	s.toolTerminals = append(s.toolTerminals, entry)
	return entry, nil
}

// ticketWorkToolTerminal reports whether a workbench tool terminal belongs to
// the currently open work page. Ticket-owned terminals match the exact
// Workspace and ticket; untagged terminals (standalone/legacy) belong only to
// standalone or untagged work.
func (s *appState) ticketWorkToolTerminal(item *toolTerminal) bool {
	if item == nil || item.PullRequest || item.WorkspaceID != "" {
		return false
	}
	if item.TicketWorkspaceID == "" && item.TicketName == "" {
		return s.work.Standalone || s.work.TicketName == ""
	}
	return !s.work.Standalone && s.work.WorkspaceID == item.TicketWorkspaceID &&
		s.work.TicketName == item.TicketName
}

// closeTicketToolTerminals stops the tool terminals owned by one ticket.
func (s *appState) closeTicketToolTerminals(workspaceID, ticketName string) {
	if workspaceID == "" || ticketName == "" {
		return
	}
	var ids []string
	for _, item := range s.toolTerminals {
		if item != nil && item.TicketWorkspaceID == workspaceID && item.TicketName == ticketName {
			ids = append(ids, item.ID)
		}
	}
	for _, id := range ids {
		s.closeToolTerminal(id)
	}
}

// closeWorkspaceTicketToolTerminals stops every ticket-workbench terminal
// owned by a Workspace (used when deleting it).
func (s *appState) closeWorkspaceTicketToolTerminals(workspaceID string) {
	if workspaceID == "" {
		return
	}
	var ids []string
	for _, item := range s.toolTerminals {
		if item != nil && item.TicketWorkspaceID == workspaceID {
			ids = append(ids, item.ID)
		}
	}
	for _, id := range ids {
		s.closeToolTerminal(id)
	}
}

// closeUntaggedWorkToolTerminals stops workbench tool terminals with no ticket
// owner (standalone or legacy) without disturbing persistent ticket terminals.
func (s *appState) closeUntaggedWorkToolTerminals() {
	kept := s.toolTerminals[:0]
	for _, item := range s.toolTerminals {
		if item.WorkspaceID != "" || item.TicketWorkspaceID != "" || item.TicketName != "" {
			kept = append(kept, item)
			continue
		}
		s.releaseToolTerminalResources(item)
	}
	s.toolTerminals = kept
	if s.work.ActiveToolID != "" {
		if s.activeWorkToolTerminal() == nil {
			s.work.ActiveToolID = ""
		}
	}
}

// activeWorkToolTerminal returns the selected workbench tool terminal when it
// belongs to the current work page.
func (s *appState) activeWorkToolTerminal() *toolTerminal {
	if s.work.ActiveToolID == "" {
		return nil
	}
	for _, item := range s.toolTerminals {
		if item != nil && item.ID == s.work.ActiveToolID && s.ticketWorkToolTerminal(item) {
			return item
		}
	}
	return nil
}

func (s *appState) releaseToolTerminalResources(item *toolTerminal) {
	if item == nil {
		return
	}
	if item.InstallKey != "" {
		if s.repoInstallStarted != nil {
			delete(s.repoInstallStarted, item.InstallKey)
		}
		item.InstallKey = ""
	}
	if item.Term != nil {
		closeTerminalProcess(item.Term)
	}
}

func (s *appState) closeToolTerminal(id string) {
	for index, item := range s.toolTerminals {
		if item.ID != id {
			continue
		}
		workspaceID := item.WorkspaceID
		workspacePosition := -1
		if workspaceID != "" {
			for i, tab := range s.workspaceToolTerminals(workspaceID) {
				if tab.ID == id {
					workspacePosition = i
					break
				}
			}
		}
		s.toolTerminals = append(s.toolTerminals[:index], s.toolTerminals[index+1:]...)
		s.releaseToolTerminalResources(item)
		if workspaceID != "" {
			s.afterWorkspaceToolTerminalClosed(item, workspacePosition)
		}
		if s.work.ActiveToolID == id {
			s.work.ActiveToolID = ""
			if s.work.ActiveTab != "docs" && s.work.ActiveTab != "ticket" && s.work.ActiveTab != "changeReview" {
				s.setTicketWorkActiveTab("terminal")
			}
		}
		if item.PullRequest && s.pullRequests.review.tools.terminalID == id {
			s.closePullRequestToolTerminal()
		}
		return
	}
}

// afterWorkspaceToolTerminalClosed chooses a neighboring workspace terminal
// tab after a close/exit, or clears the terminal page when the last tab is gone.
func (s *appState) afterWorkspaceToolTerminalClosed(closed *toolTerminal, position int) {
	if s.workspaceTerminal.WorkspaceID != closed.WorkspaceID {
		return
	}
	tabs := s.workspaceToolTerminals(closed.WorkspaceID)
	if len(tabs) == 0 {
		s.resetWorkspaceTerminalState()
		return
	}
	if s.workspaceTerminal.ActiveToolID == closed.ID || s.workspaceTerminal.ActiveToolID == "" {
		if position < 0 || position >= len(tabs) {
			position = len(tabs) - 1
		}
		if position < 0 {
			position = 0
		}
		s.workspaceTerminal.ActiveToolID = tabs[position].ID
	}
}

func (s *appState) resetWorkspaceTerminalState() {
	s.workspaceTerminal = workspaceTerminalState{}
}

// closeWorkspaceToolTerminals stops every Workspace-terminal-page shell and
// clears its page state. Workbench and PR terminals are untouched.
func (s *appState) closeWorkspaceToolTerminals() {
	kept := s.toolTerminals[:0]
	for _, item := range s.toolTerminals {
		if item.WorkspaceID == "" {
			kept = append(kept, item)
			continue
		}
		s.releaseToolTerminalResources(item)
	}
	s.toolTerminals = kept
	s.resetWorkspaceTerminalState()
}

func (s *appState) closeWorkToolTerminals() {
	s.closePullRequestToolTerminal()
	kept := s.toolTerminals[:0]
	for _, item := range s.toolTerminals {
		if item.WorkspaceID != "" {
			kept = append(kept, item)
			continue
		}
		s.releaseToolTerminalResources(item)
	}
	s.toolTerminals = kept
	s.work.ActiveToolID = ""
}

// shutdownTerminals reaps app-owned PTY children on window close. The shared
// OpenCode service is intentionally left running for other OpenCode clients.
func (s *appState) shutdownTerminals() {
	if s.terminals != nil {
		for id, entry := range s.terminals {
			if entry.Term != nil {
				_ = entry.Term.Close()
			}
			delete(s.terminals, id)
		}
	}
	s.closeWorkToolTerminals()
	s.closeWorkspaceToolTerminals()
}

// waitOpenCodeTerminalReady mirrors Tauri's terminal readiness contract: wait a
// short startup grace period for the TUI to connect, then require the attached
// PTY to still be alive. Callers run it off the GUI thread.
func waitOpenCodeTerminalReady(alive func() bool) error {
	if alive == nil {
		return errors.New("An OpenCode terminal is not attached.")
	}
	time.Sleep(900 * time.Millisecond)
	if !alive() {
		return errors.New("OpenCode's TUI exited before opening.")
	}
	return nil
}

type terminalLaunchResult struct {
	Executable string
	Args       []string
	Env        []string
	Directory  string
}

// externalLaunch returns the platform OS handoff command without logging it.
func externalLaunch(action, directory string) (executable string, args []string, err error) {
	path := directory
	switch action {
	case "external_terminal":
		if isDarwin() {
			quoted := strings.ReplaceAll(path, "'", `'\''`)
			command := fmt.Sprintf(`cd -- '%s' && exec "${SHELL:-/bin/sh}"`, quoted)
			script := strings.ReplaceAll(strings.ReplaceAll(command, `\`, `\\`), `"`, `\"`)
			return "osascript", []string{"-e", fmt.Sprintf(`tell application "Terminal" to do script "%s"`, script), "-e", `tell application "Terminal" to activate`}, nil
		}
		if found, ok := findExecutableOnPath("x-terminal-emulator"); ok {
			return found, []string{"-e", "sh", "-lc", `cd -- "$1" && exec "${SHELL:-/bin/sh}"`, "project-manager", path}, nil
		}
		if found, ok := findExecutableOnPath("konsole"); ok {
			return found, []string{"--workdir", path, "-e", "sh", "-lc", `exec "${SHELL:-/bin/sh}"`}, nil
		}
		return "", nil, errors.New("No supported external terminal was found (tried x-terminal-emulator and konsole).")
	case "idea":
		if isDarwin() {
			return "open", []string{"-b", "com.jetbrains.intellij", path}, nil
		}
		return "idea", []string{path}, nil
	case "folder":
		if isDarwin() {
			return "open", []string{path}, nil
		}
		return "xdg-open", []string{path}, nil
	default:
		return "", nil, errors.New("Unknown OS handoff action.")
	}
}

func isDarwin() bool {
	return runtime.GOOS == "darwin"
}

// spawnExternal starts an OS handoff and reports quick failures.
func spawnExternal(executable string, args []string) error {
	cmd := exec.Command(executable, args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("Could not launch %s: %v", filepath.Base(executable), err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			return fmt.Errorf("%s exited with an error", filepath.Base(executable))
		}
		return nil
	case <-time.After(300 * time.Millisecond):
		return nil
	}
}
