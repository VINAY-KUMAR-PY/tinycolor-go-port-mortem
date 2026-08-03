# Differential parity report

Result: **PASS**. Across 8 committed deterministic runs, 559,304 requests completed under the documented comparison policy with 0 mismatches, 0 timeouts, 0 crashes, and 0 malformed adapter responses.

The reference was TinyColor commit `b49018c9f2dbca313d80d7a4dad25e26143cfe01`, file `tinycolor.js`, size 37,520 bytes, SHA-256 `26f14ff1a19408d33c6c44f5f9d6d866ed335ddf6b0ef49d6ff41d485462fb0f`. It was copied from the matching protected sibling snapshot into ignored cache storage after size/hash verification; CI uses only the manifest's exact commit URL and applies the same gates. The tested working tree began at Go commit `0ab64093ad73bacbc956720c450045e6cd4483cd`; the Phase 2 commit and pushed CI result are reported separately because evidence must be generated before committing.

## Harness architecture and policy

A native Go coordinator keeps two persistent child processes alive: the test-only Node adapter calls the verified original TinyColor methods directly, while the native Go JSONL CLI executes the port. Each deterministic request is sent unchanged to both. Per-response deadlines detect hangs; process exits, missing lines, and malformed JSON have distinct counters. A mismatch receives a path/category signature, three reproduction probes, deterministic string minimization, and ignored raw evidence with size and SHA-256. Duplicate signatures are grouped.

Numeric HSL/HSV/alpha/luminance values use combined absolute/relative tolerance `1e-12`. Strings, names, hex, validity, detected format, booleans, integer channels, error codes, object keys, array lengths, and palette order are exact. Only JavaScript false-format to empty string and false-name to JSON null are schema normalizations; diagnostic error prose is excluded. See [PARITY_SCOPE.md](PARITY_SCOPE.md) for the complete request/response schema, inclusions, exclusions, and why this evidence is not a universal proof.

## Executed runs

| Evidence | Seed | Mode | Curated | Generated | Mismatches | Duration (s) |
|---|---:|---|---:|---:|---:|---:|
| [final-summary.json](differential/results/final-summary.json) | 20260801 | combined | 4651 | 250000 | 0 | 105.568 |
| [seed-20260802-summary.json](differential/results/seed-20260802-summary.json) | 20260802 | generated | 0 | 50000 | 0 | 21.832 |
| [seed-20260803-summary.json](differential/results/seed-20260803-summary.json) | 20260803 | generated | 0 | 50000 | 0 | 20.653 |
| [seed-20260804-summary.json](differential/results/seed-20260804-summary.json) | 20260804 | generated | 0 | 50000 | 0 | 20.918 |
| [seed-20260805-summary.json](differential/results/seed-20260805-summary.json) | 20260805 | generated | 0 | 50000 | 0 | 21.400 |
| [seed-20260806-summary.json](differential/results/seed-20260806-summary.json) | 20260806 | curated | 4653 | 0 | 0 | 1.633 |
| [seed-20260807-summary.json](differential/results/seed-20260807-summary.json) | 20260807 | generated | 0 | 50000 | 0 | 18.937 |
| [seed-20260808-summary.json](differential/results/seed-20260808-summary.json) | 20260808 | generated | 0 | 50000 | 0 | 18.052 |

## Deep CI evidence

The opt-in deep workflow uses the externally recorded GitHub Actions run ID as its deterministic seed and supplements rather than replaces the committed historical runs.

| Evidence | Seed | Mode | Curated | Generated | Mismatches | Timeouts | Crashes | Duration (s) |
|---|---:|---|---:|---:|---:|---:|---:|---:|
| [deep/summary.json](differential/results/deep/summary.json) | 30743884350 | combined | 4653 | 200000 | 0 | 0 | 0 | 70.281 |

## Fragile-region regression evidence

The opt-in `fragile` generator starts with the exact four historical Phase 2 reproductions, then deterministically sweeps nearby invalid-modification, object-percentage, half-rounding, and exponent-notation inputs. It is additive and leaves existing modes and comparison policy unchanged.

| Evidence | Seed | Cases | Per fragile region | Mismatches | Timeouts | Crashes | Malformed | Duration (s) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| [fragile/summary.json](differential/results/fragile/summary.json) | 20260803 | 4096 | 1024 | 0 | 0 | 0 | 0 | 4.461 |

Reproduce the committed-path artifact with `make differential-fragile-commit SEED=20260803 CASES=4096`. This targeted run found no new upstream TinyColor defect or Go-port regression and does not make the finite parity claim exhaustive.

## Interpretation

The 8 committed runs contain 9,304 curated and 550,000 generated requests using seeds 20260801, 20260802, 20260803, 20260804, 20260805, 20260806, 20260807, 20260808. Intended input classes totaled 489,118 valid and 70,186 invalid/malformed requests. The harness fixed five genuine Go parity defects and retained them in [differential/FIXED_MISMATCHES.md](differential/FIXED_MISMATCHES.md); no unexplained or known in-scope mismatch remains. Generic public JavaScript polyad sizes other than triad/tetrad, random-color exact output, dynamic object inputs, mutation identity, plugins, and browser packaging remain intentionally excluded.

## Aggregate operation counts

| Operation | Requests |
|---|---:|
| `analogous` | 27,510 |
| `brighten` | 27,504 |
| `complement` | 27,502 |
| `darken` | 27,502 |
| `desaturate` | 27,504 |
| `doesNotExist` | 2 |
| `filter` | 27,507 |
| `greyscale` | 27,502 |
| `inspect` | 36,715 |
| `isReadable` | 27,506 |
| `lighten` | 27,508 |
| `mix` | 27,512 |
| `monochromatic` | 27,506 |
| `mostReadable` | 27,504 |
| `polyad` | 27,504 |
| `readability` | 27,504 |
| `saturate` | 27,502 |
| `spin` | 27,504 |
| `splitComplement` | 27,502 |
| `tetrad` | 27,502 |
| `triad` | 27,502 |

Mismatch categories `exact`, `float`, `validity`, `format`, `string`, `array-length`, `ordering`, `process`, `timeout`, and `malformed` all ended at zero in final evidence. The five fixed defects and the discarded harness-scope error are described without rewriting history in the fixed-mismatch report.

## Reproduction

```sh
make prepare-reference
make differential-final
make differential-multiseed
make differential-selfaudit
make differential-fragile-commit SEED=20260803 CASES=4096
make parity-report
```

The equivalent complete Windows and POSIX container flows are `scripts/reproduce-phase2.ps1` and `scripts/reproduce-phase2.sh`.

## Compact artifact hashes

| Artifact | Size (bytes) | SHA-256 |
|---|---:|---|
| `differential/results/final-summary.json` | 1849 | `d9496ba051318643a31ac1948203e6187d306fce1781ef3b7dca3703405972a4` |
| `differential/results/final-summary.md` | 1085 | `60425726c61cd5cb9009b3ea62945f0d79694132ec06c0a6acdd1f16e412421d` |
| `differential/results/seed-20260802-summary.json` | 1797 | `83774b578f082c2ff8139270b17df05c7b0eb0a67c97724e780f29978abbf619` |
| `differential/results/seed-20260802-summary.md` | 1035 | `b2f5d1ca12ca66dc0a870e045ca23f0b5d556bb8f72635d5274f1f2b127513b9` |
| `differential/results/seed-20260803-summary.json` | 1797 | `d32f93546feda1a7cdb31b20732186a8774ac473e19c48381839185c633a5c7a` |
| `differential/results/seed-20260803-summary.md` | 1035 | `3a320ba3e89ebb1ccce54493ff097cd34972fa16ac8001842f498431f57cd2c6` |
| `differential/results/seed-20260804-summary.json` | 1797 | `030f45cad3e38969aab62cd88d1e2eff4d9d2a383188158b0659dead580ac4fc` |
| `differential/results/seed-20260804-summary.md` | 1035 | `bda168145fb5f6d094a3115e643637de846cc5a36537d0f6c600bd36ea2cb85b` |
| `differential/results/seed-20260805-summary.json` | 1797 | `7a63a4d98c57cbe24881fb79acb939939e1b5159ef699f53fd099af4d51b5c65` |
| `differential/results/seed-20260805-summary.md` | 1035 | `3cf25907b8246ed09fef2230137a28787ee2d40003ac7d2b47ec86e38559ab14` |
| `differential/results/seed-20260806-summary.json` | 1749 | `b0ec76a1d2171942067826f828bcf29a9e41d7c356ab0274eae790c7b9580cd2` |
| `differential/results/seed-20260806-summary.md` | 993 | `798c90065a3baa8c58bdfb71688332f269a77590e0d8713089832387b224cb69` |
| `differential/results/seed-20260807-summary.json` | 1791 | `104c485ba68fff881a3b793e00078da0dca905787a131f18453b8757aac1ef3e` |
| `differential/results/seed-20260807-summary.md` | 1035 | `76efb9b4e8ad3e5be5e1028834209ee8db934d600e0fa4af31de94f5eec3d205` |
| `differential/results/seed-20260808-summary.json` | 1791 | `0432bc5c8c68550c2d5f0bc65c180c98698db85d0b8d837bdb61021f8b31b61b` |
| `differential/results/seed-20260808-summary.md` | 1035 | `dde3f9187ff2edca345a8c77bc6a95ba6e8a2d3885f9b0b2f9dd7f09aa07982d` |
| `differential/results/deep/summary.json` | 1846 | `d4e51e352681942c26d6f69ce13e8ddd795b132130287b295af464beeb8a3c80` |
| `differential/results/fragile/summary.json` | 1670 | `382f51a9a57307d25abc3184dd00542cf029d567612872d7c39ec8ea875b8016` |
| `differential/results/fragile/summary.md` | 941 | `79f2cc98f018b8a1377576bfcd10ee8cced592632835072882034817b07b4778` |

No per-request JSONL was retained for passing final runs. Locally retained discovery mismatch evidence is ignored; the runner records path, size, and SHA-256 whenever such evidence is produced.

## Limitations

A passing deterministic corpus cannot prove equivalence for every string, platform, or floating-point state. Generator classification describes intended valid versus invalid input, not an independent CSS grammar oracle. Performance results are separate from parity. Nondeterministic random color output is excluded from exact comparison.
