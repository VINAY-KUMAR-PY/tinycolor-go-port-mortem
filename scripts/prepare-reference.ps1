[CmdletBinding()]
param(
    [string]$Manifest,
    [string]$DestinationDirectory
)

$ErrorActionPreference = "Stop"
$repositoryRoot = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot ".."))
if ([string]::IsNullOrWhiteSpace($Manifest)) {
    $Manifest = Join-Path $repositoryRoot "differential\reference_manifest.json"
}
if ([string]::IsNullOrWhiteSpace($DestinationDirectory)) {
    $DestinationDirectory = Join-Path $repositoryRoot ".cache\reference"
}
$manifestPath = [IO.Path]::GetFullPath($Manifest)
$metadata = Get-Content -LiteralPath $manifestPath -Raw | ConvertFrom-Json
$source = [IO.Path]::GetFullPath((Join-Path $repositoryRoot $metadata.localSnapshot))
$destinationDirectoryPath = [IO.Path]::GetFullPath($DestinationDirectory)
$destination = Join-Path $destinationDirectoryPath ("tinycolor-{0}.js" -f $metadata.commit)

function Test-PinnedReference([string]$Path) {
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) {
        return $false
    }
    $file = Get-Item -LiteralPath $Path
    if ($file.Length -ne [long]$metadata.size) {
        return $false
    }
    $hash = (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.ToLowerInvariant()
    return $hash -eq ([string]$metadata.sha256).ToLowerInvariant()
}

New-Item -ItemType Directory -Force -Path $destinationDirectoryPath | Out-Null
if (Test-PinnedReference $destination) {
    Write-Output $destination
    exit 0
}

$temporary = Join-Path $destinationDirectoryPath ("reference-{0}.tmp" -f [Guid]::NewGuid().ToString("N"))
try {
    if (Test-PinnedReference $source) {
        Copy-Item -LiteralPath $source -Destination $temporary
    } else {
        Invoke-WebRequest -Uri $metadata.rawUrl -OutFile $temporary -UseBasicParsing
    }
    if (-not (Test-PinnedReference $temporary)) {
        throw "Pinned TinyColor reference failed SHA-256 or size verification."
    }
    Move-Item -LiteralPath $temporary -Destination $destination -Force
} finally {
    if (Test-Path -LiteralPath $temporary) {
        Remove-Item -LiteralPath $temporary -Force
    }
}

Write-Output $destination
