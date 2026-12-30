[CmdletBinding()]
param(
    [switch]$SkipBuild
)

$ErrorActionPreference = 'Stop'

$sourceDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$localDir = Join-Path $env:USERPROFILE '.local'
$binDir = Join-Path $localDir 'bin'
New-Item -ItemType Directory -Force -Path $binDir | Out-Null
$exePath = Join-Path $binDir 'cmduse.exe'

if (-not $SkipBuild) {
    if (-not (Get-Command go -ErrorAction SilentlyContinue)) {
        throw 'Go is required to build cmduse. Install Go 1.22+ or pass -SkipBuild with an existing cmduse.exe.'
    }
    Push-Location $sourceDir
    try {
        go build -trimpath -ldflags '-s -w' -o $exePath .
    } finally {
        Pop-Location
    }
}

if (-not (Test-Path -LiteralPath $exePath)) {
    throw "cmduse.exe not found at $exePath. Run without -SkipBuild first."
}

$linkPath = Join-Path $binDir 'cmduse'
if (Test-Path -LiteralPath $linkPath) {
    Remove-Item -LiteralPath $linkPath -Force
}
try {
    New-Item -ItemType HardLink -Path $linkPath -Target $exePath | Out-Null
} catch {
    Copy-Item -LiteralPath $exePath -Destination $linkPath -Force
}

[Environment]::SetEnvironmentVariable('CMDUSE_PATH', $exePath, 'User')

Write-Host "Installed:            $exePath"
Write-Host "PATH fallback link:   $linkPath"
Write-Host "User CMDUSE_PATH set: $exePath"
Write-Host 'Restart OpenChamber to pick up CMDUSE_PATH.'
