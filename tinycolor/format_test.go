package tinycolor

import (
	"math"
	"testing"
)

func TestConversionsAndFormatting(t *testing.T) {
	color := Parse("rgba(255, 0, 0, 0.555)")
	if got := color.RGB(); got != (RGB{255, 0, 0, .555}) {
		t.Errorf("RGB = %#v", got)
	}
	if got := color.PercentageRGB(); got != (PercentageRGB{"100%", "0%", "0%", .555}) {
		t.Errorf("PercentageRGB = %#v", got)
	}
	if got := color.HSL(); !closeFloat(got.H, 0, 1e-12) || !closeFloat(got.S, 1, 1e-12) || !closeFloat(got.L, .5, 1e-12) || got.A != .555 {
		t.Errorf("HSL = %#v", got)
	}
	if got := color.HSV(); !closeFloat(got.H, 0, 1e-12) || !closeFloat(got.S, 1, 1e-12) || !closeFloat(got.V, 1, 1e-12) || got.A != .555 {
		t.Errorf("HSV = %#v", got)
	}
	checks := map[string]string{
		"hex":     color.Hex(),
		"hex8":    color.Hex8(),
		"rgb":     color.RGBString(),
		"percent": color.PercentageRGBString(),
		"hsl":     color.HSLString(),
		"hsv":     color.HSVString(),
	}
	wants := map[string]string{
		"hex": "ff0000", "hex8": "ff00008e", "rgb": "rgba(255, 0, 0, 0.56)",
		"percent": "rgba(100%, 0%, 0%, 0.56)", "hsl": "hsla(0, 100%, 50%, 0.56)", "hsv": "hsva(0, 100%, 100%, 0.56)",
	}
	for key, got := range checks {
		if got != wants[key] {
			t.Errorf("%s = %q, want %q", key, got, wants[key])
		}
	}
}

func TestHexCompressionAndDetectedFormat(t *testing.T) {
	if got := Parse("#aabbcc"); got.Hex3() != "abc" || got.Hex3String() != "#abc" {
		t.Errorf("compressed = %q", got.Hex3())
	}
	if got := Parse("#aabccd").Hex3(); got != "aabccd" {
		t.Errorf("uncompressed = %q", got)
	}
	if got := Parse("#aabbccdd"); got.Hex4() != "abcd" || got.Hex4String() != "#abcd" {
		t.Errorf("compressed alpha = %q", got.Hex4())
	}
	alphaHex := Parse("#ff000080")
	if got := alphaHex.String(); got != "rgba(255, 0, 0, 0.5)" {
		t.Errorf("String detected hex8 = %q", got)
	}
	if got := alphaHex.StringAs(FormatHex8); got != "#ff000080" {
		t.Errorf("StringAs hex8 = %q", got)
	}
	if got := Parse("garbage").String(); got != "#000000" {
		t.Errorf("invalid String = %q", got)
	}
}

func TestNamesTransparentAndAliases(t *testing.T) {
	tests := []struct{ input, want string }{{"#ff0000", "red"}, {"#00ffff", "cyan"}, {"#ff00ff", "magenta"}, {"#808080", "grey"}, {"transparent", "transparent"}}
	for _, test := range tests {
		name, ok := Parse(test.input).Name()
		if !ok || name != test.want {
			t.Errorf("Name(%q) = %q, %v", test.input, name, ok)
		}
	}
	if name, ok := Parse("rgba(255,0,0,.5)").Name(); ok || name != "" {
		t.Errorf("alpha name = %q, %v", name, ok)
	}
	if len(NamedColors()) < 140 {
		t.Fatal("named color table is incomplete")
	}
}

func TestAnalysisAndEquality(t *testing.T) {
	red := Parse("red")
	if red.Brightness() != 76.245 || !closeFloat(red.Luminance(), .2126, 1e-12) || !red.IsDark() || red.IsLight() {
		t.Errorf("red analysis brightness=%v luminance=%v dark=%v", red.Brightness(), red.Luminance(), red.IsDark())
	}
	if Parse("white").IsDark() || !Parse("white").IsLight() {
		t.Error("white classification failed")
	}
	if !red.Equals(Parse("rgb(255,0,0)")) || !Equals(red, Parse("#f00")) || red.Equals(Parse("blue")) {
		t.Error("equality failed")
	}
	if !closeFloat(Parse("black").Luminance(), 0, math.SmallestNonzeroFloat64) {
		t.Error("black luminance is not zero")
	}
}

func TestLegacyFilter(t *testing.T) {
	got := Parse("rgba(255,0,0,.5)").Filter(Parse("blue"))
	want := "progid:DXImageTransform.Microsoft.gradient(startColorstr=#80ff0000,endColorstr=#ff0000ff)"
	if got != want {
		t.Errorf("Filter = %q", got)
	}
}

func TestLegacyFilterGradientType(t *testing.T) {
	got := Parse("rgba(255, 0, 0, .5)").FilterWithGradientType(true, Parse("blue"))
	want := "progid:DXImageTransform.Microsoft.gradient(GradientType = 1, startColorstr=#80ff0000,endColorstr=#ff0000ff)"
	if got != want {
		t.Fatalf("FilterWithGradientType() = %q, want %q", got, want)
	}
}
