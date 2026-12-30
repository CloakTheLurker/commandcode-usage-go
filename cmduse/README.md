# cmduse (Go shim)

A small, dependency-free Go implementation of the single `cmduse` invocation
used by the OpenChamber Command Code Usage extension:

```sh
cmduse -1 --json
```

The official `cmduse` CLI is Rust-based and has no Windows release. This shim
lets the extension work on Windows (and any other platform with Go) without
installing Rust or Cargo.

## What it does

- Reads the Command Code API key from `CMD_API_KEY`, then
  `~/.local/share/opencode/auth.json`, then `~/.commandcode/auth.json`.
- Requests Command Code's `/alpha/billing/subscriptions`,
  `/alpha/billing/credits`, and `/alpha/usage/summary` endpoints.
- Prints the same JSON shape as `cmduse -1 --json` (`plan`, `status`,
  `monthlyCredits`, `monthlyCap`, `periodEnd`, `fiveHour`, `weekly`, `summary`,
  `error`, and the extra period/reset fields).

It covers only the one-shot JSON dashboard; use the official CLI for the full
interactive dashboard and other subcommands.

## Install

Requires Go 1.22+ and a logged-in Command Code CLI (`cmd login`).

From this directory in PowerShell:

```powershell
.\install.ps1
```

The script:

1. Builds `cmduse.exe` into `%USERPROFILE%\.local\bin`.
2. Creates an extensionless `cmduse` hardlink next to it, because the extension
   looks for bare `cmduse` entries in `PATH` (needed for an already-running
   OpenChamber before a restart).
3. Sets the user environment variable `CMDUSE_PATH` to the full `.exe` path.

Restart OpenChamber once so its processes inherit `CMDUSE_PATH`.

## Manual setup

```powershell
$bin = Join-Path $env:USERPROFILE '.local\bin'
New-Item -ItemType Directory -Force -Path $bin | Out-Null
go build -trimpath -ldflags '-s -w' -o (Join-Path $bin 'cmduse.exe') .
New-Item -ItemType HardLink -Path (Join-Path $bin 'cmduse') -Target (Join-Path $bin 'cmduse.exe')
[Environment]::SetEnvironmentVariable('CMDUSE_PATH', (Join-Path $bin 'cmduse.exe'), 'User')
```

Verify:

```powershell
& "$env:USERPROFILE\.local\bin\cmduse.exe" -1 --json
```
