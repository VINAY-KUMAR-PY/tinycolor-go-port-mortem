// Package tinycolor parses, converts, formats, analyses, and manipulates colors.
//
// The API follows TinyColor 1.6 behavior where it is practical in Go. Color is
// a value type: modification methods return a new Color and never mutate the
// receiver. Invalid parsed colors remain inspectable and render as black, like
// the JavaScript original.
package tinycolor
