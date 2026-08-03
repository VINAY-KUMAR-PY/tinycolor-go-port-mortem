# Differential parity report

Result: **PASS**. Zero unexpected mismatches were observed across 250,000 generated requests and the committed curated corpus under the documented comparison policy. Including four additional generated seeds, the historical Phase 2 record remains 454,651 requests across 5 deterministic runs with 0 mismatches, 0 timeouts, 0 crashes, and 0 malformed adapter responses. A separate fresh deep CI run completed another 204,653 requests with the same zero-failure result; it is recorded below without replacing or altering that historical record.

The reference was TinyColor commit `b49018c9f2dbca313d80d7a4dad25e26143cfe01`, file `tinycolor.js`, size 37,520 bytes, SHA-256 `26f14ff1a19408d33c6c44f5f9d6d866ed335ddf6b0ef49d6ff41d485462fb0f`. It was copied from the matching protected sibling snapshot into ignored cache storage after size/hash verification; CI uses only the manifest's exact commit URL and applies the same gates. The tested working tree began at Go commit `0ab64093ad73bacbc956720c450045e6cd4483cd`; the Phase 2 commit and pushed CI result are reported separately because evidence must be generated before committing.

## Harness architecture and policy

A native Go coordinator keeps two persistent child processes alive: the test-only Node adapter calls the verified original TinyColor methods directly, while the native Go JSONL CLI executes the port. Each deterministic request is sent unchanged to both. Per-response deadlines detect hangs; process exits, missing lines, and malformed JSON have distinct counters. A mismatch receives a path/category signature, three reproduction probes, deterministic string minimization, and ignored raw evidence with size and SHA-256. Duplicate signatures are grouped.

Numeric HSL/HSV/alpha/luminance values use combined absolute/relative tolerance `1e-12`. Strings, names, hex, validity, detected format, booleans, integer channels, error codes, object keys, array lengths, and palette order are exact. Only JavaScript false-format to empty string and false-name to JSON null are schema normalizations; diagnostic error prose is excluded. See [PARITY_SCOPE.md](PARITY_SCOPE.md) for the complete request/response schema, inclusions, exclusions, and why this evidence is not a universal proof.

## Fresh deep CI evidence

GitHub Actions workflow run [30743884350](https://github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/actions/runs/30743884350) dispatched the existing `ci` workflow with `deep: true` against verified `main` commit `093f79e7a4627e981cd97de4d2522dc12c7e39e4`. The workflow used its run ID as the seed and preserved the downloaded machine summary in this repository.

| Evidence | Date (UTC) | Seed | Mode | Curated | Generated | Completed | Mismatches | Timeouts | Crashes | Malformed | Duration (s) |
|---|---|---:|---|---:|---:|---:|---:|---:|---:|---:|---:|
| [deep/summary.json](differential/results/deep/summary.json) | 2026-08-02 | 30743884350 | combined | 4653 | 200000 | 204653 | 0 | 0 | 0 | 0 | 70.281 |

## Fragile-region regression evidence

The opt-in `fragile` generator starts with the exact four historical Phase 2 reproductions, then deterministically
sweeps nearby invalid-modification, object-percentage, half-rounding, and exponent-notation inputs. It is additive:
existing `curated`, `generated`, and `combined` invocations retain their prior generation behavior and comparison
policy.

| Evidence | Date (UTC) | Seed | Cases | Per fragile region | Mismatches | Timeouts | Crashes | Malformed | Duration (s) |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| [fragile/summary.json](differential/results/fragile/summary.json) | 2026-08-03 | 20260803 | 4096 | 1024 | 0 | 0 | 0 | 0 | 4.461 |

```sh
./bin/differential --seed 20260803 --cases 4096 \
  --corpus differential/corpus/curated.json \
  --results differential/results/tmp/fragile \
  --max-mismatches 1 --timeout 2s \
  --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js \
  --target bin/tinycolor --mode fragile --verbose
```

This run found no new upstream TinyColor defect and no Go-port regression. It exercises neighborhoods around prior
Go-port fixes; it does not change Bug Catcher eligibility or reclassify those historical port mismatches.

## Historical Phase 2 executed runs

| Evidence | Seed | Mode | Curated | Generated | Mismatches | Duration (s) |
|---|---:|---|---:|---:|---:|---:|
| [final-summary.json](differential/results/final-summary.json) | 20260801 | combined | 4651 | 250000 | 0 | 105.568 |
| [seed-20260802-summary.json](differential/results/seed-20260802-summary.json) | 20260802 | generated | 0 | 50000 | 0 | 21.832 |
| [seed-20260803-summary.json](differential/results/seed-20260803-summary.json) | 20260803 | generated | 0 | 50000 | 0 | 20.653 |
| [seed-20260804-summary.json](differential/results/seed-20260804-summary.json) | 20260804 | generated | 0 | 50000 | 0 | 20.918 |
| [seed-20260805-summary.json](differential/results/seed-20260805-summary.json) | 20260805 | generated | 0 | 50000 | 0 | 21.400 |

## Interpretation

The final corpus contained 4,651 curated requests; the five final runs completed 450,000 generated requests using seeds 20260801, 20260802, 20260803, 20260804, 20260805. Intended input classes totaled 397,235 valid and 57,416 invalid/malformed requests. Four genuine Go parity defects were fixed and retained in [differential/FIXED_MISMATCHES.md](differential/FIXED_MISMATCHES.md); no unexplained or known in-scope mismatch remains. Generic public JavaScript polyad sizes other than triad/tetrad, random-color exact output, dynamic object inputs, mutation identity, plugins, and browser packaging remain intentionally excluded.

## Aggregate operation counts

| Operation | Requests |
|---|---:|
| `analogous` | 22,505 |
| `brighten` | 22,502 |
| `complement` | 22,501 |
| `darken` | 22,501 |
| `desaturate` | 22,502 |
| `doesNotExist` | 1 |
| `filter` | 22,503 |
| `greyscale` | 22,501 |
| `inspect` | 27,107 |
| `isReadable` | 22,503 |
| `lighten` | 22,504 |
| `mix` | 22,506 |
| `monochromatic` | 22,503 |
| `mostReadable` | 22,502 |
| `polyad` | 22,502 |
| `readability` | 22,502 |
| `saturate` | 22,501 |
| `spin` | 22,502 |
| `splitComplement` | 22,501 |
| `tetrad` | 22,501 |
| `triad` | 22,501 |

Mismatch categories `exact`, `float`, `validity`, `format`, `string`, `array-length`, `ordering`, `process`, `timeout`, and `malformed` all ended at zero in final evidence. The four fixed defects and the discarded harness-scope error are described without rewriting history in the fixed-mismatch report.

## Reproduction

```sh
make prepare-reference
make differential-final
make differential-multiseed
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
| `differential/results/deep/summary.json` | 1846 | `d4e51e352681942c26d6f69ce13e8ddd795b132130287b295af464beeb8a3c80` |
| `differential/results/fragile/summary.json` | 1670 | `382f51a9a57307d25abc3184dd00542cf029d567612872d7c39ec8ea875b8016` |
| `differential/results/fragile/summary.md` | 941 | `79f2cc98f018b8a1377576bfcd10ee8cced592632835072882034817b07b4778` |

No per-request JSONL was retained for passing final runs. Locally retained discovery mismatch evidence is ignored; the runner records path, size, and SHA-256 whenever such evidence is produced.

## Limitations

A passing deterministic corpus cannot prove equivalence for every string, platform, or floating-point state. Generator classification describes intended valid versus invalid input, not an independent CSS grammar oracle. Performance results are separate from parity. Nondeterministic random color output is excluded from exact comparison.
