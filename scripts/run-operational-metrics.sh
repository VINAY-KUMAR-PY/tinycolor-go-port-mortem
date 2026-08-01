#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

reference="$(bash scripts/prepare-reference.sh)"
toolchain_image="tinycolor-port-mortem-phase3-metrics:local"
production_image="tinycolor-go-port-mortem:metrics"

docker build --file differential/Dockerfile --tag "$toolchain_image" .
docker build --tag "$production_image" .
image_size="$(docker image inspect "$production_image" --format '{{.Size}}')"
docker run --rm -v "$repo_root:/work" -w /work "$toolchain_image" go build -trimpath -o bin/tinycolor ./cmd/tinycolor
docker run --rm -v "$repo_root:/work" -w /work "$toolchain_image" node bench/operational_metrics.cjs \
  --reference /work/.cache/reference/"$(basename "$reference")" \
  --target bin/tinycolor \
  --output bench/results/operational.json \
  --image-size-bytes "$image_size"
node scripts/render-benchmark-report.cjs --results bench/results --output BENCHMARKS.md
node scripts/render-evidence-manifest.cjs
