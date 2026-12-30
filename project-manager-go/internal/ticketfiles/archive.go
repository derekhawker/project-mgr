package ticketfiles

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

// TicketFileFailure identifies one ticket file that could not be moved or
// updated during a bulk ticket-file operation.
type TicketFileFailure struct {
	Name string
	Err  error
}

// ArchivedTicket identifies a ticket moved by ArchiveTerminalTickets and the
// terminal status it carried at archiving time.
type ArchivedTicket struct {
	Name   string
	Status string
}

// ArchiveTerminalResult reports the sorted files moved into archived/ and the
// per-file failures that left their source files in place.
type ArchiveTerminalResult struct {
	Moved    []ArchivedTicket
	Failures []TicketFileFailure
}

// WorkspaceTicketDirectory identifies one active Workspace's ticket directory
// for a cross-Workspace archive pass.
type WorkspaceTicketDirectory struct {
	ID   string
	Name string
	Slug string
}

// ArchivedWorkspaceTicket identifies a moved ticket and its owning Workspace.
type ArchivedWorkspaceTicket struct {
	WorkspaceID   string
	WorkspaceName string
	Name          string
	Status        string
}

// WorkspaceTicketFailure reports a directory- or file-level archive failure
// with the owning Workspace. Name is empty for directory-level failures.
type WorkspaceTicketFailure struct {
	WorkspaceID   string
	WorkspaceName string
	Name          string
	Err           error
}

// WorkspaceArchiveResult reports sorted moves and failures across Workspaces.
type WorkspaceArchiveResult struct {
	Moved    []ArchivedWorkspaceTicket
	Failures []WorkspaceTicketFailure
}

// ArchiveTerminalTicketsInWorkspaces runs ArchiveTerminalTicketsWithContext for
// each unique valid Workspace slug in order. Invalid slugs and duplicates are
// skipped; one Workspace or file failure does not block the others, and
// cancellation stops between Workspaces and inside each scan/move.
func ArchiveTerminalTicketsInWorkspaces(ctx context.Context, ticketRoot string, workspaces []WorkspaceTicketDirectory) WorkspaceArchiveResult {
	var result WorkspaceArchiveResult
	seen := map[string]bool{}
	for _, w := range workspaces {
		if ctx.Err() != nil {
			return result
		}
		if !ValidWorkspaceSlug(w.Slug) || seen[w.Slug] {
			continue
		}
		seen[w.Slug] = true
		archive, err := ArchiveTerminalTicketsWithContext(ctx, filepath.Join(ticketRoot, w.Slug))
		if errors.Is(err, context.Canceled) {
			return result
		}
		if err != nil {
			result.Failures = append(result.Failures, WorkspaceTicketFailure{
				WorkspaceID: w.ID, WorkspaceName: w.Name, Err: err,
			})
			continue
		}
		for _, moved := range archive.Moved {
			result.Moved = append(result.Moved, ArchivedWorkspaceTicket{
				WorkspaceID: w.ID, WorkspaceName: w.Name, Name: moved.Name, Status: moved.Status,
			})
		}
		for _, failure := range archive.Failures {
			result.Failures = append(result.Failures, WorkspaceTicketFailure{
				WorkspaceID: w.ID, WorkspaceName: w.Name, Name: failure.Name, Err: failure.Err,
			})
		}
	}
	return result
}

func terminalArchiveStatus(status string) bool {
	return status == "done" || status == "cancelled"
}

// ArchiveTerminalTickets moves active done and cancelled ticket files directly
// in directory into archived/ and records archived_at without changing status,
// session bindings, other front-matter fields, newline style, or body bytes.
// Destination collisions, concurrent edits, and move failures leave the source
// file in place and do not block other eligible tickets.
func ArchiveTerminalTickets(directory string) (ArchiveTerminalResult, error) {
	return ArchiveTerminalTicketsWithContext(context.Background(), directory)
}

// ArchiveTerminalTicketsWithContext is ArchiveTerminalTickets with cancellation
// checks around directory scanning and each file move.
func ArchiveTerminalTicketsWithContext(ctx context.Context, directory string) (ArchiveTerminalResult, error) {
	var result ArchiveTerminalResult
	if err := ctx.Err(); err != nil {
		return result, err
	}
	root, err := filepath.EvalSymlinks(directory)
	if err != nil {
		if os.IsNotExist(err) {
			return result, nil
		}
		return result, fmt.Errorf("Ticket directory: %w", err)
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return result, err
	}
	info, err := os.Stat(root)
	if err != nil {
		if os.IsNotExist(err) {
			return result, nil
		}
		return result, fmt.Errorf("Ticket directory: %w", err)
	}
	if !info.IsDir() {
		return result, errors.New("Ticket directory is not a directory")
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return result, fmt.Errorf("open ticket directory: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		fileInfo, err := entry.Info()
		if err != nil || !fileInfo.Mode().IsRegular() {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)

	type archiveCandidate struct {
		name     string
		status   string
		source   string
		original string
		updated  string
	}
	var candidates []archiveCandidate
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		source := filepath.Join(root, name)
		data, err := os.ReadFile(source)
		if err != nil {
			result.Failures = append(result.Failures, TicketFileFailure{Name: name, Err: fmt.Errorf("read ticket: %w", err)})
			continue
		}
		original := string(data)
		status, found, err := FrontmatterValue(original, "status")
		if err != nil || !found || !terminalArchiveStatus(status) {
			continue
		}
		updated, err := ReplaceFrontmatterFields(original, []FrontmatterField{
			{Key: "archived_at", Value: StringPointer(YamlString(NowUTCStringMilliseconds()))},
		})
		if err != nil {
			continue
		}
		candidates = append(candidates, archiveCandidate{name: name, status: status, source: source, original: original, updated: updated})
	}
	if len(candidates) == 0 {
		return result, nil
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	archive, err := TicketArchiveDirectory(root, true)
	if err != nil {
		return result, err
	}
	for _, candidate := range candidates {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		if err := MoveTicketSafely(candidate.source, filepath.Join(archive, candidate.name), candidate.original, candidate.updated); err != nil {
			result.Failures = append(result.Failures, TicketFileFailure{Name: candidate.name, Err: err})
			continue
		}
		result.Moved = append(result.Moved, ArchivedTicket{Name: candidate.name, Status: candidate.status})
	}
	return result, nil
}
