package staquia_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// The presets, the noise defaults and the room check.

var presets = []staquia.Staquia{staquia.Default(), staquia.Alphabet(), staquia.ASCII(), staquia.URLSafe(), staquia.Base36()}

// staquia_presets_start: Should create the start position of every preset.
func TestPresetsStart(t *testing.T) {
	var summary []string
	for _, preset := range presets {
		sut := preset.Deterministic()
		summary = append(summary, fmt.Sprintf("%d %s", sut.Base(), must(sut.Start())))
	}
	if strings.Join(summary, ",") != "1027 ʰʰʰʰʰ!,27 mmmmm!,90 PPPPP!,64 VVVVV-,36 iiiii0" {
		t.Errorf("got %v", summary)
	}
}

// staquia_presets_lengths: Should give every preset ln 5, lz 20 and a threshold of 0.15.
func TestPresetsLengths(t *testing.T) {
	for _, sut := range presets {
		summary := fmt.Sprintf("%d %d %d %v %d", sut.Ln(), sut.Lz(), sut.MaxLength(), sut.Threshold(), sut.ThresholdLength())
		if summary != "5 20 25 0.15 22" {
			t.Errorf("%s: %s", sut, summary)
		}
	}
}

// noise_defaults: Should use low noise in the presets and the default system, and none in create.
func TestNoiseDefaults(t *testing.T) {
	for _, preset := range presets {
		if preset.Noise() != staquia.NoiseLow || preset.IsDeterministic() {
			t.Errorf("%s must have low noise", preset)
		}
	}
	if staquia.Must(staquia.Create('!', 'a', 'z', 5, 15, 0.15, staquia.NoiseOff)).Noise() != staquia.NoiseOff ||
		staquia.Must(staquia.FromCharacters("0bcdfghjklmnpqrstvwxyz", 3, 8, 0.1, staquia.NoiseOff)).Noise() !=
			staquia.NoiseOff {
		t.Error("the created systems must have no noise")
	}
	for _, preset := range []staquia.Preset{staquia.PresetDefault, staquia.PresetAlphabet, staquia.PresetASCII,
		staquia.PresetURLSafe, staquia.PresetBase36} {
		if system := preset.WithNoise(staquia.NoiseOff); system.Noise() != staquia.NoiseOff || !system.IsDeterministic() {
			t.Errorf("%v.WithNoise(NoiseOff) must have no noise", preset)
		}
		if preset.WithNoise(staquia.NoiseHigh).Noise() != staquia.NoiseHigh {
			t.Errorf("%v.WithNoise(NoiseHigh) must have high noise", preset)
		}
	}
}

// presets_take_overrides: Should change the lengths and the noise of a preset.
func TestPresetsTakeOverrides(t *testing.T) {
	options := staquia.PresetURLSafe.Options()
	options.Ln = 6
	options.Noise = staquia.NoiseOff
	sut := staquia.Must(staquia.New(options))
	if sut.Ln() != 6 || sut.Noise() != staquia.NoiseOff || must(sut.Start()).String() != "VVVVVV-" {
		t.Errorf("unexpected %s", sut)
	}
	if sut.Owns(must(staquia.URLSafe().Deterministic().Start())) {
		t.Error("a different ln must not own the positions")
	}
	invalid := staquia.PresetAlphabet.Options()
	invalid.Ln = 0
	if _, err := staquia.New(invalid); err == nil {
		t.Error("ln 0 must be rejected")
	}
}

// staquia_presets_consecutive_set: Should store a set of consecutive characters as a range.
func TestPresetsConsecutiveSet(t *testing.T) {
	sut := staquia.Must(staquia.FromCharacters(alphabetCharacters, 5, 20, 0.15, staquia.NoiseOff))
	if sut.Options().Characters != "" {
		t.Error("consecutive characters must be stored as a range")
	}
	alphabet := staquia.Alphabet().Deterministic()
	if !sut.Equal(staquia.Must(staquia.Create('!', 'a', 'z', 5, 20, 0.15, staquia.NoiseOff))) {
		t.Error("the set and the range must be the same system")
	}
	position := must(alphabet.Start())
	if !sut.Owns(position) || must(sut.Next(position)).String() != "mmmmn!" {
		t.Error("the set must take the positions of the range")
	}
}

// systems_print_their_configuration: Should print the configuration of a system.
func TestSystemsPrintTheirConfiguration(t *testing.T) {
	if printed := staquia.Alphabet().String(); printed != "Staquia(!, a...z, ln: 5, lz: 20, threshold: 0.15, noise: low)" {
		t.Errorf("printed %s", printed)
	}
	if !strings.HasPrefix(staquia.Base36().String(), `Staquia("0123456789abcdefghijklmnopqrstuvwxyz"`) {
		t.Errorf("printed %s", staquia.Base36())
	}
	if staquia.Default().Middle() != 'ʰ' {
		t.Error("the middle of the default system is ʰ")
	}
	high := staquia.PresetASCII.Options()
	high.Noise = staquia.NoiseHigh
	if staquia.ASCII().Equal(staquia.Must(staquia.New(high))) || !staquia.ASCII().Equal(staquia.ASCII()) ||
		!staquia.Must(staquia.New(staquia.ASCII().Options())).Equal(staquia.ASCII()) {
		t.Error("the equality must follow the configuration")
	}
}

// stack_room_agrees_with_next: StackRoom(count) fails exactly when the count - 1 calls to next from start fail.
func TestStackRoomAgreesWithNext(t *testing.T) {
	cases := []struct {
		first, last rune
		ln          int
	}{{'a', 'a', 1}, {'a', 'c', 1}, {'a', 'c', 2}, {'a', 'd', 2}, {'a', 'z', 2}, {'a', 'b', 3}}
	for _, c := range cases {
		sut := staquia.Must(staquia.Create('!', c.first, c.last, c.ln, 3, 0, staquia.NoiseOff))
		room := 0
		position := must(sut.Start())
		var edge *staquia.PositionError
		for edge == nil {
			room++
			next, err := sut.Next(position)
			if err != nil {
				edge = positionError(err)
				break
			}
			position = next
		}
		for _, count := range []int{0, 1, max(room-1, 0), room, room + 1, room + 10, math.MaxInt} {
			failure := positionError(sut.StackRoom(count))
			if count <= room && failure != nil {
				t.Errorf("%c-%c ln %d: %d positions fit in %d, got %v", c.first, c.last, c.ln, count, room, failure)
			}
			if count > room && (failure == nil || failure.Kind != edge.Kind || !failure.Position.Equal(edge.Position)) {
				t.Errorf("%c-%c ln %d: %d positions don't fit in %d, got %v", c.first, c.last, c.ln, count, room, failure)
			}
		}
	}
}

// spread_between_two_positions: Should spread positions evenly between two others.
func TestSpreadBetweenTwoPositions(t *testing.T) {
	sut := staquia.Alphabet().Deterministic()
	left, right := must(sut.Forge("mmmmm")), must(sut.Forge("mmmmn"))
	positions, ok := sut.Spread(left, right, 3)
	if !ok || len(positions) != 3 {
		t.Fatalf("got %v", positions)
	}
	expectBefore(t, left, positions[0])
	expectBefore(t, positions[0], positions[1])
	expectBefore(t, positions[1], positions[2])
	expectBefore(t, positions[2], right)
	if _, ok := sut.Spread(left, right, 10_000); ok {
		t.Error("10,000 positions don't fit")
	}
	if _, ok := sut.Spread(left, right, -1); ok {
		t.Error("a negative count must fail")
	}
}
