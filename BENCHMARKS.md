# Benchmarks

Generated 2026-08-01T13:47:34.576Z on linux/x64 (13th Gen Intel(R) Core(TM) i5-1335U). Go runtime: `go version go1.26.5 linux/amd64`; JavaScript runtime: `v24.17.0`. The JavaScript reference was commit `b49018c9f2dbca313d80d7a4dad25e26143cfe01` with SHA-256 `26f14ff1a19408d33c6c44f5f9d6d866ed335ddf6b0ef49d6ff41d485462fb0f`.

Microbenchmarks use the same fixed color strings and equivalent public operations. Each workload receives a warm-up in Node; Go uses the testing benchmark framework. Five measured repetitions report minimum, median, maximum, and population standard deviation. Reference download and process startup are excluded. Results are not parity evidence, and cross-runtime ratios are directional because object and optimization models differ.

| Workload | Go min / median / max ns | Go stddev | JS min / median / max ns | JS stddev | Go B/op | Go allocs/op |
|---|---:|---:|---:|---:|---:|---:|
| Analogous | 2884.00 / 2902.00 / 2903.00 | 7.17 | 4147.34 / 4276.31 / 4422.37 | 105.03 | 1280 | 6 |
| HexString | 189.00 / 192.80 / 194.40 | 1.85 | 105.40 / 108.58 / 122.28 | 6.11 | 24 | 2 |
| Lighten | 789.10 / 797.50 / 808.20 | 6.13 | 2154.37 / 2167.96 / 2192.89 | 12.98 | 128 | 2 |
| Mix | 1299.00 / 1320.00 / 1321.00 | 9.53 | 1559.52 / 1590.52 / 1686.89 | 45.15 | 290 | 4 |
| ParseHSL | 1174.00 / 1184.00 / 1192.00 | 6.27 | 1050.47 / 1070.50 / 1177.35 | 44.95 | 161 | 2 |
| ParseHex | 401.70 / 403.00 / 412.70 | 4.17 | 530.14 / 555.69 / 626.35 | 32.50 | 161 | 2 |
| ParseName | 249.20 / 251.90 / 254.50 | 1.71 | 570.87 / 596.14 / 720.12 | 53.92 | 128 | 2 |
| ParseRGB | 914.10 / 928.20 / 943.40 | 10.98 | 615.72 / 658.78 / 713.37 | 31.88 | 160 | 2 |
| Readability | 788.70 / 795.70 / 813.80 | 8.65 | 1376.82 / 1391.66 / 1421.50 | 15.71 | 256 | 4 |
| ToHSL | 33.83 / 34.13 / 34.33 | 0.17 | 161.85 / 170.56 / 180.26 | 6.10 | 0 | 0 |
| ToHSV | 34.29 / 34.61 / 35.28 | 0.38 | 171.69 / 182.43 / 193.67 | 7.74 | 0 | 0 |
| ToRGB | 2.60 / 2.62 / 2.63 | 0.01 | 7.27 / 7.84 / 12.73 | 2.00 | 0 | 0 |

## Persistent JSONL throughput

The same 16-request mix was repeated 20,000 times per sample for 5 samples after 2,000 warm-up requests. The pinned JavaScript adapter measured 10069 / 11424 / 11882 requests/s (stddev 644); the native Go adapter measured 13512 / 14112 / 14277 requests/s (stddev 307). This includes JSON serialization, pipes, and protocol handling, but excludes process startup.

## Commands and artifacts

```sh
go test ./bench -run "^$" -bench . -benchmem -count 5
node bench/reference_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --output bench/results/reference.json
node bench/cli_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --output bench/results/cli-throughput.json
```

Machine-readable evidence is committed under [bench/results](bench/results). The ignored raw Go benchmark text had size 5,571 bytes and SHA-256 `dc43e9dc4d2c29fce62a459b630e6bdf4332d98dc95ba2bc756784300db6b9bb`; parsed JSON retains every sample, iteration count, allocation result, and summary statistic.

Limitations: measurements were taken inside Docker Desktop on one laptop CPU; scheduler load, thermal state, runtime JIT behavior, garbage collection, and container virtualization affect results. In-process and persistent-CLI boundaries are reported separately and no universal speedup is claimed.
