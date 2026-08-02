package tinycolor

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

var (
	hex3Pattern = regexp.MustCompile(`^#?([0-9a-f])([0-9a-f])([0-9a-f])$`)
	hex4Pattern = regexp.MustCompile(`^#?([0-9a-f])([0-9a-f])([0-9a-f])([0-9a-f])$`)
	hex6Pattern = regexp.MustCompile(`^#?([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$`)
	hex8Pattern = regexp.MustCompile(`^#?([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})([0-9a-f]{2})$`)
	cssUnit     = `[+-]?[0-9]*[.]?[0-9]+%?`
	rgbPattern  = functionalPattern("rgb", 3)
	rgbaPattern = functionalPattern("rgba", 4)
	hslPattern  = functionalPattern("hsl", 3)
	hslaPattern = functionalPattern("hsla", 4)
	hsvPattern  = functionalPattern("hsv", 3)
	hsvaPattern = functionalPattern("hsva", 4)
)

func functionalPattern(name string, count int) *regexp.Regexp {
	pattern := name + `[\s|(]+(` + cssUnit + `)[,|\s]+(` + cssUnit + `)[,|\s]+(` + cssUnit + `)`
	if count == 4 {
		pattern += `[,|\s]+(` + cssUnit + `)`
	}
	return regexp.MustCompile(pattern + `\s*\)?`)
}

// Parse accepts TinyColor's named, hex, RGB, HSL, and HSV string forms. An
// invalid input produces an invalid black Color, matching the upstream API.
func Parse(input string) Color {
	color, _ := ParseStrict(input)
	return color
}

// ParseStrict is Parse with an error for callers that need to reject invalid
// input instead of inspecting Color.Valid.
func ParseStrict(input string) (Color, error) {
	original := input
	text := strings.ToLower(strings.TrimSpace(input))
	named := false
	if hex, ok := namedColors[text]; ok {
		text = hex
		named = true
	} else if text == "transparent" {
		return newColor(0, 0, 0, 0, true, FormatName, original), nil
	}

	if match := rgbPattern.FindStringSubmatch(text); match != nil {
		return parsedRGB(match[1], match[2], match[3], "", original)
	}
	if match := rgbaPattern.FindStringSubmatch(text); match != nil {
		return parsedRGB(match[1], match[2], match[3], match[4], original)
	}
	if match := hslPattern.FindStringSubmatch(text); match != nil {
		return parsedModel(match[1], match[2], match[3], "", false, original)
	}
	if match := hslaPattern.FindStringSubmatch(text); match != nil {
		return parsedModel(match[1], match[2], match[3], match[4], false, original)
	}
	if match := hsvPattern.FindStringSubmatch(text); match != nil {
		return parsedModel(match[1], match[2], match[3], "", true, original)
	}
	if match := hsvaPattern.FindStringSubmatch(text); match != nil {
		return parsedModel(match[1], match[2], match[3], match[4], true, original)
	}

	format := FormatHex8
	if named {
		format = FormatName
	}
	if match := hex8Pattern.FindStringSubmatch(text); match != nil {
		return parsedHex(match[1], match[2], match[3], match[4], format, original), nil
	}
	if match := hex6Pattern.FindStringSubmatch(text); match != nil {
		if !named {
			format = FormatHex
		}
		return parsedHex(match[1], match[2], match[3], "", format, original), nil
	}
	if match := hex4Pattern.FindStringSubmatch(text); match != nil {
		return parsedHex(match[1]+match[1], match[2]+match[2], match[3]+match[3], match[4]+match[4], format, original), nil
	}
	if match := hex3Pattern.FindStringSubmatch(text); match != nil {
		if !named {
			format = FormatHex
		}
		return parsedHex(match[1]+match[1], match[2]+match[2], match[3]+match[3], "", format, original), nil
	}

	return newColor(0, 0, 0, 1, false, FormatUnknown, original), fmt.Errorf("%w: %q", ErrInvalidInput, original)
}

func parsedRGB(red, green, blue, alpha, original string) (Color, error) {
	r, errR := boundCSSUnit(red, 255)
	g, errG := boundCSSUnit(green, 255)
	b, errB := boundCSSUnit(blue, 255)
	if errR != nil || errG != nil || errB != nil {
		return newColor(0, 0, 0, 1, false, FormatUnknown, original), fmt.Errorf("%w: %q", ErrInvalidInput, original)
	}
	format := FormatRGB
	if strings.Contains(red, "%") {
		format = FormatPRGB
	}
	return newColor(r*255, g*255, b*255, parseAlpha(alpha), true, format, original), nil
}

func parsedModel(hue, second, third, alpha string, hsv bool, original string) (Color, error) {
	h, errH := boundCSSUnit(hue, 360)
	s, errS := boundModelUnit(second, 100)
	x, errX := boundModelUnit(third, 100)
	if errH != nil || errS != nil || errX != nil {
		return newColor(0, 0, 0, 1, false, FormatUnknown, original), fmt.Errorf("%w: %q", ErrInvalidInput, original)
	}
	var r, g, b float64
	format := FormatHSL
	if hsv {
		r, g, b = hsvToRGB(h*360, s, x)
		format = FormatHSV
	} else {
		r, g, b = hslToRGB(h*360, s, x)
	}
	return newColor(r, g, b, parseAlpha(alpha), true, format, original), nil
}

func parsedHex(red, green, blue, alpha string, format Format, original string) Color {
	parse := func(value string) float64 {
		parsed, _ := strconv.ParseUint(value, 16, 8)
		return float64(parsed)
	}
	a := 1.0
	if alpha != "" {
		a = parse(alpha) / 255
	}
	return newColor(parse(red), parse(green), parse(blue), a, true, format, original)
}

func boundCSSUnit(token string, maxValue float64) (float64, error) {
	value, err := strconv.ParseFloat(strings.TrimSuffix(token, "%"), 64)
	if err != nil {
		return 0, err
	}
	if strings.Contains(token, ".") && value == 1 {
		token, value = "100%", 100
	}
	percentage := strings.Contains(token, "%")
	value = clamp(value, 0, maxValue)
	if percentage {
		value = jsParseIntNumber(value*maxValue) / 100
	}
	if math.Abs(value-maxValue) < 0.000001 {
		return 1, nil
	}
	return math.Mod(value, maxValue) / maxValue, nil
}

func boundModelUnit(token string, maxValue float64) (float64, error) {
	if !strings.Contains(token, "%") {
		value, err := strconv.ParseFloat(token, 64)
		if err != nil {
			return 0, err
		}
		if value <= 1 {
			token = strconv.FormatFloat(value*100, 'g', -1, 64) + "%"
		}
	}
	return boundCSSUnit(token, maxValue)
}

func parseAlpha(token string) float64 {
	if token == "" {
		return 1
	}
	value, err := strconv.ParseFloat(strings.TrimSuffix(token, "%"), 64)
	if err != nil {
		return 1
	}
	return normalizeAlpha(value)
}
