# Port Mortem 2026 submission

## Submission form text

**Project name:** TinyColor Go Port Mortem

**Track:** Track F — JavaScript -> Go

**Source language:** JavaScript

**Target language:** Go

**Public repository:** https://github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem

**Original repository:** https://github.com/bgrins/TinyColor

**Original commit:** `b49018c9f2dbca313d80d7a4dad25e26143cfe01`

**Canonical evaluation ref:** the annotated tag `port-mortem-final` is the fully verified Port Mortem submission. It is moved only after the full release gate passes; the earlier `0e95b5331f90990db0e4a802e6bbf1c1f3d8bab1` snapshot remains available as `port-mortem-final-pre-remediation` for historical review.

**Build:** `go build -trimpath -o bin/tinycolor ./cmd/tinycolor`

**Test:** `make verify`

**Run:** `printf '%s\n' '{"op":"inspect","input":"rebeccapurple"}' | ./bin/tinycolor`

**Docker:** `docker build -t tinycolor-go-port-mortem .` then stream JSON Lines to `docker run --rm -i tinycolor-go-port-mortem`

## Project summary

TinyColor Go Port Mortem is a native, standard-library-only Go port of TinyColor's parsing, conversion, formatting, transformations, mixing, readability, palettes, named colors, and legacy filters. It provides a reusable Go package and a persistent JSON Lines CLI. The production package and CLI use no Node, Deno, JavaScript, embedded engine, wrapper, proxy, cgo, or `unsafe`.

The protected original Deno tests produced 45 passed, 0 failed, and 1 ignored. Eight committed deterministic differential runs compared 559,306 requests against the size- and SHA-256-gated original `tinycolor.js`; the deep and regression-fragile campaigns bring that subtotal to 768,055, and a fresh 565,536-request generated-plus-fragile bug hunt brings the grand total to 1,333,591. Zero unexpected mismatches, crashes, timeouts, or malformed responses were observed. Five genuine Go parity defects discovered during that work were fixed and retained as native and curated regression tests; the fresh bug hunt found no behavioral divergence to classify as a genuine upstream defect, so no upstream issue was filed.

Seven native fuzz targets completed 25,586,709 executions without a failure. Recorded coverage is 92.4% for `tinycolor`, 91.7% for `cmd/tinycolor`, 96.0% for `cmd/differential`, 83.2% for `internal/differential`, and 87.6% repository-wide. Benchmark evidence covers equivalent in-process operations, persistent JSONL throughput, process startup, p50/p90/p95/p99/max request latency, RSS, binary size, and production image size. On the historical 2026-08-01 Docker Desktop laptop run, the Go adapter's median startup was 30.515 ms, median persistent throughput was 9,354 requests/s, peak RSS was 8.79 MiB, and the measured unstripped benchmark binary was 3,508,392 bytes. After CLI discoverability was added, the stripped scratch image's stable, uncompressed `/tinycolor` payload is 1,994,904 bytes. These single-host results are directional, not universal performance claims.

No numeric team self-grade is asserted in this submission. The linked PASS/PARTIAL/NOT APPLICABLE evidence tables are provided for judges' own scoring.

## CI and evidence

Every continuously triggered GitHub Actions job must be green:

- `go-compatibility`: Go 1.22.x and 1.26.x module, format, vet, test, and native-build checks
- `verify`: formatting, vet, unit tests, race detector, coverage, native build, CLI smoke, and forbidden-import audit
- `original-suite-bridge`: the unchanged original assertions delegated through the native Go CLI
- `docker-verification`: production build, smoke, contents/runtime audit, and machine-readable size/SHA-256 metadata
- `differential`: pinned-reference preparation, adapter tests, native adapter builds, and curated plus generated comparisons

The existing `ci` workflow's `deep` dispatch input forces 200,000 generated cases, uses the unique workflow run ID as its fresh seed, and uploads JSON and Markdown summaries. It is an additive on-demand mode; continuously triggered runs retain the existing differential smoke size.

Primary evidence:

- [FINAL_AUDIT.md](FINAL_AUDIT.md)
- [EVALUATOR_REPRODUCTION.md](EVALUATOR_REPRODUCTION.md)
- [DIFFERENTIAL_REPORT.md](DIFFERENTIAL_REPORT.md)
- [PARITY_SCOPE.md](PARITY_SCOPE.md)
- [FUZZ_REPORT.md](FUZZ_REPORT.md)
- [BENCHMARKS.md](BENCHMARKS.md)
- [EVIDENCE_MANIFEST.json](EVIDENCE_MANIFEST.json)
- [DECISIONS.md](DECISIONS.md)
- [CHANGELOG.md](CHANGELOG.md)

## Known limitations

The port intentionally uses Go value semantics rather than JavaScript object mutation. Dynamic object-input constructors, plugins, browser/global packaging, DOM behavior, object identity, and nondeterministic `random()` output are outside scope. Generic Go polyad sizes other than the public upstream triad/tetrad equivalents are extensions rather than parity claims. The finite deterministic and fuzz campaigns are strong reproducible evidence but do not prove equivalence for every possible input or platform.

## AI assistance disclosure

OpenAI Codex assisted with source analysis, implementation, tests, differential tooling, review, and documentation. All claims above are tied to commands, machine-readable outputs, hashes, and CI rather than accepted solely from AI-generated text.

## Evaluator notes

Start with `make verify`. Differential testing additionally needs Node 24 and `make differential-smoke`; reference preparation downloads only the commit-pinned file and verifies size and SHA-256. On Windows systems where Application Control blocks unsigned Go-generated test executables, run `scripts/verify.ps1`; it automatically uses the official Go container without disabling security controls. A complete fresh-clone transcript and Docker route are in [EVALUATOR_REPRODUCTION.md](EVALUATOR_REPRODUCTION.md).

## Internal self-audit branch

The canonical `port-mortem-final` tag now includes the remediation first developed on `judge-remediation`; `port-mortem-final-pre-remediation` preserves the earlier snapshot. The historical branch name refers to a self-directed QA pass against the public rubric before freeze, not any interaction with external judges. The remediation lowers the empirically verified minimum from Go 1.26 to Go 1.22, adds an unchanged-test bridge that delegates 45 passing upstream assertions to the native Go CLI, adds Go 1.22.x/1.26.x compatibility CI, and adds production-image build/smoke/contents CI. It also neutralizes personal usernames in historical baseline paths. The bridge is test-only; production remains standard-library Go in a scratch image. See [tests/original-bridge](tests/original-bridge), [FINAL_AUDIT.md](FINAL_AUDIT.md), [EVALUATOR_REPRODUCTION.md](EVALUATOR_REPRODUCTION.md), and [CHANGELOG.md](CHANGELOG.md).
