//go:build linux

package ports

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestParseLsofListenersGroupsAndOrdersRows(t *testing.T) {
	text := "p987654\ncnode\nualice\nn*:3000\nn127.0.0.1:5173\n" +
		"p987653\ncuv\nubob\nn127.0.0.1:8000\n"
	rows := ParseLsofListeners(text, nil)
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

	unknown := ParseLsofListeners("n*:4321\npnot-a-pid\nn127.0.0.1:5000\n", nil)
	if len(unknown) != 1 || unknown[0].PID != 0 || unknown[0].Identity != "" {
		t.Fatalf("unknown PID row: %+v", unknown)
	}
	if len(unknown[0].Ports) != 2 || unknown[0].Ports[0] != 4321 || unknown[0].Ports[1] != 5000 {
		t.Fatalf("unknown PID sockets kept: %+v", unknown[0])
	}
	if !LsofMeansNoMatches(1, "", " \n") || LsofMeansNoMatches(1, "listener", "") ||
		LsofMeansNoMatches(1, "", "permission denied") || LsofMeansNoMatches(2, "", "") {
		t.Fatal("lsof no-match classification failed")
	}
}

func TestParseSSListenersKeepsUnknownAndRecycledProcessesVisible(t *testing.T) {
	unknown := ParseSSListeners("LISTEN 0 128 0.0.0.0:8080 0.0.0.0:*\n", map[int]string{}, map[int]string{})
	if len(unknown) != 1 || unknown[0].PID != 0 || unknown[0].Identity != "" ||
		unknown[0].Name != "Unknown process" || unknown[0].Owner != "unknown" ||
		len(unknown[0].Ports) != 1 || unknown[0].Ports[0] != 8080 ||
		unknown[0].Addresses[0] != "0.0.0.0 (all interfaces)" {
		t.Fatalf("unknown ss row: %+v", unknown)
	}
	pid := os.Getpid()
	before := map[int]string{pid: "start-before"}
	after := map[int]string{pid: "start-after"}
	recycled := ParseSSListeners("LISTEN 0 128 127.0.0.1:8080 0.0.0.0:* users:((\"old-server\",pid="+strconv.Itoa(pid)+",fd=4))\n", before, after)
	if len(recycled) != 1 || recycled[0].PID != 0 || recycled[0].Identity != "" || recycled[0].Name != "old-server" {
		t.Fatalf("recycled ss row: %+v", recycled)
	}
	stable := ParseSSListeners("LISTEN 0 128 127.0.0.1:8080 0.0.0.0:* users:((\"server\",pid="+strconv.Itoa(pid)+",fd=4))\n",
		map[int]string{pid: "start"}, map[int]string{pid: "start"})
	if len(stable) != 1 || stable[0].PID != pid || stable[0].Identity != "start" || stable[0].Name != "server" ||
		stable[0].Owner == "" {
		t.Fatalf("stable ss row: %+v", stable)
	}
	// Short/malformed lines are ignored.
	if rows := ParseSSListeners("LISTEN 0 128\n", nil, nil); len(rows) != 0 {
		t.Fatalf("malformed ss line produced rows: %+v", rows)
	}
}

func TestStopVerifiedProcessRejectsUnsafeOrChangedIdentity(t *testing.T) {
	if err := StopVerifiedProcess(0, "id", time.Millisecond); err == nil {
		t.Fatal("expected PID 0 rejection")
	}
	if err := StopVerifiedProcess(os.Getpid(), "id", time.Millisecond); err == nil {
		t.Fatal("expected self rejection")
	}
	if err := StopVerifiedProcess(os.Getpid(), "", time.Millisecond); err == nil {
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
	identity, err := ProcessIdentity(pid)
	if err != nil {
		t.Fatalf("processIdentity: %v", err)
	}
	if identity == "" {
		t.Fatal("empty process identity")
	}
	if err := StopVerifiedProcess(pid, identity+"-reused", 20*time.Millisecond); err == nil ||
		!strings.Contains(err.Error(), "Process changed since it was listed") {
		t.Fatalf("changed identity error: %v", err)
	}
	if err := command.Process.Signal(syscall.Signal(0)); err != nil {
		t.Fatalf("process was killed despite identity mismatch: %v", err)
	}
	if err := StopVerifiedProcess(pid, identity, 2*time.Second); err != nil {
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
	identity, err := ProcessIdentity(pid)
	if err != nil {
		t.Fatalf("processIdentity: %v", err)
	}
	if err := StopVerifiedProcess(pid, identity, 150*time.Millisecond); err != nil {
		t.Fatalf("forced stop failed: %v", err)
	}
	if err := command.Wait(); err == nil {
		t.Fatal("expected killed process to exit with signal status")
	}
}
