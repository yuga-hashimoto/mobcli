package mcp

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestMCPStdioLifecycleAndToolCalls(t *testing.T) {
	var recorded [][]string
	srv := &Server{
		Version: "0.3.0",
		Exec: func(args []string) (string, string, error) {
			recorded = append(recorded, args)
			if len(args) > 0 && args[0] == "assert" {
				return "", "assert failed: text=\"Missing\" not found", errors.New("exit status 1")
			}
			return "@e1 Button #btn_login \"Sign In\" [tap] (540,1270)\n", "", nil
		},
	}

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"server/discover"}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"mobcli_dump","arguments":{"serial":"emulator-5554","json":true}}}`,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"mobcli_assert","arguments":{"text":"Missing","fresh":true}}}`,
		`{"jsonrpc":"2.0","id":6,"method":"ping"}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := srv.Serve(strings.NewReader(input), &out); err != nil {
		t.Fatalf("serve error: %v", err)
	}

	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 6 {
		t.Fatalf("expected 6 responses (notification skipped), got %d:\n%s", len(lines), out.String())
	}

	// Verify initialize
	var initResp map[string]any
	_ = json.Unmarshal([]byte(lines[0]), &initResp)
	res := initResp["result"].(map[string]any)
	info := res["serverInfo"].(map[string]any)
	if info["name"] != "mobcli" || info["version"] != "0.3.0" {
		t.Fatalf("unexpected serverInfo: %+v", info)
	}

	// Verify server/discover includes 2026-07-28
	if !strings.Contains(lines[1], "2026-07-28") {
		t.Fatalf("expected 2026-07-28 in server/discover response: %s", lines[1])
	}

	// Verify tools/list returns 13 tools
	var listResp map[string]any
	_ = json.Unmarshal([]byte(lines[2]), &listResp)
	tools := listResp["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 13 {
		t.Fatalf("expected 13 tools, got %d", len(tools))
	}

	// Verify mobcli_dump CLI args and success result
	wantDump := []string{"dump", "--serial", "emulator-5554", "--json"}
	if !reflect.DeepEqual(recorded[0], wantDump) {
		t.Fatalf("dump args mismatch: got %v want %v", recorded[0], wantDump)
	}
	if !strings.Contains(lines[3], `"isError":false`) || !strings.Contains(lines[3], "@e1 Button") {
		t.Fatalf("unexpected dump response: %s", lines[3])
	}

	// Verify mobcli_assert propagates isError:true with stderr message
	wantAssert := []string{"assert", "--fresh", "Missing"}
	if !reflect.DeepEqual(recorded[1], wantAssert) {
		t.Fatalf("assert args mismatch: got %v want %v", recorded[1], wantAssert)
	}
	if !strings.Contains(lines[4], `"isError":true`) || !strings.Contains(lines[4], "assert failed") {
		t.Fatalf("unexpected assert response: %s", lines[4])
	}
}

func TestMCPScreenshotInlineImage(t *testing.T) {
	pngBytes := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x01}
	var capturedPath string
	srv := &Server{
		Version: "0.4.0",
		Exec: func(args []string) (string, string, error) {
			capturedPath = args[len(args)-1]
			if err := os.WriteFile(capturedPath, pngBytes, 0o600); err != nil {
				return "", "", err
			}
			return "Saved screenshot to " + capturedPath, "", nil
		},
	}

	req := `{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"mobcli_screenshot","arguments":{"ios":true}}}`
	out, ok := srv.HandleLine([]byte(req))
	if !ok {
		t.Fatalf("expected response")
	}

	var resp map[string]any
	if err := json.Unmarshal(out, &resp); err != nil {
		t.Fatalf("invalid json: %v", err)
	}
	result := resp["result"].(map[string]any)
	if result["isError"].(bool) {
		t.Fatalf("expected isError=false: %s", out)
	}
	content := result["content"].([]any)
	if len(content) != 2 {
		t.Fatalf("expected 2 content blocks (text + image), got %d: %s", len(content), out)
	}
	imgBlock := content[1].(map[string]any)
	if imgBlock["type"] != "image" || imgBlock["mimeType"] != "image/png" {
		t.Fatalf("unexpected image block: %+v", imgBlock)
	}
	wantB64 := base64.StdEncoding.EncodeToString(pngBytes)
	if imgBlock["data"] != wantB64 {
		t.Fatalf("base64 mismatch: got %v want %s", imgBlock["data"], wantB64)
	}
	if _, err := os.Stat(capturedPath); !os.IsNotExist(err) {
		t.Fatalf("expected temp screenshot file to be cleaned up, still exists: %s", capturedPath)
	}
}
