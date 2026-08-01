package tinycolor

import (
	"fmt"
	"strconv"
)

// Hex returns six lowercase RGB hexadecimal digits.
func (c Color) Hex() string { return rgbHex(c, false) }

// Hex3 returns three digits when each RGB byte is compressible, otherwise six.
func (c Color) Hex3() string { return rgbHex(c, true) }

// Hex8 returns eight lowercase RGBA hexadecimal digits.
func (c Color) Hex8() string { return rgbaHex(c, false) }

// Hex4 returns four digits when all RGBA bytes are compressible, otherwise eight.
func (c Color) Hex4() string { return rgbaHex(c, true) }

// HexString returns a hash-prefixed six-digit RGB value.
func (c Color) HexString() string { return "#" + c.Hex() }

// Hex3String returns a hash-prefixed compressed RGB value when possible.
func (c Color) Hex3String() string { return "#" + c.Hex3() }

// Hex8String returns a hash-prefixed eight-digit RGBA value.
func (c Color) Hex8String() string { return "#" + c.Hex8() }

// Hex4String returns a hash-prefixed compressed RGBA value when possible.
func (c Color) Hex4String() string { return "#" + c.Hex4() }

// RGBString formats rgb(...) or rgba(...), including TinyColor's two-decimal
// alpha rounding.
func (c Color) RGBString() string {
	rgb := c.RGB()
	if c.a == 1 {
		return fmt.Sprintf("rgb(%d, %d, %d)", rgb.R, rgb.G, rgb.B)
	}
	return fmt.Sprintf("rgba(%d, %d, %d, %s)", rgb.R, rgb.G, rgb.B, alphaString(c.a))
}

// PercentageRGBString formats percentage rgb(...) or rgba(...).
func (c Color) PercentageRGBString() string {
	rgb := c.PercentageRGB()
	if c.a == 1 {
		return fmt.Sprintf("rgb(%s, %s, %s)", rgb.R, rgb.G, rgb.B)
	}
	return fmt.Sprintf("rgba(%s, %s, %s, %s)", rgb.R, rgb.G, rgb.B, alphaString(c.a))
}

// HSLString formats hsl(...) or hsla(...).
func (c Color) HSLString() string {
	hsl := c.HSL()
	h, s, l := int(jsRound(hsl.H)), int(jsRound(hsl.S*100)), int(jsRound(hsl.L*100))
	if c.a == 1 {
		return fmt.Sprintf("hsl(%d, %d%%, %d%%)", h, s, l)
	}
	return fmt.Sprintf("hsla(%d, %d%%, %d%%, %s)", h, s, l, alphaString(c.a))
}

// HSVString formats hsv(...) or hsva(...).
func (c Color) HSVString() string {
	hsv := c.HSV()
	h, s, v := int(jsRound(hsv.H)), int(jsRound(hsv.S*100)), int(jsRound(hsv.V*100))
	if c.a == 1 {
		return fmt.Sprintf("hsv(%d, %d%%, %d%%)", h, s, v)
	}
	return fmt.Sprintf("hsva(%d, %d%%, %d%%, %s)", h, s, v, alphaString(c.a))
}

// Name returns the TinyColor CSS name for an opaque color. Transparent black
// returns "transparent"; other alpha colors have no name.
func (c Color) Name() (string, bool) {
	if c.a == 0 {
		return "transparent", true
	}
	if c.a < 1 {
		return "", false
	}
	name, ok := colorNames[c.Hex3()]
	return name, ok
}

// String uses the parsed input format, including TinyColor's automatic rgba
// fallback when the detected format cannot carry alpha.
func (c Color) String() string {
	format := c.format
	if c.a < 1 && (format == FormatHex || format == FormatHex3 || format == FormatHex4 || format == FormatHex6 || format == FormatHex8 || format == FormatName) {
		if format == FormatName && c.a == 0 {
			if name, ok := c.Name(); ok {
				return name
			}
		}
		return c.RGBString()
	}
	formatted := c.StringAs(format)
	if formatted == "" {
		return c.HexString()
	}
	return formatted
}

// StringAs explicitly formats a color. Unknown formats and colors without a
// CSS name fall back to six-digit hex, matching TinyColor's toString.
func (c Color) StringAs(format Format) string {
	switch format {
	case FormatRGB:
		return c.RGBString()
	case FormatPRGB:
		return c.PercentageRGBString()
	case FormatHex, FormatHex6:
		return c.HexString()
	case FormatHex3:
		return c.Hex3String()
	case FormatHex4:
		return c.Hex4String()
	case FormatHex8:
		return c.Hex8String()
	case FormatName:
		if name, ok := c.Name(); ok {
			return name
		}
		return c.HexString()
	case FormatHSL:
		return c.HSLString()
	case FormatHSV:
		return c.HSVString()
	default:
		return c.HexString()
	}
}

// Filter returns TinyColor's legacy Microsoft gradient filter representation.
func (c Color) Filter(second ...Color) string {
	return c.FilterWithGradientType(false, second...)
}

// FilterWithGradientType returns TinyColor's legacy Microsoft gradient filter
// representation and optionally includes the historical GradientType=1 flag.
func (c Color) FilterWithGradientType(gradientType bool, second ...Color) string {
	first := argbHex(c)
	last := first
	if len(second) > 0 {
		last = argbHex(second[0])
	}
	prefix := ""
	if gradientType {
		prefix = "GradientType = 1, "
	}
	return "progid:DXImageTransform.Microsoft.gradient(" + prefix + "startColorstr=#" + first + ",endColorstr=#" + last + ")"
}

func rgbHex(c Color, compress bool) string {
	rgb := c.RGB()
	value := fmt.Sprintf("%02x%02x%02x", rgb.R, rgb.G, rgb.B)
	if compress && value[0] == value[1] && value[2] == value[3] && value[4] == value[5] {
		return string([]byte{value[0], value[2], value[4]})
	}
	return value
}

func rgbaHex(c Color, compress bool) string {
	rgb := c.RGB()
	alpha := int(jsRound(c.a * 255))
	value := fmt.Sprintf("%02x%02x%02x%02x", rgb.R, rgb.G, rgb.B, alpha)
	if compress && value[0] == value[1] && value[2] == value[3] && value[4] == value[5] && value[6] == value[7] {
		return string([]byte{value[0], value[2], value[4], value[6]})
	}
	return value
}

func argbHex(c Color) string {
	rgb := c.RGB()
	return fmt.Sprintf("%02x%02x%02x%02x", int(jsRound(c.a*255)), rgb.R, rgb.G, rgb.B)
}

func alphaString(alpha float64) string {
	return strconv.FormatFloat(jsRound(alpha*100)/100, 'f', -1, 64)
}

func percentageString(channel float64) string {
	percentage := int(jsRound(boundNumber(channel, 255) * 100))
	return strconv.Itoa(percentage) + "%"
}
