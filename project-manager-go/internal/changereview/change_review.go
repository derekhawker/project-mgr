package changereview

import (
	"bytes"
	"context"
	"database/sql"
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
	"unicode/utf8"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	gitcli "github.com/derekhawker/project-mgr/project-manager-go/internal/gitcli"
	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
)

// Review data types mirror the Tauri response contract.

type ReviewFile struct {
	Path         string        `json:"path"`
	OldPath      string        `json:"oldPath,omitempty"`
	Layers       []ReviewLayer `json:"layers"`
	Status       string        `json:"status"`
	StatusDetail string        `json:"statusDetail,omitempty"`
	ChangeSource string        `json:"changeSource"`
	Diff         *string       `json:"diff"`
	DiffError    *string       `json:"diffError"`
	Viewed       bool          `json:"viewed"`
}

type ReviewRepository struct {
	RepositoryID     string                 `json:"repositoryId"`
	Name             string                 `json:"name"`
	Path             string                 `json:"path"`
	ComparisonTarget *string                `json:"comparisonTarget"`
	MergeBase        *string                `json:"mergeBase"`
	ComparisonError  *string                `json:"comparisonError"`
	Files            []ReviewFile           `json:"files"`
	PathOverrides    []PathCategoryOverride `json:"pathOverrides"`
}

type ReviewViewState struct {
	HeadCommit  string   `json:"headCommit"`
	ViewedFiles []string `json:"viewedFiles"`
}

func StrPointer(value string) *string { return &value }

func NilContext() context.Context { return context.Background() }

func AppendComparisonWarning(existing **string, warning string) {
	if *existing == nil || **existing == "" {
		*existing = StrPointer(warning)
		return
	}
	*existing = StrPointer(**existing + " " + warning)
}

// ---- Classification -------------------------------------------------------

var SourceExtensions = map[string]bool{
	"rs": true, "go": true, "js": true, "jsx": true, "mjs": true, "cjs": true,
	"ts": true, "tsx": true, "mts": true, "cts": true, "css": true, "scss": true,
	"sass": true, "less": true, "html": true, "htm": true, "vue": true, "svelte": true,
	"astro": true, "py": true, "pyi": true, "java": true, "kt": true, "kts": true,
	"swift": true, "c": true, "h": true, "cc": true, "hh": true, "cpp": true,
	"hpp": true, "cxx": true, "hxx": true, "cs": true, "fs": true, "fsx": true,
	"php": true, "rb": true, "r": true, "scala": true, "sc": true, "clj": true,
	"cljs": true, "cljc": true, "ex": true, "exs": true, "erl": true, "hrl": true,
	"hs": true, "lhs": true, "lua": true, "sql": true, "pl": true, "pm": true,
}

func IsSourceExtension(extension string, ok bool) bool {
	return ok && SourceExtensions[extension]
}

var LockfileBasenames = map[string]bool{
	"package-lock.json": true, "npm-shrinkwrap.json": true, "pnpm-lock.yaml": true,
	"yarn.lock": true, "cargo.lock": true, "go.sum": true, "poetry.lock": true,
	"pipfile.lock": true, "composer.lock": true, "gemfile.lock": true, "mix.lock": true,
	"bun.lock": true, "bun.lockb": true, "deno.lock": true, "gradle.lockfile": true,
	"packages.lock.json": true,
}

func IsAgentAssetPath(components []string, basename string) bool {
	if basename == "agents.md" || basename == "claude.md" {
		return true
	}
	for index := 0; index+1 < len(components); index++ {
		first, second := components[index], components[index+1]
		if first == ".agents" && (second == "skills" || second == "rules") {
			return true
		}
		if first == ".claude" && (second == "agents" || second == "skills" || second == "commands") {
			return true
		}
		if first == ".claude-plugin" && (second == "plugin.json" || second == "marketplace.json") {
			return true
		}
		if first == ".opencode" && (second == "agents" || second == "skills" || second == "commands" || second == "plugins" || second == "references" || second == "comm") {
			return true
		}
	}
	if len(components) >= 2 && components[0] == "opencode" && (components[1] == "agents" || components[1] == "skills" || components[1] == "references" || components[1] == "plugins") {
		return true
	}
	for index := 0; index+2 < len(components); index++ {
		if components[index] == "plugins" && components[index+1] == ".opencode" &&
			(components[index+2] == "agents" || components[index+2] == "skills" || components[index+2] == "commands" || components[index+2] == "plugins" || components[index+2] == "references" || components[index+2] == "comm") {
			return true
		}
	}
	return false
}

func ClassifyLayers(path, _ string) []ReviewLayer {
	normalized := strings.ReplaceAll(path, "\\", "/")
	lower := strings.ToLower(normalized)
	basename := lower
	if slash := strings.LastIndexByte(lower, '/'); slash >= 0 {
		basename = lower[slash+1:]
	}
	components := strings.Split(lower, "/")
	extension, extensionOK := "", false
	if dot := strings.LastIndexByte(basename, '.'); dot >= 0 {
		extension, extensionOK = basename[dot+1:], true
	}
	lastPart := basename
	if dot := strings.LastIndexByte(basename, '.'); dot >= 0 {
		lastPart = basename[dot+1:]
	}
	hasComponent := func(values ...string) bool {
		for _, component := range components {
			for _, value := range values {
				if component == value {
					return true
				}
			}
		}
		return false
	}
	hasPrefix := func(prefix string) bool { return strings.HasPrefix(basename, prefix) }
	hasSuffix := func(suffix string) bool { return strings.HasSuffix(basename, suffix) }
	hasContain := func(part string) bool { return strings.Contains(basename, part) }

	var category ReviewLayer
	switch {
	case LockfileBasenames[basename]:
		category = LayerLockfiles
	case hasComponent("generated") || hasContain(".generated.") || hasSuffix("_generated.rs") ||
		hasSuffix("_generated.go") || hasSuffix(".pb.go") || hasSuffix(".gen.rs") || hasSuffix(".gen.go"):
		category = LayerGenerated
	case IsAgentAssetPath(components, basename):
		category = LayerAgentAssets
	case hasComponent("data", "fixture", "fixtures", "testdata"):
		category = LayerDataFixtures
	case hasComponent("test", "tests", "__tests__") || hasContain(".test.") || hasContain(".spec.") ||
		strings.HasPrefix(basename, ".stories.") || hasContain(".stories.") || hasSuffix("_test.go"):
		category = LayerTests
	case lastPart == "md" || lastPart == "mdx" || lastPart == "rst" || lastPart == "adoc" ||
		hasComponent("docs", "doc"):
		category = LayerDocs
	case basename == "agents.md" ||
		hasComponent(".github", ".buildkite", ".circleci", ".husky", ".vscode", ".devcontainer") ||
		hasComponent("capabilities") ||
		(hasComponent("scripts", "tools") && !IsSourceExtension(extension, extensionOK)) ||
		basename == "makefile" || basename == "gnumakefile" || basename == "justfile" ||
		basename == "dockerfile" || basename == "rustfmt.toml" || basename == "clippy.toml" ||
		basename == ".editorconfig" || basename == ".gitignore" || basename == ".gitattributes" ||
		basename == ".dockerignore" || basename == ".npmrc" || basename == ".nvmrc" ||
		basename == "tauri.conf.json" || basename == ".gitlab-ci.yml" || basename == ".pre-commit-config.yaml" ||
		hasPrefix("tsconfig") || hasPrefix("jsconfig") || hasPrefix("eslint.config."):
		category = LayerConfigCi
	case basename == "package.json" || basename == "cargo.toml" || basename == "go.mod" ||
		basename == "pyproject.toml" || basename == "requirements.txt" || basename == "gemfile" || basename == "composer.json":
		category = LayerDependencies
	case extensionOK && extension == "json":
		category = LayerDataFixtures
	case IsSourceExtension(extension, extensionOK):
		category = LayerSourceCode
	default:
		category = LayerOtherChanges
	}
	return []ReviewLayer{category}
}

func ClaudePluginComponentRoot(path string) (string, bool) {
	normalized := strings.ReplaceAll(path, "\\", "/")
	components := strings.Split(normalized, "/")
	if len(components) >= 4 && components[0] == "plugins" &&
		(components[2] == "agents" || components[2] == "skills" || components[2] == "commands") {
		return "plugins/" + components[1] + "/.claude-plugin/plugin.json", true
	}
	if len(components) >= 2 && (components[0] == "agents" || components[0] == "skills" || components[0] == "commands") {
		return ".claude-plugin/plugin.json", true
	}
	return "", false
}

func IsClaudePluginComponentPath(path string) bool {
	_, ok := ClaudePluginComponentRoot(path)
	return ok
}

func IsExplicitDataFixturePath(path string) bool {
	lower := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
	for _, part := range strings.Split(lower, "/") {
		if part == "data" || part == "fixture" || part == "fixtures" || part == "testdata" {
			return true
		}
	}
	return false
}

func IsGenericJSONFallback(path string) bool {
	normalized := strings.ReplaceAll(path, "\\", "/")
	basename := normalized
	if slash := strings.LastIndexByte(normalized, '/'); slash >= 0 {
		basename = normalized[slash+1:]
	}
	dot := strings.LastIndexByte(basename, '.')
	extensionOK := dot >= 0
	extension := ""
	if extensionOK {
		extension = basename[dot+1:]
	}
	return extensionOK && strings.EqualFold(extension, "json") && !IsExplicitDataFixturePath(path)
}

func ClassifyLayersWithInventory(path, diff string, inventory map[string]bool) []ReviewLayer {
	if manifest, ok := ClaudePluginComponentRoot(path); ok && inventory[manifest] {
		baseline := ClassifyLayers(path, diff)[0]
		if baseline == LayerLockfiles || baseline == LayerGenerated {
			return []ReviewLayer{baseline}
		}
		return []ReviewLayer{LayerAgentAssets}
	}
	return ClassifyLayers(path, diff)
}

func ClassifyLayersWithRules(path, diff string, rules []CompiledWorkspaceRule, generated bool, repositoryID string, overrides []PathCategoryOverride, inventory map[string]bool) []ReviewLayer {
	return ClassifyLayersWithPathRules(path, diff, rules, generated, repositoryID, overrides, inventory, nil)
}

func ClassifyLayersWithPathRules(path, diff string, rules []CompiledWorkspaceRule, generated bool, repositoryID string, overrides []PathCategoryOverride, inventory map[string]bool, pathRules []CompiledPathRule) []ReviewLayer {
	if category, ok := CustomPathRuleCategory(repositoryID, path, pathRules); ok {
		return []ReviewLayer{category}
	}
	if category, ok := CategoryOverrideForPath(repositoryID, path, overrides); ok {
		return []ReviewLayer{category}
	}
	baseline := ClassifyLayersWithInventory(path, diff, inventory)[0]
	if generated && baseline != LayerLockfiles {
		return []ReviewLayer{LayerGenerated}
	}
	normalized := strings.ReplaceAll(path, "\\", "/")
	firstMatching := func() (ReviewLayer, bool) {
		for index := range rules {
			if rules[index].matcher.Matches(normalized, generated) {
				return rules[index].category, true
			}
		}
		return "", false
	}
	if baseline == LayerDataFixtures && IsGenericJSONFallback(path) {
		if category, ok := firstMatching(); ok {
			return []ReviewLayer{category}
		}
		return []ReviewLayer{baseline}
	}
	if baseline != LayerSourceCode && baseline != LayerOtherChanges {
		return []ReviewLayer{baseline}
	}
	if category, ok := firstMatching(); ok {
		return []ReviewLayer{category}
	}
	return []ReviewLayer{baseline}
}

func ClassifyWorkspacePathWithGenerated(path string, rules []CompiledWorkspaceRule, generated bool) ReviewLayer {
	return ClassifyLayersWithRules(path, "", rules, generated, "", nil, map[string]bool{})[0]
}

func ClassifyWorkspacePathWithInventorySet(path string, rules []CompiledWorkspaceRule, generated bool, inventory map[string]bool) ReviewLayer {
	return ClassifyLayersWithRules(path, "", rules, generated, "", nil, inventory)[0]
}

func ClassifyWorkspacePathWithInventory(path string, rules []CompiledWorkspaceRule, generated bool, inventoryPaths []string) ReviewLayer {
	set := make(map[string]bool, len(inventoryPaths))
	for _, item := range inventoryPaths {
		set[item] = true
	}
	return ClassifyWorkspacePathWithInventorySet(path, rules, generated, set)
}

// ---- Git collection -------------------------------------------------------

func RunGit(path string, args ...string) ([]byte, error) {
	full := append([]string{"-C", path}, args...)
	command := exec.Command("git", full...)
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return nil, errors.New(strings.TrimSpace(stderr.String()))
		}
		return nil, fmt.Errorf("could not run Git: %v", err)
	}
	return output, nil
}

func ValidateChangeReviewRepoRoot(path string) (string, error) {
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	canonical, err = filepath.Abs(canonical)
	if err != nil {
		return "", err
	}
	rootBytes, err := RunGit(canonical, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	root, err := filepath.EvalSymlinks(strings.TrimSpace(string(rootBytes)))
	if err != nil {
		return "", err
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if filepath.Clean(root) != filepath.Clean(canonical) {
		return "", errors.New("Recorded path is not the repository root.")
	}
	return canonical, nil
}

func ResolveComparisonTarget(path string) (gitRef, label, mergeBase string, err error) {
	advertised := ""
	if bytesOut, advErr := RunGit(path, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); advErr == nil && utf8.Valid(bytesOut) {
		advertised = strings.TrimSpace(string(bytesOut))
	}
	if advertised == "origin/main" || advertised == "origin/master" {
		if _, verifyErr := RunGit(path, "rev-parse", "--verify", advertised+"^{commit}"); verifyErr == nil {
			base, baseErr := MergeBaseFor(path, advertised, advertised)
			return advertised, advertised, base, baseErr
		}
	}
	for _, target := range []string{"origin/main", "origin/master", "main", "master"} {
		if _, verifyErr := RunGit(path, "rev-parse", "--verify", target+"^{commit}"); verifyErr == nil {
			targetLabel := target
			if !strings.HasPrefix(target, "origin/") {
				targetLabel = "local " + target
			}
			base, baseErr := MergeBaseFor(path, target, targetLabel)
			return target, targetLabel, base, baseErr
		}
	}
	return "", "", "", errors.New("Cannot resolve origin/main, origin/master, local main, or local master")
}

func MergeBaseFor(path, gitRef, label string) (string, error) {
	output, err := RunGit(path, "merge-base", gitRef, "HEAD")
	mergeBase := ""
	if err == nil {
		mergeBase = strings.TrimSpace(string(output))
	}
	if err != nil || mergeBase == "" {
		return "", fmt.Errorf("Could not find a merge base between %s and HEAD.", label)
	}
	return mergeBase, nil
}

const PrInspectionError = "Could not inspect pull request objects. Ensure the repository has complete objects (fetch missing objects in the partial clone) and Git supports --no-lazy-fetch, then try again."

func GeneratedAttributePaths(root string, files []string) (map[string]bool, error) {
	return GeneratedAttributePathsAt(root, "HEAD", files)
}

func GeneratedAttributePathsAt(root, source string, files []string) (map[string]bool, error) {
	return GeneratedAttributePathsAtWithOptions(root, source, files, false)
}

func GeneratedAttributePathsAtWithOptions(root, source string, files []string, noReplaceObjects bool) (map[string]bool, error) {
	result := map[string]bool{}
	if len(files) == 0 {
		return result, nil
	}
	var input bytes.Buffer
	for _, file := range files {
		input.WriteString(file)
		input.WriteByte(0)
	}
	// Match Tauri: pull request inspection must never lazy-fetch missing
	// partial-clone objects while reading attributes at the pinned head. Use
	// the same hardened Git command line and environment as other PR
	// inspection, and bound the child with a timeout and process group.
	args := gitcli.GitInspectionArgs(root, noReplaceObjects, "check-attr", "--source", source, "-z", "linguist-generated", "--stdin")
	command := exec.Command("git", args...)
	command.Env = gitcli.GitInspectionEnvFor(noReplaceObjects, noReplaceObjects)
	output, err := gitcli.RunBoundedCommandWithInput(command, 30*time.Second, 8*1024*1024, input.Bytes(),
		"Could not inspect generated attributes at the analyzed ref.",
		GeneratedAttributeFailure(noReplaceObjects, PrInspectionError, "Could not inspect generated attributes at the analyzed ref."),
		GeneratedAttributeFailure(noReplaceObjects, PrInspectionError, "Could not inspect generated attributes at the analyzed ref."),
		"Could not read generated-attribute inspection results.",
		"Could not read generated-attribute inspection results.")
	if err != nil {
		return nil, err
	}
	parts := bytes.Split(output, []byte{0})
	for index := 0; index+2 < len(parts); index += 3 {
		if string(parts[index+1]) == "linguist-generated" && string(parts[index+2]) == "set" {
			result[strings.ToValidUTF8(string(parts[index]), "�")] = true
		}
	}
	return result, nil
}

// generatedAttributeFailure maps command failures to the PR inspection
// contract when replacement objects are disabled, while keeping the regular
// Change Review wording otherwise.
func GeneratedAttributeFailure(noReplaceObjects bool, inspectionMessage, regularMessage string) string {
	if noReplaceObjects {
		return inspectionMessage
	}
	return regularMessage
}

func IsBinaryPatch(text string) bool {
	for _, line := range RustLines(text) {
		if strings.HasPrefix(line, "@@ ") {
			break
		}
		if strings.HasPrefix(line, "Binary files ") || line == "GIT binary patch" {
			return true
		}
	}
	return false
}

func RustLines(text string) []string {
	if text == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for index := range lines {
		lines[index] = strings.TrimSuffix(lines[index], "\r")
	}
	return lines
}

// reviewPathComponents approximates Rust Path::components for the
// repository-relative paths accepted by Change Review: only normal components
// are allowed. Empty interior separators are normalized away.
func ReviewPathComponents(file string) ([]string, bool) {
	if file == "" || strings.HasPrefix(file, "/") || strings.ContainsRune(file, 0) {
		return nil, false
	}
	var components []string
	raw := strings.Split(file, "/")
	for index, part := range raw {
		if part == "" {
			continue
		}
		if part == "." {
			if index == 0 {
				return nil, false
			}
			continue
		}
		if part == ".." {
			return nil, false
		}
		components = append(components, part)
	}
	if len(components) == 0 {
		return nil, false
	}
	return components, true
}

func ValidReviewRelativePath(file string, maxBytes int) bool {
	if len(file) > maxBytes {
		return false
	}
	_, ok := ReviewPathComponents(file)
	return ok
}

func UntrackedDiffFor(root, file string) (*string, *string) {
	components, ok := ReviewPathComponents(file)
	if !ok {
		return nil, StrPointer("Invalid repository-relative file path.")
	}
	ancestor := root
	for _, part := range components {
		ancestor = filepath.Join(ancestor, part)
		if metadata, err := os.Lstat(ancestor); err == nil && metadata.Mode()&os.ModeSymlink != 0 {
			return nil, StrPointer("Symbolic links are not included as text diffs.")
		}
	}
	filePath := filepath.Join(root, filepath.Join(components...))
	// Open without following a final symlink and without blocking on a FIFO
	// or other special file; metadata and bounded reads reject oversized or
	// non-regular inputs safely.
	handle, err := os.OpenFile(filePath, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, StrPointer("Symbolic links are not included as text diffs.")
		}
		if errors.Is(err, syscall.ENXIO) {
			return nil, StrPointer("Symbolic links or special files are not included as text diffs.")
		}
		return nil, StrPointer("Could not read file: " + err.Error())
	}
	metadata, err := handle.Stat()
	if err != nil {
		_ = handle.Close()
		return nil, StrPointer("Could not read file: " + err.Error())
	}
	if !metadata.Mode().IsRegular() {
		_ = handle.Close()
		return nil, StrPointer("Symbolic links or special files are not included as text diffs.")
	}
	if metadata.Size() > 1024*1024 {
		_ = handle.Close()
		return nil, StrPointer("File is larger than 1 MiB; text diff unavailable.")
	}
	data, err := io.ReadAll(io.LimitReader(handle, 1024*1024+1))
	_ = handle.Close()
	if err != nil {
		return nil, StrPointer("Could not read file: " + err.Error())
	}
	if len(data) > 1024*1024 {
		return nil, StrPointer("File is larger than 1 MiB; text diff unavailable.")
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return nil, StrPointer("Binary file; text diff unavailable.")
	}
	if !utf8.Valid(data) {
		return nil, StrPointer("File is not UTF-8 text; text diff unavailable.")
	}
	text := string(data)
	lines := RustLines(text)
	var builder strings.Builder
	builder.WriteString("--- /dev/null\n+++ b/")
	builder.WriteString(file)
	builder.WriteString(fmt.Sprintf("\n@@ -0,0 +1,%d @@\n", len(lines)))
	for _, line := range lines {
		builder.WriteByte('+')
		builder.WriteString(line)
		builder.WriteByte('\n')
	}
	return StrPointer(builder.String()), nil
}

func DiffFor(root, file, oldPath, status string, oldRef, newRef *string) (*string, *string) {
	if status == "untracked" {
		return UntrackedDiffFor(root, file)
	}
	if oldRef == nil {
		return nil, StrPointer("Diff unavailable because the comparison base could not be resolved.")
	}
	args := []string{"--no-pager", "diff", "--no-ext-diff", "--find-renames", "--no-color", "--unified=3", *oldRef}
	if newRef != nil {
		args = append(args, *newRef)
	}
	args = append(args, "--", ":(literal)"+file)
	if oldPath != "" && oldPath != file {
		args = append(args, ":(literal)"+oldPath)
	}
	output, err := RunGit(root, args...)
	if err != nil {
		return nil, StrPointer(err.Error())
	}
	if !utf8.Valid(output) {
		return nil, StrPointer("Binary or non-text file; text diff unavailable.")
	}
	text := string(output)
	if IsBinaryPatch(text) {
		return nil, StrPointer("Binary file; text diff unavailable.")
	}
	if text == "" && status == "conflicted" {
		targetLabel := "working tree"
		if newRef != nil {
			targetLabel = *newRef
		}
		return nil, StrPointer("Conflict has no text diff against " + targetLabel + ".")
	}
	return StrPointer(text), nil
}

func StatusWord(code string) string {
	switch code {
	case "A":
		return "new file"
	case "D":
		return "deletion"
	case "R":
		return "rename"
	case "C":
		return "copy"
	case "T":
		return "type change"
	default:
		return "modification"
	}
}

// classifyWorkingStatus converts porcelain XY state into a concise status and
// a readable stage context. The two-character state is preserved until both
// staging and working-tree parts have been inspected.
func ClassifyWorkingStatus(raw string) (status, detail string) {
	if len(raw) < 2 {
		raw = raw + strings.Repeat(" ", 2-len(raw))
	}
	xy := raw[:2]
	trimmed := strings.TrimSpace(xy)
	switch trimmed {
	case "??":
		return "untracked", "Untracked file"
	case "UU", "AA", "DD", "AU", "UA", "DU", "UD":
		return "conflicted", "Merge conflict"
	case "":
		return "changed", "Working tree change"
	}
	if trimmed == "!!" {
		return "changed", "Ignored file"
	}
	code := string(trimmed[0])
	x, y := xy[0], xy[1]
	staged := x != ' ' && x != '?'
	unstaged := y != ' ' && y != '?'
	if x == '?' && y == '?' {
		staged, unstaged = false, false
	}
	switch {
	case staged && unstaged:
		detail = "Staged and unstaged changes"
	case staged:
		detail = "Staged " + StatusWord(code)
	case unstaged:
		detail = "Unstaged " + StatusWord(code)
	default:
		detail = "Working tree " + StatusWord(code)
	}
	return code, detail
}

func CurrentHeadCommit(root string) (string, error) {
	output, err := RunGit(root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "unborn", nil
	}
	revision := strings.TrimSpace(string(output))
	if revision == "" {
		return "", errors.New("Could not resolve the current repository commit.")
	}
	return revision, nil
}

func SortedMapKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func ReviewRepositoryWithRulesAndOverrides(repositoryID, name, path string, rules []CompiledWorkspaceRule, overrides []PathCategoryOverride, pathRules []CompiledPathRule) ReviewRepository {
	customRules := pathRules
	canonical := path
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		if abs, absErr := filepath.Abs(resolved); absErr == nil {
			canonical = abs
		} else {
			canonical = resolved
		}
	}
	filteredOverrides := make([]PathCategoryOverride, 0)
	for _, entry := range overrides {
		if entry.RepositoryID == repositoryID {
			filteredOverrides = append(filteredOverrides, entry)
		}
	}
	result := ReviewRepository{
		RepositoryID: repositoryID, Name: name, Path: canonical,
		Files: []ReviewFile{}, PathOverrides: filteredOverrides,
	}
	if _, err := ValidateChangeReviewRepoRoot(path); err != nil {
		result.ComparisonError = StrPointer("Recorded repository directory is unavailable or is not a Git repository.")
		return result
	}
	_, label, mergeBase, targetErr := ResolveComparisonTarget(path)
	var mergeBasePtr *string
	if targetErr != nil {
		result.ComparisonError = StrPointer(targetErr.Error())
	} else {
		result.ComparisonTarget = StrPointer(label)
		result.MergeBase = StrPointer(mergeBase)
		mergeBasePtr = StrPointer(mergeBase)
	}
	branchFiles := map[string]string{}
	branchDetails := map[string]string{}
	branchOldPaths := map[string]string{}
	if mergeBasePtr != nil {
		if names, err := RunGit(path, "diff", "--name-status", "-z", "--find-renames", mergeBase, "HEAD", "--"); err == nil {
			entries := bytes.Split(names, []byte{0})
			for index := 0; index < len(entries); {
				rawStatus := strings.TrimSpace(strings.ToValidUTF8(string(entries[index]), "\uFFFD"))
				if rawStatus == "" {
					index++
					continue
				}
				code := rawStatus[:1]
				if (code == "R" || code == "C") && index+2 < len(entries) {
					oldFile := strings.ToValidUTF8(string(entries[index+1]), "\uFFFD")
					file := strings.ToValidUTF8(string(entries[index+2]), "\uFFFD")
					if file != "" {
						branchFiles[file] = code
						detail := "Committed " + StatusWord(code)
						if oldFile != "" && oldFile != file {
							branchOldPaths[file] = oldFile
							detail += " from " + oldFile
						}
						branchDetails[file] = detail
					}
					index += 3
					continue
				}
				if index+1 < len(entries) {
					file := strings.ToValidUTF8(string(entries[index+1]), "\uFFFD")
					if file != "" {
						branchFiles[file] = code
						branchDetails[file] = "Committed " + StatusWord(code)
					}
					index += 2
					continue
				}
				index++
			}
		} else if names, err := RunGit(path, "diff", "--name-only", "-z", "--no-renames", mergeBase, "HEAD", "--"); err == nil {
			for _, name := range bytes.Split(names, []byte{0}) {
				if len(name) > 0 {
					file := strings.ToValidUTF8(string(name), "\uFFFD")
					branchFiles[file] = "changed"
					branchDetails[file] = "Committed change"
				}
			}
		}
	}
	type workingChange struct{ status, detail, oldPath string }
	workingFiles := map[string]workingChange{}
	if status, err := RunGit(path, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--renames"); err == nil {
		entries := bytes.Split(status, []byte{0})
		for index := 0; index < len(entries); index++ {
			entry := entries[index]
			if len(entry) < 4 {
				continue
			}
			xy := strings.ToValidUTF8(string(entry[:2]), "\uFFFD")
			file := strings.ToValidUTF8(string(entry[3:]), "\uFFFD")
			state, detail := ClassifyWorkingStatus(xy)
			change := workingChange{status: state, detail: detail}
			if strings.ContainsAny(strings.TrimSpace(xy), "RC") && index+1 < len(entries) {
				oldFile := strings.ToValidUTF8(string(entries[index+1]), "\uFFFD")
				if oldFile != "" && oldFile != file {
					change.oldPath = oldFile
					change.detail += " from " + oldFile
				}
				index++
			}
			workingFiles[file] = change
		}
	}
	branchKeys := SortedMapKeys(branchFiles)
	workingKeys := make([]string, 0, len(workingFiles))
	for file := range workingFiles {
		workingKeys = append(workingKeys, file)
	}
	sort.Strings(workingKeys)
	generatedInput := append(append([]string{}, branchKeys...), workingKeys...)
	generatedPaths, generatedErr := GeneratedAttributePaths(path, generatedInput)
	if generatedErr != nil {
		AppendComparisonWarning(&result.ComparisonError, "Generated-file classification unavailable: "+generatedErr.Error())
		generatedPaths = map[string]bool{}
	}
	trackedOutput, trackedErr := RunGit(path, "ls-tree", "-r", "--name-only", "-z", "HEAD")
	if trackedErr != nil {
		trackedOutput, _ = RunGit(path, "ls-files", "--cached", "-z")
	}
	inventory := map[string]bool{}
	for _, entry := range bytes.Split(trackedOutput, []byte{0}) {
		if len(entry) > 0 {
			inventory[strings.ToValidUTF8(string(entry), "\uFFFD")] = true
		}
	}
	for file := range branchFiles {
		inventory[file] = true
	}
	for file := range workingFiles {
		inventory[file] = true
	}
	for file := range inventory {
		if _, err := os.Lstat(filepath.Join(path, filepath.FromSlash(file))); err != nil {
			delete(inventory, file)
		}
	}
	files := make([]ReviewFile, 0, len(branchKeys)+len(workingKeys))
	for _, file := range branchKeys {
		status := branchFiles[file]
		oldPath := branchOldPaths[file]
		diff, diffError := DiffFor(path, file, oldPath, status, mergeBasePtr, StrPointer("HEAD"))
		files = append(files, ReviewFile{
			Path: file, OldPath: oldPath, Status: status, StatusDetail: branchDetails[file], ChangeSource: "branch", Diff: diff, DiffError: diffError,
			Layers: ClassifyLayersWithPathRules(file, DerefDiff(diff), rules, generatedPaths[file], repositoryID, overrides, inventory, customRules),
		})
	}
	for _, file := range workingKeys {
		change := workingFiles[file]
		status := change.status
		var diff *string
		var diffError *string
		if status == "conflicted" {
			diffError = StrPointer("Conflict has no text diff while unresolved.")
		} else {
			diff, diffError = DiffFor(path, file, change.oldPath, status, StrPointer("HEAD"), nil)
		}
		files = append(files, ReviewFile{
			Path: file, OldPath: change.oldPath, Status: status, StatusDetail: change.detail, ChangeSource: "workingTree", Diff: diff, DiffError: diffError,
			Layers: ClassifyLayersWithPathRules(file, DerefDiff(diff), rules, generatedPaths[file], repositoryID, overrides, inventory, customRules),
		})
	}
	result.Files = files
	return result
}

func DerefDiff(diff *string) string {
	if diff == nil {
		return ""
	}
	return *diff
}

// ---- Ticket context and persisted view state -----------------------------

type TicketReviewContext struct {
	Worktree *ticketfiles.TicketWorktreePath
	Verified []ChangeReviewBinding
}

func SelectedTicketReviewContext(dbPath, appData, workspaceID, filename string) (TicketReviewContext, error) {
	absolute, err := filepath.Abs(dbPath)
	if err != nil {
		return TicketReviewContext{}, err
	}
	uri, err := managementdb.SqliteFileURI(absolute, "mode=ro")
	if err != nil {
		return TicketReviewContext{}, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return TicketReviewContext{}, err
	}
	defer db.Close()
	var id, slug, kind, status string
	err = db.QueryRow(`SELECT id, slug, kind, status FROM workspaces WHERE id = ?`, workspaceID).Scan(&id, &slug, &kind, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return TicketReviewContext{}, errors.New("Workspace was not found.")
	}
	if err != nil {
		return TicketReviewContext{}, err
	}
	if kind != "regular" || status != "active" {
		return TicketReviewContext{}, errors.New("A selected ticket in an active regular Workspace is required.")
	}
	if slug == "" || slug == "." || slug == ".." || strings.ContainsAny(slug, `/\`) {
		return TicketReviewContext{}, errors.New("Invalid Workspace ticket filename")
	}
	ticketDirectory := filepath.Join(appData, "workspace-tickets", slug)
	ticketPath, err := ticketfiles.CanonicalTicket(ticketDirectory, filename)
	if err != nil {
		return TicketReviewContext{}, err
	}
	bindings, err := ReadChangeReviewBindings(dbPath, workspaceID)
	if err != nil {
		return TicketReviewContext{}, err
	}
	var verified []ChangeReviewBinding
	for _, binding := range bindings {
		if binding.Status != "verified" {
			continue
		}
		if repository, repoErr := ValidateChangeReviewRepoRoot(binding.CheckoutPath); repoErr == nil {
			if app.PathWithin(ticketPath, repository) || ticketPath == repository {
				return TicketReviewContext{}, errors.New("Workspace ticket storage must be outside the repository.")
			}
		}
		verified = append(verified, binding)
	}
	if len(verified) == 0 {
		return TicketReviewContext{}, errors.New("Workspace has no verified repositories for Change Review.")
	}
	data, err := os.ReadFile(ticketPath)
	if err != nil {
		return TicketReviewContext{}, fmt.Errorf("Could not read ticket: %v", err)
	}
	worktree, err := ticketfiles.TicketWorktree(string(data))
	if err != nil {
		return TicketReviewContext{}, err
	}
	return TicketReviewContext{Worktree: worktree, Verified: verified}, nil
}

func ReviewDirectoryForBinding(binding ChangeReviewBinding, worktree *ticketfiles.TicketWorktreePath, single bool) (string, error) {
	repository, err := ValidateChangeReviewRepoRoot(binding.CheckoutPath)
	if err != nil {
		return "", err
	}
	if worktree == nil {
		return repository, nil
	}
	if single {
		return ticketfiles.ResolveTicketDirectory(repository, worktree)
	}
	same, err := ticketfiles.SameGitRepository(repository, worktree.Path)
	if err != nil || !same {
		return repository, nil
	}
	return ticketfiles.ResolveTicketDirectory(repository, worktree)
}

func TicketReviewRepositoryDirectory(ctx TicketReviewContext, repositoryID string) (string, error) {
	for _, binding := range ctx.Verified {
		if binding.RepositoryID != repositoryID {
			continue
		}
		return ReviewDirectoryForBinding(binding, ctx.Worktree, len(ctx.Verified) == 1)
	}
	return "", errors.New("Repository does not belong to the selected ticket's Workspace.")
}

func EnsureChangeReviewTables(db *sql.DB) error {
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS change_review_repository_state (
		workspace_id TEXT NOT NULL,
		ticket_filename TEXT NOT NULL,
		repository_id TEXT NOT NULL,
		head_commit TEXT NOT NULL,
		updated_at INTEGER NOT NULL,
		PRIMARY KEY (workspace_id, ticket_filename, repository_id)
	)`); err != nil {
		return err
	}
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS change_review_viewed_files (
		workspace_id TEXT NOT NULL,
		ticket_filename TEXT NOT NULL,
		repository_id TEXT NOT NULL,
		path TEXT NOT NULL,
		PRIMARY KEY (workspace_id, ticket_filename, repository_id, path),
		FOREIGN KEY (workspace_id, ticket_filename, repository_id)
			REFERENCES change_review_repository_state(workspace_id, ticket_filename, repository_id)
			ON DELETE CASCADE
	)`)
	return err
}

func SyncChangeReviewStateIn(conn *sql.Conn, workspaceID, ticketFilename, repositoryID, headCommit string) ([]string, error) {
	var current string
	err := conn.QueryRowContext(NilContext(), `SELECT head_commit FROM change_review_repository_state
		WHERE workspace_id = ? AND ticket_filename = ? AND repository_id = ?`,
		workspaceID, ticketFilename, repositoryID).Scan(&current)
	now := time.Now().UnixMilli()
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if _, err := conn.ExecContext(NilContext(), `INSERT INTO change_review_repository_state
			(workspace_id, ticket_filename, repository_id, head_commit, updated_at)
			VALUES (?, ?, ?, ?, ?)`, workspaceID, ticketFilename, repositoryID, headCommit, now); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	case current != headCommit:
		if _, err := conn.ExecContext(NilContext(), `UPDATE change_review_repository_state SET head_commit = ?, updated_at = ?
			WHERE workspace_id = ? AND ticket_filename = ? AND repository_id = ?`, headCommit, now, workspaceID, ticketFilename, repositoryID); err != nil {
			return nil, err
		}
		if _, err := conn.ExecContext(NilContext(), `DELETE FROM change_review_viewed_files
			WHERE workspace_id = ? AND ticket_filename = ? AND repository_id = ?`, workspaceID, ticketFilename, repositoryID); err != nil {
			return nil, err
		}
	}
	rows, err := conn.QueryContext(NilContext(), `SELECT path FROM change_review_viewed_files
		WHERE workspace_id = ? AND ticket_filename = ? AND repository_id = ? ORDER BY path`,
		workspaceID, ticketFilename, repositoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	viewed := []string{}
	for rows.Next() {
		var path string
		if err := rows.Scan(&path); err != nil {
			return nil, err
		}
		viewed = append(viewed, path)
	}
	return viewed, rows.Err()
}

func WithChangeReviewDB(dbPath string, fn func(*sql.Conn) error) error {
	uri, err := managementdb.SqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := EnsureChangeReviewTables(db); err != nil {
		return err
	}
	conn, err := db.Conn(NilContext())
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(NilContext(), "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(NilContext(), "ROLLBACK")
		}
	}()
	if err := fn(conn); err != nil {
		return err
	}
	if _, err := conn.ExecContext(NilContext(), "COMMIT"); err != nil {
		return err
	}
	committed = true
	return nil
}

func SyncChangeReviewState(dbPath, workspaceID, ticketFilename, repositoryID, headCommit string) ([]string, error) {
	var viewed []string
	err := WithChangeReviewDB(dbPath, func(conn *sql.Conn) error {
		var err error
		viewed, err = SyncChangeReviewStateIn(conn, workspaceID, ticketFilename, repositoryID, headCommit)
		return err
	})
	return viewed, err
}

func SetChangeReviewFileViewed(dbPath, workspaceID, ticketFilename, repositoryID, path string, viewed bool) (ReviewViewState, error) {
	var result ReviewViewState
	err := WithChangeReviewDB(dbPath, func(conn *sql.Conn) error {
		// caller already synced to head; read stored head to keep state coherent
		var head string
		if err := conn.QueryRowContext(NilContext(), `SELECT head_commit FROM change_review_repository_state
			WHERE workspace_id = ? AND ticket_filename = ? AND repository_id = ?`,
			workspaceID, ticketFilename, repositoryID).Scan(&head); err != nil {
			return err
		}
		if viewed {
			if _, err := conn.ExecContext(NilContext(), `INSERT OR IGNORE INTO change_review_viewed_files
				(workspace_id, ticket_filename, repository_id, path) VALUES (?, ?, ?, ?)`,
				workspaceID, ticketFilename, repositoryID, path); err != nil {
				return err
			}
		} else {
			if _, err := conn.ExecContext(NilContext(), `DELETE FROM change_review_viewed_files
				WHERE workspace_id = ? AND ticket_filename = ? AND repository_id = ? AND path = ?`,
				workspaceID, ticketFilename, repositoryID, path); err != nil {
				return err
			}
		}
		viewedFiles, err := SyncChangeReviewStateIn(conn, workspaceID, ticketFilename, repositoryID, head)
		if err != nil {
			return err
		}
		result = ReviewViewState{HeadCommit: head, ViewedFiles: viewedFiles}
		return nil
	})
	return result, err
}

func SetTicketFileViewed(dbPath, appData, workspaceID, ticketFilename, repositoryID, file string, viewed bool) (ReviewViewState, error) {
	if !ValidReviewRelativePath(file, 4096) {
		return ReviewViewState{}, errors.New("Invalid repository-relative file path.")
	}
	if ticketFilename == "" {
		return ReviewViewState{}, errors.New("Select a ticket before reviewing files.")
	}
	ctx, err := SelectedTicketReviewContext(dbPath, appData, workspaceID, ticketFilename)
	if err != nil {
		return ReviewViewState{}, err
	}
	directory, err := TicketReviewRepositoryDirectory(ctx, repositoryID)
	if err != nil {
		return ReviewViewState{}, err
	}
	head, err := CurrentHeadCommit(directory)
	if err != nil {
		return ReviewViewState{}, err
	}
	if _, err := SyncChangeReviewState(dbPath, workspaceID, ticketFilename, repositoryID, head); err != nil {
		return ReviewViewState{}, err
	}
	return SetChangeReviewFileViewed(dbPath, workspaceID, ticketFilename, repositoryID, file, viewed)
}

type ChangeReviewSnapshot struct {
	Repos        []ReviewRepository
	Rules        *StoredRules
	RulesErr     error
	PathRules    []PathPatternRule
	PathRulesErr error
}

func LoadChangeReviewWithSnapshot(dbPath, appData, workspaceID, ticketFilename string) (ChangeReviewSnapshot, error) {
	if ticketFilename == "" {
		return ChangeReviewSnapshot{}, errors.New("Select a ticket before opening Workspace tools.")
	}
	ctx, err := SelectedTicketReviewContext(dbPath, appData, workspaceID, ticketFilename)
	if err != nil {
		return ChangeReviewSnapshot{}, err
	}
	var compiled []CompiledWorkspaceRule
	var warnings []string
	stored, rulesErr := LoadRules(appData, workspaceID)
	if rulesErr != nil {
		warnings = append(warnings, rulesErr.Error())
	} else if stored != nil {
		compiled, err = CompileMatchers(stored.WorkspaceRules)
		if err != nil {
			warnings = append(warnings, err.Error())
			compiled = nil
		}
	}
	pathRules, pathRulesErr := LoadPathRules(appData, workspaceID)
	var compiledPathRules []CompiledPathRule
	if pathRulesErr != nil {
		warnings = append(warnings, "Saved Workspace path rules are unavailable: "+pathRulesErr.Error())
	} else if len(pathRules) > 0 {
		compiledPathRules, err = CompilePathRules(pathRules)
		if err != nil {
			warnings = append(warnings, "Saved Workspace path rules are invalid: "+err.Error())
			compiledPathRules = nil
		}
	}
	overrides, overrideErr := LoadOverrides(appData, workspaceID)
	if overrideErr != nil {
		warnings = append(warnings, "Saved Workspace path overrides are unavailable: "+overrideErr.Error())
		overrides = []PathCategoryOverride{}
	}
	repositories := make([]ReviewRepository, 0, len(ctx.Verified))
	for _, binding := range ctx.Verified {
		directory, dirErr := ReviewDirectoryForBinding(binding, ctx.Worktree, len(ctx.Verified) == 1)
		if dirErr != nil {
			filteredOverrides := make([]PathCategoryOverride, 0)
			for _, entry := range overrides {
				if entry.RepositoryID == binding.RepositoryID {
					filteredOverrides = append(filteredOverrides, entry)
				}
			}
			repositories = append(repositories, ReviewRepository{
				RepositoryID: binding.RepositoryID, Name: binding.Name, Path: binding.CheckoutPath,
				Files: []ReviewFile{}, PathOverrides: filteredOverrides,
				ComparisonError: StrPointer(dirErr.Error()),
			})
			continue
		}
		name := binding.Name
		if name == "" {
			name = ChangeReviewRepositoryName(dbPath, binding.RepositoryID)
		}
		repository := ReviewRepositoryWithRulesAndOverrides(binding.RepositoryID, name, directory, compiled, overrides, compiledPathRules)
		head, headErr := CurrentHeadCommit(directory)
		if headErr != nil {
			AppendComparisonWarning(&repository.ComparisonError, headErr.Error())
		} else {
			viewedFiles, viewedErr := SyncChangeReviewState(dbPath, workspaceID, ticketFilename, binding.RepositoryID, head)
			if viewedErr != nil {
				AppendComparisonWarning(&repository.ComparisonError, "Viewed state unavailable: "+viewedErr.Error())
			} else {
				viewedSet := make(map[string]bool, len(viewedFiles))
				for _, path := range viewedFiles {
					viewedSet[path] = true
				}
				for index := range repository.Files {
					repository.Files[index].Viewed = viewedSet[repository.Files[index].Path]
				}
			}
		}
		repositories = append(repositories, repository)
	}
	if len(warnings) > 0 {
		message := "Saved Workspace Change Review configuration could not be fully loaded; using available rules. Open Rules for details: " + strings.Join(warnings, " ")
		for index := range repositories {
			AppendComparisonWarning(&repositories[index].ComparisonError, message)
		}
	}
	return ChangeReviewSnapshot{
		Repos: repositories, Rules: stored, RulesErr: rulesErr,
		PathRules: pathRules, PathRulesErr: pathRulesErr,
	}, nil
}

func LoadChangeReview(dbPath, appData, workspaceID, ticketFilename string) ([]ReviewRepository, error) {
	snapshot, err := LoadChangeReviewWithSnapshot(dbPath, appData, workspaceID, ticketFilename)
	if err != nil {
		return nil, err
	}
	return snapshot.Repos, nil
}

// ---- Full-context diff ----------------------------------------------------

const (
	FullContextSizeLimit = 1024 * 1024
	FullContextLineLimit = 20000
)

// validateFullContextDiffOutput applies the shared full-context guards used by
// ticket Change Review and Pull Request review.
func ValidateFullContextDiffOutput(output []byte) (string, error) {
	if len(output) > FullContextSizeLimit || bytes.Count(output, []byte{'\n'}) > FullContextLineLimit {
		return "", errors.New("Diff exceeds the full-context size limit.")
	}
	if !utf8.Valid(output) {
		return "", errors.New("File is not UTF-8 text.")
	}
	text := string(output)
	if text == "" {
		return "", errors.New("No tracked text changes are available for this file.")
	}
	if IsBinaryPatch(text) {
		return "", errors.New("Binary file; text diff unavailable.")
	}
	return text, nil
}

func FullDiffForPath(root, file, oldPath, source string) (string, error) {
	if !ValidReviewRelativePath(file, 4096) || oldPath != "" && !ValidReviewRelativePath(oldPath, 4096) {
		return "", errors.New("Invalid repository-relative file path.")
	}
	root, err := ValidateChangeReviewRepoRoot(root)
	if err != nil {
		return "", err
	}
	target, _, _, err := ResolveComparisonTarget(root)
	if err != nil {
		return "", err
	}
	baseRef := target
	if source == "workingTree" {
		baseRef = "HEAD"
	}
	components, _ := ReviewPathComponents(file)
	ancestor := root
	for _, part := range components {
		ancestor = filepath.Join(ancestor, part)
		if metadata, statErr := os.Lstat(ancestor); statErr == nil && metadata.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("Full context is unavailable for symbolic links.")
		}
	}
	filePath := filepath.Join(root, filepath.Join(components...))
	if metadata, statErr := os.Lstat(filePath); statErr == nil {
		if metadata.Mode()&os.ModeSymlink != 0 || !metadata.Mode().IsRegular() {
			return "", errors.New("Full context is unavailable for this file type.")
		}
		if metadata.Size() > FullContextSizeLimit {
			return "", errors.New("File exceeds the 1 MiB full-context limit.")
		}
	}
	baseFile := baseRef + ":" + file
	if oldPath != "" {
		baseFile = baseRef + ":" + oldPath
	}
	if kind, kindErr := RunGit(root, "cat-file", "-t", baseFile); kindErr == nil {
		if string(kind) != "blob\n" {
			return "", errors.New("Full context is only available for files.")
		}
	}
	if sizeOut, sizeErr := RunGit(root, "cat-file", "-s", baseFile); sizeErr == nil {
		var size int64
		if _, scanErr := fmt.Sscan(strings.TrimSpace(string(sizeOut)), &size); scanErr != nil || size < 0 {
			return "", errors.New("Could not determine base file size.")
		}
		if size > FullContextSizeLimit {
			return "", errors.New("Base file exceeds the 1 MiB full-context limit.")
		}
	}
	args := []string{"-C", root, "--no-pager", "diff", "--no-ext-diff", "--no-textconv", "--find-renames", "--no-color", "--unified=2147483647", baseRef}
	if source != "workingTree" {
		args = append(args, "HEAD")
	}
	args = append(args, "--", ":(literal)"+file)
	if oldPath != "" && oldPath != file {
		args = append(args, ":(literal)"+oldPath)
	}
	command := exec.Command("git", args...)
	command.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	stdout, err := command.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("Could not run Git: %v", err)
	}
	command.Stderr = nil
	if err := command.Start(); err != nil {
		return "", fmt.Errorf("Could not run Git: %v", err)
	}
	output, readErr := io.ReadAll(io.LimitReader(stdout, FullContextSizeLimit+1))
	if readErr != nil || len(output) > FullContextSizeLimit {
		_ = command.Process.Kill()
	}
	waitErr := command.Wait()
	if readErr != nil {
		return "", fmt.Errorf("Could not read Git diff: %v", readErr)
	}
	if waitErr != nil {
		// preserve exit status / wait failure distinction
		var exitErr *exec.ExitError
		if !errors.As(waitErr, &exitErr) {
			return "", fmt.Errorf("Could not wait for Git: %v", waitErr)
		}
	}
	if waitErr != nil && len(output) <= FullContextSizeLimit &&
		bytes.Count(output, []byte{'\n'}) <= FullContextLineLimit {
		return "", errors.New("Could not generate full-context diff.")
	}
	return ValidateFullContextDiffOutput(output)
}

func FullDiffForTicket(dbPath, appData, workspaceID, ticketFilename, repositoryID, file, oldPath, source string) (string, error) {
	if ticketFilename == "" {
		return "", errors.New("Select a ticket before opening Change Review.")
	}
	ctx, err := SelectedTicketReviewContext(dbPath, appData, workspaceID, ticketFilename)
	if err != nil {
		return "", err
	}
	directory, err := TicketReviewRepositoryDirectory(ctx, repositoryID)
	if err != nil {
		return "", err
	}
	return FullDiffForPath(directory, file, oldPath, source)
}

func OverrideSetForWorkspace(dbPath, appData, workspaceID, repositoryID, path, scope string, category *ReviewLayer) ([]PathCategoryOverride, error) {
	if _, err := RequireRegularChangeReviewWorkspace(dbPath, workspaceID); err != nil {
		return nil, err
	}
	bindings, err := ReadChangeReviewBindings(dbPath, workspaceID)
	if err != nil {
		return nil, err
	}
	verified := false
	for _, binding := range bindings {
		if binding.RepositoryID == repositoryID && binding.Status == "verified" {
			verified = true
			break
		}
	}
	if !verified {
		return nil, errors.New("Repository is not a verified repository in this Workspace.")
	}
	return UpdatePathOverride(appData, workspaceID, repositoryID, path, scope, category)
}
