// Package staquia creates short lexicographic positions for ordered lists: moving an item writes one row.
//
// A system (Staquia) creates positions: strings that sort like the items of a list, so a database orders them with a
// plain ORDER BY. Moving an item between two others gives it a position between theirs and changes nothing else. A
// LexicalList keeps the order of your values and their positions in sync.
//
// The positions are the same as the JavaScript, Rust, Python, C#, Java and Swift libraries for the same system and
// operations.
package staquia

import (
	"fmt"
	"strconv"
)

// Staquia is a number system that creates positions. It is an immutable value, safe to share between goroutines:
// create one when your app starts and reuse it. Compare systems with Equal.
type Staquia struct {
	system numberSystem
}

// New creates a system from its options, or returns the *CreateError of the rule they break.
func New(options Options) (Staquia, error) {
	var system numberSystem
	var err *CreateError
	if options.Characters != "" {
		err = system.useSet(options.Characters)
	} else {
		err = system.useCharacters(options.Zero, options.First, options.Last)
	}
	if err == nil {
		err = system.useLengths(options.Ln, options.Lz, options.Threshold)
	}
	if err == nil {
		err = system.useNoise(options.Noise)
	}
	if err != nil {
		return Staquia{}, err
	}
	return Staquia{system: system}, nil
}

// Create is a system of a range of characters: the zero and every character from first to last.
func Create(zero, first, last rune, ln, lz int, threshold float64, noise Noise) (Staquia, error) {
	return New(Options{Zero: zero, First: first, Last: last, Ln: ln, Lz: lz, Threshold: threshold, Noise: noise})
}

// FromCharacters is a system of any set of characters: the zero followed by every digit, sorted by their code.
func FromCharacters(characters string, ln, lz int, threshold float64, noise Noise) (Staquia, error) {
	return New(Options{Characters: characters, Ln: ln, Lz: lz, Threshold: threshold, Noise: noise})
}

// Must returns the system, and panics when err is not nil: for configurations written by hand, which can only fail by
// a bug.
func Must(system Staquia, err error) Staquia {
	if err != nil {
		panic(err)
	}
	return system
}

// Options is the configuration of the system, to create it again.
func (s Staquia) Options() Options {
	sig := s.system.signature
	options := Options{Zero: sig.zero, First: sig.first, Last: sig.last, Ln: sig.ln, Lz: s.system.lz,
		Threshold: s.system.factor, Noise: s.system.noise}
	if sig.set != nil {
		options.Characters = string(sig.set)
	}
	return options
}

// Equal is true when both systems have the same configuration: their positions can be mixed. The forger in use
// (Deterministic) and the Randomizer don't count.
func (s Staquia) Equal(other Staquia) bool {
	return s.system.equal(&other.system)
}

// String describes the configuration.
func (s Staquia) String() string {
	sig := s.system.signature
	characters := fmt.Sprintf("%c, %c...%c", sig.zero, sig.first, sig.last)
	if sig.set != nil {
		characters = strconv.Quote(string(sig.set))
	}
	return fmt.Sprintf("Staquia(%s, ln: %d, lz: %d, threshold: %v, noise: %s)", characters, s.Ln(), s.Lz(),
		s.system.factor, s.system.noise)
}

// Zero is the character of the digit 0.
func (s Staquia) Zero() rune { return s.system.signature.zero }

// First is the character of the digit 1.
func (s Staquia) First() rune { return s.system.signature.first }

// Last is the character of the last digit.
func (s Staquia) Last() rune { return s.system.signature.last }

// Base is the number of digits.
func (s Staquia) Base() int { return s.system.base }

// Ln is the fixed length of N, the section used to stack positions.
func (s Staquia) Ln() int { return s.system.ln() }

// Lz is the maximum length of Z, the section used to place positions between others.
func (s Staquia) Lz() int { return s.system.lz }

// MaxLength is ln + lz: longer positions are an Overflow.
func (s Staquia) MaxLength() int { return s.system.lmax }

// ThresholdLength is the length from which positions are a ThresholdReached warning.
func (s Staquia) ThresholdLength() int { return s.system.lthreshold }

// Threshold is the threshold factor, from 0 to 1.
func (s Staquia) Threshold() float64 { return s.system.factor }
