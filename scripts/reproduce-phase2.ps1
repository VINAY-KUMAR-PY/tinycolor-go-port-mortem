[CmdletBinding()]
param()

$ErrorActionPreference = "Stop"
$repository = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot ".."))
$image = "tinycolor-port-mortem-phase2:local"
$mount = "${repository}:/work"
Push-Location $repository
try {
    node scripts/verify-original-integrity.cjs
    if ($LASTEXITCODE -ne 0) { throw "protected original verification failed" }
    $reference = & "$PSScriptRoot\prepare-reference.ps1"
    if ($LASTEXITCODE -ne 0) { throw "reference preparation failed" }

    docker build --file differential/Dockerfile --tag $image .
    if ($LASTEXITCODE -ne 0) { throw "differential image build failed" }
    docker run --rm -v $mount -w /work $image sh -c 'test -z "$(gofmt -l .)" && go vet ./... && go test ./... && go test -race ./... && mkdir -p bin && go build -trimpath -o bin/tinycolor ./cmd/tinycolor && go build -trimpath -o bin/differential ./cmd/differential'
    if ($LASTEXITCODE -ne 0) { throw "native Go verification failed" }
    docker run --rm -v $mount -w /work -e TINYCOLOR_REFERENCE=/work/.cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js $image node differential/reference_adapter.test.cjs
    if ($LASTEXITCODE -ne 0) { throw "reference adapter test failed" }

    $common = @("--corpus", "differential/corpus/curated.json", "--results", "differential/results", "--max-mismatches", "1", "--timeout", "2s", "--reference", "/work/.cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js", "--target", "bin/tinycolor")
    docker run --rm -v $mount -w /work $image ./bin/differential --seed 20260801 --cases 250000 @common --mode combined --summary-name final-summary --verbose
    if ($LASTEXITCODE -ne 0) { throw "sustained differential run failed" }
    foreach ($seed in 20260802, 20260803, 20260804, 20260805) {
        docker run --rm -v $mount -w /work $image ./bin/differential --seed $seed --cases 50000 @common --mode generated
        if ($LASTEXITCODE -ne 0) { throw "differential seed $seed failed" }
    }

    foreach ($fuzzTarget in "FuzzParseNeverPanics", "FuzzRGBHSLRoundTrip", "FuzzRGBHSVRoundTrip", "FuzzHexRoundTrip", "FuzzAlphaClamped", "FuzzOperationsStayBounded", "FuzzFormatterParses") {
        docker run --rm -v $mount -w /work $image go test ./tinycolor -run '^$' -fuzz "^${fuzzTarget}$" -fuzztime=30s -count=1
        if ($LASTEXITCODE -ne 0) { throw "fuzz target $fuzzTarget failed" }
    }

    docker run --rm -v $mount -w /work $image sh -c 'mkdir -p bench/results/raw && go version > bench/results/raw/go-bench.txt && go test ./bench -run "^$" -bench . -benchmem -count 5 >> bench/results/raw/go-bench.txt && node bench/parse_go_bench.cjs --input bench/results/raw/go-bench.txt --output bench/results/go.json && node bench/reference_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --output bench/results/reference.json && node bench/cli_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --output bench/results/cli-throughput.json'
    if ($LASTEXITCODE -ne 0) { throw "benchmarks failed" }
    node scripts/render-parity-report.cjs --results differential/results --output DIFFERENTIAL_REPORT.md
    if ($LASTEXITCODE -ne 0) { throw "parity report generation failed" }
    node scripts/render-benchmark-report.cjs --results bench/results --output BENCHMARKS.md
    if ($LASTEXITCODE -ne 0) { throw "benchmark report generation failed" }
    node scripts/render-evidence-manifest.cjs --output EVIDENCE_MANIFEST.json
    if ($LASTEXITCODE -ne 0) { throw "evidence manifest generation failed" }
    node scripts/verify-original-integrity.cjs
    if ($LASTEXITCODE -ne 0) { throw "final protected original verification failed" }
} finally {
    Pop-Location
}
