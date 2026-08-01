package tinycolor

import "math"

// Lighten increases HSL lightness by a percentage (default 10).
func (c Color) Lighten(amount ...float64) Color { return c.adjustHSL(defaultAmount(amount), 0, 1) }

// Darken decreases HSL lightness by a percentage (default 10).
func (c Color) Darken(amount ...float64) Color { return c.adjustHSL(-defaultAmount(amount), 0, 1) }

// Saturate increases HSL saturation by a percentage (default 10).
func (c Color) Saturate(amount ...float64) Color { return c.adjustHSL(defaultAmount(amount), 1, 0) }

// Desaturate decreases HSL saturation by a percentage (default 10).
func (c Color) Desaturate(amount ...float64) Color { return c.adjustHSL(-defaultAmount(amount), 1, 0) }

// Greyscale fully desaturates the color.
func (c Color) Greyscale() Color { return c.Desaturate(100) }

// Brighten adds a percentage of 255 to each rounded RGB channel (default 10).
func (c Color) Brighten(amount ...float64) Color {
	value := defaultAmount(amount)
	rgb := c.RGB()
	delta := jsRound(255 * -(value / 100))
	return c.withChannels(
		clamp(float64(rgb.R)-delta, 0, 255),
		clamp(float64(rgb.G)-delta, 0, 255),
		clamp(float64(rgb.B)-delta, 0, 255),
		c.a,
	)
}

// Spin rotates hue by degrees and wraps values outside [-360,360].
func (c Color) Spin(amount float64) Color {
	hsl := c.HSL()
	hue := math.Mod(hsl.H+amount, 360)
	if hue < 0 {
		hue += 360
	}
	r, g, b := hslToRGB(hue, modelFraction(hsl.S), modelFraction(hsl.L))
	return c.withChannels(r, g, b, c.a)
}

func (c Color) adjustHSL(amount float64, saturation, lightness float64) Color {
	hsl := c.HSL()
	if saturation != 0 {
		hsl.S = clamp(hsl.S+amount/100, 0, 1)
	}
	if lightness != 0 {
		hsl.L = clamp(hsl.L+amount/100, 0, 1)
	}
	r, g, b := hslToRGB(hsl.H, modelFraction(hsl.S), modelFraction(hsl.L))
	return c.withChannels(r, g, b, c.a)
}

func (c Color) withChannels(r, g, b, a float64) Color {
	// TinyColor modifications update channels even when the original parse was
	// invalid, while retaining the original false validity flag. Construct the
	// normalized channels as valid first so newColor does not replace them with
	// black, then restore the source validity evidence.
	updated := newColor(r, g, b, a, true, c.format, c.original)
	updated.valid = c.valid
	return updated
}

func defaultAmount(amount []float64) float64 {
	if len(amount) == 0 || math.IsNaN(amount[0]) {
		return 10
	}
	return amount[0]
}
