# Decision Log

## 1. Private floating-point channels

- Status: Accepted
- Date: 2026-08-01
- Context: TinyColor performs conversions with fractional RGB values but exposes rounded RGB output.
- Alternatives considered: store only `uint8` channels; expose mutable float fields; keep private `float64` channels.
- Decision: `Color` stores private `float64` RGB and alpha channels and exposes typed snapshots.
- Rationale: this retains conversion precision while preventing callers from bypassing clipping and normalization.
- Consequences: RGB-facing methods explicitly apply JavaScript-compatible rounding; the type cannot be initialized with a struct literal outside the package.
- Verification evidence: conversion round-trip, rounding-boundary, formatting, and fuzz tests exercise the representation.

## 2. Value semantics instead of JavaScript mutation

- Status: Accepted
- Date: 2026-08-01
- Context: upstream modification methods mutate an object, while ordinary Go values are safer when independently reusable.
- Alternatives considered: pointer-receiver mutation matching JavaScript; immutable interface wrappers; value-returning methods.
- Decision: transformations return a new `Color`; `Clone` is an explicit value copy.
- Rationale: this is idiomatic, race-resistant, and avoids surprising aliasing.
- Consequences: callers assign returned values; format, validity, original input, and alpha are retained where upstream mutation retains them.
- Verification evidence: value-semantics and repeated-modification tests verify the original remains unchanged.

## 3. Invalid black plus an optional strict parser

- Status: Accepted
- Date: 2026-08-01
- Context: upstream produces a black object with a false validity flag instead of throwing on malformed color input.
- Alternatives considered: return only `(Color, error)`; panic; silently return valid black; offer both permissive and strict entry points.
- Decision: `Parse` returns invalid black, and `ParseStrict` returns the same value plus `ErrInvalidInput`.
- Rationale: `Parse` preserves pipeline compatibility while `ParseStrict` supports idiomatic validation at trust boundaries.
- Consequences: callers must inspect `Valid` when invalid input matters; CLI inspection can report invalid values deterministically.
- Verification evidence: invalid-input tables cover empty, malformed functional, and malformed hex inputs.

## 4. Preserve upstream permissive parsing deliberately

- Status: Accepted
- Date: 2026-08-01
- Context: TinyColor accepts spaces in place of punctuation and optional parentheses in functional color syntax.
- Alternatives considered: strict CSS parsing; importing a CSS parser; reproducing the canonical regular-expression grammar.
- Decision: use small RE2-compatible regular expressions modeled on the canonical matchers, then centralize TinyColor bounding rules.
- Rationale: this preserves observed compatibility without adding a dependency or broad general-purpose parser.
- Consequences: some strings rejected by strict modern CSS remain accepted; parser tests must guard both permissive and malformed boundaries.
- Verification evidence: parsing tests include missing parentheses, space separators, percentages, case, whitespace, and invalid forms.

## 5. JavaScript-compatible rounding is explicit

- Status: Accepted
- Date: 2026-08-01
- Context: Go's rounding behavior differs from `Math.round`, especially at negative half values used by `brighten`.
- Alternatives considered: `math.Round`; integer-only conversion; a local compatibility helper.
- Decision: centralize `Math.round` behavior as an explicit fractional comparison and use it at observable formatting/channel boundaries.
- Rationale: localized compatibility is reviewable and avoids the extra floating-point rounding introduced by evaluating `floor(x+0.5)` immediately below a half.
- Consequences: internal computations keep precision; alpha strings use the upstream two-decimal rounded alpha.
- Verification evidence: 127.49/127.5/127.51, sub-one, brighten, alpha-string, and hex-alpha tests cover boundaries.

## 6. Ordered named-color data preserves alias resolution

- Status: Accepted
- Date: 2026-08-01
- Context: the upstream inverse name map is insertion ordered, so later aliases such as `cyan`, `magenta`, and `grey` win.
- Alternatives considered: a map literal with nondeterministic reverse iteration; select arbitrary canonical names; maintain an ordered source table.
- Decision: build forward and reverse maps from one intentionally ordered slice.
- Rationale: the slice makes alias behavior deterministic and auditable against canonical source order.
- Consequences: adding or reordering names can change formatting and requires an explicit test update.
- Verification evidence: tests assert red, cyan, magenta, grey, transparent, alpha rejection, and table completeness.

## 7. Standard-library-only implementation and safety audit

- Status: Accepted
- Date: 2026-08-01
- Context: the port must be native Go with no hidden JavaScript runtime, cgo, unsafe shortcut, or unnecessary dependency.
- Alternatives considered: embed a JavaScript engine; depend on color/parser libraries; implement with Go's standard library.
- Decision: use only the standard library and add an AST-based import audit for production Go files.
- Rationale: the algorithms are compact enough to implement directly, improving portability and auditability.
- Consequences: compatibility code and CSS-name data are maintained locally; `go.mod` has no third-party requirements.
- Verification evidence: `tests/port` rejects `unsafe`, `C`, and known JavaScript-runtime imports; CI repeats the check through `go test`.

## 8. Native JSON Lines differential boundary

- Status: Accepted
- Date: 2026-08-01
- Context: later differential testing needs a process adapter that is deterministic, streamable, and independent of JavaScript.
- Alternatives considered: subcommands and flags; HTTP service; one JSON document; JSON Lines over standard streams.
- Decision: one request and one response per line, with stable inspection records and structured error records.
- Rationale: JSONL is easy to drive in bulk, keeps request failures isolated, and avoids service lifecycle complexity.
- Consequences: stdout is reserved for JSON; fatal stream diagnostics use stderr; lines over 1 MiB are rejected as a fatal scanner error.
- Verification evidence: CLI tests cover inspect, all operation dispatches, malformed-line recovery, request errors, and scanner failure.

## 9. Narrow output tolerances and exact strings

- Status: Accepted
- Date: 2026-08-01
- Context: model conversions are floating point, but broad test tolerances could hide visible incompatibilities.
- Alternatives considered: compare floats exactly; use a large universal epsilon; test internal floats narrowly and observable strings exactly.
- Decision: exact-match formatted output and rounded channels; use `1e-12` for mathematically stable reference values and at most one channel unit for conversion fuzz round trips.
- Rationale: tolerances cover floating representation noise without masking visible color changes.
- Consequences: algorithm changes that shift displayed output fail exact tests; tolerance increases require a documented reason.
- Verification evidence: conversion tests assert exact strings and hex, while fuzz round trips enforce the one-unit bound.

## 10. Package and CLI remain separate

- Status: Accepted
- Date: 2026-08-01
- Context: library consumers need a clean API, while differential tooling needs serialization and process I/O.
- Alternatives considered: put JSON types in the library; expose only a CLI; keep the adapter under `cmd`.
- Decision: color behavior lives in `tinycolor`; request decoding and stable response schema live in `cmd/tinycolor`.
- Rationale: the library remains transport-agnostic and the CLI can evolve for differential testing without polluting public color APIs.
- Consequences: CLI has its own tests and conversion layer; package users do not depend on protocol structs.
- Verification evidence: package tests and command tests build as separate Go packages.

## 11. Commit-pinned, hash-gated JavaScript reference

- Status: Accepted
- Date: 2026-08-01
- Context: differential evidence is invalid if a mutable default branch, unverified download, or modified local distribution can be executed as the authority.
- Alternatives considered: npm latest; repository default branch; protected sibling snapshot without verification; commit-pinned source with size and SHA-256 gates.
- Decision: record the upstream repository, commit, immutable raw URL, byte size, SHA-256, and license in `differential/reference_manifest.json`; verify before caching, before runner startup, and again before the adapter loads it.
- Rationale: the executable reference is independently reproducible and any byte-level drift fails closed.
- Consequences: CI needs Node.js and network access only to obtain the exact commit when the protected sibling snapshot is absent; cached reference files remain ignored.
- Verification evidence: preparation scripts, adapter self-tests, manifest validation, and final summaries record commit and digest.

## 12. Deterministic differential corpus and narrow comparison contract

- Status: Accepted
- Date: 2026-08-01
- Context: random-only testing is difficult to reproduce, while broad normalization or tolerances can hide visible incompatibilities.
- Alternatives considered: property tests without a reference; ad hoc random values; checked-in giant generated corpora; reviewed expansions plus a stable generator.
- Decision: combine a human-reviewed corpus configuration (including complete CSS-name and hex3 expansions) with a repository-defined SplitMix64 generator. Compare strings, validity, formats, errors, lengths, and ordering exactly; compare finite floats at `1e-12` absolute/relative tolerance.
- Rationale: every request is reproducible from evidence, the committed corpus stays reviewable, and observable differences cannot be normalized away.
- Consequences: error message prose and two schema-only false-value representations are excluded as documented; mismatches receive stable signatures, three probes, minimization, and promotion to regression cases after a real fix.
- Verification evidence: the historical Phase 2 campaign completed 454,651 requests across five seeds with zero remaining mismatches; the reconciled current totals are reported separately in `DIFFERENTIAL_REPORT.md`. Fixed mismatches are retained in `differential/FIXED_MISMATCHES.md` and curated regression cases.

## 13. Hash-gated unchanged-test bridge through the native CLI

- Status: Accepted
- Date: 2026-08-02
- Context: the tagged final revision proved parity through a hash-gated differential harness, but did not literally execute upstream's unchanged Deno assertions against the Go port.
- Alternatives considered: keep only differential evidence; translate assertions into Go; edit upstream tests; embed a JavaScript engine; use a test-only API facade that delegates each color result to the native CLI.
- Decision: preserve `test.js` byte-for-byte in a disposable workspace and supply a test-only synchronous facade at its existing `./mod.js` import. The facade is restricted to object wrapping, argument serialization, response deserialization, mutation shape, and method mapping; color behavior is delegated to the native Go CLI and traced per call.
- Rationale: this directly exercises the historical assertions while keeping production native, avoiding altered expectations and avoiding a second JavaScript color implementation.
- Consequences: the bridge test environment needs Deno and Node, process-per-call execution is intentionally slower than the persistent differential harness, and JavaScript object identity remains an adaptation concern. The production package and image gain no JavaScript runtime.
- Verification evidence: bridge regression tests cover real delegation, malformed output, process failure, cleanup, and prohibited helper detection; the full run reported 46 discovered, 45 passed, 0 failed, 1 ignored, 3,786 delegated native calls, and matching pre/post hashes.

## 14. Fragile-region generation concentrates on known numeric risks

- Status: Accepted
- Date: 2026-08-03
- Context: uniform seeded generation found four Phase 2 defects, but their invalid-modification, percentage-truncation, near-half-rounding, and exponent-residue shapes occupy very small parts of the general input space.
- Alternatives considered: rely on larger uniform runs; add only the four exact regressions to the curated corpus; sweep deterministic neighborhoods around all four regions.
- Decision: keep existing modes unchanged and add opt-in `fragile` generation whose first four requests are the historical reproductions, followed by a seeded rotation through adjacent numeric representations and nearby parameters.
- Rationale: exact reproductions prevent regression while neighborhood sweeps search related boundary behavior; the seed changes the deterministic rotation without making cases irreproducible.
- Consequences: fragile evidence is targeted rather than exhaustive, remains separate from the historical parity total, and uses the existing comparator, tolerance, reference, and adapters unchanged.
- Verification evidence: `differential/results/fragile/summary.json` records 4,096 passing requests, 1,024 in each region, with zero mismatches, timeouts, crashes, or malformed responses.

## 15. Deep CI seeds come from the GitHub Actions run ID

- Status: Accepted
- Date: 2026-08-02
- Context: an on-demand 200,000-case campaign needs a fresh seed whose selection cannot reasonably be interpreted as choosing a favorable result after testing.
- Alternatives considered: reuse the historical seed; accept a manually supplied seed; use nondeterministic local randomness; use the workflow run ID.
- Decision: deep workflow dispatches pass `github.run_id` to the deterministic differential generator as the seed.
- Rationale: the run ID is unique, externally visible, assigned by GitHub, and not selected by the project after observing results, while still allowing exact replay.
- Consequences: every dispatch explores a different deterministic sequence; reproducing a recorded run requires its published run ID and the same pinned source/reference commits.
- Verification evidence: `differential/results/deep/summary.json` records the run-ID seed, 204,653 completed requests, and zero mismatches, timeouts, crashes, or malformed responses.

## 16. Production-image verification is a dedicated CI boundary

- Status: Accepted
- Date: 2026-08-02
- Context: package tests alone do not prove that the shipped scratch image starts correctly or excludes build tools, JavaScript runtimes, reference sources, and other unintended files.
- Alternatives considered: trust the multi-stage Dockerfile; perform only a smoke request; inspect only image size; combine smoke, content, runtime, and digest checks in one reusable verifier.
- Decision: run `scripts/verify-docker-image.sh` as the single source of truth for local and CI production-image verification, with CI preserving its JSON metadata and audit artifacts.
- Rationale: one strict verifier prevents workflow/script drift and checks the actual distributable boundary rather than inferring it from source layout.
- Consequences: verification requires a Docker daemon and standard POSIX archive/hash tools; the job fails if smoke output changes, image-owned content is not only `/tinycolor`, forbidden runtimes or JavaScript appear, or image/archive metadata is malformed.
- Verification evidence: CI records the smoke response, filesystem lists, positive image/archive sizes, SHA-256 values, forbidden-runtime audit, and metadata validation; the committed image evidence is covered by `EVIDENCE_MANIFEST.json`.

## 17. The unchanged-suite bridge vendors and hash-gates Deno Standard Library imports

- Status: Accepted
- Date: 2026-08-03
- Context: protected upstream `test.js` imports Deno Standard Library `asserts.ts` by immutable URL, but relying on deno.land during evaluation leaves the otherwise reproducible unchanged-suite bridge network-dependent.
- Alternatives considered: edit `test.js`; rely on Deno's machine-local cache; commit the Deno 1.46.3 vendor graph with an import map and complete hash manifest.
- Decision: preserve `test.js` byte-for-byte, commit the four-module Deno vendor graph plus import map, pin all five files by size and SHA-256, and run Deno with `--import-map`, `--cached-only`, and `--no-check`. The last flag prevents a type-only `@types/node` registry lookup for the MJS facade; runtime parsing and every upstream assertion still execute.
- Rationale: the import map redirects the protected test's exact URL without changing its bytes, while complete file-set verification fails closed on missing, extra, or altered dependencies.
- Consequences: bridge dependency updates require an explicit Deno 1.46.3 re-vendor and reviewed manifest change. CI prepares the separately hash-gated `test.js` cache, then runs the bridge with `--network none`.
- Verification evidence: `tests/original-bridge/verify-deno-vendor.cjs` validates the committed graph; bridge regression tests corrupt a disposable `asserts.ts` and confirm rejection; CI executes the unchanged suite without network access; `EVIDENCE_MANIFEST.json` covers the vendor manifest that transitively pins every vendored asset.

## 18. Differential tooling exposes testable orchestration boundaries

- Status: Accepted
- Date: 2026-08-03
- Context: the differential command's global flags and direct `os.Exit` path prevented unit coverage, while the coordinator's direct subprocess construction made success, mismatch, and startup-failure paths expensive to isolate.
- Alternatives considered: accept tooling-only coverage gaps; test only by spawning compiled commands; isolate flag parsing and inject only the endpoint-construction boundary in tests.
- Decision: keep production defaults and coordinator behavior unchanged, but parse arguments in a return-code function and route endpoint startup through a package-local function variable that tests restore after use.
- Rationale: table-driven command tests now prove every flag, usage/error exit code, and coordinator option, while isolated subprocess adapters exercise real JSONL orchestration without Node, the protected reference, or production behavior changes.
- Consequences: tests that replace the package-local endpoint starter must not run in parallel and must restore it; the native TinyColor library and production CLI remain untouched.
- Verification evidence: `go test -coverprofile=coverage.out ./...` on 2026-08-03 reported 96.0% for `cmd/differential`, 83.2% for `internal/differential`, and 87.2% repository-wide, up from 0.0%, 43.4%, and 64.7% respectively.

## 19. Upstream bug claims require observed, reproducible divergence

- Status: Accepted
- Date: 2026-08-03
- Context: the Bug Catcher and Innovation criteria reward genuine upstream defects, but a large campaign without a divergence cannot support such a claim.
- Alternatives considered: relabel a documented TinyColor quirk as a defect; infer a defect from excluded behavior; run fresh generated and fragile campaigns and report their outcome without inflation.
- Decision: use seed `2026080301` for 500,000 generated and 65,536 fragile-region requests under the existing strict comparator and hash-gated upstream reference; open an upstream issue only if a mismatch survives reproduction and is shown to contradict upstream documentation or internal behavior.
- Rationale: a negative result is credible evidence about the tested scope, while a manufactured finding would weaken the submission's provenance and parity claims.
- Consequences: no `UPSTREAM_FINDINGS.md` or upstream issue was created because all 565,536 requests completed with zero mismatch, timeout, crash, or malformed response. The finite run does not prove that upstream has no latent bugs.
- Verification evidence: `differential/results/bug-hunt/generated/summary.json`, `differential/results/bug-hunt/fragile/summary.json`, and the generated bug-hunting section in `DIFFERENTIAL_REPORT.md`.

## 20. The native JSONL boundary is self-describing without changing streaming defaults

- Status: Accepted
- Date: 2026-08-03
- Context: upstream TinyColor has no CLI surface, but evaluators still need to discover the port's practical library-command boundary, supported operations, schema location, and process exit meanings.
- Alternatives considered: document behavior only in README; introduce a general flag parser; handle the two metadata flags before the existing strict `--request`/stdin selection.
- Decision: preserve no-argument JSONL stdin and `--request JSON` exactly, while adding `--help`/`-h` and `--version` as single-argument metadata paths. Identify the canonical submission version as `port-mortem-final`.
- Rationale: discoverability improves without introducing flag ambiguity or changing request/response behavior used by differential and unchanged-suite testing.
- Consequences: help and version write to stdout and exit 0; fatal stream I/O exits 1; invalid command-line arguments write usage guidance to stderr and exit 2; request-level errors remain JSON responses with process exit 0.
- Verification evidence: `cmd/tinycolor/main_test.go` asserts help/version text, invalid-argument diagnostics, exit codes, stdin streaming, and `--request` compatibility.

## 21. Submission-facing audits present evidence without numeric self-grades

- Status: Accepted
- Date: 2026-08-03
- Context: public numeric self-estimates can look like requested outcomes even when the underlying category tables and caveats are rigorous.
- Alternatives considered: retain the headline totals; delete all rubric analysis; preserve category evidence while moving subjective historical estimates to an unlinked internal retrospective.
- Decision: keep PASS/PARTIAL/NOT APPLICABLE tables, commands, artifacts, and residual risks in submission-facing documents, but remove public numeric team grades. Preserve the historical estimate only in `INTERNAL_SELF_AUDIT.md`, which README and SUBMISSION do not link.
- Rationale: judges can evaluate reproducible evidence without anchoring on a participant-authored score, while project history remains available internally.
- Consequences: no score is claimed in submission prose; bonus mechanisms remain evidence entries rather than award assertions.
- Verification evidence: repository search confirms the numeric grade literals occur only in `INTERNAL_SELF_AUDIT.md`; FINAL_AUDIT directs judges to the evidence tables.
