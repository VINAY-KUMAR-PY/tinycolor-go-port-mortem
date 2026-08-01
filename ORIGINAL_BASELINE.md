# Original TinyColor baseline

## Provenance

- Source repository: https://github.com/bgrins/TinyColor
- Local source directory: `../original-tinycolor`
- Local Git metadata: absent
- Source status: downloaded source snapshot; `git rev-parse HEAD` and `git status --short` were not applicable and were not run
- Expected upstream commit: `b49018c9f2dbca313d80d7a4dad25e26143cfe01`
- Commit verification limitation: the expected commit is recorded from the kickoff information but cannot be proven from this snapshot alone because `.git` metadata is absent
- Baseline timestamp: `2026-08-01T15:29:25.505+05:30`
- Time zone: India Standard Time

## Environment

- Operating system: Microsoft Windows 11 Home Single Language, version 10.0.26200, build 26200, 64-bit
- Deno version: unavailable (`deno` was not installed or not on `PATH`)
- Go version: unavailable (`go` was not installed or not on `PATH`)
- Git version: 2.54.0.windows.1

## Directory structure

```text
original-tinycolor/
|-- .github/
|   `-- workflows/
|       `-- deno.yml
|-- demo/
|   |-- demo.css
|   `-- server.jsx
|-- dist/
|   `-- tinycolor-min.js
|-- npm/
|   |-- cjs/
|   |   |-- package.json
|   |   |-- test.js
|   |   |-- test_template.js
|   |   `-- tinycolor.js
|   |-- dist/
|   |   `-- tinycolor-min.js
|   |-- esm/
|   |   |-- package.json
|   |   |-- test.js
|   |   |-- test_template.js
|   |   `-- tinycolor.js
|   |-- deno_asserts@0.168.0.mjs
|   |-- LICENSE
|   |-- package-lock.json
|   |-- package.json
|   |-- README.md
|   `-- tinycolor.js
|-- .gitignore
|-- build.js
|-- deno.json
|-- deno.lock
|-- index.html
|-- LICENSE
|-- mod.js
|-- README.md
|-- test.js
`-- tinycolor.js
```

The snapshot contained 29 files before and after the verification attempt.

## Source files and approximate LOC

Physical line counts were measured without changing the files.

| File | Role | Physical lines |
| --- | --- | ---: |
| `mod.js` | Canonical ES module implementation | 1,156 |
| `build.js` | Build and package-generation script | 92 |
| `tinycolor.js` | Generated legacy UMD distribution | 1,130 |
| `npm/cjs/tinycolor.js` | Generated CommonJS distribution | 1,131 |
| `npm/esm/tinycolor.js` | Generated ESM distribution | 1,125 |
| `demo/server.jsx` | Demo server | 118 |

The canonical implementation is approximately 1,156 source lines. Generated distribution copies are listed separately and are not added to that estimate.

## Test files

- `test.js` — canonical Deno test suite
- `npm/cjs/test.js` — generated CommonJS test suite
- `npm/cjs/test_template.js` — CommonJS test wrapper template
- `npm/esm/test.js` — generated ESM test suite
- `npm/esm/test_template.js` — ESM test wrapper template

The Deno configuration excludes the `npm` directory from normal `deno test` discovery.

## Build configuration

- `deno.json` defines `test`, `dev`, `coverage`, `serve`, `test-npm`, `build`, `publish`, and `publish-beta` tasks.
- `deno.lock` pins Deno dependencies.
- `build.js` uses Rollup, Babel, and Terser; it regenerates root and `npm` distribution/test files.
- `npm/package.json` defines the npm package metadata and runs both CommonJS and ESM tests.
- `npm/package-lock.json` pins npm dependencies.
- `.github/workflows/deno.yml` runs `deno task build` in CI with Deno 1.x.

## License

MIT License. The copyright notice names Brian Grinstead. The license text was copied unchanged into this scaffold's `LICENSE` file.

## Available test and verification commands

| Command | Definition or purpose |
| --- | --- |
| `deno task test` | Runs `deno test` |
| `deno task dev` | Runs `deno test --watch test.js` |
| `deno task coverage` | Runs tests with Deno coverage, creates LCOV/HTML output, and opens the report |
| `deno task test-npm` | Runs `npm install --prefix npm && npm test --prefix npm` |
| `npm test --prefix npm` | Runs `node cjs/test.js && node esm/test.js` |
| `deno task build` | Runs Deno tests, regenerates distributions/tests, installs npm dependencies, and runs npm tests |

## Commands executed and results

### `deno --version`

- Result: failed before a Deno process could start
- Shell exit code: 1
- Observed wall time: 0.4 seconds
- Standard output: empty
- Standard error, complete:

```text
deno : The term 'deno' is not recognized as the name of a cmdlet, function, script file, or operable program. Check
the spelling of the name, or if a path was included, verify that the path is correct and try again.
At line:2 char:1
+ deno --version
+ ~~~~
    + CategoryInfo          : ObjectNotFound: (deno:String) [], CommandNotFoundException
    + FullyQualifiedErrorId : CommandNotFoundException
```

### `deno task test`

- Result: not run because the required Deno availability check failed
- Exit code: not applicable
- Test totals: unavailable; no tests executed
- Execution time: not applicable

### `deno task build`

- Result: not run because the required Deno availability check failed
- Exit code: not applicable
- Build result: unverified
- Test totals: unavailable; no tests executed
- Execution time: not applicable

No test or build success is claimed.

## Test-file SHA-256 hashes

```text
44405c0b10a92cc7b4f00dcbea0dc89036090aeeaddb7da0865bfaafdcfc14c0  npm/cjs/test.js
b9ae2973b0d8527ce52b0ba2473d8e86272e833c797cd40247c57b4c5353a662  npm/cjs/test_template.js
a15512719b7d09523a4a79d1ba8d5a7307a8550e8f9b474bfe9692f4f53b0834  npm/esm/test.js
922f4e57eb60174509f3b2b89e57757e0d59023478b424a97558ec63f8342de3  npm/esm/test_template.js
d3ee551300d47843198f1156f73d3904ca37e8625999977faa06f0825a1e72ec  test.js
```

## Integrity verification

- Pre-run content fingerprint: `a45cdee6bb957c3a9d9519f74efb821f452934cd186b43d25bf33263bbd65b41`
- Post-run content fingerprint: `a45cdee6bb957c3a9d9519f74efb821f452934cd186b43d25bf33263bbd65b41`
- File count before and after: 29
- Result: the original source snapshot remained content-identical

## Warnings and blockers

- The local snapshot has no `.git` metadata, so its commit cannot be locally authenticated.
- Deno is unavailable, so the original Deno tests and build could not be run.
- The Go CLI is unavailable, so the scaffold's `go.mod`, Makefile, and Dockerfile could not be locally verified.
- The upstream build task writes generated files and runs `npm install`; if Deno becomes available, it must be executed in an isolated copy to preserve `original-tinycolor` as read-only.

## Verification attempt 2 — global Deno 2 incompatibility

This attempt was performed on 2026-08-01 after installing the official current Deno and Go distributions. It is retained as an audit trail and is not rewritten as a successful run.

### Runtime versions

- Deno: `deno 2.9.4 (stable, release, x86_64-pc-windows-msvc)`
- Go: `go version go1.26.5 windows/amd64`
- Node: `v24.17.0`
- npm: `11.13.0`

### Protected-original test

- Command: `deno task test`
- Working directory: `original-tinycolor`
- Exit code: 1
- Duration: 5.463 seconds
- Standard output: empty
- Test totals: not emitted; type checking failed before test execution
- Dependency activity: Deno downloaded npm and Deno standard-library dependencies into its default external cache
- Warning: `"files" configuration in "test" was removed in Deno 2, use "include" and "exclude" instead.`
- Failure:

```text
TS2307 [ERROR]: Import "@deno/shim-deno-test" not a dependency
  hint: If you want to use a JSR or npm package, try running `deno add jsr:@deno/shim-deno-test` or `deno add npm:@deno/shim-deno-test`
    at file:///C:/Users/A.vinay%20kumar/Port-Mortem/original-tinycolor/npm/esm/test.js:6:39

error: Type checking failed.
```

Deno 2 ignored the legacy `test.files.exclude` configuration, discovered the generated npm ESM suite, and stopped during type checking. No original file or test was changed to bypass this failure.

### Isolated build with global Deno 2

- Command: `deno task build`
- Working copy: `tinycolor-build-verification-temp`
- Exit code: 1
- Duration: 0.705 seconds
- Result: failed at the initial `deno task test` step with the same Deno 2 configuration/import error
- Deno test totals: not emitted
- npm installation: not reached
- CommonJS tests: not reached
- ESM tests: not reached
- Generated files: 0
- Modified files: 0
- Deleted files: 0
- Temporary copy: deleted successfully

### Go scaffold check during attempt 2

| Command | Exit code | Duration | Result |
| --- | ---: | ---: | --- |
| `go mod tidy` | 0 | 0.117 s | Warning: `"all" matched no packages` |
| `go test ./...` | 1 | 0.062 s | Warning: `"./..." matched no packages`; `no packages to test` |
| `go build ./...` | 0 | 0.067 s | Warning: `"./..." matched no packages` |

`go.mod` did not change, no `go.sum` was created, no dependency was added, and no `.go` implementation file existed.

### Attempt 2 integrity result

- Protected-original fingerprint before and after: `a45cdee6bb957c3a9d9519f74efb821f452934cd186b43d25bf33263bbd65b41`
- Protected-original file count before and after: 29
- All five test-file hashes matched
- Result: `original-tinycolor` remained byte-for-byte unchanged

## Verification attempt 3 — portable Deno 1.46.3

- Verification timestamp: `2026-08-01T16:31:25.600+05:30`
- Global Deno: `deno 2.9.4 (stable, release, x86_64-pc-windows-msvc)`
- Portable Deno: `deno 1.46.3 (stable, release, x86_64-pc-windows-msvc)`
- Go: `go version go1.26.5 windows/amd64`
- Node: `v24.17.0`
- npm: `11.13.0`

### Portable runtime acquisition and verification

- Official release API: `https://api.github.com/repos/denoland/deno/releases/tags/v1.46.3`
- Official archive: `https://github.com/denoland/deno/releases/download/v1.46.3/deno-x86_64-pc-windows-msvc.zip`
- Portable location: `C:\Users\A.vinay kumar\Port-Mortem\.tools\deno-1.46.3\deno.exe`
- Archive size: 42,072,300 bytes
- GitHub release API size: 42,072,300 bytes
- Archive SHA-256: `d9428daa1b3763bdf562054d0fc40832658515b7071c7f7e98d61961adc2d61a`
- Extracted `deno.exe` SHA-256: `15d0a97b5dadbfa632cb773c966d98bd0f48f9add3bc6ad74d78a612ecf0a566`
- Pre-extraction ZIP verification: succeeded; the archive opened cleanly and contained exactly one `deno.exe` entry with an uncompressed size of 107,895,296 bytes
- Published-checksum availability: the v1.46.3 release API exposes no checksum asset or digest, and the conventional official `.zip.sha256sum` URL returned HTTP 404
- Checksum conclusion: the archive SHA-256 was computed and recorded, its size matched official release metadata, and its ZIP structure was validated before extraction; no independent official published SHA-256 was available for comparison
- Portable execution result: exit code 0 and exact version match for Deno 1.46.3

The globally installed Deno executable was not replaced or downgraded. Its before/after SHA-256 remained `4a2757fe99afc2c62c46500c8221cfa0189ac4bfb7064141875ad9c0f04b60ef`, and it continued to report Deno 2.9.4.

### Cache methodology

Both portable-Deno commands used:

```text
DENO_DIR=C:\Users\A.vinay kumar\Port-Mortem\.tools\deno-cache-1.46.3
```

This kept all downloaded dependencies and compilation cache data outside both `original-tinycolor` and the submission repository. The first test populated 87 cache files. `NO_COLOR=1` was also set to keep captured output readable.

### Protected-original pre-test integrity

- File count: 29
- Directory fingerprint: `a45cdee6bb957c3a9d9519f74efb821f452934cd186b43d25bf33263bbd65b41`
- Expected fingerprint match: yes
- Test-hash validation: all five entries in `ORIGINAL_TEST_HASHES.sha256` matched

### Original test command

```powershell
& 'C:\Users\A.vinay kumar\Port-Mortem\.tools\deno-1.46.3\deno.exe' task test
```

- Working directory: `original-tinycolor`
- Exit code: 0
- Duration: 4.218 seconds
- Passed: 45
- Failed: 0
- Ignored: 1
- Total discovered: 46
- Standard error warning: `"files" configuration is deprecated. Please use "include" and "exclude" instead.`
- Dependency/cache activity: required dependencies were downloaded into the isolated `DENO_DIR`

Complete standard output:

```text
running 46 tests from ./test.js
TinyColor initialization ... ok (2ms)
Original input ... ok (0ms)
Cloning color ... ok (0ms)
Random color ... ok (0ms)
Color Equality ... ok (2ms)
With Ratio ... ok (0ms)
Without Ratio ... ok (0ms)
RGB Text Parsing ... ok (0ms)
Percentage RGB Text Parsing ... ok (0ms)
HSL parsing ... ok (0ms)
Hex Parsing ... ok (0ms)
HSV Parsing ... ok (0ms)
Invalid Parsing ... ok (0ms)
Named colors ... ok (0ms)
Invalid alpha should normalize to 1 ... ok (0ms)
toString() with alpha set ... ok (0ms)
setting alpha ... ok (0ms)
Alpha = 0 should act differently on toName() ... ok (0ms)
getBrightness ... ok (0ms)
getLuminance ... ok (0ms)
isDark returns true/false for dark/light colors ... ok (0ms)
isLight returns true/false for light/dark colors ... ok (0ms)
HSL Object ... ok (0ms)
HSL String ... ok (0ms)
HSV String ... ok (0ms)
HSV Object ... ok (0ms)
RGB Object ... ok (0ms)
RGB String ... ok (0ms)
PRGB Object ... ok (0ms)
PRGB String ... ok (0ms)
Object ... ok (0ms)
Color equality ... ok (0ms)
isReadable ... ok (0ms)
readability ... ok (0ms)
mostReadable ... ok (0ms)
Filters ... ok (0ms)
Modifications ... ok (3ms)
Spin ... ok (4ms)
Mix ... ok (4ms)
complement ... ok (0ms)
analogous ... ok (0ms)
monochromatic ... ok (0ms)
splitcomplement ... ok (0ms)
triad ... ok (0ms)
tetrad ... ok (0ms)
polyad ... ignored (0ms)

ok | 45 passed | 0 failed | 1 ignored (30ms)
```

Complete standard error:

```text
Warning: "files" configuration is deprecated. Please use "include" and "exclude" instead.
```

### Isolated full build

```powershell
& 'C:\Users\A.vinay kumar\Port-Mortem\.tools\deno-1.46.3\deno.exe' task build
```

- Working copy: `C:\Users\A.vinay kumar\Port-Mortem\tinycolor-build-verification-temp`
- Exit code: 10
- Duration: 3.638 seconds
- Deno test phase: 45 passed, 0 failed, 1 ignored; 46 total
- npm installation: not reached
- CommonJS npm tests: not reached
- ESM npm tests: not reached
- Generated files: 0
- Modified files: 0
- Deleted files: 0
- Temporary copy deletion: succeeded

The Deno test phase completed successfully, then the build stopped before generation because the current response from a mutable remote dependency no longer matched the snapshot's pinned lockfile hash.

Complete build standard-error result:

```text
Warning: "files" configuration is deprecated. Please use "include" and "exclude" instead.
error: Integrity check failed for remote specifier. The source code is invalid, as it does not match the expected hash in the lock file.

  Specifier: https://esm.sh/@babel/core@7.20.12
  Actual: ef1a16a043907c088bd2ea21076a9ceb54a219c22f4bb9a0bff070f9b564f0a9
  Expected: 3861b5449eef4e85e3d43eb61b5d1a031ceb641f35616a9b33f2751e2e6f5060

This could be caused by:
  * the lock file may be corrupt
  * the source itself may be corrupt

Investigate the lockfile; delete it to regenerate the lockfile or --reload to reload the source code from the server.
```

No lockfile was deleted or regenerated, and no generated output was copied back to the protected original.

### Protected-original post-test integrity

- File count: 29
- Directory fingerprint: `a45cdee6bb957c3a9d9519f74efb821f452934cd186b43d25bf33263bbd65b41`
- Pre/post fingerprint match: yes
- Test-hash validation: all five original test-file hashes still matched
- Result: `original-tinycolor` remained byte-for-byte unchanged

### Go scaffold validation

| Command | Exit code | Duration | Standard output | Standard error/result |
| --- | ---: | ---: | --- | --- |
| `go mod tidy` | 0 | 0.108 s | empty | `go: warning: "all" matched no packages` |
| `go test ./...` | 1 | 0.058 s | empty | `go: warning: "./..." matched no packages`; `no packages to test` |
| `go build ./...` | 0 | 0.068 s | empty | `go: warning: "./..." matched no packages` |

- `go.mod` SHA-256 before and after: `3be087122b9aeacbf33a70c02d146a81c6f46a332648b8f989d0237144de3e58`
- `go.mod` changed: no
- `go.sum` created: no
- Dependencies added: no
- Go implementation files: 0
- Interpretation: this validates only the empty scaffold behavior; it is not a Go implementation success claim

### Attempt 3 conclusion

- The original Deno test suite passes under its compatible Deno 1.x runtime.
- The full upstream build remains blocked by a reproducible remote-dependency lock integrity mismatch before npm installation or package tests.
- The failure is preserved as evidence; the original lockfile and tests were not changed.
- The temporary build copy was deleted.
- Global Deno 2.9.4 was unchanged.
- `original-tinycolor` was unchanged.
- No TinyColor Go port implementation was started.
