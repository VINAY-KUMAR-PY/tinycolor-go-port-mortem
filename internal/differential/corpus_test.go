package differential

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestGeneratedCorpusIsDeterministic(t *testing.T) {
	names := []string{"red", "blue", "rebeccapurple"}
	first := generatedCases(20260801, 100, names)
	second := generatedCases(20260801, 100, names)
	if !reflect.DeepEqual(first, second) {
		t.Fatal("same seed produced different corpus")
	}
	third := generatedCases(20260802, 100, names)
	firstJSON, _ := json.Marshal(first)
	thirdJSON, _ := json.Marshal(third)
	if reflect.DeepEqual(firstJSON, thirdJSON) {
		t.Fatal("different seed produced identical corpus")
	}
}

func TestCuratedCorpusExpansion(t *testing.T) {
	curated, names, err := loadCorpus("../../differential/corpus/curated.json")
	if err != nil {
		t.Fatal(err)
	}
	wantMinimum := len(names)*3 + 4096
	if len(names) != 149 {
		t.Fatalf("CSS names = %d, want 149", len(names))
	}
	if len(curated) < wantMinimum {
		t.Fatalf("curated cases = %d, want at least %d", len(curated), wantMinimum)
	}
}
