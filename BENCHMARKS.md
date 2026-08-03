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

## Operational metrics

Operational measurements used the same 16-request mix for both adapters. Startup is measured separately from process spawn through the first complete JSONL response over 20 repetitions. Persistent results use 5 fresh process repetitions, each with 1,000 unmeasured warm-up requests and 5,000 sequential measured requests. Request latency is write-to-complete-response and percentiles use nearest rank over all measured requests.

| Adapter | Startup min / median / p95 / max ms | Latency p50 / p90 / p95 / p99 / max us | Throughput min / median / max req/s | Representative / peak RSS |
|---|---:|---:|---:|---:|
| pinned JavaScript JSONL adapter | 57.461 / 68.669 / 85.147 / 93.678 | 110.275 / 249.445 / 309.677 / 465.774 / 1754.729 | 5891 / 7602 / 8925 | 61.89 MiB / 63.07 MiB |
| native Go JSONL adapter | 26.193 / 30.515 / 34.548 / 35.594 | 79.846 / 195.852 / 248.466 / 389.186 / 4359.846 | 7798 / 9354 / 11945 | 8.79 MiB / 8.79 MiB |

The measured native binary was 3,508,392 bytes in the historical 2026-08-01 operational run. At source commit `4ebc2cdec89d8ec4d6315e69cf9c2c2097eb2637`, the stripped production image's uncompressed `/tinycolor` payload was 1,994,904 bytes; this payload definition is stable across Docker storage drivers, whose compressed `docker image inspect .Size` values can differ. RSS is VmRSS and VmHWM from /proc/<pid>/status after warm-up and measurement. Individual startup samples, per-request latencies, per-repetition throughput, and memory readings are retained in [bench/results/operational.json](bench/results/operational.json); current image metadata is retained in [bench/results/production-image-metadata.json](bench/results/production-image-metadata.json).

## Commands and artifacts

```sh
go test ./bench -run "^$" -bench . -benchmem -count 5
node bench/reference_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --output bench/results/reference.json
node bench/cli_benchmark.cjs --reference .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js --target bin/tinycolor --output bench/results/cli-throughput.json
make operational-metrics
node scripts/verify-evidence-manifest.cjs
```

Machine-readable evidence is committed under [bench/results](bench/results). The ignored raw Go benchmark text had size 5,571 bytes and SHA-256 `dc43e9dc4d2c29fce62a459b630e6bdf4332d98dc95ba2bc756784300db6b9bb`; parsed JSON retains every sample, iteration count, allocation result, and summary statistic.

Limitations: measurements were taken inside Docker Desktop on one laptop CPU; scheduler load, thermal state, runtime JIT behavior, garbage collection, and container virtualization affect results. In-process and persistent-CLI boundaries are reported separately and no universal speedup is claimed.
