package livecontrol

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/livecontrol/protocol"
	"github.com/go-gui-org/go-gui/gui"
)

type liveTestState struct {
	clicks   int
	selected string
	input    string
	entered  int
}

func liveTestView(w *gui.Window) gui.View {
	s := gui.State[liveTestState](w)
	selectedState := func(match string) gui.AccessState {
		if s.selected == match {
			return gui.AccessStateSelected
		}
		return gui.AccessStateNone
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NewPadding(8, 8, 8, 8), Spacing: gui.SpacingPx(8),
		Content: []gui.View{
			gui.Input(gui.InputCfg{
				ID: "name-input", Text: s.input, Sizing: gui.FitFit,
				OnTextChanged: func(value string, ctx gui.EventCtx) {
					gui.State[liveTestState](ctx.Window).input = value
				},
				OnEnter: func(ctx gui.EventCtx) {
					window := ctx.Window
					window.QueueCommand(func(window *gui.Window) {
						gui.State[liveTestState](window).entered++
					})
				},
			}),
			gui.Button(gui.ButtonCfg{
				ID: "counter", Label: "Count", Sizing: gui.FitFit,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[liveTestState](ctx.Window).clicks++
				},
			}),
			gui.Text(gui.TextCfg{
				ID: "status", Text: fmt.Sprintf("clicks=%d selected=%s entered=%d", s.clicks, s.selected, s.entered),
				Sizing: gui.FitFit,
			}),
			gui.Column(gui.ContainerCfg{
				ID: "scope-a", Sizing: gui.FitFit, Padding: gui.NoPadding,
				Content: []gui.View{gui.Button(gui.ButtonCfg{
					ID: "item", Label: "A", Sizing: gui.FitFit, A11YState: selectedState("A"),
					OnClick: func(ctx gui.EventCtx) {
						gui.State[liveTestState](ctx.Window).selected = "A"
					},
				})},
			}),
			gui.Column(gui.ContainerCfg{
				ID: "scope-b", Sizing: gui.FitFit, Padding: gui.NoPadding,
				Content: []gui.View{gui.Button(gui.ButtonCfg{
					ID: "item", Label: "B", Sizing: gui.FitFit, A11YState: selectedState("B"),
					OnClick: func(ctx gui.EventCtx) {
						gui.State[liveTestState](ctx.Window).selected = "B"
					},
				})},
			}),
			gui.Button(gui.ButtonCfg{
				ID: "disabled-btn", Label: "Disabled", Disabled: true, Sizing: gui.FitFit,
				OnClick: func(ctx gui.EventCtx) {},
			}),
			gui.Column(gui.ContainerCfg{
				ID: "not-focusable", Sizing: gui.FitFit, Padding: gui.NoPadding,
				Content: []gui.View{gui.Text(gui.TextCfg{Text: "plain", Sizing: gui.FitFit})},
			}),
			gui.Column(gui.ContainerCfg{
				ID: "scroll-box", Sizing: gui.FixedFixed, Width: 200, Height: 80,
				Scrollable: true, ScrollMode: gui.ScrollVerticalOnly,
				Content: []gui.View{gui.Column(gui.ContainerCfg{
					Sizing: gui.FixedFixed, Width: 180, Height: 300, Padding: gui.NoPadding,
					Content: []gui.View{
						gui.Text(gui.TextCfg{ID: "scroll-marker", Text: "marker", Sizing: gui.FitFit}),
						gui.Column(gui.ContainerCfg{Sizing: gui.FixedFixed, Width: 180, Height: 240, Padding: gui.NoPadding}),
						gui.Button(gui.ButtonCfg{
							ID: "clipped-btn", Label: "Clipped", Sizing: gui.FitFit,
							OnClick: func(ctx gui.EventCtx) {},
						}),
					},
				})},
			}),
			gui.Column(gui.ContainerCfg{
				ID: "short-scroll", Sizing: gui.FixedFixed, Width: 120, Height: 60,
				Scrollable: true, ScrollMode: gui.ScrollVerticalOnly,
				Content: []gui.View{gui.Text(gui.TextCfg{Text: "short", Sizing: gui.FitFit})},
			}),
		},
	})
}

func newLiveTestWindow(t *testing.T) *gui.Window {
	t.Helper()
	state := &liveTestState{}
	window := gui.NewTestWindow(t, gui.WindowCfg{
		Width: 640, Height: 480, State: state,
		OnInit: func(w *gui.Window) { w.SetView(liveTestView) },
	})
	window.TestRender(nil)
	return window
}

func startHeadless(t *testing.T, window *gui.Window, socketPath string) *Server {
	t.Helper()
	server, err := startWithRunner(window, socketPath, func(fn func(*gui.Window)) { fn(window) })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Close() })
	return server
}

func newHeadlessServer(t *testing.T) (*gui.Window, *Server, *protocol.Client) {
	t.Helper()
	window := newLiveTestWindow(t)
	socketPath := filepath.Join(t.TempDir(), "live.sock")
	server := startHeadless(t, window, socketPath)
	return window, server, protocol.NewClient(socketPath)
}

func callResult(t *testing.T, client *protocol.Client, method string, params any) json.RawMessage {
	t.Helper()
	raw, apiErr, err := client.Call(method, params)
	if err != nil {
		t.Fatalf("%s transport error: %v", method, err)
	}
	if apiErr != nil {
		t.Fatalf("%s API error: %v", method, apiErr)
	}
	return raw
}

func callAPIError(t *testing.T, client *protocol.Client, method string, params any) *protocol.APIError {
	t.Helper()
	_, apiErr, err := client.Call(method, params)
	if err != nil {
		t.Fatalf("%s transport error: %v", method, err)
	}
	if apiErr == nil {
		t.Fatalf("%s: expected API error, got success", method)
	}
	return apiErr
}

func takeSnapshot(t *testing.T, client *protocol.Client) protocol.SnapshotResult {
	t.Helper()
	raw := callResult(t, client, "snapshot", nil)
	var snapshot protocol.SnapshotResult
	if err := json.Unmarshal(raw, &snapshot); err != nil {
		t.Fatalf("decode snapshot: %v", err)
	}
	return snapshot
}

func findNode(snapshot protocol.SnapshotResult, id string) (protocol.Node, bool) {
	for _, node := range snapshot.Nodes {
		if node.ID == id {
			return node, true
		}
	}
	return protocol.Node{}, false
}

func hasTextNode(snapshot protocol.SnapshotResult, text string) bool {
	for _, node := range snapshot.Nodes {
		if node.Text == text {
			return true
		}
	}
	return false
}

func TestSocketLifecyclePermissionsAndClose(t *testing.T) {
	window := newLiveTestWindow(t)
	socketPath := filepath.Join(t.TempDir(), "live.sock")
	server := startHeadless(t, window, socketPath)
	info, err := os.Lstat(socketPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSocket == 0 {
		t.Fatalf("socket path mode = %v, want socket", info.Mode())
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("socket permissions = %04o, want 0600", perm)
	}
	client := protocol.NewClient(socketPath)
	raw := callResult(t, client, "ping", nil)
	var ping struct {
		Version int `json:"version"`
	}
	if err := json.Unmarshal(raw, &ping); err != nil || ping.Version != 1 {
		t.Fatalf("ping result %s err=%v", raw, err)
	}
	if err := server.Close(); err != nil {
		t.Fatal(err)
	}
	if err := server.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := os.Lstat(socketPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("socket still exists after Close: %v", err)
	}
}

func TestStaleSocketIsCleaned(t *testing.T) {
	window := newLiveTestWindow(t)
	socketPath := filepath.Join(t.TempDir(), "live.sock")
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: socketPath, Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	listener.SetUnlinkOnClose(false)
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	if info, err := os.Lstat(socketPath); err != nil || info.Mode()&os.ModeSocket == 0 {
		t.Fatalf("stale socket not present after raw close: info=%v err=%v", info, err)
	}
	startHeadless(t, window, socketPath)
	info, err := os.Lstat(socketPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("replacement socket permissions = %04o, want 0600", info.Mode().Perm())
	}
	callResult(t, protocol.NewClient(socketPath), "ping", nil)
}

func TestActiveSocketIsRefusedAndPreserved(t *testing.T) {
	window := newLiveTestWindow(t)
	socketPath := filepath.Join(t.TempDir(), "live.sock")
	startHeadless(t, window, socketPath)
	if second, err := Start(window, socketPath); err == nil {
		_ = second.Close()
		t.Fatal("second Start on active socket succeeded")
	}
	if _, err := os.Lstat(socketPath); err != nil {
		t.Fatalf("active socket removed by refused Start: %v", err)
	}
	callResult(t, protocol.NewClient(socketPath), "ping", nil)
}

func TestConcurrentStartsPublishOneServer(t *testing.T) {
	dir := t.TempDir()
	for attempt := 0; attempt < 5; attempt++ {
		socketPath := filepath.Join(dir, fmt.Sprintf("race-%d.sock", attempt))
		windows := []*gui.Window{newLiveTestWindow(t), newLiveTestWindow(t)}
		type startResult struct {
			server *Server
			err    error
		}
		results := make(chan startResult, len(windows))
		start := make(chan struct{})
		for _, window := range windows {
			w := window
			go func() {
				<-start
				server, err := startWithRunner(w, socketPath, func(fn func(*gui.Window)) { fn(w) })
				results <- startResult{server: server, err: err}
			}()
		}
		close(start)
		var active *Server
		var failures []error
		for range windows {
			result := <-results
			if result.err != nil {
				failures = append(failures, result.err)
				continue
			}
			if active != nil {
				_ = result.server.Close()
				t.Fatal("two concurrent Starts both succeeded")
			}
			active = result.server
		}
		if active == nil || len(failures) != 1 {
			if active != nil {
				_ = active.Close()
			}
			t.Fatalf("active=%v failures=%v, want one winner and one refusal", active != nil, failures)
		}
		callResult(t, protocol.NewClient(socketPath), "ping", nil)
		if err := active.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Lstat(socketPath); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("socket still exists after winner Close: %v", err)
		}
	}
}

func TestUnexpectedAcceptFailureClosesServer(t *testing.T) {
	window := newLiveTestWindow(t)
	socketPath := filepath.Join(t.TempDir(), "live.sock")
	server := startHeadless(t, window, socketPath)
	if err := server.listener.Close(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		if _, err := os.Lstat(socketPath); errors.Is(err, os.ErrNotExist) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("server did not close and remove socket after accept failure")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, _, err := protocol.NewClient(socketPath).Call("ping", nil); err == nil {
		t.Fatal("closed server still answered ping")
	}
}

func TestSetFullscreenOnOutputRejectsUnattachedWindow(t *testing.T) {
	window := newLiveTestWindow(t)
	if err := window.SetFullscreenOnOutput("HDMI-A-1"); err == nil {
		t.Fatal("SetFullscreenOnOutput succeeded without an attached backend")
	}
	if err := window.SetFullscreenOnOutput(""); err == nil {
		t.Fatal("SetFullscreenOnOutput accepted an empty output name")
	}
}

func TestNonSocketPathsAreRefusedAndPreserved(t *testing.T) {
	window := newLiveTestWindow(t)
	dir := t.TempDir()

	regularPath := filepath.Join(dir, "regular.sock")
	if err := os.WriteFile(regularPath, []byte("keep-me"), 0o600); err != nil {
		t.Fatal(err)
	}
	if server, err := Start(window, regularPath); err == nil {
		_ = server.Close()
		t.Fatal("Start removed/used a regular file")
	}
	if data, err := os.ReadFile(regularPath); err != nil || string(data) != "keep-me" {
		t.Fatalf("regular file changed: data=%q err=%v", data, err)
	}

	targetPath := filepath.Join(dir, "target")
	if err := os.WriteFile(targetPath, []byte("target"), 0o600); err != nil {
		t.Fatal(err)
	}
	symlinkPath := filepath.Join(dir, "link.sock")
	if err := os.Symlink(targetPath, symlinkPath); err != nil {
		t.Fatal(err)
	}
	if server, err := Start(window, symlinkPath); err == nil {
		_ = server.Close()
		t.Fatal("Start used a symlink path")
	}
	info, err := os.Lstat(symlinkPath)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("symlink was removed or replaced: info=%v err=%v", info, err)
	}

	if server, err := Start(window, "relative/live.sock"); err == nil {
		_ = server.Close()
		t.Fatal("Start accepted a relative socket path")
	}
}

type rawTestResponse struct {
	ID     json.RawMessage    `json:"id"`
	OK     bool               `json:"ok"`
	Result json.RawMessage    `json:"result"`
	Error  *protocol.APIError `json:"error"`
}

func rawRoundTrip(t *testing.T, conn net.Conn, reader *bufio.Reader, line string) rawTestResponse {
	t.Helper()
	if _, err := conn.Write(append([]byte(line), '\n')); err != nil {
		t.Fatalf("write request: %v", err)
	}
	responseLine, err := protocol.ReadLine(reader, 4<<20)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	var response rawTestResponse
	if err := json.Unmarshal(responseLine, &response); err != nil {
		t.Fatalf("decode response %q: %v", responseLine, err)
	}
	return response
}

func TestMalformedAndOversizedRequests(t *testing.T) {
	_, server, _ := newHeadlessServer(t)
	conn, err := net.Dial("unix", server.socketPath)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	reader := bufio.NewReaderSize(conn, 32*1024)

	malformed := rawRoundTrip(t, conn, reader, `{bad json`)
	if malformed.OK || malformed.Error == nil || malformed.Error.Code != "invalid_json" {
		t.Fatalf("malformed response: %+v", malformed)
	}
	if string(malformed.ID) != "null" {
		t.Fatalf("malformed id = %s, want null", malformed.ID)
	}

	unknown := rawRoundTrip(t, conn, reader, `{"id":"u1","method":"nope"}`)
	if unknown.OK || unknown.Error == nil || unknown.Error.Code != "unknown_method" || string(unknown.ID) != `"u1"` {
		t.Fatalf("unknown method response: %+v", unknown)
	}

	invalid := rawRoundTrip(t, conn, reader, `{"id":2,"method":""}`)
	if invalid.OK || invalid.Error == nil || invalid.Error.Code != "invalid_request" || string(invalid.ID) != "2" {
		t.Fatalf("invalid request response: %+v", invalid)
	}

	valid := rawRoundTrip(t, conn, reader, `{"id":"p1","method":"ping"}`)
	if !valid.OK || string(valid.ID) != `"p1"` || !strings.Contains(string(valid.Result), `"version":1`) {
		t.Fatalf("valid request on same connection failed: %+v result=%s", valid, valid.Result)
	}

	bigConn, err := net.Dial("unix", server.socketPath)
	if err != nil {
		t.Fatal(err)
	}
	defer bigConn.Close()
	bigReader := bufio.NewReaderSize(bigConn, 32*1024)
	bigLine := `{"id":"big","method":"ping","params":{"pad":"` + strings.Repeat("x", protocol.MaxRequestBytes+1024) + `"}}`
	big := rawRoundTrip(t, bigConn, bigReader, bigLine)
	if big.OK || big.Error == nil || big.Error.Code != "request_too_large" {
		t.Fatalf("oversized response: %+v", big)
	}
}

func TestHeadlessSnapshotAndHumanActions(t *testing.T) {
	_, _, client := newHeadlessServer(t)

	snapshot := takeSnapshot(t, client)
	if snapshot.Width != 640 || snapshot.Height != 480 {
		t.Fatalf("snapshot size = %dx%d, want 640x480", snapshot.Width, snapshot.Height)
	}
	if !snapshot.Visible || snapshot.Occluded || snapshot.Focused != "" {
		t.Fatalf("unexpected initial snapshot state: %+v", snapshot)
	}
	for _, id := range []string{
		"name-input", "counter", "status", "scope-a:item", "scope-b:item",
		"disabled-btn", "not-focusable", "scroll-box", "scroll-box:scroll-marker", "short-scroll",
	} {
		node, ok := findNode(snapshot, id)
		if !ok {
			t.Fatalf("snapshot missing node %q", id)
		}
		if node.Width <= 0 || node.Height <= 0 {
			t.Fatalf("node %q has empty bounds: %+v", id, node)
		}
	}
	item, ok := findNode(snapshot, "scope-a:item")
	if !ok || item.Leaf != "item" || item.Role != "button" {
		t.Fatalf("scoped node mismatch: ok=%v node=%+v", ok, item)
	}
	if !hasTextNode(snapshot, "clicks=0 selected= entered=0") {
		t.Fatalf("snapshot missing rendered status text: %+v", snapshot.Nodes)
	}

	// type without any focused widget is a structured no_focus error.
	noFocus := callAPIError(t, client, "type", map[string]any{"text": "x"})
	if noFocus.Code != "no_focus" {
		t.Fatalf("type without focus code = %q", noFocus.Code)
	}

	// click changes observable state and focus.
	raw := callResult(t, client, "click", map[string]any{"id": "counter"})
	var focus focusResult
	if err := json.Unmarshal(raw, &focus); err != nil || focus.Focused != "counter" {
		t.Fatalf("click result = %s err=%v", raw, err)
	}
	snapshot = takeSnapshot(t, client)
	if !hasTextNode(snapshot, "clicks=1 selected= entered=0") {
		t.Fatalf("click did not update rendered state: %+v", snapshot.Nodes)
	}
	if node, ok := findNode(snapshot, "counter"); !ok || !node.Focused {
		t.Fatalf("counter should be focused after click: ok=%v node=%+v", ok, node)
	}

	// leaf resolution and ambiguity.
	apiErr := callAPIError(t, client, "focus", map[string]any{"id": "item"})
	if apiErr.Code != "ambiguous_id" || !slicesEqual(apiErr.Candidates, []string{"scope-a:item", "scope-b:item"}) {
		t.Fatalf("ambiguous error = %+v", apiErr)
	}

	raw = callResult(t, client, "focus", map[string]any{"id": "scope-a:item"})
	if err := json.Unmarshal(raw, &focus); err != nil || focus.Focused != "scope-a:item" {
		t.Fatalf("focus result = %s err=%v", raw, err)
	}
	snapshot = takeSnapshot(t, client)
	if snapshot.Focused != "scope-a:item" {
		t.Fatalf("snapshot focused = %q", snapshot.Focused)
	}
	if node, ok := findNode(snapshot, "scope-a:item"); !ok || !node.Focused {
		t.Fatalf("scope-a:item not reported focused: ok=%v node=%+v", ok, node)
	}

	callResult(t, client, "click", map[string]any{"id": "scope-b:item"})
	snapshot = takeSnapshot(t, client)
	if !hasTextNode(snapshot, "clicks=1 selected=B entered=0") {
		t.Fatalf("exact scoped click did not select B: %+v", snapshot.Nodes)
	}
	if node, ok := findNode(snapshot, "scope-b:item"); !ok || !node.Selected {
		t.Fatalf("scope-b:item should report selected: ok=%v node=%+v", ok, node)
	}

	if apiErr := callAPIError(t, client, "click", map[string]any{"id": "missing"}); apiErr.Code != "no_such_id" {
		t.Fatalf("missing click code = %q", apiErr.Code)
	}
	if apiErr := callAPIError(t, client, "click", map[string]any{"id": "disabled-btn"}); apiErr.Code != "disabled" {
		t.Fatalf("disabled click code = %q", apiErr.Code)
	}
	if apiErr := callAPIError(t, client, "focus", map[string]any{"id": "not-focusable"}); apiErr.Code != "not_focusable" {
		t.Fatalf("non-focusable focus code = %q", apiErr.Code)
	}
	if apiErr := callAPIError(t, client, "click", map[string]any{"id": "not-focusable"}); apiErr.Code != "no_handler" {
		t.Fatalf("no-handler click code = %q", apiErr.Code)
	}
	if apiErr := callAPIError(t, client, "click", map[string]any{"id": "clipped-btn"}); apiErr.Code != "not_visible" {
		t.Fatalf("clipped click code = %q", apiErr.Code)
	}

	// typing updates the input's rendered text through normal char events.
	raw = callResult(t, client, "type", map[string]any{"id": "name-input", "text": "hello"})
	if err := json.Unmarshal(raw, &focus); err != nil || focus.Focused != "name-input" {
		t.Fatalf("type result = %s err=%v", raw, err)
	}
	snapshot = takeSnapshot(t, client)
	if !hasTextNode(snapshot, "hello") {
		t.Fatalf("snapshot missing ID-less rendered input text: %+v", snapshot.Nodes)
	}
	callResult(t, client, "type", map[string]any{"text": "!"})
	snapshot = takeSnapshot(t, client)
	if !hasTextNode(snapshot, "hello!") {
		t.Fatalf("type to current focus did not update text: %+v", snapshot.Nodes)
	}

	// key without an explicit target goes to current focus (Enter OnEnter).
	callResult(t, client, "key", map[string]any{"key": "Enter"})
	snapshot = takeSnapshot(t, client)
	if !hasTextNode(snapshot, "clicks=1 selected=B entered=1") {
		t.Fatalf("key Enter did not reach focused input: %+v", snapshot.Nodes)
	}
	// key with target focuses first, accepts modifier string, then sends key.
	callResult(t, client, "key", map[string]any{"key": "Enter", "id": "name-input", "modifiers": "shift,ctrl"})
	snapshot = takeSnapshot(t, client)
	if snapshot.Focused != "name-input" {
		t.Fatalf("key with target focused = %q", snapshot.Focused)
	}
	if !hasTextNode(snapshot, "clicks=1 selected=B entered=2") {
		t.Fatalf("key with target did not reach input: %+v", snapshot.Nodes)
	}
	if apiErr := callAPIError(t, client, "key", map[string]any{"key": "NotAKey"}); apiErr.Code != "invalid_params" {
		t.Fatalf("bad key code = %q", apiErr.Code)
	}
	if apiErr := callAPIError(t, client, "key", map[string]any{"key": "Enter", "modifiers": []string{"bogus"}}); apiErr.Code != "invalid_params" {
		t.Fatalf("bad modifier code = %q", apiErr.Code)
	}

	// tab forward and backward traverse focusable widgets in layout order.
	callResult(t, client, "focus", map[string]any{"id": "name-input"})
	raw = callResult(t, client, "tab", map[string]any{})
	if err := json.Unmarshal(raw, &focus); err != nil || focus.Focused != "counter" {
		t.Fatalf("tab forward = %s err=%v", raw, err)
	}
	raw = callResult(t, client, "tab", map[string]any{"backward": true})
	if err := json.Unmarshal(raw, &focus); err != nil || focus.Focused != "name-input" {
		t.Fatalf("tab backward = %s err=%v", raw, err)
	}

	// scroll moves the scrollable container's content.
	before, ok := findNode(takeSnapshot(t, client), "scroll-box:scroll-marker")
	if !ok {
		t.Fatal("missing scroll-marker before scroll")
	}
	callResult(t, client, "scroll", map[string]any{"id": "scroll-box", "dx": 0, "dy": -40})
	after, ok := findNode(takeSnapshot(t, client), "scroll-box:scroll-marker")
	if !ok {
		t.Fatal("missing scroll-marker after scroll")
	}
	if after.Y == before.Y {
		t.Fatalf("scroll did not move marker: before=%+v after=%+v", before, after)
	}
	if apiErr := callAPIError(t, client, "scroll", map[string]any{"id": "short-scroll", "dx": 0, "dy": -40}); apiErr.Code != "no_scroll_room" {
		t.Fatalf("short scroll code = %q", apiErr.Code)
	}
	if apiErr := callAPIError(t, client, "scroll", map[string]any{"id": "counter", "dx": 0, "dy": -40}); apiErr.Code != "no_handler" {
		t.Fatalf("non-scrollable code = %q", apiErr.Code)
	}
}

func slicesEqual(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func TestParseKeyNamesAndModifiers(t *testing.T) {
	keys := map[string]gui.KeyCode{
		"Enter": gui.KeyEnter, "Escape": gui.KeyEscape, "Tab": gui.KeyTab,
		"Backspace": gui.KeyBackspace, "Delete": gui.KeyDelete, "Insert": gui.KeyInsert,
		"Home": gui.KeyHome, "End": gui.KeyEnd, "PageUp": gui.KeyPageUp, "PageDown": gui.KeyPageDown,
		"Up": gui.KeyUp, "Down": gui.KeyDown, "Left": gui.KeyLeft, "Right": gui.KeyRight,
		"Space": gui.KeySpace, "F1": gui.KeyF1, "F12": gui.KeyF12,
		"a": gui.KeyA, "Z": gui.KeyZ, "?": gui.KeyQuestion, " ": gui.KeySpace,
	}
	for name, want := range keys {
		got, err := parseKey(name)
		if err != nil {
			t.Fatalf("parseKey(%q): %v", name, err)
		}
		if got != want {
			t.Fatalf("parseKey(%q) = %v, want %v", name, got, want)
		}
	}
	if _, err := parseKey("NotAKey"); err == nil {
		t.Fatal("parseKey accepted unknown name")
	}
	mods, err := parseModifiers([]string{"shift", "control", "alt", "meta"})
	if err != nil {
		t.Fatal(err)
	}
	wantMods := gui.ModShift | gui.ModCtrl | gui.ModAlt | gui.ModSuper
	if mods != wantMods {
		t.Fatalf("modifiers = %v, want %v", mods, wantMods)
	}
	if _, err := parseModifiers([]string{"hyper"}); err == nil {
		t.Fatal("parseModifiers accepted unknown modifier")
	}
}
