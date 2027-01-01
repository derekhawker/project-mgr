package main

import (
	"bufio"
	"encoding/json"
	"net"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/livecontrol/protocol"
)

func TestParseKeyArgs(t *testing.T) {
	key, mods, id, err := parseKeyArgs([]string{"Backspace", "--mods", "shift, ctrl", "--id", "name-input"})
	if err != nil {
		t.Fatal(err)
	}
	if key != "Backspace" || !reflect.DeepEqual(mods, []string{"shift", "ctrl"}) || id != "name-input" {
		t.Fatalf("parseKeyArgs = key=%q mods=%v id=%q", key, mods, id)
	}
	key, mods, id, err = parseKeyArgs([]string{"Enter", "--mods=alt", "--id=field"})
	if err != nil {
		t.Fatal(err)
	}
	if key != "Enter" || !reflect.DeepEqual(mods, []string{"alt"}) || id != "field" {
		t.Fatalf("parseKeyArgs flags = key=%q mods=%v id=%q", key, mods, id)
	}
	key, mods, id, err = parseKeyArgs([]string{"Escape"})
	if err != nil || key != "Escape" || len(mods) != 0 || id != "" {
		t.Fatalf("parseKeyArgs plain = key=%q mods=%v id=%q err=%v", key, mods, id, err)
	}
	for _, args := range [][]string{
		nil,
		{"Enter", "extra"},
		{"Enter", "--unknown"},
		{"Enter", "--mods"},
		{"Enter", "--id"},
	} {
		if _, _, _, err := parseKeyArgs(args); err == nil {
			t.Fatalf("parseKeyArgs(%v) succeeded, want error", args)
		}
	}

	if backward, err := parseBackwardArgs([]string{"--backward"}); err != nil || !backward {
		t.Fatalf("parseBackwardArgs --backward = %v, %v", backward, err)
	}
	if backward, err := parseBackwardArgs(nil); err != nil || backward {
		t.Fatalf("parseBackwardArgs empty = %v, %v", backward, err)
	}
	if _, err := parseBackwardArgs([]string{"--forward"}); err == nil {
		t.Fatal("parseBackwardArgs accepted unknown flag")
	}
}

func TestWaitSatisfiedStatesAndLeafMatching(t *testing.T) {
	nodes := []protocol.Node{
		{ID: "plain", Focusable: true},
		{ID: "scope:disabled", Leaf: "disabled", Disabled: true},
		{ID: "scope:focused", Leaf: "focused", Focused: true},
	}
	for _, test := range []struct {
		target string
		state  string
		want   bool
	}{
		{"plain", "present", true},
		{"disabled", "present", true},
		{"missing", "present", false},
		{"missing", "absent", true},
		{"plain", "absent", false},
		{"plain", "enabled", true},
		{"disabled", "enabled", false},
		{"disabled", "disabled", true},
		{"plain", "disabled", false},
		{"focused", "focused", true},
		{"scope:focused", "focused", true},
		{"plain", "focused", false},
	} {
		if got := waitSatisfied(nodes, test.target, test.state); got != test.want {
			t.Fatalf("waitSatisfied(%q, %q) = %v, want %v", test.target, test.state, got, test.want)
		}
	}
}

func startSnapshotServer(t *testing.T, snapshots ...protocol.SnapshotResult) string {
	t.Helper()
	socketPath := filepath.Join(t.TempDir(), "live.sock")
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	var mu sync.Mutex
	next := 0
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go func(conn net.Conn) {
				defer conn.Close()
				reader := bufio.NewReader(conn)
				for {
					line, err := protocol.ReadLine(reader, protocol.MaxRequestBytes)
					if err != nil {
						return
					}
					var request struct {
						ID     json.RawMessage `json:"id"`
						Method string          `json:"method"`
					}
					if err := json.Unmarshal(line, &request); err != nil || request.Method != "snapshot" {
						return
					}
					mu.Lock()
					index := next
					if index >= len(snapshots) {
						index = len(snapshots) - 1
					}
					if next < len(snapshots) {
						next++
					}
					snapshot := snapshots[index]
					mu.Unlock()
					response, err := json.Marshal(protocol.Response{ID: request.ID, OK: true, Result: snapshot})
					if err != nil {
						return
					}
					if _, err := conn.Write(append(response, '\n')); err != nil {
						return
					}
				}
			}(conn)
		}
	}()
	return socketPath
}

func TestRunWaitPollsUntilStateMatches(t *testing.T) {
	socketPath := startSnapshotServer(t,
		protocol.SnapshotResult{Nodes: []protocol.Node{{ID: "scope:button", Leaf: "button", Disabled: true}}},
		protocol.SnapshotResult{Nodes: []protocol.Node{{ID: "scope:button", Leaf: "button"}}},
	)
	client := protocol.NewClient(socketPath)
	if err := runWait(client, []string{"button", "--state", "enabled", "--timeout", "2s"}); err != nil {
		t.Fatal(err)
	}
}

func TestRunWaitTimeoutReportsUnsatisfiedState(t *testing.T) {
	socketPath := startSnapshotServer(t,
		protocol.SnapshotResult{Nodes: []protocol.Node{{ID: "scope:button", Leaf: "button", Disabled: true}}},
	)
	client := protocol.NewClient(socketPath)
	started := time.Now()
	err := runWait(client, []string{"button", "--state", "focused", "--timeout", "150ms"})
	if err == nil || !strings.Contains(err.Error(), "timeout") {
		t.Fatalf("runWait timeout error = %v", err)
	}
	if elapsed := time.Since(started); elapsed > 2*time.Second {
		t.Fatalf("runWait timeout took %s", elapsed)
	}
	if err := runWait(client, []string{"button", "--state", "bogus", "--timeout", "150ms"}); err == nil {
		t.Fatal("runWait accepted invalid state")
	}
}
