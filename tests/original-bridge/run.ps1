[CmdletBinding()]
param(
    [string]$Original,
    [string]$Deno = 'deno',
    [string]$Go = 'go',
    [string]$Node = 'node'
)

$ErrorActionPreference = 'Stop'
$arguments = @('--deno', $Deno, '--go', $Go, '--node', $Node)
if ($Original) { $arguments += @('--original', $Original) }
& $Node (Join-Path $PSScriptRoot 'runner.cjs') @arguments
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
