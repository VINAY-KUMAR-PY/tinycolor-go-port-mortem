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
