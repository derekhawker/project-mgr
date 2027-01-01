package ui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

func modalTestLayout(t *testing.T, layout *gui.Layout, id string) *gui.Layout {
	t.Helper()
	if layout == nil {
		t.Fatalf("layout missing for %s", id)
	}
	node, ok := layout.FindByID(id)
	if !ok || node == nil || node.Shape == nil {
		t.Fatalf("modal layout %s missing", id)
	}
	return node
}

func modalTestHasDescendant(root *gui.Layout, id string) bool {
	if root == nil {
		return false
	}
	found, ok := root.FindByID(id)
	return ok && found != nil
}

func modalTestOpen(t *testing.T, state *appState, id string, size appModalSize, build func(*gui.Window) appModalConfig) *gui.Window {
	t.Helper()
	w := navigationTestWindow(t, state)
	openAppModal(w, appModalOptions{ID: id, Size: size}, build)
	w.TestRender(nil)
	return w
}

func modalTestInputHeight(t *testing.T, w *gui.Window, id string) float32 {
	t.Helper()
	layout := w.TestRender(nil)
	ids := w.ResolveID(id)
	if len(ids) == 0 {
		t.Fatalf("modal input %s missing: %v", id, w.EffectiveIDs())
	}
	return modalTestLayout(t, layout, ids[0]).Shape.Height
}

func modalTestAssertProgressStrip(t *testing.T, w *gui.Window, modalID, progressLeaf string, wantTexts ...string) {
	t.Helper()
	// Settle the modal open tween so border render commands land at their
	// final geometry.
	w.TestStep(250 * time.Millisecond)
	layout := w.TestRender(nil)
	rootIDs := w.ResolveID(modalID)
	headerIDs := w.ResolveID(modalID + "-header")
	bodyIDs := w.ResolveID(modalID + "-body")
	progressIDs := w.ResolveID(progressLeaf)
	if len(rootIDs) == 0 || len(headerIDs) == 0 || len(bodyIDs) == 0 || len(progressIDs) == 0 {
		t.Fatalf("modal %s progress parts missing: %v", modalID, w.EffectiveIDs())
	}
	root := modalTestLayout(t, layout, rootIDs[0])
	header := modalTestLayout(t, layout, headerIDs[0])
	body := modalTestLayout(t, layout, bodyIDs[0])
	progress := modalTestLayout(t, layout, progressIDs[0])
	if modalTestHasDescendant(body, progressIDs[0]) {
		t.Fatalf("%s progress must not scroll inside the body", modalID)
	}
	if !progress.Shape.Color.Eq(torOSProgressStripFill) {
		t.Fatalf("%s progress fill = %+v, want %+v", modalID, progress.Shape.Color, torOSProgressStripFill)
	}
	if progress.Shape.Y < header.Shape.Y+header.Shape.Height-0.5 || progress.Shape.Y > header.Shape.Y+header.Shape.Height+0.5 {
		t.Fatalf("%s progress y=%.1f, want directly below header bottom=%.1f",
			modalID, progress.Shape.Y, header.Shape.Y+header.Shape.Height)
	}
	if progress.Shape.X > root.Shape.X+2 || progress.Shape.Width < root.Shape.Width-2 {
		t.Fatalf("%s progress x=%.1f width=%.1f, want full modal width %.1f",
			modalID, progress.Shape.X, progress.Shape.Width, root.Shape.Width)
	}
	for _, text := range wantTexts {
		node := layoutByExactText(progress, text)
		if node == nil || node.Shape == nil || node.Shape.TC == nil || node.Shape.TC.TextStyle == nil {
			t.Fatalf("%s progress strip should contain progress text %q", modalID, text)
		}
		if !node.Shape.TC.TextStyle.Color.Eq(torOSProgressStripInk) {
			t.Fatalf("%s progress text %q color = %+v, want %+v",
				modalID, text, node.Shape.TC.TextStyle.Color, torOSProgressStripInk)
		}
	}
	borderRules := 0
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gui.RenderRect && cmd.Color.Eq(torOSProgressStripBorder) &&
			(cmd.Y == progress.Shape.Y || cmd.Y == progress.Shape.Y+progress.Shape.Height-1) {
			borderRules++
		}
	}
	if borderRules < 2 {
		t.Fatalf("%s progress strip should paint black top and bottom borders, found %d rules", modalID, borderRules)
	}
}

func modalTestLines(count int) string {
	var builder strings.Builder
	for index := 0; index < count; index++ {
		fmt.Fprintf(&builder, "Line %d of wrapped modal content long enough to wrap across the field width\n", index+1)
	}
	return builder.String()
}

func modalTestAssertAutoGrowAcrossText(t *testing.T, w *gui.Window, id string, minHeight, maxHeight float32, moderateLines int, setText func(string)) {
	t.Helper()
	setText("Short")
	if got := modalTestInputHeight(t, w, id); got != minHeight {
		t.Fatalf("%s short-text height = %.1f, want minimum %.1f", id, got, minHeight)
	}
	setText(modalTestLines(moderateLines))
	moderate := modalTestInputHeight(t, w, id)
	if moderate <= minHeight || moderate >= maxHeight {
		t.Fatalf("%s moderate-text height = %.1f, want between %.1f and %.1f", id, moderate, minHeight, maxHeight)
	}
	setText(modalTestLines(60))
	if got := modalTestInputHeight(t, w, id); got != maxHeight {
		t.Fatalf("%s long-text height = %.1f, want cap %.1f", id, got, maxHeight)
	}
	setText("Short")
	if got := modalTestInputHeight(t, w, id); got != minHeight {
		t.Fatalf("%s cleared-text height = %.1f, want minimum %.1f", id, got, minHeight)
	}
}

func TestAppModalHeightDefaultsToContentAndCapsToViewport(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	openModal := func(id string, rows int) {
		openAppModal(w, appModalOptions{ID: id, Size: appModalSizeExtraLarge}, func(*gui.Window) appModalConfig {
			body := make([]gui.View, 0, rows)
			for index := 0; index < rows; index++ {
				body = append(body, gui.Label(fmt.Sprintf("Body row %d", index), gui.TextStyle{}))
			}
			return appModalConfig{
				ID: id, Title: "Auto height",
				Body:   body,
				Footer: []gui.View{gui.Button(gui.ButtonCfg{ID: id + "-close-footer", Label: "Close"})},
			}
		})
	}
	modalHeight := func(id string) float32 {
		t.Helper()
		layout := w.TestRender(nil)
		ids := w.ResolveID(id)
		if len(ids) == 0 {
			t.Fatalf("modal %s missing", id)
		}
		return modalTestLayout(t, layout, ids[0]).Shape.Height
	}

	openModal("auto-height-short", 2)
	shortHeight := modalHeight("auto-height-short")
	if shortHeight <= 0 || shortHeight >= 400 {
		t.Fatalf("short auto-height modal height = %.1f, want compact content-driven height", shortHeight)
	}

	openModal("auto-height-tall", 80)
	tallLayout := w.TestRender(nil)
	tallIDs := w.ResolveID("auto-height-tall")
	if len(tallIDs) == 0 {
		t.Fatal("tall modal missing")
	}
	tall := modalTestLayout(t, tallLayout, tallIDs[0])
	_, windowHeight := w.WindowSize()
	maxHeight := float32(windowHeight) - 48
	if tall.Shape.Height <= shortHeight || tall.Shape.Height > maxHeight {
		t.Fatalf("tall auto-height modal height = %.1f, want > %.1f and <= viewport cap %.1f",
			tall.Shape.Height, shortHeight, maxHeight)
	}
	if tall.Shape.Y < 24 || tall.Shape.Y+tall.Shape.Height > float32(windowHeight)-24 {
		t.Fatalf("tall modal y=%.1f height=%.1f should leave 24px viewport inset in %.0fpx window",
			tall.Shape.Y, tall.Shape.Height, float32(windowHeight))
	}
	bodyIDs := w.ResolveID("auto-height-tall-body")
	if len(bodyIDs) == 0 {
		t.Fatal("tall modal body missing")
	}
	if overflow, ok := w.ScrollOverflowY(bodyIDs[0]); !ok || overflow <= 0 {
		t.Fatalf("tall modal body should scroll when capped: overflow=%.1f ok=%v", overflow, ok)
	}

	// The viewport cap follows a window resize instead of freezing at open.
	w.EventFn(&gui.Event{Type: gui.EventResized, WindowWidth: 1100, WindowHeight: 400})
	tallLayout = w.TestRender(nil)
	tall = modalTestLayout(t, tallLayout, tallIDs[0])
	if tall.Shape.Y < 24 || tall.Shape.Y+tall.Shape.Height > 400-24 {
		t.Fatalf("resized tall modal y=%.1f height=%.1f should stay inside 400px window with 24px inset",
			tall.Shape.Y, tall.Shape.Height)
	}

	// A per-usage fixed height applies when it fits and clamps on short windows.
	fw := navigationTestWindow(t, navigationTestState(t))
	openAppModal(fw, appModalOptions{ID: "preferred-height-modal", Size: appModalSizeMedium, Height: 500}, func(*gui.Window) appModalConfig {
		return appModalConfig{
			ID: "preferred-height-modal", Title: "Preferred height",
			Body: []gui.View{gui.Label("Body", gui.TextStyle{})},
		}
	})
	fixedLayout := fw.TestRender(nil)
	fixedIDs := fw.ResolveID("preferred-height-modal")
	if len(fixedIDs) == 0 {
		t.Fatal("preferred-height modal missing")
	}
	fixed := modalTestLayout(t, fixedLayout, fixedIDs[0])
	if fixed.Shape.Height != 500 {
		t.Fatalf("preferred modal height = %.1f, want 500 in tall window", fixed.Shape.Height)
	}
	fw.EventFn(&gui.Event{Type: gui.EventResized, WindowWidth: 1100, WindowHeight: 400})
	fixed = modalTestLayout(t, fw.TestRender(nil), fixedIDs[0])
	if fixed.Shape.Height > 400-48 {
		t.Fatalf("preferred modal height = %.1f, want <= %d in 400px window", fixed.Shape.Height, 400-48)
	}
	fw.EventFn(&gui.Event{Type: gui.EventResized, WindowWidth: 1100, WindowHeight: 720})
	fixed = modalTestLayout(t, fw.TestRender(nil), fixedIDs[0])
	if fixed.Shape.Height != 500 {
		t.Fatalf("preferred modal height = %.1f after restoring window, want 500", fixed.Shape.Height)
	}
}

func TestAppModalPinnedRegionsStayFixedWhileBodyScrolls(t *testing.T) {
	tall := make([]gui.View, 0, 40)
	for i := 0; i < 40; i++ {
		tall = append(tall, gui.Label(fmt.Sprintf("Body row %d", i), gui.TextStyle{}))
	}
	state := &appState{}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 520, Height: 420,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View {
				return appModalView(appModalConfig{
					ID:    "test-modal",
					Title: "Pinned regions",
					PinnedTop: []gui.View{
						gui.Label("Status slot", gui.TextStyle{}),
					},
					Body: tall,
					PinnedBottom: []gui.View{
						appSwitch(gui.SwitchCfg{ID: "test-pinned-choice", Label: "Keep visible"}),
					},
					Footer: []gui.View{
						appActionButton(gui.ButtonCfg{ID: "test-footer-action", Label: "Close"}),
					},
				})
			})
		},
	})
	layout := w.TestRender(nil)
	topID := w.ResolveID("test-modal-pinned-top")
	bodyID := w.ResolveID("test-modal-body")
	bottomID := w.ResolveID("test-modal-pinned-bottom")
	footerID := w.ResolveID("test-modal-footer")
	if len(topID) == 0 || len(bodyID) == 0 || len(bottomID) == 0 || len(footerID) == 0 {
		t.Fatalf("modal regions missing: %v", w.EffectiveIDs())
	}
	top := modalTestLayout(t, layout, topID[0])
	body := modalTestLayout(t, layout, bodyID[0])
	bottom := modalTestLayout(t, layout, bottomID[0])
	footer := modalTestLayout(t, layout, footerID[0])
	if !body.Shape.Scrollable {
		t.Fatal("modal body should be vertically scrollable")
	}
	if top.Shape.Scrollable || bottom.Shape.Scrollable || footer.Shape.Scrollable {
		t.Fatal("pinned modal regions must not scroll with the body")
	}
	if top.Shape.Y+top.Shape.Height > body.Shape.Y+0.01 ||
		body.Shape.Y+body.Shape.Height > bottom.Shape.Y+0.01 ||
		bottom.Shape.Y+bottom.Shape.Height > footer.Shape.Y+0.01 {
		t.Fatalf("modal regions overlap or out of order: top=%+v body=%+v bottom=%+v footer=%+v",
			top.Shape, body.Shape, bottom.Shape, footer.Shape)
	}
	before := []float32{top.Shape.Y, body.Shape.Y, body.Shape.Height, bottom.Shape.Y, footer.Shape.Y}
	if err := w.TestScroll(bodyID[0], 0, -120); err != nil {
		t.Fatalf("scroll modal body: %v", err)
	}
	if _, offsetY, err := w.TestScrollOffset(bodyID[0]); err != nil || offsetY >= 0 {
		t.Fatalf("modal body did not scroll: offsetY=%v err=%v", offsetY, err)
	}
	layout = w.TestRender(nil)
	top = modalTestLayout(t, layout, topID[0])
	body = modalTestLayout(t, layout, bodyID[0])
	bottom = modalTestLayout(t, layout, bottomID[0])
	footer = modalTestLayout(t, layout, footerID[0])
	after := []float32{top.Shape.Y, body.Shape.Y, body.Shape.Height, bottom.Shape.Y, footer.Shape.Y}
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("pinned region geometry moved after body scroll: before=%v after=%v", before, after)
		}
	}
}

func TestCreateTicketModalPinsStatusAndAutoGrowsMultilineInputs(t *testing.T) {
	state := navigationTestState(t)
	w := navigationTestWindow(t, state)
	state.openCreateDialog(w, state.workspaces[0])
	layout := w.TestRender(nil)

	topID := w.ResolveID("create-ticket-modal-pinned-top")
	bodyID := w.ResolveID("create-ticket-modal-body")
	bottomID := w.ResolveID("create-ticket-modal-pinned-bottom")
	footerID := w.ResolveID("create-ticket-modal-footer")
	if len(topID) == 0 || len(bodyID) == 0 || len(bottomID) == 0 || len(footerID) == 0 {
		t.Fatalf("create modal regions missing: %v", w.EffectiveIDs())
	}
	top := modalTestLayout(t, layout, topID[0])
	body := modalTestLayout(t, layout, bodyID[0])
	bottom := modalTestLayout(t, layout, bottomID[0])
	footer := modalTestLayout(t, layout, footerID[0])
	if top.Shape.Y+top.Shape.Height > body.Shape.Y+0.01 ||
		body.Shape.Y+body.Shape.Height > bottom.Shape.Y+0.01 ||
		bottom.Shape.Y+bottom.Shape.Height > footer.Shape.Y+0.01 {
		t.Fatalf("create modal regions out of order: top=%+v body=%+v bottom=%+v footer=%+v",
			top.Shape, body.Shape, bottom.Shape, footer.Shape)
	}
	if !body.Shape.Scrollable {
		t.Fatal("create modal body should be scrollable")
	}

	stepsID := w.ResolveID("create-ticket-steps")
	switchID := w.ResolveID("create-ticket-start-work")
	if len(stepsID) == 0 || len(switchID) == 0 {
		t.Fatalf("create modal pinned content missing: %v", w.EffectiveIDs())
	}
	if !modalTestHasDescendant(top, stepsID[0]) {
		t.Fatal("step indicator should be in pinned top")
	}
	if !modalTestHasDescendant(bottom, switchID[0]) {
		t.Fatal("start-work switch should be in pinned bottom")
	}
	if modalTestHasDescendant(body, switchID[0]) || modalTestHasDescendant(footer, switchID[0]) {
		t.Fatal("start-work switch must not scroll in the body or sit in the footer")
	}
	if !portsTestHasText(top, "Workspace: Alpha") {
		t.Fatal("pinned top should show the Workspace label")
	}

	modalTestAssertAutoGrowAcrossText(t, w, "create-ticket-idea", 120, 220, 8, func(value string) {
		state.create.idea = value
	})

	state.create.error = errors.New("the proposal service failed")
	state.create.generating = true
	state.create.steps = "review"
	state.create.sourceSessionID = "ses_source"
	state.create.workspaceOptions = []workspace{state.workspaces[0], state.workspaces[1]}
	state.create.activity = []proposalActivityItem{
		{CallID: "call-1", Tool: "read", Status: "completed"},
		{CallID: "call-2", Tool: "grep", Status: "completed"},
		{CallID: "call-3", Tool: "glob", Status: "completed"},
		{CallID: "call-4", Tool: "edit", Status: "started"},
	}
	state.create.title = "A review title"
	state.create.body = "Short body"
	// Settle the modal open tween so the strip's geometry and border rules
	// are rendered at their final positions.
	w.TestStep(250 * time.Millisecond)
	layout = w.TestRender(nil)
	if !portsTestHasText(layout, "the proposal service failed") {
		t.Fatal("error should be visible in the create modal")
	}
	errorIDs := w.ResolveID("create-ticket-error")
	progressIDs := w.ResolveID("create-proposal-progress")
	headerIDs := w.ResolveID("create-ticket-modal-header")
	rootIDs := w.ResolveID("create-ticket-modal")
	if len(errorIDs) == 0 || len(progressIDs) == 0 || len(headerIDs) == 0 || len(rootIDs) == 0 {
		t.Fatalf("error/progress/header/root missing: %v", w.EffectiveIDs())
	}
	top = modalTestLayout(t, layout, topID[0])
	body = modalTestLayout(t, layout, bodyID[0])
	bottom = modalTestLayout(t, layout, bottomID[0])
	footer = modalTestLayout(t, layout, footerID[0])
	progress := modalTestLayout(t, layout, progressIDs[0])
	header := modalTestLayout(t, layout, headerIDs[0])
	root := modalTestLayout(t, layout, rootIDs[0])
	if !modalTestHasDescendant(top, errorIDs[0]) {
		t.Fatal("error should stay in pinned top")
	}
	if modalTestHasDescendant(body, errorIDs[0]) || modalTestHasDescendant(top, progressIDs[0]) || modalTestHasDescendant(body, progressIDs[0]) {
		t.Fatal("error must not scroll in the body and progress must not sit in pinned top or body")
	}
	if !progress.Shape.Color.Eq(torOSProgressStripFill) {
		t.Fatalf("progress strip fill = %+v, want %+v", progress.Shape.Color, torOSProgressStripFill)
	}
	if progress.Shape.Y < header.Shape.Y+header.Shape.Height-0.5 || progress.Shape.Y > header.Shape.Y+header.Shape.Height+0.5 {
		t.Fatalf("progress strip y=%.1f, want directly below header bottom=%.1f",
			progress.Shape.Y, header.Shape.Y+header.Shape.Height)
	}
	if progress.Shape.X > root.Shape.X+2 || progress.Shape.Width < root.Shape.Width-2 {
		t.Fatalf("progress strip x=%.1f width=%.1f, want full modal width %.1f",
			progress.Shape.X, progress.Shape.Width, root.Shape.Width)
	}
	if progress.Shape.Y+progress.Shape.Height > top.Shape.Y+0.5 {
		t.Fatalf("progress strip bottom=%.1f should sit above pinned top y=%.1f",
			progress.Shape.Y+progress.Shape.Height, top.Shape.Y)
	}
	for _, text := range []string{"Preparing ticket proposal", "Reviewing project guidance", "Researching workspace context", "In progress"} {
		node := layoutByExactText(progress, text)
		if node == nil || node.Shape == nil || node.Shape.TC == nil || node.Shape.TC.TextStyle == nil {
			t.Fatalf("progress strip should contain progress text %q", text)
		}
		if !node.Shape.TC.TextStyle.Color.Eq(torOSProgressStripInk) {
			t.Fatalf("progress text %q color = %+v, want %+v", text, node.Shape.TC.TextStyle.Color, torOSProgressStripInk)
		}
	}
	borderRules := 0
	for _, cmd := range w.Renderers() {
		if cmd.Kind == gui.RenderRect && cmd.Color.Eq(torOSProgressStripBorder) &&
			(cmd.Y == progress.Shape.Y || cmd.Y == progress.Shape.Y+progress.Shape.Height-1) {
			borderRules++
		}
	}
	if borderRules < 2 {
		t.Fatalf("progress strip should paint black top and bottom borders, found %d rules", borderRules)
	}
	if !modalTestHasDescendant(bottom, switchID[0]) {
		t.Fatal("start-work switch should stay in pinned bottom on the review step")
	}
	modalTestAssertAutoGrowAcrossText(t, w, "create-ticket-body", 140, 320, 12, func(value string) {
		state.create.body = value
	})
	state.create.body = modalTestLines(60)
	layout = w.TestRender(nil)
	bodyHeightIDs := w.ResolveID("create-ticket-body")
	if len(bodyHeightIDs) == 0 {
		t.Fatalf("input create-ticket-body missing: %v", w.EffectiveIDs())
	}
	if got := modalTestLayout(t, layout, bodyHeightIDs[0]).Shape.Height; got != 320 {
		t.Fatalf("create-ticket-body long-text height = %.1f, want cap 320", got)
	}
	top = modalTestLayout(t, layout, topID[0])
	body = modalTestLayout(t, layout, bodyID[0])
	bottom = modalTestLayout(t, layout, bottomID[0])
	footer = modalTestLayout(t, layout, footerID[0])
	if top.Shape.Y+top.Shape.Height > body.Shape.Y+0.01 ||
		body.Shape.Y+body.Shape.Height > bottom.Shape.Y+0.01 ||
		bottom.Shape.Y+bottom.Shape.Height > footer.Shape.Y+0.01 {
		t.Fatalf("create modal regions out of order on review step: top=%+v body=%+v bottom=%+v footer=%+v",
			top.Shape, body.Shape, bottom.Shape, footer.Shape)
	}
	if footer.Shape.Y+footer.Shape.Height > 720.01 {
		t.Fatalf("create modal footer should remain inside the window: bottom=%.1f", footer.Shape.Y+footer.Shape.Height)
	}

	beforeScroll := []float32{
		top.Shape.Y, top.Shape.Height, body.Shape.Y, body.Shape.Height,
		bottom.Shape.Y, bottom.Shape.Height, footer.Shape.Y, footer.Shape.Height,
	}
	if err := w.TestScroll(bodyID[0], 0, -120); err != nil {
		t.Fatalf("scroll create-ticket modal body: %v", err)
	}
	if _, offsetY, err := w.TestScrollOffset(bodyID[0]); err != nil || offsetY >= 0 {
		t.Fatalf("create-ticket modal body did not scroll: offsetY=%v err=%v", offsetY, err)
	}
	layout = w.TestRender(nil)
	top = modalTestLayout(t, layout, topID[0])
	body = modalTestLayout(t, layout, bodyID[0])
	bottom = modalTestLayout(t, layout, bottomID[0])
	footer = modalTestLayout(t, layout, footerID[0])
	afterScroll := []float32{
		top.Shape.Y, top.Shape.Height, body.Shape.Y, body.Shape.Height,
		bottom.Shape.Y, bottom.Shape.Height, footer.Shape.Y, footer.Shape.Height,
	}
	for i := range beforeScroll {
		if beforeScroll[i] != afterScroll[i] {
			t.Fatalf("create-ticket pinned region geometry moved after body scroll: before=%v after=%v", beforeScroll, afterScroll)
		}
	}
}

func TestBatchTicketsModalMultilineInputsAutoGrow(t *testing.T) {
	state := navigationTestState(t)
	ws := state.workspaces[0]
	state.batch = batchTicketState{
		open: true, step: "idea", workspaceID: ws.ID, workspace: ws,
		generation: 2, selected: "draft:0", idea: "Short idea",
	}
	w := modalTestOpen(t, state, "batch-tickets-modal", appModalSizeExtraLarge, batchTicketModalConfig)
	modalTestAssertAutoGrowAcrossText(t, w, "batch-ticket-idea", 140, 260, 8, func(value string) {
		state.batch.idea = value
	})

	state.batch.step = "review"
	state.batch.drafts = []batchTicketDraft{{Title: "Review title", Body: "Short body"}}
	state.batch.selected = "draft:0"
	w.TestRender(nil)
	modalTestAssertAutoGrowAcrossText(t, w, "batch-ticket-body", 140, 280, 5, func(value string) {
		state.batch.drafts[0].Body = value
	})
}

func TestCreateWorkspaceModalDescriptionAutoGrows(t *testing.T) {
	state := navigationTestState(t)
	state.newWork = newWorkState{
		open: true, mode: "workspace", step: "workspace",
		repoChoice: emptyWorkspaceChoice, workspaceDescription: "Short description",
		generation: 3,
	}
	w := modalTestOpen(t, state, "new-work-modal", appModalSizeLarge, newWorkModalConfig)
	modalTestAssertAutoGrowAcrossText(t, w, "workspace-create-description", 72, 160, 5, func(value string) {
		state.newWork.workspaceDescription = value
	})
}

func TestNewQuickRequestModalPromptInputsAutoGrow(t *testing.T) {
	state := navigationTestState(t)
	state.newWork = newWorkState{
		open: true, mode: "quick_request", step: "capture",
		prompt: "Short prompt", generation: 4,
	}
	w := modalTestOpen(t, state, "new-work-modal", appModalSizeLarge, newWorkModalConfig)
	modalTestAssertAutoGrowAcrossText(t, w, "new-work-prompt", 140, 280, 8, func(value string) {
		state.newWork.prompt = value
	})

	state.newWork.step = "review"
	state.newWork.promptChoice = "suggested"
	state.newWork.summary = "Review title"
	state.newWork.suggested = "Short suggested prompt"
	state.newWork.original = "Short original prompt"
	w.TestRender(nil)
	modalTestAssertAutoGrowAcrossText(t, w, "quick-request-prompt-suggested", 120, 240, 8, func(value string) {
		state.newWork.suggested = value
	})

	state.newWork.promptChoice = "original"
	w.TestRender(nil)
	modalTestAssertAutoGrowAcrossText(t, w, "quick-request-prompt-original", 120, 240, 8, func(value string) {
		state.newWork.original = value
	})
}
