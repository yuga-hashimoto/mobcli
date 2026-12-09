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

# 3. Tap by ref & type text
mobcli tap @e2
mobcli type "qa@example.com"
mobcli tap @e1

# 4. Capture screenshot or inspect recent crashes
mobcli screenshot result.png
mobcli crashes
```

## Bundled Agent Skill

Copy `SKILL.md` into `.claude/skills/mobcli/SKILL.md` (or `.codex/skills/`, `.gemini/skills/`) so your coding agent automatically knows how to drive `mobcli`.

## License

MIT
