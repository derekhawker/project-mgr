package ticketfiles

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/app"
)

// Ticket Markdown is authoritative. These helpers change only the requested
// front-matter fields and preserve all other bytes, including CRLF newlines.

var TicketMarkdownMu sync.Mutex

func SplitLinesInclusive(text string) []string {
	var lines []string
	for len(text) > 0 {
		index := strings.IndexByte(text, '\n')
		if index < 0 {
			lines = append(lines, text)
			break
		}
		lines = append(lines, text[:index+1])
		text = text[index+1:]
	}
	return lines
}

func TrimLineEnding(line string) string {
	return strings.TrimRight(line, "\r\n")
}

func FrontmatterBounds(lines []string) (int, error) {
	if len(lines) == 0 || TrimLineEnding(lines[0]) != "---" {
		return 0, errors.New("Ticket must begin with YAML front matter")
	}
	for index := 1; index < len(lines); index++ {
		if TrimLineEnding(lines[index]) == "---" {
			return index, nil
		}
	}
	return 0, errors.New("Ticket YAML front matter is not closed")
}

func FrontmatterValue(markdown, key string) (string, bool, error) {
	lines := SplitLinesInclusive(markdown)
	end, err := FrontmatterBounds(lines)
	if err != nil {
		return "", false, err
	}
	prefix := key + ":"
	var value string
	found := false
	for _, line := range lines[1:end] {
		content := TrimLineEnding(line)
		if strings.HasPrefix(content, prefix) {
			value = strings.TrimSpace(strings.TrimPrefix(content, prefix))
			found = true
		}
	}
	if !found {
		return "", false, nil
	}
	if strings.HasPrefix(value, `"`) {
		var decoded string
		if err := json.Unmarshal([]byte(value), &decoded); err != nil {
			return "", false, fmt.Errorf("Invalid %s in ticket front matter", key)
		}
		return decoded, true, nil
	}
	return strings.Trim(value, `'"`), true, nil
}

func YamlString(value string) string {
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

type FrontmatterField struct {
	Key   string
	Value *string
}

func StringPointer(value string) *string {
	return &value
}

func ReplaceFrontmatterFields(markdown string, fields []FrontmatterField) (string, error) {
	lines := SplitLinesInclusive(markdown)
	end, err := FrontmatterBounds(lines)
	if err != nil {
		return "", err
	}
	newline := "\n"
	if strings.HasSuffix(lines[0], "\r\n") {
		newline = "\r\n"
	}
	keys := make(map[string]bool, len(fields))
	for _, field := range fields {
		keys[field.Key] = true
	}
	remove := make([]bool, len(lines))
	listBlock := false
	for index := 1; index < end; index++ {
		content := TrimLineEnding(lines[index])
		key, _, hasColon := strings.Cut(content, ":")
		key = strings.TrimSpace(key)
		if hasColon && keys[key] {
			remove[index] = true
			listBlock = key == "work_session_ids"
			continue
		}
		if listBlock {
			if strings.HasPrefix(content, "  - ") || strings.TrimSpace(content) == "" {
				remove[index] = true
				continue
			}
			listBlock = false
		}
	}
	kept := make([]string, 0, len(lines))
	for index, line := range lines {
		if index < len(remove) && remove[index] {
			continue
		}
		kept = append(kept, line)
	}
	closing, err := FrontmatterBounds(kept)
	if err != nil {
		return "", err
	}
	var additions []string
	for _, field := range fields {
		if field.Value == nil {
			continue
		}
		value := *field.Value
		if strings.HasPrefix(value, "\n") {
			additions = append(additions, field.Key+":"+value)
		} else {
			additions = append(additions, field.Key+": "+value+newline)
		}
	}
	updated := make([]string, 0, len(kept)+len(additions))
	updated = append(updated, kept[:closing]...)
	updated = append(updated, additions...)
	updated = append(updated, kept[closing:]...)
	return strings.Join(updated, ""), nil
}

func ValidTicketSessionID(id string) bool {
	if !strings.HasPrefix(id, "ses_") || len(id) <= 4 {
		return false
	}
	for _, character := range id {
		if !(character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' || character == '_' || character == '-') {
			return false
		}
	}
	return true
}

// ticketSessionID returns the active session binding, falling back to the most
// recently recorded legacy work_session_ids entry. It validates both forms.
func TicketSessionID(markdown string) (string, error) {
	lines := SplitLinesInclusive(markdown)
	end, err := FrontmatterBounds(lines)
	if err != nil {
		return "", err
	}
	var active string
	var hasActive bool
	var listValues []string
	inList := false
	for _, line := range lines[1:end] {
		content := TrimLineEnding(line)
		if value, ok := strings.CutPrefix(content, "work_session_id:"); ok {
			value = strings.TrimSpace(value)
			active, hasActive = value, value != ""
		}
		if strings.TrimSpace(content) == "work_session_ids:" {
			listValues = nil
			inList = true
			continue
		}
		if inList {
			if value, ok := strings.CutPrefix(content, "  - "); ok {
				listValues = append(listValues, strings.TrimSpace(value))
			} else if !strings.HasPrefix(content, " ") && content != "" {
				inList = false
			}
		}
	}
	var ids []string
	for _, id := range listValues {
		if !ValidTicketSessionID(id) {
			return "", errors.New("Invalid session ID in work_session_ids front matter")
		}
		for _, existing := range ids {
			if existing == id {
				return "", errors.New("Ticket has duplicate work_session_ids entries")
			}
		}
		ids = append(ids, id)
	}
	if hasActive && !ValidTicketSessionID(active) {
		return "", errors.New("Invalid work_session_id in ticket front matter")
	}
	if hasActive && len(ids) > 0 {
		found := false
		for _, id := range ids {
			if id == active {
				found = true
				break
			}
		}
		if !found {
			return "", errors.New("Active work_session_id is not present in work_session_ids")
		}
	}
	if hasActive {
		return active, nil
	}
	if len(ids) > 0 {
		return ids[len(ids)-1], nil
	}
	return "", nil
}

func WorkSessionIDFromMarkdown(markdown string) (string, error) {
	value, found, err := FrontmatterValue(markdown, "work_session_id")
	if err != nil {
		return "", err
	}
	if !found {
		return "", nil
	}
	if !ValidTicketSessionID(value) {
		return "", errors.New("Invalid work_session_id in ticket front matter")
	}
	return value, nil
}

// collectTicketSessionIDs validates and returns every active and legacy ID.
func CollectTicketSessionIDs(markdown string) ([]string, error) {
	active, err := TicketSessionID(markdown)
	if err != nil {
		return nil, err
	}
	var ids []string
	if active != "" {
		ids = append(ids, active)
	}
	lines := SplitLinesInclusive(markdown)
	end, err := FrontmatterBounds(lines)
	if err != nil {
		return nil, err
	}
	inList := false
	for _, line := range lines[1:end] {
		content := TrimLineEnding(line)
		if content == "work_session_ids:" {
			inList = true
			continue
		}
		if inList {
			if value, ok := strings.CutPrefix(content, "  - "); ok {
				id := strings.TrimSpace(value)
				if !ValidTicketSessionID(id) {
					return nil, errors.New("Invalid session ID in work_session_ids front matter")
				}
				duplicate := false
				for _, existing := range ids {
					if existing == id {
						duplicate = true
						break
					}
				}
				if !duplicate {
					ids = append(ids, id)
				}
			} else if !strings.HasPrefix(content, " ") && content != "" {
				inList = false
			}
		}
	}
	return ids, nil
}

// recordTicketSession replaces the active work_session_id, removes the legacy
// list, and clears stale opencode-status only when the active binding changes.
func RecordTicketSession(markdown string, sessionID *string) (string, error) {
	previous, err := WorkSessionIDFromMarkdown(markdown)
	if err != nil {
		return "", err
	}
	if sessionID != nil && !ValidTicketSessionID(*sessionID) {
		return "", errors.New("Invalid OpenCode session ID")
	}
	lines := SplitLinesInclusive(markdown)
	end, err := FrontmatterBounds(lines)
	if err != nil {
		return "", err
	}
	hasLegacy := false
	for _, line := range lines[:end] {
		if TrimLineEnding(line) == "work_session_ids:" {
			hasLegacy = true
			break
		}
	}
	same := previous == "" && sessionID == nil || previous != "" && sessionID != nil && previous == *sessionID
	if same && !hasLegacy {
		return markdown, nil
	}
	var value *string
	if sessionID != nil {
		copied := *sessionID
		value = &copied
	}
	updated, err := ReplaceFrontmatterFields(markdown, []FrontmatterField{
		{Key: "work_session_id", Value: value},
		{Key: "work_session_ids", Value: nil},
	})
	if err != nil {
		return "", err
	}
	if !same {
		return ReplaceFrontmatterFields(updated, []FrontmatterField{{Key: "opencode-status", Value: nil}})
	}
	return updated, nil
}

// ValidWorkspaceSlug reports whether slug is one safe ticket-directory path
// component directly under the Workspace ticket root.
func ValidWorkspaceSlug(slug string) bool {
	return slug != "" && slug != "." && slug != ".." && !strings.ContainsAny(slug, `/\`)
}

// WorkspaceTicketPath resolves a ticket's canonical Markdown path in active
// storage or the Workspace's archived directory.
func WorkspaceTicketPath(ticketRoot, slug, filename string, archived bool) (string, error) {
	if !ValidWorkspaceSlug(slug) {
		return "", errors.New("invalid Workspace ticket location")
	}
	directory := filepath.Join(ticketRoot, slug)
	if archived {
		archive, err := TicketArchiveDirectory(directory, false)
		if err != nil {
			return "", err
		}
		directory = archive
	}
	return CanonicalTicket(directory, filename)
}

func CanonicalTicket(directory, filename string) (string, error) {
	if filename == "" || filename != filepath.Base(filename) || !strings.HasSuffix(filename, ".md") || filename == "archived" {
		return "", errors.New("Invalid Workspace ticket filename")
	}
	root, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return "", fmt.Errorf("Ticket directory: %w", err)
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return "", err
	}
	path, err := filepath.EvalSymlinks(filepath.Join(root, filename))
	if err != nil {
		return "", fmt.Errorf("Ticket file: %w", err)
	}
	path, err = filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if filepath.Dir(path) != root || !info.Mode().IsRegular() {
		return "", errors.New("Ticket must be a Markdown file directly inside the Workspace ticket directory")
	}
	return path, nil
}

func TicketArchiveDirectory(directory string, create bool) (string, error) {
	root, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return "", fmt.Errorf("Ticket directory: %w", err)
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return "", err
	}
	archive := filepath.Join(root, "archived")
	if create {
		if err := os.MkdirAll(archive, 0700); err != nil {
			return "", fmt.Errorf("Ticket archive: %w", err)
		}
	}
	canonical, err := filepath.EvalSymlinks(archive)
	if err != nil {
		return "", fmt.Errorf("Ticket archive: %w", err)
	}
	canonical, err = filepath.Abs(canonical)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(canonical)
	if err != nil {
		return "", err
	}
	if filepath.Dir(canonical) != root || !info.IsDir() {
		return "", errors.New("Ticket archive must be inside the Workspace ticket directory")
	}
	return canonical, nil
}

// replaceTicketMarkdown atomically replaces an existing file only when its
// bytes still match original. It never overwrites concurrent external edits.
func ReplaceTicketMarkdown(path, original, updated string) (bool, error) {
	if updated == original {
		return false, nil
	}
	TicketMarkdownMu.Lock()
	defer TicketMarkdownMu.Unlock()
	current, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	if string(current) != original {
		return false, errors.New("Ticket changed before replacement; no content was overwritten. Retry.")
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return false, fmt.Errorf("Could not create temporary ticket file: %w", err)
	}
	temporaryName := temporary.Name()
	cleanup := func() {
		_ = temporary.Close()
		_ = os.Remove(temporaryName)
	}
	if _, err := temporary.WriteString(updated); err != nil {
		cleanup()
		return false, err
	}
	if err := temporary.Sync(); err != nil {
		cleanup()
		return false, err
	}
	if err := temporary.Close(); err != nil {
		_ = os.Remove(temporaryName)
		return false, err
	}
	current, err = os.ReadFile(path)
	if err != nil {
		_ = os.Remove(temporaryName)
		return false, err
	}
	if string(current) != original {
		_ = os.Remove(temporaryName)
		return false, errors.New("Ticket changed before replacement; no content was overwritten. Retry.")
	}
	if err := os.Rename(temporaryName, path); err != nil {
		_ = os.Remove(temporaryName)
		return false, err
	}
	return true, nil
}

func MoveTicketSafely(source, destination, original, updated string) error {
	if err := os.Link(source, destination); err != nil {
		return fmt.Errorf("Could not move ticket; destination may already exist: %w", err)
	}
	if _, err := ReplaceTicketMarkdown(destination, original, updated); err != nil {
		_ = os.Remove(destination)
		return err
	}
	current, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if string(current) != original {
		return errors.New("Ticket changed during move; both copies were retained for recovery")
	}
	if err := os.Remove(source); err != nil {
		return fmt.Errorf("Could not remove original ticket; both copies were retained: %w", err)
	}
	return nil
}

func MoveTicketUnchanged(source, destination, original string) error {
	if err := os.Link(source, destination); err != nil {
		return fmt.Errorf("Could not move ticket; destination may already exist: %w", err)
	}
	current, err := os.ReadFile(source)
	if err != nil {
		_ = os.Remove(destination)
		return err
	}
	if string(current) != original {
		_ = os.Remove(destination)
		return errors.New("Ticket changed during move; original was retained for recovery")
	}
	if err := os.Remove(source); err != nil {
		return fmt.Errorf("Could not move ticket; both copies were retained: %w", err)
	}
	return nil
}

func CancelTicket(directory, filename string, archived bool, checkIdle func(string) error) error {
	var sourceDirectory string
	if archived {
		archive, err := TicketArchiveDirectory(directory, false)
		if err != nil {
			return err
		}
		sourceDirectory = archive
	} else {
		sourceDirectory = directory
	}
	source, err := CanonicalTicket(sourceDirectory, filename)
	if err != nil {
		return err
	}
	originalBytes, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	original := string(originalBytes)
	if status, found, err := FrontmatterValue(original, "status"); err != nil {
		return err
	} else if found && status == "done" {
		return errors.New("Done tickets cannot be cancelled.")
	}
	if _, _, err := FrontmatterValue(original, "archived_at"); err != nil {
		return err
	}
	ids, err := CollectTicketSessionIDs(original)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := checkIdle(id); err != nil {
			return err
		}
	}
	archive, err := TicketArchiveDirectory(directory, true)
	if err != nil {
		return err
	}
	timestamp := NowUTCStringMilliseconds()
	unbound, err := RecordTicketSession(original, nil)
	if err != nil {
		return err
	}
	updated, err := ReplaceFrontmatterFields(unbound, []FrontmatterField{
		{Key: "status", Value: StringPointer("cancelled")},
		{Key: "archived_at", Value: StringPointer(YamlString(timestamp))},
		{Key: "opencode-status", Value: nil},
	})
	if err != nil {
		return err
	}
	if archived {
		_, err = ReplaceTicketMarkdown(source, original, updated)
		return err
	}
	return MoveTicketSafely(source, filepath.Join(archive, filename), original, updated)
}

func UncancelTicket(directory, filename string, archived bool, checkIdle func(string) error) error {
	sourceDirectory := directory
	if archived {
		var err error
		sourceDirectory, err = TicketArchiveDirectory(directory, false)
		if err != nil {
			return err
		}
	}
	source, err := CanonicalTicket(sourceDirectory, filename)
	if err != nil {
		return err
	}
	originalBytes, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	original := string(originalBytes)
	if status, found, err := FrontmatterValue(original, "status"); err != nil {
		return err
	} else if !found || status != "cancelled" {
		return errors.New("Only cancelled tickets can be uncancelled.")
	}
	if _, _, err := FrontmatterValue(original, "archived_at"); err != nil {
		return err
	}
	ids, err := CollectTicketSessionIDs(original)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if err := checkIdle(id); err != nil {
			return err
		}
	}
	unbound, err := RecordTicketSession(original, nil)
	if err != nil {
		return err
	}
	updated, err := ReplaceFrontmatterFields(unbound, []FrontmatterField{
		{Key: "status", Value: StringPointer("draft")},
		{Key: "archived_at", Value: nil},
		{Key: "opencode-status", Value: nil},
	})
	if err != nil {
		return err
	}
	if archived {
		root, err := filepath.EvalSymlinks(directory)
		if err != nil {
			return err
		}
		root, err = filepath.Abs(root)
		if err != nil {
			return err
		}
		return MoveTicketSafely(source, filepath.Join(root, filename), original, updated)
	}
	_, err = ReplaceTicketMarkdown(source, original, updated)
	return err
}

type TicketWorktreePath struct {
	Path   string
	Branch string
}

// ticketWorktree reads the worktree metadata recorded in ticket front matter.
// A branch without a path is invalid, matching the Tauri reader.
func TicketWorktree(markdown string) (*TicketWorktreePath, error) {
	path, pathFound, err := FrontmatterValue(markdown, "worktree_path")
	if err != nil {
		return nil, err
	}
	branch, branchFound, err := FrontmatterValue(markdown, "worktree_branch")
	if err != nil {
		return nil, err
	}
	if !pathFound {
		if branchFound {
			return nil, errors.New("worktree_branch is present without worktree_path")
		}
		return nil, nil
	}
	path = strings.TrimSpace(path)
	if path == "" {
		return nil, errors.New("worktree_path in ticket front matter must not be empty")
	}
	if !filepath.IsAbs(path) {
		return nil, errors.New("worktree_path in ticket front matter must be absolute")
	}
	return &TicketWorktreePath{Path: path, Branch: strings.TrimSpace(branch)}, nil
}

func GitText(directory string, args ...string) (string, error) {
	command := exec.Command("git", args...)
	command.Dir = directory
	command.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	output, err := command.Output()
	if err != nil {
		return "", errors.New("Could not verify the recorded ticket worktree")
	}
	return strings.TrimSpace(string(output)), nil
}

func SameGitRepository(repository, candidate string) (bool, error) {
	commonDirectory := func(directory string) (string, error) {
		common, err := GitText(directory, "rev-parse", "--git-common-dir")
		if err != nil {
			return "", err
		}
		if !filepath.IsAbs(common) {
			common = filepath.Join(directory, common)
		}
		resolved, err := filepath.EvalSymlinks(common)
		if err != nil {
			return "", errors.New("Could not resolve Git common directory")
		}
		return resolved, nil
	}
	repositoryCommon, err := commonDirectory(repository)
	if err != nil {
		return false, err
	}
	candidateCommon, err := commonDirectory(candidate)
	if err != nil {
		return false, err
	}
	if repositoryCommon == candidateCommon {
		return true, nil
	}
	// OpenCode may create worktrees from another checkout of the same
	// repository. Their common directories differ, but their origin identity
	// still identifies the Workspace repository.
	repositoryOrigin, repoErr := GitText(repository, "remote", "get-url", "origin")
	candidateOrigin, candidateErr := GitText(candidate, "remote", "get-url", "origin")
	return repoErr == nil && candidateErr == nil && repositoryOrigin == candidateOrigin, nil
}

// ResolveTicketWorktree resolves the repository root or the validated worktree
// recorded in markdown. Tools, Docs, and new sessions use this directory; an
// existing OpenCode session keeps its own recorded location directory.
func ResolveTicketWorktree(repository, markdown string) (string, error) {
	worktree, err := TicketWorktree(markdown)
	if err != nil {
		return "", err
	}
	return ResolveTicketDirectory(repository, worktree)
}

// resolveTicketDirectory returns the repository root or the validated ticket
// worktree. Tools, Docs, and new sessions use this directory; an existing
// OpenCode session keeps its own recorded location directory.
func ResolveTicketDirectory(repository string, worktree *TicketWorktreePath) (string, error) {
	canonicalRepository, err := filepath.EvalSymlinks(repository)
	if err != nil {
		return "", fmt.Errorf("Workspace repository unavailable: %v", err)
	}
	if worktree == nil {
		return canonicalRepository, nil
	}
	path, err := filepath.EvalSymlinks(worktree.Path)
	if err != nil {
		return "", fmt.Errorf("Recorded ticket worktree is unavailable: %v", err)
	}
	if !app.IsDir(path) {
		return "", errors.New("Recorded ticket worktree is not a directory")
	}
	root, err := GitText(path, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return "", fmt.Errorf("Could not resolve recorded worktree root: %v", err)
	}
	if root != path {
		return "", errors.New("Recorded ticket worktree path is not the Git worktree root")
	}
	same, err := SameGitRepository(canonicalRepository, path)
	if err != nil {
		return "", err
	}
	if !same {
		return "", errors.New("Recorded ticket worktree belongs to a different Git repository")
	}
	if worktree.Branch != "" {
		actual, err := GitText(path, "branch", "--show-current")
		if err != nil {
			return "", err
		}
		if actual != "" && actual != worktree.Branch {
			return "", errors.New("Recorded ticket worktree branch has changed")
		}
	}
	return path, nil
}

func TicketSlug(title string) string {
	var slug strings.Builder
	separator := false
	for _, character := range title {
		if character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' {
			if separator && slug.Len() > 0 {
				slug.WriteByte('-')
			}
			if character >= 'A' && character <= 'Z' {
				character += 'a' - 'A'
			}
			slug.WriteRune(character)
			separator = false
		} else {
			separator = true
		}
		if slug.Len() >= 90 {
			break
		}
	}
	result := strings.TrimRight(slug.String(), "-")
	if result == "" {
		return "ticket"
	}
	return result
}

type DraftSaveError struct {
	message            string
	IncompleteFilename string
}

func (e *DraftSaveError) Error() string { return e.message }

func NormalizeProjectLabel(label string) (string, error) {
	label = strings.TrimSpace(label)
	if label == "" {
		return "", errors.New("Label cannot be blank.")
	}
	if utf8.RuneCountInString(label) > 80 {
		return "", errors.New("Labels must be 80 characters or fewer.")
	}
	for _, character := range label {
		if unicode.IsControl(character) {
			return "", errors.New("Labels cannot contain control characters.")
		}
	}
	return label, nil
}

func ValidateTicketProposal(title, body string) error {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if title == "" || len(title) > 240 {
		return errors.New("Ticket title must be 1 to 240 bytes.")
	}
	if body == "" || len(body) > 100000 {
		return errors.New("Ticket body must be 1 to 100,000 bytes.")
	}
	return nil
}

// createDraft creates a new Markdown draft exclusively. Existing files are
// never overwritten; a failed write retains any partial file for inspection.
func CreateDraft(directory, repository, title, body, label string) (Ticket, error) {
	title = strings.TrimSpace(title)
	body = strings.TrimSpace(body)
	if err := ValidateTicketProposal(title, body); err != nil {
		return Ticket{}, &DraftSaveError{message: "Ticket: " + err.Error()}
	}
	if err := os.MkdirAll(directory, 0700); err != nil {
		return Ticket{}, &DraftSaveError{message: fmt.Sprintf("Could not create Workspace ticket directory: %v", err)}
	}
	canonicalDirectory, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return Ticket{}, &DraftSaveError{message: fmt.Sprintf("Could not resolve Workspace ticket directory: %v", err)}
	}
	canonicalRepository, err := filepath.EvalSymlinks(repository)
	if err != nil {
		return Ticket{}, &DraftSaveError{message: fmt.Sprintf("Workspace repository unavailable: %v", err)}
	}
	canonicalDirectory, _ = filepath.Abs(canonicalDirectory)
	canonicalRepository, _ = filepath.Abs(canonicalRepository)
	if canonicalDirectory == canonicalRepository || strings.HasPrefix(canonicalDirectory, canonicalRepository+string(filepath.Separator)) {
		return Ticket{}, &DraftSaveError{message: "Workspace ticket storage must be outside the repository."}
	}
	label, err = NormalizeProjectLabel(label)
	if err != nil {
		return Ticket{}, &DraftSaveError{message: err.Error()}
	}
	labelField := "project_label: " + YamlString(label) + "\n"
	content := fmt.Sprintf("---\ntitle: %s\nstatus: draft\n%s---\n\n%s\n", YamlString(title), labelField, body)
	base := TicketSlug(title)
	for suffix := 1; suffix < 100000; suffix++ {
		stem := base
		if suffix > 1 {
			stem = base + "-" + strconv.Itoa(suffix)
		}
		filename := stem + ".md"
		path := filepath.Join(canonicalDirectory, filename)
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			if os.IsExist(err) {
				continue
			}
			return Ticket{}, &DraftSaveError{message: fmt.Sprintf("Could not create Workspace ticket: %v", err)}
		}
		if _, err := file.WriteString(content); err != nil {
			_ = file.Close()
			message := fmt.Sprintf("Could not write new Workspace ticket: %v. An incomplete file may remain or have been moved from: %s. Inspect and resolve it before retrying; do not create this ticket again until then.", err, filename)
			return Ticket{}, &DraftSaveError{message: message, IncompleteFilename: filename}
		}
		if err := file.Sync(); err != nil {
			_ = file.Close()
			message := fmt.Sprintf("Could not flush new Workspace ticket: %v. An incomplete file may remain or have been moved from: %s. Inspect and resolve it before retrying; do not create this ticket again until then.", err, filename)
			return Ticket{}, &DraftSaveError{message: message, IncompleteFilename: filename}
		}
		if err := file.Close(); err != nil {
			message := fmt.Sprintf("Could not flush new Workspace ticket: %v. An incomplete file may remain or have been moved from: %s. Inspect and resolve it before retrying; do not create this ticket again until then.", err, filename)
			return Ticket{}, &DraftSaveError{message: message, IncompleteFilename: filename}
		}
		created := ParseTicket(filename, content)
		created.Label = label
		created.Name = filename
		return created, nil
	}
	return Ticket{}, &DraftSaveError{message: "Could not create Workspace ticket: filename suffixes exhausted"}
}
