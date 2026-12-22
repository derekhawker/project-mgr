package ticketfiles

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type Ticket struct {
	Name           string
	Title          string
	Status         string
	Body           string
	Content        string
	Label          string
	WorkSessionID  string
	HasWorkSession bool
	OpencodeStatus string
	Modified       time.Time
	ArchivedAt     time.Time
	Metadata       []string
}

func NowUTCStringMilliseconds() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
}

// readTickets reads only active ticket files; it never updates their metadata.
func ReadTickets(dir string) ([]Ticket, error) {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return []Ticket{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open ticket directory: %w", err)
	}
	tickets := make([]Ticket, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", entry.Name(), err)
		}
		info, err := entry.Info()
		if err != nil {
			return nil, fmt.Errorf("stat %s: %w", entry.Name(), err)
		}
		t := ParseTicket(entry.Name(), string(data))
		t.Modified = info.ModTime()
		tickets = append(tickets, t)
	}
	SortTickets(tickets, "status")
	return tickets, nil
}

func SortTickets(tickets []Ticket, mode string) {
	sort.SliceStable(tickets, func(i, j int) bool {
		a, b := tickets[i], tickets[j]
		if mode == "title" {
			return a.Title < b.Title
		}
		if mode == "modified" || mode == "archived" {
			ta, tb := a.Modified, b.Modified
			if mode == "archived" {
				if !a.ArchivedAt.IsZero() {
					ta = a.ArchivedAt
				}
				if !b.ArchivedAt.IsZero() {
					tb = b.ArchivedAt
				}
			}
			if !ta.Equal(tb) {
				return ta.After(tb)
			}
			return a.Title < b.Title
		}
		ra, rb := StatusRank(a.Status), StatusRank(b.Status)
		if ra != rb {
			return ra < rb
		}
		if ra == 3 && a.Status != b.Status {
			return a.Status < b.Status
		}
		if !a.Modified.Equal(b.Modified) {
			return a.Modified.After(b.Modified)
		}
		return a.Title < b.Title
	})
}

func StatusRank(status string) int {
	switch status {
	case "blocked":
		return 0
	case "in_progress":
		return 1
	case "draft":
		return 2
	default:
		return 3
	}
}

func ParseTicket(name, text string) Ticket {
	t := Ticket{Name: name, Title: strings.TrimSuffix(name, filepath.Ext(name)), Status: "unknown", Body: text, Content: text}
	if id, err := WorkSessionIDFromMarkdown(text); err == nil && id != "" {
		t.WorkSessionID, t.HasWorkSession = id, true
	}
	if status, found, err := FrontmatterValue(text, "opencode-status"); err == nil && found {
		t.OpencodeStatus = status
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if !strings.HasPrefix(text, "---\n") {
		return t
	}
	end := strings.Index(text[4:], "\n---\n")
	if end < 0 {
		return t
	}
	var metadata struct {
		Title      string `yaml:"title"`
		Status     string `yaml:"status"`
		Label      string `yaml:"project_label"`
		ArchivedAt string `yaml:"archived_at"`
	}
	if yaml.Unmarshal([]byte(text[4:4+end]), &metadata) != nil {
		return t
	}
	var doc yaml.Node
	if yaml.Unmarshal([]byte(text[4:4+end]), &doc) == nil && len(doc.Content) > 0 && doc.Content[0].Kind == yaml.MappingNode {
		fields := doc.Content[0].Content
		for i := 0; i+1 < len(fields); i += 2 {
			if fields[i].Value == "opencode-status" {
				continue
			}
			var value any
			if fields[i+1].Decode(&value) == nil {
				t.Metadata = append(t.Metadata, fmt.Sprintf("%s: %v", fields[i].Value, value))
			}
		}
	}
	if metadata.Title != "" {
		t.Title = metadata.Title
	}
	if metadata.Status != "" {
		t.Status = metadata.Status
	}
	t.Label = metadata.Label
	if parsed, err := time.Parse(time.RFC3339, metadata.ArchivedAt); err == nil {
		t.ArchivedAt = parsed
	}
	t.Body = strings.TrimSpace(text[4+end+5:])
	return t
}
