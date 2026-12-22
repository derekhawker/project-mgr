package ticketfiles

import (
	"os"

	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReadTickets(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "one.md")
	data := []byte("---\ntitle: \"A ticket\"\nstatus: draft\n---\n\n## Idea\n\nHello.\n")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	stamp := time.Unix(1234567890, 0)
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "archived"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "archived", "old.md"), data, 0600); err != nil {
		t.Fatal(err)
	}
	tickets, err := ReadTickets(dir)
	if err != nil || len(tickets) != 1 {
		t.Fatalf("readTickets: got %v, %v", tickets, err)
	}
	if tickets[0].Title != "A ticket" || tickets[0].Status != "draft" || tickets[0].Body != "## Idea\n\nHello." {
		t.Fatalf("unexpected ticket: %+v", tickets[0])
	}
	after, err := os.ReadFile(path)
	if err != nil || string(after) != string(data) {
		t.Fatalf("source changed: %q, %v", after, err)
	}
	info, err := os.Stat(path)
	if err != nil || !info.ModTime().Equal(stamp) {
		t.Fatalf("mtime changed: %v, %v", info, err)
	}
}

func TestParseTicketWithoutValidMetadata(t *testing.T) {
	got := ParseTicket("fallback.md", "---\ntitle: [invalid\n---\nbody")
	if got.Title != "fallback" || got.Status != "unknown" || got.Body == "" {
		t.Fatalf("unexpected fallback: %+v", got)
	}
}

func TestTicketMetadataHidesOpenCodeStatus(t *testing.T) {
	ticket := ParseTicket("ticket.md", "---\ntitle: Example\nstatus: draft\nproject_label: Project\nopencode-status: running\n---\nBody\n")
	joined := strings.Join(ticket.Metadata, "\n")
	if !strings.Contains(joined, "project_label: Project") || strings.Contains(joined, "opencode-status") {
		t.Fatalf("unexpected metadata: %q", joined)
	}
}

func TestReadTicketsMissingDirectory(t *testing.T) {
	tickets, err := ReadTickets(filepath.Join(t.TempDir(), "missing"))
	if err != nil || len(tickets) != 0 {
		t.Fatalf("missing directory: %v, %v", tickets, err)
	}
}

func TestReadTicketsOrdersByStatusThenMostRecent(t *testing.T) {
	dir := t.TempDir()
	for _, item := range []struct {
		name, status string
		modified     int64
	}{
		{"draft.md", "draft", 30}, {"old-blocked.md", "blocked", 10},
		{"new-blocked.md", "blocked", 20}, {"progress.md", "in_progress", 5},
	} {
		path := filepath.Join(dir, item.name)
		if err := os.WriteFile(path, []byte("---\ntitle: "+item.name+"\nstatus: "+item.status+"\nproject_label: Example\n---\nBody\n"), 0600); err != nil {
			t.Fatal(err)
		}
		stamp := time.Unix(item.modified, 0)
		if err := os.Chtimes(path, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	tickets, err := ReadTickets(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"new-blocked.md", "old-blocked.md", "progress.md", "draft.md"}
	for i, name := range want {
		if tickets[i].Name != name || tickets[i].Label != "Example" {
			t.Fatalf("ticket %d: %+v", i, tickets[i])
		}
	}
}
