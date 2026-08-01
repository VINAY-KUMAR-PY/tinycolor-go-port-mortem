# Native fuzz report

Result: **PASS**. All seven Phase 1 native fuzz targets ran for 30 seconds each in the pinned Phase 2 container (`go1.26.5 linux/amd64`) on 2026-08-01. All commands exited zero; no panic, round-trip violation, bound violation, invalid formatter output, or minimized failing input was produced.

| Target | Executions | Interesting corpus total | Go-reported duration | Complete output |
|---|---:|---:|---:|---|
| `FuzzParseNeverPanics` | 358,788 | 145 | 31.056 s | [parse-20260801.txt](fuzz/results/parse-20260801.txt) |
| `FuzzRGBHSLRoundTrip` | 5,640,270 | 16 | 30.093 s | [rgb-hsl-20260801.txt](fuzz/results/rgb-hsl-20260801.txt) |
| `FuzzRGBHSVRoundTrip` | 5,124,002 | 17 | 30.106 s | [rgb-hsv-20260801.txt](fuzz/results/rgb-hsv-20260801.txt) |
| `FuzzHexRoundTrip` | 4,204,937 | 14 | 30.092 s | [hex-20260801.txt](fuzz/results/hex-20260801.txt) |
| `FuzzAlphaClamped` | 5,575,956 | 4 | 30.088 s | [alpha-20260801.txt](fuzz/results/alpha-20260801.txt) |
| `FuzzOperationsStayBounded` | 2,802,999 | 40 | 30.105 s | [operations-20260801.txt](fuzz/results/operations-20260801.txt) |
| `FuzzFormatterParses` | 1,879,757 | 52 | 30.104 s | [formatters-20260801.txt](fuzz/results/formatters-20260801.txt) |

Total executions: **25,586,709**.

Commands:

```sh
go test ./tinycolor -run '^$' -fuzz '^FuzzParseNeverPanics$' -fuzztime=30s -count=1
go test ./tinycolor -run '^$' -fuzz '^FuzzRGBHSLRoundTrip$' -fuzztime=30s -count=1
go test ./tinycolor -run '^$' -fuzz '^FuzzRGBHSVRoundTrip$' -fuzztime=30s -count=1
go test ./tinycolor -run '^$' -fuzz '^FuzzHexRoundTrip$' -fuzztime=30s -count=1
go test ./tinycolor -run '^$' -fuzz '^FuzzAlphaClamped$' -fuzztime=30s -count=1
go test ./tinycolor -run '^$' -fuzz '^FuzzOperationsStayBounded$' -fuzztime=30s -count=1
go test ./tinycolor -run '^$' -fuzz '^FuzzFormatterParses$' -fuzztime=30s -count=1
```

The built-in seed corpus remains in `tinycolor/fuzz_test.go`. Machine-local Go fuzz-cache files are intentionally ignored and are not treated as portable evidence.
