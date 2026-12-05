// Package algorithms holds the arithmetic of the positions on digits.Digits in any base (JavaScript
// aggregates/algorithms, Rust aggregates/algorithms): one self-contained algorithm per file.
package algorithms

import "github.com/Nona9614/staquia-go/internal/digits"

// Digits is the number of the algorithms.
type Digits = digits.Digits

// HalfMode is how CompactNumbers aligns two numbers: by their units (Between) or by their most significant digit
// (Diverge).
type HalfMode int

const (
	// Between aligns the numbers by their units, adding zeroes before the shorter one.
	Between HalfMode = iota
	// Diverge aligns the numbers by their most significant digit, adding zeroes after the shorter one.
	Diverge
)
