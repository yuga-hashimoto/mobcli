package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/yuga-hashimoto/mobcli/internal/mcp"
	"github.com/yuga-hashimoto/mobcli/internal/uitree"
)

var version = "0.3.0"

func cacheFile() string {
	return filepath.Join(os.TempDir(), "mobcli-last-tree.json")
}

func runADB(serial string, args ...string) (string, error) {
	full := []string{}
	if serial != "" {
		full = append(full, "-s", serial)
	}
	full = append(full, args...)
	out, err := exec.Command("adb", full...).CombinedOutput()
	return string(out), err
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	sub := os.Args[1]
	switch sub {
	case "version", "--version", "-v":
		fmt.Printf("mobcli %s\n", version)
	case "help", "--help", "-h":
		printUsage()
	case "devices":
		cmdDevices()
	case "dump":
		cmdDump(os.Args[2:])
	case "find":
		cmdFind(os.Args[2:])
	case "wait-for":
		cmdWaitFor(os.Args[2:])
	case "assert":
		cmdAssert(os.Args[2:])
	case "tap":
		cmdTap(os.Args[2:])
	case "type":
		cmdType(os.Args[2:])
	case "swipe":
		cmdSwipe(os.Args[2:])
	case "key":
		cmdKey(os.Args[2:])
	case "launch":
		cmdLaunch(os.Args[2:])
	case "open-url":
		cmdOpenURL(os.Args[2:])
	case "screenshot":
		cmdScreenshot(os.Args[2:])
	case "crashes":
		cmdCrashes(os.Args[2:])
	case "mcp":
		cmdMCP()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", sub)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Print(`mobcli — Token-efficient Android (ADB) & iOS Simulator CLI for AI agents

Usage:
  mobcli devices                                  List connected Android devices & booted iOS simulators
  mobcli dump [--serial ID] [--json] [--xml FILE] Dump semantic UI tree with @e1/@e2 refs (85-95% smaller)
  mobcli find <query>                             Filter elements from the last cached dump by text, id, or role
  mobcli wait-for <text | --id ID> [--absent]     Poll Android UI tree until element appears/disappears (--timeout 10)
  mobcli assert <text | --id ID> [--absent]       Assert element presence/absence (exit 0/1; --fresh for live dump)
  mobcli tap <@eN | x y> [--text S | --id ID]     Tap by ref, label, resource-id, or raw coordinates
  mobcli type <text> [--serial ID]                Input text into focused field
  mobcli swipe <up|down|left|right | x1 y1 x2 y2> Swipe direction or coordinates (--duration ms)
  mobcli key <back|home|enter|recents|KEYCODE>    Send Android keyevent
  mobcli launch <pkg|bundle-id> [--ios]           Launch an app on Android or booted iOS Simulator
  mobcli open-url <url> [--ios]                   Open a deep link / URL on Android or booted iOS Simulator
  mobcli screenshot <out.png> [--ios]             Capture Android or iOS Simulator screenshot
  mobcli crashes [--serial ID]                    Extract recent Android FATAL EXCEPTION / ANR crash blocks
  mobcli mcp                                      Run zero-dependency stdio MCP server (13 tools)
`)
}

func cmdMCP() {
	bin, err := os.Executable()
	if err != nil {
		bin = os.Args[0]
	}
	srv := &mcp.Server{
		Version: version,
		Exec:    mcp.DefaultExecutor(bin),
	}
	if err := srv.Serve(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "mobcli mcp error: %v\n", err)
		os.Exit(1)
	}
}

func cmdDevices() {
	fmt.Println("=== Android (adb) ===")
	if out, err := exec.Command("adb", "devices", "-l").CombinedOutput(); err == nil {
		fmt.Print(string(out))
	} else {
		fmt.Println("adb not available")
	}
	fmt.Println("=== iOS Simulators (simctl) ===")
	if out, err := exec.Command("xcrun", "simctl", "list", "devices", "booted").CombinedOutput(); err == nil {
		fmt.Print(string(out))
	} else {
		fmt.Println("xcrun simctl not available")
	}
}

func dumpTreeFromADB(serial string) (uitree.CompactTree, error) {
	if _, err := runADB(serial, "shell", "uiautomator", "dump", "/sdcard/mobcli_dump.xml"); err != nil {
		return uitree.CompactTree{}, fmt.Errorf("uiautomator dump failed: %w", err)
	}
	out, err := runADB(serial, "exec-out", "cat", "/sdcard/mobcli_dump.xml")
	if err != nil {
		return uitree.CompactTree{}, fmt.Errorf("read dump failed: %w", err)
	}
	tree, err := uitree.ParseAndroidXML(out)
	if err != nil {
		return uitree.CompactTree{}, err
	}
	if b, err := json.Marshal(tree); err == nil {
		_ = os.WriteFile(cacheFile(), b, 0o600)
	}
	return tree, nil
}

func cmdDump(args []string) {
	fs := flag.NewFlagSet("dump", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial")
	asJSON := fs.Bool("json", false, "Output JSON")
	fromFile := fs.String("xml", "", "Parse a local uiautomator XML file instead of calling adb")
	_ = fs.Parse(args)

	var tree uitree.CompactTree
	var err error
	if *fromFile != "" {
		b, readErr := os.ReadFile(*fromFile)
		if readErr != nil {
			fmt.Fprintf(os.Stderr, "read xml: %v\n", readErr)
			os.Exit(1)
		}
		tree, err = uitree.ParseAndroidXML(string(b))
		if err == nil {
			if cached, mErr := json.Marshal(tree); mErr == nil {
				_ = os.WriteFile(cacheFile(), cached, 0o600)
			}
		}
	} else {
		tree, err = dumpTreeFromADB(*serial)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	if *asJSON {
		j, _ := tree.RenderJSON()
		fmt.Print(j)
	} else {
		fmt.Print(tree.RenderText())
		fmt.Fprintf(os.Stderr, "-- mobcli: %d elements | %d -> %d bytes (%.1f%% smaller)\n",
			len(tree.Elements), tree.RawBytes, tree.CompactBytes, tree.ReductionPct)
	}
}

func loadCachedTree() uitree.CompactTree {
	b, err := os.ReadFile(cacheFile())
	if err != nil {
		fmt.Fprintln(os.Stderr, "no cached UI tree; run `mobcli dump` first")
		os.Exit(1)
	}
	var tree uitree.CompactTree
	if err := json.Unmarshal(b, &tree); err != nil {
		fmt.Fprintf(os.Stderr, "invalid cached UI tree: %v\n", err)
		os.Exit(1)
	}
	return tree
}

func cmdFind(args []string) {
	fs := flag.NewFlagSet("find", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "Output JSON")
	_ = fs.Parse(args)
	query := strings.Join(fs.Args(), " ")
	tree := loadCachedTree()
	matches := tree.Filter(query)
	if *asJSON {
		b, _ := json.MarshalIndent(matches, "", "  ")
		fmt.Println(string(b))
		return
	}
	if len(matches) == 0 {
		fmt.Fprintf(os.Stderr, "no elements matched %q; available: %s\n", query, tree.SuggestSummary(8))
		os.Exit(1)
	}
	sub := uitree.CompactTree{Elements: matches}
	fmt.Print(sub.RenderText())
}

func formatTarget(text, id string) string {
	if id != "" {
		return fmt.Sprintf("id=%q", id)
	}
	return fmt.Sprintf("text=%q", text)
}

func cmdWaitFor(args []string) {
	fs := flag.NewFlagSet("wait-for", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial")
	byID := fs.String("id", "", "Match element by resource-id")
	absent := fs.Bool("absent", false, "Wait until matching element disappears")
	timeoutSec := fs.Int("timeout", 10, "Timeout in seconds")
	intervalMs := fs.Int("interval", 500, "Polling interval in milliseconds")
	_ = fs.Parse(args)
	text := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if text == "" && *byID == "" {
		fmt.Fprintln(os.Stderr, "usage: mobcli wait-for <text | --id ID> [--absent] [--timeout 10] [--interval 500] [--serial ID]")
		os.Exit(1)
	}
	if *timeoutSec <= 0 {
		*timeoutSec = 10
	}
	if *intervalMs <= 0 {
		*intervalMs = 500
	}

	target := formatTarget(text, *byID)
	deadline := time.Now().Add(time.Duration(*timeoutSec) * time.Second)
	interval := time.Duration(*intervalMs) * time.Millisecond
	var lastTree uitree.CompactTree
	var lastErr error

	for {
		tree, err := dumpTreeFromADB(*serial)
		if err != nil {
			lastErr = err
		} else {
			lastTree = tree
			el, found := tree.Match(text, *byID)
			if *absent {
				if !found {
					fmt.Printf("absent confirmed: %s\n", target)
					return
				}
			} else if found {
				fmt.Printf("found %s: %s (%d, %d) %q\n", target, el.Ref, el.CenterX, el.CenterY, el.Label)
				return
			}
		}

		if time.Now().After(deadline) {
			if lastErr != nil && len(lastTree.Elements) == 0 {
				fmt.Fprintf(os.Stderr, "timeout waiting for %s after %ds: %v\n", target, *timeoutSec, lastErr)
			} else if *absent {
				fmt.Fprintf(os.Stderr, "timeout waiting for %s to disappear after %ds; available: %s\n",
					target, *timeoutSec, lastTree.SuggestSummary(8))
			} else {
				fmt.Fprintf(os.Stderr, "timeout waiting for %s after %ds; available: %s\n",
					target, *timeoutSec, lastTree.SuggestSummary(8))
			}
			os.Exit(1)
		}
		time.Sleep(interval)
	}
}

func cmdAssert(args []string) {
	fs := flag.NewFlagSet("assert", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial")
	byID := fs.String("id", "", "Assert element by resource-id")
	absent := fs.Bool("absent", false, "Assert that element is NOT present")
	fresh := fs.Bool("fresh", false, "Dump a live UI tree via adb instead of reading the cached dump")
	_ = fs.Parse(args)
	text := strings.TrimSpace(strings.Join(fs.Args(), " "))
	if text == "" && *byID == "" {
		fmt.Fprintln(os.Stderr, "usage: mobcli assert <text | --id ID> [--absent] [--fresh] [--serial ID]")
		os.Exit(1)
	}

	var tree uitree.CompactTree
	if *fresh {
		var err error
		tree, err = dumpTreeFromADB(*serial)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%v\n", err)
			os.Exit(1)
		}
	} else {
		tree = loadCachedTree()
	}

	target := formatTarget(text, *byID)
	el, found := tree.Match(text, *byID)
	if *absent {
		if found {
			fmt.Fprintf(os.Stderr, "assert failed: expected %s to be absent, but found %s (%d, %d) %q\n",
				target, el.Ref, el.CenterX, el.CenterY, el.Label)
			os.Exit(1)
		}
		fmt.Printf("assert passed: %s is absent\n", target)
		return
	}
	if !found {
		fmt.Fprintf(os.Stderr, "assert failed: %s not found; available: %s\n", target, tree.SuggestSummary(8))
		os.Exit(1)
	}
	fmt.Printf("assert passed: %s -> %s (%d, %d) %q\n", target, el.Ref, el.CenterX, el.CenterY, el.Label)
}

func cmdTap(args []string) {
	fs := flag.NewFlagSet("tap", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial")
	byText := fs.String("text", "", "Tap element matching label text from last dump")
	byID := fs.String("id", "", "Tap element matching resource-id from last dump")
	_ = fs.Parse(args)
	rest := fs.Args()

	var x, y int
	switch {
	case *byText != "":
		tree := loadCachedTree()
		el, ok := tree.FindByText(*byText)
		if !ok {
			fmt.Fprintf(os.Stderr, "text %q not found in last dump; available: %s\n", *byText, tree.SuggestSummary(8))
			os.Exit(1)
		}
		x, y = el.CenterX, el.CenterY
	case *byID != "":
		tree := loadCachedTree()
		el, ok := tree.FindByID(*byID)
		if !ok {
			fmt.Fprintf(os.Stderr, "id %q not found in last dump; available: %s\n", *byID, tree.SuggestSummary(8))
			os.Exit(1)
		}
		x, y = el.CenterX, el.CenterY
	case len(rest) >= 1 && strings.HasPrefix(rest[0], "@e"):
		tree := loadCachedTree()
		el, ok := tree.FindRef(rest[0])
		if !ok {
			fmt.Fprintf(os.Stderr, "ref %s not found in last dump; available: %s\n", rest[0], tree.SuggestSummary(8))
			os.Exit(1)
		}
		x, y = el.CenterX, el.CenterY
	case len(rest) >= 2:
		x, _ = strconv.Atoi(rest[0])
		y, _ = strconv.Atoi(rest[1])
	default:
		fmt.Fprintln(os.Stderr, "usage: mobcli tap <@eN | x y> [--text S | --id ID]")
		os.Exit(1)
	}

	if out, err := runADB(*serial, "shell", "input", "tap", strconv.Itoa(x), strconv.Itoa(y)); err != nil {
		fmt.Fprintf(os.Stderr, "tap failed: %v %s\n", err, out)
		os.Exit(1)
	}
	fmt.Printf("tapped (%d, %d)\n", x, y)
}

func cmdType(args []string) {
	fs := flag.NewFlagSet("type", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial")
	_ = fs.Parse(args)
	text := strings.Join(fs.Args(), " ")
	escaped := strings.ReplaceAll(text, " ", "%s")
	if out, err := runADB(*serial, "shell", "input", "text", escaped); err != nil {
		fmt.Fprintf(os.Stderr, "type failed: %v %s\n", err, out)
		os.Exit(1)
	}
	fmt.Printf("typed %q\n", text)
}

func cmdSwipe(args []string) {
	fs := flag.NewFlagSet("swipe", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial")
	duration := fs.Int("duration", 300, "Swipe duration in milliseconds")
	_ = fs.Parse(args)
	rest := fs.Args()
	if len(rest) < 1 {
		fmt.Fprintln(os.Stderr, "usage: mobcli swipe <up|down|left|right | x1 y1 x2 y2> [--duration 300]")
		os.Exit(1)
	}

	var x1, y1, x2, y2 int
	if len(rest) == 1 {
		switch strings.ToLower(rest[0]) {
		case "up":
			x1, y1, x2, y2 = 540, 1600, 540, 600
		case "down":
			x1, y1, x2, y2 = 540, 600, 540, 1600
		case "left":
			x1, y1, x2, y2 = 900, 1100, 180, 1100
		case "right":
			x1, y1, x2, y2 = 180, 1100, 900, 1100
		default:
			fmt.Fprintf(os.Stderr, "unknown swipe direction %q (use up|down|left|right or x1 y1 x2 y2)\n", rest[0])
			os.Exit(1)
		}
	} else if len(rest) >= 4 {
		x1, _ = strconv.Atoi(rest[0])
		y1, _ = strconv.Atoi(rest[1])
		x2, _ = strconv.Atoi(rest[2])
		y2, _ = strconv.Atoi(rest[3])
	} else {
		fmt.Fprintln(os.Stderr, "usage: mobcli swipe <up|down|left|right | x1 y1 x2 y2> [--duration 300]")
		os.Exit(1)
	}

	if out, err := runADB(*serial, "shell", "input", "swipe",
		strconv.Itoa(x1), strconv.Itoa(y1), strconv.Itoa(x2), strconv.Itoa(y2), strconv.Itoa(*duration)); err != nil {
		fmt.Fprintf(os.Stderr, "swipe failed: %v %s\n", err, out)
		os.Exit(1)
	}
	fmt.Printf("swiped (%d,%d) -> (%d,%d) in %dms\n", x1, y1, x2, y2, *duration)
}

func cmdKey(args []string) {
	fs := flag.NewFlagSet("key", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial")
	_ = fs.Parse(args)
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: mobcli key <back|home|enter|recents|tab|del|KEYCODE>")
		os.Exit(1)
	}
	alias := map[string]string{
		"back":    "KEYCODE_BACK",
		"home":    "KEYCODE_HOME",
		"enter":   "KEYCODE_ENTER",
		"recents": "KEYCODE_APP_SWITCH",
		"tab":     "KEYCODE_TAB",
		"del":     "KEYCODE_DEL",
	}
	raw := fs.Arg(0)
	code := raw
	if mapped, ok := alias[strings.ToLower(raw)]; ok {
		code = mapped
	}
	if out, err := runADB(*serial, "shell", "input", "keyevent", code); err != nil {
		fmt.Fprintf(os.Stderr, "keyevent failed: %v %s\n", err, out)
		os.Exit(1)
	}
	fmt.Printf("sent key %s\n", code)
}

func cmdLaunch(args []string) {
	fs := flag.NewFlagSet("launch", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial or iOS Simulator UDID (default: booted)")
	ios := fs.Bool("ios", false, "Target iOS Simulator via xcrun simctl")
	_ = fs.Parse(args)
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: mobcli launch <package|bundle-id> [--ios] [--serial ID]")
		os.Exit(1)
	}
	target := fs.Arg(0)
	if *ios {
		sim := *serial
		if sim == "" {
			sim = "booted"
		}
		if out, err := exec.Command("xcrun", "simctl", "launch", sim, target).CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "simctl launch failed: %v %s\n", err, string(out))
			os.Exit(1)
		}
		fmt.Printf("launched iOS app %s on %s\n", target, sim)
		return
	}
	if out, err := runADB(*serial, "shell", "monkey", "-p", target, "-c", "android.intent.category.LAUNCHER", "1"); err != nil {
		fmt.Fprintf(os.Stderr, "launch failed: %v %s\n", err, out)
		os.Exit(1)
	}
	fmt.Printf("launched Android app %s\n", target)
}

func cmdOpenURL(args []string) {
	fs := flag.NewFlagSet("open-url", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial or iOS Simulator UDID (default: booted)")
	ios := fs.Bool("ios", false, "Target iOS Simulator via xcrun simctl")
	_ = fs.Parse(args)
	if fs.NArg() < 1 {
		fmt.Fprintln(os.Stderr, "usage: mobcli open-url <url> [--ios] [--serial ID]")
		os.Exit(1)
	}
	url := fs.Arg(0)
	if *ios {
		sim := *serial
		if sim == "" {
			sim = "booted"
		}
		if out, err := exec.Command("xcrun", "simctl", "openurl", sim, url).CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "simctl openurl failed: %v %s\n", err, string(out))
			os.Exit(1)
		}
		fmt.Printf("opened %s on iOS %s\n", url, sim)
		return
	}
	if out, err := runADB(*serial, "shell", "am", "start", "-a", "android.intent.action.VIEW", "-d", url); err != nil {
		fmt.Fprintf(os.Stderr, "open-url failed: %v %s\n", err, out)
		os.Exit(1)
	}
	fmt.Printf("opened %s on Android\n", url)
}

func cmdScreenshot(args []string) {
	fs := flag.NewFlagSet("screenshot", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial or iOS Simulator UDID (default: booted)")
	ios := fs.Bool("ios", false, "Capture booted iOS Simulator screenshot via xcrun simctl")
	_ = fs.Parse(args)
	outPath := "screen.png"
	if fs.NArg() > 0 {
		outPath = fs.Arg(0)
	}
	if *ios {
		sim := *serial
		if sim == "" {
			sim = "booted"
		}
		if out, err := exec.Command("xcrun", "simctl", "io", sim, "screenshot", outPath).CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "ios screenshot failed: %v %s\n", err, string(out))
			os.Exit(1)
		}
		fmt.Printf("saved iOS screenshot %s\n", outPath)
		return
	}
	cmdArgs := []string{}
	if *serial != "" {
		cmdArgs = append(cmdArgs, "-s", *serial)
	}
	cmdArgs = append(cmdArgs, "exec-out", "screencap", "-p")
	data, err := exec.Command("adb", cmdArgs...).Output()
	if err != nil {
		fmt.Fprintf(os.Stderr, "screenshot failed: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		fmt.Fprintf(os.Stderr, "write %s: %v\n", outPath, err)
		os.Exit(1)
	}
	fmt.Printf("saved %s (%d bytes)\n", outPath, len(data))
}

func cmdCrashes(args []string) {
	fs := flag.NewFlagSet("crashes", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial")
	_ = fs.Parse(args)
	out, err := runADB(*serial, "logcat", "-d", "-b", "crash", "-v", "brief")
	if err != nil {
		fmt.Fprintf(os.Stderr, "logcat failed: %v\n", err)
		os.Exit(1)
	}
	lines := strings.Split(out, "\n")
	if len(lines) > 80 {
		lines = lines[len(lines)-80:]
	}
	fmt.Println(strings.Join(lines, "\n"))
}
