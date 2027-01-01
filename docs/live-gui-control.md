# Live GUI control API

The live control API drives a running Go/go-gui Project Manager window through
human-level actions instead of compositor mouse/keyboard hijacking, fixed
script coordinates, or direct app-state mutation. It is an opt-in testing and
live-validation tool; normal `project-manager-go/main.go` never imports it.

## Isolation and build layout

- `project-manager-go/internal/livecontrol` owns the Unix-socket protocol
  server, target resolution, snapshot observation, and action executor. It
  depends only on the standard library and go-gui's public `*gui.Window` API.
  It does not import `internal/ui`, `internal/app`, `internal/managementdb`,
  or `internal/ticketfiles`, and it never reads or writes app state, SQLite, or
  ticket files.
- `project-manager-go/internal/livecontrol/protocol` is a stdlib-only
  subpackage with the wire types, snapshot result shape, default socket path,
  and `Client.Call`. The `pmctl` client imports only this subpackage.
- `project-manager-go/cmd/pm-live` is a separate launcher. It uses the generic
  `ui.MainWithOptions` seam (`ConfigureWindow`, `OnWindowInit`, `OnWindowClose`)
  to apply placement and attach the control server around the normal app
  lifecycle, then clean the socket up on close.
- `project-manager-go/cmd/pmctl` is the command-line client plus an
  observation-only `wait` poller.
- The normal `main.go` stays unchanged, and the app's import graph does not
  include `internal/livecontrol`.

## Launching

From `project-manager-go/`:

```sh
go build -o /tmp/pm-live-bin/pm-live ./cmd/pm-live
go build -o /tmp/pm-live-bin/pmctl ./cmd/pmctl
```

`go run ./cmd/pm-live ...` and `go run ./cmd/pmctl ...` also work.

`pm-live` flags:

| Flag | Meaning |
| --- | --- |
| `-app-data DIR` | Same application-data directory behavior and default as the normal app (`$XDG_DATA_HOME/dev.opencode.projectmgr`, else `~/.local/share/dev.opencode.projectmgr`). Use a disposable fixture for live testing. |
| `-control-socket PATH` | Absolute Unix-socket path. Default: `$XDG_RUNTIME_DIR/project-manager-live.sock`, or `/tmp/opencode/project-manager-live-<uid>.sock` when `XDG_RUNTIME_DIR` is unset. |
| `-output NAME\|auto` | Native Wayland layer-shell placement on the named `wl_output`. Default `auto` (also when `-output` is omitted): selects the non-primary enabled+connected output. `kscreen-doctor -j` reports each output's `priority` where priority 1 is primary; auto chooses the lowest priority greater than 1, falling back to `xrandr --listmonitors` (`*` marks the primary monitor) when `kscreen-doctor` is unavailable, fails, or reports no outputs. Auto never targets the primary output. Unknown names fail with available names. Mutually exclusive with `-position`. |
| `-allow-primary-output` | Allow an explicit `-output NAME` that names the primary output. Without it an explicit primary output fails and lists the non-primary outputs. Auto selection still requires a non-primary output and explains using `-output NAME -allow-primary-output` when none exists. |
| `-position X,Y` | X11/XWayland placement using `Window.SetPosition` (use `GOGUI_WAYLAND=0`). Mutually exclusive with `-output`. Native Wayland cannot position a client window. |

Placement is a launch capability, not a control method, because it concerns
the compositor/window before commands are served. Never assume a connector
name or output order means "secondary": primary status comes from
`kscreen-doctor -j` (`priority` 1 = primary) or `xrandr --listmonitors` (`*` =
primary). On the current KDE desktop `kscreen-doctor -j` is authoritative for
which output is primary and which is non-primary.

Output mode creates the window as a native Wayland `zwlr_layer_shell_v1`
top-layer surface, not an `xdg_toplevel` fullscreen request. The layer surface
is anchored to all four output edges with exclusive zone -1, keyboard
interactivity `none`, an empty input region, and no taskbar or switcher
presence. It fills the resolved non-primary output, does not take compositor
focus (the user's active window and active window PID stay unchanged), and
ignores real pointer and keyboard input; drive it with `pmctl`'s synthetic
internal actions and the documented `EventFocused` controller exception. This
avoids the focus stealing of a normal `xdg_toplevel` fullscreen window. The
compositor must advertise `zwlr_layer_shell_v1` (KWin and wlroots
compositors do); if native Wayland, the layer-shell global, or the named
output is unavailable, `pm-live` exits nonzero with a clear error and never
falls back to an activating X11 window.

The `xrandr` fallback requires exactly one monitor marked primary (`*`); if none or several are marked, auto selection fails rather than guessing.

If output information cannot be obtained (neither `kscreen-doctor` nor
`xrandr` can identify outputs), auto mode fails with guidance, while an
explicit `-output NAME` is still allowed for non-KDE setups; the backend still
validates the name against the compositor's `wl_output`s. X11 `-position` mode
still works as before and does not use layer-shell.

The socket is opt-in, never TCP, and created with user-only `0600` permissions.
`Start` refuses an active socket and refuses to remove a regular file or
symlink; it only cleans a stale `os.ModeSocket`. `Close` stops the listener,
closes active connections, and removes the socket file idempotently. A failed
output selection, layer-shell/window startup, or control startup prints a
clear error to stderr and exits nonzero. A ready line reports the socket path
on stderr; output mode also names the resolved output.

## Protocol

One JSON request per line, one JSON response per line, over the Unix domain
socket. Connections may carry multiple sequential requests. Request lines are
bounded to about 1 MiB; oversized lines and malformed JSON receive structured
errors.

Request:

```json
{ "id": 1, "method": "click", "params": { "id": "nav-workspaces" } }
```

Success response:

```json
{ "id": 1, "ok": true, "result": { "focused": "nav-workspaces" } }
```

Error response:

```json
{
  "id": 2,
  "ok": false,
  "error": {
    "code": "ambiguous_id",
    "message": "id \"item\" matches multiple widgets",
    "candidates": ["scope-a:item", "scope-b:item"]
  }
}
```

`id` is echoed exactly as sent (or `null` when absent/unparseable).
`candidates` is present only when the error is ambiguous. Error codes include
`invalid_json`, `request_too_large`, `invalid_request`, `unknown_method`,
`invalid_params`, `no_such_id`, `ambiguous_id`, `disabled`, `not_visible`,
`not_focusable`, `no_handler`, `unhandled`, `no_scroll_room`, `no_focus`,
`timeout`, `server_closed`, `action_failed`, and `internal_error`.
Multiple clients are serialized server-side so actions never interleave. The
UI call timeout (`timeout`) stops waiting for an answer but cannot cancel an
action already queued on the UI thread: it may still finish and change UI
state, so observe with `snapshot` before retrying.

## Methods

All execution marshals onto the UI thread with `Window.QueueCommand` (bounded
10-second wait, unblocked by server close). `pmctl` prints pretty JSON results
and prints structured errors (including candidates) to stderr with a nonzero
exit.

| Method | Params | Result and semantics |
| --- | --- | --- |
| `ping` | none | `{"version": 1}`. |
| `snapshot` | none | Read-only observation. Refreshes the frame with `TestRender(nil)`, then walks the layout tree paired deterministically with `EffectiveIDs()`. Result has `width`, `height`, `visible`, `occluded`, `maximized`, `fullscreen`, `position` (only when the platform reports one), `focused` (effective focus ID), and `nodes`. For a layer-shell output-mode window, `fullscreen` stays false (it is not an xdg fullscreen state; the layer surface fills the output), `maximized` stays false, and `position` is absent on Wayland; `width`/`height` report the filled output size and `focused` is the app's internal focus ID, not compositor focus. Each node has effective `id` when addressable, `leaf` when scoped, role name, `text` from `Shape.TC.Text` when present, bounds `x`/`y`/`width`/`height`, `disabled`, `focusable`, `focused`, and `selected`/`checked`/`expanded` from `A11YState`. ID-less text nodes are included so rendered copy and input text can be asserted. |
| `click` | `{"id": "..."}` | Hit-tested left press/release at the widget's visible center through go-gui dispatch; focus changes, popups, and release-gated clicks behave as normal. Result `{"focused": "<effective id>"}`. |
| `focus` | `{"id": "..."}` | Focus a focusable widget. Result `{"focused": "..."}`. |
| `type` | `{"text": "...", "id"?: "..."}` | Focus the optional target with `TestFocus`, then deliver character events to it. Omit `id` to use the current focus; no focus returns `no_focus`. Result `{"focused": "..."}`. |
| `key` | `{"key": "...", "modifiers"?: [...], "id"?: "..."}` | Parse a human key name and modifiers. With `id`, focus it and use `TestKey`; without `id`, use `TestKey` on the current focus, or dispatch key-down/up through `EventFn` when no widget is focused, and settle queued commands/layout. Names: `Enter`, `Escape`, `Tab`, `Backspace`, `Delete`, `Insert`, `Home`, `End`, `PageUp`, `PageDown`, `Up`/`Down`/`Left`/`Right`, `Space`, `F1`–`F12`, and single ASCII characters. Modifiers: `shift`, `ctrl`/`control`, `alt`, `super`/`meta` (array or comma-separated string). Result `{"focused": "..."}`. |
| `tab` | `{"backward"?: bool}` | `TestTab` forward or backward. Result `{"focused": "..."}`. |
| `scroll` | `{"id": "...", "dx": 0, "dy": -120}` | `TestScroll` dispatch; negative `dy` scrolls down. Result `{}`. |

The controller focus exception: before `click`, `type`, `key`, `focus`, `tab`,
and `scroll`, the executor dispatches a normal `gui.Event{Type: gui.EventFocused}`
through `EventFn`. go-gui drops key/char/left-mouse input while the window is
unfocused, so this lets a controller drive a non-primary layer-shell window
even when the compositor focused another window. This bypasses the compositor
pointer/keyboard, but every change still flows through real widget handlers,
layout, and go-gui public `Test*`/event APIs. There are no direct app-state,
SQLite, ticket-file, or debug-hook updates.

### Target IDs

Targets accept an exact effective ID from `window.EffectiveIDs()`. Otherwise
`window.ResolveID(leaf)` resolves a leaf: zero matches returns `no_such_id`;
multiple matches returns `ambiguous_id` with sorted unique `candidates`; one
match is used. The server never guesses. go-gui errors map to `disabled`,
`not_visible`, `not_focusable`, `no_handler`, `unhandled`, `no_scroll_room`, or
`action_failed`.

### `pmctl`

Global `-socket PATH` defaults to the same socket path as `pm-live`
(`livecontrol.DefaultSocketPath()`):

```sh
pmctl [-socket PATH] ping
pmctl [-socket PATH] snapshot
pmctl [-socket PATH] click <id>
pmctl [-socket PATH] focus <id>
pmctl [-socket PATH] type <id> <text>
pmctl [-socket PATH] key <key> [--mods a,b] [--id ID]
pmctl [-socket PATH] tab [--backward]
pmctl [-socket PATH] scroll <id> <dx> <dy>
pmctl [-socket PATH] wait <id> [--state present|absent|enabled|disabled|focused] [--timeout 5s]
```

`wait` only polls `snapshot` about every 100 ms and matches nodes by effective
ID or leaf. It exits 0 when satisfied and nonzero on timeout.

## Complete live-testing example

This creates a disposable fixture, launches on the auto-selected non-primary
output as a no-focus top layer-shell surface, drives real navigation/actions
via `pmctl`, and asserts observable UI state through `snapshot`. Omit `-output`
(or pass `-output auto`); never point `-app-data` at your real app data.

```sh
set -eu
cd project-manager-go
BIN=$(mktemp -d /tmp/opencode/pm-live-bin.XXXXXX)
go build -o "$BIN/pm-live" ./cmd/pm-live
go build -o "$BIN/pmctl" ./cmd/pmctl

FIXTURE=$(mktemp -d /tmp/opencode/pm-live-fixture.XXXXXX)
SOCKET="$FIXTURE/pm-live.sock"

# Minimal disposable schema plus one registered Workspace and one long ticket.
sqlite3 "$FIXTURE/management.sqlite3" <<'SQL'
CREATE TABLE settings (key TEXT PRIMARY KEY NOT NULL, value TEXT NOT NULL, updated_at INTEGER NOT NULL);
CREATE TABLE workspaces (
  id TEXT PRIMARY KEY NOT NULL, name TEXT NOT NULL, slug TEXT NOT NULL UNIQUE,
  description TEXT, home_path TEXT NOT NULL, kind TEXT NOT NULL DEFAULT 'regular',
  status TEXT NOT NULL DEFAULT 'active', created_at INTEGER NOT NULL, completed_at INTEGER);
CREATE TABLE tasks (
  id TEXT PRIMARY KEY NOT NULL, workspace_id TEXT NOT NULL, name TEXT NOT NULL,
  slug TEXT NOT NULL, description TEXT, home_path TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'active', created_at INTEGER NOT NULL, completed_at INTEGER,
  quick_request_created_at INTEGER, quick_request_dismissed_at INTEGER,
  quick_request_expires_at INTEGER, quick_request_expired_at INTEGER,
  quick_request_promoted_at INTEGER, quick_request_pinned INTEGER NOT NULL DEFAULT 0);
CREATE TABLE quick_request_prompts (
  task_id TEXT PRIMARY KEY NOT NULL, original_prompt TEXT NOT NULL,
  starting_prompt TEXT NOT NULL, created_at INTEGER, updated_at INTEGER);
CREATE TABLE repository_catalog (
  id TEXT PRIMARY KEY NOT NULL, name TEXT NOT NULL, repository_path TEXT NOT NULL UNIQUE,
  repository_identity TEXT NOT NULL, purpose TEXT, purpose_status TEXT NOT NULL DEFAULT 'unavailable',
  created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL, deleted_at INTEGER);
CREATE TABLE repository_scan_directories (path TEXT PRIMARY KEY NOT NULL, created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL);
CREATE TABLE repository_disallowed (repository_id TEXT PRIMARY KEY NOT NULL, reason TEXT);
CREATE TABLE workspace_repositories (
  workspace_id TEXT NOT NULL, repository_id TEXT NOT NULL, checkout_path TEXT NOT NULL,
  checkout_mode TEXT, branch TEXT, verification_status TEXT NOT NULL DEFAULT 'pending',
  source_identity TEXT, checkout_identity TEXT, default_branch TEXT,
  created_at INTEGER NOT NULL, PRIMARY KEY (workspace_id, repository_id));
CREATE TABLE workspace_repository_setup (
  workspace_id TEXT NOT NULL, repository_id TEXT NOT NULL, setup_status TEXT NOT NULL,
  plan_json TEXT NOT NULL, checkout_identity TEXT, error_code TEXT, error_detail TEXT,
  updated_at INTEGER NOT NULL, PRIMARY KEY (workspace_id, repository_id));
CREATE TABLE workspace_session_context (
  open_code_session_id TEXT NOT NULL, workspace_id TEXT NOT NULL, role TEXT NOT NULL,
  repository_id TEXT, PRIMARY KEY (open_code_session_id, workspace_id, role));
CREATE TABLE legacy_task_archives (
  workspace_id TEXT NOT NULL, archived_at INTEGER NOT NULL, task_id TEXT NOT NULL,
  PRIMARY KEY (workspace_id, archived_at, task_id));
CREATE TABLE sessions (
  open_code_session_id TEXT PRIMARY KEY NOT NULL, owner_workspace_id TEXT,
  owner_task_id TEXT, directory TEXT NOT NULL, last_known_status TEXT NOT NULL,
  created_at INTEGER NOT NULL, updated_at INTEGER NOT NULL,
  reconciliation_status TEXT NOT NULL DEFAULT 'unknown',
  reconciliation_uncertain INTEGER NOT NULL DEFAULT 1, selected_model TEXT);
INSERT INTO workspaces (id, name, slug, home_path, kind, status, created_at)
VALUES ('alpha-id', 'Alpha', 'alpha', '/tmp/pm-live-alpha', 'regular', 'active', 1);
INSERT INTO workspaces (id, name, slug, home_path, kind, status, created_at)
VALUES ('quick-requests-workspace', 'Quick Requests', 'quick-requests', '/tmp/pm-live-quick-requests', 'quick_requests', 'active', 1);
SQL

mkdir -p "$FIXTURE/workspace-tickets/alpha"
{
  printf '%s\n' '---' 'title: Demo ticket' 'status: draft' '---' '' '# Demo ticket' ''
  for i in $(seq 1 80); do printf 'Body line %03d: scrolling target text.\n\n' "$i"; done
} > "$FIXTURE/workspace-tickets/alpha/demo.md"

"$BIN/pm-live" -app-data "$FIXTURE" -control-socket "$SOCKET" &
PM_LIVE_PID=$!
trap 'kill "$PM_LIVE_PID" 2>/dev/null || true; wait "$PM_LIVE_PID" 2>/dev/null || true; rm -rf "$FIXTURE" "$BIN"' EXIT

pmctl() { "$BIN/pmctl" -socket "$SOCKET" "$@"; }

# Wait for the control socket, then inspect window state and real IDs.
for _ in $(seq 1 100); do
  pmctl ping >/dev/null 2>&1 && break
  sleep 0.1
done
pmctl ping                       # {"version": 1}
pmctl snapshot > "$FIXTURE/snapshot0.json"
# fullscreen is false for the layer shell surface; width/height are the output size.
jq '{width, height, fullscreen, focused}' "$FIXTURE/snapshot0.json"
jq -r '.nodes[] | select((.leaf // .id) == "nav-workspaces") |
  "\(.id) role=\(.role) bounds=\(.x),\(.y),\(.width)x\(.height)"' "$FIXTURE/snapshot0.json"

# Navigate with real sidebar controls, wait for Workspaces UI, refresh, open Alpha.
pmctl click nav-workspaces
pmctl wait new-workspace --state present
pmctl click refresh-workspaces
pmctl wait workspace-alpha-id --state present
pmctl click workspace-alpha-id
pmctl wait ticket-archive-scope --state present

# Discover the stable ticket-select row ID from snapshot, select the ticket,
# and assert the selected accessible state.
TICKET_ROW=""
for _ in $(seq 1 50); do
  TICKET_ROW=$(pmctl snapshot | jq -r '.nodes[] |
    select(.role == "button" and (((.leaf // .id) // "") | startswith("ticket-select-"))) | .id' | head -n 1)
  [ -n "$TICKET_ROW" ] && break
  sleep 0.1
done
test -n "$TICKET_ROW"
pmctl click "$TICKET_ROW"
pmctl snapshot | jq -e --arg id "$TICKET_ROW" '.nodes[] | select(.id == $id and .selected)' >/dev/null

# Scroll the real ticket reader and observe its content bounds change.
reader_y() {
  pmctl snapshot | jq -r '.nodes[] |
    select((.id // "") | endswith("ticket-reader-content")) | .y' | head -n 1
}
BEFORE_Y=$(reader_y)
pmctl scroll ticket-reader 0 -200
AFTER_Y=$(reader_y)
test "$BEFORE_Y" != "$AFTER_Y"

# Open Quick Requests, focus/type into its search input, and send a focused key.
pmctl click sidebar-mode-qrs
pmctl click sidebar-all-quick-requests
pmctl wait quick-request-search --state present
pmctl focus quick-request-search
pmctl wait quick-request-search --state focused
pmctl type quick-request-search "needle"
pmctl snapshot | jq -e '.nodes[] | select(.text == "needle")' >/dev/null
pmctl key Backspace
pmctl snapshot | jq -e '.nodes[] | select(.text == "needl")' >/dev/null
pmctl tab
```

When finished, send `SIGINT`/`SIGTERM` to `pm-live` (for example `kill
"$PM_LIVE_PID"` or Ctrl-C). `pm-live` routes the signal through the normal
close request, so app cleanup runs and `OnWindowClose` removes the socket. A
layer-shell surface has no titlebar or taskbar close control and does not
receive real input; compositor-initiated close requests still take the same
cleanup path.
