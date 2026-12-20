package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

type workMessage struct {
	Role string
	Text string
}

type workbenchSnapshot struct {
	Messages    []workMessage
	Finished    bool
	Permissions int
	Forms       int
}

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
	Status           string
	ActiveTab        string
	ActiveToolID     string
	NewSessionBusy   bool
	ToolError        error
	Messages         []workMessage
	OpenSessions     []workSessionTab
	ActiveSessionID  string
	generation       uint64
	pollToken        uint64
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

// openWorkSession binds or resumes the ticket's exact OpenCode session.
func openWorkSession(dbPath, ticketRoot string, w workspace, filename string, startWork, forceNew bool) (workResult, error) {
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
	projectDirectory, worktreeErr := resolveTicketDirectory(repository, worktree)
	if worktreeErr == nil {
		result.ProjectDirectory = projectDirectory
	} else if worktree != nil {
		// A recorded worktree must be valid; never silently point Tools/Docs
		// at the Workspace checkout when the ticket names a broken worktree.
		return result, fmt.Errorf("Recorded ticket worktree could not be verified: %v Check the worktree, then use Work to retry.", worktreeErr)
	} else {
		// No worktree recorded: use the verified Workspace checkout.
		result.ProjectDirectory = repository
	}
	client, err := newOpenCodeClient()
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
	created := false
	modelKey := ""
	sessionDirectory := ""
	if forceNew || activeID == "" {
		if worktreeErr != nil {
			return result, fmt.Errorf("Work did not start because the ticket worktree could not be resolved: %v Check the worktree, then use Work to retry.", worktreeErr)
		}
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
		sessionDirectory, err = client.sessionDirectory(activeID)
		if err != nil {
			return result, fmt.Errorf("Could not determine directory for session %s: %v", truncatedID(activeID), err)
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
	if id, err := ticketSessionID(current); err != nil || id != recorded || frontmatterStatus(current) == "cancelled" {
		return result, fmt.Errorf("Ticket session or state changed while opening session %s; no ticket content was overwritten.", activeID)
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
				current.work.Status = "Starting prompt was not delivered."
				return
			}
			current.work.ActionError = nil
			current.work.Status = "Work started."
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

func (s *appState) startWork(window *gui.Window, w workspace, filename string, startWork bool) {
	if s.work.Loading {
		return
	}
	// Returning to the same ticket keeps its live terminal, tabs, and session.
	if s.work.Active && s.work.WorkspaceID == w.ID && s.work.TicketName == filename && s.work.Error == nil && s.work.SessionID != "" {
		s.showWorkPage = true
		s.selected = []string{filename}
		s.work.ActionError = nil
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
	s.work.Status = "Opening ticket session…"
	s.work.Messages = nil
	s.work.ActiveTab = "terminal"
	s.work.ActiveToolID = ""
	s.work.ActiveSessionID = ""
	s.work.OpenSessions = nil
	s.resetWorkDocs()
	s.resetWorkTicket()
	dbPath, ticketRoot := s.dataPath, s.ticketRoot
	go func() {
		result, err := openWorkSession(dbPath, ticketRoot, w, filename, startWork, false)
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
			current.work.Error = err
			if err != nil {
				current.work.Status = "Work could not start."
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
						cur.work.Status = "Terminal could not start."
						return
					}
					if result.StartPrompt == "" {
						cur.work.Status = "Session ready."
						return
					}
					entry := cur.terminals[sessionID]
					if entry == nil || entry.Term == nil {
						cur.work.ActionError = fmt.Errorf("Ticket work session %s is open, but no terminal is attached for the starting prompt.", sessionID)
						cur.work.Status = "Starting prompt was not delivered."
						return
					}
					cur.work.Status = "Starting work…"
					cur.deliverStartWorkPrompt(win, generation, sessionID, result.ModelKey, result.StartPrompt, entry.Term.Alive)
				})
			}
			if result.StartPrompt != "" {
				current.work.Status = "Attaching terminal…"
			} else {
				current.work.Status = "Session ready."
			}
			current.loadWorkTicket(window, generation, filename, w)
			current.loadWorkDocs(window, generation, result.ProjectDirectory, w)
			current.refreshWorkbench(window, generation)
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
	if wasBound {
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
	window.InvalidateLayout()
}

func (s *appState) newTicketSession(window *gui.Window) {
	if s.work.NewSessionBusy || s.work.Loading {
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
			current.work.SessionID = result.SessionID
			tab := workSessionTab{SessionID: result.SessionID, Directory: result.Directory, Label: "OpenCode"}
			current.work.OpenSessions = append(current.work.OpenSessions, tab)
			current.work.ActiveSessionID = result.SessionID
			current.work.ActiveTab = "terminal"
			current.work.ActiveToolID = ""
			current.work.Status = "Attaching terminal…"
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
					cur.work.Status = "Terminal could not start."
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
				cur.work.Status = "New session ready."
			})
		})
	}()
}

func (s *appState) restartWorkTerminal(window *gui.Window, sessionID, directory string) {
	s.work.ActionError = nil
	s.work.Status = "Attaching terminal…"
	err := s.restartOpenCodeTerminalAsync(window, sessionID, directory, func(win *gui.Window, launchErr error) {
		cur := gui.State[appState](win)
		if cur.work.SessionID != sessionID {
			return
		}
		if launchErr != nil {
			cur.work.ActionError = fmt.Errorf("Could not restart terminal: %v", launchErr)
			cur.work.Status = "Terminal could not start."
			return
		}
		cur.work.Status = "Session ready."
	})
	if err != nil {
		s.work.ActionError = fmt.Errorf("Could not restart terminal: %v", err)
		s.work.Status = "Terminal could not start."
	}
	window.InvalidateLayout()
}

func parseHistoryMessages(data []any) ([]workMessage, bool) {
	var messages []workMessage
	finished := false
	for _, raw := range data {
		entry, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		kind, _ := entry["type"].(string)
		switch kind {
		case "user":
			text, _ := entry["text"].(string)
			if strings.TrimSpace(text) != "" {
				messages = append(messages, workMessage{Role: "User", Text: text})
				finished = false
			}
		case "assistant":
			var builder strings.Builder
			if content, ok := entry["content"].([]any); ok {
				for _, rawPart := range content {
					part, ok := rawPart.(map[string]any)
					if !ok {
						continue
					}
					if part["type"] == "text" {
						if text, ok := part["text"].(string); ok {
							builder.WriteString(text)
						}
					}
				}
			}
			if builder.Len() > 0 || entry["finish"] != nil {
				role := "OpenCode"
				messages = append(messages, workMessage{Role: role, Text: builder.String()})
			}
			if finish, _ := entry["finish"].(string); finish != "" && finish != "tool-calls" {
				finished = true
			} else {
				finished = false
			}
		}
	}
	return messages, finished
}

func fetchWorkbenchSnapshot(client *openCodeClient, sessionID string) (workbenchSnapshot, error) {
	var snapshot workbenchSnapshot
	history, err := client.history(sessionID, "desc", 200)
	if err != nil {
		return snapshot, err
	}
	data := append([]any(nil), history.Data...)
	for left, right := 0, len(data)-1; left < right; left, right = left+1, right-1 {
		data[left], data[right] = data[right], data[left]
	}
	snapshot.Messages, snapshot.Finished = parseHistoryMessages(data)
	permissions, err := client.permissions(sessionID)
	if err != nil {
		return snapshot, err
	}
	forms, err := client.forms(sessionID)
	if err != nil {
		return snapshot, err
	}
	snapshot.Permissions, snapshot.Forms = len(permissions), len(forms)
	return snapshot, nil
}

func (s *appState) refreshWorkbench(window *gui.Window, generation uint64) {
	sessionID := s.work.SessionID
	if sessionID == "" || s.work.Polling {
		return
	}
	s.cancelWorkbenchPoll()
	token := s.work.pollToken
	s.work.Polling = true
	s.work.Status = "Loading session history…"
	go func() {
		var snapshot workbenchSnapshot
		var finalErr error
		client, err := newOpenCodeClient()
		if err != nil {
			finalErr = err
		} else {
			snapshot, finalErr = fetchWorkbenchSnapshot(client, sessionID)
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
				current.work.Status = "Session history unavailable."
				return
			}
			current.work.Messages = snapshot.Messages
			current.work.HistoryError = nil
			switch {
			case snapshot.Permissions > 0 || snapshot.Forms > 0:
				current.work.Status = "OpenCode is waiting for approval or input in the session."
			case snapshot.Finished:
				current.work.Status = "Session idle."
			case len(snapshot.Messages) == 0:
				current.work.Status = "Session has no messages yet."
			default:
				current.work.Status = "OpenCode is working…"
			}
		})
	}()
}

func (s *appState) closeWorkbench() {
	s.cancelWorkbenchPoll()
	s.closeWorkTerminals()
	s.showWorkPage = false
	generation, pollToken := s.work.generation+1, s.work.pollToken
	s.work = workbenchState{generation: generation, pollToken: pollToken}
}
