package main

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
)

// Review data types mirror the Tauri response contract.

type reviewFile struct {
	Path         string        `json:"path"`
	OldPath      string        `json:"oldPath,omitempty"`
	Layers       []reviewLayer `json:"layers"`
	Status       string        `json:"status"`
	StatusDetail string        `json:"statusDetail,omitempty"`
	ChangeSource string        `json:"changeSource"`
	Diff         *string       `json:"diff"`
	DiffError    *string       `json:"diffError"`
	Viewed       bool          `json:"viewed"`
}

type reviewRepository struct {
	RepositoryID     string                 `json:"repositoryId"`
	Name             string                 `json:"name"`
	Path             string                 `json:"path"`
	ComparisonTarget *string                `json:"comparisonTarget"`
	MergeBase        *string                `json:"mergeBase"`
	ComparisonError  *string                `json:"comparisonError"`
	Files            []reviewFile           `json:"files"`
	PathOverrides    []pathCategoryOverride `json:"pathOverrides"`
}

type reviewViewState struct {
	HeadCommit  string   `json:"headCommit"`
	ViewedFiles []string `json:"viewedFiles"`
}

func strPointer(value string) *string { return &value }

func nilContext() context.Context { return context.Background() }

func appendComparisonWarning(existing **string, warning string) {
	if *existing == nil || **existing == "" {
		*existing = strPointer(warning)
		return
	}
	*existing = strPointer(**existing + " " + warning)
}

// ---- Classification -------------------------------------------------------

var sourceExtensions = map[string]bool{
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

func isSourceExtension(extension string, ok bool) bool {
	return ok && sourceExtensions[extension]
}

var lockfileBasenames = map[string]bool{
	"package-lock.json": true, "npm-shrinkwrap.json": true, "pnpm-lock.yaml": true,
	"yarn.lock": true, "cargo.lock": true, "go.sum": true, "poetry.lock": true,
	"pipfile.lock": true, "composer.lock": true, "gemfile.lock": true, "mix.lock": true,
	"bun.lock": true, "bun.lockb": true, "deno.lock": true, "gradle.lockfile": true,
	"packages.lock.json": true,
}

func isAgentAssetPath(components []string, basename string) bool {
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

func classifyLayers(path, _ string) []reviewLayer {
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

	var category reviewLayer
	switch {
	case lockfileBasenames[basename]:
		category = layerLockfiles
	case hasComponent("generated") || hasContain(".generated.") || hasSuffix("_generated.rs") ||
		hasSuffix("_generated.go") || hasSuffix(".pb.go") || hasSuffix(".gen.rs") || hasSuffix(".gen.go"):
		category = layerGenerated
	case isAgentAssetPath(components, basename):
		category = layerAgentAssets
	case hasComponent("data", "fixture", "fixtures", "testdata"):
		category = layerDataFixtures
	case hasComponent("test", "tests", "__tests__") || hasContain(".test.") || hasContain(".spec.") ||
		strings.HasPrefix(basename, ".stories.") || hasContain(".stories.") || hasSuffix("_test.go"):
		category = layerTests
	case lastPart == "md" || lastPart == "mdx" || lastPart == "rst" || lastPart == "adoc" ||
		hasComponent("docs", "doc"):
		category = layerDocs
	case basename == "agents.md" ||
		hasComponent(".github", ".buildkite", ".circleci", ".husky", ".vscode", ".devcontainer") ||
		hasComponent("capabilities") ||
		(hasComponent("scripts", "tools") && !isSourceExtension(extension, extensionOK)) ||
		basename == "makefile" || basename == "gnumakefile" || basename == "justfile" ||
		basename == "dockerfile" || basename == "rustfmt.toml" || basename == "clippy.toml" ||
		basename == ".editorconfig" || basename == ".gitignore" || basename == ".gitattributes" ||
		basename == ".dockerignore" || basename == ".npmrc" || basename == ".nvmrc" ||
		basename == "tauri.conf.json" || basename == ".gitlab-ci.yml" || basename == ".pre-commit-config.yaml" ||
		hasPrefix("tsconfig") || hasPrefix("jsconfig") || hasPrefix("eslint.config."):
		category = layerConfigCi
	case basename == "package.json" || basename == "cargo.toml" || basename == "go.mod" ||
		basename == "pyproject.toml" || basename == "requirements.txt" || basename == "gemfile" || basename == "composer.json":
		category = layerDependencies
	case extensionOK && extension == "json":
		category = layerDataFixtures
	case isSourceExtension(extension, extensionOK):
		category = layerSourceCode
	default:
		category = layerOtherChanges
	}
	return []reviewLayer{category}
}

func claudePluginComponentRoot(path string) (string, bool) {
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

func isClaudePluginComponentPath(path string) bool {
	_, ok := claudePluginComponentRoot(path)
	return ok
}

func isExplicitDataFixturePath(path string) bool {
	lower := strings.ToLower(strings.ReplaceAll(path, "\\", "/"))
	for _, part := range strings.Split(lower, "/") {
		if part == "data" || part == "fixture" || part == "fixtures" || part == "testdata" {
			return true
		}
	}
	return false
}

func isGenericJSONFallback(path string) bool {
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
	return extensionOK && strings.EqualFold(extension, "json") && !isExplicitDataFixturePath(path)
}

func classifyLayersWithInventory(path, diff string, inventory map[string]bool) []reviewLayer {
	if manifest, ok := claudePluginComponentRoot(path); ok && inventory[manifest] {
		baseline := classifyLayers(path, diff)[0]
		if baseline == layerLockfiles || baseline == layerGenerated {
			return []reviewLayer{baseline}
		}
		return []reviewLayer{layerAgentAssets}
	}
	return classifyLayers(path, diff)
}

func classifyLayersWithRules(path, diff string, rules []compiledWorkspaceRule, generated bool, repositoryID string, overrides []pathCategoryOverride, inventory map[string]bool) []reviewLayer {
	return classifyLayersWithPathRules(path, diff, rules, generated, repositoryID, overrides, inventory, nil)
}

func classifyLayersWithPathRules(path, diff string, rules []compiledWorkspaceRule, generated bool, repositoryID string, overrides []pathCategoryOverride, inventory map[string]bool, pathRules []compiledPathRule) []reviewLayer {
	if category, ok := customPathRuleCategory(repositoryID, path, pathRules); ok {
		return []reviewLayer{category}
	}
	if category, ok := categoryOverrideForPath(repositoryID, path, overrides); ok {
		return []reviewLayer{category}
	}
	baseline := classifyLayersWithInventory(path, diff, inventory)[0]
	if generated && baseline != layerLockfiles {
		return []reviewLayer{layerGenerated}
	}
	normalized := strings.ReplaceAll(path, "\\", "/")
	firstMatching := func() (reviewLayer, bool) {
		for index := range rules {
			if rules[index].matcher.matches(normalized, generated) {
				return rules[index].category, true
			}
		}
		return "", false
	}
	if baseline == layerDataFixtures && isGenericJSONFallback(path) {
		if category, ok := firstMatching(); ok {
			return []reviewLayer{category}
		}
		return []reviewLayer{baseline}
	}
	if baseline != layerSourceCode && baseline != layerOtherChanges {
		return []reviewLayer{baseline}
	}
	if category, ok := firstMatching(); ok {
		return []reviewLayer{category}
	}
	return []reviewLayer{baseline}
}

func classifyWorkspacePathWithGenerated(path string, rules []compiledWorkspaceRule, generated bool) reviewLayer {
	return classifyLayersWithRules(path, "", rules, generated, "", nil, map[string]bool{})[0]
}

func classifyWorkspacePathWithInventorySet(path string, rules []compiledWorkspaceRule, generated bool, inventory map[string]bool) reviewLayer {
	return classifyLayersWithRules(path, "", rules, generated, "", nil, inventory)[0]
}

func classifyWorkspacePathWithInventory(path string, rules []compiledWorkspaceRule, generated bool, inventoryPaths []string) reviewLayer {
	set := make(map[string]bool, len(inventoryPaths))
	for _, item := range inventoryPaths {
		set[item] = true
	}
	return classifyWorkspacePathWithInventorySet(path, rules, generated, set)
}

// ---- Git collection -------------------------------------------------------

func runGit(path string, args ...string) ([]byte, error) {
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

func validateChangeReviewRepoRoot(path string) (string, error) {
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}
	canonical, err = filepath.Abs(canonical)
	if err != nil {
		return "", err
	}
	rootBytes, err := runGit(canonical, "rev-parse", "--show-toplevel")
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

func resolveComparisonTarget(path string) (gitRef, label, mergeBase string, err error) {
	advertised := ""
	if bytesOut, advErr := runGit(path, "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"); advErr == nil && utf8.Valid(bytesOut) {
		advertised = strings.TrimSpace(string(bytesOut))
	}
	if advertised == "origin/main" || advertised == "origin/master" {
		if _, verifyErr := runGit(path, "rev-parse", "--verify", advertised+"^{commit}"); verifyErr == nil {
			base, baseErr := mergeBaseFor(path, advertised, advertised)
			return advertised, advertised, base, baseErr
		}
	}
	for _, target := range []string{"origin/main", "origin/master", "main", "master"} {
		if _, verifyErr := runGit(path, "rev-parse", "--verify", target+"^{commit}"); verifyErr == nil {
			targetLabel := target
			if !strings.HasPrefix(target, "origin/") {
				targetLabel = "local " + target
			}
			base, baseErr := mergeBaseFor(path, target, targetLabel)
			return target, targetLabel, base, baseErr
		}
	}
	return "", "", "", errors.New("Cannot resolve origin/main, origin/master, local main, or local master")
}

func mergeBaseFor(path, gitRef, label string) (string, error) {
	output, err := runGit(path, "merge-base", gitRef, "HEAD")
	mergeBase := ""
	if err == nil {
		mergeBase = strings.TrimSpace(string(output))
	}
	if err != nil || mergeBase == "" {
		return "", fmt.Errorf("Could not find a merge base between %s and HEAD.", label)
	}
	return mergeBase, nil
}

const prInspectionError = "Could not inspect pull request objects. Ensure the repository has complete objects (fetch missing objects in the partial clone) and Git supports --no-lazy-fetch, then try again."

func generatedAttributePaths(root string, files []string) (map[string]bool, error) {
	return generatedAttributePathsAt(root, "HEAD", files)
}

func generatedAttributePathsAt(root, source string, files []string) (map[string]bool, error) {
	return generatedAttributePathsAtWithOptions(root, source, files, false)
}

func generatedAttributePathsAtWithOptions(root, source string, files []string, noReplaceObjects bool) (map[string]bool, error) {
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
	args := gitInspectionArgs(root, noReplaceObjects, "check-attr", "--source", source, "-z", "linguist-generated", "--stdin")
	command := exec.Command("git", args...)
	command.Env = gitInspectionEnvFor(noReplaceObjects, noReplaceObjects)
	output, err := runBoundedCommandWithInput(command, 30*time.Second, 8*1024*1024, input.Bytes(),
		"Could not inspect generated attributes at the analyzed ref.",
		generatedAttributeFailure(noReplaceObjects, prInspectionError, "Could not inspect generated attributes at the analyzed ref."),
		generatedAttributeFailure(noReplaceObjects, prInspectionError, "Could not inspect generated attributes at the analyzed ref."),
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
func generatedAttributeFailure(noReplaceObjects bool, inspectionMessage, regularMessage string) string {
	if noReplaceObjects {
		return inspectionMessage
	}
	return regularMessage
}

func isBinaryPatch(text string) bool {
	for _, line := range rustLines(text) {
		if strings.HasPrefix(line, "@@ ") {
			break
		}
		if strings.HasPrefix(line, "Binary files ") || line == "GIT binary patch" {
			return true
		}
	}
	return false
}

func rustLines(text string) []string {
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
func reviewPathComponents(file string) ([]string, bool) {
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

func validReviewRelativePath(file string, maxBytes int) bool {
	if len(file) > maxBytes {
		return false
	}
	_, ok := reviewPathComponents(file)
	return ok
}

func untrackedDiffFor(root, file string) (*string, *string) {
	components, ok := reviewPathComponents(file)
	if !ok {
		return nil, strPointer("Invalid repository-relative file path.")
	}
	ancestor := root
	for _, part := range components {
		ancestor = filepath.Join(ancestor, part)
		if metadata, err := os.Lstat(ancestor); err == nil && metadata.Mode()&os.ModeSymlink != 0 {
			return nil, strPointer("Symbolic links are not included as text diffs.")
		}
	}
	filePath := filepath.Join(root, filepath.Join(components...))
	// Open without following a final symlink and without blocking on a FIFO
	// or other special file; metadata and bounded reads reject oversized or
	// non-regular inputs safely.
	handle, err := os.OpenFile(filePath, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		if errors.Is(err, syscall.ELOOP) {
			return nil, strPointer("Symbolic links are not included as text diffs.")
		}
		if errors.Is(err, syscall.ENXIO) {
			return nil, strPointer("Symbolic links or special files are not included as text diffs.")
		}
		return nil, strPointer("Could not read file: " + err.Error())
	}
	metadata, err := handle.Stat()
	if err != nil {
		_ = handle.Close()
		return nil, strPointer("Could not read file: " + err.Error())
	}
	if !metadata.Mode().IsRegular() {
		_ = handle.Close()
		return nil, strPointer("Symbolic links or special files are not included as text diffs.")
	}
	if metadata.Size() > 1024*1024 {
		_ = handle.Close()
		return nil, strPointer("File is larger than 1 MiB; text diff unavailable.")
	}
	data, err := io.ReadAll(io.LimitReader(handle, 1024*1024+1))
	_ = handle.Close()
	if err != nil {
		return nil, strPointer("Could not read file: " + err.Error())
	}
	if len(data) > 1024*1024 {
		return nil, strPointer("File is larger than 1 MiB; text diff unavailable.")
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return nil, strPointer("Binary file; text diff unavailable.")
	}
	if !utf8.Valid(data) {
		return nil, strPointer("File is not UTF-8 text; text diff unavailable.")
	}
	text := string(data)
	lines := rustLines(text)
	var builder strings.Builder
	builder.WriteString("--- /dev/null\n+++ b/")
	builder.WriteString(file)
	builder.WriteString(fmt.Sprintf("\n@@ -0,0 +1,%d @@\n", len(lines)))
	for _, line := range lines {
		builder.WriteByte('+')
		builder.WriteString(line)
		builder.WriteByte('\n')
	}
	return strPointer(builder.String()), nil
}

func diffFor(root, file, oldPath, status string, oldRef, newRef *string) (*string, *string) {
	if status == "untracked" {
		return untrackedDiffFor(root, file)
	}
	if oldRef == nil {
		return nil, strPointer("Diff unavailable because the comparison base could not be resolved.")
	}
	args := []string{"--no-pager", "diff", "--no-ext-diff", "--find-renames", "--no-color", "--unified=3", *oldRef}
	if newRef != nil {
		args = append(args, *newRef)
	}
	args = append(args, "--", ":(literal)"+file)
	if oldPath != "" && oldPath != file {
		args = append(args, ":(literal)"+oldPath)
	}
	output, err := runGit(root, args...)
	if err != nil {
		return nil, strPointer(err.Error())
	}
	if !utf8.Valid(output) {
		return nil, strPointer("Binary or non-text file; text diff unavailable.")
	}
	text := string(output)
	if isBinaryPatch(text) {
		return nil, strPointer("Binary file; text diff unavailable.")
	}
	if text == "" && status == "conflicted" {
		targetLabel := "working tree"
		if newRef != nil {
			targetLabel = *newRef
		}
		return nil, strPointer("Conflict has no text diff against " + targetLabel + ".")
	}
	return strPointer(text), nil
}

func statusWord(code string) string {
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
func classifyWorkingStatus(raw string) (status, detail string) {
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
		detail = "Staged " + statusWord(code)
	case unstaged:
		detail = "Unstaged " + statusWord(code)
	default:
		detail = "Working tree " + statusWord(code)
	}
	return code, detail
}

func currentHeadCommit(root string) (string, error) {
	output, err := runGit(root, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "unborn", nil
	}
	revision := strings.TrimSpace(string(output))
	if revision == "" {
		return "", errors.New("Could not resolve the current repository commit.")
	}
	return revision, nil
}

func sortedMapKeys(values map[string]string) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func reviewRepositoryWithRulesAndOverrides(repositoryID, name, path string, rules []compiledWorkspaceRule, overrides []pathCategoryOverride, pathRules []compiledPathRule) reviewRepository {
	customRules := pathRules
	canonical := path
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		if abs, absErr := filepath.Abs(resolved); absErr == nil {
			canonical = abs
		} else {
			canonical = resolved
		}
	}
	filteredOverrides := make([]pathCategoryOverride, 0)
	for _, entry := range overrides {
		if entry.RepositoryID == repositoryID {
			filteredOverrides = append(filteredOverrides, entry)
		}
	}
	result := reviewRepository{
		RepositoryID: repositoryID, Name: name, Path: canonical,
		Files: []reviewFile{}, PathOverrides: filteredOverrides,
	}
	if _, err := validateChangeReviewRepoRoot(path); err != nil {
		result.ComparisonError = strPointer("Recorded repository directory is unavailable or is not a Git repository.")
		return result
	}
	_, label, mergeBase, targetErr := resolveComparisonTarget(path)
	var mergeBasePtr *string
	if targetErr != nil {
		result.ComparisonError = strPointer(targetErr.Error())
	} else {
		result.ComparisonTarget = strPointer(label)
		result.MergeBase = strPointer(mergeBase)
		mergeBasePtr = strPointer(mergeBase)
	}
	branchFiles := map[string]string{}
	branchDetails := map[string]string{}
	branchOldPaths := map[string]string{}
	if mergeBasePtr != nil {
		if names, err := runGit(path, "diff", "--name-status", "-z", "--find-renames", mergeBase, "HEAD", "--"); err == nil {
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
						detail := "Committed " + statusWord(code)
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
						branchDetails[file] = "Committed " + statusWord(code)
					}
					index += 2
					continue
				}
				index++
			}
		} else if names, err := runGit(path, "diff", "--name-only", "-z", "--no-renames", mergeBase, "HEAD", "--"); err == nil {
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
	if status, err := runGit(path, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--renames"); err == nil {
		entries := bytes.Split(status, []byte{0})
		for index := 0; index < len(entries); index++ {
			entry := entries[index]
			if len(entry) < 4 {
				continue
			}
			xy := strings.ToValidUTF8(string(entry[:2]), "\uFFFD")
			file := strings.ToValidUTF8(string(entry[3:]), "\uFFFD")
			state, detail := classifyWorkingStatus(xy)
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
	branchKeys := sortedMapKeys(branchFiles)
	workingKeys := make([]string, 0, len(workingFiles))
	for file := range workingFiles {
		workingKeys = append(workingKeys, file)
	}
	sort.Strings(workingKeys)
	generatedInput := append(append([]string{}, branchKeys...), workingKeys...)
	generatedPaths, generatedErr := generatedAttributePaths(path, generatedInput)
	if generatedErr != nil {
		appendComparisonWarning(&result.ComparisonError, "Generated-file classification unavailable: "+generatedErr.Error())
		generatedPaths = map[string]bool{}
	}
	trackedOutput, trackedErr := runGit(path, "ls-tree", "-r", "--name-only", "-z", "HEAD")
	if trackedErr != nil {
		trackedOutput, _ = runGit(path, "ls-files", "--cached", "-z")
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
	files := make([]reviewFile, 0, len(branchKeys)+len(workingKeys))
	for _, file := range branchKeys {
		status := branchFiles[file]
		oldPath := branchOldPaths[file]
		diff, diffError := diffFor(path, file, oldPath, status, mergeBasePtr, strPointer("HEAD"))
		files = append(files, reviewFile{
			Path: file, OldPath: oldPath, Status: status, StatusDetail: branchDetails[file], ChangeSource: "branch", Diff: diff, DiffError: diffError,
			Layers: classifyLayersWithPathRules(file, derefDiff(diff), rules, generatedPaths[file], repositoryID, overrides, inventory, customRules),
		})
	}
	for _, file := range workingKeys {
		change := workingFiles[file]
		status := change.status
		var diff *string
		var diffError *string
		if status == "conflicted" {
			diffError = strPointer("Conflict has no text diff while unresolved.")
		} else {
			diff, diffError = diffFor(path, file, change.oldPath, status, strPointer("HEAD"), nil)
		}
		files = append(files, reviewFile{
			Path: file, OldPath: change.oldPath, Status: status, StatusDetail: change.detail, ChangeSource: "workingTree", Diff: diff, DiffError: diffError,
			Layers: classifyLayersWithPathRules(file, derefDiff(diff), rules, generatedPaths[file], repositoryID, overrides, inventory, customRules),
		})
	}
	result.Files = files
	return result
}

func derefDiff(diff *string) string {
	if diff == nil {
		return ""
	}
	return *diff
}

// ---- Ticket context and persisted view state -----------------------------

type ticketReviewContext struct {
	Worktree *ticketWorktreePath
	Verified []changeReviewBinding
}

func selectedTicketReviewContext(dbPath, appData, workspaceID, filename string) (ticketReviewContext, error) {
	absolute, err := filepath.Abs(dbPath)
	if err != nil {
		return ticketReviewContext{}, err
	}
	uri, err := sqliteFileURI(absolute, "mode=ro")
	if err != nil {
		return ticketReviewContext{}, err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return ticketReviewContext{}, err
	}
	defer db.Close()
	var id, slug, kind, status string
	err = db.QueryRow(`SELECT id, slug, kind, status FROM workspaces WHERE id = ?`, workspaceID).Scan(&id, &slug, &kind, &status)
	if errors.Is(err, sql.ErrNoRows) {
		return ticketReviewContext{}, errors.New("Workspace was not found.")
	}
	if err != nil {
		return ticketReviewContext{}, err
	}
	if kind != "regular" || status != "active" {
		return ticketReviewContext{}, errors.New("A selected ticket in an active regular Workspace is required.")
	}
	if slug == "" || slug == "." || slug == ".." || strings.ContainsAny(slug, `/\`) {
		return ticketReviewContext{}, errors.New("Invalid Workspace ticket filename")
	}
	ticketDirectory := filepath.Join(appData, "workspace-tickets", slug)
	ticketPath, err := canonicalTicket(ticketDirectory, filename)
	if err != nil {
		return ticketReviewContext{}, err
	}
	bindings, err := readChangeReviewBindings(dbPath, workspaceID)
	if err != nil {
		return ticketReviewContext{}, err
	}
	var verified []changeReviewBinding
	for _, binding := range bindings {
		if binding.Status != "verified" {
			continue
		}
		if repository, repoErr := validateChangeReviewRepoRoot(binding.CheckoutPath); repoErr == nil {
			if pathWithin(ticketPath, repository) || ticketPath == repository {
				return ticketReviewContext{}, errors.New("Workspace ticket storage must be outside the repository.")
			}
		}
		verified = append(verified, binding)
	}
	if len(verified) == 0 {
		return ticketReviewContext{}, errors.New("Workspace has no verified repositories for Change Review.")
	}
	data, err := os.ReadFile(ticketPath)
	if err != nil {
		return ticketReviewContext{}, fmt.Errorf("Could not read ticket: %v", err)
	}
	worktree, err := ticketWorktree(string(data))
	if err != nil {
		return ticketReviewContext{}, err
	}
	return ticketReviewContext{Worktree: worktree, Verified: verified}, nil
}

func reviewDirectoryForBinding(binding changeReviewBinding, worktree *ticketWorktreePath, single bool) (string, error) {
	repository, err := validateChangeReviewRepoRoot(binding.CheckoutPath)
	if err != nil {
		return "", err
	}
	if worktree == nil {
		return repository, nil
	}
	if single {
		return resolveTicketDirectory(repository, worktree)
	}
	same, err := sameGitRepository(repository, worktree.Path)
	if err != nil || !same {
		return repository, nil
	}
	return resolveTicketDirectory(repository, worktree)
}

func ticketReviewRepositoryDirectory(ctx ticketReviewContext, repositoryID string) (string, error) {
	for _, binding := range ctx.Verified {
		if binding.RepositoryID != repositoryID {
			continue
		}
		return reviewDirectoryForBinding(binding, ctx.Worktree, len(ctx.Verified) == 1)
	}
	return "", errors.New("Repository does not belong to the selected ticket's Workspace.")
}

func ensureChangeReviewTables(db *sql.DB) error {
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

func syncChangeReviewStateIn(conn *sql.Conn, workspaceID, ticketFilename, repositoryID, headCommit string) ([]string, error) {
	var current string
	err := conn.QueryRowContext(nilContext(), `SELECT head_commit FROM change_review_repository_state
		WHERE workspace_id = ? AND ticket_filename = ? AND repository_id = ?`,
		workspaceID, ticketFilename, repositoryID).Scan(&current)
	now := time.Now().UnixMilli()
	switch {
	case errors.Is(err, sql.ErrNoRows):
		if _, err := conn.ExecContext(nilContext(), `INSERT INTO change_review_repository_state
			(workspace_id, ticket_filename, repository_id, head_commit, updated_at)
			VALUES (?, ?, ?, ?, ?)`, workspaceID, ticketFilename, repositoryID, headCommit, now); err != nil {
			return nil, err
		}
	case err != nil:
		return nil, err
	case current != headCommit:
		if _, err := conn.ExecContext(nilContext(), `UPDATE change_review_repository_state SET head_commit = ?, updated_at = ?
			WHERE workspace_id = ? AND ticket_filename = ? AND repository_id = ?`, headCommit, now, workspaceID, ticketFilename, repositoryID); err != nil {
			return nil, err
		}
		if _, err := conn.ExecContext(nilContext(), `DELETE FROM change_review_viewed_files
			WHERE workspace_id = ? AND ticket_filename = ? AND repository_id = ?`, workspaceID, ticketFilename, repositoryID); err != nil {
			return nil, err
		}
	}
	rows, err := conn.QueryContext(nilContext(), `SELECT path FROM change_review_viewed_files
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

func withChangeReviewDB(dbPath string, fn func(*sql.Conn) error) error {
	uri, err := sqliteFileURI(dbPath, "mode=rw&_pragma=busy_timeout%283000%29")
	if err != nil {
		return err
	}
	db, err := sql.Open("sqlite", uri)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := ensureChangeReviewTables(db); err != nil {
		return err
	}
	conn, err := db.Conn(nilContext())
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(nilContext(), "BEGIN IMMEDIATE"); err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(nilContext(), "ROLLBACK")
		}
	}()
	if err := fn(conn); err != nil {
		return err
	}
	if _, err := conn.ExecContext(nilContext(), "COMMIT"); err != nil {
		return err
	}
	committed = true
	return nil
}

func syncChangeReviewState(dbPath, workspaceID, ticketFilename, repositoryID, headCommit string) ([]string, error) {
	var viewed []string
	err := withChangeReviewDB(dbPath, func(conn *sql.Conn) error {
		var err error
		viewed, err = syncChangeReviewStateIn(conn, workspaceID, ticketFilename, repositoryID, headCommit)
		return err
	})
	return viewed, err
}

func setChangeReviewFileViewed(dbPath, workspaceID, ticketFilename, repositoryID, path string, viewed bool) (reviewViewState, error) {
	var result reviewViewState
	err := withChangeReviewDB(dbPath, func(conn *sql.Conn) error {
		// caller already synced to head; read stored head to keep state coherent
		var head string
		if err := conn.QueryRowContext(nilContext(), `SELECT head_commit FROM change_review_repository_state
			WHERE workspace_id = ? AND ticket_filename = ? AND repository_id = ?`,
			workspaceID, ticketFilename, repositoryID).Scan(&head); err != nil {
			return err
		}
		if viewed {
			if _, err := conn.ExecContext(nilContext(), `INSERT OR IGNORE INTO change_review_viewed_files
				(workspace_id, ticket_filename, repository_id, path) VALUES (?, ?, ?, ?)`,
				workspaceID, ticketFilename, repositoryID, path); err != nil {
				return err
			}
		} else {
			if _, err := conn.ExecContext(nilContext(), `DELETE FROM change_review_viewed_files
				WHERE workspace_id = ? AND ticket_filename = ? AND repository_id = ? AND path = ?`,
				workspaceID, ticketFilename, repositoryID, path); err != nil {
				return err
			}
		}
		viewedFiles, err := syncChangeReviewStateIn(conn, workspaceID, ticketFilename, repositoryID, head)
		if err != nil {
			return err
		}
		result = reviewViewState{HeadCommit: head, ViewedFiles: viewedFiles}
		return nil
	})
	return result, err
}

func setTicketFileViewed(dbPath, appData, workspaceID, ticketFilename, repositoryID, file string, viewed bool) (reviewViewState, error) {
	if !validReviewRelativePath(file, 4096) {
		return reviewViewState{}, errors.New("Invalid repository-relative file path.")
	}
	if ticketFilename == "" {
		return reviewViewState{}, errors.New("Select a ticket before reviewing files.")
	}
	ctx, err := selectedTicketReviewContext(dbPath, appData, workspaceID, ticketFilename)
	if err != nil {
		return reviewViewState{}, err
	}
	directory, err := ticketReviewRepositoryDirectory(ctx, repositoryID)
	if err != nil {
		return reviewViewState{}, err
	}
	head, err := currentHeadCommit(directory)
	if err != nil {
		return reviewViewState{}, err
	}
	if _, err := syncChangeReviewState(dbPath, workspaceID, ticketFilename, repositoryID, head); err != nil {
		return reviewViewState{}, err
	}
	return setChangeReviewFileViewed(dbPath, workspaceID, ticketFilename, repositoryID, file, viewed)
}

type changeReviewSnapshot struct {
	repos        []reviewRepository
	rules        *storedRules
	rulesErr     error
	pathRules    []pathPatternRule
	pathRulesErr error
}

func loadChangeReviewWithSnapshot(dbPath, appData, workspaceID, ticketFilename string) (changeReviewSnapshot, error) {
	if ticketFilename == "" {
		return changeReviewSnapshot{}, errors.New("Select a ticket before opening Workspace tools.")
	}
	ctx, err := selectedTicketReviewContext(dbPath, appData, workspaceID, ticketFilename)
	if err != nil {
		return changeReviewSnapshot{}, err
	}
	var compiled []compiledWorkspaceRule
	var warnings []string
	stored, rulesErr := loadRules(appData, workspaceID)
	if rulesErr != nil {
		warnings = append(warnings, rulesErr.Error())
	} else if stored != nil {
		compiled, err = compileMatchers(stored.WorkspaceRules)
		if err != nil {
			warnings = append(warnings, err.Error())
			compiled = nil
		}
	}
	pathRules, pathRulesErr := loadPathRules(appData, workspaceID)
	var compiledPathRules []compiledPathRule
	if pathRulesErr != nil {
		warnings = append(warnings, "Saved Workspace path rules are unavailable: "+pathRulesErr.Error())
	} else if len(pathRules) > 0 {
		compiledPathRules, err = compilePathRules(pathRules)
		if err != nil {
			warnings = append(warnings, "Saved Workspace path rules are invalid: "+err.Error())
			compiledPathRules = nil
		}
	}
	overrides, overrideErr := loadOverrides(appData, workspaceID)
	if overrideErr != nil {
		warnings = append(warnings, "Saved Workspace path overrides are unavailable: "+overrideErr.Error())
		overrides = []pathCategoryOverride{}
	}
	repositories := make([]reviewRepository, 0, len(ctx.Verified))
	for _, binding := range ctx.Verified {
		directory, dirErr := reviewDirectoryForBinding(binding, ctx.Worktree, len(ctx.Verified) == 1)
		if dirErr != nil {
			filteredOverrides := make([]pathCategoryOverride, 0)
			for _, entry := range overrides {
				if entry.RepositoryID == binding.RepositoryID {
					filteredOverrides = append(filteredOverrides, entry)
				}
			}
			repositories = append(repositories, reviewRepository{
				RepositoryID: binding.RepositoryID, Name: binding.Name, Path: binding.CheckoutPath,
				Files: []reviewFile{}, PathOverrides: filteredOverrides,
				ComparisonError: strPointer(dirErr.Error()),
			})
			continue
		}
		name := binding.Name
		if name == "" {
			name = changeReviewRepositoryName(dbPath, binding.RepositoryID)
		}
		repository := reviewRepositoryWithRulesAndOverrides(binding.RepositoryID, name, directory, compiled, overrides, compiledPathRules)
		head, headErr := currentHeadCommit(directory)
		if headErr != nil {
			appendComparisonWarning(&repository.ComparisonError, headErr.Error())
		} else {
			viewedFiles, viewedErr := syncChangeReviewState(dbPath, workspaceID, ticketFilename, binding.RepositoryID, head)
			if viewedErr != nil {
				appendComparisonWarning(&repository.ComparisonError, "Viewed state unavailable: "+viewedErr.Error())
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
			appendComparisonWarning(&repositories[index].ComparisonError, message)
		}
	}
	return changeReviewSnapshot{
		repos: repositories, rules: stored, rulesErr: rulesErr,
		pathRules: pathRules, pathRulesErr: pathRulesErr,
	}, nil
}

func loadChangeReview(dbPath, appData, workspaceID, ticketFilename string) ([]reviewRepository, error) {
	snapshot, err := loadChangeReviewWithSnapshot(dbPath, appData, workspaceID, ticketFilename)
	if err != nil {
		return nil, err
	}
	return snapshot.repos, nil
}

// ---- Full-context diff ----------------------------------------------------

const (
	fullContextSizeLimit = 1024 * 1024
	fullContextLineLimit = 20000
)

// validateFullContextDiffOutput applies the shared full-context guards used by
// ticket Change Review and Pull Request review.
func validateFullContextDiffOutput(output []byte) (string, error) {
	if len(output) > fullContextSizeLimit || bytes.Count(output, []byte{'\n'}) > fullContextLineLimit {
		return "", errors.New("Diff exceeds the full-context size limit.")
	}
	if !utf8.Valid(output) {
		return "", errors.New("File is not UTF-8 text.")
	}
	text := string(output)
	if text == "" {
		return "", errors.New("No tracked text changes are available for this file.")
	}
	if isBinaryPatch(text) {
		return "", errors.New("Binary file; text diff unavailable.")
	}
	return text, nil
}

func fullDiffForPath(root, file, oldPath, source string) (string, error) {
	if !validReviewRelativePath(file, 4096) || oldPath != "" && !validReviewRelativePath(oldPath, 4096) {
		return "", errors.New("Invalid repository-relative file path.")
	}
	root, err := validateChangeReviewRepoRoot(root)
	if err != nil {
		return "", err
	}
	target, _, _, err := resolveComparisonTarget(root)
	if err != nil {
		return "", err
	}
	baseRef := target
	if source == "workingTree" {
		baseRef = "HEAD"
	}
	components, _ := reviewPathComponents(file)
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
		if metadata.Size() > fullContextSizeLimit {
			return "", errors.New("File exceeds the 1 MiB full-context limit.")
		}
	}
	baseFile := baseRef + ":" + file
	if oldPath != "" {
		baseFile = baseRef + ":" + oldPath
	}
	if kind, kindErr := runGit(root, "cat-file", "-t", baseFile); kindErr == nil {
		if string(kind) != "blob\n" {
			return "", errors.New("Full context is only available for files.")
		}
	}
	if sizeOut, sizeErr := runGit(root, "cat-file", "-s", baseFile); sizeErr == nil {
		var size int64
		if _, scanErr := fmt.Sscan(strings.TrimSpace(string(sizeOut)), &size); scanErr != nil || size < 0 {
			return "", errors.New("Could not determine base file size.")
		}
		if size > fullContextSizeLimit {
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
	output, readErr := io.ReadAll(io.LimitReader(stdout, fullContextSizeLimit+1))
	if readErr != nil || len(output) > fullContextSizeLimit {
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
	if waitErr != nil && len(output) <= fullContextSizeLimit &&
		bytes.Count(output, []byte{'\n'}) <= fullContextLineLimit {
		return "", errors.New("Could not generate full-context diff.")
	}
	return validateFullContextDiffOutput(output)
}

func fullDiffForTicket(dbPath, appData, workspaceID, ticketFilename, repositoryID, file, oldPath, source string) (string, error) {
	if ticketFilename == "" {
		return "", errors.New("Select a ticket before opening Change Review.")
	}
	ctx, err := selectedTicketReviewContext(dbPath, appData, workspaceID, ticketFilename)
	if err != nil {
		return "", err
	}
	directory, err := ticketReviewRepositoryDirectory(ctx, repositoryID)
	if err != nil {
		return "", err
	}
	return fullDiffForPath(directory, file, oldPath, source)
}

func overrideSetForWorkspace(dbPath, appData, workspaceID, repositoryID, path, scope string, category *reviewLayer) ([]pathCategoryOverride, error) {
	if _, err := requireRegularChangeReviewWorkspace(dbPath, workspaceID); err != nil {
		return nil, err
	}
	bindings, err := readChangeReviewBindings(dbPath, workspaceID)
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
	return updatePathOverride(appData, workspaceID, repositoryID, path, scope, category)
}
