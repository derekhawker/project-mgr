package ui

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	app "github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

// ---- Ticket labels ---------------------------------------------------------

type projectLabelOption struct {
	Label          string
	TicketCount    int
	WorkspaceCount int
}

type labelEditorState struct {
	open            bool
	workspace       workspace
	filename        string
	current         string
	options         []projectLabelOption
	query           string
	suggestionsOpen bool
	pending         string
	loading         bool
	busy            bool
	err             error
	generation      uint64
}

func listProjectLabels(ticketRoot string, workspaces []workspace) ([]projectLabelOption, error) {
	type entry struct {
		label      string
		tickets    int
		workspaces map[string]bool
	}
	byKey := map[string]*entry{}
	// Match Tauri: encounter labels in Workspace name order so the displayed
	// capitalization and counts are deterministic regardless of UI order.
	ordered := append([]workspace(nil), workspaces...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].Name != ordered[j].Name {
			return ordered[i].Name < ordered[j].Name
		}
		return ordered[i].ID < ordered[j].ID
	})
	for _, w := range ordered {
		if !ticketfiles.ValidWorkspaceSlug(w.Slug) {
			continue
		}
		root := filepath.Join(ticketRoot, w.Slug)
		for _, dir := range []string{root, filepath.Join(root, "archived")} {
			entries, err := os.ReadDir(dir)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return nil, fmt.Errorf("read tickets for %s: %w", w.Name, err)
			}
			names := make([]string, 0, len(entries))
			for _, item := range entries {
				if !item.IsDir() && item.Type()&os.ModeSymlink == 0 && filepath.Ext(item.Name()) == ".md" {
					names = append(names, item.Name())
				}
			}
			sort.Strings(names)
			for _, name := range names {
				data, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					return nil, fmt.Errorf("Could not read ticket %s: %w", name, err)
				}
				label, found, err := ticketfiles.FrontmatterValue(string(data), "project_label")
				if err != nil {
					return nil, fmt.Errorf("Could not read ticket %s: %w", name, err)
				}
				if !found || strings.TrimSpace(label) == "" {
					label = w.Name
				}
				label, err = ticketfiles.NormalizeProjectLabel(label)
				if err != nil {
					return nil, fmt.Errorf("Ticket %s: %w", name, err)
				}
				key := strings.ToLower(label)
				item := byKey[key]
				if item == nil {
					item = &entry{label: label, workspaces: map[string]bool{}}
					byKey[key] = item
				}
				item.tickets++
				item.workspaces[w.ID] = true
			}
		}
	}
	keys := make([]string, 0, len(byKey))
	for key := range byKey {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]projectLabelOption, 0, len(keys))
	for _, key := range keys {
		item := byKey[key]
		result = append(result, projectLabelOption{Label: item.label, TicketCount: item.tickets, WorkspaceCount: len(item.workspaces)})
	}
	return result, nil
}

func setTicketLabel(directory, filename, label string) (string, error) {
	normalized, err := ticketfiles.NormalizeProjectLabel(label)
	if err != nil {
		return "", err
	}
	path, err := ticketfiles.CanonicalTicket(directory, filename)
	if err != nil {
		archive, archiveErr := ticketfiles.TicketArchiveDirectory(directory, false)
		if archiveErr != nil {
			return "", err
		}
		path, err = ticketfiles.CanonicalTicket(archive, filename)
		if err != nil {
			return "", err
		}
	}
	originalBytes, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	original := string(originalBytes)
	updated, err := ticketfiles.ReplaceFrontmatterFields(original, []ticketfiles.FrontmatterField{{Key: "project_label", Value: ticketfiles.StringPointer(ticketfiles.YamlString(normalized))}})
	if err != nil {
		return "", err
	}
	if updated != original {
		if _, err := ticketfiles.ReplaceTicketMarkdown(path, original, updated); err != nil {
			return "", err
		}
	}
	return normalized, nil
}

func (s *appState) openTicketLabelEditor(window *gui.Window, w workspace, t ticketfiles.Ticket) {
	if !ticketfiles.ValidWorkspaceSlug(w.Slug) {
		s.ticketActionError = errors.New("invalid Workspace ticket location")
		return
	}
	s.labelEditor.generation++
	generation := s.labelEditor.generation
	s.labelEditor = labelEditorState{
		open: true, workspace: w, filename: t.Name, current: t.Label,
		pending: t.Label, loading: true, generation: generation,
	}
	ticketRoot := s.ticketRoot
	dbPath := s.dataPath
	go func() {
		// Match Tauri: label discovery covers every regular Workspace,
		// including completed and archived ones, not only active sidebar
		// entries.
		workspaces, err := readAllRegularWorkspaces(dbPath)
		var options []projectLabelOption
		if err == nil {
			options, err = listProjectLabels(ticketRoot, workspaces)
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.labelEditor
			if !p.open || p.generation != generation || p.workspace.ID != w.ID || p.filename != t.Name {
				return
			}
			p.loading = false
			if err != nil {
				p.err = err
				return
			}
			p.options = options
		})
	}()
	openInputModal(window, appModalOptions{
		ID: "ticket-label-modal", Size: appModalSizeMedium,
		OnCancel: func(window *gui.Window) { gui.State[appState](window).closeTicketLabelEditor(window) },
	}, ticketLabelModalConfig)
}

func (s *appState) closeTicketLabelEditor(window *gui.Window) {
	if s.labelEditor.busy {
		return
	}
	s.labelEditor.generation++
	s.labelEditor.open = false
	if window != nil {
		window.DialogDismiss()
		window.InvalidateLayout()
	}
}

func (s *appState) applyTicketLabel(window *gui.Window) {
	p := &s.labelEditor
	if !p.open || p.busy || p.loading {
		return
	}
	normalized, err := ticketfiles.NormalizeProjectLabel(p.pending)
	if err != nil {
		p.err = err
		window.InvalidateLayout()
		return
	}
	w, filename, generation := p.workspace, p.filename, p.generation
	ticketRoot := s.ticketRoot
	p.busy = true
	p.err = nil
	window.InvalidateLayout()
	go func() {
		directory := filepath.Join(ticketRoot, w.Slug)
		label, err := setTicketLabel(directory, filename, normalized)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.labelEditor
			if !p.open || p.generation != generation || p.workspace.ID != w.ID || p.filename != filename {
				return
			}
			p.busy = false
			if err != nil {
				p.err = err
				return
			}
			p.current = label
			current.labelEditor.generation++
			current.labelEditor.open = false
			window.DialogDismiss()
			if current.selectedWorkspace == w.ID {
				current.refreshTickets(window)
				if current.showWorkPage && current.work.WorkspaceID == w.ID && current.work.TicketName == filename {
					if ws, ok := findWorkspace(current.workspaces, w.ID); ok {
						current.loadWorkTicket(window, current.work.generation, filename, ws, current.work.Archived)
					}
				}
			}
			current.loadRecentTickets(window)
			current.loadWorkspaceCounts(window)
		})
	}()
}

func ticketLabelModalConfig(window *gui.Window) appModalConfig {
	s := gui.State[appState](window)
	p := &s.labelEditor
	cfg := appModalConfig{ID: "ticket-label-modal", Title: "Change ticket label", CloseDisabled: p.busy}
	cfg.OnClose = func(ctx gui.EventCtx) { gui.State[appState](ctx.Window).closeTicketLabelEditor(ctx.Window) }
	body := []gui.View{appInput(gui.InputCfg{
		ID: "ticket-label-current", Label: "Current label", A11YCfg: gui.A11YCfg{A11YLabel: "Current label"},
		Text: p.current, Sizing: gui.FillFit, Disabled: true,
	})}
	body = append(body, appInput(modalEnterSubmit(gui.InputCfg{
		ID: "ticket-label-search", Label: "Search labels", A11YCfg: gui.A11YCfg{A11YLabel: "Search labels"},
		Placeholder: "Search or type a new label…", Text: p.query, Sizing: gui.FillFit, Disabled: p.busy,
		OnTextChanged: func(value string, ctx gui.EventCtx) {
			pending := &gui.State[appState](ctx.Window).labelEditor
			pending.query = value
			pending.suggestionsOpen = true
			pending.err = nil
		},
	}, func(win *gui.Window) {
		st := gui.State[appState](win)
		editor := &st.labelEditor
		if trimmed := strings.TrimSpace(editor.query); trimmed != "" {
			editor.pending = trimmed
		}
		if strings.TrimSpace(editor.pending) != "" {
			st.applyTicketLabel(win)
		}
	})))
	if p.err != nil {
		body = append(body, gui.Text(gui.TextCfg{ID: "ticket-label-error", Text: p.err.Error(), TextStyle: gui.CurrentTheme().TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	if p.loading {
		body = append(body, loadingInline("Loading labels…"))
	} else {
		query := strings.ToLower(strings.TrimSpace(p.query))
		var filtered []projectLabelOption
		for _, option := range p.options {
			if query == "" || strings.Contains(strings.ToLower(option.Label), query) {
				filtered = append(filtered, option)
			}
		}
		exact := false
		for _, option := range p.options {
			if strings.EqualFold(option.Label, strings.TrimSpace(p.query)) {
				exact = true
				break
			}
		}
		trimmed := strings.TrimSpace(p.query)
		if trimmed != "" && p.suggestionsOpen {
			var choices []gui.View
			for index, option := range filtered {
				option := option
				selected := strings.EqualFold(option.Label, strings.TrimSpace(p.pending))
				label := fmt.Sprintf("%s · %d %s across %d %s", option.Label, option.TicketCount, plural(option.TicketCount, "ticket", "tickets"), option.WorkspaceCount, plural(option.WorkspaceCount, "Workspace", "Workspaces"))
				choices = append(choices, appListRowButton(gui.ButtonCfg{
					ID: stableWidgetID("ticket-label-option", option.Label), Label: label,
					A11YCfg: gui.A11YCfg{A11YLabel: label}, A11YState: accessSelected(selected),
					Sizing: gui.FillFit, Padding: gui.NewPadding(3, 6, 3, 6),
					SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
					Disabled: p.busy,
					OnClick: func(ctx gui.EventCtx) {
						editor := &gui.State[appState](ctx.Window).labelEditor
						editor.pending = option.Label
						editor.query = option.Label
						editor.suggestionsOpen = false
						editor.err = nil
						ctx.Consume()
					},
				}))
				_ = index
			}
			if !exact {
				create := fmt.Sprintf("Create “%s”", trimmed)
				choices = append(choices, appListRowButton(gui.ButtonCfg{
					ID: "ticket-label-create", Label: create, A11YCfg: gui.A11YCfg{A11YLabel: create},
					A11YState: accessSelected(p.pending == trimmed),
					Sizing:    gui.FillFit, Padding: gui.NewPadding(3, 6, 3, 6),
					SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart), Disabled: p.busy,
					OnClick: func(ctx gui.EventCtx) {
						editor := &gui.State[appState](ctx.Window).labelEditor
						editor.pending = trimmed
						editor.query = trimmed
						editor.suggestionsOpen = false
						editor.err = nil
						ctx.Consume()
					},
				}))
			}
			body = append(body, gui.Column(gui.ContainerCfg{
				ID: "ticket-label-choices", Sizing: gui.FillFit, Padding: gui.NewPadding(0, 0, 0, 0),
				Spacing: gui.SpacingPx(0), Color: gui.CurrentTheme().ColorInterior,
				Radius: gui.RadiusPx(2), Content: appJoinListDividers(choices),
			}))
		}
	}
	cfg.Body = body
	cfg.Footer = modalFooterLayout(
		[]gui.View{appModalCancelButton(gui.ButtonCfg{ID: "ticket-label-cancel", Label: "Cancel", Disabled: p.busy, OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).closeTicketLabelEditor(ctx.Window)
			ctx.Consume()
		}})},
		[]gui.View{appActionButton(gui.ButtonCfg{ID: "ticket-label-apply", Label: "Apply label", Variant: gui.ButtonPrimary, Disabled: p.busy || p.loading || strings.TrimSpace(p.pending) == "", Loading: p.busy, OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).applyTicketLabel(ctx.Window)
			ctx.Consume()
		}})},
	)
	return cfg
}

func accessSelected(selected bool) gui.AccessState {
	if selected {
		return gui.AccessStateSelected
	}
	return 0
}

func plural(count int, singular, many string) string {
	if count == 1 {
		return singular
	}
	return many
}

// ---- Workspace rename ------------------------------------------------------

type workspaceRenameState struct {
	open       bool
	workspace  workspace
	name       string
	busy       bool
	err        error
	generation uint64
}

func (s *appState) openWorkspaceRename(window *gui.Window) {
	w, ok := findWorkspace(s.workspaces, s.selectedWorkspace)
	if !ok {
		s.ticketActionError = errors.New("Workspace not found")
		return
	}
	s.workspaceRename.generation++
	s.workspaceRename = workspaceRenameState{open: true, workspace: w, name: w.Name, generation: s.workspaceRename.generation}
	openInputModal(window, appModalOptions{
		ID: "workspace-rename-modal", Size: appModalSizeSmall,
		OnCancel: func(window *gui.Window) { gui.State[appState](window).closeWorkspaceRename(window) },
	}, workspaceRenameModalConfig)
}

func (s *appState) closeWorkspaceRename(window *gui.Window) {
	if s.workspaceRename.busy {
		return
	}
	s.workspaceRename.open = false
	if window != nil {
		window.DialogDismiss()
		window.InvalidateLayout()
	}
}

func (s *appState) submitWorkspaceRename(window *gui.Window) {
	p := &s.workspaceRename
	if !p.open || p.busy {
		return
	}
	name := strings.TrimSpace(p.name)
	if err := app.ValidateSafeName(name); err != nil {
		p.err = err
		window.InvalidateLayout()
		return
	}
	w, generation := p.workspace, p.generation
	p.busy = true
	p.err = nil
	window.InvalidateLayout()
	dbPath, ticketRoot := s.dataPath, s.ticketRoot
	go func() {
		updated, err := renameWorkspace(dbPath, ticketRoot, w.ID, name)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.workspaceRename
			if !p.open || p.generation != generation || p.workspace.ID != w.ID {
				return
			}
			p.busy = false
			if err != nil {
				p.err = err
				return
			}
			p.open = false
			window.DialogDismiss()
			replaceWorkspace(&current.workspaces, updated)
			if current.selectedWorkspace == w.ID {
				current.workspace = updated.Name
				if current.work.WorkspaceID == w.ID {
					current.work.WorkspaceName = updated.Name
				}
				if current.workspaceTerminal.WorkspaceID == w.ID {
					current.workspaceTerminal.WorkspaceName = updated.Name
				}
			}
			current.refreshTickets(window)
			current.loadRecentTickets(window)
			current.loadWorkspaceCounts(window)
		})
	}()
}

func replaceWorkspace(workspaces *[]workspace, updated workspace) {
	for index := range *workspaces {
		if (*workspaces)[index].ID == updated.ID {
			(*workspaces)[index] = updated
			return
		}
	}
	*workspaces = append(*workspaces, updated)
	sort.SliceStable(*workspaces, func(i, j int) bool {
		return sidebarTextLess((*workspaces)[i].Name, (*workspaces)[j].Name)
	})
}

func workspaceRenameModalConfig(window *gui.Window) appModalConfig {
	s := gui.State[appState](window)
	p := &s.workspaceRename
	cfg := appModalConfig{ID: "workspace-rename-modal", Title: "Edit workspace name", CloseDisabled: p.busy}
	cfg.OnClose = func(ctx gui.EventCtx) { gui.State[appState](ctx.Window).closeWorkspaceRename(ctx.Window) }
	body := []gui.View{
		appInput(modalEnterSubmit(gui.InputCfg{
			ID: "workspace-rename-name", Label: "Workspace name", A11YCfg: gui.A11YCfg{A11YLabel: "Workspace name"},
			Text: p.name, Sizing: gui.FillFit, Disabled: p.busy,
			OnTextChanged: func(value string, ctx gui.EventCtx) {
				p := &gui.State[appState](ctx.Window).workspaceRename
				p.name = value
				p.err = nil
			},
		}, func(win *gui.Window) { gui.State[appState](win).submitWorkspaceRename(win) })),
		gui.Text(gui.TextCfg{ID: "workspace-rename-note", Text: "The Workspace location stays the same. Tickets whose project label matches the old name are updated.", TextStyle: gui.CurrentTheme().TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
	}
	if p.err != nil {
		body = append(body, gui.Text(gui.TextCfg{ID: "workspace-rename-error", Text: p.err.Error(), TextStyle: gui.CurrentTheme().TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	cfg.Body = body
	cfg.Footer = modalFooterLayout(
		[]gui.View{appModalCancelButton(gui.ButtonCfg{ID: "workspace-rename-cancel", Label: "Cancel", Disabled: p.busy, OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).closeWorkspaceRename(ctx.Window)
			ctx.Consume()
		}})},
		[]gui.View{appActionButton(gui.ButtonCfg{ID: "workspace-rename-save", Label: "Save", Variant: gui.ButtonPrimary, Disabled: p.busy || strings.TrimSpace(p.name) == "", Loading: p.busy, OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).submitWorkspaceRename(ctx.Window)
			ctx.Consume()
		}})},
	)
	return cfg
}

type workspaceLabelChange struct {
	Path     string
	Original string
	Updated  string
}

// renameWorkspace updates only the display name and rewrites active/archived
// ticket labels that still match the old display name. Label writes roll back
// if any later write or the SQLite update fails.
func renameWorkspace(dbPath, ticketRoot, workspaceID, name string) (workspace, error) {
	name = strings.TrimSpace(name)
	if err := app.ValidateSafeName(name); err != nil {
		return workspace{}, err
	}
	uri, err := managementdb.SqliteFileURI(dbPath, "mode=ro")
	if err != nil {
		return workspace{}, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return workspace{}, err
	}
	var w workspace
	err = db.QueryRow(`SELECT id, name, slug FROM workspaces WHERE id = ? AND kind = 'regular'`, workspaceID).Scan(&w.ID, &w.Name, &w.Slug)
	db.Close()
	if errors.Is(err, sql.ErrNoRows) {
		return workspace{}, errors.New("Workspace was not found")
	}
	if err != nil {
		return workspace{}, err
	}
	var changes []workspaceLabelChange
	if strings.TrimSpace(w.Name) != name {
		if !ticketfiles.ValidWorkspaceSlug(w.Slug) {
			return workspace{}, errors.New("invalid Workspace ticket location")
		}
		root := filepath.Join(ticketRoot, w.Slug)
		oldLabel := strings.TrimSpace(w.Name)
		for _, dir := range []string{root, filepath.Join(root, "archived")} {
			entries, err := os.ReadDir(dir)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return workspace{}, err
			}
			names := make([]string, 0, len(entries))
			for _, entry := range entries {
				if !entry.IsDir() && entry.Type()&os.ModeSymlink == 0 && filepath.Ext(entry.Name()) == ".md" {
					names = append(names, entry.Name())
				}
			}
			sort.Strings(names)
			for _, filename := range names {
				path, err := ticketfiles.CanonicalTicket(dir, filename)
				if err != nil {
					return workspace{}, err
				}
				data, err := os.ReadFile(path)
				if err != nil {
					return workspace{}, err
				}
				original := string(data)
				label, found, err := ticketfiles.FrontmatterValue(original, "project_label")
				if err != nil {
					return workspace{}, fmt.Errorf("Ticket %s: %w", filename, err)
				}
				if !found || !strings.EqualFold(strings.TrimSpace(label), oldLabel) {
					continue
				}
				updated, err := ticketfiles.ReplaceFrontmatterFields(original, []ticketfiles.FrontmatterField{{Key: "project_label", Value: ticketfiles.StringPointer(ticketfiles.YamlString(name))}})
				if err != nil {
					return workspace{}, err
				}
				if updated != original {
					changes = append(changes, workspaceLabelChange{Path: path, Original: original, Updated: updated})
				}
			}
		}
	}
	written := 0
	rollback := func(cause error) error {
		var failures []string
		for index := written - 1; index >= 0; index-- {
			change := changes[index]
			if _, err := ticketfiles.ReplaceTicketMarkdown(change.Path, change.Updated, change.Original); err != nil {
				failures = append(failures, fmt.Sprintf("%s: %v", change.Path, err))
			}
		}
		if len(failures) > 0 {
			return fmt.Errorf("%v; some ticket labels could not be rolled back: %s", cause, strings.Join(failures, "; "))
		}
		return cause
	}
	for _, change := range changes {
		if _, err := ticketfiles.ReplaceTicketMarkdown(change.Path, change.Original, change.Updated); err != nil {
			return workspace{}, rollback(err)
		}
		written++
	}
	writeURI, err := managementdb.SqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
	if err != nil {
		return workspace{}, rollback(err)
	}
	writeDB, err := sql.Open("sqlite", writeURI)
	if err != nil {
		return workspace{}, rollback(err)
	}
	defer writeDB.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := writeDB.BeginTx(ctx, nil)
	if err != nil {
		return workspace{}, rollback(err)
	}
	defer tx.Rollback()
	result, err := tx.ExecContext(ctx, `UPDATE workspaces SET name = ? WHERE id = ? AND kind = 'regular'`, name, workspaceID)
	if err != nil {
		return workspace{}, rollback(err)
	}
	if affected, _ := result.RowsAffected(); affected == 0 {
		return workspace{}, rollback(errors.New("Workspace was not found"))
	}
	if err := tx.Commit(); err != nil {
		return workspace{}, rollback(err)
	}
	w.Name = name
	return w, nil
}

// ---- Workspace deletion ----------------------------------------------------

type workspaceRemovalTicket struct {
	Filename string
	Title    string
	Status   string
}

type workspaceDeleteState struct {
	open          bool
	workspace     workspace
	step          int
	tickets       []workspaceRemovalTicket
	ticketsLoaded bool
	loading       bool
	busy          bool
	err           error
	generation    uint64
	focusTarget   string
}

func previewWorkspaceRemoval(ticketRoot string, w workspace) ([]workspaceRemovalTicket, error) {
	if !ticketfiles.ValidWorkspaceSlug(w.Slug) {
		return nil, errors.New("invalid Workspace ticket location")
	}
	dir := filepath.Join(ticketRoot, w.Slug)
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && entry.Type()&os.ModeSymlink == 0 && filepath.Ext(entry.Name()) == ".md" {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	var result []workspaceRemovalTicket
	for _, name := range names {
		path, err := ticketfiles.CanonicalTicket(dir, name)
		if err != nil {
			return nil, err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		parsed := ticketfiles.ParseTicket(name, string(data))
		result = append(result, workspaceRemovalTicket{Filename: name, Title: parsed.Title, Status: parsed.Status})
	}
	return result, nil
}

func archiveActiveTicketsForWorkspaceRemoval(directory string, checkIdle func(string) error) error {
	entries, err := os.ReadDir(directory)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() && entry.Type()&os.ModeSymlink == 0 && filepath.Ext(entry.Name()) == ".md" {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	archive, err := ticketfiles.TicketArchiveDirectory(directory, true)
	if err != nil {
		return err
	}
	for _, name := range names {
		source, err := ticketfiles.CanonicalTicket(directory, name)
		if err != nil {
			return err
		}
		content, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		status, _, err := ticketfiles.FrontmatterValue(string(content), "status")
		if err != nil {
			return fmt.Errorf("Ticket %s: %w", name, err)
		}
		if status == "done" {
			if err := ticketfiles.MoveTicketUnchanged(source, filepath.Join(archive, name), string(content)); err != nil {
				return err
			}
			continue
		}
		if err := ticketfiles.CancelTicket(directory, name, false, checkIdle); err != nil {
			return fmt.Errorf("Ticket %s: %w", name, err)
		}
	}
	return nil
}

func deleteRegularWorkspaceRecord(dbPath, workspaceID string) error {
	uri, err := managementdb.SqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var kind string
	if err := tx.QueryRowContext(ctx, `SELECT kind FROM workspaces WHERE id = ?`, workspaceID).Scan(&kind); errors.Is(err, sql.ErrNoRows) {
		return errors.New("Workspace was not found")
	} else if err != nil {
		return err
	}
	if kind != "regular" {
		return errors.New("only regular workspaces can be deleted")
	}
	var taskCount int
	if err := tx.QueryRowContext(ctx, `SELECT COUNT(*) FROM tasks WHERE workspace_id = ?`, workspaceID).Scan(&taskCount); err != nil {
		return err
	}
	if taskCount != 0 {
		return errors.New("workspace has legacy tasks and cannot be deleted")
	}
	tableExists := func(table string) (bool, error) {
		var exists bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM sqlite_master WHERE type = 'table' AND name = ?)`, table).Scan(&exists)
		return exists, err
	}
	for _, item := range []struct{ table, column string }{
		{"setup_operation_state", "workspace_id"},
		{"setup_operations", "workspace_id"},
		{"legacy_task_archives", "workspace_id"},
		{"workspace_session_context", "workspace_id"},
		{"sessions", "owner_workspace_id"},
		{"workspace_repository_worktrees", "workspace_id"},
		{"workspace_repository_setup", "workspace_id"},
		{"workspace_repositories", "workspace_id"},
	} {
		exists, err := tableExists(item.table)
		if err != nil {
			return err
		}
		if !exists {
			continue
		}
		if _, err := tx.ExecContext(ctx, fmt.Sprintf(`DELETE FROM %s WHERE %s = ?`, item.table, item.column), workspaceID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM workspaces WHERE id = ?`, workspaceID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *appState) openWorkspaceDelete(window *gui.Window) {
	w, ok := findWorkspace(s.workspaces, s.selectedWorkspace)
	if !ok {
		s.ticketActionError = errors.New("Workspace not found")
		return
	}
	s.workspaceDelete.generation++
	generation := s.workspaceDelete.generation
	s.workspaceDelete = workspaceDeleteState{open: true, workspace: w, step: 1, loading: true, generation: generation}
	ticketRoot := s.ticketRoot
	go func() {
		tickets, err := previewWorkspaceRemoval(ticketRoot, w)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.workspaceDelete
			if !p.open || p.generation != generation || p.workspace.ID != w.ID {
				return
			}
			p.loading = false
			if err != nil {
				p.err = fmt.Errorf("Could not load tickets: %v", err)
				return
			}
			p.tickets = tickets
			p.ticketsLoaded = true
			if len(tickets) == 0 {
				p.step = 2
			}
		})
	}()
	openAppModal(window, appModalOptions{
		ID: "workspace-delete-modal", Size: appModalSizeLarge,
		OnCancel: func(window *gui.Window) { gui.State[appState](window).closeWorkspaceDelete(window) },
	}, workspaceDeleteModalConfig)
}

func (s *appState) closeWorkspaceDelete(window *gui.Window) {
	if s.workspaceDelete.busy {
		return
	}
	s.workspaceDelete.generation++
	s.workspaceDelete.open = false
	if window != nil {
		window.DialogDismiss()
		window.InvalidateLayout()
	}
}

func (s *appState) archiveWorkspaceForDeletion(window *gui.Window) {
	p := &s.workspaceDelete
	if !p.open || p.busy || !p.ticketsLoaded || p.loading {
		return
	}
	if len(p.tickets) == 0 {
		p.step = 2
		window.InvalidateLayout()
		return
	}
	w, generation := p.workspace, p.generation
	p.busy = true
	p.err = nil
	window.InvalidateLayout()
	ticketRoot := s.ticketRoot
	go func() {
		directory := filepath.Join(ticketRoot, w.Slug)
		err := archiveActiveTicketsForWorkspaceRemoval(directory, lazyTicketIdleChecker())
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.workspaceDelete
			if !p.open || p.generation != generation || p.workspace.ID != w.ID {
				return
			}
			p.busy = false
			if err != nil {
				p.err = fmt.Errorf("Could not archive the tickets. %v", err)
				return
			}
			p.step = 2
			p.tickets = nil
			p.ticketsLoaded = true
			if current.selectedWorkspace == w.ID {
				current.refreshTickets(window)
				current.loadWorkspaceCounts(window)
				current.loadRecentTickets(window)
			}
		})
	}()
}

func (s *appState) confirmWorkspaceDeletion(window *gui.Window) {
	p := &s.workspaceDelete
	if !p.open || p.busy || p.step != 2 {
		return
	}
	w, generation := p.workspace, p.generation
	p.busy = true
	p.err = nil
	window.InvalidateLayout()
	dbPath := s.dataPath
	go func() {
		err := deleteRegularWorkspaceRecord(dbPath, w.ID)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.workspaceDelete
			if !p.open || p.generation != generation || p.workspace.ID != w.ID {
				return
			}
			p.busy = false
			if err != nil {
				p.err = fmt.Errorf("Could not delete the Workspace. %v", err)
				return
			}
			p.open = false
			window.DialogDismiss()
			workspaces, readErr := readWorkspaces(dbPath)
			if readErr == nil {
				current.workspaces = workspaces
			} else {
				filtered := current.workspaces[:0]
				for _, item := range current.workspaces {
					if item.ID != w.ID {
						filtered = append(filtered, item)
					}
				}
				current.workspaces = filtered
			}
			// Deleting a Workspace must stop its ticket terminals even when the
			// user is currently viewing another Workspace.
			current.closeWorkspaceTicketToolTerminals(w.ID)
			if current.selectedWorkspace == w.ID {
				current.closeWorkbench()
				current.closeWorkspaceToolTerminals()
				current.selectedWorkspace, current.workspace = "", ""
				current.tickets, current.options, current.selected = nil, nil, nil
				current.archived, current.loading, current.refreshing = false, false, false
				current.workspaceLoading, current.pendingTicketRefresh = false, false
				current.err, current.listError, current.ticketActionError, current.ticketActionNotice = nil, nil, nil, ""
				current.workspaceCheckout = ""
				current.generation++
			}
			current.loadWorkspaceCounts(window)
			current.loadRecentTickets(window)
			if current.repositoryState.loaded {
				current.reloadRepositoriesQuietly(window)
			}
		})
	}()
}

func workspaceDeleteModalConfig(window *gui.Window) appModalConfig {
	s := gui.State[appState](window)
	p := &s.workspaceDelete
	cfg := appModalConfig{ID: "workspace-delete-modal", Title: "Delete workspace", CloseDisabled: p.busy}
	cfg.OnClose = func(ctx gui.EventCtx) { gui.State[appState](ctx.Window).closeWorkspaceDelete(ctx.Window) }
	small := gui.CurrentTheme().TextStyleBodySmall
	muted := small
	muted.Color = mutedIconColor()
	var navigateBack func(int, gui.EventCtx)
	if p.step == 2 && !p.busy && !p.loading {
		navigateBack = func(step int, ctx gui.EventCtx) {
			st := gui.State[appState](ctx.Window)
			if st.workspaceDelete.busy || st.workspaceDelete.loading || step != 1 {
				return
			}
			st.workspaceDelete.step = 1
			st.workspaceDelete.focusTarget = "workspace-delete-archive"
			st.workspaceDelete.err = nil
		}
	}
	body := []gui.View{wizardStepBreadcrumb("workspace-delete-steps", p.step, navigateBack, "Archive tickets", "Delete")}
	if p.err != nil {
		body = append(body, gui.Text(gui.TextCfg{ID: "workspace-delete-error", Text: p.err.Error(), TextStyle: gui.CurrentTheme().TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	if p.loading {
		body = append(body, loadingInline("Loading tickets…"))
	} else if p.step == 1 {
		body = append(body, gui.Text(gui.TextCfg{
			ID: "workspace-delete-archive-note", Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Text: "Active tickets will be moved to the archived folder. Tickets that are not done will be marked cancelled. Done tickets will remain unchanged. No ticket files will be deleted.",
		}))
		if len(p.tickets) > 0 {
			var rows []gui.View
			for _, ticket := range p.tickets {
				rows = append(rows, gui.Row(gui.ContainerCfg{
					Sizing: gui.FillFit, Padding: gui.NewPadding(2, 4, 2, 4), Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
					Content: []gui.View{
						gui.Text(gui.TextCfg{Text: ticket.Title, Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true}),
						gui.Text(gui.TextCfg{Text: ticketStatusLabel(ticket.Status), TextStyle: muted, Sizing: gui.FitFit}),
					},
				}))
			}
			body = append(body, appScrollable(gui.ContainerCfg{
				ID: "workspace-delete-tickets", Sizing: gui.FillFit, MaxHeight: 220, ScrollMode: gui.ScrollVerticalOnly,
				Color: gui.CurrentTheme().ColorInterior, Radius: gui.RadiusPx(2),
			}, gui.NewPadding(3, 6, 3, 6), 0, appJoinListDividers(rows)))
		}
		body = append(body, gui.Text(gui.TextCfg{ID: "workspace-delete-step1-question", Text: "Continue to the Workspace deletion confirmation?", Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	} else {
		body = append(body, gui.Text(gui.TextCfg{
			ID: "workspace-delete-confirm", Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Text: fmt.Sprintf("Delete %s? Linked repository, ticket files, and OpenCode conversations will not be removed.", p.workspace.Name),
		}))
	}
	cfg.Body = body
	left := []gui.View{appModalCancelButton(gui.ButtonCfg{ID: "workspace-delete-cancel", Label: "Cancel", Disabled: p.busy, OnClick: func(ctx gui.EventCtx) {
		gui.State[appState](ctx.Window).closeWorkspaceDelete(ctx.Window)
		ctx.Consume()
	}})}
	var right gui.View
	if p.step == 1 {
		label := "Archive tickets"
		archiveCfg := gui.ButtonCfg{ID: "workspace-delete-archive", Label: label, Disabled: p.busy || p.loading || !p.ticketsLoaded, Loading: p.busy, OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).archiveWorkspaceForDeletion(ctx.Window)
			ctx.Consume()
		}}
		if len(p.tickets) > 0 {
			archiveCfg.Icon = appActionIconCfg("folder", gui.ButtonPrimary)
		} else {
			archiveCfg.Label = "Continue"
		}
		right = appPrimaryButton(archiveCfg)
	} else {
		right = appDangerButton(gui.ButtonCfg{
			ID: "workspace-delete-confirm-button", Label: "Delete workspace",
			Icon:     appActionIconCfg("trash", gui.ButtonDanger),
			Disabled: p.busy || p.loading, Loading: p.busy,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).confirmWorkspaceDeletion(ctx.Window)
				ctx.Consume()
			},
		})
	}
	cfg.Footer = modalFooterLayout(left, []gui.View{right})
	applyModalFocusTarget(window, &p.focusTarget, "")
	return cfg
}
