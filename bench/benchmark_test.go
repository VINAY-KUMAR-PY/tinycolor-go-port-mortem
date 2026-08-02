package bench_test

import (
	"testing"

	"github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/tinycolor"
)

var (
	colorSink  tinycolor.Color
	floatSink  float64
	textSink   string
	colorsSink []tinycolor.Color
	rgbSink    tinycolor.RGB
	hslSink    tinycolor.HSL
	hsvSink    tinycolor.HSV
)

func BenchmarkParseHex(b *testing.B) {
	for i := 0; i < b.N; i++ {
		colorSink = tinycolor.Parse("#1a2b3c80")
	}
}

func BenchmarkParseRGB(b *testing.B) {
	for i := 0; i < b.N; i++ {
		colorSink = tinycolor.Parse("rgba(26, 43, 60, .5)")
	}
}

func BenchmarkParseHSL(b *testing.B) {
	for i := 0; i < b.N; i++ {
		colorSink = tinycolor.Parse("hsla(210, 39.53%, 16.86%, .5)")
	}
}

func BenchmarkParseName(b *testing.B) {
	for i := 0; i < b.N; i++ {
		colorSink = tinycolor.Parse("rebeccapurple")
	}
}

func BenchmarkToRGB(b *testing.B) {
	color := tinycolor.Parse("#1a2b3c80")
	for i := 0; i < b.N; i++ {
		rgbSink = color.RGB()
	}
}

func BenchmarkToHSL(b *testing.B) {
	color := tinycolor.Parse("#1a2b3c80")
	for i := 0; i < b.N; i++ {
		hslSink = color.HSL()
	}
}

func BenchmarkToHSV(b *testing.B) {
	color := tinycolor.Parse("#1a2b3c80")
	for i := 0; i < b.N; i++ {
		hsvSink = color.HSV()
	}
}

func BenchmarkHexString(b *testing.B) {
	color := tinycolor.Parse("#1a2b3c80")
	for i := 0; i < b.N; i++ {
		textSink = color.Hex8String()
	}
}

func BenchmarkLighten(b *testing.B) {
	for i := 0; i < b.N; i++ {
		colorSink = tinycolor.Parse("#1a2b3c").Lighten(12.5)
	}
}

func BenchmarkMix(b *testing.B) {
	for i := 0; i < b.N; i++ {
		colorSink = tinycolor.Mix(tinycolor.Parse("#1a2b3c"), tinycolor.Parse("rgba(240,220,200,.75)"), 37.5)
	}
}

func BenchmarkReadability(b *testing.B) {
	for i := 0; i < b.N; i++ {
		floatSink = tinycolor.Readability(tinycolor.Parse("#1a2b3c"), tinycolor.Parse("#f0dcc8"))
	}
}

func BenchmarkAnalogous(b *testing.B) {
	for i := 0; i < b.N; i++ {
		colorsSink = tinycolor.Parse("#1a2b3c").Analogous(6, 30)
	}
}
