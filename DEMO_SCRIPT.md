# Five-minute demo script

Estimated duration: **4 minutes 50 seconds** at a normal presentation pace. Commands are prepared before recording; terminal output may be pre-generated from the committed evidence where noted.

## 0:00–0:30 — Problem and source

**Show:** README first screen, then `ORIGINAL_COMMIT.txt`.

**Say:** “TinyColor is a compact JavaScript color library whose permissive parsing and legacy formatting contain more compatibility detail than its size suggests. For Port Mortem Track F, I resurrected commit `b49018c…` as a native Go package and streaming CLI. The goal was observable compatibility inside a declared scope, backed by reproducible evidence rather than a universal-equivalence claim.”

## 0:30–1:10 — Native architecture and no-wrapper proof

**Show:** `ARCHITECTURE.md` diagram, `go.mod`, and production `Dockerfile`.

```sh
go list -m all
go test ./tests/port -run TestGoSourcesHaveNoUnsafeOrRuntimeEscapeHatches -count=1
```

**Expected:** only this Go module is listed; safety test reports `ok`.

**Say:** “Production is the `tinycolor` Go package plus `cmd/tinycolor`. The module has no third-party requirements. The safety audit rejects `unsafe`, cgo, and JavaScript runtimes. Node appears only across this test boundary, where it runs the hash-gated original. The scratch Docker image copies one statically built Go executable, so this is not a wrapper or proxy.”

## 1:10–2:00 — Build and CLI

```sh
docker run --rm -v "$PWD:/work" -w /work golang:1.22.12-bookworm sh -c '
  go version &&
  go test ./... &&
  go build -buildvcs=false -trimpath -o bin/tinycolor-go122 ./cmd/tinycolor
'
go build -trimpath -o bin/tinycolor ./cmd/tinycolor
printf '%s\n' \
  '{"op":"inspect","input":"hsl(270, 50%, 40%)"}' \
  '{"op":"mix","input":"red","other":"blue","amount":50}' \
  '{"op":"mostReadable","input":"#777","colors":["#000","#fff"]}' \
  | ./bin/tinycolor
```

**Expected:** the container reports Go 1.22.12 and passes the full Go suite and native build; the local CLI emits three JSON lines. The first is valid purple, mix has hex `800080`, and most-readable returns black.

**Say:** “The supported Go 1.22 floor is exercised in the official Go 1.22.12 container before the native persistent CLI is built locally. The CLI parses a permissive HSL input, mixes red and blue, and selects a readable foreground without starting a new process per request. The same behavior is available through the typed Go API. Transformations return values rather than mutating shared JavaScript objects.”

## 2:00–3:10 — Original tests and differential evidence

**Show:** `ORIGINAL_BASELINE.md`, `DIFFERENTIAL_REPORT.md`, and `PARITY_SCOPE.md`.

```sh
node scripts/verify-original-integrity.cjs
docker build -f tests/original-bridge/Dockerfile -t tinycolor-original-bridge .
docker run --rm -v "$PWD:/src:ro" tinycolor-original-bridge
make differential-smoke
```

**Expected:** `files=29`, the fingerprint ending `d65b41`, and five test hashes. The direct bridge's six regression tests pass, the unchanged original suite reports 45 passed, 0 failed, and 1 ignored, and its trace records 3,786 native Go CLI calls. The differential smoke then completes 4,653 curated plus 5,000 generated requests with zero mismatches, timeouts, crashes, or malformed responses.

**Say:** “The direct test-only bridge runs the hash-pinned, unchanged upstream assertions under Deno 1.46.3 and delegates their operations to the native Go CLI: 45 passed, zero failed, one ignored, with 3,786 recorded delegations. Its 29-file fingerprint and five test hashes still match. The differential coordinator separately sends identical deterministic requests to persistent Node-reference and Go processes. Visible strings, channels, keys, lengths, and order compare exactly; only finite model floats use a narrow `1e-12` rule. Eight committed runs cover 559,306 requests, deep and regression-fragile evidence brings that subtotal to 768,055, and the fresh bug hunt brings the grand total to 1,333,591, with zero unexpected mismatches, crashes, timeouts, or malformed responses. That statement applies only to the documented scope.”

## 3:10–4:00 — Fuzzing, fixes, and decisions

**Show:** `differential/FIXED_MISMATCHES.md`, `FUZZ_REPORT.md`, and headings in `DECISIONS.md`.

**Say:** “The harness found five real Go defects: invalid-color modifications reset channels; object percentage staging lost JavaScript intermediates; a near-half percentage rounded up; exponent notation changed repeated desaturation hue; and decimal HSV/HSL components were treated as percentages instead of ratios. Each fix has a native regression and a curated request. Seven native fuzz targets then completed 25,586,709 executions without failure. The decision log explains private float channels, value semantics, permissive parsing, explicit JavaScript rounding, ordered aliases, and the pinned reference.”

## 4:00–4:40 — Benchmarks and operational metrics

**Show:** `BENCHMARKS.md`, Operational metrics table.

```sh
make operational-metrics
```

**Expected:** paths for `operational.json`, the regenerated benchmark report, and a verified evidence manifest. Use the committed table during the recording if the run would take too long.

**Say:** “Both adapters receive the same 16-request mix, equal warm-ups, and five measured persistent runs. Startup is separate. In this Linux container environment, median startup was 68.669 milliseconds for Node and 30.515 for Go. Median request latency was 110.275 versus 79.846 microseconds; median throughput was 7,602 versus 9,354 requests per second; peak RSS was 63.07 versus 8.79 MiB. These are single-machine directional results.”

## 4:40–5:00 — Limitations and close

```sh
make verify
```

**Say:** “Dynamic object inputs, plugins, browser identity, random output, and generic non-triad or tetrad polyads are excluded. An evaluator can start with one verification command or follow the recorded fresh-clone Docker path. The result is a native Go resurrection with a narrow, inspectable claim and evidence that can be rerun.”

## Recording fallback

If Docker image pulls, reference download, differential startup, or operational metrics are slow, show the command, stop it, and display the corresponding committed JSON/Markdown evidence. Do not edit output or claim that a skipped live command just passed; say it was previously recorded and point to its hash in `EVIDENCE_MANIFEST.json`.

## Claims to avoid

Do not say “perfect,” “flawless,” “100% parity,” “mathematically identical,” “universally faster,” or “production-proof.” Say: “Zero unexpected mismatches were observed across the documented tested scope.”
