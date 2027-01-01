package ui

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

type proposalActivityItem struct {
	CallID string
	Tool   string
	Status string
}

func proposalProgressRows(items []proposalActivityItem) []wizardProgressRow {
	var rows []wizardProgressRow
	for _, item := range items {
		rows = append(rows, wizardProgressRow{Label: proposalToolSummary(item.Tool), Status: item.Status})
	}
	if len(rows) == 0 {
		rows = []wizardProgressRow{{Label: "Preparing proposal", Status: "started"}}
	}
	return rows
}

// proposalToolSummary turns raw OpenCode tool activity into short, human
// progress summaries for the modal progress panel.
func proposalToolSummary(tool string) string {
	normalized := strings.ToLower(strings.TrimSpace(tool))
	switch normalized {
	case "preparing ticket", "preparing tickets", "preparing":
		return "Preparing proposal"
	case "skill", "read":
		return "Reviewing project guidance"
	case "websearch", "webfetch":
		return "Checking references"
	case "write", "edit", "bash", "shell":
		return "Researching workspace context"
	case "":
		return "Preparing proposal"
	default:
		summary := strings.ReplaceAll(strings.ReplaceAll(normalized, "_", " "), "-", " ")
		if len(summary) > 40 {
			summary = summary[:37] + "…"
		}
		return strings.ToUpper(summary[:1]) + summary[1:]
	}
}

type createTicketState struct {
	open             bool
	steps            string // "idea", "review"
	workspaceID      string
	workspace        workspace
	workspaceOptions []workspace
	sourceSessionID  string
	idea             string
	startWork        bool
	title            string
	body             string
	sessionID        string
	error            error
	generating       bool
	saving           bool
	generation       uint64
	activity         []proposalActivityItem
	focusTarget      string
}

func (s *appState) openCreateDialog(window *gui.Window, w workspace) {
	s.create.generation++
	generation := s.create.generation
	s.create = createTicketState{
		open: true, steps: "idea", workspaceID: w.ID, workspace: w, generation: generation,
	}
	openInputModal(window, appModalOptions{
		ID: "create-ticket-modal", Size: appModalSizeExtraLarge,
		OnCancel: func(window *gui.Window) {
			gui.State[appState](window).closeCreateDialog(window)
		},
	}, createTicketModalConfig)
}

// openCreateDialogFromSession captures the idea first, infers a destination
// Workspace with the proposal, and lets the user correct it during review.
func (s *appState) openCreateDialogFromSession(window *gui.Window, sourceSessionID string) {
	if strings.TrimSpace(sourceSessionID) == "" {
		return
	}
	s.create.generation++
	generation := s.create.generation
	s.create = createTicketState{
		open: true, steps: "idea", sourceSessionID: sourceSessionID, generation: generation,
		workspaceOptions: append([]workspace(nil), s.workspaces...),
	}
	dbPath, ticketRoot := s.dataPath, s.ticketRoot
	go func() {
		workspaces, err := readWorkspaces(dbPath)
		if err != nil {
			return
		}
		recent, other := rankWorkspacesForPicker(ticketRoot, workspaces)
		ordered := make([]workspace, 0, len(workspaces))
		for _, entry := range recent {
			ordered = append(ordered, entry.Workspace)
		}
		for _, entry := range other {
			ordered = append(ordered, entry.Workspace)
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if !current.create.open || current.create.generation != generation || current.create.sourceSessionID != sourceSessionID {
				return
			}
			current.create.workspaceOptions = ordered
			if current.create.workspaceID != "" {
				found := false
				for _, option := range ordered {
					if option.ID == current.create.workspaceID {
						current.create.workspace = option
						found = true
						break
					}
				}
				if !found {
					current.create.workspaceID = ""
					current.create.workspace = workspace{}
				}
			}
		})
	}()
	openInputModal(window, appModalOptions{
		ID: "create-ticket-modal", Size: appModalSizeExtraLarge,
		OnCancel: func(window *gui.Window) {
			gui.State[appState](window).closeCreateDialog(window)
		},
	}, createTicketModalConfig)
}

func (s *appState) selectCreateWorkspace(workspaceID string) {
	p := &s.create
	p.workspaceID = ""
	p.workspace = workspace{}
	for _, option := range p.workspaceOptions {
		if option.ID == workspaceID {
			p.workspaceID = option.ID
			p.workspace = option
			return
		}
	}
}

func (s *appState) closeCreateDialog(window *gui.Window) {
	if s.create.saving {
		return
	}
	s.create.generation++
	s.create.open = false
	s.create.generating = false
	s.create.activity = nil
	window.DialogDismiss()
}

func initialProposalActivity(preparingTool string) []proposalActivityItem {
	return []proposalActivityItem{{CallID: "preparing", Tool: preparingTool, Status: "started"}}
}

// retriggerPreparationActivity moves the general preparation row to the end of
// the stack. Skill and guidance reads are grouped there instead of appearing as
// separate rows.
func retriggerPreparationActivity(activity *[]proposalActivityItem, preparingTool string) {
	items := make([]proposalActivityItem, 0, len(*activity)+1)
	for _, item := range *activity {
		if item.CallID == "preparing" || strings.EqualFold(item.Tool, preparingTool) {
			continue
		}
		items = append(items, item)
	}
	items = append(items, proposalActivityItem{CallID: "preparing", Tool: preparingTool, Status: "started"})
	if len(items) > 4 {
		items = items[len(items)-4:]
	}
	*activity = items
}

// recordProposalActivityItem keeps a stack of at most four progress items.
// Re-triggered entries are removed from their old position and appended at the
// end so the latest activity is always last.
func recordProposalActivityItem(activity *[]proposalActivityItem, preparingTool, callID, tool, status string) {
	if strings.TrimSpace(tool) == "" {
		return
	}
	if strings.EqualFold(tool, "skill") || strings.EqualFold(tool, "read") || strings.EqualFold(tool, preparingTool) {
		retriggerPreparationActivity(activity, preparingTool)
		return
	}
	foundCall := false
	for _, item := range *activity {
		if item.CallID == callID {
			foundCall = true
			break
		}
	}
	// A late terminal update for an evicted call must not resurrect a stale
	// row or displace newer activity.
	if !foundCall && status != "started" {
		return
	}
	items := make([]proposalActivityItem, 0, len(*activity)+1)
	for _, item := range *activity {
		if item.CallID == callID || strings.EqualFold(item.Tool, tool) {
			continue
		}
		items = append(items, item)
	}
	items = append(items, proposalActivityItem{CallID: callID, Tool: tool, Status: status})
	if len(items) > 4 {
		items = items[len(items)-4:]
	}
	*activity = items
	// Once a tool finishes, the model is preparing again. Treat that as a
	// retrigger of the general preparation row so it moves to the stack end.
	if status != "started" {
		retriggerPreparationActivity(activity, preparingTool)
	}
}

func (s *appState) requestTicketProposal(window *gui.Window) {
	if s.create.generating || s.create.saving {
		return
	}
	idea := strings.TrimSpace(s.create.idea)
	if idea == "" {
		s.create.error = errors.New("Describe the ticket idea first.")
		return
	}
	s.create.generation++
	generation := s.create.generation
	s.create.generating = true
	s.create.steps = "idea"
	s.create.error = nil
	s.create.sessionID = ""
	s.create.activity = initialProposalActivity("Preparing ticket")
	ws := s.create.workspace
	sourceSessionID := s.create.sourceSessionID
	startWork := s.create.startWork
	dbPath := s.dataPath
	progress := func(callID, tool, status string) {
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if !current.create.open || !current.create.generating || current.create.generation != generation {
				return
			}
			recordProposalActivityItem(&current.create.activity, "Preparing ticket", callID, tool, status)
		})
	}
	go func() {
		var result opencode.SessionTicketProposalResult
		var err error
		func() {
			client, clientErr := newOpenCodeClient()
			if clientErr != nil {
				err = clientErr
				return
			}
			model, modelErr := managementdb.ConfiguredProposalModel(dbPath)
			if modelErr != nil {
				err = modelErr
				return
			}
			if sourceSessionID != "" {
				result, err = opencode.ProposeTicketFromSession(client, dbPath, sourceSessionID, idea, startWork, model)
				return
			}
			ws, repository, bindErr := managementdb.WorkspaceRepositoryBinding(dbPath, ws.ID)
			if bindErr != nil {
				err = bindErr
				return
			}
			if !ticketfiles.ValidWorkspaceSlug(ws.Slug) {
				err = errors.New("invalid Workspace ticket location")
				return
			}
			proposal, sessionID, proposeErr := opencode.ProposeTicket(client, ws.Name, repository, idea, startWork, model, progress)
			result = opencode.SessionTicketProposalResult{Proposal: proposal, SessionID: sessionID}
			err = proposeErr
		}()
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if !current.create.open || current.create.generation != generation {
				return
			}
			p := &current.create
			p.generating = false
			p.sessionID = result.SessionID
			p.activity = nil
			if err != nil {
				p.error = fmt.Errorf("Could not prepare a ticket proposal: %w", err)
				return
			}
			if sourceSessionID != "" {
				p.workspaceID = ""
				p.workspace = workspace{}
				for _, option := range p.workspaceOptions {
					if option.ID == result.WorkspaceID {
						p.workspaceID = option.ID
						p.workspace = option
						break
					}
				}
			}
			p.steps = "review"
			p.title = result.Proposal.Title
			p.body = result.Proposal.Body
			p.error = nil
		})
	}()
}

func (s *appState) confirmCreateTicket(window *gui.Window) {
	if s.create.saving || s.create.generating {
		return
	}
	if s.create.sourceSessionID != "" && s.create.workspaceID == "" {
		s.create.error = errors.New("Select a Workspace first.")
		return
	}
	title, body := strings.TrimSpace(s.create.title), strings.TrimSpace(s.create.body)
	if err := ticketfiles.ValidateTicketProposal(title, body); err != nil {
		s.create.error = err
		return
	}
	generation := s.create.generation
	ws, startWork := s.create.workspace, s.create.startWork
	s.create.saving = true
	s.create.error = nil
	dbPath, ticketRoot := s.dataPath, s.ticketRoot
	go func() {
		var created ticketfiles.Ticket
		var err error
		func() {
			if !ticketfiles.ValidWorkspaceSlug(ws.Slug) {
				err = errors.New("invalid Workspace ticket location")
				return
			}
			_, repository, bindErr := managementdb.WorkspaceRepositoryBinding(dbPath, ws.ID)
			if bindErr != nil {
				err = bindErr
				return
			}
			directory := filepath.Join(ticketRoot, ws.Slug)
			created, err = ticketfiles.CreateDraft(directory, repository, title, body, ws.Name)
		}()
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			if !current.create.open || current.create.generation != generation {
				return
			}
			p := &current.create
			p.saving = false
			if err != nil {
				p.error = fmt.Errorf("Could not create the ticket. Your edits are still here. %w", err)
				return
			}
			current.closeCreateDialog(window)
			current.loadWorkspace(window, ws)
			current.selected = []string{created.Name}
			current.loadWorkspaceCounts(window)
			current.loadRecentTickets(window)
			if startWork {
				current.startWork(window, ws, created.Name, workSessionOptions{StartWork: true})
			} else {
				current.ticketActionNotice = "Created draft ticket " + created.Name + "."
			}
		})
	}()
}

func ticketStepBreadcrumb(id, step string, onSelect func(int, gui.EventCtx)) gui.View {
	active := 1
	if step == "review" {
		active = 2
	}
	return wizardStepBreadcrumb(id, active, onSelect, "Description", "Review")
}

func createTicketWorkspaceOptions(options []workspace) []gui.SelectOption {
	selectOptions := make([]gui.SelectOption, 0, len(options))
	for _, option := range options {
		selectOptions = append(selectOptions, gui.NewSelectOption(option.Name, option.ID))
	}
	return selectOptions
}

func createTicketModalConfig(window *gui.Window) appModalConfig {
	s := gui.State[appState](window)
	c := &s.create
	cfg := appModalConfig{ID: "create-ticket-modal", Title: "Create a ticket"}
	if !c.open {
		return cfg
	}
	small := gui.CurrentTheme().TextStyleBodySmall
	muted := small
	muted.Color = mutedIconColor()
	var pinnedTop []gui.View
	var progressStrip []gui.View
	if c.generating {
		progressStrip = append(progressStrip, wizardProgressPanel("create-proposal-progress", "Preparing ticket proposal", proposalProgressRows(c.activity)))
	} else if c.saving {
		progressStrip = append(progressStrip, wizardProgressPanel("create-proposal-progress", "Creating ticket", []wizardProgressRow{{Label: "Saving draft ticket", Status: "started"}}))
	}
	var navigateBack func(int, gui.EventCtx)
	if c.steps == "review" && !c.saving && !c.generating {
		navigateBack = func(step int, ctx gui.EventCtx) {
			current := &gui.State[appState](ctx.Window).create
			if step >= 2 || current.saving || current.generating {
				return
			}
			current.steps = "idea"
			current.focusTarget = "create-ticket-idea"
			current.error = nil
		}
	}
	pinnedTop = append(pinnedTop, ticketStepBreadcrumb("create-ticket-steps", c.steps, navigateBack))
	if c.error != nil {
		pinnedTop = append(pinnedTop, gui.Text(gui.TextCfg{
			ID: "create-ticket-error", Text: c.error.Error(), TextStyle: gui.CurrentTheme().TextStyleError,
			Mode: gui.TextModeWrap, Sizing: gui.FillFit,
		}))
	}
	if c.sourceSessionID == "" {
		pinnedTop = append(pinnedTop, gui.Label("Workspace: "+c.workspace.Name, small))
	}
	var bodyItems []gui.View
	switch c.steps {
	case "review":
		if c.sourceSessionID != "" {
			bodyItems = append(bodyItems,
				gui.Label("Workspace", muted),
				appCombobox(gui.ComboboxCfg{
					ID: "create-ticket-workspace-select", A11YCfg: gui.A11YCfg{A11YLabel: "Workspace"},
					Placeholder: "Choose a Workspace", Options: createTicketWorkspaceOptions(c.workspaceOptions),
					Value: c.workspaceID, Disabled: c.saving, Sizing: gui.FillFit,
					OnSelect: func(value string, ctx gui.EventCtx) {
						current := gui.State[appState](ctx.Window)
						current.selectCreateWorkspace(value)
						current.create.error = nil
					},
				}),
			)
		}
		bodyItems = append(bodyItems,
			gui.Row(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle,
				Content: []gui.View{gui.Label("Status", muted), ticketStatusBadge("draft")},
			}),
			appInput(modalEnterSubmit(gui.InputCfg{
				ID: "create-ticket-title", Label: "Title", A11YCfg: gui.A11YCfg{A11YLabel: "Ticket title"},
				Text: c.title, Sizing: gui.FillFit, Disabled: c.saving,
				OnTextChanged: func(value string, ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).create.title = value
				},
			}, func(win *gui.Window) { gui.State[appState](win).confirmCreateTicket(win) })),
			appInput(modalEnterSubmit(autoGrowMultilineInput(gui.InputCfg{
				ID: "create-ticket-body", Label: "Markdown body", A11YCfg: gui.A11YCfg{A11YLabel: "Ticket Markdown body"},
				Text: c.body, Disabled: c.saving,
				OnTextChanged: func(value string, ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).create.body = value
				},
			}, 140, 320), func(win *gui.Window) { gui.State[appState](win).confirmCreateTicket(win) })),
			gui.Label("The status is managed by the app. Your title and Markdown body are editable.", muted),
		)
	default:
		bodyItems = append(bodyItems,
			appInput(modalEnterSubmit(autoGrowMultilineInput(gui.InputCfg{
				ID: "create-ticket-idea", Label: "Ticket idea", A11YCfg: gui.A11YCfg{A11YLabel: "Describe the ticket idea"},
				Placeholder: "Describe the problem, desired outcome, or task…",
				Text:        c.idea, Disabled: c.generating || c.saving,
				OnTextChanged: func(value string, ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).create.idea = value
				},
			}, 120, 220), func(win *gui.Window) { gui.State[appState](win).requestTicketProposal(win) })),
		)
	}
	cfg.ProgressStrip = progressStrip
	cfg.PinnedTop = pinnedTop
	cfg.Body = bodyItems
	cfg.PinnedBottom = []gui.View{appSwitch(gui.SwitchCfg{
		ID: "create-ticket-start-work", Label: "Create and start work", Selected: c.startWork,
		Disabled: c.generating || c.saving,
		OnClick: func(ctx gui.EventCtx) {
			s := gui.State[appState](ctx.Window)
			s.create.startWork = !s.create.startWork
		},
	})}
	cfg.CloseDisabled = c.saving
	cfg.OnClose = func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).closeCreateDialog(ctx.Window)
	}
	cancel := appModalCancelButton(gui.ButtonCfg{
		ID: "create-ticket-cancel", Label: "Cancel",
		Disabled: c.saving,
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).closeCreateDialog(ctx.Window)
			ctx.Consume()
		},
	})
	if c.steps == "review" {
		back := appActionButton(gui.ButtonCfg{
			ID: "create-ticket-back", Label: "Back",
			Disabled: c.saving,
			OnClick: func(ctx gui.EventCtx) {
				s := gui.State[appState](ctx.Window)
				s.create.steps = "idea"
				s.create.focusTarget = "create-ticket-idea"
				s.create.error = nil
				ctx.Consume()
			},
		})
		primary := appActionButton(gui.ButtonCfg{
			ID: "create-ticket-confirm", Label: map[bool]string{true: "Create and start work", false: "Create ticket"}[c.startWork],
			Variant:  gui.ButtonPrimary,
			Disabled: c.saving || (c.sourceSessionID != "" && c.workspaceID == ""), Loading: c.saving,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).confirmCreateTicket(ctx.Window)
				ctx.Consume()
			},
		})
		cfg.Footer = modalFooterLayout([]gui.View{cancel}, []gui.View{back, primary})
	} else {
		primary := appActionButton(gui.ButtonCfg{
			ID: "create-ticket-generate", Label: "Generate proposal",
			Variant: gui.ButtonPrimary, Disabled: c.generating || c.saving, Loading: c.generating,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).requestTicketProposal(ctx.Window)
				ctx.Consume()
			},
		})
		cfg.Footer = modalFooterLayout([]gui.View{cancel}, []gui.View{primary})
	}
	applyModalFocusTarget(window, &c.focusTarget, "create-ticket-modal-body")
	return cfg
}
