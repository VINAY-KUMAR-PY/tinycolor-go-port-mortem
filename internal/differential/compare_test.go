package differential

import (
	"errors"
	"fmt"
	"os"
	"testing"
)

func TestComparisonContract(t *testing.T) {
	tests := []struct {
		name      string
		reference string
		target    string
		category  string
	}{
		{"identical", `{"valid":true,"x":0.5}`, `{"valid":true,"x":0.5}`, ""},
		{"float tolerance", `{"x":0.5}`, fmt.Sprintf(`{"x":%.14f}`, 0.5+5e-13), ""},
		{"integer channels exact", `{"rgb":{"r":1}}`, `{"rgb":{"r":1.0000000000005}}`, "exact"},
		{"exact string", `{"hex":"ffffff"}`, `{"hex":"fffffe"}`, "string"},
		{"validity", `{"valid":true}`, `{"valid":false}`, "validity"},
		{"array length", `{"colors":[1,2]}`, `{"colors":[1]}`, "array-length"},
		{"ordering", `{"colors":[1,2]}`, `{"colors":[2,1]}`, "ordering"},
		{"diagnostic message excluded", `{"error":{"code":"invalid_request","message":"reference"}}`, `{"error":{"code":"invalid_request","message":"go"}}`, ""},
		{"error code exact", `{"error":{"code":"a","message":"same"}}`, `{"error":{"code":"b","message":"same"}}`, "exact"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			diff, err := compareResponses([]byte(test.reference), []byte(test.target))
			if err != nil {
				t.Fatal(err)
			}
			if test.category == "" {
				if diff != nil {
					t.Fatalf("unexpected difference: %#v", diff)
				}
				return
			}
			if diff == nil || diff.Category != test.category {
				t.Fatalf("difference = %#v, want category %q", diff, test.category)
			}
		})
	}
}

func TestDecodeRejectsTrailingJSON(t *testing.T) {
	if _, err := decodeResponse([]byte(`{} {}`)); err == nil {
		t.Fatal("decodeResponse accepted trailing JSON")
	}
}

func TestProcessFailureIsClassifiedAndHashed(t *testing.T) {
	r := runner{
		options: Options{Seed: 7, Results: t.TempDir()},
		summary: Summary{
			MismatchCategories: map[string]int{},
			MismatchSignatures: map[string]int{},
			Mismatches:         []Mismatch{},
		},
	}
	item := requestCase{ID: "process-case", Source: "generated", Class: "valid", Request: map[string]any{"op": "inspect", "input": "red"}}
	if err := r.processFailure(item, "go", errors.New("adapter exited")); err == nil {
		t.Fatal("processFailure returned nil")
	}
	if r.summary.Crashes != 1 || r.summary.MismatchCategories["process"] != 1 || len(r.summary.Mismatches) != 1 {
		t.Fatalf("process failure summary = %#v", r.summary)
	}
	mismatch := r.summary.Mismatches[0]
	if mismatch.RawEvidenceSize == 0 || mismatch.RawEvidenceSHA256 == "" {
		t.Fatalf("process evidence metadata = %#v", mismatch)
	}
	if _, err := os.Stat(mismatch.RawEvidence); err != nil {
		t.Fatalf("process evidence file: %v", err)
	}
}
