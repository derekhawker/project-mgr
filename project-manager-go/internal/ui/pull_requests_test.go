package ui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	changereview "github.com/derekhawker/project-mgr/project-manager-go/internal/changereview"
	"github.com/go-gui-org/go-gui/gui"
)

func TestPullRequestFiltersAndSearchQuery(t *testing.T) {
	defaults := defaultPullRequestFilters()
	if defaults != (pullRequestFilters{State: "open", Author: "", Draft: "ready", Sort: "recentlyUpdated"}) {
		t.Fatalf("defaults: %+v", defaults)
	}
	cases := []struct {
		filters pullRequestFilters
		query   string
	}{
		{defaults, "repo:acme/repo is:pr is:open draft:false sort:updated-desc"},
		{
			pullRequestFilters{State: "closed", Author: "dependabot[bot]", Draft: "draft", Sort: "newest"},
			"repo:acme/repo is:pr is:closed is:unmerged author:app/dependabot draft:true sort:created-desc",
		},
		{
			pullRequestFilters{State: "merged", Author: "alice", Draft: "all", Sort: "oldest"},
			"repo:acme/repo is:pr is:merged author:alice sort:created-asc",
		},
		{
			pullRequestFilters{State: "all", Author: "", Draft: "all", Sort: "leastRecentlyUpdated"},
			"repo:acme/repo is:pr sort:updated-asc",
		},
	}
	for _, item := range cases {
		query, err := pullRequestSearchQuery("acme", "repo", item.filters)
		if err != nil || query != item.query {
			t.Fatalf("%+v: got %q, %v want %q", item.filters, query, err, item.query)
		}
	}
	for _, invalid := range []pullRequestFilters{
		{State: "bad", Draft: "ready", Sort: "recentlyUpdated"},
		{State: "open", Draft: "bad", Sort: "recentlyUpdated"},
		{State: "open", Draft: "ready", Sort: "bad"},
		{State: "open", Author: "bad author", Draft: "ready", Sort: "recentlyUpdated"},
		{State: "open", Author: "a.b", Draft: "ready", Sort: "recentlyUpdated"},
		{State: "open", Author: "bot[bot][bot]", Draft: "ready", Sort: "recentlyUpdated"},
		{State: "open", Author: strings.Repeat("a", 101), Draft: "ready", Sort: "recentlyUpdated"},
	} {
		if _, err := normalizePullRequestFilters(invalid); err == nil {
			t.Fatalf("expected invalid filters error: %+v", invalid)
		}
	}
	for _, args := range [][2]string{{"../acme", "repo"}, {"acme", "../repo"}, {".", "repo"}, {"acme", ".."}} {
		if _, err := pullRequestSearchQuery(args[0], args[1], defaults); err == nil ||
			err.Error() != "Invalid GitHub repository owner or name." {
			t.Fatalf("%v: %v", args, err)
		}
	}
	if query, err := pullRequestSearchQuery("acme-org", "my.repo_name-x", defaults); err != nil ||
		!strings.HasPrefix(query, "repo:acme-org/my.repo_name-x is:pr") {
		t.Fatalf("valid repository tokens: %q, %v", query, err)
	}
}

func TestListPullRequestsWithRunnerBuildsBoundedArgsAndRejectsBadCursor(t *testing.T) {
	const emptyPage = `{"data":{"search":{"issueCount":0,"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[]}}}`
	var captured [][]string
	runner := func(args []string) ([]byte, error) {
		captured = append(captured, append([]string(nil), args...))
		return []byte(emptyPage), nil
	}
	filters := pullRequestFilters{State: "open", Author: "alice", Draft: "ready", Sort: "newest"}
	page, err := listPullRequestsWithRunner(runner, "acme", "repo", filters, "")
	if err != nil || len(page.PullRequests) != 0 || page.HasNextPage {
		t.Fatalf("empty page: %+v, %v", page, err)
	}
	if len(captured) != 1 {
		t.Fatalf("runner calls: %d", len(captured))
	}
	args := captured[0]
	joined := strings.Join(args, "\n")
	for _, want := range []string{
		"api\ngraphql\n--hostname\ngithub.com",
		"query=" + pullRequestGraphQLQuery,
		"search=repo:acme/repo is:pr is:open author:alice draft:false sort:created-desc",
		"first=50",
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing args fragment %q in %q", want, joined)
		}
	}
	if strings.Contains(joined, "after=") {
		t.Fatalf("empty cursor added after argument: %q", joined)
	}
	if _, err := listPullRequestsWithRunner(runner, "acme", "repo", filters, "cursor-2"); err != nil {
		t.Fatal(err)
	}
	if len(captured) != 2 || !strings.Contains(strings.Join(captured[1], "\n"), "after=cursor-2") {
		t.Fatalf("cursor argument missing: %v", captured)
	}
	badCursors := []string{strings.Repeat("x", 4097), "bad\ncursor", "bad\u0085cursor"}
	for _, cursor := range badCursors {
		if _, err := listPullRequestsWithRunner(runner, "acme", "repo", filters, cursor); err == nil ||
			err.Error() != "Invalid pull request page cursor." {
			t.Fatalf("cursor %q: %v", cursor, err)
		}
	}
	if len(captured) != 2 {
		t.Fatalf("invalid cursor still called runner: %d", len(captured))
	}
	runnerErr := errors.New("GitHub CLI request failed.")
	if _, err := listPullRequestsWithRunner(func([]string) ([]byte, error) { return nil, runnerErr }, "acme", "repo", filters, ""); err != runnerErr {
		t.Fatalf("runner error not propagated: %v", err)
	}
}

func pullRequestRequiredJSON(extra string) string {
	return `{"__typename":"PullRequest","number":3,"title":"Example","url":"https://github.com/acme/repo/pull/3",` +
		`"state":"OPEN","isDraft":false,"createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-02T00:00:00Z",` +
		`"baseRefName":"main","baseRefOid":"abc","headRefName":"branch","headRefOid":"def"` + extra + `}`
}

func pullRequestResponseJSON(issueCount, hasNext, endCursor, nodes string) string {
	cursor := "null"
	if endCursor != "" {
		cursor = fmt.Sprintf("%q", endCursor)
	}
	return fmt.Sprintf(`{"data":{"search":{"issueCount":%s,"pageInfo":{"hasNextPage":%s,"endCursor":%s},"nodes":[%s]}}}`,
		issueCount, hasNext, cursor, nodes)
}

func TestParsePullRequestSearchResponseValidShapes(t *testing.T) {
	node := pullRequestRequiredJSON(`,"author":{"login":"alice"},"baseRepository":{"nameWithOwner":"acme/repo"},"headRepository":null`)
	other := `{"__typename":"Issue","number":1,"title":"Issue"}`
	response := pullRequestResponseJSON("1001", "true", "next", `null,`+other+`,`+node)
	page, err := parsePullRequestSearchResponse([]byte(response))
	if err != nil {
		t.Fatal(err)
	}
	if page.TotalCount != 1001 || !page.HasNextPage || page.EndCursor != "next" || !page.SearchLimitReached {
		t.Fatalf("page metadata: %+v", page)
	}
	if len(page.PullRequests) != 1 {
		t.Fatalf("pull requests: %+v", page.PullRequests)
	}
	row := page.PullRequests[0]
	if row.Number != 3 || row.Title != "Example" || row.URL != "https://github.com/acme/repo/pull/3" || row.State != "OPEN" ||
		row.IsDraft || row.CreatedAt == "" || row.UpdatedAt == "" || row.Author == nil || row.Author.Login != "alice" ||
		row.BaseRefName != "main" || row.BaseRefOid != "abc" || row.baseRepositoryName() != "acme/repo" ||
		row.HeadRefName != "branch" || row.HeadRefOid != "def" || row.HeadRepository != nil {
		t.Fatalf("row: %+v", row)
	}
	if row.authorLogin() != "alice" {
		t.Fatalf("author login: %q", row.authorLogin())
	}
	// Optional author/repository objects may be omitted or null.
	minimal := pullRequestResponseJSON("2", "false", "", pullRequestRequiredJSON(`, "author":null,"baseRepository":null,"headRepository":null`))
	page, err = parsePullRequestSearchResponse([]byte(minimal))
	if err != nil || len(page.PullRequests) != 1 || page.SearchLimitReached || page.HasNextPage ||
		page.PullRequests[0].Author != nil || page.PullRequests[0].BaseRepository != nil || page.PullRequests[0].HeadRepository != nil {
		t.Fatalf("minimal response: %+v, %v", page, err)
	}
	omitted := pullRequestResponseJSON("0", "false", "", pullRequestRequiredJSON(""))
	if page, err := parsePullRequestSearchResponse([]byte(omitted)); err != nil || len(page.PullRequests) != 1 {
		t.Fatalf("omitted optional fields: %+v, %v", page, err)
	}
	withErrorsEmpty := `{"data":{"search":{"issueCount":0,"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[]}},"errors":[]}`
	if _, err := parsePullRequestSearchResponse([]byte(withErrorsEmpty)); err != nil {
		t.Fatalf("empty errors array: %v", err)
	}
}

func TestParsePullRequestSearchResponseRejectsMalformedShapes(t *testing.T) {
	validNode := pullRequestRequiredJSON("")
	validSearch := func(nodes string) string {
		return `{"data":{"search":{"issueCount":1,"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[` + nodes + `]}}}`
	}
	cases := map[string]string{
		"invalid json":            `not json`,
		"data missing":            `{}`,
		"data null":               `{"data":null}`,
		"errors null":             `{"data":{"search":{"issueCount":0,"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[]}},"errors":null}`,
		"errors nonempty":         `{"errors":[{"message":"boom"}],"data":{"search":{"issueCount":0,"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[]}}}`,
		"search missing":          `{"data":{}}`,
		"issueCount missing":      `{"data":{"search":{"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[]}}}`,
		"issueCount negative":     `{"data":{"search":{"issueCount":-1,"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":[]}}}`,
		"pageInfo missing":        `{"data":{"search":{"issueCount":0,"nodes":[]}}}`,
		"hasNextPage missing":     `{"data":{"search":{"issueCount":0,"pageInfo":{"endCursor":null},"nodes":[]}}}`,
		"nodes missing":           `{"data":{"search":{"issueCount":0,"pageInfo":{"hasNextPage":false,"endCursor":null}}}}`,
		"nodes null":              `{"data":{"search":{"issueCount":0,"pageInfo":{"hasNextPage":false,"endCursor":null},"nodes":null}}}`,
		"hasNextPage null cursor": `{"data":{"search":{"issueCount":0,"pageInfo":{"hasNextPage":true,"endCursor":null},"nodes":[]}}}`,
		"node missing typename":   validSearch(`{"number":1}`),
		"node null typename":      validSearch(`{"__typename":null}`),
		"pr missing title":        validSearch(strings.Replace(validNode, `,"title":"Example"`, ``, 1)),
		"pr missing isDraft":      validSearch(strings.Replace(validNode, `,"isDraft":false`, ``, 1)),
		"pr missing headRefOid":   validSearch(strings.Replace(validNode, `,"headRefOid":"def"`, ``, 1)),
		"pr null title":           validSearch(strings.Replace(validNode, `"title":"Example"`, `"title":null`, 1)),
		"pr wrong number type":    validSearch(strings.Replace(validNode, `"number":3`, `"number":"3"`, 1)),
		"pr author missing login": validSearch(pullRequestRequiredJSON(`,"author":{}`)),
		"pr author wrong type":    validSearch(pullRequestRequiredJSON(`,"author":"alice"`)),
		"pr repo missing name":    validSearch(pullRequestRequiredJSON(`,"baseRepository":{}`)),
	}
	for name, input := range cases {
		page, err := parsePullRequestSearchResponse([]byte(input))
		if err == nil {
			t.Fatalf("%s: expected error, got %+v", name, page)
		}
	}
	// The specific data/cursor/errors diagnostics remain distinct.
	if _, err := parsePullRequestSearchResponse([]byte(`{"data":null}`)); err == nil || err.Error() != "GitHub returned no pull request data." {
		t.Fatalf("no data error: %v", err)
	}
	if _, err := parsePullRequestSearchResponse([]byte(`{"errors":[{"message":"boom"}]}`)); err == nil || err.Error() != "GitHub could not complete the pull request search." {
		t.Fatalf("errors diagnostic: %v", err)
	}
	if _, err := parsePullRequestSearchResponse([]byte(`{"data":{"search":{"issueCount":0,"pageInfo":{"hasNextPage":true,"endCursor":null},"nodes":[]}}}`)); err == nil || err.Error() != "GitHub returned an invalid pull request page cursor." {
		t.Fatalf("cursor diagnostic: %v", err)
	}
}

func TestPullRequestFilterPersistence(t *testing.T) {
	dbPath := featureDB(t)
	got, err := loadPullRequestFilters(dbPath)
	if err != nil || got != defaultPullRequestFilters() {
		t.Fatalf("default filters: %+v, %v", got, err)
	}
	want := pullRequestFilters{State: "closed", Author: "alice", Draft: "draft", Sort: "newest"}
	if err := savePullRequestFilters(dbPath, want); err != nil {
		t.Fatal(err)
	}
	got, err = loadPullRequestFilters(dbPath)
	if err != nil || got != want {
		t.Fatalf("saved filters: %+v, %v", got, err)
	}
	if err := savePullRequestFilters(dbPath, pullRequestFilters{State: "bad", Draft: "ready", Sort: "newest"}); err == nil {
		t.Fatal("expected invalid filter save error")
	}
	if got, _ := loadPullRequestFilters(dbPath); got != want {
		t.Fatalf("invalid save replaced filters: %+v", got)
	}
	featureExec(t, dbPath, `UPDATE settings SET value = 'not json' WHERE key = 'presentation_preferences'`)
	if got, err := loadPullRequestFilters(dbPath); err != nil || got != defaultPullRequestFilters() {
		t.Fatalf("corrupt preferences fallback: %+v, %v", got, err)
	}
}

func TestPullRequestTicketRecencyRules(t *testing.T) {
	now := time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)
	recent := now.Add(-2 * time.Hour).Format(time.RFC3339)
	old := now.Add(-40 * 24 * time.Hour).Format(time.RFC3339)
	cases := []struct {
		name     string
		content  string
		modified time.Time
		archived bool
		want     bool
		wantErr  bool
	}{
		{"active draft", "---\ntitle: T\nstatus: draft\n---\n", time.Time{}, false, true, false},
		{"active in progress", "---\ntitle: T\nstatus: in_progress\n---\n", now.AddDate(-1, 0, 0), false, true, false},
		{"active blocked", "---\ntitle: T\nstatus: blocked\n---\n", time.Time{}, false, true, false},
		{"active unknown status", "---\ntitle: T\nstatus: unknown\n---\n", time.Time{}, false, false, false},
		{"done recent completion", "---\ntitle: T\nstatus: done\ncompleted_at: " + recent + "\n---\n", time.Time{}, false, true, false},
		{"done old completion", "---\ntitle: T\nstatus: done\ncompleted_at: " + old + "\n---\n", time.Time{}, false, false, false},
		{"done recent creation", "---\ntitle: T\nstatus: done\ncreated_at: " + recent + "\n---\n", time.Time{}, false, true, false},
		{"done old creation", "---\ntitle: T\nstatus: done\ncreated_at: " + old + "\n---\n", time.Time{}, false, false, false},
		{"archived recent timestamp", "---\ntitle: T\nstatus: cancelled\narchived_at: " + recent + "\n---\n", time.Time{}, true, true, false},
		{"archived old timestamp", "---\ntitle: T\nstatus: cancelled\narchived_at: " + old + "\n---\n", now.Add(-time.Hour), true, false, false},
		{"archived modified fallback recent", "---\ntitle: T\nstatus: cancelled\n---\n", now.Add(-time.Hour), true, true, false},
		{"archived modified fallback old", "---\ntitle: T\nstatus: cancelled\n---\n", now.Add(-40 * 24 * time.Hour), true, false, false},
		{"unclosed front matter", "---\ntitle: T\nstatus: done\n", time.Time{}, false, false, true},
		{"invalid quoted status", "---\ntitle: T\nstatus: \"unterminated\n---\n", time.Time{}, false, false, true},
	}
	for _, item := range cases {
		got, err := pullRequestTicketHasRecentActivity(item.content, item.modified, item.archived, now)
		if (err != nil) != item.wantErr || got != item.want {
			t.Fatalf("%s: got %v, %v want %v err=%v", item.name, got, err, item.want, item.wantErr)
		}
	}
}

func TestDiscoverPullRequestCandidatesFiltersVerifiedBindingsAndSorts(t *testing.T) {
	root := t.TempDir()
	dbPath := featureDB(t)
	ticketRoot := filepath.Join(root, "workspace-tickets")
	workspaces := []struct{ id, name, slug string }{
		{"ws-empty", "Empty", "empty"},
		{"ws-alpha", "Alpha", "alpha"},
		{"ws-pending", "Pending", "pending"},
		{"ws-gitlab", "GitLab", "gitlab"},
	}
	for _, w := range workspaces {
		featureExec(t, dbPath, `INSERT INTO workspaces(id, name, slug, home_path, kind, status, created_at)
			VALUES (?, ?, ?, ?, 'regular', 'active', 1)`, w.id, w.name, w.slug, root)
	}
	now := time.Now()
	recent := now.Add(-time.Hour).UTC().Format(time.RFC3339)
	old := now.Add(-40 * 24 * time.Hour).UTC().Format(time.RFC3339)
	featureWriteFile(t, filepath.Join(ticketRoot, "alpha", "active.md"),
		"---\ntitle: Active\nstatus: in_progress\ncreated_at: "+recent+"\n---\n")
	featureWriteFile(t, filepath.Join(ticketRoot, "empty", "old.md"),
		"---\ntitle: Old\nstatus: done\ncompleted_at: "+old+"\n---\n")
	// Pending binding must skip ticket reads; a file where the ticket directory
	// would be would otherwise error.
	featureWriteFile(t, filepath.Join(ticketRoot, "pending"), "not a directory")

	makeRepo := func(name, origin string) string {
		repo := filepath.Join(root, name)
		initFeatureGitRepo(t, repo)
		featureWriteFile(t, filepath.Join(repo, "README.md"), "base\n")
		reviewTestGit(t, repo, "add", "-A")
		reviewTestGit(t, repo, "commit", "-m", "base")
		if origin != "" {
			reviewTestGit(t, repo, "remote", "add", "origin", origin)
		}
		return repo
	}
	alphaRepo := makeRepo("alpha-repo", "https://github.com/acme/alpha.git")
	emptyRepo := makeRepo("empty-repo", "https://github.com/acme/empty")
	gitlabRepo := makeRepo("gitlab-repo", "https://gitlab.com/acme/other.git")

	insertBinding := func(workspaceID, repoID, name, path, status string) {
		featureExec(t, dbPath, `INSERT INTO repository_catalog(id, name, repository_path, repository_identity, created_at, updated_at)
			VALUES (?, ?, ?, ?, 1, 1)`, repoID, name, path, "identity-"+repoID)
		featureExec(t, dbPath, `INSERT INTO workspace_repositories(workspace_id, repository_id, checkout_path, checkout_mode, branch, verification_status, source_identity, checkout_identity, default_branch, created_at)
			VALUES (?, ?, ?, 'existing', 'main', ?, 'id', 'id', 'main', 1)`,
			workspaceID, repoID, path, status)
	}
	insertBinding("ws-alpha", "r-alpha", "Alpha Repo", alphaRepo, "verified")
	insertBinding("ws-empty", "r-empty", "Empty Repo", emptyRepo, "verified")
	insertBinding("ws-gitlab", "r-gitlab", "GitLab Repo", gitlabRepo, "verified")
	featureExec(t, dbPath, `INSERT INTO workspace_repositories(workspace_id, repository_id, checkout_path, checkout_mode, branch, verification_status, source_identity, checkout_identity, default_branch, created_at)
		VALUES ('ws-pending', 'r-missing', ?, 'existing', 'main', 'pending', 'id', 'id', 'main', 1)`, root)

	candidates, err := discoverPullRequestCandidates(dbPath, ticketRoot, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(candidates) != 2 {
		t.Fatalf("candidates: %+v", candidates)
	}
	if candidates[0].WorkspaceID != "ws-alpha" || candidates[0].RepositoryNameWithOwner != "acme/alpha" || !candidates[0].HasEligibleTickets {
		t.Fatalf("alpha candidate: %+v", candidates[0])
	}
	if candidates[1].WorkspaceID != "ws-empty" || candidates[1].RepositoryNameWithOwner != "acme/empty" || candidates[1].HasEligibleTickets {
		t.Fatalf("empty candidate: %+v", candidates[1])
	}
	if pullRequestCandidateKey(candidates[0]) == pullRequestCandidateKey(candidates[1]) {
		t.Fatal("candidate keys collided")
	}
	if !pullRequestCandidateVisible(candidates[0], "tickets") || pullRequestCandidateVisible(candidates[1], "tickets") ||
		!pullRequestCandidateVisible(candidates[1], "all") {
		t.Fatal("candidate visibility rules failed")
	}
	if eligible, err := workspaceHasEligiblePullRequestTickets(ticketRoot, workspace{ID: "x", Name: "X", Slug: "../bad"}, now); err == nil || eligible {
		t.Fatalf("invalid slug error: %v, %v", eligible, err)
	}
	if eligible, err := workspaceHasEligiblePullRequestTickets(ticketRoot, workspace{ID: "x", Name: "X", Slug: "missing"}, now); err != nil || eligible {
		t.Fatalf("missing ticket directory: %v, %v", eligible, err)
	}

	repoRoot, name, err := pullRequestBinding(dbPath, "ws-alpha", "r-alpha")
	if err != nil || repoRoot != mustEval(t, alphaRepo) || name != "acme/alpha" {
		t.Fatalf("pullRequestBinding: %q, %q, %v", repoRoot, name, err)
	}
	if _, _, err := pullRequestBinding(dbPath, "ws-alpha", "r-missing"); err == nil ||
		err.Error() != "Workspace repository is unavailable." {
		t.Fatalf("pending binding error: %v", err)
	}
	featureExec(t, dbPath, `UPDATE repository_catalog SET repository_path = ? WHERE id = 'r-gitlab'`, gitlabRepo)
	if _, _, err := pullRequestBinding(dbPath, "ws-gitlab", "r-gitlab"); err == nil ||
		err.Error() != "Workspace repository must have a public GitHub origin." {
		t.Fatalf("non-GitHub origin error: %v", err)
	}
}

func mustEval(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatal(err)
	}
	return resolved
}

func TestVerifyPullRequestCommitsRejectsMismatchAndInvalidResponses(t *testing.T) {
	base := strings.Repeat("a", 40)
	head := strings.Repeat("b", 40)
	var gotArgs []string
	runner := func(args []string) ([]byte, error) {
		gotArgs = append([]string(nil), args...)
		return []byte(`{"base":{"sha":"` + strings.ToUpper(base) + `"},"head":{"sha":"` + head + `"}}`), nil
	}
	gotBase, gotHead, err := verifyPullRequestCommits(runner, "acme/repo", 7, base, head)
	if err != nil || gotBase != base || gotHead != head {
		t.Fatalf("verify commits: %q, %q, %v", gotBase, gotHead, err)
	}
	if len(gotArgs) != 4 || gotArgs[0] != "api" || gotArgs[1] != "--hostname" ||
		gotArgs[2] != "github.com" || gotArgs[3] != "repos/acme/repo/pulls/7" {
		t.Fatalf("verify args: %v", gotArgs)
	}
	for name, response := range map[string]string{
		"invalid json":      `not json`,
		"invalid base shas": `{"base":{"sha":"abc"},"head":{"sha":"` + head + `"}}`,
		"invalid head shas": `{"base":{"sha":"` + base + `"},"head":{"sha":"xyz"}}`,
		"missing fields":    `{}`,
	} {
		if _, _, err := verifyPullRequestCommits(func([]string) ([]byte, error) {
			return []byte(response), nil
		}, "acme/repo", 7, base, head); err == nil ||
			err.Error() != "GitHub returned an invalid pull request response." {
			t.Fatalf("%s: %v", name, err)
		}
	}
	changed := `{"base":{"sha":"` + strings.Repeat("c", 40) + `"},"head":{"sha":"` + head + `"}}`
	if _, _, err := verifyPullRequestCommits(func([]string) ([]byte, error) {
		return []byte(changed), nil
	}, "acme/repo", 7, base, head); err == nil ||
		err.Error() != "The pull request changed. Refresh the list and try again." {
		t.Fatalf("mismatch: %v", err)
	}
	for _, args := range [][3]any{{0, base, head}, {7, "short", head}, {7, base, "short"}} {
		runner := func([]string) ([]byte, error) {
			t.Fatal("runner must not be called for invalid identities")
			return nil, nil
		}
		if _, _, err := verifyPullRequestCommits(runner, "acme/repo", uint64(args[0].(int)), args[1].(string), args[2].(string)); err == nil {
			t.Fatalf("expected invalid identity error for %v", args)
		}
	}
	runnerErr := errors.New("GitHub CLI request failed.")
	if _, _, err := verifyPullRequestCommits(func([]string) ([]byte, error) { return nil, runnerErr }, "acme/repo", 7, base, head); err != runnerErr {
		t.Fatalf("runner error not propagated: %v", err)
	}
}

func TestGeneratedAttributePathsAtReadsRequestedRef(t *testing.T) {
	root := t.TempDir()
	initFeatureGitRepo(t, root)
	featureWriteFile(t, filepath.Join(root, ".gitattributes"), "*.gen linguist-generated\n")
	featureWriteFile(t, filepath.Join(root, "artifact.gen"), "generated\n")
	featureWriteFile(t, filepath.Join(root, "main.go"), "package main\n")
	reviewTestGit(t, root, "add", "-A")
	reviewTestGit(t, root, "commit", "-m", "base")
	head := strings.TrimSpace(featureGitOutput(t, root, "rev-parse", "HEAD"))
	paths, err := changereview.GeneratedAttributePathsAt(root, head, []string{"artifact.gen", "main.go"})
	if err != nil {
		t.Fatal(err)
	}
	if !paths["artifact.gen"] || paths["main.go"] {
		t.Fatalf("generated attribute paths: %v", paths)
	}
	empty, err := changereview.GeneratedAttributePathsAt(root, head, nil)
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty path list: %v, %v", empty, err)
	}
}

func TestComputePullRequestReviewIsReadOnlyAndClassifiesGeneratedFiles(t *testing.T) {
	root := t.TempDir()
	initFeatureGitRepo(t, root)
	featureWriteFile(t, filepath.Join(root, ".gitattributes"), "*.gen linguist-generated\n")
	featureWriteFile(t, filepath.Join(root, "main.go"), "package main\n")
	featureWriteFile(t, filepath.Join(root, "old.txt"), "old\n")
	reviewTestGit(t, root, "add", "-A")
	reviewTestGit(t, root, "commit", "-m", "base")
	baseSHA := strings.TrimSpace(featureGitOutput(t, root, "rev-parse", "HEAD"))
	reviewTestGit(t, root, "checkout", "-b", "feature")
	featureWriteFile(t, filepath.Join(root, "main.go"), "package main\n// branch change\n")
	if err := os.Remove(filepath.Join(root, "old.txt")); err != nil {
		t.Fatal(err)
	}
	featureWriteFile(t, filepath.Join(root, "artifact.gen"), "generated\n")
	featureWriteFile(t, filepath.Join(root, "docs", "note.md"), "docs\n")
	reviewTestGit(t, root, "add", "-A")
	reviewTestGit(t, root, "commit", "-m", "branch")
	headSHA := strings.TrimSpace(featureGitOutput(t, root, "rev-parse", "HEAD"))
	refsBefore := featureGitOutput(t, root, "show-ref")
	statusBefore := featureGitOutput(t, root, "status", "--porcelain")
	headBefore := featureGitOutput(t, root, "rev-parse", "HEAD")

	repo, err := computePullRequestReview(root, "r1", "acme/repo", 7, baseSHA, headSHA, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if repo.RepositoryID != "r1" || repo.Name != "acme/repo" || repo.Path != mustEval(t, root) ||
		repo.ComparisonTarget == nil || *repo.ComparisonTarget != baseSHA ||
		repo.MergeBase == nil || *repo.MergeBase != baseSHA || repo.ComparisonError != nil {
		t.Fatalf("review repository: %+v", repo)
	}
	if len(repo.Files) != 4 {
		t.Fatalf("files: %+v", repo.Files)
	}
	wantPaths := []string{"artifact.gen", "docs/note.md", "main.go", "old.txt"}
	for i, file := range repo.Files {
		if file.Path != wantPaths[i] || file.Status != "changed" || file.ChangeSource != "branch" {
			t.Fatalf("file %d: %+v", i, file)
		}
		if file.Diff == nil || *file.Diff == "" || file.DiffError != nil {
			t.Fatalf("file %s diff: %v err=%v", file.Path, file.Diff, file.DiffError)
		}
	}
	if layers := repo.Files[0].Layers; len(layers) != 1 || layers[0] != changereview.LayerGenerated {
		t.Fatalf("generated file layers: %v", layers)
	}
	if diff := *repo.Files[2].Diff; !strings.Contains(diff, "branch change") {
		t.Fatalf("main.go diff missing change: %q", diff)
	}
	if refsAfter := featureGitOutput(t, root, "show-ref"); refsAfter != refsBefore {
		t.Fatalf("review changed refs:\nbefore %q\nafter %q", refsBefore, refsAfter)
	}
	if got := featureGitOutput(t, root, "status", "--porcelain"); got != statusBefore {
		t.Fatalf("review changed worktree status: %q", got)
	}
	if got := featureGitOutput(t, root, "rev-parse", "HEAD"); got != headBefore {
		t.Fatalf("review changed HEAD: %q", got)
	}
	if branch := strings.TrimSpace(featureGitOutput(t, root, "branch", "--show-current")); branch != "feature" {
		t.Fatalf("review changed branch: %q", branch)
	}
	for _, invalid := range []struct {
		number     uint64
		base, head string
	}{
		{0, baseSHA, headSHA}, {7, "abc", headSHA}, {7, baseSHA, "xyz"},
	} {
		if _, err := computePullRequestReview(root, "r1", "acme/repo", invalid.number, invalid.base, invalid.head, nil, nil, nil); err == nil ||
			err.Error() != "Invalid pull request number or commit ID." {
			t.Fatalf("invalid identity %+v: %v", invalid, err)
		}
	}
}

func TestComputePullRequestReviewFetchesExactHeadWithoutUpdatingRefsOrFETCHHead(t *testing.T) {
	root := t.TempDir()
	work := filepath.Join(root, "work")
	initFeatureGitRepo(t, work)
	featureWriteFile(t, filepath.Join(work, "README.md"), "base\n")
	reviewTestGit(t, work, "add", "-A")
	reviewTestGit(t, work, "commit", "-m", "base")
	baseSHA := strings.TrimSpace(featureGitOutput(t, work, "rev-parse", "HEAD"))
	origin := filepath.Join(root, "origin.git")
	reviewTestGit(t, root, "clone", "--bare", work, origin)

	reviewTestGit(t, work, "checkout", "-b", "feature")
	featureWriteFile(t, filepath.Join(work, "README.md"), "base\nfeature\n")
	reviewTestGit(t, work, "add", "-A")
	reviewTestGit(t, work, "commit", "-m", "feature")
	headSHA := strings.TrimSpace(featureGitOutput(t, work, "rev-parse", "HEAD"))
	reviewTestGit(t, work, "push", origin, "feature:refs/pull/7/head")

	local := filepath.Join(root, "local")
	// Avoid local-clone object hardlinking, which would copy the pushed pull
	// request commit into the clone before the fetch under test.
	reviewTestGit(t, root, "clone", "--no-local", origin, local)
	catFile := exec.Command("git", "-C", local, "cat-file", "-e", headSHA+"^{commit}")
	if err := catFile.Run(); err == nil {
		t.Fatal("head commit unexpectedly present before fetch")
	}
	refsBefore := featureGitOutput(t, local, "show-ref")
	if err := ensurePullRequestCommit(local, 7, headSHA, "refs/pull/7/head"); err != nil {
		t.Fatal(err)
	}
	if catFile := exec.Command("git", "-C", local, "cat-file", "-e", headSHA+"^{commit}"); catFile.Run() != nil {
		t.Fatal("head commit not fetched")
	}
	if refsAfter := featureGitOutput(t, local, "show-ref"); refsAfter != refsBefore {
		t.Fatalf("fetch updated refs:\nbefore %q\nafter %q", refsBefore, refsAfter)
	}
	if _, err := os.Stat(filepath.Join(local, ".git", "FETCH_HEAD")); !os.IsNotExist(err) {
		t.Fatalf("FETCH_HEAD was written: %v", err)
	}
	repo, err := computePullRequestReview(local, "r1", "acme/repo", 7, baseSHA, headSHA, nil, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(repo.Files) != 1 || repo.Files[0].Path != "README.md" ||
		repo.Files[0].Diff == nil || !strings.Contains(*repo.Files[0].Diff, "feature") {
		t.Fatalf("fetched review: %+v", repo.Files)
	}

	shallow := filepath.Join(root, "shallow")
	reviewTestGit(t, root, "clone", "--depth", "1", "file://"+origin, shallow)
	if _, err := computePullRequestReview(shallow, "r1", "acme/repo", 7, baseSHA, headSHA, nil, nil, nil); err == nil ||
		err.Error() != "Pull request review is unavailable in a shallow repository; complete its history first." {
		t.Fatalf("shallow error: %v", err)
	}
}

func TestGeneratedAttributeInspectionSanitizesInheritedGitEnvironment(t *testing.T) {
	bin := t.TempDir()
	envOut := filepath.Join(t.TempDir(), "env.txt")
	argsOut := filepath.Join(t.TempDir(), "args.txt")
	response := filepath.Join(t.TempDir(), "response.bin")
	featureWriteFile(t, response, "artifact.gen\x00linguist-generated\x00set\x00")
	script := filepath.Join(bin, "git")
	featureWriteFile(t, script, "#!/bin/sh\n/usr/bin/env > \"$PM_ENV_OUT\"\nprintf '%s\\n' \"$@\" > \"$PM_ARGS_OUT\"\n/bin/cat \"$PM_RESPONSE_FILE\"\n")
	if err := os.Chmod(script, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
	t.Setenv("PM_ENV_OUT", envOut)
	t.Setenv("PM_ARGS_OUT", argsOut)
	t.Setenv("PM_RESPONSE_FILE", response)
	t.Setenv("GIT_NO_REPLACE_OBJECTS", "0")
	t.Setenv("GIT_TERMINAL_PROMPT", "1")
	t.Setenv("GIT_OPTIONAL_LOCKS", "1")
	t.Setenv("GIT_NO_LAZY_FETCH", "0")

	paths, err := changereview.GeneratedAttributePathsAtWithOptions("/repo", "HEAD", []string{"artifact.gen"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if !paths["artifact.gen"] {
		t.Fatalf("generated paths: %v", paths)
	}
	args := featureReadFile(t, argsOut)
	if !strings.Contains(args, "--no-lazy-fetch\n") || !strings.Contains(args, "check-attr\n") {
		t.Fatalf("inspection args: %q", args)
	}
	gotEnv := featureReadFile(t, envOut)
	for _, want := range []string{
		"GIT_NO_REPLACE_OBJECTS=1\n",
		"GIT_TERMINAL_PROMPT=0\n",
		"GIT_OPTIONAL_LOCKS=0\n",
		"GIT_NO_LAZY_FETCH=1\n",
	} {
		if strings.Count(gotEnv, want) != 1 {
			t.Fatalf("environment missing or duplicated %q:\n%s", want, gotEnv)
		}
	}
	for _, unwanted := range []string{
		"GIT_NO_REPLACE_OBJECTS=0\n",
		"GIT_TERMINAL_PROMPT=1\n",
		"GIT_OPTIONAL_LOCKS=1\n",
		"GIT_NO_LAZY_FETCH=0\n",
	} {
		if strings.Contains(gotEnv, unwanted) {
			t.Fatalf("environment retained inherited %q:\n%s", unwanted, gotEnv)
		}
	}

	// Regular Change Review honors replace refs instead of forcing
	// GIT_NO_REPLACE_OBJECTS=1 like pull request inspection does.
	regularResponse := filepath.Join(t.TempDir(), "regular.bin")
	featureWriteFile(t, regularResponse, "artifact.gen\x00linguist-generated\x00set\x00")
	t.Setenv("PM_RESPONSE_FILE", regularResponse)
	if _, err := changereview.GeneratedAttributePathsAtWithOptions("/repo", "HEAD", []string{"artifact.gen"}, false); err != nil {
		t.Fatal(err)
	}
	regularEnv := featureReadFile(t, envOut)
	if !strings.Contains(regularEnv, "GIT_NO_REPLACE_OBJECTS=0\n") ||
		strings.Contains(regularEnv, "GIT_NO_REPLACE_OBJECTS=1\n") {
		t.Fatalf("regular inspection forced replacement setting:\n%s", regularEnv)
	}

	// A failing check-attr uses the PR inspection contract when replacement
	// objects are disabled and the regular message otherwise.
	featureWriteFile(t, script, "#!/bin/sh\nexit 1\n")
	if _, err := changereview.GeneratedAttributePathsAtWithOptions("/repo", "HEAD", []string{"artifact.gen"}, true); err == nil || err.Error() != changereview.PrInspectionError {
		t.Fatalf("PR inspection error: %v", err)
	}
	if _, err := changereview.GeneratedAttributePathsAtWithOptions("/repo", "HEAD", []string{"artifact.gen"}, false); err == nil || err.Error() != "Could not inspect generated attributes at the analyzed ref." {
		t.Fatalf("regular inspection error: %v", err)
	}
}

func TestPullRequestReviewRestoresBrowserScrollOffsets(t *testing.T) {
	dbPath := featureDB(t)
	var candidates []pullRequestCandidate
	for index := 0; index < 24; index++ {
		candidates = append(candidates, pullRequestCandidate{
			WorkspaceID: fmt.Sprintf("ws-%02d", index), WorkspaceName: fmt.Sprintf("Workspace %02d", index),
			RepositoryID:            fmt.Sprintf("repo-%02d", index),
			RepositoryNameWithOwner: fmt.Sprintf("acme/repo-%02d", index), HasEligibleTickets: true,
		})
	}
	selected := candidates[0]
	var rows []pullRequestRow
	for index := 0; index < 40; index++ {
		rows = append(rows, pullRequestRow{
			Number: uint64(index + 1), Title: fmt.Sprintf("Pull request %02d", index+1),
			State: "OPEN", BaseRefOid: "base", HeadRefOid: "head",
		})
	}
	state := &appState{
		dataPath: dbPath, showWorkspaces: true, showPullRequests: true,
		quickRequests: quickRequestState{loaded: true},
	}
	state.pullRequests = pullRequestsState{
		scope: "recent", filters: defaultPullRequestFilters(), authors: map[string]bool{},
		candidates: candidates, selectedKey: pullRequestCandidateKey(selected), rows: rows,
	}
	w := gui.NewTestWindow(t, gui.WindowCfg{
		State: state, Width: 1100, Height: 600,
		OnInit: func(w *gui.Window) {
			w.SetView(ticketView)
		},
	})
	w.TestRender(nil)
	resolveOne := func(leaf string) string {
		ids := w.ResolveID(leaf)
		if len(ids) == 0 {
			t.Fatalf("could not resolve %q", leaf)
		}
		return ids[0]
	}
	workspaceListID := resolveOne("pr-workspace-list")
	listID := resolveOne("pr-list")
	if err := w.TestScroll(workspaceListID, 0, -40); err != nil {
		t.Fatal(err)
	}
	if err := w.TestScroll(listID, 0, -40); err != nil {
		t.Fatal(err)
	}
	_, workspaceBefore, err := w.TestScrollOffset(workspaceListID)
	if err != nil {
		t.Fatal(err)
	}
	_, listBefore, err := w.TestScrollOffset(listID)
	if err != nil {
		t.Fatal(err)
	}
	if workspaceBefore == 0 || listBefore == 0 {
		t.Fatalf("lists did not scroll: workspace=%v list=%v", workspaceBefore, listBefore)
	}

	state.openPullRequestReview(w, rows[0])
	if !state.pullRequests.review.open {
		t.Fatal("review did not open")
	}
	if state.pullRequests.reviewScroll["pr-workspace-list"] != workspaceBefore ||
		state.pullRequests.reviewScroll["pr-list"] != listBefore {
		t.Fatalf("captured offsets: %+v want workspace=%v list=%v", state.pullRequests.reviewScroll, workspaceBefore, listBefore)
	}
	w.TestRender(nil)
	backID := w.ResolveID("pr-review-back")
	if len(backID) == 0 {
		t.Fatal("review back button missing")
	}
	if err := w.TestClick(backID[0]); err != nil {
		t.Fatal(err)
	}
	if state.pullRequests.review.open {
		t.Fatal("review did not close")
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		w.TestRender(nil)
		workspaceListID = resolveOne("pr-workspace-list")
		listID = resolveOne("pr-list")
		_, workspaceAfter, workspaceErr := w.TestScrollOffset(workspaceListID)
		_, listAfter, listErr := w.TestScrollOffset(listID)
		if workspaceErr == nil && listErr == nil && workspaceAfter == workspaceBefore && listAfter == listBefore &&
			len(state.pullRequests.pendingReviewScroll) == 0 {
			return
		}
		time.Sleep(2 * time.Millisecond)
	}
	workspaceListID = resolveOne("pr-workspace-list")
	listID = resolveOne("pr-list")
	_, workspaceAfter, _ := w.TestScrollOffset(workspaceListID)
	_, listAfter, _ := w.TestScrollOffset(listID)
	t.Fatalf("scroll offsets not restored: workspace=%v want %v list=%v want %v pending=%+v",
		workspaceAfter, workspaceBefore, listAfter, listBefore, state.pullRequests.pendingReviewScroll)
}
