package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	app "github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	repoops "github.com/derekhawker/project-mgr/project-manager-go/internal/repositories"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

type workspacePickerEntry struct {
	Workspace   workspace
	CompletedAt int64
}

type workspacePickerState struct {
	open          bool
	mode          string // ticket, multiple_tickets
	generation    uint64
	query         string
	loading       bool
	loaded        bool
	err           error
	recent        []workspacePickerEntry
	other         []workspacePickerEntry
	selectedIndex int
	focusPending  bool
}

type newWorkState struct {
	open       bool
	mode       string // quick_request, workspace
	step       string // capture, review
	generation uint64
	busy       bool
	error      error
	// Quick Request
	prompt           string
	directory        string
	defaultDirectory string
	directoryTouched bool
	summary          string
	suggested        string
	original         string
	promptChoice     string
	modelKey         string
	repositoryID     string
	recovery         *quickRequestRecord
	recoveryBusy     bool
	recoveryError    error
	focusTarget      string
	// Workspace
	repositories         []repository
	catalogLoading       bool
	repoChoice           string
	repositoryURL        string
	workspaceName        string
	suggestedName        string
	workspaceDescription string
	workspaceError       error
	workspaceBusy        bool
}

const emptyWorkspaceChoice = "__create_empty_repository__"

func (s *appState) resetNewWorkState() {
	generation := s.newWork.generation + 1
	old := s.newWork
	// If a saved Quick Request was never revealed, close its terminal when the
	// modal closes; the saved record remains available in Quick Requests.
	if old.recovery != nil && s.activeQuickRequestID != old.recovery.TaskID && old.recovery.SessionID != "" {
		s.closeOpenCodeTerminal(old.recovery.SessionID)
	}
	s.newWork = newWorkState{generation: generation}
}

// newWorkCloseBlocked reports whether the modal cannot be abandoned now.
// Proposal generation is cancellable; exclusive workspace creation, Quick
// Request submission, and unresolved recovery stay blocked.
func (s *appState) newWorkCloseBlocked() bool {
	p := &s.newWork
	if p.recoveryBusy || p.workspaceBusy || p.recovery != nil {
		return true
	}
	return p.busy && !(p.mode == "quick_request" && p.step == "capture")
}

func (s *appState) closeNewWorkDialog(window *gui.Window) {
	if s.newWorkCloseBlocked() {
		return
	}
	s.resetNewWorkState()
	if window != nil {
		window.DialogDismiss()
		window.InvalidateLayout()
	}
}

func (s *appState) openNewWorkQuickRequest(window *gui.Window) {
	s.resetNewWorkState()
	current := &s.newWork
	current.generation++
	generation := current.generation
	current.open = true
	current.mode = "quick_request"
	current.step = "capture"
	current.promptChoice = "suggested"
	current.focusTarget = "new-work-prompt"
	dbPath := s.dataPath
	if s.model.loaded && s.model.current != "" {
		current.modelKey = s.model.current
	}
	go func() {
		defaultDir, dirErr := quickRequestResolveDirectory(dbPath, "")
		model, modelErr := managementdb.ConfiguredDefaultModel(dbPath)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			st := gui.State[appState](window)
			if !st.newWork.open || st.newWork.generation != generation || st.newWork.mode != "quick_request" {
				return
			}
			if dirErr == nil {
				st.newWork.defaultDirectory = defaultDir
				if !st.newWork.directoryTouched && st.newWork.directory == "" {
					st.newWork.directory = defaultDir
				}
			} else if st.newWork.error == nil {
				st.newWork.error = fmt.Errorf("Could not resolve Quick Request directory: %v", dirErr)
			}
			if modelErr == nil && st.newWork.modelKey == "" {
				st.newWork.modelKey = model.Key()
			}
		})
	}()
	openInputModal(window, appModalOptions{
		ID: "new-work-modal", Size: appModalSizeLarge,
		OnCancel: func(window *gui.Window) {
			gui.State[appState](window).closeNewWorkDialog(window)
		},
	}, newWorkModalConfig)
}

func (s *appState) openNewWorkWorkspace(window *gui.Window) {
	s.resetNewWorkState()
	current := &s.newWork
	current.generation++
	generation := current.generation
	current.open = true
	current.mode = "workspace"
	current.step = "workspace"
	current.catalogLoading = true
	current.focusTarget = "workspace-repository-select"
	dbPath := s.dataPath
	if s.repositoryState.hasSnapshot {
		current.repositories = append([]repository(nil), s.repositoryState.repositories...)
		current.catalogLoading = false
	}
	go func() {
		repos, err := readRepositories(dbPath)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			st := gui.State[appState](window)
			if !st.newWork.open || st.newWork.generation != generation || st.newWork.mode != "workspace" {
				return
			}
			st.newWork.catalogLoading = false
			if err != nil {
				st.newWork.workspaceError = fmt.Errorf("Could not load repository catalog: %v", err)
				return
			}
			st.newWork.repositories = repos
		})
	}()
	openInputModal(window, appModalOptions{
		ID: "new-work-modal", Size: appModalSizeLarge,
		OnCancel: func(window *gui.Window) {
			s := gui.State[appState](window)
			s.closeNewWorkDialog(window)
		},
	}, newWorkModalConfig)
}

func (s *appState) chooseNewWorkDirectory(window *gui.Window) {
	startDir := s.newWork.directory
	if startDir != "" {
		if info, err := os.Stat(startDir); err != nil || !info.IsDir() {
			startDir = ""
		}
	}
	window.NativeFolderDialog(gui.NativeFolderDialogCfg{
		Title: "Choose working directory", StartDir: startDir,
		OnDone: func(result gui.NativeDialogResult, window *gui.Window) {
			if result.Status == gui.DialogCancel {
				return
			}
			window.QueueCommand(func(window *gui.Window) {
				defer window.InvalidateLayout()
				st := gui.State[appState](window)
				if !st.newWork.open {
					return
				}
				if result.Status == gui.DialogError {
					message := result.ErrorMessage
					if message == "" {
						message = result.ErrorCode
					}
					st.newWork.error = fmt.Errorf("folder picker failed: %s", message)
					return
				}
				paths := result.PathStrings()
				if len(paths) == 0 {
					return
				}
				st.newWork.directory = paths[0]
				st.newWork.directoryTouched = true
				st.newWork.repositoryID = ""
				st.newWork.error = nil
			})
		},
	})
}

func (s *appState) requestQuickRequestProposal(window *gui.Window) {
	p := &s.newWork
	if p.busy || p.recoveryBusy {
		return
	}
	prompt := strings.TrimSpace(p.prompt)
	if prompt == "" {
		p.error = errors.New("Enter an original prompt first.")
		return
	}
	explicitDirectory := ""
	if p.directoryTouched && strings.TrimSpace(p.directory) != "" {
		explicitDirectory = strings.TrimSpace(p.directory)
	}
	p.generation++
	generation := p.generation
	p.busy = true
	p.error = nil
	dbPath := s.dataPath
	go func() {
		proposal, err := proposeQuickRequest(dbPath, prompt, explicitDirectory, nil)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			st := gui.State[appState](window)
			p := &st.newWork
			if !p.open || p.generation != generation || p.mode != "quick_request" {
				return
			}
			p.busy = false
			if err != nil {
				p.error = fmt.Errorf("Could not prepare a Quick Request proposal: %v", err)
				return
			}
			p.original = prompt
			p.summary = proposal.Summary
			p.suggested = proposal.Suggested
			p.directory = proposal.Directory
			p.repositoryID = proposal.RepositoryID
			p.promptChoice = "suggested"
			p.step = "review"
			p.focusTarget = "quick-request-directory"
			p.error = nil
		})
	}()
}

func (s *appState) confirmQuickRequestCreation(window *gui.Window) {
	p := &s.newWork
	if p.busy || p.recoveryBusy {
		return
	}
	summary := strings.TrimSpace(p.summary)
	if !validQuickRequestSummary(summary) {
		p.error = errors.New("Quick Request title must be shorter than 15 words.")
		return
	}
	if err := app.ValidateSafeName(summary); err != nil {
		p.error = err
		return
	}
	original := p.original
	if strings.TrimSpace(original) == "" {
		original = p.prompt
	}
	selectedPrompt := p.suggested
	if p.promptChoice == "original" {
		selectedPrompt = original
	}
	if strings.TrimSpace(selectedPrompt) == "" {
		p.error = errors.New("Enter a starting prompt first.")
		return
	}
	rawPrompt := p.prompt
	directory := strings.TrimSpace(p.directory)
	if directory == "" || !filepath.IsAbs(directory) {
		p.error = errors.New("Choose an absolute working directory.")
		return
	}
	modelKey := p.modelKey
	if modelKey == "" {
		modelKey = s.model.current
	}
	if modelKey == "" {
		modelKey = managementdb.DefaultModelKey
	}
	p.generation++
	generation := p.generation
	p.busy = true
	p.error = nil
	dbPath := s.dataPath
	defaultDir := p.defaultDirectory
	go func() {
		record, err := func() (quickRequestRecord, error) {
			resolved := directory
			if filepath.Clean(directory) == filepath.Clean(defaultDir) {
				if err := os.MkdirAll(defaultDir, 0o755); err != nil {
					return quickRequestRecord{}, fmt.Errorf("Could not create shared Quick Requests directory: %v", err)
				}
			}
			canonical, err := filepath.EvalSymlinks(resolved)
			if err != nil {
				return quickRequestRecord{}, fmt.Errorf("Could not open working directory: %v", err)
			}
			if !app.IsDir(canonical) {
				return quickRequestRecord{}, errors.New("Working directory must be a directory.")
			}
			model, err := opencode.ModelReferenceFromKey(modelKey)
			if err != nil {
				return quickRequestRecord{}, err
			}
			client, err := opencode.NewOpenCodeClient()
			if err != nil {
				return quickRequestRecord{}, err
			}
			sessionID, err := client.CreateSession(summary, canonical, model, nil)
			if err != nil {
				return quickRequestRecord{}, err
			}
			now := time.Now().UnixMilli()
			return createQuickRequestWithSession(dbPath, quickRequestCreateInput{
				TaskID: newQuickRequestTaskID(now), Prompt: rawPrompt, StartingPrompt: selectedPrompt,
				Summary: summary, Directory: canonical, SessionID: sessionID, ModelKey: model.Key(), Now: now,
			})
		}()
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			st := gui.State[appState](window)
			p := &st.newWork
			if !p.open || p.generation != generation || p.mode != "quick_request" {
				return
			}
			p.busy = false
			if err != nil {
				p.error = fmt.Errorf("Could not create the Quick Request. Your edits are still here. %v", err)
				return
			}
			rec := record
			p.recovery = &rec
			p.recoveryError = nil
			// The record is durable now, so the rail reflects it even if startup
			// fails and the user cancels recovery.
			st.refreshQuickRequestsQuietly(window)
			st.startQuickRequestStartup(window, rec, false)
		})
	}()
}

func assessQuickRequestHistory(messages []any) (accepted bool, safeToSend bool, err error) {
	if len(messages) == 0 {
		return false, true, nil
	}
	for _, raw := range messages {
		message, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		if kind, _ := message["type"].(string); kind == "user" {
			return true, false, nil
		}
	}
	return false, false, nil
}

func validateQuickRequestSessionEvidence(dbPath string, record quickRequestRecord, modelKey string) error {
	session, err := readQuickRequestSession(dbPath, record.SessionID, record.TaskID)
	if err != nil {
		return err
	}
	canonicalRecord, recordErr := managementdb.CanonicalizeOrResolveMissing(record.Directory)
	canonicalPersisted, sessionErr := managementdb.CanonicalizeOrResolveMissing(session.Directory)
	if recordErr != nil || sessionErr != nil || canonicalRecord != canonicalPersisted {
		return errors.New("Quick Request session directory does not match its saved working directory.")
	}
	if session.SelectedModel == "" {
		return errors.New("The Quick Request session has no persisted model; it must be reconciled before prompting.")
	}
	if session.SelectedModel != modelKey {
		return fmt.Errorf("Selected model changed from %s to %s; start was rejected.", session.SelectedModel, modelKey)
	}
	return nil
}

func (s *appState) startQuickRequestStartup(window *gui.Window, record quickRequestRecord, retry bool) {
	p := &s.newWork
	if p.recoveryBusy {
		return
	}
	generation := p.generation
	p.recoveryBusy = true
	p.recoveryError = nil
	if existing := s.terminals[record.SessionID]; existing != nil && existing.Term != nil && !existing.Exited && existing.Err == nil && !existing.Loading {
		term := existing.Term
		s.runQuickRequestStartupBody(window, record, retry, generation, term.Alive)
		window.InvalidateLayout()
		return
	}
	if existing := s.terminals[record.SessionID]; existing != nil {
		s.closeOpenCodeTerminal(record.SessionID)
	}
	window.InvalidateLayout()
	s.launchOpenCodeTerminalAsync(window, record.SessionID, record.Directory, func(win *gui.Window, launchErr error) {
		st := gui.State[appState](win)
		p := &st.newWork
		if !p.open || p.generation != generation || p.recovery == nil || p.recovery.TaskID != record.TaskID {
			return
		}
		if launchErr != nil {
			p.recoveryBusy = false
			p.recoveryError = fmt.Errorf("Could not attach Quick Request terminal: %v", launchErr)
			return
		}
		entry := st.terminals[record.SessionID]
		if entry == nil || entry.Term == nil || entry.Exited || entry.Err != nil {
			p.recoveryBusy = false
			p.recoveryError = errors.New("Could not attach Quick Request terminal: no live terminal is attached.")
			return
		}
		st.runQuickRequestStartupBody(win, record, retry, generation, entry.Term.Alive)
	})
}

func (s *appState) runQuickRequestStartupBody(window *gui.Window, record quickRequestRecord, retry bool, generation uint64, termAlive func() bool) {
	dbPath := s.dataPath
	prompt := record.StartingPrompt
	modelKey := record.SelectedModel
	if modelKey == "" {
		modelKey = s.newWork.modelKey
		if modelKey == "" {
			modelKey = s.model.current
		}
		if modelKey == "" {
			modelKey = managementdb.DefaultModelKey
		}
	}
	go func() {
		startupErr := func() error {
			if err := validateQuickRequestSessionEvidence(dbPath, record, modelKey); err != nil {
				return err
			}
			model, err := opencode.ModelReferenceFromKey(modelKey)
			if err != nil {
				return err
			}
			if err := waitOpenCodeTerminalReady(termAlive); err != nil {
				return err
			}
			client, err := opencode.NewOpenCodeClient()
			if err != nil {
				return err
			}
			if retry {
				// History is authoritative on retry: any user message proves the
				// prompt was accepted and must never be resent. Unavailable or
				// ambiguous history records the session unknown and fails closed.
				history, historyErr := client.History(record.SessionID, "asc", 200)
				if historyErr != nil {
					_ = markQuickRequestEvidenceUnknown(dbPath, record.SessionID)
					return fmt.Errorf("Session state is unknown; the original prompt was not resent. History lookup failed: %v", historyErr)
				}
				accepted, safeToSend, assessmentErr := assessQuickRequestHistory(history.Data)
				if assessmentErr != nil {
					_ = markQuickRequestEvidenceUnknown(dbPath, record.SessionID)
					return assessmentErr
				}
				if accepted {
					if !termAlive() {
						return errors.New("OpenCode terminal exited before startup acceptance.")
					}
					if err := updateQuickRequestSessionStatus(dbPath, record.SessionID, "running"); err != nil {
						return fmt.Errorf("Prompt was accepted, but session status could not be updated: %v", err)
					}
					return nil
				}
				if !safeToSend {
					_ = markQuickRequestEvidenceUnknown(dbPath, record.SessionID)
					return errors.New("Session state is unknown; the original prompt was not resent.")
				}
				active, activeErr := client.ActiveSessions()
				if activeErr != nil {
					_ = markQuickRequestEvidenceUnknown(dbPath, record.SessionID)
					return fmt.Errorf("Session state is unknown; the original prompt was not resent. Status lookup failed: %v", activeErr)
				}
				if _, busy := active[record.SessionID]; busy {
					_ = markQuickRequestEvidenceUnknown(dbPath, record.SessionID)
					return errors.New("Session state is unknown; the original prompt was not resent.")
				}
			}
			if !termAlive() {
				return errors.New("OpenCode terminal exited before startup acceptance.")
			}
			if retry {
				if err := claimQuickRequestRetryPrompt(dbPath, record.SessionID); err != nil {
					return err
				}
			} else {
				if err := claimQuickRequestInitialPrompt(dbPath, record.SessionID); err != nil {
					return err
				}
			}
			failPrompt := func(cause error) error {
				if persistErr := markQuickRequestPromptFailed(dbPath, record.SessionID); persistErr != nil {
					return fmt.Errorf("%v; recovery persistence failed: %v", cause, persistErr)
				}
				return cause
			}
			if err := client.SetSessionModel(record.SessionID, model); err != nil {
				return failPrompt(fmt.Errorf("Could not set the starting model: %v", err))
			}
			if err := client.Prompt(record.SessionID, prompt); err != nil {
				return failPrompt(fmt.Errorf("Could not deliver the starting prompt: %v", err))
			}
			if err := updateQuickRequestSessionStatus(dbPath, record.SessionID, "running"); err != nil {
				return fmt.Errorf("Prompt was accepted, but session status could not be updated: %v", err)
			}
			return nil
		}()
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			st := gui.State[appState](window)
			p := &st.newWork
			if !p.open || p.generation != generation || p.recovery == nil || p.recovery.TaskID != record.TaskID {
				return
			}
			p.recoveryBusy = false
			if startupErr != nil {
				p.recoveryError = fmt.Errorf("Quick Request was saved, but startup failed: %v", startupErr)
				return
			}
			rec := record
			// Reveal the dedicated destination only after startup acceptance.
			st.closePullRequestToolTerminal()
			st.leaveChangeReview(window)
			st.activeQuickRequestID = rec.TaskID
			st.showPullRequests = false
			st.showSettings = false
			st.settingsSection = ""
			st.showWorkspaces = false
			st.showQuickRequests = true
			st.showWorkPage = false
			st.quickPage = quickRequestPageState{
				TaskID: rec.TaskID, Name: quickRequestTitle(rec), SessionID: rec.SessionID,
				Directory: rec.Directory, generation: st.quickPage.generation + 1,
			}
			st.resetNewWorkState()
			window.DialogDismiss()
			st.refreshQuickRequestsQuietly(window)
		})
	}()
}

func workspaceCreateReady(p *newWorkState) bool {
	if p.workspaceBusy || p.catalogLoading {
		return false
	}
	if p.repoChoice == "" || strings.TrimSpace(p.workspaceName) == "" {
		return false
	}
	if p.repoChoice == emptyWorkspaceChoice && strings.TrimSpace(p.workspaceDescription) == "" {
		return false
	}
	if p.repoChoice == repoops.CloneWorkspaceChoice && strings.TrimSpace(p.repositoryURL) == "" {
		return false
	}
	return true
}

func (s *appState) submitWorkspaceCreation(window *gui.Window) {
	p := &s.newWork
	if p.workspaceBusy {
		return
	}
	choice := p.repoChoice
	name := strings.TrimSpace(p.workspaceName)
	if choice == "" {
		p.workspaceError = errors.New("Choose a registered repository or create an empty workspace.")
		return
	}
	if name == "" {
		p.workspaceError = errors.New("Workspace title is required.")
		return
	}
	empty := choice == emptyWorkspaceChoice
	cloning := choice == repoops.CloneWorkspaceChoice
	description := strings.TrimSpace(p.workspaceDescription)
	if empty && description == "" {
		p.workspaceError = errors.New("A short description is required for an empty workspace.")
		return
	}
	if cloning && strings.TrimSpace(p.repositoryURL) == "" {
		p.workspaceError = errors.New("Repository URL is required.")
		return
	}
	p.generation++
	generation := p.generation
	p.workspaceBusy = true
	p.workspaceError = nil
	dbPath := s.dataPath
	repositoryURL := strings.TrimSpace(p.repositoryURL)
	input := repoops.NewWorkspaceInput{Name: name, Description: description, RepositoryID: choice, Empty: empty}
	if !empty && !cloning {
		input.RepositoryID = choice
	}
	go func() {
		var created workspace
		var err error
		if cloning {
			created, err = repoops.CreateClonedRepositoryWorkspace(dbPath, name, repositoryURL)
		} else {
			created, err = repoops.CreateSingleRepositoryWorkspace(dbPath, input)
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			st := gui.State[appState](window)
			p := &st.newWork
			if !p.open || p.generation != generation || p.mode != "workspace" {
				return
			}
			p.workspaceBusy = false
			if err != nil {
				p.workspaceError = fmt.Errorf("Create workspace: %v", err)
				return
			}
			workspaces, readErr := readWorkspaces(dbPath)
			if readErr == nil {
				st.workspaces = workspaces
			} else {
				st.workspaces = append(st.workspaces, created)
				sort.SliceStable(st.workspaces, func(i, j int) bool {
					return sidebarTextLess(st.workspaces[i].Name, st.workspaces[j].Name)
				})
			}
			target := created
			if found, ok := findWorkspace(st.workspaces, created.ID); ok {
				target = found
			}
			st.resetNewWorkState()
			window.DialogDismiss()
			st.closePullRequestToolTerminal()
			st.activeQuickRequestID = ""
			st.showPullRequests = false
			st.showSettings = false
			st.settingsSection = ""
			st.showWorkspaces = false
			st.showQuickRequests = false
			st.leaveQuickRequestPage(window)
			st.loadWorkspace(window, target)
			st.loadRecentTickets(window)
			st.loadWorkspaceCounts(window)
			if st.repositoryState.loaded {
				st.reloadRepositoriesQuietly(window)
			}
		})
	}()
}

func newWorkModelOptions(state *appState, current string) []gui.SelectOption {
	var options []gui.SelectOption
	found := false
	for _, entry := range state.model.catalog {
		key := entry.Reference().Key()
		if key == current {
			found = true
		}
		options = append(options, gui.NewSelectOption(entry.Label(), key))
	}
	if current != "" && !found {
		options = append(options, gui.NewSelectOption(current+" (unavailable)", current))
	}
	return options
}

// --- New Work modal view -------------------------------------------------

func newWorkModalConfig(window *gui.Window) appModalConfig {
	s := gui.State[appState](window)
	p := &s.newWork
	cfg := appModalConfig{ID: "new-work-modal", Title: "New work"}
	if !p.open {
		return cfg
	}
	cfg.CloseDisabled = s.newWorkCloseBlocked()
	cfg.OnClose = func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).closeNewWorkDialog(ctx.Window)
	}
	errorText := ""
	if p.error != nil {
		errorText = p.error.Error()
	} else if p.workspaceError != nil {
		errorText = p.workspaceError.Error()
	} else if p.recoveryError != nil {
		errorText = p.recoveryError.Error()
	}
	var body []gui.View
	var progressStrip []gui.View
	footer := []gui.View{}
	if errorText != "" {
		body = append(body, gui.Text(gui.TextCfg{
			ID: "new-work-error", Text: errorText, TextStyle: gui.CurrentTheme().TextStyleError,
			Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	switch p.mode {
	case "workspace":
		cfg.Title = "New Workspace"
		if p.catalogLoading {
			body = append(body, loadingInline("Loading registered repositories…"))
		}
		var options []gui.SelectOption
		options = append(options, gui.NewSelectOption("Create an empty workspace", emptyWorkspaceChoice))
		options = append(options, gui.NewSelectOption("Clone a repository from URL", repoops.CloneWorkspaceChoice))
		for _, repo := range p.repositories {
			if !repo.Enabled {
				continue
			}
			options = append(options, gui.NewSelectOption(repo.Name+" — "+repo.Path, repo.ID))
		}
		repoControl := gui.View(appCombobox(gui.ComboboxCfg{
			ID: "workspace-repository-select", A11YCfg: gui.A11YCfg{A11YLabel: "Repository"},
			Placeholder: "Choose a repository or create one",
			Options:     options, Value: p.repoChoice, Disabled: p.catalogLoading || p.workspaceBusy, Sizing: gui.FillFit,
			OnSelect: func(value string, ctx gui.EventCtx) {
				cur := gui.State[appState](ctx.Window)
				p := &cur.newWork
				oldSuggested := p.suggestedName
				p.repoChoice = value
				p.workspaceError = nil
				if value == emptyWorkspaceChoice {
					p.suggestedName = ""
					if p.workspaceName == oldSuggested {
						p.workspaceName = ""
					}
				} else if value == repoops.CloneWorkspaceChoice {
					suggested := repoops.WorkspaceTitleFromGitURL(p.repositoryURL)
					p.suggestedName = suggested
					if suggested != "" && (p.workspaceName == "" || p.workspaceName == oldSuggested) {
						p.workspaceName = suggested
					}
				} else {
					for _, repo := range p.repositories {
						if repo.ID == value {
							suggested := app.WorkspaceTitleFromRepositoryName(repo.Name)
							p.suggestedName = suggested
							if p.workspaceName == "" || p.workspaceName == oldSuggested {
								p.workspaceName = suggested
							}
							break
						}
					}
				}
			},
		}))
		body = append(body, gui.Label("Repository", gui.CurrentTheme().TextStyleBodySmall), repoControl)
		if p.repoChoice == repoops.CloneWorkspaceChoice {
			body = append(body, appInput(modalEnterSubmit(gui.InputCfg{
				ID: "workspace-repository-url", Label: "Repository URL", A11YCfg: gui.A11YCfg{A11YLabel: "Repository URL"},
				Placeholder: "https://github.com/org/repo or git@github.com:org/repo.git",
				Text:        p.repositoryURL, Sizing: gui.FillFit, Disabled: p.workspaceBusy,
				OnTextChanged: func(value string, ctx gui.EventCtx) {
					p := &gui.State[appState](ctx.Window).newWork
					oldSuggested := p.suggestedName
					p.repositoryURL = value
					p.workspaceError = nil
					suggested := repoops.WorkspaceTitleFromGitURL(value)
					p.suggestedName = suggested
					if suggested != "" && (p.workspaceName == "" || p.workspaceName == oldSuggested) {
						p.workspaceName = suggested
					}
				},
			}, func(win *gui.Window) { gui.State[appState](win).submitWorkspaceCreation(win) })))
			body = append(body, gui.Text(gui.TextCfg{
				ID: "workspace-clone-note", TextStyle: gui.CurrentTheme().TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				Text: "The repository is cloned with GitHub CLI into the repository library under its organization and repository name, then registered and linked to this Workspace.",
			}))
		}
		if p.repoChoice != "" {
			body = append(body, appInput(modalEnterSubmit(gui.InputCfg{
				ID: "workspace-create-name", Label: "Workspace title", A11YCfg: gui.A11YCfg{A11YLabel: "Workspace title"},
				Text: p.workspaceName, Sizing: gui.FillFit, Disabled: p.workspaceBusy,
				OnTextChanged: func(value string, ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).newWork.workspaceName = value
				},
			}, func(win *gui.Window) { gui.State[appState](win).submitWorkspaceCreation(win) })))
		}
		if p.repoChoice == emptyWorkspaceChoice {
			body = append(body, appInput(modalEnterSubmit(autoGrowMultilineInput(gui.InputCfg{
				ID: "workspace-create-description", Label: "Short description", A11YCfg: gui.A11YCfg{A11YLabel: "Short description"},
				Placeholder: "What is this workspace for?", Text: p.workspaceDescription, Disabled: p.workspaceBusy,
				OnTextChanged: func(value string, ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).newWork.workspaceDescription = value
				},
			}, 72, 160), func(win *gui.Window) { gui.State[appState](win).submitWorkspaceCreation(win) })))
		}
		footer = modalFooterLayout(
			[]gui.View{appModalCancelButton(gui.ButtonCfg{ID: "workspace-cancel", Label: "Cancel", Disabled: s.newWorkCloseBlocked(), OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).closeNewWorkDialog(ctx.Window)
				ctx.Consume()
			}})},
			[]gui.View{appActionButton(gui.ButtonCfg{ID: "workspace-create-submit", Label: "Create Workspace", Icon: appActionIconCfg("plus", gui.ButtonPrimary), Variant: gui.ButtonPrimary, Disabled: !workspaceCreateReady(p), Loading: p.workspaceBusy, OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).submitWorkspaceCreation(ctx.Window)
				ctx.Consume()
			}})},
		)
	case "quick_request":
		cfg.Title = "Quick Request"
		activeStep := 1
		if p.step != "capture" {
			activeStep = 2
		}
		var navigateQuickRequestBack func(int, gui.EventCtx)
		if !p.busy && !p.recoveryBusy {
			navigateQuickRequestBack = func(_ int, ctx gui.EventCtx) {
				st := gui.State[appState](ctx.Window)
				if st.newWork.busy || st.newWork.recoveryBusy {
					return
				}
				st.newWork.step = "capture"
				st.newWork.focusTarget = "new-work-prompt"
				st.newWork.error = nil
			}
		}
		if p.step == "capture" {
			if p.busy {
				progressStrip = append(progressStrip, wizardProgressPanel("quick-request-progress", "Preparing Quick Request", []wizardProgressRow{
					{Label: "Understanding the original prompt", Status: "started"},
					{Label: "Drafting title and suggested prompt", Status: "waiting"},
					{Label: "Choosing a working directory", Status: "waiting"},
				}))
			}
			body = append(body, wizardStepBreadcrumb("quick-request-steps", activeStep, navigateQuickRequestBack, "Prompt", "Review"))
			body = append(body, gui.Label("What do you want OpenCode to do?", gui.CurrentTheme().TextStyleBodySmall))
			body = append(body,
				appInput(modalEnterSubmit(gui.InputCfg{
					ID: "quick-request-custom-directory", Label: "Working directory", A11YCfg: gui.A11YCfg{A11YLabel: "Working directory"},
					Text: p.directory, Sizing: gui.FillFit, Disabled: p.busy,
					OnTextChanged: func(value string, ctx gui.EventCtx) {
						st := gui.State[appState](ctx.Window)
						st.newWork.directory = value
						st.newWork.directoryTouched = true
						st.newWork.repositoryID = ""
					},
				}, func(win *gui.Window) { gui.State[appState](win).requestQuickRequestProposal(win) })),
				gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), Content: []gui.View{
					appActionButton(gui.ButtonCfg{ID: "quick-request-choose-directory", Label: "Choose folder", Disabled: p.busy, OnClick: func(ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).chooseNewWorkDirectory(ctx.Window)
						ctx.Consume()
					}}),
				}}),
				appInput(modalEnterSubmit(autoGrowMultilineInput(gui.InputCfg{
					ID: "new-work-prompt", Label: "Original prompt", A11YCfg: gui.A11YCfg{A11YLabel: "Original prompt"},
					Placeholder: "Describe what OpenCode should do…", Text: p.prompt, Disabled: p.busy,
					OnTextChanged: func(value string, ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).newWork.prompt = value
					},
				}, 140, 280), func(win *gui.Window) { gui.State[appState](win).requestQuickRequestProposal(win) })),
			)
			footer = modalFooterLayout(
				[]gui.View{appModalCancelButton(gui.ButtonCfg{ID: "new-work-cancel", Label: "Cancel", Disabled: s.newWorkCloseBlocked(), OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).closeNewWorkDialog(ctx.Window)
					ctx.Consume()
				}})},
				[]gui.View{appActionButton(gui.ButtonCfg{ID: "new-work-continue", Label: "Continue", Icon: appActionIconCfg("chevronRight", gui.ButtonPrimary), Variant: gui.ButtonPrimary, Disabled: p.busy, Loading: p.busy, OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).requestQuickRequestProposal(ctx.Window)
					ctx.Consume()
				}})},
			)
		} else if p.recovery != nil {
			cfg.Title = "Recover Quick Request"
			if p.recoveryBusy {
				progressStrip = append(progressStrip, wizardProgressPanel("quick-request-progress", "Starting Quick Request", []wizardProgressRow{
					{Label: "Starting OpenCode session", Status: "started"},
				}))
			}
			body = append(body,
				gui.Label("This Quick Request is saved. Recovery uses its existing session and will not create another request.", gui.CurrentTheme().TextStyleBodySmall),
				gui.Label("Saved OpenCode working directory", gui.CurrentTheme().TextStyleBodySmall),
				gui.Text(gui.TextCfg{Text: p.recovery.Directory, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			)
			footer = modalFooterLayout(nil, []gui.View{appActionButton(gui.ButtonCfg{ID: "quick-request-retry-startup", Label: "Retry startup", Icon: appActionIconCfg("refresh", gui.ButtonPrimary), Variant: gui.ButtonPrimary, Disabled: p.recoveryBusy, Loading: p.recoveryBusy, OnClick: func(ctx gui.EventCtx) {
				st := gui.State[appState](ctx.Window)
				if st.newWork.recovery != nil {
					st.startQuickRequestStartup(ctx.Window, *st.newWork.recovery, true)
				}
				ctx.Consume()
			}})})
		} else {
			cfg.Title = "Review Quick Request"
			if p.busy {
				progressStrip = append(progressStrip, wizardProgressPanel("quick-request-progress", "Creating Quick Request", []wizardProgressRow{
					{Label: "Saving request and starting session", Status: "started"},
				}))
			}
			body = append(body, wizardStepBreadcrumb("quick-request-steps", activeStep, navigateQuickRequestBack, "Prompt", "Review"))
			body = append(body,
				appInput(modalEnterSubmit(gui.InputCfg{
					ID: "quick-request-title", Label: "Title", A11YCfg: gui.A11YCfg{A11YLabel: "Quick Request title"},
					Text: p.summary, Sizing: gui.FillFit, Disabled: p.busy,
					OnTextChanged: func(value string, ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).newWork.summary = value
					},
				}, func(win *gui.Window) { gui.State[appState](win).confirmQuickRequestCreation(win) })),
			)
			choosePrompt := func(value string) func(gui.EventCtx) {
				return func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).newWork.promptChoice = value
					ctx.Consume()
				}
			}
			body = append(body, gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Content: []gui.View{
				gui.Label("Prompt to send", gui.CurrentTheme().TextStyleBodySmall),
				gui.Row(gui.ContainerCfg{
					ID: "quick-prompt-choice", Sizing: gui.FitFit, Padding: gui.NoPadding,
					Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, SizeBorder: gui.NoBorder,
					A11YRole: gui.AccessRoleRadioGroup, A11YCfg: gui.A11YCfg{A11YLabel: "Prompt to send"},
					Content: []gui.View{
						appRadio(gui.RadioCfg{
							ID: "quick-prompt-choice-original", Label: "Original",
							Selected: p.promptChoice == "original", Disabled: p.busy, OnClick: choosePrompt("original"),
						}),
						appRadio(gui.RadioCfg{
							ID: "quick-prompt-choice-suggested", Label: "Suggested",
							Selected: p.promptChoice == "suggested", Disabled: p.busy, OnClick: choosePrompt("suggested"),
						}),
					},
				}),
			}}))
			if p.promptChoice == "original" {
				body = append(body, appInput(autoGrowMultilineInput(gui.InputCfg{
					ID: "quick-request-prompt-original", Label: "Original prompt", A11YCfg: gui.A11YCfg{A11YLabel: "Original prompt"},
					Text: p.original, ReadOnly: true,
				}, 120, 240)))
			} else {
				body = append(body, appInput(modalEnterSubmit(autoGrowMultilineInput(gui.InputCfg{
					ID: "quick-request-prompt-suggested", Label: "Suggested prompt to send", A11YCfg: gui.A11YCfg{A11YLabel: "Suggested prompt to send"},
					Text: p.suggested, Disabled: p.busy,
					OnTextChanged: func(value string, ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).newWork.suggested = value
					},
				}, 120, 240), func(win *gui.Window) { gui.State[appState](win).confirmQuickRequestCreation(win) })))
			}
			body = append(body,
				appInput(modalEnterSubmit(gui.InputCfg{
					ID: "quick-request-directory", Label: "OpenCode working directory", A11YCfg: gui.A11YCfg{A11YLabel: "OpenCode working directory"},
					Text: p.directory, Sizing: gui.FillFit, Disabled: p.busy,
					OnTextChanged: func(value string, ctx gui.EventCtx) {
						st := gui.State[appState](ctx.Window)
						st.newWork.directory = value
						st.newWork.directoryTouched = true
						st.newWork.repositoryID = ""
					},
				}, func(win *gui.Window) { gui.State[appState](win).confirmQuickRequestCreation(win) })),
				gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), Content: []gui.View{
					appActionButton(gui.ButtonCfg{ID: "quick-request-review-choose-directory", Label: "Choose folder", Disabled: p.busy, OnClick: func(ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).chooseNewWorkDirectory(ctx.Window)
						ctx.Consume()
					}}),
					appActionButton(gui.ButtonCfg{ID: "quick-request-reset-directory", Label: "Reset to default", Disabled: p.busy, OnClick: func(ctx gui.EventCtx) {
						st := gui.State[appState](ctx.Window)
						st.newWork.directory = st.newWork.defaultDirectory
						st.newWork.directoryTouched = false
						st.newWork.repositoryID = ""
						st.newWork.error = nil
						ctx.Consume()
					}}),
				}}),
			)
			options := newWorkModelOptions(s, p.modelKey)
			body = append(body, appSelect(gui.SelectCfg{
				ID: "proposal-model", A11YCfg: gui.A11YCfg{A11YLabel: "Session model"},
				Label: "Session model", Options: options, Selected: selectedValue(p.modelKey), Sizing: gui.FillFit,
				Disabled: p.busy || s.model.loading && !s.model.loaded,
				OnSelect: func(values []string, ctx gui.EventCtx) {
					if len(values) > 0 {
						gui.State[appState](ctx.Window).newWork.modelKey = values[0]
					}
				},
			}))
			footer = modalFooterLayout(
				[]gui.View{appModalCancelButton(gui.ButtonCfg{ID: "proposal-cancel", Label: "Cancel", Disabled: p.busy, OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).closeNewWorkDialog(ctx.Window)
					ctx.Consume()
				}})},
				[]gui.View{
					appActionButton(gui.ButtonCfg{ID: "proposal-back", Label: "Back", Disabled: p.busy, OnClick: func(ctx gui.EventCtx) {
						st := gui.State[appState](ctx.Window)
						st.newWork.step = "capture"
						st.newWork.focusTarget = "new-work-prompt"
						st.newWork.error = nil
						ctx.Consume()
					}}),
					appActionButton(gui.ButtonCfg{ID: "proposal-create", Label: "Create Quick Request", Icon: appActionIconCfg("plus", gui.ButtonPrimary), Variant: gui.ButtonPrimary, Disabled: p.busy, Loading: p.busy, OnClick: func(ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).confirmQuickRequestCreation(ctx.Window)
						ctx.Consume()
					}}),
				},
			)
		}
	}
	cfg.ProgressStrip = progressStrip
	cfg.Body = body
	cfg.Footer = footer
	scrollBodyID := ""
	if p.focusTarget == "new-work-prompt" {
		scrollBodyID = "new-work-modal-body"
	}
	applyModalFocusTarget(window, &p.focusTarget, scrollBodyID)
	return cfg
}

func selectedValue(value string) []string {
	if value == "" {
		return nil
	}
	return []string{value}
}

func buttonVariantForSelected(selected bool) gui.ButtonVariant {
	if selected {
		return gui.ButtonPrimary
	}
	return gui.ButtonGhost
}

// --- Global Create menu and Workspace picker -----------------------------

// createMenuWidth is the shared explicit width for the global Create popover in
// both collapsed and expanded navigation-rail states.
const (
	createMenuWidth             float32 = 232
	createMenuPadding           float32 = 4
	createMenuBorderWidth       float32 = torOSMenuBorderWidth
	collapsedCreateTriggerWidth float32 = navigationRailCollapsedWidth - 14
	expandedCreateTriggerWidth  float32 = navigationRailExpandedWidth - 14
)

func (s *appState) activeOpenCodeSessionID() string {
	if s.activeQuickRequestID != "" {
		return s.quickPage.SessionID
	}
	if s.work.Active && s.work.SessionID != "" {
		return s.work.SessionID
	}
	return ""
}

type createMenuEntry struct {
	ID             string
	Text           string
	SeparatorAfter bool
	Run            func(*gui.Window)
}

func createMenuEntries(state *appState) []createMenuEntry {
	entries := []createMenuEntry{{
		ID: "create-quick-request", Text: "Create Quick Request", SeparatorAfter: true,
		Run: func(window *gui.Window) { gui.State[appState](window).openNewWorkQuickRequest(window) },
	}, {
		ID: "create-ticket", Text: "Create Ticket",
		Run: func(window *gui.Window) { gui.State[appState](window).openWorkspacePicker(window, "ticket") },
	}}
	if state.activeOpenCodeSessionID() != "" {
		entries = append(entries, createMenuEntry{
			ID: "create-from-session", Text: "Create from current session",
			Run: func(window *gui.Window) {
				cur := gui.State[appState](window)
				sessionID := cur.activeOpenCodeSessionID()
				if sessionID != "" {
					cur.openCreateDialogFromSession(window, sessionID)
				}
			},
		})
	}
	return append(entries, createMenuEntry{
		ID: "create-multiple-tickets", Text: "Create Multiple Tickets", SeparatorAfter: true,
		Run: func(window *gui.Window) { gui.State[appState](window).openWorkspacePicker(window, "multiple_tickets") },
	}, createMenuEntry{
		ID: "create-workspace", Text: "Create Workspace",
		Run: func(window *gui.Window) { gui.State[appState](window).openNewWorkWorkspace(window) },
	})
}

func (s *appState) createMenuView(w *gui.Window, state *appState) gui.View {
	entries := createMenuEntries(state)
	// The rail uses the same Popover menu and shared chevron trigger in both
	// states so the expanded Create icon stays on the rail's shared icon
	// column and the collapsed trigger fits the 76px rail without a native
	// MenuButton disclosure triangle.
	var content []gui.View
	for index, entry := range entries {
		item := entry
		content = append(content, appMenuButton(gui.ButtonCfg{
			ID: item.ID, Label: item.Text, A11YCfg: gui.A11YCfg{A11YLabel: item.Text},
			Sizing: gui.FillFit, HAlign: gui.Some(gui.HAlignStart),
			Padding: gui.NewPadding(4, 8, 4, 8),
			OnClick: func(ctx gui.EventCtx) {
				if ids := ctx.Window.ResolveID("global-create-menu"); len(ids) > 0 {
					gui.PopoverDismiss(ids[0], ctx.Window)
				}
				item.Run(ctx.Window)
				ctx.Consume()
			},
		}))
		if index < len(entries)-1 {
			content = append(content, appMenuSeparator())
		}
	}
	return appPopover(w, gui.PopoverCfg{
		ID: "global-create-menu", OverlayCfg: gui.OverlayCfg{Placement: gui.PlacementTopStart},
		A11YCfg: gui.A11YCfg{A11YLabel: "Create new work"},
		Padding: gui.NoPadding,
		Trigger: func(toggle func(gui.EventCtx)) gui.View {
			// Both states fill the rail's inner width like destination rows.
			// The shared popover menu trigger places the plus icon on the
			// rail's fixed icon column and the upward chevron at the trailing
			// edge because this menu opens above the button. Scope the trigger
			// to the rail action theme without theming the yellow popup
			// content beside it. While the pane is open, the trigger takes the
			// same golden fill and blue menu outline as an open dropdown.
			return gui.Themed(appNavigationActionTheme, func(win *gui.Window) gui.View {
				if state.navigationExpanded {
					return appPopoverMenuTrigger("global-create-menu", appPopoverMenuTriggerConfig{
						ID: "global-create-menu-toggle", Label: "Create…",
						A11YLabel:   "Create new work",
						LeadingIcon: "plus",
						ChevronUp:   true, ExpandChevron: true,
						Sizing: gui.FixedFit, Width: expandedCreateTriggerWidth,
						HAlign:  gui.Some(gui.HAlignStart),
						Padding: gui.NewPadding(4, 10, 4, 10),
					}, toggle)
				}
				return appPopoverMenuTrigger("global-create-menu", appPopoverMenuTriggerConfig{
					ID:          "global-create-menu-toggle",
					A11YLabel:   "Create new work",
					LeadingIcon: "plus",
					ChevronUp:   true, ExpandChevron: true,
					Sizing: gui.FixedFixed, Width: collapsedCreateTriggerWidth, Height: appIconButtonDefaultSize,
					HAlign: gui.Some(gui.HAlignStart), VAlign: gui.Some(gui.VAlignMiddle),
					Padding: gui.NewPadding(4, 10, 4, 10),
				}, toggle)
			})
		},
		Colors:     appMenuPopoverColors(),
		SizeBorder: gui.BorderPx(createMenuBorderWidth),
		Radius:     gui.RadiusPx(2),
		Content: []gui.View{gui.Column(gui.ContainerCfg{
			Sizing: gui.FixedFit, Width: createMenuWidth - 2*createMenuBorderWidth,
			Padding: gui.NewPadding(createMenuPadding-createMenuBorderWidth, createMenuPadding-createMenuBorderWidth,
				createMenuPadding-createMenuBorderWidth, createMenuPadding-createMenuBorderWidth),
			Spacing: gui.SpacingPx(2), SizeBorder: gui.NoBorder, Content: content,
		})},
	})
}

func completedAtForWorkspace(ticketRoot string, w workspace) int64 {
	if !ticketfiles.ValidWorkspaceSlug(w.Slug) {
		return 0
	}
	var latest int64
	for _, dir := range []string{filepath.Join(ticketRoot, w.Slug), filepath.Join(ticketRoot, w.Slug, "archived")} {
		tickets, err := ticketfiles.ReadTickets(dir)
		if err != nil {
			continue
		}
		for _, t := range tickets {
			if t.Status != "done" {
				continue
			}
			if ms := ticketModifiedMillis(t.Modified); ms > latest {
				latest = ms
			}
		}
	}
	return latest
}

func rankWorkspacesForPicker(ticketRoot string, workspaces []workspace) (recent, other []workspacePickerEntry) {
	var ranked []workspacePickerEntry
	var remaining []workspace
	for _, w := range workspaces {
		completed := completedAtForWorkspace(ticketRoot, w)
		if completed > 0 {
			ranked = append(ranked, workspacePickerEntry{Workspace: w, CompletedAt: completed})
		} else {
			remaining = append(remaining, w)
		}
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].CompletedAt != ranked[j].CompletedAt {
			return ranked[i].CompletedAt > ranked[j].CompletedAt
		}
		return sidebarTextLess(ranked[i].Workspace.Name, ranked[j].Workspace.Name)
	})
	if len(ranked) > 20 {
		for _, entry := range ranked[20:] {
			remaining = append(remaining, entry.Workspace)
		}
		ranked = ranked[:20]
	}
	sort.SliceStable(remaining, func(i, j int) bool {
		return sidebarTextLess(remaining[i].Name, remaining[j].Name)
	})
	for _, w := range remaining {
		other = append(other, workspacePickerEntry{Workspace: w})
	}
	return ranked, other
}

func (s *appState) openWorkspacePicker(window *gui.Window, mode string) {
	s.picker.generation++
	generation := s.picker.generation
	s.picker.open = true
	s.picker.mode = mode
	s.picker.query = ""
	s.picker.loading = true
	s.picker.loaded = false
	s.picker.err = nil
	s.picker.recent = nil
	s.picker.other = nil
	s.picker.selectedIndex = 0
	s.picker.focusPending = true
	root := s.ticketRoot
	workspaces := append([]workspace(nil), s.workspaces...)
	go func() {
		recent, other := rankWorkspacesForPicker(root, workspaces)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			st := gui.State[appState](window)
			if !st.picker.open || st.picker.generation != generation {
				return
			}
			st.picker.loading = false
			st.picker.loaded = true
			st.picker.recent = recent
			st.picker.other = other
			st.picker.selectedIndex = 0
		})
	}()
	openInputModal(window, appModalOptions{
		ID: "workspace-picker-modal", Size: appModalSizeMedium, Height: 500,
		OnCancel: func(window *gui.Window) {
			cur := gui.State[appState](window)
			cur.picker.open = false
		},
	}, workspacePickerModalConfig)
}

func (s *appState) closeWorkspacePicker(window *gui.Window) {
	s.picker.open = false
	window.DialogDismiss()
	window.InvalidateLayout()
}

func pickerFiltered(state *appState) []workspacePickerEntry {
	query := strings.ToLower(strings.TrimSpace(state.picker.query))
	var entries []workspacePickerEntry
	for _, entry := range append(append([]workspacePickerEntry(nil), state.picker.recent...), state.picker.other...) {
		if query == "" || strings.Contains(strings.ToLower(entry.Workspace.Name), query) {
			entries = append(entries, entry)
		}
	}
	return entries
}

func (s *appState) choosePickerWorkspace(window *gui.Window, w workspace, mode string) {
	s.picker.open = false
	window.DialogDismiss()
	switch mode {
	case "ticket":
		s.openCreateDialog(window, w)
	case "multiple_tickets":
		s.openBatchDialog(window, w)
	}
	window.InvalidateLayout()
}

func workspacePickerModalConfig(window *gui.Window) appModalConfig {
	s := gui.State[appState](window)
	p := &s.picker
	cfg := appModalConfig{ID: "workspace-picker-modal", Title: "Choose a Workspace"}
	if !p.open {
		return cfg
	}
	if p.err != nil {
		cfg.Body = append(cfg.Body, gui.Label(p.err.Error(), gui.CurrentTheme().TextStyleError))
	}
	entries := pickerFiltered(s)
	if p.selectedIndex >= len(entries) {
		p.selectedIndex = 0
	}
	if p.selectedIndex < 0 {
		p.selectedIndex = 0
	}
	cfg.PinnedTop = append(cfg.PinnedTop, appInput(gui.InputCfg{
		ID: "workspace-picker-filter", A11YCfg: gui.A11YCfg{A11YLabel: "Filter Workspaces"},
		Placeholder: "Filter Workspaces…", Text: p.query, Sizing: gui.FillFit,
		Padding: gui.NewPadding(3, 8, 3, 8),
		OnTextChanged: func(value string, ctx gui.EventCtx) {
			st := gui.State[appState](ctx.Window)
			st.picker.query = value
			st.picker.selectedIndex = 0
		},
		OnKeyDown: func(ctx gui.EventCtx) {
			st := gui.State[appState](ctx.Window)
			list := pickerFiltered(st)
			switch ctx.Event.KeyCode {
			case gui.KeyDown:
				if len(list) > 0 {
					st.picker.selectedIndex = (st.picker.selectedIndex + 1) % len(list)
				}
				ctx.Consume()
			case gui.KeyUp:
				if len(list) > 0 {
					st.picker.selectedIndex = (st.picker.selectedIndex - 1 + len(list)) % len(list)
				}
				ctx.Consume()
			case gui.KeyHome:
				if len(list) > 0 {
					st.picker.selectedIndex = 0
				}
				ctx.Consume()
			case gui.KeyEnd:
				if len(list) > 0 {
					st.picker.selectedIndex = len(list) - 1
				}
				ctx.Consume()
			case gui.KeyEnter:
				if st.picker.selectedIndex >= 0 && st.picker.selectedIndex < len(list) {
					entry := list[st.picker.selectedIndex]
					st.choosePickerWorkspace(ctx.Window, entry.Workspace, st.picker.mode)
				}
				ctx.Consume()
			case gui.KeyEscape:
				st.closeWorkspacePicker(ctx.Window)
				ctx.Consume()
			}
		},
	}))
	if p.loading {
		cfg.Body = append(cfg.Body, loadingRows("Loading Workspaces…", 5))
	} else if len(entries) == 0 {
		cfg.Body = append(cfg.Body, gui.Label("No Workspaces match this filter.", gui.TextStyle{}))
	} else {
		// Show ranked groups while preserving the flattened selection order.
		query := strings.TrimSpace(p.query)
		index := 0
		addGroup := func(label string, group []workspacePickerEntry) {
			var matching []workspacePickerEntry
			for _, entry := range group {
				if query != "" && !strings.Contains(strings.ToLower(entry.Workspace.Name), strings.ToLower(query)) {
					continue
				}
				matching = append(matching, entry)
			}
			if len(matching) == 0 {
				return
			}
			cfg.Body = append(cfg.Body, gui.Text(gui.TextCfg{Text: label, TextStyle: gui.CurrentTheme().TextStyleBodySmall.Bold(), Sizing: gui.FillFit}))
			var groupRows []gui.View
			for _, entry := range matching {
				entry := entry
				currentIndex := index
				index++
				selected := currentIndex == p.selectedIndex
				rowColors := gui.ColorSet{
					Base: gui.ColorTransparent, Hover: torOSRailHover, Click: torOSActive, Focus: gui.ColorTransparent,
					Border: gui.ColorTransparent, BorderFocus: gui.ColorTransparent,
				}
				if selected {
					rowColors = gui.ColorSet{
						Base: torOSSelectionFill, Hover: torOSSelectionHover, Click: torOSSelectionPressed,
						Focus: torOSSelectionFill, Border: torOSSelectionBorder, BorderFocus: torOSSelectionBorder,
					}
				}
				button := appListRowButton(gui.ButtonCfg{
					ID: stableWidgetID("workspace-picker-row", entry.Workspace.ID), Label: entry.Workspace.Name,
					A11YCfg: gui.A11YCfg{A11YLabel: "Choose Workspace " + entry.Workspace.Name},
					Variant: gui.ButtonGhost, Sizing: gui.FillFit,
					HAlign: gui.Some(gui.HAlignStart), Padding: gui.NewPadding(8, 12, 8, 12),
					Colors: rowColors,
					A11YState: func() gui.AccessState {
						if selected {
							return gui.AccessStateSelected
						}
						return 0
					}(),
					OnClick: func(ctx gui.EventCtx) {
						st := gui.State[appState](ctx.Window)
						st.choosePickerWorkspace(ctx.Window, entry.Workspace, st.picker.mode)
						ctx.Consume()
					},
				})
				groupRows = append(groupRows, button)
			}
			cfg.Body = append(cfg.Body, appJoinListDividers(groupRows)...)
		}
		addGroup("Most recently completed", p.recent)
		addGroup("Other workspaces", p.other)
	}
	cfg.Footer = modalFooterLayout([]gui.View{appModalCancelButton(gui.ButtonCfg{ID: "workspace-picker-cancel", Label: "Cancel", OnClick: func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).closeWorkspacePicker(ctx.Window)
		ctx.Consume()
	}})}, nil)
	cfg.OnClose = func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).closeWorkspacePicker(ctx.Window)
	}
	if p.focusPending {
		p.focusPending = false
		window.QueueCommand(func(win *gui.Window) {
			if ids := win.ResolveID("workspace-picker-filter"); len(ids) > 0 {
				win.SetFocus(ids[0])
			}
		})
	}
	return cfg
}
