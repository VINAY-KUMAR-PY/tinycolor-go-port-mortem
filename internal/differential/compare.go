package differential

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

func decodeResponse(data []byte) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("trailing JSON value")
		}
		return nil, fmt.Errorf("trailing JSON: %w", err)
	}
	return value, nil
}

func compareResponses(reference, target []byte) (*difference, error) {
	want, err := decodeResponse(reference)
	if err != nil {
		return nil, fmt.Errorf("reference response: %w", err)
	}
	got, err := decodeResponse(target)
	if err != nil {
		return nil, fmt.Errorf("Go response: %w", err)
	}
	return compareValue("$", want, got), nil
}

func compareValue(path string, reference, target any) *difference {
	switch want := reference.(type) {
	case nil:
		if target != nil {
			return newDifference(path, reference, target, "exact")
		}
		return nil
	case bool:
		got, ok := target.(bool)
		if !ok || want != got {
			return newDifference(path, reference, target, classifyPath(path, "exact"))
		}
		return nil
	case string:
		got, ok := target.(string)
		if !ok || want != got {
			return newDifference(path, reference, target, classifyPath(path, "string"))
		}
		return nil
	case json.Number:
		got, ok := target.(json.Number)
		if !ok {
			return newDifference(path, reference, target, "exact")
		}
		if exactIntegerPath(path) {
			if want.String() != got.String() {
				return newDifference(path, reference, target, "exact")
			}
			return nil
		}
		if numbersEqual(want, got) {
			return nil
		}
		kind := "float"
		if integerNumber(want.String()) && integerNumber(got.String()) {
			kind = "exact"
		}
		return newDifference(path, reference, target, classifyPath(path, kind))
	case []any:
		got, ok := target.([]any)
		if !ok {
			return newDifference(path, reference, target, "exact")
		}
		if len(want) != len(got) {
			return newDifference(path, len(want), len(got), "array-length")
		}
		if arraysArePermutation(want, got) && !arraysIdentical(want, got) {
			return newDifference(path, reference, target, "ordering")
		}
		for index := range want {
			if diff := compareValue(fmt.Sprintf("%s[%d]", path, index), want[index], got[index]); diff != nil {
				return diff
			}
		}
		return nil
	case map[string]any:
		got, ok := target.(map[string]any)
		if !ok {
			return newDifference(path, reference, target, "exact")
		}
		wantKeys := sortedKeys(want)
		gotKeys := sortedKeys(got)
		if strings.Join(wantKeys, "\x00") != strings.Join(gotKeys, "\x00") {
			return newDifference(path+".<keys>", wantKeys, gotKeys, "exact")
		}
		for _, key := range wantKeys {
			childPath := path + "." + key
			if childPath == "$.error.message" {
				continue
			}
			if diff := compareValue(childPath, want[key], got[key]); diff != nil {
				return diff
			}
		}
		return nil
	default:
		return newDifference(path, reference, target, "exact")
	}
}

func exactIntegerPath(path string) bool {
	return strings.HasSuffix(path, ".rgb.r") || strings.HasSuffix(path, ".rgb.g") || strings.HasSuffix(path, ".rgb.b")
}

func numbersEqual(reference, target json.Number) bool {
	if reference.String() == target.String() {
		return true
	}
	want, wantErr := reference.Float64()
	got, gotErr := target.Float64()
	if wantErr != nil || gotErr != nil {
		return false
	}
	delta := math.Abs(want - got)
	return delta <= floatTolerance || delta <= floatTolerance*math.Max(math.Abs(want), math.Abs(got))
}

func integerNumber(value string) bool {
	if value == "" {
		return false
	}
	if value[0] == '-' {
		value = value[1:]
	}
	if value == "" {
		return false
	}
	for _, character := range value {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}

func sortedKeys(value map[string]any) []string {
	keys := make([]string, 0, len(value))
	for key := range value {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func canonical(value any) string {
	data, _ := json.Marshal(value)
	return string(data)
}

func arraysIdentical(reference, target []any) bool {
	return canonical(reference) == canonical(target)
}

func arraysArePermutation(reference, target []any) bool {
	want := make([]string, len(reference))
	got := make([]string, len(target))
	for index := range reference {
		want[index], got[index] = canonical(reference[index]), canonical(target[index])
	}
	sort.Strings(want)
	sort.Strings(got)
	return strings.Join(want, "\x00") == strings.Join(got, "\x00")
}

func classifyPath(path, fallback string) string {
	lower := strings.ToLower(path)
	if strings.HasSuffix(lower, ".valid") {
		return "validity"
	}
	if strings.Contains(lower, "format") {
		return "format"
	}
	if strings.HasSuffix(lower, ".error.code") {
		return "exact"
	}
	if strings.Contains(lower, "string") || strings.HasSuffix(lower, ".hex") || strings.HasSuffix(lower, ".hex3") || strings.HasSuffix(lower, ".hex4") || strings.HasSuffix(lower, ".hex8") || strings.HasSuffix(lower, ".name") || strings.HasSuffix(lower, ".filter") {
		return "string"
	}
	return fallback
}

func newDifference(path string, reference, target any, category string) *difference {
	return &difference{Path: path, Category: category, Reference: reference, Go: target}
}

func signature(diff *difference) string {
	digest := sha256.Sum256([]byte(diff.Category + "\x00" + diff.Path))
	return hex.EncodeToString(digest[:8])
}
