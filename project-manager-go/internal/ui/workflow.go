package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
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
	// Archived records that the ticket was read from the Workspace archived/
	// directory. Completed marks a done ticket and Cancelled a cancelled one;
	// both can only resume a recorded session (never create a replacement) and
	// keep that binding when their terminal tab closes.
	Archived      bool
	Completed     bool
	Cancelled     bool
	generation    uint64
	scopeRevision uint64
	pollToken     uint64
}

// Test seams for deterministic races between checking a newly created
// session's ticket source, replacing that source, and auto-archive
// reconciliation while the workbench opens.
var (
	ticketSessionBeforeReplace = func() {}
	openWorkSessionForUI       = openWorkSession
)

type workResult struct {
	WorkspaceID      string
	WorkspaceName    string
	TicketName       string
	TicketTitle      string
	SessionID        string
	Directory        string
	ProjectDirectory string
	Created          bool
	Archived         bool
	Completed        bool
	Cancelled        bool
	StartPrompt      string
	ModelKey         string
}

type workSessionOptions struct {
	StartWork bool
	ForceNew  bool
	Archived  bool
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
func openWorkSession(dbPath, ticketRoot string, w workspace, filename string, options workSessionOptions) (workResult, error) {
	client, err := opencode.NewOpenCodeClient()
	if err != nil {
		return workResult{WorkspaceID: w.ID, WorkspaceName: w.Name, TicketName: filename, Archived: options.Archived}, err
	}
	return openWorkSessionWithClient(dbPath, ticketRoot, w, filename, options, client)
}

func openWorkSessionWithClient(dbPath, ticketRoot string, w workspace, filename string, options workSessionOptions, client *opencode.OpenCodeClient) (workResult, error) {
	result := workResult{WorkspaceID: w.ID, WorkspaceName: w.Name, TicketName: filename, Archived: options.Archived}
	ws, repository, err := managementdb.WorkspaceRepositoryBinding(dbPath, w.ID)
	if err != nil {
		return result, err
	}
	result.WorkspaceName = ws.Name
	if !ticketfiles.ValidWorkspaceSlug(ws.Slug) {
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
	ticketPath, err := ticketfiles.WorkspaceTicketPath(ticketRoot, ws.Slug, filename, options.Archived)
	if err != nil {
		return result, err
	}
	originalBytes, err := os.ReadFile(ticketPath)
	if err != nil {
		return result, fmt.Errorf("Could not read ticket: %v", err)
	}
	original := string(originalBytes)
	parsed := ticketfiles.ParseTicket(filename, original)
	result.TicketTitle = parsed.Title
	result.Completed = parsed.Status == "done"
	result.Cancelled = parsed.Status == "cancelled"
	recorded, err := ticketfiles.TicketSessionID(original)
	if err != nil {
		return result, err
	}
	worktree, err := ticketfiles.TicketWorktree(original)
	if err != nil {
		return result, err
	}
	if result.Completed {
		if options.ForceNew {
			return result, errors.New("Completed tickets cannot start a new session; resume the recorded session instead.")
		}
		if recorded == "" {
			return result, errors.New("Completed tickets have no recorded OpenCode session to resume.")
		}
	}
	if result.Cancelled {
		if options.ForceNew {
			return result, errors.New("Cancelled tickets cannot start a new session; resume the recorded session instead.")
		}
		if recorded == "" {
			return result, errors.New("Cancelled tickets have no recorded OpenCode session to resume.")
		}
	}
	var activeID string
	if !options.ForceNew && recorded != "" {
		exists, err := client.SessionExists(recorded)
		if err != nil {
			return result, fmt.Errorf("Could not verify recorded session %s: %v", truncatedID(recorded), err)
		}
		if exists {
			activeID = recorded
		} else if result.Completed || result.Cancelled {
			status := "completed"
			if result.Cancelled {
				status = "cancelled"
			}
			return result, fmt.Errorf("The recorded OpenCode session %s for this %s ticket is no longer available.", truncatedID(recorded), status)
		}
	}
	var retainedSessionDirectory string
	sessionDirectoryKnown := false
	skipSessionWorktreeRecord := false
	if activeID != "" {
		// A retained OpenCode session already has its own persisted working
		// directory. Validate that location before attaching; an unavailable or
		// unverifiable observed worktree resumes at its own recorded directory
		// without blocking the user or rewriting ticket worktree metadata.
		directory, dirErr := client.SessionDirectory(activeID)
		if dirErr != nil {
			skipSessionWorktreeRecord = true
		} else {
			retainedSessionDirectory = directory
			sessionDirectoryKnown = true
			if validationErr := sessionWorktreeValidation(repository, directory); validationErr != nil {
				skipSessionWorktreeRecord = true
			}
		}
	}
	// Resolve the ticket worktree only when the selected session needs its
	// verified checkout. A retained session whose recorded worktree was
	// removed can resume at the verified Workspace root, and an unverifiable
	// observed directory skips worktree resolution without rewriting ticket
	// metadata.
	projectDirectory := repository
	removedWorktree := activeID != "" && worktree != nil && pathMissing(worktree.Path)
	if !removedWorktree && !skipSessionWorktreeRecord {
		resolved, resolveErr := ticketfiles.ResolveTicketDirectory(repository, worktree)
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
		if result.Completed {
			return result, errors.New("Completed tickets cannot start a new session; resume the recorded session instead.")
		}
		if result.Cancelled {
			return result, errors.New("Cancelled tickets cannot start a new session; resume the recorded session instead.")
		}
		model, err := managementdb.ConfiguredDefaultModel(dbPath)
		if err != nil {
			return result, err
		}
		if err := verifyTicketSessionSource(ticketPath, recorded, worktree); err != nil {
			markTerminalFromTicket(&result, ticketPath)
			return result, fmt.Errorf("Ticket changed while opening session: %v No session was created; retry.", err)
		}
		activeID, err = client.CreateSession(ws.Name+": "+parsed.Title, projectDirectory, model, nil)
		if err != nil {
			return result, fmt.Errorf("Could not create ticket session: %v", err)
		}
		sessionDirectory = projectDirectory
		created = true
		modelKey = model.Key()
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
		if created {
			return result, discardCreatedTicketSession(client, ticketPath, activeID, &result, fmt.Errorf("could not read ticket: %v", err))
		}
		return result, fmt.Errorf("Could not read ticket before binding session %s: %v", activeID, err)
	}
	current := string(currentBytes)
	if created {
		if changedErr := ticketSessionSourceChanged(current, recorded, worktree); changedErr != nil {
			return result, discardCreatedTicketSession(client, ticketPath, activeID, &result, changedErr)
		}
	} else {
		currentWorktree, currentWorktreeErr := ticketfiles.TicketWorktree(current)
		if id, err := ticketfiles.TicketSessionID(current); err != nil || id != recorded ||
			currentWorktreeErr != nil || !ticketWorktreeEqual(worktree, currentWorktree) {
			return result, fmt.Errorf("Ticket session or worktree changed while opening session %s; no ticket content was overwritten.", activeID)
		}
	}
	updated, err := ticketfiles.RecordTicketSession(current, &activeID)
	if err != nil {
		if created {
			return result, discardCreatedTicketSession(client, ticketPath, activeID, &result, fmt.Errorf("could not bind session to ticket: %v", err))
		}
		return result, fmt.Errorf("Could not bind session %s to ticket: %v", activeID, err)
	}
	if updated != current {
		if created {
			ticketSessionBeforeReplace()
		}
		if _, err := ticketfiles.ReplaceTicketMarkdown(ticketPath, current, updated); err != nil {
			if created {
				return result, discardCreatedTicketSession(client, ticketPath, activeID, &result, fmt.Errorf("could not bind session to ticket: %v", err))
			}
			return result, fmt.Errorf("Could not bind session %s to ticket: %v", activeID, err)
		}
	}
	if err := managementdb.RecordWorkspaceSession(dbPath, ws.ID, activeID, sessionDirectory, modelKey); err != nil {
		// The ticket binding above retains the exact session for recovery.
		return result, fmt.Errorf("Session %s was bound to the ticket but could not be recorded: %v", activeID, err)
	}
	parsed = ticketfiles.ParseTicket(filename, current)
	instructions := ticketInstructions(parsed.Title, filename, activeID, ticketPath, parsed.Status, ticketDir, result.ProjectDirectory)
	if err := client.AllowTicketDirectory(activeID, ticketDir); err != nil {
		return result, fmt.Errorf("Could not prepare ticket directory access for session %s: %v", activeID, err)
	}
	if err := client.SetInstructionEntry(activeID, "workspace-ticket", instructions); err != nil {
		return result, fmt.Errorf("Could not prepare ticket instructions for session %s: %v", activeID, err)
	}
	if created && options.StartWork {
		// Prompt delivery is deliberately separate: the caller must attach the
		// visible terminal and wait for readiness before setting the model and
		// sending the starting prompt.
		result.StartPrompt = renderStartWorkPrompt(parsed.Title, filename, ticketPath, ticketDir, result.ProjectDirectory, activeID)
		result.ModelKey = modelKey
	}
	return result, nil
}

// ticketSessionSourceChanged reports whether a ticket's session-source fields
// changed while a replacement session was being created. Completed and
// cancelled statuses are rejected so a ticket that finishes mid-open never
// gets a replacement session bound to it.
func ticketSessionSourceChanged(markdown, recorded string, worktree *ticketfiles.TicketWorktreePath) error {
	if status := frontmatterStatus(markdown); status == "done" || status == "cancelled" {
		return fmt.Errorf("ticket status changed to %s", status)
	}
	id, err := ticketfiles.TicketSessionID(markdown)
	if err != nil {
		return fmt.Errorf("could not read ticket session binding: %v", err)
	}
	if id != recorded {
		return errors.New("ticket session binding changed")
	}
	currentWorktree, err := ticketfiles.TicketWorktree(markdown)
	if err != nil {
		return fmt.Errorf("could not read ticket worktree: %v", err)
	}
	if !ticketWorktreeEqual(worktree, currentWorktree) {
		return errors.New("ticket worktree changed")
	}
	return nil
}

func verifyTicketSessionSource(ticketPath, recorded string, worktree *ticketfiles.TicketWorktreePath) error {
	data, err := os.ReadFile(ticketPath)
	if err != nil {
		return fmt.Errorf("could not read ticket: %v", err)
	}
	return ticketSessionSourceChanged(string(data), recorded, worktree)
}

func markTerminalFromTicket(result *workResult, ticketPath string) {
	data, err := os.ReadFile(ticketPath)
	if err != nil {
		return
	}
	switch frontmatterStatus(string(data)) {
	case "done":
		result.Completed = true
	case "cancelled":
		result.Cancelled = true
	}
}

func discardCreatedTicketSession(client *opencode.OpenCodeClient, ticketPath, sessionID string, result *workResult, changedErr error) error {
	markTerminalFromTicket(result, ticketPath)
	deleteErr := client.DeleteSession(sessionID)
	result.SessionID = ""
	result.Created = false
	if deleteErr != nil {
		return fmt.Errorf("Ticket changed while opening session: %v The newly created session %s could not be discarded: %v", changedErr, sessionID, deleteErr)
	}
	return fmt.Errorf("Ticket changed while opening session: %v No session was created; retry.", changedErr)
}

func deliverTicketStartPrompt(sessionID, modelKey, prompt string) error {
	if strings.TrimSpace(prompt) == "" {
		return nil
	}
	model, err := opencode.ModelReferenceFromKey(modelKey)
	if err != nil {
		return err
	}
	client, err := opencode.NewOpenCodeClient()
	if err != nil {
		return err
	}
	if err := client.SetSessionModel(sessionID, model); err != nil {
		return fmt.Errorf("Could not set the starting model: %v", err)
	}
	if err := client.Prompt(sessionID, prompt); err != nil {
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
	value, found, err := ticketfiles.FrontmatterValue(markdown, "status")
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

func ticketScopeExists(ticketRoot string, w workspace, filename string, archived bool) bool {
	_, err := ticketfiles.WorkspaceTicketPath(ticketRoot, w.Slug, filename, archived)
	return err == nil
}

func ticketWorktreeEqual(left, right *ticketfiles.TicketWorktreePath) bool {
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
	same, err := ticketfiles.SameGitRepository(repository, path)
	if err != nil {
		return fmt.Errorf("Could not verify observed worktree %s: %v", candidatePath, err)
	}
	if !same {
		return fmt.Errorf("Could not verify observed worktree %s: belongs to a different Git repository", candidatePath)
	}
	root, err := ticketfiles.GitText(path, "rev-parse", "--show-toplevel")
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
	s.closePullRequestToolTerminal()
	s.leaveChangeReview(window)
	s.leaveQuickRequestPage(window)
	s.showPullRequests = false
	s.showSettings, s.settingsSection = false, ""
	s.showWorkspaces, s.showQuickRequests = false, false
	if s.work.Active && s.work.Standalone && s.work.SessionID == sessionID && s.work.Error == nil {
		s.workspaceTerminal.Visible = false
		s.showWorkPage = true
		s.resetTicketWorkSidebarForTab()
		s.work.ActionError = nil
		s.focusActiveWorkTerminal(window)
		window.InvalidateLayout()
		return
	}
	s.workspaceTerminal.Visible = false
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
	s.setTicketWorkActiveTab("terminal")
	s.work.ActiveToolID = ""
	s.work.ActiveSessionID = sessionID
	s.work.OpenSessions = []workSessionTab{{SessionID: sessionID, Directory: directory, Label: "OpenCode"}}
	s.resetWorkDocs()
	s.resetWorkTicket()
	s.resetChangeReviewState()
	window.InvalidateLayout()
	s.launchOpenCodeTerminalAsync(window, sessionID, directory, nil)
}

func (s *appState) startWork(window *gui.Window, w workspace, filename string, options workSessionOptions) {
	if s.work.Loading {
		return
	}
	// Returning to the same ticket keeps its live terminal, tabs, and session,
	// even when a stale caller still carries the other storage scope.
	if s.work.Active && s.work.WorkspaceID == w.ID && s.work.TicketName == filename && s.work.Error == nil && s.work.SessionID != "" {
		s.workspaceTerminal.Visible = false
		s.showWorkPage = true
		s.resetTicketWorkSidebarForTab()
		s.selected = []string{filename}
		s.work.ActionError = nil
		scope := options.Archived
		if scope != s.work.Archived && ticketScopeExists(s.ticketRoot, w, filename, s.work.Archived) &&
			!ticketScopeExists(s.ticketRoot, w, filename, scope) {
			// Prefer the already-open scope when auto-archive moved the file
			// underneath the workbench and a stale active row was clicked.
			scope = s.work.Archived
		}
		s.work.Archived = scope
		s.loadWorkTicket(window, s.work.generation, filename, w, scope)
		s.focusActiveWorkTerminal(window)
		return
	}
	if s.workspaceTerminal.WorkspaceID != "" && s.workspaceTerminal.WorkspaceID != w.ID {
		s.closeWorkspaceToolTerminals()
	} else if s.workspaceTerminal.WorkspaceID == w.ID {
		// Opening the ticket workbench hides the Workspace terminal page without
		// stopping its shells; Tools → Open in terminal reopens it later.
		s.workspaceTerminal.Visible = false
	}
	s.cancelWorkbenchPoll()
	sameTicket := s.work.Active && s.work.WorkspaceID == w.ID && s.work.TicketName == filename
	previousCompleted, previousCancelled := false, false
	if sameTicket {
		previousCompleted, previousCancelled = s.work.Completed, s.work.Cancelled
	}
	if s.work.Active {
		s.closeWorkTerminals()
	}
	s.work.generation++
	generation := s.work.generation
	scopeRevision := s.work.scopeRevision
	s.showWorkPage = true
	s.selected = []string{filename}
	ticketTitle := filename
	completed := previousCompleted
	cancelled := previousCancelled
	for _, t := range s.tickets {
		if t.Name == filename {
			if t.Title != "" {
				ticketTitle = t.Title
			}
			completed = t.Status == "done"
			cancelled = t.Status == "cancelled"
			break
		}
	}
	if ticketTitle == filename {
		// Cross-Workspace ticket navigation opens work before the Workspace
		// ticket list finishes loading; reuse the sidebar's known title until
		// the work session result resolves the full ticket.
		for _, entry := range s.recent.entries {
			if entry.Workspace.ID == w.ID && entry.Ticket.Name == filename && entry.Ticket.Title != "" {
				ticketTitle = entry.Ticket.Title
				break
			}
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
	s.work.Archived = options.Archived
	s.work.Completed = completed
	s.work.Cancelled = cancelled
	s.work.SessionID = ""
	s.work.Directory = ""
	s.work.ProjectDirectory = ""
	s.work.Loading = true
	s.work.NewSessionBusy = false
	s.work.Error = nil
	s.work.HistoryError = nil
	s.work.ActionError = nil
	s.work.ToolError = nil
	s.setTicketWorkActiveTab("terminal")
	s.work.ActiveToolID = ""
	s.work.ActiveSessionID = ""
	s.work.OpenSessions = nil
	s.resetWorkDocs()
	s.resetWorkTicket()
	s.resetChangeReviewState()
	dbPath, ticketRoot := s.dataPath, s.ticketRoot
	go func() {
		result, err := openWorkSessionForUI(dbPath, ticketRoot, w, filename, options)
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
			if current.work.scopeRevision != scopeRevision {
				// Auto-archive reconciled this open ticket while it was loading;
				// keep the reconciled archived/terminal state.
				current.work.Archived = current.work.Archived || result.Archived
				current.work.Completed = current.work.Completed || result.Completed
				current.work.Cancelled = current.work.Cancelled || result.Cancelled
			} else {
				current.work.Archived = result.Archived
				if err == nil {
					current.work.Completed = result.Completed
					current.work.Cancelled = result.Cancelled
				} else if result.Completed {
					current.work.Completed = true
				} else if result.Cancelled {
					current.work.Cancelled = true
				}
			}
			if result.WorkspaceName != "" {
				current.work.WorkspaceName = result.WorkspaceName
			}
			if result.TicketTitle != "" {
				current.work.TicketTitle = result.TicketTitle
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
			current.loadWorkTicket(window, generation, filename, w, current.work.Archived)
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
	// Ticket-owned tool terminals persist across ticket/page navigation and
	// are cleaned up by Workspace switch/delete, ticket cancel/restore, tab
	// close, natural exit, or app shutdown.
	s.closeUntaggedWorkToolTerminals()
	s.work.OpenSessions = nil
	s.work.ActiveSessionID = ""
	s.work.ActiveToolID = ""
}

// clearTicketSessionBinding removes only the work_session_id binding; the
// OpenCode conversation is untouched and can still be found by session id.
func clearTicketSessionBinding(dbPath, ticketRoot string, w workspace, filename, sessionID string, options workSessionOptions) error {
	ws, ok := findWorkspace([]workspace{w}, w.ID)
	if !ok {
		return errors.New("Workspace not found")
	}
	ticketPath, err := ticketfiles.WorkspaceTicketPath(ticketRoot, ws.Slug, filename, options.Archived)
	if err != nil {
		return err
	}
	currentBytes, err := os.ReadFile(ticketPath)
	if err != nil {
		return fmt.Errorf("Could not read ticket: %v", err)
	}
	current := string(currentBytes)
	bound, err := ticketfiles.TicketSessionID(current)
	if err != nil {
		return err
	}
	if bound == "" {
		return nil
	}
	if bound != sessionID {
		return fmt.Errorf("Ticket is bound to a different session than %s; no change was made.", truncatedID(sessionID))
	}
	updated, err := ticketfiles.RecordTicketSession(current, nil)
	if err != nil {
		return err
	}
	if updated == current {
		return nil
	}
	_, err = ticketfiles.ReplaceTicketMarkdown(ticketPath, current, updated)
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
		if s.work.Completed || s.work.Cancelled {
			// A done or cancelled ticket keeps its recorded session binding so
			// its conversation can be resumed again after the terminal closes.
			s.work.SessionID = ""
			s.refreshTickets(window)
		} else {
			options := workSessionOptions{Archived: s.work.Archived}
			if err := clearTicketSessionBinding(s.dataPath, s.ticketRoot, ws, s.work.TicketName, sessionID, options); err != nil {
				s.work.ActionError = fmt.Errorf("Could not clear ticket session binding: %v", err)
				s.refreshTickets(window)
				return
			}
			s.work.SessionID = ""
			s.refreshTickets(window)
		}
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
	if s.work.Completed {
		s.work.ActionError = errors.New("Completed tickets cannot start a new session; resume the recorded session instead.")
		window.InvalidateLayout()
		return
	}
	if s.work.Cancelled {
		s.work.ActionError = errors.New("Cancelled tickets cannot start a new session; resume the recorded session instead.")
		window.InvalidateLayout()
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
	archived := s.work.Archived
	go func() {
		result, err := openWorkSessionForUI(dbPath, ticketRoot, ws, filename, workSessionOptions{ForceNew: true, Archived: archived})
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if current.work.generation != generation {
				return
			}
			current.work.NewSessionBusy = false
			if err != nil {
				if result.Completed {
					current.work.Completed = true
				}
				if result.Cancelled {
					current.work.Cancelled = true
				}
				if result.Archived {
					current.work.Archived = true
				}
				current.work.ActionError = fmt.Errorf("Could not create a new session: %v", err)
				return
			}
			current.work.Archived = result.Archived
			current.work.Completed = result.Completed
			current.work.Cancelled = result.Cancelled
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
			current.setTicketWorkActiveTab("terminal")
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
		client, err := opencode.NewOpenCodeClient()
		if err != nil {
			finalErr = err
		} else {
			_, finalErr = client.History(sessionID, "desc", 200)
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
	s.ticketWorkSidebarManual = false
	s.ticketWorkSidebarExpanded = false
	generation, pollToken := s.work.generation+1, s.work.pollToken
	s.work = workbenchState{generation: generation, pollToken: pollToken}
}
