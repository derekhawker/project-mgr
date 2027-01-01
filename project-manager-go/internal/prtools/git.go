package prtools

import (
	"errors"
	"os/exec"
	"strings"
	"time"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/gitcli"
)

func ValidCommitID(id string) bool {
	if len(id) != 40 && len(id) != 64 {
		return false
	}
	for index := 0; index < len(id); index++ {
		b := id[index]
		if !(b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F') {
			return false
		}
	}
	return true
}

func GitInspectionEnv(noLazyFetch bool) []string {
	return gitcli.GitInspectionEnvFor(noLazyFetch, true)
}

func runBoundedGitCommand(command *exec.Cmd, timeout time.Duration, maxBytes int64, startMessage, failMessage string) ([]byte, error) {
	return gitcli.RunBoundedCommandWithInput(command, timeout, maxBytes, nil, startMessage, failMessage,
		"Git inspection timed out. Check network connectivity and try again.",
		"Git inspection response was too large or could not be read.",
		"Could not read Git inspection response.")
}

func RunGitCommand(root string, timeout time.Duration, maxBytes int64, noLazyFetch bool, args ...string) ([]byte, error) {
	command := exec.Command("git", gitcli.GitInspectionArgs(root, noLazyFetch, args...)...)
	command.Env = GitInspectionEnv(noLazyFetch)
	data, err := runBoundedGitCommand(command, timeout, maxBytes,
		"Could not run Git.", "Git inspection failed.")
	if err != nil && strings.Contains(err.Error(), "timed out") {
		return nil, errors.New("Git inspection timed out. Check network connectivity and try again.")
	}
	return data, err
}

func RunGit(root string, timeout time.Duration, maxBytes int64, args ...string) ([]byte, error) {
	return RunGitCommand(root, timeout, maxBytes, false, args...)
}

func RunGitInspect(root string, timeout time.Duration, maxBytes int64, args ...string) ([]byte, error) {
	return RunGitCommand(root, timeout, maxBytes, true, args...)
}

func EnsurePullRequestCommit(root string, number uint64, id, source string) error {
	if !ValidCommitID(id) {
		return errors.New("Invalid pull request commit ID.")
	}
	if _, err := RunGitInspect(root, 30*time.Second, 4096, "cat-file", "-e", id+"^{commit}"); err == nil {
		return nil
	}
	if number == 0 {
		return errors.New("Invalid pull request number.")
	}
	args := []string{
		"-c", "fetch.writeCommitGraph=false", "fetch", "--no-tags", "--no-recurse-submodules",
		"--no-write-fetch-head", "--no-auto-maintenance", "--refmap=", "origin", source,
	}
	if _, err := RunGit(root, 30*time.Second, 1024*1024, args...); err != nil {
		if strings.Contains(err.Error(), "timed out") {
			return errors.New("Pull request fetch timed out. Check network connectivity and try again.")
		}
		return errors.New("Could not fetch the exact pull request commits from origin; the pull request may have changed or the remote may be unavailable.")
	}
	if _, err := RunGitInspect(root, 30*time.Second, 4096, "cat-file", "-e", id+"^{commit}"); err != nil {
		return errors.New("Could not fetch the exact pull request commits from origin; the pull request may have changed or the remote may be unavailable.")
	}
	return nil
}
