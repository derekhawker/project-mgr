package main

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateLiveConfig(t *testing.T) {
	cfg, err := validateLiveConfig("/run/user/1000/pm.sock", "eDP-1", "", true)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.socketPath != "/run/user/1000/pm.sock" || cfg.output != "eDP-1" || !cfg.allowPrimary ||
		!cfg.outputMode || cfg.hasPosition {
		t.Fatalf("output config = %+v", cfg)
	}

	cfg, err = validateLiveConfig("/run/user/1000/pm.sock", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.outputMode || cfg.output != "" || cfg.hasPosition {
		t.Fatalf("default auto config = %+v", cfg)
	}

	cfg, err = validateLiveConfig("/run/user/1000/pm.sock", "auto", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.outputMode || cfg.output != "auto" || cfg.hasPosition {
		t.Fatalf("explicit auto config = %+v", cfg)
	}

	cfg, err = validateLiveConfig("/run/user/1000/pm.sock", "", " 2048, -12 ", false)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.hasPosition || cfg.outputMode || cfg.posX != 2048 || cfg.posY != -12 || cfg.output != "" {
		t.Fatalf("position config = %+v", cfg)
	}

	for _, test := range []struct {
		name     string
		socket   string
		output   string
		position string
	}{
		{name: "mutually exclusive", socket: "/tmp/a.sock", output: "eDP-1", position: "0,0"},
		{name: "bad position parts", socket: "/tmp/a.sock", position: "1"},
		{name: "bad position x", socket: "/tmp/a.sock", position: "x,0"},
		{name: "bad position y", socket: "/tmp/a.sock", position: "0,y"},
		{name: "empty socket", socket: "", output: "eDP-1"},
		{name: "relative socket", socket: "live.sock"},
	} {
		if _, err := validateLiveConfig(test.socket, test.output, test.position, false); err == nil {
			t.Fatalf("%s: validateLiveConfig accepted %+v", test.name, test)
		}
	}
}

func TestParseKscreenOutputs(t *testing.T) {
	data := []byte(`{
		"outputs": [
			{"name": "HDMI-A-1", "enabled": true, "connected": true, "priority": 1, "modes": []},
			{"name": "eDP-1", "enabled": true, "connected": true, "priority": 2},
			{"name": "DP-3", "enabled": false, "connected": true, "priority": 3},
			{"name": "DP-4", "enabled": true, "connected": false, "priority": 4}
		]
	}`)
	outputs, err := parseKscreenOutputs(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(outputs) != 4 {
		t.Fatalf("got %d outputs: %+v", len(outputs), outputs)
	}
	want := displayOutput{Name: "HDMI-A-1", Enabled: true, Connected: true, Priority: 1}
	if outputs[0] != want {
		t.Fatalf("output 0 = %+v, want %+v", outputs[0], want)
	}
	if outputs[1].Name != "eDP-1" || outputs[1].Priority != 2 || !outputs[1].Enabled || !outputs[1].Connected {
		t.Fatalf("output 1 = %+v", outputs[1])
	}
	if outputs[2].Enabled || !outputs[2].Connected {
		t.Fatalf("output 2 should preserve disabled state: %+v", outputs[2])
	}
	if !outputs[3].Enabled || outputs[3].Connected {
		t.Fatalf("output 3 should preserve disconnected state: %+v", outputs[3])
	}

	if _, err := parseKscreenOutputs([]byte(`{"outputs": [`)); err == nil {
		t.Fatal("accepted invalid JSON")
	}
	if _, err := parseKscreenOutputs([]byte(`{"outputs": []}`)); err == nil {
		t.Fatal("accepted empty outputs")
	}
}

func TestParseXrandrOutputs(t *testing.T) {
	data := []byte(`Monitors: 2
 0: +eDP-1 2048/340x1280/220+0+0  eDP-1
 1: +*HDMI-A-1 1920/527x1080/296+2048+0  HDMI-A-1
`)
	outputs, err := parseXrandrOutputs(data)
	if err != nil {
		t.Fatal(err)
	}
	if len(outputs) != 2 {
		t.Fatalf("got %d outputs: %+v", len(outputs), outputs)
	}
	if outputs[0].Name != "eDP-1" || outputs[0].Priority != 2 || !outputs[0].Enabled || !outputs[0].Connected {
		t.Fatalf("non-primary monitor = %+v", outputs[0])
	}
	if outputs[1].Name != "HDMI-A-1" || outputs[1].Priority != 1 {
		t.Fatalf("primary monitor = %+v", outputs[1])
	}

	if _, err := parseXrandrOutputs([]byte("Monitors: 0\n")); err == nil {
		t.Fatal("accepted a monitor list with no outputs")
	}
	if _, err := parseXrandrOutputs([]byte("Monitors: 2\n 0: +eDP-1 2048/340x1280/220+0+0  eDP-1\n 1: +HDMI-A-1 1920/527x1080/296+2048+0  HDMI-A-1\n")); err == nil {
		t.Fatal("accepted xrandr output without a primary marker")
	}
	if _, err := parseXrandrOutputs([]byte("Monitors: 2\n 0: +*eDP-1 2048/340x1280/220+0+0  eDP-1\n 1: +*HDMI-A-1 1920/527x1080/296+2048+0  HDMI-A-1\n")); err == nil {
		t.Fatal("accepted xrandr output with multiple primary markers")
	}
}

func TestDisplayDiscoveryUsesSupportedCommands(t *testing.T) {
	oldRun := runDisplayCommandFunc
	t.Cleanup(func() { runDisplayCommandFunc = oldRun })

	var calls [][]string
	runDisplayCommandFunc = func(name string, args ...string) ([]byte, error) {
		calls = append(calls, append([]string{name}, args...))
		if name == "kscreen-doctor" {
			return nil, errors.New("kscreen-doctor missing")
		}
		return []byte("Monitors: 2\n 0: +*HDMI-A-1 1920/527x1080/296+2048+0  HDMI-A-1\n 1: +eDP-1 2048/340x1280/220+0+0  eDP-1\n"), nil
	}
	outputs, err := discoverDisplayOutputs()
	if err != nil {
		t.Fatal(err)
	}
	if len(outputs) != 2 || outputs[1].Name != "eDP-1" {
		t.Fatalf("fallback outputs = %+v", outputs)
	}
	want := [][]string{
		{"kscreen-doctor", "-j"},
		{"xrandr", "--listmonitors"},
	}
	if len(calls) != len(want) {
		t.Fatalf("discovery calls = %v, want %v", calls, want)
	}
	for i := range want {
		if strings.Join(calls[i], " ") != strings.Join(want[i], " ") {
			t.Fatalf("discovery call %d = %v, want %v", i, calls[i], want[i])
		}
	}
}

func TestSelectOutputAutoChoosesNonPrimary(t *testing.T) {
	outputs := []displayOutput{
		{Name: "HDMI-A-1", Enabled: true, Connected: true, Priority: 1},
		{Name: "DP-2", Enabled: true, Connected: true, Priority: 3},
		{Name: "eDP-1", Enabled: true, Connected: true, Priority: 2},
		{Name: "DP-9", Enabled: false, Connected: true, Priority: 2},
		{Name: "DP-8", Enabled: true, Connected: false, Priority: 2},
	}
	for _, requested := range []string{"", "auto", " AUTO "} {
		got, err := selectOutput(outputs, requested, false)
		if err != nil {
			t.Fatalf("requested %q: %v", requested, err)
		}
		if got != "eDP-1" {
			t.Fatalf("requested %q selected %q, want lowest non-primary priority eDP-1", requested, got)
		}
	}

	// Selection must depend on priority, not report order or connector name.
	reordered := []displayOutput{
		{Name: "DP-5", Enabled: true, Connected: true, Priority: 4},
		{Name: "HDMI-A-1", Enabled: true, Connected: true, Priority: 1},
		{Name: "eDP-9", Enabled: true, Connected: true, Priority: 3},
	}
	got, err := selectOutput(reordered, "", false)
	if err != nil {
		t.Fatal(err)
	}
	if got != "eDP-9" {
		t.Fatalf("reordered selection = %q, want eDP-9 (priority 3)", got)
	}
}

func TestSelectOutputRefusesExplicitPrimaryUnlessAllowed(t *testing.T) {
	outputs := []displayOutput{
		{Name: "HDMI-A-1", Enabled: true, Connected: true, Priority: 1},
		{Name: "eDP-1", Enabled: true, Connected: true, Priority: 2},
	}
	if _, err := selectOutput(outputs, "HDMI-A-1", false); err == nil {
		t.Fatal("explicit primary output was accepted without -allow-primary-output")
	} else if !strings.Contains(err.Error(), "eDP-1") {
		t.Fatalf("primary refusal error did not list non-primary output: %v", err)
	}

	got, err := selectOutput(outputs, "HDMI-A-1", true)
	if err != nil {
		t.Fatalf("allowed primary output failed: %v", err)
	}
	if got != "HDMI-A-1" {
		t.Fatalf("allowed primary selected %q", got)
	}

	got, err = selectOutput(outputs, "eDP-1", false)
	if err != nil {
		t.Fatalf("explicit non-primary output failed: %v", err)
	}
	if got != "eDP-1" {
		t.Fatalf("explicit non-primary selected %q", got)
	}

	if _, err := selectOutput(outputs, "DP-7", false); err == nil {
		t.Fatal("unknown output was accepted")
	}
	withDisabled := append(outputs, displayOutput{Name: "DP-3", Enabled: true, Connected: false, Priority: 2})
	if _, err := selectOutput(withDisabled, "DP-3", true); err == nil {
		t.Fatal("disconnected output was accepted")
	}
}

func TestSelectOutputNoNonPrimary(t *testing.T) {
	outputs := []displayOutput{
		{Name: "HDMI-A-1", Enabled: true, Connected: true, Priority: 1},
	}
	_, err := selectOutput(outputs, "", false)
	if err == nil {
		t.Fatal("auto selection accepted a desktop with only a primary output")
	}
	if !strings.Contains(err.Error(), "HDMI-A-1") || !strings.Contains(err.Error(), "-allow-primary-output") {
		t.Fatalf("single-output auto error lacks guidance: %v", err)
	}

	// -allow-primary-output does not make auto target the primary output.
	if _, err := selectOutput(outputs, "auto", true); err == nil {
		t.Fatal("auto selection targeted the primary output with -allow-primary-output")
	}

	// Explicit single primary needs the override and explains it.
	if _, err := selectOutput(outputs, "HDMI-A-1", false); err == nil {
		t.Fatal("explicit single primary accepted without -allow-primary-output")
	}
	if got, err := selectOutput(outputs, "HDMI-A-1", true); err != nil || got != "HDMI-A-1" {
		t.Fatalf("explicit primary with override = %q, %v", got, err)
	}

	// A disabled non-primary output does not count as available.
	withDisabled := []displayOutput{
		{Name: "HDMI-A-1", Enabled: true, Connected: true, Priority: 1},
		{Name: "eDP-1", Enabled: false, Connected: true, Priority: 2},
	}
	if _, err := selectOutput(withDisabled, "", false); err == nil {
		t.Fatal("auto selected a disabled non-primary output")
	}
}

func TestResolveLiveOutputDiscoveryAndFallback(t *testing.T) {
	kscreen := func() ([]byte, error) {
		return []byte(`{"outputs":[
			{"name":"HDMI-A-1","enabled":true,"connected":true,"priority":1},
			{"name":"eDP-1","enabled":true,"connected":true,"priority":2}
		]}`), nil
	}
	xrandr := func() ([]byte, error) {
		return []byte("Monitors: 2\n 0: +*DP-1 2560/600x1440/340+2560+0  DP-1\n 1: +eDP-2 2048/340x1280/220+0+0  eDP-2\n"), nil
	}
	oldKscreen, oldXrandr := kscreenDoctorJSON, xrandrListMonitors
	t.Cleanup(func() {
		kscreenDoctorJSON, xrandrListMonitors = oldKscreen, oldXrandr
	})

	kscreenDoctorJSON, xrandrListMonitors = kscreen, xrandr
	if got, err := resolveLiveOutput("", false); err != nil || got != "eDP-1" {
		t.Fatalf("kscreen auto = %q, %v", got, err)
	}
	if _, err := resolveLiveOutput("HDMI-A-1", false); err == nil {
		t.Fatal("resolveLiveOutput accepted explicit primary from kscreen output")
	}
	if got, err := resolveLiveOutput("HDMI-A-1", true); err != nil || got != "HDMI-A-1" {
		t.Fatalf("resolveLiveOutput allowed primary = %q, %v", got, err)
	}

	// kscreen-doctor failing falls back to xrandr parsing.
	kscreenDoctorJSON = func() ([]byte, error) { return nil, errors.New("kscreen-doctor missing") }
	if got, err := resolveLiveOutput("auto", false); err != nil || got != "eDP-2" {
		t.Fatalf("xrandr fallback auto = %q, %v", got, err)
	}
	// kscreen-doctor returning unparseable JSON also falls back.
	kscreenDoctorJSON = func() ([]byte, error) { return []byte("not json"), nil }
	if got, err := resolveLiveOutput("", false); err != nil || got != "eDP-2" {
		t.Fatalf("xrandr parse fallback auto = %q, %v", got, err)
	}

	// Both discovery tools failing: auto errors with guidance, explicit name
	// is passed through for non-KDE setups.
	kscreenDoctorJSON = func() ([]byte, error) { return nil, errors.New("kscreen-doctor missing") }
	xrandrListMonitors = func() ([]byte, error) { return nil, errors.New("xrandr missing") }
	if _, err := resolveLiveOutput("", false); err == nil {
		t.Fatal("auto succeeded without output information")
	} else if !strings.Contains(err.Error(), "-output") {
		t.Fatalf("auto without output information lacks guidance: %v", err)
	}
	if got, err := resolveLiveOutput("DP-9", false); err != nil || got != "DP-9" {
		t.Fatalf("explicit output without information = %q, %v", got, err)
	}
}
