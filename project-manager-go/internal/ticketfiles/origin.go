package ticketfiles

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
)

func NormalizeGitHubOrigin(origin string) string {
	if strings.ContainsAny(origin, "\r\n\t ") {
		return ""
	}
	var path string
	var ok bool
	if rest, found := strings.CutPrefix(origin, "https://github.com/"); found {
		path, ok = rest, true
	} else if rest, found := strings.CutPrefix(origin, "git@github.com:"); found {
		path, ok = rest, true
	}
	if !ok {
		return ""
	}
	owner, repo, found := strings.Cut(path, "/")
	if !found || strings.Contains(repo, "/") {
		return ""
	}
	repo = strings.TrimSuffix(repo, ".git")
	if owner == "" || len(owner) > 39 || strings.HasPrefix(owner, "-") || strings.HasSuffix(owner, "-") {
		return ""
	}
	for _, r := range owner {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-') {
			return ""
		}
	}
	if repo == "" || repo == "." || repo == ".." || len(repo) > 100 {
		return ""
	}
	for _, r := range repo {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
			return ""
		}
	}
	return "https://github.com/" + owner + "/" + repo
}

func TicketProposalOriginHint(repository string) string {
	cmd := exec.Command("git", "config", "--local", "--null", "--get-all", "remote.origin.url")
	cmd.Dir = repository
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	output, err := cmd.Output()
	if err != nil || !bytes.HasSuffix(output, []byte{0}) {
		return ""
	}
	value := strings.TrimSuffix(string(output), "\x00")
	if strings.Contains(value, "\x00") {
		return ""
	}
	return NormalizeGitHubOrigin(value)
}
