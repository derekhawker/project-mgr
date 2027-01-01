package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/livecontrol"
	"github.com/derekhawker/project-mgr/project-manager-go/internal/ui"
	"github.com/go-gui-org/go-gui/gui"
)

const autoOutput = "auto"

type liveConfig struct {
	socketPath   string
	output       string
	allowPrimary bool
	outputMode   bool
	posX, posY   int
	hasPosition  bool
}

func validateLiveConfig(socketPath, output, position string, allowPrimary bool) (liveConfig, error) {
	trimmedOutput := strings.TrimSpace(output)
	cfg := liveConfig{
		socketPath:   socketPath,
		output:       trimmedOutput,
		allowPrimary: allowPrimary,
	}
	if trimmedOutput != "" && position != "" {
		return cfg, fmt.Errorf("-output and -position are mutually exclusive")
	}
	if position != "" {
		parts := strings.Split(position, ",")
		if len(parts) != 2 {
			return cfg, fmt.Errorf("-position must be X,Y integers")
		}
		var err error
		cfg.posX, err = strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return cfg, fmt.Errorf("invalid -position X value: %w", err)
		}
		cfg.posY, err = strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return cfg, fmt.Errorf("invalid -position Y value: %w", err)
		}
		cfg.hasPosition = true
	}
	cfg.outputMode = !cfg.hasPosition
	if socketPath == "" || !filepath.IsAbs(socketPath) {
		return cfg, fmt.Errorf("-control-socket must be an absolute path: %q", socketPath)
	}
	return cfg, nil
}

// displayOutput is one output's identity and primary/non-primary state.
// Name, Enabled, Connected and Priority come from kscreen-doctor -j.
// Priority 1 is the primary output (KDE); higher priorities are
// non-primary. The xrandr fallback has no priorities, so it records 1 for
// the monitor marked primary (*) and 2 otherwise.
type displayOutput struct {
	Name      string `json:"name"`
	Enabled   bool   `json:"enabled"`
	Connected bool   `json:"connected"`
	Priority  int    `json:"priority"`
}

// parseKscreenOutputs reads the outputs[] list from kscreen-doctor -j.
// Fields other than name, enabled, connected and priority are ignored.
func parseKscreenOutputs(data []byte) ([]displayOutput, error) {
	var payload struct {
		Outputs []displayOutput `json:"outputs"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("parse kscreen-doctor JSON: %w", err)
	}
	outputs := make([]displayOutput, 0, len(payload.Outputs))
	for _, output := range payload.Outputs {
		output.Name = strings.TrimSpace(output.Name)
		if output.Name == "" {
			continue
		}
		outputs = append(outputs, output)
	}
	if len(outputs) == 0 {
		return nil, fmt.Errorf("kscreen-doctor reported no outputs")
	}
	return outputs, nil
}

// parseXrandrOutputs reads `xrandr --listmonitors`, whose lines look like
//
//	0: +*HDMI-A-1 1920/527x1080/296+2048+0  HDMI-A-1
//
// A `*` in the flags marks the primary monitor; the last field is the
// output name. Monitors listed here are enabled and connected. Exactly one
// monitor must carry `*`; without a primary marker the non-primary output
// cannot be identified safely.
func parseXrandrOutputs(data []byte) ([]displayOutput, error) {
	var outputs []displayOutput
	primaries := 0
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "Monitors:") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.HasSuffix(fields[0], ":") {
			continue
		}
		flags := fields[1]
		name := strings.TrimLeft(flags, "+*")
		if len(fields) >= 4 {
			name = fields[len(fields)-1]
		}
		if name == "" {
			continue
		}
		priority := 2
		if strings.Contains(flags, "*") {
			priority = 1
			primaries++
		}
		outputs = append(outputs, displayOutput{
			Name:      name,
			Enabled:   true,
			Connected: true,
			Priority:  priority,
		})
	}
	if len(outputs) == 0 {
		return nil, fmt.Errorf("xrandr reported no monitors")
	}
	if primaries != 1 {
		return nil, fmt.Errorf("xrandr reported %d primary monitors, need exactly 1 to identify the non-primary output", primaries)
	}
	return outputs, nil
}

// Command seams so tests can exercise the kscreen-doctor -> xrandr
// fallback without touching the desktop. A discovery command that hangs
// must not block live-window startup forever.
const displayDiscoveryTimeout = 3 * time.Second

func runDisplayCommand(name string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), displayDiscoveryTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = time.Second
	return cmd.Output()
}

var runDisplayCommandFunc = runDisplayCommand

var (
	kscreenDoctorJSON  = func() ([]byte, error) { return runDisplayCommandFunc("kscreen-doctor", "-j") }
	xrandrListMonitors = func() ([]byte, error) { return runDisplayCommandFunc("xrandr", "--listmonitors") }
)

// discoverDisplayOutputs lists outputs from kscreen-doctor -j, falling back
// to xrandr --listmonitors when kscreen-doctor is unavailable, fails, or
// reports unparseable/empty output.
func discoverDisplayOutputs() ([]displayOutput, error) {
	kscreenData, kscreenErr := kscreenDoctorJSON()
	if kscreenErr == nil {
		outputs, err := parseKscreenOutputs(kscreenData)
		if err == nil {
			return outputs, nil
		}
		kscreenErr = err
	}
	xrandrData, xrandrErr := xrandrListMonitors()
	if xrandrErr == nil {
		outputs, err := parseXrandrOutputs(xrandrData)
		if err == nil {
			return outputs, nil
		}
		xrandrErr = err
	}
	return nil, fmt.Errorf("cannot determine display outputs (kscreen-doctor: %v; xrandr: %v)", kscreenErr, xrandrErr)
}

func isNonPrimaryOutput(output displayOutput) bool {
	return output.Enabled && output.Connected && output.Priority > 1
}

func sortedOutputNames(outputs []displayOutput, keep func(displayOutput) bool) []string {
	var names []string
	for _, output := range outputs {
		if keep(output) {
			names = append(names, output.Name)
		}
	}
	sort.Strings(names)
	return names
}

func nonPrimaryNames(outputs []displayOutput) []string {
	return sortedOutputNames(outputs, isNonPrimaryOutput)
}

func enabledOutputNames(outputs []displayOutput) []string {
	return sortedOutputNames(outputs, func(output displayOutput) bool {
		return output.Enabled && output.Connected
	})
}

func allOutputNames(outputs []displayOutput) []string {
	return sortedOutputNames(outputs, func(displayOutput) bool { return true })
}

// selectNonPrimaryOutput chooses the lowest-priority enabled+connected
// output whose priority is greater than 1 (non-primary). Equal priorities
// sort by name, never by connector name assumptions or reported geometry.
func selectNonPrimaryOutput(outputs []displayOutput) (string, error) {
	var candidates []displayOutput
	for _, output := range outputs {
		if isNonPrimaryOutput(output) {
			candidates = append(candidates, output)
		}
	}
	if len(candidates) == 0 {
		var primaries []string
		for _, output := range outputs {
			if output.Enabled && output.Connected && output.Priority == 1 {
				primaries = append(primaries, output.Name)
			}
		}
		sort.Strings(primaries)
		if len(primaries) == 1 {
			return "", fmt.Errorf("no non-primary output is available (only primary output %q); use -output %s -allow-primary-output to target the primary output", primaries[0], primaries[0])
		}
		if len(primaries) > 1 {
			return "", fmt.Errorf("no non-primary output is available (primary outputs: %s); use -output NAME -allow-primary-output to target a primary output", strings.Join(primaries, ", "))
		}
		available := enabledOutputNames(outputs)
		if len(available) == 0 {
			return "", fmt.Errorf("no enabled connected output is available; use -output NAME -allow-primary-output if you know the output name")
		}
		return "", fmt.Errorf("no non-primary output is available (enabled connected outputs: %s); use -output NAME -allow-primary-output to target an output", strings.Join(available, ", "))
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Priority != candidates[j].Priority {
			return candidates[i].Priority < candidates[j].Priority
		}
		return candidates[i].Name < candidates[j].Name
	})
	return candidates[0].Name, nil
}

// selectOutput resolves an explicit output name or the auto (empty/"auto")
// selection against known outputs. Explicit primary output selection is
// refused unless allowPrimary is set, and the error lists non-primary
// outputs. Auto selection never targets the primary output.
func selectOutput(outputs []displayOutput, requested string, allowPrimary bool) (string, error) {
	requested = strings.TrimSpace(requested)
	if requested == "" || strings.EqualFold(requested, autoOutput) {
		return selectNonPrimaryOutput(outputs)
	}
	var chosen *displayOutput
	for i := range outputs {
		if outputs[i].Name == requested {
			chosen = &outputs[i]
			break
		}
	}
	if chosen == nil {
		return "", fmt.Errorf("output %q not found; available outputs: %s", requested, strings.Join(allOutputNames(outputs), ", "))
	}
	if !chosen.Enabled || !chosen.Connected {
		return "", fmt.Errorf("output %q is not enabled and connected; available outputs: %s", requested, strings.Join(enabledOutputNames(outputs), ", "))
	}
	if chosen.Priority <= 1 && !allowPrimary {
		nonPrimary := nonPrimaryNames(outputs)
		if len(nonPrimary) == 0 {
			return "", fmt.Errorf("output %q is the primary output and no non-primary output is available; use -output %s -allow-primary-output to target the primary output", requested, requested)
		}
		return "", fmt.Errorf("output %q is the primary output; non-primary outputs: %s (or pass -allow-primary-output to target the primary output)", requested, strings.Join(nonPrimary, ", "))
	}
	return requested, nil
}

// resolveLiveOutput chooses the output for the layer-shell window. When no
// output information can be obtained, auto fails with guidance while an
// explicit name is passed through so non-KDE setups are not blocked; the
// backend still validates the name against the compositor's wl_outputs.
func resolveLiveOutput(requested string, allowPrimary bool) (string, error) {
	requested = strings.TrimSpace(requested)
	auto := requested == "" || strings.EqualFold(requested, autoOutput)
	outputs, err := discoverDisplayOutputs()
	if err != nil {
		if auto {
			return "", fmt.Errorf("%w; specify -output NAME explicitly (and -allow-primary-output if it is the primary output)", err)
		}
		return requested, nil
	}
	return selectOutput(outputs, requested, allowPrimary)
}

func main() {
	socketPath := flag.String("control-socket", livecontrol.DefaultSocketPath(), "Unix domain socket path for the live control server")
	output := flag.String("output", "", "native Wayland layer-shell output name, or auto (default) for the non-primary enabled+connected output; mutually exclusive with -position")
	allowPrimary := flag.Bool("allow-primary-output", false, "allow an explicit -output NAME that is the primary output (auto never targets the primary output)")
	position := flag.String("position", "", "X11 window position X,Y (with GOGUI_WAYLAND=0); mutually exclusive with -output")
	flag.Parse()

	cfg, err := validateLiveConfig(*socketPath, *output, *position, *allowPrimary)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pm-live: %v\n", err)
		os.Exit(2)
	}

	resolvedOutput := ""
	if cfg.outputMode {
		resolvedOutput, err = resolveLiveOutput(cfg.output, cfg.allowPrimary)
		if err != nil {
			fmt.Fprintf(os.Stderr, "pm-live: %v\n", err)
			os.Exit(2)
		}
	}

	var (
		startupErr     error
		server         *livecontrol.Server
		shutdownSignal = make(chan os.Signal, 1)
	)
	runErr := ui.MainWithOptions(ui.MainOptions{
		ConfigureWindow: func(windowCfg *gui.WindowCfg) {
			if cfg.outputMode {
				windowCfg.LayerShell = &gui.LayerShellConfig{
					Output: resolvedOutput,
					Layer:  gui.LayerShellTop,
				}
			}
		},
		OnWindowInit: func(window *gui.Window) {
			if cfg.hasPosition {
				window.SetPosition(cfg.posX, cfg.posY)
			}
			srv, err := livecontrol.Start(window, cfg.socketPath)
			if err != nil {
				startupErr = fmt.Errorf("start control socket %q: %w", cfg.socketPath, err)
				window.Close()
				return
			}
			server = srv
			// A layer-shell surface has no titlebar or taskbar entry and does
			// not receive real input, so route SIGINT/SIGTERM through the
			// normal close request to run app cleanup and remove the socket.
			signal.Notify(shutdownSignal, os.Interrupt, syscall.SIGTERM)
			go func() {
				<-shutdownSignal
				// Restore the default disposition so a second signal can
				// terminate a shutdown that cannot complete.
				signal.Stop(shutdownSignal)
				window.QueueCommand(func(window *gui.Window) {
					gui.DispatchCloseRequest(window)
				})
			}()
			if cfg.outputMode {
				fmt.Fprintf(os.Stderr, "pm-live: ready on control socket %s (layer surface on output %s)\n", cfg.socketPath, resolvedOutput)
			} else {
				fmt.Fprintf(os.Stderr, "pm-live: ready on control socket %s\n", cfg.socketPath)
			}
		},
		OnWindowClose: func() {
			signal.Stop(shutdownSignal)
			if server != nil {
				_ = server.Close()
			}
		},
	})
	signal.Stop(shutdownSignal)
	if server != nil {
		_ = server.Close()
	}
	if startupErr != nil {
		fmt.Fprintf(os.Stderr, "pm-live: %v\n", startupErr)
		os.Exit(1)
	}
	if runErr != nil {
		fmt.Fprintf(os.Stderr, "pm-live: %v\n", runErr)
		os.Exit(1)
	}
}
