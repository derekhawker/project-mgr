package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/derekhawker/project-mgr/project-manager-go/internal/livecontrol/protocol"
)

func main() {
	flags := flag.NewFlagSet("pmctl", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	socket := flags.String("socket", protocol.DefaultSocketPath(), "live control Unix socket path")
	flags.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: pmctl [-socket PATH] <command> [args]")
		fmt.Fprintln(os.Stderr, "commands: ping, snapshot, click <id>, focus <id>, type <id> <text>,")
		fmt.Fprintln(os.Stderr, "          key <key> [--mods a,b] [--id ID], tab [--backward],")
		fmt.Fprintln(os.Stderr, "          scroll <id> <dx> <dy>, wait <id> [--state present|absent|enabled|disabled|focused] [--timeout 5s]")
	}
	if err := flags.Parse(os.Args[1:]); err != nil {
		os.Exit(2)
	}
	args := flags.Args()
	if len(args) == 0 {
		flags.Usage()
		os.Exit(2)
	}
	client := protocol.NewClient(*socket)
	if err := run(client, args); err != nil {
		fmt.Fprintf(os.Stderr, "pmctl: %v\n", err)
		os.Exit(1)
	}
}

func run(client *protocol.Client, args []string) error {
	command, rest := args[0], args[1:]
	switch command {
	case "ping":
		return runSimple(client, "ping", nil, rest)
	case "snapshot":
		return runSimple(client, "snapshot", nil, rest)
	case "click":
		if len(rest) != 1 {
			return fmt.Errorf("usage: pmctl click <id>")
		}
		return callAndPrint(client, "click", map[string]any{"id": rest[0]})
	case "focus":
		if len(rest) != 1 {
			return fmt.Errorf("usage: pmctl focus <id>")
		}
		return callAndPrint(client, "focus", map[string]any{"id": rest[0]})
	case "type":
		if len(rest) != 2 {
			return fmt.Errorf("usage: pmctl type <id> <text>")
		}
		return callAndPrint(client, "type", map[string]any{"id": rest[0], "text": rest[1]})
	case "key":
		key, mods, id, err := parseKeyArgs(rest)
		if err != nil {
			return err
		}
		params := map[string]any{"key": key}
		if len(mods) > 0 {
			params["modifiers"] = mods
		}
		if id != "" {
			params["id"] = id
		}
		return callAndPrint(client, "key", params)
	case "tab":
		backward, err := parseBackwardArgs(rest)
		if err != nil {
			return err
		}
		return callAndPrint(client, "tab", map[string]any{"backward": backward})
	case "scroll":
		if len(rest) != 3 {
			return fmt.Errorf("usage: pmctl scroll <id> <dx> <dy>")
		}
		dx, err := strconv.ParseFloat(rest[1], 64)
		if err != nil {
			return fmt.Errorf("invalid dx %q: %w", rest[1], err)
		}
		dy, err := strconv.ParseFloat(rest[2], 64)
		if err != nil {
			return fmt.Errorf("invalid dy %q: %w", rest[2], err)
		}
		return callAndPrint(client, "scroll", map[string]any{"id": rest[0], "dx": dx, "dy": dy})
	case "wait":
		return runWait(client, rest)
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}

func callAndPrint(client *protocol.Client, method string, params any) error {
	result, apiErr, err := client.Call(method, params)
	if err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	if apiErr != nil {
		return apiErr
	}
	return printJSON(result)
}

func runSimple(client *protocol.Client, method string, params any, rest []string) error {
	if len(rest) != 0 {
		return fmt.Errorf("usage: pmctl %s", method)
	}
	return callAndPrint(client, method, params)
}

func printJSON(raw json.RawMessage) error {
	if len(raw) == 0 {
		fmt.Println("null")
		return nil
	}
	var buffer bytes.Buffer
	if err := json.Indent(&buffer, raw, "", "  "); err != nil {
		return fmt.Errorf("decode result: %w", err)
	}
	fmt.Println(buffer.String())
	return nil
}

func parseKeyArgs(args []string) (key string, mods []string, id string, err error) {
	var positional []string
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--mods" || arg == "-mods":
			index++
			if index >= len(args) {
				return "", nil, "", fmt.Errorf("--mods requires a value")
			}
			mods = splitList(args[index])
		case strings.HasPrefix(arg, "--mods=") || strings.HasPrefix(arg, "-mods="):
			_, value, _ := strings.Cut(arg, "=")
			mods = splitList(value)
		case arg == "--id" || arg == "-id":
			index++
			if index >= len(args) {
				return "", nil, "", fmt.Errorf("--id requires a value")
			}
			id = args[index]
		case strings.HasPrefix(arg, "--id=") || strings.HasPrefix(arg, "-id="):
			_, value, _ := strings.Cut(arg, "=")
			id = value
		case strings.HasPrefix(arg, "--"):
			return "", nil, "", fmt.Errorf("unknown flag %q", arg)
		case strings.HasPrefix(arg, "-") && arg != "-":
			return "", nil, "", fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) != 1 {
		return "", nil, "", fmt.Errorf("usage: pmctl key <key> [--mods a,b] [--id ID]")
	}
	return positional[0], mods, id, nil
}

func parseBackwardArgs(args []string) (bool, error) {
	backward := false
	for _, arg := range args {
		switch arg {
		case "--backward", "-backward":
			backward = true
		default:
			return false, fmt.Errorf("usage: pmctl tab [--backward]")
		}
	}
	return backward, nil
}

func runWait(client *protocol.Client, args []string) error {
	state := "present"
	timeout := 5 * time.Second
	var positional []string
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--state" || arg == "-state":
			index++
			if index >= len(args) {
				return fmt.Errorf("--state requires a value")
			}
			state = args[index]
		case strings.HasPrefix(arg, "--state=") || strings.HasPrefix(arg, "-state="):
			_, state, _ = strings.Cut(arg, "=")
		case arg == "--timeout" || arg == "-timeout":
			index++
			if index >= len(args) {
				return fmt.Errorf("--timeout requires a value")
			}
			value, err := time.ParseDuration(args[index])
			if err != nil {
				return fmt.Errorf("invalid --timeout: %w", err)
			}
			timeout = value
		case strings.HasPrefix(arg, "--timeout=") || strings.HasPrefix(arg, "-timeout="):
			_, value, _ := strings.Cut(arg, "=")
			parsed, err := time.ParseDuration(value)
			if err != nil {
				return fmt.Errorf("invalid --timeout: %w", err)
			}
			timeout = parsed
		case strings.HasPrefix(arg, "--"):
			return fmt.Errorf("unknown flag %q", arg)
		case strings.HasPrefix(arg, "-") && arg != "-":
			return fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if len(positional) != 1 {
		return fmt.Errorf("usage: pmctl wait <id> [--state present|absent|enabled|disabled|focused] [--timeout 5s]")
	}
	switch state {
	case "present", "absent", "enabled", "disabled", "focused":
	default:
		return fmt.Errorf("invalid --state %q: want present, absent, enabled, disabled, or focused", state)
	}
	if timeout <= 0 {
		return fmt.Errorf("--timeout must be positive")
	}
	target := positional[0]
	deadline := time.Now().Add(timeout)
	for {
		result, apiErr, callErr := client.Call("snapshot", nil)
		if callErr != nil {
			return fmt.Errorf("snapshot: %w", callErr)
		}
		if apiErr != nil {
			return apiErr
		}
		var snapshot protocol.SnapshotResult
		if err := json.Unmarshal(result, &snapshot); err != nil {
			return fmt.Errorf("decode snapshot: %w", err)
		}
		if waitSatisfied(snapshot.Nodes, target, state) {
			return nil
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return fmt.Errorf("wait timeout after %s: id %q state %q not satisfied", timeout, target, state)
		}
		sleep := 100 * time.Millisecond
		if remaining < sleep {
			sleep = remaining
		}
		time.Sleep(sleep)
	}
}

func waitSatisfied(nodes []protocol.Node, target, state string) bool {
	found := false
	for _, node := range nodes {
		if !nodeMatches(node, target) {
			continue
		}
		found = true
		switch state {
		case "present":
			return true
		case "enabled":
			if !node.Disabled {
				return true
			}
		case "disabled":
			if node.Disabled {
				return true
			}
		case "focused":
			if node.Focused {
				return true
			}
		}
	}
	return state == "absent" && !found
}

func nodeMatches(node protocol.Node, target string) bool {
	return node.ID == target || (node.Leaf != "" && node.Leaf == target)
}

func splitList(value string) []string {
	var result []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			result = append(result, part)
		}
	}
	return result
}
