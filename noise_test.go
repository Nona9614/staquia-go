package staquia_test

import (
	"errors"
	"slices"
	"sync"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// The noisy positions of a system: levels, seeds and switching the noise. The port of the JavaScript noise.spec.ts.
// Every seeded test gives its system a SplitMix64 of its own, so the tests that run in parallel never share a
// generator.

func alphabet(noise staquia.Noise, seed uint64) staquia.Staquia {
	options := staquia.PresetAlphabet.Options()
	options.Noise = noise
	return must(staquia.New(options)).WithRandomizer(staquia.NewSplitMix64(seed))
}

func texts(positions ...staquia.Position) []string {
	var result []string
	for _, position := range positions {
		result = append(result, position.String())
	}
	return result
}

func seededPositions(seed uint64) []string {
	system := alphabet(staquia.NoiseHigh, seed)
	start := must(system.Start())
	following := must(system.Next(start))
	return texts(start, following, must(system.Core(start, following)))
}

// noise_off: Should create the same positions as before without noise.
func TestNoiseOff(t *testing.T) {
	system := alphabet(staquia.NoiseOff, 0)
	start := must(system.Start())
	following := must(system.Next(start))
	if got := texts(start, following, must(system.Core(start, following))); !slices.Equal(got,
		[]string{"mmmmm!", "mmmmn!", "mmmmmn"}) {
		t.Errorf("got %v", got)
	}
	if !system.IsDeterministic() {
		t.Error("no noise is deterministic")
	}
}

// noise_stack: Should end the stacked positions with the random digits.
func TestNoiseStack(t *testing.T) {
	// SplitMix64 from the seed 0 draws 0.8833..., 0.4315... and 0.0264...: the last random digit is 1 + floor(x * 26)
	low := alphabet(staquia.NoiseLow, 0)
	start := must(low.Start())
	got := texts(start, must(low.Next(start)), must(low.Previous(start)))
	if !slices.Equal(got, []string{"mmmmmw", "mmmmnl", "mmmmla"}) {
		t.Errorf("got %v", got)
	}
	// The first random digit is floor(x * 27) and can be the zero, only the last one can't
	if high := must(alphabet(staquia.NoiseHigh, 0).Start()).String(); high != "mmmmmwl" {
		t.Errorf("got %q", high)
	}
}

// noise_seed_repeats: Should repeat the same positions with the same seed.
func TestNoiseSeedRepeats(t *testing.T) {
	first := seededPositions(42)
	if !slices.Equal(seededPositions(42), first) || slices.Equal(seededPositions(43), first) {
		t.Error("the same seed must repeat, another one must not")
	}
}

// noise_shared_seed: Should start the sequence again when a generator is seeded.
func TestNoiseSharedSeed(t *testing.T) {
	// NoiseSeed seeds the shared generator, which the presets of other tests draw from in parallel: the same seeding
	// is checked on a generator of its own
	generator := staquia.NewSplitMix64(99)
	generator.Seed(0)
	first := generator.Random()
	generator.Seed(0)
	if generator.Random() != first || first < 0.8833 || first >= 0.8834 {
		t.Errorf("got %v", first)
	}
	staquia.NoiseSeed(0)
}

// noise_goroutines_differ: Should give every goroutine its own digits with the shared generator.
func TestNoiseGoroutinesDiffer(t *testing.T) {
	options := staquia.PresetAlphabet.Options()
	options.Noise = staquia.NoiseHigh
	system := must(staquia.New(options))
	draws := make([][]string, 2)
	var group sync.WaitGroup
	for index := range draws {
		group.Add(1)
		go func() {
			defer group.Done()
			for range 8 {
				draws[index] = append(draws[index], must(system.Start()).String())
			}
		}()
	}
	group.Wait()
	if slices.Equal(draws[0], draws[1]) {
		t.Error("two goroutines drew the same digits")
	}
}

// noise_keeps_n: Should only add the random digits to Z: N is the exact one.
func TestNoiseKeepsN(t *testing.T) {
	exact := alphabet(staquia.NoiseOff, 12)
	noisy := alphabet(staquia.NoiseHigh, 12)
	reference := must(exact.Start())
	for range 20 {
		position := must(noisy.Next(reference))
		expected := must(exact.Next(reference))
		if !slices.Equal(position.N(), expected.N()) || position.Len() != 7 {
			t.Errorf("%q after %q", position, reference)
		}
		reference = expected
	}
}

// noise_switch: Should switch the noise off and on again, without changing the system.
func TestNoiseSwitch(t *testing.T) {
	system := alphabet(staquia.NoiseHigh, 0)
	exact := system.Deterministic()
	if must(exact.Start()).String() != "mmmmm!" || !exact.IsDeterministic() || system.IsDeterministic() {
		t.Error("Deterministic")
	}
	if !system.Equal(exact) {
		t.Error("the noise switch must not change the system")
	}
	if noisy := must(exact.Noisy().Start()).String(); noisy != "mmmmmwl" {
		t.Errorf("got %q", noisy)
	}
	// Without noise, Noisy changes nothing
	if !alphabet(staquia.NoiseOff, 0).Noisy().IsDeterministic() {
		t.Error("Noisy without noise")
	}
}

// collision_risk: Should return the position as a collision risk when the random digits don't fit whole.
func TestCollisionRisk(t *testing.T) {
	// ln = 2, lz = 4 with high noise: lu = 2, the random digits stop fitting whole when a gap is narrowed enough
	system := must(staquia.Create('!', 'a', 'z', 2, 4, 0, staquia.NoiseHigh)).WithRandomizer(staquia.NewSplitMix64(7))
	left := must(system.Start())
	right := must(system.Next(left))
	var risk *staquia.PositionError
	for range 50 {
		position, err := system.Core(left, right)
		if cause := positionError(err); cause != nil && cause.Kind == staquia.CollisionRisk {
			risk = cause
			break
		} else if cause != nil {
			position = cause.Position
		}
		if position.Len() > 0 {
			right = position
		}
	}
	if risk == nil {
		t.Fatal("no collision risk")
	}
	if !risk.IsWarning() || risk.Random < 0 || risk.Random > 1 || !errors.Is(risk, staquia.ErrCollisionRisk) {
		t.Errorf("got %+v", risk)
	}
	if !system.IsCollisionRisk(risk.Position) && risk.Random != 0 {
		t.Error("the position must be a collision risk")
	}
	if system.Deterministic().IsCollisionRisk(left) {
		t.Error("never a risk without noise")
	}
}

// noise_seed_unsigned: Should take the whole range of 64 bits as the seed.
func TestNoiseSeedUnsigned(t *testing.T) {
	if !slices.Equal(seededPositions(^uint64(0)), seededPositions(1<<64-1)) {
		t.Error("the same seed")
	}
}
