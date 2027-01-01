package repotools

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	app "github.com/derekhawker/project-mgr/project-manager-go/internal/app"
	managementdb "github.com/derekhawker/project-mgr/project-manager-go/internal/managementdb"
)

type Entry struct {
	Name      string
	Directory string
}

type Group struct {
	RepositoryID string
	Name         string
	Path         string
	Package      []Entry
	Make         []Entry
	InstallNeed  bool
}

var DirSkip = map[string]bool{
	".git": true, "node_modules": true, "vendor": true, "bower_components": true,
	"third_party": true, "pods": true, "carthage": true, "venv": true,
	"virtualenv": true, "site-packages": true, "target": true, "dist": true,
	"build": true, "release": true,
}

func ParsePackageScripts(data []byte) []string {
	var parsed struct {
		Scripts map[string]json.RawMessage `json:"scripts"`
	}
	if json.Unmarshal(data, &parsed) != nil {
		return nil
	}
	names := make([]string, 0, len(parsed.Scripts))
	for name := range parsed.Scripts {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func ParseMakeTargets(contents string) []string {
	seen := map[string]bool{}
	var targets []string
	for _, rawLine := range strings.Split(contents, "\n") {
		line := strings.TrimSuffix(rawLine, "\r")
		if line == "" || strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t") || strings.HasPrefix(line, "#") {
			continue
		}
		index := strings.IndexByte(line, ':')
		if index < 0 {
			continue
		}
		// Skip make variable assignments such as `NAME := value`.
		if index+1 < len(line) && line[index+1] == '=' {
			continue
		}
		for _, raw := range strings.Fields(line[:index]) {
			if raw == "" || strings.HasPrefix(raw, ".") || strings.Contains(raw, "%") {
				continue
			}
			valid := true
			for _, r := range raw {
				if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("_@./-", r)) {
					valid = false
					break
				}
			}
			if valid && !seen[raw] {
				seen[raw] = true
				targets = append(targets, raw)
			}
		}
	}
	sort.Strings(targets)
	return targets
}

func PackageScriptsAt(path string) []string {
	data, err := os.ReadFile(filepath.Join(path, "package.json"))
	if err != nil {
		return nil
	}
	return ParsePackageScripts(data)
}

func MakeTargetsAt(path string) []string {
	for _, name := range []string{"GNUmakefile", "makefile", "Makefile"} {
		data, err := os.ReadFile(filepath.Join(path, name))
		if err == nil {
			return ParseMakeTargets(string(data))
		}
	}
	return nil
}

type ProjectDir struct {
	Rel  string
	Path string
}

func DiscoverProjectDirs(root string) []ProjectDir {
	var found []ProjectDir
	var visit func(directory string, depth int)
	visit = func(directory string, depth int) {
		if depth > 12 {
			return
		}
		rel, _ := filepath.Rel(root, directory)
		if rel == "." {
			rel = ""
		}
		found = append(found, ProjectDir{Rel: filepath.ToSlash(rel), Path: directory})
		entries, err := os.ReadDir(directory)
		if err != nil {
			return
		}
		for _, entry := range entries {
			if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
				continue
			}
			name := entry.Name()
			if strings.HasPrefix(name, ".") || DirSkip[name] || DirSkip[strings.ToLower(name)] {
				continue
			}
			visit(filepath.Join(directory, name), depth+1)
		}
	}
	visit(root, 0)
	return found
}

func Discover(repositoryID, name, root string) (Group, error) {
	canonical, err := managementdb.ValidateRepoRoot(root)
	if err != nil {
		return Group{}, fmt.Errorf("Repository %s is unavailable: %v", name, err)
	}
	group := Group{
		RepositoryID: repositoryID, Name: name, Path: canonical,
		InstallNeed: FileExists(filepath.Join(canonical, "package.json")) && !app.IsDir(filepath.Join(canonical, "node_modules")),
	}
	for _, dir := range DiscoverProjectDirs(canonical) {
		for _, script := range PackageScriptsAt(dir.Path) {
			group.Package = append(group.Package, Entry{Name: script, Directory: dir.Rel})
		}
		for _, target := range MakeTargetsAt(dir.Path) {
			group.Make = append(group.Make, Entry{Name: target, Directory: dir.Rel})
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
	return group, nil
}

func FileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}
