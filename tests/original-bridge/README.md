# Unchanged original-suite bridge

This directory is test tooling only. `runner.cjs` verifies the pinned upstream `test.js` SHA-256, copies those exact bytes to a disposable directory, places `bridge.mjs` at the unchanged test's expected `./mod.js` import, builds the native Go JSONL CLI, runs bridge regression tests, and executes the original Deno assertions. It hashes the source and copied test again after execution and always removes the temporary directory.

The facade is deliberately limited to constructor wrapping, input serialization, synchronous process invocation, response deserialization, TinyColor method-name mapping, and the mutation-shaped JavaScript object expected by the historical tests. Parsing, conversion, formatting, modification, palette, equality, alpha normalization, filtering, and readability results come from the native Go CLI. Each CLI invocation appends its operation name to a disposable trace, providing a delegation count without changing test assertions.

Production remains the `tinycolor` Go package and `cmd/tinycolor`. Neither imports this directory, Node, Deno, or JavaScript.

Run on Windows:

```powershell
.\tests\original-bridge\run.ps1
```

Run on Linux/macOS:

```sh
sh tests/original-bridge/run.sh
```

Or run in the pinned test-only toolchain (mount the protected snapshot only when it exists):

```sh
docker build -f tests/original-bridge/Dockerfile -t tinycolor-original-bridge .
docker run --rm -v "$PWD:/src:ro" -v "$(dirname "$PWD")/original-tinycolor:/original:ro" tinycolor-original-bridge --original /original
```

When `../original-tinycolor/test.js` is unavailable (as in a clean clone), the runner downloads `test.js` from commit `b49018c9f2dbca313d80d7a4dad25e26143cfe01` and requires the same recorded hash before using it.
