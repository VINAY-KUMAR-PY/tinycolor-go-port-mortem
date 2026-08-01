# TinyColor Go Port Mortem

An idiomatic, standard-library-only Go resurrection of [TinyColor](https://github.com/bgrins/TinyColor) for Port Mortem 2026 — Code Resurrection, Track F (JavaScript → Go).

The behavioral reference is TinyColor commit `b49018c9f2dbca313d80d7a4dad25e26143cfe01`. The permitted `tinycolor.js` is pinned by immutable URL, byte size, and SHA-256 in [differential/reference_manifest.json](differential/reference_manifest.json); both the runner and JavaScript adapter reject any other bytes.

## Status

Phase 2 differential parity verification is complete within the documented scope. Five deterministic final runs completed **454,651 requests** with zero mismatches, timeouts, crashes, or malformed responses. The principal run used seed `20260801`, the complete 4,651-case curated expansion, and 250,000 generated requests; four additional seeds contributed 50,000 requests each. This is strong reproducible evidence, not a proof for every possible input.

The protected original Deno suite was re-run under Deno 1.46.3: **45 passed, 0 failed, 1 ignored**. The original 29-file fingerprint and all five original test hashes matched before and after. The upstream full build remains independently blocked by the already-recorded mutable remote dependency/lock integrity failure; neither the original lockfile nor tests were changed.

Evidence and interpretation:

- [DIFFERENTIAL_REPORT.md](DIFFERENTIAL_REPORT.md) and machine-readable [differential/results](differential/results)
- [PARITY_SCOPE.md](PARITY_SCOPE.md) for exact comparison rules and exclusions
- [differential/FIXED_MISMATCHES.md](differential/FIXED_MISMATCHES.md) for defects genuinely found and fixed
- [FUZZ_REPORT.md](FUZZ_REPORT.md) for 25,586,709 native fuzz executions across all seven targets
- [BENCHMARKS.md](BENCHMARKS.md) and [bench/results](bench/results) for informational performance evidence
- [ORIGINAL_BASELINE.md](ORIGINAL_BASELINE.md) and [ORIGINAL_TEST_HASHES.sha256](ORIGINAL_TEST_HASHES.sha256) for protected-source evidence

## Implemented behavior

- 3/4/6/8-digit hex, RGB(A), percentage RGB(A), HSL(A), HSV(A), all pinned CSS names/aliases, and `transparent`
- permissive functional separators, input clipping, alpha normalization, detected-format tracking, and invalid-black values
- RGB, percentage RGB, HSL, HSV, compressed/uncompressed hex, names, default/explicit strings, brightness, luminance, and dark/light output
- lighten, brighten, darken, saturate, desaturate, greyscale, spin, repeated transform sequences, and mix
- readability, `isReadable`, `mostReadable`, complement, analogous, monochromatic, split-complement, triad, tetrad, and Go polyad
- legacy Microsoft filters, including the constructor-only `gradientType` behavior
- a persistent native JSON Lines adapter and a deterministic differential runner with classification, reproduction, minimization, compact summaries, and ignored raw mismatch evidence

## Requirements and commands

The production Go package and CLI require Go 1.26 or newer and do not embed, import, or execute JavaScript. Differential verification additionally requires Node.js 24 and the pinned reference; the reproducible container combines Go 1.26.5 and Node.js 24.17.0.

```sh
make verify
make prepare-reference
make reference-test
make differential-smoke
make verify-all
```

Long-running evidence commands:

```sh
make differential-final
make differential-multiseed
make fuzz-long
make benchmark
make parity-report
```

The complete containerized sequence is available as `scripts/reproduce-phase2.sh` and `scripts/reproduce-phase2.ps1`. Windows verification uses Docker automatically when Application Control prevents execution of unsigned Go compiler helpers; security controls do not need to be disabled.

## Package usage

```go
package main

import (
	"fmt"

	"github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/tinycolor"
)

func main() {
	red := tinycolor.Parse("hsl(0, 100%, 50%)")
	blue := red.Spin(240)
	fmt.Println(red.HexString(), blue.RGBString())
}
```

`Color` has value semantics: transformations return a new value. `Parse` mirrors TinyColor by returning an invalid black value for malformed input; `ParseStrict` additionally returns `ErrInvalidInput` for Go callers that prefer explicit validation.

## Native JSONL CLI

Build and stream one request per line:

```sh
go build -trimpath -o bin/tinycolor ./cmd/tinycolor
printf '%s\n' '{"op":"inspect","input":"#ff000080","format":"hex8"}' | ./bin/tinycolor
```

Supported `op` values are `inspect`, `lighten`, `brighten`, `darken`, `saturate`, `desaturate`, `greyscale`, `spin`, `mix`, `readability`, `isReadable`, `mostReadable`, `filter`, `complement`, `analogous`, `monochromatic`, `splitComplement`, `triad`, `tetrad`, and `polyad`.

Common fields include `input`, `other`, `amount`, `repeat`, `format`, `gradientType`, `level`, `size`, `results`, `slices`, `colors`, and `includeFallbackColors`. Successful color operations return a stable inspection object; palette operations return `{"colors":[...]}`. Request errors return `{"error":{"code":"...","message":"..."}}` without terminating later lines.

## Differential runner

After preparing the reference and building both Go commands:

```sh
./bin/differential \
  --seed 20260801 \
  --cases 250000 \
  --corpus differential/corpus/curated.json \
  --results differential/results \
  --max-mismatches 1 \
  --timeout 2s \
  --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js \
  --target bin/tinycolor \
  --mode combined \
  --summary-name final-summary
```

The committed corpus expands 149 exported CSS names in three case forms, exhausts all 4,096 three-digit hex values, and adds reviewed parsing, alpha, malformed, formatting, operation, filter, readability, and palette boundaries. Generated requests use a repository-defined SplitMix64 stream so a seed is stable across Go versions and platforms.

## Intentional API differences

- JavaScript transformations mutate a TinyColor instance; Go transformations return independent values.
- JavaScript object-input constructors are represented by typed Go constructors rather than dynamic maps.
- `ParseStrict` is a Go-specific error-returning convenience.
- The pinned public JavaScript prototype disables generic `polyad`; only its public triad/tetrad equivalents can be differentially compared. Other Go polyad sizes remain a Go extension.
- Browser/global packaging, plugin hooks, DOM behavior, and object identity are outside the native library contract.

## Attribution, license, and AI assistance

The original TinyColor project is by Brian Grinstead and contributors and is MIT licensed. This port retains the MIT license in [LICENSE](LICENSE).

OpenAI Codex assisted with source analysis, implementation, tests, differential tooling, and documentation. Reproducible commands and machine-readable evidence—not AI assistance—support the parity claims above.
