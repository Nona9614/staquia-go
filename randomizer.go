package staquia

import (
	"crypto/rand"
	"encoding/binary"
	"sync"
)

// Randomizer is the source of the noise: a number from 0 (included) to 1 (excluded) for each random digit
// (JavaScript IRandomizer). Give one to a system with Staquia.WithRandomizer, for example a seeded SplitMix64 in a
// test.
type Randomizer interface {
	Random() float64
}

// SplitMix64 is the generator of the noise of every language: the same numbers as the JavaScript noiseSeed for the
// same seed. It is safe to use from many goroutines.
type SplitMix64 struct {
	mutex sync.Mutex
	state uint64
}

// The constants of SplitMix64: the increment (the golden ratio) and the two multipliers of the mix.
const (
	splitMixGamma = 0x9E3779B97F4A7C15
	splitMixMix1  = 0xBF58476D1CE4E5B9
	splitMixMix2  = 0x94D049BB133111EB
)

// NewSplitMix64 is a generator that starts from seed.
func NewSplitMix64(seed uint64) *SplitMix64 {
	return &SplitMix64{state: seed}
}

// Seed starts the sequence again from seed.
func (g *SplitMix64) Seed(seed uint64) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	g.state = seed
}

// Random is the next number: from 0 (included) to 1 (excluded).
func (g *SplitMix64) Random() float64 {
	g.mutex.Lock()
	g.state += splitMixGamma
	z := g.state
	g.mutex.Unlock()
	z = (z ^ (z >> 30)) * splitMixMix1
	z = (z ^ (z >> 27)) * splitMixMix2
	z ^= z >> 31
	return float64(z>>11) / float64(uint64(1)<<53)
}

// sharedRandom is the generator of the systems without a Randomizer of their own, seeded from the operating system.
var sharedRandom = NewSplitMix64(osSeed())

func osSeed() uint64 {
	var bytes [8]byte
	_, _ = rand.Read(bytes[:])
	return binary.LittleEndian.Uint64(bytes[:])
}

// NoiseSeed seeds the shared generator: the same digits on every run and the same positions as the other languages,
// for tests. Never give every client the same seed, or they all draw the same digits and collide again.
func NoiseSeed(seed uint64) {
	sharedRandom.Seed(seed)
}
