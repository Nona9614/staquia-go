package staquia

import (
	"github.com/Nona9614/staquia-go/internal/algorithms"
	"github.com/Nona9614/staquia-go/internal/digits"
)

// The positions of a system without noise (JavaScript aggregates/forger, Rust aggregates/forger). Every function
// returns the position, or the error with the position when it is a warning.

// forgeResult is a position of the system with this measured length: an overflow above lmax, a threshold warning
// from the threshold length (JavaScript results/position-result).
func forgeResult(system *numberSystem, length int, position Position) (Position, *PositionError) {
	position = position.measuredAs(length)
	if length > system.lmax {
		cut := position.truncated(system.lmax + 1)
		return cut, &PositionError{Kind: Overflow, Position: cut, Length: length, Limit: system.lmax}
	}
	if length >= system.lthreshold {
		return position, &PositionError{Kind: ThresholdReached, Position: position, Length: length,
			Threshold: system.lthreshold}
	}
	return position, nil
}

// forgeVerify rejects the positions of another system (JavaScript isForeign).
func forgeVerify(system *numberSystem, position Position) *PositionError {
	if verifyOwner(system, position) {
		return nil
	}
	return &PositionError{Kind: SystemMismatch, Position: position}
}

// digitsOf is the digits of a number from Upper down to 0.
func digitsOf(number *digits.Digits, upper int) []uint16 {
	values := make([]uint16, 0, max(upper+1, 0))
	for i := upper; i >= 0; i-- {
		values = append(values, uint16(number.At(i)))
	}
	return values
}

// forgeCompose creates a position from a number of the algorithms (JavaScript from).
func forgeCompose(system *numberSystem, number digits.Digits) (Position, *PositionError) {
	length := max(number.Upper-number.Lower+1, 0)
	ln := system.ln()
	var n, z digits.Digits
	n.Upper = ln - 1
	z.Upper = -1
	switch {
	case length > ln:
		offset := number.Upper - n.Upper
		for i := ln - 1; i >= 0; i-- {
			n.Set(i, number.At(i+offset))
		}
		remaining := offset - number.Lower
		z.Upper = remaining - 1
		for k := 0; k < remaining; k++ {
			z.Set(remaining-1-k, number.At(offset-1-k))
		}
	case length == ln:
		for i := number.Upper; i >= number.Lower; i-- {
			n.Set(i, number.At(i))
		}
	default:
		offset := ln - length
		for i := ln - 1; i >= offset; i-- {
			n.Set(i, number.At(i-offset))
		}
	}
	zDigits := digitsOf(&z, z.Upper)
	if z.Upper < 0 {
		// A Digits always has one digit: the zero of an empty Z
		zDigits = []uint16{0}
	}
	return forgeResult(system, length, newPosition(system.signature, digitsOf(&n, ln-1), zDigits))
}

// forgeFromDigits creates a position from its digits (N followed by Z, the most significant first).
func forgeFromDigits(system *numberSystem, values []uint16) (Position, *PositionError) {
	for index, digit := range values {
		if int(digit) >= system.base {
			return Position{}, &PositionError{Kind: InvalidCharacter, Character: system.signature.character(digit),
				Index: index}
		}
	}
	if len(values) > system.lmax {
		ln := min(system.ln(), len(values))
		position := newPosition(system.signature, values[:ln], values[ln:]).measuredAs(len(values))
		cut := position.truncated(system.lmax + 1)
		return cut, &PositionError{Kind: Overflow, Position: cut, Length: len(values), Limit: system.lmax}
	}
	return forgeCompose(system, digits.From(values))
}

// forgeString creates a position from its string, checking that every character is a digit of the system.
func forgeString(system *numberSystem, text string) (Position, *PositionError) {
	var codes []uint16
	index := 0
	for _, character := range text {
		code, ok := lexiconCode(system, character)
		if !ok {
			return Position{}, &PositionError{Kind: InvalidCharacter, Character: character, Index: index}
		}
		codes = append(codes, code)
		index++
	}
	ln := system.ln()
	if len(codes) > ln {
		return forgeResult(system, len(codes), newPosition(system.signature, codes[:ln], codes[ln:]))
	}
	// N is completed with zeroes to the right, Z is a single zero
	n := append(codes, make([]uint16, ln-len(codes))...)
	return forgeResult(system, len(codes), newPosition(system.signature, n, []uint16{0}))
}

// forgeStart is the first position of a list: the middle digit repeated in the whole N.
func forgeStart(system *numberSystem) (Position, *PositionError) {
	middle, _ := lexiconCode(system, lexiconMiddle(system))
	n := make([]uint16, system.ln())
	for i := range n {
		n[i] = middle
	}
	return forgeResult(system, system.ln(), newPosition(system.signature, n, []uint16{0}))
}

// forgeNext is the position right after another: N + 1.
func forgeNext(system *numberSystem, reference Position) (Position, *PositionError) {
	if err := forgeVerify(system, reference); err != nil {
		return reference, err
	}
	// N has a fixed size, so its leading zeroes must be kept (no trim)
	after := algorithms.After(system.base, digits.From(reference.N()), false)
	// A carry beyond the fixed N size means N was already the last value
	if after.Upper >= system.ln() {
		return reference, &PositionError{Kind: EdgeReached, Position: reference, Direction: Next}
	}
	return forgeCompose(system, after)
}

// forgePrevious is the position right before another: N - 1.
func forgePrevious(system *numberSystem, reference Position) (Position, *PositionError) {
	if err := forgeVerify(system, reference); err != nil {
		return reference, err
	}
	zero := true
	for _, digit := range reference.N() {
		zero = zero && digit == 0
	}
	if zero {
		return reference, &PositionError{Kind: EdgeReached, Position: reference, Direction: Previous}
	}
	return forgeCompose(system, algorithms.Before(system.base, digits.From(reference.N()), false))
}

// forgeCore is a position between two others, in either order: the room of N first, then Z.
func forgeCore(system *numberSystem, previous, next Position) (Position, *PositionError) {
	if err := forgeVerify(system, previous); err != nil {
		return previous, err
	}
	if err := forgeVerify(system, next); err != nil {
		return next, err
	}
	low, high := previous, next
	if previous.Compare(next) > 0 {
		low, high = next, previous
	}
	// Not enough room in N (a difference below 2): use the Z section
	nLow, nHigh := digits.From(low.N()), digits.From(high.N())
	difference, _ := algorithms.Substract(system.base, nLow, nHigh)
	var number digits.Digits
	if difference.Upper == 0 && difference.At(0) < 2 {
		number = algorithms.DivergeOf(system.base, composeRaw(low), composeRaw(high))
	} else {
		number = algorithms.BetweenOf(system.base, nLow, nHigh, true)
	}
	return forgeCompose(system, number)
}
