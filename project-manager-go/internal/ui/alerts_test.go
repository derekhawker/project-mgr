package ui

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

func alertTestLayoutShape(t *testing.T, w *gui.Window, layout *gui.Layout, leaf string) *gui.Layout {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) == 0 {
		t.Fatalf("missing alert layout id %q; ids=%v", leaf, w.EffectiveIDs())
	}
	found, ok := layout.FindByID(ids[0])
	if !ok || found == nil || found.Shape == nil {
		t.Fatalf("alert layout %q not arranged", leaf)
	}
	return found
}

func alertTestFindChildShape(layout *gui.Layout, match func(*gui.Shape) bool) *gui.Shape {
	if layout == nil {
		return nil
	}
	if layout.Shape != nil && match(layout.Shape) {
		return layout.Shape
	}
	for i := range layout.Children {
		if found := alertTestFindChildShape(&layout.Children[i], match); found != nil {
			return found
		}
	}
	return nil
}

func alertTestShapeContains(outer, inner *gui.Shape) bool {
	const epsilon = 0.5
	return inner.X >= outer.X-epsilon && inner.Y >= outer.Y-epsilon &&
		inner.X+inner.Width <= outer.X+outer.Width+epsilon &&
		inner.Y+inner.Height <= outer.Y+outer.Height+epsilon
}

func alertTestShapeOverlaps(a, b *gui.Shape) bool {
	const epsilon = 0.5
	return a.X+epsilon < b.X+b.Width && b.X+epsilon < a.X+a.Width &&
		a.Y+epsilon < b.Y+b.Height && b.Y+epsilon < a.Y+a.Height
}

func TestAlertBannersRenderSemanticSurfacesIconsAndDismiss(t *testing.T) {
	cases := []struct {
		name        string
		severity    appAlertSeverity
		iconName    string
		fill        gui.Color
		border      gui.Color
		dismissed   bool
		title       string
		detail      string
		dismissID   string
		bannerID    string
		titleID     string
		detailID    string
		wantDismiss bool
	}{
		{
			name: "attention", severity: appAlertAttention, iconName: "caution",
			fill: torOSAlertWarningFill, border: torOSAlertWarningBorder,
			bannerID: "alert-attention", titleID: "alert-attention-title", detailID: "alert-attention-detail",
			dismissID: "dismiss-alert-attention", title: "2 sessions need your input", detail: "Ticket title",
			wantDismiss: true,
		},
		{
			name: "error", severity: appAlertError, iconName: "circleX",
			fill: torOSAlertErrorFill, border: torOSAlertErrorBorder,
			bannerID: "alert-error", titleID: "alert-error-title", detailID: "alert-error-detail",
			dismissID: "dismiss-alert-error", title: "Couldn't archive finished tickets", detail: "Alpha · done.md — destination already exists",
			wantDismiss: true,
		},
	}
	renderedFills := map[string]gui.Color{}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dismissed := false
			state := &appState{}
			w := gui.NewTestWindow(t, gui.WindowCfg{
				State: state, Width: 640, Height: 240,
				OnInit: func(w *gui.Window) {
					w.SetView(func(win *gui.Window) gui.View {
						cfg := appAlertBannerConfig{
							ID: tc.bannerID, Severity: tc.severity,
							Title: tc.title, TitleID: tc.titleID,
							Detail: tc.detail, DetailID: tc.detailID,
							OnDismiss: func(ctx gui.EventCtx) {
								dismissed = true
							},
						}
						if tc.wantDismiss {
							cfg.DismissID = tc.dismissID
							cfg.DismissLabel = "Dismiss alert"
						}
						return appAlertBanner(cfg)
					})
				},
			})
			w.SetSvgParser(featureSVGParser{})
			layout := w.TestRender(nil)
			bannerIDs := w.ResolveID(tc.bannerID)
			if len(bannerIDs) == 0 {
				t.Fatalf("missing banner %s", tc.bannerID)
			}
			banner, ok := layout.FindByID(bannerIDs[0])
			if !ok || banner.Shape == nil {
				t.Fatalf("banner %s not laid out", tc.bannerID)
			}
			if !banner.Shape.Color.Eq(tc.fill) || !banner.Shape.ColorBorder.Eq(tc.border) ||
				banner.Shape.SizeBorder != torOSDividerWidth {
				t.Fatalf("banner surface fill=%+v border=%+v width=%v", banner.Shape.Color, banner.Shape.ColorBorder, banner.Shape.SizeBorder)
			}
			if banner.Shape.A11YRole != gui.AccessRoleGroup {
				t.Fatalf("%s alert role = %v, want group so the accessible label is exposed", tc.name, banner.Shape.A11YRole)
			}
			renderedFills[tc.name] = banner.Shape.Color
			for _, ink := range []gui.Color{torOSText, torOSMuted} {
				if ratio := themeContrastRatio(ink, banner.Shape.Color); ratio < 4.5 {
					t.Errorf("ink %+v contrast on rendered %s fill = %.2f, want >= 4.5", ink, tc.name, ratio)
				}
			}
			if portsTestLayoutText(w, layout, w.ResolveID(tc.titleID)[0]) != tc.title ||
				portsTestLayoutText(w, layout, w.ResolveID(tc.detailID)[0]) != tc.detail {
				t.Fatalf("banner copy mismatch: %v", w.EffectiveIDs())
			}
			titleLayout := alertTestLayoutShape(t, w, layout, tc.titleID)
			detailLayout := alertTestLayoutShape(t, w, layout, tc.detailID)
			iconPath := appIconPaths[tc.iconName]
			if iconPath == "" {
				t.Fatalf("unknown test icon %q", tc.iconName)
			}
			icon := alertTestFindChildShape(banner, func(shape *gui.Shape) bool {
				return strings.Contains(shape.Resource, iconPath)
			})
			if icon == nil || icon.Width != 16 || icon.Height != 16 || !icon.Color.Eq(tc.border) {
				t.Fatalf("%s leading icon = %+v, want 16x16 %s icon tinted %+v", tc.name, icon, tc.iconName, tc.border)
			}
			if icon.X >= titleLayout.Shape.X {
				t.Fatalf("%s leading icon should sit before the title: icon=%+v title=%+v", tc.name, icon, titleLayout.Shape)
			}
			if !alertTestShapeContains(banner.Shape, icon) {
				t.Fatalf("%s leading icon outside banner: icon=%+v banner=%+v", tc.name, icon, banner.Shape)
			}
			// go-gui does not expose Shape.accessInfo labels or an a11y node
			// getter through TestWindow, so the container's A11YLabel cannot be
			// read without unexported reflection. Assert the observable role
			// and visible text fallback instead: title/detail are static text
			// nodes with the alert copy, and the close control is a button.
			if titleLayout.Shape.A11YRole != gui.AccessRoleStaticText ||
				detailLayout.Shape.A11YRole != gui.AccessRoleStaticText {
				t.Fatalf("%s text roles = %v/%v, want static text", tc.name, titleLayout.Shape.A11YRole, detailLayout.Shape.A11YRole)
			}
			if tc.wantDismiss {
				closeID := w.ResolveID(tc.dismissID)
				if len(closeID) == 0 {
					t.Fatalf("missing dismiss button %s", tc.dismissID)
				}
				closeLayout, ok := layout.FindByID(closeID[0])
				if !ok || closeLayout.Shape == nil || closeLayout.Shape.Width != 24 || closeLayout.Shape.Height != 24 {
					t.Fatalf("dismiss control should keep the 24px modal-close footprint")
				}
				if closeLayout.Shape.A11YRole != gui.AccessRoleButton {
					t.Fatalf("%s close control role = %v, want button", tc.name, closeLayout.Shape.A11YRole)
				}
				rightInset := banner.Shape.X + banner.Shape.Width - (closeLayout.Shape.X + closeLayout.Shape.Width)
				if rightInset < 6 || rightInset > 20 {
					t.Fatalf("dismiss control should sit at the alert top-right: inset=%v close=%+v banner=%+v", rightInset, closeLayout.Shape, banner.Shape)
				}
				navigationTestClick(t, w, tc.dismissID)
				if !dismissed {
					t.Fatal("dismiss button did not run the handler")
				}
			}
		})
	}
	if renderedFills["attention"].Eq(torOSPage) || renderedFills["attention"].Eq(torOSMenuPanel) ||
		renderedFills["error"].Eq(torOSPage) || renderedFills["error"].Eq(torOSMenuPanel) ||
		renderedFills["attention"].Eq(renderedFills["error"]) {
		t.Fatalf("rendered alert surfaces must differ from page/menu and each other: %+v", renderedFills)
	}
}

func pumpPendingInputResult(w *gui.Window, check func(*pendingInputsState) bool) {
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if check(&current.pendingInputs) {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func pendingInputAlertsTestWindow(t *testing.T, state *appState) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				current := gui.State[appState](win)
				banner := pendingInputsBannerView(win, current)
				if banner == nil {
					return gui.Column(gui.ContainerCfg{Sizing: gui.FillFit})
				}
				return gui.Column(gui.ContainerCfg{Sizing: gui.FillFit, Content: []gui.View{banner}})
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	return w
}

func TestPendingInputsAlertUsesOpenSessionButtonsAndDismissesUntilStateChanges(t *testing.T) {
	stop := make(chan struct{})
	rows := []pendingInputSession{
		{
			SessionID: "ses_ticket", Label: "Long ticket title · Alpha", Title: "Long ticket title", Context: "Alpha",
			WorkspaceID: "ws1", Filename: "ticket.md",
			Requests: []pendingInputRequest{{Kind: "permission", ID: "perm_1"}},
		},
		{
			SessionID: "ses_orphan", Label: "ses_orphan", Title: "Untitled session", Context: "ses_orphan",
			Requests: []pendingInputRequest{{Kind: "form", ID: "form_2"}},
		},
	}
	state := &appState{
		pendingInputs: pendingInputsState{rows: rows, signature: pendingInputsSignature(rows), stop: stop, polling: true},
	}
	w := pendingInputAlertsTestWindow(t, state)
	layout := w.TestRender(nil)
	for _, id := range []string{
		"pending-inputs-banner", "pending-inputs-heading", "dismiss-pending-inputs",
		stableWidgetID("pending-input-session", "ses_ticket"),
		stableWidgetID("pending-input-session", "ses_orphan"),
		stableWidgetID("pending-input-session-title", "ses_ticket"),
		stableWidgetID("pending-input-session-context", "ses_ticket"),
		stableWidgetID("pending-input-session-title", "ses_orphan"),
		stableWidgetID("pending-input-session-context", "ses_orphan"),
	} {
		if len(w.ResolveID(id)) == 0 {
			t.Fatalf("missing waiting alert id %s", id)
		}
	}
	if !portsTestHasText(layout, "2 sessions need your input") ||
		!portsTestHasText(layout, "Long ticket title") || !portsTestHasText(layout, "Alpha") ||
		!portsTestHasText(layout, "Untitled session") || !portsTestHasText(layout, "ses_orphan") {
		t.Fatalf("waiting alert copy missing: %v", w.EffectiveIDs())
	}
	if portsTestHasText(layout, "Input required") || portsTestHasText(layout, "perm_1") || portsTestHasText(layout, "form_2") {
		t.Fatal("waiting alert leaked repeated state or raw request details")
	}
	buttonID := w.ResolveID(stableWidgetID("pending-input-session", "ses_ticket"))[0]
	if label := portsTestLayoutText(w, layout, buttonID); label != "Open session" {
		t.Fatalf("row button label = %q, want Open session", label)
	}

	navigationTestClick(t, w, "dismiss-pending-inputs")
	current := gui.State[appState](w)
	if len(w.ResolveID("pending-inputs-banner")) != 0 || len(w.ResolveID("dismiss-pending-inputs")) != 0 {
		t.Fatal("waiting alert remained after dismiss")
	}
	if len(current.pendingInputs.rows) != 2 || current.pendingInputs.stop != stop {
		t.Fatalf("dismissing should keep polling state intact: %+v", current.pendingInputs)
	}

	// The same waiting state stays dismissed across polls.
	applyPendingInputPollResult(w, stop, rows, nil)
	pumpPendingInputResult(w, func(p *pendingInputsState) bool { return p.signature == pendingInputsSignature(rows) })
	if len(w.ResolveID("pending-inputs-banner")) != 0 {
		t.Fatal("same waiting state re-opened after dismiss")
	}

	// A changed request list is a new alert state and re-enables the banner.
	changedRows := append([]pendingInputSession(nil), rows...)
	changedRows[0].Requests = []pendingInputRequest{{Kind: "permission", ID: "perm_1"}, {Kind: "form", ID: "form_2"}}
	applyPendingInputPollResult(w, stop, changedRows, nil)
	pumpPendingInputResult(w, func(p *pendingInputsState) bool {
		return p.signature == pendingInputsSignature(changedRows)
	})
	if len(w.ResolveID("pending-inputs-banner")) == 0 {
		t.Fatal("changed waiting state did not re-enable the alert")
	}

	navigationTestClick(t, w, "dismiss-pending-inputs")
	if len(w.ResolveID("pending-inputs-banner")) != 0 {
		t.Fatal("waiting alert not dismissed before empty pass")
	}

	// A successful empty pass clears dismissal so a future waiting session shows.
	applyPendingInputPollResult(w, stop, nil, nil)
	pumpPendingInputResult(w, func(p *pendingInputsState) bool { return len(p.rows) == 0 && p.message == "" })
	current = gui.State[appState](w)
	if current.pendingInputs.dismissedKey != "" {
		t.Fatalf("empty pass left stale dismissal: %q", current.pendingInputs.dismissedKey)
	}
	applyPendingInputPollResult(w, stop, rows, nil)
	pumpPendingInputResult(w, func(p *pendingInputsState) bool { return len(p.rows) == 2 })
	if len(w.ResolveID("pending-inputs-banner")) == 0 {
		t.Fatal("future waiting session stayed hidden after empty pass")
	}
}

func TestPendingInputsAlertFailureRetainsRowsUnderErrorSection(t *testing.T) {
	stop := make(chan struct{})
	rows := []pendingInputSession{
		{
			SessionID: "ses_ticket", Label: "Ticket title · Alpha", Title: "Ticket title", Context: "Alpha",
			WorkspaceID: "ws1", Filename: "ticket.md",
			Requests: []pendingInputRequest{{Kind: "permission", ID: "perm_1"}},
		},
	}
	state := &appState{pendingInputs: pendingInputsState{rows: rows, signature: pendingInputsSignature(rows), stop: stop}}
	w := pendingInputAlertsTestWindow(t, state)
	applyPendingInputPollResult(w, stop, nil, errors.New("OpenCode API returned HTTP 500 Internal Server Error"))
	pumpPendingInputResult(w, func(p *pendingInputsState) bool {
		return p.message == "OpenCode API returned HTTP 500 Internal Server Error"
	})
	layout := w.TestRender(nil)
	for _, id := range []string{
		"pending-inputs-banner", "pending-inputs-unavailable", "pending-inputs-heading",
		"dismiss-pending-inputs", stableWidgetID("pending-input-session", "ses_ticket"),
	} {
		if len(w.ResolveID(id)) == 0 {
			t.Fatalf("failure alert missing id %s", id)
		}
	}
	outer, ok := layout.FindByID(w.ResolveID("pending-inputs-banner")[0])
	if !ok || outer.Shape == nil || outer.Shape.Width <= 0 {
		t.Fatal("combined pending alert root missing")
	}
	banner, ok := layout.FindByID(w.ResolveID("pending-inputs-error")[0])
	if !ok || banner.Shape == nil || !banner.Shape.Color.Eq(torOSAlertErrorFill) {
		t.Fatal("failure section should use the error alert surface above retained rows")
	}
	if !portsTestHasText(layout, "Can't check which sessions need input") ||
		!portsTestHasText(layout, "OpenCode API returned HTTP 500 Internal Server Error") ||
		!portsTestHasText(layout, "1 session needs your input") || !portsTestHasText(layout, "Ticket title") {
		t.Fatalf("failure copy or retained rows missing: %v", w.EffectiveIDs())
	}
	current := gui.State[appState](w)
	if len(current.pendingInputs.rows) != 1 {
		t.Fatalf("failure dropped retained rows: %+v", current.pendingInputs.rows)
	}

	// Dismissing the failure hides the combined banner until a new state arrives.
	navigationTestClick(t, w, "dismiss-pending-inputs")
	if len(w.ResolveID("pending-inputs-banner")) != 0 {
		t.Fatal("failure alert remained after dismiss")
	}
	applyPendingInputPollResult(w, stop, nil, errors.New("OpenCode API returned HTTP 502 Bad Gateway"))
	pumpPendingInputResult(w, func(p *pendingInputsState) bool { return strings.Contains(p.message, "502") })
	if len(w.ResolveID("pending-inputs-banner")) == 0 {
		t.Fatal("changed failure message did not re-enable the alert")
	}
}

func TestPendingInputsAlertErrorOnlyShowsErrorAlert(t *testing.T) {
	stop := make(chan struct{})
	state := &appState{pendingInputs: pendingInputsState{message: "OpenCode API returned HTTP 500 Internal Server Error", stop: stop}}
	w := pendingInputAlertsTestWindow(t, state)
	layout := w.TestRender(nil)
	if len(w.ResolveID("pending-inputs-banner")) == 0 || len(w.ResolveID("pending-inputs-unavailable")) == 0 {
		t.Fatalf("error-only banner missing: %v", w.EffectiveIDs())
	}
	if len(w.ResolveID("pending-inputs-heading")) != 0 || len(w.ResolveID("pending-inputs-attention")) != 0 {
		t.Fatal("error-only banner rendered waiting rows")
	}
	banner, _ := layout.FindByID(w.ResolveID("pending-inputs-banner")[0])
	if banner == nil || banner.Shape == nil || !banner.Shape.Color.Eq(torOSAlertErrorFill) {
		t.Fatal("error-only banner should use the error surface")
	}
}

func TestPreferenceNoticeUsesErrorBannerAndDismisses(t *testing.T) {
	state := &appState{
		displayPreferenceNotice: "Couldn't save display preferences",
		displayPreferenceDetail: "File navigator width: database is locked",
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 640, Height: 240,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				current := gui.State[appState](win)
				if current.displayPreferenceNotice == "" {
					return gui.Column(gui.ContainerCfg{Sizing: gui.FillFit})
				}
				return appNoticeBanner(current.displayPreferenceNotice, current.displayPreferenceDetail)
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	layout := w.TestRender(nil)
	if len(w.ResolveID("app-notice")) == 0 || len(w.ResolveID("app-notice-text")) == 0 {
		t.Fatalf("preference notice ids missing: %v", w.EffectiveIDs())
	}
	banner, _ := layout.FindByID(w.ResolveID("app-notice")[0])
	if banner == nil || banner.Shape == nil || !banner.Shape.Color.Eq(torOSAlertErrorFill) {
		t.Fatal("preference failure should use the error alert surface")
	}
	if !portsTestHasText(layout, "Couldn't save display preferences") ||
		!portsTestHasText(layout, "File navigator width: database is locked") {
		t.Fatalf("preference copy missing: %v", w.EffectiveIDs())
	}
	navigationTestClick(t, w, "dismiss-app-notice")
	current := gui.State[appState](w)
	if current.displayPreferenceNotice != "" || current.displayPreferenceDetail != "" || len(w.ResolveID("app-notice")) != 0 {
		t.Fatalf("preference notice not dismissed: %q/%q", current.displayPreferenceNotice, current.displayPreferenceDetail)
	}
}

func TestPreferenceLoadFailurePopulatesErrorNoticeAndDismisses(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "management.sqlite")
	if err := os.WriteFile(dbPath, []byte("not a sqlite database"), 0600); err != nil {
		t.Fatal(err)
	}
	state := &appState{
		dataPath: dbPath,
		// Sentinel values prove the failure path leaves active preferences alone.
		navigatorWidth:     333,
		changeReviewMode:   changeReviewModeSplit,
		navigationExpanded: true,
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 640, Height: 240,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				current := gui.State[appState](win)
				if current.displayPreferenceNotice == "" {
					return gui.Column(gui.ContainerCfg{Sizing: gui.FillFit})
				}
				return appNoticeBanner(current.displayPreferenceNotice, current.displayPreferenceDetail)
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	state.loadDisplayPreferences(w)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if current.displayPreferenceNotice != "" {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	current := gui.State[appState](w)
	if current.displayPreferenceNotice != "Couldn't load display preferences" {
		t.Fatalf("load failure title = %q", current.displayPreferenceNotice)
	}
	if !strings.Contains(current.displayPreferenceDetail, "read setting presentation_preferences") {
		t.Fatalf("load failure detail = %q", current.displayPreferenceDetail)
	}
	if current.navigatorWidth != 333 || current.changeReviewMode != changeReviewModeSplit || !current.navigationExpanded {
		t.Fatalf("load failure changed active preferences: width=%d mode=%q expanded=%v",
			current.navigatorWidth, current.changeReviewMode, current.navigationExpanded)
	}
	layout := w.TestRender(nil)
	banner := alertTestLayoutShape(t, w, layout, "app-notice")
	if !banner.Shape.Color.Eq(torOSAlertErrorFill) {
		t.Fatalf("load failure notice fill = %+v, want error fill", banner.Shape.Color)
	}
	if !portsTestHasText(layout, "Couldn't load display preferences") ||
		!portsTestHasText(layout, current.displayPreferenceDetail) {
		t.Fatalf("load failure copy missing: %v", w.EffectiveIDs())
	}
	if closeLayout := alertTestLayoutShape(t, w, layout, "dismiss-app-notice"); closeLayout.Shape.A11YRole != gui.AccessRoleButton {
		t.Fatalf("load failure close role = %v, want button", closeLayout.Shape.A11YRole)
	}
	navigationTestClick(t, w, "dismiss-app-notice")
	current = gui.State[appState](w)
	if current.displayPreferenceNotice != "" || current.displayPreferenceDetail != "" || len(w.ResolveID("app-notice")) != 0 {
		t.Fatalf("load failure notice not dismissed: %q / %q", current.displayPreferenceNotice, current.displayPreferenceDetail)
	}
}

func TestTicketArchiveFailureReasonsMapKnownErrorsAndKeepOthers(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{
			name: "wrapped destination exists",
			err: fmt.Errorf("Could not move ticket; destination may already exist: %w",
				&os.LinkError{Op: "link", Old: "/a", New: "/b", Err: fs.ErrExist}),
			want: "destination already exists",
		},
		{
			name: "wrapped permission denied",
			err: fmt.Errorf("Could not move ticket; %w",
				&os.PathError{Op: "open", Path: "/a", Err: fs.ErrPermission}),
			want: "permission denied",
		},
		{
			name: "changed before replacement",
			err:  errors.New("Ticket changed before replacement; no content was overwritten. Retry."),
			want: "ticket changed during move",
		},
		{
			name: "changed during move",
			err:  errors.New("Ticket changed during move; both copies were retained for recovery"),
			want: "ticket changed during move",
		},
		{
			name: "both copies retained",
			err:  errors.New("Could not move ticket; both copies were retained: link /a /b file exists"),
			want: "original ticket could not be removed",
		},
		{
			name: "remove original failed",
			err:  errors.New("Could not remove original ticket; both copies were retained: permission denied"),
			want: "original ticket could not be removed",
		},
		{
			name: "read ticket",
			err:  errors.New("read ticket: permission denied"),
			want: "ticket could not be read",
		},
		{
			name: "unknown error kept raw",
			err:  errors.New("Ticket directory is not a directory"),
			want: "Ticket directory is not a directory",
		},
	}
	for _, tc := range cases {
		if got := ticketArchiveFailureReason(tc.err); got != tc.want {
			t.Errorf("%s: ticketArchiveFailureReason(%q) = %q, want %q", tc.name, tc.err, got, tc.want)
		}
	}
	if got := ticketArchiveFailureLine(ticketArchiveFailure{WorkspaceName: "Alpha", Filename: "done.md", Reason: "destination already exists"}); got != "Alpha · done.md — destination already exists" {
		t.Fatalf("archive failure line = %q", got)
	}
	if got := ticketArchiveFailureLine(ticketArchiveFailure{WorkspaceName: "Alpha", Reason: "open failed"}); got != "Alpha — open failed" {
		t.Fatalf("directory failure line = %q", got)
	}
}

func TestPreferenceSaveFailureUsesErrorCopyAndNamesSetting(t *testing.T) {
	state := &appState{preferenceSaves: make(chan preferenceSaveRequest, 1)}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 640, Height: 240,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				current := gui.State[appState](win)
				if current.displayPreferenceNotice == "" {
					return gui.Column(gui.ContainerCfg{Sizing: gui.FillFit})
				}
				return appNoticeBanner(current.displayPreferenceNotice, current.displayPreferenceDetail)
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	done := make(chan struct{})
	go func() {
		state.runPreferenceSaveWorker(w)
		close(done)
	}()
	t.Cleanup(func() {
		close(state.preferenceSaves)
		<-done
	})
	state.preferenceSaves <- preferenceSaveRequest{kind: "width", width: 1}
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if current.displayPreferenceNotice != "" {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	current := gui.State[appState](w)
	if current.displayPreferenceNotice != "Couldn't save display preferences" ||
		!strings.HasPrefix(current.displayPreferenceDetail, "File navigator width") {
		t.Fatalf("save failure notice = %q / %q", current.displayPreferenceNotice, current.displayPreferenceDetail)
	}
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, "Couldn't save display preferences") ||
		!portsTestHasText(layout, "File navigator width") {
		t.Fatalf("save failure copy missing: %v", w.EffectiveIDs())
	}
}

func TestPendingInputsAlertLayoutStaysInsideNarrowAndWideWindows(t *testing.T) {
	for _, width := range []float32{900, 360} {
		rows := []pendingInputSession{
			{
				SessionID:   "ses_long",
				Label:       "A very long ticket title that should wrap instead of pushing the action off screen · Alpha Workspace With A Long Name",
				Title:       "A very long ticket title that should wrap instead of pushing the action off screen",
				Context:     "Alpha Workspace With A Long Name",
				WorkspaceID: "ws1", Filename: "long.md",
				Requests: []pendingInputRequest{{Kind: "permission", ID: "perm_1"}},
			},
		}
		state := &appState{pendingInputs: pendingInputsState{rows: rows, signature: pendingInputsSignature(rows), stop: make(chan struct{})}}
		w := gui.NewTestWindow(t, gui.WindowCfg{
			State: state, Width: int(width), Height: 420,
			OnInit: func(w *gui.Window) {
				w.SetView(func(win *gui.Window) gui.View {
					current := gui.State[appState](win)
					return gui.Column(gui.ContainerCfg{
						Sizing: gui.FillFill, Padding: gui.NoPadding,
						Content: []gui.View{pendingInputsBannerView(win, current)},
					})
				})
			},
		})
		w.SetSvgParser(featureSVGParser{})
		layout := w.TestRender(nil)
		bannerIDs := w.ResolveID("pending-inputs-banner")
		buttonIDs := w.ResolveID(stableWidgetID("pending-input-session", "ses_long"))
		dismissIDs := w.ResolveID("dismiss-pending-inputs")
		if len(bannerIDs) == 0 || len(buttonIDs) == 0 || len(dismissIDs) == 0 {
			t.Fatalf("width %v: alert controls missing: %v", width, w.EffectiveIDs())
		}
		banner, _ := layout.FindByID(bannerIDs[0])
		button, _ := layout.FindByID(buttonIDs[0])
		closeButton, _ := layout.FindByID(dismissIDs[0])
		if banner == nil || button == nil || closeButton == nil || banner.Shape == nil || button.Shape == nil || closeButton.Shape == nil {
			t.Fatalf("width %v: alert layout missing", width)
		}
		if banner.Shape.Width > width+0.5 || banner.Shape.Width < width-4 {
			t.Fatalf("width %v: banner width = %v", width, banner.Shape.Width)
		}
		if button.Shape.Width <= 0 || button.Shape.X+button.Shape.Width > banner.Shape.X+banner.Shape.Width+0.5 {
			t.Fatalf("width %v: Open session button clipped: button=%+v banner=%+v", width, button.Shape, banner.Shape)
		}
		if buttonRightInset := banner.Shape.X + banner.Shape.Width - (button.Shape.X + button.Shape.Width); buttonRightInset > 22 {
			t.Fatalf("width %v: Open session button should align to the row trailing edge: inset=%v", width, buttonRightInset)
		}
		if closeButton.Shape.Width != 24 || closeButton.Shape.Height != 24 ||
			closeButton.Shape.X+closeButton.Shape.Width > banner.Shape.X+banner.Shape.Width+0.5 {
			t.Fatalf("width %v: dismiss button clipped: close=%+v banner=%+v", width, closeButton.Shape, banner.Shape)
		}
	}
}

func TestTicketArchiveAlertLayoutWrapsMultiFailureLinesAtWideAndNarrowWidths(t *testing.T) {
	lines := []string{
		"Alpha Workspace With A Long Name · a-really-long-finished-ticket-filename-that-keeps-going-and-going.md — destination already exists",
		"Beta Workspace With Another Long Name · another-very-long-finished-ticket-name-that-wraps.md — permission denied",
		"Gamma Workspace With A Third Long Name · third-long-finished-ticket-filename-for-recovery.md — original ticket could not be removed",
	}
	message := strings.Join(lines, "\n")
	wideHeights := map[string]float32{}
	narrowHeights := map[string]float32{}
	for _, width := range []float32{900, 360} {
		state := &appState{ticketArchiveNotice: message}
		w := gui.NewTestWindow(t, gui.WindowCfg{
			State: state, Width: int(width), Height: 600,
			OnInit: func(w *gui.Window) {
				w.SetView(func(win *gui.Window) gui.View {
					current := gui.State[appState](win)
					return gui.Column(gui.ContainerCfg{
						Sizing: gui.FillFill, Padding: gui.NoPadding,
						Content: []gui.View{appTicketArchiveNoticeBanner(current.ticketArchiveNotice)},
					})
				})
			},
		})
		w.SetSvgParser(featureSVGParser{})
		layout := w.TestRender(nil)
		banner := alertTestLayoutShape(t, w, layout, "ticket-archive-notice")
		if banner.Shape.X < -0.5 || banner.Shape.X+banner.Shape.Width > width+0.5 ||
			banner.Shape.Width < width-4 || banner.Shape.Y+banner.Shape.Height > 600.5 {
			t.Fatalf("width %v: archive banner outside window: %+v", width, banner.Shape)
		}
		closeLayout := alertTestLayoutShape(t, w, layout, "dismiss-ticket-archive-notice")
		if closeLayout.Shape.Width != 24 || closeLayout.Shape.Height != 24 ||
			closeLayout.Shape.A11YRole != gui.AccessRoleButton ||
			!alertTestShapeContains(banner.Shape, closeLayout.Shape) {
			t.Fatalf("width %v: archive close control invalid: %+v", width, closeLayout.Shape)
		}
		title := alertTestLayoutShape(t, w, layout, "ticket-archive-notice-text")
		if portsTestLayoutText(w, layout, w.ResolveID("ticket-archive-notice-text")[0]) != "Couldn't archive finished tickets" ||
			title.Shape.A11YRole != gui.AccessRoleStaticText {
			t.Fatalf("width %v: archive title invalid: role=%v text=%q", width, title.Shape.A11YRole,
				portsTestLayoutText(w, layout, w.ResolveID("ticket-archive-notice-text")[0]))
		}
		if !alertTestShapeContains(banner.Shape, title.Shape) || alertTestShapeOverlaps(closeLayout.Shape, title.Shape) {
			t.Fatalf("width %v: archive title overlaps or escapes banner: title=%+v close=%+v banner=%+v",
				width, title.Shape, closeLayout.Shape, banner.Shape)
		}
		for index, line := range lines {
			id := fmt.Sprintf("ticket-archive-notice-line-%d", index)
			lineLayout := alertTestLayoutShape(t, w, layout, id)
			if got := portsTestLayoutText(w, layout, w.ResolveID(id)[0]); got != line {
				t.Fatalf("width %v: %s text = %q, want %q", width, id, got, line)
			}
			if lineLayout.Shape.A11YRole != gui.AccessRoleStaticText {
				t.Fatalf("width %v: %s role = %v, want static text", width, id, lineLayout.Shape.A11YRole)
			}
			if !alertTestShapeContains(banner.Shape, lineLayout.Shape) {
				t.Fatalf("width %v: %s escaped banner: line=%+v banner=%+v", width, id, lineLayout.Shape, banner.Shape)
			}
			if alertTestShapeOverlaps(closeLayout.Shape, lineLayout.Shape) {
				t.Fatalf("width %v: %s overlaps close control: line=%+v close=%+v", width, id, lineLayout.Shape, closeLayout.Shape)
			}
			if width == 900 {
				wideHeights[id] = lineLayout.Shape.Height
			} else {
				narrowHeights[id] = lineLayout.Shape.Height
			}
		}
	}
	for index := range lines {
		id := fmt.Sprintf("ticket-archive-notice-line-%d", index)
		if narrowHeights[id] <= wideHeights[id] {
			t.Fatalf("%s should wrap taller in the narrow alert: wide=%.1f narrow=%.1f", id, wideHeights[id], narrowHeights[id])
		}
	}
}

func TestCombinedPendingInputAlertLayoutAtWideAndNarrowWidths(t *testing.T) {
	rows := []pendingInputSession{
		{
			SessionID:   "ses_long_ticket",
			Title:       "A very long ticket title that should wrap instead of pushing the row action off screen",
			Context:     "Alpha Workspace With A Long Name",
			Label:       "A very long ticket title that should wrap instead of pushing the row action off screen · Alpha Workspace With A Long Name",
			WorkspaceID: "ws1", Filename: "long.md",
			Requests: []pendingInputRequest{{Kind: "permission", ID: "perm_1"}},
		},
		{
			SessionID: "ses_long_quick",
			Title:     "Another long Quick Request title that needs room to wrap across several lines",
			Context:   "Quick Request",
			Label:     "Another long Quick Request title that needs room to wrap across several lines · Quick Request",
			Requests:  []pendingInputRequest{{Kind: "form", ID: "form_2"}},
		},
	}
	message := "OpenCode API returned HTTP 500 Internal Server Error while checking pending input for tracked sessions"
	wideHeights := map[string]float32{}
	narrowHeights := map[string]float32{}
	for _, width := range []float32{900, 360} {
		signature := pendingInputsSignature(rows)
		state := &appState{pendingInputs: pendingInputsState{
			rows: rows, signature: signature, message: message, stop: make(chan struct{}),
		}}
		w := gui.NewTestWindow(t, gui.WindowCfg{
			State: state, Width: int(width), Height: 640,
			OnInit: func(w *gui.Window) {
				w.SetView(func(win *gui.Window) gui.View {
					current := gui.State[appState](win)
					return gui.Column(gui.ContainerCfg{
						Sizing: gui.FillFill, Padding: gui.NoPadding,
						Content: []gui.View{pendingInputsBannerView(win, current)},
					})
				})
			},
		})
		w.SetSvgParser(featureSVGParser{})
		layout := w.TestRender(nil)
		wrapper := alertTestLayoutShape(t, w, layout, "pending-inputs-banner")
		errorSection := alertTestLayoutShape(t, w, layout, "pending-inputs-error")
		attention := alertTestLayoutShape(t, w, layout, "pending-inputs-attention")
		if wrapper.Shape.SizeBorder != 0 {
			t.Fatalf("width %v: combined wrapper should have no border: %+v", width, wrapper.Shape)
		}
		if !errorSection.Shape.Color.Eq(torOSAlertErrorFill) {
			t.Fatalf("width %v: error section fill = %+v, want error fill", width, errorSection.Shape.Color)
		}
		if !attention.Shape.Color.Eq(torOSAlertWarningFill) {
			t.Fatalf("width %v: attention section fill = %+v, want warning fill", width, attention.Shape.Color)
		}
		for name, section := range map[string]*gui.Layout{
			"wrapper": wrapper, "error": errorSection, "attention": attention,
		} {
			shape := section.Shape
			if shape.X < -0.5 || shape.X+shape.Width > width+0.5 || shape.Width <= 0 || shape.Height <= 0 ||
				shape.Y < -0.5 || shape.Y+shape.Height > 640.5 {
				t.Fatalf("width %v: %s outside window bounds: %+v", width, name, shape)
			}
			if name != "wrapper" && !alertTestShapeContains(wrapper.Shape, shape) {
				t.Fatalf("width %v: %s outside wrapper: section=%+v wrapper=%+v", width, name, shape, wrapper.Shape)
			}
		}

		closeLayout := alertTestLayoutShape(t, w, layout, "dismiss-pending-inputs")
		if closeLayout.Shape.Width != 24 || closeLayout.Shape.Height != 24 ||
			closeLayout.Shape.A11YRole != gui.AccessRoleButton ||
			!alertTestShapeContains(errorSection.Shape, closeLayout.Shape) {
			t.Fatalf("width %v: combined close control invalid: %+v", width, closeLayout.Shape)
		}

		textBounds := []struct {
			id     string
			parent *gui.Shape
		}{
			{id: "pending-inputs-error-title", parent: errorSection.Shape},
			{id: "pending-inputs-unavailable", parent: errorSection.Shape},
			{id: "pending-inputs-heading", parent: attention.Shape},
		}
		for _, row := range rows {
			textBounds = append(textBounds,
				struct {
					id     string
					parent *gui.Shape
				}{id: stableWidgetID("pending-input-session-title", row.SessionID), parent: attention.Shape},
				struct {
					id     string
					parent *gui.Shape
				}{id: stableWidgetID("pending-input-session-context", row.SessionID), parent: attention.Shape},
			)
		}
		for _, item := range textBounds {
			textLayout := alertTestLayoutShape(t, w, layout, item.id)
			if !alertTestShapeContains(item.parent, textLayout.Shape) {
				t.Fatalf("width %v: %s escaped its banner section: text=%+v parent=%+v", width, item.id, textLayout.Shape, item.parent)
			}
			if alertTestShapeOverlaps(closeLayout.Shape, textLayout.Shape) {
				t.Fatalf("width %v: %s overlaps close control: text=%+v close=%+v", width, item.id, textLayout.Shape, closeLayout.Shape)
			}
			if width == 900 {
				wideHeights[item.id] = textLayout.Shape.Height
			} else {
				narrowHeights[item.id] = textLayout.Shape.Height
			}
		}

		for _, row := range rows {
			button := alertTestLayoutShape(t, w, layout, stableWidgetID("pending-input-session", row.SessionID))
			if button.Shape.Width <= 0 || button.Shape.Height <= 0 ||
				button.Shape.A11YRole != gui.AccessRoleButton ||
				!alertTestShapeContains(attention.Shape, button.Shape) {
				t.Fatalf("width %v: Open session button %s invalid: %+v", width, row.SessionID, button.Shape)
			}
			if got := portsTestLayoutText(w, layout, w.ResolveID(stableWidgetID("pending-input-session", row.SessionID))[0]); got != "Open session" {
				t.Fatalf("width %v: Open session button label = %q", width, got)
			}
			for _, item := range textBounds {
				textLayout := alertTestLayoutShape(t, w, layout, item.id)
				if alertTestShapeOverlaps(button.Shape, textLayout.Shape) {
					t.Fatalf("width %v: Open session button overlaps %s: button=%+v text=%+v", width, item.id, button.Shape, textLayout.Shape)
				}
			}
		}
	}
	for _, id := range []string{
		"pending-inputs-unavailable",
		stableWidgetID("pending-input-session-title", "ses_long_ticket"),
		stableWidgetID("pending-input-session-title", "ses_long_quick"),
	} {
		if narrowHeights[id] <= wideHeights[id] {
			t.Fatalf("%s should wrap taller in the narrow alert: wide=%.1f narrow=%.1f", id, wideHeights[id], narrowHeights[id])
		}
	}
}
