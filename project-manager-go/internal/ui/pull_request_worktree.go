package ui

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	app "github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
)

const (
	pullRequestWorktreesDirectoryName = "pull-request-worktrees"
	pullRequestWorktreeLockName       = "provision.lock"
	pullRequestWorktreeOwnershipName  = "owner.json"
	pullRequestOwnershipFileLimit     = 4096
)

type pullRequestWorktreeOwnership struct {
	CommonDir  string `json:"common_dir"`
	Repository string `json:"repository"`
	Number     uint64 `json:"number"`
	Head       string `json:"head"`
}

type pullRequestWorktreePaths struct {
	PrDir    string
	HeadDir  string
	Checkout string
	Lock     string
	Marker   string
}

func validPullRequestRepositoryID(repositoryID string) bool {
	if repositoryID == "" || len(repositoryID) > 128 {
		return false
	}
	for _, r := range repositoryID {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
			return false
		}
	}
	return true
}

func validPullRequestPathComponent(value string) bool {
	return value != "" && value != "." && value != ".." && !strings.ContainsAny(value, `/\`) && filepath.Base(value) == value
}

// canonicalPullRequestAppData resolves the existing application-data directory.
// Provisioning refuses to create paths through symbolic links beneath it.
func canonicalPullRequestAppData(appData string) (string, error) {
	if strings.TrimSpace(appData) == "" {
		return "", errors.New("Application data directory is unavailable.")
	}
	absolute, err := filepath.Abs(appData)
	if err != nil {
		return "", errors.New("Application data directory is unavailable.")
	}
	resolved, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", errors.New("Application data directory is unavailable.")
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return "", errors.New("Application data directory is unavailable.")
	}
	return resolved, nil
}

func resolvePullRequestWorktreePaths(appData, repositoryID string, number uint64, head string) (pullRequestWorktreePaths, error) {
	head = strings.ToLower(head)
	if strings.TrimSpace(appData) == "" {
		return pullRequestWorktreePaths{}, errors.New("Application data directory is unavailable.")
	}
	if !validPullRequestRepositoryID(repositoryID) {
		return pullRequestWorktreePaths{}, errors.New("Invalid repository identifier for pull request tooling.")
	}
	if number == 0 {
		return pullRequestWorktreePaths{}, errors.New("Invalid pull request number.")
	}
	if !validPullRequestCommitID(head) {
		return pullRequestWorktreePaths{}, errors.New("Invalid pull request commit ID.")
	}
	prDir := filepath.Join(appData, pullRequestWorktreesDirectoryName, repositoryID, "pr-"+strconv.FormatUint(number, 10))
	headDir := filepath.Join(prDir, "head-"+head)
	return pullRequestWorktreePaths{
		PrDir:    prDir,
		HeadDir:  headDir,
		Checkout: filepath.Join(headDir, "checkout"),
		Lock:     filepath.Join(prDir, pullRequestWorktreeLockName),
		Marker:   filepath.Join(headDir, pullRequestWorktreeOwnershipName),
	}, nil
}

// ensureSafePullRequestDirectories walks and creates the named directory chain
// beneath appData. Existing components must be real directories, not symlinks.
func ensureSafePullRequestDirectories(appData string, components ...string) (string, error) {
	current := appData
	for _, component := range components {
		if !validPullRequestPathComponent(component) {
			return "", errors.New("Invalid pull request worktree path component.")
		}
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if os.IsNotExist(err) {
			if err := os.Mkdir(current, 0700); err != nil {
				// Another writer may have created it between Lstat and Mkdir;
				// inspect it below before using it.
				if !os.IsExist(err) {
					return "", errors.New("Could not create the pull request worktree directory.")
				}
				info, err = os.Lstat(current)
			} else {
				continue
			}
		}
		if err != nil {
			return "", errors.New("Could not inspect the pull request worktree directory.")
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("Pull request worktree path must not contain a symbolic link.")
		}
		if !info.IsDir() {
			return "", errors.New("Pull request worktree path is not a directory.")
		}
	}
	return current, nil
}

func canonicalPullRequestRepository(repositoryName string) (string, bool) {
	normalized := ticketfiles.NormalizeGitHubOrigin("https://github.com/" + repositoryName)
	if normalized == "" {
		return "", false
	}
	return strings.TrimPrefix(normalized, "https://github.com/"), true
}

func canonicalPullRequestSourceRoot(root string) (string, error) {
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", errors.New("Workspace repository is unavailable.")
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return "", errors.New("Workspace repository is unavailable.")
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return "", errors.New("Workspace repository is unavailable.")
	}
	output, err := runGitPRInspect(resolved, 20*time.Second, 4096, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", errors.New("Workspace repository is unavailable.")
	}
	reported, err := filepath.EvalSymlinks(strings.TrimSpace(string(output)))
	if err != nil {
		return "", errors.New("Workspace repository is unavailable.")
	}
	reported, err = filepath.Abs(reported)
	if err != nil || filepath.Clean(reported) != filepath.Clean(resolved) {
		return "", errors.New("Workspace repository is unavailable.")
	}
	return resolved, nil
}

func pullRequestGitCommonDir(directory string) (string, error) {
	output, err := runGitPRInspect(directory, 20*time.Second, 4096, "rev-parse", "--git-common-dir")
	if err != nil {
		return "", errors.New("Could not verify the Git common directory.")
	}
	value := strings.TrimSuffix(string(output), "\n")
	value = strings.TrimSuffix(value, "\r")
	if value == "" || strings.ContainsAny(value, "\r\n\x00") {
		return "", errors.New("Could not verify the Git common directory.")
	}
	if !filepath.IsAbs(value) {
		value = filepath.Join(directory, value)
	}
	resolved, err := filepath.EvalSymlinks(value)
	if err != nil {
		return "", errors.New("Could not verify the Git common directory.")
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return "", errors.New("Could not verify the Git common directory.")
	}
	return resolved, nil
}

// verifyPullRequestToolHead re-checks GitHub for the displayed head before any
// checkout is provisioned or a tool is launched.
func verifyPullRequestToolHead(runner ghRunner, repositoryName string, number uint64, expectedHead string) error {
	repository, ok := canonicalPullRequestRepository(repositoryName)
	if !ok {
		return errors.New("Invalid GitHub repository.")
	}
	if number == 0 || !validPullRequestCommitID(expectedHead) {
		return errors.New("Invalid pull request identity.")
	}
	_, head, err := fetchGitHubPullRequestCommits(runner, repository, number)
	if err != nil {
		return err
	}
	if !strings.EqualFold(head, expectedHead) {
		return errors.New("The pull request head changed. Return to the pull request list, refresh it, and reopen the pull request.")
	}
	return nil
}

func verifyPullRequestSourceOrigin(root, repository string) error {
	output, err := runGitPRInspect(root, 20*time.Second, 4096, "remote", "get-url", "origin")
	if err != nil {
		return errors.New("Workspace repository has no verified GitHub origin.")
	}
	origin := ticketfiles.NormalizeGitHubOrigin(strings.TrimSpace(string(output)))
	expected := ticketfiles.NormalizeGitHubOrigin("https://github.com/" + repository)
	if origin == "" || expected == "" || origin != expected {
		return errors.New("Workspace repository origin does not match the GitHub repository.")
	}
	return nil
}

// ensurePullRequestToolCheckout verifies the current GitHub head, ensures the
// exact pinned commit is present in the source repository, and lazily creates
// or reuses only a verified application-owned detached worktree.
func ensurePullRequestToolCheckout(appData, root, repositoryID, repositoryName string, number uint64, expectedHead string, runner ghRunner) (string, error) {
	expectedHead = strings.ToLower(expectedHead)
	repository, ok := canonicalPullRequestRepository(repositoryName)
	if !ok {
		return "", errors.New("Invalid GitHub repository.")
	}
	if err := verifyPullRequestToolHead(runner, repository, number, expectedHead); err != nil {
		return "", err
	}
	canonicalRoot, err := canonicalPullRequestSourceRoot(root)
	if err != nil {
		return "", err
	}
	if err := ensurePullRequestCommit(canonicalRoot, number, expectedHead, fmt.Sprintf("refs/pull/%d/head", number)); err != nil {
		return "", err
	}
	return ensurePullRequestWorktree(appData, canonicalRoot, repositoryID, repository, number, expectedHead)
}

func ensurePullRequestWorktree(appData, root, repositoryID, repositoryName string, number uint64, head string) (string, error) {
	head = strings.ToLower(head)
	if !validPullRequestCommitID(head) {
		return "", errors.New("Invalid pull request commit ID.")
	}
	repository, ok := canonicalPullRequestRepository(repositoryName)
	if !ok {
		return "", errors.New("Invalid GitHub repository.")
	}
	canonicalRoot, err := canonicalPullRequestSourceRoot(root)
	if err != nil {
		return "", err
	}
	if _, err := runGitPRInspect(canonicalRoot, 20*time.Second, 4096, "cat-file", "-e", head+"^{commit}"); err != nil {
		return "", errors.New("Pull request commit is unavailable in the repository.")
	}
	if err := verifyPullRequestSourceOrigin(canonicalRoot, repository); err != nil {
		return "", err
	}
	commonDir, err := pullRequestGitCommonDir(canonicalRoot)
	if err != nil {
		return "", err
	}
	canonicalAppData, err := canonicalPullRequestAppData(appData)
	if err != nil {
		return "", err
	}
	paths, err := resolvePullRequestWorktreePaths(canonicalAppData, repositoryID, number, head)
	if err != nil {
		return "", err
	}
	registeredRoots, err := pullRequestRegisteredWorktreeRoots(canonicalRoot)
	if err != nil {
		return "", err
	}
	for _, registeredRoot := range registeredRoots {
		if app.PathWithin(canonicalAppData, registeredRoot) {
			return "", errors.New("Managed pull request worktrees must live outside existing checkouts.")
		}
	}
	prDirName := "pr-" + strconv.FormatUint(number, 10)
	if _, err := ensureSafePullRequestDirectories(canonicalAppData, pullRequestWorktreesDirectoryName, repositoryID, prDirName); err != nil {
		return "", err
	}
	lockFile, err := os.OpenFile(paths.Lock, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		if os.IsExist(err) {
			return "", errors.New("Pull request checkout provisioning is already in progress or was interrupted; inspect its lock before retrying.")
		}
		return "", errors.New("Could not acquire the pull request checkout provisioning lock.")
	}
	_, _ = lockFile.WriteString(strconv.FormatUint(number, 10) + " " + time.Now().UTC().Format(time.RFC3339Nano) + "\n")
	_ = lockFile.Close()
	defer os.Remove(paths.Lock)

	info, err := os.Lstat(paths.HeadDir)
	switch {
	case err == nil:
		if info.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("Pull request checkout path must not be a symbolic link.")
		}
		if !info.IsDir() {
			return "", errors.New("Pull request checkout path is not a directory.")
		}
		_, markerErr := os.Lstat(paths.Marker)
		_, checkoutErr := os.Lstat(paths.Checkout)
		if markerErr != nil && !os.IsNotExist(markerErr) {
			return "", errors.New("Could not inspect the pull request checkout path.")
		}
		if checkoutErr != nil && !os.IsNotExist(checkoutErr) {
			return "", errors.New("Could not inspect the pull request checkout path.")
		}
		if markerErr == nil || checkoutErr == nil {
			if err := verifyPullRequestWorktree(canonicalRoot, paths, commonDir, repository, number, head); err != nil {
				return "", err
			}
			return paths.Checkout, nil
		}
		// An interrupted provisioning run may leave the app-created head
		// directory empty before `git worktree add` starts. Retry only when it
		// is empty and contains no ownership marker or checkout; any stray
		// state remains fail-closed and untouched.
		entries, readErr := os.ReadDir(paths.HeadDir)
		if readErr != nil {
			return "", errors.New("Could not inspect the pull request checkout path.")
		}
		if len(entries) != 0 {
			return "", errors.New("Pull request checkout is not owned by this application.")
		}
	case os.IsNotExist(err):
		if _, err := os.Lstat(paths.Checkout); err == nil {
			return "", errors.New("Pull request checkout path already exists and is not managed by this application.")
		} else if !os.IsNotExist(err) {
			return "", errors.New("Could not inspect the pull request checkout path.")
		}
		if err := os.Mkdir(paths.HeadDir, 0700); err != nil {
			return "", errors.New("Could not create the pull request checkout directory.")
		}
		info, err = os.Lstat(paths.HeadDir)
		if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return "", errors.New("Could not verify the pull request checkout directory.")
		}
	default:
		return "", errors.New("Could not inspect the pull request checkout path.")
	}
	if _, err := runGitPR(canonicalRoot, 60*time.Second, 1024*1024, "worktree", "add", "--detach", paths.Checkout, head); err != nil {
		return "", fmt.Errorf("Could not create the pull request checkout: %v", err)
	}
	if err := verifyPullRequestCheckoutGitState(canonicalRoot, paths.Checkout, commonDir, repository, head, true); err != nil {
		return "", err
	}
	ownership := pullRequestWorktreeOwnership{
		CommonDir: commonDir, Repository: repository, Number: number, Head: head,
	}
	if err := writePullRequestWorktreeOwnership(paths.Marker, ownership); err != nil {
		return "", err
	}
	return paths.Checkout, nil
}

func verifyPullRequestWorktree(root string, paths pullRequestWorktreePaths, commonDir, repository string, number uint64, head string) error {
	ownership, err := readPullRequestWorktreeOwnership(paths.Marker)
	if err != nil {
		return errors.New("Pull request checkout is not owned by this application.")
	}
	expected := pullRequestWorktreeOwnership{
		CommonDir: commonDir, Repository: repository, Number: number, Head: head,
	}
	if ownership != expected {
		return errors.New("Pull request checkout ownership does not match this pull request.")
	}
	return verifyPullRequestCheckoutGitState(root, paths.Checkout, commonDir, repository, head, false)
}

func verifyPullRequestCheckoutGitState(root, checkout, commonDir, repository, head string, requireClean bool) error {
	info, err := os.Lstat(checkout)
	if err != nil {
		return errors.New("Pull request checkout is incomplete.")
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return errors.New("Pull request checkout path must not be a symbolic link.")
	}
	if !info.IsDir() {
		return errors.New("Pull request checkout path is not a directory.")
	}
	resolved, err := filepath.EvalSymlinks(checkout)
	if err != nil {
		return errors.New("Could not resolve the pull request checkout path.")
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return errors.New("Could not resolve the pull request checkout path.")
	}
	expectedPath, err := filepath.Abs(checkout)
	if err != nil || filepath.Clean(resolved) != filepath.Clean(expectedPath) {
		return errors.New("Pull request checkout path is not canonical.")
	}
	actualCommon, err := pullRequestGitCommonDir(checkout)
	if err != nil || filepath.Clean(actualCommon) != filepath.Clean(commonDir) {
		return errors.New("Pull request checkout belongs to a different Git repository.")
	}
	originOut, err := runGitPRInspect(checkout, 20*time.Second, 4096, "remote", "get-url", "origin")
	if err != nil {
		return errors.New("Pull request checkout has no verified GitHub origin.")
	}
	origin := ticketfiles.NormalizeGitHubOrigin(strings.TrimSpace(string(originOut)))
	expectedOrigin := ticketfiles.NormalizeGitHubOrigin("https://github.com/" + repository)
	if origin == "" || origin != expectedOrigin {
		return errors.New("Pull request checkout origin does not match the repository.")
	}
	headOut, err := runGitPRInspect(checkout, 20*time.Second, 4096, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil || !strings.EqualFold(strings.TrimSpace(string(headOut)), head) {
		return errors.New("Pull request checkout HEAD does not match the pinned pull request head.")
	}
	branchOut, err := runGitPRInspect(checkout, 20*time.Second, 4096, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || strings.TrimSpace(string(branchOut)) != "HEAD" {
		return errors.New("Pull request checkout must be detached.")
	}
	gitDirOut, err := runGitPRInspect(checkout, 20*time.Second, 4096, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return errors.New("Could not verify pull request checkout Git directory.")
	}
	gitDir := strings.TrimSpace(string(gitDirOut))
	if !filepath.IsAbs(gitDir) {
		return errors.New("Could not verify pull request checkout Git directory.")
	}
	resolvedGitDir, err := filepath.EvalSymlinks(gitDir)
	if err != nil {
		return errors.New("Could not verify pull request checkout Git directory.")
	}
	resolvedGitDir, err = filepath.Abs(resolvedGitDir)
	if err != nil || !app.PathWithin(resolvedGitDir, commonDir) {
		return errors.New("Pull request checkout Git directory is outside its repository.")
	}
	for _, name := range []string{
		"index.lock", "HEAD.lock", "MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD",
		"rebase-apply", "rebase-merge", "sequencer", "locked",
	} {
		if _, statErr := os.Lstat(filepath.Join(resolvedGitDir, name)); statErr == nil {
			return errors.New("Pull request checkout is locked or has a Git operation in progress.")
		} else if !os.IsNotExist(statErr) {
			return errors.New("Could not verify pull request checkout Git state.")
		}
	}
	if requireClean {
		statusOut, err := runGitPRInspect(checkout, 30*time.Second, 1024*1024, "status", "--porcelain=v1", "--untracked-files=normal")
		if err != nil {
			return errors.New("Could not verify pull request checkout status.")
		}
		if len(statusOut) != 0 {
			return errors.New("Pull request checkout contains local changes.")
		}
	}
	registered, err := pullRequestWorktreeRegistered(root, checkout)
	if err != nil || !registered {
		return errors.New("Pull request checkout is not a registered Git worktree.")
	}
	return nil
}

func pullRequestRegisteredWorktreeRoots(root string) ([]string, error) {
	output, err := runGitPRInspect(root, 30*time.Second, 1024*1024, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return nil, errors.New("Could not verify registered Git worktrees.")
	}
	var roots []string
	for _, field := range bytes.Split(output, []byte{0}) {
		if !bytes.HasPrefix(field, []byte("worktree ")) {
			continue
		}
		registered := string(bytes.TrimPrefix(field, []byte("worktree ")))
		if registered == "" {
			continue
		}
		if !filepath.IsAbs(registered) {
			registered = filepath.Join(root, registered)
		}
		resolved, err := filepath.EvalSymlinks(registered)
		if err != nil {
			continue
		}
		resolved, err = filepath.Abs(resolved)
		if err == nil {
			roots = append(roots, filepath.Clean(resolved))
		}
	}
	return roots, nil
}

func pullRequestWorktreeRegistered(root, checkout string) (bool, error) {
	expected, err := filepath.EvalSymlinks(checkout)
	if err != nil {
		return false, err
	}
	expected, err = filepath.Abs(expected)
	if err != nil {
		return false, err
	}
	roots, err := pullRequestRegisteredWorktreeRoots(root)
	if err != nil {
		return false, err
	}
	for _, registered := range roots {
		if registered == filepath.Clean(expected) {
			return true, nil
		}
	}
	return false, nil
}

func readPullRequestWorktreeOwnership(markerPath string) (pullRequestWorktreeOwnership, error) {
	info, err := os.Lstat(markerPath)
	if err != nil {
		return pullRequestWorktreeOwnership{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return pullRequestWorktreeOwnership{}, errors.New("Pull request checkout ownership marker is invalid.")
	}
	if info.Size() <= 0 || info.Size() > pullRequestOwnershipFileLimit {
		return pullRequestWorktreeOwnership{}, errors.New("Pull request checkout ownership marker is invalid.")
	}
	file, err := os.OpenFile(markerPath, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return pullRequestWorktreeOwnership{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, pullRequestOwnershipFileLimit+1))
	if err != nil || len(data) > pullRequestOwnershipFileLimit {
		return pullRequestWorktreeOwnership{}, errors.New("Pull request checkout ownership marker is invalid.")
	}
	var ownership pullRequestWorktreeOwnership
	if err := json.Unmarshal(data, &ownership); err != nil {
		return pullRequestWorktreeOwnership{}, errors.New("Pull request checkout ownership marker is invalid.")
	}
	return ownership, nil
}

func writePullRequestWorktreeOwnership(markerPath string, ownership pullRequestWorktreeOwnership) error {
	if info, err := os.Lstat(markerPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return errors.New("Pull request checkout ownership marker is invalid.")
		}
		return errors.New("Pull request checkout ownership marker already exists.")
	} else if !os.IsNotExist(err) {
		return errors.New("Could not inspect the pull request checkout ownership marker.")
	}
	data, err := json.MarshalIndent(ownership, "", "  ")
	if err != nil {
		return errors.New("Could not write the pull request checkout ownership marker.")
	}
	data = append(data, '\n')
	temp, err := os.CreateTemp(filepath.Dir(markerPath), ".ownership-*.tmp")
	if err != nil {
		return errors.New("Could not write the pull request checkout ownership marker.")
	}
	tempPath := temp.Name()
	cleanup := true
	defer func() {
		_ = temp.Close()
		if cleanup {
			_ = os.Remove(tempPath)
		}
	}()
	if err := temp.Chmod(0600); err != nil {
		return errors.New("Could not write the pull request checkout ownership marker.")
	}
	if _, err := temp.Write(data); err != nil {
		return errors.New("Could not write the pull request checkout ownership marker.")
	}
	if err := temp.Close(); err != nil {
		return errors.New("Could not write the pull request checkout ownership marker.")
	}
	if err := os.Rename(tempPath, markerPath); err != nil {
		return errors.New("Could not install the pull request checkout ownership marker.")
	}
	cleanup = false
	return nil
}

// pullRequestInstallNeeded reports whether a root package.json exists on the
// pinned head and its managed checkout lacks root node_modules. Discovery never
// creates a checkout, so a missing managed checkout reports dependencies absent.
func pullRequestInstallNeeded(appData, repositoryID, repositoryName string, number uint64, head, commonDir string) bool {
	repository, ok := canonicalPullRequestRepository(repositoryName)
	if !ok || commonDir == "" {
		return true
	}
	canonicalAppData, err := canonicalPullRequestAppData(appData)
	if err != nil {
		return true
	}
	paths, err := resolvePullRequestWorktreePaths(canonicalAppData, repositoryID, number, strings.ToLower(head))
	if err != nil {
		return true
	}
	ownership, err := readPullRequestWorktreeOwnership(paths.Marker)
	if err != nil {
		return true
	}
	expected := pullRequestWorktreeOwnership{
		CommonDir: commonDir, Repository: repository, Number: number, Head: strings.ToLower(head),
	}
	if ownership != expected {
		return true
	}
	info, err := os.Lstat(paths.Checkout)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return true
	}
	modules, err := os.Lstat(filepath.Join(paths.Checkout, "node_modules"))
	return err != nil || modules.Mode()&os.ModeSymlink != 0 || !modules.IsDir()
}

// pullRequestToolLaunchSpec restricts PR tools to repository commands and maps
// the discovered command to argv without adding shell or OS handoff surfaces.
func pullRequestToolLaunchSpec(checkout, kind, directory, name string) (toolTermSpec, error) {
	switch kind {
	case "npm_install", "npm_script", "make_target":
	default:
		return toolTermSpec{}, errors.New("Unknown pull request tool.")
	}
	return repoLaunchSpec(checkout, directory, kind, name)
}

// verifyPullRequestToolDefinitionClean ensures the selected tool executes the
// pinned head's package.json/Makefile definitions rather than local edits.
func verifyPullRequestToolDefinitionClean(checkout, kind, targetDirectory string) error {
	if checkout == "" || targetDirectory == "" {
		return errors.New("Pull request checkout is unavailable.")
	}
	relative, err := filepath.Rel(checkout, targetDirectory)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return errors.New("Pull request tool source directory must be inside the checkout.")
	}
	var names []string
	switch kind {
	case "npm_install", "npm_script":
		names = []string{"package.json"}
	case "make_target":
		makeNames := []string{"GNUmakefile", "makefile", "Makefile"}
		chosen := -1
		for index, name := range makeNames {
			relativePath := name
			if relative != "." {
				relativePath = filepath.ToSlash(filepath.Join(relative, name))
			}
			output, err := runGitPRInspect(checkout, 20*time.Second, 4096, "ls-tree", "-z", "HEAD", "--", ":(literal)"+relativePath)
			if err == nil && len(output) > 0 {
				chosen = index
				break
			}
		}
		if chosen < 0 {
			return errors.New("The selected pull request tool is no longer available.")
		}
		names = makeNames[:chosen+1]
	default:
		return errors.New("Unknown pull request tool.")
	}
	args := []string{"status", "--porcelain=v1", "-z", "--untracked-files=all", "--ignored=matching", "--"}
	for _, name := range names {
		relativePath := name
		if relative != "." {
			relativePath = filepath.ToSlash(filepath.Join(relative, name))
		}
		args = append(args, ":(literal)"+relativePath)
	}
	output, err := runGitPRInspect(checkout, 30*time.Second, 1024*1024, args...)
	if err != nil {
		return errors.New("Could not verify pull request tool definitions.")
	}
	if len(output) != 0 {
		return errors.New("The pull request checkout has local changes to its repository tool definitions.")
	}
	return nil
}

func pullRequestToolEntryLabel(entry repoToolEntry) string {
	if entry.Directory == "" || entry.Directory == "." {
		return entry.Name + " · repository root"
	}
	return entry.Name + " · " + entry.Directory + "/"
}
