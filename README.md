# TinyColor Go Port Mortem

**Judge evaluation ref:** evaluate the annotated tag `port-mortem-final`. It is moved only after the full release gate passes; `port-mortem-final-pre-remediation` is the preserved historical snapshot.

## 1. Project overview

This repository ports [TinyColor](https://github.com/bgrins/TinyColor) from JavaScript to native Go for Port Mortem 2026, Track F (JavaScript -> Go). The behavioral reference is upstream commit `b49018c9f2dbca313d80d7a4dad25e26143cfe01`.

The port implements TinyColor parsing, conversion, formatting, modification, mixing, readability, palettes, named colors, and legacy filters as a standard-library-only Go package plus a streaming JSON Lines CLI. The production package and CLI contain no JavaScript runtime, wrapper, proxy, cgo, or `unsafe` code.

Verified evidence: the unchanged original assertions execute through the native Go CLI with **45 passed, 0 failed, 1 ignored**; eight committed differential runs record **559,306 requests**, the deep and regression-fragile campaigns bring that subtotal to **768,055**, and the fresh 565,536-request bug hunt brings the grand total to **1,333,591**, all with **0 unexpected mismatches, 0 crashes, 0 timeouts**; native fuzzing records **25,586,709 executions, 0 failures**. Performance evidence includes in-process benchmarks, persistent throughput, startup latency, request-latency percentiles, RSS, binary size, and Docker image size.

```sh
go build -trimpath -o bin/tinycolor ./cmd/tinycolor   # one-command build
make verify                                           # one-command verification
```

## 2. Verified results

| Check | Recorded result | Evidence |
|---|---:|---|
| Protected upstream tests | 45 passed, 0 failed, 1 ignored | [ORIGINAL_BASELINE.md](ORIGINAL_BASELINE.md) |
| Unchanged assertions through native Go | 45 passed, 0 failed, 1 ignored; 3,786 native CLI calls in the recorded remediation run | [tests/original-bridge](tests/original-bridge) |
| Protected snapshot integrity | 29 files and all 5 test hashes matched | [ORIGINAL_TEST_HASHES.sha256](ORIGINAL_TEST_HASHES.sha256) |
| Deterministic differential runs | 559,306 requests across eight committed runs; 768,055 with deep and regression-fragile campaigns; 1,333,591 including the fresh bug hunt; 0 unexpected mismatches | [DIFFERENTIAL_REPORT.md](DIFFERENTIAL_REPORT.md) |
| Native Go fuzzing | 25,586,709 executions; 0 failures | [FUZZ_REPORT.md](FUZZ_REPORT.md) |
| Go package coverage | 92.4% for `tinycolor`; 91.7% for `cmd/tinycolor`; 96.0% for `cmd/differential`; 83.2% for `internal/differential`; 87.6% repository-wide | [FINAL_AUDIT.md](FINAL_AUDIT.md) |
| Benchmarks | reproducible raw summaries and operational metrics | [BENCHMARKS.md](BENCHMARKS.md) |

Five real Go parity defects found by differential and unchanged-suite testing were fixed and retained as regressions. “Zero unexpected mismatches” applies only to the documented tested scope and is not a universal equivalence claim.

## 3. Quick start

Go 1.22 or newer is supported. The minimum was verified with Go 1.22.12; CI also tests the current project lane, Go 1.26.x. Node.js and Deno are test-only dependencies for differential and unchanged-suite testing.

```sh
go mod download
go test ./...
go build -trimpath -o bin/tinycolor ./cmd/tinycolor
printf '%s\n' '{"op":"inspect","input":"rebeccapurple"}' | ./bin/tinycolor
```

On Windows, use `powershell -NoProfile -ExecutionPolicy Bypass -File scripts/verify.ps1`. It automatically selects the documented official-Go-container fallback if Windows Application Control blocks unsigned compiler-generated test executables.

## 4. Native Go library usage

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

`Color` uses value semantics: transformations return a new value. `Parse` preserves TinyColor's invalid-black behavior; `ParseStrict` additionally returns `ErrInvalidInput` for callers that require explicit validation.

## 5. JSONL CLI

The native CLI reads one JSON object per line and writes one JSON response per line. It stays alive after per-request errors and limits input lines to 1 MiB.

Upstream TinyColor is a library and exposes no CLI, so there is no original flag, exit-code, or stdout/stderr contract to reproduce. For Track F's CLI-surface requirement, this port uses JSON Lines as the most faithful practical command boundary for a library port. The differential harness and the unchanged-suite bridge under `tests/original-bridge` exercise upstream behavior through this interface and verify its responses and errors.

```sh
printf '%s\n' \
  '{"op":"inspect","input":"#ff000080","format":"hex8"}' \
  '{"op":"mix","input":"red","other":"blue","amount":50}' \
  | ./bin/tinycolor
```

Supported operations are `inspect`, `setAlpha`, `equals`, `lighten`, `brighten`, `darken`, `saturate`, `desaturate`, `greyscale`, `spin`, `mix`, `readability`, `isReadable`, `mostReadable`, `filter`, `complement`, `analogous`, `monochromatic`, `splitComplement`, `triad`, `tetrad`, and `polyad`. JSONL stdin remains the normal streaming interface; `--request JSON` is a native single-request mode for synchronous test adapters.

Use `tinycolor --help` for the operation list, schema pointer, and exit-code summary; `tinycolor --version` prints the canonical submission version. Exit code `0` means normal completion (including per-request errors returned as JSON), `1` means a fatal stdin-read or stdout-write failure, and `2` means invalid command-line arguments. Per-request `invalid_json`, `empty_request`, and `invalid_request` responses do not terminate the stream or change its process exit code.

## 6. Test and verification

```sh
make verify
go test -race ./...
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out
node scripts/verify-evidence-manifest.cjs
make original-bridge
```

CI repeats formatting, vet, unit, race, coverage, build, smoke, safety, reference, and differential checks. Independent jobs cover Go 1.22.x/1.26.x compatibility, the unchanged original-suite bridge, and production Docker build/smoke/filesystem inspection. The Windows validation equivalent is `scripts/verify.ps1`.

## 7. Differential testing

The JavaScript adapter is test-only. Its permitted `tinycolor.js` is pinned by commit, byte length, and SHA-256; preparation fails closed if any value differs.

```sh
make prepare-reference
make reference-test
make differential-smoke
```

For the sustained recorded evidence, use `make differential-final` and `make differential-multiseed`. See [PARITY_SCOPE.md](PARITY_SCOPE.md) for exact comparison policy and exclusions, and [differential/FIXED_MISMATCHES.md](differential/FIXED_MISMATCHES.md) for the differential defects. The direct bridge is documented separately under [tests/original-bridge](tests/original-bridge).

## 8. Benchmarks

```sh
make benchmark
make operational-metrics
```

The operational tool uses the same 16-request mix, equal warm-ups, five measured persistent-process repetitions, and separate startup runs for both adapters. Results and limitations are in [BENCHMARKS.md](BENCHMARKS.md); machine-readable samples are under [bench/results](bench/results).

## 9. Architecture

Production consists only of the `tinycolor` Go package and `cmd/tinycolor` Go CLI. Test tooling contains the Node reference adapter, native Go coordinator, deterministic corpus generator, minimizer, and evidence renderers. See [ARCHITECTURE.md](ARCHITECTURE.md).

## 10. Behavioral differences and limitations

- Go transformations return values; upstream JavaScript methods mutate object instances.
- Dynamic JavaScript object-input constructors, plugins, browser packaging, DOM behavior, and object identity are outside the native API contract.
- Random-color exact output is excluded because upstream `random()` is nondeterministic.
- Generic Go `polyad` sizes other than the public upstream triad/tetrad equivalents are Go-only extensions.
- Error prose is diagnostic; stable CLI error codes are compared exactly.
- The deterministic corpus and fuzz runs provide strong evidence, not proof over every possible input or platform.

## 11. Evidence index

- [FINAL_AUDIT.md](FINAL_AUDIT.md) — requirement-by-requirement compliance review
- [EVALUATOR_REPRODUCTION.md](EVALUATOR_REPRODUCTION.md) — fresh public-clone reproduction
- [DIFFERENTIAL_REPORT.md](DIFFERENTIAL_REPORT.md) — parity totals and artifact hashes
- [FUZZ_REPORT.md](FUZZ_REPORT.md) — native fuzz totals and outputs
- [BENCHMARKS.md](BENCHMARKS.md) — performance methodology and results
- [EVIDENCE_MANIFEST.json](EVIDENCE_MANIFEST.json) — SHA-256 and size for compact evidence
- [DECISIONS.md](DECISIONS.md) — architectural decisions
- [CHANGELOG.md](CHANGELOG.md) — dated remediation and submission-ref history
- [ORIGINAL_BASELINE.md](ORIGINAL_BASELINE.md) — historical protected-source baseline

## 12. AI assistance disclosure

OpenAI Codex assisted with source analysis, implementation, tests, differential tooling, review, and documentation. The repository's executable tests, pinned sources, commands, raw summaries, and hashes—not AI output—are the basis for its claims.

## 13. License and attribution

TinyColor is by Brian Grinstead and contributors and is MIT licensed. The preserved upstream license text is in [LICENSE](LICENSE). Attribution and the relationship between upstream and this Go implementation are described in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).
