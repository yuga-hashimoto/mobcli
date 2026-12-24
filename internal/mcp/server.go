package mcp

import (
	"bufio"
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type Executor func(args []string) (stdout string, stderr string, err error)

type Server struct {
	Version string
	Exec    Executor
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type ToolDef struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	InputSchema map[string]any `json:"inputSchema"`
}

type callParams struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments"`
}

func DefaultExecutor(binaryPath string) Executor {
	return func(args []string) (string, string, error) {
		cmd := exec.Command(binaryPath, args...)
		var outBuf, errBuf bytes.Buffer
		cmd.Stdout = &outBuf
		cmd.Stderr = &errBuf
		err := cmd.Run()
		return outBuf.String(), errBuf.String(), err
	}
}

func Tools() []ToolDef {
	serialProp := map[string]any{"type": "string", "description": "Optional Android device serial"}
	iosProp := map[string]any{"type": "boolean", "description": "Target booted iOS Simulator instead of Android"}
	return []ToolDef{
		{
			Name:        "mobcli_devices",
			Description: "List connected Android devices (adb) and booted iOS Simulators (xcrun simctl).",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{}},
		},
		{
			Name:        "mobcli_dump",
			Description: "Dump compact semantic Android UI tree with @e1/@e2 refs (85-95% smaller than raw XML).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"serial": serialProp,
					"json":   map[string]any{"type": "boolean", "description": "Return structured JSON"},
				},
			},
		},
		{
			Name:        "mobcli_find",
			Description: "Filter elements from the last cached UI dump by text, resource ID, or role.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"query"},
				"properties": map[string]any{
					"query": map[string]any{"type": "string", "description": "Case-insensitive substring to match"},
				},
			},
		},
		{
			Name:        "mobcli_wait_for",
			Description: "Poll Android UI tree until a target element appears (or disappears when absent=true).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"text":     map[string]any{"type": "string", "description": "Visible label/text to match"},
					"id":       map[string]any{"type": "string", "description": "Resource ID to match"},
					"absent":   map[string]any{"type": "boolean", "description": "Wait until element disappears"},
					"timeout":  map[string]any{"type": "integer", "description": "Timeout in seconds (default 10)"},
					"interval": map[string]any{"type": "integer", "description": "Polling interval in ms (default 500)"},
					"serial":   serialProp,
				},
			},
		},
		{
			Name:        "mobcli_assert",
			Description: "Assert that an element is present (or absent) in the cached or live Android UI tree.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"text":   map[string]any{"type": "string", "description": "Visible label/text to assert"},
					"id":     map[string]any{"type": "string", "description": "Resource ID to assert"},
					"absent": map[string]any{"type": "boolean", "description": "Assert element is NOT present"},
					"fresh":  map[string]any{"type": "boolean", "description": "Dump live UI tree before asserting"},
					"serial": serialProp,
				},
			},
		},
		{
			Name:        "mobcli_tap",
			Description: "Tap an Android UI element by @eN ref, visible text, resource ID, or raw x/y coordinates.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":    map[string]any{"type": "string", "description": "Element ref from mobcli_dump (e.g. @e1)"},
					"text":   map[string]any{"type": "string", "description": "Tap by visible label/text"},
					"id":     map[string]any{"type": "string", "description": "Tap by resource ID"},
					"x":      map[string]any{"type": "integer", "description": "Raw X coordinate"},
					"y":      map[string]any{"type": "integer", "description": "Raw Y coordinate"},
					"serial": serialProp,
				},
			},
		},
		{
			Name:        "mobcli_type",
			Description: "Type text into the currently focused Android input field.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"text"},
				"properties": map[string]any{
					"text":   map[string]any{"type": "string", "description": "Text to enter"},
					"serial": serialProp,
				},
			},
		},
		{
			Name:        "mobcli_swipe",
			Description: "Swipe on Android by direction (up/down/left/right) or explicit coordinates.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"direction": map[string]any{"type": "string", "enum": []string{"up", "down", "left", "right"}},
					"duration":  map[string]any{"type": "integer", "description": "Duration in ms"},
					"serial":    serialProp,
				},
			},
		},
		{
			Name:        "mobcli_key",
			Description: "Send an Android keyevent (back, home, enter, recents, or KEYCODE_*).",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"key"},
				"properties": map[string]any{
					"key":    map[string]any{"type": "string", "description": "Key name or Android keycode"},
					"serial": serialProp,
				},
			},
		},
		{
			Name:        "mobcli_launch",
			Description: "Launch an app by Android package name or iOS bundle ID.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"app"},
				"properties": map[string]any{
					"app":    map[string]any{"type": "string", "description": "Package name or iOS bundle ID"},
					"ios":    iosProp,
					"serial": serialProp,
				},
			},
		},
		{
			Name:        "mobcli_open_url",
			Description: "Open a deep link or URL on Android or booted iOS Simulator.",
			InputSchema: map[string]any{
				"type":     "object",
				"required": []string{"url"},
				"properties": map[string]any{
					"url":    map[string]any{"type": "string", "description": "URL or deep link"},
					"ios":    iosProp,
					"serial": serialProp,
				},
			},
		},
		{
			Name:        "mobcli_screenshot",
			Description: "Capture a PNG screenshot from Android or booted iOS Simulator (returns inline MCP image content block by default).",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"out":    map[string]any{"type": "string", "description": "Optional output PNG file path (uses a temporary file if omitted)"},
					"inline": map[string]any{"type": "boolean", "description": "Return inline base64 PNG image content block (default true)"},
					"ios":    iosProp,
					"serial": serialProp,
				},
			},
		},
		{
			Name:        "mobcli_crashes",
			Description: "Extract recent Android crash logcat blocks.",
			InputSchema: map[string]any{
				"type": "object",
				"properties": map[string]any{
					"serial": serialProp,
				},
			},
		},
	}
}

func strArg(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}

func boolArg(m map[string]any, key string) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return false
	}
	b, _ := v.(bool)
	return b
}

func intArg(m map[string]any, key string) (int, bool) {
	v, ok := m[key]
	if !ok || v == nil {
		return 0, false
	}
	if f, ok := v.(float64); ok {
		return int(f), true
	}
	return 0, false
}

func buildCLIArgs(name string, args map[string]any) ([]string, error) {
	serial := strArg(args, "serial")
	addSerial := func(cmd []string) []string {
		if serial != "" {
			return append(cmd, "--serial", serial)
		}
		return cmd
	}

	switch name {
	case "mobcli_devices":
		return []string{"devices"}, nil
	case "mobcli_dump":
		cmd := addSerial([]string{"dump"})
		if boolArg(args, "json") {
			cmd = append(cmd, "--json")
		}
		return cmd, nil
	case "mobcli_find":
		q := strArg(args, "query")
		if q == "" {
			return nil, fmt.Errorf("missing required argument: query")
		}
		return []string{"find", q}, nil
	case "mobcli_wait_for":
		cmd := addSerial([]string{"wait-for"})
		if id := strArg(args, "id"); id != "" {
			cmd = append(cmd, "--id", id)
		}
		if boolArg(args, "absent") {
			cmd = append(cmd, "--absent")
		}
		if t, ok := intArg(args, "timeout"); ok && t > 0 {
			cmd = append(cmd, "--timeout", strconv.Itoa(t))
		}
		if iv, ok := intArg(args, "interval"); ok && iv > 0 {
			cmd = append(cmd, "--interval", strconv.Itoa(iv))
		}
		if txt := strArg(args, "text"); txt != "" {
			cmd = append(cmd, txt)
		} else if strArg(args, "id") == "" {
			return nil, fmt.Errorf("either text or id is required")
		}
		return cmd, nil
	case "mobcli_assert":
		cmd := addSerial([]string{"assert"})
		if id := strArg(args, "id"); id != "" {
			cmd = append(cmd, "--id", id)
		}
		if boolArg(args, "absent") {
			cmd = append(cmd, "--absent")
		}
		if boolArg(args, "fresh") {
			cmd = append(cmd, "--fresh")
		}
		if txt := strArg(args, "text"); txt != "" {
			cmd = append(cmd, txt)
		} else if strArg(args, "id") == "" {
			return nil, fmt.Errorf("either text or id is required")
		}
		return cmd, nil
	case "mobcli_tap":
		cmd := addSerial([]string{"tap"})
		if txt := strArg(args, "text"); txt != "" {
			return append(cmd, "--text", txt), nil
		}
		if id := strArg(args, "id"); id != "" {
			return append(cmd, "--id", id), nil
		}
		if ref := strArg(args, "ref"); ref != "" {
			return append(cmd, ref), nil
		}
		x, okX := intArg(args, "x")
		y, okY := intArg(args, "y")
		if okX && okY {
			return append(cmd, strconv.Itoa(x), strconv.Itoa(y)), nil
		}
		return nil, fmt.Errorf("provide ref, text, id, or x and y")
	case "mobcli_type":
		txt := strArg(args, "text")
		if txt == "" {
			return nil, fmt.Errorf("missing required argument: text")
		}
		return append(addSerial([]string{"type"}), txt), nil
	case "mobcli_swipe":
		dir := strArg(args, "direction")
		if dir == "" {
			return nil, fmt.Errorf("missing required argument: direction")
		}
		cmd := addSerial([]string{"swipe"})
		if dur, ok := intArg(args, "duration"); ok && dur > 0 {
			cmd = append(cmd, "--duration", strconv.Itoa(dur))
		}
		return append(cmd, dir), nil
	case "mobcli_key":
		k := strArg(args, "key")
		if k == "" {
			return nil, fmt.Errorf("missing required argument: key")
		}
		return append(addSerial([]string{"key"}), k), nil
	case "mobcli_launch":
		app := strArg(args, "app")
		if app == "" {
			return nil, fmt.Errorf("missing required argument: app")
		}
		cmd := addSerial([]string{"launch"})
		if boolArg(args, "ios") {
			cmd = append(cmd, "--ios")
		}
		return append(cmd, app), nil
	case "mobcli_open_url":
		u := strArg(args, "url")
		if u == "" {
			return nil, fmt.Errorf("missing required argument: url")
		}
		cmd := addSerial([]string{"open-url"})
		if boolArg(args, "ios") {
			cmd = append(cmd, "--ios")
		}
		return append(cmd, u), nil
	case "mobcli_screenshot":
		out := strArg(args, "out")
		cmd := addSerial([]string{"screenshot"})
		if boolArg(args, "ios") {
			cmd = append(cmd, "--ios")
		}
		if out != "" {
			cmd = append(cmd, out)
		}
		return cmd, nil
	case "mobcli_crashes":
		return addSerial([]string{"crashes"}), nil
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

func boolArgDefault(m map[string]any, key string, def bool) bool {
	if m == nil {
		return def
	}
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return def
}

func (s *Server) HandleLine(line []byte) ([]byte, bool) {
	var req rpcRequest
	if err := json.Unmarshal(line, &req); err != nil {
		resp := rpcResponse{
			JSONRPC: "2.0",
			ID:      json.RawMessage("null"),
			Error:   &rpcError{Code: -32700, Message: "parse error"},
		}
		b, _ := json.Marshal(resp)
		return b, true
	}

	// JSON-RPC notifications have no id and must not receive a response.
	if len(req.ID) == 0 || string(req.ID) == "null" && strings.HasPrefix(req.Method, "notifications/") {
		return nil, false
	}

	resp := rpcResponse{JSONRPC: "2.0", ID: req.ID}

	switch req.Method {
	case "initialize":
		resp.Result = map[string]any{
			"protocolVersion": "2025-11-25",
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": "mobcli", "version": s.Version},
		}
	case "server/discover":
		resp.Result = map[string]any{
			"protocolVersions": []string{"2026-07-28", "2025-11-25", "2025-03-26", "2024-11-05"},
			"capabilities":     map[string]any{"tools": map[string]any{}},
			"serverInfo":       map[string]any{"name": "mobcli", "version": s.Version},
		}
	case "ping":
		resp.Result = map[string]any{}
	case "tools/list":
		resp.Result = map[string]any{"tools": Tools()}
	case "tools/call":
		var p callParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			resp.Error = &rpcError{Code: -32602, Message: "invalid params"}
			break
		}
		cliArgs, err := buildCLIArgs(p.Name, p.Arguments)
		if err != nil {
			resp.Error = &rpcError{Code: -32602, Message: err.Error()}
			break
		}
		var screenshotPath string
		var cleanupScreenshot bool
		wantInlineImage := false
		if p.Name == "mobcli_screenshot" {
			wantInlineImage = boolArgDefault(p.Arguments, "inline", true)
			screenshotPath = strArg(p.Arguments, "out")
			if screenshotPath == "" {
				f, tmpErr := os.CreateTemp("", "mobcli-mcp-*.png")
				if tmpErr != nil {
					resp.Error = &rpcError{Code: -32603, Message: fmt.Sprintf("create temp screenshot: %v", tmpErr)}
					break
				}
				screenshotPath = f.Name()
				_ = f.Close()
				cleanupScreenshot = true
				cliArgs = append(cliArgs, screenshotPath)
			}
		}

		stdout, stderr, execErr := s.Exec(cliArgs)
		combined := strings.TrimSpace(stdout)
		if sErr := strings.TrimSpace(stderr); sErr != "" {
			if combined != "" {
				combined += "\n" + sErr
			} else {
				combined = sErr
			}
		}
		if combined == "" && execErr != nil {
			combined = execErr.Error()
		}
		if combined == "" {
			combined = "ok"
		}
		content := []map[string]any{
			{"type": "text", "text": combined},
		}
		if p.Name == "mobcli_screenshot" && execErr == nil && wantInlineImage && screenshotPath != "" {
			if imgBytes, readErr := os.ReadFile(screenshotPath); readErr == nil && len(imgBytes) > 0 {
				content = append(content, map[string]any{
					"type":     "image",
					"data":     base64.StdEncoding.EncodeToString(imgBytes),
					"mimeType": "image/png",
				})
			}
		}
		if cleanupScreenshot && screenshotPath != "" {
			_ = os.Remove(screenshotPath)
		}
		resp.Result = map[string]any{
			"content": content,
			"isError": execErr != nil,
		}
	default:
		resp.Error = &rpcError{Code: -32601, Message: fmt.Sprintf("method not found: %s", req.Method)}
	}

	b, _ := json.Marshal(resp)
	return b, true
}

func (s *Server) Serve(r io.Reader, w io.Writer) error {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		if out, ok := s.HandleLine(line); ok {
			if _, err := w.Write(append(out, '\n')); err != nil {
				return err
			}
		}
	}
	return sc.Err()
}
