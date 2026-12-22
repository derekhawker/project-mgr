package ui

import (
	"fmt"
	"strings"

	repoops "github.com/derekhawker/project-mgr/project-manager-go/internal/repositories"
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
	theme := gui.CurrentTheme()
	checkboxDisabled := state.pendingID != "" || state.loading || state.scanning || state.deleting
	var checkbox gui.View
	var trailing gui.View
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
		trailing = gui.Text(gui.TextCfg{
			ID: stableWidgetID("repository-status", repo.ID), Text: status,
			TextStyle: theme.TextStyleBodySmall, Sizing: gui.FitFit,
			Focusable: true, FocusSkip: true,
		})
	} else {
		checkbox = gui.Checkbox(gui.CheckboxCfg{
			ID:       stableWidgetID("repository-enabled", repo.ID),
			A11YCfg:  gui.A11YCfg{A11YLabel: "Enable repository " + repo.Name},
			Selected: repo.Enabled, Disabled: checkboxDisabled,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).changeRepositoryEnabled(ctx.Window, repo)
				ctx.Consume()
			},
		})
		trailing = appIconButton(appIconButtonConfig{
			ID: stableWidgetID("repository-delete", repo.ID), Icon: "trash",
			A11YLabel: "Delete repository " + repo.Name + " from catalog",
			Variant:   gui.ButtonGhost, Size: 26, IconSize: 13, Disabled: checkboxDisabled,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).startRepositoryDeleteMode(repo.ID)
				ctx.Consume()
			},
		})
	}
	nameStyle := theme.TextStyleBody.Bold()
	pathStyle := theme.TextStyleBodySmall
	pathStyle.Color = mutedIconColor()
	label := gui.Wrap(gui.ContainerCfg{
		ID: stableWidgetID("repository-label", repo.ID), Sizing: gui.FillFit,
		Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{
				ID: stableWidgetID("repository-name", repo.ID), Text: repo.Name,
				TextStyle: nameStyle, Mode: gui.TextModeWrap, Sizing: gui.FitFit,
				Focusable: true, FocusSkip: true,
			}),
			gui.Text(gui.TextCfg{
				Text: "—", TextStyle: pathStyle, Sizing: gui.FitFit,
			}),
			gui.Text(gui.TextCfg{
				ID: stableWidgetID("repository-path", repo.ID), Text: repo.Path,
				TextStyle: pathStyle, Mode: gui.TextModeWrap, Sizing: gui.FitFit,
				Focusable: true, FocusSkip: true,
			}),
		},
	})
	return gui.Row(gui.ContainerCfg{
		ID:      stableWidgetID("repository-row", repo.ID),
		Sizing:  gui.FillFit,
		Padding: gui.NewPadding(3, 8, 3, repositoryTreeRowLeft+float32(level)*repositoryTreeIndent),
		Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle,
		Content: []gui.View{repositoryTreeSpacer(), repositoryTreeIconSlot(checkbox), label, trailing},
	})
}

func repositoryFolderRow(id string, label string, a11yLabel string, expanded bool, level int, onToggle func(window *gui.Window)) gui.View {
	chevron := "chevronRight"
	folder := "folder"
	if expanded {
		chevron, folder = "chevron", "folderOpen"
	}
	return appButton(gui.ButtonCfg{
		ID:      id,
		A11YCfg: gui.A11YCfg{A11YLabel: a11yLabel + ", " + map[bool]string{true: "expanded", false: "collapsed"}[expanded]},
		Content: []gui.View{gui.Row(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), VAlign: gui.VAlignMiddle,
			Content: []gui.View{
				appIcon(chevron, repositoryTreeChevronSize, appButtonIconColor(gui.ButtonGhost)),
				repositoryTreeIconSlot(appIcon(folder, 14, appButtonIconColor(gui.ButtonGhost))),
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

func repositoryBranchRows(w *gui.Window, state *repositoryPageState, nodes []*repoops.RepositoryTreeNode, prefix string, level int) []gui.View {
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

func repositoryErrorMessages(state *repositoryPageState) []string {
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
	return messages
}

func repositoryMessageLine(state *repositoryPageState) gui.View {
	theme := gui.CurrentTheme()
	errors := repositoryErrorMessages(state)
	var statuses []string
	if state.scanNotice != "" {
		statuses = append(statuses, state.scanNotice)
	}
	if state.libraryStatus != "" {
		statuses = append(statuses, state.libraryStatus)
	}
	var content []gui.View
	if len(errors) > 0 {
		var lines []gui.View
		for index, message := range errors {
			lines = append(lines, gui.Text(gui.TextCfg{
				ID: fmt.Sprintf("repository-page-error-%d", index), Text: message,
				TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
				Focusable: true, FocusSkip: true,
			}))
		}
		content = append(content, gui.Column(gui.ContainerCfg{
			ID: "repository-page-messages", Sizing: gui.FillFit, Padding: gui.NewPadding(6, 8, 6, 8),
			Spacing: gui.SpacingPx(2), Color: theme.ColorErrorSubtle, Radius: gui.RadiusPx(2),
			Content: lines,
		}))
	}
	if len(statuses) > 0 {
		content = append(content, gui.Text(gui.TextCfg{
			ID: "repository-status-line", Text: strings.Join(statuses, " "),
			TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		}))
	}
	// Reserve a stable message/status line so optimistic repository actions and
	// refresh notices do not shift the loaded tree above the list.
	return gui.Column(gui.ContainerCfg{
		ID: "repository-page-notices", Sizing: gui.FillFit, MinHeight: 18,
		Padding: gui.NoPadding, Spacing: gui.SpacingPx(4), Content: content,
	})
}

// repositoryPage composes the repository directory tree, library location and
// search controls. Action states stay inline or disabled so the loaded list
// keeps its position.
func repositoryPage(w *gui.Window, state *repositoryPageState) gui.View {
	theme := gui.CurrentTheme()
	controlsDisabled := state.loading || state.pendingID != "" || state.scanning
	refreshLoading := state.loading && state.hasSnapshot
	buttonPadding := gui.NewPadding(3, 8, 3, 8)
	scanButton := appLabeledIconButton(appLabeledIconButtonConfig{
		ID: "add-repository-directories", Label: "Add directories", A11YLabel: "Add repository directories",
		Icon: "folderOpen", Variant: gui.ButtonPrimary, Padding: buttonPadding,
		Disabled: state.loading || state.pendingID != "", Loading: state.scanning,
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).openAddDirectoryPicker(ctx.Window)
			ctx.Consume()
		},
	})
	search := gui.Input(gui.InputCfg{
		ID: "repository-search", A11YCfg: gui.A11YCfg{A11YLabel: "Search repositories by name or path"},
		Placeholder: "Search repositories…", Text: state.search, Width: 260,
		OnTextChanged: func(value string, ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).repositoryState.search = value
		},
	})
	refreshButton := appLabeledIconButton(appLabeledIconButtonConfig{
		ID: "refresh-repositories", Label: "Refresh", A11YLabel: "Refresh repositories",
		Icon: "refresh", Padding: buttonPadding, Disabled: controlsDisabled, Loading: refreshLoading,
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).loadRepositories(ctx.Window)
			ctx.Consume()
		},
	})
	toolbar := gui.Row(gui.ContainerCfg{
		ID: "repository-toolbar", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			scanButton,
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}),
			search,
			refreshButton,
		},
	})
	var libraryContents []gui.View
	libraryContents = append(libraryContents,
		gui.Text(gui.TextCfg{
			ID: "repository-library-heading", Text: "Repository library location",
			TextStyle: theme.TextStyleBodySmall.Bold(), Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		}),
		gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, Content: []gui.View{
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
			appLabeledIconButton(appLabeledIconButtonConfig{
				ID: "choose-repository-library", Label: "Choose folder", A11YLabel: "Choose repository library folder",
				Icon: "folder", Padding: buttonPadding, Disabled: state.loading || state.librarySaving,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).chooseRepositoryLibrary(ctx.Window)
					ctx.Consume()
				},
			}),
		}}),
	)
	if state.libraryError != nil {
		libraryContents = append(libraryContents, gui.Text(gui.TextCfg{
			ID: "repository-library-error", Text: "Save repository library location: " + state.libraryError.Error(),
			TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Focusable: true, FocusSkip: true,
		}))
	}
	libraryForm := gui.Column(gui.ContainerCfg{
		ID: "repository-library-form", Sizing: gui.FillFit, Padding: gui.NewPadding(8, 10, 8, 10),
		Spacing: gui.SpacingPx(4), Color: theme.ColorPanel, Radius: gui.RadiusPx(2), Content: libraryContents,
	})
	var bulkActions []gui.View
	if state.deleteMode {
		count := 0
		for _, selected := range state.selectedDelete {
			if selected {
				count++
			}
		}
		selectionText := "Select repositories to delete from the catalog."
		if count > 0 {
			selectionText = fmt.Sprintf("%d selected", count)
		}
		deleteSelected := appLabeledIconButton(appLabeledIconButtonConfig{
			ID: "repository-delete-selected", Label: fmt.Sprintf("Delete selected (%d)", count),
			A11YLabel: fmt.Sprintf("Delete %d selected repositories", count),
			Icon:      "trash", Variant: gui.ButtonDanger, Padding: buttonPadding,
			Disabled: count == 0 || state.deleting, Loading: state.deleting,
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
		})
		bulkActions = append(bulkActions, gui.Row(gui.ContainerCfg{
			ID: "repository-delete-actions", Sizing: gui.FillFit, Padding: gui.NewPadding(6, 8, 6, 8),
			Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
			Color: theme.ColorPanel, Radius: gui.RadiusPx(2),
			Content: []gui.View{
				gui.Text(gui.TextCfg{
					ID: "repository-delete-selection", Text: selectionText,
					TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFill,
					Focusable: true, FocusSkip: true,
				}),
				appButton(gui.ButtonCfg{ID: "repository-delete-cancel", Label: "Cancel", Padding: buttonPadding, Disabled: state.deleting, OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).cancelRepositoryDeleteMode()
					ctx.Consume()
				}}),
				deleteSelected,
			},
		}))
		if state.deleteConfirm {
			bulkActions = append(bulkActions, gui.Column(gui.ContainerCfg{
				ID: "repository-delete-confirm-panel", Sizing: gui.FillFit, Padding: gui.NewPadding(8, 10, 8, 10),
				Spacing: gui.SpacingPx(6), Color: theme.ColorErrorSubtle, Radius: gui.RadiusPx(2),
				Content: []gui.View{
					gui.Text(gui.TextCfg{
						ID: "repository-delete-confirm", Mode: gui.TextModeWrap, Sizing: gui.FillFit,
						Text:      fmt.Sprintf("Delete %d selected repositories from the catalog? They will stay hidden when scanned again. Their files and existing workspace associations will remain.", count),
						Focusable: true, FocusSkip: true,
					}),
					gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle, Content: []gui.View{
						gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}),
						appButton(gui.ButtonCfg{ID: "repository-delete-confirm-cancel", Label: "Cancel", Padding: buttonPadding, Disabled: state.deleting, OnClick: func(ctx gui.EventCtx) {
							p := &gui.State[appState](ctx.Window).repositoryState
							p.deleteConfirm = false
							ctx.Window.InvalidateLayout()
							ctx.Consume()
						}}),
						appLabeledIconButton(appLabeledIconButtonConfig{
							ID: "repository-delete-confirm-button", Label: "Confirm delete", A11YLabel: "Confirm delete selected repositories",
							Icon: "trash", Variant: gui.ButtonDanger, Padding: buttonPadding,
							Disabled: state.deleting, Loading: state.deleting,
							OnClick: func(ctx gui.EventCtx) {
								gui.State[appState](ctx.Window).deleteSelectedRepositories(ctx.Window)
								ctx.Consume()
							},
						}),
					}}),
				},
			}))
		}
	}
	var controlsContent []gui.View
	controlsContent = append(controlsContent, toolbar, libraryForm, repositoryMessageLine(state))
	if len(bulkActions) > 0 {
		controlsContent = append(controlsContent, gui.Column(gui.ContainerCfg{
			ID: "repository-delete-panel", Sizing: gui.FillFit, Padding: gui.NoPadding,
			Spacing: gui.SpacingPx(6), Content: bulkActions,
		}))
	}
	controls := gui.Column(gui.ContainerCfg{
		ID: "repository-controls", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(8), Content: controlsContent,
	})
	content := []gui.View{controls, gui.Separator(gui.SeparatorCfg{Inset: gui.NewPadding(4, 0, 4, 0)})}
	tree := repoops.BuildRepositoryDirectoryTree(state.directories)
	visible := repoops.FilterRepositoryDirectoryTree(tree, state.search)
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
		rows = append(rows, gui.Label(message, theme.TextStyleBodySmall))
	}
	results := gui.View(gui.Column(gui.ContainerCfg{ID: "repository-list", Sizing: gui.FillFill, Scrollable: true, ScrollMode: gui.ScrollVerticalOnly, Padding: gui.NoPadding, Spacing: gui.SpacingPx(3), Content: rows}))
	if state.loading && !state.hasSnapshot {
		results = loadingRows("Loading repositories…", 8)
	}
	content = append(content, results)
	return pageLayout(destinationRepositories, "Repositories", []string{"Settings"}, gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), Content: content}))
}
