package tinycolor

import (
	"math"
	"testing"
)

func TestModifications(t *testing.T) {
	tests := []struct {
		name string
		got  Color
		want string
	}{
		{"lighten", Parse("red").Lighten(), "ff3333"},
		{"lighten zero", Parse("red").Lighten(0), "ff0000"},
		{"darken", Parse("red").Darken(), "cc0000"},
		{"brighten", Parse("#800000").Brighten(), "991919"},
		{"saturate", Parse("hsl(0, 50%, 50%)").Saturate(), "cc3333"},
		{"desaturate", Parse("red").Desaturate(), "f20d0d"},
		{"greyscale", Parse("red").Greyscale(), "808080"},
		{"spin positive", Parse("red").Spin(120), "00ff00"},
		{"spin negative", Parse("red").Spin(-120), "0000ff"},
		{"spin wrapped", Parse("red").Spin(480), "00ff00"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.got.Hex(); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
	original := Parse("rgba(255,0,0,.25)")
	modified := original.Lighten().Darken()
	if original.Hex() != "ff0000" || modified.Alpha() != .25 || modified.Format() != original.Format() {
		t.Error("modification did not preserve value semantics, alpha, and format")
	}
}

func TestInvalidColorModificationRetainsValidityAndUpdatesChannels(t *testing.T) {
	color := Parse("not-a-color").Brighten(50)
	if color.Valid() || color.Hex() != "7f7f7f" {
		t.Fatalf("invalid Brighten(50) = valid=%v hex=%s, want false/7f7f7f", color.Valid(), color.Hex())
	}
}

func TestMix(t *testing.T) {
	if got := Mix(Parse("red"), Parse("blue")).Hex(); got != "800080" {
		t.Errorf("50%% mix = %s", got)
	}
	if got := Mix(Parse("red"), Parse("blue"), 0).Hex(); got != "ff0000" {
		t.Errorf("0%% mix = %s", got)
	}
	if got := Mix(Parse("rgba(255,0,0,.2)"), Parse("rgba(0,0,255,.8)"), 25); got.Hex() != "bf0040" || !closeFloat(got.Alpha(), .35, 1e-12) {
		t.Errorf("alpha mix = %s alpha %v", got.Hex(), got.Alpha())
	}
}

func TestCombinations(t *testing.T) {
	red := Parse("red")
	if got := red.Complement().Hex(); got != "00ffff" {
		t.Errorf("Complement = %s", got)
	}
	assertPalette(t, "analogous", red.Analogous(), []string{"ff0000", "ff0066", "ff0033", "ff0000", "ff3300", "ff6600"})
	assertPalette(t, "monochromatic", red.Monochromatic(), []string{"ff0000", "2a0000", "550000", "800000", "aa0000", "d40000"})
	assertPalette(t, "split", red.SplitComplement(), []string{"ff0000", "ccff00", "0066ff"})
	assertPalette(t, "triad", red.Triad(), []string{"ff0000", "00ff00", "0000ff"})
	assertPalette(t, "tetrad", red.Tetrad(), []string{"ff0000", "80ff00", "00ffff", "7f00ff"})
	assertPalette(t, "polyad", mustPolyad(t, red, 5), []string{"ff0000", "ccff00", "00ff66", "0066ff", "cc00ff"})
	if colors, err := red.Polyad(0); err != ErrInvalidPolyad || colors != nil {
		t.Errorf("Polyad(0) = %v, %v", colors, err)
	}
}

func TestAnalogousPreservesTinyColorObjectPercentageTruncation(t *testing.T) {
	palette := Parse("hsl(838, -2.07%, 6.91%)").Analogous(12, 12)
	if got := palette[1].HSL().L; !closeFloat(got, 0.069, 1e-15) {
		t.Fatalf("analogous lightness = %.17g, want 0.069", got)
	}
}

func TestJavaScriptRoundingImmediatelyBelowHalf(t *testing.T) {
	value := math.Nextafter(0.5, 0)
	if got := jsRound(value); got != 0 {
		t.Fatalf("jsRound(nextafter(0.5, 0)) = %v, want 0", got)
	}
}

func TestRepeatedDesaturatePreservesTinyExponentResidue(t *testing.T) {
	color := Parse("darkmagenta").Desaturate(50).Desaturate(50)
	if got := color.HSL(); got.H != 300 || !closeFloat(got.S, 0.0001, 1e-15) {
		t.Fatalf("repeated desaturate HSL = %#v, want hue 300 saturation 0.0001", got)
	}
}

func TestJavaScriptParseIntNumberExponentNotation(t *testing.T) {
	if got := jsParseIntNumber(1.1102230246251565e-12); got != 1 {
		t.Fatalf("jsParseIntNumber(tiny exponent) = %v, want 1", got)
	}
}

func TestCombinationAlphaRules(t *testing.T) {
	color := Parse("rgba(255,0,0,.25)")
	if color.Complement().Alpha() != .25 {
		t.Error("complement did not preserve alpha")
	}
	if got := color.Analogous(2, 30); got[0].Alpha() != .25 || got[1].Alpha() != .25 {
		t.Error("analogous did not preserve alpha")
	}
	if got := color.Triad(); got[0].Alpha() != .25 || got[1].Alpha() != 1 {
		t.Error("polyad alpha behavior diverges")
	}
	if got := color.Monochromatic(2); got[0].Alpha() != 1 || got[1].Alpha() != 1 {
		t.Error("monochromatic alpha behavior diverges")
	}
}

func TestSpinIdentityAcrossNamedColors(t *testing.T) {
	for name := range NamedColors() {
		original := Parse(name)
		for _, delta := range []float64{-360, 0, 360} {
			if got := original.Spin(delta).Hex(); got != original.Hex() {
				t.Errorf("%s spin(%v) = %s, want %s", name, delta, got, original.Hex())
			}
		}
	}
}

func TestReadability(t *testing.T) {
	black, white := Parse("black"), Parse("white")
	if got := Readability(black, white); got != 21 {
		t.Errorf("black/white readability = %v", got)
	}
	if !IsReadable(black, white) || IsReadable(Parse("#777"), Parse("white"), ReadabilityOptions{Level: "AAA", Size: "small"}) {
		t.Error("WCAG threshold failed")
	}
	if !IsReadable(Parse("#777"), Parse("white"), ReadabilityOptions{Level: "bogus", Size: "large"}) {
		t.Error("independent option fallback failed")
	}
	base := Parse("#123")
	candidates := []Color{Parse("#124"), Parse("#125")}
	if got := MostReadable(base, candidates).Hex(); got != "112255" {
		t.Errorf("MostReadable = %s", got)
	}
	if got := MostReadable(base, candidates, MostReadableOptions{IncludeFallbackColors: true}).Hex(); got != "ffffff" {
		t.Errorf("MostReadable fallback = %s", got)
	}
	if got := MostReadable(Parse("#a8015a"), []Color{Parse("#faf3f3")}, MostReadableOptions{
		ReadabilityOptions: ReadabilityOptions{Level: "AAA", Size: "large"}, IncludeFallbackColors: true,
	}).Hex(); got != "faf3f3" {
		t.Errorf("MostReadable AAA large = %s", got)
	}
}

func mustPolyad(t *testing.T, color Color, number int) []Color {
	t.Helper()
	colors, err := color.Polyad(number)
	if err != nil {
		t.Fatal(err)
	}
	return colors
}

func assertPalette(t *testing.T, name string, colors []Color, want []string) {
	t.Helper()
	if len(colors) != len(want) {
		t.Fatalf("%s length = %d, want %d", name, len(colors), len(want))
	}
	for i := range colors {
		if got := colors[i].Hex(); got != want[i] {
			t.Errorf("%s[%d] = %s, want %s", name, i, got, want[i])
		}
	}
}
