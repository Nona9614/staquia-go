package staquia_test

import (
	"testing"

	"github.com/Nona9614/staquia-go"
)

// Positions between two others: the port of the JavaScript integration-tests/staquia core specs.

// staquia_core_between_adjacent: Should generate a position strictly between two adjacent positions.
func TestCoreBetweenAdjacent(t *testing.T) {
	sut := specSystem()
	start := must(sut.Start())
	following := must(sut.Next(start))
	core := must(sut.Core(start, following))
	expectBefore(t, start, core)
	expectBefore(t, core, following)
}

// staquia_core_narrow: Should keep the order while narrowing a gap.
func TestCoreNarrow(t *testing.T) {
	for _, fromLeft := range []bool{false, true} {
		sut := specSystem()
		left := must(sut.Start())
		right := must(sut.Next(left))
		narrowed := false
		for i := 0; i < 500 && !narrowed; i++ {
			core, err := sut.Core(left, right)
			if err != nil {
				failure := positionError(err)
				if failure == nil || !(failure.Kind == staquia.ThresholdReached || failure.IsOverflow()) || i == 0 {
					t.Fatalf("unexpected %v at %d", err, i)
				}
				narrowed = true
				break
			}
			expectBefore(t, left, core)
			expectBefore(t, core, right)
			if fromLeft {
				left = core
			} else {
				right = core
			}
		}
		if !narrowed {
			t.Error("The gap was narrowed 500 times without reaching the threshold.")
		}
	}
}

// staquia_core_argument_order: Should generate the same position regardless of the arguments order.
func TestCoreArgumentOrder(t *testing.T) {
	sut := specSystem()
	start := must(sut.Start())
	following := must(sut.Next(must(sut.Next(start))))
	if a, b := must(sut.Core(start, following)), must(sut.Core(following, start)); a.String() != b.String() {
		t.Errorf("%q != %q", a, b)
	}
}
