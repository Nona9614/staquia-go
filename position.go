package staquia

import (
	"slices"
	"strings"
)

// positionCapacity is the most digits a position keeps: LengthLimit and one more, to show an overflow.
const positionCapacity = LengthLimit + 1

// Position is a position of a system: its digits and the meaning of them (the characters of its system and ln), with
// no reference to the system. It is an immutable value: compare it with Compare, Equal and Less (positions that only
// differ by zeroes at the end are equal), and store its String.
type Position struct {
	storage []uint16
	// measured is the length measured when the position was created, used by the checks.
	measured  int
	signature signature
}

func newPosition(sig signature, n, z []uint16) Position {
	storage := make([]uint16, 0, min(len(n)+len(z), positionCapacity))
	storage = append(storage, n[:min(len(n), positionCapacity)]...)
	storage = append(storage, z[:min(len(z), positionCapacity-len(storage))]...)
	return Position{storage: storage, measured: len(storage), signature: sig}
}

func (p Position) measuredAs(length int) Position {
	p.measured = length
	return p
}

func (p Position) truncated(length int) Position {
	p.storage = p.storage[:min(length, len(p.storage))]
	return p
}

// N is the digits of the N section, the most significant first.
func (p Position) N() []uint16 {
	return slices.Clone(p.storage[:min(p.signature.ln, len(p.storage))])
}

// Z is the digits of the Z section, the most significant first.
func (p Position) Z() []uint16 {
	return slices.Clone(p.storage[min(p.signature.ln, len(p.storage)):])
}

// Digits is every digit, N followed by Z: Staquia.FromDigits creates the position back from them.
func (p Position) Digits() []uint16 {
	return slices.Clone(p.storage)
}

// Len is the length of the stored string, in characters.
func (p Position) Len() int {
	return len(p.storage)
}

// String is the value to store.
func (p Position) String() string {
	var text strings.Builder
	for _, digit := range p.storage {
		text.WriteRune(p.signature.character(digit))
	}
	return text.String()
}

// GoString shows the position in %#v.
func (p Position) GoString() string {
	return "Position(\"" + p.String() + "\")"
}

// Compare is -1, 0 or 1 when p is before, equal to or after other: the order of their strings compared by the codes of
// their characters (strings.Compare or a binary collation in a database), where the zeroes at the end don't count.
func (p Position) Compare(other Position) int {
	left, right := p.storage[:min(p.signature.ln, len(p.storage))], other.storage[:min(other.signature.ln, len(other.storage))]
	// Aligns N by its least significant digit, the missing digits are zeroes
	width := max(len(left), len(right))
	digit := func(section []uint16, i int) uint16 {
		missing := width - len(section)
		if i < missing {
			return 0
		}
		return section[i-missing]
	}
	for i := 0; i < width; i++ {
		if l, r := digit(left, i), digit(right, i); l != r {
			return compareDigits(l, r)
		}
	}
	// Aligns Z by its most significant digit, the missing digits are zeroes
	low, high := p.storage[len(left):], other.storage[len(right):]
	for i := 0; i < max(len(low), len(high)); i++ {
		var l, r uint16
		if i < len(low) {
			l = low[i]
		}
		if i < len(high) {
			r = high[i]
		}
		if l != r {
			return compareDigits(l, r)
		}
	}
	return 0
}

// Equal is true when both positions are in the same place: Compare is 0.
func (p Position) Equal(other Position) bool {
	return p.Compare(other) == 0
}

// Less is true when p is before other, for sort.Slice and slices.SortFunc.
func (p Position) Less(other Position) bool {
	return p.Compare(other) < 0
}

func compareDigits(l, r uint16) int {
	if l < r {
		return -1
	}
	return 1
}
