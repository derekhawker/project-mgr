package main

import (
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

type portListener struct {
	PID       int
	Identity  string
	Name      string
	Owner     string
	Addresses []string
	Ports     []int
	Cwd       string
	Command   string
	StartTime string
}

type portsState struct {
	rows            []portListener
	selection       string
	savedSelection  string
	allPorts        bool
	busy            bool
	loaded          bool
	err             error
	selectedError   error
	notice          string
	updated         string
	stoppingPID     int
	expanded        map[string]bool
	generation      uint64
	refreshGen      uint64
	selectionGen    uint64
	selectionEdited bool
	selectionTimer  *time.Timer
	pendingRefresh  bool
	pendingNotice   string

	// Tag editor state. insertAt and editing use -1 for "none".
	editorInit bool
	draft      string
	start      string
	end        string
	rangeMode  bool
	plainText  bool
	insertAt   int
	editing    int
}

func ensurePortEditorState(p *portsState) {
	if p.editorInit {
		return
	}
	p.editorInit = true
	p.insertAt = -1
	p.editing = -1
	if p.savedSelection == "" {
		p.savedSelection = p.selection
		if p.savedSelection == "" {
			p.savedSelection = defaultPortsSelection
		}
	}
}

func clearPortEditorState(p *portsState) {
	p.draft = ""
	p.start = ""
	p.end = ""
	p.rangeMode = false
	p.insertAt = -1
	p.editing = -1
}

// parsePortSelection expands comma-separated ports and inclusive ranges into
// a set. It follows the Tauri preference validation contract: the whole
// selection is trimmed, bounded to 2048 bytes, and each comma-separated token
// must be a port or inclusive range without surrounding whitespace around '-'.
func parsePortSelection(value string) (map[int]bool, error) {
	ports := map[int]bool{}
	trimmed := strings.TrimSpace(value)
	if len(trimmed) > 2048 {
		return nil, errors.New("Port selection is too long.")
	}
	if trimmed == "" {
		return ports, nil
	}
	for _, raw := range strings.Split(trimmed, ",") {
		token := strings.TrimSpace(raw)
		parts := strings.Split(token, "-")
		if len(parts) > 2 {
			return nil, fmt.Errorf("Invalid port range: %s", token)
		}
		first, err := strconv.ParseUint(parts[0], 10, 16)
		if err != nil {
			return nil, fmt.Errorf("Invalid port: %s", token)
		}
		last := first
		if len(parts) == 2 {
			parsed, err := strconv.ParseUint(parts[1], 10, 16)
			if err != nil {
				return nil, fmt.Errorf("Invalid port range: %s", token)
			}
			last = parsed
		}
		if first == 0 || last < first {
			return nil, fmt.Errorf("Invalid port range: %s", token)
		}
		for port := int(first); port <= int(last); port++ {
			ports[port] = true
		}
	}
	return ports, nil
}

func portAddressDisplay(host string) string {
	switch host {
	case "*", "0.0.0.0", "[::]", "::":
		return host + " (all interfaces)"
	default:
		return host
	}
}

func parseLsofListeners(text string, identities map[int]string) []portListener {
	byPID := map[int]*portListener{}
	rows := map[int]*portListener{}
	pid := 0
	name, owner := "", "unknown"
	for _, line := range strings.Split(text, "\n") {
		if len(line) < 2 {
			continue
		}
		key, value := line[:1], line[1:]
		switch key {
		case "p":
			if parsed, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && parsed >= 0 {
				pid = parsed
			} else {
				pid = 0
			}
		case "c":
			name = value
			if row := rows[pid]; row != nil {
				row.Name = value
			}
		case "u":
			owner = value
			if row := rows[pid]; row != nil {
				row.Owner = resolvePortOwner(value)
			}
		case "n":
			colon := strings.LastIndex(value, ":")
			if colon < 0 {
				continue
			}
			port, err := strconv.Atoi(value[colon+1:])
			if err != nil || port < 0 || port > 65535 {
				continue
			}
			row := rows[pid]
			if row == nil {
				row = &portListener{PID: pid, Name: name, Owner: resolvePortOwner(owner)}
				rows[pid] = row
				byPID[pid] = row
			}
			address := portAddressDisplay(value[:colon])
			if !containsString(row.Addresses, address) {
				row.Addresses = append(row.Addresses, address)
			}
			if !containsInt(row.Ports, port) {
				row.Ports = append(row.Ports, port)
			}
		}
	}
	result := make([]portListener, 0, len(byPID))
	for _, row := range byPID {
		if saved := identities[row.PID]; saved != "" {
			if current, err := processIdentity(row.PID); err == nil && current == saved {
				row.Identity = saved
			}
		}
		if row.PID > 0 {
			row.Cwd = processCwd(row.PID)
			row.Command = processCommand(row.PID)
			row.StartTime = processStartTime(row.PID)
		}
		result = append(result, *row)
	}
	// Tauri's BTreeMap iteration returns lsof rows ordered by PID.
	sort.SliceStable(result, func(i, j int) bool { return result[i].PID < result[j].PID })
	return result
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func containsInt(values []int, target int) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func lsofMeansNoMatches(code int, stdout, stderr string) bool {
	return code == 1 && strings.TrimSpace(stdout) == "" && strings.TrimSpace(stderr) == ""
}

func runLsofListeners() ([]portListener, error) {
	identities := snapshotProcessIdentities()
	command := exec.Command("lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-Fpcuan")
	output, runErr := command.Output()
	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			if lsofMeansNoMatches(exitErr.ExitCode(), string(output), string(exitErr.Stderr)) {
				return nil, nil
			}
			return nil, fmt.Errorf("lsof could not inspect listening ports: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, runErr
	}
	return parseLsofListeners(string(output), identities), nil
}

func portRowKey(row portListener) string {
	portTexts := make([]string, len(row.Ports))
	for index, port := range row.Ports {
		portTexts[index] = strconv.Itoa(port)
	}
	// PID 0 is the display-only sentinel for inaccessible or recycled PIDs
	// (especially from the Linux ss fallback), so include row identity details
	// to keep multiple such rows addressable in the UI.
	return fmt.Sprintf("%d:%s:%s:%s:%s", row.PID, row.Identity, strings.Join(row.Addresses, ","), strings.Join(portTexts, ","), row.Name)
}

// listPortListenersForRefresh and loadSavedPortSelectionForOpen are replaced
// only by focused tests.
var listPortListenersForRefresh = listPortListeners
var loadSavedPortSelectionForOpen = loadSavedPortSelection

func (s *appState) refreshPorts(window *gui.Window) {
	s.refreshPortsWithNotice(window, "")
}

func (s *appState) refreshPortsWithNotice(window *gui.Window, notice string) {
	p := &s.ports
	if p.busy {
		if notice != "" {
			p.pendingRefresh = true
			p.pendingNotice = notice
		}
		return
	}
	p.refreshGen++
	generation := p.refreshGen
	p.busy = true
	p.err = nil
	p.notice = notice
	window.InvalidateLayout()
	go func() {
		rows, err := listPortListenersForRefresh()
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.ports
			if p.refreshGen != generation {
				return
			}
			p.busy = false
			if err != nil {
				p.err = fmt.Errorf("Cannot inspect listening ports: %v", err)
				p.stoppingPID = 0
				return
			}
			p.rows = rows
			p.loaded = true
			p.updated = time.Now().Format("3:04:05 PM")
			p.err = nil
			p.stoppingPID = 0
			if p.pendingRefresh {
				nextNotice := p.pendingNotice
				p.pendingRefresh = false
				p.pendingNotice = ""
				current.refreshPortsWithNotice(window, nextNotice)
			}
		})
	}()
}

// openPorts loads the persisted selection and performs a fresh inspection.
func (s *appState) openPorts(window *gui.Window) {
	p := &s.ports
	if p.expanded == nil {
		p.expanded = map[string]bool{}
	}
	ensurePortEditorState(p)
	p.generation++
	generation := p.generation
	p.selectionGen++
	if p.selectionTimer != nil {
		p.selectionTimer.Stop()
		p.selectionTimer = nil
	}
	clearPortEditorState(p)
	p.selectionEdited = false
	p.selection = defaultPortsSelection
	p.savedSelection = defaultPortsSelection
	p.selectedError = nil
	p.notice = ""
	dbPath := s.dataPath
	go func() {
		selection, err := loadSavedPortSelectionForOpen(dbPath)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.ports
			if p.generation != generation {
				return
			}
			if err != nil {
				p.selectedError = err
				return
			}
			// The persisted value is the rollback target even if the user
			// already started editing while preferences were loading.
			p.savedSelection = selection
			if p.selectionEdited {
				// Preserve an edit already typed while preferences were loading.
				return
			}
			p.selection = selection
		})
	}()
	s.refreshPorts(window)
}

func (s *appState) changePortSelection(window *gui.Window, value string) {
	p := &s.ports
	ensurePortEditorState(p)
	if p.selectionTimer != nil {
		p.selectionTimer.Stop()
		p.selectionTimer = nil
	}
	p.selectionEdited = true
	p.selection = value
	p.notice = ""
	p.selectionGen++
	sequence := p.selectionGen
	if _, err := parsePortSelection(value); err != nil {
		p.selectedError = err
		window.InvalidateLayout()
		return
	}
	p.selectedError = nil
	window.InvalidateLayout()
	dbPath := s.dataPath
	p.selectionTimer = time.AfterFunc(400*time.Millisecond, func() {
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.ports
			if p.selectionGen != sequence || p.selection != value {
				return
			}
			if err := savePortSelection(dbPath, value); err != nil {
				// Invalid entries never replace the saved setting. Roll the
				// visible selection back to the last persisted value so the
				// page and preference agree after a failed write.
				p.selectedError = err
				p.selection = p.savedSelection
				if p.selection == "" {
					p.selection = defaultPortsSelection
				}
				p.selectionEdited = false
				p.selectionGen++
				return
			}
			// Persist and display the same trimmed value as the Tauri command.
			trimmed := strings.TrimSpace(value)
			p.savedSelection = trimmed
			if trimmed != p.selection {
				p.selection = trimmed
			}
		})
	})
}

func (s *appState) resetPortSelection(window *gui.Window) {
	p := &s.ports
	ensurePortEditorState(p)
	// Invalidate an in-flight openPorts saved-selection load so it cannot
	// overwrite the reset with the old persisted value.
	p.generation++
	if p.selectionTimer != nil {
		p.selectionTimer.Stop()
		p.selectionTimer = nil
	}
	previousSelection := p.selection
	previousAllPorts := p.allPorts
	previousEdited := p.selectionEdited
	previousNotice := p.notice
	clearPortEditorState(p)
	p.selectionEdited = false
	p.selectionGen++
	sequence := p.selectionGen
	p.allPorts = false
	p.selection = defaultPortsSelection
	p.selectedError = nil
	p.notice = ""
	dbPath := s.dataPath
	window.InvalidateLayout()
	go func() {
		err := savePortSelection(dbPath, defaultPortsSelection)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.ports
			if p.selectionGen != sequence {
				return
			}
			if err != nil {
				// Roll back the optimistic reset when the write fails.
				p.selection = previousSelection
				p.allPorts = previousAllPorts
				p.selectionEdited = previousEdited
				p.notice = previousNotice
				p.selectedError = err
				return
			}
			p.savedSelection = defaultPortsSelection
		})
	}()
}

func savePortSelection(dbPath, selection string) error {
	trimmed := strings.TrimSpace(selection)
	if _, err := parsePortSelection(trimmed); err != nil {
		return err
	}
	return updatePresentationPreferences(dbPath, func(root map[string]any) error {
		ports, err := objectField(root, "ports")
		if err != nil {
			return err
		}
		ports["selection"] = trimmed
		return nil
	})
}

func loadSavedPortSelection(dbPath string) (string, error) {
	raw, found, err := readSetting(dbPath, "presentation_preferences")
	if err != nil {
		return "", err
	}
	if !found || strings.TrimSpace(raw) == "" {
		return defaultPortsSelection, nil
	}
	root, _, _, err := parsePresentationPreferences(raw)
	if err != nil {
		return "", nil
	}
	ports, err := objectField(root, "ports")
	if err != nil {
		return "", nil
	}
	selection, _ := ports["selection"].(string)
	if selection == "" {
		return defaultPortsSelection, nil
	}
	if _, err := parsePortSelection(selection); err != nil {
		return defaultPortsSelection, nil
	}
	return selection, nil
}

func (s *appState) stopPortProcess(window *gui.Window, row portListener) {
	p := &s.ports
	if p.stoppingPID != 0 || row.Identity == "" {
		return
	}
	p.stoppingPID = row.PID
	p.err = nil
	p.notice = ""
	window.InvalidateLayout()
	go func() {
		err := stopVerifiedProcess(row.PID, row.Identity, 5*time.Second)
		window.QueueCommand(func(window *gui.Window) {
			current := gui.State[appState](window)
			current.ports.stoppingPID = 0
			if err != nil {
				current.ports.err = fmt.Errorf("Could not stop PID %d: %v", row.PID, err)
				window.InvalidateLayout()
				return
			}
			notice := fmt.Sprintf("Stopped %s (PID %d).", fallbackText(row.Name, "process"), row.PID)
			current.refreshPortsWithNotice(window, notice)
		})
	}()
}

func fallbackText(value, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

// formatPortSelectionForDisplay presents the saved port list with visible
// separators and spaced ranges. Persisted values stay comma-only; tooltip and
// help text need spaces so go-gui's word-boundary wrapping can break long lists
// into readable lines inside its 300px card.
func formatPortSelectionForDisplay(value string) string {
	tokens := portTokens(value)
	display := make([]string, len(tokens))
	for index, token := range tokens {
		display[index] = displayPortToken(token)
	}
	return strings.Join(display, ", ")
}

func portsPage(w *gui.Window, state *appState) gui.View {
	p := &state.ports
	if p.expanded == nil {
		p.expanded = map[string]bool{}
	}
	ensurePortEditorState(p)
	theme := gui.CurrentTheme()
	buttonPadding := gui.NewPadding(3, 8, 3, 8)
	allPorts := gui.Checkbox(gui.CheckboxCfg{
		ID: "ports-all-listening", Label: "All listening ports",
		A11YCfg:  gui.A11YCfg{A11YLabel: "All listening ports"},
		Selected: p.allPorts, Disabled: p.busy,
		OnClick: func(ctx gui.EventCtx) {
			p := &gui.State[appState](ctx.Window).ports
			p.allPorts = !p.allPorts
			ctx.Window.InvalidateLayout()
			ctx.Consume()
		},
	})
	refreshButton := appLabeledIconButton(appLabeledIconButtonConfig{
		ID: "ports-refresh", Label: "Refresh", A11YLabel: "Refresh listening ports",
		Icon: "refresh", Padding: buttonPadding, Disabled: p.busy, Loading: p.busy,
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).refreshPorts(ctx.Window)
			ctx.Consume()
		},
	})
	resetButton := gui.Button(gui.ButtonCfg{
		ID: "ports-reset-defaults", Label: "Reset to default ports list", Padding: buttonPadding,
		Disabled: p.busy,
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).resetPortSelection(ctx.Window)
			ctx.Consume()
		},
	})
	resetHelp := appIconButton(appIconButtonConfig{
		ID: "ports-reset-help", Icon: "questionMark", A11YLabel: "Reset ports help",
		Variant: gui.ButtonGhost, Size: 22, IconSize: 12,
		OnClick: func(ctx gui.EventCtx) { ctx.Consume() },
	})
	resetAction := gui.Row(gui.ContainerCfg{
		Sizing: gui.FitFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(2), VAlign: gui.VAlignMiddle,
		Content: []gui.View{resetButton, resetHelp},
	})
	toolbar := gui.Row(gui.ContainerCfg{
		ID: "ports-toolbar", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(12), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			refreshButton,
			allPorts,
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}),
			gui.WithTooltip(w, gui.WithTooltipCfg{
				ID: "ports-reset-tooltip", Text: "Default ports: " + formatPortSelectionForDisplay(defaultPortsSelection) + ".",
				Delay: 600 * time.Millisecond, Content: []gui.View{resetAction},
			}),
		},
	})
	updated := "Not refreshed yet."
	if p.updated != "" {
		updated = "Last updated " + p.updated + "."
	}
	meta := gui.Text(gui.TextCfg{ID: "ports-updated", Text: updated, TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit})
	toolbarSection := gui.Column(gui.ContainerCfg{
		ID: "ports-toolbar-section", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(2), Content: []gui.View{toolbar, meta},
	})
	selection := gui.Column(gui.ContainerCfg{
		ID: "ports-selection", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(4), Content: []gui.View{portsSelectionEditor(w, p)},
	})
	var messages []gui.View
	if p.selectedError != nil {
		messages = append(messages, gui.Text(gui.TextCfg{ID: "ports-selection-error", Text: p.selectedError.Error(), TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	if p.err != nil {
		messages = append(messages, gui.Text(gui.TextCfg{ID: "ports-error", Text: p.err.Error(), TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	if p.notice != "" {
		messages = append(messages, gui.Text(gui.TextCfg{ID: "ports-notice", Text: p.notice, TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	var filtered []portListener
	selectedPorts, selectionErr := parsePortSelection(p.selection)
	for _, row := range p.rows {
		if p.allPorts || selectionErr != nil {
			if p.allPorts {
				filtered = append(filtered, row)
			}
			continue
		}
		for _, port := range row.Ports {
			if selectedPorts[port] {
				filtered = append(filtered, row)
				break
			}
		}
	}
	var rows []gui.View
	if p.busy && len(p.rows) == 0 && p.err == nil {
		rows = append(rows, gui.Label("Inspecting TCP listeners…", theme.TextStyleBodySmall))
	} else if !p.busy && len(filtered) == 0 && p.err == nil {
		message := "No accessible processes match the selected ports. Include more ports, show all listening ports, or refresh."
		if len(p.rows) == 0 {
			message = "No accessible TCP listeners were found. Refresh to inspect again."
		}
		rows = append(rows, gui.Text(gui.TextCfg{ID: "ports-empty", Text: message, TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	for _, row := range filtered {
		rows = append(rows, portRowView(w, p, row))
	}
	list := gui.Column(gui.ContainerCfg{
		ID: "ports-list", Sizing: gui.FillFill, Scrollable: true, ScrollMode: gui.ScrollVerticalOnly,
		Padding: gui.NewPadding(4, 8, 8, 8), Spacing: gui.SpacingPx(6), Content: rows,
	})
	controls := []gui.View{toolbarSection, selection}
	controls = append(controls, messages...)
	content := gui.Column(gui.ContainerCfg{
		ID: "ports-page-content", Sizing: gui.FillFill, Padding: gui.NewPadding(4, 8, 4, 8),
		Spacing: gui.SpacingPx(8), Content: append(controls, list),
	})
	return pageLayout("Listening ports", []string{"Ports"}, content)
}

func portRowView(w *gui.Window, p *portsState, row portListener) gui.View {
	theme := gui.CurrentTheme()
	key := portRowKey(row)
	expanded := p.expanded[key]
	stopDisabled := row.Identity == "" || p.stoppingPID != 0
	stopLabel := fmt.Sprintf("Stop %s (PID %d)", fallbackText(row.Name, "process"), row.PID)
	if p.stoppingPID == row.PID {
		stopLabel = "Stopping process"
	}
	stop := appIconButton(appIconButtonConfig{
		ID: stableWidgetID("port-stop", key), Icon: "close", A11YLabel: stopLabel,
		Variant: gui.ButtonDanger, Size: 26, IconSize: 12,
		Disabled: stopDisabled, Loading: p.stoppingPID == row.PID,
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).stopPortProcess(ctx.Window, row)
			ctx.Consume()
		},
	})
	portTexts := make([]string, len(row.Ports))
	for index, port := range row.Ports {
		portTexts[index] = strconv.Itoa(port)
	}
	command := row.Command
	if strings.TrimSpace(command) == "" {
		command = "Command unavailable (possibly permission-restricted)"
	}
	muted := theme.TextStyleBodySmall
	muted.Color = mutedIconColor()
	summaryContent := []gui.View{
		gui.Wrap(gui.ContainerCfg{
			ID: stableWidgetID("port-summary", key), Sizing: gui.FillFit, Padding: gui.NoPadding,
			Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					Text: strings.Join(portTexts, ", "), TextStyle: theme.TextStyleBody.Bold(),
					Mode: gui.TextModeWrap, Sizing: gui.FitFit, Focusable: true, FocusSkip: true,
				}),
				gui.Text(gui.TextCfg{
					Text: command, TextStyle: theme.TextStyleBody,
					Mode: gui.TextModeWrap, Sizing: gui.FitFit, Focusable: true, FocusSkip: true,
				}),
			},
		}),
	}
	if !expanded {
		summaryContent = append(summaryContent, gui.Text(gui.TextCfg{
			ID:        stableWidgetID("port-identity", key),
			Text:      fallbackText(row.Name, "Unknown process") + " · PID " + strconv.Itoa(row.PID),
			TextStyle: muted, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		}))
	}
	summary := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(2),
		Content: summaryContent,
	})
	chevron := "chevronRight"
	if expanded {
		chevron = "chevron"
	}
	detailToggle := gui.Button(gui.ButtonCfg{
		ID:      stableWidgetID("port-details-toggle", key),
		A11YCfg: gui.A11YCfg{A11YLabel: "Toggle details for " + fallbackText(row.Name, "process")},
		Content: []gui.View{gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignTop,
			Content: []gui.View{
				gui.Row(gui.ContainerCfg{
					Sizing: gui.FitFit, Padding: gui.NewPadding(1, 0, 0, 0),
					Content: []gui.View{appIcon(chevron, 13, appButtonIconColor(gui.ButtonGhost))},
				}),
				summary,
			},
		})},
		Variant: gui.ButtonGhost, Sizing: gui.FillFit, Padding: gui.NoPadding,
		SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			p := &gui.State[appState](ctx.Window).ports
			if p.expanded == nil {
				p.expanded = map[string]bool{}
			}
			p.expanded[portRowKey(row)] = !p.expanded[portRowKey(row)]
			ctx.Window.InvalidateLayout()
			ctx.Consume()
		},
	})
	headerRow := gui.Row(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(4, 6, 4, 8),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignTop,
		Content: []gui.View{detailToggle, stop},
	})
	detail := func(label, value string) gui.View {
		if strings.TrimSpace(value) == "" {
			value = "Unavailable"
		}
		return gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignTop, Content: []gui.View{
			gui.Text(gui.TextCfg{Text: label, TextStyle: theme.TextStyleBodySmall.Bold(), Sizing: gui.FitFit}),
			gui.Text(gui.TextCfg{Text: value, TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true}),
		}})
	}
	body := []gui.View{headerRow}
	if expanded {
		addresses := strings.Join(row.Addresses, ", ")
		if strings.TrimSpace(addresses) == "" {
			addresses = "Unavailable"
		}
		cwd := row.Cwd
		if strings.TrimSpace(cwd) == "" {
			cwd = "Unavailable (possibly permission-restricted)"
		}
		owner := row.Owner
		if strings.TrimSpace(owner) == "" {
			owner = "Unavailable"
		}
		var exposure []gui.View
		for _, address := range row.Addresses {
			if strings.Contains(address, "all interfaces") {
				exposure = append(exposure, gui.Text(gui.TextCfg{
					Text:      "Bound to all interfaces. Other devices may be able to reach this service, subject to network and firewall rules.",
					TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				}))
				break
			}
		}
		details := gui.Column(gui.ContainerCfg{
			ID: stableWidgetID("port-details", key), Sizing: gui.FillFit, Padding: gui.NewPadding(6, 10, 8, 31),
			Spacing: gui.SpacingPx(4), Color: theme.ColorPanel,
			Content: append([]gui.View{
				detail("Process", fallbackText(row.Name, "Unknown process")),
				detail("PID", strconv.Itoa(row.PID)),
				detail("Owner", owner),
				detail("Bind addresses", addresses),
				detail("Working directory", cwd),
				detail("Started", fallbackText(row.StartTime, "Unavailable")),
			}, exposure...),
		})
		body = append(body, details)
	}
	return gui.Column(gui.ContainerCfg{
		ID: stableWidgetID("port-row", key), Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(0), Color: theme.ColorBackground, ColorBorder: theme.ColorBorder,
		SizeBorder: gui.BorderPx(1), Radius: gui.RadiusPx(3), Content: body,
	})
}
