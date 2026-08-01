package differential

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func loadCorpus(filename string) ([]requestCase, []string, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, nil, fmt.Errorf("read corpus: %w", err)
	}
	var config corpusConfig
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, nil, fmt.Errorf("decode corpus: %w", err)
	}
	if config.SchemaVersion != 1 {
		return nil, nil, fmt.Errorf("unsupported corpus schema version %d", config.SchemaVersion)
	}
	namesPath := filepath.Join(filepath.Dir(filename), config.Expansion.CSSNames)
	namesData, err := os.ReadFile(namesPath)
	if err != nil {
		return nil, nil, fmt.Errorf("read CSS names: %w", err)
	}
	var names []string
	if err := json.Unmarshal(namesData, &names); err != nil {
		return nil, nil, fmt.Errorf("decode CSS names: %w", err)
	}

	curated := make([]requestCase, 0, len(names)*len(config.Expansion.NameCaseForms)+4096+len(config.Cases))
	for _, name := range names {
		for _, form := range config.Expansion.NameCaseForms {
			curated = append(curated, requestCase{
				ID:     "name-" + name + "-" + form,
				Source: "curated",
				Class:  "valid",
				Request: map[string]any{
					"op":    "inspect",
					"input": nameCase(name, form),
				},
			})
		}
	}
	if config.Expansion.IncludeAllHex3 {
		for value := 0; value < 4096; value++ {
			curated = append(curated, requestCase{
				ID:     fmt.Sprintf("hex3-%03x", value),
				Source: "curated",
				Class:  "valid",
				Request: map[string]any{
					"op":    "inspect",
					"input": fmt.Sprintf("#%03x", value),
				},
			})
		}
	}
	for _, item := range config.Cases {
		if item.ID == "" || item.Class == "" || item.Request == nil {
			return nil, nil, fmt.Errorf("curated case requires id, class, and request")
		}
		curated = append(curated, requestCase{ID: item.ID, Source: "curated", Class: item.Class, Request: item.Request})
	}
	return curated, names, nil
}

func nameCase(name, form string) string {
	switch form {
	case "lower":
		return strings.ToLower(name)
	case "upper":
		return strings.ToUpper(name)
	case "title":
		if name == "" {
			return name
		}
		return strings.ToUpper(name[:1]) + strings.ToLower(name[1:])
	default:
		return name
	}
}

type splitMix64 struct{ state uint64 }

func (generator *splitMix64) next() uint64 {
	generator.state += 0x9e3779b97f4a7c15
	value := generator.state
	value = (value ^ (value >> 30)) * 0xbf58476d1ce4e5b9
	value = (value ^ (value >> 27)) * 0x94d049bb133111eb
	return value ^ (value >> 31)
}

func (generator *splitMix64) integer(limit int) int {
	if limit <= 0 {
		return 0
	}
	return int(generator.next() % uint64(limit))
}

func (generator *splitMix64) choose(values []string) string {
	return values[generator.integer(len(values))]
}

func generatedCases(seed uint64, count int, names []string) []requestCase {
	generator := splitMix64{state: seed}
	result := make([]requestCase, 0, count)
	for index := 0; index < count; index++ {
		result = append(result, nextGeneratedCase(&generator, seed, index, names))
	}
	return result
}

func nextGeneratedCase(generator *splitMix64, seed uint64, index int, names []string) requestCase {
	input, class := generatedInput(generator, index, names)
	return requestCase{
		ID:      fmt.Sprintf("generated-%d-%09d", seed, index),
		Source:  "generated",
		Class:   class,
		Request: generatedRequest(generator, index, input, names),
	}
}

func generatedInput(generator *splitMix64, index int, names []string) (string, string) {
	invalid := []string{
		"", " ", "#", "#12", "#12345", "#xyz", "rgb()", "rgb(1,2)", "rgb(1,2,three)",
		"rgba(1,2,3)", "hsl(1,2,3)", "hsv(,,)", "not-a-colour", "transparent!", "#123456789",
		"rgb(1,2,3) trailing", "hsl(1rad, 2%, 3%)", "rgb((1),2,3)", "null", "undefined",
	}
	if index%37 == 0 {
		length := generator.integer(24) + 1
		value := make([]byte, length)
		for offset := range value {
			value[offset] = byte(32 + generator.integer(95))
		}
		return string(value), "invalid"
	}
	if index%53 == 0 {
		mutations := []string{
			names[generator.integer(len(names))] + "!",
			"rgb(1,,2,3)",
			"rgb(12.7.49, 0, 0)",
			"hsl(120 50%% 50%)",
			"#12 3456",
			"rgba(1,2,3,+-0.5)",
			"rgb(999999999999999999999, -999999999999999999999, 1)",
			"hsl 120 100% 50%",
		}
		value := mutations[generator.integer(len(mutations))]
		if strings.HasPrefix(value, "rgb(999") || strings.HasPrefix(value, "hsl 120") {
			return value, "valid"
		}
		return value, "invalid"
	}
	if index%11 == 0 {
		return invalid[generator.integer(len(invalid))], "invalid"
	}
	r := generator.integer(512) - 128
	g := generator.integer(512) - 128
	b := generator.integer(512) - 128
	a := float64(generator.integer(1501)-250) / 1000
	h := generator.integer(2161) - 1080
	s := generator.integer(15001) - 2500
	l := generator.integer(15001) - 2500
	switch index % 14 {
	case 0:
		return names[generator.integer(len(names))], "valid"
	case 1:
		return strings.ToUpper(names[generator.integer(len(names))]), "valid"
	case 2:
		return fmt.Sprintf("#%03x", generator.integer(4096)), "valid"
	case 3:
		return fmt.Sprintf("#%06x", generator.integer(1<<24)), "valid"
	case 4:
		return fmt.Sprintf("#%04x", generator.integer(1<<16)), "valid"
	case 5:
		return fmt.Sprintf("#%08x", generator.next()&0xffffffff), "valid"
	case 6:
		return fmt.Sprintf("rgb(%d, %d, %d)", r, g, b), "valid"
	case 7:
		return fmt.Sprintf("rgba(%d,%d,%d,%.3f)", r, g, b, a), "valid"
	case 8:
		return fmt.Sprintf("rgb(%.2f%%, %.2f%%, %.2f%%)", float64(r)/2, float64(g)/2, float64(b)/2), "valid"
	case 9:
		return fmt.Sprintf("rgba(%.2f%%,%.2f%%,%.2f%%,%.3f)", float64(r)/2, float64(g)/2, float64(b)/2, a), "valid"
	case 10:
		return fmt.Sprintf("hsl(%d, %.2f%%, %.2f%%)", h, float64(s)/100, float64(l)/100), "valid"
	case 11:
		return fmt.Sprintf("hsla(%d,%.2f%%,%.2f%%,%.3f)", h, float64(s)/100, float64(l)/100, a), "valid"
	case 12:
		return fmt.Sprintf("hsv(%d, %.2f%%, %.2f%%)", h, float64(s)/100, float64(l)/100), "valid"
	default:
		return fmt.Sprintf(" \tHsVa(%d,%.2f%%,%.2f%%,%.3f) \n", h, float64(s)/100, float64(l)/100, a), "valid"
	}
}

func generatedRequest(generator *splitMix64, index int, input string, names []string) map[string]any {
	request := map[string]any{"input": input}
	other, _ := generatedInput(generator, index+1, names)
	amounts := []float64{-400, -100, -12.5, -0.01, 0, 0.01, 10, 33.333, 50, 99.999, 100, 400}
	formats := []string{"rgb", "prgb", "hex", "hex3", "hex4", "hex6", "hex8", "name", "hsl", "hsv", "unknown"}
	operations := []string{
		"inspect", "lighten", "brighten", "darken", "saturate", "desaturate", "greyscale", "spin", "mix",
		"readability", "isReadable", "mostReadable", "filter", "complement", "analogous", "monochromatic",
		"splitComplement", "triad", "tetrad", "polyad",
	}
	op := operations[index%len(operations)]
	request["op"] = op
	switch op {
	case "inspect":
		request["format"] = formats[generator.integer(len(formats))]
	case "lighten", "brighten", "darken", "saturate", "desaturate", "spin":
		request["amount"] = amounts[generator.integer(len(amounts))]
		if index%17 == 0 {
			request["repeat"] = []int{2, 5, 25, 100}[generator.integer(4)]
		}
	case "greyscale":
		if index%31 == 0 {
			request["repeat"] = 3
		}
	case "mix":
		request["other"] = other
		request["amount"] = amounts[generator.integer(len(amounts))]
		if index%29 == 0 {
			request["repeat"] = 8
		}
	case "readability":
		request["other"] = other
	case "isReadable":
		request["other"] = other
		request["level"] = []string{"AA", "AAA", "bad"}[generator.integer(3)]
		request["size"] = []string{"small", "large", "bad"}[generator.integer(3)]
	case "mostReadable":
		request["colors"] = []string{other, names[generator.integer(len(names))], "#000", "#fff"}
		request["level"] = []string{"AA", "AAA"}[generator.integer(2)]
		request["size"] = []string{"small", "large"}[generator.integer(2)]
		request["includeFallbackColors"] = index%2 == 0
	case "filter":
		request["other"] = other
		request["gradientType"] = index%2 == 0
	case "analogous":
		request["results"] = []int{0, 1, 3, 6, 12}[generator.integer(5)]
		request["slices"] = []int{0, 1, 12, 30, 48}[generator.integer(5)]
	case "monochromatic":
		request["results"] = []int{0, 1, 3, 6, 17}[generator.integer(5)]
	case "polyad":
		request["results"] = []int{3, 4}[generator.integer(2)]
	}
	return request
}
