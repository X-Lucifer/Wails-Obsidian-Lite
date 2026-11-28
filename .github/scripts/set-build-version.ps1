param(
    [Parameter(Mandatory = $true)]
    [ValidatePattern('^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\z')]
    [string]$Version
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$parsedVersion = [version]$Version
if ($parsedVersion.Major -gt 255 -or $parsedVersion.Minor -gt 255 -or $parsedVersion.Build -gt 65535) {
    throw "Version '$Version' exceeds the Windows component limits (255.255.65535)."
}

$resourceDirectory = Join-Path $PSScriptRoot '../../build/windows'
$infoPath = (Resolve-Path -LiteralPath (Join-Path $resourceDirectory 'info.json')).Path
$manifestPath = (Resolve-Path -LiteralPath (Join-Path $resourceDirectory 'wails.exe.manifest')).Path
$info = Get-Content -LiteralPath $infoPath -Encoding UTF8 -Raw | ConvertFrom-Json
$manifest = [System.Xml.XmlDocument]::new()
$manifest.PreserveWhitespace = $true
$manifest.Load($manifestPath)
$identity = $manifest.DocumentElement.SelectSingleNode("*[local-name()='assemblyIdentity']")
if ($null -eq $identity) {
    throw "The Windows manifest is missing assemblyIdentity."
}

$fixedVersion = "$Version.0"
$info.fixed.file_version = $fixedVersion
$info.fixed.product_version = $fixedVersion
foreach ($language in $info.info.PSObject.Properties.Value) {
    $language.FileVersion = $Version
    $language.ProductVersion = $Version
}
$identity.SetAttribute('version', $fixedVersion)

$infoJson = ($info | ConvertTo-Json -Depth 10) + [Environment]::NewLine
[IO.File]::WriteAllText($infoPath, $infoJson)
$manifest.Save($manifestPath)
