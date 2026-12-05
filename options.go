package staquia

// Options is the configuration of a system: the zero and the range of characters from First to Last, or every
// character in Characters (the zero first, sorted by code), the lengths, the threshold factor and the noise.
type Options struct {
	Zero, First, Last rune
	// Characters, when not empty, replaces Zero, First and Last.
	Characters string
	Ln, Lz     int
	Threshold  float64
	Noise      Noise
}

// Preset is a ready to use configuration: ln = 5, lz = 20, a threshold of 0.15 and low noise.
type Preset int

const (
	// PresetDefault is "!" + the characters from "°" to "ұ", base 1027: the shortest in characters.
	PresetDefault Preset = iota
	// PresetAlphabet is "!" + "a" to "z", base 27: readable in logs and docs.
	PresetAlphabet
	// PresetASCII is "!" + the printable ASCII from "#" to "~" without the quotes and the backslash, base 90.
	PresetASCII
	// PresetURLSafe is "-", "0"-"9", "A"-"Z", "_", "a"-"z", base 64: for URLs, file names and HTML ids.
	PresetURLSafe
	// PresetBase36 is "0"-"9", "a"-"z", base 36: for case insensitive columns.
	PresetBase36
)

// Options is the configuration of the preset, to change it before New.
func (p Preset) Options() Options {
	options := Options{Zero: '!', First: '°', Last: 'ұ', Ln: 5, Lz: 20, Threshold: 0.15, Noise: NoiseLow}
	switch p {
	case PresetAlphabet:
		options.First, options.Last = 'a', 'z'
	case PresetASCII:
		options.First, options.Last = '#', '~'
		options.Characters = "!#$%&()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[]^_abcdefghijklmnopqrstuvwxyz{|}~"
	case PresetURLSafe:
		options.Zero, options.First, options.Last = '-', '0', 'z'
		options.Characters = "-0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz"
	case PresetBase36:
		options.Zero, options.First, options.Last = '0', '1', 'z'
		options.Characters = "0123456789abcdefghijklmnopqrstuvwxyz"
	}
	return options
}

// System is the system of the preset.
func (p Preset) System() Staquia {
	return Must(New(p.Options()))
}

// WithNoise is the system of the preset with another noise: PresetAlphabet.WithNoise(NoiseOff).
func (p Preset) WithNoise(noise Noise) Staquia {
	options := p.Options()
	options.Noise = noise
	return Must(New(options))
}

// Default is the default system (PresetDefault).
func Default() Staquia { return PresetDefault.System() }

// Alphabet is the system of the lowercase letters (PresetAlphabet).
func Alphabet() Staquia { return PresetAlphabet.System() }

// ASCII is the system of the printable ASCII (PresetASCII).
func ASCII() Staquia { return PresetASCII.System() }

// URLSafe is the system of the URL safe base64 characters (PresetURLSafe).
func URLSafe() Staquia { return PresetURLSafe.System() }

// Base36 is the system of base 36 (PresetBase36).
func Base36() Staquia { return PresetBase36.System() }
