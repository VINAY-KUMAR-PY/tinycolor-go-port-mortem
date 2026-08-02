package tinycolor

import (
	"errors"
	"math"
	"testing"
)

func TestParseFormats(t *testing.T) {
	tests := []struct {
		name, input, hex string
		format           Format
		alpha            float64
	}{
		{"hex3 hash", "#f00", "ff0000", FormatHex, 1},
		{"hex3 bare", "0f0", "00ff00", FormatHex, 1},
		{"hex4", "#f008", "ff0000", FormatHex8, 136.0 / 255},
		{"hex6 uppercase", "#00AACC", "00aacc", FormatHex, 1},
		{"hex8 bare", "ff000080", "ff0000", FormatHex8, 128.0 / 255},
		{"rgb", "rgb(255, 0, 0)", "ff0000", FormatRGB, 1},
		{"rgba no closing paren", "rgba 255 0 0 .25", "ff0000", FormatRGB, .25},
		{"percentage rgb", "rgb(100%, 0%, 0%)", "ff0000", FormatPRGB, 1},
		{"one point zero", "rgb(1.0, 0, 0)", "ff0000", FormatRGB, 1},
		{"hsl", " hsl(0, 100%, 50%) ", "ff0000", FormatHSL, 1},
		{"hsla", "hsla 120 100% 50% 0.4", "00ff00", FormatHSL, .4},
		{"hsv", "hsv(240, 100%, 100%)", "0000ff", FormatHSV, 1},
		{"hsva", "hsva(0, 100%, 100%, .75)", "ff0000", FormatHSV, .75},
		{"name case", " ReD ", "ff0000", FormatName, 1},
		{"transparent", "transparent", "000000", FormatName, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			color := Parse(test.input)
			if !color.Valid() || color.Hex() != test.hex || color.Format() != test.format || !closeFloat(color.Alpha(), test.alpha, 1e-12) {
				t.Fatalf("Parse(%q) = valid=%v format=%q hex=%q alpha=%v", test.input, color.Valid(), color.Format(), color.Hex(), color.Alpha())
			}
			if color.OriginalInput() != test.input {
				t.Fatalf("OriginalInput() = %q", color.OriginalInput())
			}
		})
	}
}

func TestInvalidParsing(t *testing.T) {
	for _, input := range []string{"", "not-a-color", "#12", "#12345", "rgb()", "hsl(red, 2, 3)"} {
		color, err := ParseStrict(input)
		if color.Valid() || color.Hex() != "000000" || !errors.Is(err, ErrInvalidInput) {
			t.Errorf("ParseStrict(%q) = valid=%v hex=%s err=%v", input, color.Valid(), color.Hex(), err)
		}
	}
}

func TestInputClippingAndAlphaNormalization(t *testing.T) {
	tests := []struct {
		input, hex string
		alpha      float64
	}{
		{"rgb(-20, 300, 127.5)", "00ff80", 1},
		{"rgba(1, 2, 3, -1)", "010203", 1},
		{"rgba(1, 2, 3, 2)", "010203", 1},
		{"rgba(1, 2, 3, 0.555)", "010203", .555},
		{"hsl(-30, 100%, 50%)", "ff0000", 1},
		{"hsl(400, 100%, 50%)", "ff0000", 1},
	}
	for _, test := range tests {
		color := Parse(test.input)
		if color.Hex() != test.hex || color.Alpha() != test.alpha {
			t.Errorf("Parse(%q) = %s alpha %v", test.input, color.Hex(), color.Alpha())
		}
	}
	for _, alpha := range []float64{-1, 2, math.NaN(), math.Inf(1)} {
		if got := FromRGB(1, 2, 3, alpha).Alpha(); got != 1 {
			t.Errorf("alpha %v normalized to %v", alpha, got)
		}
	}
}

func TestConstructorsAndValueSemantics(t *testing.T) {
	if got := FromRGB(255, 0, 0).Hex(); got != "ff0000" {
		t.Errorf("FromRGB = %s", got)
	}
	if got := FromPercentageRGB(50, 0, 100).Hex(); got != "8000ff" {
		t.Errorf("FromPercentageRGB = %s", got)
	}
	if got := FromHSL(120, 1, .5).Hex(); got != "00ff00" {
		t.Errorf("FromHSL = %s", got)
	}
	if got := FromHSV(240, 1, 1).Hex(); got != "0000ff" {
		t.Errorf("FromHSV = %s", got)
	}
	if got := FromRatioRGB(1, 0, 0, .5); got.Hex() != "ff0000" || got.Format() != FormatPRGB || got.Alpha() != .5 {
		t.Errorf("FromRatioRGB = %#v", got)
	}
	if got := FromRatioHSL(1.0/3, 1, .5).Hex(); got != "00ff00" {
		t.Errorf("FromRatioHSL = %s", got)
	}
	if got := FromRatioHSV(2.0/3, 1, 1).Hex(); got != "0000ff" {
		t.Errorf("FromRatioHSV = %s", got)
	}
	invalid := FromRGB(math.NaN(), 0, 0)
	if invalid.Valid() || invalid.Hex() != "000000" {
		t.Errorf("NaN constructor = %#v", invalid)
	}
	original := Parse("red")
	changed := original.WithAlpha(.25)
	if original.Alpha() != 1 || changed.Alpha() != .25 || original.Clone() != original {
		t.Fatal("Color values did not copy independently")
	}
}

func TestRoundingBoundaries(t *testing.T) {
	for _, test := range []struct {
		value float64
		want  int
	}{{127.49, 127}, {127.5, 128}, {127.51, 128}, {.49, 0}, {.5, 1}} {
		if got := FromRGB(test.value, 0, 0).RGB().R; got != test.want {
			t.Errorf("FromRGB(%v).R = %d, want %d", test.value, got, test.want)
		}
	}
}

func TestParseModelDecimalTokensAsRatios(t *testing.T) {
	color := Parse("hsv 251.1 0.887 .918")
	if got, want := color.HSVString(), "hsv(251, 89%, 92%)"; got != want {
		t.Fatalf("HSVString() = %q, want %q", got, want)
	}
	if got, want := Parse("hsl(.5, .5, .5)").HSLString(), "hsl(0, 50%, 50%)"; got != want {
		t.Fatalf("HSLString() = %q, want %q", got, want)
	}
	if got, want := Parse("hsl(1, 2, 3)").Hex(), "080807"; got != want {
		t.Fatalf("Hex() = %q, want %q", got, want)
	}
}

func closeFloat(got, want, tolerance float64) bool {
	return math.Abs(got-want) <= tolerance
}
