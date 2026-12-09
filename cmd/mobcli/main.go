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

	"github.com/yuga-hashimoto/mobcli/internal/uitree"
)

const version = "0.1.0"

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
	case "tap":
		cmdTap(os.Args[2:])
	case "type":
		cmdType(os.Args[2:])
	case "screenshot":
		cmdScreenshot(os.Args[2:])
	case "crashes":
		cmdCrashes(os.Args[2:])
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", sub)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Print(`mobcli — Token-efficient Android (ADB) & iOS Simulator CLI for AI agents

Usage:
  mobcli devices                        List connected Android devices & booted iOS simulators
  mobcli dump [--serial ID] [--json]    Dump semantic UI tree with @e1/@e2 refs (85-95% smaller than raw XML)
  mobcli tap <@eN | x y> [--serial ID]  Tap an element ref from last dump or raw coordinates
  mobcli type <text> [--serial ID]      Input text into focused field
  mobcli screenshot <out.png>           Capture device screenshot
  mobcli crashes [--serial ID]          Extract recent Android FATAL EXCEPTION / ANR crash blocks
`)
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

func cmdDump(args []string) {
	fs := flag.NewFlagSet("dump", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial")
	asJSON := fs.Bool("json", false, "Output JSON")
	fromFile := fs.String("xml", "", "Parse a local uiautomator XML file instead of calling adb")
	_ = fs.Parse(args)

	var xmlText string
	if *fromFile != "" {
		b, err := os.ReadFile(*fromFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read xml: %v\n", err)
			os.Exit(1)
		}
		xmlText = string(b)
	} else {
		if _, err := runADB(*serial, "shell", "uiautomator", "dump", "/sdcard/mobcli_dump.xml"); err != nil {
			fmt.Fprintf(os.Stderr, "uiautomator dump failed: %v\n", err)
			os.Exit(1)
		}
		out, err := runADB(*serial, "exec-out", "cat", "/sdcard/mobcli_dump.xml")
		if err != nil {
			fmt.Fprintf(os.Stderr, "read dump failed: %v\n", err)
			os.Exit(1)
		}
		xmlText = out
	}

	tree, err := uitree.ParseAndroidXML(xmlText)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	if b, err := json.Marshal(tree); err == nil {
		_ = os.WriteFile(cacheFile(), b, 0o600)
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

func cmdTap(args []string) {
	fs := flag.NewFlagSet("tap", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial")
	_ = fs.Parse(args)
	rest := fs.Args()
	if len(rest) < 1 {
		fmt.Fprintln(os.Stderr, "usage: mobcli tap <@eN | x y>")
		os.Exit(1)
	}

	var x, y int
	if strings.HasPrefix(rest[0], "@e") {
		b, err := os.ReadFile(cacheFile())
		if err != nil {
			fmt.Fprintln(os.Stderr, "no cached UI tree; run `mobcli dump` first")
			os.Exit(1)
		}
		var tree uitree.CompactTree
		_ = json.Unmarshal(b, &tree)
		el, ok := tree.FindRef(rest[0])
		if !ok {
			fmt.Fprintf(os.Stderr, "ref %s not found in last dump\n", rest[0])
			os.Exit(1)
		}
		x, y = el.CenterX, el.CenterY
	} else if len(rest) >= 2 {
		x, _ = strconv.Atoi(rest[0])
		y, _ = strconv.Atoi(rest[1])
	} else {
		fmt.Fprintln(os.Stderr, "usage: mobcli tap <@eN | x y>")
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

func cmdScreenshot(args []string) {
	fs := flag.NewFlagSet("screenshot", flag.ExitOnError)
	serial := fs.String("serial", "", "Android device serial")
	_ = fs.Parse(args)
	outPath := "screen.png"
	if fs.NArg() > 0 {
		outPath = fs.Arg(0)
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
