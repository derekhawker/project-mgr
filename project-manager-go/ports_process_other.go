//go:build !linux && !darwin

package main

import (
	"errors"
	"time"
)

func listPortListeners() ([]portListener, error) {
	return nil, errors.New("Port inspection is supported on Linux and macOS only.")
}
func snapshotProcessIdentities() map[int]string { return map[int]string{} }
func processIdentity(pid int) (string, error)   { return "", errors.New("unsupported") }
func resolvePortOwner(owner string) string      { return owner }
func processOwner(pid int) string               { return "" }
func processCwd(pid int) string                 { return "" }
func processCommand(pid int) string             { return "" }
func processStartTime(pid int) string           { return "" }
func stopVerifiedProcess(pid int, identity string, wait time.Duration) error {
	return errors.New("Port inspection is supported on Linux and macOS only.")
}
