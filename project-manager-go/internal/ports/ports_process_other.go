//go:build !linux && !darwin

package ports

import (
	"errors"
	"time"
)

func ListPortListeners() ([]PortListener, error) {
	return nil, errors.New("Port inspection is supported on Linux and macOS only.")
}
func SnapshotProcessIdentities() map[int]string { return map[int]string{} }
func ProcessIdentity(pid int) (string, error)   { return "", errors.New("unsupported") }
func ResolvePortOwner(owner string) string      { return owner }
func ProcessOwner(pid int) string               { return "" }
func ProcessCwd(pid int) string                 { return "" }
func ProcessCommand(pid int) string             { return "" }
func ProcessStartTime(pid int) string           { return "" }
func StopVerifiedProcess(pid int, identity string, wait time.Duration) error {
	return errors.New("Port inspection is supported on Linux and macOS only.")
}
