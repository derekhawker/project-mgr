package ui

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"sync"
	"time"

	changereview "github.com/derekhawker/project-mgr/project-manager-go/internal/changereview"
	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	"github.com/go-gui-org/go-gui/gui"
)

const (
	defaultNavigatorWidth = 285
	minNavigatorWidth     = 120
	maxNavigatorWidth     = 600
	defaultPortsSelection = "3000-3010,4200,4321,5000-5010,5173-5180,5432,6379,8000-8010,8080-8090,9229,27017"
)

const (
	changeReviewModeUnified = "unified"
	changeReviewModeSplit   = "split"
)

var presentationPreferencesMu sync.Mutex

// decodeJSONValue keeps numbers as json.Number so flattened unknown fields
// round-trip without losing precision.
func decodeJSONValue(raw string) (map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewBufferString(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return nil, errors.New("trailing characters")
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, errors.New("presentation preferences must be a JSON object")
	}
	return object, nil
}

func objectField(parent map[string]any, key string) (map[string]any, error) {
	raw, ok := parent[key]
	if !ok {
		child := map[string]any{}
		parent[key] = child
		return child, nil
	}
	child, ok := raw.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%s must be an object", key)
	}
	return child, nil
}

func stringFieldDefault(object map[string]any, key, fallback string) (string, error) {
	raw, ok := object[key]
	if !ok {
		object[key] = fallback
		return fallback, nil
	}
	value, ok := raw.(string)
	if !ok {
		return "", fmt.Errorf("%s must be a string", key)
	}
	return value, nil
}

func boolFieldDefault(object map[string]any, key string, fallback bool) (bool, error) {
	raw, ok := object[key]
	if !ok {
		object[key] = fallback
		return fallback, nil
	}
	value, ok := raw.(bool)
	if !ok {
		return false, fmt.Errorf("%s must be a boolean", key)
	}
	return value, nil
}

func parsePresentationPreferences(raw string) (map[string]any, int, string, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, 0, "", errors.New("unexpected end of JSON input")
	}
	root, err := decodeJSONValue(raw)
	if err != nil {
		return nil, 0, "", err
	}

	shared, err := objectField(root, "shared")
	if err != nil {
		return nil, 0, "", err
	}
	navigator, err := objectField(shared, "fileNavigator")
	if err != nil {
		return nil, 0, "", err
	}
	width := defaultNavigatorWidth
	if rawWidth, ok := navigator["width"]; ok {
		number, ok := rawWidth.(json.Number)
		if !ok {
			return nil, 0, "", errors.New("fileNavigator.width must be an integer")
		}
		value, err := number.Int64()
		if err != nil || value < 0 || value > int64(^uint32(0)) {
			return nil, 0, "", errors.New("fileNavigator.width must be an unsigned integer")
		}
		width = int(value)
	}
	if width < minNavigatorWidth {
		width = minNavigatorWidth
	}
	if width > maxNavigatorWidth {
		width = maxNavigatorWidth
	}
	navigator["width"] = json.Number(fmt.Sprint(width))

	changeReview, err := objectField(root, "changeReview")
	if err != nil {
		return nil, 0, "", err
	}
	mode, err := stringFieldDefault(changeReview, "mode", changeReviewModeUnified)
	if err != nil {
		return nil, 0, "", err
	}
	if mode != changeReviewModeUnified && mode != changeReviewModeSplit {
		return nil, 0, "", errors.New("changeReview.mode must be unified or split")
	}
	if rawLayers, ok := changeReview["visibleLayers"]; !ok {
		changeReview["visibleLayers"] = []any{}
	} else {
		layers, ok := rawLayers.([]any)
		if !ok {
			return nil, 0, "", errors.New("changeReview.visibleLayers must be an array")
		}
		for _, item := range layers {
			name, ok := item.(string)
			if !ok {
				return nil, 0, "", errors.New("changeReview.visibleLayers contains an invalid review layer")
			}
			if _, err := changereview.ParseReviewLayer(name); err != nil {
				return nil, 0, "", errors.New("changeReview.visibleLayers contains an invalid review layer")
			}
		}
	}

	ports, err := objectField(root, "ports")
	if err != nil {
		return nil, 0, "", err
	}
	if _, err := stringFieldDefault(ports, "selection", defaultPortsSelection); err != nil {
		return nil, 0, "", err
	}

	pullRequests, err := objectField(root, "pullRequests")
	if err != nil {
		return nil, 0, "", err
	}
	for key, fallback := range map[string]string{
		"state": "open", "author": "", "draft": "ready", "sort": "recentlyUpdated",
	} {
		if _, err := stringFieldDefault(pullRequests, key, fallback); err != nil {
			return nil, 0, "", err
		}
	}

	navigation, err := objectField(root, "navigation")
	if err != nil {
		return nil, 0, "", err
	}
	if _, err := boolFieldDefault(navigation, "expanded", false); err != nil {
		return nil, 0, "", err
	}
	return root, width, mode, nil
}

func loadPresentationPreferences(dbPath string) (int, string, bool, error) {
	raw, found, err := managementdb.ReadSetting(dbPath, "presentation_preferences")
	if err != nil {
		return 0, "", false, err
	}
	if !found {
		return defaultNavigatorWidth, changeReviewModeUnified, false, nil
	}
	root, width, mode, err := parsePresentationPreferences(raw)
	if err != nil {
		return 0, "", false, err
	}
	expanded := false
	if navigation, ok := root["navigation"].(map[string]any); ok {
		expanded, _ = navigation["expanded"].(bool)
	}
	return width, mode, expanded, nil
}

func updatePresentationPreferences(dbPath string, mutate func(root map[string]any) error) error {
	presentationPreferencesMu.Lock()
	defer presentationPreferencesMu.Unlock()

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
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()

	raw := "{}"
	var stored string
	err = conn.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = 'presentation_preferences'`).Scan(&stored)
	switch {
	case err == nil:
		raw = stored
	case errors.Is(err, sql.ErrNoRows):
	default:
		return err
	}
	root, _, _, err := parsePresentationPreferences(raw)
	if err != nil {
		return err
	}
	if err := mutate(root); err != nil {
		return err
	}
	encoded, err := json.Marshal(root)
	if err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, `INSERT INTO settings(key, value, updated_at) VALUES (?, ?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		"presentation_preferences", string(encoded), time.Now().UnixMilli()); err != nil {
		return err
	}
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return err
	}
	committed = true
	return nil
}

func saveNavigatorWidthPreference(dbPath string, width int) error {
	if width < minNavigatorWidth || width > maxNavigatorWidth {
		return errors.New("Navigator width must be between 120 and 600 pixels.")
	}
	return updatePresentationPreferences(dbPath, func(root map[string]any) error {
		shared, err := objectField(root, "shared")
		if err != nil {
			return err
		}
		navigator, err := objectField(shared, "fileNavigator")
		if err != nil {
			return err
		}
		navigator["width"] = json.Number(fmt.Sprint(width))
		return nil
	})
}

func saveChangeReviewModePreference(dbPath, mode string) error {
	if mode != changeReviewModeUnified && mode != changeReviewModeSplit {
		return errors.New("Change Review diff mode must be unified or split.")
	}
	return updatePresentationPreferences(dbPath, func(root map[string]any) error {
		changeReview, err := objectField(root, "changeReview")
		if err != nil {
			return err
		}
		changeReview["mode"] = mode
		return nil
	})
}

func saveNavigationExpandedPreference(dbPath string, expanded bool) error {
	return updatePresentationPreferences(dbPath, func(root map[string]any) error {
		navigation, err := objectField(root, "navigation")
		if err != nil {
			return err
		}
		navigation["expanded"] = expanded
		return nil
	})
}

func (s *appState) effectiveNavigatorWidth() int {
	width := s.navigatorWidth
	if width == 0 {
		width = defaultNavigatorWidth
	}
	if width < minNavigatorWidth {
		width = minNavigatorWidth
	}
	if width > maxNavigatorWidth {
		width = maxNavigatorWidth
	}
	return width
}

func (s *appState) effectiveChangeReviewMode() string {
	if s.changeReviewMode == changeReviewModeSplit {
		return changeReviewModeSplit
	}
	return changeReviewModeUnified
}

// ---- Preference load/save plumbing ---------------------------------------

type preferenceSaveRequest struct {
	kind     string // "width" | "mode" | "navExpanded"
	width    int
	mode     string
	expanded bool
}

func (s *appState) loadDisplayPreferences(window *gui.Window) {
	dbPath := s.dataPath
	go func() {
		width, mode, expanded, err := loadPresentationPreferences(dbPath)
		window.QueueCommand(func(w *gui.Window) {
			defer w.InvalidateLayout()
			current := gui.State[appState](w)
			if err != nil {
				current.displayPreferenceNotice = "Couldn't load display preferences"
				current.displayPreferenceDetail = err.Error()
				return
			}
			if !current.navigatorWidthChanged {
				current.navigatorWidth = width
			}
			if !current.navigationExpandedChanged {
				current.navigationExpanded = expanded
			}
			if !current.changeReviewModeChanged {
				current.changeReviewMode = mode
				current.changeReview.invalidateDiffPlan()
				current.pullRequests.review.panel.invalidateDiffPlan()
			}
		})
	}()
}

func (s *appState) enqueuePreferenceSave(request preferenceSaveRequest) {
	if s.preferenceSaves == nil {
		return
	}
	select {
	case s.preferenceSaves <- request:
	default:
	}
}

// runPreferenceSaveWorker serializes presentation preference writes so an
// earlier drag position can never overwrite a newer one.
func (s *appState) runPreferenceSaveWorker(window *gui.Window) {
	for request := range s.preferenceSaves {
		var err error
		setting := ""
		switch request.kind {
		case "width":
			err = saveNavigatorWidthPreference(s.dataPath, request.width)
			setting = "File navigator width"
		case "mode":
			err = saveChangeReviewModePreference(s.dataPath, request.mode)
			setting = "Diff layout"
		case "navExpanded":
			err = saveNavigationExpandedPreference(s.dataPath, request.expanded)
			setting = "Navigation menu"
		}
		if err != nil {
			title := "Couldn't save display preferences"
			detail := setting
			if detail != "" && err != nil {
				detail += ": " + err.Error()
			}
			window.QueueCommand(func(w *gui.Window) {
				current := gui.State[appState](w)
				current.displayPreferenceNotice = title
				current.displayPreferenceDetail = detail
				w.InvalidateLayout()
			})
		}
	}
}

func (s *appState) scheduleNavigatorWidthSave(window *gui.Window, width int) {
	s.navigatorSaveToken++
	token := s.navigatorSaveToken
	time.AfterFunc(300*time.Millisecond, func() {
		window.QueueCommand(func(w *gui.Window) {
			current := gui.State[appState](w)
			if current.navigatorSaveToken != token || !current.navigatorWidthChanged {
				return
			}
			current.enqueuePreferenceSave(preferenceSaveRequest{kind: "width", width: width})
		})
	})
}

func (s *appState) selectChangeReviewMode(mode string) {
	if mode != changeReviewModeSplit {
		mode = changeReviewModeUnified
	}
	if s.changeReviewMode == mode {
		return
	}
	s.changeReviewMode = mode
	s.changeReviewModeChanged = true
	s.changeReview.invalidateDiffPlan()
	s.pullRequests.review.panel.invalidateDiffPlan()
	s.enqueuePreferenceSave(preferenceSaveRequest{kind: "mode", mode: mode})
}

// ---- Shared navigator splitter geometry ----------------------------------

const (
	workspaceSidebarWidth   float32 = secondSidebarWidth
	workspaceContentPadding float32 = 2 * secondSidebarInset
	navigatorHandleWidth    float32 = 8
)

func navigatorContentWidth(window *gui.Window) float32 {
	windowWidth := 0
	if window != nil {
		windowWidth, _ = window.WindowSize()
	}
	if windowWidth <= 0 {
		windowWidth = 1100
	}
	sidebarWidth := secondSidebarColumnWidth
	if window != nil && ticketWorkSidebarCollapsed(gui.State[appState](window)) {
		sidebarWidth = ticketWorkSidebarColumnWidth
	}
	// Ticket-work pages use the flush page frame, so the splitter fills the
	// workspace pane right up to the sidebar border.
	content := float32(windowWidth) - navigationRailWidthForWindow(window) - sidebarWidth
	if content < 120 {
		content = 120
	}
	return content
}

func navigatorAvailableWidth(window *gui.Window) float32 {
	available := navigatorContentWidth(window) - navigatorHandleWidth
	if available < 1 {
		available = 1
	}
	return available
}

// navigatorPageContentWidth is the content width of a top-level destination
// page (Pull Requests review), which has no workspace sidebar.
func navigatorPageContentWidth(window *gui.Window) float32 {
	windowWidth := 0
	if window != nil {
		windowWidth, _ = window.WindowSize()
	}
	if windowWidth <= 0 {
		windowWidth = 1100
	}
	content := float32(windowWidth) - navigationRailWidthForWindow(window) - workspaceContentPadding
	if content < 120 {
		content = 120
	}
	return content
}

func navigatorContentWidthForPanel(window *gui.Window, cr *changeReviewState) float32 {
	if cr != nil && cr.readOnly {
		return navigatorPageContentWidth(window)
	}
	return navigatorContentWidth(window)
}

func navigatorAvailableWidthForPanel(window *gui.Window, cr *changeReviewState) float32 {
	available := navigatorContentWidthForPanel(window, cr) - navigatorHandleWidth
	if available < 1 {
		available = 1
	}
	return available
}

// navigatorSplitterRatio maps the persisted pixel width to the splitter's
// ratio while honoring the shared 60% navigator cap.
func (s *appState) navigatorSplitterRatio(window *gui.Window) float32 {
	content := navigatorContentWidth(window)
	available := navigatorAvailableWidth(window)
	target := float32(s.effectiveNavigatorWidth())
	if target > content*0.6 {
		target = content * 0.6
	}
	ratio := target / available
	if ratio < 0 {
		return 0
	}
	if ratio > 1 {
		return 1
	}
	return ratio
}

func (s *appState) reviewPanelSplitterRatio(window *gui.Window, cr *changeReviewState) float32 {
	content := navigatorContentWidthForPanel(window, cr)
	available := navigatorAvailableWidthForPanel(window, cr)
	target := float32(s.effectiveNavigatorWidth())
	if target > content*0.6 {
		target = content * 0.6
	}
	ratio := target / available
	if ratio < 0 {
		return 0
	}
	if ratio > 1 {
		return 1
	}
	return ratio
}

func (s *appState) updateNavigatorWidthFromRatio(window *gui.Window, ratio float32) {
	s.updateNavigatorWidthFromAvailable(window, ratio, navigatorAvailableWidth(window))
}

func (s *appState) updateReviewNavigatorWidthFromRatio(window *gui.Window, cr *changeReviewState, ratio float32) {
	s.updateNavigatorWidthFromAvailable(window, ratio, navigatorAvailableWidthForPanel(window, cr))
}

func (s *appState) updateNavigatorWidthFromAvailable(window *gui.Window, ratio float32, available float32) {
	pixel := int(math.Round(float64(ratio * available)))
	if pixel < minNavigatorWidth {
		pixel = minNavigatorWidth
	}
	if pixel > maxNavigatorWidth {
		pixel = maxNavigatorWidth
	}
	if s.navigatorWidthChanged && pixel == s.navigatorWidth {
		return
	}
	s.navigatorWidth = pixel
	s.navigatorWidthChanged = true
	s.scheduleNavigatorWidthSave(window, pixel)
}
