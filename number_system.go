package staquia

import "math"

// LengthLimit is the maximum length of a position (ln + lz) of any system.
const LengthLimit = 32

// numberSystem is the state of a system, used by the aggregates (JavaScript NumberSystem, Rust NumberSystem): its
// characters and the lengths derived from its configuration when it is built.
type numberSystem struct {
	signature signature
	base      int
	lz        int
	// lmax is ln + lz, the overflow length.
	lmax int
	// lthreshold is the length of the threshold warning.
	lthreshold int
	factor     float64
	noise      Noise
	// lr is the number of random digits, lu = lz - lr the digits of Z left for the order.
	lr, lu int
	forger forger
	random Randomizer
}

func (s *numberSystem) ln() int {
	return s.signature.ln
}

func (s *numberSystem) useCharacters(zero, first, last rune) *CreateError {
	if err := verifyCharacters(zero, first, last); err != nil {
		return err
	}
	if !(zero < first && first <= last) {
		return &CreateError{Kind: CreateOrder, Zero: zero, First: first, Last: last}
	}
	// Surrogates are not characters, they can't be digits
	if first < 0xE000 && last >= 0xD800 {
		return &CreateError{Kind: CreateCharacter, Character: last}
	}
	s.signature = signature{zero: zero, first: first, last: last, ln: s.signature.ln}
	s.base = int(last) - int(first) + 2
	return nil
}

func (s *numberSystem) useSet(set string) *CreateError {
	runes := []rune(set)
	if len(runes) < 2 {
		return &CreateError{Kind: CreateFewCharacters, Count: len(runes)}
	}
	zero, first := runes[0], runes[1]
	if zero >= first {
		return &CreateError{Kind: CreateUnsorted, Index: 1}
	}
	last := first
	consecutive := true
	for index := 2; index < len(runes); index++ {
		character := runes[index]
		if character <= last {
			return &CreateError{Kind: CreateUnsorted, Index: index}
		}
		consecutive = consecutive && character == last+1
		last = character
	}
	if err := verifyCharacters(zero, first, last); err != nil {
		return err
	}
	s.signature = signature{zero: zero, first: first, last: last, ln: s.signature.ln}
	if consecutive {
		s.base = int(last) - int(first) + 2
	} else {
		s.signature.set = runes
		s.base = len(runes)
	}
	return nil
}

func (s *numberSystem) useLengths(ln, lz int, threshold float64) *CreateError {
	if ln < 1 || lz < 1 || ln+lz > LengthLimit {
		return &CreateError{Kind: CreateLength, Ln: ln, Lz: lz}
	}
	if !(threshold >= 0 && threshold <= 1) {
		return &CreateError{Kind: CreateThreshold, Threshold: threshold}
	}
	s.signature.ln = ln
	s.lz = lz
	s.lu = lz - s.lr
	s.lmax = ln + lz
	s.lthreshold = int(math.Ceil((1 - threshold) * float64(s.lmax)))
	s.factor = threshold
	return nil
}

func (s *numberSystem) useNoise(noise Noise) *CreateError {
	if noise != NoiseOff && s.lz < noise.Digits()+2 {
		return &CreateError{Kind: CreateNoise, Lz: s.lz, Noise: noise}
	}
	s.noise = noise
	s.lr = noise.Digits()
	s.lu = s.lz - s.lr
	s.noisy()
	return nil
}

// noisy uses the noisy forger when the system has noise.
func (s *numberSystem) noisy() {
	if s.noise == NoiseOff {
		s.forger = deterministicForger{}
	} else {
		s.forger = noisyForger{}
	}
}

// deterministic uses the deterministic forger, even when the system has noise.
func (s *numberSystem) deterministic() {
	s.forger = deterministicForger{}
}

// randomizer is the source of the noise: the shared generator unless one was given to the system.
func (s *numberSystem) randomizer() Randomizer {
	if s.random != nil {
		return s.random
	}
	return sharedRandom
}

// equal compares the configuration, not the forger in use nor the randomizer.
func (s *numberSystem) equal(other *numberSystem) bool {
	return s.signature.equal(other.signature) && s.lz == other.lz && s.factor == other.factor && s.noise == other.noise
}

func verifyCharacters(characters ...rune) *CreateError {
	for _, character := range characters {
		if character > 0xFFFF {
			return &CreateError{Kind: CreateCharacter, Character: character}
		}
	}
	return nil
}
