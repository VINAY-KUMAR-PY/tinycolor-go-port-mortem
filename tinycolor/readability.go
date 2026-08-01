package tinycolor

import "strings"

// ReadabilityOptions selects WCAG 2 level (AA/AAA) and text size
// (small/large). Each invalid value falls back independently.
type ReadabilityOptions struct {
	Level string `json:"level,omitempty"`
	Size  string `json:"size,omitempty"`
}

// MostReadableOptions controls the WCAG target and optional black/white
// fallback behavior.
type MostReadableOptions struct {
	ReadabilityOptions
	IncludeFallbackColors bool `json:"includeFallbackColors,omitempty"`
}

// Readability returns the WCAG 2 contrast ratio between two colors.
func Readability(first, second Color) float64 {
	one, two := first.Luminance(), second.Luminance()
	if one < two {
		one, two = two, one
	}
	return (one + 0.05) / (two + 0.05)
}

// IsReadable tests the color pair against a WCAG 2 target.
func IsReadable(first, second Color, options ...ReadabilityOptions) bool {
	level, size := validateReadability(options)
	ratio := Readability(first, second)
	switch level + size {
	case "AAsmall", "AAAlarge":
		return ratio >= 4.5
	case "AAlarge":
		return ratio >= 3
	case "AAAsmall":
		return ratio >= 7
	default:
		return false
	}
}

// MostReadable returns the candidate with the highest contrast. If requested
// and necessary, black and white are considered as fallbacks.
func MostReadable(base Color, candidates []Color, options ...MostReadableOptions) Color {
	var settings MostReadableOptions
	if len(options) > 0 {
		settings = options[0]
	}
	best, bestScore := Color{}, 0.0
	for _, candidate := range candidates {
		if score := Readability(base, candidate); score > bestScore {
			best, bestScore = candidate, score
		}
	}
	if !settings.IncludeFallbackColors || IsReadable(base, best, settings.ReadabilityOptions) {
		return best
	}
	settings.IncludeFallbackColors = false
	return MostReadable(base, []Color{Parse("#fff"), Parse("#000")}, settings)
}

func validateReadability(options []ReadabilityOptions) (string, string) {
	if len(options) == 0 {
		return "AA", "small"
	}
	level := strings.ToUpper(options[0].Level)
	size := strings.ToLower(options[0].Size)
	if level != "AA" && level != "AAA" {
		level = "AA"
	}
	if size != "small" && size != "large" {
		size = "small"
	}
	return level, size
}
