param(
    [Parameter(Mandatory = $true)]
    [string]$IconPath,

    [Parameter(Mandatory = $true)]
    [string]$OutputPath
)

Set-StrictMode -Version Latest
$ErrorActionPreference = "Stop"

Add-Type -AssemblyName System.Drawing

$iconFullPath = (Resolve-Path -LiteralPath $IconPath).Path
$outputDir = Split-Path -Parent $OutputPath
if (-not [string]::IsNullOrWhiteSpace($outputDir)) {
    New-Item -ItemType Directory -Force -Path $outputDir | Out-Null
}

$source = [System.Drawing.Image]::FromFile($iconFullPath)
$targetWidth = 150
$targetHeight = 314
$target = [System.Drawing.Bitmap]::new($targetWidth, $targetHeight, [System.Drawing.Imaging.PixelFormat]::Format24bppRgb)
$graphics = [System.Drawing.Graphics]::FromImage($target)

try {
    $graphics.Clear([System.Drawing.Color]::White)
    $graphics.InterpolationMode = [System.Drawing.Drawing2D.InterpolationMode]::HighQualityBicubic
    $graphics.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::HighQuality
    $graphics.PixelOffsetMode = [System.Drawing.Drawing2D.PixelOffsetMode]::HighQuality

    $maxWidth = 112
    $scale = $maxWidth / [Math]::Max($source.Width, $source.Height)
    $width = [int][Math]::Round($source.Width * $scale)
    $height = [int][Math]::Round($source.Height * $scale)
    $x = [int](($targetWidth - $width) / 2)
    $y = [int](($targetHeight - $height) / 2)
    $graphics.DrawImage($source, $x, $y, $width, $height)

    $target.Save($OutputPath, [System.Drawing.Imaging.ImageFormat]::Bmp)
}
finally {
    $graphics.Dispose()
    $target.Dispose()
    $source.Dispose()
}
