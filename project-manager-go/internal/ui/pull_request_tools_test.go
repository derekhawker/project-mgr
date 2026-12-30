package ui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/go-gui-org/go-gui/gui"
)

type fakeToolInvocation struct {
	Tag  string
	Dir  string
	Args []string
}

type fakeShellInvocation struct {
	Dir      string
	PID      string
	ChildPID string
	Args     []string
}

func canonicalTestPath(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		t.Fatalf("resolve test path %q: %v", path, err)
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		t.Fatalf("make test path %q absolute: %v", path, err)
	}
	return resolved
}

func writeFakePullRequestExecutable(t *testing.T, path, tag, logPath string, exitCode int) {
	t.Helper()
	script := fmt.Sprintf("#!/bin/sh\n{\n\tprintf 'TAG:%%s\\n' %q\n\tprintf 'DIR:%%s\\n' \"$PWD\"\n\tfor arg in \"$@\"; do printf 'ARG:%%s\\n' \"$arg\"; done\n} >> %q\nexit %d\n", tag, logPath, exitCode)
	featureWriteFile(t, path, script)
	if err := os.Chmod(path, 0755); err != nil {
		t.Fatal(err)
	}
}

func writeFakePullRequestShell(t *testing.T, path, logPath, tail string) {
	t.Helper()
	script := "#!/bin/sh\n{\n\tprintf 'SHELL_DIR:%s\\n' \"$PWD\"\n\tprintf 'SHELL_PID:%s\\n' \"$$\"\n\tfor arg in \"$@\"; do printf 'SHELL_ARG:%s\\n' \"$arg\"; done\n} >> " +
		fmt.Sprintf("%q", logPath) + "\n" + tail + "\n"
	featureWriteFile(t, path, script)
	if err := os.Chmod(path, 0755); err != nil {
		t.Fatal(err)
	}
}

func readFakeToolInvocations(t *testing.T, logPath string) []fakeToolInvocation {
	t.Helper()
	data, err := os.ReadFile(logPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var calls []fakeToolInvocation
	lines := strings.Split(string(data), "\n")
	if len(lines) > 0 && lines[len(lines)-1] != "" {
		// The fake process may still be appending its last line; ignore it
		// until the next poll sees the completed, newline-terminated line.
		lines = lines[:len(lines)-1]
	}
	for _, line := range lines {
		if line == "" {
			continue
		}
		switch {
		case strings.HasPrefix(line, "TAG:"):
			calls = append(calls, fakeToolInvocation{Tag: strings.TrimPrefix(line, "TAG:")})
		case strings.HasPrefix(line, "DIR:"):
			if len(calls) == 0 {
				t.Fatalf("fake tool log has DIR before TAG: %q", line)
			}
			calls[len(calls)-1].Dir = strings.TrimPrefix(line, "DIR:")
		case strings.HasPrefix(line, "ARG:"):
			if len(calls) == 0 {
				t.Fatalf("fake tool log has ARG before TAG: %q", line)
			}
			calls[len(calls)-1].Args = append(calls[len(calls)-1].Args, strings.TrimPrefix(line, "ARG:"))
		default:
			t.Fatalf("unexpected fake tool log line %q", line)
		}
	}
	return calls
}

func readFakeShellInvocations(t *testing.T, logPath string) []fakeShellInvocation {
	t.Helper()
	data, err := os.ReadFile(logPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var calls []fakeShellInvocation
	lines := strings.Split(string(data), "\n")
	if len(lines) > 0 && lines[len(lines)-1] != "" {
		lines = lines[:len(lines)-1]
	}
	for _, line := range lines {
		if line == "" {
			continue
		}
		switch {
		case strings.HasPrefix(line, "SHELL_DIR:"):
			calls = append(calls, fakeShellInvocation{Dir: strings.TrimPrefix(line, "SHELL_DIR:")})
		case strings.HasPrefix(line, "SHELL_PID:"):
			if len(calls) == 0 {
				t.Fatalf("fake shell log has PID before DIR: %q", line)
			}
			calls[len(calls)-1].PID = strings.TrimPrefix(line, "SHELL_PID:")
		case strings.HasPrefix(line, "SHELL_CHILD:"):
			if len(calls) == 0 {
				t.Fatalf("fake shell log has CHILD before DIR: %q", line)
			}
			calls[len(calls)-1].ChildPID = strings.TrimPrefix(line, "SHELL_CHILD:")
		case strings.HasPrefix(line, "SHELL_ARG:"):
			if len(calls) == 0 {
				t.Fatalf("fake shell log has ARG before DIR: %q", line)
			}
			calls[len(calls)-1].Args = append(calls[len(calls)-1].Args, strings.TrimPrefix(line, "SHELL_ARG:"))
		default:
			t.Fatalf("unexpected fake shell log line %q", line)
		}
	}
	return calls
}

func waitFakeProcessGone(t *testing.T, pid int, message string) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		err := syscall.Kill(pid, 0)
		if errors.Is(err, syscall.ESRCH) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s (pid %d still exists: %v)", message, pid, err)
		}
		time.Sleep(15 * time.Millisecond)
	}
}

func runInteractiveToolSpec(t *testing.T, spec toolTermSpec) {
	t.Helper()
	command, args, err := toolTerminalProcessLaunch(spec)
	if err != nil {
		t.Fatalf("build tool terminal launch: %v", err)
	}
	cmd := exec.Command(command, args...)
	cmd.Dir = spec.Directory
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("tool terminal wrapper failed: %v\n%s", err, out)
	}
}

func setupPullRequestToolLaunchCheckout(t *testing.T, files map[string]string) string {
	t.Helper()
	checkout := filepath.Join(t.TempDir(), "checkout")
	initFeatureGitRepo(t, checkout)
	for name, content := range files {
		featureWriteFile(t, filepath.Join(checkout, filepath.FromSlash(name)), content)
	}
	reviewTestGit(t, checkout, "add", "-A")
	reviewTestGit(t, checkout, "commit", "-m", "tools")
	return canonicalTestPath(t, checkout)
}

type pullRequestToolsFixture struct {
	appData string
	dbPath  string
	repo    string
	head    string
}

func setupPullRequestToolsFixture(t *testing.T) pullRequestToolsFixture {
	t.Helper()
	repo := filepath.Join(t.TempDir(), "repo")
	initFeatureGitRepo(t, repo)
	featureWriteFile(t, filepath.Join(repo, ".gitignore"), "node_modules/\n")
	featureWriteFile(t, filepath.Join(repo, "package.json"), `{"scripts":{"build":"echo build","test":"echo test"}}`)
	featureWriteFile(t, filepath.Join(repo, "Makefile"), "NAME := value\n.PHONY: lint\nbuild: lint\nlint:\n\techo lint\n")
	featureWriteFile(t, filepath.Join(repo, "web", "package.json"), `{"scripts":{"dev":"echo dev"}}`)
	featureWriteFile(t, filepath.Join(repo, "tools", "Makefile"), "check:\n\t@true\n")
	featureWriteFile(t, filepath.Join(repo, "gnu", "GNUmakefile"), "gnu:\n\t@true\n")
	reviewTestGit(t, repo, "add", "-A")
	reviewTestGit(t, repo, "commit", "-m", "initial")
	reviewTestGit(t, repo, "remote", "add", "origin", "https://github.com/acme/repo.git")
	head := strings.TrimSpace(featureGitOutput(t, repo, "rev-parse", "HEAD"))

	dbPath := featureDB(t)
	appData := filepath.Dir(dbPath)
	featureExec(t, dbPath, `INSERT INTO workspaces(id, name, slug, home_path, kind, status, created_at)
		VALUES ('w1', 'Workspace', 'w1', '', 'regular', 'active', 1)`)
	featureExec(t, dbPath, `INSERT INTO workspace_repositories(workspace_id, repository_id, checkout_path, verification_status, created_at)
		VALUES ('w1', 'r1', ?, 'verified', 1)`, repo)
	return pullRequestToolsFixture{appData: appData, dbPath: dbPath, repo: repo, head: head}
}

func pullRequestHeadRunner(head string, calls *[][]string) ghRunner {
	return func(args []string) ([]byte, error) {
		if calls != nil {
			*calls = append(*calls, append([]string(nil), args...))
		}
		return []byte(fmt.Sprintf(`{"base":{"sha":%q},"head":{"sha":%q}}`, strings.Repeat("1", 40), head)), nil
	}
}

func TestPullRequestToolDiscoveryReadsOnlyGitObjects(t *testing.T) {
	repo := filepath.Join(t.TempDir(), "repo")
	initFeatureGitRepo(t, repo)
	featureWriteFile(t, filepath.Join(repo, "package.json"), `{"scripts":{"test":"echo test","build":"echo build","bad":7}}`)
	featureWriteFile(t, filepath.Join(repo, "Makefile"), "NAME := value\n.PHONY: all\nall: build\ntest: build\nbuild:\n\techo build\n")
	featureWriteFile(t, filepath.Join(repo, "web", "package.json"), `{"scripts":{"web script":"echo web","dev":"echo dev"}}`)
	featureWriteFile(t, filepath.Join(repo, "web", "Makefile"), "serve:\n\t@true\n")
	featureWriteFile(t, filepath.Join(repo, "tools", "Makefile"), "lint:\n\t@true\n")
	featureWriteFile(t, filepath.Join(repo, "precedence", "GNUmakefile"), "gnu:\n\t@true\n")
	featureWriteFile(t, filepath.Join(repo, "precedence", "Makefile"), "ignored:\n\t@true\n")
	featureWriteFile(t, filepath.Join(repo, "broken", "package.json"), "{not json\n")
	featureWriteFile(t, filepath.Join(repo, "empty", "Makefile"), "not a make rule\n")

	depth12 := strings.Join([]string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l"}, "/")
	featureWriteFile(t, filepath.Join(repo, filepath.FromSlash(depth12), "package.json"), `{"scripts":{"deep12":"echo 12"}}`)
	featureWriteFile(t, filepath.Join(repo, filepath.FromSlash(depth12), "m", "package.json"), `{"scripts":{"deep13":"echo 13"}}`)
	featureWriteFile(t, filepath.Join(repo, ".hidden", "package.json"), `{"scripts":{"hidden":"echo hidden"}}`)
	featureWriteFile(t, filepath.Join(repo, "node_modules", "package.json"), `{"scripts":{"modules":"echo modules"}}`)
	featureWriteFile(t, filepath.Join(repo, "vendor", "package.json"), `{"scripts":{"vendor":"echo vendor"}}`)
	featureWriteFile(t, filepath.Join(repo, "bad\\dir", "package.json"), `{"scripts":{"bad":"echo bad"}}`)
	if err := os.MkdirAll(filepath.Join(repo, "linked"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../web/package.json", filepath.Join(repo, "linked", "package.json")); err != nil {
		t.Fatal(err)
	}
	reviewTestGit(t, repo, "add", "-A")
	reviewTestGit(t, repo, "commit", "-m", "tools")
	head := strings.TrimSpace(featureGitOutput(t, repo, "rev-parse", "HEAD"))

	// Uncommitted working-tree edits must never affect discovery: it reads the
	// pinned head commit's Git objects only.
	featureWriteFile(t, filepath.Join(repo, "package.json"), `{"scripts":{"working-tree-only":"echo no","build":"echo other"}}`)
	if err := os.Remove(filepath.Join(repo, "Makefile")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(repo, "web")); err != nil {
		t.Fatal(err)
	}
	featureWriteFile(t, filepath.Join(repo, "desktop", "package.json"), `{"scripts":{"untracked":"echo no"}}`)

	group, err := discoverPullRequestTools(repo, head)
	if err != nil {
		t.Fatalf("discover pull request tools: %v", err)
	}
	if !group.RootPackage {
		t.Fatal("root package.json was not detected")
	}
	if group.RootManager != "npm" {
		t.Fatalf("root package manager = %q, want npm fallback", group.RootManager)
	}
	wantPackage := []repoToolEntry{
		{Name: "bad", Directory: ""},
		{Name: "build", Directory: ""},
		{Name: "test", Directory: ""},
		{Name: "deep12", Directory: depth12},
		{Name: "dev", Directory: "web"},
		{Name: "web script", Directory: "web"},
	}
	if fmt.Sprintf("%#v", group.Package) != fmt.Sprintf("%#v", wantPackage) {
		t.Fatalf("package entries:\n got %#v\nwant %#v", group.Package, wantPackage)
	}
	wantMake := []repoToolEntry{
		{Name: "all", Directory: ""},
		{Name: "build", Directory: ""},
		{Name: "test", Directory: ""},
		{Name: "gnu", Directory: "precedence"},
		{Name: "lint", Directory: "tools"},
		{Name: "serve", Directory: "web"},
	}
	if fmt.Sprintf("%#v", group.Make) != fmt.Sprintf("%#v", wantMake) {
		t.Fatalf("make entries:\n got %#v\nwant %#v", group.Make, wantMake)
	}
	if _, err := discoverPullRequestTools(repo, strings.Repeat("0", 40)); err == nil {
		t.Fatal("missing commit must fail discovery")
	}
}

func TestPullRequestToolProvisioningReusesVerifiedCheckoutAndFailsClosed(t *testing.T) {
	f := setupPullRequestToolsFixture(t)
	canonicalAppData, err := filepath.EvalSymlinks(f.appData)
	if err != nil {
		t.Fatal(err)
	}
	var calls [][]string
	runner := pullRequestHeadRunner(f.head, &calls)

	checkout, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 42, f.head, runner)
	if err != nil {
		t.Fatalf("provision checkout: %v", err)
	}
	expectedCheckout := filepath.Join(canonicalAppData, "pull-request-worktrees", "r1", "pr-42", "head-"+f.head, "checkout")
	if filepath.Clean(checkout) != filepath.Clean(expectedCheckout) {
		t.Fatalf("checkout path = %q, want %q", checkout, expectedCheckout)
	}
	if len(calls) != 1 {
		t.Fatalf("head verify calls = %d, want 1", len(calls))
	}
	wantArgs := []string{"api", "--hostname", "github.com", "repos/acme/repo/pulls/42"}
	if fmt.Sprintf("%#v", calls[0]) != fmt.Sprintf("%#v", wantArgs) {
		t.Fatalf("head verify args = %#v, want %#v", calls[0], wantArgs)
	}
	if info, err := os.Stat(checkout); err != nil || !info.IsDir() {
		t.Fatalf("checkout directory missing: %v", err)
	}
	if got := strings.TrimSpace(featureGitOutput(t, checkout, "rev-parse", "HEAD")); got != f.head {
		t.Fatalf("checkout HEAD = %q, want %q", got, f.head)
	}
	if got := strings.TrimSpace(featureGitOutput(t, checkout, "rev-parse", "--abbrev-ref", "HEAD")); got != "HEAD" {
		t.Fatalf("checkout branch = %q, want detached HEAD", got)
	}
	if got := featureGitOutput(t, checkout, "status", "--porcelain=v1"); got != "" {
		t.Fatalf("new checkout is dirty: %q", got)
	}
	commonDir, err := pullRequestGitCommonDir(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	markerPath := filepath.Join(filepath.Dir(checkout), pullRequestWorktreeOwnershipName)
	markerBytes := featureReadFile(t, markerPath)
	for _, key := range []string{`"common_dir"`, `"repository"`, `"number"`, `"head"`} {
		if !strings.Contains(markerBytes, key) {
			t.Fatalf("ownership marker missing %s: %s", key, markerBytes)
		}
	}
	ownership, err := readPullRequestWorktreeOwnership(markerPath)
	if err != nil {
		t.Fatal(err)
	}
	if ownership.CommonDir != commonDir || ownership.Repository != "acme/repo" || ownership.Number != 42 || ownership.Head != f.head {
		t.Fatalf("ownership = %+v", ownership)
	}
	lockPath := filepath.Join(canonicalAppData, "pull-request-worktrees", "r1", "pr-42", pullRequestWorktreeLockName)
	if _, err := os.Stat(lockPath); !os.IsNotExist(err) {
		t.Fatalf("provision lock was not removed: %v", err)
	}
	root, err := canonicalPullRequestSourceRoot(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	if registered, err := pullRequestWorktreeRegistered(root, checkout); err != nil || !registered {
		t.Fatalf("checkout is not registered: registered=%v err=%v", registered, err)
	}

	// Reuse re-verifies the GitHub head and leaves the verified checkout alone.
	reused, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 42, f.head, runner)
	if err != nil || reused != checkout {
		t.Fatalf("reuse checkout = %q, %v; want %q", reused, err, checkout)
	}
	if len(calls) != 2 {
		t.Fatalf("reuse head verify calls = %d, want 2", len(calls))
	}
	if featureReadFile(t, markerPath) != markerBytes {
		t.Fatal("reuse rewrote the ownership marker")
	}

	// A verified managed checkout is reused without cleaning local files.
	dirtyPath := filepath.Join(checkout, "local-change.txt")
	featureWriteFile(t, dirtyPath, "keep me\n")
	dirtyReuse, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 42, f.head, runner)
	if err != nil || dirtyReuse != checkout {
		t.Fatalf("dirty reuse = %q, %v; want %q", dirtyReuse, err, checkout)
	}
	if featureReadFile(t, dirtyPath) != "keep me\n" {
		t.Fatal("reuse cleaned the checkout")
	}

	// A Git operation or lock in the managed checkout fails closed.
	gitDir := strings.TrimSpace(featureGitOutput(t, checkout, "rev-parse", "--absolute-git-dir"))
	indexLock := filepath.Join(gitDir, "index.lock")
	if err := os.WriteFile(indexLock, []byte("lock\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 42, f.head, runner); err == nil ||
		!strings.Contains(err.Error(), "locked") {
		t.Fatalf("locked checkout error = %v", err)
	}
	if err := os.Remove(indexLock); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(dirtyPath); err != nil {
		t.Fatal(err)
	}

	// A changed GitHub head fails with the reopen instruction and creates no
	// checkout for the stale expected head.
	changedHead := strings.Repeat("b", 40)
	_, err = ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 43, f.head, pullRequestHeadRunner(changedHead, nil))
	if err == nil || err.Error() != "The pull request head changed. Return to the pull request list, refresh it, and reopen the pull request." {
		t.Fatalf("changed head error = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(canonicalAppData, "pull-request-worktrees", "r1", "pr-43")); !os.IsNotExist(statErr) {
		t.Fatalf("changed head provisioned a checkout: %v", statErr)
	}
	runnerErr := errors.New("GitHub CLI request failed.")
	if _, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 44, f.head,
		func([]string) ([]byte, error) { return nil, runnerErr }); err != runnerErr {
		t.Fatalf("runner error = %v, want %v", err, runnerErr)
	}

	// An existing directory without the ownership marker is never adopted.
	paths, err := resolvePullRequestWorktreePaths(canonicalAppData, "r1", 45, f.head)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(paths.Checkout, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 45, f.head, pullRequestHeadRunner(f.head, nil)); err == nil ||
		!strings.Contains(err.Error(), "not owned") {
		t.Fatalf("unowned checkout error = %v", err)
	}
	if _, err := os.Stat(paths.Checkout); err != nil {
		t.Fatalf("unowned checkout was removed: %v", err)
	}
	if _, err := os.Stat(paths.Marker); !os.IsNotExist(err) {
		t.Fatalf("unowned checkout was adopted: %v", err)
	}

	// An existing provisioning lock fails closed and is preserved.
	lockPaths, err := resolvePullRequestWorktreePaths(canonicalAppData, "r1", 46, f.head)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(lockPaths.PrDir, 0700); err != nil {
		t.Fatal(err)
	}
	featureWriteFile(t, lockPaths.Lock, "46\n")
	if _, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 46, f.head, pullRequestHeadRunner(f.head, nil)); err == nil ||
		!strings.Contains(err.Error(), "lock") {
		t.Fatalf("existing lock error = %v", err)
	}
	if featureReadFile(t, lockPaths.Lock) != "46\n" {
		t.Fatal("existing provisioning lock was modified")
	}
	if _, err := os.Stat(lockPaths.HeadDir); !os.IsNotExist(err) {
		t.Fatalf("locked provisioning created head directory: %v", err)
	}

	// Symlinked managed paths are rejected without touching the target.
	symlinkPaths, err := resolvePullRequestWorktreePaths(canonicalAppData, "r1", 47, f.head)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(symlinkPaths.PrDir), 0700); err != nil {
		t.Fatal(err)
	}
	symlinkTarget := filepath.Join(t.TempDir(), "target")
	if err := os.MkdirAll(symlinkTarget, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(symlinkTarget, symlinkPaths.PrDir); err != nil {
		t.Fatal(err)
	}
	if _, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 47, f.head, pullRequestHeadRunner(f.head, nil)); err == nil ||
		!strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("symlink path error = %v", err)
	}
	if entries, err := os.ReadDir(symlinkTarget); err != nil || len(entries) != 0 {
		t.Fatalf("symlink target was modified: %v %v", entries, err)
	}

	// An interrupted provisioning run that left only the empty head directory
	// can retry, while a non-empty unowned head directory remains fail-closed.
	emptyPaths, err := resolvePullRequestWorktreePaths(canonicalAppData, "r1", 48, f.head)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(emptyPaths.HeadDir, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 48, f.head, pullRequestHeadRunner(f.head, nil)); err != nil {
		t.Fatalf("retry empty head directory: %v", err)
	}
	if info, err := os.Stat(emptyPaths.Checkout); err != nil || !info.IsDir() {
		t.Fatalf("retry checkout missing: %v", err)
	}
	strayPaths, err := resolvePullRequestWorktreePaths(canonicalAppData, "r1", 49, f.head)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(strayPaths.HeadDir, 0700); err != nil {
		t.Fatal(err)
	}
	strayPath := filepath.Join(strayPaths.HeadDir, "stray.txt")
	featureWriteFile(t, strayPath, "keep\n")
	if _, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 49, f.head, pullRequestHeadRunner(f.head, nil)); err == nil ||
		!strings.Contains(err.Error(), "not owned") {
		t.Fatalf("non-empty unowned head directory error = %v", err)
	}
	if featureReadFile(t, strayPath) != "keep\n" {
		t.Fatal("unowned head directory contents changed")
	}
	if _, err := os.Stat(strayPaths.Checkout); !os.IsNotExist(err) {
		t.Fatalf("non-empty unowned head directory provisioned a checkout: %v", err)
	}

	// Ownership marker mismatches fail closed and leave the checkout untouched.
	ownership.Repository = "other/repo"
	if err := os.Remove(markerPath); err != nil {
		t.Fatal(err)
	}
	if err := writePullRequestWorktreeOwnership(markerPath, ownership); err != nil {
		t.Fatal(err)
	}
	if _, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 42, f.head, runner); err == nil ||
		!strings.Contains(err.Error(), "ownership does not match") {
		t.Fatalf("ownership mismatch error = %v", err)
	}
	if _, err := os.Stat(checkout); err != nil {
		t.Fatalf("mismatched checkout was removed: %v", err)
	}
}

func TestPullRequestToolInstallNeedAndLaunchSpec(t *testing.T) {
	f := setupPullRequestToolsFixture(t)
	checkout, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 42, f.head, pullRequestHeadRunner(f.head, nil))
	if err != nil {
		t.Fatal(err)
	}
	commonDir, err := pullRequestGitCommonDir(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	if !pullRequestInstallNeeded(f.appData, "r1", "acme/repo", 42, f.head, commonDir) {
		t.Fatal("missing node_modules should require npm install")
	}
	if err := os.Mkdir(filepath.Join(checkout, "node_modules"), 0700); err != nil {
		t.Fatal(err)
	}
	if pullRequestInstallNeeded(f.appData, "r1", "acme/repo", 42, f.head, commonDir) {
		t.Fatal("existing managed checkout with node_modules should not require npm install")
	}
	if !pullRequestInstallNeeded(f.appData, "r1", "acme/repo", 49, f.head, commonDir) {
		t.Fatal("missing managed checkout should report dependencies absent")
	}
	if err := os.Remove(filepath.Join(checkout, "node_modules")); err != nil {
		t.Fatal(err)
	}

	bin := t.TempDir()
	for _, name := range []string{"npm", "make"} {
		script := filepath.Join(bin, name)
		featureWriteFile(t, script, "#!/bin/sh\nexit 0\n")
		if err := os.Chmod(script, 0755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	cases := []struct {
		kind, directory, name string
		executable            string
		args                  []string
		label                 string
		target                string
		installExecutable     string
		installDirectory      string
	}{
		{"npm_script", "", "build", "npm", []string{"run", "--", "build"}, "npm run build", checkout, "npm", checkout},
		{"npm_script", "web", "dev", "npm", []string{"run", "--", "dev"}, "npm run dev", filepath.Join(checkout, "web"), "npm", filepath.Join(checkout, "web")},
		{"make_target", "", "lint", "make", []string{"--", "lint"}, "make lint", checkout, "", ""},
		{"make_target", "tools", "check", "make", []string{"--", "check"}, "make check", filepath.Join(checkout, "tools"), "", ""},
		{"npm_install", "", "", "npm", []string{"install"}, "npm install", checkout, "", ""},
	}
	for _, tc := range cases {
		spec, err := pullRequestToolLaunchSpec(checkout, tc.kind, tc.directory, tc.name)
		if err != nil {
			t.Fatalf("%+v: %v", tc, err)
		}
		if !spec.Interactive || spec.Checkout != checkout {
			t.Fatalf("%+v: interactive/checkout = %v/%q", tc, spec.Interactive, spec.Checkout)
		}
		if tc.installExecutable == "" {
			if spec.Install != nil {
				t.Fatalf("%+v: unexpected install prerequisite %+v", tc, spec.Install)
			}
		} else if spec.Install == nil || spec.Install.Executable != filepath.Join(bin, tc.installExecutable) ||
			spec.Install.Directory != tc.installDirectory {
			t.Fatalf("%+v: install prerequisite = %+v", tc, spec.Install)
		}
		if err := verifyPullRequestToolDefinitionClean(checkout, tc.kind, spec.Directory); err != nil {
			t.Fatalf("%+v: definition clean: %v", tc, err)
		}
		if spec.Executable != filepath.Join(bin, tc.executable) || spec.Directory != tc.target ||
			spec.Label != tc.label || fmt.Sprintf("%#v", spec.Args) != fmt.Sprintf("%#v", tc.args) {
			t.Fatalf("%+v: got %+v", tc, spec)
		}
	}
	for _, invalid := range []struct{ kind, directory, name string }{
		{"unknown", "", ""},
		{"shell", "", ""},
		{"npm_script", "../escape", "build"},
		{"npm_script", "", "missing"},
		{"make_target", "", "missing"},
	} {
		if _, err := pullRequestToolLaunchSpec(checkout, invalid.kind, invalid.directory, invalid.name); err == nil {
			t.Fatalf("expected launch spec rejection for %+v", invalid)
		}
	}

	// Tool-definition edits in the checkout are rejected, while unrelated
	// local files are allowed.
	unrelated := filepath.Join(checkout, "local.tmp")
	featureWriteFile(t, unrelated, "unrelated\n")
	if err := verifyPullRequestToolDefinitionClean(checkout, "npm_script", checkout); err != nil {
		t.Fatalf("unrelated local file blocked tool definition check: %v", err)
	}
	if err := os.Remove(unrelated); err != nil {
		t.Fatal(err)
	}
	originalPackage := featureReadFile(t, filepath.Join(checkout, "package.json"))
	featureWriteFile(t, filepath.Join(checkout, "package.json"), `{"scripts":{"build":"echo changed"}}`)
	if err := verifyPullRequestToolDefinitionClean(checkout, "npm_script", checkout); err == nil ||
		!strings.Contains(err.Error(), "local changes to its repository tool definitions") {
		t.Fatalf("modified package.json error = %v", err)
	}
	featureWriteFile(t, filepath.Join(checkout, "package.json"), originalPackage)
	if err := verifyPullRequestToolDefinitionClean(checkout, "npm_script", checkout); err != nil {
		t.Fatalf("restored package.json check: %v", err)
	}

	// An ignored local file that changes Makefile precedence is still detected.
	excludePath := filepath.Join(commonDir, "info", "exclude")
	if err := os.MkdirAll(filepath.Dir(excludePath), 0700); err != nil {
		t.Fatal(err)
	}
	originalExclude := ""
	if data, err := os.ReadFile(excludePath); err == nil {
		originalExclude = string(data)
	}
	if err := os.WriteFile(excludePath, []byte(originalExclude+"GNUmakefile\n"), 0600); err != nil {
		t.Fatal(err)
	}
	defer os.WriteFile(excludePath, []byte(originalExclude), 0600)
	featureWriteFile(t, filepath.Join(checkout, "GNUmakefile"), "lint:\n\t@echo local\n")
	if err := verifyPullRequestToolDefinitionClean(checkout, "make_target", checkout); err == nil ||
		!strings.Contains(err.Error(), "local changes to its repository tool definitions") {
		t.Fatalf("ignored GNUmakefile error = %v", err)
	}
	if err := os.Remove(filepath.Join(checkout, "GNUmakefile")); err != nil {
		t.Fatal(err)
	}
	// A lower-precedence local Makefile cannot override a pinned head
	// GNUmakefile, so it is not rejected.
	featureWriteFile(t, filepath.Join(checkout, "gnu", "Makefile"), "local:\n\t@true\n")
	if err := verifyPullRequestToolDefinitionClean(checkout, "make_target", filepath.Join(checkout, "gnu")); err != nil {
		t.Fatalf("lower-precedence Makefile blocked clean GNUmakefile: %v", err)
	}
	if got := pullRequestToolEntryLabel(repoToolEntry{Name: "build"}); got != "build · repository root" {
		t.Fatalf("root entry label = %q", got)
	}
	if got := pullRequestToolEntryLabel(repoToolEntry{Name: "dev", Directory: "web"}); got != "dev · web/" {
		t.Fatalf("nested entry label = %q", got)
	}
}

func pullRequestToolsReviewState(dbPath, head string) *appState {
	state := pullRequestReviewTestState(nil)
	state.dataPath = dbPath
	state.prTools.runner = pullRequestHeadRunner(head, nil)
	review := &state.pullRequests.review
	review.workspaceID, review.repositoryID = "w1", "r1"
	review.pr.Number = 42
	review.pr.HeadRefOid = head
	return state
}

func waitPullRequestToolsUI(t *testing.T, w *gui.Window, done func() bool, message string) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for !done() {
		if time.Now().After(deadline) {
			t.Fatal(message)
		}
		time.Sleep(15 * time.Millisecond)
		w.PumpFrame()
		w.TestRender(nil)
	}
}

func TestPullRequestToolGuardRejectsStaleLaunchAfterReviewReopen(t *testing.T) {
	state := &appState{showPullRequests: true}
	state.prTools.reviewSequence++
	state.prTools.toolSequence++
	state.pullRequests.review = pullRequestReviewState{
		open: true, generation: state.prTools.reviewSequence,
		tools: pullRequestToolsState{busy: true},
	}
	if !state.pullRequestToolRequestCurrent(state.prTools.reviewSequence, state.prTools.toolSequence) {
		t.Fatal("current launch request was rejected")
	}
	oldGeneration, oldToken := state.prTools.reviewSequence, state.prTools.toolSequence
	// Leaving the destination replaces pullRequestsState and closes any tool;
	// reopening the same PR gets fresh monotonic generation and token values.
	state.pullRequests = pullRequestsState{}
	state.showPullRequests = true
	state.closePullRequestToolTerminal()
	state.prTools.reviewSequence++
	state.prTools.toolSequence++
	state.pullRequests.review = pullRequestReviewState{
		open: true, generation: state.prTools.reviewSequence,
		tools: pullRequestToolsState{busy: true},
	}
	if state.pullRequestToolRequestCurrent(oldGeneration, oldToken) {
		t.Fatal("stale launch request matched a reopened review")
	}
	if !state.pullRequestToolRequestCurrent(state.prTools.reviewSequence, state.prTools.toolSequence) {
		t.Fatal("new launch request was rejected")
	}
}

func TestPullRequestToolTerminalClosesWhenOpeningActiveStandaloneSession(t *testing.T) {
	state := pullRequestReviewTestState(nil)
	state.pullRequests.review.tools.busy = true
	state.pullRequests.review.tools.terminalID = "tool-stale"
	state.work = workbenchState{Active: true, Standalone: true, SessionID: "standalone-session"}
	w := pullRequestReviewTestWindow(t, state)
	w.TestRender(nil)
	state.openStandaloneWorkSession(w, "standalone-session", "/tmp/repo", "OpenCode")
	if state.showPullRequests {
		t.Fatal("standalone reopen left Pull Requests active")
	}
	if state.pullRequests.review.tools.terminalID != "" || state.pullRequests.review.tools.busy {
		t.Fatalf("standalone reopen kept PR tool state: %+v", state.pullRequests.review.tools)
	}
	if !state.showWorkPage || !state.work.Active || !state.work.Standalone || state.work.SessionID != "standalone-session" {
		t.Fatalf("standalone reopen state = showWorkPage:%v work:%+v", state.showWorkPage, state.work)
	}
}

func TestPullRequestToolsMenuRefreshesInstallHintAsynchronously(t *testing.T) {
	f := setupPullRequestToolsFixture(t)
	checkout, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 42, f.head, pullRequestHeadRunner(f.head, nil))
	if err != nil {
		t.Fatal(err)
	}
	commonDir, err := pullRequestGitCommonDir(f.repo)
	if err != nil {
		t.Fatal(err)
	}
	state := pullRequestToolsReviewState(f.dbPath, f.head)
	key, _, _ := state.reviewToolsCacheEntry()
	state.prTools.cache = map[string]pullRequestToolsCacheEntry{
		key: {
			loaded: true, group: pullRequestToolGroup{RootPackage: true}, installNeed: true,
			repository: "acme/repo", commonDir: commonDir,
		},
	}
	if err := os.Mkdir(filepath.Join(checkout, "node_modules"), 0700); err != nil {
		t.Fatal(err)
	}
	featureWriteFile(t, filepath.Join(checkout, "yarn.lock"), "")
	w := pullRequestReviewTestWindow(t, state)
	w.TestRender(nil)
	state.openPullRequestToolsMenu(w)
	waitPullRequestToolsUI(t, w, func() bool {
		_, entry, known := state.reviewToolsCacheEntry()
		return known && entry.loaded && !entry.installNeed && entry.installManager == "yarn"
	}, "cached tools menu did not refresh the install manager/hint")
}

func TestPullRequestToolsMenuShowsLoadingEmptyAndErrorStates(t *testing.T) {
	state := pullRequestToolsReviewState(filepath.Join(t.TempDir(), "management.sqlite"), strings.Repeat("a", 40))
	key, _, _ := state.reviewToolsCacheEntry()
	state.prTools.cache = map[string]pullRequestToolsCacheEntry{
		key: {loading: true},
	}
	w := pullRequestReviewTestWindow(t, state)
	w.TestRender(nil)
	trigger := w.ResolveID(pullRequestToolsMenuButtonID)
	if len(trigger) == 0 {
		t.Fatal("pull request tools menu trigger missing")
	}
	if err := w.TestClick(trigger[0]); err != nil {
		t.Fatal(err)
	}
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, pullRequestToolsLoadingMessage) {
		t.Fatalf("loading state missing from tools menu: %+v", layout)
	}

	state.prTools.cache[key] = pullRequestToolsCacheEntry{loaded: true}
	layout = w.TestRender(nil)
	if !portsTestHasText(layout, pullRequestToolsEmptyMessage) {
		t.Fatalf("empty state missing from tools menu: %+v", layout)
	}

	state.prTools.cache[key] = pullRequestToolsCacheEntry{
		loaded: true, err: errors.New("Could not load pull request tools."),
	}
	layout = w.TestRender(nil)
	if !portsTestHasText(layout, "Could not load pull request tools.") {
		t.Fatalf("error state missing from tools menu: %+v", layout)
	}

	state.pullRequests.review.tools.busy = true
	state.pullRequests.review.tools.busyLabel = "Preparing pull request checkout and starting npm run build…"
	layout = w.TestRender(nil)
	if !portsTestHasText(layout, state.pullRequests.review.tools.busyLabel) {
		t.Fatalf("busy notice missing from review page: %+v", layout)
	}
	state.pullRequests.review.tools.busy = false
	state.pullRequests.review.tools.error = errors.New("The pull request head changed. Return to the pull request list, refresh it, and reopen the pull request.")
	layout = w.TestRender(nil)
	if !portsTestHasText(layout, "The pull request head changed. Return to the pull request list, refresh it, and reopen the pull request.") {
		t.Fatalf("tool error notice missing from review page: %+v", layout)
	}
}

func TestPullRequestToolsMenuLaunchesInteractiveTerminalAndClosesOnBackAndLeave(t *testing.T) {
	f := setupPullRequestToolsFixture(t)
	state := pullRequestToolsReviewState(f.dbPath, f.head)

	bin := t.TempDir()
	toolLog := filepath.Join(t.TempDir(), "npm.log")
	shellLog := filepath.Join(t.TempDir(), "shell.log")
	shellPath := filepath.Join(t.TempDir(), "fake-shell")
	writeFakePullRequestExecutable(t, filepath.Join(bin, "npm"), "npm", toolLog, 0)
	writeFakePullRequestExecutable(t, filepath.Join(bin, "make"), "make", toolLog, 0)
	childLine := fmt.Sprintf("printf 'SHELL_CHILD:%%s\\n' \"$!\" >> %q", shellLog)
	writeFakePullRequestShell(t, shellPath, shellLog, "/bin/sleep 30 &\n"+childLine+"\nexec /bin/sleep 30")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SHELL", shellPath)

	w := pullRequestReviewTestWindow(t, state)
	t.Cleanup(func() {
		state.closePullRequestToolTerminal()
		state.closeWorkToolTerminals()
	})
	w.TestRender(nil)
	trigger := w.ResolveID(pullRequestToolsMenuButtonID)
	if len(trigger) == 0 {
		t.Fatal("pull request tools menu trigger missing")
	}
	if err := w.TestClick(trigger[0]); err != nil {
		t.Fatal(err)
	}
	waitPullRequestToolsUI(t, w, func() bool {
		_, entry, known := state.reviewToolsCacheEntry()
		return known && entry.loaded && !entry.loading
	}, "pull request tool discovery did not finish")
	entry := state.prTools.cache[pullRequestToolsCacheKey("w1", "r1", 42, strings.ToLower(f.head))]
	if entry.err != nil {
		t.Fatalf("discovery error: %v", entry.err)
	}
	layout := w.TestRender(nil)
	for _, text := range []string{
		"Run npm install",
		"build · repository root",
		"test · repository root",
		"lint · repository root",
		"dev · web/",
		"check · tools/",
	} {
		if !portsTestHasText(layout, text) {
			t.Fatalf("tools menu missing %q", text)
		}
	}
	if _, err := os.Stat(filepath.Join(f.appData, "pull-request-worktrees")); !os.IsNotExist(err) {
		t.Fatalf("opening the menu provisioned a checkout: %v", err)
	}
	if len(state.toolTerminals) != 0 {
		t.Fatal("opening the menu automatically started a tool or install")
	}

	buildID := stableWidgetID("pr-tools-npm", "\x00build")
	buildIDs := w.ResolveID(buildID)
	if len(buildIDs) == 0 {
		t.Fatalf("build menu item %q missing", buildID)
	}
	if err := w.TestClick(buildIDs[0]); err != nil {
		t.Fatal(err)
	}
	waitPullRequestToolsUI(t, w, func() bool {
		r := &state.pullRequests.review
		if r.tools.error != nil {
			t.Fatalf("pull request tool launch failed: %v", r.tools.error)
		}
		return r.tools.terminalID != "" && state.pullRequestToolTerminal() != nil && state.pullRequestToolTerminal().Term != nil
	}, "pull request tool terminal did not start")
	waitPullRequestToolsUI(t, w, func() bool {
		shells := readFakeShellInvocations(t, shellLog)
		return len(shells) == 1 && shells[0].PID != "" && shells[0].ChildPID != "" && len(shells[0].Args) > 0
	}, "interactive shell did not start after the short command")

	wantCheckout := filepath.Join(f.appData, "pull-request-worktrees", "r1", "pr-42", "head-"+f.head, "checkout")
	if canonical, err := filepath.EvalSymlinks(f.appData); err == nil {
		wantCheckout = filepath.Join(canonical, "pull-request-worktrees", "r1", "pr-42", "head-"+f.head, "checkout")
	}
	calls := readFakeToolInvocations(t, toolLog)
	if len(calls) != 2 {
		t.Fatalf("fake npm calls = %+v, want auto install then script", calls)
	}
	if calls[0].Tag != "npm" || calls[0].Dir != wantCheckout || fmt.Sprintf("%#v", calls[0].Args) != `[]string{"install"}` {
		t.Fatalf("auto-install call = %+v", calls[0])
	}
	if calls[1].Tag != "npm" || calls[1].Dir != wantCheckout || fmt.Sprintf("%#v", calls[1].Args) != `[]string{"run", "--", "build"}` {
		t.Fatalf("script call = %+v", calls[1])
	}
	shells := readFakeShellInvocations(t, shellLog)
	if shells[0].Dir != wantCheckout || len(shells[0].Args) != 1 || shells[0].Args[0] != "-i" {
		t.Fatalf("interactive shell = %+v, want -i in %q", shells[0], wantCheckout)
	}
	firstShellPID, err := strconv.Atoi(shells[0].PID)
	if err != nil || firstShellPID <= 0 {
		t.Fatalf("fake shell PID = %q: %v", shells[0].PID, err)
	}
	firstChildPID, err := strconv.Atoi(shells[0].ChildPID)
	if err != nil || firstChildPID <= 0 {
		t.Fatalf("fake shell child PID = %q: %v", shells[0].ChildPID, err)
	}
	terminalEntry := state.pullRequestToolTerminal()
	if terminalEntry == nil || !terminalEntry.PullRequest {
		t.Fatalf("PR tool terminal entry = %+v", terminalEntry)
	}
	terminal := terminalEntry.Term
	if !terminal.Alive() {
		t.Fatal("interactive PR tool terminal exited after the short command")
	}
	layout = w.TestRender(nil)
	if len(w.ResolveID("pr-tool-back")) == 0 || !portsTestHasText(layout, "Back to review") ||
		!portsTestHasText(layout, "acme/repo · npm run build") ||
		!portsTestHasText(layout, "Worktree: "+wantCheckout) {
		t.Fatalf("temporary tool surface missing toolbar/label/worktree: %+v", layout)
	}
	if len(w.ResolveID("pr-tool-worktree")) == 0 {
		t.Fatal("worktree context line is missing an ID")
	}
	if len(w.ResolveID("pr-tool-directory")) != 0 {
		t.Fatal("root tool page should not show a nested Directory line")
	}
	if len(w.ResolveID("pr-review-heading")) != 0 {
		t.Fatal("review heading rendered underneath the temporary tool surface")
	}
	wasStandalone := state.work.Standalone
	state.work.Standalone = true
	tabs := workbenchTabs(w, state)
	state.work.Standalone = wasStandalone
	if len(tabs) != 0 {
		// With no ticket workbench sessions or workspace tools, the PR terminal
		// must not be added to the workbench tab strip.
		t.Fatalf("PR tool terminal leaked into workbench tabs: %d", len(tabs))
	}

	back := w.ResolveID("pr-tool-back")
	if err := w.TestClick(back[0]); err != nil {
		t.Fatal(err)
	}
	if state.pullRequests.review.tools.terminalID != "" || len(state.toolTerminals) != 0 {
		t.Fatalf("Back did not close PR tool terminal: terminalID=%q tools=%d",
			state.pullRequests.review.tools.terminalID, len(state.toolTerminals))
	}
	waitPullRequestToolsUI(t, w, func() bool { return !terminal.Alive() }, "PR tool process kept running after Back")
	waitFakeProcessGone(t, firstShellPID, "interactive shell kept running after Back")
	waitFakeProcessGone(t, firstChildPID, "interactive shell child kept running after Back")
	w.TestRender(nil)
	if len(w.ResolveID("pr-review-heading")) == 0 {
		t.Fatal("Back did not return to pull request review")
	}

	// Leaving the Pull Requests destination also closes the temporary process.
	trigger = w.ResolveID(pullRequestToolsMenuButtonID)
	if err := w.TestClick(trigger[0]); err != nil {
		t.Fatal(err)
	}
	buildIDs = w.ResolveID(buildID)
	if len(buildIDs) == 0 {
		t.Fatal("build menu item missing after reopening Tools")
	}
	if err := w.TestClick(buildIDs[0]); err != nil {
		t.Fatal(err)
	}
	waitPullRequestToolsUI(t, w, func() bool {
		r := &state.pullRequests.review
		if r.tools.error != nil {
			t.Fatalf("second pull request tool launch failed: %v", r.tools.error)
		}
		return r.tools.terminalID != "" && state.pullRequestToolTerminal() != nil && state.pullRequestToolTerminal().Term != nil
	}, "second pull request tool terminal did not start")
	waitPullRequestToolsUI(t, w, func() bool {
		shells := readFakeShellInvocations(t, shellLog)
		return len(shells) == 2 && shells[1].PID != "" && shells[1].ChildPID != "" && len(shells[1].Args) > 0
	}, "second interactive shell did not start")
	second := state.pullRequestToolTerminal()
	if second == nil {
		t.Fatal("second PR tool terminal missing")
	}
	secondTerminal := second.Term
	secondShells := readFakeShellInvocations(t, shellLog)
	secondShellPID, err := strconv.Atoi(secondShells[1].PID)
	if err != nil || secondShellPID <= 0 {
		t.Fatalf("second fake shell PID = %q: %v", secondShells[1].PID, err)
	}
	secondChildPID, err := strconv.Atoi(secondShells[1].ChildPID)
	if err != nil || secondChildPID <= 0 {
		t.Fatalf("second fake shell child PID = %q: %v", secondShells[1].ChildPID, err)
	}
	state.selectDestination(destinationTickets, w)
	if state.showPullRequests {
		t.Fatal("selectDestination did not leave Pull Requests")
	}
	if state.pullRequests.review.tools.terminalID != "" || len(state.toolTerminals) != 0 {
		t.Fatalf("leaving Pull Requests did not close tool terminal: terminalID=%q tools=%d",
			state.pullRequests.review.tools.terminalID, len(state.toolTerminals))
	}
	waitPullRequestToolsUI(t, w, func() bool { return !secondTerminal.Alive() }, "PR tool process kept running after leaving Pull Requests")
	waitFakeProcessGone(t, secondShellPID, "interactive shell kept running after leaving Pull Requests")
	waitFakeProcessGone(t, secondChildPID, "interactive shell child kept running after leaving Pull Requests")
}

func TestPullRequestToolPageShowsNestedDirectoryContext(t *testing.T) {
	f := setupPullRequestToolsFixture(t)
	state := pullRequestToolsReviewState(f.dbPath, f.head)

	bin := t.TempDir()
	toolLog := filepath.Join(t.TempDir(), "npm.log")
	shellLog := filepath.Join(t.TempDir(), "shell.log")
	shellPath := filepath.Join(t.TempDir(), "fake-shell")
	writeFakePullRequestExecutable(t, filepath.Join(bin, "npm"), "npm", toolLog, 0)
	writeFakePullRequestShell(t, shellPath, shellLog, "exec /bin/sleep 30")
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SHELL", shellPath)

	checkout, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 42, f.head, pullRequestHeadRunner(f.head, nil))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(checkout, "web", "node_modules"), 0700); err != nil {
		t.Fatal(err)
	}
	w := pullRequestReviewTestWindow(t, state)
	t.Cleanup(func() {
		state.closePullRequestToolTerminal()
		state.closeWorkToolTerminals()
	})
	w.TestRender(nil)
	state.startPullRequestTool(w, "npm_script", "web", "dev", "npm run dev")
	waitPullRequestToolsUI(t, w, func() bool {
		r := &state.pullRequests.review
		if r.tools.error != nil {
			t.Fatalf("nested pull request tool launch failed: %v", r.tools.error)
		}
		return r.tools.terminalID != "" && state.pullRequestToolTerminal() != nil && state.pullRequestToolTerminal().Term != nil
	}, "nested pull request tool terminal did not start")
	waitPullRequestToolsUI(t, w, func() bool {
		shells := readFakeShellInvocations(t, shellLog)
		return len(shells) == 1 && shells[0].PID != "" && len(shells[0].Args) > 0
	}, "nested interactive shell did not start")
	layout := w.TestRender(nil)
	nested := filepath.Join(checkout, "web")
	for _, text := range []string{"Worktree: " + checkout, "Directory: " + nested} {
		if !portsTestHasText(layout, text) {
			t.Fatalf("nested tool page missing %q", text)
		}
	}
	if len(w.ResolveID("pr-tool-worktree")) == 0 || len(w.ResolveID("pr-tool-directory")) == 0 {
		t.Fatal("nested tool page context lines missing IDs")
	}
	if calls := readFakeToolInvocations(t, toolLog); len(calls) != 1 ||
		calls[0].Dir != nested || fmt.Sprintf("%#v", calls[0].Args) != `[]string{"run", "--", "dev"}` {
		t.Fatalf("nested script calls = %+v", calls)
	}
}

func TestPullRequestToolPackageManagerLockfileDetection(t *testing.T) {
	for _, tc := range []struct {
		name, lockfile, manager string
	}{
		{"pnpm", "pnpm-lock.yaml", "pnpm"},
		{"yarn", "yarn.lock", "yarn"},
		{"package-lock", "package-lock.json", "npm"},
		{"npm-shrinkwrap", "npm-shrinkwrap.json", "npm"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkout := canonicalTestPath(t, t.TempDir())
			featureWriteFile(t, filepath.Join(checkout, tc.lockfile), "")
			detected, err := detectPullRequestPackageManager(checkout, checkout)
			if err != nil {
				t.Fatalf("detect %s: %v", tc.name, err)
			}
			if detected.Manager != tc.manager || detected.InstallDir != checkout ||
				detected.Lockfile != filepath.Join(checkout, tc.lockfile) {
				t.Fatalf("detected = %+v, want %s in %q", detected, tc.manager, checkout)
			}
		})
	}

	t.Run("nearest nested lockfile wins", func(t *testing.T) {
		checkout := canonicalTestPath(t, t.TempDir())
		featureWriteFile(t, filepath.Join(checkout, "yarn.lock"), "")
		featureWriteFile(t, filepath.Join(checkout, "web", "pnpm-lock.yaml"), "")
		pkg := filepath.Join(checkout, "web", "sub")
		if err := os.MkdirAll(pkg, 0700); err != nil {
			t.Fatal(err)
		}
		detected, err := detectPullRequestPackageManager(checkout, pkg)
		if err != nil {
			t.Fatal(err)
		}
		if detected.Manager != "pnpm" || detected.InstallDir != filepath.Join(checkout, "web") {
			t.Fatalf("nearest lockfile = %+v", detected)
		}
	})

	t.Run("ancestor workspace lockfile and no-lockfile fallback", func(t *testing.T) {
		checkout := canonicalTestPath(t, t.TempDir())
		featureWriteFile(t, filepath.Join(checkout, "yarn.lock"), "")
		nested := filepath.Join(checkout, "web", "app")
		if err := os.MkdirAll(nested, 0700); err != nil {
			t.Fatal(err)
		}
		detected, err := detectPullRequestPackageManager(checkout, nested)
		if err != nil {
			t.Fatal(err)
		}
		if detected.Manager != "yarn" || detected.InstallDir != checkout {
			t.Fatalf("ancestor workspace lockfile = %+v", detected)
		}
		if err := os.Remove(filepath.Join(checkout, "yarn.lock")); err != nil {
			t.Fatal(err)
		}
		detected, err = detectPullRequestPackageManager(checkout, nested)
		if err != nil {
			t.Fatal(err)
		}
		if detected.Manager != "npm" || detected.InstallDir != nested || detected.Lockfile != "" {
			t.Fatalf("no-lockfile fallback = %+v", detected)
		}
	})

	t.Run("lockfiles outside checkout are ignored", func(t *testing.T) {
		parent := canonicalTestPath(t, t.TempDir())
		featureWriteFile(t, filepath.Join(parent, "pnpm-lock.yaml"), "")
		checkout := filepath.Join(parent, "checkout")
		pkg := filepath.Join(checkout, "web")
		if err := os.MkdirAll(pkg, 0700); err != nil {
			t.Fatal(err)
		}
		detected, err := detectPullRequestPackageManager(checkout, pkg)
		if err != nil {
			t.Fatal(err)
		}
		if detected.Manager != "npm" || detected.InstallDir != pkg {
			t.Fatalf("outside lockfile was inspected: %+v", detected)
		}
	})

	t.Run("ambiguous lockfiles fail closed", func(t *testing.T) {
		checkout := canonicalTestPath(t, t.TempDir())
		featureWriteFile(t, filepath.Join(checkout, "pnpm-lock.yaml"), "")
		featureWriteFile(t, filepath.Join(checkout, "yarn.lock"), "")
		_, err := detectPullRequestPackageManager(checkout, checkout)
		if err == nil || !strings.Contains(err.Error(), "Multiple package manager lockfiles") {
			t.Fatalf("ambiguous lockfile error = %v", err)
		}
	})

	t.Run("symlinked lockfile is rejected", func(t *testing.T) {
		checkout := canonicalTestPath(t, t.TempDir())
		target := filepath.Join(t.TempDir(), "outside.lock")
		featureWriteFile(t, target, "")
		if err := os.Symlink(target, filepath.Join(checkout, "yarn.lock")); err != nil {
			t.Fatal(err)
		}
		_, err := detectPullRequestPackageManager(checkout, checkout)
		if err == nil || !strings.Contains(err.Error(), "must not be a symbolic link") {
			t.Fatalf("symlink lockfile error = %v", err)
		}
	})

	t.Run("non-regular lockfile is rejected", func(t *testing.T) {
		checkout := canonicalTestPath(t, t.TempDir())
		if err := os.Mkdir(filepath.Join(checkout, "package-lock.json"), 0700); err != nil {
			t.Fatal(err)
		}
		_, err := detectPullRequestPackageManager(checkout, checkout)
		if err == nil || !strings.Contains(err.Error(), "must be a regular file") {
			t.Fatalf("non-regular lockfile error = %v", err)
		}
	})

	t.Run("package directory outside checkout is rejected", func(t *testing.T) {
		checkout := canonicalTestPath(t, t.TempDir())
		outside := t.TempDir()
		if _, err := detectPullRequestPackageManager(checkout, outside); err == nil ||
			!strings.Contains(err.Error(), "inside the checkout") {
			t.Fatalf("outside package directory error = %v", err)
		}
	})

	t.Run("node_modules must be a real directory", func(t *testing.T) {
		directory := t.TempDir()
		if !pullRequestDependenciesMissing(directory) {
			t.Fatal("missing node_modules should report dependencies absent")
		}
		if err := os.Mkdir(filepath.Join(directory, "node_modules"), 0700); err != nil {
			t.Fatal(err)
		}
		if pullRequestDependenciesMissing(directory) {
			t.Fatal("real node_modules should satisfy dependencies")
		}
		if err := os.Remove(filepath.Join(directory, "node_modules")); err != nil {
			t.Fatal(err)
		}
		target := t.TempDir()
		if err := os.Symlink(target, filepath.Join(directory, "node_modules")); err != nil {
			t.Fatal(err)
		}
		if !pullRequestDependenciesMissing(directory) {
			t.Fatal("symlinked node_modules should not satisfy dependencies")
		}
		if err := os.Remove(filepath.Join(directory, "node_modules")); err != nil {
			t.Fatal(err)
		}
		featureWriteFile(t, filepath.Join(directory, "node_modules"), "not a directory")
		if !pullRequestDependenciesMissing(directory) {
			t.Fatal("file node_modules should not satisfy dependencies")
		}
	})
}

func TestPullRequestToolPackageScriptAutoInstall(t *testing.T) {
	cases := []struct {
		name         string
		lockfile     string
		scriptDir    string
		scriptName   string
		installDir   string
		manager      string
		nodeModules  bool
		installExit  int
		expectScript bool
		shellDir     string
	}{
		{
			name: "pnpm install before root script", lockfile: "pnpm-lock.yaml",
			scriptName: "build", manager: "pnpm", expectScript: true,
		},
		{
			name: "yarn workspace lockfile installs at root before nested script", lockfile: "yarn.lock",
			scriptDir: "web", scriptName: "web script", manager: "yarn", expectScript: true, shellDir: "web",
		},
		{
			name: "npm fallback installs in selected package directory", lockfile: "",
			scriptDir: "web", scriptName: "dev", installDir: "web", manager: "npm", expectScript: true, shellDir: "web",
		},
		{
			name: "npm shrinkwrap manager", lockfile: "npm-shrinkwrap.json",
			scriptName: "build", manager: "npm", expectScript: true,
		},
		{
			name: "existing node_modules skips install", lockfile: "pnpm-lock.yaml",
			scriptName: "build", nodeModules: true, manager: "", expectScript: true,
		},
		{
			name: "install failure skips script but opens shell", lockfile: "pnpm-lock.yaml",
			scriptName: "build", manager: "pnpm", installExit: 1, expectScript: false,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{
				"package.json":     `{"scripts":{"build":"echo build"}}`,
				"web/package.json": `{"scripts":{"dev":"echo dev","web script":"echo web"}}`,
			}
			if tc.lockfile != "" {
				files[tc.lockfile] = ""
			}
			checkout := setupPullRequestToolLaunchCheckout(t, files)
			if tc.nodeModules {
				if err := os.MkdirAll(filepath.Join(checkout, tc.installDir, "node_modules"), 0700); err != nil {
					t.Fatal(err)
				}
			}
			bin := t.TempDir()
			toolLog := filepath.Join(t.TempDir(), "tools.log")
			shellLog := filepath.Join(t.TempDir(), "shell.log")
			shellPath := filepath.Join(t.TempDir(), "fake-shell")
			for _, tag := range []string{"pnpm", "yarn", "npm"} {
				exitCode := 0
				if tag == tc.manager && tc.installExit != 0 {
					exitCode = tc.installExit
				}
				writeFakePullRequestExecutable(t, filepath.Join(bin, tag), tag, toolLog, exitCode)
			}
			writeFakePullRequestShell(t, shellPath, shellLog, "exit 0")
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("SHELL", shellPath)

			spec, err := pullRequestToolLaunchSpec(checkout, "npm_script", tc.scriptDir, tc.scriptName)
			if err != nil {
				t.Fatalf("launch spec: %v", err)
			}
			installDir := filepath.Join(checkout, tc.installDir)
			if tc.manager == "" {
				if spec.Install != nil {
					t.Fatalf("existing node_modules still requested install: %+v", spec.Install)
				}
			} else if spec.Install == nil || spec.Install.Executable != filepath.Join(bin, tc.manager) ||
				spec.Install.Directory != installDir {
				t.Fatalf("install prerequisite = %+v, want %s in %q", spec.Install, tc.manager, installDir)
			}
			if !spec.Interactive || spec.Checkout != checkout {
				t.Fatalf("interactive/checkout = %v/%q", spec.Interactive, spec.Checkout)
			}

			runInteractiveToolSpec(t, spec)
			var wantCalls []fakeToolInvocation
			if tc.manager != "" {
				wantCalls = append(wantCalls, fakeToolInvocation{
					Tag: tc.manager, Dir: installDir, Args: []string{"install"},
				})
			}
			if tc.expectScript {
				wantCalls = append(wantCalls, fakeToolInvocation{
					Tag: "npm", Dir: filepath.Join(checkout, tc.scriptDir), Args: []string{"run", "--", tc.scriptName},
				})
			}
			calls := readFakeToolInvocations(t, toolLog)
			if fmt.Sprintf("%#v", calls) != fmt.Sprintf("%#v", wantCalls) {
				t.Fatalf("tool calls:\n got %#v\nwant %#v", calls, wantCalls)
			}
			shells := readFakeShellInvocations(t, shellLog)
			if len(shells) != 1 || shells[0].Dir != filepath.Join(checkout, tc.shellDir) ||
				len(shells[0].Args) != 1 || shells[0].Args[0] != "-i" {
				t.Fatalf("interactive shells = %+v", shells)
			}
		})
	}
}

func TestPullRequestToolExplicitInstallUsesLockfileManager(t *testing.T) {
	for _, tc := range []struct {
		name, lockfile, manager string
	}{
		{"pnpm", "pnpm-lock.yaml", "pnpm"},
		{"yarn", "yarn.lock", "yarn"},
		{"npm", "package-lock.json", "npm"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			checkout := setupPullRequestToolLaunchCheckout(t, map[string]string{
				"package.json": `{"scripts":{"build":"echo build"}}`,
				tc.lockfile:    "",
			})
			bin := t.TempDir()
			toolLog := filepath.Join(t.TempDir(), "tools.log")
			shellLog := filepath.Join(t.TempDir(), "shell.log")
			shellPath := filepath.Join(t.TempDir(), "fake-shell")
			for _, tag := range []string{"pnpm", "yarn", "npm"} {
				writeFakePullRequestExecutable(t, filepath.Join(bin, tag), tag, toolLog, 0)
			}
			writeFakePullRequestShell(t, shellPath, shellLog, "exit 0")
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("SHELL", shellPath)

			spec, err := pullRequestToolLaunchSpec(checkout, "npm_install", "", "")
			if err != nil {
				t.Fatalf("install launch spec: %v", err)
			}
			if spec.Label != tc.manager+" install" || spec.Executable != filepath.Join(bin, tc.manager) ||
				spec.Directory != checkout || !spec.Interactive || spec.Checkout != checkout ||
				fmt.Sprintf("%#v", spec.Args) != `[]string{"install"}` || spec.Install != nil {
				t.Fatalf("install launch spec = %+v", spec)
			}
			runInteractiveToolSpec(t, spec)
			wantCalls := []fakeToolInvocation{
				{Tag: tc.manager, Dir: checkout, Args: []string{"install"}},
			}
			if calls := readFakeToolInvocations(t, toolLog); fmt.Sprintf("%#v", calls) != fmt.Sprintf("%#v", wantCalls) {
				t.Fatalf("install calls:\n got %#v\nwant %#v", calls, wantCalls)
			}
			shells := readFakeShellInvocations(t, shellLog)
			if len(shells) != 1 || shells[0].Dir != checkout ||
				len(shells[0].Args) != 1 || shells[0].Args[0] != "-i" {
				t.Fatalf("install interactive shell = %+v", shells)
			}
		})
	}
}

func TestPullRequestToolInteractiveWrapperSurvivesInterrupt(t *testing.T) {
	checkout := canonicalTestPath(t, t.TempDir())
	bin := t.TempDir()
	startedLog := filepath.Join(t.TempDir(), "started.log")
	slow := filepath.Join(bin, "slow")
	script := "#!/bin/sh\nprintf 'STARTED\\n' >> " + fmt.Sprintf("%q", startedLog) + "\nsleep 30\n"
	featureWriteFile(t, slow, script)
	if err := os.Chmod(slow, 0755); err != nil {
		t.Fatal(err)
	}
	shellLog := filepath.Join(t.TempDir(), "shell.log")
	shellPath := filepath.Join(t.TempDir(), "fake-shell")
	writeFakePullRequestShell(t, shellPath, shellLog, "exit 0")
	t.Setenv("SHELL", shellPath)

	spec := toolTermSpec{
		Label: "slow", Executable: slow, Args: []string{"value"},
		Directory: checkout, Interactive: true,
	}
	command, args, err := toolTerminalProcessLaunch(spec)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(command, args...)
	cmd.Dir = spec.Directory
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		data, _ := os.ReadFile(startedLog)
		if strings.Contains(string(data), "STARTED") {
			break
		}
		if time.Now().After(deadline) {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
			_ = cmd.Wait()
			t.Fatal("slow command did not start")
		}
		time.Sleep(15 * time.Millisecond)
	}
	if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGINT); err != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		_ = cmd.Wait()
		t.Fatalf("interrupt tool process group: %v", err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("interactive wrapper exited after SIGINT: %v", err)
		}
	case <-time.After(5 * time.Second):
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		<-done
		t.Fatal("interactive wrapper did not return to the shell after SIGINT")
	}
	shells := readFakeShellInvocations(t, shellLog)
	if len(shells) != 1 || shells[0].Dir != checkout ||
		len(shells[0].Args) != 1 || shells[0].Args[0] != "-i" {
		t.Fatalf("interactive shell after SIGINT = %+v", shells)
	}
}

func TestPullRequestToolInteractiveLaunchUsesAbsoluteExecutables(t *testing.T) {
	directory := canonicalTestPath(t, t.TempDir())
	relativeProg := filepath.Join("relative", "bin", "tool")
	relativeInstall := filepath.Join("relative", "bin", "manager")
	spec := toolTermSpec{
		Label: "relative", Executable: relativeProg, Directory: directory, Interactive: true,
		Install: &toolInstallSpec{Executable: relativeInstall, Directory: directory},
	}
	_, args, err := toolTerminalProcessLaunch(spec)
	if err != nil {
		t.Fatal(err)
	}
	wantProg, err := filepath.Abs(relativeProg)
	if err != nil {
		t.Fatal(err)
	}
	wantInstall, err := filepath.Abs(relativeInstall)
	if err != nil {
		t.Fatal(err)
	}
	if args[4] != wantInstall || args[5] != wantProg {
		t.Fatalf("wrapper executables = %q/%q, want %q/%q", args[4], args[5], wantInstall, wantProg)
	}
}

func TestPullRequestToolLaunchRejectsAmbiguousAndSymlinkedLockfiles(t *testing.T) {
	checkout := setupPullRequestToolLaunchCheckout(t, map[string]string{
		"package.json": `{"scripts":{"build":"echo build"}}`,
		"Makefile":     "lint:\n\t@true\n",
	})
	bin := t.TempDir()
	toolLog := filepath.Join(t.TempDir(), "tools.log")
	for _, tag := range []string{"pnpm", "yarn", "npm", "make"} {
		writeFakePullRequestExecutable(t, filepath.Join(bin, tag), tag, toolLog, 0)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	featureWriteFile(t, filepath.Join(checkout, "pnpm-lock.yaml"), "")
	featureWriteFile(t, filepath.Join(checkout, "yarn.lock"), "")
	for _, tc := range []struct{ kind, name string }{
		{"npm_script", "build"}, {"npm_install", ""}, {"make_target", "lint"},
	} {
		_, err := pullRequestToolLaunchSpec(checkout, tc.kind, "", tc.name)
		if err == nil || !strings.Contains(err.Error(), "Multiple package manager lockfiles") {
			t.Fatalf("%s ambiguous lockfile error = %v", tc.kind, err)
		}
	}
	if err := os.Remove(filepath.Join(checkout, "yarn.lock")); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(checkout, "pnpm-lock.yaml")); err != nil {
		t.Fatal(err)
	}

	target := filepath.Join(t.TempDir(), "outside.lock")
	featureWriteFile(t, target, "")
	if err := os.Symlink(target, filepath.Join(checkout, "yarn.lock")); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ kind, name string }{
		{"npm_script", "build"}, {"npm_install", ""}, {"make_target", "lint"},
	} {
		_, err := pullRequestToolLaunchSpec(checkout, tc.kind, "", tc.name)
		if err == nil || !strings.Contains(err.Error(), "must not be a symbolic link") {
			t.Fatalf("%s symlink lockfile error = %v", tc.kind, err)
		}
	}
	if calls := readFakeToolInvocations(t, toolLog); len(calls) != 0 {
		t.Fatalf("rejected launch executed a tool: %+v", calls)
	}
	if err := os.Remove(filepath.Join(checkout, "yarn.lock")); err != nil {
		t.Fatal(err)
	}

	if err := os.Mkdir(filepath.Join(checkout, "package-lock.json"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ kind, name string }{
		{"npm_script", "build"}, {"npm_install", ""}, {"make_target", "lint"},
	} {
		if _, err := pullRequestToolLaunchSpec(checkout, tc.kind, "", tc.name); err == nil ||
			!strings.Contains(err.Error(), "must be a regular file") {
			t.Fatalf("%s non-regular lockfile error = %v", tc.kind, err)
		}
	}
}

func TestPullRequestToolDiscoveryRootPackageManager(t *testing.T) {
	for _, tc := range []struct {
		name, lockfile, manager string
	}{
		{"pnpm", "pnpm-lock.yaml", "pnpm"},
		{"yarn", "yarn.lock", "yarn"},
		{"package-lock", "package-lock.json", "npm"},
		{"npm-shrinkwrap", "npm-shrinkwrap.json", "npm"},
		{"no lockfile", "", "npm"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := filepath.Join(t.TempDir(), "repo")
			initFeatureGitRepo(t, repo)
			featureWriteFile(t, filepath.Join(repo, "package.json"), `{"scripts":{"build":"echo build"}}`)
			if tc.lockfile != "" {
				featureWriteFile(t, filepath.Join(repo, tc.lockfile), "")
			}
			reviewTestGit(t, repo, "add", "-A")
			reviewTestGit(t, repo, "commit", "-m", "tools")
			head := strings.TrimSpace(featureGitOutput(t, repo, "rev-parse", "HEAD"))
			group, err := discoverPullRequestTools(repo, head)
			if err != nil {
				t.Fatal(err)
			}
			if !group.RootPackage || group.RootManager != tc.manager {
				t.Fatalf("group = %+v, want root manager %q", group, tc.manager)
			}
		})
	}

	t.Run("multiple root lockfiles fail closed", func(t *testing.T) {
		repo := filepath.Join(t.TempDir(), "repo")
		initFeatureGitRepo(t, repo)
		featureWriteFile(t, filepath.Join(repo, "package.json"), `{"scripts":{"build":"echo build"}}`)
		featureWriteFile(t, filepath.Join(repo, "pnpm-lock.yaml"), "")
		featureWriteFile(t, filepath.Join(repo, "yarn.lock"), "")
		reviewTestGit(t, repo, "add", "-A")
		reviewTestGit(t, repo, "commit", "-m", "tools")
		head := strings.TrimSpace(featureGitOutput(t, repo, "rev-parse", "HEAD"))
		if _, err := discoverPullRequestTools(repo, head); err == nil ||
			!strings.Contains(err.Error(), "Multiple package manager lockfiles") {
			t.Fatalf("multiple root lockfiles error = %v", err)
		}
	})

	t.Run("symlinked root lockfile fails closed", func(t *testing.T) {
		repo := filepath.Join(t.TempDir(), "repo")
		initFeatureGitRepo(t, repo)
		featureWriteFile(t, filepath.Join(repo, "package.json"), `{"scripts":{"build":"echo build"}}`)
		if err := os.Symlink("package.json", filepath.Join(repo, "pnpm-lock.yaml")); err != nil {
			t.Fatal(err)
		}
		reviewTestGit(t, repo, "add", "-A")
		reviewTestGit(t, repo, "commit", "-m", "tools")
		head := strings.TrimSpace(featureGitOutput(t, repo, "rev-parse", "HEAD"))
		if _, err := discoverPullRequestTools(repo, head); err == nil ||
			!strings.Contains(err.Error(), "must be a regular file") {
			t.Fatalf("symlinked root lockfile error = %v", err)
		}
	})

	t.Run("conflicting root lockfiles fail closed without root package", func(t *testing.T) {
		repo := filepath.Join(t.TempDir(), "repo")
		initFeatureGitRepo(t, repo)
		featureWriteFile(t, filepath.Join(repo, "web", "package.json"), `{"scripts":{"dev":"echo dev"}}`)
		featureWriteFile(t, filepath.Join(repo, "pnpm-lock.yaml"), "")
		featureWriteFile(t, filepath.Join(repo, "yarn.lock"), "")
		reviewTestGit(t, repo, "add", "-A")
		reviewTestGit(t, repo, "commit", "-m", "tools")
		head := strings.TrimSpace(featureGitOutput(t, repo, "rev-parse", "HEAD"))
		if _, err := discoverPullRequestTools(repo, head); err == nil ||
			!strings.Contains(err.Error(), "Multiple package manager lockfiles") {
			t.Fatalf("conflicting non-root package lockfiles error = %v", err)
		}
	})

	t.Run("nested lockfile conflicts and symlinks fail closed", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			prepare func(t *testing.T, repo string)
			want    string
		}{
			{
				name: "conflict",
				prepare: func(t *testing.T, repo string) {
					featureWriteFile(t, filepath.Join(repo, "web", "pnpm-lock.yaml"), "")
					featureWriteFile(t, filepath.Join(repo, "web", "yarn.lock"), "")
				},
				want: "Multiple package manager lockfiles",
			},
			{
				name: "symlink",
				prepare: func(t *testing.T, repo string) {
					if err := os.Symlink("package.json", filepath.Join(repo, "web", "pnpm-lock.yaml")); err != nil {
						t.Fatal(err)
					}
				},
				want: "must be a regular file",
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				repo := filepath.Join(t.TempDir(), "repo")
				initFeatureGitRepo(t, repo)
				featureWriteFile(t, filepath.Join(repo, "package.json"), `{"scripts":{"build":"echo build"}}`)
				featureWriteFile(t, filepath.Join(repo, "web", "package.json"), `{"scripts":{"dev":"echo dev"}}`)
				tc.prepare(t, repo)
				reviewTestGit(t, repo, "add", "-A")
				reviewTestGit(t, repo, "commit", "-m", "tools")
				head := strings.TrimSpace(featureGitOutput(t, repo, "rev-parse", "HEAD"))
				if _, err := discoverPullRequestTools(repo, head); err == nil ||
					!strings.Contains(err.Error(), tc.want) {
					t.Fatalf("nested lockfile error = %v", err)
				}
			})
		}
	})
}

func TestPullRequestToolsMenuInstallLabelUsesRootLockfileManager(t *testing.T) {
	for _, tc := range []struct {
		name, lockfile, manager string
	}{
		{"pnpm", "pnpm-lock.yaml", "pnpm"},
		{"yarn", "yarn.lock", "yarn"},
		{"package-lock", "package-lock.json", "npm"},
		{"npm-shrinkwrap", "npm-shrinkwrap.json", "npm"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := setupPullRequestToolsFixture(t)
			featureWriteFile(t, filepath.Join(f.repo, tc.lockfile), "")
			reviewTestGit(t, f.repo, "add", "-A")
			reviewTestGit(t, f.repo, "commit", "-m", tc.lockfile)
			head := strings.TrimSpace(featureGitOutput(t, f.repo, "rev-parse", "HEAD"))
			state := pullRequestToolsReviewState(f.dbPath, head)
			w := pullRequestReviewTestWindow(t, state)
			w.TestRender(nil)
			trigger := w.ResolveID(pullRequestToolsMenuButtonID)
			if len(trigger) == 0 {
				t.Fatal("pull request tools menu trigger missing")
			}
			if err := w.TestClick(trigger[0]); err != nil {
				t.Fatal(err)
			}
			waitPullRequestToolsUI(t, w, func() bool {
				_, entry, known := state.reviewToolsCacheEntry()
				return known && entry.loaded && !entry.loading
			}, "pull request tool discovery did not finish")
			_, entry, _ := state.reviewToolsCacheEntry()
			if entry.err != nil {
				t.Fatalf("discovery error: %v", entry.err)
			}
			layout := w.TestRender(nil)
			wantLabel := "Run " + tc.manager + " install"
			if !portsTestHasText(layout, wantLabel) {
				t.Fatalf("tools menu missing %q: %+v", wantLabel, layout)
			}
			if _, err := os.Stat(filepath.Join(f.appData, "pull-request-worktrees")); !os.IsNotExist(err) {
				t.Fatalf("opening the menu provisioned a checkout: %v", err)
			}
		})
	}
}

func TestPullRequestToolsMenuShowsLockfileErrorInReviewNotice(t *testing.T) {
	f := setupPullRequestToolsFixture(t)
	state := pullRequestToolsReviewState(f.dbPath, f.head)

	bin := t.TempDir()
	toolLog := filepath.Join(t.TempDir(), "tools.log")
	writeFakePullRequestExecutable(t, filepath.Join(bin, "npm"), "npm", toolLog, 0)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	checkout, err := ensurePullRequestToolCheckout(f.appData, f.repo, "r1", "acme/repo", 42, f.head, pullRequestHeadRunner(f.head, nil))
	if err != nil {
		t.Fatal(err)
	}
	w := pullRequestReviewTestWindow(t, state)
	t.Cleanup(func() {
		state.closePullRequestToolTerminal()
		state.closeWorkToolTerminals()
	})
	w.TestRender(nil)
	trigger := w.ResolveID(pullRequestToolsMenuButtonID)
	if len(trigger) == 0 {
		t.Fatal("pull request tools menu trigger missing")
	}
	if err := w.TestClick(trigger[0]); err != nil {
		t.Fatal(err)
	}
	waitPullRequestToolsUI(t, w, func() bool {
		_, entry, known := state.reviewToolsCacheEntry()
		return known && entry.loaded && !entry.loading
	}, "pull request tool discovery did not finish")
	target := filepath.Join(t.TempDir(), "outside.lock")
	featureWriteFile(t, target, "")
	if err := os.Symlink(target, filepath.Join(checkout, "yarn.lock")); err != nil {
		t.Fatal(err)
	}
	buildID := stableWidgetID("pr-tools-npm", "\x00build")
	buildIDs := w.ResolveID(buildID)
	if len(buildIDs) == 0 {
		t.Fatalf("build menu item %q missing", buildID)
	}
	if err := w.TestClick(buildIDs[0]); err != nil {
		t.Fatal(err)
	}
	waitPullRequestToolsUI(t, w, func() bool {
		r := &state.pullRequests.review
		return !r.tools.busy && r.tools.error != nil
	}, "symlinked lockfile launch did not fail")
	reviewTools := state.pullRequests.review.tools
	if !strings.Contains(reviewTools.error.Error(), "symbolic link") {
		t.Fatalf("lockfile launch error = %v", reviewTools.error)
	}
	if len(state.toolTerminals) != 0 {
		t.Fatal("symlinked lockfile started a tool terminal")
	}
	layout := w.TestRender(nil)
	if !portsTestHasText(layout, reviewTools.error.Error()) {
		t.Fatalf("review page missing lockfile error notice: %+v", layout)
	}
}
