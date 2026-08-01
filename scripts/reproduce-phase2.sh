#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

node scripts/verify-original-integrity.cjs
reference="$(bash scripts/prepare-reference.sh)"
reference_container="/work/.cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js"
image="tinycolor-port-mortem-phase2:local"
docker build --file differential/Dockerfile --tag "$image" .

docker run --rm -v "$repo_root:/work" -w /work "$image" sh -c 'test -z "$(gofmt -l .)" && go vet ./... && go test ./... && go test -race ./... && mkdir -p bin && go build -trimpath -o bin/tinycolor ./cmd/tinycolor && go build -trimpath -o bin/differential ./cmd/differential'
docker run --rm -v "$repo_root:/work" -w /work -e TINYCOLOR_REFERENCE="$reference_container" "$image" node differential/reference_adapter.test.cjs

docker run --rm -v "$repo_root:/work" -w /work "$image" ./bin/differential --seed 20260801 --cases 250000 --corpus differential/corpus/curated.json --results differential/results --max-mismatches 1 --timeout 2s --reference "$reference_container" --target bin/tinycolor --mode combined --summary-name final-summary --verbose
for seed in 20260802 20260803 20260804 20260805; do
  docker run --rm -v "$repo_root:/work" -w /work "$image" ./bin/differential --seed "$seed" --cases 50000 --corpus differential/corpus/curated.json --results differential/results --max-mismatches 1 --timeout 2s --reference "$reference_container" --target bin/tinycolor --mode generated
done

for fuzz_target in FuzzParseNeverPanics FuzzRGBHSLRoundTrip FuzzRGBHSVRoundTrip FuzzHexRoundTrip FuzzAlphaClamped FuzzOperationsStayBounded FuzzFormatterParses; do
  docker run --rm -v "$repo_root:/work" -w /work "$image" go test ./tinycolor -run '^$' -fuzz "^${fuzz_target}$" -fuzztime=30s -count=1
done

docker run --rm -v "$repo_root:/work" -w /work "$image" sh -c 'mkdir -p bench/results/raw && go version > bench/results/raw/go-bench.txt && go test ./bench -run "^$" -bench . -benchmem -count 5 >> bench/results/raw/go-bench.txt && node bench/parse_go_bench.cjs --input bench/results/raw/go-bench.txt --output bench/results/go.json && node bench/reference_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --output bench/results/reference.json && node bench/cli_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --output bench/results/cli-throughput.json'
node scripts/render-parity-report.cjs --results differential/results --output DIFFERENTIAL_REPORT.md
node scripts/render-benchmark-report.cjs --results bench/results --output BENCHMARKS.md
node scripts/render-evidence-manifest.cjs --output EVIDENCE_MANIFEST.json
node scripts/verify-original-integrity.cjs
