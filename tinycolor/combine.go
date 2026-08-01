package tinycolor

import "math"

// Mix linearly interpolates rounded RGBA channels. Amount defaults to 50 and
// is the percentage of the second color.
func Mix(first, second Color, amount ...float64) Color {
	value := 50.0
	if len(amount) > 0 && !math.IsNaN(amount[0]) {
		value = amount[0]
	}
	p := value / 100
	a, b := first.RGB(), second.RGB()
	return newColor(
		(float64(b.R)-float64(a.R))*p+float64(a.R),
		(float64(b.G)-float64(a.G))*p+float64(a.G),
		(float64(b.B)-float64(a.B))*p+float64(a.B),
		(b.A-a.A)*p+a.A,
		true,
		FormatRGB,
		"",
	)
}

// Complement returns the opposite HSL hue and preserves alpha.
func (c Color) Complement() Color {
	hsl := c.HSL()
	r, g, b := hslToRGB(math.Mod(hsl.H+180, 360), modelFraction(hsl.S), modelFraction(hsl.L))
	return newColor(r, g, b, hsl.A, true, FormatHSL, "")
}

// Polyad returns number evenly spaced hues. Number must be positive.
func (c Color) Polyad(number int) ([]Color, error) {
	if number <= 0 {
		return nil, ErrInvalidPolyad
	}
	hsl := c.HSL()
	result := make([]Color, 0, number)
	result = append(result, c.Clone())
	step := 360 / float64(number)
	for i := 1; i < number; i++ {
		r, g, b := hslToRGB(math.Mod(hsl.H+float64(i)*step, 360), modelFraction(hsl.S), modelFraction(hsl.L))
		result = append(result, newColor(r, g, b, 1, true, FormatHSL, ""))
	}
	return result, nil
}

// Triad returns three evenly spaced hues.
func (c Color) Triad() []Color {
	colors, _ := c.Polyad(3)
	return colors
}

// Tetrad returns four evenly spaced hues.
func (c Color) Tetrad() []Color {
	colors, _ := c.Polyad(4)
	return colors
}

// SplitComplement returns the original and hues offset by 72 and 216 degrees.
func (c Color) SplitComplement() []Color {
	hsl := c.HSL()
	result := []Color{c.Clone()}
	for _, offset := range []float64{72, 216} {
		r, g, b := hslToRGB(math.Mod(hsl.H+offset, 360), modelFraction(hsl.S), modelFraction(hsl.L))
		result = append(result, newColor(r, g, b, 1, true, FormatHSL, ""))
	}
	return result
}

// Analogous returns TinyColor's analogous palette. Results and slices default
// to 6 and 30 when omitted or zero.
func (c Color) Analogous(options ...int) []Color {
	results, slices := 6, 30
	if len(options) > 0 && options[0] != 0 {
		results = options[0]
	}
	if len(options) > 1 && options[1] != 0 {
		slices = options[1]
	}
	if results <= 0 || slices <= 0 {
		return nil
	}
	hsl := c.HSL()
	part := 360 / float64(slices)
	palette := []Color{c.Clone()}
	hsl.H = math.Mod(hsl.H-float64(int(part*float64(results))>>1)+720, 360)
	for remaining := results - 1; remaining > 0; remaining-- {
		hsl.H = math.Mod(hsl.H+part, 360)
		r, g, b := hslToRGB(hsl.H, modelFraction(hsl.S), modelFraction(hsl.L))
		palette = append(palette, newColor(r, g, b, hsl.A, true, FormatHSL, ""))
	}
	return palette
}

// Monochromatic returns TinyColor's HSV value-cycle palette. Results defaults
// to 6 when omitted or zero.
func (c Color) Monochromatic(options ...int) []Color {
	results := 6
	if len(options) > 0 && options[0] != 0 {
		results = options[0]
	}
	if results <= 0 {
		return nil
	}
	hsv := c.HSV()
	value := hsv.V
	palette := make([]Color, 0, results)
	modification := 1 / float64(results)
	for i := 0; i < results; i++ {
		r, g, b := hsvToRGB(hsv.H, modelFraction(hsv.S), modelFraction(value))
		palette = append(palette, newColor(r, g, b, 1, true, FormatHSV, ""))
		value = math.Mod(value+modification, 1)
	}
	return palette
}
