// Command tinycolor provides a native JSON Lines adapter for the tinycolor
// package. It writes one deterministic JSON response for each input line.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/VINAY-KUMAR-PY/tinycolor-go-port-mortem/tinycolor"
)

type request struct {
	Op                    string   `json:"op"`
	Input                 string   `json:"input"`
	Other                 string   `json:"other,omitempty"`
	Amount                *float64 `json:"amount,omitempty"`
	Level                 string   `json:"level,omitempty"`
	Size                  string   `json:"size,omitempty"`
	IncludeFallbackColors bool     `json:"includeFallbackColors,omitempty"`
	Results               int      `json:"results,omitempty"`
	Slices                int      `json:"slices,omitempty"`
	Colors                []string `json:"colors,omitempty"`
}

type inspectResponse struct {
	Valid            bool                    `json:"valid"`
	Format           tinycolor.Format        `json:"format"`
	RGB              tinycolor.RGB           `json:"rgb"`
	PercentageRGB    tinycolor.PercentageRGB `json:"percentageRgb"`
	HSL              tinycolor.HSL           `json:"hsl"`
	HSV              tinycolor.HSV           `json:"hsv"`
	Hex              string                  `json:"hex"`
	Hex8             string                  `json:"hex8"`
	HexString        string                  `json:"hexString"`
	Hex8String       string                  `json:"hex8String"`
	RGBString        string                  `json:"rgbString"`
	PercentageString string                  `json:"percentageRgbString"`
	HSLString        string                  `json:"hslString"`
	HSVString        string                  `json:"hsvString"`
	Name             *string                 `json:"name"`
	Brightness       float64                 `json:"brightness"`
	Luminance        float64                 `json:"luminance"`
	Dark             bool                    `json:"dark"`
}

type errorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorDetail `json:"error"`
}

func main() { os.Exit(run(os.Stdin, os.Stdout, os.Stderr)) }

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
	amount := func(defaultValue float64) float64 {
		if req.Amount == nil {
			return defaultValue
		}
		return *req.Amount
	}
	switch req.Op {
	case "inspect":
		return inspect(color), nil
	case "lighten":
		return inspect(color.Lighten(amount(10))), nil
	case "brighten":
		return inspect(color.Brighten(amount(10))), nil
	case "darken":
		return inspect(color.Darken(amount(10))), nil
	case "saturate":
		return inspect(color.Saturate(amount(10))), nil
	case "desaturate":
		return inspect(color.Desaturate(amount(10))), nil
	case "greyscale":
		return inspect(color.Greyscale()), nil
	case "spin":
		return inspect(color.Spin(amount(0))), nil
	case "mix":
		if req.Other == "" {
			return nil, errors.New("other is required for mix")
		}
		return inspect(tinycolor.Mix(color, tinycolor.Parse(req.Other), amount(50))), nil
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
		return inspect(tinycolor.MostReadable(color, candidates, options)), nil
	case "complement":
		return inspect(color.Complement()), nil
	case "analogous":
		return inspectColors(color.Analogous(req.Results, req.Slices)), nil
	case "monochromatic":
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

func inspect(color tinycolor.Color) inspectResponse {
	var name *string
	if value, ok := color.Name(); ok {
		name = &value
	}
	return inspectResponse{
		Valid:            color.Valid(),
		Format:           color.Format(),
		RGB:              color.RGB(),
		PercentageRGB:    color.PercentageRGB(),
		HSL:              color.HSL(),
		HSV:              color.HSV(),
		Hex:              color.Hex(),
		Hex8:             color.Hex8(),
		HexString:        color.HexString(),
		Hex8String:       color.Hex8String(),
		RGBString:        color.RGBString(),
		PercentageString: color.PercentageRGBString(),
		HSLString:        color.HSLString(),
		HSVString:        color.HSVString(),
		Name:             name,
		Brightness:       color.Brightness(),
		Luminance:        color.Luminance(),
		Dark:             color.IsDark(),
	}
}

func inspectColors(colors []tinycolor.Color) any {
	inspected := make([]inspectResponse, len(colors))
	for i, color := range colors {
		inspected[i] = inspect(color)
	}
	return struct {
		Colors []inspectResponse `json:"colors"`
	}{inspected}
}

func newError(code, message string) errorResponse {
	return errorResponse{Error: errorDetail{Code: code, Message: message}}
}
