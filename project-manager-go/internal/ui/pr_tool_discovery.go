package ui

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	pullRequestToolTreeLimit = 32 * 1024 * 1024
	pullRequestToolBlobLimit = 2 * 1024 * 1024
)

type pullRequestToolGroup struct {
	Package     []repoToolEntry
	Make        []repoToolEntry
	RootPackage bool
	RootManager string
}

type pullRequestTreeFile struct {
	mode string
	oid  string
	name string
}

// discoverPullRequestTools inspects only Git objects reachable from head. It
// does not read the checked-out working tree or create a checkout.
func discoverPullRequestTools(root, head string) (pullRequestToolGroup, error) {
	if !validPullRequestCommitID(head) {
		return pullRequestToolGroup{}, errors.New("Invalid pull request commit ID.")
	}
	head = strings.ToLower(head)
	if _, err := runGitPRInspect(root, 20*time.Second, 4096, "cat-file", "-e", head+"^{commit}"); err != nil {
		return pullRequestToolGroup{}, errors.New("Pull request commit is unavailable in the repository.")
	}
	tree, err := runGitPRInspect(root, 30*time.Second, pullRequestToolTreeLimit,
		"ls-tree", "-r", "-z", "--full-tree", head)
	if err != nil {
		return pullRequestToolGroup{}, fmt.Errorf("Could not inspect pull request files: %w", err)
	}
	files, err := parsePullRequestToolTree(tree)
	if err != nil {
		return pullRequestToolGroup{}, err
	}
	group := pullRequestToolGroup{}
	makefiles := map[string]map[string]string{}
	lockfilesByDir := map[string][]string{}
	rootManager := ""
	for _, file := range files {
		parent, name := path.Split(file.name)
		directory := strings.TrimSuffix(parent, "/")
		if manager, ok := pullRequestLockfileManager(name); ok {
			if file.mode != "100644" && file.mode != "100755" {
				return pullRequestToolGroup{}, fmt.Errorf("Pull request lockfile %s must be a regular file.", file.name)
			}
			lockfilesByDir[directory] = append(lockfilesByDir[directory], name)
			if directory == "" {
				rootManager = manager
			}
		}
		if file.mode != "100644" && file.mode != "100755" {
			// This excludes symlinks and gitlinks. Only regular tracked blobs
			// are eligible project files.
			continue
		}
		if name == "package.json" {
			if directory == "" {
				group.RootPackage = true
			}
			data, err := pullRequestToolBlob(root, file.oid)
			if err != nil {
				continue
			}
			for _, script := range parsePackageScripts(data) {
				group.Package = append(group.Package, repoToolEntry{Name: script, Directory: directory})
			}
		}
		if name == "GNUmakefile" || name == "makefile" || name == "Makefile" {
			if makefiles[directory] == nil {
				makefiles[directory] = map[string]string{}
			}
			makefiles[directory][name] = file.oid
		}
	}
	for directory, names := range makefiles {
		for _, name := range []string{"GNUmakefile", "makefile", "Makefile"} {
			oid, ok := names[name]
			if !ok {
				continue
			}
			data, err := pullRequestToolBlob(root, oid)
			if err != nil {
				break
			}
			for _, target := range parseMakeTargets(string(data)) {
				group.Make = append(group.Make, repoToolEntry{Name: target, Directory: directory})
			}
			break
		}
	}
	sort.Slice(group.Package, func(i, j int) bool {
		if group.Package[i].Directory != group.Package[j].Directory {
			return group.Package[i].Directory < group.Package[j].Directory
		}
		return group.Package[i].Name < group.Package[j].Name
	})
	sort.Slice(group.Make, func(i, j int) bool {
		if group.Make[i].Directory != group.Make[j].Directory {
			return group.Make[i].Directory < group.Make[j].Directory
		}
		return group.Make[i].Name < group.Make[j].Name
	})
	lockfileDirs := make([]string, 0, len(lockfilesByDir))
	for directory := range lockfilesByDir {
		lockfileDirs = append(lockfileDirs, directory)
	}
	sort.Strings(lockfileDirs)
	for _, directory := range lockfileDirs {
		names := lockfilesByDir[directory]
		if len(names) <= 1 {
			continue
		}
		sort.Strings(names)
		location := "the repository root"
		if directory != "" {
			location = directory
		}
		return pullRequestToolGroup{}, fmt.Errorf("Multiple package manager lockfiles were found in %s: %s.", location, strings.Join(names, ", "))
	}
	if group.RootPackage {
		group.RootManager = "npm"
		if rootManager != "" {
			group.RootManager = rootManager
		}
	}
	return group, nil
}

func parsePullRequestToolTree(data []byte) ([]pullRequestTreeFile, error) {
	var files []pullRequestTreeFile
	for _, record := range bytes.Split(data, []byte{0}) {
		if len(record) == 0 {
			continue
		}
		metadata, name, found := bytes.Cut(record, []byte{'\t'})
		if !found {
			return nil, errors.New("Pull request commit has an invalid tree entry.")
		}
		parts := bytes.Fields(metadata)
		if len(parts) != 3 {
			return nil, errors.New("Pull request commit has an invalid tree entry.")
		}
		if !utf8.Valid(name) {
			continue
		}
		fileName := string(name)
		if !validPullRequestToolPath(fileName) || pullRequestToolPathExcluded(fileName) {
			continue
		}
		mode, objectType, oid := string(parts[0]), string(parts[1]), string(parts[2])
		if objectType != "blob" && mode != "160000" {
			return nil, errors.New("Pull request commit has an invalid tree object.")
		}
		if objectType == "blob" && !validPullRequestObjectID(oid) {
			return nil, errors.New("Pull request commit has an invalid blob ID.")
		}
		files = append(files, pullRequestTreeFile{mode: mode, oid: oid, name: fileName})
	}
	return files, nil
}

func validPullRequestObjectID(value string) bool {
	return validPullRequestCommitID(value)
}

func validPullRequestToolPath(value string) bool {
	if value == "" || !utf8.ValidString(value) || strings.ContainsRune(value, '\\') || strings.HasPrefix(value, "/") || !fs.ValidPath(value) {
		return false
	}
	for _, component := range strings.Split(value, "/") {
		if component == "" || component == "." || component == ".." {
			return false
		}
	}
	return true
}

func pullRequestToolPathExcluded(value string) bool {
	components := strings.Split(value, "/")
	if len(components) < 1 || len(components)-1 > 12 {
		return true
	}
	for _, component := range components[:len(components)-1] {
		if strings.HasPrefix(component, ".") || repoDirSkip[component] || repoDirSkip[strings.ToLower(component)] {
			return true
		}
	}
	return false
}

func pullRequestToolBlob(root, oid string) ([]byte, error) {
	data, err := runGitPRInspect(root, 10*time.Second, pullRequestToolBlobLimit, "cat-file", "blob", oid)
	if err != nil {
		return nil, fmt.Errorf("Could not read a pull request tool definition: %w", err)
	}
	return data, nil
}
