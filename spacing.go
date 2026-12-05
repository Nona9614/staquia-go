package staquia

import "github.com/Nona9614/staquia-go/internal/algorithms"

// Many positions at once (JavaScript aggregates/spacer, Rust aggregates/spacer): spreading positions between two
// others and checking the room to stack them.

// stackRoom verifies that count positions can be stacked from the start with next, without creating them: the last
// one is start + (count - 1) in N, one addition of ln digits. It returns the edge error the last next would give when
// they don't fit.
func stackRoom(system *numberSystem, count int) *PositionError {
	base := uint64(system.base)
	middleCode, _ := lexiconCode(system, lexiconMiddle(system))
	middle := uint64(middleCode)
	remaining := uint64(max(count-1, 0))
	var carry uint64
	for i := 0; i < system.ln(); i++ {
		digit := middle + remaining%base + carry
		carry = digit / base
		remaining /= base
	}
	if carry == 0 && remaining == 0 {
		return nil
	}
	// next stops at the last value of N: every digit is the last one
	n := make([]uint16, system.ln())
	for i := range n {
		n[i] = uint16(base - 1)
	}
	edge := newPosition(system.signature, n, []uint16{0}).measuredAs(system.ln())
	return &PositionError{Kind: EdgeReached, Position: edge, Direction: Next}
}

// spread is count positions spread evenly between left and right, as short as possible but never longer than ln + 2
// digits (nor reaching the threshold); false if they don't fit in that length.
//
// Each width is tried from ln + 1: left is read rounded down and right rounded up (composer), and the gap between
// them is divided in count + 1 equal steps. The zeroes at the end of Z are removed, keeping one digit. Every language
// does the same, so they create the same positions.
func spread(system *numberSystem, left, right Position, count int) ([]Position, bool) {
	if count < 0 {
		return nil, false
	}
	ln := system.ln()
	limit := min(ln+2, max(system.lthreshold-1, 0), system.lmax)
	for width := ln + 1; width <= limit; width++ {
		low := composeFloor(left, width)
		high := composeCeil(system.base, right, width)
		gap, _ := algorithms.Substract(system.base, high, low)
		step := algorithms.Divide(system.base, gap, uint64(count)+1)
		if step.IsZero() {
			continue
		}
		current := low
		positions := make([]Position, 0, count)
		for i := 0; i < count; i++ {
			current = algorithms.Add(system.base, current, step)
			number := current.Duplicate()
			// The zeroes at the end of Z, keeping one digit
			for number.Upper > ln && number.At(0) == 0 {
				number.Shrink(1)
			}
			position, err := forgeCompose(system, number)
			if err != nil {
				return nil, false
			}
			positions = append(positions, position)
		}
		return positions, true
	}
	return nil, false
}
