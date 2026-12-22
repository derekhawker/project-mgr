package ticketfiles

import "testing"

func TestNormalizeGitHubOrigin(t *testing.T) {
	cases := map[string]string{
		"https://github.com/owner/repo":          "https://github.com/owner/repo",
		"https://github.com/owner/repo.git":      "https://github.com/owner/repo",
		"git@github.com:owner/repo.git":          "https://github.com/owner/repo",
		"https://evilgithub.com/owner/repo":      "",
		"https://github.com/owner/repo/extra":    "",
		"https://github.com/owner/repo/":         "",
		"https://github.com/-owner/repo":         "",
		"https://github.com/owner-/repo":         "",
		"https://github.com/own_er/repo":         "",
		"https://github.com/owner/..":            "",
		"https://github.com/owner/.git":          "",
		" https://github.com/owner/repo":         "",
		"https://github.com/owner/repo ":         "",
		"https://github.com/owner/repo\ttrailer": "",
		"ssh://github.com/owner/repo":            "",
	}
	for input, want := range cases {
		if got := NormalizeGitHubOrigin(input); got != want {
			t.Errorf("NormalizeGitHubOrigin(%q) = %q, want %q", input, got, want)
		}
	}
}
