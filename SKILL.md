---
name: mobcli
description: Inspect and automate connected Android devices and iOS Simulators using mobcli's token-efficient semantic UI tree (@e1, @e2 refs), tap/type actions, screenshots, and crash logs.
---
# mobcli Agent Skill

Use `mobcli` whenever testing or debugging a mobile app on a connected device or emulator.

## Core Loop
1. Run `mobcli devices` to verify a connected Android device or booted iOS Simulator.
2. Run `mobcli dump` to get the compact semantic UI tree with `@e1`, `@e2`, ... element references.
3. Act on elements by ref:
   - `mobcli tap @e3`
   - `mobcli type "hello@example.com"`
4. Capture visual proof (`mobcli screenshot after_login.png`) or check crashes (`mobcli crashes`).
