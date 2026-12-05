package staquia_test

import (
	"slices"
	"testing"

	"github.com/Nona9614/staquia-go"
)

// Forging and comparing positions: the port of the JavaScript integration-tests/staquia forge specs.

// staquia_forge_pads: Should pad a short string to the right with zeroes.
func TestForgePads(t *testing.T) {
	for text, expected := range map[string]string{"abc": "abc!!", "xy": "xy!!!", "b": "b!!!!"} {
		if actual := forge(t, text).String(); actual != expected {
			t.Errorf("forge(%q) = %q, expected %q", text, actual, expected)
		}
	}
}

// staquia_forge_keeps_order: Should keep the string order of the forged strings.
func TestForgeKeepsOrder(t *testing.T) {
	texts := []string{"abc", "abcs", "b", "bbbb", "mmmm!m", "mmmma", "xy", "zzzz"}
	for i := 1; i < len(texts); i++ {
		expectBefore(t, forge(t, texts[i-1]), forge(t, texts[i]))
	}
}

// staquia_forge_round_trip: Should forge back the same position from its string representation.
func TestForgeRoundTrip(t *testing.T) {
	sut := specSystem()
	start := must(sut.Start())
	following := must(sut.Next(start))
	for _, position := range []staquia.Position{start, following, must(sut.Previous(start)),
		must(sut.Core(start, following))} {
		forged := must(sut.Forge(position.String()))
		if forged.String() != position.String() || !forged.Equal(position) {
			t.Errorf("%q forged back as %q", position, forged)
		}
	}
}

// staquia_forge_rejects: Should reject the characters that are not digits.
func TestForgeRejects(t *testing.T) {
	cases := map[string]int{
		"¼¼¼¼¿!":  0, // rejects_foreign_characters: from another system
		"abcD":    3, // rejects_foreign_characters: uppercase is below 'a'
		"ab{c":    2, // rejects_foreign_characters: right after the last character
		"mmmm!m😀": 6, // rejects_foreign_characters: outside the Basic Multilingual Plane
		"a\"aa":   1, // rejects_characters_between_zero_and_first
		"aa`a":    2, // rejects_characters_between_zero_and_first
		"aaa0":    3, // rejects_characters_between_zero_and_first
	}
	for text, index := range cases {
		_, err := specSystem().Forge(text)
		failure := positionError(err)
		if failure == nil || failure.Kind != staquia.InvalidCharacter || failure.Index != index {
			t.Errorf("forge(%q): %v, expected an invalid character at %d", text, err, index)
		}
		if !errorsIs(err, staquia.ErrInvalidCharacter) {
			t.Errorf("forge(%q) must match ErrInvalidCharacter", text)
		}
	}
}

// staquia_forge_accepts_edge_characters: Should accept the zero, the first and the last characters.
func TestForgeAcceptsEdgeCharacters(t *testing.T) {
	if actual := forge(t, "!azz!a").String(); actual != "!azz!a" {
		t.Errorf("got %q", actual)
	}
}

// staquia_compare_different_z_lengths: Should compare positions with different z lengths by their string order.
func TestCompareDifferentZLengths(t *testing.T) {
	pairs := [][2]string{{"mmmm!m", "mmmma"}, {"mmmm!", "mmmm!m"}, {"mmmma", "mmmmaa"}, {"mmmm!z", "mmmma!"}}
	for _, pair := range pairs {
		expectBefore(t, forge(t, pair[0]), forge(t, pair[1]))
	}
}

// staquia_compare_trailing_zeroes: Should consider trailing zeroes as equal positions.
func TestCompareTrailingZeroes(t *testing.T) {
	if !forge(t, "mmmma").Equal(forge(t, "mmmma!!")) {
		t.Error("mmmma and mmmma!! must be equal")
	}
}

// staquia_from_digits_round_trip: Should create a position back from its digits.
func TestFromDigitsRoundTrip(t *testing.T) {
	sut := specSystem()
	position := must(sut.Forge("abcdefg"))
	if !slices.Equal(position.N(), []uint16{1, 2, 3, 4}) || !slices.Equal(position.Z(), []uint16{5, 6, 7}) {
		t.Errorf("N %v, Z %v", position.N(), position.Z())
	}
	if back := must(sut.FromDigits(position.Digits())); !back.Equal(position) {
		t.Errorf("%q came back as %q", position, back)
	}
	_, err := sut.FromDigits([]uint16{1, 27})
	if failure := positionError(err); failure == nil || failure.Kind != staquia.InvalidCharacter || failure.Index != 1 {
		t.Errorf("a digit equal to the base must be rejected, got %v", err)
	}
}
