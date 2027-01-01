package ui

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-gui-org/go-gui/gui"
)

const portsEditorAlertText = "Enter ports from 1 to 65535; a range end must be at least its start."
const portsEditorFocusNamespace = "ports-editor-focus"

func portsEditorScope() string {
	return "ports-page-content:ports-selection:ports-editor"
}

func portsEditorEffectiveID(leaf string) string {
	if leaf == "" {
		return ""
	}
	return gui.ScopeID(portsEditorScope(), leaf)
}

func focusPortsEditorLeaf(window *gui.Window, leaf string) {
	if window == nil || leaf == "" {
		return
	}
	if ids := window.ResolveID(leaf); len(ids) > 0 {
		window.SetFocus(ids[0])
		return
	}
	// Newly rendered controls are not in the last frame yet. Their scope is
	// fixed by the page containers, so SetFocus can park on the target and
	// keep it when the next frame lays the control out.
	window.SetFocus(portsEditorEffectiveID(leaf))
}

func portsEditorLeafFocused(window *gui.Window, leaf string) bool {
	if window == nil {
		return false
	}
	focus := window.FocusID()
	if focus == "" {
		return false
	}
	if focus == portsEditorEffectiveID(leaf) {
		return true
	}
	for _, id := range window.ResolveID(leaf) {
		if id == focus {
			return true
		}
	}
	return false
}

func portTokens(value string) []string {
	parts := strings.Split(value, ",")
	tokens := make([]string, 0, len(parts))
	for _, part := range parts {
		if token := strings.TrimSpace(part); token != "" {
			tokens = append(tokens, token)
		}
	}
	return tokens
}

func validPortText(text string) bool {
	if len(text) < 1 || len(text) > 5 {
		return false
	}
	for _, ch := range text {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	value, err := strconv.Atoi(text)
	return err == nil && value >= 1 && value <= 65535
}

func portTokenValue(text string) int {
	value, _ := strconv.Atoi(strings.TrimSpace(text))
	return value
}

func displayPortToken(token string) string {
	return strings.Replace(token, "-", " — ", 1)
}

// clampPortEnd mirrors the Ports editor's range-end normalization: empty or
// invalid values fall back to the start, and valid values clamp to
// [start, 65535].
func clampPortEnd(candidate string, minimum int) string {
	if minimum < 1 {
		minimum = 1
	}
	if minimum > 65535 {
		minimum = 65535
	}
	candidate = strings.TrimSpace(candidate)
	if candidate == "" {
		return strconv.Itoa(minimum)
	}
	for _, ch := range candidate {
		if ch < '0' || ch > '9' {
			return strconv.Itoa(minimum)
		}
	}
	value, err := strconv.Atoi(candidate)
	if err != nil {
		return strconv.Itoa(minimum)
	}
	if value < minimum {
		value = minimum
	}
	if value > 65535 {
		value = 65535
	}
	return strconv.Itoa(value)
}

// normalizePortEndForTyping preserves in-progress digits while capping only
// the upper bound. Keeping values below the range start as intermediate input
// lets users backspace and retype a range end instead of being snapped back to
// the start on every keystroke; commit and blur enforce the lower bound.
func normalizePortEndForTyping(candidate string) string {
	candidate = strings.TrimSpace(candidate)
	if candidate == "" {
		return ""
	}
	for _, ch := range candidate {
		if ch < '0' || ch > '9' {
			return candidate
		}
	}
	if len(candidate) > 5 {
		return "65535"
	}
	if value, err := strconv.Atoi(candidate); err == nil && value > 65535 {
		return "65535"
	}
	return candidate
}

func (s *appState) applyPortTokens(window *gui.Window, items []string) {
	s.changePortSelection(window, strings.Join(items, ","))
}

func (s *appState) commitPortSingle(window *gui.Window) bool {
	p := &s.ports
	if p.rangeMode {
		return s.commitPortRange(window)
	}
	first := strings.TrimSpace(p.draft)
	if !validPortText(first) {
		return false
	}
	items := portTokens(p.selection)
	switch {
	case p.editing >= 0 && p.editing < len(items):
		items[p.editing] = first
	case p.editing >= 0:
		// The tag list changed while editing; treat the edit as a new tag.
		items = append(items, first)
	case p.insertAt >= 0:
		index := p.insertAt
		if index > len(items) {
			index = len(items)
		}
		items = append(items, "")
		copy(items[index+1:], items[index:])
		items[index] = first
	default:
		items = append(items, first)
	}
	s.applyPortTokens(window, items)
	clearPortEditorState(p)
	return true
}

func (s *appState) commitPortRange(window *gui.Window) bool {
	p := &s.ports
	first := strings.TrimSpace(p.start)
	last := strings.TrimSpace(p.end)
	if last == "" {
		last = first
	}
	if !validPortText(first) || !validPortText(last) {
		return false
	}
	firstValue, lastValue := portTokenValue(first), portTokenValue(last)
	if lastValue < firstValue {
		return false
	}
	value := first
	if first != last {
		value = first + "-" + last
	}
	items := portTokens(p.selection)
	switch {
	case p.editing >= 0 && p.editing < len(items):
		items[p.editing] = value
	case p.editing >= 0:
		items = append(items, value)
	case p.insertAt >= 0:
		index := p.insertAt
		if index > len(items) {
			index = len(items)
		}
		items = append(items, "")
		copy(items[index+1:], items[index:])
		items[index] = value
	default:
		items = append(items, value)
	}
	s.applyPortTokens(window, items)
	clearPortEditorState(p)
	return true
}

func (s *appState) cancelPortEdit(window *gui.Window) {
	p := &s.ports
	clearPortEditorState(p)
	window.InvalidateLayout()
	focusPortsEditorLeaf(window, "ports-entry")
}

func (s *appState) removePortToken(window *gui.Window, index int) {
	p := &s.ports
	items := portTokens(p.selection)
	if index < 0 || index >= len(items) {
		return
	}
	items = append(items[:index], items[index+1:]...)
	p.editing = -1
	p.rangeMode = false
	p.start = ""
	p.end = ""
	p.insertAt = index
	s.applyPortTokens(window, items)
	window.InvalidateLayout()
	focusPortsEditorLeaf(window, "ports-entry")
}

func (s *appState) editPortToken(window *gui.Window, index int) {
	p := &s.ports
	items := portTokens(p.selection)
	if index < 0 || index >= len(items) {
		return
	}
	token := items[index]
	p.editing = index
	p.insertAt = -1
	if first, last, isRange := strings.Cut(token, "-"); isRange && last != "" {
		p.start = first
		p.end = last
		p.rangeMode = true
		p.draft = ""
		window.InvalidateLayout()
		focusPortsEditorLeaf(window, "ports-range-start")
		return
	}
	p.rangeMode = false
	p.start = ""
	p.end = ""
	p.draft = token
	window.InvalidateLayout()
	focusPortsEditorLeaf(window, "ports-edit-entry")
}

func portsEditorAlertVisible(p *portsState) bool {
	if p.rangeMode {
		if !validPortText(p.start) {
			return true
		}
		if p.end != "" {
			if !validPortText(p.end) {
				return true
			}
			if portTokenValue(p.end) < portTokenValue(p.start) {
				return true
			}
		}
		return false
	}
	return p.draft != "" && !validPortText(strings.TrimSpace(p.draft))
}

// trackPortsEditorBlur runs onBlur when a custom focused control loses focus.
// The callback is deferred out of the layout pass because it changes state and
// may move focus or write preferences.
func trackPortsEditorBlur(leaf string, onBlur func(*appState, *gui.Window) bool) func(gui.EventCtx) {
	return func(ctx gui.EventCtx) {
		if ctx.Window == nil {
			return
		}
		id := portsEditorEffectiveID(leaf)
		states := gui.StateMap[string, bool](ctx.Window, portsEditorFocusNamespace, 64)
		now := ctx.Window.IsFocus(id)
		was := states.GetOr(id, false)
		if now {
			if !was {
				states.Set(id, true)
			}
			return
		}
		if !was {
			return
		}
		states.Set(id, false)
		ctx.Window.QueueCommand(func(window *gui.Window) {
			current := gui.State[appState](window)
			if onBlur(current, window) {
				window.InvalidateLayout()
			}
		})
	}
}

func portsEditorEntryView(spec struct {
	id          string
	a11yLabel   string
	placeholder string
	text        string
	minWidth    float32
	onChar      func(*appState, rune, *gui.Window)
	onKeyDown   func(*appState, gui.KeyCode, gui.Modifier, *gui.Window)
	onBlur      func(*appState, *gui.Window) bool
}) gui.View {
	theme := gui.CurrentTheme()
	text := spec.text
	if text == "" {
		text = spec.placeholder
	}
	textStyle := theme.TextStyleBodySmall
	if spec.text == "" {
		textStyle = theme.TextStyleBodySmall
		textStyle.Color = mutedIconColor()
	}
	padding := gui.NewPadding(3, 5, 3, 5)
	cfg := gui.ContainerCfg{
		ID:               spec.id,
		A11YCfg:          gui.A11YCfg{A11YLabel: spec.a11yLabel},
		A11YRole:         gui.AccessRoleTextField,
		Focusable:        true,
		AcceptsTextInput: true,
		Sizing:           gui.FitFit,
		MinWidth:         spec.minWidth,
		MinHeight:        24,
		Padding:          padding,
		SizeBorder:       gui.BorderPx(1),
		Radius:           gui.RadiusPx(2),
		Color:            theme.ColorBackground,
		ColorBorder:      torOSInputBorder,
		VAlign:           gui.VAlignMiddle,
		OnClick: func(ctx gui.EventCtx) {
			ctx.Consume()
		},
		OnChar: func(ctx gui.EventCtx) {
			if ctx.Event == nil {
				return
			}
			current := gui.State[appState](ctx.Window)
			spec.onChar(current, rune(ctx.Event.CharCode), ctx.Window)
			ctx.Consume()
		},
		OnKeyDown: func(ctx gui.EventCtx) {
			if ctx.Event == nil {
				return
			}
			current := gui.State[appState](ctx.Window)
			spec.onKeyDown(current, ctx.Event.KeyCode, ctx.Event.Modifiers, ctx.Window)
			ctx.Consume()
		},
		Content: []gui.View{gui.Text(gui.TextCfg{Text: text, TextStyle: textStyle, Sizing: gui.FitFit})},
	}
	if spec.onBlur != nil {
		cfg.AmendLayout = trackPortsEditorBlur(spec.id, spec.onBlur)
	}
	return gui.Column(cfg)
}

func portsEditorRangeView(w *gui.Window, p *portsState, editIndex int) gui.View {
	theme := gui.CurrentTheme()
	rangeBlur := func(current *appState, window *gui.Window) bool {
		cp := &current.ports
		if !cp.rangeMode {
			return false
		}
		if cp.editing >= 0 {
			if editIndex != cp.editing {
				return false
			}
			// Moving between the range start and end keeps the edit alive.
			if portsEditorLeafFocused(window, "ports-range-start") || portsEditorLeafFocused(window, "ports-range-end") {
				return false
			}
			if current.commitPortRange(window) {
				return true
			}
			clearPortEditorState(cp)
			return true
		}
		if editIndex != -1 {
			return false
		}
		// A new range clamps its end on blur without discarding the draft.
		clamped := clampPortEnd(cp.end, portTokenValue(cp.start))
		if clamped != cp.end {
			cp.end = clamped
			return true
		}
		return false
	}
	startChar := func(current *appState, ch rune, window *gui.Window) {
		cp := &current.ports
		if ch < '0' || ch > '9' {
			return
		}
		cp.start += string(ch)
		minimum := portTokenValue(cp.start)
		if minimum < 1 {
			minimum = 1
		}
		cp.end = clampPortEnd(cp.end, minimum)
		window.InvalidateLayout()
	}
	startKey := func(current *appState, key gui.KeyCode, mods gui.Modifier, window *gui.Window) {
		cp := &current.ports
		switch key {
		case gui.KeyBackspace:
			if cp.start != "" {
				_, size := utf8.DecodeLastRuneInString(cp.start)
				cp.start = cp.start[:len(cp.start)-size]
			}
			minimum := portTokenValue(cp.start)
			if minimum < 1 {
				minimum = 1
			}
			cp.end = clampPortEnd(cp.end, minimum)
			window.InvalidateLayout()
		case gui.KeyEscape:
			if cp.editing >= 0 {
				current.cancelPortEdit(window)
			}
		case gui.KeyTab:
			if mods&gui.ModShift == 0 {
				focusPortsEditorLeaf(window, "ports-range-end")
			}
		case gui.KeyComma, gui.KeyEnter, gui.KeyColon:
			if current.commitPortRange(window) {
				focusPortsEditorLeaf(window, "ports-entry")
			}
		}
	}
	endChar := func(current *appState, ch rune, window *gui.Window) {
		cp := &current.ports
		if ch < '0' || ch > '9' {
			return
		}
		cp.end = normalizePortEndForTyping(cp.end + string(ch))
		window.InvalidateLayout()
	}
	endKey := func(current *appState, key gui.KeyCode, mods gui.Modifier, window *gui.Window) {
		cp := &current.ports
		switch key {
		case gui.KeyBackspace:
			if cp.end != "" {
				_, size := utf8.DecodeLastRuneInString(cp.end)
				cp.end = cp.end[:len(cp.end)-size]
			}
			cp.end = normalizePortEndForTyping(cp.end)
			window.InvalidateLayout()
		case gui.KeyEscape:
			if cp.editing >= 0 {
				current.cancelPortEdit(window)
			}
		case gui.KeyTab:
			if mods&gui.ModShift == 0 {
				if current.commitPortRange(window) {
					focusPortsEditorLeaf(window, "ports-entry")
				}
			}
		case gui.KeyComma, gui.KeyEnter, gui.KeyColon:
			if current.commitPortRange(window) {
				focusPortsEditorLeaf(window, "ports-entry")
			}
		}
	}
	start := portsEditorEntryView(struct {
		id          string
		a11yLabel   string
		placeholder string
		text        string
		minWidth    float32
		onChar      func(*appState, rune, *gui.Window)
		onKeyDown   func(*appState, gui.KeyCode, gui.Modifier, *gui.Window)
		onBlur      func(*appState, *gui.Window) bool
	}{
		id: "ports-range-start", a11yLabel: "Range start", text: p.start,
		minWidth: 44, onChar: startChar, onKeyDown: startKey, onBlur: rangeBlur,
	})
	end := portsEditorEntryView(struct {
		id          string
		a11yLabel   string
		placeholder string
		text        string
		minWidth    float32
		onChar      func(*appState, rune, *gui.Window)
		onKeyDown   func(*appState, gui.KeyCode, gui.Modifier, *gui.Window)
		onBlur      func(*appState, *gui.Window) bool
	}{
		id: "ports-range-end", a11yLabel: "Range end", text: p.end,
		minWidth: 44, onChar: endChar, onKeyDown: endKey, onBlur: rangeBlur,
	})
	return gui.Row(gui.ContainerCfg{
		Sizing: gui.FitFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(5),
		VAlign: gui.VAlignMiddle, Content: []gui.View{
			start,
			gui.Text(gui.TextCfg{Text: " — ", TextStyle: theme.TextStyleBody, Sizing: gui.FitFit}),
			end,
		},
	})
}

func portsEditorTagsView(w *gui.Window, p *portsState) gui.View {
	theme := gui.CurrentTheme()
	tokens := portTokens(p.selection)
	var children []gui.View

	entry := func(id, a11yLabel, placeholder string, editingIndex int) gui.View {
		return portsEditorEntryView(struct {
			id          string
			a11yLabel   string
			placeholder string
			text        string
			minWidth    float32
			onChar      func(*appState, rune, *gui.Window)
			onKeyDown   func(*appState, gui.KeyCode, gui.Modifier, *gui.Window)
			onBlur      func(*appState, *gui.Window) bool
		}{
			id: id, a11yLabel: a11yLabel, placeholder: placeholder, text: p.draft, minWidth: 74,
			onChar: func(current *appState, ch rune, window *gui.Window) {
				cp := &current.ports
				if cp.rangeMode {
					// A trailing character event from the colon key that
					// started the range must not mutate the hidden draft.
					return
				}
				switch ch {
				case ',':
					if current.commitPortSingle(window) {
						focusPortsEditorLeaf(window, "ports-entry")
					}
					return
				case ':':
					if strings.TrimSpace(cp.draft) != "" {
						value := strings.TrimSpace(cp.draft)
						if validPortText(value) {
							cp.start = value
							cp.end = value
							cp.draft = ""
							cp.rangeMode = true
							window.InvalidateLayout()
							focusPortsEditorLeaf(window, "ports-range-end")
							return
						}
					}
				}
				cp.draft += string(ch)
				window.InvalidateLayout()
			},
			onKeyDown: func(current *appState, key gui.KeyCode, mods gui.Modifier, window *gui.Window) {
				cp := &current.ports
				switch key {
				case gui.KeyEscape:
					if cp.editing >= 0 {
						current.cancelPortEdit(window)
					}
				case gui.KeyComma, gui.KeyEnter, gui.KeyColon:
					if key == gui.KeyColon {
						value := strings.TrimSpace(cp.draft)
						if validPortText(value) {
							cp.start = value
							cp.end = value
							cp.draft = ""
							cp.rangeMode = true
							window.InvalidateLayout()
							focusPortsEditorLeaf(window, "ports-range-end")
							return
						}
					}
					if current.commitPortSingle(window) {
						focusPortsEditorLeaf(window, "ports-entry")
					}
				case gui.KeyBackspace:
					if cp.draft != "" {
						_, size := utf8.DecodeLastRuneInString(cp.draft)
						cp.draft = cp.draft[:len(cp.draft)-size]
						window.InvalidateLayout()
						return
					}
					if !cp.rangeMode && cp.editing < 0 {
						position := cp.insertAt
						if position < 0 {
							position = len(tokens)
						}
						if previous := position - 1; previous >= 0 && previous < len(tokens) {
							current.removePortToken(window, previous)
						}
					}
				}
			},
			onBlur: func(current *appState, window *gui.Window) bool {
				cp := &current.ports
				if editingIndex < 0 || cp.editing != editingIndex || cp.rangeMode {
					return false
				}
				if current.commitPortSingle(window) {
					return true
				}
				// Invalid drafts are discarded when leaving the tag editor.
				clearPortEditorState(cp)
				return true
			},
		})
	}

	for index, token := range tokens {
		if p.rangeMode && p.editing < 0 {
			// A new range replaces the tag list and entry until it commits, so
			// no stale draft entry remains interactive beside the range fields.
			break
		}
		i := index
		value := token
		if p.editing == i {
			children = append(children, gui.Row(gui.ContainerCfg{
				Sizing: gui.FitFit, Padding: gui.NewPadding(2, 6, 2, 6), Spacing: gui.SpacingPx(5),
				VAlign: gui.VAlignMiddle, Color: theme.ColorPanel, Radius: gui.RadiusPx(2),
				SizeBorder: gui.BorderPx(torOSDividerWidth), ColorBorder: torOSDivider,
				Content: []gui.View{func() gui.View {
					if p.rangeMode {
						return portsEditorRangeView(w, p, i)
					}
					return entry("ports-edit-entry", "Edit port", "", i)
				}()},
			}))
			continue
		}
		if p.insertAt == i {
			children = append(children, entry("ports-entry", "Add port or range", "Add port…", -1))
		}
		display := displayPortToken(value)
		children = append(children, gui.Row(gui.ContainerCfg{
			Sizing: gui.FitFit, Padding: gui.NewPadding(2, 6, 2, 6), Spacing: gui.SpacingPx(5),
			VAlign: gui.VAlignMiddle, Color: theme.ColorPanel, Radius: gui.RadiusPx(2),
			SizeBorder: gui.BorderPx(torOSDividerWidth), ColorBorder: torOSDivider,
			Content: []gui.View{
				appFlatButton(gui.ButtonCfg{
					ID:      stableWidgetID("ports-tag-edit", strconv.Itoa(i)+":"+token),
					A11YCfg: gui.A11YCfg{A11YLabel: "Edit " + token},
					Label:   display, Variant: gui.ButtonGhost, Padding: gui.NoPadding, SizeBorder: gui.NoBorder,
					Sizing: gui.FitFit,
					OnClick: func(ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).editPortToken(ctx.Window, i)
						ctx.Consume()
					},
				}),
				appIconButton(appIconButtonConfig{
					ID:   stableWidgetID("ports-tag-remove", strconv.Itoa(i)+":"+token),
					Icon: "close", A11YLabel: "Remove " + token, Variant: gui.ButtonGhost,
					// Manual user-requested look-and-feel override; never set Flat unless explicitly asked.
					Flat: true, Size: 18, IconSize: 10,
					OnClick: func(ctx gui.EventCtx) {
						gui.State[appState](ctx.Window).removePortToken(ctx.Window, i)
						ctx.Consume()
					},
				}),
			},
		}))
	}
	if p.editing < 0 && !p.rangeMode && (p.insertAt < 0 || p.insertAt >= len(tokens)) {
		children = append(children, entry("ports-entry", "Add port or range", "Add port…", -1))
	}
	if p.rangeMode && p.editing < 0 {
		children = append(children, portsEditorRangeView(w, p, -1))
	}
	row := gui.Wrap(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(4, 8, 4, 8), Spacing: gui.SpacingPx(6),
		VAlign: gui.VAlignMiddle, MinHeight: 36, Color: theme.ColorInterior,
		Radius: gui.RadiusPx(2), Content: children,
	})
	return row
}

func portsEditorValidationView(p *portsState) gui.View {
	if !portsEditorAlertVisible(p) {
		return nil
	}
	return gui.Text(gui.TextCfg{
		ID: "ports-selection-validation", Text: portsEditorAlertText,
		TextStyle: gui.CurrentTheme().TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
	})
}

func portsSelectionEditor(w *gui.Window, p *portsState) gui.View {
	var body []gui.View
	if p.plainText {
		body = append(body, appInput(gui.InputCfg{
			ID: "ports-plain-input", Label: "Ports", A11YCfg: gui.A11YCfg{A11YLabel: "Plain-text port selection"},
			Mode: gui.InputMultiline, Text: p.selection, Sizing: gui.FillFit,
			Placeholder: defaultPortsSelection, Disabled: p.busy,
			OnTextChanged: func(value string, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).changePortSelection(ctx.Window, value)
			},
		}))
	} else {
		body = append(body, portsEditorTagsView(w, p))
	}
	if alert := portsEditorValidationView(p); alert != nil {
		body = append(body, alert)
	}
	toggleLabel := "Edit as plain text"
	if p.plainText {
		toggleLabel = "Use port tags"
	}
	toggle := appActionButton(gui.ButtonCfg{
		ID: "ports-mode-toggle", Label: toggleLabel,
		Padding: gui.NewPadding(2, 6, 2, 6), Sizing: gui.FitFit,
		OnClick: func(ctx gui.EventCtx) {
			current := gui.State[appState](ctx.Window)
			cp := &current.ports
			cp.plainText = !cp.plainText
			clearPortEditorState(cp)
			ctx.Window.InvalidateLayout()
			if cp.plainText {
				focusPortsEditorLeaf(ctx.Window, "ports-plain-input")
			} else {
				focusPortsEditorLeaf(ctx.Window, "ports-entry")
			}
			ctx.Consume()
		},
	})
	theme := gui.CurrentTheme()
	header := gui.Row(gui.ContainerCfg{
		ID: "ports-editor-header", Sizing: gui.FillFit, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			gui.Text(gui.TextCfg{Text: "Ports", TextStyle: theme.TextStyleBodySmall.Bold(), Sizing: gui.FitFit}),
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding}),
			toggle,
		},
	})
	content := []gui.View{header}
	content = append(content, body...)
	return gui.Column(gui.ContainerCfg{
		ID: "ports-editor", Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6),
		Content: content,
	})
}
