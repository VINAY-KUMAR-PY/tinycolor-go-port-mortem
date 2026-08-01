package tinycolor

import "errors"

var (
	// ErrInvalidInput reports a color string that TinyColor cannot parse.
	ErrInvalidInput = errors.New("tinycolor: invalid color input")
	// ErrInvalidPolyad reports a non-positive polyad size.
	ErrInvalidPolyad = errors.New("tinycolor: polyad size must be positive")
)
