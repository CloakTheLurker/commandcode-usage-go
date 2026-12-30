[English](README.md) | [简体中文](README.zh-CN.md) | 日本語

# OpenChamber Command Code Usage

OpenChamber の中で Command Code の使用量を直接確認できる、軽量な拡張機能です。

## プレビュー

![Command Code Usage preview](assets/preview.png)

## 機能

- プランとアカウントの状態を表示
- 月間の使用額、総額、割合、残りの額、請求期間の終了日を表示
- 5 時間枠と週間枠の使用量、割合、リセット時刻を表示
- 現在の請求期間のリクエスト数、料金、入出力 token 数、成功率を表示
- 手動更新に対応。パネルを開いたときに 1 回更新し、開いている間は 5 分ごとに更新

## 必要条件

- Extension に対応した [OpenChamber](https://github.com/openchamber/openchamber)
- [Command Code CLI](https://github.com/CommandCodeAI/command-code)
- [`cmduse`](https://github.com/JeffreyJYZ/cmdcode-tools)（公式 CLI、または Windows 向けの [`cmduse/`](cmduse/) にある Go シム）

### macOS のセットアップ

```sh
npm i -g command-code@latest
cmd login
brew install JeffreyJYZ/tap/cmduse
```

CLI が利用できることを確認します。

```sh
cmduse -1 --json
```

### Windows / Go シムのセットアップ

上流の `cmduse` CLI には Windows 用のバイナリがありません。この fork には、
拡張機能が使うワンショット JSON コマンドの小さな Go 実装が
[`cmduse/`](cmduse/) に含まれています。Rust/Cargo の代わりに Go 1.22+ が必要です。

```powershell
npm i -g command-code@latest
cmd login
cd cmduse
.\install.ps1
```

`install.ps1` は `cmduse.exe` を `%USERPROFILE%\.local\bin` にビルドし、`PATH`
検出用の拡張子なし `cmduse` ハードリンクを作成し、ユーザー環境変数
`CMDUSE_PATH` を設定します。その後 OpenChamber を再起動してください。手動
セットアップと詳細は [`cmduse/README.md`](cmduse/README.md) を参照してください。

## インストール

OpenChamber の実行に必要なビルド済みファイルはリポジトリに含まれています。
Git URL からインストールする場合、OpenChamber は拡張機能のために
`npm install` や TypeScript のビルドを実行しません。そのため、
`panel/main.js` と `service/main.js` をコミットしています。

## OpenChamber へのインストール

1. OpenChamber を開きます。
2. **Settings → Extensions** に移動します。
3. `https://github.com/CloakTheLurker/commandcode-usage-go` を貼り付けます。
4. **Add** をクリックします。
5. local service の権限を承認します。

Windows では、パネルを開く前に上記の [`cmduse/`](cmduse/) セットアップを
実行してください。

## 仕組み

```text
OpenChamber panel
    ↓
拡張機能の local service
    ↓
cmduse -1 --json
```

パネルは OpenChamber host を通じて拡張機能の local service を呼び出します。
サービスはローカルの `cmduse` 実行ファイルを探して実行し、解析した JSON を
パネルに返します。

## プライバシー / セキュリティ

- 拡張機能は `~/.commandcode/auth.json` を読み取りません。（[`cmduse/`](cmduse/)
  のオプションの Go シムは同じ usage API を照会するためローカルの Command Code
  認証ファイルを読み取りますが、拡張機能自体はアクセスしません。）
- Command Code API key を保存しません。
- usage データはローカルの `cmduse -1 --json` コマンドからのみ取得します。
- local service は localhost（`127.0.0.1`）だけで待ち受けます。
- usage データを第三者のサーバーへアップロードしません。
- 実行または JSON 解析に失敗した場合、子プロセスの stdout/stderr は返しません。

## 対応プラットフォーム

検証済み：

- macOS Apple Silicon（公式 `cmduse`）
- Windows（[`cmduse/`](cmduse/) の Go シムを使用）
- OpenChamber 1.24.x

その他のプラットフォームは、`cmduse` が `PATH` にあるか `CMDUSE_PATH` で設定されて
いれば動作する可能性があります。

## 開発

リポジトリには TypeScript のソース、テスト、OpenChamber に必要なビルド済みファイルが
含まれています。

```sh
npm install
npm test
npm run build
```

`panel/main.js` はブラウザ用の IIFE です。`service/main.js` は OpenChamber の
local-service contract が要求する Node service のエントリーポイントです。
