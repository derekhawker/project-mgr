package prtools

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
	"github.com/derekhawker/project-mgr/project-manager-go/internal/repotools"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
)

const (
	WorktreesDirectoryName = "pull-request-worktrees"
	WorktreeLockName       = "provision.lock"
	WorktreeOwnershipName  = "owner.json"
	OwnershipFileLimit     = 4096
)

type WorktreeOwnership struct {
	CommonDir  string `json:"common_dir"`
	Repository string `json:"repository"`
	Number     uint64 `json:"number"`
	Head       string `json:"head"`
}

type WorktreePaths struct {
	PrDir    string
	HeadDir  string
	Checkout string
	Lock     string
	Marker   string
}

func ValidRepositoryID(repositoryID string) bool {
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

func ValidPathComponent(value string) bool {
	return value != "" && value != "." && value != ".." && !strings.ContainsAny(value, `/\`) && filepath.Base(value) == value
}

// CanonicalAppData resolves the existing application-data directory.
// Provisioning refuses to create paths through symbolic links beneath it.
func CanonicalAppData(appData string) (string, error) {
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

func ResolveWorktreePaths(appData, repositoryID string, number uint64, head string) (WorktreePaths, error) {
	head = strings.ToLower(head)
	if strings.TrimSpace(appData) == "" {
		return WorktreePaths{}, errors.New("Application data directory is unavailable.")
	}
	if !ValidRepositoryID(repositoryID) {
		return WorktreePaths{}, errors.New("Invalid repository identifier for pull request tooling.")
	}
	if number == 0 {
		return WorktreePaths{}, errors.New("Invalid pull request number.")
	}
	if !ValidCommitID(head) {
		return WorktreePaths{}, errors.New("Invalid pull request commit ID.")
	}
	prDir := filepath.Join(appData, WorktreesDirectoryName, repositoryID, "pr-"+strconv.FormatUint(number, 10))
	headDir := filepath.Join(prDir, "head-"+head)
	return WorktreePaths{
		PrDir:    prDir,
		HeadDir:  headDir,
		Checkout: filepath.Join(headDir, "checkout"),
		Lock:     filepath.Join(prDir, WorktreeLockName),
		Marker:   filepath.Join(headDir, WorktreeOwnershipName),
	}, nil
}

// EnsureSafeDirectories walks and creates the named directory chain
// beneath appData. Existing components must be real directories, not symlinks.
func EnsureSafeDirectories(appData string, components ...string) (string, error) {
	current := appData
	for _, component := range components {
		if !ValidPathComponent(component) {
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

func CanonicalRepository(repositoryName string) (string, bool) {
	normalized := ticketfiles.NormalizeGitHubOrigin("https://github.com/" + repositoryName)
	if normalized == "" {
		return "", false
	}
	return strings.TrimPrefix(normalized, "https://github.com/"), true
}

func CanonicalSourceRoot(root string) (string, error) {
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
	output, err := RunGitInspect(resolved, 20*time.Second, 4096, "rev-parse", "--show-toplevel")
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

func GitCommonDir(directory string) (string, error) {
	output, err := RunGitInspect(directory, 20*time.Second, 4096, "rev-parse", "--git-common-dir")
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

// VerifyToolHead re-checks GitHub for the displayed head before any
// checkout is provisioned or a tool is launched.
func VerifyToolHead(runner GHRunner, repositoryName string, number uint64, expectedHead string) error {
	repository, ok := CanonicalRepository(repositoryName)
	if !ok {
		return errors.New("Invalid GitHub repository.")
	}
	if number == 0 || !ValidCommitID(expectedHead) {
		return errors.New("Invalid pull request identity.")
	}
	_, head, err := FetchGitHubPullRequestCommits(runner, repository, number)
	if err != nil {
		return err
	}
	if !strings.EqualFold(head, expectedHead) {
		return errors.New("The pull request head changed. Return to the pull request list, refresh it, and reopen the pull request.")
	}
	return nil
}

func VerifySourceOrigin(root, repository string) error {
	output, err := RunGitInspect(root, 20*time.Second, 4096, "remote", "get-url", "origin")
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

// EnsureToolCheckout verifies the current GitHub head, ensures the
// exact pinned commit is present in the source repository, and lazily creates
// or reuses only a verified application-owned detached worktree.
func EnsureToolCheckout(appData, root, repositoryID, repositoryName string, number uint64, expectedHead string, runner GHRunner) (string, error) {
	expectedHead = strings.ToLower(expectedHead)
	repository, ok := CanonicalRepository(repositoryName)
	if !ok {
		return "", errors.New("Invalid GitHub repository.")
	}
	if err := VerifyToolHead(runner, repository, number, expectedHead); err != nil {
		return "", err
	}
	canonicalRoot, err := CanonicalSourceRoot(root)
	if err != nil {
		return "", err
	}
	if err := EnsurePullRequestCommit(canonicalRoot, number, expectedHead, fmt.Sprintf("refs/pull/%d/head", number)); err != nil {
		return "", err
	}
	return EnsureWorktree(appData, canonicalRoot, repositoryID, repository, number, expectedHead)
}

func EnsureWorktree(appData, root, repositoryID, repositoryName string, number uint64, head string) (string, error) {
	head = strings.ToLower(head)
	if !ValidCommitID(head) {
		return "", errors.New("Invalid pull request commit ID.")
	}
	repository, ok := CanonicalRepository(repositoryName)
	if !ok {
		return "", errors.New("Invalid GitHub repository.")
	}
	canonicalRoot, err := CanonicalSourceRoot(root)
	if err != nil {
		return "", err
	}
	if _, err := RunGitInspect(canonicalRoot, 20*time.Second, 4096, "cat-file", "-e", head+"^{commit}"); err != nil {
		return "", errors.New("Pull request commit is unavailable in the repository.")
	}
	if err := VerifySourceOrigin(canonicalRoot, repository); err != nil {
		return "", err
	}
	commonDir, err := GitCommonDir(canonicalRoot)
	if err != nil {
		return "", err
	}
	canonicalAppData, err := CanonicalAppData(appData)
	if err != nil {
		return "", err
	}
	paths, err := ResolveWorktreePaths(canonicalAppData, repositoryID, number, head)
	if err != nil {
		return "", err
	}
	registeredRoots, err := RegisteredWorktreeRoots(canonicalRoot)
	if err != nil {
		return "", err
	}
	for _, registeredRoot := range registeredRoots {
		if app.PathWithin(canonicalAppData, registeredRoot) {
			return "", errors.New("Managed pull request worktrees must live outside existing checkouts.")
		}
	}
	prDirName := "pr-" + strconv.FormatUint(number, 10)
	if _, err := EnsureSafeDirectories(canonicalAppData, WorktreesDirectoryName, repositoryID, prDirName); err != nil {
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
			if err := VerifyWorktree(canonicalRoot, paths, commonDir, repository, number, head); err != nil {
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
	if _, err := RunGit(canonicalRoot, 60*time.Second, 1024*1024, "worktree", "add", "--detach", paths.Checkout, head); err != nil {
		return "", fmt.Errorf("Could not create the pull request checkout: %v", err)
	}
	if err := VerifyCheckoutGitState(canonicalRoot, paths.Checkout, commonDir, repository, head, true); err != nil {
		return "", err
	}
	ownership := WorktreeOwnership{
		CommonDir: commonDir, Repository: repository, Number: number, Head: head,
	}
	if err := WriteWorktreeOwnership(paths.Marker, ownership); err != nil {
		return "", err
	}
	return paths.Checkout, nil
}

func VerifyWorktree(root string, paths WorktreePaths, commonDir, repository string, number uint64, head string) error {
	ownership, err := ReadWorktreeOwnership(paths.Marker)
	if err != nil {
		return errors.New("Pull request checkout is not owned by this application.")
	}
	expected := WorktreeOwnership{
		CommonDir: commonDir, Repository: repository, Number: number, Head: head,
	}
	if ownership != expected {
		return errors.New("Pull request checkout ownership does not match this pull request.")
	}
	return VerifyCheckoutGitState(root, paths.Checkout, commonDir, repository, head, false)
}

func VerifyCheckoutGitState(root, checkout, commonDir, repository, head string, requireClean bool) error {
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
	actualCommon, err := GitCommonDir(checkout)
	if err != nil || filepath.Clean(actualCommon) != filepath.Clean(commonDir) {
		return errors.New("Pull request checkout belongs to a different Git repository.")
	}
	originOut, err := RunGitInspect(checkout, 20*time.Second, 4096, "remote", "get-url", "origin")
	if err != nil {
		return errors.New("Pull request checkout has no verified GitHub origin.")
	}
	origin := ticketfiles.NormalizeGitHubOrigin(strings.TrimSpace(string(originOut)))
	expectedOrigin := ticketfiles.NormalizeGitHubOrigin("https://github.com/" + repository)
	if origin == "" || origin != expectedOrigin {
		return errors.New("Pull request checkout origin does not match the repository.")
	}
	headOut, err := RunGitInspect(checkout, 20*time.Second, 4096, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil || !strings.EqualFold(strings.TrimSpace(string(headOut)), head) {
		return errors.New("Pull request checkout HEAD does not match the pinned pull request head.")
	}
	branchOut, err := RunGitInspect(checkout, 20*time.Second, 4096, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil || strings.TrimSpace(string(branchOut)) != "HEAD" {
		return errors.New("Pull request checkout must be detached.")
	}
	gitDirOut, err := RunGitInspect(checkout, 20*time.Second, 4096, "rev-parse", "--absolute-git-dir")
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
		statusOut, err := RunGitInspect(checkout, 30*time.Second, 1024*1024, "status", "--porcelain=v1", "--untracked-files=normal")
		if err != nil {
			return errors.New("Could not verify pull request checkout status.")
		}
		if len(statusOut) != 0 {
			return errors.New("Pull request checkout contains local changes.")
		}
	}
	registered, err := WorktreeRegistered(root, checkout)
	if err != nil || !registered {
		return errors.New("Pull request checkout is not a registered Git worktree.")
	}
	return nil
}

func RegisteredWorktreeRoots(root string) ([]string, error) {
	output, err := RunGitInspect(root, 30*time.Second, 1024*1024, "worktree", "list", "--porcelain", "-z")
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

func WorktreeRegistered(root, checkout string) (bool, error) {
	expected, err := filepath.EvalSymlinks(checkout)
	if err != nil {
		return false, err
	}
	expected, err = filepath.Abs(expected)
	if err != nil {
		return false, err
	}
	roots, err := RegisteredWorktreeRoots(root)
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

func ReadWorktreeOwnership(markerPath string) (WorktreeOwnership, error) {
	info, err := os.Lstat(markerPath)
	if err != nil {
		return WorktreeOwnership{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return WorktreeOwnership{}, errors.New("Pull request checkout ownership marker is invalid.")
	}
	if info.Size() <= 0 || info.Size() > OwnershipFileLimit {
		return WorktreeOwnership{}, errors.New("Pull request checkout ownership marker is invalid.")
	}
	file, err := os.OpenFile(markerPath, os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return WorktreeOwnership{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, OwnershipFileLimit+1))
	if err != nil || len(data) > OwnershipFileLimit {
		return WorktreeOwnership{}, errors.New("Pull request checkout ownership marker is invalid.")
	}
	var ownership WorktreeOwnership
	if err := json.Unmarshal(data, &ownership); err != nil {
		return WorktreeOwnership{}, errors.New("Pull request checkout ownership marker is invalid.")
	}
	return ownership, nil
}

func WriteWorktreeOwnership(markerPath string, ownership WorktreeOwnership) error {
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

var Lockfiles = []struct {
	name    string
	manager string
}{
	{name: "pnpm-lock.yaml", manager: "pnpm"},
	{name: "yarn.lock", manager: "yarn"},
	{name: "package-lock.json", manager: "npm"},
	{name: "npm-shrinkwrap.json", manager: "npm"},
}

type PackageManager struct {
	Manager    string
	InstallDir string
	Lockfile   string
}

func LockfileManager(name string) (string, bool) {
	for _, lockfile := range Lockfiles {
		if lockfile.name == name {
			return lockfile.manager, true
		}
	}
	return "", false
}

func CanonicalCheckout(checkout string) (string, error) {
	if strings.TrimSpace(checkout) == "" {
		return "", errors.New("Pull request checkout is unavailable.")
	}
	resolved, err := filepath.EvalSymlinks(checkout)
	if err != nil {
		return "", errors.New("Pull request checkout is unavailable.")
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return "", errors.New("Pull request checkout is unavailable.")
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.IsDir() {
		return "", errors.New("Pull request checkout is unavailable.")
	}
	return resolved, nil
}

// DetectPackageManager finds the supported pnpm/yarn/npm lockfile
// for a package directory, walking up to the checkout root. It never reads
// lockfiles outside the checkout, rejects symlinks and non-regular lockfiles,
// and fails closed when a directory contains multiple lockfiles.
func DetectPackageManager(checkout, packageDirectory string) (PackageManager, error) {
	root, err := CanonicalCheckout(checkout)
	if err != nil {
		return PackageManager{}, err
	}
	if packageDirectory == "" {
		packageDirectory = root
	}
	if !filepath.IsAbs(packageDirectory) {
		return PackageManager{}, errors.New("Pull request tool directory must be absolute.")
	}
	resolved, err := filepath.EvalSymlinks(packageDirectory)
	if err != nil {
		return PackageManager{}, errors.New("Pull request tool directory is unavailable.")
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil || !app.PathWithin(resolved, root) {
		return PackageManager{}, errors.New("Pull request tool directory must be inside the checkout.")
	}
	if info, err := os.Stat(resolved); err != nil || !info.IsDir() {
		return PackageManager{}, errors.New("Pull request tool directory is unavailable.")
	}
	for current := resolved; ; {
		var found []struct {
			name    string
			manager string
			path    string
		}
		for _, lockfile := range Lockfiles {
			lockPath := filepath.Join(current, lockfile.name)
			info, err := os.Lstat(lockPath)
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return PackageManager{}, fmt.Errorf("Could not inspect package manager lockfile %s.", lockPath)
			}
			if info.Mode()&os.ModeSymlink != 0 {
				return PackageManager{}, fmt.Errorf("Package manager lockfile %s must not be a symbolic link.", lockPath)
			}
			if !info.Mode().IsRegular() {
				return PackageManager{}, fmt.Errorf("Package manager lockfile %s must be a regular file.", lockPath)
			}
			found = append(found, struct {
				name    string
				manager string
				path    string
			}{name: lockfile.name, manager: lockfile.manager, path: lockPath})
		}
		if len(found) > 1 {
			names := make([]string, 0, len(found))
			for _, item := range found {
				names = append(names, item.name)
			}
			return PackageManager{}, fmt.Errorf("Multiple package manager lockfiles were found in %s: %s. Remove or resolve them before running pull request tools.", current, strings.Join(names, ", "))
		}
		if len(found) == 1 {
			return PackageManager{Manager: found[0].manager, InstallDir: current, Lockfile: found[0].path}, nil
		}
		if filepath.Clean(current) == filepath.Clean(root) {
			break
		}
		parent := filepath.Dir(current)
		if parent == current || !app.PathWithin(parent, root) {
			break
		}
		current = parent
	}
	return PackageManager{Manager: "npm", InstallDir: resolved}, nil
}

func DependenciesMissing(installDirectory string) bool {
	modules, err := os.Lstat(filepath.Join(installDirectory, "node_modules"))
	return err != nil || modules.Mode()&os.ModeSymlink != 0 || !modules.IsDir()
}

// InstallState reports the root package manager and whether the
// verified managed checkout lacks root node_modules. Discovery never creates a
// checkout, so a missing managed checkout reports dependencies absent.
func InstallState(appData, repositoryID, repositoryName string, number uint64, head, commonDir, fallbackManager string) (string, bool, error) {
	manager := fallbackManager
	if manager == "" {
		manager = "npm"
	}
	repository, ok := CanonicalRepository(repositoryName)
	if !ok || commonDir == "" {
		return manager, true, nil
	}
	canonicalAppData, err := CanonicalAppData(appData)
	if err != nil {
		return manager, true, nil
	}
	paths, err := ResolveWorktreePaths(canonicalAppData, repositoryID, number, strings.ToLower(head))
	if err != nil {
		return manager, true, nil
	}
	ownership, err := ReadWorktreeOwnership(paths.Marker)
	if err != nil {
		return manager, true, nil
	}
	expected := WorktreeOwnership{
		CommonDir: commonDir, Repository: repository, Number: number, Head: strings.ToLower(head),
	}
	if ownership != expected {
		return manager, true, nil
	}
	info, err := os.Lstat(paths.Checkout)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return manager, true, nil
	}
	detected, err := DetectPackageManager(paths.Checkout, paths.Checkout)
	if err != nil {
		return "", false, err
	}
	return detected.Manager, DependenciesMissing(paths.Checkout), nil
}

func InstallNeeded(appData, repositoryID, repositoryName string, number uint64, head, commonDir string) bool {
	_, needed, _ := InstallState(appData, repositoryID, repositoryName, number, head, commonDir, "npm")
	return needed
}

// ToolLaunchSpec restricts PR tools to repository commands and maps
// the discovered command to an interactive argv launch. Package scripts also
// carry a lockfile-detected dependency install prerequisite when node_modules is
// missing in the lockfile's directory.
func ToolLaunchSpec(checkout, kind, directory, name string) (repotools.TermSpec, error) {
	switch kind {
	case "npm_install", "npm_script", "make_target":
	default:
		return repotools.TermSpec{}, errors.New("Unknown pull request tool.")
	}
	canonicalCheckout, target, err := repotools.ResolveToolTarget(checkout, directory)
	if err != nil {
		return repotools.TermSpec{}, err
	}
	switch kind {
	case "make_target":
		spec, err := repotools.LaunchSpec(canonicalCheckout, directory, kind, name)
		if err != nil {
			return repotools.TermSpec{}, err
		}
		if _, err := DetectPackageManager(canonicalCheckout, spec.Directory); err != nil {
			return repotools.TermSpec{}, err
		}
		spec.Checkout = canonicalCheckout
		spec.Interactive = true
		return spec, nil
	case "npm_install":
		if filepath.Clean(target) != filepath.Clean(canonicalCheckout) ||
			!repotools.FileExists(filepath.Join(target, "package.json")) {
			return repotools.TermSpec{}, errors.New("The selected pull request tool is no longer available.")
		}
		detected, err := DetectPackageManager(canonicalCheckout, target)
		if err != nil {
			return repotools.TermSpec{}, err
		}
		if !DependenciesMissing(detected.InstallDir) {
			return repotools.TermSpec{}, errors.New("The selected pull request tool is no longer available.")
		}
		executable, err := repotools.ResolveExecutable(detected.Manager)
		if err != nil {
			return repotools.TermSpec{}, err
		}
		return repotools.TermSpec{
			Label:       detected.Manager + " install",
			Executable:  executable,
			Args:        []string{"install"},
			Directory:   detected.InstallDir,
			Checkout:    canonicalCheckout,
			Interactive: true,
		}, nil
	case "npm_script":
		spec, err := repotools.LaunchSpec(canonicalCheckout, directory, kind, name)
		if err != nil {
			return repotools.TermSpec{}, err
		}
		detected, err := DetectPackageManager(canonicalCheckout, spec.Directory)
		if err != nil {
			return repotools.TermSpec{}, err
		}
		spec.Checkout = canonicalCheckout
		spec.Interactive = true
		if DependenciesMissing(detected.InstallDir) {
			executable, err := repotools.ResolveExecutable(detected.Manager)
			if err != nil {
				return repotools.TermSpec{}, err
			}
			spec.Install = &repotools.InstallSpec{Executable: executable, Directory: detected.InstallDir}
		}
		return spec, nil
	}
	return repotools.TermSpec{}, errors.New("Unknown pull request tool.")
}

// VerifyToolDefinitionClean ensures the selected tool executes the
// pinned head's package.json/Makefile definitions rather than local edits.
func VerifyToolDefinitionClean(checkout, kind, targetDirectory string) error {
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
			output, err := RunGitInspect(checkout, 20*time.Second, 4096, "ls-tree", "-z", "HEAD", "--", ":(literal)"+relativePath)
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
	output, err := RunGitInspect(checkout, 30*time.Second, 1024*1024, args...)
	if err != nil {
		return errors.New("Could not verify pull request tool definitions.")
	}
	if len(output) != 0 {
		return errors.New("The pull request checkout has local changes to its repository tool definitions.")
	}
	return nil
}

func ToolEntryLabel(entry repotools.Entry) string {
	if entry.Directory == "" || entry.Directory == "." {
		return entry.Name + " · repository root"
	}
	return entry.Name + " · " + entry.Directory + "/"
}
