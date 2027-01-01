package ui

import "github.com/go-gui-org/go-gui/gui"

type appEscapeTarget uint8

const (
	appEscapeNone appEscapeTarget = iota
	appEscapePicker
	appEscapeCreate
	appEscapeLabelEditor
	appEscapeWorkspaceRename
	appEscapeWorkspaceDelete
	appEscapeBatch
	appEscapeNewWork
	appEscapeRuleEditor
	appEscapeRulesModal
	appEscapeQuickRequestDelete
)

// activeEscapeTarget is the single classifier for Escape fallback availability
// and close dispatch, so the command guard and close switch cannot drift.
func (s *appState) activeEscapeTarget() appEscapeTarget {
	switch {
	case s.picker.open:
		return appEscapePicker
	case s.create.open:
		return appEscapeCreate
	case s.labelEditor.open:
		return appEscapeLabelEditor
	case s.workspaceRename.open:
		return appEscapeWorkspaceRename
	case s.workspaceDelete.open:
		return appEscapeWorkspaceDelete
	case s.batch.open:
		return appEscapeBatch
	case s.newWork.open:
		return appEscapeNewWork
	case s.changeReview.ruleEditor != nil && s.changeReview.ruleEditor.open:
		return appEscapeRuleEditor
	case s.changeReview.rulesModalOpen:
		return appEscapeRulesModal
	case len(s.quickRequests.confirmDelete) > 0:
		return appEscapeQuickRequestDelete
	}
	return appEscapeNone
}

func (s *appState) appEscapeTargetActive() bool {
	return s.activeEscapeTarget() != appEscapeNone
}

// handleAppEscape routes Escape to the active application modal through its
// guarded close path. Widget-level handlers (such as the Workspace picker
// filter) consume Escape first; this fallback covers the rest of the modal.
func (s *appState) handleAppEscape(window *gui.Window) {
	switch s.activeEscapeTarget() {
	case appEscapePicker:
		s.closeWorkspacePicker(window)
	case appEscapeCreate:
		s.closeCreateDialog(window)
	case appEscapeLabelEditor:
		s.closeTicketLabelEditor(window)
	case appEscapeWorkspaceRename:
		s.closeWorkspaceRename(window)
	case appEscapeWorkspaceDelete:
		s.closeWorkspaceDelete(window)
	case appEscapeBatch:
		s.closeBatchDialog(window)
	case appEscapeNewWork:
		s.closeNewWorkDialog(window)
	case appEscapeRuleEditor:
		s.closeChangeReviewRuleEditor(window)
	case appEscapeRulesModal:
		s.closeChangeReviewRulesModal(window)
	case appEscapeQuickRequestDelete:
		s.quickRequests.confirmDelete = nil
		window.DialogDismiss()
	}
}
