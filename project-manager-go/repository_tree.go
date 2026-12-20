package main

import (
	"sort"
	"strings"
)

type repositoryTreeNode struct {
	Kind       string // "repository" or "directory"
	Name       string
	Repository repository
	Children   []*repositoryTreeNode
}

type repositoryTreeRoot struct {
	Path     string
	Name     string
	Children []*repositoryTreeNode
}

func normalizeRepositoryPath(path string) string {
	normalized := strings.ReplaceAll(path, "\\", "/")
	for strings.Contains(normalized, "//") {
		normalized = strings.ReplaceAll(normalized, "//", "/")
	}
	if len(normalized) > 1 {
		normalized = strings.TrimSuffix(normalized, "/")
	}
	return normalized
}

func repositoryPathBase(path string) string {
	parts := repositoryPathParts(path)
	if len(parts) == 0 {
		return path
	}
	return parts[len(parts)-1]
}

func repositoryPathParts(path string) []string {
	var parts []string
	for _, part := range strings.Split(normalizeRepositoryPath(path), "/") {
		if part != "" {
			parts = append(parts, part)
		}
	}
	return parts
}

func commonRepositoryParent(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	allParts := make([][]string, len(paths))
	for i, path := range paths {
		allParts[i] = repositoryPathParts(path)
	}
	var shared []string
	for index := 0; ; index++ {
		if index >= len(allParts[0]) {
			break
		}
		value := allParts[0][index]
		same := true
		for _, parts := range allParts {
			if index >= len(parts) || parts[index] != value {
				same = false
				break
			}
		}
		if !same {
			break
		}
		shared = append(shared, value)
	}
	prefix := ""
	if strings.HasPrefix(strings.ReplaceAll(paths[0], "\\", "/"), "/") {
		prefix = "/"
	}
	result := prefix + strings.Join(shared, "/")
	if len(shared) > 0 {
		result += "/"
	}
	return result
}

func relativeRepositorySegments(rootPath, repositoryPath string) []string {
	root := normalizeRepositoryPath(rootPath)
	repository := normalizeRepositoryPath(repositoryPath)
	rootPrefix := root
	if !strings.HasSuffix(rootPrefix, "/") {
		rootPrefix += "/"
	}
	var relative string
	switch {
	case strings.HasPrefix(repository, rootPrefix):
		relative = strings.TrimPrefix(repository, rootPrefix)
	case repository == root:
		relative = ""
	default:
		relative = repositoryPathBase(repository)
	}
	return repositoryPathParts(relative)
}

func repositoryNodeCount(nodes []*repositoryTreeNode) int {
	count := 0
	for _, node := range nodes {
		if node.Kind == "repository" {
			count++
		} else {
			count += repositoryNodeCount(node.Children)
		}
	}
	return count
}

func collapseSmallDirectoryGroups(nodes []*repositoryTreeNode) []*repositoryTreeNode {
	var result []*repositoryTreeNode
	for _, node := range nodes {
		if node.Kind == "repository" {
			result = append(result, node)
			continue
		}
		children := collapseSmallDirectoryGroups(node.Children)
		if repositoryNodeCount(children) <= 5 {
			result = append(result, children...)
			continue
		}
		copied := *node
		copied.Children = children
		result = append(result, &copied)
	}
	return result
}

func compareRepositoryNames(left, right string) bool {
	l, r := strings.ToLower(left), strings.ToLower(right)
	if l != r {
		return l < r
	}
	return left < right
}

func sortRepositorySiblings(nodes []*repositoryTreeNode) {
	sort.SliceStable(nodes, func(i, j int) bool {
		return compareRepositoryNames(nodes[i].Name, nodes[j].Name)
	})
	for _, node := range nodes {
		if node.Kind == "directory" {
			sortRepositorySiblings(node.Children)
		}
	}
}

func buildRepositoryDirectoryTree(directories []repositoryDirectory) []repositoryTreeRoot {
	totalEntries := 0
	for _, directory := range directories {
		totalEntries += len(directory.Repositories)
	}
	preserveStructure := totalEntries > 20

	type rootGroup struct {
		key     string
		entries []repositoryDirectory
	}
	var groups []rootGroup
	groupIndex := map[string]int{}
	if !preserveStructure {
		for _, directory := range directories {
			parts := repositoryPathParts(directory.Path)
			key := ""
			if len(parts) > 0 {
				key = parts[0]
			}
			index, ok := groupIndex[key]
			if !ok {
				index = len(groups)
				groupIndex[key] = index
				groups = append(groups, rootGroup{key: key})
			}
			groups[index].entries = append(groups[index].entries, directory)
		}
	}
	var grouped []repositoryDirectory
	if preserveStructure {
		grouped = directories
	} else {
		for _, group := range groups {
			if len(group.entries) < 2 {
				grouped = append(grouped, group.entries...)
				continue
			}
			var merged []repository
			var paths []string
			for _, directory := range group.entries {
				merged = append(merged, directory.Repositories...)
				paths = append(paths, directory.Path)
			}
			if len(merged) > 5 {
				grouped = append(grouped, group.entries...)
				continue
			}
			grouped = append(grouped, repositoryDirectory{Path: normalizeRepositoryPath(commonRepositoryParent(paths)), Repositories: merged})
		}
	}

	var roots []repositoryTreeRoot
	for _, directory := range grouped {
		root := repositoryTreeRoot{Path: directory.Path, Name: repositoryPathBase(directory.Path)}
		for _, entry := range directory.Repositories {
			segments := relativeRepositorySegments(directory.Path, entry.Path)
			if len(segments) == 0 {
				segments = []string{entry.Name}
			}
			children := &root.Children
			for _, segment := range segments[:len(segments)-1] {
				var folder *repositoryTreeNode
				for _, candidate := range *children {
					if candidate.Kind == "directory" && candidate.Name == segment {
						folder = candidate
						break
					}
				}
				if folder == nil {
					folder = &repositoryTreeNode{Kind: "directory", Name: segment}
					*children = append(*children, folder)
				}
				children = &folder.Children
			}
			repositoryCopy := entry
			*children = append(*children, &repositoryTreeNode{Kind: "repository", Name: entry.Name, Repository: repositoryCopy})
		}
		if !preserveStructure {
			root.Children = collapseSmallDirectoryGroups(root.Children)
		}
		sortRepositorySiblings(root.Children)
		roots = append(roots, root)
	}
	sort.SliceStable(roots, func(i, j int) bool {
		return compareRepositoryNames(roots[i].Name, roots[j].Name)
	})
	return roots
}

func filterRepositoryDirectoryTree(roots []repositoryTreeRoot, query string) []repositoryTreeRoot {
	needle := strings.ToLower(strings.TrimSpace(query))
	if needle == "" {
		return roots
	}
	var filterNodes func(nodes []*repositoryTreeNode) []*repositoryTreeNode
	filterNodes = func(nodes []*repositoryTreeNode) []*repositoryTreeNode {
		var result []*repositoryTreeNode
		for _, node := range nodes {
			if node.Kind == "repository" {
				text := strings.ToLower(node.Repository.Name + "\n" + node.Repository.Path)
				if strings.Contains(text, needle) {
					result = append(result, node)
				}
				continue
			}
			children := filterNodes(node.Children)
			if len(children) > 0 {
				copied := *node
				copied.Children = children
				result = append(result, &copied)
			}
		}
		return result
	}
	var filtered []repositoryTreeRoot
	for _, root := range roots {
		children := filterNodes(root.Children)
		if len(children) > 0 {
			copied := root
			copied.Children = children
			filtered = append(filtered, copied)
		}
	}
	return filtered
}
