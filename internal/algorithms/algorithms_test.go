package algorithms_test

import (
	"testing"

	"github.com/Nona9614/staquia-go/internal/algorithms"
	"github.com/Nona9614/staquia-go/internal/alphabet"
)

// The port of the JavaScript algorithm tests, with the names of the Rust tests.

// after and after_number: Should go one value after, resolving the overflows.
func TestAfter(t *testing.T) {
	for value, expected := range map[string]string{"z": "0,1,a!", "aaa": "0,2,aab", "az": "0,1,b!",
		"azzz": "0,3,b!!!"} {
		if got := alphabet.Shape(algorithms.After(alphabet.Base, alphabet.Alpha(value), false)); got != expected {
			t.Errorf("%s: got %s", value, got)
		}
	}
}

// before_number: Should go one value before.
func TestBefore(t *testing.T) {
	for value, expected := range map[string]string{"z": "0,0,y", "z!": "0,1,yz"} {
		if got := alphabet.Shape(algorithms.Before(alphabet.Base, alphabet.Alpha(value), false)); got != expected {
			t.Errorf("%s: got %s", value, got)
		}
	}
}

// between: Should get the middle of two numbers.
func TestBetween(t *testing.T) {
	cases := []struct {
		left, right string
		round       bool
		expected    string
	}{
		{"yz", "za", false, "0,1,z!"}, {"akz", "abyn", false, "0,3,!ort"}, {"!!abz", "abzaa", false, "0,4,!o!b!"},
		{"abyzz", "abz", true, "0,4,!o!am"}, {"r", "ri", false, "-1,1,imm"}, {"a", "z", false, "-1,0,mm"},
		{"a", "z", true, "0,0,n"}, {"a", "c", true, "0,0,b"},
	}
	for _, c := range cases {
		if got := alphabet.Shape(algorithms.BetweenOf(alphabet.Base, alphabet.Alpha(c.left), alphabet.Alpha(c.right), c.round)); got != c.expected {
			t.Errorf("%s, %s: got %s", c.left, c.right, got)
		}
	}
}

// diverge: Should find the shortest number between two others.
func TestDiverge(t *testing.T) {
	cases := [][3]string{
		{"!xca", "!xaa", "0,2,!xb"}, {"yz", "zzzy", "0,1,zl"}, {"a", "zz", "0,0,n"}, {"!!a", "!!z", "0,2,!!n"},
		{"az", "b!", "-1,1,azm"}, {"ng", "n", "0,1,nd"}, {"abba", "abccc", "0,3,abbo"},
		{"nnnn", "nnno", "-1,3,nnnnm"}, {"!", "z", "0,0,m"}, {"a", "z", "0,0,n"},
	}
	for _, c := range cases {
		if got := alphabet.Shape(algorithms.DivergeOf(alphabet.Base, alphabet.Alpha(c[0]), alphabet.Alpha(c[1]))); got != c[2] {
			t.Errorf("%s, %s: got %s", c[0], c[1], got)
		}
	}
}

// clean: Should remove the digits that are not needed between two others.
func TestClean(t *testing.T) {
	cases := [][4]string{
		{"yz", "zlzz", "zzzy", "0,1,zl"}, {"!xaa", "!xba", "!xca", "0,2,!xb"}, {"az", "azm", "b!", "0,2,azm"},
	}
	for _, c := range cases {
		if got := alphabet.Shape(algorithms.Clean(alphabet.Alpha(c[1]), alphabet.Alpha(c[0]), alphabet.Alpha(c[2]))); got != c[3] {
			t.Errorf("%s: got %s", c[1], got)
		}
	}
}

// substract_mmmm_from_mmmn: Should resolve when the left operand is smaller and result in 1.
func TestSubstractMmmmFromMmmn(t *testing.T) {
	difference, negative := algorithms.Substract(alphabet.Base, alphabet.Alpha("mmmm"), alphabet.Alpha("mmmn"))
	if !negative || alphabet.Shape(difference) != "0,0,a" {
		t.Errorf("got %s, %v", alphabet.Shape(difference), negative)
	}
}
