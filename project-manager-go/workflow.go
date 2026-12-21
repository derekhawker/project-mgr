package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

type workSessionTab struct {
	SessionID string
	Directory string
	Label     string
}

type workbenchState struct {
	Active        bool
	WorkspaceID   string
	WorkspaceName string
	TicketName    string
	TicketTitle   string
	SessionID     string
	Directory     string
	// ProjectDirectory is the validated ticket worktree (or repository root)
	// used by Tools and Docs. Directory is the active OpenCode session's own
	// location directory used to launch and resume its terminal.
	ProjectDirectory string
	Loading          bool
	Polling          bool
	Error            error
	HistoryError     error
	ActionError      error
	ActiveTab        string
	ActiveToolID     string
	NewSessionBusy   bool
	ToolError        error
	OpenSessions     []workSessionTab
	ActiveSessionID  string
	// Standalone marks a tracked orphan session opened directly from pending
	// input attention. It has no ticket, Docs, Change Review, or session
	// creation actions.
	Standalone bool
	generation uint64
	pollToken  uint64
}

type workResult struct {
	WorkspaceID      string
	WorkspaceName    string
	TicketName       string
	TicketTitle      string
	SessionID        string
	Directory        string
	ProjectDirectory string
	Created          bool
	StartPrompt      string
	ModelKey         string
}

func truncatedID(id string) string {
	if len(id) <= 16 {
		return id
	}
	return id[:16] + "…"
}

func ticketInstructions(title, filename, sessionID, ticketPath, status, ticketDir, repo string) string {
	return fmt.Sprintf("Work on ticket %s (%s). Exact OpenCode session ID: %s. Canonical ticket Markdown: %s. Current status: %s. Workspace ticket directory: %s. Workspace repository root: %s. Follow the globally available ticket-management skill. Read the canonical Markdown for the complete assignment and latest status; it is authoritative. Do not infer another ticket from repository contents or UI selection.",
		title, filename, sessionID, ticketPath, status, ticketDir, repo)
}

func renderStartWorkPrompt(title, filename, ticketPath, ticketDir, repo, sessionID string) string {
	return fmt.Sprintf("Work on ticket %s (%s). Read the canonical ticket at %s and relevant project guidance and code in the Workspace repository at %s. The ticket is authoritative. Investigate the problem and existing patterns; use evidence and bounded experiments to resolve routine unknowns. For an open-ended or draft ticket, develop a concrete, testable approach from the findings and make progress within the request. Make locally supported decisions without asking; ask only when a material choice or safety risk remains unresolved after investigation. Run focused validation and summarize findings, decisions, changes, and results. Exact OpenCode session ID: %s. Workspace ticket directory: %s.",
		title, filename, ticketPath, repo, sessionID, ticketDir)
}

type worktreeWarningError struct{ message string }

func (e *worktreeWarningError) Error() string { return e.message }

func newWorktreeWarning(reason string) error {
	return &worktreeWarningError{message: reason}
}

type worktreeWarningState struct {
	open       bool
	workspace  workspace
	filename   string
	startWork  bool
	message    string
	busy       bool
	generation uint64
}

// openWorkSession binds or resumes the ticket's exact OpenCode session.
func openWorkSession(dbPath, ticketRoot string, w workspace, filename string, startWork, forceNew bool) (workResult, error) {
	return openWorkSessionAcknowledged(dbPath, ticketRoot, w, filename, startWork, forceNew, false)
}

func openWorkSessionAcknowledged(dbPath, ticketRoot string, w workspace, filename string, startWork, forceNew, acknowledgeWorktree bool) (workResult, error) {
	client, err := newOpenCodeClient()
	if err != nil {
		return workResult{WorkspaceID: w.ID, WorkspaceName: w.Name, TicketName: filename}, err
	}
	return openWorkSessionAcknowledgedWithClient(dbPath, ticketRoot, w, filename, startWork, forceNew, acknowledgeWorktree, client)
}

func openWorkSessionAcknowledgedWithClient(dbPath, ticketRoot string, w workspace, filename string, startWork, forceNew, acknowledgeWorktree bool, client *openCodeClient) (workResult, error) {
	result := workResult{WorkspaceID: w.ID, WorkspaceName: w.Name, TicketName: filename}
	ws, repository, err := workspaceRepositoryBinding(dbPath, w.ID)
	if err != nil {
		return result, err
	}
	result.WorkspaceName = ws.Name
	if ws.Slug == "" || ws.Slug == "." || ws.Slug == ".." || strings.ContainsAny(ws.Slug, `/\`) {
		return result, errors.New("invalid Workspace ticket location")
	}
	directory := filepath.Join(ticketRoot, ws.Slug)
	ticketDir, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return result, fmt.Errorf("Workspace ticket directory unavailable: %v", err)
	}
	ticketDir, _ = filepath.Abs(ticketDir)
	if ticketDir == repository || strings.HasPrefix(ticketDir, repository+string(filepath.Separator)) {
		return result, errors.New("Workspace ticket storage must be outside the repository.")
	}
	ticketPath, err := canonicalTicket(directory, filename)
	if err != nil {
		return result, err
	}
	originalBytes, err := os.ReadFile(ticketPath)
	if err != nil {
		return result, fmt.Errorf("Could not read ticket: %v", err)
	}
	original := string(originalBytes)
	parsed := parseTicket(filename, original)
	result.TicketTitle = parsed.Title
	if parsed.Status == "cancelled" {
		return result, errors.New("Cancelled tickets must be restored before work can start.")
	}
	recorded, err := ticketSessionID(original)
	if err != nil {
		return result, err
	}
	worktree, err := ticketWorktree(original)
	if err != nil {
		return result, err
	}
	var activeID string
	if !forceNew && recorded != "" {
		exists, err := client.sessionExists(recorded)
		if err != nil {
			return result, fmt.Errorf("Could not verify recorded session %s: %v", truncatedID(recorded), err)
		}
		if exists {
			activeID = recorded
		}
	}
	var retainedSessionDirectory string
	sessionDirectoryKnown := false
	skipSessionWorktreeRecord := false
	if activeID != "" {
		// A retained OpenCode session already has its own persisted working
		// directory. Validate that location before attaching; an unavailable or
		// unverifiable observed worktree warns unless the user acknowledges it.
		directory, dirErr := client.sessionDirectory(activeID)
		if dirErr != nil {
			if !acknowledgeWorktree {
				return result, newWorktreeWarning(dirErr.Error())
			}
			skipSessionWorktreeRecord = true
		} else {
			retainedSessionDirectory = directory
			sessionDirectoryKnown = true
			if validationErr := sessionWorktreeValidation(repository, directory); validationErr != nil {
				if !acknowledgeWorktree {
					return result, newWorktreeWarning(validationErr.Error())
				}
				skipSessionWorktreeRecord = true
			}
		}
	}
	// Resolve the ticket worktree only when the selected session needs its
	// verified checkout. A retained session whose recorded worktree was
	// removed can resume at the verified Workspace root, and an acknowledged
	// warning skips worktree resolution without rewriting ticket metadata.
	projectDirectory := repository
	removedWorktree := activeID != "" && worktree != nil && pathMissing(worktree.Path)
	if !removedWorktree && !skipSessionWorktreeRecord {
		resolved, resolveErr := resolveTicketDirectory(repository, worktree)
		if resolveErr != nil {
			return result, fmt.Errorf("Recorded ticket worktree could not be verified: %v Check the worktree, then use Work to retry.", resolveErr)
		}
		projectDirectory = resolved
	}
	result.ProjectDirectory = projectDirectory
	created := false
	modelKey := ""
	sessionDirectory := ""
	if activeID == "" {
		model, err := configuredDefaultModel(dbPath)
		if err != nil {
			return result, err
		}
		activeID, err = client.createSession(ws.Name+": "+parsed.Title, projectDirectory, model, nil)
		if err != nil {
			return result, fmt.Errorf("Could not create ticket session: %v", err)
		}
		sessionDirectory = projectDirectory
		created = true
		modelKey = model.key()
		result.Created = true
		result.SessionID = activeID
	} else {
		// Resuming follows the session's own recorded directory, matching the
		// live app even when the session lives in a moved or changed worktree.
		if sessionDirectoryKnown {
			sessionDirectory = retainedSessionDirectory
		} else {
			sessionDirectory = projectDirectory
		}
	}
	result.SessionID = activeID
	result.Directory = sessionDirectory
	// Bind the exact session before preparing it so a prepare failure leaves a
	// recoverable binding and retry resumes this same session instead of
	// creating a duplicate.
	currentBytes, err := os.ReadFile(ticketPath)
	if err != nil {
		return result, fmt.Errorf("Could not read ticket before binding session %s: %v", activeID, err)
	}
	current := string(currentBytes)
	currentWorktree, currentWorktreeErr := ticketWorktree(current)
	if id, err := ticketSessionID(current); err != nil || id != recorded ||
		currentWorktreeErr != nil || !ticketWorktreeEqual(worktree, currentWorktree) ||
		frontmatterStatus(current) == "cancelled" {
		return result, fmt.Errorf("Ticket session or worktree changed while opening session %s; no ticket content was overwritten.", activeID)
	}
	updated, err := recordTicketSession(current, &activeID)
	if err != nil {
		return result, fmt.Errorf("Could not bind session %s to ticket: %v", activeID, err)
	}
	if updated != current {
		if _, err := replaceTicketMarkdown(ticketPath, current, updated); err != nil {
			return result, fmt.Errorf("Could not bind session %s to ticket: %v", activeID, err)
		}
	}
	if err := recordWorkspaceSession(dbPath, ws.ID, activeID, sessionDirectory, modelKey); err != nil {
		// The ticket binding above retains the exact session for recovery.
		return result, fmt.Errorf("Session %s was bound to the ticket but could not be recorded: %v", activeID, err)
	}
	parsed = parseTicket(filename, current)
	instructions := ticketInstructions(parsed.Title, filename, activeID, ticketPath, parsed.Status, ticketDir, result.ProjectDirectory)
	if err := client.allowTicketDirectory(activeID, ticketDir); err != nil {
		return result, fmt.Errorf("Could not prepare ticket directory access for session %s: %v", activeID, err)
	}
	if err := client.setInstructionEntry(activeID, "workspace-ticket", instructions); err != nil {
		return result, fmt.Errorf("Could not prepare ticket instructions for session %s: %v", activeID, err)
	}
	if created && startWork {
		// Prompt delivery is deliberately separate: the caller must attach the
		// visible terminal and wait for readiness before setting the model and
		// sending the starting prompt.
		result.StartPrompt = renderStartWorkPrompt(parsed.Title, filename, ticketPath, ticketDir, result.ProjectDirectory, activeID)
		result.ModelKey = modelKey
	}
	return result, nil
}

func deliverTicketStartPrompt(sessionID, modelKey, prompt string) error {
	if strings.TrimSpace(prompt) == "" {
		return nil
	}
	model, err := modelReferenceFromKey(modelKey)
	if err != nil {
		return err
	}
	client, err := newOpenCodeClient()
	if err != nil {
		return err
	}
	if err := client.setSessionModel(sessionID, model); err != nil {
		return fmt.Errorf("Could not set the starting model: %v", err)
	}
	if err := client.prompt(sessionID, prompt); err != nil {
		return fmt.Errorf("Could not deliver the starting prompt: %v", err)
	}
	return nil
}

// deliverStartWorkPrompt waits for the newly attached terminal off the GUI
// thread, then delivers the model and starting prompt. The session remains
// bound and visible if delivery fails so the user can recover in the terminal.
func (s *appState) deliverStartWorkPrompt(window *gui.Window, generation uint64, sessionID, modelKey, prompt string, termAlive func() bool) {
	finish := func(deliveryErr error) {
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.work.generation != generation || current.work.SessionID != sessionID {
				return
			}
			if deliveryErr != nil {
				current.work.ActionError = fmt.Errorf("Ticket work session %s is open, but the starting prompt could not be delivered: %v. Use the terminal or send the prompt again.", sessionID, deliveryErr)
				return
			}
			current.work.ActionError = nil
			current.cancelWorkbenchPoll()
			current.refreshWorkbench(window, generation)
		})
	}
	go func() {
		if err := waitOpenCodeTerminalReady(termAlive); err != nil {
			finish(err)
			return
		}
		// Recheck the active work generation and session on the GUI thread
		// before delivering, so a switch or replacement cancels the send.
		window.QueueCommand(func(window *gui.Window) {
			current := gui.State[appState](window)
			if current.work.generation != generation || current.work.SessionID != sessionID {
				return
			}
			if !termAlive() {
				finish(errors.New("OpenCode's TUI exited before opening."))
				return
			}
			go func() {
				finish(deliverTicketStartPrompt(sessionID, modelKey, prompt))
			}()
		})
	}()
}

func frontmatterStatus(markdown string) string {
	value, found, err := frontmatterValue(markdown, "status")
	if err != nil || !found {
		return ""
	}
	return value
}

func (s *appState) cancelWorkbenchPoll() {
	s.work.pollToken++
	s.work.Polling = false
}

func pathMissing(path string) bool {
	_, err := os.Lstat(path)
	return err != nil && os.IsNotExist(err)
}

func ticketWorktreeEqual(left, right *ticketWorktreePath) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return left.Path == right.Path && left.Branch == right.Branch
}

// sessionWorktreeValidation mirrors Tauri's session_worktree_to_record: a
// session located at the Workspace repository root needs no worktree
// validation; any other observed directory must validate as a worktree of the
// same Git repository.
func sessionWorktreeValidation(repository, sessionDirectory string) error {
	canonicalRepository, err := filepath.EvalSymlinks(repository)
	if err != nil {
		return fmt.Errorf("Workspace repository unavailable: %v", err)
	}
	if resolved, err := filepath.EvalSymlinks(sessionDirectory); err == nil && resolved == canonicalRepository {
		return nil
	}
	return validateObservedWorktree(canonicalRepository, sessionDirectory)
}

func validateObservedWorktree(repository, candidatePath string) error {
	path, err := filepath.EvalSymlinks(candidatePath)
	if err != nil {
		return fmt.Errorf("Could not verify observed worktree %s: %v", candidatePath, err)
	}
	same, err := sameGitRepository(repository, path)
	if err != nil {
		return fmt.Errorf("Could not verify observed worktree %s: %v", candidatePath, err)
	}
	if !same {
		return fmt.Errorf("Could not verify observed worktree %s: belongs to a different Git repository", candidatePath)
	}
	root, err := gitText(path, "rev-parse", "--show-toplevel")
	if err != nil {
		return fmt.Errorf("Could not verify observed worktree %s: %v", candidatePath, err)
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return fmt.Errorf("Could not verify observed worktree %s: %v", candidatePath, err)
	}
	if resolvedRoot != path {
		return fmt.Errorf("Could not verify observed worktree %s: is not its Git worktree root", candidatePath)
	}
	return nil
}

// openStandaloneWorkSession attaches one tracked OpenCode session that has no
// ticket or Quick Request owner. The terminal is its only workbench surface.
func (s *appState) openStandaloneWorkSession(window *gui.Window, sessionID, directory, label string) {
	if s.work.Loading {
		return
	}
	if s.work.Active && s.work.Standalone && s.work.SessionID == sessionID && s.work.Error == nil {
		s.showWorkPage = true
		s.work.ActionError = nil
		s.focusActiveWorkTerminal(window)
		window.InvalidateLayout()
		return
	}
	s.leaveChangeReview(window)
	s.leaveQuickRequestPage(window)
	s.quickRequests.historyOpen = false
	s.showRepositories, s.showPullRequests, s.showPorts = false, false, false
	s.cancelWorkbenchPoll()
	if s.work.Active {
		s.closeWorkTerminals()
	}
	s.work.generation++
	s.showWorkPage = true
	s.work.Active = true
	s.work.Standalone = true
	s.work.WorkspaceID = ""
	s.work.WorkspaceName = ""
	s.work.TicketName = ""
	s.work.TicketTitle = label
	s.work.SessionID = sessionID
	s.work.Directory = directory
	s.work.ProjectDirectory = ""
	s.work.Loading = false
	s.work.Polling = false
	s.work.Error = nil
	s.work.HistoryError = nil
	s.work.ActionError = nil
	s.work.ToolError = nil
	s.work.NewSessionBusy = false
	s.work.ActiveTab = "terminal"
	s.work.ActiveToolID = ""
	s.work.ActiveSessionID = sessionID
	s.work.OpenSessions = []workSessionTab{{SessionID: sessionID, Directory: directory, Label: "OpenCode"}}
	s.resetWorkDocs()
	s.resetWorkTicket()
	s.resetChangeReviewState()
	window.InvalidateLayout()
	s.launchOpenCodeTerminalAsync(window, sessionID, directory, nil)
}

func (s *appState) startWork(window *gui.Window, w workspace, filename string, startWork bool) {
	s.startWorkAcknowledged(window, w, filename, startWork, false)
}

func (s *appState) startWorkAcknowledged(window *gui.Window, w workspace, filename string, startWork, acknowledgeWorktree bool) {
	if s.work.Loading {
		return
	}
	// Returning to the same ticket keeps its live terminal, tabs, and session.
	if s.work.Active && s.work.WorkspaceID == w.ID && s.work.TicketName == filename && s.work.Error == nil && s.work.SessionID != "" {
		s.showWorkPage = true
		s.selected = []string{filename}
		s.work.ActionError = nil
		s.focusActiveWorkTerminal(window)
		return
	}
	s.cancelWorkbenchPoll()
	if s.work.Active && (s.work.WorkspaceID != w.ID || s.work.TicketName != filename) {
		s.closeWorkTerminals()
	}
	s.work.generation++
	generation := s.work.generation
	s.showWorkPage = true
	s.selected = []string{filename}
	ticketTitle := filename
	for _, t := range s.tickets {
		if t.Name == filename && t.Title != "" {
			ticketTitle = t.Title
			break
		}
	}
	if s.work.TicketName == filename && s.work.TicketTitle != "" {
		ticketTitle = s.work.TicketTitle
	}
	s.work.Active = true
	s.work.Standalone = false
	s.work.WorkspaceID = w.ID
	s.work.WorkspaceName = w.Name
	s.work.TicketName = filename
	s.work.TicketTitle = ticketTitle
	s.work.SessionID = ""
	s.work.Directory = ""
	s.work.ProjectDirectory = ""
	s.work.Loading = true
	s.work.NewSessionBusy = false
	s.work.Error = nil
	s.work.HistoryError = nil
	s.work.ActionError = nil
	s.work.ToolError = nil
	s.work.ActiveTab = "terminal"
	s.work.ActiveToolID = ""
	s.work.ActiveSessionID = ""
	s.work.OpenSessions = nil
	s.resetWorkDocs()
	s.resetWorkTicket()
	s.resetChangeReviewState()
	dbPath, ticketRoot := s.dataPath, s.ticketRoot
	go func() {
		result, err := openWorkSessionAcknowledged(dbPath, ticketRoot, w, filename, startWork, false, acknowledgeWorktree)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.work.generation != generation {
				return
			}
			current.work.Loading = false
			current.work.SessionID = result.SessionID
			current.work.Directory = result.Directory
			current.work.ProjectDirectory = result.ProjectDirectory
			if result.WorkspaceName != "" {
				current.work.WorkspaceName = result.WorkspaceName
			}
			if result.TicketTitle != "" {
				current.work.TicketTitle = result.TicketTitle
			}
			if err != nil {
				var warning *worktreeWarningError
				if errors.As(err, &warning) {
					current.work.Error = nil
					current.work.Active = false
					current.work.Loading = false
					current.showWorkPage = false
					current.openWorktreeWarning(window, w, filename, startWork, warning.message)
					return
				}
			}
			current.work.Error = err
			if err != nil {
				return
			}
			sessionID := result.SessionID
			if sessionID != "" {
				tab := workSessionTab{SessionID: sessionID, Directory: result.Directory, Label: "OpenCode"}
				current.work.OpenSessions = append(current.work.OpenSessions, tab)
				current.work.ActiveSessionID = sessionID
				current.launchOpenCodeTerminalAsync(window, sessionID, result.Directory, func(win *gui.Window, launchErr error) {
					cur := gui.State[appState](win)
					if cur.work.generation != generation || cur.work.SessionID != sessionID {
						return
					}
					if launchErr != nil {
						cur.work.Error = fmt.Errorf("Could not start terminal: %v", launchErr)
						return
					}
					if result.StartPrompt == "" {
						return
					}
					entry := cur.terminals[sessionID]
					if entry == nil || entry.Term == nil {
						cur.work.ActionError = fmt.Errorf("Ticket work session %s is open, but no terminal is attached for the starting prompt.", sessionID)
						return
					}
					cur.deliverStartWorkPrompt(win, generation, sessionID, result.ModelKey, result.StartPrompt, entry.Term.Alive)
				})
			}
			current.loadWorkTicket(window, generation, filename, w)
			current.loadWorkDocs(window, generation, result.ProjectDirectory, w)
			current.refreshWorkbench(window, generation)
			if current.work.ActiveTab == "changeReview" {
				current.startChangeReviewVisit(window)
			}
		})
	}()
}

func (s *appState) closeWorkTerminals() {
	for _, tab := range s.work.OpenSessions {
		s.closeOpenCodeTerminal(tab.SessionID)
	}
	s.closeWorkToolTerminals()
	s.work.OpenSessions = nil
	s.work.ActiveSessionID = ""
	s.work.ActiveToolID = ""
}

// clearTicketSessionBinding removes only the work_session_id binding; the
// OpenCode conversation is untouched and can still be found by session id.
func clearTicketSessionBinding(dbPath, ticketRoot string, w workspace, filename, sessionID string) error {
	ws, ok := findWorkspace([]workspace{w}, w.ID)
	if !ok {
		return errors.New("Workspace not found")
	}
	if ws.Slug == "" || ws.Slug == "." || ws.Slug == ".." || strings.ContainsAny(ws.Slug, `/\\`) {
		return errors.New("invalid Workspace ticket location")
	}
	directory := filepath.Join(ticketRoot, ws.Slug)
	ticketPath, err := canonicalTicket(directory, filename)
	if err != nil {
		return err
	}
	currentBytes, err := os.ReadFile(ticketPath)
	if err != nil {
		return fmt.Errorf("Could not read ticket: %v", err)
	}
	current := string(currentBytes)
	bound, err := ticketSessionID(current)
	if err != nil {
		return err
	}
	if bound != sessionID {
		return fmt.Errorf("Ticket is bound to a different session than %s; no change was made.", truncatedID(sessionID))
	}
	updated, err := recordTicketSession(current, nil)
	if err != nil {
		return err
	}
	if updated == current {
		return nil
	}
	_, err = replaceTicketMarkdown(ticketPath, current, updated)
	return err
}

func (s *appState) closeTicketSessionTab(window *gui.Window, sessionID string) {
	if sessionID == "" {
		return
	}
	s.work.ActionError = nil
	wasBound := s.work.SessionID == sessionID
	if wasBound && s.work.Standalone {
		s.work.SessionID = ""
	} else if wasBound {
		ws, ok := findWorkspace(s.workspaces, s.work.WorkspaceID)
		if !ok {
			s.work.ActionError = errors.New("Workspace not found")
			return
		}
		if err := clearTicketSessionBinding(s.dataPath, s.ticketRoot, ws, s.work.TicketName, sessionID); err != nil {
			s.work.ActionError = fmt.Errorf("Could not clear ticket session binding: %v", err)
			s.refreshTickets(window)
			return
		}
		s.work.SessionID = ""
		s.refreshTickets(window)
	}
	s.closeOpenCodeTerminal(sessionID)
	tabs := s.work.OpenSessions[:0]
	for _, tab := range s.work.OpenSessions {
		if tab.SessionID != sessionID {
			tabs = append(tabs, tab)
		}
	}
	s.work.OpenSessions = tabs
	// Closing an inactive tab changes only that tab. Closing the selected
	// session falls back to another open session without disturbing Docs or
	// an active tool terminal.
	if s.work.ActiveSessionID == sessionID {
		s.work.ActiveSessionID = ""
		if len(s.work.OpenSessions) > 0 {
			s.work.ActiveSessionID = s.work.OpenSessions[0].SessionID
		}
	}
	if s.work.Standalone && len(s.work.OpenSessions) == 0 {
		s.closeWorkbench()
		window.InvalidateLayout()
		return
	}
	s.focusActiveWorkTerminal(window)
	window.InvalidateLayout()
}

func (s *appState) newTicketSession(window *gui.Window) {
	if s.work.NewSessionBusy || s.work.Loading || s.work.Standalone {
		return
	}
	ws, ok := findWorkspace(s.workspaces, s.work.WorkspaceID)
	if !ok || s.work.TicketName == "" {
		s.work.ActionError = errors.New("Workspace not found")
		return
	}
	s.work.NewSessionBusy = true
	s.work.ActionError = nil
	generation := s.work.generation
	oldSession := s.work.SessionID
	filename := s.work.TicketName
	dbPath, ticketRoot := s.dataPath, s.ticketRoot
	go func() {
		result, err := openWorkSession(dbPath, ticketRoot, ws, filename, false, true)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.work.generation != generation {
				return
			}
			current.work.NewSessionBusy = false
			if err != nil {
				current.work.ActionError = fmt.Errorf("Could not create a new session: %v", err)
				return
			}
			current.work.Directory = result.Directory
			if result.ProjectDirectory != "" {
				current.work.ProjectDirectory = result.ProjectDirectory
			}
			// Cancel any history poll for the previous session before binding
			// the replacement, then start a fresh poll for the new session.
			current.cancelWorkbenchPoll()
			current.leaveChangeReview(window)
			current.work.SessionID = result.SessionID
			tab := workSessionTab{SessionID: result.SessionID, Directory: result.Directory, Label: "OpenCode"}
			current.work.OpenSessions = append(current.work.OpenSessions, tab)
			current.work.ActiveSessionID = result.SessionID
			current.work.ActiveTab = "terminal"
			current.work.ActiveToolID = ""
			current.work.HistoryError = nil
			current.refreshWorkbench(window, current.work.generation)
			newSessionID := result.SessionID
			current.launchOpenCodeTerminalAsync(window, newSessionID, result.Directory, func(win *gui.Window, launchErr error) {
				cur := gui.State[appState](win)
				if cur.work.generation != generation || cur.work.SessionID != newSessionID {
					return
				}
				if launchErr != nil {
					cur.work.ActionError = fmt.Errorf("New session was bound, but its terminal could not start: %v", launchErr)
					return
				}
				if oldSession != "" && oldSession != newSessionID {
					cur.closeOpenCodeTerminal(oldSession)
					tabs := cur.work.OpenSessions[:0]
					for _, item := range cur.work.OpenSessions {
						if item.SessionID != oldSession {
							tabs = append(tabs, item)
						}
					}
					cur.work.OpenSessions = tabs
				}
			})
		})
	}()
}

func (s *appState) restartWorkTerminal(window *gui.Window, sessionID, directory string) {
	s.work.ActionError = nil
	err := s.restartOpenCodeTerminalAsync(window, sessionID, directory, func(win *gui.Window, launchErr error) {
		cur := gui.State[appState](win)
		if cur.work.SessionID != sessionID {
			return
		}
		if launchErr != nil {
			cur.work.ActionError = fmt.Errorf("Could not restart terminal: %v", launchErr)
		}
	})
	if err != nil {
		s.work.ActionError = fmt.Errorf("Could not restart terminal: %v", err)
	}
	window.InvalidateLayout()
}

func (s *appState) refreshWorkbench(window *gui.Window, generation uint64) {
	sessionID := s.work.SessionID
	if sessionID == "" || s.work.Polling {
		return
	}
	s.cancelWorkbenchPoll()
	token := s.work.pollToken
	s.work.Polling = true
	go func() {
		var finalErr error
		client, err := newOpenCodeClient()
		if err != nil {
			finalErr = err
		} else {
			_, finalErr = client.history(sessionID, "desc", 200)
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.work.generation != generation || current.work.SessionID != sessionID || current.work.pollToken != token {
				return
			}
			current.work.Polling = false
			if finalErr != nil {
				current.work.HistoryError = fmt.Errorf("Could not load session history: %v", finalErr)
				return
			}
			current.work.HistoryError = nil
		})
	}()
}

func (s *appState) closeWorkbench() {
	s.cancelWorkbenchPoll()
	s.closeWorkTerminals()
	s.resetChangeReviewState()
	s.showWorkPage = false
	generation, pollToken := s.work.generation+1, s.work.pollToken
	s.work = workbenchState{generation: generation, pollToken: pollToken}
}

func (s *appState) openWorktreeWarning(window *gui.Window, w workspace, filename string, startWork bool, message string) {
	s.worktreeWarning.generation++
	s.worktreeWarning = worktreeWarningState{
		open: true, workspace: w, filename: filename, startWork: startWork,
		message: message, generation: s.worktreeWarning.generation,
	}
	openAppModal(window, appModalOptions{
		ID: "worktree-warning-modal", Width: 560, Height: 0,
		OnCancel: func(window *gui.Window) { gui.State[appState](window).closeWorktreeWarning(window) },
	}, worktreeWarningModalConfig)
}

func (s *appState) closeWorktreeWarning(window *gui.Window) {
	if s.worktreeWarning.busy {
		return
	}
	s.worktreeWarning.open = false
	if window != nil {
		window.DialogDismiss()
		window.InvalidateLayout()
	}
}

func (s *appState) continueWorktreeWarning(window *gui.Window) {
	p := &s.worktreeWarning
	if !p.open || p.busy {
		return
	}
	w, filename, startWork := p.workspace, p.filename, p.startWork
	p.busy = true
	window.InvalidateLayout()
	// Close the warning before the acknowledged retry opens its own work state.
	s.worktreeWarning.open = false
	window.DialogDismiss()
	s.startWorkAcknowledged(window, w, filename, startWork, true)
}

func worktreeWarningModalConfig(window *gui.Window) appModalConfig {
	s := gui.State[appState](window)
	p := &s.worktreeWarning
	cfg := appModalConfig{ID: "worktree-warning-modal", Title: "Ticket worktree could not be verified", CloseDisabled: p.busy}
	cfg.OnClose = func(ctx gui.EventCtx) { gui.State[appState](ctx.Window).closeWorktreeWarning(ctx.Window) }
	cfg.Body = []gui.View{
		gui.Text(gui.TextCfg{
			ID: "worktree-warning-message", Text: p.message, TextStyle: gui.CurrentTheme().TextStyleError,
			Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true,
		}),
		gui.Text(gui.TextCfg{
			ID: "worktree-warning-note", TextStyle: gui.CurrentTheme().TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Text: "Continue opens the session without rewriting the recorded worktree metadata. Cancel leaves the ticket unchanged.",
		}),
	}
	cfg.Footer = modalFooterLayout(
		[]gui.View{gui.Button(gui.ButtonCfg{ID: "worktree-warning-cancel", Label: "Cancel", Variant: gui.ButtonGhost, Padding: gui.NewPadding(3, 8, 3, 8), Disabled: p.busy, OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).closeWorktreeWarning(ctx.Window)
			ctx.Consume()
		}})},
		[]gui.View{gui.Button(gui.ButtonCfg{ID: "worktree-warning-continue", Label: "Continue", Variant: gui.ButtonPrimary, Padding: gui.NewPadding(3, 8, 3, 8), Disabled: p.busy, Loading: p.busy, OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).continueWorktreeWarning(ctx.Window)
			ctx.Consume()
		}})},
	)
	return cfg
}
