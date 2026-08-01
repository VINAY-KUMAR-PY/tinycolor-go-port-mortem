[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
$repository = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot ".."))
$toolchainImage = "tinycolor-port-mortem-phase3-metrics:local"
$productionImage = "tinycolor-go-port-mortem:metrics"
$mount = "${repository}:/work"

Push-Location $repository
try {
    $reference = & "$PSScriptRoot\prepare-reference.ps1"
    if ($LASTEXITCODE -ne 0) { throw "reference preparation failed" }
    $referenceName = Split-Path -Leaf $reference

    docker build --file differential/Dockerfile --tag $toolchainImage .
    if ($LASTEXITCODE -ne 0) { throw "metrics toolchain image build failed" }
    docker build --tag $productionImage .
    if ($LASTEXITCODE -ne 0) { throw "production image build failed" }
    $imageSize = docker image inspect $productionImage --format '{{.Size}}'
    if ($LASTEXITCODE -ne 0) { throw "production image inspection failed" }

    docker run --rm -v $mount -w /work $toolchainImage go build -trimpath -o bin/tinycolor ./cmd/tinycolor
    if ($LASTEXITCODE -ne 0) { throw "native CLI build failed" }
    docker run --rm -v $mount -w /work $toolchainImage node bench/operational_metrics.cjs --reference "/work/.cache/reference/$referenceName" --target bin/tinycolor --output bench/results/operational.json --image-size-bytes $imageSize
    if ($LASTEXITCODE -ne 0) { throw "operational metrics failed" }

    node scripts/render-benchmark-report.cjs --results bench/results --output BENCHMARKS.md
    if ($LASTEXITCODE -ne 0) { throw "benchmark report generation failed" }
    node scripts/render-evidence-manifest.cjs
    if ($LASTEXITCODE -ne 0) { throw "evidence manifest generation failed" }
} finally {
    Pop-Location
}
