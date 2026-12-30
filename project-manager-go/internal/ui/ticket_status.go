package ui

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	opencode "github.com/derekhawker/project-mgr/project-manager-go/internal/opencode"
	ticketfiles "github.com/derekhawker/project-mgr/project-manager-go/internal/ticketfiles"
	"github.com/go-gui-org/go-gui/gui"
)

const ticketStatusPollInterval = 3 * time.Second

type ticketSessionStatusSnapshot struct {
	Status   string
	Evidence string
}

// ticketStatusState holds live OpenCode session status keyed by exact session
// ID. It is presentation state only and never writes ticket frontmatter.
type ticketStatusState struct {
	statuses  map[string]string
	evidence  map[string]string
	restarted map[string]string
	signature string
	stop      chan struct{}
}

func collectTicketSessionIDs(ticketRoot string) []string {
	workspaces, err := os.ReadDir(ticketRoot)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var ids []string
	for _, workspace := range workspaces {
		if !workspace.IsDir() || workspace.Type()&os.ModeSymlink != 0 {
			continue
		}
		tickets, err := ticketfiles.ReadTickets(filepath.Join(ticketRoot, workspace.Name()))
		if err != nil {
			continue
		}
		for _, ticket := range tickets {
			if !ticket.HasWorkSession || ticket.WorkSessionID == "" {
				continue
			}
			if ticket.Status == "done" || ticket.Status == "cancelled" {
				continue
			}
			if seen[ticket.WorkSessionID] {
				continue
			}
			seen[ticket.WorkSessionID] = true
			ids = append(ids, ticket.WorkSessionID)
		}
	}
	sort.Strings(ids)
	return ids
}

func collectTicketSessionSnapshotsForIDs(ids []string, client *opencode.OpenCodeClient) map[string]ticketSessionStatusSnapshot {
	snapshots := make(map[string]ticketSessionStatusSnapshot, len(ids))
	if len(ids) == 0 {
		return snapshots
	}
	unavailable := func() map[string]ticketSessionStatusSnapshot {
		for _, id := range ids {
			snapshots[id] = ticketSessionStatusSnapshot{Status: "reconnecting"}
		}
		return snapshots
	}
	if client == nil {
		return unavailable()
	}
	active, err := client.ActiveSessions()
	if err != nil {
		return unavailable()
	}
	for _, id := range ids {
		_, isActive := active[id]
		snapshot, err := client.SessionStatus(id, isActive)
		if err != nil {
			var statusErr *opencode.ApiStatusError
			if errors.As(err, &statusErr) && statusErr.Code == http.StatusNotFound {
				snapshots[id] = ticketSessionStatusSnapshot{Status: "unknown"}
			} else {
				snapshots[id] = ticketSessionStatusSnapshot{Status: "reconnecting"}
			}
			continue
		}
		snapshots[id] = ticketSessionStatusSnapshot{Status: snapshot.Status, Evidence: snapshot.Evidence}
	}
	return snapshots
}

func collectTicketSessionStatusesForIDs(ids []string, client *opencode.OpenCodeClient) map[string]string {
	snapshots := collectTicketSessionSnapshotsForIDs(ids, client)
	statuses := make(map[string]string, len(snapshots))
	for id, snapshot := range snapshots {
		statuses[id] = snapshot.Status
	}
	return statuses
}

func collectTicketSessionStatuses(ticketRoot string, client *opencode.OpenCodeClient) map[string]string {
	return collectTicketSessionStatusesForIDs(collectTicketSessionIDs(ticketRoot), client)
}

func ticketStatusSignature(statuses map[string]string) string {
	keys := make([]string, 0, len(statuses))
	for id := range statuses {
		keys = append(keys, id)
	}
	sort.Strings(keys)
	var builder strings.Builder
	for _, id := range keys {
		builder.WriteString(id)
		builder.WriteByte('=')
		builder.WriteString(statuses[id])
		builder.WriteByte('\n')
	}
	return builder.String()
}

func (s *appState) startTicketStatusPolling(window *gui.Window) {
	if s.ticketStatus.stop != nil {
		return
	}
	stop := make(chan struct{})
	s.ticketStatus.stop = stop
	ticketRoot := s.ticketRoot
	go func() {
		poll := func() {
			ids := collectTicketSessionIDs(ticketRoot)
			if len(ids) == 0 {
				applyTicketStatusPollResult(window, stop, map[string]ticketSessionStatusSnapshot{})
				return
			}
			client, err := opencode.NewOpenCodeClient()
			if err != nil {
				client = nil
			}
			applyTicketStatusPollResult(window, stop, collectTicketSessionSnapshotsForIDs(ids, client))
		}
		poll()
		ticker := time.NewTicker(ticketStatusPollInterval)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				poll()
			}
		}
	}()
}

func ticketRestartEvidenceKey(evidence, status string) string {
	if evidence != "" {
		return "evidence:" + evidence
	}
	return "status:" + status
}

// clearTicketSessionWarning clears a visible OpenCode warning when its session
// is explicitly restarted. The old failure evidence stays suppressed until
// OpenCode reports new session evidence, so a poll cannot restore the warning.
func clearTicketSessionWarning(window *gui.Window, sessionID string) {
	if sessionID == "" {
		return
	}
	current := gui.State[appState](window)
	p := &current.ticketStatus
	status := p.statuses[sessionID]
	if status != "failed" && status != "reconnecting" && status != "unknown" {
		return
	}
	if p.restarted == nil {
		p.restarted = map[string]string{}
	}
	p.restarted[sessionID] = ticketRestartEvidenceKey(p.evidence[sessionID], status)
	p.statuses[sessionID] = "starting"
	p.signature = ticketStatusSignature(p.statuses)
	window.InvalidateLayout()
}

// applyTicketStatusPollResult updates sidebar/list status state on the UI
// thread. Queued results from a stopped or superseded poller are ignored.
func applyTicketStatusPollResult(window *gui.Window, stop chan struct{}, snapshots map[string]ticketSessionStatusSnapshot) {
	window.QueueCommand(func(window *gui.Window) {
		current := gui.State[appState](window)
		p := &current.ticketStatus
		if p.stop != stop {
			return
		}
		statuses := make(map[string]string, len(snapshots))
		evidence := make(map[string]string, len(snapshots))
		for id, snapshot := range snapshots {
			status := snapshot.Status
			effectiveEvidence := snapshot.Evidence
			if effectiveEvidence == "" {
				// Transient reconnecting/unknown snapshots carry no evidence.
				// Keep the last observed evidence so a restart during an outage
				// still recognizes the stale failure when OpenCode recovers.
				effectiveEvidence = p.evidence[id]
			}
			if restartKey, restarted := p.restarted[id]; restarted {
				if restartKey != ticketRestartEvidenceKey(effectiveEvidence, snapshot.Status) {
					delete(p.restarted, id)
				} else {
					status = "starting"
				}
			}
			statuses[id] = status
			evidence[id] = effectiveEvidence
		}
		for id := range p.restarted {
			if _, exists := snapshots[id]; !exists {
				delete(p.restarted, id)
			}
		}
		signature := ticketStatusSignature(statuses)
		p.evidence = evidence
		if p.signature == signature {
			return
		}
		p.statuses = statuses
		p.signature = signature
		window.InvalidateLayout()
	})
}

func (s *appState) stopTicketStatusPolling() {
	if s.ticketStatus.stop != nil {
		close(s.ticketStatus.stop)
		s.ticketStatus.stop = nil
	}
}
