# Phase 2 parity scope

## Authority and provenance

The behavioral authority is `tinycolor.js` from [bgrins/TinyColor](https://github.com/bgrins/TinyColor) at commit `b49018c9f2dbca313d80d7a4dad25e26143cfe01`. The permitted reference file is exactly 37,520 bytes with SHA-256 `26f14ff1a19408d33c6c44f5f9d6d866ed335ddf6b0ef49d6ff41d485462fb0f`. `differential/reference_manifest.json` records the immutable raw URL, size, digest, and MIT license. The adapter refuses to load any file that does not match both size and digest.

The sibling `original-tinycolor` snapshot is read-only evidence. Preparation copies its verified `tinycolor.js` into ignored cache storage when available; CI downloads only the commit-pinned raw URL and verifies the same evidence before use.

## Compared behavior

The differential contract covers parsing validity and detected format; alpha; RGB, percentage RGB, HSL, and HSV numeric conversions; brightness, luminance, dark/light classification; names; compressed and uncompressed RGB/RGBA hex; default and explicit string formats; legacy filters including `gradientType`; modification operations and repeated modification sequences; mixing; readability, `isReadable`, and `mostReadable`; complement, analogous, monochromatic, split-complement, triad, and tetrad palettes; and the Go `polyad` equivalents for sizes three and four.

Inputs include every CSS name and alias exported by the pinned reference in multiple case forms, every three-digit hexadecimal value, alpha-bearing hex, functional RGB/HSL/HSV forms, whitespace and case variants, boundary and out-of-range numbers, malformed strings, paired colors, readability thresholds, and deterministic generated combinations.

## JSONL request and response schema

Both adapters accept one JSON object per line. `op` is required. `input` is the primary string; optional fields are `other`, `amount`, `format`, `level`, `size`, `includeFallbackColors`, `gradientType`, `results`, `slices`, `repeat`, and `colors`. `repeat` is limited to 1–10,000. Negative palette counts and unsupported operations produce deterministic `invalid_request` errors. Malformed JSON and empty lines use `invalid_json` and `empty_request` without terminating later requests.

Color responses include `valid`, `format`, `alpha`, numeric `rgb`, `percentageRgb`, `hsl`, and `hsv`; compressed/uncompressed `hex`, `hex3`, `hex4`, and `hex8`; hash-prefixed variants; default/detected `string`; every explicit format under `formats`; optional `requestedString`; `name`; `brightness`; `luminance`; `dark`; and `light`. Palettes return an ordered `colors` array of the same records. Other operations return `filter`, `readability`, or `readable`. Errors return `error.code` plus diagnostic `error.message`.

## Comparison policy

Strings, booleans, integers, error codes, object keys, array lengths, and array ordering are exact. Finite floating-point values use a combined absolute/relative tolerance of `1e-12`. NaN and infinities are never serialized by the request contract. Adapter error messages are diagnostic and excluded from equivalence; stable error codes are exact.

The two schema normalizations are representational only: JavaScript `getFormat() === false` becomes an empty string, and `toName() === false` becomes JSON `null`. No color, conversion, rounding, palette, or string result is normalized.

“Zero unexpected mismatches” means every completed request in the named summaries produced equivalent structured output under this field policy, with no crash, timeout, missing response, or malformed response. It does not cover excluded APIs or unexecuted inputs and is not a mathematical proof.

## Intentional exclusions

- The pinned public prototype does not expose its internal generic `polyad` helper. Sizes three and four are compared through the public `triad` and `tetrad` methods. Other Go-only polyad sizes are excluded from parity and return a structured reference-adapter error.
- JavaScript object-input constructors and plugin extension hooks are excluded because the production Go parsing API accepts strings.
- Browser/global-module packaging behavior, DOM behavior, bundler behavior, and mutation/object-identity semantics are outside the native library contract.
- Error message prose is excluded; only stable error codes are compared.
- `tinycolor.random()` is nondeterministic and is excluded from exact comparison. No seeded random implementation is substituted in either adapter.

The JavaScript adapter and JavaScript benchmarks are test-only tooling under `differential/` and `bench/`. Production Go packages and the Go CLI neither embed nor execute JavaScript.
