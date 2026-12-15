---
name: mobcli
description: Inspect and automate connected Android devices and iOS Simulators using mobcli's token-efficient semantic UI tree (@e1, @e2 refs), smart selectors, tap/type/swipe/key/launch/open-url actions, screenshots, and crash logs.
---
# mobcli Agent Skill

Use `mobcli` whenever testing or debugging a mobile app on a connected Android device/emulator or booted iOS Simulator.

## Core Loop
1. Run `mobcli devices` to verify a connected Android device or booted iOS Simulator.
2. Launch an app or deep link:
   - Android: `mobcli launch com.example.app` / `mobcli open-url "myapp://checkout"`
   - iOS Simulator: `mobcli launch --ios com.example.app` / `mobcli open-url --ios "myapp://checkout"`
3. Run `mobcli dump` to get the compact semantic UI tree with `@e1`, `@e2`, ... references (or `mobcli find "Sign in"` to filter cached elements).
4. Act on elements by ref, label, or resource ID:
   - `mobcli tap @e3` or `mobcli tap --text "Sign In"` or `mobcli tap --id btn_login`
   - `mobcli type "hello@example.com"`
   - `mobcli swipe up` / `mobcli key back`
5. Wait & assert deterministically (avoid blind `sleep`):
   - `mobcli wait-for "Dashboard" --timeout 10` or `mobcli wait-for "Loading" --absent`
   - `mobcli assert "Order Confirmed" --fresh`
6. Capture visual proof (`mobcli screenshot after_login.png` or `mobcli screenshot --ios after_login.png`) or inspect crashes (`mobcli crashes`).
