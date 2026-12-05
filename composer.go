package staquia

import (
	"github.com/Nona9614/staquia-go/internal/algorithms"
	"github.com/Nona9614/staquia-go/internal/digits"
)

// Positions as numbers of a fixed width (JavaScript aggregates/composer, Rust aggregates/composer).

// composeRaw is every digit of a position as a number.
func composeRaw(position Position) digits.Digits {
	return digits.From(position.storage)
}

// composeFloor is the position read with width digits, rounded down.
func composeFloor(position Position, width int) digits.Digits {
	length := position.Len()
	number := composeRaw(position)
	if width >= length {
		number.Extend(width - length)
	} else {
		number.Shrink(length - width)
	}
	return number
}

// composeCeil is the position read with width digits, rounded up.
func composeCeil(base int, position Position, width int) digits.Digits {
	number := composeFloor(position, width)
	length := position.Len()
	if width >= length {
		return number
	}
	// The floor scaled back to the whole position: equal when every dropped digit is a zero
	scaled := number.Duplicate()
	scaled.Extend(length - width)
	raw := composeRaw(position)
	if scaled.Compare(&raw) == 0 {
		return number
	}
	return algorithms.After(base, number, false)
}
