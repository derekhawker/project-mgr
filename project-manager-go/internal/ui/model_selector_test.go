package ui

import (
	"fmt"
	"strings"
	"testing"

	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	"github.com/go-gui-org/go-gui/gui"
)

func modelSelectorTestCatalog() []opencode.ModelCatalogEntry {
	return []opencode.ModelCatalogEntry{
		{ProviderID: "openai", ID: "shared-model", Name: "Shared Model", Enabled: true},
		{ProviderID: "openai", ID: "gpt-5", Name: "GPT-5", Enabled: true},
		{ProviderID: "opencode", ID: "qwen-free", Name: "Qwen Free", Enabled: true},
		{ProviderID: "opencode", ID: "deepseek-free", Name: "DeepSeek Free", Enabled: true},
		{ProviderID: "openrouter", ID: "openai/shared-model", Name: "Shared Model", Enabled: true},
		{ProviderID: "openrouter", ID: "openai/another", Name: "Another Model", Enabled: true},
		{ProviderID: "openrouter", ID: "google/gemini", Name: "Gemini", Enabled: true},
		{ProviderID: "openrouter", ID: "anthropic/claude", Name: "Claude", Enabled: true},
		{ProviderID: "openrouter", ID: "z-ai/glm", Name: "GLM", Enabled: true},
		{ProviderID: "openrouter", ID: "openrouter/auto", Name: "Auto", Enabled: true},
	}
}

func modelSelectorTestOpenDefaultDropdown(t *testing.T, current string, catalog []opencode.ModelCatalogEntry) (*appState, *gui.Window) {
	t.Helper()
	state := navigationTestState(t)
	state.model = modelState{loaded: true, current: current, catalog: catalog}
	w := navigationTestWindow(t, state)
	navigationTestOpenSettingsModels(t, w)
	navigationTestClick(t, w, "default-model")
	return state, w
}

func modelSelectorTestHeadingID(selectorID, key string) string {
	return stableWidgetID("dropdown-group", selectorID+"\x00"+key)
}

func modelSelectorTestOptionID(selectorID, value string) string {
	return stableWidgetID("dropdown-option", selectorID+"\x00"+value)
}

func modelSelectorTestNode(t *testing.T, layout *gui.Layout, w *gui.Window, id string) *gui.Layout {
	t.Helper()
	ids := w.ResolveID(id)
	if len(ids) == 0 {
		t.Fatalf("missing widget %q in layout; ids: %v", id, w.EffectiveIDs())
	}
	node, ok := layout.FindByID(ids[0])
	if !ok || node == nil || node.Shape == nil {
		t.Fatalf("layout missing for %q", id)
	}
	return node
}

func modelSelectorTestNodeText(t *testing.T, layout *gui.Layout, w *gui.Window, id string) string {
	t.Helper()
	node := modelSelectorTestNode(t, layout, w, id)
	var collect func(*gui.Layout) string
	collect = func(current *gui.Layout) string {
		if current == nil {
			return ""
		}
		if current.Shape != nil && current.Shape.TC != nil && current.Shape.TC.Text != "" {
			return current.Shape.TC.Text
		}
		for index := range current.Children {
			if text := collect(&current.Children[index]); text != "" {
				return text
			}
		}
		return ""
	}
	return collect(node)
}

func modelSelectorTestHasNode(w *gui.Window, layout *gui.Layout, id string) bool {
	ids := w.ResolveID(id)
	if len(ids) == 0 {
		return false
	}
	node, ok := layout.FindByID(ids[0])
	return ok && node != nil
}

func TestDefaultModelDropdownGroupsByProviderCompany(t *testing.T) {
	_, w := modelSelectorTestOpenDefaultDropdown(t, "openai/shared-model", modelSelectorTestCatalog())
	layout := w.TestRender(nil)

	expectedGroups := []struct {
		key   string
		label string
	}{
		{"openai/openai", "OpenAI"},
		{"opencode/opencode", "OpenCode"},
		{"openrouter/openrouter", "OpenRouter"},
		{"openrouter/anthropic", "OpenRouter · Anthropic"},
		{"openrouter/google", "OpenRouter · Google"},
		{"openrouter/openai", "OpenRouter · OpenAI"},
		{"openrouter/z-ai", "OpenRouter · Z.ai"},
	}
	prevY := float32(-1)
	headingY := map[string]float32{}
	for _, expected := range expectedGroups {
		heading := modelSelectorTestNode(t, layout, w, modelSelectorTestHeadingID("default-model", expected.key))
		if heading.Shape.A11YRole != gui.AccessRoleHeading {
			t.Fatalf("group %s heading role = %v, want heading", expected.key, heading.Shape.A11YRole)
		}
		if got := modelSelectorTestNodeText(t, layout, w, modelSelectorTestHeadingID("default-model", expected.key)); got != expected.label {
			t.Fatalf("group %s heading = %q, want %q", expected.key, got, expected.label)
		}
		if heading.Shape.Y <= prevY {
			t.Fatalf("group %s heading y=%.1f did not sort after previous heading y=%.1f", expected.key, heading.Shape.Y, prevY)
		}
		prevY = heading.Shape.Y
		headingY[expected.key] = heading.Shape.Y
	}

	gpt5 := modelSelectorTestNode(t, layout, w, modelSelectorTestOptionID("default-model", "openai/gpt-5"))
	directShared := modelSelectorTestNode(t, layout, w, modelSelectorTestOptionID("default-model", "openai/shared-model"))
	if !(headingY["openai/openai"] < gpt5.Shape.Y && gpt5.Shape.Y < directShared.Shape.Y && directShared.Shape.Y < headingY["opencode/opencode"]) {
		t.Fatalf("OpenAI model order/placement wrong: heading=%.1f gpt5=%.1f shared=%.1f next=%.1f",
			headingY["openai/openai"], gpt5.Shape.Y, directShared.Shape.Y, headingY["opencode/opencode"])
	}
	another := modelSelectorTestNode(t, layout, w, modelSelectorTestOptionID("default-model", "openrouter/openai/another"))
	routerShared := modelSelectorTestNode(t, layout, w, modelSelectorTestOptionID("default-model", "openrouter/openai/shared-model"))
	if !(headingY["openrouter/openai"] < another.Shape.Y && another.Shape.Y < routerShared.Shape.Y &&
		routerShared.Shape.Y < headingY["openrouter/z-ai"]) {
		t.Fatalf("OpenRouter · OpenAI model order/placement wrong: heading=%.1f another=%.1f shared=%.1f next=%.1f",
			headingY["openrouter/openai"], another.Shape.Y, routerShared.Shape.Y, headingY["openrouter/z-ai"])
	}

	if got := modelSelectorTestNodeText(t, layout, w, modelSelectorTestOptionID("default-model", "openai/shared-model")); got != "Shared Model (openai/shared-model)" {
		t.Fatalf("direct OpenAI duplicate label = %q", got)
	}
	if got := modelSelectorTestNodeText(t, layout, w, modelSelectorTestOptionID("default-model", "openrouter/openai/shared-model")); got != "Shared Model (openrouter/openai/shared-model)" {
		t.Fatalf("OpenRouter duplicate label = %q", got)
	}
}

func TestDefaultModelDropdownFiltersByProviderCompanyAndModel(t *testing.T) {
	allHeadings := []string{
		"openai/openai", "opencode/opencode", "openrouter/openrouter",
		"openrouter/anthropic", "openrouter/google", "openrouter/openai", "openrouter/z-ai",
	}
	allOptions := []string{
		"openai/shared-model", "openai/gpt-5", "opencode/qwen-free", "opencode/deepseek-free",
		"openrouter/openai/shared-model", "openrouter/openai/another",
		"openrouter/google/gemini", "openrouter/anthropic/claude", "openrouter/z-ai/glm",
		"openrouter/openrouter/auto",
	}
	cases := []struct {
		name            string
		query           string
		visibleHeadings []string
		hiddenHeadings  []string
		visibleOptions  []string
		hiddenOptions   []string
		noMatch         bool
	}{
		{
			name: "company slug", query: "z-ai",
			visibleHeadings: []string{"openrouter/z-ai"},
			hiddenHeadings:  []string{"openai/openai", "opencode/opencode", "openrouter/anthropic", "openrouter/google", "openrouter/openai", "openrouter/openrouter"},
			visibleOptions:  []string{"openrouter/z-ai/glm"},
			hiddenOptions:   []string{"openai/shared-model", "openrouter/openai/shared-model", "openrouter/google/gemini"},
		},
		{
			name: "company display name", query: "google",
			visibleHeadings: []string{"openrouter/google"},
			hiddenHeadings:  []string{"openai/openai", "opencode/opencode", "openrouter/anthropic", "openrouter/openai"},
			visibleOptions:  []string{"openrouter/google/gemini"},
			hiddenOptions:   []string{"openai/shared-model", "openrouter/openai/shared-model"},
		},
		{
			name: "heading match keeps all models", query: "openrouter · openai",
			visibleHeadings: []string{"openrouter/openai"},
			hiddenHeadings:  []string{"openai/openai", "opencode/opencode", "openrouter/google", "openrouter/z-ai"},
			visibleOptions:  []string{"openrouter/openai/another", "openrouter/openai/shared-model"},
			hiddenOptions:   []string{"openai/shared-model", "openrouter/google/gemini"},
		},
		{
			name: "option match shows parent heading", query: "another",
			visibleHeadings: []string{"openrouter/openai"},
			hiddenHeadings:  []string{"openai/openai", "opencode/opencode", "openrouter/google"},
			visibleOptions:  []string{"openrouter/openai/another"},
			hiddenOptions:   []string{"openrouter/openai/shared-model", "openai/shared-model"},
		},
		{
			name: "no match", query: "no-such-model",
			hiddenHeadings: allHeadings,
			hiddenOptions:  allOptions,
			noMatch:        true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, w := modelSelectorTestOpenDefaultDropdown(t, "openai/shared-model", modelSelectorTestCatalog())
			filterID := portsTestResolve(t, w, "default-model-filter")
			if err := w.TestType(filterID, tc.query); err != nil {
				t.Fatalf("type filter %q: %v", tc.query, err)
			}
			layout := w.TestRender(nil)
			for _, key := range tc.visibleHeadings {
				if !modelSelectorTestHasNode(w, layout, modelSelectorTestHeadingID("default-model", key)) {
					t.Fatalf("filter %q should keep heading %q", tc.query, key)
				}
			}
			for _, key := range tc.hiddenHeadings {
				if modelSelectorTestHasNode(w, layout, modelSelectorTestHeadingID("default-model", key)) {
					t.Fatalf("filter %q should hide heading %q", tc.query, key)
				}
			}
			for _, value := range tc.visibleOptions {
				if !modelSelectorTestHasNode(w, layout, modelSelectorTestOptionID("default-model", value)) {
					t.Fatalf("filter %q should keep option %q", tc.query, value)
				}
			}
			for _, value := range tc.hiddenOptions {
				if modelSelectorTestHasNode(w, layout, modelSelectorTestOptionID("default-model", value)) {
					t.Fatalf("filter %q should hide option %q", tc.query, value)
				}
			}
			hasNoMatch := portsTestHasText(layout, "No options match.")
			if hasNoMatch != tc.noMatch {
				t.Fatalf("filter %q No options match = %v, want %v", tc.query, hasNoMatch, tc.noMatch)
			}
		})
	}
}

func modelSelectorTestTypeFocused(t *testing.T, w *gui.Window, text string) {
	t.Helper()
	for _, r := range text {
		event := gui.Event{Type: gui.EventChar, CharCode: uint32(r)}
		w.EventFn(&event)
		w.TestSettle()
	}
}

func modelSelectorTestSendKey(t *testing.T, w *gui.Window, key gui.KeyCode) {
	t.Helper()
	w.EventFn(&gui.Event{Type: gui.EventKeyDown, KeyCode: key})
	w.TestSettle()
	w.EventFn(&gui.Event{Type: gui.EventKeyUp, KeyCode: key})
	w.TestSettle()
}

func TestDefaultModelDropdownFocusesFilterWhenOpened(t *testing.T) {
	_, w := modelSelectorTestOpenDefaultDropdown(t, "openai/shared-model", modelSelectorTestCatalog())
	filterID := portsTestResolve(t, w, "default-model-filter")
	if got := w.FocusID(); got != filterID {
		t.Fatalf("focus after opening dropdown = %q, want filter input %q", got, filterID)
	}
	modelSelectorTestTypeFocused(t, w, "another")
	layout := w.TestRender(nil)
	if !modelSelectorTestHasNode(w, layout, modelSelectorTestHeadingID("default-model", "openrouter/openai")) {
		t.Fatal("typing immediately after opening should filter to the matching provider heading")
	}
	if !modelSelectorTestHasNode(w, layout, modelSelectorTestOptionID("default-model", "openrouter/openai/another")) {
		t.Fatal("typing immediately after opening should keep the matching option")
	}
	if modelSelectorTestHasNode(w, layout, modelSelectorTestOptionID("default-model", "openai/shared-model")) {
		t.Fatal("typing immediately after opening should filter out nonmatching options")
	}
}

func TestModelDropdownArrowKeysAndEnterSelectOptions(t *testing.T) {
	catalog := []opencode.ModelCatalogEntry{
		{ProviderID: "openai", ID: "gpt-6-luna", Name: "GPT-6 Luna", Enabled: true},
		{ProviderID: "openai", ID: "gpt-5", Name: "GPT-5", Enabled: true},
		{ProviderID: "opencode", ID: "deepseek-free", Name: "DeepSeek Free", Enabled: true},
		{ProviderID: "opencode", ID: "qwen-free", Name: "Qwen Free", Enabled: true},
		{ProviderID: "openrouter", ID: "google/gemini", Name: "Gemini", Enabled: true},
	}
	openReviewSelector := func(t *testing.T) *gui.Window {
		t.Helper()
		state := navigationTestState(t)
		state.model = modelState{loaded: true, current: "openai/gpt-6-luna", catalog: catalog}
		state.newWork = newWorkState{
			open: true, mode: "quick_request", step: "review", summary: "Fix build",
			suggested: "Fix the build.", directory: "/tmp", promptChoice: "suggested",
			modelKey: "openai/gpt-6-luna", generation: 1,
		}
		w := modalTestOpen(t, state, "new-work-modal", appModalSizeLarge, newWorkModalConfig)
		navigationTestClick(t, w, "proposal-model")
		return w
	}
	selectedModel := func(w *gui.Window) string {
		return gui.State[appState](w).newWork.modelKey
	}
	cases := []struct {
		name   string
		query  string
		keys   []gui.KeyCode
		expect string
	}{
		{
			name:   "enter selects first filtered match",
			query:  "free",
			keys:   []gui.KeyCode{gui.KeyEnter},
			expect: "opencode/deepseek-free",
		},
		{
			name:   "down moves to next filtered match",
			query:  "free",
			keys:   []gui.KeyCode{gui.KeyDown, gui.KeyEnter},
			expect: "opencode/qwen-free",
		},
		{
			name:   "up moves from selected option",
			keys:   []gui.KeyCode{gui.KeyUp, gui.KeyEnter},
			expect: "openai/gpt-5",
		},
		{
			name:   "down moves from selected option",
			keys:   []gui.KeyCode{gui.KeyDown, gui.KeyEnter},
			expect: "opencode/deepseek-free",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := openReviewSelector(t)
			if tc.query != "" {
				modelSelectorTestTypeFocused(t, w, tc.query)
			}
			for _, key := range tc.keys {
				modelSelectorTestSendKey(t, w, key)
			}
			if got := selectedModel(w); got != tc.expect {
				t.Fatalf("selected model = %q, want %q", got, tc.expect)
			}
			if ids := w.ResolveID("proposal-model-filter"); len(ids) > 0 {
				t.Fatal("selecting with Enter should close the dropdown")
			}
		})
	}
}

func TestModelDropdownResetsListScrollOnFilterAndReopen(t *testing.T) {
	catalog := make([]opencode.ModelCatalogEntry, 0, 30)
	for i := range 30 {
		catalog = append(catalog, opencode.ModelCatalogEntry{
			ProviderID: "openrouter", ID: fmt.Sprintf("model-%02d", i),
			Name: fmt.Sprintf("Long model name %02d", i), Enabled: true,
		})
	}
	_, w := modelSelectorTestOpenDefaultDropdown(t, "openrouter/model-00", catalog)
	listID := portsTestResolve(t, w, "default-model-popover-list")
	w.ScrollVerticalTo(listID, -300)
	if got := w.ScrollVerticalOffset(listID); got >= -1 {
		t.Fatalf("list scroll offset = %v, want scrolled down", got)
	}
	modelSelectorTestTypeFocused(t, w, "model")
	if got := w.ScrollVerticalOffset(listID); got != 0 {
		t.Fatalf("list scroll offset after filtering = %v, want reset to 0", got)
	}

	w.ScrollVerticalTo(listID, -300)
	triggerID := portsTestResolve(t, w, "default-model")
	modelSelectorTestSendKey(t, w, gui.KeyEscape)
	if ids := w.ResolveID("default-model-filter"); len(ids) > 0 {
		t.Fatal("Escape should close the dropdown")
	}
	if got := w.FocusID(); got != triggerID {
		t.Fatalf("focus after Escape = %q, want trigger %q", got, triggerID)
	}
	navigationTestClick(t, w, "default-model")
	listID = portsTestResolve(t, w, "default-model-popover-list")
	if got := w.ScrollVerticalOffset(listID); got != 0 {
		t.Fatalf("list scroll offset after reopen = %v, want reset to 0", got)
	}
}

func TestDefaultModelDropdownFilterAlwaysAvailableForSmallCatalog(t *testing.T) {
	_, w := modelSelectorTestOpenDefaultDropdown(t, "openai/gpt-6-luna", settingsTestCatalog())
	layout := w.TestRender(nil)
	if len(w.ResolveID("default-model-filter")) == 0 {
		t.Fatal("default model filter should be available even for a small catalog")
	}
	filterID := portsTestResolve(t, w, "default-model-filter")
	if err := w.TestType(filterID, "qwen"); err != nil {
		t.Fatalf("type filter: %v", err)
	}
	layout = w.TestRender(nil)
	if !modelSelectorTestHasNode(w, layout, modelSelectorTestHeadingID("default-model", "opencode/opencode")) {
		t.Fatal("small-catalog filter should keep the matching OpenCode heading")
	}
	if !modelSelectorTestHasNode(w, layout, modelSelectorTestOptionID("default-model", "opencode/qwen-free")) {
		t.Fatal("small-catalog filter should keep the matching Qwen model")
	}
	if modelSelectorTestHasNode(w, layout, modelSelectorTestHeadingID("default-model", "openai/openai")) {
		t.Fatal("small-catalog filter should hide the nonmatching OpenAI heading")
	}
}

func TestModelDropdownUnavailableCurrentShowsUnavailableSectionFirst(t *testing.T) {
	_, w := modelSelectorTestOpenDefaultDropdown(t, "openai/removed-model", modelSelectorTestCatalog())
	layout := w.TestRender(nil)
	unavailableHeading := modelSelectorTestNode(t, layout, w, modelSelectorTestHeadingID("default-model", "unavailable"))
	firstProviderHeading := modelSelectorTestNode(t, layout, w, modelSelectorTestHeadingID("default-model", "openai/openai"))
	if got := modelSelectorTestNodeText(t, layout, w, modelSelectorTestHeadingID("default-model", "unavailable")); got != "Unavailable" {
		t.Fatalf("unavailable section heading = %q, want Unavailable", got)
	}
	if unavailableHeading.Shape.Y >= firstProviderHeading.Shape.Y {
		t.Fatalf("unavailable heading y=%.1f should precede first provider heading y=%.1f",
			unavailableHeading.Shape.Y, firstProviderHeading.Shape.Y)
	}
	optionID := modelSelectorTestOptionID("default-model", "openai/removed-model")
	if got := modelSelectorTestNodeText(t, layout, w, optionID); got != "openai/removed-model (unavailable)" {
		t.Fatalf("unavailable current-model option = %q, want key labeled unavailable", got)
	}
}

func TestQuickRequestReviewSessionModelUsesGroupedSearchableDropdown(t *testing.T) {
	catalog := []opencode.ModelCatalogEntry{
		{ProviderID: "openai", ID: "gpt-6-luna", Name: "GPT-6 Luna", Enabled: true},
		{ProviderID: "openai", ID: "gpt-5", Name: "GPT-5", Enabled: true},
		{ProviderID: "opencode", ID: "deepseek-v4.1-flash-free", Name: "DeepSeek Free", Enabled: true},
		{ProviderID: "opencode", ID: "qwen-free", Name: "Qwen Free", Enabled: true},
		{ProviderID: "openrouter", ID: "google/gemini", Name: "Gemini", Enabled: true},
	}
	state := navigationTestState(t)
	state.model = modelState{loaded: true, current: "openai/gpt-6-luna", catalog: catalog}
	state.newWork = newWorkState{
		open: true, mode: "quick_request", step: "review", summary: "Fix build",
		suggested: "Fix the build.", directory: "/tmp", promptChoice: "suggested",
		modelKey: "openai/gpt-6-luna", generation: 1,
	}
	w := modalTestOpen(t, state, "new-work-modal", appModalSizeLarge, newWorkModalConfig)
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, "Session model") {
		t.Fatal("Quick Request review selector should be labeled Session model")
	}
	navigationTestClick(t, w, "proposal-model")
	layout = w.TestRender(nil)
	if len(w.ResolveID("proposal-model-filter")) == 0 {
		t.Fatal("session model filter should be available for a small catalog")
	}
	for key, label := range map[string]string{
		"openai/openai":     "OpenAI",
		"opencode/opencode": "OpenCode",
		"openrouter/google": "OpenRouter · Google",
	} {
		heading := modelSelectorTestNode(t, layout, w, modelSelectorTestHeadingID("proposal-model", key))
		if got := modelSelectorTestNodeText(t, layout, w, modelSelectorTestHeadingID("proposal-model", key)); got != label || heading == nil {
			t.Fatalf("session model group %s heading = %q, want %q", key, got, label)
		}
	}
	filterID := portsTestResolve(t, w, "proposal-model-filter")
	if err := w.TestType(filterID, "gemini"); err != nil {
		t.Fatalf("type filter: %v", err)
	}
	layout = w.TestRender(nil)
	if !modelSelectorTestHasNode(w, layout, modelSelectorTestHeadingID("proposal-model", "openrouter/google")) {
		t.Fatal("session model filter should keep the matching OpenRouter · Google heading")
	}
	if modelSelectorTestHasNode(w, layout, modelSelectorTestHeadingID("proposal-model", "openai/openai")) ||
		modelSelectorTestHasNode(w, layout, modelSelectorTestHeadingID("proposal-model", "opencode/opencode")) {
		t.Fatal("session model filter should hide nonmatching provider headings")
	}
	navigationTestClick(t, w, modelSelectorTestOptionID("proposal-model", "openrouter/google/gemini"))
	if got := gui.State[appState](w).newWork.modelKey; got != "openrouter/google/gemini" {
		t.Fatalf("selected session model = %q, want openrouter/google/gemini", got)
	}
}

func TestModelDropdownTooltipShowsOnlyWhenLabelTruncated(t *testing.T) {
	longName := strings.Repeat("Long model display name ", 8)
	catalog := []opencode.ModelCatalogEntry{
		{ProviderID: "openai", ID: "long-model", Name: longName, Enabled: true},
		{ProviderID: "openai", ID: "gpt-5", Name: "GPT-5", Enabled: true},
	}
	longFullLabel := longName + " (openai/long-model)"
	shortFullLabel := "GPT-5 (openai/gpt-5)"

	t.Run("truncated label", func(t *testing.T) {
		state := navigationTestState(t)
		state.model = modelState{loaded: true, current: "openai/long-model", catalog: catalog}
		w := navigationTestWindow(t, state)
		navigationTestOpenSettingsModels(t, w)
		layout := w.TestRender(nil)
		triggerText := modelSelectorTestNodeText(t, layout, w, "default-model")
		if triggerText == longFullLabel || !strings.HasSuffix(triggerText, "…") {
			t.Fatalf("trigger label = %q, want truncated end-ellipsis label", triggerText)
		}
		navigationTestHoverShowsTooltip(t, w, "default-model", longFullLabel)
		navigationTestClick(t, w, "default-model")
		layout = w.TestRender(nil)
		if !modelSelectorTestHasNode(w, layout, "default-model-popover-list") {
			t.Fatal("clicking a truncated trigger should still open the model menu")
		}
	})

	t.Run("short label", func(t *testing.T) {
		state := navigationTestState(t)
		state.model = modelState{loaded: true, current: "openai/gpt-5", catalog: catalog}
		w := navigationTestWindow(t, state)
		navigationTestOpenSettingsModels(t, w)
		layout := w.TestRender(nil)
		if got := modelSelectorTestNodeText(t, layout, w, "default-model"); got != shortFullLabel {
			t.Fatalf("trigger label = %q, want %q", got, shortFullLabel)
		}
		navigationTestHoverHasNoTooltip(t, w, "default-model", shortFullLabel)
	})
}
