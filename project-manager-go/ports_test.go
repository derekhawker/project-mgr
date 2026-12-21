//go:build linux

package main

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

func TestParsePortSelectionFollowsPreferenceContract(t *testing.T) {
	ports, err := parsePortSelection(" 3000-3002, 4200 ,4321 ")
	if err != nil {
		t.Fatal(err)
	}
	for _, port := range []int{3000, 3001, 3002, 4200, 4321} {
		if !ports[port] {
			t.Fatalf("missing port %d in %v", port, ports)
		}
	}
	if len(ports) != 5 {
		t.Fatalf("ports: %v", ports)
	}
	if empty, err := parsePortSelection("  "); err != nil || len(empty) != 0 {
		t.Fatalf("empty selection: %v, %v", empty, err)
	}
	cases := map[string]string{
		"0":              "Invalid port range: 0",
		"65536":          "Invalid port: 65536",
		"3010-3000":      "Invalid port range: 3010-3000",
		"3000-3010-4000": "Invalid port range: 3000-3010-4000",
		"abc":            "Invalid port: abc",
		"3000 - 3010":    "Invalid port: 3000 - 3010",
	}
	for input, want := range cases {
		if _, err := parsePortSelection(input); err == nil || err.Error() != want {
			t.Fatalf("%q: got %v want %q", input, err, want)
		}
	}
	tooLong := strings.Repeat("1,", 1025)
	if _, err := parsePortSelection(tooLong); err == nil || err.Error() != "Port selection is too long." {
		t.Fatalf("length error: %v", err)
	}
}

func TestSavedPortSelectionTrimsAndPreservesOnInvalidEdits(t *testing.T) {
	dbPath := featureDB(t)
	selection, err := loadSavedPortSelection(dbPath)
	if err != nil || selection != defaultPortsSelection {
		t.Fatalf("default selection: %q, %v", selection, err)
	}
	if err := savePortSelection(dbPath, " 3000-3002, 4200 "); err != nil {
		t.Fatal(err)
	}
	selection, err = loadSavedPortSelection(dbPath)
	if err != nil || selection != "3000-3002, 4200" {
		t.Fatalf("saved selection: %q, %v", selection, err)
	}
	for _, invalid := range []string{"bad", "0", "4000-3000"} {
		if err := savePortSelection(dbPath, invalid); err == nil {
			t.Fatalf("expected error for %q", invalid)
		}
	}
	if got, _ := loadSavedPortSelection(dbPath); got != "3000-3002, 4200" {
		t.Fatalf("invalid save replaced setting: %q", got)
	}
	if err := savePortSelection(dbPath, defaultPortsSelection); err != nil {
		t.Fatal(err)
	}
	if got, _ := loadSavedPortSelection(dbPath); got != defaultPortsSelection {
		t.Fatalf("reset selection: %q", got)
	}
}

func TestParseLsofListenersGroupsAndOrdersRows(t *testing.T) {
	text := "p987654\ncnode\nualice\nn*:3000\nn127.0.0.1:5173\n" +
		"p987653\ncuv\nubob\nn127.0.0.1:8000\n"
	rows := parseLsofListeners(text, nil)
	if len(rows) != 2 {
		t.Fatalf("rows: %+v", rows)
	}
	if rows[0].PID != 987653 || rows[1].PID != 987654 {
		t.Fatalf("rows not ordered by PID: %+v", rows)
	}
	node := rows[1]
	if node.Name != "node" || node.Owner != "alice" || node.PID != 987654 {
		t.Fatalf("node row: %+v", node)
	}
	if len(node.Ports) != 2 || node.Ports[0] != 3000 || node.Ports[1] != 5173 {
		t.Fatalf("node ports: %v", node.Ports)
	}
	if len(node.Addresses) != 2 || node.Addresses[0] != "* (all interfaces)" || node.Addresses[1] != "127.0.0.1" {
		t.Fatalf("node addresses: %v", node.Addresses)
	}
	if rows[0].Name != "uv" || rows[0].Owner != "bob" || len(rows[0].Ports) != 1 || rows[0].Ports[0] != 8000 {
		t.Fatalf("uv row: %+v", rows[0])
	}

	unknown := parseLsofListeners("n*:4321\npnot-a-pid\nn127.0.0.1:5000\n", nil)
	if len(unknown) != 1 || unknown[0].PID != 0 || unknown[0].Identity != "" {
		t.Fatalf("unknown PID row: %+v", unknown)
	}
	if len(unknown[0].Ports) != 2 || unknown[0].Ports[0] != 4321 || unknown[0].Ports[1] != 5000 {
		t.Fatalf("unknown PID sockets kept: %+v", unknown[0])
	}
	if !lsofMeansNoMatches(1, "", " \n") || lsofMeansNoMatches(1, "listener", "") ||
		lsofMeansNoMatches(1, "", "permission denied") || lsofMeansNoMatches(2, "", "") {
		t.Fatal("lsof no-match classification failed")
	}
}

func TestParseSSListenersKeepsUnknownAndRecycledProcessesVisible(t *testing.T) {
	unknown := parseSSListeners("LISTEN 0 128 0.0.0.0:8080 0.0.0.0:*\n", map[int]string{}, map[int]string{})
	if len(unknown) != 1 || unknown[0].PID != 0 || unknown[0].Identity != "" ||
		unknown[0].Name != "Unknown process" || unknown[0].Owner != "unknown" ||
		len(unknown[0].Ports) != 1 || unknown[0].Ports[0] != 8080 ||
		unknown[0].Addresses[0] != "0.0.0.0 (all interfaces)" {
		t.Fatalf("unknown ss row: %+v", unknown)
	}
	pid := os.Getpid()
	before := map[int]string{pid: "start-before"}
	after := map[int]string{pid: "start-after"}
	recycled := parseSSListeners("LISTEN 0 128 127.0.0.1:8080 0.0.0.0:* users:((\"old-server\",pid="+strconv.Itoa(pid)+",fd=4))\n", before, after)
	if len(recycled) != 1 || recycled[0].PID != 0 || recycled[0].Identity != "" || recycled[0].Name != "old-server" {
		t.Fatalf("recycled ss row: %+v", recycled)
	}
	stable := parseSSListeners("LISTEN 0 128 127.0.0.1:8080 0.0.0.0:* users:((\"server\",pid="+strconv.Itoa(pid)+",fd=4))\n",
		map[int]string{pid: "start"}, map[int]string{pid: "start"})
	if len(stable) != 1 || stable[0].PID != pid || stable[0].Identity != "start" || stable[0].Name != "server" ||
		stable[0].Owner == "" {
		t.Fatalf("stable ss row: %+v", stable)
	}
	// Short/malformed lines are ignored.
	if rows := parseSSListeners("LISTEN 0 128\n", nil, nil); len(rows) != 0 {
		t.Fatalf("malformed ss line produced rows: %+v", rows)
	}
}

func TestPortRowKeysDistinguishUnknownPIDRows(t *testing.T) {
	first := portListener{PID: 0, Name: "first", Addresses: []string{"127.0.0.1"}, Ports: []int{3000}}
	second := portListener{PID: 0, Name: "second", Addresses: []string{"127.0.0.1"}, Ports: []int{3000}}
	if portRowKey(first) == portRowKey(second) {
		t.Fatalf("unknown PID rows share key %q", portRowKey(first))
	}
	third := portListener{PID: 0, Name: "first", Addresses: []string{"0.0.0.0"}, Ports: []int{3000}}
	if portRowKey(first) == portRowKey(third) {
		t.Fatalf("addresses do not affect key: %q", portRowKey(first))
	}
	if portRowKey(first) != portRowKey(first) {
		t.Fatal("row key is not stable")
	}
}

func TestStopVerifiedProcessRejectsUnsafeOrChangedIdentity(t *testing.T) {
	if err := stopVerifiedProcess(0, "id", time.Millisecond); err == nil {
		t.Fatal("expected PID 0 rejection")
	}
	if err := stopVerifiedProcess(os.Getpid(), "id", time.Millisecond); err == nil {
		t.Fatal("expected self rejection")
	}
	if err := stopVerifiedProcess(os.Getpid(), "", time.Millisecond); err == nil {
		t.Fatal("expected missing identity rejection")
	}
	command := exec.Command("sleep", "30")
	if err := command.Start(); err != nil {
		t.Skipf("sleep unavailable: %v", err)
	}
	defer func() {
		_ = command.Process.Kill()
		_ = command.Wait()
	}()
	pid := command.Process.Pid
	identity, err := processIdentity(pid)
	if err != nil {
		t.Fatalf("processIdentity: %v", err)
	}
	if identity == "" {
		t.Fatal("empty process identity")
	}
	if err := stopVerifiedProcess(pid, identity+"-reused", 20*time.Millisecond); err == nil ||
		!strings.Contains(err.Error(), "Process changed since it was listed") {
		t.Fatalf("changed identity error: %v", err)
	}
	if err := command.Process.Signal(syscall.Signal(0)); err != nil {
		t.Fatalf("process was killed despite identity mismatch: %v", err)
	}
	if err := stopVerifiedProcess(pid, identity, 2*time.Second); err != nil {
		t.Fatalf("verified stop failed: %v", err)
	}
	if err := command.Wait(); err == nil {
		t.Fatal("expected stopped process to exit with signal status")
	}
	if err := command.Process.Signal(syscall.Signal(0)); err == nil {
		t.Fatal("process still alive after verified stop")
	}
}

func TestStopVerifiedProcessKillsProcessIgnoringTerminate(t *testing.T) {
	command := exec.Command("/bin/sh", "-c", "trap '' TERM; while :; do :; done")
	if err := command.Start(); err != nil {
		t.Skipf("sh unavailable: %v", err)
	}
	defer func() {
		_ = command.Process.Kill()
		_ = command.Wait()
	}()
	pid := command.Process.Pid
	// Wait until the shell has installed the TERM trap before signaling.
	time.Sleep(50 * time.Millisecond)
	identity, err := processIdentity(pid)
	if err != nil {
		t.Fatalf("processIdentity: %v", err)
	}
	if err := stopVerifiedProcess(pid, identity, 150*time.Millisecond); err != nil {
		t.Fatalf("forced stop failed: %v", err)
	}
	if err := command.Wait(); err == nil {
		t.Fatal("expected killed process to exit with signal status")
	}
}

func TestRefreshPortsWithNoticeSurvivesBusyRefresh(t *testing.T) {
	started := make(chan struct{})
	release := make(chan struct{})
	var mu sync.Mutex
	calls := 0
	original := listPortListenersForRefresh
	listPortListenersForRefresh = func() ([]portListener, error) {
		mu.Lock()
		calls++
		call := calls
		mu.Unlock()
		if call == 1 {
			close(started)
			<-release
			return []portListener{{PID: 1, Name: "first", Ports: []int{3000}}}, nil
		}
		return []portListener{{PID: 2, Name: "second", Ports: []int{4200}}}, nil
	}
	defer func() { listPortListenersForRefresh = original }()

	state := &appState{}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 500, Height: 300,
		OnInit: func(w *gui.Window) {
			w.SetView(func(*gui.Window) gui.View { return gui.Text(gui.TextCfg{Text: "Ports"}) })
		},
	})
	w.TestRender(nil)
	state.refreshPortsWithNotice(w, "first notice")
	<-started
	state.refreshPortsWithNotice(w, "Stopped node (PID 1).")
	close(release)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		mu.Lock()
		done := calls >= 2
		mu.Unlock()
		current := gui.State[appState](w)
		if done && !current.ports.busy && len(current.ports.rows) == 1 && current.ports.rows[0].PID == 2 &&
			current.ports.notice == "Stopped node (PID 1)." && !current.ports.pendingRefresh {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	current := gui.State[appState](w)
	t.Fatalf("pending refresh did not preserve notice: %+v", current.ports)
}

func portsTestWindow(t *testing.T, state *appState) *gui.Window {
	t.Helper()
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 900, Height: 700,
		OnInit: func(w *gui.Window) {
			w.SetView(func(win *gui.Window) gui.View {
				return portsPage(win, gui.State[appState](win))
			})
		},
	})
	w.SetSvgParser(featureSVGParser{})
	w.TestRender(nil)
	return w
}

func portsTestResolve(t *testing.T, w *gui.Window, leaf string) string {
	t.Helper()
	ids := w.ResolveID(leaf)
	if len(ids) == 0 {
		t.Fatalf("could not resolve %q; effective IDs: %v", leaf, w.EffectiveIDs())
	}
	return ids[0]
}

func portsTestHasText(layout *gui.Layout, text string) bool {
	if layout == nil {
		return false
	}
	if layout.Shape != nil && layout.Shape.TC != nil {
		if layout.Shape.TC.Text == text || strings.Contains(layout.Shape.TC.Text, text) {
			return true
		}
	}
	for i := range layout.Children {
		if portsTestHasText(&layout.Children[i], text) {
			return true
		}
	}
	return false
}

func TestPortsResetInvalidatesInflightSelectionLoad(t *testing.T) {
	dbPath := featureDB(t)
	if err := savePortSelection(dbPath, "4200"); err != nil {
		t.Fatal(err)
	}
	started := make(chan struct{})
	release := make(chan struct{})
	originalLoad := loadSavedPortSelectionForOpen
	originalList := listPortListenersForRefresh
	loadSavedPortSelectionForOpen = func(string) (string, error) {
		close(started)
		<-release
		return "3000", nil
	}
	listPortListenersForRefresh = func() ([]portListener, error) { return nil, nil }
	defer func() {
		loadSavedPortSelectionForOpen = originalLoad
		listPortListenersForRefresh = originalList
	}()
	state := &appState{dataPath: dbPath}
	w := portsTestWindow(t, state)
	state.openPorts(w)
	<-started
	state.resetPortSelection(w)
	close(release)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		saved, _ := loadSavedPortSelection(dbPath)
		if !current.ports.busy && saved == defaultPortsSelection && current.ports.selectedError == nil {
			if current.ports.selection != defaultPortsSelection {
				t.Fatalf("in-flight load overwrote reset: %q", current.ports.selection)
			}
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	current := gui.State[appState](w)
	t.Fatalf("reset did not settle: selection=%q savedSelection=%q err=%v", current.ports.selection, current.ports.savedSelection, current.ports.selectedError)
}

func TestPortsSelectionSaveFailureRollsBack(t *testing.T) {
	dbPath := featureDB(t)
	featureExec(t, dbPath, `CREATE TRIGGER fail_settings_insert BEFORE INSERT ON settings BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	featureExec(t, dbPath, `CREATE TRIGGER fail_settings_update BEFORE UPDATE ON settings BEGIN SELECT RAISE(ABORT, 'disk full'); END`)
	state := &appState{dataPath: dbPath}
	state.ports = portsState{
		selection: "3000-3010", savedSelection: "3000-3010", allPorts: true, notice: "previous notice",
		editorInit: true, insertAt: -1, editing: -1, expanded: map[string]bool{},
	}
	w := portsTestWindow(t, state)

	state.resetPortSelection(w)
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current := gui.State[appState](w)
		if current.ports.selectedError != nil {
			if current.ports.selection != "3000-3010" || !current.ports.allPorts ||
				current.ports.notice != "previous notice" || current.ports.savedSelection != "3000-3010" {
				t.Fatalf("reset rollback mismatched: %+v", current.ports)
			}
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	current := gui.State[appState](w)
	if current.ports.selectedError == nil {
		t.Fatal("reset save failure was not reported")
	}

	current.ports.selectedError = nil
	current.ports.selection = "3000"
	current.ports.savedSelection = "3000"
	current.changePortSelection(w, "4200")
	deadline = time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current = gui.State[appState](w)
		if current.ports.selectedError != nil {
			if current.ports.selection != "3000" || current.ports.selectionEdited ||
				current.ports.savedSelection != "3000" {
				t.Fatalf("selection rollback mismatched: %+v", current.ports)
			}
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("selection save failure was not reported: %+v", current.ports)
}

func TestPortsTagEditorInteractions(t *testing.T) {
	dbPath := featureDB(t)
	state := &appState{dataPath: dbPath}
	state.ports = portsState{
		selection: "3000-3010,4200,5173", savedSelection: "3000-3010,4200,5173",
		editorInit: true, insertAt: -1, editing: -1, expanded: map[string]bool{},
	}
	w := portsTestWindow(t, state)
	if !portsTestHasText(w.TestRender(nil), "3000 — 3010") {
		t.Fatal("range tag does not render with a spaced em dash")
	}

	removeLeaf := stableWidgetID("ports-tag-remove", "1:4200")
	if err := w.TestClick(portsTestResolve(t, w, removeLeaf)); err != nil {
		t.Fatal(err)
	}
	current := gui.State[appState](w)
	if current.ports.selection != "3000-3010,5173" || current.ports.insertAt != 1 || current.ports.editing != -1 {
		t.Fatalf("remove tag state: %+v", current.ports)
	}
	if !strings.HasSuffix(w.FocusID(), "ports-entry") {
		t.Fatalf("remove did not focus entry: %q", w.FocusID())
	}

	// The entry sits before the tag at insertAt, so new ports insert there.
	entryID := portsTestResolve(t, w, "ports-entry")
	if err := w.TestType(entryID, "4321,"); err != nil {
		t.Fatal(err)
	}
	current = gui.State[appState](w)
	if current.ports.selection != "3000-3010,4321,5173" || current.ports.draft != "" {
		t.Fatalf("comma did not commit inserted port: %+v", current.ports)
	}

	// Escape cancels an in-place tag edit.
	editLeaf := stableWidgetID("ports-tag-edit", "0:3000-3010")
	if err := w.TestClick(portsTestResolve(t, w, editLeaf)); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	current = gui.State[appState](w)
	if current.ports.editing != 0 || !current.ports.rangeMode || current.ports.start != "3000" || current.ports.end != "3010" {
		t.Fatalf("range edit state: %+v", current.ports)
	}
	if !portsTestHasText(w.TestRender(nil), "4321") {
		t.Fatal("other tags were hidden while editing a range")
	}
	startID := portsTestResolve(t, w, "ports-range-start")
	if err := w.TestKey(startID, gui.KeyTab, 0); err != nil {
		t.Fatal(err)
	}
	endID := portsTestResolve(t, w, "ports-range-end")
	if w.FocusID() != endID {
		t.Fatalf("Tab from range start focused %q want %q", w.FocusID(), endID)
	}
	// Backspace can clear below the start while typing so the end remains
	// editable; validation reports the incomplete range until it is valid.
	if err := w.TestKey(endID, gui.KeyBackspace, 0); err != nil {
		t.Fatal(err)
	}
	current = gui.State[appState](w)
	if current.ports.end != "301" || !portsEditorAlertVisible(&current.ports) {
		t.Fatalf("range end did not remain editable: %+v", current.ports)
	}
	if err := w.TestType(endID, "5"); err != nil {
		t.Fatal(err)
	}
	current = gui.State[appState](w)
	if current.ports.end != "3015" || portsEditorAlertVisible(&current.ports) {
		t.Fatalf("range end did not accept replacement digits: %+v", current.ports)
	}
	for i := 0; i < 4; i++ {
		if err := w.TestKey(endID, gui.KeyBackspace, 0); err != nil {
			t.Fatal(err)
		}
	}
	current = gui.State[appState](w)
	if current.ports.end != "" {
		t.Fatalf("range end did not clear: %+v", current.ports)
	}
	if err := w.TestKey(endID, gui.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	current = gui.State[appState](w)
	if current.ports.selection != "3000,4321,5173" || current.ports.editing != -1 || current.ports.rangeMode {
		t.Fatalf("committed range state: %+v", current.ports)
	}
	if !strings.HasSuffix(w.FocusID(), "ports-entry") {
		t.Fatalf("range commit did not focus entry: %q", w.FocusID())
	}

	// Escape cancels a single-tag edit without changing the selection.
	editLeaf = stableWidgetID("ports-tag-edit", "1:4321")
	if err := w.TestClick(portsTestResolve(t, w, editLeaf)); err != nil {
		t.Fatal(err)
	}
	editEntryID := portsTestResolve(t, w, "ports-edit-entry")
	if err := w.TestKey(editEntryID, gui.KeyEscape, 0); err != nil {
		t.Fatal(err)
	}
	current = gui.State[appState](w)
	if current.ports.editing != -1 || current.ports.selection != "3000,4321,5173" || current.ports.draft != "" {
		t.Fatalf("Escape did not cancel edit: %+v", current.ports)
	}
	if !strings.HasSuffix(w.FocusID(), "ports-entry") {
		t.Fatalf("Escape did not return focus to entry: %q", w.FocusID())
	}

	// A valid single-tag edit commits on blur.
	if err := w.TestClick(portsTestResolve(t, w, editLeaf)); err != nil {
		t.Fatal(err)
	}
	editEntryID = portsTestResolve(t, w, "ports-edit-entry")
	for i := 0; i < 2; i++ {
		if err := w.TestKey(editEntryID, gui.KeyBackspace, 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.TestType(editEntryID, "01"); err != nil {
		t.Fatal(err)
	}
	if err := w.TestFocus(portsTestResolve(t, w, "ports-refresh")); err != nil {
		t.Fatal(err)
	}
	w.TestRender(nil)
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current = gui.State[appState](w)
		if current.ports.editing == -1 && current.ports.selection == "3000,4301,5173" {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	if current.ports.selection != "3000,4301,5173" {
		t.Fatalf("blur did not commit valid edit: %+v", current.ports)
	}

	// An invalid single-tag edit is discarded on blur.
	editLeaf = stableWidgetID("ports-tag-edit", "1:4301")
	if err := w.TestClick(portsTestResolve(t, w, editLeaf)); err != nil {
		t.Fatal(err)
	}
	editEntryID = portsTestResolve(t, w, "ports-edit-entry")
	if err := w.TestType(editEntryID, "x"); err != nil {
		t.Fatal(err)
	}
	if err := w.TestFocus(portsTestResolve(t, w, "ports-refresh")); err != nil {
		t.Fatal(err)
	}
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		w.PumpFrame()
		w.TestRender(nil)
		current = gui.State[appState](w)
		if current.ports.editing == -1 {
			break
		}
		time.Sleep(2 * time.Millisecond)
	}
	current = gui.State[appState](w)
	if current.ports.editing != -1 || current.ports.selection != "3000,4301,5173" {
		t.Fatalf("invalid blur did not discard edit: %+v", current.ports)
	}

	// Backspace in an empty entry removes the immediately preceding tag.
	entryID = portsTestResolve(t, w, "ports-entry")
	if err := w.TestKey(entryID, gui.KeyBackspace, 0); err != nil {
		t.Fatal(err)
	}
	current = gui.State[appState](w)
	if current.ports.selection != "3000,4301" || current.ports.insertAt != 2 {
		t.Fatalf("empty entry Backspace did not remove previous tag: %+v", current.ports)
	}

	// Colon starts a range with matching start and end; Enter commits it.
	entryID = portsTestResolve(t, w, "ports-entry")
	if err := w.TestType(entryID, "8080:"); err != nil {
		t.Fatal(err)
	}
	current = gui.State[appState](w)
	if !current.ports.rangeMode || current.ports.start != "8080" || current.ports.end != "8080" ||
		current.ports.editing != -1 || current.ports.draft != "" {
		t.Fatalf("colon did not start range: %+v", current.ports)
	}
	layout := w.TestRender(nil)
	if len(w.ResolveID("ports-entry")) != 0 {
		t.Fatalf("stale add entry remained while starting a new range")
	}
	endID = portsTestResolve(t, w, "ports-range-end")
	if w.FocusID() != endID {
		t.Fatalf("colon did not focus range end: %q want %q", w.FocusID(), endID)
	}
	if err := w.TestKey(endID, gui.KeyEnter, 0); err != nil {
		t.Fatal(err)
	}
	current = gui.State[appState](w)
	if current.ports.selection != "3000,4301,8080" || current.ports.rangeMode {
		t.Fatalf("new range commit: %+v", current.ports)
	}

	// Inline validation reports invalid drafts with the exact Tauri message.
	entryID = portsTestResolve(t, w, "ports-entry")
	if err := w.TestType(entryID, "12a"); err != nil {
		t.Fatal(err)
	}
	validationID := portsTestResolve(t, w, "ports-selection-validation")
	if got := portsTestLayoutText(w, w.TestRender(nil), validationID); got != portsEditorAlertText {
		t.Fatalf("validation alert text = %q want %q", got, portsEditorAlertText)
	}
	for i := 0; i < 3; i++ {
		if err := w.TestKey(entryID, gui.KeyBackspace, 0); err != nil {
			t.Fatal(err)
		}
	}

	// The mode toggle switches to plain text and back to tags.
	if err := w.TestClick(portsTestResolve(t, w, "ports-mode-toggle")); err != nil {
		t.Fatal(err)
	}
	current = gui.State[appState](w)
	if !current.ports.plainText {
		t.Fatal("mode toggle did not switch to plain text")
	}
	layout = w.TestRender(nil)
	if got := portsTestLayoutText(w, layout, portsTestResolve(t, w, "ports-plain-input")); got == "" {
		t.Fatal("plain-text editor missing")
	}
	if !portsTestHasText(layout, "Use port tags") {
		t.Fatal("toggle label did not switch to Use port tags")
	}
	if err := w.TestClick(portsTestResolve(t, w, "ports-mode-toggle")); err != nil {
		t.Fatal(err)
	}
	current = gui.State[appState](w)
	if current.ports.plainText {
		t.Fatal("mode toggle did not return to tags")
	}
}

func portsTestLayoutText(w *gui.Window, layout *gui.Layout, effectiveID string) string {
	found, ok := layout.FindByID(effectiveID)
	if !ok || found == nil {
		return ""
	}
	var collect func(*gui.Layout) string
	collect = func(node *gui.Layout) string {
		if node == nil {
			return ""
		}
		if node.Shape != nil && node.Shape.TC != nil && node.Shape.TC.Text != "" {
			return node.Shape.TC.Text
		}
		for i := range node.Children {
			if got := collect(&node.Children[i]); got != "" {
				return got
			}
		}
		return ""
	}
	return collect(found)
}
