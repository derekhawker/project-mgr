package ticketfiles

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestArchiveTerminalTicketsMovesDoneAndCancelledPreservingBytes(t *testing.T) {
	dir := t.TempDir()
	doneContent := "---\r\ntitle: Done\r\nstatus: done\r\nwork_session_id: ses_done\r\ncompleted_at: \"2026-01-02T03:04:05.000Z\"\r\nproject_label: \"Alpha\"\r\n---\r\nBody line\r\nMore\r\n"
	cancelledContent := "---\ntitle: Cancelled\nstatus: cancelled\nwork_session_id: ses_cancel\ncompleted_at: \"2026-01-03T03:04:05.000Z\"\n---\nCancelled body\n"
	draftContent := "---\ntitle: Draft\nstatus: draft\nwork_session_id: ses_draft\n---\nDraft body\n"
	blockedContent := "---\ntitle: Blocked\nstatus: blocked\n---\nBlocked body\n"
	for name, content := range map[string]string{
		"done.md":      doneContent,
		"cancelled.md": cancelledContent,
		"draft.md":     draftContent,
		"blocked.md":   blockedContent,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}

	result, err := ArchiveTerminalTickets(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Failures) != 0 {
		t.Fatalf("unexpected failures: %+v", result.Failures)
	}
	if len(result.Moved) != 2 || result.Moved[0].Name != "cancelled.md" || result.Moved[0].Status != "cancelled" ||
		result.Moved[1].Name != "done.md" || result.Moved[1].Status != "done" {
		t.Fatalf("moved tickets: %+v", result.Moved)
	}
	for _, name := range []string{"done.md", "cancelled.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Fatalf("%s should be moved out of active tickets: %v", name, err)
		}
	}
	for name, content := range map[string]string{"draft.md": draftContent, "blocked.md": blockedContent} {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || string(data) != content {
			t.Fatalf("%s changed: %q, %v", name, data, err)
		}
	}

	archivedDone, err := os.ReadFile(filepath.Join(dir, "archived", "done.md"))
	if err != nil {
		t.Fatal(err)
	}
	doneText := string(archivedDone)
	archivedLine := ""
	for _, line := range strings.SplitAfter(doneText, "\n") {
		if strings.HasPrefix(line, "archived_at:") {
			archivedLine = line
			break
		}
	}
	if archivedLine == "" || !strings.HasSuffix(archivedLine, "\r\n") {
		t.Fatalf("done ticket missing CRLF archived_at: %q\n%s", archivedLine, doneText)
	}
	timestamp, found, err := FrontmatterValue(doneText, "archived_at")
	if err != nil || !found {
		t.Fatalf("archived_at: %q, %v, %v", timestamp, found, err)
	}
	if _, err := time.Parse("2006-01-02T15:04:05.000Z", timestamp); err != nil {
		t.Fatalf("archived_at timestamp %q: %v", timestamp, err)
	}
	if stripped := strings.Replace(doneText, archivedLine, "", 1); stripped != doneContent {
		t.Fatalf("archived done ticket bytes changed beyond archived_at:\n%s", stripped)
	}
	if status, found, err := FrontmatterValue(doneText, "status"); err != nil || !found || status != "done" {
		t.Fatalf("done status: %q, %v, %v", status, found, err)
	}
	if session, found, err := FrontmatterValue(doneText, "work_session_id"); err != nil || !found || session != "ses_done" {
		t.Fatalf("done session: %q, %v, %v", session, found, err)
	}

	archivedCancelled := readArchiveTestFile(t, filepath.Join(dir, "archived", "cancelled.md"))
	if !strings.Contains(archivedCancelled, "status: cancelled\n") ||
		!strings.Contains(archivedCancelled, "work_session_id: ses_cancel\n") ||
		!strings.Contains(archivedCancelled, "completed_at: \"2026-01-03T03:04:05.000Z\"\n") ||
		!strings.HasSuffix(archivedCancelled, "---\nCancelled body\n") {
		t.Fatalf("cancelled ticket changed:\n%s", archivedCancelled)
	}
	cancelledLine := ""
	for _, line := range strings.SplitAfter(archivedCancelled, "\n") {
		if strings.HasPrefix(line, "archived_at:") {
			cancelledLine = line
			break
		}
	}
	if cancelledLine == "" || strings.Replace(archivedCancelled, cancelledLine, "", 1) != cancelledContent {
		t.Fatalf("archived cancelled ticket bytes changed beyond archived_at:\n%s", archivedCancelled)
	}
}

func TestArchiveTerminalTicketsSkipsIneligibleEntriesWithoutCreatingArchive(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "draft.md"), []byte("---\ntitle: Draft\nstatus: draft\n---\nBody\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "malformed.md"), []byte("---\ntitle: Bad\nstatus: done\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "unknown.md"), []byte("---\ntitle: Unknown\nstatus: Done\n---\nBody\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "missing-status.md"), []byte("---\ntitle: Missing\n---\nBody\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), []byte("status: done\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "folder.md"), 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "..", "linked-target.md")
	targetContent := "---\ntitle: Target\nstatus: done\n---\nBody\n"
	if err := os.WriteFile(target, []byte(targetContent), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "link.md")); err != nil {
		t.Fatal(err)
	}

	result, err := ArchiveTerminalTickets(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Moved) != 0 || len(result.Failures) != 0 {
		t.Fatalf("ineligible entries should be skipped: %+v", result)
	}
	if _, err := os.Stat(filepath.Join(dir, "archived")); !os.IsNotExist(err) {
		t.Fatalf("archived directory should not be created with nothing to move: %v", err)
	}
	for _, name := range []string{"draft.md", "malformed.md", "unknown.md", "missing-status.md", "notes.txt", "link.md"} {
		if _, err := os.Lstat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("%s changed: %v", name, err)
		}
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != targetContent {
		t.Fatalf("symlink target changed: %q, %v", data, err)
	}
}

func TestArchiveTerminalTicketsCollisionReportedWithoutBlockingOtherMoves(t *testing.T) {
	dir := t.TempDir()
	collidingA := "---\ntitle: A\nstatus: done\nwork_session_id: ses_a\n---\nA body\n"
	collidingC := "---\ntitle: C\nstatus: cancelled\n---\nC body\n"
	movingB := "---\ntitle: B\nstatus: cancelled\nwork_session_id: ses_b\n---\nB body\n"
	for name, content := range map[string]string{
		"a-done.md":   collidingA,
		"b-cancel.md": movingB,
		"c-done.md":   collidingC,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	existingA := "existing archived A\n"
	existingC := "existing archived C\n"
	archiveDir := filepath.Join(dir, "archived")
	if err := os.Mkdir(archiveDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(archiveDir, "a-done.md"), []byte(existingA), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(archiveDir, "c-done.md"), []byte(existingC), 0600); err != nil {
		t.Fatal(err)
	}

	result, err := ArchiveTerminalTickets(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Moved) != 1 || result.Moved[0].Name != "b-cancel.md" || result.Moved[0].Status != "cancelled" {
		t.Fatalf("moved tickets: %+v", result.Moved)
	}
	if len(result.Failures) != 2 || result.Failures[0].Name != "a-done.md" || result.Failures[1].Name != "c-done.md" {
		t.Fatalf("failures: %+v", result.Failures)
	}
	for _, failure := range result.Failures {
		if failure.Err == nil || !strings.Contains(failure.Err.Error(), "destination") {
			t.Fatalf("collision failure should explain destination: %+v", failure)
		}
	}
	if got := readArchiveTestFile(t, filepath.Join(dir, "a-done.md")); got != collidingA {
		t.Fatalf("colliding source A changed:\n%s", got)
	}
	if got := readArchiveTestFile(t, filepath.Join(dir, "c-done.md")); got != collidingC {
		t.Fatalf("colliding source C changed:\n%s", got)
	}
	if got := readArchiveTestFile(t, filepath.Join(archiveDir, "a-done.md")); got != existingA {
		t.Fatalf("existing archived A overwritten:\n%s", got)
	}
	if got := readArchiveTestFile(t, filepath.Join(archiveDir, "c-done.md")); got != existingC {
		t.Fatalf("existing archived C overwritten:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "b-cancel.md")); !os.IsNotExist(err) {
		t.Fatalf("moved B remained active: %v", err)
	}
	movedB := readArchiveTestFile(t, filepath.Join(archiveDir, "b-cancel.md"))
	if !strings.Contains(movedB, "archived_at: \"") || !strings.Contains(movedB, "status: cancelled") ||
		!strings.Contains(movedB, "work_session_id: ses_b") {
		t.Fatalf("moved B content:\n%s", movedB)
	}
}

func TestMoveTicketSafelyRejectsChangedSource(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "done.md")
	archiveDir := filepath.Join(dir, "archived")
	if err := os.Mkdir(archiveDir, 0700); err != nil {
		t.Fatal(err)
	}
	destination := filepath.Join(archiveDir, "done.md")
	original := "---\ntitle: Done\nstatus: done\n---\nBody\n"
	changed := "---\ntitle: Done\nstatus: done\n---\nChanged concurrently\n"
	if err := os.WriteFile(source, []byte(changed), 0600); err != nil {
		t.Fatal(err)
	}
	err := MoveTicketSafely(source, destination, original, strings.Replace(original, "status: done", "status: done\narchived_at: \"2026-01-02T03:04:05.000Z\"", 1))
	if err == nil || !strings.Contains(err.Error(), "changed before replacement") {
		t.Fatalf("expected concurrent edit rejection, got %v", err)
	}
	if got := readArchiveTestFile(t, source); got != changed {
		t.Fatalf("concurrent source changed:\n%s", got)
	}
	if _, statErr := os.Lstat(destination); !os.IsNotExist(statErr) {
		t.Fatalf("failed move left destination behind: %v", statErr)
	}
}

func TestArchiveTerminalTicketsMissingDirectoryIsNoOp(t *testing.T) {
	result, err := ArchiveTerminalTickets(filepath.Join(t.TempDir(), "missing"))
	if err != nil || len(result.Moved) != 0 || len(result.Failures) != 0 {
		t.Fatalf("missing directory: %+v, %v", result, err)
	}
}

func TestArchiveTerminalTicketsWithContextCanceledMovesNothing(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "done.md")
	content := "---\ntitle: Done\nstatus: done\n---\nBody\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	result, err := ArchiveTerminalTicketsWithContext(ctx, dir)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled archive error = %v", err)
	}
	if len(result.Moved) != 0 || len(result.Failures) != 0 {
		t.Fatalf("canceled archive result: %+v", result)
	}
	if data, readErr := os.ReadFile(path); readErr != nil || string(data) != content {
		t.Fatalf("canceled archive changed source: %q, %v", data, readErr)
	}
	if _, statErr := os.Stat(filepath.Join(dir, "archived")); !os.IsNotExist(statErr) {
		t.Fatalf("canceled archive created archived directory: %v", statErr)
	}
}

func readArchiveTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
