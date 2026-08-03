.PHONY: format format-check vet test race coverage build build-differential unsafe-check evidence-verify verify prepare-reference reference-test original-bridge differential-smoke differential differential-fragile differential-fragile-commit differential-final differential-multiseed differential-selfaudit fuzz-long benchmark operational-metrics parity-report verify-all clean

GO ?= go
NODE ?= node
BINARY ?= bin/tinycolor
DIFFERENTIAL_BINARY ?= bin/differential
REFERENCE ?= .cache/reference/tinycolor-b49018c9f2dbca313d80d7a4dad25e26143cfe01.js
SEED ?= 20260801
CASES ?= 25000
FUZZTIME ?= 30s

format:
	gofmt -w $$(find . -name '*.go' -not -path './.git/*')

format-check:
	@test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './.git/*'))"

vet:
	$(GO) vet ./...

test:
	$(GO) test ./...

race:
	$(GO) test -race ./...

coverage:
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out

build:
	mkdir -p bin
	$(GO) build -trimpath -o $(BINARY) ./cmd/tinycolor

build-differential:
	mkdir -p bin
	$(GO) build -trimpath -o $(DIFFERENTIAL_BINARY) ./cmd/differential

unsafe-check:
	$(GO) test ./tests/port

evidence-verify:
	$(NODE) scripts/verify-evidence-manifest.cjs

verify: format-check vet test build unsafe-check

prepare-reference:
	bash scripts/prepare-reference.sh

reference-test: prepare-reference
	TINYCOLOR_REFERENCE=$(REFERENCE) $(NODE) differential/reference_adapter.test.cjs

original-bridge:
	$(NODE) tests/original-bridge/runner.cjs

differential-smoke: prepare-reference build build-differential reference-test
	$(DIFFERENTIAL_BINARY) --seed $(SEED) --cases 5000 --corpus differential/corpus/curated.json --results differential/results/tmp/smoke --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode combined

differential: prepare-reference build build-differential reference-test
	$(DIFFERENTIAL_BINARY) --seed $(SEED) --cases $(CASES) --corpus differential/corpus/curated.json --results differential/results/tmp/development --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode combined --verbose

differential-fragile: prepare-reference build build-differential reference-test
	$(DIFFERENTIAL_BINARY) --seed $(SEED) --cases $(CASES) --corpus differential/corpus/curated.json --results differential/results/tmp/fragile --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode fragile --verbose

differential-fragile-commit: prepare-reference build build-differential reference-test
	$(DIFFERENTIAL_BINARY) --seed $(SEED) --cases $(CASES) --corpus differential/corpus/curated.json --results differential/results/fragile --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode fragile --summary-name summary --verbose

differential-final: prepare-reference build build-differential reference-test
	$(DIFFERENTIAL_BINARY) --seed 20260801 --cases 250000 --corpus differential/corpus/curated.json --results differential/results --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode combined --summary-name final-summary --verbose

differential-multiseed: prepare-reference build build-differential reference-test
	$(DIFFERENTIAL_BINARY) --seed 20260802 --cases 50000 --corpus differential/corpus/curated.json --results differential/results --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode generated
	$(DIFFERENTIAL_BINARY) --seed 20260803 --cases 50000 --corpus differential/corpus/curated.json --results differential/results --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode generated
	$(DIFFERENTIAL_BINARY) --seed 20260804 --cases 50000 --corpus differential/corpus/curated.json --results differential/results --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode generated
	$(DIFFERENTIAL_BINARY) --seed 20260805 --cases 50000 --corpus differential/corpus/curated.json --results differential/results --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode generated

differential-selfaudit: prepare-reference build build-differential reference-test
	$(DIFFERENTIAL_BINARY) --seed 20260806 --cases 0 --corpus differential/corpus/curated.json --results differential/results --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode curated
	$(DIFFERENTIAL_BINARY) --seed 20260807 --cases 50000 --corpus differential/corpus/curated.json --results differential/results --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode generated
	$(DIFFERENTIAL_BINARY) --seed 20260808 --cases 50000 --corpus differential/corpus/curated.json --results differential/results --max-mismatches 1 --timeout 2s --reference $(REFERENCE) --target $(BINARY) --mode generated

fuzz-long:
	$(GO) test ./tinycolor -run '^$$' -fuzz '^FuzzParseNeverPanics$$' -fuzztime=$(FUZZTIME) -count=1
	$(GO) test ./tinycolor -run '^$$' -fuzz '^FuzzRGBHSLRoundTrip$$' -fuzztime=$(FUZZTIME) -count=1
	$(GO) test ./tinycolor -run '^$$' -fuzz '^FuzzRGBHSVRoundTrip$$' -fuzztime=$(FUZZTIME) -count=1
	$(GO) test ./tinycolor -run '^$$' -fuzz '^FuzzHexRoundTrip$$' -fuzztime=$(FUZZTIME) -count=1
	$(GO) test ./tinycolor -run '^$$' -fuzz '^FuzzAlphaClamped$$' -fuzztime=$(FUZZTIME) -count=1
	$(GO) test ./tinycolor -run '^$$' -fuzz '^FuzzOperationsStayBounded$$' -fuzztime=$(FUZZTIME) -count=1
	$(GO) test ./tinycolor -run '^$$' -fuzz '^FuzzFormatterParses$$' -fuzztime=$(FUZZTIME) -count=1

benchmark: prepare-reference build
	mkdir -p bench/results/raw
	$(GO) version > bench/results/raw/go-bench.txt
	$(GO) test ./bench -run '^$$' -bench . -benchmem -count 5 >> bench/results/raw/go-bench.txt
	$(NODE) bench/parse_go_bench.cjs --input bench/results/raw/go-bench.txt --output bench/results/go.json
	$(NODE) bench/reference_benchmark.cjs --reference $(REFERENCE) --output bench/results/reference.json
	$(NODE) bench/cli_benchmark.cjs --reference $(REFERENCE) --target $(BINARY) --output bench/results/cli-throughput.json

operational-metrics:
	bash scripts/run-operational-metrics.sh

parity-report:
	$(NODE) scripts/render-parity-report.cjs --results differential/results --output DIFFERENTIAL_REPORT.md
	$(NODE) scripts/render-benchmark-report.cjs --results bench/results --output BENCHMARKS.md
	$(NODE) scripts/render-evidence-manifest.cjs

verify-all: verify evidence-verify reference-test differential-smoke

clean:
	$(GO) clean -testcache
	rm -f $(BINARY) $(BINARY).exe $(DIFFERENTIAL_BINARY) $(DIFFERENTIAL_BINARY).exe coverage.out
