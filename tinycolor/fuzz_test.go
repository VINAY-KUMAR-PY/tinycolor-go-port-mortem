package tinycolor

import (
	"math"
	"testing"
)

func FuzzParseNeverPanics(f *testing.F) {
	for _, seed := range []string{"", "red", "#ff000080", "rgb(1.0 0 0)", "hsla(0,100%,50%,.5)", "\x00"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) { _ = Parse(input) })
}

func FuzzRGBHSLRoundTrip(f *testing.F) {
	f.Add(uint8(0), uint8(0), uint8(0))
	f.Add(uint8(255), uint8(127), uint8(1))
	f.Fuzz(func(t *testing.T, r, g, b uint8) {
		original := FromRGB(float64(r), float64(g), float64(b))
		hsl := original.HSL()
		roundTrip := FromHSL(hsl.H, hsl.S, hsl.L)
		assertRGBTolerance(t, original, roundTrip, 1)
	})
}

func FuzzRGBHSVRoundTrip(f *testing.F) {
	f.Add(uint8(0), uint8(0), uint8(0))
	f.Add(uint8(17), uint8(199), uint8(254))
	f.Fuzz(func(t *testing.T, r, g, b uint8) {
		original := FromRGB(float64(r), float64(g), float64(b))
		hsv := original.HSV()
		roundTrip := FromHSV(hsv.H, hsv.S, hsv.V)
		assertRGBTolerance(t, original, roundTrip, 1)
	})
}

func FuzzHexRoundTrip(f *testing.F) {
	f.Add(uint8(0), uint8(255), uint8(127), uint8(128))
	f.Fuzz(func(t *testing.T, r, g, b, a uint8) {
		color := FromRGB(float64(r), float64(g), float64(b), float64(a)/255)
		parsed := Parse(color.Hex8String())
		if parsed.Hex8() != color.Hex8() {
			t.Fatalf("%s became %s", color.Hex8(), parsed.Hex8())
		}
	})
}

func FuzzAlphaClamped(f *testing.F) {
	f.Add(0.0)
	f.Add(.555)
	f.Add(-1.0)
	f.Add(2.0)
	f.Fuzz(func(t *testing.T, alpha float64) {
		color := FromRGB(10, 20, 30, alpha)
		if color.Alpha() < 0 || color.Alpha() > 1 || math.IsNaN(color.Alpha()) || math.IsInf(color.Alpha(), 0) {
			t.Fatalf("alpha %v normalized to %v", alpha, color.Alpha())
		}
	})
}

func FuzzOperationsStayBounded(f *testing.F) {
	f.Add(uint8(1), uint8(2), uint8(3), 720.0, -50.0)
	f.Fuzz(func(t *testing.T, r, g, b uint8, spin, amount float64) {
		if math.IsNaN(spin) || math.IsInf(spin, 0) || math.IsNaN(amount) || math.IsInf(amount, 0) {
			t.Skip()
		}
		first := FromRGB(float64(r), float64(g), float64(b), .25).Spin(spin)
		mixed := Mix(first, Parse("rgba(255,255,255,.75)"), amount)
		for _, color := range []Color{first, mixed} {
			rgb := color.RGB()
			if !color.Valid() || rgb.R < 0 || rgb.R > 255 || rgb.G < 0 || rgb.G > 255 || rgb.B < 0 || rgb.B > 255 || color.Alpha() < 0 || color.Alpha() > 1 {
				t.Fatalf("out of bounds: %#v", color)
			}
		}
	})
}

func FuzzFormatterParses(f *testing.F) {
	f.Add(uint8(10), uint8(20), uint8(30), uint8(40))
	f.Fuzz(func(t *testing.T, r, g, b, a uint8) {
		color := FromRGB(float64(r), float64(g), float64(b), float64(a)/255)
		for _, formatted := range []string{color.HexString(), color.Hex8String(), color.RGBString(), color.HSLString(), color.HSVString()} {
			if !Parse(formatted).Valid() {
				t.Fatalf("formatter generated invalid %q", formatted)
			}
		}
	})
}

func assertRGBTolerance(t *testing.T, first, second Color, tolerance int) {
	t.Helper()
	a, b := first.RGB(), second.RGB()
	if absInt(a.R-b.R) > tolerance || absInt(a.G-b.G) > tolerance || absInt(a.B-b.B) > tolerance {
		t.Fatalf("round trip changed %#v to %#v", a, b)
	}
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
