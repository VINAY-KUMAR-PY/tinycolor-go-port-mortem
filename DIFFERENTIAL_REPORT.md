# Differential parity report

Result: **PASS**. Across 8 committed deterministic runs, 559,306 requests completed under the documented comparison policy with 0 mismatches, 0 timeouts, 0 crashes, and 0 malformed adapter responses.

The separately committed opt-in deep, fragile-regression, and bug-hunting campaigns add 774,285 requests, bringing the grand differential-evidence total to 1,333,591 requests. These additive campaigns are reported separately below so the 559,306-request 8-run subtotal remains reproducible and unambiguous.

The reference was TinyColor commit `b49018c9f2dbca313d80d7a4dad25e26143cfe01`, file `tinycolor.js`, size 37,520 bytes, SHA-256 `26f14ff1a19408d33c6c44f5f9d6d866ed335ddf6b0ef49d6ff41d485462fb0f`. It was copied from the matching protected sibling snapshot into ignored cache storage after size/hash verification; CI uses only the manifest's exact commit URL and applies the same gates. The tested working tree began at Go commit `1b72a3d5123ea904f542bdc9eb317d51e9c9c01d`; the Phase 2 commit and pushed CI result are reported separately because evidence must be generated before committing.

## Harness architecture and policy

A native Go coordinator keeps two persistent child processes alive: the test-only Node adapter calls the verified original TinyColor methods directly, while the native Go JSONL CLI executes the port. Each deterministic request is sent unchanged to both. Per-response deadlines detect hangs; process exits, missing lines, and malformed JSON have distinct counters. A mismatch receives a path/category signature, three reproduction probes, deterministic string minimization, and ignored raw evidence with size and SHA-256. Duplicate signatures are grouped.

Numeric HSL/HSV/alpha/luminance values use combined absolute/relative tolerance `1e-12`. Strings, names, hex, validity, detected format, booleans, integer channels, error codes, object keys, array lengths, and palette order are exact. Only JavaScript false-format to empty string and false-name to JSON null are schema normalizations; diagnostic error prose is excluded. See [PARITY_SCOPE.md](PARITY_SCOPE.md) for the complete request/response schema, inclusions, exclusions, and why this evidence is not a universal proof.

## Executed runs

| Evidence | Seed | Mode | Curated | Generated | Mismatches | Duration (s) |
|---|---:|---|---:|---:|---:|---:|
| [final-summary.json](differential/results/final-summary.json) | 20260801 | combined | 4653 | 250000 | 0 | 102.706 |
| [seed-20260802-summary.json](differential/results/seed-20260802-summary.json) | 20260802 | generated | 0 | 50000 | 0 | 20.721 |
| [seed-20260803-summary.json](differential/results/seed-20260803-summary.json) | 20260803 | generated | 0 | 50000 | 0 | 19.331 |
| [seed-20260804-summary.json](differential/results/seed-20260804-summary.json) | 20260804 | generated | 0 | 50000 | 0 | 19.985 |
| [seed-20260805-summary.json](differential/results/seed-20260805-summary.json) | 20260805 | generated | 0 | 50000 | 0 | 24.638 |
| [seed-20260806-summary.json](differential/results/seed-20260806-summary.json) | 20260806 | curated | 4653 | 0 | 0 | 1.695 |
| [seed-20260807-summary.json](differential/results/seed-20260807-summary.json) | 20260807 | generated | 0 | 50000 | 0 | 19.588 |
| [seed-20260808-summary.json](differential/results/seed-20260808-summary.json) | 20260808 | generated | 0 | 50000 | 0 | 20.190 |

## Deep CI evidence

The opt-in deep workflow uses the externally recorded GitHub Actions run ID as its deterministic seed and supplements rather than replaces the committed historical runs.

| Evidence | Seed | Mode | Curated | Generated | Mismatches | Timeouts | Crashes | Duration (s) |
|---|---:|---|---:|---:|---:|---:|---:|---:|
| [deep/summary.json](differential/results/deep/summary.json) | 30743884350 | combined | 4653 | 200000 | 0 | 0 | 0 | 70.281 |

## Fragile-region regression evidence

The opt-in `fragile` generator starts with the exact four historical Phase 2 reproductions, then deterministically sweeps nearby invalid-modification, object-percentage, half-rounding, and exponent-notation inputs. It is additive and leaves existing modes and comparison policy unchanged.

| Evidence | Seed | Cases | Per fragile region | Mismatches | Timeouts | Crashes | Malformed | Duration (s) |
|---|---:|---:|---:|---:|---:|---:|---:|---:|
| [fragile/summary.json](differential/results/fragile/summary.json) | 20260803 | 4096 | 1024 | 0 | 0 | 0 | 0 | 3.093 |

Reproduce the committed-path artifact with `make differential-fragile-commit SEED=20260803 CASES=4096`. This targeted run found no new upstream TinyColor defect or Go-port regression and does not make the finite parity claim exhaustive.

## Bug-hunting campaign

A fresh extended campaign used seed `2026080301` for 500,000 generated requests and 65,536 fragile-region requests (565,536 total). It recorded 0 mismatches, 0 timeouts, 0 crashes, and 0 malformed responses. Because no behavioral divergence was found, there was no candidate to classify as a genuine upstream TinyColor defect and no upstream issue was filed. This is honest negative evidence from a finite deterministic campaign, not proof that upstream has no latent bugs.

| Evidence | Seed | Mode | Cases | Mismatches | Timeouts | Crashes | Malformed | Duration (s) |
|---|---:|---|---:|---:|---:|---:|---:|---:|
| [bug-hunt/generated/summary.json](differential/results/bug-hunt/generated/summary.json) | 2026080301 | generated | 500000 | 0 | 0 | 0 | 0 | 305.257 |
| [bug-hunt/fragile/summary.json](differential/results/bug-hunt/fragile/summary.json) | 2026080301 | fragile | 65536 | 0 | 0 | 0 | 0 | 63.774 |

## Interpretation

The 8 committed runs contain 9,306 curated and 550,000 generated requests using seeds 20260801, 20260802, 20260803, 20260804, 20260805, 20260806, 20260807, 20260808. Intended input classes totaled 489,120 valid and 70,186 invalid/malformed requests. The harness fixed five genuine Go parity defects and retained them in [differential/FIXED_MISMATCHES.md](differential/FIXED_MISMATCHES.md); no unexplained or known in-scope mismatch remains. Generic public JavaScript polyad sizes other than triad/tetrad, random-color exact output, dynamic object inputs, mutation identity, plugins, and browser packaging remain intentionally excluded.

## Aggregate operation counts

| Operation | Requests |
|---|---:|
| `analogous` | 27,510 |
| `brighten` | 27,504 |
| `complement` | 27,502 |
| `darken` | 27,502 |
| `desaturate` | 27,504 |
| `doesNotExist` | 2 |
| `filter` | 27,508 |
| `greyscale` | 27,502 |
| `inspect` | 36,716 |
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
bin/differential --seed 2026080301 --cases 500000 --corpus differential/corpus/curated.json --results differential/results/bug-hunt/generated --max-mismatches 1 --timeout 2s --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --mode generated --summary-name summary --verbose
bin/differential --seed 2026080301 --cases 65536 --corpus differential/corpus/curated.json --results differential/results/bug-hunt/fragile --max-mismatches 1 --timeout 2s --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --mode fragile --summary-name summary --verbose
make parity-report
```

The equivalent complete Windows and POSIX container flows are `scripts/reproduce-phase2.ps1` and `scripts/reproduce-phase2.sh`.

## Compact artifact hashes

| Artifact | Size (bytes) | SHA-256 |
|---|---:|---|
| `differential/results/final-summary.json` | 1844 | `223cdd78865de020f5ea293fbd49dcbfc416ed7cb2bb76ea5dbf5bd78d41324e` |
| `differential/results/final-summary.md` | 1085 | `bb44c068d219181cb0e3487d6d584d1bf53ea1ef6eeb81ec4888ea4defd30aaf` |
| `differential/results/seed-20260802-summary.json` | 1791 | `c19f4667e25c8cd835e1d7ff1c747a7e70186e75b4829ea59e7dea0c9b11accf` |
| `differential/results/seed-20260802-summary.md` | 1035 | `aaa859ff4f0f1b35dd8d2a45dd76ecccaed3948e31e5d8fdc1941ec4b0ac777f` |
| `differential/results/seed-20260803-summary.json` | 1791 | `bcb0673688c32698a901e8d9d305dcc2226c77fa255e4ed419647aa4e336662f` |
| `differential/results/seed-20260803-summary.md` | 1035 | `f0b0561718e994b2a5899036e93a2132130555a1a13fd167ab86680b29f8d9f8` |
| `differential/results/seed-20260804-summary.json` | 1791 | `3fd2452c8d213b9fd33a45f6f7c094aa7ae0ce87a6d4141e727a6ed6606fed94` |
| `differential/results/seed-20260804-summary.md` | 1035 | `5f0a64b2c84d1dc2a9142a56dc63057e49be72de104fe8a69a6855f7bf2ed973` |
| `differential/results/seed-20260805-summary.json` | 1791 | `3987fbe1bf52798506cd4c4385cfc69ebee11226cecc783e99ec3f527190a91c` |
| `differential/results/seed-20260805-summary.md` | 1035 | `6d23b0cf15294164dfed831a7ea84af70f97a5d6ef8d2fe30a397461b9a4af0a` |
| `differential/results/seed-20260806-summary.json` | 1749 | `3c98f27b36e6eb34370440fb4a19aebd05717cdbfb0af513d270770a7f2c3671` |
| `differential/results/seed-20260806-summary.md` | 993 | `5006de225995ae808c64bb38260dc6e00661bf9aa27b22c380f7e3069cb8fed2` |
| `differential/results/seed-20260807-summary.json` | 1791 | `f187f618d825acb838bdcc666d4c4acbec3806a8a4629fc34847d81c5109a6fe` |
| `differential/results/seed-20260807-summary.md` | 1035 | `10e0d438e0511f670b025fc4c58b80b2afb54cc76fdd6fd67b3b64a803d98378` |
| `differential/results/seed-20260808-summary.json` | 1790 | `1b55c50eefe8c0e2e9253acf9d4a8db7f7d07a7cd42fea1d3ed5346cfbe92564` |
| `differential/results/seed-20260808-summary.md` | 1035 | `de38aaff1aaec134adb20ea38198a5f830994c7393f5f9024b93ff47f4d279b8` |
| `differential/results/deep/summary.json` | 1846 | `d4e51e352681942c26d6f69ce13e8ddd795b132130287b295af464beeb8a3c80` |
| `differential/results/fragile/summary.json` | 1671 | `b7ea2d3991ee67cbfd63b4a5c7a137445b9051ad692085e611e0a6c004104427` |
| `differential/results/fragile/summary.md` | 941 | `09e6a469743be1e72ca2899aa5e45dd6efccea72bc4f2364dbb09d1d778b789f` |
| `differential/results/bug-hunt/generated/summary.json` | 1817 | `61ab6083636e44cb5c2514da41cd02312c1a0dbaa213f131bab072956f9f3c39` |
| `differential/results/bug-hunt/generated/summary.md` | 1062 | `7d5282f98307b9f67a80812a8c7dd21113311db5f1c98b36118cf19b79c2ced7` |
| `differential/results/bug-hunt/fragile/summary.json` | 1690 | `137762ad3274f77a70f7fffae9c261ad618e31a3e872f453a00fb1ee421f41d9` |
| `differential/results/bug-hunt/fragile/summary.md` | 961 | `2e7ca2885730fbb24c5a4b9035dc4b424b859e7b400b837e4a95a265f5b10276` |

No per-request JSONL was retained for passing final runs. Locally retained discovery mismatch evidence is ignored; the runner records path, size, and SHA-256 whenever such evidence is produced.

## Limitations

A passing deterministic corpus cannot prove equivalence for every string, platform, or floating-point state. Generator classification describes intended valid versus invalid input, not an independent CSS grammar oracle. Performance results are separate from parity. Nondeterministic random color output is excluded from exact comparison.
