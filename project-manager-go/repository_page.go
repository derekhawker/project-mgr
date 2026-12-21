package main

import (
	"fmt"
	"strings"

	"github.com/go-gui-org/go-gui/gui"
)

const (
	repositoryTreeIndent        float32 = 18
	repositoryTreeRowLeft       float32 = 8
	repositoryTreeChevronSize   float32 = 14
	repositoryTreeIconCellWidth float32 = 18
)

func repositoryTreeIconSlot(content ...gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{
		Width: repositoryTreeIconCellWidth, Sizing: gui.FixedFit, Padding: gui.NoPadding,
		HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle, Content: content,
	})
}

func repositoryTreeSpacer() gui.View {
	return gui.Row(gui.ContainerCfg{Width: repositoryTreeChevronSize, Sizing: gui.FixedFit, Padding: gui.NoPadding})
}

func repositoryRowView(w *gui.Window, state *repositoryPageState, repo repository, level int) gui.View {
	checkboxDisabled := state.pendingID != "" || state.loading || state.scanning || state.deleting
	var checkbox gui.View
	var trailing []gui.View
	if state.deleteMode {
		selected := state.selectedDelete[repo.ID]
		checkbox = gui.Checkbox(gui.CheckboxCfg{
			ID:       stableWidgetID("repository-select-delete", repo.ID),
			A11YCfg:  gui.A11YCfg{A11YLabel: "Select repository " + repo.Name + " for deletion"},
			Selected: selected, Disabled: state.deleting,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).toggleRepositoryDelete(repo.ID)
				ctx.Consume()
			},
		})
		status := "Disabled"
		if repo.Enabled {
			status = "Enabled"
		}
		trailing = append(trailing, gui.Label(status, gui.CurrentTheme().TextStyleBodySmall))
	} else {
		checkbox = gui.Checkbox(gui.CheckboxCfg{ID: stableWidgetID("repository-enabled", repo.ID), A11YCfg: gui.A11YCfg{A11YLabel: "Enable repository " + repo.Name}, Selected: repo.Enabled, Disabled: checkboxDisabled, OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).changeRepositoryEnabled(ctx.Window, repo)
			ctx.Consume()
		}})
		trailing = append(trailing, appIconButton(appIconButtonConfig{
			ID: stableWidgetID("repository-delete", repo.ID), Icon: "trash",
			A11YLabel: "Delete repository " + repo.Name + " from catalog", Disabled: checkboxDisabled,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).startRepositoryDeleteMode(repo.ID)
				ctx.Consume()
			},
		}))
	}
	content := []gui.View{
		repositoryTreeSpacer(),
		repositoryTreeIconSlot(checkbox),
		gui.Text(gui.TextCfg{ID: stableWidgetID("repository-label", repo.ID), Text: repo.Name + " — " + repo.Path, Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true}),
	}
	content = append(content, trailing...)
	return gui.Row(gui.ContainerCfg{
		Sizing:  gui.FillFit,
		Padding: gui.NewPadding(2, 8, 2, repositoryTreeRowLeft+float32(level)*repositoryTreeIndent),
		Spacing: gui.SpacingPx(4), VAlign: gui.VAlignMiddle,
		Content: content,
	})
}

func repositoryFolderRow(id string, label string, a11yLabel string, expanded bool, level int, onToggle func(window *gui.Window)) gui.View {
	chevron := "chevronRight"
	folder := "folder"
	if expanded {
		chevron, folder = "chevron", "folderOpen"
	}
	return gui.Button(gui.ButtonCfg{
		ID:      id,
		A11YCfg: gui.A11YCfg{A11YLabel: a11yLabel + ", " + map[bool]string{true: "expanded", false: "collapsed"}[expanded]},
		Content: []gui.View{gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), VAlign: gui.VAlignMiddle,
			Content: []gui.View{
				appIcon(chevron, repositoryTreeChevronSize, mutedIconColor()),
				repositoryTreeIconSlot(appIcon(folder, 14, mutedIconColor())),
				gui.Text(gui.TextCfg{Text: label, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			},
		})},
		Variant: gui.ButtonGhost, Sizing: gui.FillFit,
		Padding:    gui.NewPadding(2, 8, 2, repositoryTreeRowLeft+float32(level)*repositoryTreeIndent),
		SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			onToggle(ctx.Window)
			ctx.Consume()
		},
	})
}

func repositoryBranchRows(w *gui.Window, state *repositoryPageState, nodes []*repositoryTreeNode, prefix string, level int) []gui.View {
	var rows []gui.View
	for _, node := range nodes {
		if node.Kind == "repository" {
			rows = append(rows, repositoryRowView(w, state, node.Repository, level))
			continue
		}
		key := "dir:" + prefix + "/" + node.Name
		expanded := !state.collapsed[key]
		toggle := func(window *gui.Window) {
			p := &gui.State[appState](window).repositoryState
			if p.collapsed == nil {
				p.collapsed = map[string]bool{}
			}
			p.collapsed[key] = !p.collapsed[key]
		}
		rows = append(rows, repositoryFolderRow(stableWidgetID("repository-folder", key), node.Name, "Folder "+node.Name, expanded, level, func(window *gui.Window) { toggle(window) }))
		if expanded {
			rows = append(rows, repositoryBranchRows(w, state, node.Children, prefix+"/"+node.Name, level+1)...)
		}
	}
	return rows
}

func repositoryMessageLine(state *repositoryPageState) gui.View {
	var messages []string
	if state.err != nil {
		message := "Unable to load repositories: " + state.err.Error()
		if state.hasSnapshot {
			message += " (showing previously loaded results)"
		}
		messages = append(messages, message)
	}
	if state.scanError != nil {
		messages = append(messages, "Repository scan: "+state.scanError.Error())
	}
	if state.mutationError != nil {
		messages = append(messages, "Unable to update repository: "+state.mutationError.Error())
	}
	if state.deleteError != nil {
		messages = append(messages, state.deleteError.Error())
	}
	if state.libraryError != nil {
		messages = append(messages, "Save repository library location: "+state.libraryError.Error())
	}
	if state.scanNotice != "" {
		messages = append(messages, state.scanNotice)
	}
	if state.libraryStatus != "" {
		messages = append(messages, state.libraryStatus)
	}
	var content []gui.View
	if len(messages) > 0 {
		content = []gui.View{gui.Label(strings.Join(messages, " "), gui.TextStyle{})}
	}
	return gui.Column(gui.ContainerCfg{ID: "repository-page-messages", Sizing: gui.FillFit, MinHeight: 18, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: content})
}

// repositoryPage composes the repository directory tree, library location and
// search controls. Action states stay inline or disabled so the loaded list
// keeps its position.
func repositoryPage(w *gui.Window, state *repositoryPageState) gui.View {
	controlsDisabled := state.loading || state.pendingID != "" || state.scanning
	refreshLoading := state.loading && state.hasSnapshot
	scanButton := gui.Button(gui.ButtonCfg{
		ID:       "add-repository-directories",
		Label:    "Add directories",
		Variant:  gui.ButtonPrimary,
		Padding:  gui.NewPadding(3, 8, 3, 8),
		Disabled: state.loading || state.pendingID != "",
		Loading:  state.scanning,
		A11YCfg:  gui.A11YCfg{A11YLabel: "Add repository directories"},
		Content:  nil,
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).openAddDirectoryPicker(ctx.Window)
			ctx.Consume()
		},
	})
	libraryForm := gui.Column(gui.ContainerCfg{ID: "repository-library-form", Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), Content: []gui.View{
		gui.Label("Repository library location", gui.CurrentTheme().TextStyleBodySmall),
		gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Content: []gui.View{
			gui.Input(gui.InputCfg{
				ID: "repository-library-path", A11YCfg: gui.A11YCfg{A11YLabel: "Repository library location"},
				Text: state.libraryPath, Sizing: gui.FillFit, Disabled: state.librarySaving || state.loading,
				OnTextChanged: func(value string, ctx gui.EventCtx) {
					current := gui.State[appState](ctx.Window)
					p := &current.repositoryState
					p.libraryPath = value
					p.libraryDirty = value != p.librarySavedPath
					p.libraryError = nil
					current.scheduleRepositoryLibrarySave(ctx.Window)
				},
				OnTextCommit: func(value string, reason gui.InputCommitReason, ctx gui.EventCtx) {
					current := gui.State[appState](ctx.Window)
					current.repositoryState.libraryPath = value
					current.repositoryState.libraryDirty = value != current.repositoryState.librarySavedPath
					current.commitRepositoryLibrary(ctx.Window)
				},
			}),
			gui.Button(gui.ButtonCfg{
				ID: "choose-repository-library", Label: "Choose folder", Padding: gui.NewPadding(3, 8, 3, 8),
				Disabled: state.loading || state.librarySaving,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).chooseRepositoryLibrary(ctx.Window)
					ctx.Consume()
				},
			}),
		}}),
	}})
	var bulkActions []gui.View
	if state.deleteMode {
		count := 0
		for _, selected := range state.selectedDelete {
			if selected {
				count++
			}
		}
		bulkActions = append(bulkActions, gui.Row(gui.ContainerCfg{
			ID: "repository-delete-actions", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 6, 4, 6),
			Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle,
			Color: gui.CurrentTheme().ColorPanel, ColorBorder: gui.CurrentTheme().ColorBorder,
			SizeBorder: gui.BorderPx(1), Radius: gui.RadiusPx(3),
			Content: []gui.View{
				gui.Button(gui.ButtonCfg{ID: "repository-delete-cancel", Label: "Cancel", Padding: gui.NewPadding(3, 8, 3, 8), Disabled: state.deleting, OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).cancelRepositoryDeleteMode()
					ctx.Consume()
				}}),
				gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}),
				gui.Button(gui.ButtonCfg{
					ID: "repository-delete-selected", Label: fmt.Sprintf("Delete selected (%d)", count),
					Variant: gui.ButtonDanger, Padding: gui.NewPadding(3, 8, 3, 8), Disabled: count == 0 || state.deleting,
					Loading: state.deleting,
					OnClick: func(ctx gui.EventCtx) {
						p := &gui.State[appState](ctx.Window).repositoryState
						if p.deleteConfirm {
							gui.State[appState](ctx.Window).deleteSelectedRepositories(ctx.Window)
						} else {
							p.deleteConfirm = true
							ctx.Window.InvalidateLayout()
						}
						ctx.Consume()
					},
				}),
			},
		}))
		if state.deleteConfirm {
			bulkActions = append(bulkActions, gui.Text(gui.TextCfg{
				ID: "repository-delete-confirm", Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				Text: fmt.Sprintf("Delete %d selected repositories from the catalog? They will stay hidden when scanned again. Their files and existing workspace associations will remain.", count),
			}))
			bulkActions = append(bulkActions, gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), Content: []gui.View{
				gui.Button(gui.ButtonCfg{ID: "repository-delete-confirm-cancel", Label: "Cancel", Padding: gui.NewPadding(3, 8, 3, 8), Disabled: state.deleting, OnClick: func(ctx gui.EventCtx) {
					p := &gui.State[appState](ctx.Window).repositoryState
					p.deleteConfirm = false
					ctx.Window.InvalidateLayout()
					ctx.Consume()
				}}),
				gui.Button(gui.ButtonCfg{ID: "repository-delete-confirm-button", Label: "Confirm delete", Variant: gui.ButtonDanger, Padding: gui.NewPadding(3, 8, 3, 8), Disabled: state.deleting, Loading: state.deleting, OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).deleteSelectedRepositories(ctx.Window)
					ctx.Consume()
				}}),
			}}))
		}
	}
	controls := gui.Column(gui.ContainerCfg{ID: "repository-controls", Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), Content: []gui.View{
		gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Content: []gui.View{scanButton}}),
		libraryForm,
		repositoryMessageLine(state),
		gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Content: []gui.View{
			gui.Input(gui.InputCfg{ID: "repository-search", A11YCfg: gui.A11YCfg{A11YLabel: "Search repositories by name or path"}, Placeholder: "Search repositories…", Text: state.search, Sizing: gui.FillFit, OnTextChanged: func(value string, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).repositoryState.search = value
			}}),
			appIconButton(appIconButtonConfig{ID: "refresh-repositories", Icon: "refresh", A11YLabel: "Refresh repositories", Disabled: controlsDisabled, Loading: refreshLoading, OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).loadRepositories(ctx.Window)
				ctx.Consume()
			}}),
		}}),
	}})
	if len(bulkActions) > 0 {
		controls = gui.Column(gui.ContainerCfg{ID: "repository-controls", Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), Content: []gui.View{controls, gui.Column(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), Content: bulkActions})}})
	}
	content := []gui.View{controls, gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(4, 0, 4, 0)})}
	tree := buildRepositoryDirectoryTree(state.directories)
	visible := filterRepositoryDirectoryTree(tree, state.search)
	var rows []gui.View
	for _, root := range visible {
		key := "root:" + root.Path
		expanded := !state.collapsed[key]
		toggle := func(window *gui.Window) {
			p := &gui.State[appState](window).repositoryState
			if p.collapsed == nil {
				p.collapsed = map[string]bool{}
			}
			p.collapsed[key] = !p.collapsed[key]
		}
		rows = append(rows, repositoryFolderRow(stableWidgetID("repository-root", root.Path), root.Path, "Directory "+root.Path, expanded, 0, toggle))
		if expanded {
			rows = append(rows, repositoryBranchRows(w, state, root.Children, root.Path, 1)...)
		}
	}
	if len(rows) == 0 && (!state.loading || state.hasSnapshot) && state.err == nil {
		message := "No directories saved yet."
		if state.search != "" && len(state.directories) > 0 {
			message = "No repositories match this search."
		} else if len(state.directories) > 0 {
			message = "No repositories saved yet."
		}
		rows = append(rows, gui.Label(message, gui.TextStyle{}))
	}
	results := gui.View(gui.Column(gui.ContainerCfg{ID: "repository-list", Sizing: gui.FillFill, Scrollable: true, ScrollMode: gui.ScrollVerticalOnly, Padding: gui.NoPadding, Spacing: gui.SpacingPx(3), Content: rows}))
	if state.loading && !state.hasSnapshot {
		results = loadingRows("Loading repositories…", 8)
	}
	content = append(content, results)
	return pageLayout("Repositories", []string{"Settings"}, gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), Content: content}))
}
