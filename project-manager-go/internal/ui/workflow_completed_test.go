package ui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOpenWorkSessionActiveDoneResumesRecordedSessionWithoutPromptOrCreate(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	f.sessionCalls.sessions = map[string]string{"ses_done": f.repo}
	content := "---\ntitle: Done\nstatus: done\nwork_session_id: ses_done\ncompleted_at: \"2026-01-02T03:04:05.000Z\"\n---\nBody\n"
	featureWriteFile(t, f.ticketPath, content)
	client, closeServer := f.client(t)
	defer closeServer()

	result, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{}, client)
	if err != nil {
		t.Fatalf("resume active done ticket: %v", err)
	}
	if result.SessionID != "ses_done" || !result.Completed || result.Archived || result.Created ||
		result.StartPrompt != "" || result.Directory != f.repo || result.TicketTitle != "Done" {
		t.Fatalf("completed resume result: %+v", result)
	}
	if got := featureReadFile(t, f.ticketPath); got != content {
		t.Fatalf("resuming done ticket rewrote content:\n%s", got)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.creates != 0 || f.sessionCalls.patches != 1 || f.sessionCalls.instructions != 1 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("done resume HTTP calls: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}

func TestOpenWorkSessionArchivedDoneResumesRecordedSession(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	f.sessionCalls.sessions = map[string]string{"ses_done": f.repo}
	content := "---\ntitle: Archived Done\nstatus: done\nwork_session_id: ses_done\narchived_at: \"2026-01-02T03:04:05.000Z\"\n---\nArchived body\n"
	archivedPath := filepath.Join(f.ticketDir, "archived", "ticket.md")
	featureWriteFile(t, archivedPath, content)
	if err := os.Remove(f.ticketPath); err != nil {
		t.Fatal(err)
	}
	client, closeServer := f.client(t)
	defer closeServer()

	result, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{Archived: true}, client)
	if err != nil {
		t.Fatalf("resume archived done ticket: %v", err)
	}
	if result.SessionID != "ses_done" || !result.Completed || !result.Archived || result.Created ||
		result.StartPrompt != "" || result.TicketTitle != "Archived Done" {
		t.Fatalf("archived completed resume result: %+v", result)
	}
	if got := featureReadFile(t, archivedPath); got != content {
		t.Fatalf("resuming archived done ticket rewrote content:\n%s", got)
	}
	if _, err := os.Stat(f.ticketPath); !os.IsNotExist(err) {
		t.Fatalf("archived ticket should not be created in active storage: %v", err)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.creates != 0 || f.sessionCalls.patches != 1 || f.sessionCalls.instructions != 1 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("archived done resume HTTP calls: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}

func TestOpenWorkSessionDoneWithoutRecordedSessionDoesNotCreate(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	content := "---\ntitle: Done\nstatus: done\n---\nBody\n"
	featureWriteFile(t, f.ticketPath, content)
	client, closeServer := f.client(t)
	defer closeServer()

	result, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{}, client)
	if err == nil || !strings.Contains(err.Error(), "no recorded OpenCode session") {
		t.Fatalf("expected missing recorded session error, got %v", err)
	}
	if !result.Completed || result.SessionID != "" {
		t.Fatalf("result: %+v", result)
	}
	if got := featureReadFile(t, f.ticketPath); got != content {
		t.Fatalf("ticket changed:\n%s", got)
	}
	if got := featureQueryString(t, f.dbPath, `SELECT COUNT(*) FROM sessions`); got != "0" {
		t.Fatalf("sessions created: %q", got)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.creates != 0 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("done ticket without session made create/other calls: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}

func TestOpenWorkSessionDoneMissingOpenCodeSessionDoesNotReplace(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	content := "---\ntitle: Done\nstatus: done\nwork_session_id: ses_missing\n---\nBody\n"
	featureWriteFile(t, f.ticketPath, content)
	client, closeServer := f.client(t)
	defer closeServer()

	result, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{}, client)
	if err == nil || !strings.Contains(err.Error(), "no longer available") || !strings.Contains(err.Error(), "ses_missing") {
		t.Fatalf("expected missing OpenCode session error, got %v", err)
	}
	if !result.Completed || result.SessionID != "" {
		t.Fatalf("result: %+v", result)
	}
	if got := featureReadFile(t, f.ticketPath); got != content {
		t.Fatalf("ticket changed:\n%s", got)
	}
	if got := featureQueryString(t, f.dbPath, `SELECT COUNT(*) FROM sessions`); got != "0" {
		t.Fatalf("replacement session recorded: %q", got)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.creates != 0 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("missing done session made create/other calls: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}

func TestOpenWorkSessionDoneForceNewRejected(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	f.sessionCalls.sessions = map[string]string{"ses_done": f.repo}
	content := "---\ntitle: Done\nstatus: done\nwork_session_id: ses_done\n---\nBody\n"
	featureWriteFile(t, f.ticketPath, content)
	client, closeServer := f.client(t)
	defer closeServer()

	_, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{ForceNew: true}, client)
	if err == nil || !strings.Contains(err.Error(), "Completed tickets cannot start a new session") {
		t.Fatalf("expected forceNew rejection, got %v", err)
	}
	if got := featureReadFile(t, f.ticketPath); got != content {
		t.Fatalf("ticket changed:\n%s", got)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.creates != 0 || f.sessionCalls.patches != 0 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("forceNew done made HTTP calls: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}

func TestOpenWorkSessionCancelledWithSessionResumesActiveAndArchived(t *testing.T) {
	for _, archived := range []bool{false, true} {
		name := "active"
		if archived {
			name = "archived"
		}
		t.Run(name, func(t *testing.T) {
			f := setupWorktreeWarningFixture(t, "", "", false)
			f.sessionCalls.sessions = map[string]string{"ses_cancelled": f.repo}
			content := "---\ntitle: Cancelled\nstatus: cancelled\nwork_session_id: ses_cancelled\narchived_at: \"2026-01-02T03:04:05.000Z\"\n---\nBody\n"
			path := f.ticketPath
			if archived {
				path = filepath.Join(f.ticketDir, "archived", "ticket.md")
			}
			featureWriteFile(t, path, content)
			client, closeServer := f.client(t)
			defer closeServer()

			result, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{Archived: archived}, client)
			if err != nil {
				t.Fatalf("resume cancelled ticket: %v", err)
			}
			if result.SessionID != "ses_cancelled" || !result.Cancelled || result.Completed || result.Archived != archived ||
				result.Created || result.StartPrompt != "" || result.TicketTitle != "Cancelled" {
				t.Fatalf("cancelled resume result: %+v", result)
			}
			if got := featureReadFile(t, path); got != content {
				t.Fatalf("resuming cancelled ticket rewrote content:\n%s", got)
			}
			f.sessionCalls.mu.Lock()
			if f.sessionCalls.creates != 0 || f.sessionCalls.patches != 1 || f.sessionCalls.instructions != 1 || len(f.sessionCalls.other) != 0 {
				f.sessionCalls.mu.Unlock()
				t.Fatalf("cancelled resume HTTP calls: %+v", f.sessionCalls)
			}
			f.sessionCalls.mu.Unlock()
		})
	}
}

func TestOpenWorkSessionCancelledWithoutRecordedSessionDoesNotCreate(t *testing.T) {
	for _, archived := range []bool{false, true} {
		name := "active"
		if archived {
			name = "archived"
		}
		t.Run(name, func(t *testing.T) {
			f := setupWorktreeWarningFixture(t, "", "", false)
			content := "---\ntitle: Cancelled\nstatus: cancelled\n---\nBody\n"
			path := f.ticketPath
			if archived {
				path = filepath.Join(f.ticketDir, "archived", "ticket.md")
			}
			featureWriteFile(t, path, content)
			client, closeServer := f.client(t)
			defer closeServer()

			result, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{Archived: archived}, client)
			if err == nil || !strings.Contains(err.Error(), "no recorded OpenCode session") {
				t.Fatalf("expected cancelled no-session error, got %v", err)
			}
			if !result.Cancelled || result.SessionID != "" {
				t.Fatalf("result: %+v", result)
			}
			if got := featureReadFile(t, path); got != content {
				t.Fatalf("cancelled ticket changed:\n%s", got)
			}
			f.sessionCalls.mu.Lock()
			if f.sessionCalls.creates != 0 || len(f.sessionCalls.other) != 0 {
				f.sessionCalls.mu.Unlock()
				t.Fatalf("cancelled no-session made HTTP calls: %+v", f.sessionCalls)
			}
			f.sessionCalls.mu.Unlock()
		})
	}
}

func TestOpenWorkSessionCancelledMissingOpenCodeSessionDoesNotReplace(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	content := "---\ntitle: Cancelled\nstatus: cancelled\nwork_session_id: ses_missing\n---\nBody\n"
	featureWriteFile(t, f.ticketPath, content)
	client, closeServer := f.client(t)
	defer closeServer()

	result, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{}, client)
	if err == nil || !strings.Contains(err.Error(), "no longer available") || !strings.Contains(err.Error(), "ses_missing") {
		t.Fatalf("expected missing cancelled session error, got %v", err)
	}
	if !result.Cancelled || result.SessionID != "" {
		t.Fatalf("result: %+v", result)
	}
	if got := featureReadFile(t, f.ticketPath); got != content {
		t.Fatalf("cancelled ticket changed:\n%s", got)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.creates != 0 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("missing cancelled session made create/other calls: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}

func TestOpenWorkSessionCancelledForceNewRejected(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	f.sessionCalls.sessions = map[string]string{"ses_cancelled": f.repo}
	content := "---\ntitle: Cancelled\nstatus: cancelled\nwork_session_id: ses_cancelled\n---\nBody\n"
	featureWriteFile(t, f.ticketPath, content)
	client, closeServer := f.client(t)
	defer closeServer()

	_, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{ForceNew: true}, client)
	if err == nil || !strings.Contains(err.Error(), "Cancelled tickets cannot start a new session") {
		t.Fatalf("expected cancelled forceNew rejection, got %v", err)
	}
	if got := featureReadFile(t, f.ticketPath); got != content {
		t.Fatalf("cancelled ticket changed:\n%s", got)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.creates != 0 || f.sessionCalls.patches != 0 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("forceNew cancelled made HTTP calls: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}

func TestOpenWorkSessionNonDoneMissingSessionStillCreatesReplacement(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	f.sessionCalls.directory = f.repo
	content := "---\ntitle: Progress\nstatus: in_progress\nwork_session_id: ses_missing\n---\nBody\n"
	featureWriteFile(t, f.ticketPath, content)
	client, closeServer := f.client(t)
	defer closeServer()

	result, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{}, client)
	if err != nil {
		t.Fatalf("non-done replacement should still work: %v", err)
	}
	if !result.Created || result.Completed || result.SessionID != "ses_created" {
		t.Fatalf("replacement result: %+v", result)
	}
	updated := featureReadFile(t, f.ticketPath)
	if !strings.Contains(updated, "work_session_id: ses_created") || !strings.Contains(updated, "status: in_progress") {
		t.Fatalf("replacement ticket content:\n%s", updated)
	}
	if got := featureQueryString(t, f.dbPath, `SELECT owner_workspace_id FROM sessions WHERE open_code_session_id = 'ses_created'`); got != "ws1" {
		t.Fatalf("replacement session owner: %q", got)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.creates != 1 || f.sessionCalls.patches != 1 || f.sessionCalls.instructions != 1 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("replacement HTTP calls: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}

func TestOpenWorkSessionConcurrentDoneStatusChangeDiscardsCreatedSession(t *testing.T) {
	f := setupWorktreeWarningFixture(t, "", "", false)
	f.sessionCalls.directory = f.repo
	content := "---\ntitle: Progress\nstatus: in_progress\n---\nBody\n"
	doneContent := "---\ntitle: Progress\nstatus: done\n---\nBody\n"
	featureWriteFile(t, f.ticketPath, content)
	f.sessionCalls.onCreate = func() {
		_ = os.WriteFile(f.ticketPath, []byte(doneContent), 0600)
	}
	client, closeServer := f.client(t)
	defer closeServer()

	result, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{}, client)
	if err == nil || !strings.Contains(err.Error(), "Ticket changed while opening session") ||
		!strings.Contains(err.Error(), "ticket status changed to done") ||
		!strings.Contains(err.Error(), "No session was created") {
		t.Fatalf("expected concurrent status change rejection, got %v", err)
	}
	if result.SessionID != "" || result.Created || !result.Completed {
		t.Fatalf("discarded created session result: %+v", result)
	}
	if got := featureReadFile(t, f.ticketPath); got != doneContent {
		t.Fatalf("done ticket gained a session binding:\n%s", got)
	}
	if got := featureQueryString(t, f.dbPath, `SELECT COUNT(*) FROM sessions`); got != "0" {
		t.Fatalf("created session recorded after conflict: %q", got)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.creates != 1 || f.sessionCalls.deletes != 1 || f.sessionCalls.patches != 0 ||
		f.sessionCalls.instructions != 0 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("concurrent status change HTTP calls: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}

func TestOpenWorkSessionConcurrentDoneStatusChangeDuringBindDiscardsCreatedSession(t *testing.T) {
	previous := ticketSessionBeforeReplace
	t.Cleanup(func() { ticketSessionBeforeReplace = previous })

	f := setupWorktreeWarningFixture(t, "", "", false)
	f.sessionCalls.directory = f.repo
	content := "---\ntitle: Progress\nstatus: in_progress\n---\nBody\n"
	doneContent := "---\ntitle: Progress\nstatus: done\n---\nBody\n"
	featureWriteFile(t, f.ticketPath, content)
	ticketSessionBeforeReplace = func() {
		_ = os.WriteFile(f.ticketPath, []byte(doneContent), 0600)
	}
	client, closeServer := f.client(t)
	defer closeServer()

	result, err := openWorkSessionWithClient(f.dbPath, f.ticketRoot, f.workspace, "ticket.md", workSessionOptions{}, client)
	if err == nil || !strings.Contains(err.Error(), "Ticket changed while opening session") ||
		!strings.Contains(err.Error(), "No session was created") {
		t.Fatalf("expected bind race rejection, got %v", err)
	}
	if result.SessionID != "" || result.Created || !result.Completed {
		t.Fatalf("discarded bind-race session result: %+v", result)
	}
	if got := featureReadFile(t, f.ticketPath); got != doneContent {
		t.Fatalf("done ticket gained a session binding:\n%s", got)
	}
	if got := featureQueryString(t, f.dbPath, `SELECT COUNT(*) FROM sessions`); got != "0" {
		t.Fatalf("created session recorded after bind race: %q", got)
	}
	f.sessionCalls.mu.Lock()
	if f.sessionCalls.creates != 1 || f.sessionCalls.deletes != 1 || f.sessionCalls.patches != 0 ||
		f.sessionCalls.instructions != 0 || len(f.sessionCalls.other) != 0 {
		f.sessionCalls.mu.Unlock()
		t.Fatalf("bind race HTTP calls: %+v", f.sessionCalls)
	}
	f.sessionCalls.mu.Unlock()
}
