package main

import "testing"

func TestValidateLiveConfig(t *testing.T) {
	cfg, err := validateLiveConfig("/run/user/1000/pm.sock", "HDMI-A-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.socketPath != "/run/user/1000/pm.sock" || cfg.output != "HDMI-A-1" || cfg.hasPosition {
		t.Fatalf("output config = %+v", cfg)
	}

	cfg, err = validateLiveConfig("/run/user/1000/pm.sock", "", " 2048, -12 ")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.hasPosition || cfg.posX != 2048 || cfg.posY != -12 || cfg.output != "" {
		t.Fatalf("position config = %+v", cfg)
	}

	for _, test := range []struct {
		name     string
		socket   string
		output   string
		position string
	}{
		{name: "mutually exclusive", socket: "/tmp/a.sock", output: "HDMI-A-1", position: "0,0"},
		{name: "bad position parts", socket: "/tmp/a.sock", position: "1"},
		{name: "bad position x", socket: "/tmp/a.sock", position: "x,0"},
		{name: "bad position y", socket: "/tmp/a.sock", position: "0,y"},
		{name: "empty socket", socket: "", output: "HDMI-A-1"},
		{name: "relative socket", socket: "live.sock"},
	} {
		if _, err := validateLiveConfig(test.socket, test.output, test.position); err == nil {
			t.Fatalf("%s: validateLiveConfig accepted %+v", test.name, test)
		}
	}
}
