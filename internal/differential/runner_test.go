package differential

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRunEndToEndWithIsolatedAdapters(t *testing.T) {
	tests := []struct {
		name          string
		responseFor   func(string) string
		wantError     string
		wantMismatch  int
		wantCompleted int
	}{
		{
			name:          "matching curated and generated requests",
			responseFor:   func(string) string { return `{"value":"same"}` },
			wantMismatch:  0,
			wantCompleted: 3,
		},
		{
			name: "reproducible mismatch is minimized and evidenced",
			responseFor: func(name string) string {
				if name == "reference adapter" {
					return `{"value":"reference"}`
				}
				return `{"value":"target"}`
			},
			wantError:     "differential mismatch limit reached",
			wantMismatch:  1,
			wantCompleted: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			options := isolatedRunOptions(t)
			originalStarter := startAdapter
			startAdapter = func(name, _ string, _ ...string) (*endpoint, error) {
				return startEndpoint(name, os.Args[0], "-test.run=^TestEndpointProtocolHelper$", "--", "--endpoint-protocol", test.responseFor(name))
			}
			defer func() { startAdapter = originalStarter }()

			var output bytes.Buffer
			err := Run(options, &output, io.Discard)
			if test.wantError == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.wantError) {
				t.Fatalf("Run() error = %v, want text %q", err, test.wantError)
			}
			if !strings.Contains(output.String(), fmt.Sprintf("completed=%d mismatches=%d", test.wantCompleted, test.wantMismatch)) {
				t.Fatalf("run output = %q", output.String())
			}

			data, err := os.ReadFile(filepath.Join(options.Results, "isolated.json"))
			if err != nil {
				t.Fatal(err)
			}
			var summary Summary
			if err := json.Unmarshal(data, &summary); err != nil {
				t.Fatal(err)
			}
			if len(summary.Mismatches) != test.wantMismatch {
				t.Fatalf("summary mismatches = %d, want %d", len(summary.Mismatches), test.wantMismatch)
			}
			if test.wantMismatch == 1 {
				mismatch := summary.Mismatches[0]
				if mismatch.Reproductions != 3 || mismatch.RawEvidenceSize == 0 || mismatch.RawEvidenceSHA256 == "" {
					t.Fatalf("mismatch evidence = %#v", mismatch)
				}
				if _, err := os.Stat(mismatch.RawEvidence); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestRunAdapterStartFailures(t *testing.T) {
	tests := []struct {
		name       string
		failOnCall int
	}{
		{name: "reference", failOnCall: 1},
		{name: "target", failOnCall: 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			options := isolatedRunOptions(t)
			calls := 0
			originalStarter := startAdapter
			startAdapter = func(name, _ string, _ ...string) (*endpoint, error) {
				calls++
				if calls == test.failOnCall {
					return nil, errors.New("start rejected")
				}
				return startEndpoint(name, os.Args[0], "-test.run=^TestEndpointProtocolHelper$", "--", "--endpoint-protocol", `{"value":"same"}`)
			}
			defer func() { startAdapter = originalStarter }()
			if err := Run(options, io.Discard, io.Discard); err == nil || !strings.Contains(err.Error(), "start rejected") {
				t.Fatalf("Run() error = %v", err)
			}
		})
	}
}

func TestEndpointRoundTripCloseAndEOF(t *testing.T) {
	endpoint, err := startEndpoint("echo helper", os.Args[0], "-test.run=^TestEndpointProtocolHelper$", "--", "--endpoint-protocol", `{"ok":true}`)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	response, err := endpoint.roundTrip(ctx, []byte(`{"request":true}`))
	cancel()
	if err != nil {
		t.Fatal(err)
	}
	if string(response) != `{"ok":true}` {
		t.Fatalf("response = %s", response)
	}
	if err := endpoint.close(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	_, err = endpoint.roundTrip(ctx, []byte(`{}`))
	cancel()
	if err == nil {
		t.Fatal("roundTrip after close returned nil error")
	}
}

func TestValidationManifestAndReferenceErrors(t *testing.T) {
	for _, test := range []struct {
		name    string
		options Options
		want    string
	}{
		{"negative cases", Options{Cases: -1, Timeout: time.Second, Mode: "curated"}, "cases cannot be negative"},
		{"negative mismatch limit", Options{MaxMismatches: -1, Timeout: time.Second, Mode: "curated"}, "max-mismatches cannot be negative"},
		{"zero timeout", Options{Timeout: 0, Mode: "curated"}, "timeout must be positive"},
		{"invalid mode", Options{Timeout: time.Second, Mode: "other"}, "mode must be"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := validateOptions(&test.options); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("validateOptions() error = %v, want text %q", err, test.want)
			}
		})
	}

	directory := t.TempDir()
	for _, test := range []struct {
		name string
		data string
		want string
	}{
		{"malformed", `{`, "decode reference manifest"},
		{"incomplete", `{"commit":"abc"}`, "reference manifest is incomplete"},
	} {
		t.Run(test.name, func(t *testing.T) {
			filename := filepath.Join(directory, test.name+".json")
			if err := os.WriteFile(filename, []byte(test.data), 0o644); err != nil {
				t.Fatal(err)
			}
			if _, err := loadManifest(filename); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("loadManifest() error = %v, want text %q", err, test.want)
			}
		})
	}
	if _, err := loadManifest(filepath.Join(directory, "missing.json")); err == nil || !strings.Contains(err.Error(), "read reference manifest") {
		t.Fatalf("missing manifest error = %v", err)
	}

	reference := filepath.Join(directory, "reference.js")
	if err := os.WriteFile(reference, []byte("expected"), 0o644); err != nil {
		t.Fatal(err)
	}
	manifest := Manifest{Size: 8, SHA256: strings.Repeat("0", 64)}
	if err := verifyReference(reference, manifest); err == nil || !strings.Contains(err.Error(), "verification failed") {
		t.Fatalf("verifyReference() error = %v", err)
	}
	if err := verifyReference(filepath.Join(directory, "absent.js"), manifest); err == nil || !strings.Contains(err.Error(), "read pinned reference") {
		t.Fatalf("missing reference error = %v", err)
	}
}

func TestReportHelpersAndInvalidSummaryName(t *testing.T) {
	r := runner{
		options: Options{Seed: 9, Results: t.TempDir(), SummaryName: "../escape"},
		summary: Summary{
			Seed:                9,
			Mode:                "fragile",
			OperationCounts:     map[string]int{"inspect": 1},
			FragileRegionCounts: map[string]int{"boundary": 1},
			Mismatches: []Mismatch{{
				CaseID: "case", Signature: "signature", Difference: difference{Category: "string", Path: "$.value"}, Reproductions: 3,
			}},
		},
		started: time.Now(),
	}
	if summaryResult(Summary{}) != "PASS" || summaryResult(r.summary) != "FAIL" {
		t.Fatal("summaryResult did not classify pass/fail")
	}
	markdown := r.summaryMarkdown()
	for _, want := range []string{"Result: **FAIL**", "Fragile-region counts", "## Mismatches"} {
		if !strings.Contains(markdown, want) {
			t.Fatalf("summary markdown does not contain %q", want)
		}
	}
	if err := r.writeSummaries(); err == nil || !strings.Contains(err.Error(), "invalid summary name") {
		t.Fatalf("writeSummaries() error = %v", err)
	}
}

func TestMinimizationHelpers(t *testing.T) {
	request := map[string]any{"input": "abcdef", "colors": []any{"abcdef", "keep"}}
	value, minimized := minimizeField(request, "input", "abcdef", func(map[string]any) bool { return true })
	if value != "" || minimized["input"] != "" {
		t.Fatalf("minimizeField = %q, %#v", value, minimized)
	}
	minimized = minimizeColorField(request, 0, "abcdef", func(map[string]any) bool { return true })
	if got := minimized["colors"].([]any)[0]; got != "" {
		t.Fatalf("minimizeColorField result = %#v", minimized)
	}
	value, _ = minimizeField(request, "input", "abcdef", func(map[string]any) bool { return false })
	if value != "abcdef" {
		t.Fatalf("rejected minimization changed value to %q", value)
	}
}

func isolatedRunOptions(t *testing.T) Options {
	t.Helper()
	directory := t.TempDir()
	reference := filepath.Join(directory, "tinycolor.js")
	referenceData := []byte("isolated reference")
	if err := os.WriteFile(reference, referenceData, 0o644); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(referenceData)
	manifest := Manifest{
		Repository: "https://example.invalid/reference", Commit: "fixture", Path: "tinycolor.js",
		RawURL: "https://example.invalid/reference.js", SHA256: hex.EncodeToString(digest[:]), Size: int64(len(referenceData)),
	}
	manifestData, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(directory, "manifest.json")
	if err := os.WriteFile(manifestPath, manifestData, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(directory, "names.json"), []byte(`["red"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	corpus := `{
  "schemaVersion": 1,
  "expansion": {"cssNames": "names.json", "nameCaseForms": [], "includeAllHex3": false},
  "cases": [{
    "id": "all-fields", "class": "valid",
    "request": {"op":"inspect","input":"abcdef","other":"fedcba","format":"rgb","level":"AA","size":"small","colors":["red","blue"]}
  }]
}`
	corpusPath := filepath.Join(directory, "corpus.json")
	if err := os.WriteFile(corpusPath, []byte(corpus), 0o644); err != nil {
		t.Fatal(err)
	}
	return Options{
		Seed: 99, Cases: 2, Corpus: corpusPath, Results: filepath.Join(directory, "results"),
		MaxMismatches: 1, Timeout: time.Second, Reference: reference, Target: "unused-target",
		Mode: "combined", Node: os.Args[0], Manifest: manifestPath, SummaryName: "isolated",
	}
}

func TestEndpointProtocolHelper(t *testing.T) {
	marker := slices.Index(os.Args, "--endpoint-protocol")
	if marker < 0 {
		return
	}
	if marker+1 >= len(os.Args) {
		os.Exit(2)
	}
	response := os.Args[marker+1]
	scanner := bufio.NewScanner(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	for scanner.Scan() {
		if _, err := fmt.Fprintln(writer, response); err != nil {
			os.Exit(3)
		}
		if err := writer.Flush(); err != nil {
			os.Exit(4)
		}
	}
	if err := scanner.Err(); err != nil {
		os.Exit(5)
	}
}
