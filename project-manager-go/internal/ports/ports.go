package ports

import (
	"errors"
	"fmt"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

type PortListener struct {
	PID       int
	Identity  string
	Name      string
	Owner     string
	Addresses []string
	Ports     []int
	Cwd       string
	Command   string
	StartTime string
}

func PortAddressDisplay(host string) string {
	switch host {
	case "*", "0.0.0.0", "[::]", "::":
		return host + " (all interfaces)"
	default:
		return host
	}
}

func ParseLsofListeners(text string, identities map[int]string) []PortListener {
	byPID := map[int]*PortListener{}
	rows := map[int]*PortListener{}
	pid := 0
	name, owner := "", "unknown"
	for _, line := range strings.Split(text, "\n") {
		if len(line) < 2 {
			continue
		}
		key, value := line[:1], line[1:]
		switch key {
		case "p":
			if parsed, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && parsed >= 0 {
				pid = parsed
			} else {
				pid = 0
			}
		case "c":
			name = value
			if row := rows[pid]; row != nil {
				row.Name = value
			}
		case "u":
			owner = value
			if row := rows[pid]; row != nil {
				row.Owner = ResolvePortOwner(value)
			}
		case "n":
			colon := strings.LastIndex(value, ":")
			if colon < 0 {
				continue
			}
			port, err := strconv.Atoi(value[colon+1:])
			if err != nil || port < 0 || port > 65535 {
				continue
			}
			row := rows[pid]
			if row == nil {
				row = &PortListener{PID: pid, Name: name, Owner: ResolvePortOwner(owner)}
				rows[pid] = row
				byPID[pid] = row
			}
			address := PortAddressDisplay(value[:colon])
			if !ContainsString(row.Addresses, address) {
				row.Addresses = append(row.Addresses, address)
			}
			if !ContainsInt(row.Ports, port) {
				row.Ports = append(row.Ports, port)
			}
		}
	}
	result := make([]PortListener, 0, len(byPID))
	for _, row := range byPID {
		if saved := identities[row.PID]; saved != "" {
			if current, err := ProcessIdentity(row.PID); err == nil && current == saved {
				row.Identity = saved
			}
		}
		if row.PID > 0 {
			row.Cwd = ProcessCwd(row.PID)
			row.Command = ProcessCommand(row.PID)
			row.StartTime = ProcessStartTime(row.PID)
		}
		result = append(result, *row)
	}
	// Tauri's BTreeMap iteration returns lsof rows ordered by PID.
	sort.SliceStable(result, func(i, j int) bool { return result[i].PID < result[j].PID })
	return result
}

func ContainsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func ContainsInt(values []int, target int) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func LsofMeansNoMatches(code int, stdout, stderr string) bool {
	return code == 1 && strings.TrimSpace(stdout) == "" && strings.TrimSpace(stderr) == ""
}

func RunLsofListeners() ([]PortListener, error) {
	identities := SnapshotProcessIdentities()
	command := exec.Command("lsof", "-nP", "-iTCP", "-sTCP:LISTEN", "-Fpcuan")
	output, runErr := command.Output()
	if runErr != nil {
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			if LsofMeansNoMatches(exitErr.ExitCode(), string(output), string(exitErr.Stderr)) {
				return nil, nil
			}
			return nil, fmt.Errorf("lsof could not inspect listening ports: %s", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return nil, runErr
	}
	return ParseLsofListeners(string(output), identities), nil
}
