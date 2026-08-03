# Evaluator reproduction

## Recorded clean-clone environment

A public clone was tested on 2026-08-01 in a newly created directory under the Windows temporary directory, outside both the working repository and protected original. The directory had no sibling `original-tinycolor`, copied cache, downloaded reference, ignored binary, or untracked helper.

- Source: `https://github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem.git`
- Resolved pre-release audit SHA: `8cd0d1bcbc32a0b7bd6b2c9dfe4faff654914ffa`
- Host: Microsoft Windows NT 10.0.26200.0, amd64
- Host Go: `go1.26.5 windows/amd64`
- Container Go: `go1.26.5 linux/amd64`
- Node: `v24.17.0`
- npm: `11.13.0`
- Docker client/server: `29.5.3` / `29.5.3`

Clone command:

```powershell
git clone https://github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem.git $clean
git -C $clean rev-parse HEAD
```

Result: exit 0 in 8.384 s; SHA exactly matched the then-current public `main`. `git status --short` was empty after the checks below. The temporary clone was deleted after its compact results were recorded.

## Native-only path

The intended host-native sequence was:

```powershell
go mod download
go test ./...
go build -trimpath -o bin/tinycolor.exe ./cmd/tinycolor
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/verify.ps1
```

The pre-release clone executed the first two commands, then stopped that direct sequence at the failed test; the host build and updated verification script are not counted as part of that initial clone result. `go mod download` exited 0 in 0.043 s. Direct `go test ./...` exited 1 in 3.328 s because Windows Smart App Control denied execution of compiler-generated unsigned test executables; packages whose test executables were permitted completed normally. This was an environmental execution-policy failure, not reported as a test pass. Phase 3 updates `scripts/verify.ps1` to probe an actual package test binary and select the official Go container rather than asking the evaluator to weaken security policy; the script passed in the working-repository gate and is repeated from the final public clone before tagging.

The equivalent isolated native commands actually used were:

```powershell
docker run --rm -v "${clean}:/src" -w /src golang:1.26-alpine go mod download
docker run --rm -v "${clean}:/src" -w /src golang:1.26-alpine go test ./...
docker run --rm -v "${clean}:/src" -w /src golang:1.26-alpine go build -trimpath -o bin/tinycolor ./cmd/tinycolor
```

Results: module download exit 0 in 0.447 s; all Go packages exit 0 in 6.142 s; CLI build exit 0 in 5.719 s. The test output reported `ok` for `cmd/tinycolor`, `internal/differential`, `tests/port`, and `tinycolor`, and no-test-files for the remaining command/benchmark packages.

Representative requests:

```powershell
'{"op":"inspect","input":"#ff000080","format":"hex8"}' | docker run --rm -i -v "${clean}:/src" -w /src golang:1.26-alpine ./bin/tinycolor
'{"op":"mix","input":"red","other":"blue","amount":50}' | docker run --rm -i -v "${clean}:/src" -w /src golang:1.26-alpine ./bin/tinycolor
'{"op":"mostReadable","input":"#777","colors":["#000","#fff"]}' | docker run --rm -i -v "${clean}:/src" -w /src golang:1.26-alpine ./bin/tinycolor
```

All three exited 0. Visible results included valid `hex8` `ff000080`, the 50% mix `800080`, and most-readable `000000`.

## Differential path

No sibling original existed. Reference preparation therefore used only the manifest's immutable commit URL:

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File scripts/prepare-reference.ps1
node differential/reference_adapter.test.cjs
docker build -f differential/Dockerfile -t tinycolor-port-mortem-evaluator-toolchain .
docker run --rm -v "${clean}:/work" -w /work tinycolor-port-mortem-evaluator-toolchain go build -trimpath -o bin/tinycolor ./cmd/tinycolor
docker run --rm -v "${clean}:/work" -w /work tinycolor-port-mortem-evaluator-toolchain go build -trimpath -o bin/differential ./cmd/differential
```

Preparation exited 0 in 3.726 s and produced exactly 37,520 bytes with SHA-256 `26f14ff1a19408d33c6c44f5f9d6d866ed335ddf6b0ef49d6ff41d485462fb0f`. The adapter self-test processed three requests successfully. The combined toolchain image built in 3.735 s; both adapters built in 7.697 s.

```powershell
docker run --rm -v "${clean}:/work" -w /work tinycolor-port-mortem-evaluator-toolchain ./bin/differential --seed 20260801 --cases 0 --corpus differential/corpus/curated.json --results differential/results/tmp/evaluator-curated --max-mismatches 1 --timeout 2s --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --mode curated
docker run --rm -v "${clean}:/work" -w /work tinycolor-port-mortem-evaluator-toolchain ./bin/differential --seed 20260801 --cases 10000 --corpus differential/corpus/curated.json --results differential/results/tmp/evaluator-generated --max-mismatches 1 --timeout 2s --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --mode generated
```

Curated result: 4,651 requests, 0 mismatches/timeouts/crashes/malformed responses, exit 0 in 2.069 s. Generated result: 10,000 requests, seed `20260801`, 0 mismatches/timeouts/crashes/malformed responses, exit 0 in 4.886 s.

## Production Docker path

The current image metadata was regenerated at HEAD with the same verifier used by CI and is committed at
[`bench/results/production-image-metadata.json`](bench/results/production-image-metadata.json). It records the source
commit, image ID and SHA-256, platform, stable uncompressed `/tinycolor` payload size, and the size and SHA-256 of a `docker image save` archive. To
rebuild the production image, repeat the CI smoke and runtime-content audits, and emit the same JSON schema in one
command from a POSIX shell:

```sh
bash scripts/verify-docker-image.sh
```

Build progress and the smoke response are written to standard error; standard output is only the machine-readable
JSON. Set `TINYCOLOR_DOCKER_IMAGE` to choose a different local image reference. The command requires a local Docker
daemon, Git, `tar`, and standard POSIX utilities; it does not require GitHub Actions or artifact access. Evaluators
without a Docker daemon can independently inspect and hash the committed CI-produced metadata.

The `docker-verification` CI job invokes this same script with `TINYCOLOR_DOCKER_IMAGE=tinycolor-production:ci`,
redirects standard output to `production-image-metadata.json`, and sets `TINYCOLOR_DOCKER_EVIDENCE_DIR` so the script
also preserves the smoke/audit record and both container-content lists. The workflow contains no second copy of the
verification algorithm.

```powershell
docker build -t tinycolor-go-port-mortem:evaluator .
'{"op":"inspect","input":"rebeccapurple"}' | docker run --rm -i tinycolor-go-port-mortem:evaluator
'{"op":"filter","input":"red","other":"blue","gradientType":true}' | docker run --rm -i tinycolor-go-port-mortem:evaluator
docker image inspect tinycolor-go-port-mortem:evaluator --format '{{.Size}}'
```

Build exited 0 in 9.861 s. Both requests exited 0 and returned JSON from the native CLI; the filter included `GradientType = 1`. The 1,047,061-byte `docker image inspect .Size` result was a historical 2026-08-01 clean-clone measurement and is storage-driver-dependent. The reconciled cross-environment metric is the stripped, uncompressed `/tinycolor` payload: 1,994,904 bytes after the CLI discoverability change. The final image is `scratch` plus `/tinycolor`; it contains no shell, Node binary, JavaScript source, or downloaded reference.

## Reproduction conclusion

The public repository alone was sufficient. Reference fallback used the exact commit-pinned URL and failed closed on size/hash verification. Builds did not depend on ignored or untracked files. The README commands describe the tested native, differential, and Docker routes. The only observed host-specific issue was Windows Smart App Control, for which the repository provides and tests an isolated Docker fallback. A fresh clone of the final pushed commit is repeated as a pre-tag release gate.

## Internal self-audit reproduction (pre-freeze)

The dated Go 1.26 commands and timings above are historical evidence for the protected final tag. Current source declares Go 1.22.0, has no `toolchain` directive, and is checked in CI on both Go 1.22.x and Go 1.26.x. The production Docker builder is `golang:1.22-alpine`; `differential/Dockerfile` intentionally stays pinned to Go 1.26.5 and Node 24.17.0 so the earlier Phase 2 differential environment remains reproducible.

From a clone with no sibling original snapshot:

```sh
go mod download
test -z "$(gofmt -l .)"
go vet ./...
go test ./...
go build -trimpath -o bin/tinycolor ./cmd/tinycolor
go build -trimpath -o bin/differential ./cmd/differential
node scripts/verify-evidence-manifest.cjs
bash scripts/prepare-reference.sh
node differential/reference_adapter.test.cjs
make differential-selfaudit
make differential-fragile-commit SEED=20260803 CASES=4096
docker build -f tests/original-bridge/Dockerfile -t tinycolor-original-bridge .
docker run --rm -v "$PWD:/src:ro" tinycolor-original-bridge
docker build -t tinycolor-production .
printf '%s\n' '{"op":"inspect","input":"#ff000080"}' | docker run --rm -i tinycolor-production
```

The bridge downloads only commit-pinned `test.js` when the protected sibling is absent, verifies SHA-256 `d3ee551300d47843198f1156f73d3904ca37e8625999977faa06f0825a1e72ec`, runs the unchanged assertions, verifies both hashes again, reports its native-call count, and removes the temporary workspace.

Final remediation verification used official Go 1.22.12 and Go 1.26.5 containers. Both lanes passed module download, formatting, vet, all tests, and both command builds. At the final gap-closure HEAD, race testing passed and coverage was 92.4% for `tinycolor`, 91.7% for `cmd/tinycolor`, 96.0% for `cmd/differential`, 83.2% for `internal/differential`, and 87.6% repository-wide. The unchanged bridge reported 45 passed, 0 failed, 1 ignored, 3,786 delegated calls, and matching pre/post hashes. The eight committed differential summaries contain 559,306 requests; deep and regression-fragile evidence brings that subtotal to 768,055, and the fresh bug-hunting campaign brings the grand total to 1,333,591. All record zero mismatch, timeout, crash, or malformed response. The production Docker image built and smoked successfully; its stripped, uncompressed `/tinycolor` payload measured 1,994,904 bytes and was its only image-owned file. The export audit separately ignored only Docker-injected device and host-network mount entries.
