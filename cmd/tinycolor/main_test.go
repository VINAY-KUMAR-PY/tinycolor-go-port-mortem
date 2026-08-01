package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunInspectAndContinueAfterMalformedJSON(t *testing.T) {
	input := strings.Join([]string{
		`{"op":"inspect","input":"#ff000080"}`,
		`{broken`,
		`{"op":"spin","input":"red","amount":120}`,
	}, "\n")
	var output, diagnostics bytes.Buffer
	if code := run(strings.NewReader(input), &output, &diagnostics); code != 0 {
		t.Fatalf("run exit = %d, stderr=%q", code, diagnostics.String())
	}
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("responses = %d: %s", len(lines), output.String())
	}
	var inspect inspectResponse
	if err := json.Unmarshal([]byte(lines[0]), &inspect); err != nil {
		t.Fatal(err)
	}
	if !inspect.Valid || inspect.Format != "hex8" || inspect.Hex != "ff0000" || inspect.Hex8 != "ff000080" || inspect.RGBString != "rgba(255, 0, 0, 0.5)" {
		t.Errorf("inspect response = %#v", inspect)
	}
	var malformed errorResponse
	if err := json.Unmarshal([]byte(lines[1]), &malformed); err != nil || malformed.Error.Code != "invalid_json" {
		t.Errorf("malformed response = %s, err=%v", lines[1], err)
	}
	var spun inspectResponse
	if err := json.Unmarshal([]byte(lines[2]), &spun); err != nil || spun.Hex != "00ff00" {
		t.Errorf("spin response = %s, err=%v", lines[2], err)
	}
}

func TestExecuteOperations(t *testing.T) {
	amount := 50.0
	tests := []request{
		{Op: "lighten", Input: "red", Amount: &amount},
		{Op: "brighten", Input: "black", Amount: &amount},
		{Op: "darken", Input: "white", Amount: &amount},
		{Op: "saturate", Input: "grey", Amount: &amount},
		{Op: "desaturate", Input: "red", Amount: &amount},
		{Op: "greyscale", Input: "red"},
		{Op: "mix", Input: "red", Other: "blue", Amount: &amount},
		{Op: "readability", Input: "black", Other: "white"},
		{Op: "isReadable", Input: "black", Other: "white", Level: "AAA", Size: "small"},
		{Op: "mostReadable", Input: "#123", Colors: []string{"#124", "#125"}, IncludeFallbackColors: true},
		{Op: "complement", Input: "red"},
		{Op: "analogous", Input: "red"},
		{Op: "monochromatic", Input: "red"},
		{Op: "splitComplement", Input: "red"},
		{Op: "triad", Input: "red"},
		{Op: "tetrad", Input: "red"},
		{Op: "polyad", Input: "red", Results: 5},
	}
	for _, req := range tests {
		t.Run(req.Op, func(t *testing.T) {
			if _, err := execute(req); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestExecuteRequestErrors(t *testing.T) {
	for _, req := range []request{{}, {Op: "unknown"}, {Op: "mix", Input: "red"}, {Op: "readability", Input: "red"}, {Op: "isReadable", Input: "red"}, {Op: "polyad", Input: "red"}} {
		if _, err := execute(req); err == nil {
			t.Errorf("execute(%#v) returned no error", req)
		}
	}
}

func TestRunScannerFailure(t *testing.T) {
	var output, diagnostics bytes.Buffer
	input := strings.NewReader(strings.Repeat("x", 1024*1024+1))
	if code := run(input, &output, &diagnostics); code != 1 || !strings.Contains(diagnostics.String(), "token too long") {
		t.Errorf("exit=%d stderr=%q", code, diagnostics.String())
	}
}
