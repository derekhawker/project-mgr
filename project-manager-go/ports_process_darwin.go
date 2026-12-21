//go:build darwin

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

func listPortListeners() ([]portListener, error) {
	rows, err := runLsofListeners()
	if err != nil {
		return nil, fmt.Errorf("Cannot inspect listening ports (lsof unavailable): %v", err)
	}
	return rows, nil
}

func processIdentity(pid int) (string, error) {
	if pid <= 0 {
		return "", errors.New("Process start identity unavailable")
	}
	info, err := unix.SysctlKinfoProc("kern.proc.pid", pid)
	if err != nil || info == nil || int(info.Proc.P_pid) != pid {
		return "", errors.New("Process start identity unavailable")
	}
	return fmt.Sprintf("%d:%d", info.Proc.P_starttime.Sec, info.Proc.P_starttime.Usec), nil
}

// snapshotProcessIdentities takes one kernel snapshot instead of spawning ps
// per process. The identity format matches the Tauri proc_pidinfo contract
// (start seconds:microseconds).
func snapshotProcessIdentities() map[int]string {
	result := map[int]string{}
	entries, err := unix.SysctlKinfoProcSlice("kern.proc.all")
	if err != nil {
		return result
	}
	for index := range entries {
		pid := int(entries[index].Proc.P_pid)
		if pid <= 0 {
			continue
		}
		result[pid] = fmt.Sprintf("%d:%d", entries[index].Proc.P_starttime.Sec, entries[index].Proc.P_starttime.Usec)
	}
	return result
}

func resolvePortOwner(owner string) string {
	return owner
}

func processOwner(pid int) string {
	output, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "user=").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func processCwd(pid int) string {
	output, err := exec.Command("lsof", "-a", "-p", strconv.Itoa(pid), "-d", "cwd", "-Fn").Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(output), "\n") {
		if strings.HasPrefix(line, "n") {
			return line[1:]
		}
	}
	return ""
}

func processCommand(pid int) string {
	output, err := exec.Command("ps", "-p", strconv.Itoa(pid), "-o", "command=").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(output))
}

func processStartTime(pid int) string {
	identity, err := processIdentity(pid)
	if err != nil {
		return ""
	}
	secondsPart, _, _ := strings.Cut(identity, ":")
	startSeconds, err := strconv.ParseInt(secondsPart, 10, 64)
	if err != nil {
		return ""
	}
	seconds := time.Now().Unix() - startSeconds
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%d seconds ago", seconds)
}

func verifyProcessIdentity(pid int, expected string) error {
	current, err := processIdentity(pid)
	if err != nil {
		return err
	}
	if current != expected {
		return errors.New("Process changed since it was listed; refresh and retry.")
	}
	return nil
}

func stopVerifiedProcess(pid int, identity string, wait time.Duration) error {
	if pid <= 0 || pid == os.Getpid() || identity == "" {
		return errors.New("Cannot safely identify this process; refresh the list and retry.")
	}
	if err := verifyProcessIdentity(pid, identity); err != nil {
		return err
	}
	if err := unix.Kill(pid, unix.SIGTERM); err != nil {
		return err
	}
	time.Sleep(wait)
	if verifyProcessIdentity(pid, identity) != nil {
		return nil
	}
	if err := verifyProcessIdentity(pid, identity); err != nil {
		return nil
	}
	return unix.Kill(pid, unix.SIGKILL)
}
