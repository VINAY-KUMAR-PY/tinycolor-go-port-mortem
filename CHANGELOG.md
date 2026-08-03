# Submission changelog

This dated log summarizes the submission and remediation history for evaluator review. Dates are repository commit or tag dates; behavioral claims remain bounded by [PARITY_SCOPE.md](PARITY_SCOPE.md).

## 2026-08-01 — Pre-freeze baseline

- What changed: the original `port-mortem-final` snapshot completed the native Go port, deterministic differential harness, fuzzing, benchmarks, and submission documentation. It declared Go 1.26 and did not yet include the direct unchanged-suite bridge.
- Why: this froze the first complete submission package while preserving its exact evidence and limitations.
- Evidence: [`go.mod` at the preserved snapshot](https://github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/blob/port-mortem-final-pre-remediation/go.mod), the [preserved submission record](https://github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/blob/port-mortem-final-pre-remediation/SUBMISSION.md), and [ORIGINAL_BASELINE.md](ORIGINAL_BASELINE.md). The snapshot is now named `port-mortem-final-pre-remediation` and peels to `0e95b5331f90990db0e4a802e6bbf1c1f3d8bab1`.

## 2026-08-02 — Remediation round 1: unchanged-suite bridge and Go floor

- What changed: a test-only facade began running the exact upstream `test.js` assertions through the native Go CLI, recording 45 passed, 0 failed, 1 ignored, and 3,786 delegated calls. Empirical compatibility work lowered the supported floor from Go 1.26 to Go 1.22 and added Go 1.22.x/1.26.x CI lanes.
- Why: the differential contract was strong but did not directly demonstrate that the protected upstream assertions exercised the native port; the original Go floor was also stricter than the implementation required.
- Evidence: [tests/original-bridge/README.md](tests/original-bridge/README.md), [go.mod](go.mod), [.github/workflows/ci.yml](.github/workflows/ci.yml), and the direct-assertion record in [FINAL_AUDIT.md](FINAL_AUDIT.md#internal-self-audit-remediation-pre-freeze).

## 2026-08-02 — Remediation round 2: deep differential and production image evidence

- What changed: an opt-in GitHub Actions campaign completed 200,000 generated cases plus 4,653 curated requests, using workflow run ID `30743884350` as its externally assigned deterministic seed. CI also began building, smoking, exporting, sizing, hashing, and auditing the scratch production image.
- Why: a larger externally seeded campaign reduced favorable-seed concerns, while machine-readable Docker evidence proved the production boundary rather than inferring it from the Dockerfile.
- Evidence: [differential/results/deep/summary.json](differential/results/deep/summary.json), the deep-run decision in [DECISIONS.md](DECISIONS.md#15-deep-ci-seeds-come-from-the-github-actions-run-id), [bench/results/production-image-metadata.json](bench/results/production-image-metadata.json), and [scripts/verify-docker-image.sh](scripts/verify-docker-image.sh).

## 2026-08-03 — Remediation round 3: fragile regions and evidence hardening

- What changed: the opt-in fragile-region generator added deterministic neighborhoods around the four known numeric risk regions and committed a 4,096-case zero-failure run. The missing generated summaries for seeds `20260807` and `20260808` and the bonus 4,653-request curated rerun for seed `20260806` were committed; every GitHub Action was pinned to a full commit SHA; documentation also clarified that `judge-remediation` meant a self-directed public-rubric QA pass, not external-judge contact.
- Why: targeted boundary exploration and complete seed artifacts made the parity claim easier to audit, while immutable action references and precise provenance language removed avoidable supply-chain and interpretation ambiguity.
- Evidence: [differential/results/fragile/summary.json](differential/results/fragile/summary.json), [seed-20260806-summary.json](differential/results/seed-20260806-summary.json), [seed-20260807-summary.json](differential/results/seed-20260807-summary.json), [seed-20260808-summary.json](differential/results/seed-20260808-summary.json), [.github/workflows/ci.yml](.github/workflows/ci.yml), and [PARITY_SCOPE.md](PARITY_SCOPE.md#self-audit-unchanged-suite-evidence-pre-freeze).

## 2026-08-03 — Canonical tag repair

- What changed: `port-mortem-final-pre-remediation` was created first to preserve the old `0e95b5331f90990db0e4a802e6bbf1c1f3d8bab1` snapshot. The canonical annotated tag `port-mortem-final` was then moved to CI-green commit `f2da194e35f52f70239a30c692d11f79d7c49483`, which contains all three remediation rounds and the reconciled evidence package.
- Why: evaluators reasonably default to a tag named “final”; leaving it on the older snapshot hid the bridge, compatibility floor, deep and fragile evidence, Docker verification, restored seed summaries, and CI hardening.
- Evidence: the canonical ref is stated directly in [README.md](README.md), [SUBMISSION.md](SUBMISSION.md), and [FINAL_AUDIT.md](FINAL_AUDIT.md#release-decision). The earlier state remains available through [`port-mortem-final-pre-remediation`](https://github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/tree/port-mortem-final-pre-remediation).

## 2026-08-03 — Final gap closure 1: offline-safe unchanged-suite bridge

- What changed: Deno 1.46.3's four-module vendor graph for the protected test's exact `asserts.ts` URL and its import map are committed with a fail-closed five-file size/SHA-256 manifest. The unchanged `test.js` now runs with `--cached-only` through that import map and `--no-check` to avoid a type-only npm lookup for the MJS bridge; CI prepares the separately hash-gated test cache before running the bridge with `--network none`.
- Why: evaluators should not need deno.land or GitHub access after a deliberate preparation step, and hidden machine-local Deno caches are not durable evidence.
- Evidence: [tests/original-bridge/deno_vendor_manifest.json](tests/original-bridge/deno_vendor_manifest.json), [verify-deno-vendor.cjs](tests/original-bridge/verify-deno-vendor.cjs), [tests/original-bridge/README.md](tests/original-bridge/README.md), the `original-suite-bridge` job in [.github/workflows/ci.yml](.github/workflows/ci.yml), and the vendor-manifest entry in [EVIDENCE_MANIFEST.json](EVIDENCE_MANIFEST.json).

## 2026-08-03 — Final gap closure 2: differential-tooling coverage

- What changed: `cmd/differential` now exposes testable argument parsing and coordinator wiring, and the internal coordinator can substitute isolated endpoint processes in tests. New table-driven and end-to-end tests cover all command flags, help and error exit codes, success, mismatch reproduction and minimization, evidence writing, startup failures, validation, process lifecycle, and summary rendering.
- Why: the differential engine is submission-critical verification tooling; its command was previously uncovered and its internal package had substantial unexercised orchestration branches despite strong production-library coverage.
- Evidence: [cmd/differential/main_test.go](cmd/differential/main_test.go), [internal/differential/runner_test.go](internal/differential/runner_test.go), and [Decision 18](DECISIONS.md#18-differential-tooling-exposes-testable-orchestration-boundaries). The measured coverage is 96.0% for `cmd/differential`, 83.2% for `internal/differential`, and 87.2% repository-wide.

## 2026-08-03 — Final gap closure 3: upstream bug hunt

- What changed: a fresh extended differential campaign used seed `2026080301` for 500,000 generated and 65,536 fragile-region requests. Both machine-readable JSON summaries and their Markdown companions are committed and hash-covered; the parity report now includes a dedicated bug-hunting section.
- Why: the Bug Catcher criterion requires a genuine reproducible upstream defect, not a relabeled port bug or contrived claim. The additional campaign searched the strict in-scope surface specifically for a defensible candidate.
- Evidence: [generated summary](differential/results/bug-hunt/generated/summary.json), [fragile summary](differential/results/bug-hunt/fragile/summary.json), [DIFFERENTIAL_REPORT.md](DIFFERENTIAL_REPORT.md#bug-hunting-campaign), and [Decision 19](DECISIONS.md#19-upstream-bug-claims-require-observed-reproducible-divergence). All 565,536 requests completed with zero mismatch, timeout, crash, or malformed response, so no upstream issue was filed.

## 2026-08-03 — Final gap closure 4: CLI discoverability

- What changed: the native command now supports `--help`/`-h` and `--version`. Help lists every supported operation, points to README section 5 for the JSONL schema, and states process exit codes; tests also prove unchanged stdin and `--request` behavior.
- Why: upstream is a library with no CLI to copy, so the port's practical JSONL boundary should be directly discoverable without requiring an evaluator to read implementation code.
- Evidence: [cmd/tinycolor/main.go](cmd/tinycolor/main.go), [cmd/tinycolor/main_test.go](cmd/tinycolor/main_test.go), [README section 5](README.md#5-jsonl-cli), and [Decision 20](DECISIONS.md#20-the-native-jsonl-boundary-is-self-describing-without-changing-streaming-defaults).

## 2026-08-03 — Final gap closure 5: neutral audit presentation and release evidence

- What changed: public numeric team self-grades were removed while per-category evidence/status tables and limitations were retained. The subjective historical estimate moved to an unlinked internal retrospective. A dated current audit section reconciles the offline bridge, tooling coverage, bug hunt, CLI discovery, 36-artifact manifest, and the refreshed 1,994,904-byte production payload after the CLI change.
- Why: evaluator-facing documents should make evidence easy to score without anchoring judges to participant-authored numbers, and shipped-image metadata must reflect the actual final command bytes.
- Evidence: [FINAL_AUDIT.md](FINAL_AUDIT.md#2026-08-03--final-gap-closure-audit), [production-image-metadata.json](bench/results/production-image-metadata.json), [BENCHMARKS.md](BENCHMARKS.md), and [Decision 21](DECISIONS.md#21-submission-facing-audits-present-evidence-without-numeric-self-grades). As the final release action, `port-mortem-final` is force-moved only after all verification commands and the main push pass; `port-mortem-final-pre-remediation` remains unchanged.
