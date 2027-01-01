package ui

import (
	"database/sql"
	"errors"
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

type pendingInputRequest struct {
	Kind string
	ID   string
}

type pendingInputSession struct {
	SessionID   string
	Label       string
	Title       string
	Context     string
	Requests    []pendingInputRequest
	Quick       *quickRequestRecord
	WorkspaceID string
	Filename    string
	Workspace   workspace
	Directory   string
}

type pendingInputsState struct {
	rows         []pendingInputSession
	notice       string
	message      string
	signature    string
	dismissedKey string
	polling      bool
	stop         chan struct{}
}

type trackedOpenCodeSession struct {
	SessionID        string
	OwnerWorkspaceID string
	OwnerTaskID      string
	Directory        string
	LastKnownStatus  string
}

func readTrackedSessions(dbPath string) ([]trackedOpenCodeSession, error) {
	uri, err := managementdb.SqliteFileURI(dbPath, "mode=ro")
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT open_code_session_id, COALESCE(owner_workspace_id, ''),
		COALESCE(owner_task_id, ''), COALESCE(directory, ''), COALESCE(last_known_status, '')
		FROM sessions ORDER BY created_at, open_code_session_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []trackedOpenCodeSession
	for rows.Next() {
		var session trackedOpenCodeSession
		if err := rows.Scan(&session.SessionID, &session.OwnerWorkspaceID, &session.OwnerTaskID, &session.Directory, &session.LastKnownStatus); err != nil {
			return nil, err
		}
		result = append(result, session)
	}
	return result, rows.Err()
}

func pendingInputRequestID(value any) string {
	object, ok := value.(map[string]any)
	if !ok {
		return "request"
	}
	for _, key := range []string{"id", "requestID"} {
		if text, ok := object[key].(string); ok && strings.TrimSpace(text) != "" {
			return text
		}
	}
	return "request"
}

func pendingInputsForSession(client *opencode.OpenCodeClient, sessionID string) ([]pendingInputRequest, error) {
	permissions, err := client.Permissions(sessionID)
	if err != nil {
		var status *opencode.ApiStatusError
		if errors.As(err, &status) && status.Code == 404 {
			return nil, nil
		}
		return nil, err
	}
	forms, err := client.Forms(sessionID)
	if err != nil {
		var status *opencode.ApiStatusError
		if errors.As(err, &status) && status.Code == 404 {
			return nil, nil
		}
		return nil, err
	}
	var requests []pendingInputRequest
	for _, item := range permissions {
		requests = append(requests, pendingInputRequest{Kind: "permission", ID: pendingInputRequestID(item)})
	}
	for _, item := range forms {
		requests = append(requests, pendingInputRequest{Kind: "form", ID: pendingInputRequestID(item)})
	}
	return requests, nil
}

// collectPendingInputs inspects every tracked non-missing session once.
// A 404 from OpenCode is an ordinary retired session and is ignored; any
// other API failure fails the global pass without discarding the last rows.
func collectPendingInputs(dbPath, ticketRoot string, client *opencode.OpenCodeClient, sessions []trackedOpenCodeSession) ([]pendingInputSession, error) {
	workspaceRows, err := readWorkspaces(dbPath)
	if err != nil {
		return nil, err
	}
	var quickRecords []quickRequestRecord
	quickLoaded := false
	quickByTaskID := func(taskID string) *quickRequestRecord {
		if !quickLoaded {
			quickLoaded = true
			quickRecords, _ = readQuickRequests(dbPath, true)
		}
		for index := range quickRecords {
			if quickRecords[index].TaskID == taskID {
				record := quickRecords[index]
				return &record
			}
		}
		return nil
	}
	ticketIndexLoaded := false
	ticketsBySession := map[string]struct {
		workspace workspace
		filename  string
		title     string
	}{}
	loadTicketIndex := func() {
		if ticketIndexLoaded {
			return
		}
		ticketIndexLoaded = true
		for _, w := range workspaceRows {
			if !ticketfiles.ValidWorkspaceSlug(w.Slug) {
				continue
			}
			root := filepath.Join(ticketRoot, w.Slug)
			for _, dir := range []string{root, filepath.Join(root, "archived")} {
				tickets, readErr := ticketfiles.ReadTickets(dir)
				if readErr != nil {
					continue
				}
				for _, ticket := range tickets {
					if ticket.WorkSessionID == "" {
						continue
					}
					ticketsBySession[ticket.WorkSessionID] = struct {
						workspace workspace
						filename  string
						title     string
					}{w, ticket.Name, ticket.Title}
				}
			}
		}
	}
	var result []pendingInputSession
	for _, session := range sessions {
		if session.LastKnownStatus == "missing" {
			continue
		}
		requests, err := pendingInputsForSession(client, session.SessionID)
		if err != nil {
			return nil, err
		}
		if len(requests) == 0 {
			continue
		}
		row := pendingInputSession{SessionID: session.SessionID, Directory: session.Directory, Requests: requests}
		if session.OwnerTaskID != "" {
			if record := quickByTaskID(session.OwnerTaskID); record != nil {
				copy := *record
				row.Quick = &copy
				row.Title = quickRequestTitle(*record)
				row.Context = "Quick Request"
				row.Label = row.Title + " · " + row.Context
			}
		}
		if row.Quick == nil {
			loadTicketIndex()
			if entry, ok := ticketsBySession[session.SessionID]; ok {
				row.WorkspaceID = entry.workspace.ID
				row.Filename = entry.filename
				row.Workspace = entry.workspace
				title := entry.title
				if strings.TrimSpace(title) == "" {
					title = entry.filename
				}
				row.Title = title
				row.Context = entry.workspace.Name
				row.Label = title + " · " + entry.workspace.Name
			}
		}
		if row.Label == "" {
			row.Label = session.SessionID
			row.Title = "Untitled session"
			row.Context = session.SessionID
		}
		result = append(result, row)
	}
	sort.SliceStable(result, func(i, j int) bool {
		return result[i].Label < result[j].Label
	})
	return result, nil
}

func pendingInputsSignature(rows []pendingInputSession) string {
	var builder strings.Builder
	for _, row := range rows {
		builder.WriteString(row.SessionID)
		builder.WriteByte('|')
		builder.WriteString(row.Label)
		for _, request := range row.Requests {
			builder.WriteByte('|')
			builder.WriteString(request.Kind)
			builder.WriteByte(':')
			builder.WriteString(request.ID)
		}
		builder.WriteByte('|')
		builder.WriteString(row.displayTitle())
		builder.WriteByte('|')
		builder.WriteString(row.displayContext())
		builder.WriteByte('\n')
	}
	return builder.String()
}

func (s *appState) startPendingInputPolling(window *gui.Window) {
	if s.pendingInputs.stop != nil {
		return
	}
	stop := make(chan struct{})
	s.pendingInputs.stop = stop
	dbPath, ticketRoot := s.dataPath, s.ticketRoot
	go func() {
		poll := func() {
			sessions, err := readTrackedSessions(dbPath)
			var rows []pendingInputSession
			if err == nil && len(sessions) > 0 {
				var client *opencode.OpenCodeClient
				client, err = opencode.NewOpenCodeClient()
				if err == nil {
					rows, err = collectPendingInputs(dbPath, ticketRoot, client, sessions)
				}
			}
			applyPendingInputPollResult(window, stop, rows, err)
		}
		poll()
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				poll()
			}
		}
	}()
}

// pendingInputsAlertKey identifies the currently displayed waiting-input
// alert state. Dismissal lasts only while this key is unchanged.
func pendingInputsAlertKey(signature, message string) string {
	return signature + "\x00" + message
}

func (p *pendingInputsState) currentAlertKey() string {
	return pendingInputsAlertKey(pendingInputsSignature(p.rows), p.message)
}

// applyPendingInputPollResult updates the shared banner state on the UI
// thread. A failed global pass shows the unavailable notice but keeps the last
// known rows so the rest of the page remains usable.
func applyPendingInputPollResult(window *gui.Window, stop chan struct{}, rows []pendingInputSession, pollErr error) {
	signature := pendingInputsSignature(rows)
	message := ""
	if pollErr != nil {
		message = pollErr.Error()
	}
	window.QueueCommand(func(window *gui.Window) {
		current := gui.State[appState](window)
		p := &current.pendingInputs
		if p.stop != stop {
			return
		}
		previousKey := p.currentAlertKey()
		if pollErr == nil {
			p.rows = rows
			p.signature = signature
			p.message = ""
			p.notice = ""
		} else {
			p.message = message
		}
		nextKey := p.currentAlertKey()
		if len(p.rows) == 0 && p.message == "" {
			p.dismissedKey = ""
		} else if p.dismissedKey != "" && p.dismissedKey != nextKey {
			p.dismissedKey = ""
		}
		if previousKey != nextKey {
			window.InvalidateLayout()
		}
	})
}

func (s *appState) dismissPendingInputsAlert(window *gui.Window) {
	p := &s.pendingInputs
	if len(p.rows) == 0 && p.message == "" {
		return
	}
	p.dismissedKey = p.currentAlertKey()
	if window != nil {
		window.InvalidateLayout()
	}
}

func (s *appState) stopPendingInputPolling() {
	if s.pendingInputs.stop != nil {
		close(s.pendingInputs.stop)
		s.pendingInputs.stop = nil
	}
}

func (s *appState) openPendingInputSession(window *gui.Window, row pendingInputSession) {
	if row.Quick != nil {
		s.closePullRequestToolTerminal()
		s.leaveChangeReview(window)
		s.leaveQuickRequestPage(window)
		s.showPullRequests = false
		s.showSettings, s.settingsSection = false, ""
		s.showWorkspaces = false
		s.openQuickRequestPage(window, *row.Quick)
		return
	}
	if row.WorkspaceID != "" && row.Filename != "" {
		s.closePullRequestToolTerminal()
		s.showPullRequests = false
		s.showSettings, s.settingsSection = false, ""
		s.showWorkspaces, s.showQuickRequests = false, false
		s.openTicketForWork(window, row.Workspace, row.Filename)
		return
	}
	// A tracked session with no Quick Request or ticket owner still opens its
	// exact terminal in a standalone workbench so pending input can be answered.
	if row.SessionID != "" {
		label := row.Label
		if strings.TrimSpace(label) == "" {
			label = row.SessionID
		}
		s.openStandaloneWorkSession(window, row.SessionID, row.Directory, label)
	}
}

func pendingInputRequestsText(row pendingInputSession) string {
	parts := make([]string, 0, len(row.Requests))
	for _, request := range row.Requests {
		parts = append(parts, request.Kind+" "+request.ID)
	}
	return strings.Join(parts, ", ")
}

func (row pendingInputSession) displayTitle() string {
	if strings.TrimSpace(row.Title) != "" {
		return row.Title
	}
	if row.Quick != nil || row.WorkspaceID != "" || row.Filename != "" {
		if title, _, ok := strings.Cut(row.Label, " · "); ok && strings.TrimSpace(title) != "" {
			return title
		}
		if strings.TrimSpace(row.Label) != "" {
			return row.Label
		}
	}
	return "Untitled session"
}

func (row pendingInputSession) displayContext() string {
	if strings.TrimSpace(row.Context) != "" {
		return row.Context
	}
	if row.Quick != nil {
		return "Quick Request"
	}
	if _, context, ok := strings.Cut(row.Label, " · "); ok && strings.TrimSpace(context) != "" {
		return context
	}
	if row.WorkspaceID != "" && strings.TrimSpace(row.Workspace.Name) != "" {
		return row.Workspace.Name
	}
	return row.SessionID
}

func pendingInputsBannerView(_ *gui.Window, state *appState) gui.View {
	p := &state.pendingInputs
	if len(p.rows) == 0 && p.message == "" {
		return nil
	}
	if p.dismissedKey != "" && p.dismissedKey == p.currentAlertKey() {
		return nil
	}
	dismiss := func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).dismissPendingInputsAlert(ctx.Window)
	}
	errorBanner := func(id string) gui.View {
		if p.message == "" {
			return nil
		}
		return appAlertBanner(appAlertBannerConfig{
			ID: id, Severity: appAlertError,
			Title:  "Can't check which sessions need input",
			Detail: p.message, DetailID: "pending-inputs-unavailable",
			DismissID: "dismiss-pending-inputs", DismissLabel: "Dismiss alert",
			OnDismiss: dismiss,
		})
	}
	if len(p.rows) == 0 {
		return errorBanner("pending-inputs-banner")
	}

	verb := "need"
	if len(p.rows) == 1 {
		verb = "needs"
	}
	heading := fmt.Sprintf("%d %s %s your input", len(p.rows), plural(len(p.rows), "session", "sessions"), verb)
	rows := make([]gui.View, 0, len(p.rows))
	for _, row := range p.rows {
		rows = append(rows, pendingInputSessionRow(row))
	}
	attentionConfig := appAlertBannerConfig{
		ID: "pending-inputs-banner", Severity: appAlertAttention,
		Title: heading, TitleID: "pending-inputs-heading",
		Rows:      rows,
		DismissID: "dismiss-pending-inputs", DismissLabel: "Dismiss alert",
		OnDismiss: dismiss,
	}
	if p.message == "" {
		return appAlertBanner(attentionConfig)
	}
	// The error section sits above the retained attention rows with the one
	// shared dismiss control; the retained rows stay visible below it.
	attentionConfig.ID = "pending-inputs-attention"
	attentionConfig.DismissID = ""
	attentionConfig.DismissLabel = ""
	attentionConfig.OnDismiss = nil
	return gui.Column(gui.ContainerCfg{
		ID: "pending-inputs-banner", Sizing: gui.FillFit, Padding: gui.NoPadding,
		SizeBorder: gui.NoBorder, Spacing: gui.SpacingPx(4),
		Content: []gui.View{errorBanner("pending-inputs-error"), appAlertBanner(attentionConfig)},
	})
}

func pendingInputSessionRow(row pendingInputSession) gui.View {
	theme := gui.CurrentTheme()
	title := row.displayTitle()
	context := row.displayContext()
	sessionID := stableWidgetID("pending-input-session", row.SessionID)
	titleStyle := theme.TextStyleBodySmall.Bold()
	titleStyle.Color = torOSText
	contextStyle := theme.TextStyleBodySmall
	contextStyle.Color = torOSMuted
	textItems := []gui.View{
		gui.Text(gui.TextCfg{
			ID: stableWidgetID("pending-input-session-title", row.SessionID), Text: title,
			TextStyle: titleStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		}),
	}
	if context != "" {
		textItems = append(textItems, gui.Text(gui.TextCfg{
			ID: stableWidgetID("pending-input-session-context", row.SessionID), Text: context,
			TextStyle: contextStyle, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		}))
	}
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			gui.Column(gui.ContainerCfg{
				Sizing: gui.FillFill, Padding: gui.NoPadding, SizeBorder: gui.NoBorder, Spacing: gui.SpacingPx(1), Content: textItems,
			}),
			appActionButton(gui.ButtonCfg{
				ID:      sessionID,
				A11YCfg: gui.A11YCfg{A11YLabel: "Open session: " + title},
				Label:   "Open session", Variant: gui.ButtonSecondary,
				Sizing: gui.FitFit,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).openPendingInputSession(ctx.Window, row)
					ctx.Consume()
				},
			}),
		},
	})
}

func (s *appState) currentWorkPendingInputsRow() *pendingInputSession {
	sessionID := s.activeWorkSessionID()
	if sessionID == "" {
		return nil
	}
	for index := range s.pendingInputs.rows {
		if s.pendingInputs.rows[index].SessionID == sessionID {
			return &s.pendingInputs.rows[index]
		}
	}
	return nil
}

func workPagePendingInputsView(state *appState) gui.View {
	row := state.currentWorkPendingInputsRow()
	if row == nil {
		return nil
	}
	details := make([]gui.View, 0, len(row.Requests))
	for index, request := range row.Requests {
		details = append(details, appAlertTextLine(
			fmt.Sprintf("work-pending-input-request-%d", index),
			"Input required · "+request.Kind+" · "+request.ID,
		))
	}
	return appAlertBanner(appAlertBannerConfig{
		ID: "work-pending-inputs", Severity: appAlertAttention,
		Title: "This session is waiting for your input.",
		Rows:  details,
	})
}
