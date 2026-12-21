package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-gui-org/go-gui/gui"
)

const pullRequestPageSize = 50
const ghResponseLimit int64 = 8 * 1024 * 1024
const pullRequestPatchLimit = 1024 * 1024
const pullRequestTotalPatchLimit = 8 * 1024 * 1024
const pullRequestPatchCountLimit = 1000

type pullRequestCandidate struct {
	WorkspaceID             string
	WorkspaceName           string
	RepositoryID            string
	RepositoryNameWithOwner string
	HasEligibleTickets      bool
}

func pullRequestCandidateKey(candidate pullRequestCandidate) string {
	return candidate.WorkspaceID + "\x00" + candidate.RepositoryID
}

type pullRequestFilters struct {
	State  string
	Author string
	Draft  string
	Sort   string
}

func defaultPullRequestFilters() pullRequestFilters {
	return pullRequestFilters{State: "open", Author: "", Draft: "ready", Sort: "recentlyUpdated"}
}

type pullRequestRow struct {
	Number    uint64 `json:"number"`
	Title     string `json:"title"`
	URL       string `json:"url"`
	State     string `json:"state"`
	IsDraft   bool   `json:"isDraft"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	Author    *struct {
		Login string `json:"login"`
	} `json:"author"`
	BaseRefName    string `json:"baseRefName"`
	BaseRefOid     string `json:"baseRefOid"`
	BaseRepository *struct {
		NameWithOwner string `json:"nameWithOwner"`
	} `json:"baseRepository"`
	HeadRefName    string `json:"headRefName"`
	HeadRefOid     string `json:"headRefOid"`
	HeadRepository *struct {
		NameWithOwner string `json:"nameWithOwner"`
	} `json:"headRepository"`
}

func (r pullRequestRow) authorLogin() string {
	if r.Author == nil {
		return ""
	}
	return r.Author.Login
}

func (r pullRequestRow) baseRepositoryName() string {
	if r.BaseRepository == nil {
		return ""
	}
	return r.BaseRepository.NameWithOwner
}

type pullRequestPage struct {
	PullRequests       []pullRequestRow `json:"pullRequests"`
	TotalCount         uint64           `json:"totalCount"`
	HasNextPage        bool             `json:"hasNextPage"`
	EndCursor          string           `json:"endCursor"`
	SearchLimitReached bool             `json:"searchLimitReached"`
}

type pullRequestReviewState struct {
	open         bool
	pr           pullRequestRow
	workspaceID  string
	repositoryID string
	loading      bool
	refreshing   bool
	err          error
	repo         *reviewRepository
	selectedFile string
	generation   uint64
}

type pullRequestsState struct {
	candidates          []pullRequestCandidate
	scope               string
	selectedKey         string
	workspaceSearch     string
	filters             pullRequestFilters
	authors             map[string]bool
	rows                []pullRequestRow
	cursor              string
	hasMore             bool
	totalCount          uint64
	searchLimitReached  bool
	loading             bool
	stale               bool
	err                 error
	candidatesLoading   bool
	initialized         bool
	generation          uint64
	review              pullRequestReviewState
	reviewScroll        map[string]float32
	pendingReviewScroll map[string]float32
}

func validPullRequestToken(value string, max int, dots bool) bool {
	if value == "" || len(value) > max || value == "." || value == ".." {
		return false
	}
	for index := 0; index < len(value); index++ {
		b := value[index]
		if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || b == '-' || b == '_' || dots && b == '.' {
			continue
		}
		return false
	}
	return true
}

func normalizePullRequestFilters(filters pullRequestFilters) (pullRequestFilters, error) {
	switch filters.State {
	case "open", "closed", "merged", "all":
	default:
		return pullRequestFilters{}, errors.New("Invalid pull request state filter.")
	}
	switch filters.Draft {
	case "all", "draft", "ready":
	default:
		return pullRequestFilters{}, errors.New("Invalid pull request draft filter.")
	}
	switch filters.Sort {
	case "recentlyUpdated", "leastRecentlyUpdated", "newest", "oldest":
	default:
		return pullRequestFilters{}, errors.New("Invalid pull request sort filter.")
	}
	if filters.Author != "" {
		name := filters.Author
		if strings.HasSuffix(name, "[bot]") {
			name = strings.TrimSuffix(name, "[bot]")
			if strings.HasSuffix(name, "[bot]") {
				return pullRequestFilters{}, errors.New("Invalid GitHub author.")
			}
		}
		if !validPullRequestToken(name, 100, false) {
			return pullRequestFilters{}, errors.New("Invalid GitHub author.")
		}
	}
	return filters, nil
}

func pullRequestSearchQuery(owner, repo string, filters pullRequestFilters) (string, error) {
	if !validPullRequestToken(owner, 100, false) || !validPullRequestToken(repo, 100, true) {
		return "", errors.New("Invalid GitHub repository owner or name.")
	}
	normalized, err := normalizePullRequestFilters(filters)
	if err != nil {
		return "", err
	}
	query := "repo:" + owner + "/" + repo + " is:pr"
	switch normalized.State {
	case "open":
		query += " is:open"
	case "closed":
		query += " is:closed is:unmerged"
	case "merged":
		query += " is:merged"
	}
	if normalized.Author != "" {
		name := normalized.Author
		if strings.HasSuffix(name, "[bot]") {
			name = strings.TrimSuffix(name, "[bot]")
			query += " author:app/" + name
		} else {
			query += " author:" + name
		}
	}
	switch normalized.Draft {
	case "draft":
		query += " draft:true"
	case "ready":
		query += " draft:false"
	}
	switch normalized.Sort {
	case "recentlyUpdated":
		query += " sort:updated-desc"
	case "leastRecentlyUpdated":
		query += " sort:updated-asc"
	case "newest":
		query += " sort:created-desc"
	case "oldest":
		query += " sort:created-asc"
	}
	return query, nil
}

const pullRequestGraphQLQuery = `query($search: String!, $first: Int!, $after: String) {
  search(query: $search, type: ISSUE, first: $first, after: $after) {
    issueCount
    pageInfo { hasNextPage endCursor }
    nodes { __typename ... on PullRequest {
      number title url state isDraft createdAt updatedAt
      author { login }
      baseRefName baseRefOid baseRepository { nameWithOwner }
      headRefName headRefOid headRepository { nameWithOwner }
    } }
  }
}`

func decodePullRequestJSONObject(raw json.RawMessage) (map[string]json.RawMessage, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return nil, false
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &object); err != nil || object == nil {
		return nil, false
	}
	return object, true
}

func jsonFieldPresent(object map[string]json.RawMessage, key string) bool {
	raw, ok := object[key]
	if !ok {
		return false
	}
	return string(bytes.TrimSpace(raw)) != "null"
}

func jsonObjectHasRequiredFields(raw json.RawMessage, required []string, optionalObjects map[string][]string) bool {
	object, ok := decodePullRequestJSONObject(raw)
	if !ok {
		return false
	}
	for _, field := range required {
		if !jsonFieldPresent(object, field) {
			return false
		}
	}
	for field, nested := range optionalObjects {
		value, present := object[field]
		if !present || string(bytes.TrimSpace(value)) == "null" {
			continue
		}
		if !jsonObjectHasRequiredFields(value, nested, nil) {
			return false
		}
	}
	return true
}

func parsePullRequestSearchResponse(data []byte) (pullRequestPage, error) {
	invalid := errors.New("GitHub returned an invalid pull request response.")
	root, ok := decodePullRequestJSONObject(data)
	if !ok {
		return pullRequestPage{}, invalid
	}
	if errorsRaw, present := root["errors"]; present {
		trimmed := bytes.TrimSpace(errorsRaw)
		if len(trimmed) == 0 || trimmed[0] != '[' {
			return pullRequestPage{}, invalid
		}
		var responseErrors []json.RawMessage
		if err := json.Unmarshal(errorsRaw, &responseErrors); err != nil {
			return pullRequestPage{}, invalid
		}
		if len(responseErrors) > 0 {
			return pullRequestPage{}, errors.New("GitHub could not complete the pull request search.")
		}
	}
	dataRaw, present := root["data"]
	if !present || string(bytes.TrimSpace(dataRaw)) == "null" {
		return pullRequestPage{}, errors.New("GitHub returned no pull request data.")
	}
	dataObject, ok := decodePullRequestJSONObject(dataRaw)
	if !ok || !jsonFieldPresent(dataObject, "search") {
		return pullRequestPage{}, invalid
	}
	searchObject, ok := decodePullRequestJSONObject(dataObject["search"])
	if !ok {
		return pullRequestPage{}, invalid
	}
	for _, field := range []string{"issueCount", "pageInfo", "nodes"} {
		if !jsonFieldPresent(searchObject, field) {
			return pullRequestPage{}, invalid
		}
	}
	var issueCount uint64
	if err := json.Unmarshal(searchObject["issueCount"], &issueCount); err != nil {
		return pullRequestPage{}, invalid
	}
	pageInfo, ok := decodePullRequestJSONObject(searchObject["pageInfo"])
	if !ok || !jsonFieldPresent(pageInfo, "hasNextPage") {
		return pullRequestPage{}, invalid
	}
	var hasNextPage bool
	if err := json.Unmarshal(pageInfo["hasNextPage"], &hasNextPage); err != nil {
		return pullRequestPage{}, invalid
	}
	endCursor := ""
	if raw, present := pageInfo["endCursor"]; present && string(bytes.TrimSpace(raw)) != "null" {
		if err := json.Unmarshal(raw, &endCursor); err != nil {
			return pullRequestPage{}, invalid
		}
	}
	if hasNextPage && endCursor == "" {
		return pullRequestPage{}, errors.New("GitHub returned an invalid pull request page cursor.")
	}
	nodesRaw := bytes.TrimSpace(searchObject["nodes"])
	if len(nodesRaw) == 0 || nodesRaw[0] != '[' {
		return pullRequestPage{}, invalid
	}
	var nodes []json.RawMessage
	if err := json.Unmarshal(nodesRaw, &nodes); err != nil {
		return pullRequestPage{}, invalid
	}
	result := pullRequestPage{
		PullRequests: []pullRequestRow{}, TotalCount: issueCount,
		HasNextPage: hasNextPage, EndCursor: endCursor,
		SearchLimitReached: issueCount > 1000,
	}
	required := []string{
		"__typename", "number", "title", "url", "state", "isDraft", "createdAt", "updatedAt",
		"baseRefName", "baseRefOid", "headRefName", "headRefOid",
	}
	optionalObjects := map[string][]string{
		"author":         {"login"},
		"baseRepository": {"nameWithOwner"},
		"headRepository": {"nameWithOwner"},
	}
	for _, raw := range nodes {
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) == 0 || string(trimmed) == "null" {
			continue
		}
		object, ok := decodePullRequestJSONObject(raw)
		if !ok || !jsonFieldPresent(object, "__typename") {
			return pullRequestPage{}, invalid
		}
		var typeName string
		if err := json.Unmarshal(object["__typename"], &typeName); err != nil {
			return pullRequestPage{}, invalid
		}
		if typeName != "PullRequest" {
			continue
		}
		if !jsonObjectHasRequiredFields(raw, required, optionalObjects) {
			return pullRequestPage{}, invalid
		}
		var row pullRequestRow
		if err := json.Unmarshal(raw, &row); err != nil {
			return pullRequestPage{}, invalid
		}
		result.PullRequests = append(result.PullRequests, row)
	}
	return result, nil
}

// runBoundedCommand captures command output in a temporary file so an
// inherited stdout pipe or descendant cannot block reaping. It runs the child
// in its own process group and kills that group at completion or timeout.
func runBoundedCommand(command *exec.Cmd, timeout time.Duration, maxBytes int64, startMessage, failMessage string) ([]byte, error) {
	return runBoundedCommandWithInput(command, timeout, maxBytes, nil, startMessage, failMessage,
		"GitHub CLI request timed out. Check network connectivity and try again.",
		"GitHub CLI response was too large or could not be read.",
		"Could not read GitHub CLI response.")
}

// runBoundedCommandWithInput is runBoundedCommand with optional stdin bytes
// and caller-supplied error messages for timeout, output-size and output-read
// failures. Git inspection and GitHub CLI each keep their own wording.
func runBoundedCommandWithInput(command *exec.Cmd, timeout time.Duration, maxBytes int64, input []byte, startMessage, failMessage, timeoutMessage, sizeMessage, readMessage string) ([]byte, error) {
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

type ghRunner func(args []string) ([]byte, error)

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

func runGHBounded(args []string) ([]byte, error) {
	executable, err := githubCLIPath()
	if err != nil {
		return nil, errors.New("Could not start GitHub CLI. Install gh and sign in to github.com.")
	}
	command := exec.Command(executable, args...)
	command.Env = ghCommandEnvironment()
	return runBoundedCommand(command, 30*time.Second, ghResponseLimit,
		"Could not start GitHub CLI. Install gh and sign in to github.com.",
		"GitHub CLI request failed. Check authentication, repository access, and network connectivity.")
}

func listPullRequestsWithRunner(runner ghRunner, owner, repo string, filters pullRequestFilters, cursor string) (pullRequestPage, error) {
	query, err := pullRequestSearchQuery(owner, repo, filters)
	if err != nil {
		return pullRequestPage{}, err
	}
	if cursor != "" {
		if len(cursor) > 4096 || strings.IndexFunc(cursor, unicode.IsControl) >= 0 {
			return pullRequestPage{}, errors.New("Invalid pull request page cursor.")
		}
	}
	args := []string{
		"api", "graphql", "--hostname", "github.com",
		"-f", "query=" + pullRequestGraphQLQuery,
		"-f", "search=" + query,
		"-F", fmt.Sprintf("first=%d", pullRequestPageSize),
	}
	if cursor != "" {
		args = append(args, "-f", "after="+cursor)
	}
	data, err := runner(args)
	if err != nil {
		return pullRequestPage{}, err
	}
	return parsePullRequestSearchResponse(data)
}

// ---- Candidate discovery and ticket recency ------------------------------

func readAllRegularWorkspaces(dbPath string) ([]workspace, error) {
	uri, err := sqliteFileURI(dbPath, "mode=ro")
	if err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id, name, slug FROM workspaces WHERE kind = 'regular' ORDER BY name COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result []workspace
	for rows.Next() {
		var w workspace
		if err := rows.Scan(&w.ID, &w.Name, &w.Slug); err != nil {
			return nil, err
		}
		result = append(result, w)
	}
	return result, rows.Err()
}

func ticketTimeValue(content, key string) (time.Time, bool) {
	raw, found, err := frontmatterValue(content, key)
	if err != nil || !found || strings.TrimSpace(raw) == "" {
		return time.Time{}, false
	}
	parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(raw))
	if err != nil {
		return time.Time{}, false
	}
	return parsed.UTC(), true
}

func pullRequestTicketHasRecentActivity(content string, modified time.Time, archived bool, now time.Time) (bool, error) {
	status, _, err := frontmatterValue(content, "status")
	if err != nil {
		return false, err
	}
	cutoff := now.Add(-30 * 24 * time.Hour)
	recentlyCreated := false
	if created, ok := ticketTimeValue(content, "created_at"); ok && !created.Before(cutoff) {
		recentlyCreated = true
	}
	if !recentlyCreated && (archived || status == "done") {
		completedRecent := false
		if status == "done" {
			if completed, ok := ticketTimeValue(content, "completed_at"); ok && !completed.Before(cutoff) {
				completedRecent = true
			}
		}
		archivedRecent := false
		if archived {
			if archivedAt, ok := ticketTimeValue(content, "archived_at"); ok {
				archivedRecent = !archivedAt.Before(cutoff)
			} else if !modified.IsZero() && !modified.Before(cutoff) {
				archivedRecent = true
			}
		}
		return completedRecent || archivedRecent, nil
	}
	if !recentlyCreated && status != "draft" && status != "in_progress" && status != "blocked" {
		return false, nil
	}
	return true, nil
}

func workspaceHasEligiblePullRequestTickets(ticketRoot string, w workspace, now time.Time) (bool, error) {
	if w.Slug == "" || w.Slug == "." || w.Slug == ".." || strings.ContainsAny(w.Slug, `/\`) {
		return false, errors.New("invalid Workspace ticket location")
	}
	root := filepath.Join(ticketRoot, w.Slug)
	eligible := false
	for _, folder := range []struct {
		path     string
		archived bool
	}{{root, false}, {filepath.Join(root, "archived"), true}} {
		entries, err := os.ReadDir(folder.path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return false, err
		}
		for _, entry := range entries {
			if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || filepath.Ext(entry.Name()) != ".md" {
				continue
			}
			path := filepath.Join(folder.path, entry.Name())
			data, err := os.ReadFile(path)
			if err != nil {
				return false, fmt.Errorf("%s: %w", path, err)
			}
			info, err := entry.Info()
			if err != nil {
				return false, fmt.Errorf("%s: %w", path, err)
			}
			ok, err := pullRequestTicketHasRecentActivity(string(data), info.ModTime(), folder.archived, now)
			if err != nil {
				return false, fmt.Errorf("%s: %w", path, err)
			}
			if ok {
				eligible = true
				// Continue reading so malformed sibling tickets still surface.
			}
		}
	}
	return eligible, nil
}

func discoverPullRequestCandidates(dbPath, ticketRoot string, now time.Time) ([]pullRequestCandidate, error) {
	workspaces, err := readAllRegularWorkspaces(dbPath)
	if err != nil {
		return nil, err
	}
	var result []pullRequestCandidate
	for _, w := range workspaces {
		bindings, err := readChangeReviewBindings(dbPath, w.ID)
		if err != nil {
			return nil, err
		}
		var verified []changeReviewBinding
		for _, binding := range bindings {
			if binding.Status == "verified" {
				verified = append(verified, binding)
			}
		}
		if len(verified) == 0 {
			// Match Tauri: only Workspaces with a verified repository read
			// ticket metadata, so unrelated ticket storage cannot block the
			// Pull Requests destination.
			continue
		}
		eligible, err := workspaceHasEligiblePullRequestTickets(ticketRoot, w, now)
		if err != nil {
			return nil, err
		}
		for _, binding := range verified {
			root, err := validateChangeReviewRepoRoot(binding.CheckoutPath)
			if err != nil {
				continue
			}
			origin := ticketProposalOriginHint(root)
			name, found := strings.CutPrefix(origin, "https://github.com/")
			if !found || !strings.Contains(name, "/") {
				continue
			}
			result = append(result, pullRequestCandidate{
				WorkspaceID: w.ID, WorkspaceName: w.Name, RepositoryID: binding.RepositoryID,
				RepositoryNameWithOwner: name, HasEligibleTickets: eligible,
			})
		}
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].WorkspaceName != result[j].WorkspaceName {
			return sidebarTextLess(result[i].WorkspaceName, result[j].WorkspaceName)
		}
		return result[i].RepositoryNameWithOwner < result[j].RepositoryNameWithOwner
	})
	return result, nil
}

func loadPullRequestFilters(dbPath string) (pullRequestFilters, error) {
	raw, found, err := readSetting(dbPath, "presentation_preferences")
	if err != nil {
		return defaultPullRequestFilters(), err
	}
	if !found || strings.TrimSpace(raw) == "" {
		return defaultPullRequestFilters(), nil
	}
	root, _, _, err := parsePresentationPreferences(raw)
	if err != nil {
		return defaultPullRequestFilters(), nil
	}
	object, err := objectField(root, "pullRequests")
	if err != nil {
		return defaultPullRequestFilters(), nil
	}
	filters := defaultPullRequestFilters()
	for key, target := range map[string]*string{
		"state": &filters.State, "author": &filters.Author, "draft": &filters.Draft, "sort": &filters.Sort,
	} {
		if value, ok := object[key].(string); ok {
			*target = value
		}
	}
	normalized, err := normalizePullRequestFilters(filters)
	if err != nil {
		return defaultPullRequestFilters(), nil
	}
	return normalized, nil
}

func savePullRequestFilters(dbPath string, filters pullRequestFilters) error {
	normalized, err := normalizePullRequestFilters(filters)
	if err != nil {
		return err
	}
	return updatePresentationPreferences(dbPath, func(root map[string]any) error {
		object, err := objectField(root, "pullRequests")
		if err != nil {
			return err
		}
		object["state"] = normalized.State
		object["author"] = normalized.Author
		object["draft"] = normalized.Draft
		object["sort"] = normalized.Sort
		return nil
	})
}

// ---- Binding and GitHub verification --------------------------------------

func pullRequestBinding(dbPath, workspaceID, repositoryID string) (string, string, error) {
	uri, err := sqliteFileURI(dbPath, "mode=ro")
	if err != nil {
		return "", "", err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return "", "", err
	}
	defer db.Close()
	var kind string
	err = db.QueryRow(`SELECT kind FROM workspaces WHERE id = ?`, workspaceID).Scan(&kind)
	if errors.Is(err, sql.ErrNoRows) || err != nil || kind != "regular" {
		return "", "", errors.New("Workspace repository is unavailable.")
	}
	var checkoutPath, status string
	err = db.QueryRow(`SELECT checkout_path, verification_status FROM workspace_repositories
		WHERE workspace_id = ? AND repository_id = ?`, workspaceID, repositoryID).Scan(&checkoutPath, &status)
	if errors.Is(err, sql.ErrNoRows) || err != nil || status != "verified" {
		return "", "", errors.New("Workspace repository is unavailable.")
	}
	root, err := validateChangeReviewRepoRoot(checkoutPath)
	if err != nil {
		return "", "", errors.New("Workspace repository is unavailable.")
	}
	origin := ticketProposalOriginHint(root)
	name, found := strings.CutPrefix(origin, "https://github.com/")
	if !found || !strings.Contains(name, "/") {
		return "", "", errors.New("Workspace repository must have a public GitHub origin.")
	}
	return root, name, nil
}

func validPullRequestCommitID(id string) bool {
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

type gitHubPullRequestCommits struct {
	Base struct {
		SHA string `json:"sha"`
	} `json:"base"`
	Head struct {
		SHA string `json:"sha"`
	} `json:"head"`
}

func verifyPullRequestCommits(runner ghRunner, name string, number uint64, expectedBase, expectedHead string) (string, string, error) {
	if number == 0 {
		return "", "", errors.New("Invalid pull request number.")
	}
	if !validPullRequestCommitID(expectedBase) || !validPullRequestCommitID(expectedHead) {
		return "", "", errors.New("Invalid pull request commit ID.")
	}
	output, err := runner([]string{"api", "--hostname", "github.com", fmt.Sprintf("repos/%s/pulls/%d", name, number)})
	if err != nil {
		return "", "", err
	}
	var commits gitHubPullRequestCommits
	if err := json.Unmarshal(output, &commits); err != nil {
		return "", "", errors.New("GitHub returned an invalid pull request response.")
	}
	if !validPullRequestCommitID(commits.Base.SHA) || !validPullRequestCommitID(commits.Head.SHA) {
		return "", "", errors.New("GitHub returned an invalid pull request response.")
	}
	if !strings.EqualFold(commits.Base.SHA, expectedBase) || !strings.EqualFold(commits.Head.SHA, expectedHead) {
		return "", "", errors.New("The pull request changed. Refresh the list and try again.")
	}
	return strings.ToLower(commits.Base.SHA), strings.ToLower(commits.Head.SHA), nil
}

// ---- Read-only pull request review ----------------------------------------

// gitInspectionArgs builds the hardened Git command line shared by pull
// request inspection and generated-attribute checks. Inspection disables
// hooks, untracked caches and submodule recursion, and can require Git
// versions that understand --no-lazy-fetch.
func gitInspectionArgs(root string, noLazyFetch bool, args ...string) []string {
	prefix := []string{"-C", root, "-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false",
		"-c", "submodule.recurse=false", "-c", "core.hooksPath=/dev/null"}
	if noLazyFetch {
		// Inspection must never start an unbounded network fetch for a missing
		// partial-clone object; fail closed on Git versions without support.
		prefix = append([]string{"--no-lazy-fetch"}, prefix...)
	}
	return append(prefix, args...)
}

// gitInspectionEnv strips inherited Git controls that could change what an
// inspection sees or make it wait, then sets the normalized PR values.
func gitInspectionEnv(noLazyFetch bool) []string {
	return gitInspectionEnvFor(noLazyFetch, true)
}

// gitInspectionEnvFor normalizes Git inspection controls. Regular Change
// Review generated-attribute inspection passes noReplaceObjects=false so it
// still honors replace refs like the rest of Change Review.
func gitInspectionEnvFor(noLazyFetch, noReplaceObjects bool) []string {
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

func runGitPRCommand(root string, timeout time.Duration, maxBytes int64, noLazyFetch bool, args ...string) ([]byte, error) {
	command := exec.Command("git", gitInspectionArgs(root, noLazyFetch, args...)...)
	command.Env = gitInspectionEnv(noLazyFetch)
	data, err := runBoundedCommand(command, timeout, maxBytes,
		"Could not run Git.", "Git inspection failed.")
	if err != nil && strings.Contains(err.Error(), "timed out") {
		return nil, errors.New("Git inspection timed out. Check network connectivity and try again.")
	}
	return data, err
}

func runGitPR(root string, timeout time.Duration, maxBytes int64, args ...string) ([]byte, error) {
	return runGitPRCommand(root, timeout, maxBytes, false, args...)
}

func runGitPRInspect(root string, timeout time.Duration, maxBytes int64, args ...string) ([]byte, error) {
	return runGitPRCommand(root, timeout, maxBytes, true, args...)
}

func ensurePullRequestCommit(root string, number uint64, id, source string) error {
	if !validPullRequestCommitID(id) {
		return errors.New("Invalid pull request commit ID.")
	}
	if _, err := runGitPRInspect(root, 30*time.Second, 4096, "cat-file", "-e", id+"^{commit}"); err == nil {
		return nil
	}
	if number == 0 {
		return errors.New("Invalid pull request number.")
	}
	args := []string{
		"-c", "fetch.writeCommitGraph=false", "fetch", "--no-tags", "--no-recurse-submodules",
		"--no-write-fetch-head", "--no-auto-maintenance", "--refmap=", "origin", source,
	}
	if _, err := runGitPR(root, 30*time.Second, 1024*1024, args...); err != nil {
		if strings.Contains(err.Error(), "timed out") {
			return errors.New("Pull request fetch timed out. Check network connectivity and try again.")
		}
		return errors.New("Could not fetch the exact pull request commits from origin; the pull request may have changed or the remote may be unavailable.")
	}
	if _, err := runGitPRInspect(root, 30*time.Second, 4096, "cat-file", "-e", id+"^{commit}"); err != nil {
		return errors.New("Could not fetch the exact pull request commits from origin; the pull request may have changed or the remote may be unavailable.")
	}
	return nil
}

func computePullRequestReview(root, repositoryID, name string, number uint64, base, head string, rules []compiledWorkspaceRule, overrides []pathCategoryOverride, pathRules []compiledPathRule) (reviewRepository, error) {
	if number == 0 || !validPullRequestCommitID(base) || !validPullRequestCommitID(head) {
		return reviewRepository{}, errors.New("Invalid pull request number or commit ID.")
	}
	base, head = strings.ToLower(base), strings.ToLower(head)
	root, err := validateChangeReviewRepoRoot(root)
	if err != nil {
		return reviewRepository{}, err
	}
	shallow, err := runGitPRInspect(root, 30*time.Second, 64, "rev-parse", "--is-shallow-repository")
	if err != nil {
		return reviewRepository{}, errors.New("Could not determine whether the repository is shallow.")
	}
	if strings.TrimSpace(string(shallow)) != "false" {
		return reviewRepository{}, errors.New("Pull request review is unavailable in a shallow repository; complete its history first.")
	}
	if err := ensurePullRequestCommit(root, number, head, fmt.Sprintf("refs/pull/%d/head", number)); err != nil {
		return reviewRepository{}, err
	}
	if err := ensurePullRequestCommit(root, number, base, base); err != nil {
		return reviewRepository{}, err
	}
	mergeBaseBytes, err := runGitPRInspect(root, 30*time.Second, 128, "merge-base", base, head)
	if err != nil {
		return reviewRepository{}, errors.New("Could not find a merge base for the pull request commits.")
	}
	mergeBase := strings.TrimSpace(string(mergeBaseBytes))
	if mergeBase == "" {
		return reviewRepository{}, errors.New("Could not find a merge base for the pull request commits.")
	}
	namesData, err := runGitPRInspect(root, 30*time.Second, 8*1024*1024,
		"diff", "--name-only", "-z", "--no-renames", "--no-ext-diff", "--no-textconv", mergeBase, head, "--")
	if err != nil {
		return reviewRepository{}, errors.New("Could not list pull request changes.")
	}
	fileSet := map[string]bool{}
	for _, entry := range bytes.Split(namesData, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		file := strings.ToValidUTF8(string(entry), "\uFFFD")
		fileSet[file] = true
	}
	files := make([]string, 0, len(fileSet))
	for file := range fileSet {
		files = append(files, file)
	}
	sort.Strings(files)
	inventory := map[string]bool{}
	var comparisonError *string
	inventoryData, inventoryErr := runGitPRInspect(root, 30*time.Second, 8*1024*1024, "ls-tree", "-r", "--name-only", "-z", head)
	if inventoryErr != nil {
		appendComparisonWarning(&comparisonError, "Tree inventory unavailable; plugin classification may be incomplete.")
	} else {
		for _, entry := range bytes.Split(inventoryData, []byte{0}) {
			if len(entry) > 0 {
				inventory[strings.ToValidUTF8(string(entry), "\uFFFD")] = true
			}
		}
	}
	generated, generatedErr := generatedAttributePathsAtWithOptions(root, head, files, true)
	if generatedErr != nil {
		appendComparisonWarning(&comparisonError, "Generated-file classification unavailable: "+generatedErr.Error())
		generated = map[string]bool{}
	}
	result := reviewRepository{
		RepositoryID: repositoryID, Name: name, Path: root,
		ComparisonTarget: strPointer(base), MergeBase: strPointer(mergeBase),
		ComparisonError: comparisonError, Files: []reviewFile{},
		PathOverrides: []pathCategoryOverride{},
	}
	for _, override := range overrides {
		if override.RepositoryID == repositoryID {
			result.PathOverrides = append(result.PathOverrides, override)
		}
	}
	totalPatchBytes := 0
	patchCount := 0
	for _, file := range files {
		var diff *string
		var diffError *string
		if patchCount >= pullRequestPatchCountLimit || totalPatchBytes >= pullRequestTotalPatchLimit {
			diffError = strPointer("Pull request patch budget exceeded.")
		} else {
			patchCount++
			limit := int64(pullRequestPatchLimit)
			if remaining := int64(pullRequestTotalPatchLimit - totalPatchBytes); remaining < limit {
				limit = remaining
			}
			literal := ":(literal)" + file
			output, err := runGitPRInspect(root, 30*time.Second, limit,
				"--no-pager", "diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--no-color", "--unified=3",
				mergeBase, head, "--", literal)
			if err != nil {
				if strings.Contains(err.Error(), "too large") {
					diffError = strPointer("Pull request patch budget exceeded.")
				} else {
					diffError = strPointer(err.Error())
				}
			} else {
				totalPatchBytes += len(output)
				if !utf8.Valid(output) {
					diffError = strPointer("Binary or non-text file; text diff unavailable.")
				} else {
					text := string(output)
					if isBinaryPatch(text) {
						diffError = strPointer("Binary or non-text file; text diff unavailable.")
					} else {
						diff = strPointer(text)
					}
				}
			}
		}
		result.Files = append(result.Files, reviewFile{
			Path: file, Status: "changed", ChangeSource: "branch", Diff: diff, DiffError: diffError,
			Layers: classifyLayersWithPathRules(file, derefDiff(diff), rules, generated[file], repositoryID, overrides, inventory, pathRules),
		})
	}
	return result, nil
}

func loadPullRequestReview(dbPath, appData, workspaceID, repositoryID string, number uint64, base, head string, runner ghRunner) (reviewRepository, error) {
	root, name, err := pullRequestBinding(dbPath, workspaceID, repositoryID)
	if err != nil {
		return reviewRepository{}, err
	}
	if _, _, err := verifyPullRequestCommits(runner, name, number, base, head); err != nil {
		return reviewRepository{}, err
	}
	var compiled []compiledWorkspaceRule
	stored, err := loadRules(appData, workspaceID)
	if err != nil {
		return reviewRepository{}, err
	}
	if stored != nil {
		compiled, err = compileMatchers(stored.WorkspaceRules)
		if err != nil {
			return reviewRepository{}, err
		}
	}
	overrides, err := loadOverrides(appData, workspaceID)
	if err != nil {
		return reviewRepository{}, err
	}
	var compiledPathRules []compiledPathRule
	if pathRules, pathErr := loadPathRules(appData, workspaceID); pathErr != nil {
		return reviewRepository{}, pathErr
	} else if len(pathRules) > 0 {
		compiledPathRules, err = compilePathRules(pathRules)
		if err != nil {
			return reviewRepository{}, err
		}
	}
	return computePullRequestReview(root, repositoryID, name, number, base, head, compiled, overrides, compiledPathRules)
}

// ---- List state transitions and async work --------------------------------

func (s *appState) selectedPullRequestCandidate() *pullRequestCandidate {
	p := &s.pullRequests
	for index := range p.candidates {
		if pullRequestCandidateKey(p.candidates[index]) == p.selectedKey {
			return &p.candidates[index]
		}
	}
	return nil
}

func pullRequestCandidateVisible(candidate pullRequestCandidate, scope string) bool {
	return scope == "all" || candidate.HasEligibleTickets
}

func (s *appState) closePullRequestReview() {
	p := &s.pullRequests
	p.review.generation++
	p.review = pullRequestReviewState{}
	p.reviewScroll = nil
	p.pendingReviewScroll = nil
}

// pullRequestScrollLeafIDs are the list-pane scrollables whose offsets survive
// a read-only pull request review round trip.
var pullRequestScrollLeafIDs = []string{"pr-workspace-list", "pr-list"}

func capturePullRequestScroll(window *gui.Window) map[string]float32 {
	if window == nil {
		return nil
	}
	var saved map[string]float32
	for _, leaf := range pullRequestScrollLeafIDs {
		ids := window.ResolveID(leaf)
		if len(ids) == 0 {
			continue
		}
		offset := window.ScrollVerticalOffset(ids[0])
		if offset == 0 {
			continue
		}
		if saved == nil {
			saved = map[string]float32{}
		}
		saved[leaf] = offset
	}
	return saved
}

func restorePullRequestScroll(leaf string) func(gui.EventCtx) {
	return func(ctx gui.EventCtx) {
		if ctx.Window == nil || ctx.Layout == nil || ctx.Layout.Shape == nil {
			return
		}
		p := &gui.State[appState](ctx.Window).pullRequests
		offset, ok := p.pendingReviewScroll[leaf]
		if !ok {
			return
		}
		delete(p.pendingReviewScroll, leaf)
		if len(p.pendingReviewScroll) == 0 {
			p.pendingReviewScroll = nil
		}
		ctx.Window.ScrollVerticalTo(ctx.EffID(leaf), offset)
		ctx.Window.InvalidateLayout()
	}
}

func (s *appState) openPullRequests(window *gui.Window) {
	p := &s.pullRequests
	p.generation++
	generation := p.generation
	p = &s.pullRequests
	*p = pullRequestsState{
		scope: "recent", filters: defaultPullRequestFilters(), authors: map[string]bool{},
		candidatesLoading: true, generation: generation,
	}
	dbPath, ticketRoot := s.dataPath, s.ticketRoot
	window.InvalidateLayout()
	go func() {
		now := time.Now().UTC()
		candidates, err := discoverPullRequestCandidates(dbPath, ticketRoot, now)
		filters, filterErr := loadPullRequestFilters(dbPath)
		if filterErr != nil && err == nil {
			err = filterErr
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.pullRequests
			if p.generation != generation {
				return
			}
			p.candidatesLoading = false
			p.initialized = true
			p.filters = filters
			if err != nil {
				p.err = fmt.Errorf("Could not load pull request Workspaces: %v", err)
				return
			}
			p.candidates = candidates
		})
	}()
}

func (s *appState) selectPullRequestCandidate(window *gui.Window, candidate pullRequestCandidate) {
	p := &s.pullRequests
	if p.candidatesLoading || p.loading || p.stale {
		return
	}
	key := pullRequestCandidateKey(candidate)
	if p.selectedKey == key {
		s.refreshPullRequests(window)
		return
	}
	p.generation++
	p.selectedKey = key
	p.rows = nil
	p.authors = map[string]bool{}
	p.cursor = ""
	p.hasMore = false
	p.totalCount = 0
	p.searchLimitReached = false
	p.loading = false
	p.stale = false
	p.err = nil
	s.closePullRequestReview()
	s.beginPullRequestFetch(window, false)
}

func (s *appState) changePullRequestScope(window *gui.Window, scope string) {
	if scope != "recent" && scope != "all" {
		return
	}
	p := &s.pullRequests
	if p.scope == scope {
		return
	}
	p.scope = scope
	selected := s.selectedPullRequestCandidate()
	if selected != nil && pullRequestCandidateVisible(*selected, scope) {
		window.InvalidateLayout()
		return
	}
	p.generation++
	p.selectedKey = ""
	p.rows = nil
	p.authors = map[string]bool{}
	p.cursor = ""
	p.hasMore = false
	p.totalCount = 0
	p.searchLimitReached = false
	p.loading = false
	p.stale = false
	p.err = nil
	s.closePullRequestReview()
	window.InvalidateLayout()
}

func (s *appState) changePullRequestFilter(window *gui.Window, field, value string) {
	p := &s.pullRequests
	if p.candidatesLoading || p.loading {
		return
	}
	next := p.filters
	switch field {
	case "state":
		next.State = value
	case "author":
		next.Author = value
	case "draft":
		next.Draft = value
	case "sort":
		next.Sort = value
	default:
		return
	}
	normalized, err := normalizePullRequestFilters(next)
	if err != nil {
		p.err = err
		window.InvalidateLayout()
		return
	}
	p.filters = normalized
	p.generation++
	p.loading = false
	p.cursor = ""
	p.totalCount = 0
	p.searchLimitReached = false
	p.stale = len(p.rows) > 0 || p.hasMore
	p.err = nil
	dbPath := s.dataPath
	go func() {
		if err := savePullRequestFilters(dbPath, normalized); err != nil {
			window.QueueCommand(func(window *gui.Window) {
				current := gui.State[appState](window)
				if current.pullRequests.filters == normalized {
					current.pullRequests.err = fmt.Errorf("Could not save pull request filters: %v", err)
					window.InvalidateLayout()
				}
			})
		}
	}()
	if s.selectedPullRequestCandidate() != nil {
		s.beginPullRequestFetch(window, false)
	} else {
		window.InvalidateLayout()
	}
}

func (s *appState) refreshPullRequests(window *gui.Window) {
	p := &s.pullRequests
	if p.candidatesLoading || p.loading || s.selectedPullRequestCandidate() == nil {
		return
	}
	p.generation++
	p.cursor = ""
	p.totalCount = 0
	p.searchLimitReached = false
	p.stale = len(p.rows) > 0 || p.hasMore
	p.loading = false
	p.err = nil
	s.beginPullRequestFetch(window, false)
}

func (s *appState) loadMorePullRequests(window *gui.Window) {
	p := &s.pullRequests
	if p.loading || p.stale || !p.hasMore || p.cursor == "" || s.selectedPullRequestCandidate() == nil {
		return
	}
	p.generation++
	p.loading = false
	p.err = nil
	s.beginPullRequestFetch(window, true)
}

func (s *appState) beginPullRequestFetch(window *gui.Window, appendPage bool) {
	p := &s.pullRequests
	candidate := s.selectedPullRequestCandidate()
	if candidate == nil || p.loading {
		return
	}
	cursor := ""
	if appendPage {
		cursor = p.cursor
	}
	generation := p.generation
	filters := p.filters
	expectedName := candidate.RepositoryNameWithOwner
	workspaceID, repositoryID := candidate.WorkspaceID, candidate.RepositoryID
	p.loading = true
	p.err = nil
	window.InvalidateLayout()
	dbPath := s.dataPath
	go func() {
		root, name, err := pullRequestBinding(dbPath, workspaceID, repositoryID)
		if err == nil && name != expectedName {
			err = errors.New("Workspace repository changed. Reopen the pull request browser.")
		}
		var page pullRequestPage
		if err == nil {
			owner, repo, split := strings.Cut(name, "/")
			if !split {
				err = errors.New("Invalid GitHub origin.")
			} else {
				_ = root
				page, err = listPullRequestsWithRunner(runGHBounded, owner, repo, filters, cursor)
			}
		}
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			p := &current.pullRequests
			if p.generation != generation || !p.loading {
				return
			}
			p.loading = false
			if err != nil {
				p.err = err
				return
			}
			if page.HasNextPage && page.EndCursor == "" {
				p.err = errors.New("GitHub returned an invalid pull request page cursor.")
				return
			}
			for _, row := range page.PullRequests {
				if login := row.authorLogin(); login != "" {
					p.authors[login] = true
				}
			}
			if appendPage {
				p.rows = append(p.rows, page.PullRequests...)
			} else {
				p.rows = append([]pullRequestRow{}, page.PullRequests...)
			}
			if page.HasNextPage {
				p.cursor = page.EndCursor
			} else {
				p.cursor = ""
			}
			p.hasMore = page.HasNextPage
			p.totalCount = page.TotalCount
			p.searchLimitReached = page.SearchLimitReached
			p.stale = false
			p.err = nil
			if p.review.open {
				for _, row := range page.PullRequests {
					if row.Number == p.review.pr.Number && (row.BaseRefOid != p.review.pr.BaseRefOid || row.HeadRefOid != p.review.pr.HeadRefOid) {
						current.closePullRequestReview()
						p.err = errors.New("This pull request changed. Open it again to review the latest changes.")
						break
					}
				}
			}
		})
	}()
}

func (s *appState) openPullRequestReview(window *gui.Window, row pullRequestRow) {
	p := &s.pullRequests
	if p.loading || p.stale {
		return
	}
	candidate := s.selectedPullRequestCandidate()
	if candidate == nil {
		return
	}
	p.review.generation++
	generation := p.review.generation
	// Remember where the browser panes were before replacing them with the
	// stand-alone review page so Back returns to the same reading position.
	p.reviewScroll = capturePullRequestScroll(window)
	p.pendingReviewScroll = nil
	p.review = pullRequestReviewState{
		open: true, pr: row, workspaceID: candidate.WorkspaceID, repositoryID: candidate.RepositoryID,
		loading: true, generation: generation,
	}
	dbPath := s.dataPath
	window.InvalidateLayout()
	go func() {
		repo, err := loadPullRequestReview(dbPath, filepath.Dir(dbPath), candidate.WorkspaceID, candidate.RepositoryID, row.Number, row.BaseRefOid, row.HeadRefOid, runGHBounded)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			r := &current.pullRequests.review
			if !r.open || r.generation != generation || r.pr.Number != row.Number {
				return
			}
			r.loading = false
			r.refreshing = false
			if err != nil {
				r.err = err
				return
			}
			r.err = nil
			r.repo = &repo
			if len(repo.Files) > 0 && r.selectedFile == "" {
				r.selectedFile = repo.Files[0].Path
			}
		})
	}()
}

func (s *appState) refreshPullRequestReview(window *gui.Window) {
	r := &s.pullRequests.review
	if !r.open || r.loading || r.refreshing {
		return
	}
	generation := r.generation
	row := r.pr
	workspaceID, repositoryID := r.workspaceID, r.repositoryID
	r.refreshing = true
	r.err = nil
	window.InvalidateLayout()
	dbPath := s.dataPath
	go func() {
		repo, err := loadPullRequestReview(dbPath, filepath.Dir(dbPath), workspaceID, repositoryID, row.Number, row.BaseRefOid, row.HeadRefOid, runGHBounded)
		window.QueueCommand(func(window *gui.Window) {
			defer window.InvalidateLayout()
			current := gui.State[appState](window)
			r := &current.pullRequests.review
			if !r.open || r.generation != generation || r.pr.Number != row.Number {
				return
			}
			r.refreshing = false
			if err != nil {
				r.err = err
				return
			}
			r.err = nil
			r.repo = &repo
			if len(repo.Files) > 0 && (r.selectedFile == "" || !reviewRepoHasFile(repo, r.selectedFile)) {
				r.selectedFile = repo.Files[0].Path
			}
		})
	}()
}

func reviewRepoHasFile(repo reviewRepository, path string) bool {
	for _, file := range repo.Files {
		if file.Path == path {
			return true
		}
	}
	return false
}

func (s *appState) backToPullRequests(window *gui.Window) {
	saved := s.pullRequests.reviewScroll
	s.closePullRequestReview()
	s.pullRequests.pendingReviewScroll = saved
	window.InvalidateLayout()
}

// ---- Rendering ------------------------------------------------------------

func pullRequestCandidateLabel(candidate pullRequestCandidate) string {
	return candidate.WorkspaceName + " — " + candidate.RepositoryNameWithOwner
}

func pullRequestFilterSelect(id, label string, options []gui.SelectOption, selected string, disabled bool, onSelect func(string, gui.EventCtx)) gui.View {
	return gui.Select(gui.SelectCfg{
		ID: id, Label: label, A11YCfg: gui.A11YCfg{A11YLabel: label},
		Options: options, Selected: []string{selected}, Disabled: disabled,
		Padding: gui.NewPadding(3, 6, 3, 6), MinWidth: 120,
		OnSelect: func(values []string, ctx gui.EventCtx) {
			if len(values) > 0 {
				onSelect(values[0], ctx)
			}
		},
	})
}

func pullRequestAuthorFilter(id, label string, p *pullRequestsState, disabled bool, window *gui.Window) gui.View {
	seen := map[string]bool{"": true}
	var authors []string
	for login := range p.authors {
		if login != "" && !seen[login] {
			seen[login] = true
			authors = append(authors, login)
		}
	}
	if p.filters.Author != "" && !seen[p.filters.Author] {
		authors = append(authors, p.filters.Author)
	}
	sort.Slice(authors, func(i, j int) bool { return sidebarTextLess(authors[i], authors[j]) })
	options := []gui.SelectOption{gui.NewSelectOption("All authors", "")}
	for _, login := range authors {
		options = append(options, gui.NewSelectOption(login, login))
	}
	return gui.Combobox(gui.ComboboxCfg{
		ID: id, Label: label, A11YCfg: gui.A11YCfg{A11YLabel: label},
		Value: p.filters.Author, Options: options, Disabled: disabled,
		Padding: gui.NewPadding(3, 6, 3, 6), MinWidth: 150,
		OnSelect: func(value string, ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).changePullRequestFilter(ctx.Window, "author", value)
		},
	})
}

func pullRequestsPage(w *gui.Window, state *appState) gui.View {
	p := &state.pullRequests
	if p.review.open {
		return pullRequestReviewPage(w, state)
	}
	theme := gui.CurrentTheme()
	small := theme.TextStyleBodySmall

	/* Left: Workspace / GitHub repository candidate list. */
	scopeOptions := []gui.SelectOption{
		gui.NewSelectOption("Recent Workspaces", "recent"),
		gui.NewSelectOption("All Workspaces", "all"),
	}
	scopeControl := gui.Select(gui.SelectCfg{
		ID: "pr-workspace-scope", Label: "Scope", A11YCfg: gui.A11YCfg{A11YLabel: "Workspace scope"},
		Options: scopeOptions, Selected: []string{p.scope}, Disabled: p.candidatesLoading,
		Padding: gui.NewPadding(3, 6, 3, 6),
		OnSelect: func(values []string, ctx gui.EventCtx) {
			if len(values) > 0 {
				gui.State[appState](ctx.Window).changePullRequestScope(ctx.Window, values[0])
			}
		},
	})
	search := gui.Input(gui.InputCfg{
		ID: "pr-workspace-search", Label: "Search Workspaces", A11YCfg: gui.A11YCfg{A11YLabel: "Search Workspaces"},
		Placeholder: "Search Workspaces…", Text: p.workspaceSearch, Sizing: gui.FillFit,
		Disabled: p.candidatesLoading,
		OnTextChanged: func(value string, ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).pullRequests.workspaceSearch = value
		},
	})
	query := strings.ToLower(strings.TrimSpace(p.workspaceSearch))
	var candidateRows []gui.View
	if p.candidatesLoading {
		candidateRows = append(candidateRows, loadingInline("Loading Workspaces…"))
	} else {
		for _, candidate := range p.candidates {
			if !pullRequestCandidateVisible(candidate, p.scope) {
				continue
			}
			label := pullRequestCandidateLabel(candidate)
			if query != "" && !strings.Contains(strings.ToLower(label), query) {
				continue
			}
			candidate := candidate
			selected := pullRequestCandidateKey(candidate) == p.selectedKey
			accessState := gui.AccessState(0)
			if selected {
				accessState = gui.AccessStateSelected
			}
			candidateRows = append(candidateRows, gui.Button(gui.ButtonCfg{
				ID:      stableWidgetID("pr-candidate", pullRequestCandidateKey(candidate)),
				A11YCfg: gui.A11YCfg{A11YLabel: "Browse " + label}, A11YState: accessState,
				Content: []gui.View{gui.Column(gui.ContainerCfg{
					Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(1),
					Content: []gui.View{
						gui.Text(gui.TextCfg{Text: candidate.WorkspaceName, TextStyle: theme.TextStyleBody.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
						gui.Text(gui.TextCfg{Text: candidate.RepositoryNameWithOwner, TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
					},
				})},
				Variant: gui.ButtonGhost, Sizing: gui.FillFit, Padding: gui.NewPadding(3, 6, 3, 6),
				SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
				Disabled: p.loading || p.stale,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).selectPullRequestCandidate(ctx.Window, candidate)
					ctx.Consume()
				},
			}))
		}
		if !p.candidatesLoading && len(candidateRows) == 0 {
			message := "No Workspaces found."
			if len(p.candidates) == 0 {
				message = "No Workspaces with GitHub repositories are available."
			}
			candidateRows = append(candidateRows, gui.Text(gui.TextCfg{
				ID: "pr-candidates-empty", Text: message, TextStyle: small,
				Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			}))
		}
	}
	leftPane := gui.Column(gui.ContainerCfg{
		ID: "pr-workspace-pane", Width: 300, Sizing: gui.FixedFill,
		Padding: gui.NewPadding(6, 8, 6, 8), Spacing: gui.SpacingPx(6),
		Color: theme.ColorPanel, ColorBorder: theme.ColorBorder, SizeBorder: gui.BorderPx(1),
		Content: []gui.View{
			scopeControl,
			search,
			gui.Column(gui.ContainerCfg{
				ID: "pr-workspace-list", Sizing: gui.FillFill, Scrollable: true, ScrollMode: gui.ScrollVerticalOnly,
				Padding: gui.NoPadding, Spacing: gui.SpacingPx(2), Content: candidateRows,
				AmendLayout: restorePullRequestScroll("pr-workspace-list"),
			}),
		},
	})

	/* Right: selected repository's PR list and filters. */
	selectedCandidate := state.selectedPullRequestCandidate()
	headingLabel := "Pull requests"
	if selectedCandidate != nil {
		headingLabel = pullRequestCandidateLabel(*selectedCandidate)
	}
	filtersDisabled := p.candidatesLoading || p.loading
	stateOptions := []gui.SelectOption{
		gui.NewSelectOption("Open", "open"), gui.NewSelectOption("Closed", "closed"),
		gui.NewSelectOption("Merged", "merged"), gui.NewSelectOption("All", "all"),
	}
	draftOptions := []gui.SelectOption{
		gui.NewSelectOption("All", "all"), gui.NewSelectOption("Draft", "draft"), gui.NewSelectOption("Ready", "ready"),
	}
	sortOptions := []gui.SelectOption{
		gui.NewSelectOption("Recently updated", "recentlyUpdated"),
		gui.NewSelectOption("Least recently updated", "leastRecentlyUpdated"),
		gui.NewSelectOption("Newest", "newest"), gui.NewSelectOption("Oldest", "oldest"),
	}
	filterBar := gui.Wrap(gui.ContainerCfg{
		ID: "pr-filters", Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(8), VAlign: gui.VAlignBottom,
		Content: []gui.View{
			pullRequestFilterSelect("pr-filter-state", "State", stateOptions, p.filters.State, filtersDisabled, func(value string, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).changePullRequestFilter(ctx.Window, "state", value)
			}),
			pullRequestAuthorFilter("pr-filter-author", "Author", p, filtersDisabled, w),
			pullRequestFilterSelect("pr-filter-draft", "Draft", draftOptions, p.filters.Draft, filtersDisabled, func(value string, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).changePullRequestFilter(ctx.Window, "draft", value)
			}),
			pullRequestFilterSelect("pr-filter-sort", "Sort", sortOptions, p.filters.Sort, filtersDisabled, func(value string, ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).changePullRequestFilter(ctx.Window, "sort", value)
			}),
			gui.Button(gui.ButtonCfg{
				ID: "pr-refresh", Label: "Refresh pull requests", Padding: gui.NewPadding(3, 8, 3, 8),
				Disabled: p.candidatesLoading || p.loading || selectedCandidate == nil, Loading: p.loading && selectedCandidate != nil,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).refreshPullRequests(ctx.Window)
					ctx.Consume()
				},
			}),
		},
	})
	var statusViews []gui.View
	if p.loading {
		statusViews = append(statusViews, gui.Text(gui.TextCfg{ID: "pr-loading", Text: "Loading pull requests…", TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	if p.err != nil {
		statusViews = append(statusViews, gui.Text(gui.TextCfg{ID: "pr-error", Text: p.err.Error(), TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	} else if p.searchLimitReached {
		statusViews = append(statusViews, gui.Text(gui.TextCfg{
			ID: "pr-search-limit", TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit,
			Text: "GitHub search is limited to 1,000 results. Narrow the filters to see more.",
		}))
	}
	var rowViews []gui.View
	if !p.loading && p.err == nil && len(p.rows) == 0 && !p.candidatesLoading {
		message := "Choose a Workspace to browse pull requests."
		if selectedCandidate != nil {
			message = "No pull requests match these filters."
		}
		rowViews = append(rowViews, gui.Text(gui.TextCfg{ID: "pr-empty", Text: message, TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	rowsDisabled := p.loading || p.stale
	for _, item := range p.rows {
		row := item
		author := row.authorLogin()
		if author == "" {
			author = "Unknown"
		}
		metaParts := []string{fmt.Sprintf("#%d", row.Number)}
		if contextName := row.baseRepositoryName(); contextName != "" {
			metaParts = append(metaParts, contextName)
		}
		metaParts = append(metaParts, "by "+author, row.State)
		if row.IsDraft {
			metaParts = append(metaParts, "Draft")
		}
		meta := strings.Join(metaParts, " · ")
		rowViews = append(rowViews, gui.Button(gui.ButtonCfg{
			ID:      stableWidgetID("pr-row", fmt.Sprintf("%d", row.Number)),
			A11YCfg: gui.A11YCfg{A11YLabel: fmt.Sprintf("Review pull request #%d %s", row.Number, row.Title)},
			Content: []gui.View{gui.Column(gui.ContainerCfg{
				Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(1),
				Content: []gui.View{
					gui.Text(gui.TextCfg{Text: row.Title, TextStyle: theme.TextStyleBody.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
					gui.Text(gui.TextCfg{Text: meta, TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true}),
				},
			})},
			Variant: gui.ButtonGhost, Sizing: gui.FillFit, Padding: gui.NewPadding(4, 6, 4, 6),
			SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
			Disabled: rowsDisabled,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).openPullRequestReview(ctx.Window, row)
				ctx.Consume()
			},
		}))
	}
	if p.hasMore {
		rowViews = append(rowViews, gui.Button(gui.ButtonCfg{
			ID: "pr-load-more", Label: "Load more", Padding: gui.NewPadding(3, 8, 3, 8),
			Disabled: p.loading || p.stale, Loading: p.loading && len(p.rows) > 0,
			OnClick: func(ctx gui.EventCtx) {
				gui.State[appState](ctx.Window).loadMorePullRequests(ctx.Window)
				ctx.Consume()
			},
		}))
	}
	rightPane := gui.Column(gui.ContainerCfg{
		ID: "pr-list-pane", Sizing: gui.FillFill, Padding: gui.NewPadding(6, 10, 6, 10),
		Spacing: gui.SpacingPx(8),
		Content: []gui.View{
			gui.Text(gui.TextCfg{ID: "pr-list-heading", Text: headingLabel, TextStyle: theme.TextStyleBody.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			filterBar,
			gui.Column(gui.ContainerCfg{ID: "pr-status", Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(2), Content: statusViews}),
			gui.Column(gui.ContainerCfg{
				ID: "pr-list", Sizing: gui.FillFill, Scrollable: true, ScrollMode: gui.ScrollVerticalOnly,
				Padding: gui.NoPadding, Spacing: gui.SpacingPx(2), Content: rowViews,
				AmendLayout: restorePullRequestScroll("pr-list"),
			}),
		},
	})
	return pageLayout("Browse", []string{"Pull requests"}, gui.Row(gui.ContainerCfg{
		ID: "pr-browser", Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Content: []gui.View{leftPane, rightPane},
	}))
}

func pullRequestLayerSummary(file reviewFile) string {
	if len(file.Layers) == 0 {
		return reviewLayerLabel(layerOtherChanges)
	}
	labels := make([]string, 0, len(file.Layers))
	for _, layer := range file.Layers {
		labels = append(labels, reviewLayerLabel(layer))
	}
	return strings.Join(labels, " · ")
}

func pullRequestReviewFileView(state *appState, file reviewFile, selected bool) gui.View {
	theme := gui.CurrentTheme()
	accessState := gui.AccessState(0)
	if selected {
		accessState = gui.AccessStateSelected
	}
	return gui.Button(gui.ButtonCfg{
		ID: stableWidgetID("pr-review-file", file.Path), A11YState: accessState,
		A11YCfg: gui.A11YCfg{A11YLabel: "Open " + file.Path + " in pull request review"},
		Content: []gui.View{gui.Column(gui.ContainerCfg{
			Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(1),
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: file.Path, TextStyle: theme.TextStyleBodySmall.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
				gui.Text(gui.TextCfg{Text: pullRequestLayerSummary(file), TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true}),
			},
		})},
		Variant: gui.ButtonGhost, Sizing: gui.FillFit, Padding: gui.NewPadding(3, 6, 3, 6),
		SizeBorder: gui.NoBorder, Radius: gui.RadiusPx(2), HAlign: gui.Some(gui.HAlignStart),
		OnClick: func(ctx gui.EventCtx) {
			gui.State[appState](ctx.Window).pullRequests.review.selectedFile = file.Path
			ctx.Window.InvalidateLayout()
			ctx.Consume()
		},
	})
}

func pullRequestReviewPage(w *gui.Window, state *appState) gui.View {
	p := &state.pullRequests
	r := &p.review
	theme := gui.CurrentTheme()
	small := theme.TextStyleBodySmall
	title := fmt.Sprintf("#%d %s", r.pr.Number, r.pr.Title)
	header := gui.Row(gui.ContainerCfg{
		ID: "pr-review-heading", Sizing: gui.FillFit, Padding: gui.NewPadding(4, 0, 4, 0),
		Spacing: gui.SpacingPx(8), VAlign: gui.VAlignMiddle,
		Content: []gui.View{
			gui.Button(gui.ButtonCfg{
				ID: "pr-review-back", Label: "Back to pull requests", Padding: gui.NewPadding(3, 8, 3, 8),
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).backToPullRequests(ctx.Window)
					ctx.Consume()
				},
			}),
			gui.Text(gui.TextCfg{ID: "pr-review-title", Text: title, TextStyle: theme.TextStyleBody.Bold(), Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true}),
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding}),
			gui.Button(gui.ButtonCfg{
				ID: "pr-review-refresh", Label: "Refresh changes", Padding: gui.NewPadding(3, 8, 3, 8),
				Disabled: r.loading || r.refreshing, Loading: r.refreshing,
				OnClick: func(ctx gui.EventCtx) {
					gui.State[appState](ctx.Window).refreshPullRequestReview(ctx.Window)
					ctx.Consume()
				},
			}),
		},
	})
	var notices []gui.View
	if r.loading {
		notices = append(notices, gui.Text(gui.TextCfg{ID: "pr-review-loading", Text: "Loading pull request changes…", TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	if r.refreshing {
		notices = append(notices, gui.Text(gui.TextCfg{ID: "pr-review-refreshing", Text: "Refreshing verified pull request changes…", TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	if r.err != nil {
		notices = append(notices, gui.Text(gui.TextCfg{ID: "pr-review-error", Text: r.err.Error(), TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	}
	var body gui.View = gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NoPadding})
	if r.repo != nil {
		repo := r.repo
		compare := "Compare with: " + r.pr.BaseRefOid
		if r.pr.BaseRefName != "" {
			compare = "Compare with: " + r.pr.BaseRefName + " (" + shortCommitID(r.pr.BaseRefOid) + ")"
		}
		if repo.MergeBase != nil && *repo.MergeBase != "" {
			compare += " · merge base " + shortCommitID(*repo.MergeBase)
		}
		summary := fmt.Sprintf("%s · %d %s changed · %s", repo.Name, len(repo.Files), plural(len(repo.Files), "file", "files"), compare)
		summaryView := gui.Text(gui.TextCfg{ID: "pr-review-summary", Text: summary, TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true})
		if repo.ComparisonError != nil && *repo.ComparisonError != "" {
			summaryView = gui.Column(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(2), Content: []gui.View{
				summaryView,
				gui.Text(gui.TextCfg{ID: "pr-review-comparison-warning", Text: *repo.ComparisonError, TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit}),
			}})
		}
		var fileButtons []gui.View
		for _, file := range repo.Files {
			fileButtons = append(fileButtons, pullRequestReviewFileView(state, file, file.Path == r.selectedFile))
		}
		if len(repo.Files) == 0 {
			fileButtons = append(fileButtons, gui.Text(gui.TextCfg{ID: "pr-review-files-empty", Text: "No changed files.", TextStyle: small, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
		}
		navigator := gui.Column(gui.ContainerCfg{
			ID: "pr-review-navigator", Width: 320, Sizing: gui.FixedFill,
			Padding: gui.NewPadding(4, 8, 4, 8), Spacing: gui.SpacingPx(6),
			Color: theme.ColorPanel, ColorBorder: theme.ColorBorder, SizeBorder: gui.BorderPx(1),
			Content: []gui.View{
				gui.Text(gui.TextCfg{Text: "Changed files", TextStyle: theme.TextStyleBody.Bold(), Sizing: gui.FitFit}),
				gui.Column(gui.ContainerCfg{ID: "pr-review-file-list", Sizing: gui.FillFill, Scrollable: true, ScrollMode: gui.ScrollVerticalOnly, Padding: gui.NoPadding, Spacing: gui.SpacingPx(1), Content: fileButtons}),
			},
		})
		diffPane := pullRequestReviewDiffPane(repo, r.selectedFile)
		body = gui.Column(gui.ContainerCfg{
			ID: "pr-review-body", Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6),
			Content: []gui.View{
				summaryView,
				gui.Row(gui.ContainerCfg{ID: "pr-review-columns", Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Content: []gui.View{navigator, diffPane}}),
			},
		})
	}
	content := gui.Column(gui.ContainerCfg{
		ID: "pr-review-page", Sizing: gui.FillFill, Padding: gui.NewPadding(4, 8, 4, 8), Spacing: gui.SpacingPx(6),
		Content: append([]gui.View{header}, append(notices, body)...),
	})
	return pageLayout("Pull request review", []string{"Pull requests"}, content)
}

func shortCommitID(id string) string {
	if len(id) > 8 {
		return id[:8]
	}
	return id
}

func pullRequestReviewDiffPane(repo *reviewRepository, selectedPath string) gui.View {
	theme := gui.CurrentTheme()
	var selected *reviewFile
	for index := range repo.Files {
		if repo.Files[index].Path == selectedPath {
			selected = &repo.Files[index]
			break
		}
	}
	if selected == nil {
		return gui.Column(gui.ContainerCfg{
			ID: "pr-review-diff", Sizing: gui.FillFill, Scrollable: true, Padding: gui.NewPadding(8, 12, 8, 12),
			Content: []gui.View{gui.Text(gui.TextCfg{ID: "pr-review-select-file", Text: "Select a changed file.", TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit})},
		})
	}
	file := *selected
	content := []gui.View{reviewStatusBadge(file.Status), gui.Text(gui.TextCfg{
		ID: "pr-review-file-path", Text: file.Path, TextStyle: theme.TextStyleBody.Bold(),
		Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true,
	})}
	header := gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Padding: gui.NewPadding(4, 10, 6, 10), Spacing: gui.SpacingPx(2),
		Content: []gui.View{
			gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(6), VAlign: gui.VAlignMiddle, Content: content}),
			gui.Text(gui.TextCfg{ID: "pr-review-file-detail", Text: "Read-only pull request diff · " + pullRequestLayerSummary(file), TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit, Focusable: true, FocusSkip: true}),
		},
	})
	var diffViews []gui.View
	if file.DiffError != nil && *file.DiffError != "" {
		diffViews = append(diffViews, gui.Text(gui.TextCfg{ID: "pr-review-diff-error", Text: *file.DiffError, TextStyle: theme.TextStyleError, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	} else if file.Diff == nil {
		diffViews = append(diffViews, gui.Text(gui.TextCfg{ID: "pr-review-no-diff", Text: "No text diff is available for this file.", TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
	} else {
		entry := parseReviewDiffEntry(*file.Diff)
		if len(entry.hunks) == 0 {
			diffViews = append(diffViews, gui.Text(gui.TextCfg{ID: "pr-review-empty-diff", Text: "No text changes in this file.", TextStyle: theme.TextStyleBodySmall, Mode: gui.TextModeWrap, Sizing: gui.FillFit}))
		}
		stats := gui.Text(gui.TextCfg{
			ID: "pr-review-diff-stats", TextStyle: theme.TextStyleBodySmall, Sizing: gui.FitFit,
			Text: fmt.Sprintf("+%d −%d", entry.additions, entry.deletions),
		})
		diffViews = append(diffViews, gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NewPadding(2, 10, 4, 10), Content: []gui.View{stats}}))
		for _, hunk := range entry.hunks {
			diffViews = append(diffViews, renderReviewHunkRow(hunk.header))
			for _, line := range hunk.lines {
				diffViews = append(diffViews, renderUnifiedLineRow(line))
			}
		}
	}
	return gui.Column(gui.ContainerCfg{
		ID: "pr-review-diff", Sizing: gui.FillFill, Scrollable: true, ScrollMode: gui.ScrollVerticalOnly,
		Padding: gui.NoPadding, Spacing: gui.SpacingPx(0), Color: gui.RGB(255, 255, 255),
		Content: append([]gui.View{header, gui.Separator(gui.SeparatorCfg{Inset: gui.NoPadding})}, diffViews...),
	})
}
