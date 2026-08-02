# Architecture

## Boundary and components

```mermaid
flowchart LR
    subgraph Production["Production: native Go only"]
        Library["tinycolor package"]
        CLI["cmd/tinycolor JSONL CLI"]
        CLI --> Library
    end

    subgraph TestOnly["Test-only parity system"]
        Corpus["curated corpus"]
        Generator["deterministic SplitMix64 generator"]
        Coordinator["Go differential coordinator"]
        Reference["Node adapter + hash-gated TinyColor"]
        Minimizer["reproducer + mismatch minimizer"]
        OriginalTests["unchanged Deno test.js"]
        Bridge["test-only synchronous API facade"]
        Corpus --> Coordinator
        Generator --> Coordinator
        Coordinator --> Reference
        Coordinator --> CLI
        Coordinator --> Minimizer
        OriginalTests --> Bridge
        Bridge --> CLI
    end

    Coordinator --> Evidence["JSON/Markdown reports + evidence manifest"]
    CI["GitHub Actions: verify + compatibility + differential + bridge + Docker"] --> Production
    CI --> TestOnly
    Docker["scratch production image"] --> CLI
```

The production boundary contains only the Go package and Go CLI. It has no dependency on Node, Deno, JavaScript source, an embedded engine, cgo, or `unsafe`. The CLI calls the Go package directly and is therefore a native implementation rather than a wrapper around TinyColor.

## Production

`tinycolor/` owns parsing, normalized color values, conversion, output formatting, named colors, modifications, combinations, readability, and palettes. The package uses the Go standard library only. Its `Color` type has private floating-point channels and value semantics, so transformations preserve precision while returning independent values.

`cmd/tinycolor/` provides a persistent JSON Lines protocol for demonstrations and differential testing. Each request is independently decoded and dispatched to native package methods. Stable error codes allow exact comparison while diagnostic prose remains outside the parity contract. A scanner limit rejects lines larger than 1 MiB.

The production `Dockerfile` builds with `CGO_ENABLED=0`, strips the native executable, and copies only that executable into a `scratch` image. Neither Node nor reference JavaScript exists in the final image.

## Test-only parity system

`differential/reference_adapter.cjs` invokes the pinned upstream `tinycolor.js` directly. It verifies the reference file's 37,520-byte size and SHA-256 before loading it. Preparation uses the protected sibling snapshot when available or downloads the immutable commit-specific raw URL; both paths apply the same checks, and the reference is cached only in ignored storage.

`internal/differential/` is a Go coordinator that starts persistent reference and target processes, sends identical requests, applies per-response deadlines, classifies failures, and waits for child processes during shutdown or timeout. Its comparison policy is exact for visible strings, integers, booleans, keys, lengths, and ordering; finite floating-point fields use combined absolute/relative tolerance `1e-12`.

`tests/original-bridge/` is a separate, test-only direct-assertion path. Its runner hash-gates and byte-copies upstream `test.js` into a temporary directory, installs the reviewed facade at the unchanged `./mod.js` import, builds the native CLI, and runs Deno. The facade maps the synchronous JavaScript API to native CLI requests; all color results are deserialized Go responses. Regression tests cover real delegation, malformed responses, process failure, cleanup, and an adaptation-function/prohibited-helper audit.

The committed curated corpus expands all pinned CSS names and all 4,096 three-digit hex strings, plus reviewed parsing, formatting, operation, palette, filter, invalid, and regression boundaries. A repository-defined SplitMix64 generator makes generated cases reproducible by seed without checking in a giant corpus.

If a mismatch occurs, the runner assigns a stable signature, retries it three times, minimizes string inputs, and writes ignored raw evidence with a recorded hash. Confirmed implementation defects are promoted to native regression tests and curated cases. Compact passing summaries remain committed.

## Verification and evidence

The `verify` CI job checks formatting, vet, unit tests, the race detector, coverage, the native build, CLI smoke behavior, and forbidden imports. A compatibility matrix repeats module, format, vet, test, and build checks on Go 1.22.x and 1.26.x. The `differential` job preserves the pinned-reference comparison. The bridge job runs all unchanged upstream assertions in its pinned test-only container. The Docker job builds and smokes the production image, reports size, exports the container, separates Docker-injected mount entries, and verifies that the image-owned filesystem contains only `/tinycolor`, with no shell, package manager, Node, Deno, or JavaScript. Workflow permissions are read-only.

Evidence renderers derive `DIFFERENTIAL_REPORT.md`, `BENCHMARKS.md`, and `EVIDENCE_MANIFEST.json` from machine-readable summaries. `scripts/verify-evidence-manifest.cjs` independently recalculates every committed evidence size and SHA-256.
