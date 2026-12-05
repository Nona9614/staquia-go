package staquia

import "slices"

// signature is what gives meaning to the digits of a position: the characters of its system and the length of N.
// Two systems with the same signature create positions that can be mixed.
type signature struct {
	zero, first, last rune
	ln                int
	// set holds every character (the zero first) when they are not a range, nil otherwise.
	set []rune
}

func (s signature) equal(other signature) bool {
	return s.zero == other.zero && s.first == other.first && s.last == other.last && s.ln == other.ln &&
		slices.Equal(s.set, other.set) && (s.set == nil) == (other.set == nil)
}

func (s signature) character(digit uint16) rune {
	return lexiconCharacter(s, digit)
}
