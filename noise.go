package staquia

// Noise is how many random digits end every new position, so two clients moving an item into the same gap at the same
// time don't get the same position (see the README).
type Noise int

const (
	// NoiseOff creates deterministic positions.
	NoiseOff Noise = iota
	// NoiseLow adds one random digit: the presets and the default system.
	NoiseLow
	// NoiseHigh adds two random digits.
	NoiseHigh
)

// Digits is the number of random digits.
func (n Noise) Digits() int {
	switch n {
	case NoiseLow:
		return 1
	case NoiseHigh:
		return 2
	default:
		return 0
	}
}

// String is "off", "low" or "high".
func (n Noise) String() string {
	switch n {
	case NoiseLow:
		return "low"
	case NoiseHigh:
		return "high"
	default:
		return "off"
	}
}
