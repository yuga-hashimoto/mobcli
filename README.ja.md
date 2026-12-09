# mobcli

**AIコーディングエージェントから Android（ADB）実機・エミュレータおよび iOS Simulator を低トークンで操作・検証できる単一GoバイナリCLI**です。

`uiautomator dump` の生XML（数万トークン）から不要なレイアウト階層を削ぎ落とし、`@e1`・`@e2` の参照ID付きセマンティックUIツリーへ85〜95%圧縮します。`mobcli tap @e1`・`mobcli type`・`mobcli screenshot`・`mobcli crashes` でエージェントが自律的にモバイルQAを実行できます。

## インストールと使い方

```bash
# Homebrew（macOS / Linux）
brew install yuga-hashimoto/tap/mobcli

# または Go
go install github.com/yuga-hashimoto/mobcli/cmd/mobcli@latest
mobcli devices
mobcli dump
mobcli tap @e1
```

## ライセンス

MIT
