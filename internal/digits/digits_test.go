package digits_test

import (
	"maps"
	"testing"

	"github.com/Nona9614/staquia-go/internal/alphabet"
)

// The port of the JavaScript number/compare.test.ts and number/shape.test.ts.

// compare: Should compare numbers ignoring the leading zeroes.
func TestCompare(t *testing.T) {
	cases := []struct {
		left, right string
		expected    int
	}{
		{"a", "b", -1}, {"b", "a", 1}, {"cba", "abc", 1}, {"xyz", "xyy", 1}, {"!!n", "!n", 0}, {"n", "!!!n", 0},
		{"abc", "cba", -1}, {"xyy", "xyzr", -1}, {"n", "n", 0}, {"xyz", "xyz", 0}, {"tr!xu!", "tr!kzn", 1},
		{"!ufad", "ufad", 0}, {"plkg", "plkga", -1},
	}
	for _, c := range cases {
		left, right := alphabet.Alpha(c.left), alphabet.Alpha(c.right)
		if got := left.Compare(&right); got != c.expected {
			t.Errorf("%s vs %s: got %d", c.left, c.right, got)
		}
	}
}

// clone: Should clone all the digits.
func TestClone(t *testing.T) {
	sut := alphabet.FromMap(map[int]int{0: 1, 1: 1, 2: 1})
	copied := sut.Duplicate()
	if sut.Lower != 0 || sut.Upper != 2 || copied.Lower != 0 || copied.Upper != 2 {
		t.Error("bounds")
	}
	if !maps.Equal(alphabet.ToMap(copied), map[int]int{0: 1, 1: 1, 2: 1}) {
		t.Error("digits")
	}
	copied.Set(0, 5)
	if sut.At(0) != 1 {
		t.Error("the copy must not share the digits")
	}
}

// pop: Should pop the last digit.
func TestPop(t *testing.T) {
	sut := alphabet.FromMap(map[int]int{0: 1, 1: 1, 2: 1})
	sut.Pop()
	if sut.Lower != 0 || sut.Upper != 1 || sut.At(0) != 1 || sut.At(1) != 1 || sut.At(2) != 0 {
		t.Errorf("got %s", alphabet.Shape(sut))
	}
}

// expand, extend and stack: Should add zeroes to the left, to the right, and stack a number on top.
func TestExpandExtendStack(t *testing.T) {
	abz := alphabet.Alpha("abz")
	abz.Expand(2)
	if got := alphabet.Text(abz); got != "!!abz" {
		t.Errorf("expand: %s", got)
	}
	abz = alphabet.Alpha("abz")
	abz.Extend(2)
	if got := alphabet.Text(abz); got != "abz!!" {
		t.Errorf("extend: %s", got)
	}
	number, top := alphabet.Alpha("zzzz"), alphabet.Alpha("nnnn")
	number.Stack(&top)
	if got := alphabet.Text(number); got != "nnnnzzzz" {
		t.Errorf("stack: %s", got)
	}
}

// compact_number: Should remove all leading zeroes.
func TestCompact(t *testing.T) {
	for value, expected := range map[string]string{"!!!z!!!": "z!!!", "!!!!!!": "!"} {
		number := alphabet.Alpha(value)
		number.Compact()
		if got := alphabet.Text(number); got != expected {
			t.Errorf("%s: got %s", value, got)
		}
	}
}

// shrink and shrink_all: Should remove the least significant digits, keeping one digit at least.
func TestShrink(t *testing.T) {
	sut := alphabet.FromMap(map[int]int{0: 1, 1: 2, 2: 3, 3: 4})
	sut.Shrink(2)
	if sut.Lower != 0 || sut.Upper != 1 || !maps.Equal(alphabet.ToMap(sut), map[int]int{0: 3, 1: 4}) {
		t.Errorf("got %s", alphabet.Shape(sut))
	}
	all := alphabet.FromMap(map[int]int{0: 1, 1: 2})
	all.Shrink(5)
	if all.Upper != 0 || all.At(0) != 0 {
		t.Errorf("got %s", alphabet.Shape(all))
	}
}
