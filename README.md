# TinyColor Go Port Mortem

An idiomatic, standard-library-only Go resurrection of [TinyColor](https://github.com/bgrins/TinyColor) for Port Mortem 2026 — Code Resurrection, Track F (JavaScript → Go).

The protected source snapshot is associated with upstream commit `b49018c9f2dbca313d80d7a4dad25e26143cfe01`. Its portable Deno 1.46.3 baseline is 45 passed, 0 failed, and 1 ignored. Provenance, commands, and original test hashes are retained in [ORIGINAL_BASELINE.md](ORIGINAL_BASELINE.md).

## Status

Phase 1 implements the native Go package, JSONL CLI, tests, fuzz-safe foundations, container build, and CI. Full JavaScript-versus-Go differential parity validation is deliberately pending a later phase; this repository does not claim complete behavioral parity yet.

Implemented behavior includes:

- 3/4/6/8-digit hex, RGB(A), percentage RGB(A), HSL(A), HSV(A), CSS names, and `transparent`
- TinyColor-compatible permissive functional separators, input clipping, alpha normalization, detected-format tracking, and invalid-black values
- RGB, percentage RGB, HSL, HSV, hex, alpha-hex, CSS-name, and detected-format output
- brightness, WCAG luminance, dark/light classification, equality, and alpha updates
- lighten, brighten, darken, saturate, desaturate, greyscale, and hue spin
- mix, complement, analogous, monochromatic, split-complement, triad, tetrad, polyad, readability, and most-readable operations
- a native JSON Lines adapter for future differential testing

## Requirements and commands

Go 1.26 or newer is expected. No Node, Deno, browser, cgo, or JavaScript runtime is required by the Go package or CLI.

```sh
make build
make test
make verify
```

Equivalent direct commands are:

```sh
go vet ./...
go test ./...
go test -race ./...
go build -trimpath -o bin/tinycolor ./cmd/tinycolor
```

Windows users can run the complete local check with:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File .\scripts\verify.ps1
```

The script uses the host Go toolchain when it can execute it. If Windows Application Control blocks Go's unsigned internal tools, the script falls back to the official `golang:1.26-alpine` container, runs the same format/vet/test/build checks there, and still cross-compiles `bin/tinycolor.exe`.

## Package usage

```go
package main

import (
	"fmt"

	"github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/tinycolor"
)

func main() {
	red := tinycolor.Parse("hsl(0, 100%, 50%)")
	blue := red.Spin(240)
	fmt.Println(red.HexString(), blue.RGBString())
}
```

`Color` has value semantics: transformations return a new value. `Parse` mirrors TinyColor by returning an invalid black color for malformed input; `ParseStrict` additionally returns `ErrInvalidInput` for Go callers that prefer explicit error handling.

## Native JSONL CLI

Build and stream one JSON object per input line:

```sh
go build -trimpath -o bin/tinycolor ./cmd/tinycolor
printf '%s\n' '{"op":"inspect","input":"#ff000080"}' | ./bin/tinycolor
```

PowerShell example:

```powershell
'{"op":"mix","input":"red","other":"blue","amount":50}' | .\bin\tinycolor.exe
```

Supported `op` values are `inspect`, `lighten`, `brighten`, `darken`, `saturate`, `desaturate`, `greyscale`, `spin`, `mix`, `readability`, `isReadable`, `mostReadable`, `complement`, `analogous`, `monochromatic`, `splitComplement`, `triad`, `tetrad`, and `polyad`.

Common request fields:

- `input`: primary color string
- `other`: second color for mix/readability operations
- `amount`: modification, spin, or mix amount
- `level` and `size`: WCAG options (`AA`/`AAA`, `small`/`large`)
- `results` and `slices`: palette controls
- `colors` and `includeFallbackColors`: most-readable candidates and fallback policy

Successful single-color operations return the same stable inspection object as `inspect`. Palette operations return `{"colors":[...]}`. Readability operations return `readability` or `readable`. Each malformed or unsupported request returns `{"error":{"code":"...","message":"..."}}`; a malformed line does not prevent safe processing of later lines. Standard output contains JSON responses only, and fatal stream diagnostics go to standard error.

## Known differences and validation boundary

- JavaScript transformations mutate a TinyColor instance; Go transformations return independent values.
- JavaScript object inputs are represented by typed Go constructors rather than dynamic maps.
- `ParseStrict` is a Go-specific error-returning convenience in addition to invalid-color semantics.
- The legacy gradient filter helper supports the ordinary two-color form but not TinyColor's constructor-only `gradientType` option.
- Differential testing against the canonical JavaScript implementation and long-running fuzz evidence remain Phase 2 work.

## Attribution, license, and AI assistance

The original TinyColor project is by Brian Grinstead and contributors and is MIT licensed. This port retains the MIT license in [LICENSE](LICENSE).

OpenAI Codex assisted with source analysis, implementation, tests, and documentation. All generated work is subject to repository review and the reproducible verification commands above; AI assistance is not evidence of behavioral parity.
