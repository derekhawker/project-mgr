package ui

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/go-gui-org/go-gui/gui"
)

const (
	ticketWatchMinDelay    = 250 * time.Millisecond
	ticketWatchMaxInterval = time.Second
	ticketWatchRetryDelay  = 5 * time.Second
)

type ticketWatchState struct {
	stop chan struct{}
	done chan struct{}
}

func addTicketWatchTree(watcher *fsnotify.Watcher, root string, dirs map[string]struct{}) error {
	return filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		if err := watcher.Add(path); err != nil {
			return fmt.Errorf("watch %s: %w", path, err)
		}
		dirs[path] = struct{}{}
		return nil
	})
}

func forgetTicketWatchTree(dirs map[string]struct{}, path string) {
	prefix := path + string(os.PathSeparator)
	for dir := range dirs {
		if dir == path || strings.HasPrefix(dir, prefix) {
			delete(dirs, dir)
		}
	}
}

func ticketWatchEventNeedsDirectoryWatch(event fsnotify.Event) (string, bool) {
	if event.Op&(fsnotify.Create|fsnotify.Rename) == 0 {
		return "", false
	}
	info, err := os.Lstat(event.Name)
	if err != nil || !info.IsDir() {
		return "", false
	}
	return event.Name, true
}

func isTicketMarkdownEvent(event fsnotify.Event) bool {
	if event.Op&(fsnotify.Create|fsnotify.Write|fsnotify.Remove|fsnotify.Rename) == 0 {
		return false
	}
	return filepath.Ext(event.Name) == ".md"
}

func runTicketWatcher(
	window *gui.Window,
	stop <-chan struct{},
	done chan<- struct{},
	watcher *fsnotify.Watcher,
	dirs map[string]struct{},
	minDelay, maxInterval time.Duration,
	refresh func(*gui.Window),
) {
	defer close(done)
	defer watcher.Close()

	events, errors := watcher.Events, watcher.Errors
	unwatched := map[string]struct{}{}
	var timer *time.Timer
	var timerC <-chan time.Time
	var retryTimer *time.Timer
	var retryC <-chan time.Time
	var lastRefresh time.Time
	scheduleRetry := func() {
		if retryC != nil || len(unwatched) == 0 {
			return
		}
		retryTimer = time.NewTimer(ticketWatchRetryDelay)
		retryC = retryTimer.C
	}
	stopTimers := func() {
		if timer != nil {
			timer.Stop()
			timer = nil
		}
		if retryTimer != nil {
			retryTimer.Stop()
			retryTimer = nil
		}
		timerC, retryC = nil, nil
	}
	defer stopTimers()
	retryUnwatched := func() bool {
		attached := false
		for directory := range unwatched {
			info, err := os.Lstat(directory)
			if err != nil || !info.IsDir() {
				delete(unwatched, directory)
				continue
			}
			if err := addTicketWatchTree(watcher, directory, dirs); err == nil {
				delete(unwatched, directory)
				attached = true
			}
		}
		scheduleRetry()
		return attached
	}
	schedule := func() {
		if timerC != nil {
			return
		}
		delay := minDelay
		if !lastRefresh.IsZero() {
			if remaining := maxInterval - time.Since(lastRefresh); remaining > delay {
				delay = remaining
			}
		}
		timer = time.NewTimer(delay)
		timerC = timer.C
	}
	for {
		select {
		case <-stop:
			return
		case event, ok := <-events:
			if !ok {
				events = nil
				continue
			}
			relevant := false
			if directory, isDirectory := ticketWatchEventNeedsDirectoryWatch(event); isDirectory {
				// A directory may move in with existing tickets, or a watch
				// may fail partway; still refresh for the directory event.
				if err := addTicketWatchTree(watcher, directory, dirs); err != nil {
					unwatched[directory] = struct{}{}
					scheduleRetry()
				}
				relevant = true
			}
			if event.Op&(fsnotify.Remove|fsnotify.Rename) != 0 {
				if _, watched := dirs[event.Name]; watched {
					forgetTicketWatchTree(dirs, event.Name)
					relevant = true
				}
				if _, pending := unwatched[event.Name]; pending {
					forgetTicketWatchTree(unwatched, event.Name)
				}
			}
			if isTicketMarkdownEvent(event) {
				relevant = true
			}
			if relevant {
				schedule()
			}
			if events == nil && errors == nil {
				return
			}
		case _, ok := <-errors:
			// Errors include kernel queue overflows; refresh rather than wait
			// for a later event that may never arrive.
			if !ok {
				errors = nil
			} else {
				schedule()
			}
			if events == nil && errors == nil {
				return
			}
		case <-timerC:
			timer = nil
			timerC = nil
			lastRefresh = time.Now()
			window.QueueCommand(func(window *gui.Window) {
				refresh(window)
			})
		case <-retryC:
			retryTimer = nil
			retryC = nil
			if retryUnwatched() {
				schedule()
			}
		}
	}
}

func (s *appState) startTicketWatcher(window *gui.Window) error {
	return s.startTicketWatcherWithDelays(window, ticketWatchMinDelay, ticketWatchMaxInterval)
}

func (s *appState) startTicketWatcherWithDelays(window *gui.Window, minDelay, maxInterval time.Duration) error {
	return s.startTicketWatcherWithHandler(window, minDelay, maxInterval, func(window *gui.Window) {
		gui.State[appState](window).refreshFromTicketFilesystem(window)
	})
}

func (s *appState) startTicketWatcherWithHandler(window *gui.Window, minDelay, maxInterval time.Duration, refresh func(*gui.Window)) error {
	if s.ticketWatch.stop != nil {
		return nil
	}
	root := s.ticketRoot
	if err := os.MkdirAll(root, 0o700); err != nil {
		return fmt.Errorf("create Workspace ticket directory: %w", err)
	}
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("start Workspace ticket watcher: %w", err)
	}
	dirs := map[string]struct{}{}
	if err := addTicketWatchTree(watcher, root, dirs); err != nil {
		_ = watcher.Close()
		return err
	}
	stop, done := make(chan struct{}), make(chan struct{})
	s.ticketWatch = ticketWatchState{stop: stop, done: done}
	// runTicketWatcher delivers refresh on the UI thread, where
	// ticketWatch is owned.
	go runTicketWatcher(window, stop, done, watcher, dirs, minDelay, maxInterval, func(window *gui.Window) {
		if s.ticketWatch.stop != stop {
			return
		}
		refresh(window)
	})
	return nil
}

func (s *appState) refreshFromTicketFilesystem(window *gui.Window) {
	s.triggerTicketAutoArchive(window)
	s.refreshTicketData(window)
}

func (s *appState) refreshTicketData(window *gui.Window) {
	if s.workspaceLoading {
		s.pendingTicketRefresh = true
	} else {
		s.refreshTickets(window)
	}
	s.loadWorkspaceCounts(window)
	s.loadRecentTickets(window)
}

func (s *appState) stopTicketWatcher() {
	if s.ticketWatch.stop == nil {
		return
	}
	stop, done := s.ticketWatch.stop, s.ticketWatch.done
	close(stop)
	if done != nil {
		<-done
	}
	s.ticketWatch = ticketWatchState{}
	s.pendingTicketRefresh = false
	if !s.workspaceLoading {
		s.generation++
	}
	s.countGeneration++
	s.recent.generation++
}
