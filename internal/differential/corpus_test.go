package differential

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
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

func TestFragileCorpusIsDeterministicSeededAndCoversEveryRegion(t *testing.T) {
	first := fragileCases(20260803, 256)
	second := fragileCases(20260803, 256)
	if !reflect.DeepEqual(first, second) {
		t.Fatal("same seed produced different fragile corpus")
	}
	third := fragileCases(20260804, 256)
	if reflect.DeepEqual(first, third) {
		t.Fatal("different seeds produced identical fragile corpus")
	}

	wantRegions := map[string]int{
		fragileInvalidModification: 64,
		fragileObjectPercentage:    64,
		fragileNearHalfRounding:    64,
		fragileExponentResidue:     64,
	}
	gotRegions := map[string]int{}
	encoded := make([]string, 0, len(first))
	for _, item := range first {
		gotRegions[item.Region]++
		data, err := json.Marshal(item.Request)
		if err != nil {
			t.Fatal(err)
		}
		encoded = append(encoded, string(data))
	}
	if !reflect.DeepEqual(gotRegions, wantRegions) {
		t.Fatalf("fragile region counts = %#v, want %#v", gotRegions, wantRegions)
	}
	joined := strings.Join(encoded, "\n")
	for _, boundary := range []string{
		"49.99999999999999", "50.00000000000001", "0.49999999999999994", "0.5000000000000001", "1e-12",
	} {
		if !strings.Contains(joined, boundary) {
			t.Errorf("fragile corpus does not contain boundary %q", boundary)
		}
	}
}

func TestFragileCorpusBeginsWithHistoricalReproductions(t *testing.T) {
	cases := fragileCases(7, 4)
	want := []map[string]any{
		{"op": "brighten", "input": "", "amount": 50.0},
		{"op": "analogous", "input": "hsl(838, -2.07%, 6.91%)", "results": 12, "slices": 12},
		{"op": "analogous", "input": "rgb(102.00%, -1.00%, -12.50%)", "results": 3, "slices": 12},
		{"op": "desaturate", "input": "DARKMAGENTA", "amount": 50.0, "repeat": 2},
	}
	for index := range want {
		if !reflect.DeepEqual(cases[index].Request, want[index]) {
			t.Errorf("case %d = %#v, want %#v", index, cases[index].Request, want[index])
		}
	}
}

func TestValidateOptionsAcceptsFragileMode(t *testing.T) {
	options := Options{Mode: "fragile", Timeout: time.Second}
	if err := validateOptions(&options); err != nil {
		t.Fatal(err)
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
