package gitcli

import (
	"bytes"
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// RunBoundedCommandWithInput runs command with optional stdin bytes and
// caller-supplied error messages for timeout, output-size and output-read failures.
func RunBoundedCommandWithInput(command *exec.Cmd, timeout time.Duration, maxBytes int64, input []byte, startMessage, failMessage, timeoutMessage, sizeMessage, readMessage string) ([]byte, error) {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	output, err := os.CreateTemp("", "project-manager-command-*")
	if err != nil {
		return nil, errors.New("Could not prepare command output.")
	}
	outputPath := output.Name()
	defer os.Remove(outputPath)
	defer output.Close()
	command.Stdout = output
	command.Stderr = io.Discard
	command.Stdin = nil
	if input != nil {
		command.Stdin = bytes.NewReader(input)
	}
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err := command.Start(); err != nil {
		return nil, errors.New(startMessage)
	}
	process := command.Process
	killGroup := func() {
		if process == nil {
			return
		}
		_ = syscall.Kill(-process.Pid, syscall.SIGKILL)
		_ = process.Kill()
	}
	done := make(chan error, 1)
	go func() { done <- command.Wait() }()
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	ticker := time.NewTicker(20 * time.Millisecond)
	defer ticker.Stop()
	var waitErr error
	for {
		select {
		case waitErr = <-done:
			killGroup()
			if waitErr != nil {
				return nil, errors.New(failMessage)
			}
			goto read
		case <-timer.C:
			killGroup()
			<-done
			return nil, errors.New(timeoutMessage)
		case <-ticker.C:
			if info, statErr := output.Stat(); statErr != nil || info.Size() > maxBytes {
				killGroup()
				<-done
				return nil, errors.New(sizeMessage)
			}
		}
	}
read:
	if info, statErr := output.Stat(); statErr != nil || info.Size() > maxBytes {
		return nil, errors.New(sizeMessage)
	}
	if _, err := output.Seek(0, io.SeekStart); err != nil {
		return nil, errors.New(readMessage)
	}
	data, err := io.ReadAll(io.LimitReader(output, maxBytes+1))
	if err != nil || int64(len(data)) > maxBytes {
		return nil, errors.New(readMessage)
	}
	return data, nil
}

// GitInspectionArgs builds the hardened Git command line shared by pull
// request inspection and generated-attribute checks.
func GitInspectionArgs(root string, noLazyFetch bool, args ...string) []string {
	prefix := []string{"-C", root, "-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false",
		"-c", "submodule.recurse=false", "-c", "core.hooksPath=/dev/null"}
	if noLazyFetch {
		prefix = append([]string{"--no-lazy-fetch"}, prefix...)
	}
	return append(prefix, args...)
}

// GitInspectionEnvFor normalizes Git inspection controls.
func GitInspectionEnvFor(noLazyFetch, noReplaceObjects bool) []string {
	env := make([]string, 0, len(os.Environ())+4)
	for _, entry := range os.Environ() {
		prefix := entry
		if index := strings.IndexByte(entry, '='); index >= 0 {
			prefix = entry[:index+1]
		}
		if (noReplaceObjects && prefix == "GIT_NO_REPLACE_OBJECTS=") ||
			prefix == "GIT_TERMINAL_PROMPT=" || prefix == "GIT_OPTIONAL_LOCKS=" ||
			prefix == "GIT_NO_LAZY_FETCH=" {
			continue
		}
		env = append(env, entry)
	}
	if noReplaceObjects {
		env = append(env, "GIT_NO_REPLACE_OBJECTS=1")
	}
	env = append(env, "GIT_TERMINAL_PROMPT=0", "GIT_OPTIONAL_LOCKS=0")
	if noLazyFetch {
		env = append(env, "GIT_NO_LAZY_FETCH=1")
	}
	return env
}
