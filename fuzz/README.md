# Native fuzzing

The Go package defines fuzz targets for parser safety, RGB/HSL and RGB/HSV round trips, hexadecimal round trips, alpha normalization, operation bounds, and formatter reparsing. Seed values live in `tinycolor/fuzz_test.go`, so the initial corpus is versioned with the behavior it protects.

Phase 2 sustained verification runs every target for 30 seconds each:

```sh
go test ./tinycolor -run '^$' -fuzz '^FuzzParseNeverPanics$' -fuzztime=30s
go test ./tinycolor -run '^$' -fuzz '^FuzzRGBHSLRoundTrip$' -fuzztime=30s
go test ./tinycolor -run '^$' -fuzz '^FuzzRGBHSVRoundTrip$' -fuzztime=30s
go test ./tinycolor -run '^$' -fuzz '^FuzzHexRoundTrip$' -fuzztime=30s
go test ./tinycolor -run '^$' -fuzz '^FuzzAlphaClamped$' -fuzztime=30s
go test ./tinycolor -run '^$' -fuzz '^FuzzOperationsStayBounded$' -fuzztime=30s
go test ./tinycolor -run '^$' -fuzz '^FuzzFormatterParses$' -fuzztime=30s
```

Go's machine-local fuzz cache is not evidence and is ignored. Any minimized input that exposes a defect must be promoted into an ordinary regression test and, when it concerns JavaScript parity, into `differential/corpus/curated.json`.
