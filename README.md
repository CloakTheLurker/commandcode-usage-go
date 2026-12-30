English | [简体中文](README.zh-CN.md) | [日本語](README.ja.md)

# OpenChamber Command Code Usage

A lightweight OpenChamber extension that displays Command Code usage directly
inside OpenChamber.

## Preview

![Command Code Usage preview](assets/preview.png)

## Features

- Plan and account status
- Monthly usage, total allowance, percentage, remaining allowance, and period end
- 5-hour and weekly usage windows with percentages and reset times
- Billing-period requests, cost, input/output tokens, and success rate
- Manual refresh, one refresh when the panel opens, and refreshes every five minutes while it remains open

## Requirements

- [OpenChamber](https://github.com/openchamber/openchamber) with Extension support
- [Command Code CLI](https://github.com/CommandCodeAI/command-code)
- [`cmduse`](https://github.com/JeffreyJYZ/cmdcode-tools) (official CLI, or the Go shim in [`cmduse/`](cmduse/) for Windows)

### macOS setup

```sh
npm i -g command-code@latest
cmd login
brew install JeffreyJYZ/tap/cmduse
```

Verify the CLI installation:

```sh
cmduse -1 --json
```

### Windows / Go shim setup

The upstream `cmduse` CLI has no Windows binary. This fork includes a small Go
implementation of the extension's one-shot JSON command in [`cmduse/`](cmduse/).
It needs Go 1.22+ instead of Rust/Cargo:

```powershell
npm i -g command-code@latest
cmd login
cd cmduse
.\install.ps1
```

`install.ps1` builds `cmduse.exe` into `%USERPROFILE%\.local\bin`, creates an
extensionless `cmduse` hardlink for `PATH` discovery, and sets the user
environment variable `CMDUSE_PATH`. Restart OpenChamber afterwards. See
[`cmduse/README.md`](cmduse/README.md) for manual setup and details.

## Installation

The repository includes the generated files required by OpenChamber. Git URL
installation does not run `npm install` or build TypeScript for the extension,
so `panel/main.js` and `service/main.js` are committed.

## Install in OpenChamber

1. Open OpenChamber.
2. Go to **Settings → Extensions**.
3. Paste `https://github.com/CloakTheLurker/commandcode-usage-go`.
4. Click **Add**.
5. Approve the local service permission.

On Windows, run the [`cmduse/`](cmduse/) setup above before opening the panel.

## How it works

```text
OpenChamber panel
    ↓
extension local service
    ↓
cmduse -1 --json
```

The panel calls the extension's local service through the OpenChamber host.
The service discovers and runs the local `cmduse` executable, then returns its
parsed JSON response to the panel.

## Privacy / Security

- The extension does not read `~/.commandcode/auth.json`. (The optional Go shim
  in [`cmduse/`](cmduse/) reads the local Command Code credential file to query
  the same usage API; the extension itself does not access it.)
- The extension does not store a Command Code API key.
- Usage data comes only from the local `cmduse -1 --json` command.
- The local service listens only on localhost (`127.0.0.1`).
- The extension does not upload usage data to third-party servers.
- Child-process stdout/stderr is not returned when execution or JSON parsing fails.

## Platform compatibility

Verified:

- macOS Apple Silicon (official `cmduse`)
- Windows with the Go shim in [`cmduse/`](cmduse/)
- OpenChamber 1.24.x

Other platforms may work when `cmduse` is available on `PATH` or configured
through `CMDUSE_PATH`.

## Development

The repository includes TypeScript sources, tests, and the generated files
required by OpenChamber:

```sh
npm install
npm test
npm run build
```

`panel/main.js` is a browser IIFE. `service/main.js` is the Node service
entrypoint required by the OpenChamber local-service contract.
