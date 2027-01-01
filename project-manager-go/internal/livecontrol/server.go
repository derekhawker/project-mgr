// Package livecontrol exposes a strict, opt-in Unix-socket control server
// and human-level action executor for a live go-gui Window. It depends only
// on the standard library and the public *gui.Window API; it never imports
// app packages or touches app state, SQLite, or ticket files.
package livecontrol

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/livecontrol/protocol"
	"github.com/go-gui-org/go-gui/gui"
)

const (
	// MaxRequestBytes bounds one newline-delimited request line.
	MaxRequestBytes = protocol.MaxRequestBytes
	uiCallTimeout   = 10 * time.Second
	maxErrorText    = 512
)

// DefaultSocketPath is the default per-user control socket path.
func DefaultSocketPath() string {
	return protocol.DefaultSocketPath()
}

type uiRunner func(func(*gui.Window))

// Server serves the newline-delimited JSON control protocol over one Unix
// domain socket and serializes requests onto the UI thread.
type Server struct {
	window     *gui.Window
	socketPath string
	listener   net.Listener
	socketInfo os.FileInfo
	runner     uiRunner

	closed    chan struct{}
	closeOnce sync.Once
	closeErr  error

	reqMu sync.Mutex

	connsMu sync.Mutex
	conns   map[net.Conn]struct{}
}

// Start creates and serves a control socket for window. The socket path must
// be absolute. It cleans a stale socket, refuses active sockets and non-socket
// paths, and creates the socket with user-only 0600 permissions.
func Start(window *gui.Window, socketPath string) (*Server, error) {
	return startWithRunner(window, socketPath, func(fn func(*gui.Window)) {
		window.QueueCommand(fn)
	})
}

func startWithRunner(window *gui.Window, socketPath string, runner uiRunner) (*Server, error) {
	if window == nil {
		return nil, errors.New("livecontrol: nil window")
	}
	if runner == nil {
		return nil, errors.New("livecontrol: nil UI runner")
	}
	if socketPath == "" || !filepath.IsAbs(socketPath) {
		return nil, fmt.Errorf("livecontrol: socket path must be absolute: %q", socketPath)
	}
	unlock, err := lockSocketDirectory(socketPath)
	if err != nil {
		return nil, err
	}
	defer unlock()

	if err := prepareSocketPath(socketPath); err != nil {
		return nil, err
	}
	// Bind inside a private directory so the socket never appears at the
	// target path with broad umask-derived permissions. Chmod there, then
	// publish the 0600 inode with an atomic hard link that refuses to
	// overwrite a socket another launcher created.
	parent := filepath.Dir(socketPath)
	tmpDir, err := os.MkdirTemp(parent, ".livecontrol-socket-*")
	if err != nil {
		return nil, fmt.Errorf("livecontrol: create private socket directory in %s: %w", parent, err)
	}
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.RemoveAll(tmpDir)
		}
	}()
	tmpPath := filepath.Join(tmpDir, "socket")
	listener, err := net.Listen("unix", tmpPath)
	if err != nil {
		return nil, fmt.Errorf("livecontrol: listen %s: %w", socketPath, err)
	}
	if unixListener, ok := listener.(*net.UnixListener); ok {
		unixListener.SetUnlinkOnClose(false)
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		_ = listener.Close()
		return nil, fmt.Errorf("livecontrol: set socket permissions: %w", err)
	}
	sockInfo, err := os.Lstat(tmpPath)
	if err != nil || sockInfo.Mode()&os.ModeSocket == 0 {
		_ = listener.Close()
		if err != nil {
			return nil, fmt.Errorf("livecontrol: inspect listening socket: %w", err)
		}
		return nil, errors.New("livecontrol: socket bind did not create a socket")
	}
	if err := os.Link(tmpPath, socketPath); err != nil {
		_ = listener.Close()
		if errors.Is(err, os.ErrExist) {
			return nil, fmt.Errorf("livecontrol: socket already in use: %s", socketPath)
		}
		return nil, fmt.Errorf("livecontrol: publish socket %s: %w", socketPath, err)
	}
	_ = os.RemoveAll(tmpDir)
	cleanupTmp = false
	info, err := os.Lstat(socketPath)
	if err != nil || info.Mode()&os.ModeSocket == 0 || !os.SameFile(sockInfo, info) {
		_ = listener.Close()
		if current, statErr := os.Lstat(socketPath); statErr == nil && os.SameFile(sockInfo, current) {
			_ = os.Remove(socketPath)
		}
		if err != nil {
			return nil, fmt.Errorf("livecontrol: inspect socket after publish: %w", err)
		}
		return nil, errors.New("livecontrol: published path is not the created socket")
	}
	server := &Server{
		window:     window,
		socketPath: socketPath,
		listener:   listener,
		socketInfo: info,
		runner:     runner,
		closed:     make(chan struct{}),
		conns:      make(map[net.Conn]struct{}),
	}
	go server.acceptLoop()
	return server, nil
}

// lockSocketDirectory serializes cooperative launchers that share a socket
// directory, covering stale-socket checks and atomic publication.
func lockSocketDirectory(socketPath string) (func(), error) {
	dir := filepath.Dir(socketPath)
	file, err := os.Open(dir)
	if err != nil {
		return nil, fmt.Errorf("livecontrol: open socket directory %s: %w", dir, err)
	}
	if err := syscall.Flock(int(file.Fd()), syscall.LOCK_EX); err != nil {
		_ = file.Close()
		return nil, fmt.Errorf("livecontrol: lock socket directory %s: %w", dir, err)
	}
	return func() {
		_ = syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
		_ = file.Close()
	}, nil
}

func prepareSocketPath(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("livecontrol: inspect socket path %s: %w", path, err)
	}
	if info.Mode()&os.ModeSocket == 0 {
		return fmt.Errorf("livecontrol: refusing to remove non-socket path %s", path)
	}
	conn, dialErr := net.DialTimeout("unix", path, 250*time.Millisecond)
	if dialErr == nil {
		_ = conn.Close()
		return fmt.Errorf("livecontrol: socket already in use: %s", path)
	}
	if !errors.Is(dialErr, syscall.ECONNREFUSED) && !errors.Is(dialErr, os.ErrNotExist) {
		return fmt.Errorf("livecontrol: cannot confirm stale socket %s: %w", path, dialErr)
	}
	current, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("livecontrol: recheck socket path %s: %w", path, err)
	}
	if current.Mode()&os.ModeSocket == 0 || !os.SameFile(info, current) {
		return fmt.Errorf("livecontrol: socket path changed while checking %s", path)
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("livecontrol: remove stale socket %s: %w", path, err)
	}
	return nil
}

func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.closed:
				return
			default:
			}
			if netErr, ok := err.(net.Error); ok && netErr.Temporary() {
				time.Sleep(50 * time.Millisecond)
				continue
			}
			_ = s.Close()
			return
		}
		s.trackConn(conn)
	}
}

func (s *Server) trackConn(conn net.Conn) {
	s.connsMu.Lock()
	select {
	case <-s.closed:
		s.connsMu.Unlock()
		_ = conn.Close()
		return
	default:
	}
	s.conns[conn] = struct{}{}
	s.connsMu.Unlock()
	go s.serveConn(conn)
}

func (s *Server) serveConn(conn net.Conn) {
	defer func() {
		s.connsMu.Lock()
		delete(s.conns, conn)
		s.connsMu.Unlock()
		_ = conn.Close()
	}()
	reader := bufio.NewReaderSize(conn, 32*1024)
	for {
		line, err := protocol.ReadLine(reader, MaxRequestBytes)
		if err != nil {
			if errors.Is(err, protocol.ErrLineTooLong) {
				resp := errorResponse(nil, "request_too_large", fmt.Sprintf("request line exceeds %d bytes", MaxRequestBytes), nil)
				_ = writeResponse(conn, resp)
			}
			return
		}
		resp := s.handleLine(line)
		if err := writeResponse(conn, resp); err != nil {
			return
		}
	}
}

func (s *Server) handleLine(line []byte) *protocol.Response {
	trimmed := bytes.TrimSpace(line)
	if len(trimmed) == 0 {
		return errorResponse(nil, "invalid_json", "empty request line", nil)
	}
	var req protocol.Request
	if err := json.Unmarshal(trimmed, &req); err != nil {
		return errorResponse(nil, "invalid_json", "request is not valid JSON", nil)
	}
	id := req.ID
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	if strings.TrimSpace(req.Method) == "" {
		return errorResponse(id, "invalid_request", "request method is required", nil)
	}
	s.reqMu.Lock()
	result, apiErr := s.dispatch(req)
	s.reqMu.Unlock()
	if apiErr != nil {
		return &protocol.Response{ID: id, OK: false, Error: apiErr}
	}
	return &protocol.Response{ID: id, OK: true, Result: result}
}

func errorResponse(id json.RawMessage, code, message string, candidates []string) *protocol.Response {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	return &protocol.Response{
		ID: id, OK: false,
		Error: &protocol.APIError{Code: code, Message: boundedText(message), Candidates: candidates},
	}
}

func writeResponse(conn net.Conn, resp *protocol.Response) error {
	line, err := json.Marshal(resp)
	if err != nil {
		line, _ = json.Marshal(&protocol.Response{
			ID: json.RawMessage("null"), OK: false,
			Error: &protocol.APIError{Code: "internal_error", Message: "could not encode response"},
		})
	}
	line = append(line, '\n')
	_, err = conn.Write(line)
	return err
}

// Close closes the listener and active connections and removes the socket
// file. It is idempotent and safe to call from the UI thread without waiting
// for pending UI callbacks.
func (s *Server) Close() error {
	if s == nil {
		return nil
	}
	s.closeOnce.Do(func() {
		var err error
		close(s.closed)
		if s.listener != nil {
			if closeErr := s.listener.Close(); closeErr != nil && !errors.Is(closeErr, net.ErrClosed) {
				err = closeErr
			}
		}
		s.connsMu.Lock()
		for conn := range s.conns {
			_ = conn.Close()
		}
		s.connsMu.Unlock()
		if s.socketInfo != nil {
			if info, statErr := os.Lstat(s.socketPath); statErr == nil &&
				info.Mode()&os.ModeSocket != 0 && os.SameFile(s.socketInfo, info) {
				if removeErr := os.Remove(s.socketPath); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) && err == nil {
					err = removeErr
				}
			}
		}
		s.closeErr = err
	})
	return s.closeErr
}

func (s *Server) dispatch(req protocol.Request) (any, *protocol.APIError) {
	switch req.Method {
	case "ping":
		return s.callUI(func(*gui.Window) (any, *protocol.APIError) {
			return pingResult{Version: 1}, nil
		})
	case "snapshot":
		return s.actionSnapshot(req.Params)
	case "click":
		return s.actionClick(req.Params)
	case "focus":
		return s.actionFocus(req.Params)
	case "type":
		return s.actionType(req.Params)
	case "key":
		return s.actionKey(req.Params)
	case "tab":
		return s.actionTab(req.Params)
	case "scroll":
		return s.actionScroll(req.Params)
	default:
		return nil, &protocol.APIError{
			Code:    "unknown_method",
			Message: boundedText(fmt.Sprintf("unknown method %q", req.Method)),
		}
	}
}

type uiJobResult struct {
	result any
	apiErr *protocol.APIError
}

type uiJob struct {
	fn      func(*gui.Window) (any, *protocol.APIError)
	done    chan uiJobResult
	aborted atomic.Bool
}

func (s *Server) callUI(fn func(*gui.Window) (any, *protocol.APIError)) (any, *protocol.APIError) {
	select {
	case <-s.closed:
		return nil, &protocol.APIError{Code: "server_closed", Message: "control server is closed"}
	default:
	}
	job := &uiJob{fn: fn, done: make(chan uiJobResult, 1)}
	s.runner(func(window *gui.Window) {
		if job.aborted.Load() {
			return
		}
		var res uiJobResult
		func() {
			defer func() {
				if recover() != nil {
					res = uiJobResult{apiErr: &protocol.APIError{Code: "internal_error", Message: "action failed unexpectedly"}}
				}
			}()
			res.result, res.apiErr = job.fn(window)
		}()
		select {
		case job.done <- res:
		default:
		}
	})
	timer := time.NewTimer(uiCallTimeout)
	defer timer.Stop()
	select {
	case res := <-job.done:
		return res.result, res.apiErr
	case <-s.closed:
		job.aborted.Store(true)
		return nil, &protocol.APIError{Code: "server_closed", Message: "control server is closed"}
	case <-timer.C:
		job.aborted.Store(true)
		return nil, &protocol.APIError{Code: "timeout", Message: fmt.Sprintf("action timed out after %s", uiCallTimeout)}
	}
}

func decodeParams(raw json.RawMessage, dst any) *protocol.APIError {
	if len(bytes.TrimSpace(raw)) == 0 || string(bytes.TrimSpace(raw)) == "null" {
		return nil
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return &protocol.APIError{Code: "invalid_params", Message: "params must be a JSON object with valid fields"}
	}
	return nil
}

func invalidParams(message string) *protocol.APIError {
	return &protocol.APIError{Code: "invalid_params", Message: boundedText(message)}
}

func boundedText(text string) string {
	text = strings.TrimSpace(text)
	if len(text) <= maxErrorText {
		return text
	}
	runes := []rune(text)
	if len(runes) <= maxErrorText {
		return text
	}
	return string(runes[:maxErrorText]) + "…"
}

func mapActionError(err error) *protocol.APIError {
	code := "action_failed"
	switch {
	case errors.Is(err, gui.ErrTestNoSuchID):
		code = "no_such_id"
	case errors.Is(err, gui.ErrTestDisabled):
		code = "disabled"
	case errors.Is(err, gui.ErrTestNotFocusable):
		code = "not_focusable"
	case errors.Is(err, gui.ErrTestNotVisible):
		code = "not_visible"
	case errors.Is(err, gui.ErrTestNoHandler):
		code = "no_handler"
	case errors.Is(err, gui.ErrTestUnhandled):
		code = "unhandled"
	case errors.Is(err, gui.ErrTestNoScrollRoom):
		code = "no_scroll_room"
	}
	return &protocol.APIError{Code: code, Message: boundedText(err.Error())}
}
