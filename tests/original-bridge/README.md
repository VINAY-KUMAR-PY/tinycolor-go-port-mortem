# Unchanged original-suite bridge

This directory is test tooling only. `runner.cjs` verifies the pinned upstream `test.js` SHA-256, copies those exact bytes to a disposable directory, places `bridge.mjs` at the unchanged test's expected `./mod.js` import, builds the native Go JSONL CLI, runs bridge regression tests, and executes the original Deno assertions. It hashes the source and copied test again after execution and always removes the temporary directory. The protected `test.js` remains byte-for-byte unchanged.

The upstream test imports `https://deno.land/std@0.168.0/testing/asserts.ts`. Deno 1.46.3 generated the committed `vendor/` graph and `vendor/import_map.json`; `deno_vendor_manifest.json` pins the exact five-file set, byte sizes, and SHA-256 values, including entrypoint SHA-256 `51353e79437361d4b02d8e32f3fc83b22231bc8f8d4c841d86fd32b0b0afe940`. `verify-deno-vendor.cjs` and the runner fail closed on a missing, extra, resized, or rehashed vendor file. The runner passes `--import-map`, `--cached-only`, and `--no-check`: the first two prevent a deno.land fallback, while `--no-check` prevents Deno from downloading `@types/node` solely to type-check the test-only MJS bridge. Runtime parsing and all 46 upstream assertions still execute normally.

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

For a network-restricted evaluation, prepare the hash-gated `test.js` cache once while the sibling protected snapshot or network is available, then disconnect and run the bridge:

```sh
node tests/original-bridge/prepare-offline.cjs
docker build -f tests/original-bridge/Dockerfile -t tinycolor-original-bridge .
docker run --rm --network none -v "$PWD:/src:ro" tinycolor-original-bridge
```

`prepare-offline.cjs` first verifies every committed Deno vendor byte, then obtains `test.js` only from an explicitly supplied original directory, the protected sibling snapshot, an existing cache, or the immutable commit URL, in that order. It refuses to cache a hash mismatch. After that preparation, the final `docker run --network none` needs neither GitHub nor deno.land.
