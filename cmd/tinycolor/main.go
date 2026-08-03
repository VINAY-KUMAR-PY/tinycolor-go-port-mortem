// Command tinycolor provides a native JSON Lines adapter for the tinycolor
// package. It writes one deterministic JSON response for each input line.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"

	"github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/tinycolor"
)

const (
	commandVersion = "port-mortem-final"
	usageText      = `Usage: tinycolor [--request JSON]
       tinycolor --help
       tinycolor --version

Reads one JSON request per line from stdin and writes one JSON response per line.
--request JSON processes one request without reading stdin.

Supported ops:
  inspect, setAlpha, equals, lighten, brighten, darken, saturate,
  desaturate, greyscale, spin, mix, readability, isReadable,
  mostReadable, filter, complement, analogous, monochromatic,
  splitComplement, triad, tetrad, polyad

JSONL schema: README.md section 5 (#5-jsonl-cli)

Exit codes:
  0  completed normally; also used by --help and --version
  1  stdin read or stdout write failure
  2  invalid command-line arguments
`
)

type request struct {
	Op                    string   `json:"op"`
	Input                 string   `json:"input"`
	Other                 string   `json:"other,omitempty"`
	Amount                *float64 `json:"amount,omitempty"`
	Format                string   `json:"format,omitempty"`
	Level                 string   `json:"level,omitempty"`
	Size                  string   `json:"size,omitempty"`
	IncludeFallbackColors bool     `json:"includeFallbackColors,omitempty"`
	GradientType          bool     `json:"gradientType,omitempty"`
	Results               int      `json:"results,omitempty"`
	Slices                int      `json:"slices,omitempty"`
	Repeat                *int     `json:"repeat,omitempty"`
	Colors                []string `json:"colors,omitempty"`
}

type formatStrings struct {
	RGB  string `json:"rgb"`
	PRGB string `json:"prgb"`
	Hex  string `json:"hex"`
	Hex3 string `json:"hex3"`
	Hex4 string `json:"hex4"`
	Hex6 string `json:"hex6"`
	Hex8 string `json:"hex8"`
	Name string `json:"name"`
	HSL  string `json:"hsl"`
	HSV  string `json:"hsv"`
}

type inspectResponse struct {
	Valid            bool                    `json:"valid"`
	Format           tinycolor.Format        `json:"format"`
	Alpha            float64                 `json:"alpha"`
	RGB              tinycolor.RGB           `json:"rgb"`
	PercentageRGB    tinycolor.PercentageRGB `json:"percentageRgb"`
	HSL              tinycolor.HSL           `json:"hsl"`
	HSV              tinycolor.HSV           `json:"hsv"`
	Hex              string                  `json:"hex"`
	Hex3             string                  `json:"hex3"`
	Hex4             string                  `json:"hex4"`
	Hex8             string                  `json:"hex8"`
	HexString        string                  `json:"hexString"`
	Hex3String       string                  `json:"hex3String"`
	Hex4String       string                  `json:"hex4String"`
	Hex8String       string                  `json:"hex8String"`
	RGBString        string                  `json:"rgbString"`
	PercentageString string                  `json:"percentageRgbString"`
	HSLString        string                  `json:"hslString"`
	HSVString        string                  `json:"hsvString"`
	Name             *string                 `json:"name"`
	String           string                  `json:"string"`
	Formats          formatStrings           `json:"formats"`
	RequestedString  *string                 `json:"requestedString,omitempty"`
	Brightness       float64                 `json:"brightness"`
	Luminance        float64                 `json:"luminance"`
	Dark             bool                    `json:"dark"`
	Light            bool                    `json:"light"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}

func main() {
	os.Exit(runCommand(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func runCommand(args []string, stdin io.Reader, output, diagnostics io.Writer) int {
	if len(args) == 1 {
		switch args[0] {
		case "--help", "-h":
			return writeCommandOutput(output, diagnostics, usageText)
		case "--version":
			return writeCommandOutput(output, diagnostics, fmt.Sprintf("tinycolor-go-port-mortem %s\n", commandVersion))
		}
	}
	input, err := commandInput(args, stdin)
	if err != nil {
		fmt.Fprintln(diagnostics, err)
		fmt.Fprintln(diagnostics, "Try 'tinycolor --help' for more information.")
		return 2
	}
	return run(input, output, diagnostics)
}

func writeCommandOutput(output, diagnostics io.Writer, value string) int {
	if _, err := io.WriteString(output, value); err != nil {
		fmt.Fprintf(diagnostics, "write command output: %v\n", err)
		return 1
	}
	return 0
}

func commandInput(args []string, stdin io.Reader) (io.Reader, error) {
	switch {
	case len(args) == 0:
		return stdin, nil
	case len(args) == 2 && args[0] == "--request":
		return strings.NewReader(args[1] + "\n"), nil
	default:
		return nil, errors.New("usage: tinycolor [--request JSON] [--help] [--version]")
	}
}

func run(input io.Reader, output, diagnostics io.Writer) int {
	scanner := bufio.NewScanner(input)
	buffer := make([]byte, 64*1024)
	scanner.Buffer(buffer, 1024*1024)
	encoder := json.NewEncoder(output)
	encoder.SetEscapeHTML(false)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(strings.TrimSpace(string(line))) == 0 {
			if err := encoder.Encode(newError("empty_request", "request line is empty")); err != nil {
				fmt.Fprintf(diagnostics, "write response: %v\n", err)
				return 1
			}
			continue
		}
		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			if writeErr := encoder.Encode(newError("invalid_json", err.Error())); writeErr != nil {
				fmt.Fprintf(diagnostics, "write response: %v\n", writeErr)
				return 1
			}
			continue
		}
		response, err := execute(req)
		if err != nil {
			response = newError("invalid_request", err.Error())
		}
		if err := encoder.Encode(response); err != nil {
			fmt.Fprintf(diagnostics, "write response: %v\n", err)
			return 1
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(diagnostics, "read request: %v\n", err)
		return 1
	}
	return 0
}

func execute(req request) (any, error) {
	if req.Op == "" {
		return nil, errors.New("op is required")
	}
	color := tinycolor.Parse(req.Input)
	repeat := 1
	if req.Repeat != nil {
		if *req.Repeat < 1 || *req.Repeat > 10000 {
			return nil, errors.New("repeat must be between 1 and 10000")
		}
		repeat = *req.Repeat
	}
	amount := func(defaultValue float64) float64 {
		if req.Amount == nil {
			return defaultValue
		}
		return *req.Amount
	}
	modify := func(operation func(tinycolor.Color) tinycolor.Color) inspectResponse {
		for range repeat {
			color = operation(color)
		}
		return inspect(color, req.Format)
	}
	switch req.Op {
	case "inspect":
		return inspect(color, req.Format), nil
	case "setAlpha":
		return modify(func(c tinycolor.Color) tinycolor.Color { return c.WithAlpha(amount(math.NaN())) }), nil
	case "equals":
		if req.Other == "" {
			return nil, errors.New("other is required for equals")
		}
		return struct {
			Equal bool `json:"equal"`
		}{tinycolor.Equals(color, tinycolor.Parse(req.Other))}, nil
	case "lighten":
		return modify(func(c tinycolor.Color) tinycolor.Color { return c.Lighten(amount(10)) }), nil
	case "brighten":
		return modify(func(c tinycolor.Color) tinycolor.Color { return c.Brighten(amount(10)) }), nil
	case "darken":
		return modify(func(c tinycolor.Color) tinycolor.Color { return c.Darken(amount(10)) }), nil
	case "saturate":
		return modify(func(c tinycolor.Color) tinycolor.Color { return c.Saturate(amount(10)) }), nil
	case "desaturate":
		return modify(func(c tinycolor.Color) tinycolor.Color { return c.Desaturate(amount(10)) }), nil
	case "greyscale":
		return modify(func(c tinycolor.Color) tinycolor.Color { return c.Greyscale() }), nil
	case "spin":
		return modify(func(c tinycolor.Color) tinycolor.Color { return c.Spin(amount(0)) }), nil
	case "mix":
		if req.Other == "" {
			return nil, errors.New("other is required for mix")
		}
		other := tinycolor.Parse(req.Other)
		return modify(func(c tinycolor.Color) tinycolor.Color { return tinycolor.Mix(c, other, amount(50)) }), nil
	case "readability":
		if req.Other == "" {
			return nil, errors.New("other is required for readability")
		}
		return struct {
			Readability float64 `json:"readability"`
		}{tinycolor.Readability(color, tinycolor.Parse(req.Other))}, nil
	case "isReadable":
		if req.Other == "" {
			return nil, errors.New("other is required for isReadable")
		}
		options := tinycolor.ReadabilityOptions{Level: req.Level, Size: req.Size}
		return struct {
			Readable bool `json:"readable"`
		}{tinycolor.IsReadable(color, tinycolor.Parse(req.Other), options)}, nil
	case "mostReadable":
		candidates := make([]tinycolor.Color, len(req.Colors))
		for i, value := range req.Colors {
			candidates[i] = tinycolor.Parse(value)
		}
		options := tinycolor.MostReadableOptions{
			ReadabilityOptions:    tinycolor.ReadabilityOptions{Level: req.Level, Size: req.Size},
			IncludeFallbackColors: req.IncludeFallbackColors,
		}
		return inspect(tinycolor.MostReadable(color, candidates, options), req.Format), nil
	case "filter":
		var second []tinycolor.Color
		if req.Other != "" {
			second = append(second, tinycolor.Parse(req.Other))
		}
		return struct {
			Filter string `json:"filter"`
		}{color.FilterWithGradientType(req.GradientType, second...)}, nil
	case "complement":
		return inspect(color.Complement(), req.Format), nil
	case "analogous":
		if req.Results < 0 || req.Slices < 0 {
			return nil, errors.New("results and slices cannot be negative")
		}
		return inspectColors(color.Analogous(req.Results, req.Slices)), nil
	case "monochromatic":
		if req.Results < 0 {
			return nil, errors.New("results cannot be negative")
		}
		return inspectColors(color.Monochromatic(req.Results)), nil
	case "splitComplement":
		return inspectColors(color.SplitComplement()), nil
	case "triad":
		return inspectColors(color.Triad()), nil
	case "tetrad":
		return inspectColors(color.Tetrad()), nil
	case "polyad":
		colors, err := color.Polyad(req.Results)
		if err != nil {
			return nil, err
		}
		return inspectColors(colors), nil
	default:
		return nil, fmt.Errorf("unsupported op %q", req.Op)
	}
}

func inspect(color tinycolor.Color, requestedFormat string) inspectResponse {
	var name *string
	if value, ok := color.Name(); ok {
		name = &value
	}
	var requested *string
	if requestedFormat != "" {
		value := color.StringAs(tinycolor.Format(requestedFormat))
		requested = &value
	}
	return inspectResponse{
		Valid:            color.Valid(),
		Format:           color.Format(),
		Alpha:            color.Alpha(),
		RGB:              color.RGB(),
		PercentageRGB:    color.PercentageRGB(),
		HSL:              color.HSL(),
		HSV:              color.HSV(),
		Hex:              color.Hex(),
		Hex3:             color.Hex3(),
		Hex4:             color.Hex4(),
		Hex8:             color.Hex8(),
		HexString:        color.HexString(),
		Hex3String:       color.Hex3String(),
		Hex4String:       color.Hex4String(),
		Hex8String:       color.Hex8String(),
		RGBString:        color.RGBString(),
		PercentageString: color.PercentageRGBString(),
		HSLString:        color.HSLString(),
		HSVString:        color.HSVString(),
		Name:             name,
		String:           color.String(),
		Formats: formatStrings{
			RGB:  color.StringAs(tinycolor.FormatRGB),
			PRGB: color.StringAs(tinycolor.FormatPRGB),
			Hex:  color.StringAs(tinycolor.FormatHex),
			Hex3: color.StringAs(tinycolor.FormatHex3),
			Hex4: color.StringAs(tinycolor.FormatHex4),
			Hex6: color.StringAs(tinycolor.FormatHex6),
			Hex8: color.StringAs(tinycolor.FormatHex8),
			Name: color.StringAs(tinycolor.FormatName),
			HSL:  color.StringAs(tinycolor.FormatHSL),
			HSV:  color.StringAs(tinycolor.FormatHSV),
		},
		RequestedString: requested,
		Brightness:      color.Brightness(),
		Luminance:       color.Luminance(),
		Dark:            color.IsDark(),
		Light:           color.IsLight(),
	}
}

func inspectColors(colors []tinycolor.Color) any {
	inspected := make([]inspectResponse, len(colors))
	for i, color := range colors {
		inspected[i] = inspect(color, "")
	}
	return struct {
		Colors []inspectResponse `json:"colors"`
	}{inspected}
}

func newError(code, message string) errorResponse {
	return errorResponse{Error: errorDetail{Code: code, Message: message}}
}
