//go:build linux

package ports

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

func ListPortListeners() ([]PortListener, error) {
	rows, err := RunLsofListeners()
	if err == nil {
		return rows, nil
	}
	if !errors.Is(err, exec.ErrNotFound) && !strings.Contains(err.Error(), "executable file not found") {
		return nil, err
	}
	return SsPortListeners()
}

func SsPortListeners() ([]PortListener, error) {
	before := SnapshotProcessIdentities()
	command := exec.Command("ss", "-H", "-lntp")
	output, err := command.Output()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("Cannot inspect listeners: lsof and ss are unavailable")
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, fmt.Errorf("ss could not inspect listening ports: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, fmt.Errorf("Cannot inspect listeners: lsof and ss are unavailable (%v)", err)
	}
	after := SnapshotProcessIdentities()
	return ParseSSListeners(string(output), before, after), nil
}

func ParseSSListeners(text string, before, after map[int]string) []PortListener {
	var rows []PortListener
	for _, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		local := fields[3]
		colon := strings.LastIndex(local, ":")
		if colon < 0 {
			continue
		}
		port, err := strconv.Atoi(local[colon+1:])
		if err != nil || port < 0 || port > 65535 {
			continue
		}
		process := ""
		if len(fields) > 5 {
			process = strings.Join(fields[5:], " ")
		}
		pid := 0
		if index := strings.Index(process, "pid="); index >= 0 {
			rest := process[index+4:]
			end := 0
			for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
				end++
			}
			pid, _ = strconv.Atoi(rest[:end])
		}
		name := "Unknown process"
		if index := strings.Index(process, "((\""); index >= 0 {
			rest := process[index+3:]
			if end := strings.IndexByte(rest, '"'); end >= 0 {
				name = rest[:end]
			}
		}
		identity := before[pid]
		if identity == "" || after[pid] != identity {
			identity = ""
		}
		row := PortListener{
			PID: pid, Identity: identity, Name: name, Owner: "unknown",
			Addresses: []string{PortAddressDisplay(local[:colon])}, Ports: []int{port},
		}
		if identity == "" {
			row.PID = 0
		} else {
			row.Owner = ProcessOwner(pid)
			row.Cwd = ProcessCwd(pid)
			row.Command = ProcessCommand(pid)
			row.StartTime = ProcessStartTime(pid)
		}
		rows = append(rows, row)
	}
	return rows
}

func ProcessIdentity(pid int) (string, error) {
	if pid <= 0 {
		return "", errors.New("Process start identity unavailable")
	}
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
	if err != nil {
		return "", errors.New("Process start identity unavailable")
	}
	text := string(data)
	index := strings.LastIndex(text, ") ")
	if index < 0 {
		return "", errors.New("Process start identity unavailable")
	}
	fields := strings.Fields(text[index+2:])
	if len(fields) <= 19 {
		return "", errors.New("Process start identity unavailable")
	}
	return fields[19], nil
}

func SnapshotProcessIdentities() map[int]string {
	result := map[int]string{}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return result
	}
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		if identity, err := ProcessIdentity(pid); err == nil {
			result[pid] = identity
		}
	}
	return result
}

func ResolvePortOwner(owner string) string {
	uid, err := strconv.Atoi(owner)
	if err != nil {
		return owner
	}
	return UidOwnerName(uint32(uid))
}

func UidOwnerName(uid uint32) string {
	data, err := os.ReadFile("/etc/passwd")
	if err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			fields := strings.Split(line, ":")
			if len(fields) > 2 {
				if parsed, err := strconv.ParseUint(fields[2], 10, 32); err == nil && uint32(parsed) == uid {
					return fields[0]
				}
			}
		}
	}
	return fmt.Sprintf("UID %d", uid)
}

func ProcessOwner(pid int) string {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", pid))
	if err != nil {
		return "unknown"
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "Uid:") {
			fields := strings.Fields(line)
			if len(fields) > 1 {
				if uid, err := strconv.ParseUint(fields[1], 10, 32); err == nil {
					return UidOwnerName(uint32(uid))
				}
			}
		}
	}
	return "unknown"
}

func ProcessCwd(pid int) string {
	path, err := os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid))
	if err != nil {
		return ""
	}
	return path
}

func ProcessCommand(pid int) string {
	data, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return ""
	}
	command := strings.TrimSpace(strings.ReplaceAll(string(data), "\x00", " "))
	if command == "" {
		return ""
	}
	return command
}

func ProcessStartTime(pid int) string {
	ticks, err := strconv.ParseFloat(MustProcessIdentity(pid), 64)
	if err != nil {
		return ""
	}
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return ""
	}
	fields := strings.Fields(string(data))
	if len(fields) == 0 {
		return ""
	}
	uptime, err := strconv.ParseFloat(fields[0], 64)
	if err != nil {
		return ""
	}
	seconds := uptime - ticks/100.0
	if seconds < 0 {
		seconds = 0
	}
	return fmt.Sprintf("%d seconds ago", uint64(seconds))
}

func MustProcessIdentity(pid int) string {
	identity, _ := ProcessIdentity(pid)
	return identity
}

func VerifyProcessIdentity(pid int, expected string) error {
	current, err := ProcessIdentity(pid)
	if err != nil {
		return err
	}
	if current != expected {
		return errors.New("Process changed since it was listed; refresh and retry.")
	}
	return nil
}

func StopVerifiedProcess(pid int, identity string, wait time.Duration) error {
	if pid <= 0 || pid == os.Getpid() || identity == "" {
		return errors.New("Cannot safely identify this process; refresh the list and retry.")
	}
	fd, err := unix.PidfdOpen(pid, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	if err := VerifyProcessIdentity(pid, identity); err != nil {
		return err
	}
	if err := unix.PidfdSendSignal(fd, unix.SIGTERM, nil, 0); err != nil {
		return err
	}
	if WaitPidfdExit(fd, wait) {
		return nil
	}
	if err := VerifyProcessIdentity(pid, identity); err != nil {
		return nil
	}
	if err := VerifyProcessIdentity(pid, identity); err != nil {
		return nil
	}
	return unix.PidfdSendSignal(fd, unix.SIGKILL, nil, 0)
}

func WaitPidfdExit(fd int, wait time.Duration) bool {
	deadline := time.Now().Add(wait)
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return false
		}
		timeout := int(remaining / time.Millisecond)
		if timeout > 100 {
			timeout = 100
		}
		if timeout < 1 {
			timeout = 1
		}
		fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
		n, err := unix.Poll(fds, timeout)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			time.Sleep(time.Duration(timeout) * time.Millisecond)
			continue
		}
		if n > 0 {
			return true
		}
	}
}
