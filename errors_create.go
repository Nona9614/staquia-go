package staquia

import (
	"errors"
	"fmt"
)

// CreateErrorKind tells which rule a configuration breaks.
type CreateErrorKind int

const (
	// CreateOrder: the characters are not zero < first <= last (Zero, First, Last).
	CreateOrder CreateErrorKind = iota
	// CreateCharacter: a character is above U+FFFF or the range includes the surrogates (Character).
	CreateCharacter
	// CreateLength: ln or lz is below 1, or ln + lz is above LengthLimit (Ln, Lz).
	CreateLength
	// CreateThreshold: the threshold factor is not from 0 to 1 (Threshold).
	CreateThreshold
	// CreateFewCharacters: a character set has less than two characters (Count).
	CreateFewCharacters
	// CreateUnsorted: a character set is not sorted by code or repeats a character (Index).
	CreateUnsorted
	// CreateNoise: the noise doesn't leave 2 digits of lz for the order (Lz, Noise).
	CreateNoise
)

// ErrCreate is the sentinel of every CreateError, for errors.Is.
var ErrCreate = errors.New("staquia: invalid configuration")

// CreateError is why a configuration can't create a system.
type CreateError struct {
	Kind                 CreateErrorKind
	Zero, First, Last    rune
	Character            rune
	Ln, Lz, Count, Index int
	Threshold            float64
	Noise                Noise
}

// Is matches ErrCreate.
func (e *CreateError) Is(target error) bool {
	return target == ErrCreate
}

// Error is the message of the other libraries.
func (e *CreateError) Error() string {
	switch e.Kind {
	case CreateOrder:
		return fmt.Sprintf("The characters must be zero < first <= last (got '%c', '%c', '%c').", e.Zero, e.First, e.Last)
	case CreateCharacter:
		return fmt.Sprintf("The character U+%04X can't be used: use characters up to U+FFFF and leave the surrogates "+
			"(U+D800 to U+DFFF) out of the range.", e.Character)
	case CreateLength:
		return fmt.Sprintf("The lengths must be ln >= 1, lz >= 1 and ln + lz <= %d (got ln = %d, lz = %d).",
			LengthLimit, e.Ln, e.Lz)
	case CreateThreshold:
		return fmt.Sprintf("The threshold factor must be from 0 to 1 (got %v).", e.Threshold)
	case CreateFewCharacters:
		return fmt.Sprintf("A character set needs the zero and at least one digit (got %d characters).", e.Count)
	case CreateUnsorted:
		return fmt.Sprintf("The characters of a set must be sorted by their code without repeating any (the "+
			"character at index %d is not greater than the one before it).", e.Index)
	default:
		return fmt.Sprintf("The noise %s takes %d digits of lz, which must leave at least 2 for the order: lz >= %d "+
			"(got lz = %d).", e.Noise, e.Noise.Digits(), e.Noise.Digits()+2, e.Lz)
	}
}
