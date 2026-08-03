package main

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/internal/differential"
)

func TestRunDefaultsAndWiring(t *testing.T) {
	var got differential.Options
	called := false
	coordinate := func(options differential.Options, output, diagnostics io.Writer) error {
		called = true
		got = options
		if output == nil || diagnostics == nil {
			t.Fatal("coordinator received a nil writer")
		}
		return nil
	}

	if code := run(nil, io.Discard, io.Discard, coordinate); code != 0 {
		t.Fatalf("run() exit code = %d, want 0", code)
	}
	if !called {
		t.Fatal("coordinator was not called")
	}
	if got.Seed != 20260801 || got.Cases != 10000 || got.Mode != "combined" || got.Timeout != 2*time.Second {
		t.Fatalf("unexpected defaults: %#v", got)
	}
	if got.Corpus != "differential/corpus/curated.json" || got.Results != "differential/results" || got.Target != "bin/tinycolor" {
		t.Fatalf("unexpected path defaults: %#v", got)
	}
	if got.Node != "node" || got.Manifest != "differential/reference_manifest.json" || got.MaxMismatches != 1 {
		t.Fatalf("unexpected tool defaults: %#v", got)
	}
}

func TestRunParsesEveryFlag(t *testing.T) {
	arguments := []string{
		"--seed=42", "--cases=7", "--corpus=corpus.json", "--results=out",
		"--max-mismatches=3", "--timeout=250ms", "--reference=reference.js",
		"--target=target", "--mode=fragile", "--verbose", "--node=nodejs",
		"--manifest=manifest.json", "--summary-name=proof",
	}
	var got differential.Options
	coordinate := func(options differential.Options, _, _ io.Writer) error {
		got = options
		return nil
	}
	if code := run(arguments, io.Discard, io.Discard, coordinate); code != 0 {
		t.Fatalf("run() exit code = %d, want 0", code)
	}
	if got.Seed != 42 || got.Cases != 7 || got.Corpus != "corpus.json" || got.Results != "out" || got.MaxMismatches != 3 {
		t.Fatalf("numeric/path flags not wired: %#v", got)
	}
	if got.Timeout != 250*time.Millisecond || got.Reference != "reference.js" || got.Target != "target" || got.Mode != "fragile" {
		t.Fatalf("adapter flags not wired: %#v", got)
	}
	if !got.Verbose || got.Node != "nodejs" || got.Manifest != "manifest.json" || got.SummaryName != "proof" {
		t.Fatalf("remaining flags not wired: %#v", got)
	}
}

func TestRunExitPaths(t *testing.T) {
	tests := []struct {
		name       string
		arguments  []string
		coordinate coordinator
		wantCode   int
		wantError  string
	}{
		{
			name:      "help",
			arguments: []string{"--help"},
			coordinate: func(differential.Options, io.Writer, io.Writer) error {
				t.Fatal("coordinator called for help")
				return nil
			},
			wantCode:  0,
			wantError: "Usage of differential",
		},
		{
			name:      "unknown flag",
			arguments: []string{"--unknown"},
			coordinate: func(differential.Options, io.Writer, io.Writer) error {
				t.Fatal("coordinator called for invalid flag")
				return nil
			},
			wantCode:  2,
			wantError: "flag provided but not defined",
		},
		{
			name:       "coordinator failure",
			coordinate: func(differential.Options, io.Writer, io.Writer) error { return errors.New("coordinator failed") },
			wantCode:   1,
			wantError:  "coordinator failed",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var diagnostics bytes.Buffer
			if code := run(test.arguments, io.Discard, &diagnostics, test.coordinate); code != test.wantCode {
				t.Fatalf("run() exit code = %d, want %d", code, test.wantCode)
			}
			if !strings.Contains(diagnostics.String(), test.wantError) {
				t.Fatalf("diagnostics %q do not contain %q", diagnostics.String(), test.wantError)
			}
		})
	}
}
