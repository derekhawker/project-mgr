# Go GUI development-loop research

## Recommendation

Use cached builds and the opt-in `make dev` watcher in this project for repeated
UI edits. It rebuilds and restarts its own preview, not in-process Go code hot
reload. A warm build here took 2.71 seconds; startup and perceived turnaround
still need observation in the live loop. Keep automated tests out of the
iteration loop until the user validates the task.

The Go app is in `project-manager-go/` and pins go-gui
`v0.101.1-0.20261219230049-6f7a82773502` ([go.mod](../project-manager-go/go.mod)).
Its [README](../project-manager-go/README.md) says normal runs read existing
application data; `-app-data /path/to/data` selects isolated fixtures. Choose
and prepare an explicitly isolated data directory before previewing; do not
assume a restart is read-only or safe for live data as the app grows.

## What upstream actually provides

- The pinned [go-gui README](https://github.com/go-gui-org/go-gui/blob/6f7a82773502/README.md)
  describes an immediate-mode view rebuilt from Go state each frame. State
  changes can appear on the next frame **without restarting**, but editing Go
  source does not replace the running executable. Its developer-tools list and
  [llms.txt](https://github.com/go-gui-org/go-gui/blob/6f7a82773502/llms.txt)
  do not document a source-code hot-reload facility; this is not a claim that
  none could exist elsewhere.
- [Go's build documentation](https://pkg.go.dev/cmd/go@go1.26.0#hdr-Build_and_test_caching)
  says the build cache accounts for source, compiler and options. Keep a stable
  toolchain, flags and cache; avoid forced `-a` rebuilds or clearing the cache.
  `go build -o <preview-binary> .` builds a main package, while `go run .`
  compiles and executes it ([command reference](https://pkg.go.dev/cmd/go@go1.26.0#hdr-Compile_packages_and_dependencies)).
  Both still require a new process to execute changed compiled code; warm build
  speed depends on what changed, linking and the machine.

## Practical choices

1. **Manual, least machinery:** from `project-manager-go/`, build to a dedicated
   path such as `/tmp/opencode/project-manager-preview`; on success, stop and
   wait for the exact preview process started by this session, then launch the
   new binary with the chosen isolated `-app-data` path. Do not touch the Tauri
   runtime or an independently started preview. A failed build leaves the old
   preview available but visibly stale. Record the preview PID and reap it; do
   not rely on process-name matching. The binary output path and fixture path
   must be separate and owned by the preview workflow.
2. **Automatic restart:** external [Air](https://github.com/air-verse/air)
   watches, builds and runs a binary. Its
   [example configuration](https://github.com/air-verse/air/blob/master/air_example.toml)
   exposes watched extensions, exclusions, debounce, interrupt/kill delay and
   build-error behavior. Scope watches to this Go module, exclude output and
   `_test.go`, pass the isolated data argument, and choose whether a failed
   build leaves the last successful preview running. Its browser proxy is not a
   native-window reload mechanism. Pin a reviewed Air version if adopted;
   verify actual shutdown and descendant cleanup before relying on per-preview
   ownership. Repeated edits can cancel builds, so build steps must tolerate
   interruption.
3. **Small generic alternative:** [Reflex](https://github.com/cespare/reflex)
   service mode starts a command and stops/restarts it on changes; its README
   says it waits for the previous process to die. It watches creation and
   modification, not deletions, and warns about directory/file-descriptor
   limits. A `go run`/shell wrapper can introduce child-process ownership
   complications, so verify the actual GUI child exits before relaunching.
   Neither watcher is a go-gui feature; neither has been evaluated here.

For a watcher, serialize build and replacement, debounce save bursts,
exclude generated output to avoid loops, report build failures clearly, and
verify that no old preview or descendant from the same runner remains before
starting its replacement. A
restart loses in-memory navigation, focus and unsaved state; fixture-backed
startup or an explicit development-only starting screen may reduce repeated
navigation, but requires separate design and user-data safeguards.

## Linux and true hot reload caveats

The pinned [deployment guide](https://github.com/go-gui-org/go-gui/blob/6f7a82773502/docs/deployment.md)
documents native Wayland on amd64/arm64 when `WAYLAND_DISPLAY` is set, with
runtime library/compositor requirements and X11 fallback. `GOGUI_WAYLAND=0`
selects XWayland; `GOGUI_RENDERER=soft` avoids loading EGL and may differ in
rendering, including missing custom shader fills. Preserve the desktop
environment and validate the intended backend; don't mistake fallback for native
Wayland. The pinned README notes Wayland cannot position a window or restore a
minimized one, so a restarted window may not return to its previous location.

Go's [`plugin` documentation](https://pkg.go.dev/plugin@go1.26.0) describes
in-process dynamic loading, but plugins cannot be closed, have limited platform
support and require matching toolchains, flags and shared dependency sources;
the race detector also has limitations. This is not a documented go-gui reload
workflow and is a poor default for iterative UI development. Runtime-editable
data or theme values could refresh within one process if explicitly implemented,
but would not reload arbitrary Go code.

No desktop app was launched or stopped and no tests were run for this research.
