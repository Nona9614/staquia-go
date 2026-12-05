package staquia

import (
	"github.com/Nona9614/staquia-go/internal/algorithms"
	"github.com/Nona9614/staquia-go/internal/digits"
)

// The random digits at the end of new positions (JavaScript aggregates/noise, Rust aggregates/noise).

// pollute is Z followed by the random digits that fit in lz (up to lr). The last random digit is never the zero, so a
// position never ends with it: a position and the same one ending with zeroes are different strings but equal
// positions.
func pollute(system *numberSystem, z digits.Digits) digits.Digits {
	count := min(system.lr, max(system.lz-z.Len(), 0))
	polluted := z.Duplicate()
	polluted.Extend(count)
	random := system.randomizer()
	// From the most significant random digit to the last one
	for n := count - 1; n >= 0; n-- {
		last := n == 0
		choices := system.base
		if last {
			choices--
		}
		// random * choices can round up to choices when random is very close to 1
		digit := min(int(random.Random()*float64(choices)), choices-1)
		if last {
			digit++
		}
		polluted.Set(n, digit)
	}
	return polluted
}

// assemble is the position with this N and this deterministic Z, polluted. When the random digits don't fit whole the
// position is returned inside a collision risk.
func assemble(system *numberSystem, n, z digits.Digits) (Position, *PositionError) {
	polluted := pollute(system, z)
	random := polluted.Len() - z.Len()
	ln := system.ln()
	var zDigits []uint16
	for i := polluted.Upper; i >= polluted.Lower; i-- {
		zDigits = append(zDigits, uint16(polluted.At(i)))
	}
	position, err := forgeResult(system, ln+polluted.Len(), newPosition(system.signature, digitsOf(&n, ln-1), zDigits))
	if random == system.lr {
		return position, err
	}
	if err == nil || err.Kind == ThresholdReached {
		return position, &PositionError{Kind: CollisionRisk, Position: position, Random: random}
	}
	return position, err
}

// jitter replaces the Z of a stacked position (start, next, previous) with the random digits: its N doesn't change,
// and the zero that ends a stacked position becomes the noise.
func jitter(system *numberSystem) func(Position, *PositionError) (Position, *PositionError) {
	return func(exact Position, err *PositionError) (Position, *PositionError) {
		if err != nil && err.Kind != ThresholdReached {
			return exact, err
		}
		var empty digits.Digits
		empty.Upper = -1
		return assemble(system, digits.From(exact.N()), empty)
	}
}

// jitterBetween is a position between two others that ends with the random digits (the noisy core); ok is false when
// not even one random digit fits (the noisy forger then uses the deterministic position).
//
// The deterministic part U is the shortest integer of width digits (from ln) whose suffixes are all between both
// positions: from the ceiling of previous to the floor of next (excluded). U is the middle of that range, so it is
// never the start of next, and any random digits after it keep the order of the strings.
func jitterBetween(system *numberSystem, previous, next Position) (Position, *PositionError, bool) {
	if err := forgeVerify(system, previous); err != nil {
		return previous, err, true
	}
	if err := forgeVerify(system, next); err != nil {
		return next, err, true
	}
	low, high := previous, next
	if previous.Compare(next) > 0 {
		low, high = next, previous
	}
	ln := system.ln()
	// At least one random digit must fit: width < lmax
	for width := ln; width < system.lmax; width++ {
		first := composeCeil(system.base, low, width)
		end := composeFloor(high, width)
		if end.Compare(&first) <= 0 {
			continue
		}
		middle := algorithms.BetweenOf(system.base, first, end, true)
		// Rounded down when the middle is not exact: still before end
		if middle.Lower < 0 {
			middle.Remove(-1)
			middle.Lower = 0
		}
		if middle.Upper < width-1 {
			middle.Expand(width - 1 - middle.Upper)
		}
		// N is the first ln digits, the deterministic Z the rest
		n := middle.Duplicate()
		n.Shrink(width - ln)
		var z digits.Digits
		z.Upper = -1
		if width > ln {
			z = middle.Duplicate()
			for i := 0; i < ln; i++ {
				z.Pop()
			}
		}
		position, err := assemble(system, n, z)
		return position, err, true
	}
	return Position{}, nil, false
}

// isCollisionRisk is true when the random digits can't fit whole after this position: its measured length is above
// ln + lu. Always false without noise (lu = lz).
func isCollisionRisk(system *numberSystem, position Position) bool {
	return position.measured > system.ln()+system.lu
}
