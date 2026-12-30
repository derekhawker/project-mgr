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

// ticketStatusState holds live OpenCode session status keyed by exact session
// ID. It is presentation state only and never writes ticket frontmatter.
type ticketStatusState struct {
	statuses  map[string]string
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

func collectTicketSessionStatusesForIDs(ids []string, client *opencode.OpenCodeClient) map[string]string {
	statuses := make(map[string]string, len(ids))
	if len(ids) == 0 {
		return statuses
	}
	unavailable := func() map[string]string {
		for _, id := range ids {
			statuses[id] = "reconnecting"
		}
		return statuses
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
				statuses[id] = "unknown"
			} else {
				statuses[id] = "reconnecting"
			}
			continue
		}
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
				applyTicketStatusPollResult(window, stop, map[string]string{})
				return
			}
			client, err := opencode.NewOpenCodeClient()
			if err != nil {
				client = nil
			}
			applyTicketStatusPollResult(window, stop, collectTicketSessionStatusesForIDs(ids, client))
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

// applyTicketStatusPollResult updates sidebar/list status state on the UI
// thread. Queued results from a stopped or superseded poller are ignored.
func applyTicketStatusPollResult(window *gui.Window, stop chan struct{}, statuses map[string]string) {
	signature := ticketStatusSignature(statuses)
	window.QueueCommand(func(window *gui.Window) {
		current := gui.State[appState](window)
		p := &current.ticketStatus
		if p.stop != stop || p.signature == signature {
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
