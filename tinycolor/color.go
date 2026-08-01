package tinycolor

import (
	"math"
	"strconv"
)

// Format identifies the input representation detected by Parse or selected by
// a constructor.
type Format string

const (
	FormatUnknown Format = ""
	FormatName    Format = "name"
	FormatRGB     Format = "rgb"
	FormatPRGB    Format = "prgb"
	FormatHSL     Format = "hsl"
	FormatHSV     Format = "hsv"
	FormatHex     Format = "hex"
	FormatHex3    Format = "hex3"
	FormatHex4    Format = "hex4"
	FormatHex6    Format = "hex6"
	FormatHex8    Format = "hex8"
)

// RGB is TinyColor's rounded RGB representation.
type RGB struct {
	R int     `json:"r"`
	G int     `json:"g"`
	B int     `json:"b"`
	A float64 `json:"a"`
}

// PercentageRGB is TinyColor's rounded percentage RGB representation.
type PercentageRGB struct {
	R string  `json:"r"`
	G string  `json:"g"`
	B string  `json:"b"`
	A float64 `json:"a"`
}

// HSL is a hue, saturation, lightness, and alpha representation. Hue is in
// degrees; saturation, lightness, and alpha are in [0,1].
type HSL struct {
	H float64 `json:"h"`
	S float64 `json:"s"`
	L float64 `json:"l"`
	A float64 `json:"a"`
}

// HSV is a hue, saturation, value, and alpha representation. Hue is in
// degrees; saturation, value, and alpha are in [0,1].
type HSV struct {
	H float64 `json:"h"`
	S float64 `json:"s"`
	V float64 `json:"v"`
	A float64 `json:"a"`
}

// Color is an immutable-by-convention TinyColor value. Its channels are kept
// private so callers cannot bypass clipping or alpha normalization.
type Color struct {
	r        float64
	g        float64
	b        float64
	a        float64
	valid    bool
	format   Format
	original string
}

func newColor(r, g, b, a float64, valid bool, format Format, original string) Color {
	if !finite(r) || !finite(g) || !finite(b) {
		valid = false
	}
	if !valid {
		r, g, b = 0, 0, 0
	}
	r = clamp(r, 0, 255)
	g = clamp(g, 0, 255)
	b = clamp(b, 0, 255)
	a = normalizeAlpha(a)

	// TinyColor prevents sub-one channel values from being mistaken for ratios.
	if r < 1 {
		r = jsRound(r)
	}
	if g < 1 {
		g = jsRound(g)
	}
	if b < 1 {
		b = jsRound(b)
	}
	return Color{r: r, g: g, b: b, a: a, valid: valid, format: format, original: original}
}

// FromRGB creates a color from RGB channels in [0,255]. Out-of-range finite
// values are clipped. Alpha defaults to 1.
func FromRGB(r, g, b float64, alpha ...float64) Color {
	if !finite(r) || !finite(g) || !finite(b) {
		return newColor(0, 0, 0, optionalAlpha(alpha), false, FormatUnknown, "")
	}
	return newColor(boundNumber(r, 255)*255, boundNumber(g, 255)*255, boundNumber(b, 255)*255, optionalAlpha(alpha), true, FormatRGB, "")
}

// FromPercentageRGB creates a color from RGB percentages in [0,100]. Alpha
// defaults to 1.
func FromPercentageRGB(r, g, b float64, alpha ...float64) Color {
	if !finite(r) || !finite(g) || !finite(b) {
		return newColor(0, 0, 0, optionalAlpha(alpha), false, FormatUnknown, "")
	}
	return newColor(percentToChannel(r), percentToChannel(g), percentToChannel(b), optionalAlpha(alpha), true, FormatPRGB, "")
}

// FromHSL creates a color from a degree hue and saturation/lightness values.
// Saturation and lightness in [0,1] are ratios; larger values are percentages.
func FromHSL(h, s, l float64, alpha ...float64) Color {
	if !finite(h) || !finite(s) || !finite(l) {
		return newColor(0, 0, 0, optionalAlpha(alpha), false, FormatUnknown, "")
	}
	r, g, b := hslToRGB(h, modelFraction(s), modelFraction(l))
	return newColor(r, g, b, optionalAlpha(alpha), true, FormatHSL, "")
}

// FromHSV creates a color from a degree hue and saturation/value values.
// Saturation and value in [0,1] are ratios; larger values are percentages.
func FromHSV(h, s, v float64, alpha ...float64) Color {
	if !finite(h) || !finite(s) || !finite(v) {
		return newColor(0, 0, 0, optionalAlpha(alpha), false, FormatUnknown, "")
	}
	r, g, b := hsvToRGB(h, modelFraction(s), modelFraction(v))
	return newColor(r, g, b, optionalAlpha(alpha), true, FormatHSV, "")
}

// FromRatioRGB creates a color using TinyColor's fromRatio rules. Values at or
// below one are interpreted as ratios; larger values retain ordinary RGB
// semantics.
func FromRatioRGB(r, g, b float64, alpha ...float64) Color {
	if !finite(r) || !finite(g) || !finite(b) {
		return newColor(0, 0, 0, optionalAlpha(alpha), false, FormatUnknown, "")
	}
	format := FormatRGB
	if r <= 1 {
		format = FormatPRGB
	}
	return newColor(ratioRGBChannel(r), ratioRGBChannel(g), ratioRGBChannel(b), optionalAlpha(alpha), true, format, "")
}

// FromRatioHSL creates an HSL color using ratios for values at or below one.
func FromRatioHSL(h, s, l float64, alpha ...float64) Color {
	if h <= 1 {
		h *= 360
	}
	return FromHSL(h, s, l, alpha...)
}

// FromRatioHSV creates an HSV color using ratios for values at or below one.
func FromRatioHSV(h, s, v float64, alpha ...float64) Color {
	if h <= 1 {
		h *= 360
	}
	return FromHSV(h, s, v, alpha...)
}

// Valid reports whether the original input was successfully parsed or built.
func (c Color) Valid() bool { return c.valid }

// Format reports the detected input format.
func (c Color) Format() Format { return c.format }

// OriginalInput returns the exact string supplied to Parse. Numeric
// constructors return an empty string because Go does not retain an input
// object identity.
func (c Color) OriginalInput() string { return c.original }

// Alpha returns the normalized alpha value.
func (c Color) Alpha() float64 { return c.a }

// WithAlpha returns a copy with TinyColor-compatible alpha normalization.
func (c Color) WithAlpha(alpha float64) Color {
	c.a = normalizeAlpha(alpha)
	return c
}

// Clone returns an independent value copy.
func (c Color) Clone() Color { return c }

// RGB returns rounded channels, matching TinyColor's toRgb behavior.
func (c Color) RGB() RGB {
	return RGB{R: int(jsRound(c.r)), G: int(jsRound(c.g)), B: int(jsRound(c.b)), A: c.a}
}

// PercentageRGB returns rounded percentage channels.
func (c Color) PercentageRGB() PercentageRGB {
	return PercentageRGB{
		R: percentageString(c.r),
		G: percentageString(c.g),
		B: percentageString(c.b),
		A: c.a,
	}
}

// HSL returns the HSL representation.
func (c Color) HSL() HSL {
	h, s, l := rgbToHSL(c.r, c.g, c.b)
	return HSL{H: h * 360, S: s, L: l, A: c.a}
}

// HSV returns the HSV representation.
func (c Color) HSV() HSV {
	h, s, v := rgbToHSV(c.r, c.g, c.b)
	return HSV{H: h * 360, S: s, V: v, A: c.a}
}

// Brightness returns the AERT perceived brightness in [0,255].
func (c Color) Brightness() float64 {
	rgb := c.RGB()
	return (float64(rgb.R)*299 + float64(rgb.G)*587 + float64(rgb.B)*114) / 1000
}

// Luminance returns WCAG 2 relative luminance in [0,1].
func (c Color) Luminance() float64 {
	rgb := c.RGB()
	linear := func(channel int) float64 {
		s := float64(channel) / 255
		if s <= 0.03928 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*linear(rgb.R) + 0.7152*linear(rgb.G) + 0.0722*linear(rgb.B)
}

// IsDark reports whether TinyColor's brightness threshold classifies the color
// as dark.
func (c Color) IsDark() bool { return c.Brightness() < 128 }

// IsLight reports the inverse of IsDark.
func (c Color) IsLight() bool { return !c.IsDark() }

// Equals compares TinyColor's rounded RGBA string representation.
func (c Color) Equals(other Color) bool { return c.RGBString() == other.RGBString() }

// Equals compares two colors using TinyColor's rounded RGBA semantics.
func Equals(a, b Color) bool { return a.Equals(b) }

func optionalAlpha(alpha []float64) float64 {
	if len(alpha) == 0 {
		return 1
	}
	return alpha[0]
}

func normalizeAlpha(alpha float64) float64 {
	if !finite(alpha) || alpha < 0 || alpha > 1 {
		return 1
	}
	if alpha == 0 {
		return 0
	}
	return alpha
}

func finite(value float64) bool { return !math.IsNaN(value) && !math.IsInf(value, 0) }

func clamp(value, minValue, maxValue float64) float64 {
	return math.Min(maxValue, math.Max(minValue, value))
}

// jsRound follows JavaScript Math.round's comparison semantics. Writing this
// as floor(x+0.5) is not equivalent for the representable float immediately
// below a half because the addition itself can round up to the integer.
func jsRound(value float64) float64 {
	lower := math.Floor(value)
	if value-lower < 0.5 {
		return lower
	}
	return lower + 1
}

func boundNumber(value, maxValue float64) float64 {
	value = clamp(value, 0, maxValue)
	if math.Abs(value-maxValue) < 0.000001 {
		return 1
	}
	return math.Mod(value, maxValue) / maxValue
}

func percentToChannel(value float64) float64 {
	value = clamp(value, 0, 100)
	return math.Trunc(value*255) / 100
}

func ratioRGBChannel(value float64) float64 {
	if value <= 1 {
		return percentToChannel(value * 100)
	}
	return boundNumber(value, 255) * 255
}

func modelFraction(value float64) float64 {
	if value <= 1 {
		// TinyColor converts object-model ratios to percentage strings, then
		// truncates those percentages to two decimal places in bound01. Preserve
		// the two JavaScript multiplications and intervening Number-to-string
		// conversion: combining them into value*10000 changes edge rounding.
		percentage := clamp(value, 0, 1) * 100
		text := strconv.FormatFloat(percentage, 'g', -1, 64)
		percentage, _ = strconv.ParseFloat(text, 64)
		truncatedPercentage := jsParseIntNumber(percentage*100) / 100
		if math.Abs(truncatedPercentage-100) < 0.000001 {
			return 1
		}
		return math.Mod(truncatedPercentage, 100) / 100
	}
	return clamp(value, 0, 100) / 100
}

// jsParseIntNumber emulates parseInt(number, 10), including the surprising
// exponent-notation behavior used by TinyColor's bound01. For example,
// parseInt(1.1e-12, 10) is 1 because JavaScript first converts the number to
// "1.1e-12" and consumes the leading decimal digit.
func jsParseIntNumber(value float64) float64 {
	text := strconv.FormatFloat(value, 'g', -1, 64)
	end := 0
	if len(text) > 0 && (text[0] == '+' || text[0] == '-') {
		end++
	}
	startDigits := end
	for end < len(text) && text[end] >= '0' && text[end] <= '9' {
		end++
	}
	if end == startDigits {
		return 0
	}
	parsed, err := strconv.ParseFloat(text[:end], 64)
	if err != nil {
		return 0
	}
	return parsed
}
