# mobcli

[![CI](https://github.com/yuga-hashimoto/mobcli/actions/workflows/ci.yml/badge.svg)](https://github.com/yuga-hashimoto/mobcli/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**Give AI coding agents eyes and hands on Android (ADB) and iOS Simulator.**

Raw Android `uiautomator dump` XML files routinely exceed 40–120 KB (10,000+ tokens) of nested `FrameLayout` noise. `mobcli` compacts the UI hierarchy into a **token-efficient semantic element list with stable `@e1`, `@e2` refs**—cutting payload size by 85–95%—so **Claude Code**, **Codex**, **Cursor**, and **Gemini CLI** can inspect, tap, type, screenshot, and read crash logs in one command.

[日本語版 README](README.ja.md)

## Quickstart

### Prebuilt Binaries (macOS / Linux / Windows)

Download the latest binary archive from [GitHub Releases](https://github.com/yuga-hashimoto/mobcli/releases/latest) (includes `darwin`, `linux`, and `windows` for `amd64` and `arm64` plus `checksums.txt`).

```bash
# Install via Homebrew (macOS / Linux)
brew install yuga-hashimoto/tap/mobcli

# Or install via Go
go install github.com/yuga-hashimoto/mobcli/cmd/mobcli@latest

# 1. Check connected devices / simulators
mobcli devices

# 2. Dump compact semantic UI tree
mobcli dump
# @e1 Button #btn_login "Sign In" [tap] (540,1270)
# @e2 EditText #input_email "Email address" [tap] (540,860)

# 3. Tap by ref, label, or resource ID, type text, swipe & navigate
mobcli tap @e2
mobcli type "qa@example.com"
mobcli tap --text "Sign In"
mobcli swipe up
mobcli key back

# 4. Launch apps / deep links & capture screenshots (Android or iOS Simulator)
mobcli launch com.example.app
mobcli open-url --ios "myapp://checkout"
mobcli screenshot result.png
mobcli screenshot --ios ios_result.png
mobcli crashes
```

## Commands

| Command | Description |
| :--- | :--- |
| `mobcli devices` | List connected Android devices (`adb`) and booted iOS Simulators (`xcrun simctl`) |
| `mobcli dump [--json] [--xml FILE]` | Dump compact semantic UI tree with `@e1`/`@e2` refs (85–95% smaller than raw XML) |
| `mobcli find <query>` | Filter elements from the last cached dump by text, resource ID, or role |
| `mobcli wait-for <text> [--id ID] [--absent] [--timeout 10]` | Poll UI tree until an element appears (or disappears with `--absent`) and cache refs |
| `mobcli assert <text> [--id ID] [--absent] [--fresh]` | Deterministic pass/fail UI state check (exit 0/1) with visible element hints on failure |
| `mobcli tap <@eN \| x y> [--text S \| --id ID]` | Tap by ref, label, resource ID, or coordinates (prints available refs on miss) |
| `mobcli type <text>` | Input text into the focused Android field |
| `mobcli swipe <up\|down\|left\|right \| x1 y1 x2 y2>` | Perform directional or coordinate swipe (`--duration ms`) |
| `mobcli key <back\|home\|enter\|recents\|KEYCODE>` | Send Android keyevent |
| `mobcli launch <pkg\|bundle-id> [--ios]` | Launch an app on Android or booted iOS Simulator |
| `mobcli open-url <url> [--ios]` | Open a deep link / URL on Android or booted iOS Simulator |
| `mobcli screenshot <out.png> [--ios]` | Capture Android or iOS Simulator screenshot |
| `mobcli crashes` | Extract recent Android crash logcat blocks |
| `mobcli mcp` | Run as a zero-dependency stdio MCP server (13 tools; works with Claude Code, Codex, Cursor, Gemini CLI) |

## Run as a Zero-Dependency MCP Server (`mobcli mcp`)

Unlike Node/Python mobile MCP servers, `mobcli mcp` runs directly from the single Go binary over stdio JSON-RPC 2.0 (supporting both classic `initialize` and stateless `2026-07-28` `server/discover`, plus inline base64 PNG `image` content blocks in `mobcli_screenshot` so vision-capable agents see the screen in one tool call):

```bash
# Claude Code
claude mcp add mobcli -- mobcli mcp

# Codex CLI
codex mcp add mobcli mobcli mcp

# Gemini CLI
gemini mcp add mobcli mobcli mcp
```

## Bundled Agent Skill

Copy `SKILL.md` into `.claude/skills/mobcli/SKILL.md` (or `.codex/skills/`, `.gemini/skills/`) so your coding agent automatically knows how to drive `mobcli`.

## Related QA & AI-Agent OSS

- [qa-skills](https://github.com/yuga-hashimoto/qa-skills) — 16 QA & test-engineering Agent Skills (with Claude Code Plugin Marketplace support)
- [testslim](https://github.com/yuga-hashimoto/testslim) — Compress verbose Go, Jest, Vitest, Pytest, Cargo, Playwright, Gradle & JUnit test logs by 80–95%
- [testlint-ai](https://github.com/yuga-hashimoto/testlint-ai) — Zero-dependency linter & GitHub Action catching AI-generated test theater

## License

MIT
