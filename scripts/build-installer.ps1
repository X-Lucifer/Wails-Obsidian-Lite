param(
    [switch]$SkipBuild
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

$ScriptRoot = $PSScriptRoot
$RepoRoot = (Resolve-Path -LiteralPath (Join-Path $ScriptRoot "..")).Path
$WailsConfig = Join-Path $RepoRoot "wails.json"
$NsisScript = Join-Path $RepoRoot "installer\Obsidian-Lite.nsi"
$NsisBuildScript = Join-Path $RepoRoot "installer\Generated.Obsidian-Lite.nsi"
$BuildDir = Join-Path $RepoRoot "build\bin"
$AppExe = Join-Path $BuildDir "Obsidian-Lite.exe"
$InstallerPath = Join-Path $RepoRoot "artifacts\installer\Obsidian-Lite-win-x64.exe"
$GoCache = Join-Path $RepoRoot ".cache\go-build"

function Require-Command {
    param([Parameter(Mandatory = $true)][string]$Name)

    $command = Get-Command $Name -ErrorAction SilentlyContinue
    if ($null -eq $command) {
        throw "Required command '$Name' was not found in PATH."
    }

    return $command.Source
}

function Invoke-Checked {
    param(
        [Parameter(Mandatory = $true)][string]$FilePath,
        [Parameter(Mandatory = $true)][string[]]$Arguments
    )

    & $FilePath @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "Command failed with exit code $LASTEXITCODE`: $FilePath $($Arguments -join ' ')"
    }
}

if (-not (Test-Path -LiteralPath $WailsConfig)) {
    throw "Wails configuration not found: $WailsConfig"
}
if (-not (Test-Path -LiteralPath $NsisScript)) {
    throw "NSIS script not found: $NsisScript"
}

$MakeNsis = Require-Command "makensis"

if (-not $SkipBuild) {
    $Wails = Require-Command "wails"
    New-Item -ItemType Directory -Path $GoCache -Force | Out-Null
    $env:GOCACHE = $GoCache
    Write-Host "Building Obsidian-Lite for windows/amd64..."
    Push-Location $RepoRoot
    try {
        Invoke-Checked $Wails @(
            "build",
            "-clean",
            "-platform", "windows/amd64",
            "-o", "Obsidian-Lite.exe",
            "-trimpath"
        )
    }
    finally {
        Pop-Location
    }
}

if (-not (Test-Path -LiteralPath $AppExe)) {
    throw "Wails executable not found: $AppExe"
}

Write-Host "Building NSIS installer..."
Push-Location (Split-Path -Parent $NsisScript)
try {
    $nsisSource = [IO.File]::ReadAllText($NsisScript)
    [IO.File]::WriteAllText($NsisBuildScript, $nsisSource, [Text.UTF8Encoding]::new($true))
    Invoke-Checked $MakeNsis @((Split-Path -Leaf $NsisBuildScript))
}
finally {
    Pop-Location
}

if (-not (Test-Path -LiteralPath $InstallerPath)) {
    throw "NSIS completed, but installer was not found: $InstallerPath"
}

$installer = Get-Item -LiteralPath $InstallerPath
Write-Host "Done: $($installer.FullName) ($([Math]::Round($installer.Length / 1MB, 2)) MB)"
