# Resurrecting TinyColor: from permissive JavaScript to native Go

TinyColor is a good resurrection target precisely because it looks simple. Its public job—parse colors, convert models, format strings, and apply transformations—fits in a compact source file. Its compatibility surface does not. Years of JavaScript behavior are encoded in permissive input matching, coercion, rounding, percentage staging, named-color aliases, mutation, and old browser filter strings. A credible port therefore needed more than familiar color equations; it needed an explicit way to decide whether the Go program behaved like the chosen original.

This project uses TinyColor commit `b49018c9f2dbca313d80d7a4dad25e26143cfe01` as its authority. The result is a standard-library-only Go package and a persistent JSON Lines CLI. Node and the original JavaScript exist only in a test harness. The production artifact neither embeds nor invokes the source language.

## Translating semantics, not syntax

Go and JavaScript make different default choices. JavaScript accepts dynamic constructor inputs, mutates object instances, coerces strings and numbers, and exposes IEEE-754 behavior through formatting functions such as `Math.round`, `parseInt`, and number-to-string conversion. Go encourages typed inputs, explicit errors, value semantics, and direct numeric conversion. Copying formulas line by line would still miss visible behavior.

The port keeps private `float64` RGB and alpha channels. Public snapshots prevent callers from bypassing clipping, while conversions retain fractional intermediates until an observable boundary. Transformations return a new `Color` instead of mutating the receiver. That is an intentional Go API difference: callers can safely reuse the original value, and ordinary concurrent reads do not alias mutable state.

Parsing is deliberately permissive. TinyColor accepts whitespace where stricter CSS parsers might demand punctuation, tolerates optional parentheses in functional forms, clips out-of-range channels, normalizes alpha, and returns an invalid black object instead of throwing. Small RE2-compatible expressions reproduce the canonical grammar without importing a general CSS parser. `Parse` retains invalid-black behavior; `ParseStrict` adds an idiomatic error-returning option for Go trust boundaries.

## Rounding, percentages, and exponent notation

Rounding was one of the sharpest compatibility edges. Go's `math.Round` is not an automatic replacement for JavaScript `Math.round`, especially for negative halves used by `brighten`. Even the familiar `floor(x + 0.5)` can be wrong: adding `0.5` to a value immediately below half can round the intermediate to exactly one. The port instead inspects the fractional component before choosing the adjacent integer.

TinyColor also stages percentage conversion through JavaScript object construction and string conversion. Collapsing multiplication, truncation, and division into one algebraically equivalent Go expression can change a later HSL value or formatted percentage. The implementation preserves those stages explicitly: multiply, convert using the shortest decimal representation, apply TinyColor's percentage truncation and maximum rule, then divide.

An even less obvious edge appeared after repeated desaturation. A tiny saturation residue was represented by JavaScript in exponent notation. TinyColor passed that number to `parseInt`, which consumed the leading decimal digit before the exponent; a direct Go numeric truncation produced zero. That changed an otherwise achromatic color's retained hue. A local compatibility helper now models the relevant number-to-string plus leading-decimal parsing behavior.

These helpers are not general attempts to emulate JavaScript. Each is narrow, documented, and attached to an observable TinyColor boundary.

## Preserving the original tests

The upstream source snapshot is strictly read-only. Its expected commit is recorded separately because the downloaded snapshot has no `.git` metadata. A verifier hashes an explicit, historically ordered set of all 29 files into fingerprint `a45cdee6…d65b41` and independently validates all five original test files.

The original Deno suite was run without changing its lockfile, tests, or configuration: 45 passed, zero failed, and one was ignored under Deno 1.46.3. The historical full build has a separately recorded mutable remote dependency/lock-integrity problem. That external build issue is not disguised as a port failure, and the original files were not edited to work around it.

## A pinned reference instead of a moving target

Differential testing is only meaningful when the reference is exact. The test manifest records the upstream repository, commit, immutable raw URL, path, byte size, SHA-256, and license. Preparation can copy the matching file from the protected sibling snapshot or download the commit URL, but both paths verify 37,520 bytes and SHA-256 `26f14ff1…62fb0f`. The Node adapter repeats the check immediately before loading the file. Any drift fails closed.

The downloaded JavaScript remains in ignored cache storage. It is never linked into the Go package, copied into the production image, or treated as a runtime dependency.

## Differential architecture

A native Go coordinator launches two persistent processes: the test-only Node reference adapter and the Go JSONL CLI. It sends an identical request to each and reads one structured response with a per-response deadline. Process exit, timeout, missing output, malformed JSON, and semantic mismatch have distinct counters. Child processes are explicitly terminated and waited during timeout and shutdown.

The current curated configuration expands to 4,653 requests. It includes all 149 exported CSS names in multiple case forms, every 4,096 three-digit hex value, and reviewed parsing, alpha, malformed, formatting, filter, readability, operation, palette, and regression boundaries. A repository-defined SplitMix64 stream generates additional cases so a seed has the same meaning across Go versions and platforms.

Comparison is intentionally strict. Visible strings, names, validity, format, error codes, booleans, rounded channels, object keys, array length, and palette ordering must match exactly. Finite HSL, HSV, alpha, and luminance fields use combined absolute and relative tolerance `1e-12`. Only two representational schema normalizations are permitted: JavaScript false format becomes an empty string, and false name becomes JSON null. Error message prose is diagnostic; stable error codes remain exact.

A mismatch is assigned a stable path/category signature, retried three times, and passed through deterministic minimization. Raw discovery evidence is ignored but its size and hash are recorded. Confirmed implementation defects are promoted to both native regression tests and curated requests.

## Five defects the harness found

The first bug affected invalid colors after modification. Go normalization reconstructed an invalid value and reset its channels to black, while TinyColor retained `valid=false` but still changed the channels. The fix normalizes through a valid temporary value, then restores validity.

The second involved object-model percentage staging. A collapsed Go calculation lost an intermediate decimal truncation, producing `0.0691` where the reference retained `0.069`, with a related visible percentage boundary.

The third was near-half percentage rounding. The extra addition in `floor(x+0.5)` converted a just-below-half intermediate into an exact integer, changing a displayed percentage. Fraction-first JavaScript rounding fixed it.

The fourth involved exponent-notation residue after repeated desaturation. JavaScript's string-mediated `parseInt` retained a leading `1`; direct Go truncation produced zero and changed hue. The narrow compatibility helper described above fixed the difference.

The fifth appeared in decimal HSV/HSL parsing during the internal self-audit. TinyColor treats saturation, value, and lightness components at or below one as ratios before percentage bounding, while Go had treated those decimal tokens as already-percentage values. A model-unit compatibility helper now performs the ratio conversion for those components while leaving hue in degrees.

An early curated `polyad(5)` mismatch was different: the pinned public JavaScript prototype exposes only triad and tetrad, so comparing it to the Go extension was a harness-scope error. It was removed from parity claims and documented rather than mislabeled as an upstream or port defect.

The historical Phase 2 campaigns first completed 454,651 requests. After the 2026-08-03 reconciliation reran every committed summary at HEAD, eight deterministic runs contain 559,306 requests—9,306 curated and 550,000 generated. The separately reported deep and regression-fragile campaigns bring that subtotal to 768,055; the fresh 500,000-case generated plus 65,536-case fragile bug hunt at seed `2026080301` brings the grand total to 1,333,591. Every subtotal has zero unexpected mismatches, crashes, timeouts, or malformed responses. This is strong evidence inside the comparison contract, not a proof for every string or runtime state; the fresh run found no divergence that could honestly be reported as an upstream defect.

## Fuzzing beyond the reference corpus

Seven native Go fuzz targets cover parser non-panics, RGB/HSL and RGB/HSV round trips, hex round trips, alpha bounds, operation bounds, and formatter reparsing. Each ran for 30 seconds in the pinned Linux container. Together they executed 25,586,709 cases without producing a minimized failure. The built-in seed corpus is committed; machine-local fuzz cache is not.

Differential generation and native fuzzing complement each other. The reference harness checks compatibility on structured operations. Native fuzzing searches broader invariants and panic boundaries without requiring JavaScript to classify every random byte string.

## Benchmarking without mixing boundaries

Performance is reported as evidence, not parity. In-process Go benchmarks and equivalent Node workloads use fixed inputs and five measured repetitions, but their object and optimization models differ, so ratios are directional.

Persistent JSONL measurements keep each adapter alive and exclude process startup. A new operational tool uses the same 16-request mix, 1,000 warm-up requests per fresh process, 5,000 sequential measured requests, and five repetitions. It records per-request p50, p90, p95, p99, and maximum latency plus per-repetition throughput. Separate 20-run startup measurements span spawn through the first complete response. RSS comes from Linux `/proc/<pid>/status` after warm-up and measurement; executable and Docker image sizes are measured directly.

On the historical 2026-08-01 Docker Desktop laptop run, the Go adapter showed 30.515 ms median startup, 79.846 µs median request latency, 9,354 requests/s median throughput, and 8.79 MiB peak RSS. The Node reference measured 68.669 ms, 110.275 µs, 7,602 requests/s, and 63.07 MiB. The unstripped Go benchmark binary was 3,508,392 bytes. After the CLI discoverability change, the stripped scratch image's stable, uncompressed `/tinycolor` payload is 1,994,904 bytes; compressed Docker store sizes are not used as the cross-environment metric. Scheduler load, JIT warm-up, garbage collection, thermal state, and virtualization all limit generalization.

## Lessons and reproducibility

The main lesson is that language-port correctness lives at observable boundaries. Algebraically equivalent math, idiomatic conversion, or stricter parsing can all be behavior changes. Compatibility helpers should therefore be small and named, and each discovered edge should become permanent evidence.

The second lesson is that provenance matters as much as test count. A moving npm package or default branch would make results ambiguous. Commit, size, hash, deterministic seeds, compact summaries, and an evidence manifest make the work reviewable later.

An evaluator can clone the public repository, run `make verify`, prepare the pinned reference, execute a 5,000-case differential smoke suite, and build the scratch image. A documented Windows script selects an official-Go-container fallback when Application Control blocks unsigned compiler helpers. The full clean-clone transcript records both that honest environmental failure and the successful isolated route.

## Limits of the resurrection

The Go API does not reproduce JavaScript mutation identity, dynamic object constructors, plugin hooks, browser/global packaging, or DOM behavior. Upstream random-color output is nondeterministic and excluded from exact comparison. Only public triad and tetrad behavior can serve as the reference for Go polyad sizes three and four; other sizes are Go extensions. Error prose is not a compatibility surface. Finally, no finite deterministic corpus or time-bounded fuzz run proves universal equivalence. The project's claim is narrower: zero unexpected mismatches were observed across the documented tested scope.
