package prtools

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/gitcli"
	repoops "github.com/derekhawker/project-mgr/project-manager-go/internal/repositories"
)

const ghResponseLimit int64 = 8 * 1024 * 1024

type GHRunner func(args []string) ([]byte, error)

func runBoundedCommand(command *exec.Cmd, timeout time.Duration, maxBytes int64, startMessage, failMessage string) ([]byte, error) {
	return gitcli.RunBoundedCommandWithInput(command, timeout, maxBytes, nil, startMessage, failMessage,
		"GitHub CLI request timed out. Check network connectivity and try again.",
		"GitHub CLI response was too large or could not be read.",
		"Could not read GitHub CLI response.")
}

func ghCommandEnvironment() []string {
	env := os.Environ()
	result := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if strings.HasPrefix(entry, "GH_PROMPT_DISABLED=") {
			continue
		}
		result = append(result, entry)
	}
	return append(result, "GH_PROMPT_DISABLED=1")
}

func RunGHBounded(args []string) ([]byte, error) {
	executable, err := repoops.GithubCLIPath()
	if err != nil {
		return nil, errors.New("Could not start GitHub CLI. Install gh and sign in to github.com.")
	}
	command := exec.Command(executable, args...)
	command.Env = ghCommandEnvironment()
	return runBoundedCommand(command, 30*time.Second, ghResponseLimit,
		"Could not start GitHub CLI. Install gh and sign in to github.com.",
		"GitHub CLI request failed. Check authentication, repository access, and network connectivity.")
}

type GitHubPullRequestCommits struct {
	Base struct {
		SHA string `json:"sha"`
	} `json:"base"`
	Head struct {
		SHA string `json:"sha"`
	} `json:"head"`
}

func FetchGitHubPullRequestCommits(runner GHRunner, name string, number uint64) (string, string, error) {
	if number == 0 {
		return "", "", errors.New("Invalid pull request number.")
	}
	if runner == nil {
		return "", "", errors.New("GitHub CLI is unavailable.")
	}
	output, err := runner([]string{"api", "--hostname", "github.com", fmt.Sprintf("repos/%s/pulls/%d", name, number)})
	if err != nil {
		return "", "", err
	}
	var commits GitHubPullRequestCommits
	if err := json.Unmarshal(output, &commits); err != nil {
		return "", "", errors.New("GitHub returned an invalid pull request response.")
	}
	if !ValidCommitID(commits.Base.SHA) || !ValidCommitID(commits.Head.SHA) {
		return "", "", errors.New("GitHub returned an invalid pull request response.")
	}
	return strings.ToLower(commits.Base.SHA), strings.ToLower(commits.Head.SHA), nil
}

func VerifyPullRequestCommits(runner GHRunner, name string, number uint64, expectedBase, expectedHead string) (string, string, error) {
	if number == 0 {
		return "", "", errors.New("Invalid pull request number.")
	}
	if !ValidCommitID(expectedBase) || !ValidCommitID(expectedHead) {
		return "", "", errors.New("Invalid pull request commit ID.")
	}
	base, head, err := FetchGitHubPullRequestCommits(runner, name, number)
	if err != nil {
		return "", "", err
	}
	if !strings.EqualFold(base, expectedBase) || !strings.EqualFold(head, expectedHead) {
		return "", "", errors.New("The pull request changed. Refresh the list and try again.")
	}
	return base, head, nil
}
