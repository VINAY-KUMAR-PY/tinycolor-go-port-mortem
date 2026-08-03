# Final compliance audit

Audit date: 2026-08-03 evidence reconciliation (original release audit: 2026-08-01). Behavioral authority: TinyColor commit `b49018c9f2dbca313d80d7a4dad25e26143cfe01`. The protected original's expected fingerprint is `a45cdee6bb957c3a9d9519f74efb821f452934cd186b43d25bf33263bbd65b41`.

Statuses mean: **PASS** is satisfied with reproducible evidence; **PARTIAL** is deliberately scoped or has residual risk; **NOT APPLICABLE** does not apply to this port; **FAIL** is unsatisfied. No passing corpus establishes universal equivalence.

The original dated audit snapshots below are retained as historical records. For the current final-gap closure status and superseding evidence totals, see [2026-08-03 — Final gap-closure audit](#2026-08-03--final-gap-closure-audit).

## Final local verification snapshot

The evidence-changing commands were rerun in their pinned environments at HEAD `1b72a3d5123ea904f542bdc9eb317d51e9c9c01d` on 2026-08-03. The final verification gate is repeated before the reconciliation commit.

| Command or check | Result |
|---|---|
| `gofmt` tracked and new Go files | PASS, 29 files checked |
| `go mod tidy` | PASS, no module-file change |
| `go vet ./...` | PASS |
| `go test ./...` | PASS, all six listed packages built or passed |
| `go test -race ./...` | PASS |
| `go test -coverprofile=coverage.out ./...` | PASS; `tinycolor` 92.4%, all packages 64.7% |
| native Linux and Windows CLI/differential builds | PASS |
| CLI smoke | PASS, four requests and assertions |
| PowerShell verification | PASS |
| reference preparation and adapter self-test | PASS, exact 37,520-byte reference and three requests |
| differential evidence regeneration | PASS, 559,306 requests across eight committed runs; 768,055 including deep and fragile campaigns; zero mismatch/timeout/crash/malformed response |
| parity and process-cleanup regressions | PASS |
| Staticcheck 2026.1 | PASS |
| production Docker build and smoke | PASS, 1,990,808-byte stripped, uncompressed `/tinycolor` payload |
| operational metrics | PASS, five persistent repetitions and 20 startup samples per adapter |
| evidence manifest verification | PASS, 31 artifacts |
| original Deno 1.46.3 suite | PASS, 45 passed, 0 failed, 1 ignored |
| original fingerprint and five test hashes after testing | PASS |

## Functionality

| Requirement | Status | Evidence | Remaining risk and remediation |
|---|---|---|---|
| Port builds | PASS | `go build -trimpath -o bin/tinycolor ./cmd/tinycolor`; CI `verify` job | Platform security policy can block unsigned host-generated executables; use `scripts/verify.ps1` or official Go container. |
| Native CLI runs | PASS | CLI tests, smoke suite, clean-clone JSONL requests, production Docker smoke | JSONL is intentionally a streaming protocol rather than a human flag interface. |
| No source-language runtime in production | PASS | `go list -deps ./tinycolor ./cmd/tinycolor`; `tests/port/safety_test.go`; scratch `Dockerfile` | Node remains test-only and must stay outside production imports and images. |
| Supported operations work | PASS | `tinycolor/*_test.go`, `cmd/tinycolor/main_test.go`, curated differential corpus | Dynamic JavaScript-only APIs are outside scope; keep limitations visible. |
| Original behavior retained in declared scope | PASS | [PARITY_SCOPE.md](PARITY_SCOPE.md), [DIFFERENTIAL_REPORT.md](DIFFERENTIAL_REPORT.md) | Deterministic testing is not exhaustive; add regressions for future discoveries. |
| Public Go library is usable independently | PASS | `go doc ./tinycolor`; README example; standard-library-only `go.mod` | Semantic versioning and a package registry release are outside this submission. |
| Production Docker artifact is native | PASS | multi-stage `Dockerfile`; final `scratch` image; container JSONL smoke | Scratch image intentionally has no shell or certificates. |

## Behavioral equivalence

| Requirement | Status | Evidence | Remaining risk and remediation |
|---|---|---|---|
| Exact pinned reference | PASS | [differential/reference_manifest.json](differential/reference_manifest.json): commit, 37,520 bytes, SHA-256 | Upstream hosting availability can affect first download; a valid sibling snapshot is an optional alternative. |
| Original tests preserved and run | PASS | [ORIGINAL_BASELINE.md](ORIGINAL_BASELINE.md): 45 passed, 0 failed, 1 ignored | Upstream build is separately affected by its historical mutable dependency lock; tests still run. |
| Original test hashes | PASS | [ORIGINAL_TEST_HASHES.sha256](ORIGINAL_TEST_HASHES.sha256); `node scripts/verify-original-integrity.cjs` | Any protected-source byte change fails the verifier. |
| Curated corpus | PASS | [differential/corpus/curated.json](differential/corpus/curated.json); 4,653 expanded requests per curated run | Human curation cannot enumerate arbitrary strings. |
| Deterministic generated requests | PASS | SplitMix64 generator; eight committed summaries; 550,000 generated requests | Seeds cover a large but finite sample. |
| Comparison policy is narrow and visible | PASS | [PARITY_SCOPE.md](PARITY_SCOPE.md); `internal/differential/compare.go` | Floating fields use justified `1e-12`; changing it requires review. |
| Mismatch reproduction and minimization | PASS | `internal/differential/minimize.go`, runner tests, [FIXED_MISMATCHES.md](differential/FIXED_MISMATCHES.md) | Minimization is deterministic string reduction, not a globally minimal proof. |
| Regressions preserve real fixes | PASS | Five named native regressions plus curated regression cases | Future fixes must follow the same promotion rule. |
| Final evidence has no unexpected mismatch | PASS | 559,306 requests across eight committed runs; 768,055 including separately reported deep and fragile campaigns; 0 mismatch/timeout/crash/malformed response in [DIFFERENTIAL_REPORT.md](DIFFERENTIAL_REPORT.md) | Applies only to named operations, inputs, seeds, and policy. |
| Exact limitations and exclusions | PASS | [PARITY_SCOPE.md](PARITY_SCOPE.md), README section 10 | Dynamic object input, mutation identity, plugins, browser packaging, random output, and generic non-3/4 polyad are excluded. |
| Universal equivalence | NOT APPLICABLE | No such claim is made | A mathematical proof is neither claimed nor supplied. |

## Code quality, reliability, and security

| Requirement | Status | Evidence | Remaining risk and remediation |
|---|---|---|---|
| Idiomatic package organization | PASS | `tinycolor`, `cmd`, `internal/differential`, `tests/port` boundaries | Compatibility helpers are necessarily specialized; decision log explains them. |
| Exported API documentation | PASS | `go doc ./tinycolor`; package and exported declarations have doc comments | Keep documentation checks in review as the API grows. |
| Error handling and malformed input | PASS | `ParseStrict`, structured CLI errors, malformed-line recovery tests, fuzzing | `Parse` intentionally returns invalid black to match upstream. |
| Concurrency and child cleanup | PASS | serialized endpoint round trips; race test; `process_test.go` confirms killed child is waited | Harness assumes one outstanding request per adapter by design. |
| Timeouts enforced | PASS | per-response contexts and timeout classification in differential runner | OS process termination latency is external; killed children are explicitly reaped. |
| Input-size limits | PASS | CLI 1 MiB scanner cap; adapter/coordinator larger bounded scanner caps | The CLI rejects the stream after an oversized line, as documented. |
| Test quality | PASS | tables, exact output assertions, CLI tests, fuzz targets, differential regressions | Coverage percentage is evidence, not proof of semantic completeness. |
| Race detector | PASS | `go test -race ./...` in Linux Go container and CI | Host Windows race needs cgo/toolchain support; Linux is the release gate. |
| No `unsafe`, cgo, embedded JS, wrapper, or proxy | PASS | AST safety test, repository scans, `CGO_ENABLED=0` production build | Re-run safety test for every change. |
| No mismatch suppression or broad tolerance | PASS | comparator tests; exact structural fields; only documented schema normalizations | Diagnostic error prose is deliberately excluded and stable codes are exact. |
| No production network access | PASS | source review of `tinycolor` and `cmd/tinycolor`; standard imports | Test-only reference preparation uses HTTPS by design. |
| Reproducible build | PASS | `go.mod`, `-trimpath`, zero third-party module requirements, Docker build | Go base-image tags are version pinned but their registry manifest can advance; image evidence records environment. |
| Minimal CI permissions and pinned actions | PASS | `.github/workflows/ci.yml` has `contents: read`; every action is pinned to a full commit SHA with its release tag documented in a comment | Revisit pins deliberately when updating actions. |
| Hash-gated download fails closed | PASS | preparation scripts and adapter tests | Network TLS and GitHub availability remain external dependencies. |
| Evidence hashes validate | PASS | `node scripts/verify-evidence-manifest.cjs`: 31 artifacts | Re-render manifest whenever committed evidence changes. |
| Secrets and personal local paths absent | PASS | tracked-file secret/path scan | Historical [ORIGINAL_BASELINE.md](ORIGINAL_BASELINE.md) preserves directory relationships with a neutral `<user>` placeholder; no credential is present. |
| Dead code and critical placeholders absent | PASS | `go vet ./...`, static analysis, `rg 'TODO|FIXME|XXX|TBD'` review | Static analysis cannot prove all semantic reachability. |

## Innovation and bonus evidence

| Evidence | Status | Location | Remaining risk |
|---|---|---|---|
| Persistent two-process differential harness | PASS | `internal/differential`, `cmd/differential` | Test-only Node dependency is intentional. |
| Native Go fuzzing | PASS | [FUZZ_REPORT.md](FUZZ_REPORT.md): 25,586,709 executions | Time-bounded fuzzing is not exhaustive. |
| Zero-unsafe native implementation | PASS | safety test and production Docker build | Must be preserved in future changes. |
| Architectural decision log | PASS | [DECISIONS.md](DECISIONS.md) | Decisions describe trade-offs, not guarantees. |
| Reproducible benchmarks | PASS | [BENCHMARKS.md](BENCHMARKS.md), `bench/results` | Single-machine results are directional. |
| Hash-gated reference | PASS | reference manifest and preparation scripts | First download requires network access. |
| Evidence manifest | PASS | [EVIDENCE_MANIFEST.json](EVIDENCE_MANIFEST.json) and verifier | Covers the named compact evidence set, not every repository file. |
| Automated mismatch minimization | PASS | minimizer, retry/signature/report code | Minimizer currently targets strings and numeric simplification, not arbitrary object graphs. |

## Rubric evidence, not self-grading

No public numeric self-grade is asserted. The PASS/PARTIAL/NOT APPLICABLE tables above, their linked artifacts, and the explicit residual-risk columns are provided for judges to score directly. Potential bonus mechanisms are implemented and evidenced, but eligibility and awards belong to hackathon judges.

## Release decision

No submission-blocking implementation or evidence defect was found. Residual risks are explicitly scoped: finite behavioral sampling, excluded JavaScript object/browser semantics, single-host benchmark variance, first-run reference network availability, and Windows Application Control requiring the documented container path. The canonical annotated tag `port-mortem-final` is the evaluation ref and is force-moved only after the final verification and push; `port-mortem-final-pre-remediation` remains unchanged at `0e95b5331f90990db0e4a802e6bbf1c1f3d8bab1`.

## Internal self-audit remediation (pre-freeze)

This section records remediation now included in the canonical `port-mortem-final` tag. The pre-remediation state remains inspectable through `port-mortem-final-pre-remediation`.

- Minimum Go: empirical candidate testing found production's lower bound at Go 1.22. Go 1.21 rejects range-over-integer syntax. Replacing test-only `B.Loop` calls with traditional `b.N` loops made the complete suite pass on Go 1.22.12; `go.mod` and the production builder now use 1.22, with no `toolchain` directive. Go 1.23.12 and 1.26.5 also pass the compatibility matrix.
- Direct assertions: exact upstream `test.js` bytes now run through a test-only facade and the native Go CLI. The recorded run was 45 passed, 0 failed, 1 ignored (46 discovered), with 3,786 native requests and matching pre/post SHA-256. The earlier differential-only history remains documented.
- Docker: CI now independently builds, smokes, sizes, exports, and audits the scratch production image. After separating Docker-injected mount entries, image-owned content must contain only `/tinycolor`.
- Privacy: only the personal username component in five historical Windows paths was replaced with `<user>`; commands, timings, hashes, and findings were preserved. Neutral `C:\Users\<user>\...` examples intentionally remain.
- Production boundary: no JavaScript runtime, cgo, or `unsafe` was introduced. Bridge JavaScript and Deno/Node exist only under `tests/original-bridge` and its pinned test image.
- Historical benchmarks were not regenerated or presented as improved: benchmark-loop syntax, toolchain declarations, and test tooling do not justify a performance claim.

The final local gate passed formatting, module tidy/verification, vet, all unit tests, race tests, both native builds, a 22-operation CLI smoke suite, the safety audit, the protected-original fingerprint and five hashes, the reference-adapter tests, and the 31-artifact evidence manifest. Coverage was 92.4% for `tinycolor` and 64.7% across all packages. The eight committed differential summaries contain 559,306 requests; the separately reported deep and fragile campaigns bring the grand total to 768,055. Every campaign records zero mismatch, timeout, crash, or malformed response. The final production image built successfully, returned `valid=true` and `hex8=ff000080`, and its stripped, uncompressed `/tinycolor` payload measured 1,990,808 bytes. Docker's compressed `.Size` is storage-driver-dependent and is retained only as diagnostic audit context; image-owned content contains no shell, package manager, Node, Deno, or JavaScript source.

## 2026-08-03 — Final gap-closure audit

This section supersedes current-looking totals in the historical snapshots above without rewriting those dated records.

| Closure item | Current evidence |
|---|---|
| Offline-safe unchanged suite | PASS: the protected `test.js` remains byte-identical; the five-file Deno vendor graph is size/SHA-256 gated; Docker `--network none` completed 7/7 bridge regressions and the unchanged suite with 45 passed, 0 failed, 1 ignored, and 3,786 native CLI calls. |
| Differential-tooling tests | PASS: measured coverage is 96.0% for `cmd/differential`, 83.2% for `internal/differential`, 91.7% for `cmd/tinycolor`, 92.4% for `tinycolor`, and 87.6% repository-wide. |
| Extended upstream bug hunt | PASS as negative evidence: seed `2026080301` completed 500,000 generated plus 65,536 fragile-region requests with zero mismatch, timeout, crash, or malformed response. No candidate upstream defect was found, so no issue was filed. |
| Differential total | 559,306 across the eight primary committed runs; 768,055 including deep and regression-fragile evidence; 1,333,591 including the fresh bug hunt. Each subtotal remains separately labeled in [DIFFERENTIAL_REPORT.md](DIFFERENTIAL_REPORT.md). |
| CLI discoverability | PASS: `--help`/`-h` and `--version` are tested; help lists operations, the README section 5 schema pointer, and exit codes; normal stdin JSONL and `--request` behavior remain covered. |
| Production image after CLI change | PASS: `scripts/verify-docker-image.sh` rebuilt from source commit `4ebc2cdec89d8ec4d6315e69cf9c2c2097eb2637`, smoked the native command, found only `/tinycolor`, rejected forbidden runtimes/content, and measured a 1,994,904-byte stripped, uncompressed payload. |
| Evidence manifest | PASS: 36 compact artifacts are size/SHA-256 covered after adding the vendor manifest, bug-hunt summaries, and refreshed production-image metadata. |
| Public scoring presentation | Numeric team self-grades were removed from submission-facing audit prose. Judges are directed to the evidence and residual-risk tables; the historical estimate is retained only in an unlinked internal retrospective file. |

The release procedure for this audit is to run the final verification commands, push the five closure commits to `main`, force-move the annotated `port-mortem-final` tag to that verified HEAD, and check both remote refs. The tag is never moved before those gates pass; the procedure does not alter protected upstream bytes or the historical `port-mortem-final-pre-remediation` tag.
