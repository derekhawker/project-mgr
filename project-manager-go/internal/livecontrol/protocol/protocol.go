// Package protocol defines the newline-delimited JSON wire protocol and a
// stdlib-only client for the live control socket. It deliberately depends
// only on the standard library so the pmctl CLI stays lightweight.
package protocol

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

// MaxRequestBytes bounds one request line read by the server (about 1 MiB).
const MaxRequestBytes = 1 << 20

const maxResponseBytes = 8 << 20

// ErrLineTooLong reports a newline-delimited line larger than the caller's
// bound. The rest of that line has been consumed before this is returned.
var ErrLineTooLong = errors.New("line exceeds size limit")

// Request is one protocol request line.
type Request struct {
	ID     json.RawMessage `json:"id,omitempty"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params,omitempty"`
}

// Response is one protocol response line.
type Response struct {
	ID     json.RawMessage `json:"id"`
	OK     bool            `json:"ok"`
	Result any             `json:"result,omitempty"`
	Error  *APIError       `json:"error,omitempty"`
}

// APIError is the structured error carried by a failed response.
type APIError struct {
	Code       string   `json:"code"`
	Message    string   `json:"message"`
	Candidates []string `json:"candidates,omitempty"`
}

func (e *APIError) Error() string {
	if e == nil {
		return ""
	}
	if len(e.Candidates) > 0 {
		return fmt.Sprintf("%s: %s (candidates: %s)", e.Code, e.Message, strings.Join(e.Candidates, ", "))
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Position is an OS window position when the platform reports one.
type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Node is one observable layout node in a snapshot.
type Node struct {
	ID        string  `json:"id,omitempty"`
	Leaf      string  `json:"leaf,omitempty"`
	Role      string  `json:"role"`
	Text      string  `json:"text,omitempty"`
	X         float32 `json:"x"`
	Y         float32 `json:"y"`
	Width     float32 `json:"width"`
	Height    float32 `json:"height"`
	Disabled  bool    `json:"disabled"`
	Focusable bool    `json:"focusable"`
	Focused   bool    `json:"focused"`
	Selected  bool    `json:"selected"`
	Checked   bool    `json:"checked"`
	Expanded  bool    `json:"expanded"`
}

// SnapshotResult is the result of the snapshot method.
type SnapshotResult struct {
	Width      int       `json:"width"`
	Height     int       `json:"height"`
	Visible    bool      `json:"visible"`
	Occluded   bool      `json:"occluded"`
	Maximized  bool      `json:"maximized"`
	Fullscreen bool      `json:"fullscreen"`
	Position   *Position `json:"position,omitempty"`
	Focused    string    `json:"focused"`
	Nodes      []Node    `json:"nodes"`
}

// DefaultSocketPath returns $XDG_RUNTIME_DIR/project-manager-live.sock, or a
// user-specific fallback under /tmp/opencode when XDG_RUNTIME_DIR is unset.
func DefaultSocketPath() string {
	if dir := os.Getenv("XDG_RUNTIME_DIR"); dir != "" {
		return filepath.Join(dir, "project-manager-live.sock")
	}
	return filepath.Join("/tmp/opencode", fmt.Sprintf("project-manager-live-%d.sock", os.Getuid()))
}

// ReadLine reads one newline-delimited line, bounded to limit bytes of line
// content (not counting the terminating newline). A line at EOF without a
// trailing newline is returned as-is; a line longer than limit is drained
// through its newline and reported as ErrLineTooLong.
func ReadLine(r *bufio.Reader, limit int) ([]byte, error) {
	var buf []byte
	tooLong := false
	for {
		chunk, err := r.ReadSlice('\n')
		if !tooLong {
			if len(buf)+len(chunk) > limit+2 {
				tooLong = true
				buf = nil
			} else {
				buf = append(buf, chunk...)
			}
		}
		if err == bufio.ErrBufferFull {
			continue
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				if tooLong {
					return nil, ErrLineTooLong
				}
				if len(buf) == 0 {
					return nil, io.EOF
				}
				return trimLine(buf), nil
			}
			if tooLong {
				return nil, ErrLineTooLong
			}
			return nil, err
		}
		if tooLong {
			return nil, ErrLineTooLong
		}
		return trimLine(buf), nil
	}
}

func trimLine(line []byte) []byte {
	if n := len(line); n > 0 && line[n-1] == '\n' {
		line = line[:n-1]
	}
	if n := len(line); n > 0 && line[n-1] == '\r' {
		line = line[:n-1]
	}
	return line
}

// Client calls methods on a live control socket. It depends only on the
// standard library.
type Client struct {
	SocketPath string
	Timeout    time.Duration
	nextID     atomic.Uint64
}

// NewClient returns a client for socketPath with a default call timeout.
func NewClient(socketPath string) *Client {
	return &Client{SocketPath: socketPath, Timeout: 15 * time.Second}
}

type wireResponse struct {
	ID     json.RawMessage `json:"id"`
	OK     bool            `json:"ok"`
	Result json.RawMessage `json:"result"`
	Error  *APIError       `json:"error"`
}

// Call sends one request and waits for its response. It returns the raw
// result on success, a structured APIError for an ok=false response, and a
// transport/protocol error for connection, timeout, or malformed responses.
func (c *Client) Call(method string, params any) (json.RawMessage, *APIError, error) {
	if c == nil {
		return nil, nil, errors.New("livecontrol: nil client")
	}
	if c.SocketPath == "" {
		return nil, nil, errors.New("livecontrol: empty socket path")
	}
	timeout := c.Timeout
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	reqID := json.RawMessage(fmt.Sprintf("%d", c.nextID.Add(1)))
	req := Request{ID: reqID, Method: method}
	if params != nil {
		raw, err := json.Marshal(params)
		if err != nil {
			return nil, nil, fmt.Errorf("livecontrol: encode params: %w", err)
		}
		req.Params = raw
	}
	payload, err := json.Marshal(req)
	if err != nil {
		return nil, nil, fmt.Errorf("livecontrol: encode request: %w", err)
	}
	payload = append(payload, '\n')

	conn, err := net.DialTimeout("unix", c.SocketPath, timeout)
	if err != nil {
		return nil, nil, fmt.Errorf("livecontrol: connect %s: %w", c.SocketPath, err)
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(timeout)); err != nil {
		return nil, nil, err
	}
	if _, err := conn.Write(payload); err != nil {
		return nil, nil, fmt.Errorf("livecontrol: write request: %w", err)
	}
	reader := bufio.NewReaderSize(conn, 32*1024)
	line, err := ReadLine(reader, maxResponseBytes)
	if err != nil {
		return nil, nil, fmt.Errorf("livecontrol: read response: %w", err)
	}
	var resp wireResponse
	if err := json.Unmarshal(bytes.TrimSpace(line), &resp); err != nil {
		return nil, nil, fmt.Errorf("livecontrol: decode response: %w", err)
	}
	if !resp.OK {
		if resp.Error == nil {
			return nil, nil, errors.New("livecontrol: failed response had no error")
		}
		return nil, resp.Error, nil
	}
	return resp.Result, nil, nil
}
