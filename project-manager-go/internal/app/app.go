package app

import (
	"os"
	"path/filepath"
	"strings"
)

type Workspace struct{ ID, Name, Slug string }

type Repository struct {
	ID, Name, Path string
	Enabled        bool
}

type RepositoryDirectory struct {
	Path         string
	Repositories []Repository
}

type ModelReference struct {
	ProviderID string `json:"providerID"`
	ID         string `json:"id"`
}

func (m ModelReference) Key() string {
	return m.ProviderID + "/" + m.ID
}

func IsDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func PathWithin(path, root string) bool {
	if path == root {
		return true
	}
	return strings.HasPrefix(path, root+string(filepath.Separator))
}

func SafeSlug(slug string) bool {
	if slug == "" || len(slug) > 110 {
		return false
	}
	for _, r := range slug {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
			return false
		}
	}
	return true
}

func ValidateSafeName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errorsNewNameEmpty
	}
	for _, r := range name {
		if r < 0x20 || r == 0x7f {
			return errorsNewNameControl
		}
	}
	return nil
}

func WorkspaceTitleFromRepositoryName(name string) string {
	var parts []string
	var current []rune
	runes := []rune(strings.TrimSpace(name))
	flush := func() {
		if len(current) > 0 {
			parts = append(parts, string(current))
			current = nil
		}
	}
	for i, r := range runes {
		if r == '-' || r == '_' || r == ' ' || r == '\t' || r == '\n' {
			flush()
			continue
		}
		if i > 0 && r >= 'A' && r <= 'Z' {
			prev := runes[i-1]
			nextLower := i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z'
			if (prev >= 'a' && prev <= 'z' || prev >= '0' && prev <= '9') || (prev >= 'A' && prev <= 'Z' && nextLower) {
				flush()
			}
		}
		current = append(current, r)
	}
	flush()
	for i, part := range parts {
		runes := []rune(part)
		if len(runes) > 0 {
			runes[0] = []rune(strings.ToUpper(string(runes[0])))[0]
			parts[i] = string(runes)
		}
	}
	return strings.Join(parts, " ")
}
