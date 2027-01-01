package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/livecontrol"
	"github.com/derekhawker/project-mgr/project-manager-go/internal/ui"
	"github.com/go-gui-org/go-gui/gui"
)

type liveConfig struct {
	socketPath  string
	output      string
	posX, posY  int
	hasPosition bool
}

func validateLiveConfig(socketPath, output, position string) (liveConfig, error) {
	cfg := liveConfig{socketPath: socketPath, output: output}
	if output != "" && position != "" {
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
	if socketPath == "" || !filepath.IsAbs(socketPath) {
		return cfg, fmt.Errorf("-control-socket must be an absolute path: %q", socketPath)
	}
	return cfg, nil
}

func main() {
	socketPath := flag.String("control-socket", livecontrol.DefaultSocketPath(), "Unix domain socket path for the live control server")
	output := flag.String("output", "", "native Wayland output name to fullscreen on (for example HDMI-A-1)")
	position := flag.String("position", "", "X11 window position X,Y (with GOGUI_WAYLAND=0); mutually exclusive with -output")
	flag.Parse()

	cfg, err := validateLiveConfig(*socketPath, *output, *position)
	if err != nil {
		fmt.Fprintf(os.Stderr, "pm-live: %v\n", err)
		os.Exit(2)
	}

	var (
		startupErr error
		server     *livecontrol.Server
	)
	ui.MainWithOptions(ui.MainOptions{
		OnWindowInit: func(window *gui.Window) {
			if cfg.output != "" {
				if err := window.SetFullscreenOnOutput(cfg.output); err != nil {
					startupErr = fmt.Errorf("place on output %q: %w", cfg.output, err)
					fmt.Fprintf(os.Stderr, "pm-live: %v\n", startupErr)
					window.Close()
					return
				}
			} else if cfg.hasPosition {
				window.SetPosition(cfg.posX, cfg.posY)
			}
			srv, err := livecontrol.Start(window, cfg.socketPath)
			if err != nil {
				startupErr = fmt.Errorf("start control socket %q: %w", cfg.socketPath, err)
				fmt.Fprintf(os.Stderr, "pm-live: %v\n", startupErr)
				window.Close()
				return
			}
			server = srv
			fmt.Fprintf(os.Stderr, "pm-live: ready on control socket %s\n", cfg.socketPath)
		},
		OnWindowClose: func() {
			if server != nil {
				_ = server.Close()
			}
		},
	})
	if server != nil {
		_ = server.Close()
	}
	if startupErr != nil {
		os.Exit(1)
	}
}
