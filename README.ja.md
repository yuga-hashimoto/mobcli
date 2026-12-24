# mobcli

**AIコーディングエージェントから Android（ADB）実機・エミュレータおよび iOS Simulator を低トークンで操作・検証できる単一GoバイナリCLI**です。

`uiautomator dump` の生XML（数万トークン）から不要なレイアウト階層を削ぎ落とし、`@e1`・`@e2` の参照ID付きセマンティックUIツリーへ85〜95%圧縮します。`mobcli tap`（`@eN` / `--text` / `--id`）・`find`・`wait-for`（`--absent`対応）・`assert`・`type`・`swipe`・`key`・`launch`・`open-url`・`screenshot`（Android / `--ios`）・`crashes` でエージェントが自律的にモバイルQAを実行できます。

## インストールと使い方

```bash
# Homebrew（macOS / Linux）
brew install yuga-hashimoto/tap/mobcli

# または Go
go install github.com/yuga-hashimoto/mobcli/cmd/mobcli@latest

mobcli devices
mobcli dump
mobcli tap --text "Sign In"
mobcli swipe up
mobcli screenshot --ios result.png

# ゼロ依存の stdio MCP サーバーとして登録（Node/Python不要）
claude mcp add mobcli -- mobcli mcp
codex mcp add mobcli mobcli mcp
gemini mcp add mobcli mobcli mcp
```

## 関連OSS

- [qa-skills](https://github.com/yuga-hashimoto/qa-skills) — QA・テスト設計向け Agent Skills 16種（Claude Code Plugin Marketplace 対応）
- [testslim](https://github.com/yuga-hashimoto/testslim) — 冗長なテストログを80〜95%圧縮する単一GoバイナリCLI
- [testlint-ai](https://github.com/yuga-hashimoto/testlint-ai) — AI生成テストの形骸化（テストシアター）を検出するリンター＆GitHub Action

## ライセンス

MIT
